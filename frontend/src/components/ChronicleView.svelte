<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../lib/api';
  import type { Board, GitCommit, Task } from '../lib/types';

  interface Props {
    board: Board;
    projectPath: string;
    onBack: () => void;
    onSelectTask: (task: Task) => void;
    onReopenTask: (taskID: string) => void;
  }

  let { board, projectPath, onBack, onSelectTask, onReopenTask }: Props = $props();

  interface DayCluster {
    dateKey: string; // YYYY-MM-DD
    label: string; // e.g. Nov 27
    fullLabel: string; // e.g. Nov 27, 2026
    tasks: Task[];
    commits: GitCommit[];
  }

  interface BlossomNode {
    task: Task;
    cx: number;
    cy: number;
    r: number;
    color: string;
    stemPath: string;
    delayMs: number;
  }

  interface CommitLeafNode {
    commit: GitCommit;
    cx: number;
    cy: number;
    size: number;
    stemPath: string;
    delayMs: number;
  }

  interface DayBranch {
    cluster: DayCluster;
    stemX: number;
    stemY: number;
    goUp: boolean;
    blossoms: BlossomNode[];
    leaves: CommitLeafNode[];
  }

  let scrollEl: HTMLDivElement | undefined = $state();
  let selectedDateKey = $state<string | null>(null);
  let hoveredTask = $state<Task | null>(null);
  let hoveredCommit = $state<GitCommit | null>(null);
  let gitCommits = $state<GitCommit[]>([]);

  $effect(() => {
    const path = projectPath;
    if (!path) {
      gitCommits = [];
      return;
    }
    let cancelled = false;
    api
      .getProjectCommits(path, 180)
      .then((list) => {
        if (!cancelled) {
          gitCommits = list ?? [];
          requestAnimationFrame(() => {
            if (scrollEl) scrollEl.scrollLeft = scrollEl.scrollWidth;
          });
        }
      })
      .catch(() => {
        if (!cancelled) gitCommits = [];
      });
    return () => {
      cancelled = true;
    };
  });

  function isoDayKey(raw: string): string {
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

  function taskDayKey(t: Task): string {
    return isoDayKey(t.completed_at || t.updated || t.created || '');
  }

  function formatCommitTime(iso: string): string {
    const parsed = Date.parse(iso);
    if (Number.isNaN(parsed)) return '';
    return new Date(parsed).toLocaleTimeString(undefined, {
      hour: 'numeric',
      minute: '2-digit',
    });
  }

  function formatDayLabels(dateKey: string): { short: string; full: string } {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(dateKey)) {
      return { short: dateKey, full: dateKey };
    }
    const [y, m, d] = dateKey.split('-').map(Number);
    const dt = new Date(y, m - 1, d);
    const short = dt.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
    const full = dt.toLocaleDateString(undefined, { month: 'long', day: 'numeric', year: 'numeric' });
    return { short, full };
  }

  function blossomColor(task: Task): string {
    const tags = (task.tags ?? []).map((t) => t.toLowerCase());
    if (tags.includes('art') || tags.includes('design')) return '#c83e47';
    if (tags.includes('ai') || tags.includes('capture')) return '#46d9ec';
    if (tags.includes('ux') || tags.includes('mac')) return '#dca248';
    if (tags.includes('cli') || tags.includes('backend')) return '#2f9e7a';
    switch (task.priority) {
      case 'critical':
        return '#e65d38';
      case 'high':
        return '#c83e47';
      case 'low':
        return '#6bb594';
      default:
        return '#1ea8b8';
    }
  }

  function blossomRadius(priority: string): number {
    switch (priority) {
      case 'critical':
        return 14;
      case 'high':
        return 12;
      case 'medium':
        return 10;
      default:
        return 8.5;
    }
  }

  let doneTasks = $derived(board.tasks.filter((t) => t.status === 'done'));

  let dayClusters = $derived.by<DayCluster[]>(() => {
    const map = new Map<string, { tasks: Task[]; commits: GitCommit[] }>();
    const ensure = (key: string) => {
      let bucket = map.get(key);
      if (!bucket) {
        bucket = { tasks: [], commits: [] };
        map.set(key, bucket);
      }
      return bucket;
    };

    for (const t of doneTasks) {
      ensure(taskDayKey(t)).tasks.push(t);
    }
    for (const c of gitCommits) {
      ensure(isoDayKey(c.date)).commits.push(c);
    }

    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dateKey, bucket]) => {
        const { short, full } = formatDayLabels(dateKey);
        return {
          dateKey,
          label: short,
          fullLabel: full,
          tasks: bucket.tasks,
          commits: bucket.commits,
        };
      });
  });

  // Auto-select the most recent day with completed work
  $effect(() => {
    if (dayClusters.length === 0) {
      selectedDateKey = null;
      return;
    }
    if (!selectedDateKey || !dayClusters.some((c) => c.dateKey === selectedDateKey)) {
      selectedDateKey = dayClusters[dayClusters.length - 1].dateKey;
    }
  });

  let selectedCluster = $derived<DayCluster | null>(
    dayClusters.find((c) => c.dateKey === selectedDateKey) ??
      dayClusters[dayClusters.length - 1] ??
      null
  );

  // Compute organic Horta vine geometry across all completed days
  const svgHeight = 360;
  let vineGeometry = $derived.by(() => {
    const count = dayClusters.length;
    const spacing = 190;
    const padX = 110;
    const width = Math.max(820, padX * 2 + Math.max(0, count - 1) * spacing);
    const midY = 195;

    const points = dayClusters.map((_, i) => {
      const x =
        count === 1
          ? width / 2
          : padX + (i * (width - padX * 2)) / Math.max(1, count - 1);
      const wave = Math.sin(i * 1.35 + 0.5) * 34;
      return { x, y: midY + wave };
    });

    // Build sweeping smooth cubic Bézier main vine path
    let mainPath = '';
    if (points.length === 0) {
      mainPath = `M 40 ${midY} C 240 ${midY - 45}, 560 ${midY + 45}, ${width - 40} ${midY}`;
    } else if (points.length === 1) {
      const p = points[0];
      mainPath = `M 40 ${midY + 26} C ${p.x - 160} ${midY - 36}, ${p.x - 70} ${p.y + 18}, ${p.x} ${p.y} C ${p.x + 90} ${p.y - 24}, ${width - 140} ${midY + 34}, ${width - 40} ${midY - 18}`;
    } else {
      const first = points[0];
      const last = points[points.length - 1];
      mainPath = `M 28 ${first.y + 18} C ${first.x - 45} ${first.y - 12}, ${first.x - 24} ${first.y}, ${first.x} ${first.y}`;
      for (let i = 0; i < points.length - 1; i++) {
        const a = points[i];
        const b = points[i + 1];
        const cx1 = a.x + (b.x - a.x) * 0.45;
        const cx2 = a.x + (b.x - a.x) * 0.55;
        mainPath += ` C ${cx1} ${a.y - 14}, ${cx2} ${b.y + 14}, ${b.x} ${b.y}`;
      }
      mainPath += ` C ${last.x + 36} ${last.y - 14}, ${width - 55} ${last.y + 14}, ${width - 24} ${last.y - 16}`;
    }

    const branches: DayBranch[] = dayClusters.map((cluster, dayIdx) => {
      const anchor = points[dayIdx];
      const goUp = dayIdx % 2 === 0;
      const dir = goUp ? -1 : 1;
      const n = cluster.tasks.length;

      const blossoms: BlossomNode[] = cluster.tasks.map((task, ti) => {
        // Fan blossoms out organically along curved Art Nouveau tendrils
        const spread = n === 1 ? 0 : (ti / (n - 1) - 0.5) * Math.min(130, 42 * n);
        const tierOffset = (ti % 2) * 28 + Math.floor(ti / 4) * 24;
        const reach = 64 + tierOffset;
        const cx = anchor.x + spread;
        const cy = Math.max(46, Math.min(svgHeight - 48, anchor.y + dir * reach));
        const ctrlX = anchor.x + spread * 0.35;
        const ctrlY = anchor.y + dir * (reach * 0.58);
        const stemPath = `M ${anchor.x} ${anchor.y} Q ${ctrlX} ${ctrlY}, ${cx} ${cy}`;
        return {
          task,
          cx,
          cy,
          r: blossomRadius(task.priority),
          color: blossomColor(task),
          stemPath,
          delayMs: 140 + Math.min(dayIdx * 55 + ti * 35, 650),
        };
      });

      // Git commits sprout as emerald leaf-diamonds along the opposite side of the day's stem
      const leafDir = -dir;
      const cn = cluster.commits.length;
      const leaves: CommitLeafNode[] = cluster.commits.map((commit, ci) => {
        const spread = cn === 1 ? 0 : (ci / (cn - 1) - 0.5) * Math.min(136, 32 * cn);
        const tierOffset = (ci % 2) * 24 + Math.floor(ci / 5) * 20;
        const reach = 52 + tierOffset;
        const cx = anchor.x + spread;
        const cy = Math.max(38, Math.min(svgHeight - 38, anchor.y + leafDir * reach));
        const ctrlX = anchor.x + spread * 0.4;
        const ctrlY = anchor.y + leafDir * (reach * 0.52);
        const stemPath = `M ${anchor.x} ${anchor.y} Q ${ctrlX} ${ctrlY}, ${cx} ${cy}`;
        return {
          commit,
          cx,
          cy,
          size: 7.5,
          stemPath,
          delayMs: 180 + Math.min(dayIdx * 55 + ci * 28, 680),
        };
      });

      return {
        cluster,
        stemX: anchor.x,
        stemY: anchor.y,
        goUp,
        blossoms,
        leaves,
      };
    });

    return { width, mainPath, branches };
  });

  onMount(() => {
    // Scroll to the rightmost (most recent) blooms on mount
    if (scrollEl) {
      scrollEl.scrollLeft = scrollEl.scrollWidth;
    }
  });
</script>

<section class="chronicle-wrap" aria-label="{board.project.name} Completed Work Conservatory">
  <!-- Minimal Conservatory Top Bar -->
  <header class="chronicle-bar">
    <button type="button" class="kf-btn" onclick={onBack} title="Return to Open Tasks (⌘L)">
      ← Open Tasks <span class="kf-kbd">⌘L</span>
    </button>

    <div class="chronicle-heading">
      <span class="heading-ornament" aria-hidden="true">❧</span>
      <h1 class="chronicle-title">{board.project.name} Conservatory</h1>
      <span class="heading-ornament" aria-hidden="true">☙</span>
    </div>

    <div class="chronicle-meta">
      <span class="meta-legend task-legend">✦ {doneTasks.length} task{doneTasks.length === 1 ? '' : 's'}</span>
      {#if gitCommits.length > 0}
        <span class="meta-sep">·</span>
        <span class="meta-legend git-legend">⎇ {gitCommits.length} commit{gitCommits.length === 1 ? '' : 's'}</span>
      {/if}
      <span class="meta-sep">·</span>
      <span>{dayClusters.length} day{dayClusters.length === 1 ? '' : 's'}</span>
    </div>
  </header>

  {#if doneTasks.length === 0 && gitCommits.length === 0}
    <div class="empty-conservatory">
      <span class="empty-seed" aria-hidden="true">❀</span>
      <h2>The Vine Awaits Its First Bloom</h2>
      <p>Complete a task or make a Git commit and your work will unfurl here in the Conservatory.</p>
      <button type="button" class="kf-btn kf-btn-primary" onclick={onBack}>
        ← Return to Open Tasks
      </button>
    </div>
  {:else}
    <!-- Living Horta Vine Conservatory Canvas -->
    <div class="vine-stage kf-scroll" bind:this={scrollEl}>
      <!-- Background leaded conservatory arch ribs -->
      <svg
        class="vine-svg"
        width={vineGeometry.width}
        height={svgHeight}
        viewBox="0 0 {vineGeometry.width} {svgHeight}"
        role="img"
        aria-label="Living Art Nouveau vine showing {doneTasks.length} completed tasks and {gitCommits.length} Git commits across {dayClusters.length} days"
      >
        <defs>
          <linearGradient id="hortaStemGold" x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="0%" stop-color="rgba(220, 162, 72, 0.55)" />
            <stop offset="50%" stop-color="#f6d388" />
            <stop offset="100%" stop-color="#46d9ec" />
          </linearGradient>
        </defs>

        <!-- Conservatory arch ribs -->
        <path
          d="M 24 {svgHeight - 12} C 24 44, {vineGeometry.width * 0.25} 14, {vineGeometry.width * 0.5} 14 C {vineGeometry.width * 0.75} 14, {vineGeometry.width - 24} 44, {vineGeometry.width - 24} {svgHeight - 12}"
          fill="none"
          stroke="rgba(246, 211, 136, 0.2)"
          stroke-width="1.4"
        />

        <!-- Sweeping Double Whiplash Main Vine -->
        <path
          class="main-vine-stroke"
          d={vineGeometry.mainPath}
          fill="none"
          stroke="url(#hortaStemGold)"
          stroke-width="3"
          stroke-linecap="round"
          pathLength="1000"
        />
        <path
          class="main-vine-echo"
          d={vineGeometry.mainPath}
          fill="none"
          stroke="rgba(150, 38, 48, 0.55)"
          stroke-width="1.4"
          transform="translate(0 6)"
        />

        <!-- Day Branches & Glowing Jewel Blossoms -->
        {#each vineGeometry.branches as branch (branch.cluster.dateKey)}
          {@const isSelectedDay = branch.cluster.dateKey === selectedCluster?.dateKey}
          <g class="day-group" class:selected-day={isSelectedDay}>
            <!-- Branching tendrils (tasks = solid gold/cerulean, git commits = dashed emerald) -->
            {#each branch.blossoms as b (b.task.id)}
              <path
                class="tendril-stroke"
                d={b.stemPath}
                fill="none"
                stroke={isSelectedDay ? '#46d9ec' : 'rgba(246, 211, 136, 0.65)'}
                stroke-width={isSelectedDay ? '1.7' : '1.25'}
              />
            {/each}
            {#each branch.leaves as lf (lf.commit.hash)}
              <path
                class="tendril-stroke git-tendril"
                d={lf.stemPath}
                fill="none"
                stroke={isSelectedDay ? '#6be0b0' : 'rgba(107, 181, 148, 0.55)'}
                stroke-width={isSelectedDay ? '1.35' : '1.05'}
                stroke-dasharray="3 2.5"
              />
            {/each}

            <!-- Day Stem Medallion (clickable to focus that day) -->
            <g
              class="day-node"
              role="button"
              tabindex="0"
              aria-label="Inspect {branch.cluster.fullLabel}: {branch.cluster.tasks.length} tasks, {branch.cluster.commits.length} commits"
              onclick={() => (selectedDateKey = branch.cluster.dateKey)}
              onkeydown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  selectedDateKey = branch.cluster.dateKey;
                }
              }}
            >
              <circle
                cx={branch.stemX}
                cy={branch.stemY}
                r={isSelectedDay ? 7 : 5}
                fill="#07161c"
                stroke={isSelectedDay ? '#46d9ec' : '#f6d388'}
                stroke-width="1.8"
              />
              <circle
                cx={branch.stemX}
                cy={branch.stemY}
                r="2.4"
                fill={isSelectedDay ? '#46d9ec' : '#f6d388'}
              />
              <text
                x={branch.stemX}
                y={branch.goUp ? branch.stemY + 22 : branch.stemY - 14}
                text-anchor="middle"
                class="day-label"
                class:active={isSelectedDay}
              >
                {branch.cluster.label} · {branch.cluster.tasks.length + branch.cluster.commits.length}
              </text>
            </g>

            <!-- Git Commit Emerald Leaf-Diamonds -->
            {#each branch.leaves as lf (lf.commit.hash)}
              <g
                class="commit-leaf-node"
                style="--bloom-delay: {lf.delayMs}ms"
                role="button"
                tabindex="0"
                aria-label="Git commit {lf.commit.short_hash}: {lf.commit.subject} ({branch.cluster.fullLabel})"
                onmouseenter={() => {
                  hoveredTask = null;
                  hoveredCommit = lf.commit;
                }}
                onmouseleave={() => {
                  if (hoveredCommit?.hash === lf.commit.hash) hoveredCommit = null;
                }}
                onclick={() => (selectedDateKey = branch.cluster.dateKey)}
                onkeydown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    selectedDateKey = branch.cluster.dateKey;
                  }
                }}
              >
                <polygon
                  points="{lf.cx},{lf.cy - lf.size - 3} {lf.cx + lf.size + 2},{lf.cy} {lf.cx},{lf.cy + lf.size + 3} {lf.cx - lf.size - 2},{lf.cy}"
                  fill="#2f9e7a"
                  opacity="0.22"
                />
                <polygon
                  points="{lf.cx},{lf.cy - lf.size} {lf.cx + lf.size * 0.78},{lf.cy} {lf.cx},{lf.cy + lf.size} {lf.cx - lf.size * 0.78},{lf.cy}"
                  fill="#2f9e7a"
                  fill-opacity="0.86"
                  stroke="#a8f0cf"
                  stroke-width="1.2"
                  stroke-linejoin="round"
                />
                <circle cx={lf.cx} cy={lf.cy} r="1.9" fill="#e6fff4" opacity="0.92" />
              </g>
            {/each}

            <!-- Individual Task Jewel Blossoms -->
            {#each branch.blossoms as b (b.task.id)}
              <g
                class="blossom-node"
                style="--bloom-delay: {b.delayMs}ms"
                role="button"
                tabindex="0"
                aria-label="{b.task.id}: {b.task.title} (landed {branch.cluster.fullLabel})"
                onmouseenter={() => {
                  hoveredCommit = null;
                  hoveredTask = b.task;
                }}
                onmouseleave={() => {
                  if (hoveredTask?.id === b.task.id) hoveredTask = null;
                }}
                onclick={() => {
                  selectedDateKey = branch.cluster.dateKey;
                  onSelectTask(b.task);
                }}
                onkeydown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    selectedDateKey = branch.cluster.dateKey;
                    onSelectTask(b.task);
                  }
                }}
              >
                <!-- Outer stained-glass aura -->
                <circle cx={b.cx} cy={b.cy} r={b.r + 4.5} fill={b.color} opacity="0.22" />
                <!-- Main jewel petal -->
                <circle
                  cx={b.cx}
                  cy={b.cy}
                  r={b.r}
                  fill={b.color}
                  fill-opacity="0.78"
                  stroke="#f6d388"
                  stroke-width="1.4"
                />
                <!-- Inner luminous core -->
                <circle cx={b.cx} cy={b.cy} r={b.r * 0.34} fill="#fffdf7" opacity="0.92" />
              </g>
            {/each}
          </g>
        {/each}
      </svg>
    </div>

    <!-- Hover Whisper Slip OR Selected Day Illuminated Folio -->
    <div class="folio-panel">
      {#if hoveredTask}
        <div class="whisper-slip">
          <span class="whisper-id">✦ {hoveredTask.id}</span>
          <span class="whisper-title">{hoveredTask.title}</span>
          <span class="whisper-hint">Click blossom for full notes →</span>
        </div>
      {:else if hoveredCommit}
        <div class="whisper-slip git-whisper">
          <span class="whisper-id git-id">⎇ {hoveredCommit.short_hash}</span>
          <span class="whisper-title">{hoveredCommit.subject}</span>
          <span class="whisper-hint">{hoveredCommit.author} · {formatCommitTime(hoveredCommit.date)}</span>
        </div>
      {/if}

      {#if selectedCluster}
        <div class="day-folio">
          <div class="folio-header">
            <h2 class="folio-date">
              ❧ {selectedCluster.fullLabel}
            </h2>
            <span class="folio-count">
              {#if selectedCluster.tasks.length > 0}
                {selectedCluster.tasks.length} task{selectedCluster.tasks.length === 1 ? '' : 's'}
              {/if}
              {#if selectedCluster.tasks.length > 0 && selectedCluster.commits.length > 0}
                ·
              {/if}
              {#if selectedCluster.commits.length > 0}
                <span class="folio-git-count">
                  {selectedCluster.commits.length} git commit{selectedCluster.commits.length === 1 ? '' : 's'}
                </span>
              {/if}
            </span>
          </div>

          <ul role="list" class="folio-list kf-scroll">
            {#each selectedCluster.tasks as task (task.id)}
              <li class="folio-item">
                <button type="button" class="folio-open" onclick={() => onSelectTask(task)}>
                  <span class="folio-id">✦ {task.id}</span>
                  <span class="folio-copy">
                    <strong class="folio-title">{task.title}</strong>
                    {#if task.agent_notes}
                      <span class="folio-notes">{task.agent_notes.split('\n').pop()}</span>
                    {/if}
                  </span>
                </button>
                <button
                  type="button"
                  class="reopen-btn"
                  title="Move back to Open Tasks"
                  onclick={() => onReopenTask(task.id)}
                >
                  ↺ Reopen
                </button>
              </li>
            {/each}

            {#each selectedCluster.commits as commit (commit.hash)}
              <li class="folio-item git-folio-item">
                <div class="folio-git-row">
                  <span class="folio-git-hash">⎇ {commit.short_hash}</span>
                  <span class="folio-copy">
                    <span class="folio-git-subject">{commit.subject}</span>
                    <span class="folio-git-meta">{commit.author} · {formatCommitTime(commit.date)}</span>
                  </span>
                  <span class="git-kind-tag">git</span>
                </div>
              </li>
            {/each}
          </ul>
        </div>
      {/if}
    </div>
  {/if}
</section>

<style>
  .chronicle-wrap {
    position: relative;
    z-index: 2;
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: 6px 20px 14px;
    gap: 10px;
  }

  .chronicle-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 4px 4px 6px;
    border-bottom: 1px solid rgba(246, 211, 136, 0.26);
    flex-shrink: 0;
  }

  .chronicle-heading {
    display: inline-flex;
    align-items: center;
    gap: 10px;
  }

  .heading-ornament {
    color: var(--kf-cerulean);
    font-size: 14px;
  }

  .chronicle-title {
    margin: 0;
    font-family: var(--font-display);
    font-size: 20px;
    font-weight: 600;
    letter-spacing: 0.1em;
    color: var(--kf-ochre);
  }

  .chronicle-meta {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-ivory-soft);
  }

  .meta-legend.task-legend {
    color: var(--kf-ochre);
  }

  .meta-legend.git-legend {
    color: #82e6be;
  }

  .meta-sep {
    opacity: 0.5;
  }

  .vine-stage {
    flex: 1;
    min-height: 240px;
    overflow-x: auto;
    overflow-y: hidden;
    border-radius: 22px 22px 14px 14px;
    border: 1.5px solid rgba(246, 211, 136, 0.45);
    background:
      radial-gradient(ellipse at 50% 45%, rgba(150, 38, 48, calc(var(--kf-opacity) * 0.22)), transparent 65%),
      linear-gradient(
        180deg,
        rgba(12, 34, 40, calc(var(--kf-opacity) * 0.82)) 0%,
        rgba(6, 18, 22, calc(var(--kf-opacity) * 0.78)) 100%
      );
    display: flex;
    align-items: center;
  }

  .vine-svg {
    display: block;
    flex-shrink: 0;
  }

  .main-vine-stroke {
    stroke-dasharray: 1000;
    stroke-dashoffset: 0;
  }

  @media (prefers-reduced-motion: no-preference) {
    .main-vine-stroke {
      animation: hortaVineDraw 680ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    .blossom-node,
    .commit-leaf-node {
      animation: hortaBloom 380ms cubic-bezier(0.16, 1, 0.3, 1) var(--bloom-delay, 180ms) both;
    }
  }

  @keyframes hortaVineDraw {
    from { stroke-dashoffset: 1000; }
    to { stroke-dashoffset: 0; }
  }

  @keyframes hortaBloom {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  .day-node,
  .blossom-node,
  .commit-leaf-node {
    cursor: pointer;
    outline: none;
  }

  .blossom-node,
  .commit-leaf-node {
    transition: filter 140ms ease;
  }

  .blossom-node:hover,
  .blossom-node:focus-visible {
    filter: brightness(1.32) drop-shadow(0 0 8px rgba(70, 217, 236, 0.7));
  }

  .commit-leaf-node:hover,
  .commit-leaf-node:focus-visible {
    filter: brightness(1.32) drop-shadow(0 0 8px rgba(107, 224, 176, 0.78));
  }

  .day-label {
    font-family: var(--font-mono);
    font-size: 10.5px;
    fill: var(--kf-ivory-dim);
    user-select: none;
  }

  .day-label.active {
    fill: var(--kf-cerulean);
    font-weight: 600;
  }

  /* Illuminated Day Folio */
  .folio-panel {
    display: flex;
    flex-direction: column;
    gap: 8px;
    flex-shrink: 0;
    max-height: 215px;
  }

  .whisper-slip {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 7px 14px;
    border-radius: 999px;
    border: 1px solid rgba(70, 217, 236, 0.55);
    background: rgba(10, 32, 38, 0.88);
    font-size: 12px;
  }

  .whisper-slip.git-whisper {
    border-color: rgba(107, 224, 176, 0.58);
    background: rgba(8, 32, 26, 0.9);
  }

  .whisper-id {
    font-family: var(--font-mono);
    color: var(--kf-cerulean);
    flex-shrink: 0;
  }

  .whisper-id.git-id {
    color: #82e6be;
  }

  .whisper-title {
    font-family: var(--font-display);
    color: var(--kf-ivory);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: 1;
  }

  .whisper-hint {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--kf-ochre);
    flex-shrink: 0;
  }

  .day-folio {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px 16px;
    border-radius: 16px;
    border: 1px solid rgba(246, 211, 136, 0.44);
    background: rgba(9, 24, 29, calc(var(--kf-opacity) * 0.86 + 0.1));
    min-height: 0;
    overflow: hidden;
  }

  .folio-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }

  .folio-date {
    margin: 0;
    font-family: var(--font-display);
    font-size: 16px;
    letter-spacing: 0.05em;
    color: var(--kf-ochre);
  }

  .folio-count {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-cerulean);
  }

  .folio-git-count {
    color: #82e6be;
  }

  .folio-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
    overflow-y: auto;
    max-height: 132px;
  }

  .folio-item {
    display: flex;
    align-items: center;
    gap: 8px;
    border-radius: 10px;
    border: 1px solid rgba(220, 162, 72, 0.24);
    background: rgba(6, 17, 21, 0.56);
    padding: 4px 8px;
  }

  .folio-open {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: baseline;
    gap: 10px;
    padding: 4px;
    border: none;
    background: transparent;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }

  .folio-open:hover .folio-title {
    color: var(--kf-ochre);
  }

  .folio-id {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--kf-ochre);
    flex-shrink: 0;
  }

  .folio-copy {
    display: flex;
    flex-direction: column;
    min-width: 0;
    gap: 2px;
  }

  .folio-title {
    font-family: var(--font-display);
    font-size: 13.5px;
    font-weight: 600;
    color: var(--kf-ivory);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .folio-notes {
    font-size: 11px;
    color: var(--kf-ivory-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .reopen-btn {
    border: 1px solid rgba(220, 162, 72, 0.36);
    background: transparent;
    color: var(--kf-ivory-dim);
    border-radius: 999px;
    padding: 3px 9px;
    font-family: var(--font-mono);
    font-size: 10px;
    cursor: pointer;
    flex-shrink: 0;
  }

  .reopen-btn:hover {
    border-color: var(--kf-cerulean);
    color: var(--kf-ivory);
  }

  /* Distinct Git Commit rows in the Day Folio */
  .git-folio-item {
    border-color: rgba(107, 181, 148, 0.28);
    border-left: 3px solid #2f9e7a;
    background: rgba(6, 24, 20, 0.56);
  }

  .folio-git-row {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: baseline;
    gap: 10px;
    padding: 4px;
  }

  .folio-git-hash {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: #82e6be;
    flex-shrink: 0;
  }

  .folio-git-subject {
    font-family: var(--font-sans);
    font-size: 12.5px;
    color: var(--kf-ivory-soft);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .folio-git-meta {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ivory-dim);
  }

  .git-kind-tag {
    margin-left: auto;
    flex-shrink: 0;
    padding: 1px 7px;
    border-radius: 999px;
    border: 1px solid rgba(107, 181, 148, 0.45);
    background: rgba(47, 158, 122, 0.18);
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: #9ff0cc;
  }

  .empty-conservatory {
    margin: auto;
    max-width: 420px;
    text-align: center;
    padding: 38px 28px;
    border-radius: 26px;
    border: 1.5px solid var(--kf-lead-gold);
    background: rgba(10, 28, 32, calc(var(--kf-opacity) * 0.85));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
  }

  .empty-seed {
    font-size: 32px;
    color: var(--kf-ochre);
  }

  .empty-conservatory h2 {
    margin: 0;
    font-family: var(--font-display);
    color: var(--kf-ochre);
  }

  .empty-conservatory p {
    margin: 0;
    font-size: 13px;
    color: var(--kf-ivory-soft);
  }
</style>
