<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../lib/api';
  import {
    buildTaskCommitLinks,
    cleanRemoteURL,
    commitLeafSize,
    computeChronicleStats,
    formatCommitTime,
    formatDayLabels,
    formatDayRecapMarkdown,
    isoDayKey,
    type ChronicleDayCluster,
  } from '../lib/chronicle';
  import type { Board, ChronicleData, CommitDetail, GitCommit, Task } from '../lib/types';

  interface Props {
    board: Board;
    projectPath: string;
    onBack: () => void;
    onSelectTask: (task: Task) => void;
    onReopenTask: (taskID: string) => void;
  }

  let { board, projectPath, onBack, onSelectTask, onReopenTask }: Props = $props();

  type FolioTarget =
    | { kind: 'root' }
    | { kind: 'day'; dateKey: string }
    | { kind: 'present' };

  interface TooltipState {
    x: number;
    y: number;
    placement: 'top' | 'bottom';
    accent: 'task' | 'git' | 'root' | 'present' | 'day';
    badge: string;
    title: string;
    meta?: string;
    hint?: string;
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
    cluster: ChronicleDayCluster;
    stemX: number;
    stemY: number;
    goUp: boolean;
    blossoms: BlossomNode[];
    leaves: CommitLeafNode[];
  }

  interface MonthDivider {
    x: number;
    label: string;
  }

  let scrollEl: HTMLDivElement | undefined = $state();
  let searchInputEl: HTMLInputElement | undefined = $state();

  let chronicle = $state<ChronicleData | null>(null);
  let selectedTarget = $state<FolioTarget | null>(null);
  let tooltip = $state<TooltipState | null>(null);

  // Hover cross-highlighting state
  let hoveredTaskId = $state<string | null>(null);
  let hoveredCommitHash = $state<string | null>(null);

  // Layer toggles & filters
  let showTasks = $state(true);
  let showCommits = $state(true);
  let searchQuery = $state('');
  let selectedTag = $state('');

  // Commit detail inspection state
  let expandedCommitHash = $state<string | null>(null);
  let commitDetailCache = $state<Record<string, CommitDetail>>({});
  let loadingCommitHash = $state<string | null>(null);

  // Copy feedback state
  let copiedKey = $state<string | null>(null);
  let copiedTimer: number | undefined;

  function flashCopied(key: string) {
    copiedKey = key;
    if (copiedTimer) window.clearTimeout(copiedTimer);
    copiedTimer = window.setTimeout(() => {
      if (copiedKey === key) copiedKey = null;
    }, 1500);
  }

  async function copyText(text: string, key: string) {
    try {
      await navigator.clipboard.writeText(text);
      flashCopied(key);
    } catch {
      // Fallback if clipboard API is unavailable
    }
  }

  // Load Chronicle data whenever projectPath changes
  $effect(() => {
    const path = projectPath;
    expandedCommitHash = null;
    commitDetailCache = {};
    tooltip = null;
    if (!path) {
      chronicle = null;
      return;
    }
    let cancelled = false;
    api
      .getProjectChronicle(path, 180)
      .then((data) => {
        if (!cancelled) {
          chronicle = data ?? null;
          requestAnimationFrame(() => {
            if (scrollEl) scrollEl.scrollLeft = scrollEl.scrollWidth;
          });
        }
      })
      .catch(() => {
        if (!cancelled) chronicle = null;
      });
    return () => {
      cancelled = true;
    };
  });

  function taskDayKey(t: Task): string {
    return isoDayKey(t.completed_at || t.updated || t.created || '');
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
  let activeTasks = $derived(board.tasks.filter((t) => t.status === 'active'));
  let nextReadyTask = $derived.by<Task | null>(() => {
    const prioRank: Record<string, number> = { critical: 0, high: 1, medium: 2, low: 3 };
    const ready = board.tasks.filter((t) => t.status === 'ready');
    if (ready.length === 0) return null;
    return [...ready].sort((a, b) => {
      if (Boolean(a.pinned) !== Boolean(b.pinned)) return a.pinned ? -1 : 1;
      return (prioRank[a.priority] ?? 2) - (prioRank[b.priority] ?? 2);
    })[0];
  });

  let gitCommits = $derived<GitCommit[]>(chronicle?.commits ?? []);
  let rootCommit = $derived<GitCommit | null>(chronicle?.root_commit ?? null);
  let isGitRepo = $derived(Boolean(chronicle?.stats?.is_git_repo));
  let hasRootNode = $derived(isGitRepo && rootCommit !== null);
  let hasPresentNode = $derived(
    isGitRepo || activeTasks.length > 0 || nextReadyTask !== null
  );

  // All unique tags on done tasks for the filter dropdown
  let availableTags = $derived.by<string[]>(() => {
    const set = new Set<string>();
    for (const t of doneTasks) {
      for (const tag of t.tags ?? []) {
        if (tag.trim()) set.add(tag.trim());
      }
    }
    return Array.from(set).sort((a, b) => a.localeCompare(b));
  });

  // Reset selectedTag if it disappears on project switch
  $effect(() => {
    if (selectedTag && !availableTags.includes(selectedTag)) {
      selectedTag = '';
    }
  });

  // Bidirectional Task <-> Commit links
  let links = $derived(buildTaskCommitLinks(doneTasks, gitCommits, board.project.prefix));

  let highlightedTaskIds = $derived.by<Set<string>>(() => {
    const set = new Set<string>();
    if (hoveredTaskId) set.add(hoveredTaskId);
    if (hoveredCommitHash) {
      for (const t of links.commitToTasks.get(hoveredCommitHash) ?? []) {
        set.add(t.id);
      }
    }
    return set;
  });

  let highlightedCommitHashes = $derived.by<Set<string>>(() => {
    const set = new Set<string>();
    if (hoveredCommitHash) set.add(hoveredCommitHash);
    if (hoveredTaskId) {
      for (const c of links.taskToCommits.get(hoveredTaskId) ?? []) {
        set.add(c.hash);
      }
    }
    return set;
  });

  // Search & tag matching
  let normalizedQuery = $derived(searchQuery.trim().toLowerCase());
  let isFiltering = $derived(Boolean(normalizedQuery || selectedTag));

  function taskMatchesFilter(t: Task): boolean {
    if (selectedTag && !(t.tags ?? []).includes(selectedTag)) return false;
    if (!normalizedQuery) return true;
    const hay = `${t.id} ${t.title} ${t.description ?? ''} ${t.agent_notes ?? ''} ${(t.tags ?? []).join(' ')}`.toLowerCase();
    return hay.includes(normalizedQuery);
  }

  function commitMatchesFilter(c: GitCommit): boolean {
    if (selectedTag) {
      // Only match commits linked to a task carrying that tag when a tag filter is active
      const linked = links.commitToTasks.get(c.hash) ?? [];
      if (!linked.some((t) => (t.tags ?? []).includes(selectedTag))) return false;
    }
    if (!normalizedQuery) return true;
    const hay = `${c.short_hash} ${c.subject} ${c.author} ${(c.tags ?? []).join(' ')}`.toLowerCase();
    return hay.includes(normalizedQuery);
  }

  let dayClusters = $derived.by<ChronicleDayCluster[]>(() => {
    const map = new Map<string, { tasks: Task[]; commits: GitCommit[]; tags: Set<string> }>();
    const ensure = (key: string) => {
      let bucket = map.get(key);
      if (!bucket) {
        bucket = { tasks: [], commits: [], tags: new Set<string>() };
        map.set(key, bucket);
      }
      return bucket;
    };

    for (const t of doneTasks) {
      ensure(taskDayKey(t)).tasks.push(t);
    }
    for (const c of gitCommits) {
      const b = ensure(isoDayKey(c.date));
      b.commits.push(c);
      for (const tag of c.tags ?? []) b.tags.add(tag);
    }

    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dateKey, bucket]) => {
        const { short, full, monthKey, monthLabel } = formatDayLabels(dateKey);
        return {
          dateKey,
          label: short,
          fullLabel: full,
          monthKey,
          monthLabel,
          tasks: bucket.tasks,
          commits: bucket.commits,
          tags: Array.from(bucket.tags),
        };
      });
  });

  let pulseStats = $derived(computeChronicleStats(dayClusters, rootCommit?.date));

  let filterMatchCount = $derived.by(() => {
    if (!isFiltering) return 0;
    let count = 0;
    if (showTasks) count += doneTasks.filter(taskMatchesFilter).length;
    if (showCommits) count += gitCommits.filter(commitMatchesFilter).length;
    return count;
  });

  // Ordered keyboard navigation stops: [root?, ...days, present?]
  let navStops = $derived.by<FolioTarget[]>(() => {
    const stops: FolioTarget[] = [];
    if (hasRootNode) stops.push({ kind: 'root' });
    for (const c of dayClusters) {
      stops.push({ kind: 'day', dateKey: c.dateKey });
    }
    if (hasPresentNode) stops.push({ kind: 'present' });
    return stops;
  });

  // Auto-select the most recent day (or present/root) when data changes
  $effect(() => {
    if (navStops.length === 0) {
      selectedTarget = null;
      return;
    }
    const stillValid =
      selectedTarget !== null &&
      navStops.some((s) =>
        s.kind === 'day' && selectedTarget?.kind === 'day'
          ? s.dateKey === selectedTarget.dateKey
          : s.kind === selectedTarget?.kind
      );
    if (!stillValid) {
      if (dayClusters.length > 0) {
        selectedTarget = { kind: 'day', dateKey: dayClusters[dayClusters.length - 1].dateKey };
      } else {
        selectedTarget = navStops[navStops.length - 1];
      }
    }
  });

  let selectedCluster = $derived.by<ChronicleDayCluster | null>(() => {
    const target = selectedTarget;
    if (target?.kind !== 'day') return null;
    return dayClusters.find((c) => c.dateKey === target.dateKey) ?? null;
  });

  // Compute organic Horta vine geometry across [root?, ...days, present?]
  const svgHeight = 350;
  let vineGeometry = $derived.by(() => {
    const spacing = 188;
    const padX = 110;
    const totalNodes =
      dayClusters.length + (hasRootNode ? 1 : 0) + (hasPresentNode ? 1 : 0);
    const width = Math.max(820, padX * 2 + Math.max(0, totalNodes - 1) * spacing);
    const midY = 185;

    const allPoints: { x: number; y: number }[] = Array.from({ length: totalNodes }, (_, i) => {
      const x =
        totalNodes <= 1
          ? width / 2
          : padX + (i * (width - padX * 2)) / Math.max(1, totalNodes - 1);
      const wave = Math.sin(i * 1.35 + 0.5) * 32;
      return { x, y: midY + wave };
    });

    let cursor = 0;
    const rootPoint = hasRootNode ? allPoints[cursor++] : null;
    const dayPoints = dayClusters.map(() => allPoints[cursor++]);
    const presentPoint = hasPresentNode ? allPoints[cursor++] : null;

    // Build sweeping smooth cubic Bézier main vine path
    let mainPath = '';
    if (allPoints.length === 0) {
      mainPath = `M 40 ${midY} C 240 ${midY - 45}, 560 ${midY + 45}, ${width - 40} ${midY}`;
    } else if (allPoints.length === 1) {
      const p = allPoints[0];
      mainPath = `M 40 ${midY + 24} C ${p.x - 160} ${midY - 34}, ${p.x - 70} ${p.y + 18}, ${p.x} ${p.y} C ${p.x + 90} ${p.y - 24}, ${width - 140} ${midY + 32}, ${width - 40} ${midY - 16}`;
    } else {
      const first = allPoints[0];
      const last = allPoints[allPoints.length - 1];
      mainPath = `M 28 ${first.y + 16} C ${first.x - 45} ${first.y - 10}, ${first.x - 24} ${first.y}, ${first.x} ${first.y}`;
      for (let i = 0; i < allPoints.length - 1; i++) {
        const a = allPoints[i];
        const b = allPoints[i + 1];
        const cx1 = a.x + (b.x - a.x) * 0.45;
        const cx2 = a.x + (b.x - a.x) * 0.55;
        mainPath += ` C ${cx1} ${a.y - 14}, ${cx2} ${b.y + 14}, ${b.x} ${b.y}`;
      }
      mainPath += ` C ${last.x + 36} ${last.y - 12}, ${width - 52} ${last.y + 12}, ${width - 24} ${last.y - 14}`;
    }

    // Month dividers between days crossing a month boundary
    const monthDividers: MonthDivider[] = [];
    for (let i = 1; i < dayClusters.length; i++) {
      if (
        dayClusters[i].monthKey &&
        dayClusters[i - 1].monthKey &&
        dayClusters[i].monthKey !== dayClusters[i - 1].monthKey
      ) {
        const midX = (dayPoints[i - 1].x + dayPoints[i].x) / 2;
        monthDividers.push({ x: midX, label: dayClusters[i].monthLabel });
      }
    }

    const branches: DayBranch[] = dayClusters.map((cluster, dayIdx) => {
      const anchor = dayPoints[dayIdx];
      const goUp = dayIdx % 2 === 0;
      const dir = goUp ? -1 : 1;
      const n = cluster.tasks.length;

      const blossoms: BlossomNode[] = cluster.tasks.map((task, ti) => {
        const spread = n === 1 ? 0 : (ti / (n - 1) - 0.5) * Math.min(130, 42 * n);
        const tierOffset = (ti % 2) * 26 + Math.floor(ti / 4) * 22;
        const reach = 62 + tierOffset;
        const cx = anchor.x + spread;
        const cy = Math.max(44, Math.min(svgHeight - 46, anchor.y + dir * reach));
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
          delayMs: 120 + Math.min(dayIdx * 45 + ti * 30, 560),
        };
      });

      const leafDir = -dir;
      const cn = cluster.commits.length;
      const leaves: CommitLeafNode[] = cluster.commits.map((commit, ci) => {
        const spread = cn === 1 ? 0 : (ci / (cn - 1) - 0.5) * Math.min(136, 32 * cn);
        const tierOffset = (ci % 2) * 22 + Math.floor(ci / 5) * 18;
        const reach = 50 + tierOffset;
        const cx = anchor.x + spread;
        const cy = Math.max(36, Math.min(svgHeight - 36, anchor.y + leafDir * reach));
        const ctrlX = anchor.x + spread * 0.4;
        const ctrlY = anchor.y + leafDir * (reach * 0.52);
        const stemPath = `M ${anchor.x} ${anchor.y} Q ${ctrlX} ${ctrlY}, ${cx} ${cy}`;
        return {
          commit,
          cx,
          cy,
          size: commitLeafSize(commit),
          stemPath,
          delayMs: 160 + Math.min(dayIdx * 45 + ci * 24, 600),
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

    return { width, mainPath, rootPoint, presentPoint, branches, monthDividers };
  });

  function scrollToTarget(target: FolioTarget) {
    if (!scrollEl) return;
    let targetX: number | null = null;
    if (target.kind === 'root' && vineGeometry.rootPoint) {
      targetX = vineGeometry.rootPoint.x;
    } else if (target.kind === 'present' && vineGeometry.presentPoint) {
      targetX = vineGeometry.presentPoint.x;
    } else if (target.kind === 'day') {
      const b = vineGeometry.branches.find((br) => br.cluster.dateKey === target.dateKey);
      if (b) targetX = b.stemX;
    }
    if (targetX !== null) {
      const dest = Math.max(0, targetX - scrollEl.clientWidth / 2);
      scrollEl.scrollTo({ left: dest, behavior: 'smooth' });
    }
  }

  function selectStop(target: FolioTarget, shouldScroll = false) {
    selectedTarget = target;
    if (target.kind !== 'day') {
      expandedCommitHash = null;
    }
    if (shouldScroll) scrollToTarget(target);
  }

  function showTooltip(
    e: MouseEvent | FocusEvent,
    data: Omit<TooltipState, 'x' | 'y' | 'placement'>
  ) {
    const el = e.currentTarget as Element | null;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const rawX = rect.left + rect.width / 2;
    const clampedX = Math.max(156, Math.min(window.innerWidth - 156, rawX));
    const placeBelow = rect.top < 118;
    tooltip = {
      ...data,
      x: clampedX,
      y: placeBelow ? rect.bottom + 10 : rect.top - 10,
      placement: placeBelow ? 'bottom' : 'top',
    };
  }

  function clearTooltip() {
    tooltip = null;
    hoveredTaskId = null;
    hoveredCommitHash = null;
  }

  async function inspectCommit(commit: GitCommit, dateKey: string, toggleIfSame: boolean) {
    selectedTarget = { kind: 'day', dateKey };
    if (toggleIfSame && expandedCommitHash === commit.hash) {
      expandedCommitHash = null;
      return;
    }
    expandedCommitHash = commit.hash;
    if (commitDetailCache[commit.hash] || !projectPath) return;

    loadingCommitHash = commit.hash;
    try {
      const detail = await api.getCommitDetail(projectPath, commit.hash);
      if (detail && detail.hash) {
        commitDetailCache = { ...commitDetailCache, [commit.hash]: detail };
      }
    } finally {
      if (loadingCommitHash === commit.hash) loadingCommitHash = null;
    }
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    const activeEl = document.activeElement;
    if (
      activeEl instanceof HTMLInputElement ||
      activeEl instanceof HTMLTextAreaElement ||
      activeEl instanceof HTMLSelectElement
    ) {
      return;
    }
    if (navStops.length === 0) return;

    const currentIdx = navStops.findIndex((s) =>
      s.kind === 'day' && selectedTarget?.kind === 'day'
        ? s.dateKey === selectedTarget.dateKey
        : s.kind === selectedTarget?.kind
    );

    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      const nextIdx = currentIdx > 0 ? currentIdx - 1 : 0;
      selectStop(navStops[nextIdx], true);
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      const nextIdx =
        currentIdx >= 0 && currentIdx < navStops.length - 1
          ? currentIdx + 1
          : navStops.length - 1;
      selectStop(navStops[nextIdx], true);
    } else if (e.key === 'Home') {
      e.preventDefault();
      selectStop(navStops[0], true);
    } else if (e.key === 'End') {
      e.preventDefault();
      selectStop(navStops[navStops.length - 1], true);
    } else if (e.key === '/') {
      e.preventDefault();
      searchInputEl?.focus();
    }
  }

  onMount(() => {
    if (scrollEl) {
      scrollEl.scrollLeft = scrollEl.scrollWidth;
    }
    return () => {
      if (copiedTimer) window.clearTimeout(copiedTimer);
    };
  });
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<section class="chronicle-wrap" aria-label="{board.project.name} Completed Work Conservatory">
  {#if doneTasks.length === 0 && gitCommits.length === 0 && !hasRootNode}
    <div class="empty-conservatory">
      <span class="empty-seed" aria-hidden="true">❀</span>
      <h2>The Vine Awaits Its First Bloom</h2>
      <p>Complete a task or make a Git commit and your work will unfurl here in the Conservatory.</p>
      <button type="button" class="kf-btn kf-btn-primary" onclick={onBack}>
        ← Return to Open Tasks
      </button>
    </div>
  {:else}
    <!-- Single Unified Control Strip: Search & Tag Filter (left) + Layer Toggles & Quick Jumps (right) -->
    <div class="chronicle-toolbar">
      <div class="search-box">
        <span class="search-icon" aria-hidden="true">⌕</span>
        <input
          bind:this={searchInputEl}
          type="search"
          class="search-input"
          placeholder="Search tasks, notes, commits, tags… (/)"
          bind:value={searchQuery}
          onkeydown={(e) => {
            if (e.key === 'Escape' && searchQuery) {
              e.preventDefault();
              e.stopPropagation();
              searchQuery = '';
            }
          }}
        />
        {#if searchQuery}
          <button
            type="button"
            class="search-clear"
            aria-label="Clear search"
            onclick={() => (searchQuery = '')}
          >
            ×
          </button>
        {/if}
      </div>

      {#if availableTags.length > 0}
        <select
          class="tag-select"
          aria-label="Filter by task tag"
          bind:value={selectedTag}
        >
          <option value="">All tags</option>
          {#each availableTags as tag (tag)}
            <option value={tag}>#{tag}</option>
          {/each}
        </select>
      {/if}

      {#if isFiltering}
        <span class="filter-count">{filterMatchCount} match{filterMatchCount === 1 ? '' : 'es'}</span>
        <button
          type="button"
          class="toolbar-btn"
          onclick={() => {
            searchQuery = '';
            selectedTag = '';
          }}
        >
          Reset
        </button>
      {/if}

      <div class="toolbar-spacer"></div>

      <div class="toolbar-right">
        <div class="chronicle-meta">
          <button
            type="button"
            class="layer-pill task-pill"
            class:is-off={!showTasks}
            aria-pressed={showTasks}
            title="Toggle completed tasks on vine"
            onclick={() => (showTasks = !showTasks)}
          >
            ✦ {doneTasks.length} task{doneTasks.length === 1 ? '' : 's'}
          </button>
          {#if gitCommits.length > 0}
            <button
              type="button"
              class="layer-pill git-pill"
              class:is-off={!showCommits}
              aria-pressed={showCommits}
              title="Toggle Git commits on vine"
              onclick={() => (showCommits = !showCommits)}
            >
              ⎇ {gitCommits.length} commit{gitCommits.length === 1 ? '' : 's'}
            </button>
          {/if}
          <span class="meta-days">{dayClusters.length}d</span>
        </div>

        <span class="toolbar-sep" aria-hidden="true"></span>

        <div class="jump-group">
          {#if hasRootNode}
            <button
              type="button"
              class="toolbar-btn"
              class:is-active={selectedTarget?.kind === 'root'}
              title="Jump to Repository Genesis (Home)"
              onclick={() => selectStop({ kind: 'root' }, true)}
            >
              ⏮ Root
            </button>
          {/if}
          <button
            type="button"
            class="toolbar-btn"
            title="Previous stop (←)"
            onclick={() => {
              const idx = navStops.findIndex((s) =>
                s.kind === 'day' && selectedTarget?.kind === 'day'
                  ? s.dateKey === selectedTarget.dateKey
                  : s.kind === selectedTarget?.kind
              );
              if (idx > 0) selectStop(navStops[idx - 1], true);
            }}
          >
            ←
          </button>
          <button
            type="button"
            class="toolbar-btn"
            title="Next stop (→)"
            onclick={() => {
              const idx = navStops.findIndex((s) =>
                s.kind === 'day' && selectedTarget?.kind === 'day'
                  ? s.dateKey === selectedTarget.dateKey
                  : s.kind === selectedTarget?.kind
              );
              if (idx >= 0 && idx < navStops.length - 1) selectStop(navStops[idx + 1], true);
            }}
          >
            →
          </button>
          {#if hasPresentNode}
            <button
              type="button"
              class="toolbar-btn"
              class:is-active={selectedTarget?.kind === 'present'}
              title="Jump to Present / In-Flight Work (End)"
              onclick={() => selectStop({ kind: 'present' }, true)}
            >
              Now ⏭
            </button>
          {/if}
        </div>
      </div>
    </div>

    <!-- Living Horta Vine Conservatory Canvas -->
    <div
      class="vine-stage kf-scroll"
      bind:this={scrollEl}
      onscroll={() => (tooltip = null)}
    >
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

        <!-- Month boundary dividers -->
        {#each vineGeometry.monthDividers as div (div.label + div.x)}
          <g class="month-divider" aria-hidden="true">
            <line
              x1={div.x}
              y1="26"
              x2={div.x}
              y2={svgHeight - 22}
              stroke="rgba(246, 211, 136, 0.16)"
              stroke-width="1"
              stroke-dasharray="4 4"
            />
            <text x={div.x} y="22" text-anchor="middle" class="month-label">
              {div.label}
            </text>
          </g>
        {/each}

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

        <!-- Far-Left Git Repository Genesis "Root" Node -->
        {#if vineGeometry.rootPoint && rootCommit}
          {@const rp = vineGeometry.rootPoint}
          {@const isRootSelected = selectedTarget?.kind === 'root'}
          <g
            class="bookend-node root-node"
            class:is-selected={isRootSelected}
            role="button"
            tabindex="0"
            aria-label="Repository Genesis: {rootCommit.subject}"
            onmouseenter={(e) =>
              showTooltip(e, {
                accent: 'root',
                badge: '❖ Repo Genesis',
                title: rootCommit.subject,
                meta: `${formatDayLabels(isoDayKey(rootCommit.date)).full} · ${pulseStats.repoAgeLabel}`,
                hint: `${chronicle?.stats.commit_count ?? 0} lifetime commits · Click for Repo Folio`,
              })}
            onmouseleave={clearTooltip}
            onclick={() => selectStop({ kind: 'root' })}
            onkeydown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                selectStop({ kind: 'root' });
              }
            }}
          >
            <!-- Subtle grounding root tendrils -->
            <path
              d="M {rp.x} {rp.y + 10} Q {rp.x - 16} {rp.y + 26}, {rp.x - 26} {rp.y + 34} M {rp.x} {rp.y + 10} Q {rp.x + 14} {rp.y + 26}, {rp.x + 22} {rp.y + 34}"
              fill="none"
              stroke="rgba(220, 162, 72, 0.5)"
              stroke-width="1.4"
              stroke-linecap="round"
            />
            <circle
              cx={rp.x}
              cy={rp.y}
              r={isRootSelected ? 17 : 14}
              fill="rgba(220, 162, 72, 0.16)"
            />
            <polygon
              points="{rp.x},{rp.y - 11} {rp.x + 11},{rp.y} {rp.x},{rp.y + 11} {rp.x - 11},{rp.y}"
              fill="#15282c"
              stroke={isRootSelected ? '#46d9ec' : '#f6d388'}
              stroke-width="2"
            />
            <circle
              cx={rp.x}
              cy={rp.y}
              r="3.5"
              fill={isRootSelected ? '#46d9ec' : '#f6d388'}
            />
            <text
              x={rp.x}
              y={rp.y - 18}
              text-anchor="middle"
              class="bookend-label"
              class:active={isRootSelected}
            >
              ROOT
            </text>
            <text x={rp.x} y={rp.y + 46} text-anchor="middle" class="day-label">
              {formatDayLabels(isoDayKey(rootCommit.date)).short}
            </text>
          </g>
        {/if}

        <!-- Day Branches & Glowing Jewel Blossoms -->
        {#each vineGeometry.branches as branch (branch.cluster.dateKey)}
          {@const isSelectedDay =
            selectedTarget?.kind === 'day' && selectedTarget.dateKey === branch.cluster.dateKey}
          <g class="day-group" class:selected-day={isSelectedDay}>
            <!-- Task tendrils -->
            {#if showTasks}
              {#each branch.blossoms as b (b.task.id)}
                {@const dimmed = isFiltering && !taskMatchesFilter(b.task)}
                <path
                  class="tendril-stroke"
                  class:is-dimmed={dimmed}
                  d={b.stemPath}
                  fill="none"
                  stroke={isSelectedDay ? '#46d9ec' : 'rgba(246, 211, 136, 0.65)'}
                  stroke-width={isSelectedDay ? '1.7' : '1.25'}
                />
              {/each}
            {/if}

            <!-- Commit tendrils -->
            {#if showCommits}
              {#each branch.leaves as lf (lf.commit.hash)}
                {@const dimmed = isFiltering && !commitMatchesFilter(lf.commit)}
                <path
                  class="tendril-stroke git-tendril"
                  class:is-dimmed={dimmed}
                  d={lf.stemPath}
                  fill="none"
                  stroke={isSelectedDay ? '#6be0b0' : 'rgba(107, 181, 148, 0.55)'}
                  stroke-width={isSelectedDay ? '1.35' : '1.05'}
                  stroke-dasharray="3 2.5"
                />
              {/each}
            {/if}

            <!-- Release / Git tag badge on the day branch -->
            {#if branch.cluster.tags.length > 0}
              <g class="tag-milestone" aria-hidden="true">
                <rect
                  x={branch.stemX - 28}
                  y={branch.goUp ? branch.stemY + 30 : branch.stemY - 38}
                  width="56"
                  height="15"
                  rx="7.5"
                  fill="rgba(220, 162, 72, 0.2)"
                  stroke="#f6d388"
                  stroke-width="1"
                />
                <text
                  x={branch.stemX}
                  y={branch.goUp ? branch.stemY + 41 : branch.stemY - 27}
                  text-anchor="middle"
                  class="tag-milestone-text"
                >
                  🏷 {branch.cluster.tags[0]}
                </text>
              </g>
            {/if}

            <!-- Day Stem Medallion -->
            <g
              class="day-node"
              role="button"
              tabindex="0"
              aria-label="Inspect {branch.cluster.fullLabel}: {branch.cluster.tasks.length} tasks, {branch.cluster.commits.length} commits"
              onmouseenter={(e) =>
                showTooltip(e, {
                  accent: 'day',
                  badge: `❧ ${branch.cluster.label}`,
                  title: branch.cluster.fullLabel,
                  meta: `${branch.cluster.tasks.length} task${branch.cluster.tasks.length === 1 ? '' : 's'} · ${branch.cluster.commits.length} commit${branch.cluster.commits.length === 1 ? '' : 's'}${branch.cluster.tags.length > 0 ? ` · ${branch.cluster.tags.join(', ')}` : ''}`,
                  hint: 'Click to inspect day folio',
                })}
              onmouseleave={clearTooltip}
              onclick={() => selectStop({ kind: 'day', dateKey: branch.cluster.dateKey })}
              onkeydown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  selectStop({ kind: 'day', dateKey: branch.cluster.dateKey });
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
            {#if showCommits}
              {#each branch.leaves as lf (lf.commit.hash)}
                {@const dimmed = isFiltering && !commitMatchesFilter(lf.commit)}
                {@const linkedHighlight = highlightedCommitHashes.has(lf.commit.hash)}
                {@const linkedTasks = links.commitToTasks.get(lf.commit.hash) ?? []}
                <g
                  class="commit-leaf-node"
                  class:is-dimmed={dimmed}
                  class:is-linked-highlight={linkedHighlight}
                  style="--bloom-delay: {lf.delayMs}ms"
                  role="button"
                  tabindex="0"
                  aria-label="Git commit {lf.commit.short_hash}: {lf.commit.subject} ({branch.cluster.fullLabel})"
                  onmouseenter={(e) => {
                    hoveredTaskId = null;
                    hoveredCommitHash = lf.commit.hash;
                    const statParts: string[] = [];
                    if (lf.commit.insertions) statParts.push(`+${lf.commit.insertions}`);
                    if (lf.commit.deletions) statParts.push(`-${lf.commit.deletions}`);
                    const statStr =
                      statParts.length > 0
                        ? ` · ${statParts.join(' ')} (${lf.commit.files_changed ?? 0}f)`
                        : '';
                    const linkStr =
                      linkedTasks.length > 0
                        ? ` · Linked: ${linkedTasks.map((t) => t.id).join(', ')}`
                        : '';
                    showTooltip(e, {
                      accent: 'git',
                      badge: `⎇ ${lf.commit.short_hash}${lf.commit.is_merge ? ' · merge' : ''}`,
                      title: lf.commit.subject,
                      meta: `${lf.commit.author} · ${formatCommitTime(lf.commit.date)}${statStr}`,
                      hint: `Click to inspect diff${linkStr}`,
                    });
                  }}
                  onmouseleave={clearTooltip}
                  onclick={() => inspectCommit(lf.commit, branch.cluster.dateKey, false)}
                  onkeydown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      inspectCommit(lf.commit, branch.cluster.dateKey, false);
                    }
                  }}
                >
                  {#if linkedHighlight}
                    <circle
                      cx={lf.cx}
                      cy={lf.cy}
                      r={lf.size + 6}
                      fill="none"
                      stroke="#46d9ec"
                      stroke-width="1.6"
                    />
                  {/if}
                  <polygon
                    points="{lf.cx},{lf.cy - lf.size - 3} {lf.cx + lf.size + 2},{lf.cy} {lf.cx},{lf.cy + lf.size + 3} {lf.cx - lf.size - 2},{lf.cy}"
                    fill="#2f9e7a"
                    opacity="0.22"
                  />
                  <polygon
                    points="{lf.cx},{lf.cy - lf.size} {lf.cx + lf.size * 0.78},{lf.cy} {lf.cx},{lf.cy + lf.size} {lf.cx - lf.size * 0.78},{lf.cy}"
                    fill={expandedCommitHash === lf.commit.hash ? '#46d9ec' : '#2f9e7a'}
                    fill-opacity="0.88"
                    stroke="#a8f0cf"
                    stroke-width="1.2"
                    stroke-linejoin="round"
                  />
                  <circle cx={lf.cx} cy={lf.cy} r="1.9" fill="#e6fff4" opacity="0.92" />
                </g>
              {/each}
            {/if}

            <!-- Individual Task Jewel Blossoms -->
            {#if showTasks}
              {#each branch.blossoms as b (b.task.id)}
                {@const dimmed = isFiltering && !taskMatchesFilter(b.task)}
                {@const linkedHighlight = highlightedTaskIds.has(b.task.id)}
                {@const linkedCommits = links.taskToCommits.get(b.task.id) ?? []}
                <g
                  class="blossom-node"
                  class:is-dimmed={dimmed}
                  class:is-linked-highlight={linkedHighlight}
                  style="--bloom-delay: {b.delayMs}ms"
                  role="button"
                  tabindex="0"
                  aria-label="{b.task.id}: {b.task.title} (landed {branch.cluster.fullLabel})"
                  onmouseenter={(e) => {
                    hoveredCommitHash = null;
                    hoveredTaskId = b.task.id;
                    const tagStr =
                      b.task.tags && b.task.tags.length > 0
                        ? ` · ${b.task.tags.map((t) => `#${t}`).join(' ')}`
                        : '';
                    const linkStr =
                      linkedCommits.length > 0
                        ? ` · ${linkedCommits.length} linked commit${linkedCommits.length === 1 ? '' : 's'}`
                        : '';
                    showTooltip(e, {
                      accent: 'task',
                      badge: `✦ ${b.task.id} · ${b.task.priority}`,
                      title: b.task.title,
                      meta: `${branch.cluster.fullLabel}${tagStr}`,
                      hint: `Click blossom for full notes${linkStr}`,
                    });
                  }}
                  onmouseleave={clearTooltip}
                  onclick={() => {
                    selectStop({ kind: 'day', dateKey: branch.cluster.dateKey });
                    onSelectTask(b.task);
                  }}
                  onkeydown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      selectStop({ kind: 'day', dateKey: branch.cluster.dateKey });
                      onSelectTask(b.task);
                    }
                  }}
                >
                  {#if linkedHighlight}
                    <circle
                      cx={b.cx}
                      cy={b.cy}
                      r={b.r + 7}
                      fill="none"
                      stroke="#6be0b0"
                      stroke-width="1.6"
                    />
                  {/if}
                  <circle cx={b.cx} cy={b.cy} r={b.r + 4.5} fill={b.color} opacity="0.22" />
                  <circle
                    cx={b.cx}
                    cy={b.cy}
                    r={b.r}
                    fill={b.color}
                    fill-opacity="0.78"
                    stroke="#f6d388"
                    stroke-width="1.4"
                  />
                  <circle cx={b.cx} cy={b.cy} r={b.r * 0.34} fill="#fffdf7" opacity="0.92" />
                </g>
              {/each}
            {/if}
          </g>
        {/each}

        <!-- Far-Right Growing Tip ("Now") Node -->
        {#if vineGeometry.presentPoint}
          {@const pp = vineGeometry.presentPoint}
          {@const isPresentSelected = selectedTarget?.kind === 'present'}
          <g
            class="bookend-node present-node"
            class:is-selected={isPresentSelected}
            role="button"
            tabindex="0"
            aria-label="Present working state on {chronicle?.stats.branch || 'workspace'}"
            onmouseenter={(e) =>
              showTooltip(e, {
                accent: 'present',
                badge: `◈ Now${chronicle?.stats.branch ? ` · ${chronicle.stats.branch}` : ''}`,
                title: nextReadyTask
                  ? `Next: ${nextReadyTask.id} — ${nextReadyTask.title}`
                  : activeTasks.length > 0
                    ? `${activeTasks.length} active task${activeTasks.length === 1 ? '' : 's'} in flight`
                    : 'Current working tree',
                meta: `${activeTasks.length} active · ${chronicle?.stats.dirty_count ?? 0} uncommitted change${(chronicle?.stats.dirty_count ?? 0) === 1 ? '' : 's'}`,
                hint: 'Click to inspect live status',
              })}
            onmouseleave={clearTooltip}
            onclick={() => selectStop({ kind: 'present' })}
            onkeydown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                selectStop({ kind: 'present' });
              }
            }}
          >
            <circle
              cx={pp.x}
              cy={pp.y}
              r={isPresentSelected ? 17 : 13}
              fill="rgba(70, 217, 236, 0.16)"
            />
            <circle
              cx={pp.x}
              cy={pp.y}
              r="9"
              fill="#0a242c"
              stroke={isPresentSelected ? '#f6d388' : '#46d9ec'}
              stroke-width="2"
            />
            <circle cx={pp.x} cy={pp.y} r="3.4" fill="#46d9ec" />
            <text
              x={pp.x}
              y={pp.y - 18}
              text-anchor="middle"
              class="bookend-label present-label"
              class:active={isPresentSelected}
            >
              NOW
            </text>
            {#if chronicle?.stats.branch}
              <text x={pp.x} y={pp.y + 24} text-anchor="middle" class="day-label">
                {chronicle.stats.branch}
              </text>
            {/if}
          </g>
        {/if}
      </svg>
    </div>

    <!-- Bottom Illuminated Folio (Fixed-height region; hover tooltip never shifts this!) -->
    <div class="folio-panel">
      {#if selectedTarget?.kind === 'root' && rootCommit && chronicle}
        <!-- Repository Genesis & Conservatory Pulse Folio -->
        <div class="day-folio genesis-folio">
          <div class="folio-header">
            <h2 class="folio-date">
              ❖ Repository Genesis · {formatDayLabels(isoDayKey(rootCommit.date)).full}
            </h2>
            <div class="folio-header-right">
              {#if pulseStats.repoAgeLabel}
                <span class="folio-pill">{pulseStats.repoAgeLabel}</span>
              {/if}
              {#if chronicle.remote_url}
                <span class="folio-pill remote-pill">{cleanRemoteURL(chronicle.remote_url)}</span>
              {/if}
            </div>
          </div>

          <div class="genesis-grid kf-scroll">
            <div class="genesis-card">
              <div class="genesis-card-label">Initial Commit</div>
              <div class="genesis-commit-row">
                <span class="folio-git-hash">⎇ {rootCommit.short_hash}</span>
                <strong class="genesis-commit-subject">{rootCommit.subject}</strong>
              </div>
              <div class="folio-git-meta">
                Founded by {rootCommit.author} · {formatCommitTime(rootCommit.date)}
              </div>
              {#if chronicle.contributors.length > 0}
                <div class="genesis-contrib-row">
                  {#each chronicle.contributors.slice(0, 4) as contrib (contrib.name)}
                    <span class="mini-chip">{contrib.name} ({contrib.commits})</span>
                  {/each}
                </div>
              {/if}
            </div>

            <div class="genesis-card">
              <div class="genesis-card-label">Conservatory Pulse</div>
              <div class="pulse-metrics">
                <div class="pulse-stat">
                  <span class="pulse-val">{chronicle.stats.commit_count}</span>
                  <span class="pulse-lbl">Total commits</span>
                </div>
                <div class="pulse-stat">
                  <span class="pulse-val">{pulseStats.currentStreak}d / {pulseStats.longestStreak}d</span>
                  <span class="pulse-lbl">Current / Best streak</span>
                </div>
                {#if pulseStats.peakDay}
                  <button
                    type="button"
                    class="pulse-stat pulse-btn"
                    title="Jump to Peak Day"
                    onclick={() =>
                      pulseStats.peakDay &&
                      selectStop({ kind: 'day', dateKey: pulseStats.peakDay.dateKey }, true)}
                  >
                    <span class="pulse-val">{pulseStats.peakDay.label} ({pulseStats.peakDay.count})</span>
                    <span class="pulse-lbl">Peak day ↗</span>
                  </button>
                {/if}
                <div class="pulse-stat">
                  <span class="pulse-val">
                    {chronicle.stats.tracked_files}f · {chronicle.stats.total_lines.toLocaleString()}L
                  </span>
                  <span class="pulse-lbl">Tracked codebase</span>
                </div>
              </div>
              {#if chronicle.stats.languages.length > 0}
                <div class="lang-bar" aria-label="Language breakdown">
                  {#each chronicle.stats.languages as lang (lang.name)}
                    <span
                      class="lang-seg"
                      style="width: {Math.max(lang.percent, 2)}%; background: {lang.color}"
                      title="{lang.name}: {lang.percent}% ({lang.lines.toLocaleString()} lines)"
                    ></span>
                  {/each}
                </div>
                <div class="lang-legend">
                  {#each chronicle.stats.languages.slice(0, 4) as lang (lang.name)}
                    <span class="lang-item">
                      <span class="lang-dot" style="background: {lang.color}"></span>
                      {lang.name} {lang.percent}%
                    </span>
                  {/each}
                </div>
              {/if}
            </div>
          </div>
        </div>
      {:else if selectedTarget?.kind === 'present'}
        <!-- Present / Growing Tip Folio -->
        <div class="day-folio present-folio">
          <div class="folio-header">
            <h2 class="folio-date">
              ◈ Present · {chronicle?.stats.branch || 'Workspace'}
            </h2>
            <div class="folio-header-right">
              <span class="folio-count">
                {activeTasks.length} active · {chronicle?.stats.dirty_count ?? 0} uncommitted
              </span>
              <button type="button" class="reopen-btn" onclick={onBack}>
                ← Open Tasks
              </button>
            </div>
          </div>

          <div class="genesis-grid kf-scroll">
            <div class="genesis-card">
              <div class="genesis-card-label">In-Flight & Next Tasks</div>
              {#if activeTasks.length === 0 && !nextReadyTask}
                <div class="folio-git-meta">No active or queued tasks on the board.</div>
              {:else}
                <ul role="list" class="mini-list">
                  {#each activeTasks as task (task.id)}
                    <li>
                      <button
                        type="button"
                        class="mini-link-row"
                        onclick={() => onSelectTask(task)}
                      >
                        <span class="folio-id">● {task.id}</span>
                        <span class="mini-link-title">{task.title}</span>
                        <span class="mini-chip">active</span>
                      </button>
                    </li>
                  {/each}
                  {#if nextReadyTask}
                    <li>
                      <button
                        type="button"
                        class="mini-link-row"
                        onclick={() => onSelectTask(nextReadyTask)}
                      >
                        <span class="folio-id">→ {nextReadyTask.id}</span>
                        <span class="mini-link-title">{nextReadyTask.title}</span>
                        <span class="mini-chip">next</span>
                      </button>
                    </li>
                  {/if}
                </ul>
              {/if}
            </div>

            <div class="genesis-card">
              <div class="genesis-card-label">Working Tree</div>
              {#if !isGitRepo}
                <div class="folio-git-meta">Not a Git repository.</div>
              {:else if (chronicle?.dirty_files.length ?? 0) === 0}
                <div class="folio-git-meta">Clean working tree on <code>{chronicle?.stats.branch}</code>.</div>
              {:else}
                <ul role="list" class="dirty-list">
                  {#each chronicle?.dirty_files ?? [] as df (df)}
                    <li class="dirty-item">{df}</li>
                  {/each}
                </ul>
              {/if}
            </div>
          </div>
        </div>
      {:else if selectedCluster}
        <!-- Selected Day Illuminated Folio -->
        {@const visibleTasks = showTasks
          ? selectedCluster.tasks.filter((t) => !isFiltering || taskMatchesFilter(t))
          : []}
        {@const visibleCommits = showCommits
          ? selectedCluster.commits.filter((c) => !isFiltering || commitMatchesFilter(c))
          : []}
        <div class="day-folio">
          <div class="folio-header">
            <div class="folio-title-group">
              <h2 class="folio-date">❧ {selectedCluster.fullLabel}</h2>
              {#each selectedCluster.tags as tag (tag)}
                <span class="folio-pill tag-pill">🏷 {tag}</span>
              {/each}
            </div>

            <div class="folio-header-right">
              <span class="folio-count">
                {#if visibleTasks.length > 0}
                  {visibleTasks.length} task{visibleTasks.length === 1 ? '' : 's'}
                {/if}
                {#if visibleTasks.length > 0 && visibleCommits.length > 0}
                  ·
                {/if}
                {#if visibleCommits.length > 0}
                  <span class="folio-git-count">
                    {visibleCommits.length} git commit{visibleCommits.length === 1 ? '' : 's'}
                  </span>
                {/if}
              </span>
              <button
                type="button"
                class="reopen-btn"
                title="Copy Markdown recap for this day"
                onclick={() =>
                  selectedCluster &&
                  copyText(
                    formatDayRecapMarkdown(selectedCluster, board.project.name),
                    `recap-${selectedCluster.dateKey}`
                  )}
              >
                {copiedKey === `recap-${selectedCluster.dateKey}` ? '✓ Copied' : '⧉ Copy Recap'}
              </button>
            </div>
          </div>

          <ul role="list" class="folio-list kf-scroll">
            {#if visibleTasks.length === 0 && visibleCommits.length === 0}
              <li class="folio-empty-msg">No items match the current layer/search filter on this day.</li>
            {/if}

            {#each visibleTasks as task (task.id)}
              {@const linkedCommits = links.taskToCommits.get(task.id) ?? []}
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
                {#if linkedCommits.length > 0}
                  <div class="cross-links">
                    {#each linkedCommits.slice(0, 2) as lc (lc.hash)}
                      <button
                        type="button"
                        class="cross-link-chip git-chip"
                        title="Inspect linked commit {lc.short_hash}: {lc.subject}"
                        onclick={() => inspectCommit(lc, isoDayKey(lc.date), false)}
                      >
                        ⎇ {lc.short_hash}
                      </button>
                    {/each}
                  </div>
                {/if}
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

            {#each visibleCommits as commit (commit.hash)}
              {@const isExpanded = expandedCommitHash === commit.hash}
              {@const detail = commitDetailCache[commit.hash]}
              {@const linkedTasks = links.commitToTasks.get(commit.hash) ?? []}
              <li class="folio-item git-folio-item" class:is-expanded={isExpanded}>
                <div class="git-item-main">
                  <button
                    type="button"
                    class="folio-git-row"
                    aria-expanded={isExpanded}
                    onclick={() =>
                      selectedCluster &&
                      inspectCommit(commit, selectedCluster.dateKey, true)}
                  >
                    <span class="folio-git-hash">⎇ {commit.short_hash}</span>
                    <span class="folio-copy">
                      <span class="folio-git-subject">{commit.subject}</span>
                      <span class="folio-git-meta">
                        {commit.author} · {formatCommitTime(commit.date)}
                        {#if commit.files_changed || commit.insertions || commit.deletions}
                          ·
                          <span class="diff-ins">+{commit.insertions ?? 0}</span>
                          <span class="diff-del">-{commit.deletions ?? 0}</span>
                          ({commit.files_changed ?? 0}f)
                        {/if}
                      </span>
                    </span>
                  </button>

                  <div class="git-row-actions">
                    {#each commit.tags ?? [] as tag (tag)}
                      <span class="mini-chip tag-chip">🏷 {tag}</span>
                    {/each}
                    {#if commit.is_merge}
                      <span class="mini-chip">⑂ merge</span>
                    {/if}
                    {#each linkedTasks as lt (lt.id)}
                      <button
                        type="button"
                        class="cross-link-chip task-chip"
                        title="Open linked task {lt.id}: {lt.title}"
                        onclick={() => onSelectTask(lt)}
                      >
                        ✦ {lt.id}
                      </button>
                    {/each}
                    <button
                      type="button"
                      class="reopen-btn"
                      title="Copy commit SHA"
                      onclick={() => copyText(commit.hash, `sha-${commit.hash}`)}
                    >
                      {copiedKey === `sha-${commit.hash}` ? '✓ SHA' : 'Copy SHA'}
                    </button>
                  </div>
                </div>

                {#if isExpanded}
                  <div class="commit-detail-box">
                    {#if loadingCommitHash === commit.hash && !detail}
                      <div class="folio-git-meta">Loading commit details…</div>
                    {:else if detail}
                      {#if detail.body}
                        <pre class="commit-body">{detail.body}</pre>
                      {/if}
                      {#if detail.files.length > 0}
                        <ul role="list" class="commit-files-list">
                          {#each detail.files as f (f.path)}
                            <li class="commit-file-row">
                              <span class="commit-file-path">{f.path}</span>
                              <span class="commit-file-stat">
                                {#if f.binary}
                                  binary
                                {:else}
                                  <span class="diff-ins">+{f.insertions}</span>
                                  <span class="diff-del">-{f.deletions}</span>
                                {/if}
                              </span>
                            </li>
                          {/each}
                        </ul>
                      {:else}
                        <div class="folio-git-meta">No file changes recorded.</div>
                      {/if}
                    {/if}
                  </div>
                {/if}
              </li>
            {/each}
          </ul>
        </div>
      {/if}
    </div>
  {/if}
</section>

<!-- Floating Zero-Layout-Shift Tooltip -->
{#if tooltip}
  <div
    class="vine-tooltip accent-{tooltip.accent} placement-{tooltip.placement}"
    style="left: {tooltip.x}px; top: {tooltip.y}px;"
    role="tooltip"
  >
    <div class="tooltip-badge">{tooltip.badge}</div>
    <div class="tooltip-title">{tooltip.title}</div>
    {#if tooltip.meta}
      <div class="tooltip-meta">{tooltip.meta}</div>
    {/if}
    {#if tooltip.hint}
      <div class="tooltip-hint">{tooltip.hint}</div>
    {/if}
  </div>
{/if}

<style>
  .chronicle-wrap {
    position: relative;
    z-index: 2;
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    padding: 6px 20px 14px;
    gap: 8px;
  }

  .chronicle-meta {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--kf-ivory-soft);
  }

  .layer-pill {
    border: 1px solid rgba(246, 211, 136, 0.36);
    background: rgba(12, 32, 38, 0.72);
    border-radius: 999px;
    padding: 3px 8px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    cursor: pointer;
    transition: opacity 140ms ease, border-color 140ms ease;
  }

  .layer-pill.task-pill {
    color: var(--kf-ochre);
  }

  .layer-pill.git-pill {
    color: #82e6be;
    border-color: rgba(107, 181, 148, 0.42);
  }

  .layer-pill.is-off {
    opacity: 0.38;
    text-decoration: line-through;
  }

  .meta-days {
    opacity: 0.78;
    padding-left: 2px;
  }

  /* Unified Single-Row Filter, Layer & Quick-Jump Toolbar */
  .chronicle-toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
    padding: 2px 2px 4px;
  }

  .toolbar-right {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .toolbar-sep {
    width: 1px;
    height: 16px;
    background: rgba(246, 211, 136, 0.25);
  }

  .search-box {
    position: relative;
    display: flex;
    align-items: center;
    width: 260px;
    max-width: 42vw;
  }

  .search-icon {
    position: absolute;
    left: 10px;
    font-size: 12px;
    color: var(--kf-ivory-dim);
    pointer-events: none;
  }

  .search-input {
    width: 100%;
    padding: 5px 24px 5px 26px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.3);
    background: rgba(7, 22, 27, 0.78);
    color: var(--kf-ivory);
    font-family: var(--font-sans);
    font-size: 12px;
    outline: none;
  }

  .search-input:focus {
    border-color: var(--kf-cerulean);
  }

  .search-clear {
    position: absolute;
    right: 6px;
    border: none;
    background: transparent;
    color: var(--kf-ivory-dim);
    cursor: pointer;
    font-size: 14px;
    line-height: 1;
    padding: 2px 4px;
  }

  .tag-select {
    padding: 5px 10px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.3);
    background: rgba(7, 22, 27, 0.84);
    color: var(--kf-ivory-soft);
    font-family: var(--font-mono);
    font-size: 11px;
    outline: none;
  }

  .filter-count {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-cerulean);
  }

  .toolbar-spacer {
    flex: 1;
  }

  .jump-group {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .toolbar-btn {
    border: 1px solid rgba(246, 211, 136, 0.28);
    background: rgba(8, 24, 30, 0.72);
    color: var(--kf-ivory-soft);
    border-radius: 999px;
    padding: 4px 10px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    cursor: pointer;
  }

  .toolbar-btn:hover,
  .toolbar-btn.is-active {
    border-color: var(--kf-cerulean);
    color: var(--kf-cerulean);
  }

  /* Vine Stage */
  .vine-stage {
    flex: 1;
    min-height: 220px;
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
      animation: hortaBloom 380ms cubic-bezier(0.16, 1, 0.3, 1) var(--bloom-delay, 160ms) both;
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
  .commit-leaf-node,
  .bookend-node {
    cursor: pointer;
    outline: none;
  }

  .blossom-node,
  .commit-leaf-node,
  .bookend-node,
  .tendril-stroke {
    transition: opacity 150ms ease, filter 140ms ease;
  }

  .is-dimmed {
    opacity: 0.16 !important;
  }

  .blossom-node:hover,
  .blossom-node:focus-visible,
  .blossom-node.is-linked-highlight {
    filter: brightness(1.32) drop-shadow(0 0 8px rgba(70, 217, 236, 0.75));
  }

  .commit-leaf-node:hover,
  .commit-leaf-node:focus-visible,
  .commit-leaf-node.is-linked-highlight {
    filter: brightness(1.32) drop-shadow(0 0 8px rgba(107, 224, 176, 0.8));
  }

  .bookend-node:hover,
  .bookend-node:focus-visible {
    filter: brightness(1.25) drop-shadow(0 0 8px rgba(246, 211, 136, 0.65));
  }

  .month-label {
    font-family: var(--font-mono);
    font-size: 9.5px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    fill: rgba(246, 211, 136, 0.55);
    user-select: none;
  }

  .bookend-label {
    font-family: var(--font-mono);
    font-size: 9.5px;
    font-weight: 700;
    letter-spacing: 0.12em;
    fill: var(--kf-ochre);
    user-select: none;
  }

  .bookend-label.present-label {
    fill: var(--kf-cerulean);
  }

  .bookend-label.active {
    fill: #fffdf7;
  }

  .tag-milestone-text {
    font-family: var(--font-mono);
    font-size: 8.5px;
    fill: var(--kf-ochre);
    user-select: none;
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

  /* Floating Zero-Layout-Shift Tooltip */
  .vine-tooltip {
    position: fixed;
    z-index: 60;
    pointer-events: none;
    max-width: 300px;
    padding: 8px 12px;
    border-radius: 12px;
    border: 1px solid rgba(246, 211, 136, 0.55);
    background: rgba(7, 21, 26, 0.96);
    box-shadow: 0 10px 26px rgba(0, 0, 0, 0.45);
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .vine-tooltip.placement-top {
    transform: translate(-50%, -100%);
  }

  .vine-tooltip.placement-bottom {
    transform: translate(-50%, 0);
  }

  .vine-tooltip.accent-git {
    border-color: rgba(107, 224, 176, 0.65);
  }

  .vine-tooltip.accent-present {
    border-color: rgba(70, 217, 236, 0.68);
  }

  .tooltip-badge {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-cerulean);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .vine-tooltip.accent-git .tooltip-badge {
    color: #82e6be;
  }

  .vine-tooltip.accent-root .tooltip-badge {
    color: var(--kf-ochre);
  }

  .tooltip-title {
    font-family: var(--font-display);
    font-size: 13px;
    font-weight: 600;
    color: var(--kf-ivory);
    line-height: 1.25;
  }

  .tooltip-meta {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ivory-soft);
  }

  .tooltip-hint {
    font-family: var(--font-mono);
    font-size: 9.5px;
    color: var(--kf-ochre);
    opacity: 0.9;
  }

  /* Illuminated Bottom Folio — nestled cleanly between bottom-left & bottom-right corner medallions */
  .folio-panel {
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    height: 228px;
    margin-inline: clamp(68px, 8vw, 88px);
  }

  .day-folio {
    flex: 1;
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
    flex-shrink: 0;
  }

  .folio-title-group,
  .folio-header-right {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .folio-date {
    margin: 0;
    font-family: var(--font-display);
    font-size: 16px;
    letter-spacing: 0.05em;
    color: var(--kf-ochre);
    white-space: nowrap;
  }

  .folio-pill {
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.35);
    background: rgba(246, 211, 136, 0.1);
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ochre);
  }

  .folio-pill.remote-pill {
    color: var(--kf-cerulean);
    border-color: rgba(70, 217, 236, 0.35);
    background: rgba(70, 217, 236, 0.08);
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
    flex: 1;
    min-height: 0;
  }

  .folio-empty-msg {
    padding: 16px;
    text-align: center;
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-ivory-dim);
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

  /* Cross-link chips */
  .cross-links,
  .git-row-actions {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    flex-shrink: 0;
  }

  .cross-link-chip {
    border-radius: 999px;
    padding: 2px 7px;
    font-family: var(--font-mono);
    font-size: 10px;
    cursor: pointer;
    background: transparent;
  }

  .cross-link-chip.git-chip {
    border: 1px solid rgba(107, 181, 148, 0.5);
    color: #82e6be;
  }

  .cross-link-chip.task-chip {
    border: 1px solid rgba(246, 211, 136, 0.5);
    color: var(--kf-ochre);
  }

  .cross-link-chip:hover {
    filter: brightness(1.25);
  }

  /* Git Commit rows & expandable detail */
  .git-folio-item {
    flex-direction: column;
    align-items: stretch;
    border-color: rgba(107, 181, 148, 0.28);
    border-left: 3px solid #2f9e7a;
    background: rgba(6, 24, 20, 0.56);
  }

  .git-item-main {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .folio-git-row {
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

  .folio-git-row:hover .folio-git-subject {
    color: #9ff0cc;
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

  .diff-ins {
    color: #7ee2b8;
  }

  .diff-del {
    color: #e67a7a;
  }

  .commit-detail-box {
    margin: 4px 4px 4px 16px;
    padding: 8px 10px;
    border-radius: 8px;
    border: 1px solid rgba(107, 181, 148, 0.24);
    background: rgba(4, 15, 14, 0.72);
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .commit-body {
    margin: 0;
    font-family: var(--font-sans);
    font-size: 11.5px;
    color: var(--kf-ivory-soft);
    white-space: pre-wrap;
    word-break: break-word;
  }

  .commit-files-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .commit-file-row {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    font-family: var(--font-mono);
    font-size: 10.5px;
  }

  .commit-file-path {
    color: var(--kf-ivory-soft);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .commit-file-stat {
    flex-shrink: 0;
    display: inline-flex;
    gap: 6px;
  }

  /* Genesis & Present Folio Cards */
  .genesis-grid {
    display: grid;
    grid-template-columns: 1fr 1.25fr;
    gap: 10px;
    overflow-y: auto;
    flex: 1;
    min-height: 0;
  }

  .genesis-card {
    border-radius: 10px;
    border: 1px solid rgba(246, 211, 136, 0.22);
    background: rgba(6, 17, 21, 0.56);
    padding: 8px 12px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }

  .genesis-card-label {
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--kf-cerulean);
  }

  .genesis-commit-row {
    display: flex;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
  }

  .genesis-commit-subject {
    font-family: var(--font-display);
    font-size: 13px;
    color: var(--kf-ivory);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .genesis-contrib-row {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-top: 2px;
  }

  .mini-chip {
    padding: 1px 7px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.28);
    background: rgba(246, 211, 136, 0.08);
    font-family: var(--font-mono);
    font-size: 9.5px;
    color: var(--kf-ivory-soft);
  }

  .mini-chip.tag-chip {
    color: var(--kf-ochre);
    border-color: rgba(246, 211, 136, 0.48);
  }

  .pulse-metrics {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px;
  }

  .pulse-stat {
    display: flex;
    flex-direction: column;
    gap: 1px;
    text-align: left;
  }

  .pulse-btn {
    border: none;
    background: transparent;
    padding: 0;
    cursor: pointer;
  }

  .pulse-btn:hover .pulse-val {
    color: var(--kf-cerulean);
  }

  .pulse-val {
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 600;
    color: var(--kf-ivory);
  }

  .pulse-lbl {
    font-family: var(--font-mono);
    font-size: 9.5px;
    color: var(--kf-ivory-dim);
  }

  .lang-bar {
    display: flex;
    height: 6px;
    border-radius: 999px;
    overflow: hidden;
    background: rgba(255, 255, 255, 0.08);
    gap: 1px;
  }

  .lang-seg {
    height: 100%;
  }

  .lang-legend {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    font-family: var(--font-mono);
    font-size: 9.5px;
    color: var(--kf-ivory-dim);
  }

  .lang-item {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .lang-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
  }

  .mini-list,
  .dirty-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
    overflow-y: auto;
  }

  .mini-link-row {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 8px;
    border: none;
    background: transparent;
    color: inherit;
    padding: 2px 0;
    text-align: left;
    cursor: pointer;
  }

  .mini-link-row:hover .mini-link-title {
    color: var(--kf-ochre);
  }

  .mini-link-title {
    flex: 1;
    font-size: 12px;
    color: var(--kf-ivory-soft);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dirty-item {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--kf-ivory-soft);
    white-space: pre;
    overflow: hidden;
    text-overflow: ellipsis;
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
