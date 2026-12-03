package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/capture"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
)

// CaptureResponse is returned after local LLM (or heuristic) capture creates a task.
type CaptureResponse struct {
	Board  *board.Board `json:"board"`
	Task   board.Task   `json:"task"`
	UsedAI bool         `json:"used_ai"`
	Model  string       `json:"model,omitempty"`
}

// CapturedTicket identifies a single ticket created during project-agnostic batch capture.
type CapturedTicket struct {
	ProjectPath string     `json:"project_path"`
	ProjectName string     `json:"project_name"`
	ProjectSlug string     `json:"project_slug"`
	Task        board.Task `json:"task"`
}

// CaptureBatchResponse is returned after project-agnostic capture creates one or more tickets.
type CaptureBatchResponse struct {
	State   AppState         `json:"state"`
	Tickets []CapturedTicket `json:"tickets"`
	UsedAI  bool             `json:"used_ai"`
	Model   string           `json:"model,omitempty"`
}

// CaptureNoteResponse is returned after saving a general project note via Capture.
type CaptureNoteResponse struct {
	State       AppState   `json:"state"`
	ProjectPath string     `json:"project_path"`
	ProjectName string     `json:"project_name"`
	Note        board.Note `json:"note"`
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1.0 {
		return 1.0
	}
	return v
}

func cleanScanDirs(dirs []string) []string {
	clean := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if s := strings.TrimSpace(d); s != "" {
			clean = append(clean, s)
		}
	}
	return clean
}

// CaptureContext processes freeform user context across all known Kingfisher projects,
// automatically routing each item to the matching project and splitting distinct ideas into
// separate tickets.
func (a *App) CaptureContext(rawContext, activeProjectPath, defaultStatus string) (CaptureBatchResponse, error) {
	rawContext = strings.TrimSpace(rawContext)
	if rawContext == "" {
		return CaptureBatchResponse{}, fmt.Errorf("capture context cannot be empty")
	}

	a.mu.Lock()
	reg := a.reg
	ctx := a.ctx
	loadedBoards := make(map[string]*board.Board, len(a.boards))
	for k, v := range a.boards {
		loadedBoards[k] = v.Clone()
	}
	a.mu.Unlock()

	if reg == nil {
		return CaptureBatchResponse{}, fmt.Errorf("no Kingfisher projects registered yet — open or initialize a folder first")
	}
	projectsCopy, _, _, prefs := reg.Snapshot()
	aiCfg := prefs.AI
	if ctx == nil {
		ctx = context.Background()
	}

	var contexts []capture.ProjectContext
	defaultSlug := ""
	for _, p := range projectsCopy {
		if !board.Exists(p.Path) {
			continue
		}
		var b *board.Board
		if cached, ok := loadedBoards[p.Path]; ok {
			b = cached
		} else if diskBoard, _, err := board.Load(p.Path); err == nil {
			b = diskBoard
		}
		pc := capture.ProjectContext{
			Slug:   p.Slug,
			Name:   p.Name,
			Prefix: p.Prefix,
			Path:   p.Path,
		}
		if b != nil {
			pc.Columns = append([]board.Column(nil), b.Columns...)
			pc.Tags = capture.CollectBoardTags(b, 0)
		}
		contexts = append(contexts, pc)
		if p.Path == activeProjectPath {
			defaultSlug = p.Slug
		}
	}

	if len(contexts) == 0 {
		return CaptureBatchResponse{}, fmt.Errorf("no Kingfisher projects registered yet — open or initialize a folder first")
	}
	if defaultSlug == "" {
		defaultSlug = contexts[0].Slug
	}

	batch := capture.ProcessBatch(ctx, aiCfg, rawContext, contexts, defaultSlug, defaultStatus)

	pathBySlug := make(map[string]capture.ProjectContext, len(contexts))
	for _, c := range contexts {
		pathBySlug[c.Slug] = c
	}

	// Group items by target project path so each board is loaded and atomically saved only once per batch.
	type projectBatch struct {
		target capture.ProjectContext
		items  []capture.Result
	}
	var order []string
	grouped := make(map[string]*projectBatch)
	for _, item := range batch.Items {
		target, ok := pathBySlug[item.ProjectSlug]
		if !ok {
			target = contexts[0]
		}
		grp, exists := grouped[target.Path]
		if !exists {
			grp = &projectBatch{target: target}
			grouped[target.Path] = grp
			order = append(order, target.Path)
		}
		grp.items = append(grp.items, item)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	tickets := make([]CapturedTicket, 0, len(batch.Items))
	for _, targetPath := range order {
		grp := grouped[targetPath]
		b, isOpen := a.boards[targetPath]
		if !isOpen {
			var err error
			b, _, err = board.Load(targetPath)
			if err != nil {
				log.Printf("app: capture skipping unreadable board %s: %v", targetPath, err)
				continue
			}
		}

		addedForProject := make([]CapturedTicket, 0, len(grp.items))
		for _, item := range grp.items {
			task, err := b.AddTaskWithRaw(item.Title, item.Status, item.Priority, item.Description, item.RawInput, item.Tags)
			if err != nil {
				log.Printf("app: capture skipping invalid item %q: %v", item.Title, err)
				continue
			}
			addedForProject = append(addedForProject, CapturedTicket{
				ProjectPath: grp.target.Path,
				ProjectName: grp.target.Name,
				ProjectSlug: grp.target.Slug,
				Task:        task,
			})
		}
		if len(addedForProject) == 0 {
			continue
		}

		hash, err := board.SaveAtomic(targetPath, b)
		if err != nil {
			return CaptureBatchResponse{}, err
		}
		if isOpen {
			if a.watcher != nil {
				a.watcher.RecordSelfWrite(targetPath, hash)
			}
			a.boards[targetPath] = b
			delete(a.errors, targetPath)
		}
		tickets = append(tickets, addedForProject...)
	}

	if len(tickets) == 0 {
		return CaptureBatchResponse{}, fmt.Errorf("failed to file captured items")
	}

	return CaptureBatchResponse{
		State:   a.snapshotLocked(),
		Tickets: tickets,
		UsedAI:  batch.UsedAI,
		Model:   batch.Model,
	}, nil
}

// CaptureTask processes raw freeform context with the configured local small LLM
// (falling back to heuristic parsing when offline) and adds the resulting task to the board.
func (a *App) CaptureTask(projectPath, rawContext, defaultStatus string) (CaptureResponse, error) {
	rawContext = strings.TrimSpace(rawContext)
	if rawContext == "" {
		return CaptureResponse{}, fmt.Errorf("capture context cannot be empty")
	}

	a.mu.Lock()
	b, ok := a.boards[projectPath]
	if !ok {
		a.mu.Unlock()
		return CaptureResponse{}, fmt.Errorf("project not loaded: %s", projectPath)
	}
	boardSnapshot := b.Clone()
	reg := a.reg
	ctx := a.ctx
	a.mu.Unlock()

	aiCfg := capture.DefaultConfig()
	if reg != nil {
		aiCfg = reg.PreferencesCopy().AI
	}
	if ctx == nil {
		ctx = context.Background()
	}

	res := capture.Process(ctx, aiCfg, rawContext, boardSnapshot, defaultStatus)

	a.mu.Lock()
	defer a.mu.Unlock()

	b, ok = a.boards[projectPath]
	if !ok {
		return CaptureResponse{}, fmt.Errorf("project not loaded: %s", projectPath)
	}
	task, err := b.AddTaskWithRaw(res.Title, res.Status, res.Priority, res.Description, res.RawInput, res.Tags)
	if err != nil {
		return CaptureResponse{}, err
	}
	if err := a.saveBoardLocked(projectPath, b); err != nil {
		return CaptureResponse{}, err
	}
	return CaptureResponse{
		Board:  b.Clone(),
		Task:   task,
		UsedAI: res.UsedAI,
		Model:  res.Model,
	}, nil
}

// CaptureNote saves a general long-term note to the active (or mentioned) project board.
func (a *App) CaptureNote(rawContext, activeProjectPath string) (CaptureNoteResponse, error) {
	text := strings.TrimSpace(rawContext)
	if text == "" {
		return CaptureNoteResponse{}, fmt.Errorf("note text cannot be empty")
	}

	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg == nil {
		return CaptureNoteResponse{}, fmt.Errorf("no Kingfisher projects registered yet — open or initialize a folder first")
	}
	projectsCopy, _, _, _ := reg.Snapshot()

	// Resolve target project outside a.mu so board.Exists disk checks don't block other RPCs.
	var target *registry.ProjectEntry
	lowerText := strings.ToLower(text)
	for i := range projectsCopy {
		p := &projectsCopy[i]
		if !board.Exists(p.Path) {
			continue
		}
		if p.Name != "" && strings.Contains(lowerText, strings.ToLower(p.Name)) {
			target = p
			break
		}
	}
	if target == nil && activeProjectPath != "" {
		for i := range projectsCopy {
			p := &projectsCopy[i]
			if p.Path == activeProjectPath && board.Exists(p.Path) {
				target = p
				break
			}
		}
	}
	if target == nil {
		for i := range projectsCopy {
			p := &projectsCopy[i]
			if board.Exists(p.Path) {
				target = p
				break
			}
		}
	}
	if target == nil {
		return CaptureNoteResponse{}, fmt.Errorf("no Kingfisher projects registered yet — open or initialize a folder first")
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	b, isOpen := a.boards[target.Path]
	if !isOpen {
		var err error
		b, _, err = board.Load(target.Path)
		if err != nil {
			return CaptureNoteResponse{}, err
		}
	}

	note, err := b.AddNote(text)
	if err != nil {
		return CaptureNoteResponse{}, err
	}
	hash, err := board.SaveAtomic(target.Path, b)
	if err != nil {
		return CaptureNoteResponse{}, err
	}
	if isOpen {
		if a.watcher != nil {
			a.watcher.RecordSelfWrite(target.Path, hash)
		}
		a.boards[target.Path] = b
		delete(a.errors, target.Path)
	}

	return CaptureNoteResponse{
		State:       a.snapshotLocked(),
		ProjectPath: target.Path,
		ProjectName: target.Name,
		Note:        note,
	}, nil
}

// GetAIStatus probes the configured local LLM endpoint and returns live availability.
func (a *App) GetAIStatus() capture.Status {
	a.mu.Lock()
	reg := a.reg
	ctx := a.ctx
	a.mu.Unlock()

	cfg := capture.DefaultConfig()
	if reg != nil {
		cfg = reg.PreferencesCopy().AI
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return capture.CheckStatus(ctx, cfg)
}

// UpdateAIConfig updates and persists the local LLM configuration.
func (a *App) UpdateAIConfig(cfg capture.Config) registry.Preferences {
	if strings.TrimSpace(cfg.Endpoint) != "" {
		if cleanEndpoint, err := capture.ValidateEndpoint(cfg.Endpoint); err == nil {
			cfg.Endpoint = cleanEndpoint
		} else {
			log.Printf("app: ignoring invalid AI endpoint %q: %v", cfg.Endpoint, err)
			cfg.Endpoint = capture.DefaultConfig().Endpoint
		}
	}

	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg == nil {
		return registry.DefaultPreferences()
	}
	prefs := reg.SetAI(cfg)
	if err := reg.Save(); err != nil {
		log.Printf("app: failed to save registry on UpdateAIConfig: %v", err)
	}
	return prefs
}

// UpdatePreferences persists full accessibility, appearance, scan directory, and AI settings.
func (a *App) UpdatePreferences(prefs registry.Preferences) AppState {
	prefs.Opacity = clampUnit(prefs.Opacity)
	prefs.Blur = clampUnit(prefs.Blur)
	prefs.ScanDirs = cleanScanDirs(prefs.ScanDirs)
	if strings.TrimSpace(prefs.AI.Endpoint) != "" {
		if cleanEndpoint, err := capture.ValidateEndpoint(prefs.AI.Endpoint); err == nil {
			prefs.AI.Endpoint = cleanEndpoint
		} else {
			log.Printf("app: ignoring invalid AI endpoint %q in UpdatePreferences: %v", prefs.AI.Endpoint, err)
			prefs.AI.Endpoint = capture.DefaultConfig().Endpoint
		}
	}

	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg != nil {
		reg.SetPreferences(prefs)
		reg.ScanProjects()
		if err := reg.Save(); err != nil {
			log.Printf("app: failed to save registry on UpdatePreferences: %v", err)
		}
	}
	setNativeWindowBlur(prefs.Blur)

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// SetOpacity saves the user's stained-glass opacity preference (0.0 to 1.0).
func (a *App) SetOpacity(opacity float64) registry.Preferences {
	opacity = clampUnit(opacity)
	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg == nil {
		return registry.DefaultPreferences()
	}
	prefs := reg.SetOpacity(opacity)
	if err := reg.Save(); err != nil {
		log.Printf("app: failed to save registry on SetOpacity: %v", err)
	}
	return prefs
}

// PreviewBlur updates the native macOS behind-window blur radius live during Settings preview.
func (a *App) PreviewBlur(blur float64) {
	setNativeWindowBlur(clampUnit(blur))
}

// UpdateScanDirs saves scan directories and rescans for projects.
func (a *App) UpdateScanDirs(dirs []string) AppState {
	clean := cleanScanDirs(dirs)
	a.mu.Lock()
	reg := a.reg
	a.mu.Unlock()

	if reg != nil {
		reg.SetScanDirs(clean)
		reg.ScanProjects()
		if err := reg.Save(); err != nil {
			log.Printf("app: failed to save registry on UpdateScanDirs: %v", err)
		}
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}
