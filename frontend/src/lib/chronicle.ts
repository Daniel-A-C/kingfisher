import type { GitCommit, Task } from './types';

export interface ChronicleDayCluster {
  dateKey: string; // YYYY-MM-DD
  label: string; // e.g. Nov 27
  fullLabel: string; // e.g. November 27, 2026
  monthKey: string; // YYYY-MM
  monthLabel: string; // e.g. Nov 2026
  tasks: Task[];
  commits: GitCommit[];
  tags: string[];
}

export interface TaskCommitLinks {
  taskToCommits: Map<string, GitCommit[]>;
  commitToTasks: Map<string, Task[]>;
}

export interface ChroniclePulseStats {
  currentStreak: number;
  longestStreak: number;
  peakDay: { dateKey: string; label: string; count: number } | null;
  repoAgeLabel: string;
  activeDays: number;
}

export function isoDayKey(raw: string): string {
  const parsed = Date.parse(raw);
  if (!Number.isNaN(parsed)) {
    const d = new Date(parsed);
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
  }
  return raw.slice(0, 10) || 'Undated';
}

export function formatDayLabels(dateKey: string): {
  short: string;
  full: string;
  monthKey: string;
  monthLabel: string;
} {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(dateKey)) {
    return { short: dateKey, full: dateKey, monthKey: '', monthLabel: '' };
  }
  const [y, m, d] = dateKey.split('-').map(Number);
  const dt = new Date(y, m - 1, d);
  return {
    short: dt.toLocaleDateString(undefined, { month: 'short', day: 'numeric' }),
    full: dt.toLocaleDateString(undefined, { month: 'long', day: 'numeric', year: 'numeric' }),
    monthKey: `${y}-${String(m).padStart(2, '0')}`,
    monthLabel: dt.toLocaleDateString(undefined, { month: 'short', year: 'numeric' }),
  };
}

export function formatCommitTime(iso: string): string {
  const parsed = Date.parse(iso);
  if (Number.isNaN(parsed)) return '';
  return new Date(parsed).toLocaleTimeString(undefined, {
    hour: 'numeric',
    minute: '2-digit',
  });
}

export function formatRepoAge(rootDateISO?: string): string {
  if (!rootDateISO) return '';
  const ts = Date.parse(rootDateISO);
  if (Number.isNaN(ts)) return '';
  const diffDays = Math.max(0, Math.floor((Date.now() - ts) / (1000 * 60 * 60 * 24)));
  if (diffDays === 0) return 'Created today';
  if (diffDays === 1) return '1 day old';
  if (diffDays < 30) return `${diffDays} days old`;
  const months = Math.floor(diffDays / 30);
  if (months < 12) return `${months} month${months === 1 ? '' : 's'} old`;
  const years = Math.floor(diffDays / 365);
  const remMonths = Math.floor((diffDays % 365) / 30);
  return remMonths > 0
    ? `${years}y ${remMonths}m old`
    : `${years} year${years === 1 ? '' : 's'} old`;
}

export function cleanRemoteURL(remote?: string): string {
  if (!remote) return '';
  let s = remote.trim();
  // git@github.com:user/repo.git -> github.com/user/repo
  const sshMatch = s.match(/^[^@]+@([^:]+):(.+)$/);
  if (sshMatch) {
    s = `${sshMatch[1]}/${sshMatch[2]}`;
  } else {
    s = s.replace(/^https?:\/\//, '');
  }
  return s.replace(/\.git$/, '');
}

export function commitLeafSize(commit: GitCommit): number {
  const churn = (commit.insertions ?? 0) + (commit.deletions ?? 0);
  if (churn >= 400) return 10.5;
  if (churn >= 120) return 9.2;
  if (churn >= 30) return 8.2;
  return 7.2;
}

export function buildTaskCommitLinks(
  tasks: Task[],
  commits: GitCommit[],
  projectPrefix: string
): TaskCommitLinks {
  const taskToCommits = new Map<string, GitCommit[]>();
  const commitToTasks = new Map<string, Task[]>();

  const taskByUpperID = new Map<string, Task>();
  for (const t of tasks) {
    taskByUpperID.set(t.id.toUpperCase(), t);
  }

  const escapedPrefix = projectPrefix.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const pattern = escapedPrefix
    ? new RegExp(`\\b(${escapedPrefix}-\\d+|[A-Z]{2,8}-\\d+)\\b`, 'gi')
    : /\b([A-Z]{2,8}-\d+)\b/gi;

  for (const c of commits) {
    const matches = c.subject.match(pattern);
    if (!matches) continue;
    const seen = new Set<string>();
    for (const raw of matches) {
      const upper = raw.toUpperCase();
      if (seen.has(upper)) continue;
      seen.add(upper);
      const task = taskByUpperID.get(upper);
      if (!task) continue;

      const cList = taskToCommits.get(task.id) ?? [];
      cList.push(c);
      taskToCommits.set(task.id, cList);

      const tList = commitToTasks.get(c.hash) ?? [];
      tList.push(task);
      commitToTasks.set(c.hash, tList);
    }
  }

  return { taskToCommits, commitToTasks };
}

function dayDiff(aKey: string, bKey: string): number {
  const [ay, am, ad] = aKey.split('-').map(Number);
  const [by, bm, bd] = bKey.split('-').map(Number);
  const aUtc = Date.UTC(ay, am - 1, ad);
  const bUtc = Date.UTC(by, bm - 1, bd);
  return Math.round((bUtc - aUtc) / (1000 * 60 * 60 * 24));
}

export function computeChronicleStats(
  clusters: ChronicleDayCluster[],
  rootCommitDate?: string
): ChroniclePulseStats {
  const validDays = clusters.filter((c) => /^\d{4}-\d{2}-\d{2}$/.test(c.dateKey));
  let longestStreak = 0;
  let run = 0;
  for (let i = 0; i < validDays.length; i++) {
    if (i === 0 || dayDiff(validDays[i - 1].dateKey, validDays[i].dateKey) === 1) {
      run++;
    } else {
      run = 1;
    }
    if (run > longestStreak) longestStreak = run;
  }

  let currentStreak = 0;
  if (validDays.length > 0) {
    const todayKey = isoDayKey(new Date().toISOString());
    const lastKey = validDays[validDays.length - 1].dateKey;
    const gapToToday = dayDiff(lastKey, todayKey);
    if (gapToToday <= 1) {
      currentStreak = 1;
      for (let i = validDays.length - 2; i >= 0; i--) {
        if (dayDiff(validDays[i].dateKey, validDays[i + 1].dateKey) === 1) {
          currentStreak++;
        } else {
          break;
        }
      }
    }
  }

  let peakDay: { dateKey: string; label: string; count: number } | null = null;
  for (const c of clusters) {
    const total = c.tasks.length + c.commits.length;
    if (!peakDay || total > peakDay.count) {
      peakDay = { dateKey: c.dateKey, label: c.label, count: total };
    }
  }

  return {
    currentStreak,
    longestStreak,
    peakDay,
    repoAgeLabel: formatRepoAge(rootCommitDate),
    activeDays: validDays.length,
  };
}

export function formatDayRecapMarkdown(cluster: ChronicleDayCluster, projectName: string): string {
  const lines: string[] = [`## ${projectName} — ${cluster.fullLabel}`];

  if (cluster.tags.length > 0) {
    lines.push(`**Releases / Tags:** ${cluster.tags.map((t) => `\`${t}\``).join(', ')}`);
  }

  if (cluster.tasks.length > 0) {
    lines.push('', '### Completed Tasks');
    for (const t of cluster.tasks) {
      lines.push(`- **${t.id}**: ${t.title}`);
      if (t.agent_notes) {
        const lastNote = t.agent_notes
          .split('\n')
          .map((l) => l.trim())
          .filter(Boolean)
          .pop();
        if (lastNote) {
          lines.push(`  - _${lastNote}_`);
        }
      }
    }
  }

  if (cluster.commits.length > 0) {
    lines.push('', '### Git Commits');
    for (const c of cluster.commits) {
      const statParts: string[] = [];
      if (c.insertions) statParts.push(`+${c.insertions}`);
      if (c.deletions) statParts.push(`-${c.deletions}`);
      const statSuffix = statParts.length > 0 ? ` (${statParts.join(' / ')})` : '';
      const tagSuffix = c.tags && c.tags.length > 0 ? ` [${c.tags.join(', ')}]` : '';
      lines.push(`- \`${c.short_hash}\` ${c.subject}${tagSuffix}${statSuffix} — ${c.author}`);
    }
  }

  return lines.join('\n');
}
