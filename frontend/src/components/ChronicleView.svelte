<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../lib/api';
  import { prefersReducedMotion } from '../lib/motion';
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
  import {
    buildBotanicalLeafGeometry,
    buildGossamerLinkArc,
    buildRosetteGeometry,
    buildWildTendrils,
    layoutBranchNodes,
    type BotanicalLeafGeometry,
    type RosetteGeometry,
    type WildTendril,
  } from '../lib/chronicleArt';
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
    rosette: RosetteGeometry;
  }

  interface CommitLeafNode {
    commit: GitCommit;
    cx: number;
    cy: number;
    size: number;
    stemPath: string;
    delayMs: number;
    leaf: BotanicalLeafGeometry;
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
  let stageHeight = $state(0);
  let stageWidth = $state(0);

  $effect(() => {
    const el = scrollEl;
    if (!el) return;
    const sync = () => {
      const h = Math.floor(el.clientHeight);
      const w = Math.floor(el.clientWidth);
      if (h > 0 && h !== stageHeight) stageHeight = h;
      if (w > 0 && w !== stageWidth) stageWidth = w;
    };
    sync();
    const ro = new ResizeObserver(sync);
    ro.observe(el);
    return () => ro.disconnect();
  });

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

  let refreshTick = $state(0);

  // Load Chronicle data whenever projectPath or refreshTick changes
  $effect(() => {
    const path = projectPath;
    void refreshTick;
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

  // Memoized match sets avoid recomputing lowercased concatenations twice per node on every render
  let matchingTaskIds = $derived.by<Set<string>>(() => {
    const set = new Set<string>();
    if (!isFiltering) return set;
    for (const t of doneTasks) {
      if (taskMatchesFilter(t)) set.add(t.id);
    }
    return set;
  });

  let matchingCommitHashes = $derived.by<Set<string>>(() => {
    const set = new Set<string>();
    if (!isFiltering) return set;
    for (const c of gitCommits) {
      if (commitMatchesFilter(c)) set.add(c.hash);
    }
    return set;
  });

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
  let svgHeight = $derived(stageHeight > 0 ? Math.max(220, stageHeight) : 350);
  let vineGeometry = $derived.by(() => {
    const padX = 110;
    const totalNodes =
      dayClusters.length + (hasRootNode ? 1 : 0) + (hasPresentNode ? 1 : 0);

    // Give denser days slightly wider horizontal slots so multi-tier bouquets
    // can fan out cleanly without colliding with neighboring days.
    const dayHalfWidths = dayClusters.map((cluster) => {
      const peak = Math.max(cluster.tasks.length, cluster.commits.length);
      return 94 + Math.min(68, Math.max(0, peak - 8) * 4.5);
    });

    const nodeHalfWidths: number[] = [];
    if (hasRootNode) nodeHalfWidths.push(78);
    for (const hw of dayHalfWidths) nodeHalfWidths.push(hw);
    if (hasPresentNode) nodeHalfWidths.push(78);

    const rawXs: number[] = [];
    for (let i = 0; i < totalNodes; i++) {
      if (i === 0) {
        rawXs.push(padX);
      } else {
        rawXs.push(rawXs[i - 1] + nodeHalfWidths[i - 1] + nodeHalfWidths[i]);
      }
    }

    const naturalWidth = totalNodes > 0 ? rawXs[totalNodes - 1] + padX : 820;
    const minWidth = Math.max(820, stageWidth);
    const width = Math.max(minWidth, naturalWidth);
    const midY = Math.round(svgHeight * 0.51);
    const waveAmp = Math.min(32, Math.max(16, Math.round(svgHeight * 0.072)));

    const rawSpan = totalNodes > 1 ? rawXs[totalNodes - 1] - rawXs[0] : 0;
    const targetSpan = width - padX * 2;
    const xScale = rawSpan > 0 && targetSpan > rawSpan ? targetSpan / rawSpan : 1;

    const allPoints: { x: number; y: number }[] = Array.from({ length: totalNodes }, (_, i) => {
      const x =
        totalNodes <= 1 ? width / 2 : padX + (rawXs[i] - rawXs[0]) * xScale;
      const wave = Math.sin(i * 1.35 + 0.5) * waveAmp;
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
      const dir: -1 | 1 = goUp ? -1 : 1;
      const leafDir: -1 | 1 = goUp ? 1 : -1;
      const daySpreadBudget = Math.min(dayHalfWidths[dayIdx] * 1.68 * Math.min(xScale, 1.25), 268);

      const dateSeed = Array.from(cluster.dateKey).reduce(
        (acc, ch, idx) => acc + ch.charCodeAt(0) * (idx + 7),
        dayIdx * 31 + 13
      );
      const blossomLean = 0.72 + ((dateSeed % 17) / 17) * 0.28;
      const leafLean = 0.64 + (((dateSeed * 7) % 19) / 19) * 0.28;

      const blossomPlacements = layoutBranchNodes({
        count: cluster.tasks.length,
        anchorX: anchor.x,
        anchorY: anchor.y,
        dir,
        svgHeight,
        minReach: 58,
        edgeMargin: 38,
        maxSpread: daySpreadBudget,
        idealRowGap: 38,
        idealColGap: 38,
        lean: blossomLean,
        seed: dateSeed,
      });

      const blossoms: BlossomNode[] = cluster.tasks.map((task, ti) => {
        const p = blossomPlacements[ti];
        const radius = blossomRadius(task.priority);
        return {
          task,
          cx: p.cx,
          cy: p.cy,
          r: radius,
          color: blossomColor(task),
          stemPath: p.stemPath,
          delayMs: 120 + Math.min(dayIdx * 45 + ti * 30, 560),
          rosette: buildRosetteGeometry(p.cx, p.cy, radius, task.priority),
        };
      });

      const leafPlacements = layoutBranchNodes({
        count: cluster.commits.length,
        anchorX: anchor.x,
        anchorY: anchor.y,
        dir: leafDir,
        svgHeight,
        minReach: 50,
        edgeMargin: 32,
        maxSpread: daySpreadBudget,
        idealRowGap: 30,
        idealColGap: 30,
        lean: leafLean,
        seed: dateSeed + 997,
      });

      const leaves: CommitLeafNode[] = cluster.commits.map((commit, ci) => {
        const p = leafPlacements[ci];
        const leafSize = commitLeafSize(commit);
        return {
          commit,
          cx: p.cx,
          cy: p.cy,
          size: leafSize,
          stemPath: p.stemPath,
          delayMs: 160 + Math.min(dayIdx * 45 + ci * 24, 600),
          leaf: buildBotanicalLeafGeometry(p.cx, p.cy, leafSize, anchor.x, anchor.y, Boolean(commit.is_merge)),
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

    const taskCoords = new Map<string, { x: number; y: number }>();
    const commitCoords = new Map<string, { x: number; y: number }>();
    for (const br of branches) {
      for (const b of br.blossoms) taskCoords.set(b.task.id, { x: b.cx, y: b.cy });
      for (const lf of br.leaves) commitCoords.set(lf.commit.hash, { x: lf.cx, y: lf.cy });
    }

    const wildTendrils: WildTendril[] = buildWildTendrils(allPoints);

    return {
      width,
      midY,
      mainPath,
      rootPoint,
      presentPoint,
      branches,
      monthDividers,
      wildTendrils,
      taskCoords,
      commitCoords,
    };
  });

  // Gossamer hover link arcs connecting hovered tasks <-> auto-linked commits
  let gossamerArcs = $derived.by<{ id: string; d: string; x1: number; y1: number; x2: number; y2: number }[]>(() => {
    if (!showTasks || !showCommits) return [];
    const arcs: { id: string; d: string; x1: number; y1: number; x2: number; y2: number }[] = [];
    if (hoveredTaskId) {
      const a = vineGeometry.taskCoords.get(hoveredTaskId);
      if (a) {
        for (const c of links.taskToCommits.get(hoveredTaskId) ?? []) {
          const b = vineGeometry.commitCoords.get(c.hash);
          if (b) {
            arcs.push({
              id: `${hoveredTaskId}-${c.hash}`,
              d: buildGossamerLinkArc(a.x, a.y, b.x, b.y, vineGeometry.midY),
              x1: a.x,
              y1: a.y,
              x2: b.x,
              y2: b.y,
            });
          }
        }
      }
    } else if (hoveredCommitHash) {
      const a = vineGeometry.commitCoords.get(hoveredCommitHash);
      if (a) {
        for (const t of links.commitToTasks.get(hoveredCommitHash) ?? []) {
          const b = vineGeometry.taskCoords.get(t.id);
          if (b) {
            arcs.push({
              id: `${hoveredCommitHash}-${t.id}`,
              d: buildGossamerLinkArc(a.x, a.y, b.x, b.y, vineGeometry.midY),
              x1: a.x,
              y1: a.y,
              x2: b.x,
              y2: b.y,
            });
          }
        }
      }
    }
    return arcs;
  });

  let folioAnimKey = $derived(
    selectedTarget
      ? selectedTarget.kind === 'day'
        ? `day-${selectedTarget.dateKey}`
        : selectedTarget.kind
      : 'none'
  );

  let hasLivePulse = $derived(
    activeTasks.length > 0 || (chronicle?.stats.dirty_count ?? 0) > 0
  );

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
      scrollEl.scrollTo({ left: dest, behavior: prefersReducedMotion() ? 'auto' : 'smooth' });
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
    } catch {
      // Collapse panel cleanly if git detail fetch fails instead of leaving an unhandled rejection
      if (expandedCommitHash === commit.hash) expandedCommitHash = null;
    } finally {
      if (loadingCommitHash === commit.hash) loadingCommitHash = null;
    }
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (document.querySelector('dialog[open]')) return;
    const activeEl = document.activeElement;
    const isTyping =
      activeEl instanceof HTMLInputElement ||
      activeEl instanceof HTMLTextAreaElement ||
      activeEl instanceof HTMLSelectElement;

    const meta = e.metaKey || e.ctrlKey;

    // ⌘F -> Focus Chronicle search input
    if (meta && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'f') {
      e.preventDefault();
      searchInputEl?.focus();
      searchInputEl?.select();
      return;
    }

    // ⌘R -> Refresh Git Chronicle commits & working tree
    if (meta && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'r') {
      e.preventDefault();
      refreshTick += 1;
      return;
    }

    if (isTyping) return;
    if (navStops.length === 0) return;

    // ⌘← / ⌘→ -> Jump directly to Root (Repository Genesis) or Current / Present
    if (meta && !e.altKey && !e.shiftKey && e.key === 'ArrowLeft') {
      e.preventDefault();
      selectStop(navStops[0], true);
      return;
    }
    if (meta && !e.altKey && !e.shiftKey && e.key === 'ArrowRight') {
      e.preventDefault();
      selectStop(navStops[navStops.length - 1], true);
      return;
    }

    if (e.metaKey || e.ctrlKey || e.altKey) return;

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
    } else if (e.key.toLowerCase() === 't') {
      e.preventDefault();
      showTasks = !showTasks;
    } else if (e.key.toLowerCase() === 'g' && gitCommits.length > 0) {
      e.preventDefault();
      showCommits = !showCommits;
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
          placeholder="Search tasks, notes, commits, tags… (⌘F or /)"
          bind:value={searchQuery}
          onkeydown={(e) => {
            if (e.key === 'Escape') {
              e.preventDefault();
              e.stopPropagation();
              if (searchQuery) {
                searchQuery = '';
              } else {
                searchInputEl?.blur();
              }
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
            title="Toggle completed tasks on vine (T)"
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
              title="Toggle Git commits on vine (G)"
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
              title="Jump to Repository Genesis (⌘← or Home)"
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
              title="Jump to Present / In-Flight Work (⌘→ or End)"
              onclick={() => selectStop({ kind: 'present' }, true)}
            >
              Now ⏭
            </button>
          {/if}
        </div>
      </div>
    </div>

    <!-- Living Horta Vine Conservatory Glasshouse Frame -->
    <div class="vine-stage-frame">
      <!-- Four subtle gilded Art Nouveau corner spandrel overlays (anchored to visible glasshouse frame) -->
      <svg class="stage-spandrel tl" viewBox="0 0 42 42" aria-hidden="true">
        <path d="M2 38 C2 14, 14 2, 38 2" fill="none" stroke="rgba(246, 211, 136, 0.58)" stroke-width="1.35" stroke-linecap="round" />
        <path d="M6 28 C8 14, 14 8, 28 6" fill="none" stroke="rgba(150, 38, 48, 0.58)" stroke-width="1" stroke-linecap="round" />
        <circle cx="9.5" cy="9.5" r="2.2" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
      </svg>
      <svg class="stage-spandrel tr" viewBox="0 0 42 42" aria-hidden="true">
        <g transform="translate(42 0) scale(-1 1)">
          <path d="M2 38 C2 14, 14 2, 38 2" fill="none" stroke="rgba(246, 211, 136, 0.58)" stroke-width="1.35" stroke-linecap="round" />
          <path d="M6 28 C8 14, 14 8, 28 6" fill="none" stroke="rgba(150, 38, 48, 0.58)" stroke-width="1" stroke-linecap="round" />
          <circle cx="9.5" cy="9.5" r="2.2" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
        </g>
      </svg>
      <svg class="stage-spandrel bl" viewBox="0 0 42 42" aria-hidden="true">
        <g transform="translate(0 42) scale(1 -1)">
          <path d="M2 38 C2 14, 14 2, 38 2" fill="none" stroke="rgba(246, 211, 136, 0.45)" stroke-width="1.25" stroke-linecap="round" />
          <circle cx="9.5" cy="9.5" r="1.8" fill="#f6d388" opacity="0.7" />
        </g>
      </svg>
      <svg class="stage-spandrel br" viewBox="0 0 42 42" aria-hidden="true">
        <g transform="translate(42 42) scale(-1 -1)">
          <path d="M2 38 C2 14, 14 2, 38 2" fill="none" stroke="rgba(246, 211, 136, 0.45)" stroke-width="1.25" stroke-linecap="round" />
          <circle cx="9.5" cy="9.5" r="1.8" fill="#f6d388" opacity="0.7" />
        </g>
      </svg>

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
              <stop offset="0%" stop-color="rgba(220, 162, 72, 0.58)" />
              <stop offset="48%" stop-color="#f6d388" />
              <stop offset="100%" stop-color="#46d9ec" />
            </linearGradient>
            <linearGradient id="hortaSapShimmer" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stop-color="#fff4d1" />
              <stop offset="50%" stop-color="#46d9ec" />
              <stop offset="100%" stop-color="#fff4d1" />
            </linearGradient>
            <linearGradient id="hortaGossamerGrad" x1="0%" y1="0%" x2="100%" y2="0%">
              <stop offset="0%" stop-color="#f6d388" />
              <stop offset="50%" stop-color="#46d9ec" />
              <stop offset="100%" stop-color="#82e6be" />
            </linearGradient>
            <radialGradient id="hortaEmeraldGlass" cx="35%" cy="30%" r="70%">
              <stop offset="0%" stop-color="#8cf2ca" />
              <stop offset="55%" stop-color="#2f9e7a" />
              <stop offset="100%" stop-color="#144d3c" />
            </radialGradient>
            <radialGradient id="hortaCeruleanGlass" cx="35%" cy="30%" r="70%">
              <stop offset="0%" stop-color="#aef4ff" />
              <stop offset="60%" stop-color="#46d9ec" />
              <stop offset="100%" stop-color="#0f5c6b" />
            </radialGradient>
          </defs>

          <!-- Layered Horta Conservatory Vaulted Iron-and-Glass Arch Ribs -->
          <g class="conservatory-ribs" aria-hidden="true">
            <path
              d="M 24 {svgHeight - 10} C 24 42, {vineGeometry.width * 0.25} 12, {vineGeometry.width * 0.5} 12 C {vineGeometry.width * 0.75} 12, {vineGeometry.width - 24} 42, {vineGeometry.width - 24} {svgHeight - 10}"
              fill="none"
              stroke="rgba(246, 211, 136, 0.24)"
              stroke-width="1.5"
            />
            <path
              d="M 46 {svgHeight - 10} C 46 60, {vineGeometry.width * 0.28} 26, {vineGeometry.width * 0.5} 26 C {vineGeometry.width * 0.72} 26, {vineGeometry.width - 46} 60, {vineGeometry.width - 46} {svgHeight - 10}"
              fill="none"
              stroke="rgba(150, 38, 48, 0.22)"
              stroke-width="1"
            />
            <!-- Crown Finial Medallion at Apex of Vault -->
            <circle cx={vineGeometry.width * 0.5} cy="12" r="4" fill="#091d23" stroke="rgba(246, 211, 136, 0.45)" stroke-width="1" />
            <circle cx={vineGeometry.width * 0.5} cy="12" r="1.5" fill="rgba(70, 217, 236, 0.65)" />
          </g>

          <!-- Leaded Conservatory Month Mullions -->
          {#each vineGeometry.monthDividers as div (div.label + div.x)}
            <g class="month-divider" aria-hidden="true">
              <line
                x1={div.x}
                y1="28"
                x2={div.x}
                y2={svgHeight - 20}
                stroke="rgba(246, 211, 136, 0.2)"
                stroke-width="1"
                stroke-dasharray="4 4"
              />
              <polygon
                points="{div.x},25 {div.x + 3},28 {div.x},31 {div.x - 3},28"
                fill="rgba(246, 211, 136, 0.45)"
              />
              <polygon
                points="{div.x},{svgHeight - 23} {div.x + 3},{svgHeight - 20} {div.x},{svgHeight - 17} {div.x - 3},{svgHeight - 20}"
                fill="rgba(246, 211, 136, 0.35)"
              />
              <text x={div.x} y="20" text-anchor="middle" class="month-label">
                {div.label}
              </text>
            </g>
          {/each}

          <!-- Delicate Wild Horta Whiplash Curls & Buds along empty vine spans -->
          <g class="wild-tendrils" aria-hidden="true">
            {#each vineGeometry.wildTendrils as wt, idx (idx)}
              <path
                d={wt.curlPath}
                fill="none"
                stroke="rgba(246, 211, 136, 0.24)"
                stroke-width="1.05"
                stroke-linecap="round"
              />
              <circle cx={wt.budX} cy={wt.budY} r="1.9" fill="rgba(246, 211, 136, 0.4)" />
            {/each}
          </g>

          <!-- Sweeping Braided Double Whiplash Main Vine + Living Sap Shimmer -->
          <path
            class="main-vine-echo"
            d={vineGeometry.mainPath}
            fill="none"
            stroke="rgba(150, 38, 48, 0.58)"
            stroke-width="1.5"
            transform="translate(0 6)"
          />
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
            class="vine-sap-shimmer"
            d={vineGeometry.mainPath}
            fill="none"
            stroke="url(#hortaSapShimmer)"
            stroke-width="2.4"
            stroke-linecap="round"
            pathLength="1000"
            aria-hidden="true"
          />

          <!-- Far-Left Git Repository Genesis "Root" Taproot Medallion -->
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
              <!-- Intertwining Horta taproot curls anchoring downward -->
              <path
                d="M {rp.x} {rp.y + 11} C {rp.x - 10} {rp.y + 24}, {rp.x - 24} {rp.y + 22}, {rp.x - 30} {rp.y + 38} M {rp.x} {rp.y + 11} C {rp.x + 10} {rp.y + 24}, {rp.x + 22} {rp.y + 22}, {rp.x + 28} {rp.y + 38} M {rp.x} {rp.y + 11} C {rp.x - 4} {rp.y + 26}, {rp.x + 4} {rp.y + 30}, {rp.x} {rp.y + 42}"
                fill="none"
                stroke="rgba(220, 162, 72, 0.58)"
                stroke-width="1.35"
                stroke-linecap="round"
              />
              <!-- Mucha overhead crescent halo -->
              <path
                d="M {rp.x - 15} {rp.y - 6} A 16 16 0 0 1 {rp.x + 15} {rp.y - 6}"
                fill="none"
                stroke={isRootSelected ? '#46d9ec' : 'rgba(246, 211, 136, 0.55)'}
                stroke-width="1.15"
                stroke-linecap="round"
              />
              {#if isRootSelected}
                <circle
                  class="orbit-ring"
                  cx={rp.x}
                  cy={rp.y}
                  r="19"
                  fill="none"
                  stroke="#46d9ec"
                  stroke-width="1.2"
                  stroke-dasharray="4 3.5"
                />
              {/if}
              <circle
                cx={rp.x}
                cy={rp.y}
                r={isRootSelected ? 16 : 13.5}
                fill="rgba(220, 162, 72, 0.16)"
              />
              <polygon
                points="{rp.x},{rp.y - 12} {rp.x + 12},{rp.y} {rp.x},{rp.y + 12} {rp.x - 12},{rp.y}"
                fill="#14282c"
                stroke={isRootSelected ? '#46d9ec' : '#f6d388'}
                stroke-width="1.9"
              />
              <polygon
                points="{rp.x},{rp.y - 6.5} {rp.x + 6.5},{rp.y} {rp.x},{rp.y + 6.5} {rp.x - 6.5},{rp.y}"
                fill="rgba(150, 38, 48, 0.45)"
                stroke="#f6d388"
                stroke-width="0.9"
              />
              <circle
                cx={rp.x}
                cy={rp.y}
                r="2.8"
                fill={isRootSelected ? '#46d9ec' : '#fff5d6'}
              />
              <text
                x={rp.x}
                y={rp.y - 22}
                text-anchor="middle"
                class="bookend-label"
                class:active={isRootSelected}
              >
                ROOT
              </text>
              <text x={rp.x} y={rp.y + 54} text-anchor="middle" class="day-label">
                {formatDayLabels(isoDayKey(rootCommit.date)).short}
              </text>
            </g>
          {/if}

          <!-- Day Branches & Sculpted Botanical Nodes -->
          {#each vineGeometry.branches as branch (branch.cluster.dateKey)}
            {@const isSelectedDay =
              selectedTarget?.kind === 'day' && selectedTarget.dateKey === branch.cluster.dateKey}
            <g class="day-group" class:selected-day={isSelectedDay}>
              <!-- Task tendrils (draw-in animation) -->
              {#if showTasks}
                {#each branch.blossoms as b (b.task.id)}
                  {@const dimmed = isFiltering && !matchingTaskIds.has(b.task.id)}
                  <path
                    class="tendril-stroke tendril-draw"
                    class:is-dimmed={dimmed}
                    style="--tendril-delay: {Math.max(0, b.delayMs - 90)}ms"
                    d={b.stemPath}
                    fill="none"
                    stroke={isSelectedDay ? '#46d9ec' : 'rgba(246, 211, 136, 0.65)'}
                    stroke-width={isSelectedDay ? '1.75' : '1.25'}
                    pathLength="100"
                  />
                {/each}
              {/if}

              <!-- Commit tendrils -->
              {#if showCommits}
                {#each branch.leaves as lf (lf.commit.hash)}
                  {@const dimmed = isFiltering && !matchingCommitHashes.has(lf.commit.hash)}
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

              <!-- Gilded Release / Git Tag Ribbon Banner -->
              {#if branch.cluster.tags.length > 0}
                {@const ty = branch.goUp ? branch.stemY + 30 : branch.stemY - 40}
                <g class="tag-milestone" aria-hidden="true">
                  <polygon
                    points="{branch.stemX - 32},{ty} {branch.stemX + 32},{ty} {branch.stemX + 27},{ty + 8} {branch.stemX + 32},{ty + 16} {branch.stemX - 32},{ty + 16} {branch.stemX - 27},{ty + 8}"
                    fill="rgba(150, 38, 48, 0.36)"
                    stroke="#f6d388"
                    stroke-width="1"
                    stroke-linejoin="round"
                  />
                  <circle cx={branch.stemX - 24} cy={ty + 8} r="1.2" fill="#f6d388" />
                  <circle cx={branch.stemX + 24} cy={ty + 8} r="1.2" fill="#f6d388" />
                  <text
                    x={branch.stemX}
                    y={ty + 11}
                    text-anchor="middle"
                    class="tag-milestone-text"
                  >
                    {branch.cluster.tags[0]}
                  </text>
                </g>
              {/if}

              <!-- Day Stem Medallion with Rotating Filigree Halo on Selection -->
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
                onfocus={(e) =>
                  showTooltip(e, {
                    accent: 'day',
                    badge: `❧ ${branch.cluster.label}`,
                    title: branch.cluster.fullLabel,
                    meta: `${branch.cluster.tasks.length} task${branch.cluster.tasks.length === 1 ? '' : 's'} · ${branch.cluster.commits.length} commit${branch.cluster.commits.length === 1 ? '' : 's'}${branch.cluster.tags.length > 0 ? ` · ${branch.cluster.tags.join(', ')}` : ''}`,
                    hint: 'Press Enter to inspect day folio',
                  })}
                onmouseleave={clearTooltip}
                onblur={clearTooltip}
                onclick={() => selectStop({ kind: 'day', dateKey: branch.cluster.dateKey })}
                onkeydown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    selectStop({ kind: 'day', dateKey: branch.cluster.dateKey });
                  }
                }}
              >
                {#if isSelectedDay}
                  <circle
                    class="orbit-ring day-select-halo"
                    cx={branch.stemX}
                    cy={branch.stemY}
                    r="13"
                    fill="none"
                    stroke="#46d9ec"
                    stroke-width="1.15"
                    stroke-dasharray="3.5 3"
                  />
                {/if}
                <circle
                  cx={branch.stemX}
                  cy={branch.stemY}
                  r={isSelectedDay ? 7.5 : 5.2}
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

              <!-- Sculpted Art Nouveau Botanical Emerald Commit Leaves -->
              {#if showCommits}
                {#each branch.leaves as lf (lf.commit.hash)}
                  {@const dimmed = isFiltering && !matchingCommitHashes.has(lf.commit.hash)}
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
                    onblur={clearTooltip}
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
                        r={lf.size + 7}
                        fill="none"
                        stroke="#46d9ec"
                        stroke-width="1.5"
                      />
                    {/if}
                    <circle cx={lf.cx} cy={lf.cy} r={lf.size + 2} fill="#2f9e7a" opacity="0.18" />
                    <path
                      d={lf.leaf.leafPath}
                      fill={expandedCommitHash === lf.commit.hash
                        ? 'url(#hortaCeruleanGlass)'
                        : 'url(#hortaEmeraldGlass)'}
                      stroke="#a8f0cf"
                      stroke-width="1.15"
                      stroke-linejoin="round"
                    />
                    <path
                      d={lf.leaf.veinPath}
                      fill="none"
                      stroke="rgba(246, 211, 136, 0.85)"
                      stroke-width="0.85"
                      stroke-linecap="round"
                    />
                    {#if lf.leaf.twinLeafPath}
                      <path
                        d={lf.leaf.twinLeafPath}
                        fill={expandedCommitHash === lf.commit.hash
                          ? 'url(#hortaCeruleanGlass)'
                          : 'url(#hortaEmeraldGlass)'}
                        stroke="#a8f0cf"
                        stroke-width="1.1"
                        stroke-linejoin="round"
                      />
                      {#if lf.leaf.twinVeinPath}
                        <path
                          d={lf.leaf.twinVeinPath}
                          fill="none"
                          stroke="rgba(246, 211, 136, 0.85)"
                          stroke-width="0.8"
                          stroke-linecap="round"
                        />
                      {/if}
                    {/if}
                  </g>
                {/each}
              {/if}

              <!-- Sculpted Stained-Glass Rosette Task Blossoms -->
              {#if showTasks}
                {#each branch.blossoms as b (b.task.id)}
                  {@const dimmed = isFiltering && !matchingTaskIds.has(b.task.id)}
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
                        r={b.r + 8}
                        fill="none"
                        stroke="#6be0b0"
                        stroke-width="1.5"
                      />
                    {/if}
                    {#if b.rosette.starburstPath}
                      <path
                        d={b.rosette.starburstPath}
                        fill="none"
                        stroke="#f6d388"
                        stroke-width="1.05"
                        stroke-linecap="round"
                        opacity="0.78"
                      />
                    {/if}
                    <!-- Stained-glass aura -->
                    <circle cx={b.cx} cy={b.cy} r={b.r + 4.5} fill={b.color} opacity="0.2" />
                    <!-- Multi-petal stained-glass rosette -->
                    <path
                      d={b.rosette.outerPath}
                      fill={b.color}
                      fill-opacity="0.82"
                      stroke="#f6d388"
                      stroke-width="1.15"
                      stroke-linejoin="round"
                    />
                    {#if b.rosette.innerPath}
                      <path
                        d={b.rosette.innerPath}
                        fill="#fff7e2"
                        fill-opacity="0.28"
                        stroke="#f6d388"
                        stroke-width="0.8"
                        stroke-linejoin="round"
                      />
                    {/if}
                    <!-- Luminous jewel stamen core -->
                    <circle
                      cx={b.cx}
                      cy={b.cy}
                      r={b.r * 0.3}
                      fill="#fffdf7"
                      stroke="#f6d388"
                      stroke-width="0.8"
                    />
                  </g>
                {/each}
              {/if}
            </g>
          {/each}

          <!-- Gossamer Link Arcs connecting hovered tasks <-> auto-linked commits -->
          {#if gossamerArcs.length > 0}
            <g class="gossamer-layer" aria-hidden="true">
              {#each gossamerArcs as arc (arc.id)}
                <path
                  class="gossamer-arc-glow"
                  d={arc.d}
                  fill="none"
                  stroke="rgba(70, 217, 236, 0.28)"
                  stroke-width="4"
                  stroke-linecap="round"
                />
                <path
                  class="gossamer-arc"
                  d={arc.d}
                  fill="none"
                  stroke="url(#hortaGossamerGrad)"
                  stroke-width="1.75"
                  stroke-dasharray="6 4"
                  stroke-linecap="round"
                />
                <circle cx={arc.x1} cy={arc.y1} r="3" fill="#fffdf7" />
                <circle cx={arc.x2} cy={arc.y2} r="3" fill="#fffdf7" />
              {/each}
            </g>
          {/if}

          <!-- Far-Right Growing Tip ("Now") Astrolabe Bud -->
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
              {#if hasLivePulse}
                <circle
                  class="now-pulse-ring"
                  cx={pp.x}
                  cy={pp.y}
                  r="17"
                  fill="none"
                  stroke="rgba(70, 217, 236, 0.55)"
                  stroke-width="1.4"
                />
              {/if}
              <!-- Rotating dashed astrolabe orbit matching BottomCornerControls -->
              <circle
                class="orbit-ring now-orbit"
                cx={pp.x}
                cy={pp.y}
                r="16.5"
                fill="none"
                stroke={isPresentSelected ? '#f6d388' : 'rgba(70, 217, 236, 0.62)'}
                stroke-width="1.15"
                stroke-dasharray="3.5 3.5"
              />
              <circle
                cx={pp.x}
                cy={pp.y}
                r={isPresentSelected ? 13 : 11}
                fill="rgba(70, 217, 236, 0.16)"
              />
              <!-- Unfurling 4-petal bud -->
              <path
                d="M {pp.x} {pp.y - 10} Q {pp.x + 5} {pp.y - 4}, {pp.x} {pp.y + 10} Q {pp.x - 5} {pp.y - 4}, {pp.x} {pp.y - 10} Z M {pp.x - 10} {pp.y} Q {pp.x - 4} {pp.y - 5}, {pp.x + 10} {pp.y} Q {pp.x - 4} {pp.y + 5}, {pp.x - 10} {pp.y} Z"
                fill="url(#hortaCeruleanGlass)"
                stroke={isPresentSelected ? '#fff2cc' : '#f6d388'}
                stroke-width="1.1"
              />
              <circle cx={pp.x} cy={pp.y} r="3" fill="#fffdf7" />
              <text
                x={pp.x}
                y={pp.y - 23}
                text-anchor="middle"
                class="bookend-label present-label"
                class:active={isPresentSelected}
              >
                NOW
              </text>
              {#if chronicle?.stats.branch}
                <text x={pp.x} y={pp.y + 28} text-anchor="middle" class="day-label">
                  {chronicle.stats.branch}
                </text>
              {/if}
            </g>
          {/if}
        </svg>
      </div>
    </div>

    <!-- Bottom Illuminated Lectern Folio (Fixed-height region nestled between bottom corner medallions) -->
    <div class="folio-panel">
      <!-- Subtle gilded Art Nouveau corner clasps -->
      <span class="folio-clasp tl" aria-hidden="true"></span>
      <span class="folio-clasp tr" aria-hidden="true"></span>
      <span class="folio-clasp bl" aria-hidden="true"></span>
      <span class="folio-clasp br" aria-hidden="true"></span>

      {#key folioAnimKey}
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
                      style:width="{Math.max(lang.percent, 2)}%"
                      style:background={lang.color}
                      title="{lang.name}: {lang.percent}% ({lang.lines.toLocaleString()} lines)"
                    ></span>
                  {/each}
                </div>
                <div class="lang-legend">
                  {#each chronicle.stats.languages.slice(0, 4) as lang (lang.name)}
                    <span class="lang-item">
                      <span class="lang-dot" style:background={lang.color}></span>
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
      {/key}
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
    border: 1px solid rgba(246, 211, 136, 0.34);
    background: rgba(7, 22, 27, 0.8);
    box-shadow: inset 0 1px 4px rgba(0, 0, 0, 0.45);
    color: var(--kf-ivory);
    font-family: var(--font-sans);
    font-size: 12px;
    outline: none;
    transition: border-color 160ms ease, box-shadow 160ms ease;
  }

  .search-input:focus {
    border-color: var(--kf-cerulean);
    box-shadow:
      inset 0 1px 4px rgba(0, 0, 0, 0.45),
      0 0 10px rgba(70, 217, 236, 0.25);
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
    border: 1px solid rgba(246, 211, 136, 0.3);
    background: rgba(8, 24, 30, 0.76);
    color: var(--kf-ivory-soft);
    border-radius: 999px;
    padding: 4px 10px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    cursor: pointer;
    transition: border-color 150ms ease, color 150ms ease, box-shadow 150ms ease;
  }

  .toolbar-btn:hover,
  .toolbar-btn.is-active {
    border-color: var(--kf-cerulean);
    color: var(--kf-cerulean);
    box-shadow: 0 0 8px rgba(70, 217, 236, 0.24);
  }

  /* Conservatory Glasshouse Frame & Vine Stage */
  .vine-stage-frame {
    position: relative;
    flex: 1;
    min-height: 220px;
    display: flex;
    border-radius: 22px 22px 14px 14px;
    border: 1.5px solid rgba(246, 211, 136, 0.5);
    box-shadow:
      inset 0 0 0 3px rgba(7, 20, 24, 0.48),
      inset 0 0 0 4.5px rgba(246, 211, 136, 0.16),
      inset 0 1px 22px rgba(70, 217, 236, 0.1);
    overflow: hidden;
  }

  .stage-spandrel {
    position: absolute;
    width: 42px;
    height: 42px;
    pointer-events: none;
    z-index: 4;
  }

  .stage-spandrel.tl { top: 4px; left: 4px; }
  .stage-spandrel.tr { top: 4px; right: 4px; }
  .stage-spandrel.bl { bottom: 4px; left: 4px; }
  .stage-spandrel.br { bottom: 4px; right: 4px; }

  .vine-stage {
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    overflow-y: hidden;
    background:
      radial-gradient(ellipse at 50% 42%, rgba(150, 38, 48, calc(var(--kf-opacity) * 0.22)), transparent 65%),
      linear-gradient(
        180deg,
        rgba(12, 34, 40, calc(var(--kf-opacity) * 0.84)) 0%,
        rgba(6, 18, 22, calc(var(--kf-opacity) * 0.8)) 100%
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

  .vine-sap-shimmer {
    opacity: 0;
    stroke-dasharray: 56 944;
    stroke-dashoffset: 1000;
    pointer-events: none;
  }

  .tendril-draw {
    stroke-dasharray: 100;
    stroke-dashoffset: 0;
  }

  .orbit-ring {
    transform-box: fill-box;
    transform-origin: center;
  }

  .now-pulse-ring {
    transform-box: fill-box;
    transform-origin: center;
  }

  .gossamer-layer {
    pointer-events: none;
  }

  @media (prefers-reduced-motion: no-preference) {
    .main-vine-stroke {
      animation: hortaVineDraw 680ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    .vine-sap-shimmer {
      opacity: 0.72;
      animation: kfSapFlow 7.5s ease-in-out 900ms infinite;
    }
    .tendril-draw {
      animation: hortaTendrilDraw 420ms cubic-bezier(0.22, 1, 0.36, 1) var(--tendril-delay, 80ms) both;
    }
    .blossom-node,
    .commit-leaf-node {
      animation: hortaBloom 380ms cubic-bezier(0.16, 1, 0.3, 1) var(--bloom-delay, 160ms) both;
    }
    .orbit-ring {
      animation: kfOrbitSpin 26s linear infinite;
    }
    .now-pulse-ring {
      animation: kfNowPulse 2.8s ease-in-out infinite;
    }
    .gossamer-arc {
      animation: kfGossamerFlow 1.2s linear infinite;
    }
    :global(.kf-view-outgoing-over) .main-vine-stroke,
    :global(.kf-view-outgoing-under) .main-vine-stroke,
    :global(.kf-view-outgoing-over) .tendril-draw,
    :global(.kf-view-outgoing-under) .tendril-draw,
    :global(.kf-view-outgoing-over) .blossom-node,
    :global(.kf-view-outgoing-under) .blossom-node,
    :global(.kf-view-outgoing-over) .commit-leaf-node,
    :global(.kf-view-outgoing-under) .commit-leaf-node {
      animation: none;
    }
  }

  @keyframes hortaVineDraw {
    from { stroke-dashoffset: 1000; }
    to { stroke-dashoffset: 0; }
  }

  @keyframes kfSapFlow {
    0% { stroke-dashoffset: 1000; opacity: 0; }
    10% { opacity: 0.78; }
    85% { opacity: 0.78; }
    100% { stroke-dashoffset: -60; opacity: 0; }
  }

  @keyframes hortaTendrilDraw {
    from { stroke-dashoffset: 100; opacity: 0; }
    to { stroke-dashoffset: 0; opacity: 1; }
  }

  @keyframes hortaBloom {
    from { opacity: 0; }
    to { opacity: 1; }
  }

  @keyframes kfOrbitSpin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  @keyframes kfNowPulse {
    0%, 100% { transform: scale(0.94); opacity: 0.52; }
    50% { transform: scale(1.22); opacity: 0.1; }
  }

  @keyframes kfGossamerFlow {
    from { stroke-dashoffset: 20; }
    to { stroke-dashoffset: 0; }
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
  .bookend-node {
    transform-box: fill-box;
    transform-origin: center;
    transition: opacity 150ms ease, filter 140ms ease, transform 160ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .tendril-stroke {
    transition: opacity 150ms ease, filter 140ms ease;
  }

  .is-dimmed {
    opacity: 0.16 !important;
  }

  .day-node:focus-visible {
    filter: brightness(1.3) drop-shadow(0 0 9px rgba(70, 217, 236, 0.85));
  }

  .blossom-node:hover,
  .blossom-node:focus-visible,
  .blossom-node.is-linked-highlight {
    transform: scale(1.16);
    filter: brightness(1.3) drop-shadow(0 0 9px rgba(70, 217, 236, 0.78));
  }

  .commit-leaf-node:hover,
  .commit-leaf-node:focus-visible,
  .commit-leaf-node.is-linked-highlight {
    transform: scale(1.16);
    filter: brightness(1.3) drop-shadow(0 0 9px rgba(107, 224, 176, 0.82));
  }

  .bookend-node:hover,
  .bookend-node:focus-visible {
    transform: scale(1.08);
    filter: brightness(1.24) drop-shadow(0 0 9px rgba(246, 211, 136, 0.68));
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

  /* Floating Specimen-Card Tooltip Cartouche (Zero Layout Shift) */
  .vine-tooltip {
    position: fixed;
    z-index: 60;
    pointer-events: none;
    max-width: 300px;
    padding: 9px 13px;
    border-radius: 12px;
    border: 1px solid rgba(246, 211, 136, 0.62);
    background:
      linear-gradient(180deg, rgba(14, 38, 44, 0.97) 0%, rgba(6, 18, 22, 0.98) 100%);
    box-shadow:
      inset 0 0 0 2px rgba(7, 20, 24, 0.75),
      inset 0 0 0 3px rgba(246, 211, 136, 0.2),
      0 12px 28px rgba(0, 0, 0, 0.55);
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .vine-tooltip::before {
    content: '';
    position: absolute;
    top: 0;
    left: 16px;
    right: 16px;
    height: 2px;
    border-radius: 999px;
    background: linear-gradient(90deg, transparent, var(--kf-ochre), transparent);
    opacity: 0.85;
  }

  .vine-tooltip.accent-git::before {
    background: linear-gradient(90deg, transparent, #82e6be, transparent);
  }

  .vine-tooltip.accent-present::before {
    background: linear-gradient(90deg, transparent, var(--kf-cerulean), transparent);
  }

  .vine-tooltip.placement-top {
    transform: translate(-50%, -100%);
  }

  .vine-tooltip.placement-bottom {
    transform: translate(-50%, 0);
  }

  @media (prefers-reduced-motion: no-preference) {
    .vine-tooltip.placement-top {
      animation: kfTooltipInTop 140ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    .vine-tooltip.placement-bottom {
      animation: kfTooltipInBottom 140ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
  }

  @keyframes kfTooltipInTop {
    from { opacity: 0; transform: translate(-50%, calc(-100% + 5px)) scale(0.96); }
    to { opacity: 1; transform: translate(-50%, -100%) scale(1); }
  }

  @keyframes kfTooltipInBottom {
    from { opacity: 0; transform: translate(-50%, -5px) scale(0.96); }
    to { opacity: 1; transform: translate(-50%, 0) scale(1); }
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

  /* Illuminated Lectern Folio — nestled cleanly between bottom-left & bottom-right corner medallions */
  .folio-panel {
    position: relative;
    display: flex;
    flex-direction: column;
    flex-shrink: 0;
    height: 228px;
    margin-inline: clamp(68px, 8vw, 88px);
  }

  .folio-clasp {
    position: absolute;
    width: 12px;
    height: 12px;
    pointer-events: none;
    z-index: 3;
    border-color: rgba(246, 211, 136, 0.78);
    border-style: solid;
    border-width: 0;
  }

  .folio-clasp.tl { top: 4px; left: 4px; border-top-width: 1.5px; border-left-width: 1.5px; border-top-left-radius: 11px; }
  .folio-clasp.tr { top: 4px; right: 4px; border-top-width: 1.5px; border-right-width: 1.5px; border-top-right-radius: 11px; }
  .folio-clasp.bl { bottom: 4px; left: 4px; border-bottom-width: 1.5px; border-left-width: 1.5px; border-bottom-left-radius: 11px; }
  .folio-clasp.br { bottom: 4px; right: 4px; border-bottom-width: 1.5px; border-right-width: 1.5px; border-bottom-right-radius: 11px; }

  .day-folio {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 12px 16px;
    border-radius: 16px;
    border: 1px solid rgba(246, 211, 136, 0.5);
    background:
      linear-gradient(180deg, rgba(15, 38, 44, calc(var(--kf-opacity) * 0.88 + 0.1)) 0%, rgba(7, 20, 25, calc(var(--kf-opacity) * 0.9 + 0.08)) 100%);
    box-shadow:
      inset 0 1px 0 rgba(255, 240, 194, 0.24),
      inset 0 0 18px rgba(70, 217, 236, 0.06);
    min-height: 0;
    overflow: hidden;
  }

  @media (prefers-reduced-motion: no-preference) {
    .day-folio {
      animation: kfFolioIn 210ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    :global(.kf-view-outgoing-over) .day-folio,
    :global(.kf-view-outgoing-under) .day-folio {
      animation: none;
    }
  }

  @keyframes kfFolioIn {
    from { opacity: 0; transform: translateY(4px); }
    to { opacity: 1; transform: translateY(0); }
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
    height: 7px;
    border-radius: 999px;
    overflow: hidden;
    border: 1px solid rgba(246, 211, 136, 0.35);
    background: rgba(7, 20, 24, 0.65);
  }

  .lang-seg {
    height: 100%;
    border-right: 1px solid rgba(7, 20, 24, 0.78);
  }

  .lang-seg:last-child {
    border-right: none;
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
