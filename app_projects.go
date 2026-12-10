package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/projectinfo"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var artIDPattern = regexp.MustCompile(`^[a-z0-9-]{1,48}$`)

// ScanProjects rescans configured scan directories and returns the refreshed AppState.
func (a *App) ScanProjects() AppState {
	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg != nil {
		reg.ScanProjects()
		if err := reg.Save(); err != nil {
			log.Printf("app: failed to save registry after scan: %v", err)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// GetProjectOverviews returns Home Menu summaries (task counts + Git size & language makeup)
// for all registered Kingfisher projects.
func (a *App) GetProjectOverviews() []projectinfo.Overview {
	a.mu.Lock()
	reg := a.reg
	boardsCopy := make(map[string]*board.Board, len(a.boards))
	for k, v := range a.boards {
		boardsCopy[k] = v.Clone()
	}
	ctx := a.ctx
	a.mu.Unlock()

	if reg == nil {
		return []projectinfo.Overview{}
	}
	projectsCopy, tabsCopy, activeTab, _ := reg.Snapshot()

	if ctx == nil {
		ctx = context.Background()
	}
	return projectinfo.CollectAll(ctx, projectsCopy, tabsCopy, activeTab, boardsCopy)
}

// GetProjectCommits returns recent Git commits for a project directory to display in the Chronicle.
func (a *App) GetProjectCommits(projectPath string, limit int) []projectinfo.GitCommit {
	ctx := a.getContext()
	if ctx == nil {
		ctx = context.Background()
	}
	return projectinfo.CollectGitCommits(ctx, projectPath, limit)
}

// GetProjectChronicle returns full Git Chronicle data (genesis root commit, stats, contributors, dirty files, commits).
func (a *App) GetProjectChronicle(projectPath string, limit int) projectinfo.ChronicleData {
	ctx := a.getContext()
	if ctx == nil {
		ctx = context.Background()
	}
	return projectinfo.CollectChronicleData(ctx, projectPath, limit)
}

// GetCommitDetail returns full message body and per-file diff stats for an inspected commit.
func (a *App) GetCommitDetail(projectPath string, hash string) projectinfo.CommitDetail {
	ctx := a.getContext()
	if ctx == nil {
		ctx = context.Background()
	}
	return projectinfo.CollectCommitDetail(ctx, projectPath, hash)
}

// OpenProjectTab loads a project's .kingfisher.yaml, registers it, starts watching it, and switches to its tab.
func (a *App) OpenProjectTab(projectDir string) (AppState, error) {
	abs, err := filepath.Abs(registry.ExpandHome(projectDir))
	if err != nil {
		return AppState{}, err
	}

	b, hash, err := board.Load(abs)
	if err != nil {
		return AppState{}, err
	}

	a.mu.Lock()
	a.boards[abs] = b
	delete(a.errors, abs)
	reg := a.reg
	mgr := a.watcher
	a.mu.Unlock()

	if reg != nil {
		reg.RegisterProject(abs, b.Project.Name, b.Project.Prefix)
		reg.OpenTab(abs)
		if saveErr := reg.Save(); saveErr != nil {
			log.Printf("app: failed to save registry on OpenProjectTab: %v", saveErr)
		}
	}
	if mgr != nil {
		if watchErr := mgr.Watch(abs, hash); watchErr != nil {
			log.Printf("app: failed to watch %s: %v", abs, watchErr)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked(), nil
}

// CloseProjectTab closes a project tab and stops watching its directory.
func (a *App) CloseProjectTab(projectDir string) AppState {
	abs := normalizePath(projectDir)

	a.mu.Lock()
	delete(a.boards, abs)
	delete(a.errors, abs)
	reg := a.reg
	mgr := a.watcher
	a.mu.Unlock()

	if reg != nil {
		reg.CloseTab(abs)
		if saveErr := reg.Save(); saveErr != nil {
			log.Printf("app: failed to save registry on CloseProjectTab: %v", saveErr)
		}
	}
	if mgr != nil {
		mgr.Unwatch(abs)
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// SetActiveTab switches the active project tab.
func (a *App) SetActiveTab(projectDir string) AppState {
	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg != nil {
		reg.SetActiveTab(projectDir)
		if saveErr := reg.Save(); saveErr != nil {
			log.Printf("app: failed to save registry on SetActiveTab: %v", saveErr)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// ReorderTabs persists a new tab ordering.
func (a *App) ReorderTabs(paths []string) AppState {
	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg != nil {
		reg.ReorderTabs(paths)
		if saveErr := reg.Save(); saveErr != nil {
			log.Printf("app: failed to save registry on ReorderTabs: %v", saveErr)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// PickFolder opens a native macOS folder selection dialog.
func (a *App) PickFolder() (string, error) {
	ctx := a.getContext()
	if ctx == nil {
		return "", fmt.Errorf("app context unavailable")
	}
	return wailsruntime.OpenDirectoryDialog(ctx, wailsruntime.OpenDialogOptions{
		Title: "Select Project Folder",
	})
}

// InitProject initializes .kingfisher.yaml in projectDir (ignoring it in .git/info/exclude) and opens its tab.
func (a *App) InitProject(projectDir, name, prefix string, useGitignore bool) (AppState, error) {
	abs, err := filepath.Abs(registry.ExpandHome(projectDir))
	if err != nil {
		return AppState{}, err
	}
	if _, _, err := board.InitProject(abs, name, prefix, useGitignore); err != nil {
		return AppState{}, err
	}
	return a.OpenProjectTab(abs)
}

// SetProjectArt updates the Still Waters artwork identifier in a project's .kingfisher.yaml.
// An empty artID clears the explicit selection so Kingfisher auto-matches the project's artwork.
func (a *App) SetProjectArt(projectPath, artID string) (*board.Board, error) {
	abs := normalizePath(projectPath)
	cleanID := strings.TrimSpace(strings.ToLower(artID))
	if cleanID != "" && !artIDPattern.MatchString(cleanID) {
		return nil, fmt.Errorf("invalid art id %q", artID)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok := a.boards[abs]
	if !ok {
		loaded, _, err := board.Load(abs)
		if err != nil {
			return nil, err
		}
		b = loaded
	}

	prevArt := b.Project.Art
	b.Project.Art = cleanID
	if err := a.saveBoardLocked(abs, b); err != nil {
		b.Project.Art = prevArt
		return nil, err
	}
	return b.Clone(), nil
}

func (a *App) saveBoardLocked(projectPath string, b *board.Board) error {
	hash, err := board.SaveAtomic(projectPath, b)
	if err != nil {
		return err
	}
	if a.watcher != nil {
		a.watcher.RecordSelfWrite(projectPath, hash)
	}
	a.boards[projectPath] = b
	delete(a.errors, projectPath)
	return nil
}
