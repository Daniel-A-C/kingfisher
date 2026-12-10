import type {
  AIConfig,
  AIStatus,
  AppState,
  Board,
  BoardErrorEvent,
  BoardUpdateEvent,
  CaptureBatchResponse,
  CaptureNoteResponse,
  ChronicleData,
  CommitDetail,
  Preferences,
  ProjectOverview,
  TaskPatch,
  WindowSummonedEvent,
} from './types';

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetState(): Promise<AppState>;
          ScanProjects(): Promise<AppState>;
          GetProjectOverviews(): Promise<ProjectOverview[]>;
          GetProjectChronicle(projectPath: string, limit: number): Promise<ChronicleData>;
          GetCommitDetail(projectPath: string, hash: string): Promise<CommitDetail>;
          OpenProjectTab(path: string): Promise<AppState>;
          CloseProjectTab(path: string): Promise<AppState>;
          SetActiveTab(path: string): Promise<AppState>;
          PickFolder(): Promise<string>;
          InitProject(
            dir: string,
            name: string,
            prefix: string,
            useGitignore: boolean
          ): Promise<AppState>;
          SetProjectArt(projectPath: string, artID: string): Promise<Board>;
          CaptureContext(
            rawContext: string,
            activeProjectPath: string,
            defaultStatus: string
          ): Promise<CaptureBatchResponse>;
          CaptureNote(
            rawContext: string,
            activeProjectPath: string
          ): Promise<CaptureNoteResponse>;
          GetAIStatus(): Promise<AIStatus>;
          UpdateAIConfig(cfg: AIConfig): Promise<Preferences>;
          UpdateTask(
            projectPath: string,
            taskID: string,
            patch: TaskPatch
          ): Promise<Board>;
          MoveTask(
            projectPath: string,
            taskID: string,
            targetStatus: string,
            targetIndex: number
          ): Promise<Board>;
          TogglePinTask(projectPath: string, taskID: string): Promise<Board>;
          DeleteTask(projectPath: string, taskID: string): Promise<Board>;
          UpdateNote(projectPath: string, noteID: string, text: string): Promise<Board>;
          DeleteNote(projectPath: string, noteID: string): Promise<Board>;
          SetOpacity(opacity: number): Promise<Preferences>;
          PreviewBlur(blur: number): Promise<void>;
          UpdatePreferences(prefs: Preferences): Promise<AppState>;
          HideWindow(): Promise<void>;
          MinimizeWindow(): Promise<void>;
          ToggleMaximizeWindow(): Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void;
    };
  }
}

function backend() {
  const app = window.go?.main?.App;
  if (!app) {
    throw new Error('Kingfisher Wails backend is not attached');
  }
  return app;
}

export const api = {
  getState: () => backend().GetState(),
  scanProjects: () => backend().ScanProjects(),
  getProjectOverviews: () => backend().GetProjectOverviews(),
  getProjectChronicle: (projectPath: string, limit = 180) =>
    backend().GetProjectChronicle(projectPath, limit),
  getCommitDetail: (projectPath: string, hash: string) =>
    backend().GetCommitDetail(projectPath, hash),
  openProjectTab: (path: string) => backend().OpenProjectTab(path),
  closeProjectTab: (path: string) => backend().CloseProjectTab(path),
  setActiveTab: (path: string) => backend().SetActiveTab(path),
  pickFolder: () => backend().PickFolder(),
  initProject: (dir: string, name: string, prefix: string, useGitignore: boolean) =>
    backend().InitProject(dir, name, prefix, useGitignore),
  setProjectArt: (projectPath: string, artID: string) =>
    backend().SetProjectArt(projectPath, artID),
  captureContext: (rawContext: string, activeProjectPath: string, defaultStatus: string) =>
    backend().CaptureContext(rawContext, activeProjectPath, defaultStatus),
  captureNote: (rawContext: string, activeProjectPath: string) =>
    backend().CaptureNote(rawContext, activeProjectPath),
  getAIStatus: () => backend().GetAIStatus(),
  updateAIConfig: (cfg: AIConfig) => backend().UpdateAIConfig(cfg),
  updateTask: (projectPath: string, taskID: string, patch: TaskPatch) =>
    backend().UpdateTask(projectPath, taskID, patch),
  moveTask: (
    projectPath: string,
    taskID: string,
    targetStatus: string,
    targetIndex: number
  ) => backend().MoveTask(projectPath, taskID, targetStatus, targetIndex),
  togglePinTask: (projectPath: string, taskID: string) =>
    backend().TogglePinTask(projectPath, taskID),
  deleteTask: (projectPath: string, taskID: string) =>
    backend().DeleteTask(projectPath, taskID),
  updateNote: (projectPath: string, noteID: string, text: string) =>
    backend().UpdateNote(projectPath, noteID, text),
  deleteNote: (projectPath: string, noteID: string) =>
    backend().DeleteNote(projectPath, noteID),
  setOpacity: (opacity: number) => backend().SetOpacity(opacity),
  previewBlur: (blur: number) => backend().PreviewBlur(blur),
  updatePreferences: (prefs: Preferences) => backend().UpdatePreferences(prefs),
  hideWindow: () => backend().HideWindow(),
  minimizeWindow: () => backend().MinimizeWindow(),
  toggleMaximizeWindow: () => backend().ToggleMaximizeWindow(),
};

export function subscribeEvents(handlers: {
  onBoardUpdated: (ev: BoardUpdateEvent) => void;
  onBoardError: (ev: BoardErrorEvent) => void;
  onStateChanged: (state: AppState) => void;
  onWindowSummoned?: (ev: WindowSummonedEvent) => void;
}): () => void {
  const rt = window.runtime;
  if (!rt) return () => {};

  const unsubs = [
    rt.EventsOn('board:updated', (ev) => handlers.onBoardUpdated(ev as BoardUpdateEvent)),
    rt.EventsOn('board:error', (ev) => handlers.onBoardError(ev as BoardErrorEvent)),
    rt.EventsOn('state:changed', (state) => handlers.onStateChanged(state as AppState)),
    rt.EventsOn('window:summoned', (ev) =>
      handlers.onWindowSummoned?.(ev as WindowSummonedEvent)
    ),
  ];
  return () => unsubs.forEach((u) => u && u());
}
