package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDerivePrefix(t *testing.T) {
	cases := map[string]string{
		"Corvidae":        "CRV",
		"Rookery":         "RKR",
		"Kingfisher":      "KNG",
		"my-cool-app":     "MCA",
		"MusicVisualizer": "MV",
		"BIS":             "BIS",
	}
	for input, want := range cases {
		if got := DerivePrefix(input); got != want {
			t.Errorf("DerivePrefix(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestInitAndGitExclude(t *testing.T) {
	dir := t.TempDir()
	// Simulate a git repository
	if err := os.MkdirAll(filepath.Join(dir, ".git", "info"), 0o755); err != nil {
		t.Fatal(err)
	}

	b, ignoredPath, err := InitProject(dir, "Corvidae", "CRV", false)
	if err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}
	if b.Project.Name != "Corvidae" || b.Project.Prefix != "CRV" || len(b.Columns) != 4 {
		t.Fatalf("unexpected board: %+v", b)
	}
	if !strings.HasSuffix(ignoredPath, filepath.Join(".git", "info", "exclude")) {
		t.Fatalf("expected .git/info/exclude, got %s", ignoredPath)
	}

	// Ensure .gitignore was NOT created
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("expected .gitignore to remain untouched")
	}

	// Idempotency check
	if _, err := EnsureIgnored(dir, false); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(ignoredPath)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(content), BoardFilename); count != 1 {
		t.Fatalf("expected %s once in exclude file, got %d", BoardFilename, count)
	}
}

func TestCRUDAndAtomicRoundTrip(t *testing.T) {
	dir := t.TempDir()
	b, _, err := InitProject(dir, "Kingfisher", "KF", true)
	if err != nil {
		t.Fatal(err)
	}

	t1, err := b.AddTask("Low priority item", "ready", "low", "desc 1", []string{"ux"})
	if err != nil {
		t.Fatal(err)
	}
	t2, err := b.AddTask("Critical dive", "ready", "critical", "desc 2", []string{"core", "cli"})
	if err != nil {
		t.Fatal(err)
	}
	if t1.ID != "KF-1" || t2.ID != "KF-2" {
		t.Fatalf("unexpected IDs: %s, %s", t1.ID, t2.ID)
	}

	next, ok := b.NextReadyTask()
	if !ok || next.ID != "KF-2" {
		t.Fatalf("expected KF-2 as next ready task, got %+v (ok=%v)", next, ok)
	}

	moved, err := b.MoveTask("KF-2", "active", 0, "Started work on core parser")
	if err != nil {
		t.Fatal(err)
	}
	if moved.Status != "active" || moved.AgentNotes != "Started work on core parser" {
		t.Fatalf("unexpected moved task: %+v", moved)
	}

	hash1, err := SaveAtomic(dir, b)
	if err != nil {
		t.Fatal(err)
	}

	loaded, hash2, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 != hash2 {
		t.Fatalf("hash mismatch: %s != %s", hash1, hash2)
	}
	if len(loaded.Tasks) != 2 || loaded.Project.NextID != 3 {
		t.Fatalf("unexpected loaded board: %+v", loaded)
	}
}

func TestPinnedPriorityAndCompletion(t *testing.T) {
	dir := t.TempDir()
	b, _, err := InitProject(dir, "Kingfisher", "KF", false)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := b.AddTask("Low task to pin", "backlog", "low", "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := b.AddTask("High unpinned task", "ready", "high", "", nil); err != nil {
		t.Fatal(err)
	}

	// Pinning KF-1 should make it the #1 next task for coding agents even though KF-2 is higher priority.
	pinned, err := b.TogglePin("KF-1")
	if err != nil || !pinned.Pinned {
		t.Fatalf("expected KF-1 pinned, got %+v (err=%v)", pinned, err)
	}
	next, ok := b.NextReadyTask()
	if !ok || next.ID != "KF-1" {
		t.Fatalf("expected pinned KF-1 as NextReadyTask, got %+v", next)
	}

	// Moving KF-1 to done should automatically unpin it and stamp CompletedAt.
	doneTask, err := b.MoveTask("KF-1", "done", -1, "Landed cleanly")
	if err != nil {
		t.Fatal(err)
	}
	if doneTask.Pinned {
		t.Fatalf("expected done task to be unpinned")
	}
	if doneTask.CompletedAt == "" {
		t.Fatalf("expected CompletedAt timestamp on done task")
	}
}

func TestNotesCRUDAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	b, _, err := InitProject(dir, "Kingfisher", "KF", false)
	if err != nil {
		t.Fatal(err)
	}

	n1, err := b.AddNote("Improve Art Nouveau ornamentation over time")
	if err != nil {
		t.Fatal(err)
	}
	n2, err := b.AddNote("Keep animations smooth on macOS WKWebView")
	if err != nil {
		t.Fatal(err)
	}
	if n1.ID != "note-1" || n2.ID != "note-2" {
		t.Fatalf("unexpected note IDs: %+v, %+v", n1, n2)
	}

	updated, err := b.UpdateNote(n1.ID, "Continuously refine Art Nouveau stained-glass aesthetics")
	if err != nil || updated.Text != "Continuously refine Art Nouveau stained-glass aesthetics" {
		t.Fatalf("unexpected updated note: %+v (err=%v)", updated, err)
	}

	if err := b.DeleteNote(n2.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := SaveAtomic(dir, b); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Notes) != 1 || loaded.Notes[0].ID != "note-1" || loaded.Notes[0].Text != updated.Text {
		t.Fatalf("unexpected round-tripped notes: %+v", loaded.Notes)
	}
}

func TestValidationCloneAndMoveReordering(t *testing.T) {
	b := &Board{
		Project: ProjectMeta{Name: "Test", Prefix: "TST", NextID: 1},
		Columns: DefaultColumns(),
	}

	if _, err := b.AddTask("   ", "ready", "medium", "", nil); err == nil {
		t.Fatalf("expected error for empty task title")
	}
	if len(b.Tasks) != 0 || b.Project.NextID != 1 {
		t.Fatalf("failed AddTask must not mutate board state")
	}
	if _, err := b.AddNote("  "); err == nil {
		t.Fatalf("expected error for empty note text")
	}

	// Adding directly to "done" should stamp CompletedAt
	doneTask, err := b.AddTask("Already finished", "done", "low", "", []string{"ship"})
	if err != nil {
		t.Fatal(err)
	}
	if doneTask.CompletedAt == "" {
		t.Fatalf("expected CompletedAt when adding directly to done")
	}

	t1, _ := b.AddTask("First", "ready", "medium", "", []string{"a"})
	t2, _ := b.AddTask("Second", "ready", "medium", "", []string{"b"})
	t3, _ := b.AddTask("Third", "ready", "medium", "", []string{"c"})

	// Reorder t3 to index 0 within ready
	if _, err := b.MoveTask(t3.ID, "ready", 0, ""); err != nil {
		t.Fatal(err)
	}
	var readyOrder []string
	for _, tk := range b.Tasks {
		if tk.Status == "ready" {
			readyOrder = append(readyOrder, tk.ID)
		}
	}
	if len(readyOrder) != 3 || readyOrder[0] != t3.ID || readyOrder[1] != t1.ID || readyOrder[2] != t2.ID {
		t.Fatalf("unexpected ready order after MoveTask: %v", readyOrder)
	}

	// Deep Clone independence
	cp := b.Clone()
	cp.Tasks[0].Title = "Changed"
	cp.Tasks[0].Tags[0] = "mutated"
	if b.Tasks[0].Title == "Changed" || b.Tasks[0].Tags[0] == "mutated" {
		t.Fatalf("Clone must not share mutable slices with original")
	}

	// Empty columns guard
	noCols := &Board{Project: ProjectMeta{Name: "NoCols", Prefix: "NC", NextID: 1}}
	if _, err := noCols.AddTask("Task", "ready", "low", "", nil); err == nil {
		t.Fatalf("expected error when board has no columns")
	}
}

func TestProjectArtRoundTrip(t *testing.T) {
	dir := t.TempDir()
	b, _, err := InitProject(dir, "Owl", "OWL", false)
	if err != nil {
		t.Fatal(err)
	}
	if b.Project.Art != "" {
		t.Fatalf("expected empty initial art, got %q", b.Project.Art)
	}

	b.Project.Art = "luna-moth"
	if _, err := SaveAtomic(dir, b); err != nil {
		t.Fatal(err)
	}
	loaded, _, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Project.Art != "luna-moth" {
		t.Fatalf("expected art %q after round-trip, got %q", "luna-moth", loaded.Project.Art)
	}

	// Clearing art omits it cleanly
	loaded.Project.Art = ""
	if _, err := SaveAtomic(dir, loaded); err != nil {
		t.Fatal(err)
	}
	reloaded, _, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Project.Art != "" {
		t.Fatalf("expected empty art after clear, got %q", reloaded.Project.Art)
	}
}
