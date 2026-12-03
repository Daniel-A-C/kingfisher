package projectinfo

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
)

func TestCollectGitStatsAndMakeup(t *testing.T) {
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Tester",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Tester",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	run("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() { println(\"hello kingfisher\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "App.svelte"), []byte("<script>let x = 1;</script><h1>Hi</h1>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(`{"lockfileVersion": 3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "Initial Kingfisher commit")

	// Add an untracked file to test dirty detection
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}

	stats := CollectGitStats(context.Background(), dir)
	if !stats.IsGitRepo {
		t.Fatalf("expected IsGitRepo=true")
	}
	if stats.Branch != "main" {
		t.Fatalf("expected branch main, got %q", stats.Branch)
	}
	if stats.CommitCount != 1 {
		t.Fatalf("expected 1 commit, got %d", stats.CommitCount)
	}
	if stats.DirtyCount != 1 {
		t.Fatalf("expected 1 dirty file, got %d", stats.DirtyCount)
	}
	if stats.LastCommitMsg != "Initial Kingfisher commit" {
		t.Fatalf("unexpected last commit msg: %q", stats.LastCommitMsg)
	}
	if stats.TrackedFiles != 3 {
		t.Fatalf("expected 3 tracked files, got %d", stats.TrackedFiles)
	}
	if stats.TotalBytes == 0 {
		t.Fatalf("expected non-zero TotalBytes")
	}
	if stats.TotalLines != 3 {
		t.Fatalf("expected 3 total lines of code (2 Go + 1 Svelte, lockfile excluded), got %d", stats.TotalLines)
	}
	if len(stats.Languages) != 2 {
		t.Fatalf("expected 2 languages (Go + Svelte, lockfile excluded), got %+v", stats.Languages)
	}
	if stats.Languages[0].Name != "Go" || stats.Languages[1].Name != "Svelte" {
		t.Fatalf("unexpected language order: %+v", stats.Languages)
	}
	if stats.Languages[0].Lines != 2 || stats.Languages[1].Lines != 1 {
		t.Fatalf("unexpected per-language line counts: %+v", stats.Languages)
	}

	commits := CollectGitCommits(context.Background(), dir, 20)
	if len(commits) != 1 {
		t.Fatalf("expected 1 git commit, got %d", len(commits))
	}
	if commits[0].Subject != "Initial Kingfisher commit" || commits[0].Author != "Tester" || commits[0].ShortHash == "" || commits[0].Date == "" {
		t.Fatalf("unexpected commit entry: %+v", commits[0])
	}
}

func TestCollectGitStatsNonRepo(t *testing.T) {
	dir := t.TempDir()
	stats := CollectGitStats(context.Background(), dir)
	if stats.IsGitRepo {
		t.Fatalf("expected IsGitRepo=false for plain temp dir")
	}
}

func TestCollectAllAndBoardSummary(t *testing.T) {
	dir := t.TempDir()
	b, _, err := board.InitProject(dir, "Atlas", "ATL", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddTask("Low ready task", "ready", "low", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddTask("High ready task", "ready", "high", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddTask("Active work", "active", "medium", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddTask("Finished work", "done", "critical", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := board.SaveAtomic(dir, b); err != nil {
		t.Fatal(err)
	}

	overviews := CollectAll(
		context.Background(),
		[]registry.ProjectEntry{{Slug: "atlas", Name: "Atlas", Prefix: "ATL", Path: dir}},
		[]string{dir},
		dir,
		map[string]*board.Board{dir: b},
	)
	if len(overviews) != 1 {
		t.Fatalf("expected 1 overview, got %d", len(overviews))
	}
	ov := overviews[0]
	if !ov.IsOpen || !ov.IsActive {
		t.Fatalf("expected IsOpen & IsActive true")
	}
	if ov.Tasks.Total != 4 || ov.Tasks.Ready != 2 || ov.Tasks.Active != 1 || ov.Tasks.Done != 1 {
		t.Fatalf("unexpected task summary: %+v", ov.Tasks)
	}
	if ov.Tasks.HighPriorityOpen != 1 {
		t.Fatalf("expected 1 high-priority open task, got %d", ov.Tasks.HighPriorityOpen)
	}
	if ov.Tasks.NextTaskTitle != "High ready task" {
		t.Fatalf("expected next task 'High ready task', got %q", ov.Tasks.NextTaskTitle)
	}
}

func TestCollectChronicleDataAndCommitDetail(t *testing.T) {
	dir := t.TempDir()

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Alice",
			"GIT_AUTHOR_EMAIL=alice@example.com",
			"GIT_COMMITTER_NAME=Alice",
			"GIT_COMMITTER_EMAIL=alice@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	run("init", "-b", "main")
	run("remote", "add", "origin", "https://token@github.com/example/kingfisher.git")

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "Initial genesis commit")

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {\n\tprintln(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Kingfisher\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", ".")
	run("commit", "-m", "feat: KNG-12 add greeting", "-m", "Detailed body line for KNG-12.")
	run("tag", "v0.1.0")

	// Dirty file for Present / Growing Tip
	if err := os.WriteFile(filepath.Join(dir, "draft.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}

	chron := CollectChronicleData(context.Background(), dir, 50)
	if !chron.Stats.IsGitRepo {
		t.Fatalf("expected IsGitRepo=true")
	}
	if chron.RemoteURL != "https://github.com/example/kingfisher.git" {
		t.Fatalf("expected sanitized remote URL, got %q", chron.RemoteURL)
	}
	if chron.RootCommit == nil || chron.RootCommit.Subject != "Initial genesis commit" {
		t.Fatalf("unexpected RootCommit: %+v", chron.RootCommit)
	}
	if len(chron.Commits) != 2 {
		t.Fatalf("expected 2 commits, got %d", len(chron.Commits))
	}
	latest := chron.Commits[0]
	if latest.Subject != "feat: KNG-12 add greeting" {
		t.Fatalf("unexpected latest commit subject: %q", latest.Subject)
	}
	if len(latest.Tags) != 1 || latest.Tags[0] != "v0.1.0" {
		t.Fatalf("expected tag v0.1.0, got %+v", latest.Tags)
	}
	if latest.FilesChanged != 2 || latest.Insertions == 0 {
		t.Fatalf("expected non-zero shortstat on latest commit, got %+v", latest)
	}
	if len(chron.Contributors) != 1 || chron.Contributors[0].Name != "Alice" || chron.Contributors[0].Commits != 2 {
		t.Fatalf("unexpected contributors: %+v", chron.Contributors)
	}
	if len(chron.DirtyFiles) != 1 {
		t.Fatalf("expected 1 dirty file, got %+v", chron.DirtyFiles)
	}

	detail := CollectCommitDetail(context.Background(), dir, latest.Hash)
	if detail.ShortHash != latest.ShortHash {
		t.Fatalf("expected ShortHash %q, got %q", latest.ShortHash, detail.ShortHash)
	}
	if detail.Body != "Detailed body line for KNG-12." {
		t.Fatalf("unexpected commit body: %q", detail.Body)
	}
	if len(detail.Files) != 2 {
		t.Fatalf("expected 2 changed files in detail, got %+v", detail.Files)
	}
	if detail.TotalInsertions == 0 {
		t.Fatalf("expected non-zero TotalInsertions")
	}

	// Non-git directory fallback
	nonGit := t.TempDir()
	emptyChron := CollectChronicleData(context.Background(), nonGit, 50)
	if emptyChron.Stats.IsGitRepo || emptyChron.RootCommit != nil || len(emptyChron.Commits) != 0 {
		t.Fatalf("expected empty chronicle for non-git dir, got %+v", emptyChron)
	}
}

func TestSecuritySanitizationAndSymlinkSkip(t *testing.T) {
	// Strict commit hash validation rejects non-hex rev syntax
	if detail := CollectCommitDetail(context.Background(), t.TempDir(), "HEAD~1"); detail.Hash != "" {
		t.Fatalf("expected non-hex rev syntax to be rejected, got %+v", detail)
	}
	if detail := CollectCommitDetail(context.Background(), t.TempDir(), "--all"); detail.Hash != "" {
		t.Fatalf("expected flag-like hash to be rejected, got %+v", detail)
	}

	// Remote URL credential stripping
	if got := sanitizeRemoteURL("https://user:secret@github.com/org/repo.git"); got != "https://github.com/org/repo.git" {
		t.Fatalf("expected credentials stripped, got %q", got)
	}
	if got := sanitizeRemoteURL("ssh://token@git.example.com/org/repo.git"); got != "ssh://git.example.com/org/repo.git" {
		t.Fatalf("expected ssh credentials stripped, got %q", got)
	}

	// computeFileMakeup skips symlinks pointing outside repo
	outsideDir := t.TempDir()
	secretFile := filepath.Join(outsideDir, "secret.go")
	if err := os.WriteFile(secretFile, []byte("package secret\nfunc s() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repoDir := t.TempDir()
	if err := os.Symlink(secretFile, filepath.Join(repoDir, "link.go")); err != nil {
		t.Fatal(err)
	}
	tracked, _, totalLines, langs := computeFileMakeup(repoDir, [][]byte{[]byte("link.go")})
	if tracked != 0 || totalLines != 0 || len(langs) != 0 {
		t.Fatalf("expected symlink to be skipped, got tracked=%d lines=%d langs=%+v", tracked, totalLines, langs)
	}
}
