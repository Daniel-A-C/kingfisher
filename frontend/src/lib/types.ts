export interface ProjectMeta {
  name: string;
  prefix: string;
  next_id: number;
}

export interface Column {
  id: string;
  name: string;
}

export type Priority = 'low' | 'medium' | 'high' | 'critical';

export interface Task {
  id: string;
  title: string;
  status: string;
  priority: Priority;
  pinned?: boolean;
  tags: string[];
  created: string;
  updated: string;
  completed_at?: string;
  description: string;
  raw_input?: string;
  agent_notes: string;
}

export interface Note {
  id: string;
  text: string;
  created: string;
  updated: string;
}

export interface Board {
  project: ProjectMeta;
  columns: Column[];
  tasks: Task[];
  notes?: Note[];
}

export interface TaskPatch {
  title?: string;
  status?: string;
  priority?: Priority;
  pinned?: boolean;
  tags?: string[];
  has_tags?: boolean;
  description?: string;
  raw_input?: string;
  agent_notes?: string;
}

export interface ProjectEntry {
  slug: string;
  name: string;
  prefix: string;
  path: string;
  last_opened: string;
  pinned: boolean;
}

export interface AIConfig {
  enabled: boolean;
  provider: string;
  endpoint: string;
  model: string;
  timeout_seconds?: number;
}

export interface AIStatus {
  available: boolean;
  provider: string;
  model: string;
  endpoint: string;
  models: string[];
  message: string;
}

export interface CaptureResponse {
  board: Board;
  task: Task;
  used_ai: boolean;
  model?: string;
}

export interface CapturedTicket {
  project_path: string;
  project_name: string;
  project_slug: string;
  task: Task;
}

export interface CaptureBatchResponse {
  state: AppState;
  tickets: CapturedTicket[];
  used_ai: boolean;
  model?: string;
}

export interface CaptureNoteResponse {
  state: AppState;
  project_path: string;
  project_name: string;
  note: Note;
}

export interface Preferences {
  opacity: number;
  blur: number;
  high_contrast: boolean;
  reduce_motion: boolean;
  show_header_opacity?: boolean;
  scan_dirs: string[];
  keybindings?: Record<string, string>;
  ai: AIConfig;
}

export interface AppState {
  projects: ProjectEntry[];
  open_tabs: string[];
  active_tab: string;
  boards: Record<string, Board>;
  errors: Record<string, string>;
  preferences: Preferences;
}

export interface BoardUpdateEvent {
  path: string;
  board: Board;
}

export interface BoardErrorEvent {
  path: string;
  error: string;
}

export interface WindowSummonedEvent {
  source: 'raycast' | 'spotlight' | 'ipc' | 'activate' | string;
}

export interface LanguageStat {
  name: string;
  color: string;
  bytes: number;
  lines: number;
  files: number;
  percent: number;
}

export interface GitStats {
  is_git_repo: boolean;
  branch: string;
  dirty_count: number;
  commit_count: number;
  last_commit_at: string;
  last_commit_msg: string;
  tracked_files: number;
  total_bytes: number;
  total_lines: number;
  languages: LanguageStat[];
}

export interface GitCommit {
  hash: string;
  short_hash: string;
  subject: string;
  author: string;
  date: string;
  files_changed?: number;
  insertions?: number;
  deletions?: number;
  tags?: string[];
  is_merge?: boolean;
}

export interface ContributorStat {
  name: string;
  commits: number;
}

export interface ChronicleData {
  stats: GitStats;
  remote_url?: string;
  root_commit?: GitCommit;
  commits: GitCommit[];
  contributors: ContributorStat[];
  dirty_files: string[];
}

export interface CommitFileStat {
  path: string;
  insertions: number;
  deletions: number;
  binary?: boolean;
}

export interface CommitDetail {
  hash: string;
  short_hash: string;
  date: string;
  author: string;
  author_email?: string;
  subject: string;
  body?: string;
  files: CommitFileStat[];
  total_insertions: number;
  total_deletions: number;
}

export interface TaskSummary {
  total: number;
  backlog: number;
  ready: number;
  active: number;
  done: number;
  high_priority_open: number;
  next_task_id?: string;
  next_task_title?: string;
}

export interface ProjectOverview {
  slug: string;
  name: string;
  prefix: string;
  path: string;
  last_opened: string;
  is_open: boolean;
  is_active: boolean;
  tasks: TaskSummary;
  git: GitStats;
}
