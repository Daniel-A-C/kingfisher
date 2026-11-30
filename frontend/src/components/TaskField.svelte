<script lang="ts">
  import type { Board, Task } from '../lib/types';

  interface Props {
    board: Board;
    projectPath: string;
    parseError?: string;
    onSelectTask: (task: Task) => void;
    onTogglePin: (taskID: string) => void;
    onCompleteTask: (taskID: string) => void;
    onOpenChronicle: () => void;
    onQuickCapture: () => void;
  }

  let {
    board,
    projectPath,
    parseError,
    onSelectTask,
    onTogglePin,
    onCompleteTask,
    onOpenChronicle,
    onQuickCapture,
  }: Props = $props();

  let landingIDs = $state<Record<string, boolean>>({});
  let portalPulse = $state(false);
  let pulseTimer: number | undefined;

  let openTasks = $derived(board.tasks.filter((t) => t.status !== 'done'));
  let doneCount = $derived(board.tasks.filter((t) => t.status === 'done').length);

  // Pinned tasks (plus any actively in-flight task) rise to the top "Selected Next" shelf
  let pinnedTasks = $derived(
    openTasks.filter((t) => Boolean(t.pinned) || t.status === 'active')
  );
  let remainingTasks = $derived(
    openTasks.filter((t) => !t.pinned && t.status !== 'active')
  );

  const priorityGlyph: Record<string, string> = {
    critical: '◆',
    high: '◈',
    medium: '✦',
    low: '❀',
  };

  function handleLandClick(e: MouseEvent, taskID: string) {
    e.stopPropagation();
    if (landingIDs[taskID]) return;
    landingIDs = { ...landingIDs, [taskID]: true };

    window.setTimeout(() => {
      onCompleteTask(taskID);
      const next = { ...landingIDs };
      delete next[taskID];
      landingIDs = next;

      portalPulse = false;
      if (pulseTimer) window.clearTimeout(pulseTimer);
      requestAnimationFrame(() => {
        portalPulse = true;
        pulseTimer = window.setTimeout(() => (portalPulse = false), 600);
      });
    }, 220);
  }

  function handlePinClick(e: MouseEvent, taskID: string) {
    e.stopPropagation();
    onTogglePin(taskID);
  }
</script>

<section class="field-wrap" aria-label="{board.project.name} open tasks">
  {#if parseError}
    <div class="yaml-error-banner" role="status">
      <span class="banner-icon">⚠</span>
      <span>
        <strong>Invalid YAML detected in .kingfisher.yaml</strong> — showing last valid state.
        <code class="banner-detail">{parseError}</code>
      </span>
    </div>
  {/if}

  <div class="field-scroll kf-scroll">
    {#if openTasks.length === 0}
      <div class="still-waters-empty">
        <svg class="empty-arch-svg" viewBox="0 0 220 56" aria-hidden="true">
          <path d="M12 52 C12 16, 62 6, 110 6 C158 6, 208 16, 208 52" fill="none" stroke="#f6d388" stroke-width="1.5" />
          <circle cx="110" cy="14" r="5" fill="#46d9ec" stroke="#f6d388" stroke-width="1.2" />
        </svg>
        <h2 class="empty-title">Still Waters</h2>
        <p class="empty-copy">
          Every task in <strong>{board.project.name}</strong> has landed.
          {#if doneCount > 0}
            Visit the Chronicle to explore your {doneCount} completed bloom{doneCount === 1 ? '' : 's'}.
          {/if}
        </p>
        <div class="empty-actions">
          <button type="button" class="kf-btn kf-btn-primary" onclick={onQuickCapture}>
            ✦ Capture New Idea <span class="kf-kbd">⌘N</span>
          </button>
          {#if doneCount > 0}
            <button type="button" class="kf-btn" onclick={onOpenChronicle}>
              ❧ Enter Conservatory Chronicle ({doneCount}) <span class="kf-kbd">⌘L</span>
            </button>
          {/if}
        </div>
      </div>
    {:else}
      <!-- Pinned / Selected Next Shelf (only shown when at least 1 task is pinned or active) -->
      {#if pinnedTasks.length > 0}
        <div class="pinned-zone">
          <div class="zone-header">
            <span class="zone-eyebrow">✦ Selected Next · Agent Queue</span>
            <div class="zone-line" aria-hidden="true"></div>
          </div>

          <div class="cards-field">
            {#each pinnedTasks as task (task.id)}
              <article
                class="kf-specimen pinned prio-{task.priority}"
                class:is-flight={task.status === 'active'}
                class:is-landing={Boolean(landingIDs[task.id])}
              >
                {#each ['tl', 'tr', 'bl', 'br'] as corner}
                  <svg class="spec-filigree {corner}" viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M2 20 C2 7, 7 2, 20 2" fill="none" stroke="rgba(246, 211, 136, 0.72)" stroke-width="1.2" />
                    <circle cx="6" cy="6" r="1.4" fill="#46d9ec" />
                  </svg>
                {/each}

                <div class="spec-top">
                  <span class="spec-id">
                    {#if task.status === 'active'}
                      <span class="flight-dot" aria-hidden="true"></span>
                      ❧ {task.id}
                    {:else}
                      ✦ {task.id}
                    {/if}
                  </span>

                  <div class="spec-actions">
                    <button
                      type="button"
                      class="pin-jewel active"
                      aria-pressed="true"
                      title={task.pinned ? 'Unpin from Selected Next' : 'Pinned (In Flight)'}
                      onclick={(e) => handlePinClick(e, task.id)}
                    >
                      ★ Next
                    </button>
                    <button
                      type="button"
                      class="land-jewel"
                      title="Mark done & send to Chronicle"
                      aria-label="Complete {task.id}"
                      onclick={(e) => handleLandClick(e, task.id)}
                    >
                      ✓
                    </button>
                  </div>
                </div>

                <button type="button" class="spec-open-btn" onclick={() => onSelectTask(task)}>
                  <div class="spec-rule" aria-hidden="true"><span class="rule-gem">◆</span></div>
                  <h3 class="spec-title">{task.title}</h3>
                  {#if task.description}
                    <p class="spec-desc">{task.description}</p>
                  {/if}
                  <div class="spec-meta">
                    <span class="prio-chip">
                      <span>{priorityGlyph[task.priority] ?? '✦'}</span>
                      <span>{task.priority}</span>
                    </span>
                    {#each task.tags ?? [] as tag}
                      <span class="tag-chip">{tag}</span>
                    {/each}
                    {#if task.agent_notes}
                      <span class="agent-quill" title="Agent notes attached">🪶</span>
                    {/if}
                  </div>
                </button>
              </article>
            {/each}
          </div>
        </div>

        {#if remainingTasks.length > 0}
          <div class="vine-separator" aria-hidden="true">
            <span class="sep-line"></span>
            <span class="sep-ornament">❧ ✦ ☙</span>
            <span class="sep-line"></span>
          </div>
        {/if}
      {/if}

      <!-- Remaining Open Tasks (Equal-Footing Keep-Style Field) -->
      {#if remainingTasks.length > 0}
        <div class="cards-field">
          {#each remainingTasks as task (task.id)}
            <article
              class="kf-specimen prio-{task.priority}"
              class:is-landing={Boolean(landingIDs[task.id])}
            >
              {#each ['tl', 'tr', 'bl', 'br'] as corner}
                <svg class="spec-filigree {corner}" viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M2 20 C2 7, 7 2, 20 2" fill="none" stroke="rgba(246, 211, 136, 0.52)" stroke-width="1.1" />
                  <circle cx="6" cy="6" r="1.2" fill="#f6d388" />
                </svg>
              {/each}

              <div class="spec-top">
                <span class="spec-id">✦ {task.id}</span>
                <div class="spec-actions">
                  <button
                    type="button"
                    class="pin-jewel"
                    aria-pressed="false"
                    title="Highlight & pin to top for agents"
                    onclick={(e) => handlePinClick(e, task.id)}
                  >
                    ☆ Pin
                  </button>
                  <button
                    type="button"
                    class="land-jewel"
                    title="Mark done & send to Chronicle"
                    aria-label="Complete {task.id}"
                    onclick={(e) => handleLandClick(e, task.id)}
                  >
                    ✓
                  </button>
                </div>
              </div>

              <button type="button" class="spec-open-btn" onclick={() => onSelectTask(task)}>
                <div class="spec-rule" aria-hidden="true"><span class="rule-gem">◆</span></div>
                <h3 class="spec-title">{task.title}</h3>
                {#if task.description}
                  <p class="spec-desc">{task.description}</p>
                {/if}
                <div class="spec-meta">
                  <span class="prio-chip">
                    <span>{priorityGlyph[task.priority] ?? '✦'}</span>
                    <span>{task.priority}</span>
                  </span>
                  {#each task.tags ?? [] as tag}
                    <span class="tag-chip">{tag}</span>
                  {/each}
                  {#if task.agent_notes}
                    <span class="agent-quill" title="Agent notes attached">🪶</span>
                  {/if}
                </div>
              </button>
            </article>
          {/each}
        </div>
      {/if}
    {/if}
  </div>

  <!-- Minimal Bottom Bar + Ornate Chronicle Sub-Window Portal -->
  <footer class="field-footer">
    <span class="footer-path" title={projectPath}>
      ✦ {projectPath}/.kingfisher.yaml
    </span>

    <div class="footer-right">
      <span class="footer-hints">
        <span class="kf-kbd">⌘0</span> Home
        <span class="kf-kbd">⌘N</span> Capture
        <span class="kf-kbd">⌘,</span> Settings
      </span>

      <button
        type="button"
        class="chronicle-portal"
        class:pulse={portalPulse}
        onclick={onOpenChronicle}
        title="Open the Horta Conservatory Chronicle of completed work (⌘L)"
      >
        <span class="portal-glyph" aria-hidden="true">❧</span>
        <span>Chronicle</span>
        <span class="portal-badge">{doneCount}</span>
        <span class="kf-kbd">⌘L</span>
      </button>
    </div>
  </footer>
</section>

<style>
  .field-wrap {
    position: relative;
    z-index: 2;
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    padding: 4px 20px 12px;
    gap: 8px;
  }

  .yaml-error-banner {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 14px;
    border-radius: 12px;
    border: 1px solid rgba(230, 93, 56, 0.78);
    background: rgba(68, 22, 14, 0.82);
    color: #ffd7c9;
    font-size: 12.5px;
  }

  .banner-detail {
    margin-left: 6px;
    font-family: var(--font-mono);
    font-size: 11px;
    opacity: 0.85;
  }

  .field-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 8px 4px 16px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .pinned-zone {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .zone-header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 2px;
  }

  .zone-eyebrow {
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.16em;
    text-transform: uppercase;
    color: var(--kf-cerulean);
    flex-shrink: 0;
  }

  .zone-line {
    flex: 1;
    height: 1px;
    background: linear-gradient(90deg, rgba(70, 217, 236, 0.55), rgba(220, 162, 72, 0.3), transparent);
  }

  .vine-separator {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 2px 10px;
    opacity: 0.82;
  }

  .sep-line {
    flex: 1;
    height: 1px;
    background: linear-gradient(90deg, transparent, rgba(246, 211, 136, 0.45), transparent);
  }

  .sep-ornament {
    font-size: 11px;
    letter-spacing: 0.28em;
    color: var(--kf-ochre);
  }

  .cards-field {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(275px, 1fr));
    gap: 14px;
    align-items: start;
  }

  /* Specimen Card */
  .kf-specimen {
    position: relative;
    display: flex;
    flex-direction: column;
    border-radius: 16px;
    border: 1.25px solid rgba(220, 162, 72, 0.48);
    border-left: 3.5px solid var(--prio-color, var(--kf-gold));
    background:
      radial-gradient(ellipse at 100% 0%, rgba(246, 211, 136, calc(var(--kf-opacity) * 0.12)), transparent 60%),
      linear-gradient(
        155deg,
        rgba(var(--kf-card-rgb), calc(var(--kf-opacity) * 0.92)) 0%,
        rgba(6, 18, 22, calc(var(--kf-opacity) * 0.82)) 100%
      );
    box-shadow:
      0 6px 20px rgba(0, 0, 0, 0.28),
      inset 0 0 0 1px rgba(246, 211, 136, 0.14);
    transition: transform 200ms cubic-bezier(0.16, 1, 0.3, 1), border-color 150ms ease, box-shadow 160ms ease, opacity 220ms ease;
    overflow: hidden;
  }

  .kf-specimen:hover {
    transform: translateY(-2px);
    border-color: rgba(246, 211, 136, 0.88);
    border-left-color: var(--prio-color, var(--kf-ochre));
    box-shadow:
      0 12px 28px rgba(0, 0, 0, 0.42),
      0 0 16px rgba(220, 162, 72, 0.2);
  }

  .kf-specimen.pinned {
    border-color: rgba(70, 217, 236, 0.78);
    background:
      radial-gradient(ellipse at 100% 0%, rgba(70, 217, 236, calc(var(--kf-opacity) * 0.22 + 0.04)), transparent 62%),
      linear-gradient(
        155deg,
        rgba(14, 42, 48, calc(var(--kf-opacity) * 0.94)) 0%,
        rgba(7, 22, 26, calc(var(--kf-opacity) * 0.84)) 100%
      );
    box-shadow:
      0 8px 24px rgba(0, 0, 0, 0.35),
      0 0 20px rgba(70, 217, 236, 0.18),
      inset 0 1px 0 rgba(183, 245, 253, 0.36);
  }

  .kf-specimen.is-landing {
    opacity: 0;
    transform: translate(42px, 32px) scale(0.76);
    pointer-events: none;
  }

  .spec-filigree {
    position: absolute;
    width: 20px;
    height: 20px;
    pointer-events: none;
    opacity: 0.75;
  }
  .spec-filigree.tl { top: 2px; left: 4px; }
  .spec-filigree.tr { top: 2px; right: 2px; transform: scaleX(-1); }
  .spec-filigree.bl { bottom: 2px; left: 4px; transform: scaleY(-1); }
  .spec-filigree.br { bottom: 2px; right: 2px; transform: scale(-1); }

  .spec-top {
    position: relative;
    z-index: 2;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 11px 12px 4px 14px;
  }

  .spec-id {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-family: var(--font-mono);
    font-size: 11px;
    letter-spacing: 0.06em;
    color: var(--kf-ochre);
  }

  .pinned .spec-id {
    color: #9bf1fc;
  }

  .flight-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--kf-cerulean);
    box-shadow: 0 0 8px var(--kf-cerulean);
  }

  .spec-actions {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }

  .pin-jewel,
  .land-jewel {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    height: 22px;
    padding: 0 8px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.44);
    background: rgba(8, 22, 26, 0.62);
    color: var(--kf-ivory-soft);
    font-family: var(--font-mono);
    font-size: 10px;
    cursor: pointer;
    transition: border-color 140ms ease, background 140ms ease, color 140ms ease, transform 120ms ease;
  }

  .pin-jewel:hover {
    border-color: var(--kf-ochre);
    color: var(--kf-ivory);
    background: rgba(220, 162, 72, 0.22);
  }

  .pin-jewel.active {
    border-color: var(--kf-cerulean);
    background: rgba(70, 217, 236, 0.2);
    color: #d6f9ff;
  }

  .land-jewel {
    width: 24px;
    padding: 0;
    border-color: rgba(107, 181, 148, 0.55);
    color: #9ff0cc;
  }

  .land-jewel:hover {
    border-color: #6be0b0;
    background: rgba(47, 158, 122, 0.34);
    color: #ffffff;
    transform: scale(1.08);
  }

  .pin-jewel:focus-visible,
  .land-jewel:focus-visible,
  .spec-open-btn:focus-visible {
    outline: 2px solid var(--kf-cerulean);
    outline-offset: 2px;
  }

  .spec-open-btn {
    display: flex;
    flex-direction: column;
    gap: 7px;
    width: 100%;
    padding: 2px 14px 13px;
    border: none;
    background: transparent;
    color: inherit;
    text-align: left;
    cursor: pointer;
  }

  .spec-rule {
    position: relative;
    height: 1px;
    width: 100%;
    margin: 2px 0;
    background: linear-gradient(
      90deg,
      transparent 0%,
      rgba(246, 211, 136, 0.58) 28%,
      rgba(70, 217, 236, 0.42) 50%,
      rgba(246, 211, 136, 0.58) 72%,
      transparent 100%
    );
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .rule-gem {
    font-size: 7px;
    color: var(--kf-ochre);
    background: rgba(10, 24, 28, 0.85);
    padding: 0 5px;
    line-height: 1;
  }

  .spec-title {
    margin: 0;
    font-family: var(--font-display);
    font-size: 15.5px;
    font-weight: 600;
    letter-spacing: 0.02em;
    line-height: 1.34;
    color: var(--kf-ivory);
    word-break: break-word;
  }

  .spec-desc {
    margin: 0;
    font-size: 12px;
    line-height: 1.46;
    color: var(--kf-ivory-soft);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .spec-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 5px;
    padding-top: 2px;
  }

  .prio-chip {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 1px 7px;
    border-radius: 999px;
    border: 1px solid color-mix(in srgb, var(--prio-color) 55%, transparent);
    background: color-mix(in srgb, var(--prio-color) 14%, rgba(6, 17, 18, 0.45));
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--prio-color);
  }

  .tag-chip {
    font-family: var(--font-mono);
    font-size: 10px;
    padding: 1px 7px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.38);
    background: rgba(220, 162, 72, 0.1);
    color: var(--kf-ochre);
  }

  .agent-quill {
    margin-left: auto;
    font-size: 12.5px;
  }

  /* Empty State */
  .still-waters-empty {
    margin: auto;
    max-width: 440px;
    text-align: center;
    padding: 36px 28px;
    border-radius: 120px 120px 24px 24px;
    border: 1.5px solid var(--kf-lead-gold-bright);
    background: rgba(10, 28, 32, calc(var(--kf-opacity) * 0.85));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
  }

  .empty-arch-svg {
    width: 190px;
    height: 48px;
  }

  .empty-title {
    margin: 0;
    font-family: var(--font-display);
    font-size: 26px;
    letter-spacing: 0.12em;
    color: var(--kf-ochre);
  }

  .empty-copy {
    margin: 0;
    font-size: 13px;
    line-height: 1.5;
    color: var(--kf-ivory-soft);
  }

  .empty-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 10px;
    margin-top: 6px;
  }

  /* Footer + Chronicle Portal */
  .field-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 4px 6px 0;
    font-size: 11px;
    color: var(--kf-ivory-dim);
    flex-shrink: 0;
  }

  .footer-path {
    font-family: var(--font-mono);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .footer-right {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-shrink: 0;
  }

  .footer-hints {
    display: flex;
    align-items: center;
    gap: 7px;
  }

  .chronicle-portal {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 5px 13px;
    border-radius: 999px;
    border: 1.5px solid var(--kf-lead-gold-bright);
    background: linear-gradient(135deg, rgba(150, 38, 48, 0.34), rgba(14, 42, 48, 0.72));
    color: var(--kf-ochre);
    font-family: var(--font-display);
    font-size: 13px;
    letter-spacing: 0.06em;
    cursor: pointer;
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.36);
    transition: border-color 150ms ease, transform 140ms ease, box-shadow 150ms ease;
  }

  .chronicle-portal:hover {
    border-color: var(--kf-cerulean);
    color: #ffffff;
    transform: translateY(-1px);
    box-shadow: 0 6px 20px rgba(70, 217, 236, 0.24);
  }

  .chronicle-portal.pulse {
    animation: kfPortalPulse 550ms ease-out;
  }

  @keyframes kfPortalPulse {
    0% {
      transform: scale(1.08);
      box-shadow: 0 0 22px rgba(70, 217, 236, 0.75);
    }
    100% {
      transform: scale(1);
      box-shadow: 0 4px 16px rgba(0, 0, 0, 0.36);
    }
  }

  .portal-glyph {
    color: var(--kf-cerulean);
  }

  .portal-badge {
    font-family: var(--font-mono);
    font-size: 10.5px;
    padding: 1px 7px;
    border-radius: 999px;
    background: rgba(150, 38, 48, 0.65);
    border: 1px solid rgba(246, 211, 136, 0.55);
    color: #fff2cf;
  }
</style>
