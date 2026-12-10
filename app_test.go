package main

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/capture"
	"github.com/Daniel-A-C/kingfisher/internal/ipc"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
)

func newTestApp(t *testing.T) (*App, string) {
	t.Helper()
	cfgDir := t.TempDir()
	reg, err := registry.Load(filepath.Join(cfgDir, "registry.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Disable AI network probes in unit tests so heuristic fallback runs deterministically
	ai := capture.DefaultConfig()
	ai.Enabled = false
	reg.SetAI(ai)

	app := NewApp()
	app.reg = reg
	return app, cfgDir
}

func TestAppTabsTasksNotesAndValidation(t *testing.T) {
	app, _ := newTestApp(t)
	projDir := t.TempDir()

	state, err := app.InitProject(projDir, "Kingfisher", "KNG", false)
	if err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}
	if len(state.OpenTabs) != 1 || state.ActiveTab != projDir {
		t.Fatalf("unexpected tabs after InitProject: %+v", state)
	}

	// Empty title must fail without poisoning subsequent saves
	if _, err := app.CreateTask(projDir, "   ", "ready", "high", "", nil); err == nil {
		t.Fatalf("expected error for empty task title")
	}

	b, err := app.CreateTask(projDir, "Harden IPC socket", "ready", "high", "Use 0600 perms", []string{"security"})
	if err != nil {
		t.Fatalf("CreateTask failed after rejected empty title: %v", err)
	}
	if len(b.Tasks) != 1 || b.Tasks[0].ID != "KNG-1" {
		t.Fatalf("unexpected tasks: %+v", b.Tasks)
	}

	// Mutating returned board clone must not affect internal App state
	b.Tasks[0].Title = "MUTATED EXTERNALLY"
	snap := app.GetState()
	if snap.Boards[projDir].Tasks[0].Title != "Harden IPC socket" {
		t.Fatalf("expected GetState board to be isolated from caller mutations")
	}

	// Note CRUD
	if _, err := app.AddNote(projDir, "   "); err == nil {
		t.Fatalf("expected error for empty note")
	}
	b, err = app.AddNote(projDir, "Remember to run make install")
	if err != nil || len(b.Notes) != 1 {
		t.Fatalf("AddNote failed: %v (notes=%+v)", err, b.Notes)
	}

	// CloseProjectTab with relative/uncleaned path should normalize and remove from a.boards
	state = app.CloseProjectTab(projDir + "/.")
	if len(state.OpenTabs) != 0 || len(state.Boards) != 0 {
		t.Fatalf("expected tab & board closed after CloseProjectTab, got tabs=%v boards=%d", state.OpenTabs, len(state.Boards))
	}
}

func TestAppCaptureNoteDoesNotLeakClosedBoard(t *testing.T) {
	app, _ := newTestApp(t)
	projA := t.TempDir()
	projB := t.TempDir()

	if _, err := app.InitProject(projA, "Alpha", "ALP", false); err != nil {
		t.Fatal(err)
	}
	if _, err := app.InitProject(projB, "Beta", "BET", false); err != nil {
		t.Fatal(err)
	}
	// Close Beta so only Alpha is open
	app.CloseProjectTab(projB)

	resp, err := app.CaptureNote("Beta: keep blur smooth on Sonoma", projA)
	if err != nil {
		t.Fatalf("CaptureNote failed: %v", err)
	}
	if resp.ProjectPath != projB {
		t.Fatalf("expected note routed to Beta (%s), got %s", projB, resp.ProjectPath)
	}
	if _, leaked := resp.State.Boards[projB]; leaked {
		t.Fatalf("closed board %s should not leak into AppState.Boards", projB)
	}

	// Verify persisted on disk
	loaded, _, err := board.Load(projB)
	if err != nil || len(loaded.Notes) != 1 {
		t.Fatalf("expected 1 persisted note on disk for Beta, got %+v (err=%v)", loaded, err)
	}
}

func TestAppCaptureContextBatchAndIPC(t *testing.T) {
	app, _ := newTestApp(t)
	projA := t.TempDir()
	projB := t.TempDir()

	if _, err := app.InitProject(projA, "Alpha", "ALP", false); err != nil {
		t.Fatal(err)
	}
	if _, err := app.InitProject(projB, "Beta", "BET", false); err != nil {
		t.Fatal(err)
	}
	app.CloseProjectTab(projB)

	res, err := app.CaptureContext("- Alpha: first task\n- Alpha: second task\n- Beta: third task", projA, "ready")
	if err != nil {
		t.Fatalf("CaptureContext failed: %v", err)
	}
	if len(res.Tickets) != 3 {
		t.Fatalf("expected 3 tickets, got %d", len(res.Tickets))
	}

	// IPC message by slug should open Beta tab
	app.handleIPCMessage(ipc.Message{Action: "open", Slug: "beta"})
	state := app.GetState()
	if state.ActiveTab != projB {
		t.Fatalf("expected IPC open to activate Beta (%s), got %s", projB, state.ActiveTab)
	}
}

func TestAppConcurrentReadsAndWritesRace(t *testing.T) {
	app, _ := newTestApp(t)
	projDir := t.TempDir()
	if _, err := app.InitProject(projDir, "RaceTest", "RAC", false); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	wg.Add(3)

	// Writer goroutine
	go func() {
		defer wg.Done()
		for i := 0; i < 8; i++ {
			_, _ = app.CreateTask(projDir, "Concurrent task", "ready", "medium", "", []string{"race"})
		}
	}()

	// Reader goroutine (GetState snapshots)
	go func() {
		defer wg.Done()
		for i := 0; i < 12; i++ {
			snap := app.GetState()
			if b, ok := snap.Boards[projDir]; ok {
				for _, task := range b.Tasks {
					_ = task.ID
					_ = len(task.Tags)
				}
			}
		}
	}()

	// Overview + Scan goroutine
	go func() {
		defer wg.Done()
		for i := 0; i < 4; i++ {
			_ = app.GetProjectOverviews()
			_ = app.ScanProjects()
		}
	}()

	wg.Wait()
}

func TestAppSetProjectArt(t *testing.T) {
	app, _ := newTestApp(t)
	projDir := t.TempDir()

	if _, err := app.InitProject(projDir, "Corvidae", "CRV", false); err != nil {
		t.Fatalf("InitProject failed: %v", err)
	}

	// Invalid art ID should be rejected without mutating board
	if _, err := app.SetProjectArt(projDir, "bad id!!"); err == nil {
		t.Fatalf("expected error for invalid art ID")
	}

	// Set valid art ID
	updated, err := app.SetProjectArt(projDir, "corvidae")
	if err != nil {
		t.Fatalf("SetProjectArt failed: %v", err)
	}
	if updated.Project.Art != "corvidae" {
		t.Fatalf("expected art %q, got %q", "corvidae", updated.Project.Art)
	}

	// Verify persisted to disk
	loaded, _, err := board.Load(projDir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Project.Art != "corvidae" {
		t.Fatalf("expected persisted art %q, got %q", "corvidae", loaded.Project.Art)
	}

	// Clear back to auto
	cleared, err := app.SetProjectArt(projDir, "")
	if err != nil {
		t.Fatalf("SetProjectArt clear failed: %v", err)
	}
	if cleared.Project.Art != "" {
		t.Fatalf("expected empty art after clear, got %q", cleared.Project.Art)
	}
}
