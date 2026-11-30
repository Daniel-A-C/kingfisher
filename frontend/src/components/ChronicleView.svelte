<script lang="ts">
  import { onMount } from 'svelte';
  import type { Board, Task } from '../lib/types';

  interface Props {
    board: Board;
    onBack: () => void;
    onSelectTask: (task: Task) => void;
    onReopenTask: (taskID: string) => void;
  }

  let { board, onBack, onSelectTask, onReopenTask }: Props = $props();

  interface DayCluster {
    dateKey: string; // YYYY-MM-DD
    label: string; // e.g. Nov 27
    fullLabel: string; // e.g. Nov 27, 2026
    tasks: Task[];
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

  interface DayBranch {
    cluster: DayCluster;
    stemX: number;
    stemY: number;
    goUp: boolean;
    blossoms: BlossomNode[];
  }

  let scrollEl: HTMLDivElement | undefined = $state();
  let selectedDateKey = $state<string | null>(null);
  let hoveredTask = $state<Task | null>(null);

  function taskDayKey(t: Task): string {
    const raw = t.completed_at || t.updated || t.created || '';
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
    const map = new Map<string, Task[]>();
    for (const t of doneTasks) {
      const key = taskDayKey(t);
      const list = map.get(key) ?? [];
      list.push(t);
      map.set(key, list);
    }
    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dateKey, tasks]) => {
        const { short, full } = formatDayLabels(dateKey);
        return { dateKey, label: short, fullLabel: full, tasks };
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

      return {
        cluster,
        stemX: anchor.x,
        stemY: anchor.y,
        goUp,
        blossoms,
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

    <span class="chronicle-meta">
      {doneTasks.length} bloom{doneTasks.length === 1 ? '' : 's'} · {dayClusters.length} active day{dayClusters.length === 1 ? '' : 's'}
    </span>
  </header>

  {#if doneTasks.length === 0}
    <div class="empty-conservatory">
      <span class="empty-seed" aria-hidden="true">❀</span>
      <h2>The Vine Awaits Its First Bloom</h2>
      <p>Complete a task on the Open Task Field and it will unfurl here as a glowing Art Nouveau blossom.</p>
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
        aria-label="Living Art Nouveau vine showing {doneTasks.length} completed tasks across {dayClusters.length} days"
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
            <!-- Branching tendrils -->
            {#each branch.blossoms as b (b.task.id)}
              <path
                class="tendril-stroke"
                d={b.stemPath}
                fill="none"
                stroke={isSelectedDay ? '#46d9ec' : 'rgba(246, 211, 136, 0.65)'}
                stroke-width={isSelectedDay ? '1.7' : '1.25'}
              />
            {/each}

            <!-- Day Stem Medallion (clickable to focus that day) -->
            <g
              class="day-node"
              role="button"
              tabindex="0"
              aria-label="Inspect {branch.cluster.fullLabel}: {branch.cluster.tasks.length} tasks landed"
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
                y={branch.goUp ? branch.stemY + 24 : branch.stemY - 16}
                text-anchor="middle"
                class="day-label"
                class:active={isSelectedDay}
              >
                {branch.cluster.label} · {branch.cluster.tasks.length}
              </text>
            </g>

            <!-- Individual Task Jewel Blossoms -->
            {#each branch.blossoms as b (b.task.id)}
              <g
                class="blossom-node"
                style="--bloom-delay: {b.delayMs}ms"
                role="button"
                tabindex="0"
                aria-label="{b.task.id}: {b.task.title} (landed {branch.cluster.fullLabel})"
                onmouseenter={() => (hoveredTask = b.task)}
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
      {/if}

      {#if selectedCluster}
        <div class="day-folio">
          <div class="folio-header">
            <h2 class="folio-date">
              ❧ {selectedCluster.fullLabel}
            </h2>
            <span class="folio-count">
              {selectedCluster.tasks.length} task{selectedCluster.tasks.length === 1 ? '' : 's'} landed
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
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-ivory-soft);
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
    .blossom-node {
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
  .blossom-node {
    cursor: pointer;
    outline: none;
  }

  .blossom-node {
    transition: filter 140ms ease;
  }

  .blossom-node:hover,
  .blossom-node:focus-visible {
    filter: brightness(1.32) drop-shadow(0 0 8px rgba(70, 217, 236, 0.7));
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

  .whisper-id {
    font-family: var(--font-mono);
    color: var(--kf-cerulean);
    flex-shrink: 0;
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
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-cerulean);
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
