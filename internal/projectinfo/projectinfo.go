package projectinfo

import (
	"context"
	"sync"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
)

// LanguageStat represents a single language's share of a project's codebase.
type LanguageStat struct {
	Name    string  `json:"name"`
	Color   string  `json:"color"`
	Bytes   int64   `json:"bytes"`
	Lines   int64   `json:"lines"`
	Files   int     `json:"files"`
	Percent float64 `json:"percent"`
}

// GitStats holds Git repository size, activity, and language makeup metrics.
type GitStats struct {
	IsGitRepo     bool           `json:"is_git_repo"`
	Branch        string         `json:"branch"`
	DirtyCount    int            `json:"dirty_count"`
	CommitCount   int            `json:"commit_count"`
	LastCommitAt  string         `json:"last_commit_at"`
	LastCommitMsg string         `json:"last_commit_msg"`
	TrackedFiles  int            `json:"tracked_files"`
	TotalBytes    int64          `json:"total_bytes"`
	TotalLines    int64          `json:"total_lines"`
	Languages     []LanguageStat `json:"languages"`
}

// GitCommit represents a single Git commit entry for the Conservatory Chronicle timeline.
type GitCommit struct {
	Hash         string   `json:"hash"`
	ShortHash    string   `json:"short_hash"`
	Subject      string   `json:"subject"`
	Author       string   `json:"author"`
	Date         string   `json:"date"`
	FilesChanged int      `json:"files_changed,omitempty"`
	Insertions   int      `json:"insertions,omitempty"`
	Deletions    int      `json:"deletions,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	IsMerge      bool     `json:"is_merge,omitempty"`
}

// ContributorStat summarizes commit counts per repository contributor.
type ContributorStat struct {
	Name    string `json:"name"`
	Commits int    `json:"commits"`
}

// ChronicleData bundles repository genesis, commit history, stats, and live working tree info for the Chronicle.
type ChronicleData struct {
	Stats        GitStats          `json:"stats"`
	RemoteURL    string            `json:"remote_url,omitempty"`
	RootCommit   *GitCommit        `json:"root_commit,omitempty"`
	Commits      []GitCommit       `json:"commits"`
	Contributors []ContributorStat `json:"contributors"`
	DirtyFiles   []string          `json:"dirty_files"`
}

// CommitFileStat holds per-file diff line counts for a single commit.
type CommitFileStat struct {
	Path       string `json:"path"`
	Insertions int    `json:"insertions"`
	Deletions  int    `json:"deletions"`
	Binary     bool   `json:"binary,omitempty"`
}

// CommitDetail holds full message body and per-file diff stats for an inspected Git commit.
type CommitDetail struct {
	Hash            string           `json:"hash"`
	ShortHash       string           `json:"short_hash"`
	Date            string           `json:"date"`
	Author          string           `json:"author"`
	AuthorEmail     string           `json:"author_email,omitempty"`
	Subject         string           `json:"subject"`
	Body            string           `json:"body,omitempty"`
	Files           []CommitFileStat `json:"files"`
	TotalInsertions int              `json:"total_insertions"`
	TotalDeletions  int              `json:"total_deletions"`
}

// TaskSummary summarizes a project's Kingfisher board task counts.
type TaskSummary struct {
	Total            int    `json:"total"`
	Backlog          int    `json:"backlog"`
	Ready            int    `json:"ready"`
	Active           int    `json:"active"`
	Done             int    `json:"done"`
	HighPriorityOpen int    `json:"high_priority_open"`
	NextTaskID       string `json:"next_task_id,omitempty"`
	NextTaskTitle    string `json:"next_task_title,omitempty"`
}

// Overview is the complete Home Menu summary card payload for a single project.
type Overview struct {
	Slug       string      `json:"slug"`
	Name       string      `json:"name"`
	Prefix     string      `json:"prefix"`
	Art        string      `json:"art,omitempty"`
	Path       string      `json:"path"`
	LastOpened string      `json:"last_opened"`
	IsOpen     bool        `json:"is_open"`
	IsActive   bool        `json:"is_active"`
	Tasks      TaskSummary `json:"tasks"`
	Git        GitStats    `json:"git"`
}

// CollectAll gathers Overviews for all registered projects concurrently.
func CollectAll(
	ctx context.Context,
	projects []registry.ProjectEntry,
	openTabs []string,
	activeTab string,
	loadedBoards map[string]*board.Board,
) []Overview {
	if len(projects) == 0 {
		return []Overview{}
	}

	openSet := make(map[string]bool, len(openTabs))
	for _, t := range openTabs {
		openSet[t] = true
	}

	results := make([]Overview, len(projects))
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup

	for i, proj := range projects {
		wg.Add(1)
		go func(idx int, p registry.ProjectEntry) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var b *board.Board
			if cached, ok := loadedBoards[p.Path]; ok && cached != nil {
				b = cached
			} else if loaded, _, err := board.Load(p.Path); err == nil {
				b = loaded
			}

			var artID string
			if b != nil {
				artID = b.Project.Art
			}

			results[idx] = Overview{
				Slug:       p.Slug,
				Name:       p.Name,
				Prefix:     p.Prefix,
				Art:        artID,
				Path:       p.Path,
				LastOpened: p.LastOpened,
				IsOpen:     openSet[p.Path],
				IsActive:   p.Path == activeTab,
				Tasks:      SummarizeBoard(b),
				Git:        CollectGitStats(ctx, p.Path),
			}
		}(i, proj)
	}

	wg.Wait()
	return results
}

// SummarizeBoard computes task counts and the highest-priority ready task for a board.
func SummarizeBoard(b *board.Board) TaskSummary {
	if b == nil {
		return TaskSummary{}
	}
	var s TaskSummary
	s.Total = len(b.Tasks)

	for _, t := range b.Tasks {
		switch t.Status {
		case "backlog":
			s.Backlog++
		case "ready":
			s.Ready++
		case "active":
			s.Active++
		case "done":
			s.Done++
		}
		if t.Status != "done" && (t.Priority == board.PriorityHigh || t.Priority == board.PriorityCritical) {
			s.HighPriorityOpen++
		}
	}

	if next, ok := b.NextReadyTask(); ok && next != nil {
		s.NextTaskID = next.ID
		s.NextTaskTitle = next.Title
	}
	return s
}
