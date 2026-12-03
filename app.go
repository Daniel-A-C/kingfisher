package main

import (
	"context"
	"log"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Daniel-A-C/kingfisher/internal/board"
	"github.com/Daniel-A-C/kingfisher/internal/ipc"
	"github.com/Daniel-A-C/kingfisher/internal/registry"
	"github.com/Daniel-A-C/kingfisher/internal/watcher"
	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// AppState is the complete snapshot pushed to or requested by the Svelte frontend.
type AppState struct {
	Projects    []registry.ProjectEntry `json:"projects"`
	OpenTabs    []string                `json:"open_tabs"`
	ActiveTab   string                  `json:"active_tab"`
	Boards      map[string]*board.Board `json:"boards"`
	Errors      map[string]string       `json:"errors"`
	Preferences registry.Preferences    `json:"preferences"`
}

// BoardUpdateEvent is emitted over Wails events when a watched .kingfisher.yaml changes.
type BoardUpdateEvent struct {
	Path  string       `json:"path"`
	Board *board.Board `json:"board"`
}

// BoardErrorEvent is emitted when an external edit writes malformed YAML.
type BoardErrorEvent struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// WindowSummonedEvent is emitted whenever Kingfisher is summoned to the foreground
// (e.g. via Raycast, Spotlight, Dock, Cmd+Tab, or kf CLI IPC).
type WindowSummonedEvent struct {
	Source string `json:"source"`
}

// App is the Wails-bound backend controller for Kingfisher.
type App struct {
	ctx       context.Context
	mu        sync.Mutex
	reg       *registry.Registry
	watcher   *watcher.Manager
	ipcServer *ipc.Server
	boards    map[string]*board.Board
	errors    map[string]string
}

// NewApp constructs an App instance.
func NewApp() *App {
	return &App{
		boards: make(map[string]*board.Board),
		errors: make(map[string]string),
	}
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.mu.Unlock()

	regPath, err := registry.DefaultPath()
	var reg *registry.Registry
	if err == nil {
		if r, loadErr := registry.Load(regPath); loadErr == nil {
			reg = r
		} else {
			log.Printf("app: failed to load registry %s: %v", regPath, loadErr)
		}
	} else {
		log.Printf("app: failed to resolve default registry path: %v", err)
	}
	if reg == nil {
		fallbackPath := regPath
		if fallbackPath == "" {
			fallbackPath = "kingfisher-registry.json"
		}
		reg = registry.NewInMemory(fallbackPath)
	}

	// Auto-discover any projects in configured scan directories
	reg.ScanProjects()

	// Load all previously open tabs that still exist
	_, prevTabs, prevActive, _ := reg.Snapshot()
	validTabs := make([]string, 0, len(prevTabs))
	loadedBoards := make(map[string]*board.Board, len(prevTabs))
	loadedHashes := make(map[string]string, len(prevTabs))
	for _, tabPath := range prevTabs {
		if !board.Exists(tabPath) {
			continue
		}
		if b, hash, loadErr := board.Load(tabPath); loadErr == nil {
			loadedBoards[tabPath] = b
			loadedHashes[tabPath] = hash
			validTabs = append(validTabs, tabPath)
		} else {
			log.Printf("app: skipping unreadable tab %s: %v", tabPath, loadErr)
		}
	}

	activeTab := ""
	if len(validTabs) > 0 {
		foundActive := false
		for _, t := range validTabs {
			if t == prevActive {
				foundActive = true
				break
			}
		}
		if foundActive {
			activeTab = prevActive
		} else {
			activeTab = validTabs[0]
		}
	}
	reg.SetOpenTabs(validTabs, activeTab)
	if saveErr := reg.Save(); saveErr != nil {
		log.Printf("app: failed to save registry during startup: %v", saveErr)
	}

	mgr, err := watcher.New(watcher.Callbacks{
		OnUpdate: a.handleExternalBoardUpdate,
		OnError:  a.handleExternalBoardError,
	})
	if err != nil {
		log.Printf("app: failed to start file watcher: %v", err)
	}

	a.mu.Lock()
	a.reg = reg
	a.boards = loadedBoards
	a.watcher = mgr
	a.mu.Unlock()

	if mgr != nil {
		for tabPath, hash := range loadedHashes {
			if watchErr := mgr.Watch(tabPath, hash); watchErr != nil {
				log.Printf("app: failed to watch %s: %v", tabPath, watchErr)
			}
		}
	}

	// Start single-instance Unix socket IPC server for kf CLI
	if srv, ipcErr := ipc.StartServer(ipc.SocketPath(), a.handleIPCMessage); ipcErr == nil {
		a.mu.Lock()
		a.ipcServer = srv
		a.mu.Unlock()
	} else {
		log.Printf("app: failed to start IPC server: %v", ipcErr)
	}

	setSummonCallback(func(source string) {
		a.emitWindowSummoned(source)
	})
	setNativeAppIcon(appIcon)
	hideNativeWindowButtons()
}

func (a *App) domReady(_ context.Context) {
	hideNativeWindowButtons()
	blur := 0.25
	if a.reg != nil {
		blur = a.reg.PreferencesCopy().Blur
	}
	setNativeWindowBlur(blur)
}

func (a *App) getContext() context.Context {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	return ctx
}

func (a *App) emitWindowSummoned(source string) {
	ctx := a.getContext()
	if ctx == nil {
		return
	}
	wailsruntime.EventsEmit(ctx, "window:summoned", WindowSummonedEvent{
		Source: source,
	})
}

func (a *App) shutdown(_ context.Context) {
	a.mu.Lock()
	ipcSrv := a.ipcServer
	mgr := a.watcher
	reg := a.reg
	a.mu.Unlock()

	if ipcSrv != nil {
		if err := ipcSrv.Close(); err != nil {
			log.Printf("app: ipc close error: %v", err)
		}
	}
	if mgr != nil {
		if err := mgr.Close(); err != nil {
			log.Printf("app: watcher close error: %v", err)
		}
	}
	if reg != nil {
		if err := reg.Save(); err != nil {
			log.Printf("app: registry save error on shutdown: %v", err)
		}
	}
}

func (a *App) onSecondInstanceLaunch(secondInstanceData options.SecondInstanceData) {
	a.focusWindow()
	for _, arg := range secondInstanceData.Args {
		if strings.HasPrefix(arg, "kingfisher://") {
			a.handleDeepLink(arg)
			return
		}
	}
}

func (a *App) handleIPCMessage(msg ipc.Message) {
	a.focusWindow()

	var targetPath string
	if msg.Path != "" {
		targetPath = msg.Path
	} else if msg.Slug != "" && a.reg != nil {
		if entry, ok := a.reg.FindBySlugOrPath(msg.Slug); ok {
			targetPath = entry.Path
		}
	}

	if targetPath != "" {
		if _, err := a.OpenProjectTab(targetPath); err == nil {
			if ctx := a.getContext(); ctx != nil {
				wailsruntime.EventsEmit(ctx, "state:changed", a.GetState())
			}
		} else {
			log.Printf("app: IPC open %q failed: %v", targetPath, err)
		}
	}
}

func (a *App) handleDeepLink(rawURL string) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return
	}
	slug := u.Query().Get("project")
	if slug == "" {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) > 0 && parts[0] != "" {
			slug = parts[len(parts)-1]
		}
	}
	if slug != "" {
		a.handleIPCMessage(ipc.Message{Action: "open", Slug: slug})
	}
}

func (a *App) focusWindow() {
	ctx := a.getContext()
	if ctx == nil {
		return
	}
	wailsruntime.Show(ctx)
	wailsruntime.WindowUnminimise(ctx)
	wailsruntime.WindowShow(ctx)
	wailsruntime.WindowSetAlwaysOnTop(ctx, true)
	wailsruntime.WindowSetAlwaysOnTop(ctx, false)
	a.emitWindowSummoned("ipc")
}

func (a *App) handleExternalBoardUpdate(projectDir string, b *board.Board) {
	abs := normalizePath(projectDir)

	a.mu.Lock()
	a.boards[abs] = b
	delete(a.errors, abs)
	reg := a.reg
	cloned := b.Clone()
	a.mu.Unlock()

	if reg != nil {
		reg.RegisterProject(abs, b.Project.Name, b.Project.Prefix)
	}

	if ctx := a.getContext(); ctx != nil {
		wailsruntime.EventsEmit(ctx, "board:updated", BoardUpdateEvent{
			Path:  abs,
			Board: cloned,
		})
	}
}

func (a *App) handleExternalBoardError(projectDir string, errMsg string) {
	abs := normalizePath(projectDir)

	a.mu.Lock()
	a.errors[abs] = errMsg
	a.mu.Unlock()

	if ctx := a.getContext(); ctx != nil {
		wailsruntime.EventsEmit(ctx, "board:error", BoardErrorEvent{
			Path:  abs,
			Error: errMsg,
		})
	}
}

// GetState returns the current AppState snapshot.
func (a *App) GetState() AppState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

func (a *App) snapshotLocked() AppState {
	boardsCopy := make(map[string]*board.Board, len(a.boards))
	for k, v := range a.boards {
		boardsCopy[k] = v.Clone()
	}
	errorsCopy := make(map[string]string, len(a.errors))
	for k, v := range a.errors {
		errorsCopy[k] = v
	}

	var (
		projects  []registry.ProjectEntry
		openTabs  []string
		activeTab string
		prefs     registry.Preferences
	)
	if a.reg != nil {
		projects, openTabs, activeTab, prefs = a.reg.Snapshot()
	} else {
		projects = []registry.ProjectEntry{}
		openTabs = []string{}
		prefs = registry.DefaultPreferences()
	}

	return AppState{
		Projects:    projects,
		OpenTabs:    openTabs,
		ActiveTab:   activeTab,
		Boards:      boardsCopy,
		Errors:      errorsCopy,
		Preferences: prefs,
	}
}

func normalizePath(p string) string {
	expanded := registry.ExpandHome(p)
	if abs, err := filepath.Abs(expanded); err == nil {
		return abs
	}
	return filepath.Clean(expanded)
}

// HideWindow hides Kingfisher in the background for instant Dock / Cmd+Tab / Raycast re-summon.
func (a *App) HideWindow() {
	if ctx := a.getContext(); ctx != nil {
		wailsruntime.Hide(ctx)
	}
}

// MinimizeWindow minimizes the window.
func (a *App) MinimizeWindow() {
	if ctx := a.getContext(); ctx != nil {
		wailsruntime.WindowMinimise(ctx)
	}
}

// ToggleMaximizeWindow maximizes or unmaximizes the window.
func (a *App) ToggleMaximizeWindow() {
	if ctx := a.getContext(); ctx != nil {
		wailsruntime.WindowToggleMaximise(ctx)
	}
}
