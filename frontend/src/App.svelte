<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { api, subscribeEvents } from './lib/api';
  import { createBreathWaveController } from './lib/breathWave';
  import { DEFAULT_AI_CONFIG } from './lib/motion';
  import { tapestryRipple } from './lib/tapestryRipple';
  import {
    CORNER_EXPAND_MS,
    CORNER_RETRACT_MS,
    CORNER_REVEAL_ORIGIN,
    prefersReducedMotion,
    runIrisAnimation,
    type CornerOrigin,
  } from './lib/cornerReveal';
  import { matchesBinding, resolveKeybindings } from './lib/keybindings';
  import {
    getAutoMatchedArt,
    getThemeStyleVars,
    resolveStillWatersArt,
  } from './lib/stillWatersCatalog';
  import type {
    AIConfig,
    AppState,
    Note,
    Preferences,
    ProjectOverview,
    Task,
    TaskPatch,
  } from './lib/types';
  import TabBar from './components/TabBar.svelte';
  import BottomCornerControls from './components/BottomCornerControls.svelte';
  import MacWindowControls from './components/MacWindowControls.svelte';
  import TaskField from './components/TaskField.svelte';
  import ChronicleView from './components/ChronicleView.svelte';
  import HomeView from './components/HomeView.svelte';
  import QuickCaptureModal from './components/QuickCaptureModal.svelte';
  import TaskDetailDrawer from './components/TaskDetailDrawer.svelte';
  import ProjectSwitcherModal from './components/ProjectSwitcherModal.svelte';
  import SettingsModal from './components/SettingsModal.svelte';

  let appState = $state<AppState>({
    projects: [],
    open_tabs: [],
    active_tab: '',
    boards: {},
    errors: {},
    preferences: {
      opacity: 0.35,
      blur: 0.25,
      high_contrast: false,
      reduce_motion: false,
      show_header_opacity: false,
      scan_dirs: ['~/Documents/programs'],
      ai: { ...DEFAULT_AI_CONFIG },
    },
  });

  let switcherOpen = $state(false);
  let settingsOpen = $state(false);
  let settingsRecording = $state(false);
  let captureOpen = $state(false);
  let isWindowHidden = $state(false);
  let homeOpen = $state(false);
  let chronicleOpen = $state(false);
  let projectOverviews = $state<ProjectOverview[]>([]);
  let overviewsLoading = $state(false);
  let captureColumn = $state('ready');
  let selectedTaskID = $state<string | null>(null);
  interface UndoEntry {
    projectPath: string;
    taskID: string;
    prevStatus: string;
    prevPinned: boolean;
    label: string;
  }

  let toastMessage = $state<string | null>(null);
  let toastHasUndo = $state(false);
  let toastTimer: number | undefined;
  let chroniclePulse = $state(false);
  let chroniclePulseTimer: number | undefined;
  let birdFlapTick = $state(0);
  let undoStack = $state<UndoEntry[]>([]);
  let shellEl: HTMLElement | null = $state(null);
  const breathWave = createBreathWaveController();

  function triggerOpeningBreath(source: string) {
    breathWave.trigger(shellEl, source, appState.preferences.reduce_motion);
  }

  type ViewMode = 'home' | 'chronicle' | 'tasks' | 'empty';

  interface ViewTransition {
    from: ViewMode;
    to: ViewMode;
    corner: CornerOrigin;
    direction: 'expand' | 'retract';
    id: number;
  }

  interface StagePane {
    mode: ViewMode;
    role: 'active' | 'outgoing-under' | 'outgoing-over';
  }

  let viewTransition = $state<ViewTransition | null>(null);
  const paneEls: Partial<Record<ViewMode, HTMLElement>> = {};
  let arcSweepEl: HTMLElement | null = $state(null);
  let transitionSeq = 0;

  function registerPane(node: HTMLElement, mode: ViewMode) {
    paneEls[mode] = node;
    return {
      destroy() {
        if (paneEls[mode] === node) {
          delete paneEls[mode];
        }
      },
    };
  }

  let activeBoard = $derived(
    appState.active_tab ? appState.boards[appState.active_tab] ?? null : null
  );
  let activeDoneCount = $derived(
    activeBoard ? activeBoard.tasks.filter((t) => t.status === 'done').length : 0
  );
  let showingHome = $derived(homeOpen || (!activeBoard && appState.projects.length > 0));
  let activeArtMeta = $derived(
    activeBoard && !showingHome
      ? resolveStillWatersArt(activeBoard.project.art, activeBoard.project.name)
      : getAutoMatchedArt('kingfisher')
  );
  let themeStyleVars = $derived(getThemeStyleVars(activeArtMeta));
  let currentView = $derived<ViewMode>(
    showingHome ? 'home' : activeBoard ? (chronicleOpen ? 'chronicle' : 'tasks') : 'empty'
  );
  let stagePanes = $derived.by<StagePane[]>(() => {
    const tr = viewTransition;
    if (!tr || tr.from === currentView) {
      return [{ mode: currentView, role: 'active' }];
    }
    const outgoingRole = tr.direction === 'expand' ? 'outgoing-under' : 'outgoing-over';
    return [
      { mode: tr.from, role: outgoingRole },
      { mode: currentView, role: 'active' },
    ];
  });
  let activeError = $derived(
    appState.active_tab ? appState.errors[appState.active_tab] : undefined
  );
  let selectedTask = $derived<Task | null>(
    activeBoard && selectedTaskID
      ? activeBoard.tasks.find((t) => t.id === selectedTaskID) ?? null
      : null
  );

  function showToast(msg: string, withUndo = false) {
    toastMessage = msg;
    toastHasUndo = withUndo;
    if (toastTimer) window.clearTimeout(toastTimer);
    toastTimer = window.setTimeout(() => {
      toastMessage = null;
      toastHasUndo = false;
    }, withUndo ? 6000 : 3400);
  }

  async function handleUndo() {
    if (undoStack.length === 0) return;
    const entry = undoStack[undoStack.length - 1];
    undoStack = undoStack.slice(0, -1);
    try {
      let updated = await api.moveTask(entry.projectPath, entry.taskID, entry.prevStatus, -1);
      if (entry.prevPinned) {
        updated = await api.updateTask(entry.projectPath, entry.taskID, { pinned: true });
      }
      appState = {
        ...appState,
        boards: { ...appState.boards, [entry.projectPath]: updated },
      };
      showToast(`↺ Undid: ${entry.taskID} restored`);
    } catch (err) {
      showToast(`Undo failed: ${err}`);
    }
  }

  function applyOpacityVar(val: number) {
    document.documentElement.style.setProperty('--kf-opacity', String(val));
  }

  let overviewFetchPromise: Promise<void> | null = null;

  function refreshProjectOverviews(): Promise<void> {
    if (overviewFetchPromise) return overviewFetchPromise;
    overviewsLoading = true;
    overviewFetchPromise = api
      .getProjectOverviews()
      .then((list) => {
        projectOverviews = list;
      })
      .catch((err) => {
        showToast(`Could not load project telemetry: ${err}`);
      })
      .finally(() => {
        overviewsLoading = false;
        overviewFetchPromise = null;
      });
    return overviewFetchPromise;
  }

  function clearViewTransition() {
    viewTransition = null;
  }

  function startViewTransition(
    from: ViewMode,
    to: ViewMode,
    corner: CornerOrigin,
    direction: 'expand' | 'retract'
  ) {
    if (from === to) return;
    if (prefersReducedMotion(appState.preferences.reduce_motion)) {
      clearViewTransition();
      return;
    }
    transitionSeq += 1;
    viewTransition = { from, to, corner, direction, id: transitionSeq };
  }

  $effect(() => {
    const tr = viewTransition;
    if (!tr) return;
    const { targetEl, arcEl } = untrack(() => ({
      targetEl: paneEls[tr.direction === 'expand' ? tr.to : tr.from] ?? null,
      arcEl: arcSweepEl,
    }));
    const durationMs = tr.direction === 'expand' ? CORNER_EXPAND_MS : CORNER_RETRACT_MS;
    const trId = tr.id;
    return runIrisAnimation({
      targetEl,
      arcEl,
      direction: tr.direction,
      durationMs,
      onDone: () => {
        if (viewTransition?.id === trId) {
          viewTransition = null;
        }
      },
    });
  });

  async function openHomeMenu() {
    const prev = currentView;
    selectedTaskID = null;
    // On the very first open after startup, wait for the initial telemetry fetch
    // so the corner wipe reveals the populated Home grid rather than a blank spinner.
    if (projectOverviews.length === 0 && appState.projects.length > 0) {
      await refreshProjectOverviews();
    } else {
      refreshProjectOverviews();
    }
    homeOpen = true;
    startViewTransition(prev, 'home', 'tl', 'expand');
  }

  function closeHomeMenu() {
    if (!activeBoard) return;
    const prev = currentView;
    homeOpen = false;
    const next: ViewMode = chronicleOpen ? 'chronicle' : 'tasks';
    startViewTransition(prev, next, 'tl', 'retract');
  }

  function toggleHomeMenu() {
    birdFlapTick += 1;
    if (showingHome && activeBoard) {
      closeHomeMenu();
    } else {
      openHomeMenu();
    }
  }

  function openChronicle() {
    if (!activeBoard) return;
    const prev = currentView;
    homeOpen = false;
    chronicleOpen = true;
    startViewTransition(prev, 'chronicle', 'br', 'expand');
  }

  function closeChronicle() {
    const prev = currentView;
    chronicleOpen = false;
    startViewTransition(prev, 'tasks', 'br', 'retract');
  }

  function toggleChronicle() {
    if (!activeBoard) return;
    if (showingHome || !chronicleOpen) {
      openChronicle();
    } else {
      closeChronicle();
    }
  }

  function pulseChronicleCorner() {
    chroniclePulse = false;
    if (chroniclePulseTimer) window.clearTimeout(chroniclePulseTimer);
    requestAnimationFrame(() => {
      chroniclePulse = true;
      chroniclePulseTimer = window.setTimeout(() => (chroniclePulse = false), 650);
    });
  }

  onMount(() => {
    api
      .getState()
      .then((s) => {
        appState = s;
        applyOpacityVar(s.preferences.opacity);
        if (s.projects.length > 0) {
          // Warm project overviews immediately in background so first Home reveal is instant & populated
          refreshProjectOverviews();
        }
        requestAnimationFrame(() => {
          triggerOpeningBreath('launch');
        });
      })
      .catch((err) => showToast(String(err)));

    const unsub = subscribeEvents({
      onBoardUpdated: ({ path, board }) => {
        const nextErrors = { ...appState.errors };
        delete nextErrors[path];
        appState = {
          ...appState,
          boards: { ...appState.boards, [path]: board },
          errors: nextErrors,
        };
      },
      onBoardError: ({ path, error }) => {
        appState = {
          ...appState,
          errors: { ...appState.errors, [path]: error },
        };
      },
      onStateChanged: (state) => {
        appState = state;
        applyOpacityVar(state.preferences.opacity);
      },
      onWindowSummoned: ({ source }) => {
        isWindowHidden = false;
        triggerOpeningBreath(source);
      },
    });

    const onKeyDown = (e: KeyboardEvent) => {
      const meta = e.metaKey || e.ctrlKey;
      const target = e.target as HTMLElement | null;
      const isTyping =
        target &&
        (target.tagName === 'INPUT' ||
          target.tagName === 'TEXTAREA' ||
          target.tagName === 'SELECT' ||
          target.isContentEditable);

      const keys = resolveKeybindings(appState.preferences.keybindings);

      // When Settings modal is open, let it handle keys (including its own binding while recording)
      if (settingsOpen && (settingsRecording || !matchesBinding(e, keys.settings))) {
        return;
      }

      // Settings & Accessibility (default ⌘,)
      if (matchesBinding(e, keys.settings)) {
        e.preventDefault();
        settingsOpen = !settingsOpen;
        return;
      }

      // Cmd + Z -> Undo last task complete / reopen (when not typing in an input)
      if (
        meta &&
        !e.shiftKey &&
        !e.altKey &&
        e.key.toLowerCase() === 'z' &&
        !isTyping &&
        !switcherOpen &&
        !settingsOpen &&
        !captureOpen &&
        !selectedTaskID
      ) {
        if (undoStack.length > 0) {
          e.preventDefault();
          handleUndo();
        }
        return;
      }

      // Toggle Horta Conservatory Chronicle (default ⌘L)
      if (matchesBinding(e, keys.chronicle)) {
        e.preventDefault();
        toggleChronicle();
        return;
      }

      // Toggle Home Menu (default ⌘0 or ⌘⇧H)
      if (
        matchesBinding(e, keys.home) ||
        (meta && e.shiftKey && !e.altKey && e.key.toLowerCase() === 'h')
      ) {
        e.preventDefault();
        toggleHomeMenu();
        return;
      }

      // Quick Project Switcher (default ⌘K or ⌘T)
      if (
        matchesBinding(e, keys.switcher) ||
        (meta && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 't')
      ) {
        e.preventDefault();
        switcherOpen = true;
        return;
      }

      // Cycle stained-glass opacity presets (default ⌘⇧T)
      if (matchesBinding(e, keys.cycle_opacity)) {
        e.preventDefault();
        const cur = appState.preferences.opacity;
        const next = cur < 0.2 ? 0.55 : cur < 0.7 ? 0.85 : 0.0;
        handleOpacityChange(next);
        return;
      }

      // Project-Agnostic Capture (default ⌘N)
      if (matchesBinding(e, keys.capture)) {
        e.preventDefault();
        if (appState.projects.length > 0) {
          captureColumn = 'ready';
          captureOpen = true;
        } else {
          switcherOpen = true;
        }
        return;
      }

      // Close current tab (default ⌘W)
      if (matchesBinding(e, keys.close_tab)) {
        e.preventDefault();
        if (appState.active_tab) {
          handleCloseTab(appState.active_tab);
        } else {
          api.hideWindow().catch(() => {});
        }
        return;
      }

      // Prev / Next open tab cycling (⌘⇧[ / ⌘⇧] or ⌃Tab / ⌃⇧Tab)
      const isPrevTab =
        (e.metaKey && e.shiftKey && !e.altKey && (e.key === '[' || e.key === '{')) ||
        (e.ctrlKey && e.shiftKey && !e.metaKey && !e.altKey && e.key === 'Tab');
      const isNextTab =
        (e.metaKey && e.shiftKey && !e.altKey && (e.key === ']' || e.key === '}')) ||
        (e.ctrlKey && !e.shiftKey && !e.metaKey && !e.altKey && e.key === 'Tab');
      if (isPrevTab || isNextTab) {
        const tabs = appState.open_tabs;
        if (tabs.length > 1) {
          e.preventDefault();
          const curIdx = tabs.indexOf(appState.active_tab);
          const delta = isPrevTab ? -1 : 1;
          const nextIdx = curIdx < 0 ? 0 : (curIdx + delta + tabs.length) % tabs.length;
          handleSelectTab(tabs[nextIdx]);
        }
        return;
      }

      // Cmd + 1..9 browser-style tab jumping
      if (meta && !e.shiftKey && !e.altKey && e.key >= '1' && e.key <= '9') {
        e.preventDefault();
        const tabs = appState.open_tabs;
        if (tabs.length === 0) return;
        const num = parseInt(e.key, 10);
        const idx = num === 9 ? tabs.length - 1 : num - 1;
        if (idx >= 0 && idx < tabs.length) {
          handleSelectTab(tabs[idx]);
        }
        return;
      }

      // Single-key shortcuts when not typing and no modal open
      if (
        !meta &&
        !isTyping &&
        !switcherOpen &&
        !settingsOpen &&
        !captureOpen &&
        !selectedTaskID
      ) {
        if (e.key === 'n' && appState.projects.length > 0) {
          e.preventDefault();
          captureColumn = 'ready';
          captureOpen = true;
          return;
        }
        if (e.key === 'h') {
          e.preventDefault();
          toggleHomeMenu();
          return;
        }
        if (e.key === 'Escape') {
          e.preventDefault();
          if (chronicleOpen && !showingHome) {
            closeChronicle();
          } else if (homeOpen && activeBoard) {
            closeHomeMenu();
          } else {
            api.hideWindow().catch(() => {});
          }
        }
      }
    };

    const onVisibilityChange = () => {
      isWindowHidden = document.hidden;
    };
    isWindowHidden = document.hidden;
    document.addEventListener('visibilitychange', onVisibilityChange);

    window.addEventListener('keydown', onKeyDown);
    return () => {
      unsub();
      breathWave.cleanup();
      clearViewTransition();
      if (toastTimer) window.clearTimeout(toastTimer);
      if (chroniclePulseTimer) window.clearTimeout(chroniclePulseTimer);
      document.removeEventListener('visibilitychange', onVisibilityChange);
      window.removeEventListener('keydown', onKeyDown);
    };
  });

  async function handleSelectTab(path: string) {
    try {
      clearViewTransition();
      selectedTaskID = null;
      homeOpen = false;
      chronicleOpen = false;
      appState = await api.setActiveTab(path);
    } catch (err) {
      showToast(`Could not switch tab: ${err}`);
    }
  }

  async function handleOpenProject(path: string) {
    try {
      clearViewTransition();
      selectedTaskID = null;
      homeOpen = false;
      chronicleOpen = false;
      appState = await api.openProjectTab(path);
    } catch (err) {
      showToast(`Could not open project: ${err}`);
    }
  }

  async function handleCloseTab(path: string) {
    try {
      selectedTaskID = null;
      appState = await api.closeProjectTab(path);
      if (!appState.active_tab && appState.projects.length > 0) {
        refreshProjectOverviews();
      }
    } catch (err) {
      showToast(`Could not close tab: ${err}`);
    }
  }

  async function handleInitFolder() {
    try {
      const dir = await api.pickFolder();
      if (!dir) return;
      homeOpen = false;
      appState = await api.initProject(dir, '', '', false);
      showToast('Project ready (.kingfisher.yaml ignored via .git/info/exclude)');
    } catch (err) {
      showToast(`Init failed: ${err}`);
    }
  }

  async function handleRescan() {
    try {
      appState = await api.scanProjects();
      showToast(`Found ${appState.projects.length} Kingfisher project(s)`);
      if (showingHome) {
        await refreshProjectOverviews();
      }
    } catch (err) {
      showToast(`Project scan failed: ${err}`);
    }
  }

  async function handleOpacityChange(value: number) {
    applyOpacityVar(value);
    appState = {
      ...appState,
      preferences: { ...appState.preferences, opacity: value },
    };
    try {
      await api.setOpacity(value);
    } catch (err) {
      showToast(`Could not save opacity: ${err}`);
    }
  }

  function handleLivePreviewPrefs(partial: Partial<Preferences>) {
    if (partial.opacity !== undefined) {
      applyOpacityVar(partial.opacity);
    }
    if (partial.blur !== undefined) {
      api.previewBlur(partial.blur).catch(() => {});
    }
    appState = {
      ...appState,
      preferences: { ...appState.preferences, ...partial },
    };
  }

  async function handleSavePreferences(prefs: Preferences) {
    try {
      applyOpacityVar(prefs.opacity);
      appState = await api.updatePreferences(prefs);
      showToast('✦ Preferences saved');
    } catch (err) {
      showToast(`Failed to save preferences: ${err}`);
    }
  }

  async function handleSelectProjectArt(artID: string) {
    const targetPath = appState.active_tab;
    if (!targetPath) return;
    try {
      const updated = await api.setProjectArt(targetPath, artID);
      appState = {
        ...appState,
        boards: { ...appState.boards, [targetPath]: updated },
      };
    } catch (err) {
      showToast(`Could not save Still Waters artwork: ${err}`);
    }
  }

  async function handleCaptureTask(rawContext: string, defaultStatus: string) {
    try {
      const res = await api.captureContext(rawContext, appState.active_tab, defaultStatus);
      appState = res.state;
      if (showingHome) {
        refreshProjectOverviews();
      }
      const engine = res.used_ai ? res.model || 'local AI' : 'heuristic fallback';
      if (res.tickets.length === 1) {
        const t = res.tickets[0];
        showToast(`✦ ${t.task.id} → ${t.project_name} / ${t.task.status} (${engine})`);
      } else {
        const summary = res.tickets.map((t) => `${t.task.id} (${t.project_name})`).join(', ');
        showToast(`✦ Filed ${res.tickets.length} tickets: ${summary}`);
      }
    } catch (err) {
      showToast(`Capture failed: ${err}`);
    }
  }

  async function handleCaptureNote(rawContext: string) {
    try {
      const res = await api.captureNote(rawContext, appState.active_tab);
      appState = res.state;
      showToast(`❧ Note saved to ${res.project_name}`);
    } catch (err) {
      showToast(`Note capture failed: ${err}`);
    }
  }

  async function handleUpdateNote(noteID: string, text: string) {
    if (!appState.active_tab) return;
    try {
      const updated = await api.updateNote(appState.active_tab, noteID, text);
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
    } catch (err) {
      showToast(`Failed to update note: ${err}`);
    }
  }

  async function handleDeleteNote(noteID: string) {
    if (!appState.active_tab) return;
    try {
      const updated = await api.deleteNote(appState.active_tab, noteID);
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
      showToast('Note removed');
    } catch (err) {
      showToast(`Failed to delete note: ${err}`);
    }
  }

  async function handlePromoteNote(note: Note) {
    if (!appState.active_tab) return;
    try {
      const res = await api.captureContext(note.text, appState.active_tab, 'ready');
      appState = res.state;
      const updated = await api.deleteNote(appState.active_tab, note.id);
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
      showToast('✦ Promoted note into a Kingfisher task');
    } catch (err) {
      showToast(`Failed to promote note: ${err}`);
    }
  }

  async function handleSaveAIConfig(cfg: AIConfig) {
    try {
      const prefs = await api.updateAIConfig(cfg);
      appState = { ...appState, preferences: prefs };
    } catch (err) {
      showToast(`Failed to save AI settings: ${err}`);
    }
  }

  async function handleSaveTask(taskID: string, patch: TaskPatch) {
    if (!appState.active_tab) return;
    try {
      const updated = await api.updateTask(appState.active_tab, taskID, patch);
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
    } catch (err) {
      showToast(`Failed to update task: ${err}`);
    }
  }

  async function handleMoveTask(
    taskID: string,
    targetStatus: string,
    targetIndex: number,
    projectPath = appState.active_tab
  ): Promise<boolean> {
    if (!projectPath) return false;
    try {
      const updated = await api.moveTask(projectPath, taskID, targetStatus, targetIndex);
      appState = {
        ...appState,
        boards: { ...appState.boards, [projectPath]: updated },
      };
      return true;
    } catch (err) {
      showToast(`Failed to move task: ${err}`);
      return false;
    }
  }

  async function handleTogglePin(taskID: string) {
    if (!appState.active_tab) return;
    try {
      const updated = await api.togglePinTask(appState.active_tab, taskID);
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
    } catch (err) {
      showToast(`Failed to pin task: ${err}`);
    }
  }

  async function handleCompleteTask(taskID: string, targetProjectPath?: string) {
    const projectPath = targetProjectPath || appState.active_tab;
    const targetBoard = projectPath ? appState.boards[projectPath] : null;
    if (!projectPath || !targetBoard) return;
    const prev = targetBoard.tasks.find((t) => t.id === taskID);
    const ok = await handleMoveTask(taskID, 'done', -1, projectPath);
    if (!ok) return;
    if (prev) {
      undoStack = [
        ...undoStack.slice(-19),
        {
          projectPath,
          taskID,
          prevStatus: prev.status,
          prevPinned: Boolean(prev.pinned),
          label: `Land ${taskID}`,
        },
      ];
    }
    pulseChronicleCorner();
    showToast(`❧ ${taskID} landed in the Conservatory Chronicle`, true);
  }

  async function handleReopenTask(taskID: string) {
    if (!appState.active_tab || !activeBoard) return;
    const prev = activeBoard.tasks.find((t) => t.id === taskID);
    const projectPath = appState.active_tab;
    const ok = await handleMoveTask(taskID, 'ready', -1, projectPath);
    if (!ok) return;
    if (prev) {
      undoStack = [
        ...undoStack.slice(-19),
        {
          projectPath,
          taskID,
          prevStatus: prev.status,
          prevPinned: Boolean(prev.pinned),
          label: `Reopen ${taskID}`,
        },
      ];
    }
    showToast(`✦ ${taskID} returned to Open Tasks`, true);
  }

  async function handleDeleteTask(taskID: string) {
    if (!appState.active_tab) return;
    try {
      const updated = await api.deleteTask(appState.active_tab, taskID);
      selectedTaskID = null;
      appState = {
        ...appState,
        boards: { ...appState.boards, [appState.active_tab]: updated },
      };
    } catch (err) {
      showToast(`Failed to delete task: ${err}`);
    }
  }
</script>

<main
  bind:this={shellEl}
  class="kf-shell"
  style={themeStyleVars}
  class:high-contrast={appState.preferences.high_contrast}
  class:reduce-motion={appState.preferences.reduce_motion}
  class:fully-transparent={appState.preferences.opacity <= 0.001}
  class:kf-paused={isWindowHidden}
>
  <!-- Horta Whiplash & Mucha Celestial Stained-Glass Backdrop Tapestry -->
  <svg
    class="kf-tapestry"
    viewBox="0 0 1400 900"
    preserveAspectRatio="xMidYMid slice"
    aria-hidden="true"
    use:tapestryRipple
  >
    <defs>
      <radialGradient id="kfTapestryHalo" cx="50%" cy="46%" r="48%">
        <stop offset="0%" stop-color={activeArtMeta.theme.secondary} stop-opacity="0.24" />
        <stop offset="45%" stop-color="rgba(220, 162, 72, 0.1)" />
        <stop offset="78%" stop-color={activeArtMeta.theme.primaryDeep} stop-opacity="0.11" />
        <stop offset="100%" stop-color="transparent" />
      </radialGradient>
      <radialGradient id="kfTapestryProxGrad" cx="50%" cy="50%" r="50%">
        <stop offset="0%" stop-color="#ffffff" stop-opacity="0.72" />
        <stop offset="48%" stop-color="#ffffff" stop-opacity="0.28" />
        <stop offset="100%" stop-color="#ffffff" stop-opacity="0" />
      </radialGradient>
      <radialGradient id="kfTapestryRingGrad" cx="50%" cy="50%" r="50%">
        <stop offset="0%" stop-color="#ffffff" stop-opacity="0" />
        <stop offset="56%" stop-color="#ffffff" stop-opacity="0" />
        <stop offset="76%" stop-color="#ffffff" stop-opacity="0.52" />
        <stop offset="86%" stop-color="#ffffff" stop-opacity="0.95" />
        <stop offset="94%" stop-color="#ffffff" stop-opacity="0.34" />
        <stop offset="100%" stop-color="#ffffff" stop-opacity="0" />
      </radialGradient>
      <mask id="kfTapestryRippleMask" maskUnits="userSpaceOnUse" x="0" y="0" width="1400" height="900">
        <rect x="0" y="0" width="1400" height="900" fill="#000000" />
        <circle
          id="kfTapestryProxCircle"
          cx="700"
          cy="450"
          r="210"
          fill="url(#kfTapestryProxGrad)"
          opacity="0"
        />
        <circle class="kf-tapestry-ring-circle" cx="700" cy="450" r="22" fill="url(#kfTapestryRingGrad)" opacity="0" />
        <circle class="kf-tapestry-ring-circle" cx="700" cy="450" r="22" fill="url(#kfTapestryRingGrad)" opacity="0" />
        <circle class="kf-tapestry-ring-circle" cx="700" cy="450" r="22" fill="url(#kfTapestryRingGrad)" opacity="0" />
        <circle class="kf-tapestry-ring-circle" cx="700" cy="450" r="22" fill="url(#kfTapestryRingGrad)" opacity="0" />
      </mask>
    </defs>
    <!-- Central Mucha zodiacal watermark ring -->
    <circle cx="700" cy="430" r="340" fill="url(#kfTapestryHalo)" />
    <circle cx="700" cy="430" r="320" fill="none" stroke="rgba(246, 211, 136, 0.16)" stroke-width="1.4" />
    <circle cx="700" cy="430" r="292" fill="none" stroke="rgba(220, 162, 72, 0.12)" stroke-width="1" stroke-dasharray="6 8" />
    <circle cx="700" cy="430" r="248" fill="none" stroke={activeArtMeta.theme.primary} stroke-opacity="0.13" stroke-width="1" />
    <!-- Sweeping Horta whiplash mural tendrils -->
    <path
      d="M-20 760 C 180 620, 260 440, 420 490 C 560 530, 510 740, 700 680 C 890 620, 840 430, 1010 470 C 1170 510, 1240 660, 1420 590"
      fill="none"
      stroke="rgba(220, 162, 72, 0.14)"
      stroke-width="2.2"
    />
    <path
      d="M-20 260 C 200 180, 310 340, 480 230 C 620 140, 780 140, 920 230 C 1090 340, 1200 180, 1420 260"
      fill="none"
      stroke={activeArtMeta.theme.primary}
      stroke-opacity="0.14"
      stroke-width="1.6"
    />
    <!-- Subtle mouse-reactive luminous ripple layer masked strictly onto the filigree lines -->
    <g mask="url(#kfTapestryRippleMask)">
      <circle cx="700" cy="430" r="320" fill="none" stroke="rgba(255, 238, 182, 0.56)" stroke-width="2.1" />
      <circle cx="700" cy="430" r="292" fill="none" stroke="rgba(246, 211, 136, 0.48)" stroke-width="1.6" stroke-dasharray="6 8" />
      <circle cx="700" cy="430" r="248" fill="none" stroke={activeArtMeta.theme.primary} stroke-opacity="0.46" stroke-width="1.6" />
      <path
        d="M-20 760 C 180 620, 260 440, 420 490 C 560 530, 510 740, 700 680 C 890 620, 840 430, 1010 470 C 1170 510, 1240 660, 1420 590"
        fill="none"
        stroke="rgba(255, 234, 174, 0.54)"
        stroke-width="3"
      />
      <path
        d="M-20 260 C 200 180, 310 340, 480 230 C 620 140, 780 140, 920 230 C 1090 340, 1200 180, 1420 260"
        fill="none"
        stroke={activeArtMeta.theme.primary}
        stroke-opacity="0.48"
        stroke-width="2.2"
      />
    </g>
  </svg>

  <!-- Inside-Out Radial Stained-Glass Breathing Wave (Origin & Outer Edge Shimmer) -->
  <div class="kf-breath-wave" aria-hidden="true"></div>
  <div class="kf-edge-breath" aria-hidden="true"></div>

  <!-- Bottom-Left Settings & Bottom-Right Chronicle Interactive Art Nouveau Corner Medallions -->
  <BottomCornerControls
    {settingsOpen}
    chronicleOpen={Boolean(activeBoard && !showingHome && chronicleOpen)}
    hasActiveBoard={Boolean(activeBoard)}
    doneCount={activeDoneCount}
    {chroniclePulse}
    keybindings={appState.preferences.keybindings}
    onToggleSettings={() => (settingsOpen = !settingsOpen)}
    onToggleChronicle={toggleChronicle}
  />

  <!-- Vertical side vine rails -->
  {#each ['left', 'right'] as side}
    <svg class="kf-side-rail {side}" viewBox="0 0 12 400" preserveAspectRatio="none" aria-hidden="true">
      <path
        d="M5 0 C10 50, 1 100, 6 150 C11 200, 1 250, 6 300 C10 350, 2 380, 5 400"
        fill="none"
        stroke="rgba(220, 162, 72, 0.55)"
        stroke-width="1.1"
      />
      <circle cx="6" cy="200" r="2.2" fill={activeArtMeta.theme.primary} />
    </svg>
  {/each}

  <MacWindowControls
    onHide={() => void api.hideWindow().catch(() => {})}
    onMinimize={() => void api.minimizeWindow().catch(() => {})}
    onMaximize={() => void api.toggleMaximizeWindow().catch(() => {})}
  />

  <TabBar
    openTabs={appState.open_tabs}
    activeTab={appState.active_tab}
    homeActive={showingHome}
    {birdFlapTick}
    boards={appState.boards}
    keybindings={appState.preferences.keybindings}
    onToggleHome={toggleHomeMenu}
    onSelectTab={handleSelectTab}
    onCloseTab={handleCloseTab}
    onOpenSwitcher={() => (switcherOpen = true)}
    onQuickCapture={() => {
      captureColumn = 'ready';
      captureOpen = true;
    }}
  />

  {#snippet renderView(mode: ViewMode)}
    {#if mode === 'home'}
      <HomeView
        overviews={projectOverviews}
        loading={overviewsLoading}
        onOpenProject={handleOpenProject}
        onInitFolder={handleInitFolder}
        onRefresh={handleRescan}
      />
    {:else if mode === 'chronicle' && activeBoard}
      <ChronicleView
        board={activeBoard}
        projectPath={appState.active_tab}
        onBack={closeChronicle}
        onSelectTask={(t) => (selectedTaskID = t.id)}
        onReopenTask={handleReopenTask}
      />
    {:else if mode === 'tasks' && activeBoard}
      <TaskField
        board={activeBoard}
        projectPath={appState.active_tab}
        parseError={activeError}
        themeMotif={activeArtMeta.theme.motifGlyph}
        onSelectTask={(t) => (selectedTaskID = t.id)}
        onTogglePin={handleTogglePin}
        onCompleteTask={handleCompleteTask}
        onOpenChronicle={openChronicle}
        onQuickCapture={() => {
          captureColumn = 'ready';
          captureOpen = true;
        }}
        onUpdateNote={handleUpdateNote}
        onDeleteNote={handleDeleteNote}
        onPromoteNote={handlePromoteNote}
        onSelectArt={handleSelectProjectArt}
      />
    {:else}
      <section class="empty-aviary">
        <div class="aviary-arch">
          <span class="aviary-glyph">✦</span>
          <h1 class="aviary-title">Kingfisher</h1>
          <p class="aviary-subtitle">
            Single-file, gitignored project boards synced live with your coding agents.
          </p>
          <div class="aviary-buttons">
            <button type="button" class="kf-btn kf-btn-primary" onclick={handleInitFolder}>
              ✦ Open or Initialize a Project Folder
            </button>
            {#if appState.projects.length > 0}
              <button type="button" class="kf-btn" onclick={() => (switcherOpen = true)}>
                Browse {appState.projects.length} Discovered Project{appState.projects.length === 1 ? '' : 's'}
                <span class="kf-kbd">⌘K</span>
              </button>
            {/if}
          </div>
        </div>
      </section>
    {/if}
  {/snippet}

  <div class="kf-view-stage">
    <!-- Keyed by mode so outgoing views stay mounted in place while transitioning out
         (preserving state & scroll position and never re-triggering mount animations) -->
    {#each stagePanes as pane (pane.mode)}
      {@const isExpanding = pane.role === 'active' && viewTransition?.direction === 'expand'}
      {@const isRetracting = pane.role === 'outgoing-over' && viewTransition?.direction === 'retract'}
      {@const revealOrigin =
        (isExpanding || isRetracting) && viewTransition
          ? CORNER_REVEAL_ORIGIN[viewTransition.corner]
          : undefined}
      <div
        use:registerPane={pane.mode}
        class="kf-view-pane"
        class:kf-view-active={pane.role === 'active'}
        class:kf-view-outgoing-under={pane.role === 'outgoing-under'}
        class:kf-view-outgoing-over={pane.role === 'outgoing-over'}
        class:is-expanding={isExpanding}
        class:is-retracting={isRetracting}
        style:--kf-reveal-origin={revealOrigin}
        aria-hidden={pane.role !== 'active' ? 'true' : undefined}
      >
        {@render renderView(pane.mode)}
      </div>
    {/each}

    <!-- Subtle gilded leading-edge arc sweep -->
    {#if viewTransition}
      {#key viewTransition.id}
        <div
          bind:this={arcSweepEl}
          class="kf-corner-arc-sweep"
          class:is-expanding={viewTransition.direction === 'expand'}
          class:is-retracting={viewTransition.direction === 'retract'}
          style:--kf-reveal-origin={CORNER_REVEAL_ORIGIN[viewTransition.corner]}
          aria-hidden="true"
        ></div>
      {/key}
    {/if}
  </div>

  {#if toastMessage}
    <div class="kf-toast" role="status">
      <span>{toastMessage}</span>
      {#if toastHasUndo && undoStack.length > 0}
        <button type="button" class="toast-undo-btn" onclick={handleUndo}>
          ↺ Undo <span class="kf-kbd">⌘Z</span>
        </button>
      {/if}
    </div>
  {/if}

  <QuickCaptureModal
    open={captureOpen}
    reduceMotion={appState.preferences.reduce_motion}
    defaultStatus={captureColumn}
    projectName={activeBoard?.project.name ?? ''}
    projectCount={appState.projects.length}
    aiConfig={appState.preferences.ai}
    onClose={() => (captureOpen = false)}
    onCapture={handleCaptureTask}
    onCaptureNote={handleCaptureNote}
    onSaveAIConfig={handleSaveAIConfig}
  />

  <TaskDetailDrawer
    task={selectedTask}
    columns={activeBoard?.columns ?? []}
    onClose={() => (selectedTaskID = null)}
    onSave={handleSaveTask}
    onDelete={handleDeleteTask}
  />

  <ProjectSwitcherModal
    open={switcherOpen}
    projects={appState.projects}
    openTabs={appState.open_tabs}
    onClose={() => (switcherOpen = false)}
    onSelectProject={handleOpenProject}
    onInitFolder={handleInitFolder}
    onRescan={handleRescan}
  />

  <SettingsModal
    open={settingsOpen}
    preferences={appState.preferences}
    activeProjectName={activeBoard?.project.name ?? ''}
    activeProjectArt={activeBoard?.project.art ?? ''}
    onClose={() => (settingsOpen = false)}
    onLivePreview={handleLivePreviewPrefs}
    onSave={handleSavePreferences}
    onSelectProjectArt={handleSelectProjectArt}
    onRecordingChange={(recording) => (settingsRecording = recording)}
  />
</main>

<style>
  .empty-aviary {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .aviary-arch {
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 12px;
    max-width: 460px;
    padding: 44px 38px;
    border-radius: 170px 170px 26px 26px;
    border: 2px solid var(--kf-lead-gold-bright);
    background: linear-gradient(
      180deg,
      rgba(16, 46, 48, calc(var(--kf-opacity) * 0.88 + 0.18)) 0%,
      rgba(7, 21, 21, calc(var(--kf-opacity) * 0.85 + 0.14)) 100%
    );
    box-shadow:
      0 22px 54px rgba(0, 0, 0, 0.42),
      inset 0 0 0 4px rgba(220, 162, 72, 0.14),
      inset 0 1px 0 rgba(246, 211, 136, 0.42);
  }

  .aviary-glyph {
    font-size: 30px;
    color: var(--kf-cerulean);
  }

  .aviary-title {
    margin: 0;
    font-family: var(--font-display);
    font-size: 34px;
    letter-spacing: 0.16em;
    color: var(--kf-ochre);
    font-weight: 600;
  }

  .aviary-subtitle {
    margin: 0;
    font-size: 13.5px;
    line-height: 1.55;
    color: var(--kf-ivory-soft);
  }

  .aviary-buttons {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-top: 8px;
    width: 100%;
  }

  .kf-toast {
    position: fixed;
    bottom: 22px;
    left: 50%;
    transform: translateX(-50%);
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 8px 18px;
    border-radius: 999px;
    border: 1.5px solid var(--kf-cerulean);
    background: rgba(9, 28, 30, 0.94);
    color: var(--kf-ivory);
    font-size: 12.5px;
    box-shadow:
      0 10px 30px rgba(0, 0, 0, 0.55),
      0 0 14px rgba(70, 217, 236, 0.22);
    z-index: 100;
  }

  .toast-undo-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 3px 10px;
    border-radius: 999px;
    border: 1px solid var(--kf-lead-gold-bright);
    background: rgba(220, 162, 72, 0.2);
    color: var(--kf-ochre);
    font-family: var(--font-mono);
    font-size: 11px;
    cursor: pointer;
    transition: background 140ms ease, border-color 140ms ease, color 140ms ease;
  }

  .toast-undo-btn:hover {
    background: rgba(70, 217, 236, 0.26);
    border-color: var(--kf-cerulean);
    color: #ffffff;
  }
</style>
