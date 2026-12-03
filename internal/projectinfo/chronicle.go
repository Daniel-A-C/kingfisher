package projectinfo

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var (
	reFilesChanged = regexp.MustCompile(`(\d+)\s+files?\s+changed`)
	reInsertions   = regexp.MustCompile(`(\d+)\s+insertions?\(\+\)`)
	reDeletions    = regexp.MustCompile(`(\d+)\s+deletions?\(-\)`)
	reCommitHash   = regexp.MustCompile(`^[0-9a-fA-F]{4,40}$`)
)

func parseTagsFromDecorations(dec string) []string {
	if strings.TrimSpace(dec) == "" {
		return nil
	}
	var tags []string
	for _, part := range strings.Split(dec, ",") {
		p := strings.TrimSpace(part)
		if strings.HasPrefix(p, "tag: ") {
			tag := strings.TrimSpace(strings.TrimPrefix(p, "tag: "))
			if tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

func parseShortStat(line string) (files, ins, del int) {
	if m := reFilesChanged.FindStringSubmatch(line); len(m) == 2 {
		files, _ = strconv.Atoi(m[1])
	}
	if m := reInsertions.FindStringSubmatch(line); len(m) == 2 {
		ins, _ = strconv.Atoi(m[1])
	}
	if m := reDeletions.FindStringSubmatch(line); len(m) == 2 {
		del, _ = strconv.Atoi(m[1])
	}
	return files, ins, del
}

func parseCommitRecord(record string) (GitCommit, bool) {
	lines := strings.Split(strings.TrimSpace(record), "\n")
	if len(lines) == 0 {
		return GitCommit{}, false
	}
	header := strings.TrimSpace(lines[0])
	if header == "" {
		return GitCommit{}, false
	}
	parts := strings.SplitN(header, "\x1f", 7)
	if len(parts) < 7 {
		return GitCommit{}, false
	}
	c := GitCommit{
		Hash:      parts[0],
		ShortHash: parts[1],
		Date:      parts[2],
		Author:    parts[3],
		Tags:      parseTagsFromDecorations(parts[4]),
		IsMerge:   len(strings.Fields(parts[5])) > 1,
		Subject:   parts[6],
	}
	for _, extra := range lines[1:] {
		trimmed := strings.TrimSpace(extra)
		if trimmed == "" {
			continue
		}
		files, ins, del := parseShortStat(trimmed)
		if files > 0 || ins > 0 || del > 0 {
			c.FilesChanged = files
			c.Insertions = ins
			c.Deletions = del
			break
		}
	}
	return c, true
}

// CollectGitCommits returns recent Git commits for projectDir (newest first) for Chronicle display.
func CollectGitCommits(ctx context.Context, projectDir string, limit int) []GitCommit {
	if limit <= 0 {
		limit = 150
	}
	if limit > 400 {
		limit = 400
	}

	if info, err := os.Stat(projectDir); err != nil || !info.IsDir() {
		return []GitCommit{}
	}

	out, err := runGit(
		ctx,
		projectDir,
		"log",
		"-n",
		strconv.Itoa(limit),
		"--format=%x1e%H%x1f%h%x1f%cI%x1f%an%x1f%D%x1f%P%x1f%s",
		"--shortstat",
	)
	if err != nil {
		return []GitCommit{}
	}

	records := strings.Split(out, "\x1e")
	commits := make([]GitCommit, 0, len(records))
	for _, rec := range records {
		if strings.TrimSpace(rec) == "" {
			continue
		}
		if c, ok := parseCommitRecord(rec); ok {
			commits = append(commits, c)
		}
	}
	return commits
}

// CollectChronicleData gathers complete Git repository genesis, stats, contributors, dirty files, and commit history.
func CollectChronicleData(ctx context.Context, projectDir string, limit int) ChronicleData {
	stats, trimmedPorcelain := collectGitStatsWithPorcelain(ctx, projectDir)
	data := ChronicleData{
		Stats:        stats,
		Commits:      []GitCommit{},
		Contributors: []ContributorStat{},
		DirtyFiles:   []string{},
	}
	if !data.Stats.IsGitRepo {
		return data
	}

	// Reuse porcelain output from collectGitStatsWithPorcelain instead of running git status twice
	if trimmedPorcelain != "" {
		lines := strings.Split(trimmedPorcelain, "\n")
		const maxDirty = 25
		for i, l := range lines {
			if i >= maxDirty {
				break
			}
			if strings.TrimSpace(l) != "" {
				data.DirtyFiles = append(data.DirtyFiles, l)
			}
		}
	}

	// Run independent chronicle git queries concurrently
	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		if remote, err := runGit(ctx, projectDir, "remote", "get-url", "origin"); err == nil {
			data.RemoteURL = sanitizeRemoteURL(remote)
		}
	}()

	go func() {
		defer wg.Done()
		if rootsOut, err := runGit(ctx, projectDir, "rev-list", "--max-parents=0", "HEAD"); err == nil {
			rootHashes := strings.Fields(strings.TrimSpace(rootsOut))
			if len(rootHashes) > 0 {
				rootHash := rootHashes[len(rootHashes)-1]
				if showOut, showErr := runGit(
					ctx,
					projectDir,
					"show",
					"-s",
					"--format=%H%x1f%h%x1f%cI%x1f%an%x1f%D%x1f%P%x1f%s",
					rootHash,
					"--",
				); showErr == nil {
					if rc, ok := parseCommitRecord(showOut); ok {
						data.RootCommit = &rc
					}
				}
			}
		}
	}()

	go func() {
		defer wg.Done()
		if shortlog, err := runGit(ctx, projectDir, "shortlog", "-sn", "HEAD"); err == nil {
			var contributors []ContributorStat
			for _, line := range strings.Split(strings.TrimSpace(shortlog), "\n") {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				fields := strings.SplitN(line, "\t", 2)
				if len(fields) != 2 {
					continue
				}
				cnt, parseErr := strconv.Atoi(strings.TrimSpace(fields[0]))
				name := strings.TrimSpace(fields[1])
				if parseErr == nil && name != "" {
					contributors = append(contributors, ContributorStat{
						Name:    name,
						Commits: cnt,
					})
				}
			}
			if contributors != nil {
				data.Contributors = contributors
			}
		}
	}()

	go func() {
		defer wg.Done()
		data.Commits = CollectGitCommits(ctx, projectDir, limit)
	}()

	wg.Wait()
	return data
}

// CollectCommitDetail returns full commit message body and per-file diff stats for a single Git commit.
func CollectCommitDetail(ctx context.Context, projectDir, hash string) CommitDetail {
	detail := CommitDetail{
		Files: []CommitFileStat{},
	}
	hash = strings.TrimSpace(hash)
	if !reCommitHash.MatchString(hash) {
		return detail
	}
	if info, err := os.Stat(projectDir); err != nil || !info.IsDir() {
		return detail
	}

	out, err := runGit(
		ctx,
		projectDir,
		"show",
		"--numstat",
		"--format=%H%x1f%h%x1f%cI%x1f%an%x1f%ae%x1f%s%x1f%b%x1e",
		hash,
		"--",
	)
	if err != nil {
		return detail
	}

	sections := strings.SplitN(out, "\x1e", 2)
	if len(sections) == 0 {
		return detail
	}
	parts := strings.SplitN(sections[0], "\x1f", 7)
	if len(parts) < 7 {
		return detail
	}
	detail.Hash = strings.TrimSpace(parts[0])
	detail.ShortHash = strings.TrimSpace(parts[1])
	detail.Date = strings.TrimSpace(parts[2])
	detail.Author = strings.TrimSpace(parts[3])
	detail.AuthorEmail = strings.TrimSpace(parts[4])
	detail.Subject = strings.TrimSpace(parts[5])
	detail.Body = strings.TrimSpace(parts[6])

	if len(sections) == 2 {
		for _, line := range strings.Split(sections[1], "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			cols := strings.SplitN(line, "\t", 3)
			if len(cols) != 3 {
				continue
			}
			fs := CommitFileStat{Path: cols[2]}
			if cols[0] == "-" && cols[1] == "-" {
				fs.Binary = true
			} else {
				fs.Insertions, _ = strconv.Atoi(cols[0])
				fs.Deletions, _ = strconv.Atoi(cols[1])
				detail.TotalInsertions += fs.Insertions
				detail.TotalDeletions += fs.Deletions
			}
			detail.Files = append(detail.Files, fs)
		}
	}

	return detail
}
