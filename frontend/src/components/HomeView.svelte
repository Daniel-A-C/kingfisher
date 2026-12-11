<script lang="ts">
  import { edgeHighlight } from '../lib/edgeHighlight';
  import { resolveStillWatersArt } from '../lib/stillWatersCatalog';
  import type { ProjectOverview } from '../lib/types';

  interface Props {
    overviews: ProjectOverview[];
    loading: boolean;
    onOpenProject: (path: string) => void;
    onInitFolder: () => void;
    onRefresh: () => void;
  }

  let {
    overviews,
    loading,
    onOpenProject,
    onInitFolder,
    onRefresh,
  }: Props = $props();

  type SortMode = 'recent' | 'name' | 'tasks' | 'lines' | 'size' | 'commits';
  let query = $state('');
  let sortMode = $state<SortMode>('recent');
  let searchInputEl: HTMLInputElement | undefined = $state();

  function handleWindowKeydown(e: KeyboardEvent) {
    if (document.querySelector('dialog[open]')) return;
    const activeEl = document.activeElement;
    const isTyping =
      activeEl instanceof HTMLInputElement ||
      activeEl instanceof HTMLTextAreaElement ||
      activeEl instanceof HTMLSelectElement;
    const meta = e.metaKey || e.ctrlKey;

    // ⌘F -> Focus project search filter
    if (meta && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'f') {
      e.preventDefault();
      searchInputEl?.focus();
      searchInputEl?.select();
      return;
    }

    // ⌘R -> Rescan projects & Git telemetry
    if (meta && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'r') {
      e.preventDefault();
      if (!loading) onRefresh();
      return;
    }

    // / -> Focus project search filter when not typing
    if (!meta && !e.altKey && !isTyping && e.key === '/') {
      e.preventDefault();
      searchInputEl?.focus();
    }
  }

  let totals = $derived.by(() => {
    let projects = overviews.length;
    let openTabs = 0;
    let totalTasks = 0;
    let readyTasks = 0;
    let activeTasks = 0;
    let doneTasks = 0;
    let totalBytes = 0;
    let totalLines = 0;
    let totalFiles = 0;
    let totalCommits = 0;

    for (const p of overviews) {
      if (p.is_open) openTabs++;
      totalTasks += p.tasks.total;
      readyTasks += p.tasks.ready;
      activeTasks += p.tasks.active;
      doneTasks += p.tasks.done;
      totalBytes += p.git.total_bytes;
      totalLines += p.git.total_lines ?? 0;
      totalFiles += p.git.tracked_files;
      totalCommits += p.git.commit_count;
    }

    return {
      projects,
      openTabs,
      totalTasks,
      readyTasks,
      activeTasks,
      doneTasks,
      totalBytes,
      totalLines,
      totalFiles,
      totalCommits,
    };
  });

  let filteredAndSorted = $derived.by(() => {
    const q = query.trim().toLowerCase();
    const list = q
      ? overviews.filter(
          (p) =>
            p.name.toLowerCase().includes(q) ||
            p.prefix.toLowerCase().includes(q) ||
            p.path.toLowerCase().includes(q) ||
            p.git.branch.toLowerCase().includes(q) ||
            p.git.languages.some((l) => l.name.toLowerCase().includes(q))
        )
      : [...overviews];

    list.sort((a, b) => {
      switch (sortMode) {
        case 'name':
          return a.name.localeCompare(b.name);
        case 'tasks': {
          const openA = a.tasks.ready + a.tasks.active;
          const openB = b.tasks.ready + b.tasks.active;
          if (openA !== openB) return openB - openA;
          return b.tasks.total - a.tasks.total;
        }
        case 'lines':
          return (b.git.total_lines ?? 0) - (a.git.total_lines ?? 0);
        case 'size':
          return b.git.total_bytes - a.git.total_bytes;
        case 'commits':
          return b.git.commit_count - a.git.commit_count;
        case 'recent':
        default: {
          if (a.is_active !== b.is_active) return a.is_active ? -1 : 1;
          if (a.is_open !== b.is_open) return a.is_open ? -1 : 1;
          const tA = a.git.last_commit_at || a.last_opened || '';
          const tB = b.git.last_commit_at || b.last_opened || '';
          if (tA !== tB) return tB.localeCompare(tA);
          return a.name.localeCompare(b.name);
        }
      }
    });

    return list;
  });

  function formatBytes(bytes: number): string {
    if (!bytes || bytes <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let idx = 0;
    let val = bytes;
    while (val >= 1024 && idx < units.length - 1) {
      val /= 1024;
      idx++;
    }
    return idx === 0 ? `${Math.round(val)} ${units[idx]}` : `${val.toFixed(val >= 100 ? 0 : 1)} ${units[idx]}`;
  }

  function formatLines(lines: number): string {
    if (!lines || lines <= 0) return '0';
    if (lines >= 1_000_000) return `${(lines / 1_000_000).toFixed(1)}M`;
    if (lines >= 100_000) return `${(lines / 1_000).toFixed(1)}k`;
    return lines.toLocaleString();
  }

  function formatRelativeTime(iso: string): string {
    if (!iso) return 'No commits yet';
    const ms = Date.parse(iso);
    if (Number.isNaN(ms)) return '';
    const diffSec = Math.max(0, Math.floor((Date.now() - ms) / 1000));
    if (diffSec < 60) return 'just now';
    const diffMin = Math.floor(diffSec / 60);
    if (diffMin < 60) return `${diffMin}m ago`;
    const diffHr = Math.floor(diffMin / 60);
    if (diffHr < 24) return `${diffHr}h ago`;
    const diffDay = Math.floor(diffHr / 24);
    if (diffDay < 30) return `${diffDay}d ago`;
    const diffMo = Math.floor(diffDay / 30);
    if (diffMo < 12) return `${diffMo}mo ago`;
    return `${Math.floor(diffMo / 12)}y ago`;
  }

  const sortOptions: { id: SortMode; label: string }[] = [
    { id: 'recent', label: 'Recent' },
    { id: 'tasks', label: 'Tasks' },
    { id: 'lines', label: 'Lines' },
    { id: 'size', label: 'Size' },
    { id: 'commits', label: 'Commits' },
    { id: 'name', label: 'A–Z' },
  ];

  function compactPath(fullPath: string): string {
    return fullPath.replace(/^\/(?:Users|home)\/[^/]+/, '~');
  }
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<section class="home-view kf-scroll">
  <!-- Lavishly Ornate Symmetrical Art Nouveau "The Grand Aviary" Pediment -->
  <header class="home-banner">
    <svg
      class="aviary-ornament-svg"
      viewBox="0 0 960 116"
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <defs>
        <radialGradient id="aviarySunburst" cx="50%" cy="54%" r="46%">
          <stop offset="0%" stop-color="rgba(246, 211, 136, 0.24)" />
          <stop offset="42%" stop-color="rgba(150, 38, 48, 0.22)" />
          <stop offset="76%" stop-color="rgba(30, 168, 184, 0.12)" />
          <stop offset="100%" stop-color="transparent" />
        </radialGradient>
        <linearGradient id="aviaryGoldGrad" x1="0%" y1="0%" x2="100%" y2="0%">
          <stop offset="0%" stop-color="rgba(220, 162, 72, 0.25)" />
          <stop offset="22%" stop-color="#e2ab50" />
          <stop offset="50%" stop-color="#fff0c2" />
          <stop offset="78%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="rgba(220, 162, 72, 0.25)" />
        </linearGradient>
      </defs>

      <!-- Warm stained-glass sunburst halo behind the centered title -->
      <ellipse cx="480" cy="60" rx="340" ry="52" fill="url(#aviarySunburst)" />

      <!-- Outer gilded lancet/omega architectural frame -->
      <path
        d="M18 98 C18 32, 86 12, 220 14 C340 16, 412 22, 480 6 C548 22, 620 16, 740 14 C874 12, 942 32, 942 98"
        fill="none"
        stroke="url(#aviaryGoldGrad)"
        stroke-width="1.9"
        stroke-linecap="round"
      />
      <!-- Secondary crimson leaded fillet -->
      <path
        d="M34 102 C38 44, 102 22, 232 24 C346 26, 418 30, 480 15 C542 30, 614 26, 728 24 C858 22, 922 44, 926 102"
        fill="none"
        stroke="rgba(150, 38, 48, 0.72)"
        stroke-width="1.3"
      />

      <!-- Symmetrical Horta whiplash side scrolls & cerulean tendrils -->
      <path
        d="M28 58 C78 26, 134 86, 198 58 C236 42, 258 58, 286 58"
        fill="none"
        stroke="url(#aviaryGoldGrad)"
        stroke-width="1.5"
        stroke-linecap="round"
      />
      <path
        d="M932 58 C882 26, 826 86, 762 58 C724 42, 702 58, 674 58"
        fill="none"
        stroke="url(#aviaryGoldGrad)"
        stroke-width="1.5"
        stroke-linecap="round"
      />
      <path
        d="M54 78 C110 92, 168 38, 234 74 C258 86, 282 78, 306 72"
        fill="none"
        stroke="rgba(70, 217, 236, 0.62)"
        stroke-width="1.15"
        stroke-linecap="round"
      />
      <path
        d="M906 78 C850 92, 792 38, 726 74 C702 86, 678 78, 654 72"
        fill="none"
        stroke="rgba(70, 217, 236, 0.62)"
        stroke-width="1.15"
        stroke-linecap="round"
      />

      <!-- Twin flanking Art Nouveau botanical lotus medallions -->
      <g>
        <path d="M126 58 Q 148 42, 170 58 Q 148 74, 126 58 Z" fill="rgba(150, 38, 48, 0.45)" stroke="#f6d388" stroke-width="1.1" />
        <circle cx="148" cy="58" r="4.5" fill="#46d9ec" stroke="#fff0c2" stroke-width="1" />
        <circle cx="96" cy="58" r="2.2" fill="#f6d388" />
        <circle cx="204" cy="58" r="2.2" fill="#f6d388" />
      </g>
      <g>
        <path d="M790 58 Q 812 42, 834 58 Q 812 74, 790 58 Z" fill="rgba(150, 38, 48, 0.45)" stroke="#f6d388" stroke-width="1.1" />
        <circle cx="812" cy="58" r="4.5" fill="#46d9ec" stroke="#fff0c2" stroke-width="1" />
        <circle cx="864" cy="58" r="2.2" fill="#f6d388" />
        <circle cx="756" cy="58" r="2.2" fill="#f6d388" />
      </g>

      <!-- Top-center crown lotus & cerulean cabochon -->
      <path
        d="M452 18 Q 480 3, 508 18 Q 480 28, 452 18 Z"
        fill="rgba(14, 48, 54, 0.92)"
        stroke="#fff0c2"
        stroke-width="1.2"
      />
      <circle cx="480" cy="17" r="4.2" fill="#46d9ec" stroke="#fff0c2" stroke-width="1.1" />
      <circle cx="436" cy="20" r="1.8" fill="#f6d388" />
      <circle cx="524" cy="20" r="1.8" fill="#f6d388" />

      <!-- Lower gilded filigree cradle beneath the title -->
      <path
        d="M150 100 C270 112, 390 96, 480 108 C570 96, 690 112, 810 100"
        fill="none"
        stroke="url(#aviaryGoldGrad)"
        stroke-width="1.35"
        stroke-linecap="round"
      />
      <circle cx="480" cy="106" r="3" fill="#f6d388" stroke="#962630" stroke-width="1" />
    </svg>

    <h1 class="home-title">The Grand Aviary</h1>
  </header>

  <!-- Aggregate Stained-Glass Medallion Summary Strip -->
  <dl class="summary-medallions">
    <div class="medallion">
      <dt class="medallion-label">Projects</dt>
      <dd class="medallion-value">{totals.projects}</dd>
      <dd class="medallion-sub">{totals.openTabs} open in tabs</dd>
    </div>
    <div class="medallion">
      <dt class="medallion-label">Task Queue</dt>
      <dd class="medallion-value">{totals.readyTasks + totals.activeTasks}</dd>
      <dd class="medallion-sub">
        {totals.activeTasks} in flight · {totals.readyTasks} ready · {totals.doneTasks} landed
      </dd>
    </div>
    <div class="medallion">
      <dt class="medallion-label">Tracked Codebase</dt>
      <dd class="medallion-value" title="{totals.totalLines.toLocaleString()} lines of code">
        {formatLines(totals.totalLines)} LOC
      </dd>
      <dd class="medallion-sub">
        {formatBytes(totals.totalBytes)} · {totals.totalFiles.toLocaleString()} files
      </dd>
    </div>
    <div class="medallion">
      <dt class="medallion-label">Git History</dt>
      <dd class="medallion-value">{totals.totalCommits.toLocaleString()}</dd>
      <dd class="medallion-sub">commits across repositories</dd>
    </div>
  </dl>

  <!-- Filter, Ornate Sort Strip & Compact Actions -->
  <div class="home-toolbar">
    <div class="search-field">
      <label for="home-search" class="visually-hidden">Filter projects by name, prefix, branch, or language</label>
      <input
        bind:this={searchInputEl}
        id="home-search"
        type="search"
        class="kf-input home-search-input"
        placeholder="Filter by project, branch, or language… (⌘F or /)"
        bind:value={query}
        onkeydown={(e) => {
          if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            if (query) {
              query = '';
            } else {
              searchInputEl?.blur();
            }
          }
        }}
      />
    </div>

    <div class="sort-jewel-bar" role="group" aria-label="Sort projects">
      {#each sortOptions as opt (opt.id)}
        <button
          type="button"
          class="sort-pill"
          class:active={sortMode === opt.id}
          aria-pressed={sortMode === opt.id}
          onclick={() => (sortMode = opt.id)}
        >
          {opt.label}
        </button>
      {/each}
    </div>

    <div class="toolbar-icons">
      <button
        type="button"
        class="kf-icon-pill"
        onclick={onRefresh}
        disabled={loading}
        title="Rescan projects & Git telemetry (⌘R)"
        aria-label="Rescan projects"
      >
        {loading ? '◌' : '↻'}
      </button>
      <button
        type="button"
        class="kf-icon-pill"
        onclick={onInitFolder}
        title="Initialize a project folder"
        aria-label="Initialize a project folder"
      >
        +
      </button>
    </div>
  </div>

  <!-- Project Cards Grid -->
  {#if loading && overviews.length === 0}
    <div class="home-empty" role="status">
      <progress aria-label="Loading project overviews"></progress>
      <p>Inspecting repositories and Git telemetry…</p>
    </div>
  {:else if filteredAndSorted.length === 0}
    <div class="home-empty">
      <span class="empty-glyph" aria-hidden="true">✦</span>
      {#if overviews.length === 0}
        <h2>No Projects in the Aviary Yet</h2>
        <p>Initialize any local folder to create a gitignored <code>.kingfisher.yaml</code> board.</p>
        <button type="button" class="kf-btn kf-btn-primary" onclick={onInitFolder}>
          ✦ Open or Initialize a Project Folder
        </button>
      {:else}
        <h2>No Matching Projects</h2>
        <p>No projects matched "{query}".</p>
        <button type="button" class="kf-btn" onclick={() => (query = '')}>Clear Filter</button>
      {/if}
    </div>
  {:else}
    <div class="project-grid">
      {#each filteredAndSorted as proj (proj.path)}
        {@const projArt = resolveStillWatersArt(proj.art, proj.name)}
        <article
          class="project-card"
          class:is-open={proj.is_open}
          class:is-active={proj.is_active}
          style="--kf-card-accent: {projArt.theme.primary}; --kf-card-deep: {projArt.theme.primaryDeep}; --kf-card-secondary: {projArt.theme.secondary}; --kf-card-surface-rgb: {projArt.theme.cardRgb}; --kf-card-base-rgb: {projArt.theme.surfaceRgb};"
          use:edgeHighlight
        >
          <!-- Decorative Art Nouveau top arch accent -->
          <svg class="card-arch-ornament" viewBox="0 0 280 14" preserveAspectRatio="none" aria-hidden="true">
            <path d="M8 12 Q 140 -2, 272 12" fill="none" stroke="rgba(246, 211, 136, 0.52)" stroke-width="1.2" />
            <circle cx="140" cy="5" r="2.4" fill={projArt.theme.primary} />
          </svg>

          <header class="card-head">
            <div class="card-title-row">
              <span class="card-prefix">{proj.prefix}</span>
              <h2 class="card-name">
                <button
                  type="button"
                  class="card-primary-btn"
                  onclick={() => onOpenProject(proj.path)}
                >
                  {proj.name}
                </button>
              </h2>
              {#if proj.is_active}
                <span class="status-pill active-pill">Active</span>
              {:else if proj.is_open}
                <span class="status-pill open-pill">Open</span>
              {/if}
            </div>

            <div class="git-branch-row">
              {#if proj.git.is_git_repo}
                <span class="branch-badge" title="Current Git branch">
                  ⎇ {proj.git.branch || 'HEAD'}
                </span>
                {#if proj.git.dirty_count > 0}
                  <span class="dirty-badge" title="{proj.git.dirty_count} uncommitted change(s)">
                    ● {proj.git.dirty_count} dirty
                  </span>
                {:else}
                  <span class="clean-badge">✓ clean</span>
                {/if}
              {:else}
                <span class="non-git-badge">Not a Git repo</span>
              {/if}
            </div>
          </header>

          <div class="card-body">
            <!-- Board Task Breakdown -->
            <div class="task-pills" aria-label="Task counts">
              <span class="t-pill t-active" title="In Flight">
                <strong>{proj.tasks.active}</strong> in flight
              </span>
              <span class="t-pill t-ready" title="Ready to Dive">
                <strong>{proj.tasks.ready}</strong> ready
              </span>
              <span class="t-pill t-done" title="Landed">
                <strong>{proj.tasks.done}</strong> done
              </span>
              {#if proj.tasks.high_priority_open > 0}
                <span class="t-pill t-high" title="High or critical open tasks">
                  ✦ {proj.tasks.high_priority_open} high
                </span>
              {/if}
            </div>

            {#if proj.tasks.next_task_id}
              <div class="next-up">
                <span class="next-label">Next:</span>
                <span class="next-id">{proj.tasks.next_task_id}</span>
                <span class="next-title">{proj.tasks.next_task_title}</span>
              </div>
            {/if}

            <!-- Git Size & Telemetry -->
            {#if proj.git.is_git_repo}
              <dl class="git-metrics">
                <div class="metric">
                  <dt>Lines</dt>
                  <dd title="{(proj.git.total_lines ?? 0).toLocaleString()} lines of code">
                    {formatLines(proj.git.total_lines ?? 0)}
                  </dd>
                </div>
                <div class="metric">
                  <dt>Size</dt>
                  <dd>{formatBytes(proj.git.total_bytes)}</dd>
                </div>
                <div class="metric">
                  <dt>Files</dt>
                  <dd>{proj.git.tracked_files.toLocaleString()}</dd>
                </div>
                <div class="metric">
                  <dt>Commits</dt>
                  <dd>{proj.git.commit_count.toLocaleString()}</dd>
                </div>
                <div class="metric">
                  <dt>Updated</dt>
                  <dd>{formatRelativeTime(proj.git.last_commit_at)}</dd>
                </div>
              </dl>

              <!-- Language Makeup Stained-Glass Bar -->
              {#if proj.git.languages.length > 0}
                <div class="makeup-section">
                  <div class="makeup-bar" aria-hidden="true">
                    {#each proj.git.languages as lang (lang.name)}
                      <span
                        class="makeup-segment"
                        style:width="{Math.max(lang.percent, 2)}%"
                        style:background={lang.color}
                        title="{lang.name}: {lang.percent}% ({(lang.lines ?? 0).toLocaleString()} lines, {formatBytes(lang.bytes)}, {lang.files} files)"
                      ></span>
                    {/each}
                  </div>
                  <ul role="list" class="lang-legend" aria-label="Language makeup">
                    {#each proj.git.languages as lang (lang.name)}
                      <li class="lang-item">
                        <span class="lang-dot" style:background={lang.color} aria-hidden="true"></span>
                        <span class="lang-name">{lang.name}</span>
                        <span class="lang-pct">{lang.percent}%</span>
                      </li>
                    {/each}
                  </ul>
                </div>
              {/if}

              {#if proj.git.last_commit_msg}
                <p class="last-commit" title={proj.git.last_commit_msg}>
                  <span class="commit-glyph" aria-hidden="true">↳</span>
                  {proj.git.last_commit_msg}
                </p>
              {/if}
            {/if}
          </div>

          <footer class="card-footer">
            <span class="card-path" title={proj.path}>{compactPath(proj.path)}</span>
            <span class="open-cue" aria-hidden="true">
              {proj.is_active ? 'Viewing →' : 'Open Board →'}
            </span>
          </footer>
        </article>
      {/each}
    </div>
  {/if}
</section>

<style>
  .home-view {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 18px 26px 72px;
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .home-banner {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 98px;
    padding: 24px 32px;
    border-radius: 36px 36px 20px 20px;
    border: 1.5px solid var(--kf-lead-gold-bright);
    background:
      radial-gradient(ellipse at 50% 0%, rgba(246, 211, 136, 0.2), transparent 58%),
      radial-gradient(ellipse at 16% 50%, rgba(30, 168, 184, 0.16), transparent 48%),
      radial-gradient(ellipse at 84% 50%, rgba(150, 38, 48, 0.18), transparent 48%),
      linear-gradient(
        180deg,
        rgba(14, 42, 46, calc(var(--kf-opacity) * 0.9)) 0%,
        rgba(7, 20, 24, calc(var(--kf-opacity) * 0.84)) 100%
      );
    box-shadow:
      0 14px 38px rgba(0, 0, 0, 0.36),
      inset 0 0 0 3px rgba(220, 162, 72, 0.14),
      inset 0 1px 0 rgba(255, 240, 194, 0.5);
    overflow: hidden;
  }

  .aviary-ornament-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }

  .home-title {
    position: relative;
    z-index: 2;
    margin: 0;
    text-align: center;
    font-family: var(--font-display);
    font-size: clamp(26px, 3.2vw, 34px);
    font-weight: 600;
    letter-spacing: 0.16em;
    color: #fff2ce;
    text-shadow:
      0 2px 10px rgba(0, 0, 0, 0.78),
      0 0 22px rgba(246, 211, 136, 0.32);
  }

  /* Summary Medallions */
  .summary-medallions {
    margin: 0;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 12px;
  }

  .medallion {
    position: relative;
    overflow: hidden;
    padding: 13px 16px;
    border-radius: 16px;
    border: 1px solid var(--kf-lead-gold);
    background: linear-gradient(
      180deg,
      rgba(13, 36, 38, calc(var(--kf-opacity) * 0.84)) 0%,
      rgba(7, 20, 21, calc(var(--kf-opacity) * 0.78)) 100%
    );
    box-shadow: inset 0 1px 0 rgba(246, 211, 136, 0.22);
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .medallion-label {
    font-family: var(--font-mono);
    font-size: 10px;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: var(--kf-ivory-dim);
  }

  .medallion-value {
    margin: 0;
    font-family: var(--font-display);
    font-size: 24px;
    font-weight: 600;
    color: var(--kf-ochre);
    line-height: 1.15;
  }

  .medallion-sub {
    margin: 0;
    font-size: 11.5px;
    color: var(--kf-ivory-soft);
  }

  /* Toolbar */
  .home-toolbar {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
  }

  .search-field {
    flex: 1;
    min-width: 220px;
  }

  .home-search-input {
    border-radius: 999px;
    padding: 8px 16px;
  }

  .sort-jewel-bar {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 3px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.48);
    background: linear-gradient(
      180deg,
      rgba(12, 34, 38, calc(var(--kf-opacity) * 0.86 + 0.12)) 0%,
      rgba(6, 17, 20, calc(var(--kf-opacity) * 0.84 + 0.1)) 100%
    );
    box-shadow: inset 0 1px 0 rgba(246, 211, 136, 0.2);
  }

  .sort-pill {
    padding: 5px 11px;
    border: 1px solid transparent;
    border-radius: 999px;
    background: transparent;
    color: var(--kf-ivory-dim);
    font-family: var(--font-display);
    font-size: 12px;
    letter-spacing: 0.06em;
    cursor: pointer;
    transition:
      color 140ms ease,
      background 140ms ease,
      border-color 140ms ease,
      box-shadow 140ms ease;
  }

  .sort-pill:hover {
    color: var(--kf-ochre);
    background: rgba(220, 162, 72, 0.14);
  }

  .sort-pill.active {
    color: #e6fbff;
    border-color: rgba(70, 217, 236, 0.72);
    background: linear-gradient(135deg, rgba(24, 118, 132, 0.72), rgba(10, 42, 48, 0.9));
    box-shadow:
      0 0 10px rgba(70, 217, 236, 0.25),
      inset 0 1px 0 rgba(180, 246, 255, 0.38);
  }

  .toolbar-icons {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .kf-icon-pill {
    width: 32px;
    height: 32px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    border: 1px solid rgba(220, 162, 72, 0.48);
    background: rgba(10, 28, 32, calc(var(--kf-opacity) * 0.8 + 0.14));
    color: var(--kf-ochre);
    font-size: 15px;
    cursor: pointer;
    transition: border-color 140ms ease, background 140ms ease, color 140ms ease;
  }

  .kf-icon-pill:hover:not(:disabled) {
    border-color: var(--kf-cerulean);
    color: #e6fbff;
    background: rgba(24, 118, 132, 0.38);
  }

  .kf-icon-pill:disabled {
    opacity: 0.5;
    cursor: default;
  }

  /* Project Grid */
  .project-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(330px, 1fr));
    gap: 16px;
  }

  /* Container-query responsive Art Nouveau specimen card */
  .project-card {
    position: relative;
    container-type: inline-size;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 18px 18px 14px;
    border-radius: 22px 22px 14px 14px;
    border: 1.5px solid color-mix(in srgb, var(--kf-card-accent, #46d9ec) 30%, rgba(220, 162, 72, 0.52));
    background:
      radial-gradient(
        ellipse at 50% 0%,
        color-mix(in srgb, var(--kf-card-accent, #46d9ec) 22%, transparent),
        transparent 62%
      ),
      radial-gradient(
        ellipse at 100% 100%,
        color-mix(in srgb, var(--kf-card-secondary, #c83e47) 14%, transparent),
        transparent 56%
      ),
      linear-gradient(
        180deg,
        rgba(var(--kf-card-surface-rgb, 14, 37, 39), calc(var(--kf-opacity) * 0.9)) 0%,
        rgba(var(--kf-card-base-rgb, 8, 22, 23), calc(var(--kf-opacity) * 0.84)) 100%
      );
    box-shadow:
      0 10px 26px rgba(0, 0, 0, 0.32),
      inset 0 1px 0 color-mix(in srgb, var(--kf-card-accent, #46d9ec) 30%, rgba(246, 211, 136, 0.3));
    overflow: hidden;
    transition: border-color 150ms ease, transform 150ms ease, box-shadow 150ms ease;
  }

  .project-card.is-active {
    border-color: var(--kf-card-accent, var(--kf-cerulean));
    box-shadow:
      0 12px 30px rgba(0, 0, 0, 0.4),
      0 0 20px color-mix(in srgb, var(--kf-card-accent, #46d9ec) 26%, transparent),
      inset 0 1px 0 color-mix(in srgb, var(--kf-card-accent, #46d9ec) 44%, #ffffff);
  }

  .project-card:has(.card-primary-btn:hover) {
    border-color: color-mix(in srgb, var(--kf-card-accent, #46d9ec) 52%, var(--kf-ochre));
    transform: translateY(-2px);
    box-shadow:
      0 16px 34px rgba(0, 0, 0, 0.42),
      0 0 20px color-mix(in srgb, var(--kf-card-accent, #46d9ec) 24%, rgba(220, 162, 72, 0.2)),
      inset 0 1px 0 rgba(246, 211, 136, 0.48);
  }

  .project-card:has(.card-primary-btn:focus-visible) {
    outline: 2.5px solid var(--kf-card-accent, var(--kf-cerulean));
    outline-offset: 3px;
  }

  .card-arch-ornament {
    position: absolute;
    top: 3px;
    left: 12%;
    width: 76%;
    height: 12px;
    pointer-events: none;
  }

  .card-head {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .card-title-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .card-prefix {
    font-family: var(--font-mono);
    font-size: 10.5px;
    font-weight: 600;
    color: var(--kf-ochre);
    padding: 2px 7px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.5);
    background: rgba(220, 162, 72, 0.14);
    flex-shrink: 0;
  }

  .card-name {
    margin: 0;
    flex: 1;
    min-width: 0;
    font-family: var(--font-display);
    font-size: 18px;
    font-weight: 600;
    letter-spacing: 0.04em;
    color: var(--kf-ivory);
  }

  /* Stretched-button primary action per modern-web-guidance card pattern */
  .card-primary-btn {
    background: transparent;
    border: none;
    padding: 0;
    margin: 0;
    color: inherit;
    font: inherit;
    letter-spacing: inherit;
    text-align: left;
    cursor: pointer;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    display: block;
  }

  .card-primary-btn::after {
    content: '';
    position: absolute;
    inset: 0;
  }

  .card-primary-btn:focus-visible {
    outline: none; /* Focus ring drawn on .project-card */
  }

  .status-pill {
    font-family: var(--font-mono);
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 999px;
    flex-shrink: 0;
  }

  .active-pill {
    border: 1px solid var(--kf-cerulean);
    background: rgba(70, 217, 236, 0.2);
    color: #c7f7fe;
  }

  .open-pill {
    border: 1px solid rgba(220, 162, 72, 0.55);
    background: rgba(220, 162, 72, 0.14);
    color: var(--kf-ochre);
  }

  .git-branch-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    font-family: var(--font-mono);
    font-size: 11px;
  }

  .branch-badge {
    color: var(--kf-cerulean);
    background: rgba(70, 217, 236, 0.1);
    border: 1px solid rgba(70, 217, 236, 0.34);
    padding: 1px 8px;
    border-radius: 6px;
    max-width: 200px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .dirty-badge {
    color: #f6b368;
  }

  .clean-badge {
    color: var(--kf-sage);
  }

  .non-git-badge {
    color: var(--kf-ivory-dim);
    font-style: italic;
  }

  .card-body {
    display: flex;
    flex-direction: column;
    gap: 10px;
    flex: 1;
  }

  .task-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .t-pill {
    font-size: 11px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.28);
    background: rgba(8, 22, 23, 0.56);
    color: var(--kf-ivory-soft);
  }

  .t-pill strong {
    font-family: var(--font-mono);
    color: var(--kf-ivory);
  }

  .t-active {
    border-color: rgba(70, 217, 236, 0.45);
  }
  .t-active strong {
    color: var(--kf-cerulean);
  }

  .t-high {
    border-color: rgba(230, 93, 56, 0.55);
    color: #ffcabd;
  }

  .next-up {
    display: flex;
    align-items: baseline;
    gap: 6px;
    padding: 6px 10px;
    border-radius: 10px;
    border: 1px solid rgba(220, 162, 72, 0.26);
    background: rgba(6, 17, 18, 0.48);
    font-size: 11.5px;
    min-width: 0;
  }

  .next-label {
    color: var(--kf-ivory-dim);
    font-family: var(--font-mono);
    font-size: 10px;
    text-transform: uppercase;
    flex-shrink: 0;
  }

  .next-id {
    font-family: var(--font-mono);
    color: var(--kf-ochre);
    font-size: 10.5px;
    flex-shrink: 0;
  }

  .next-title {
    color: var(--kf-ivory);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Git metrics grid adapts to card inline-size */
  .git-metrics {
    margin: 0;
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 6px;
    padding: 8px 10px;
    border-radius: 10px;
    background: rgba(6, 17, 18, 0.46);
    border: 1px solid rgba(220, 162, 72, 0.22);
  }

  @container (max-width: 360px) {
    .git-metrics {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  .metric {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
  }

  .metric dt {
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--kf-ivory-dim);
  }

  .metric dd {
    margin: 0;
    font-family: var(--font-mono);
    font-size: 12px;
    font-weight: 600;
    color: var(--kf-ivory);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Language Makeup Stained-Glass Bar */
  .makeup-section {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .makeup-bar {
    display: flex;
    height: 8px;
    border-radius: 999px;
    overflow: hidden;
    background: rgba(6, 17, 18, 0.65);
    border: 1px solid rgba(220, 162, 72, 0.34);
    gap: 1px;
  }

  .makeup-segment {
    height: 100%;
    display: block;
    min-width: 3px;
  }

  .lang-legend {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-wrap: wrap;
    gap: 5px 10px;
  }

  .lang-item {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 11px;
    color: var(--kf-ivory-soft);
  }

  .lang-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex-shrink: 0;
    box-shadow: 0 0 6px rgba(0, 0, 0, 0.45);
  }

  .lang-pct {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ivory-dim);
  }

  .last-commit {
    margin: 0;
    font-size: 11.5px;
    color: var(--kf-ivory-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .commit-glyph {
    color: var(--kf-ochre);
    margin-right: 4px;
  }

  .card-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-top: 8px;
    border-top: 1px solid rgba(220, 162, 72, 0.22);
    font-size: 11px;
  }

  .card-path {
    font-family: var(--font-mono);
    color: var(--kf-ivory-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }

  .open-cue {
    font-family: var(--font-display);
    font-size: 12px;
    letter-spacing: 0.05em;
    color: var(--kf-ochre);
    flex-shrink: 0;
  }

  .home-empty {
    margin: auto;
    max-width: 440px;
    text-align: center;
    padding: 40px 28px;
    border-radius: 28px;
    border: 1.5px solid var(--kf-lead-gold);
    background: rgba(10, 28, 30, calc(var(--kf-opacity) * 0.85 + 0.14));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
  }

  .empty-glyph {
    font-size: 28px;
    color: var(--kf-cerulean);
  }

  .home-empty h2 {
    margin: 0;
    font-family: var(--font-display);
    color: var(--kf-ochre);
    font-size: 20px;
  }

  .home-empty p {
    margin: 0;
    font-size: 13px;
    color: var(--kf-ivory-soft);
  }
</style>
