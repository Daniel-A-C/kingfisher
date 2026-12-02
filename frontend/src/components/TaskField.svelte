<script lang="ts">
  import { edgeHighlight } from '../lib/edgeHighlight';
  import type { Board, Note, Task } from '../lib/types';
  import StillWatersArt from './StillWatersArt.svelte';

  interface Props {
    board: Board;
    parseError?: string;
    onSelectTask: (task: Task) => void;
    onTogglePin: (taskID: string) => void;
    onCompleteTask: (taskID: string) => void;
    onOpenChronicle: () => void;
    onQuickCapture: () => void;
    onUpdateNote: (noteID: string, text: string) => Promise<void>;
    onDeleteNote: (noteID: string) => Promise<void>;
    onPromoteNote: (note: Note) => Promise<void>;
  }

  let {
    board,
    parseError,
    onSelectTask,
    onTogglePin,
    onCompleteTask,
    onOpenChronicle,
    onQuickCapture,
    onUpdateNote,
    onDeleteNote,
    onPromoteNote,
  }: Props = $props();

  let landingIDs = $state<Record<string, boolean>>({});
  let editingNoteID = $state<string | null>(null);
  let editingNoteText = $state('');
  let savingNote = $state(false);

  let openTasks = $derived(board.tasks.filter((t) => t.status !== 'done'));
  let doneCount = $derived(board.tasks.filter((t) => t.status === 'done').length);
  let notes = $derived<Note[]>(board.notes ?? []);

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
    }, 220);
  }

  function handlePinClick(e: MouseEvent, taskID: string) {
    e.stopPropagation();
    onTogglePin(taskID);
  }

  function startEditNote(note: Note) {
    editingNoteID = note.id;
    editingNoteText = note.text;
  }

  async function submitEditNote() {
    if (!editingNoteID || savingNote) return;
    const trimmed = editingNoteText.trim();
    if (!trimmed) return;
    savingNote = true;
    try {
      await onUpdateNote(editingNoteID, trimmed);
      editingNoteID = null;
      editingNoteText = '';
    } finally {
      savingNote = false;
    }
  }

  function handleEditNoteKeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
      e.preventDefault();
      submitEditNote();
    } else if (e.key === 'Escape') {
      e.preventDefault();
      editingNoteID = null;
      editingNoteText = '';
    }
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
      <div class="still-waters-stage">
        <div class="still-waters-empty">
          <div class="still-waters-art-breakout">
            <StillWatersArt />
          </div>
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
      </div>
    {:else}
      <!-- Queued Tasks Shelf (only shown when at least 1 task is pinned or active) -->
      {#if pinnedTasks.length > 0}
        <div class="pinned-zone">
          <div class="zone-header">
            <span class="zone-eyebrow">✦ Queued Tasks</span>
            <div class="zone-line" aria-hidden="true"></div>
          </div>

          <div class="cards-field">
            {#each pinnedTasks as task (task.id)}
              <article
                class="kf-specimen pinned prio-{task.priority}"
                class:is-flight={task.status === 'active'}
                class:is-landing={Boolean(landingIDs[task.id])}
                use:edgeHighlight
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
        <div class="tasks-zone">
          <div class="zone-header">
            <span class="zone-eyebrow tasks-eyebrow">◈ Tasks</span>
            <div class="zone-line tasks-line" aria-hidden="true"></div>
          </div>

          <div class="cards-field">
          {#each remainingTasks as task (task.id)}
            <article
              class="kf-specimen prio-{task.priority}"
              class:is-landing={Boolean(landingIDs[task.id])}
              use:edgeHighlight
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
        </div>
      {/if}
    {/if}

    <!-- General & Long-Term Project Notes Section (only shown when at least 1 note exists) -->
    {#if notes.length > 0}
      {#if openTasks.length > 0}
        <div class="vine-separator notes-separator" aria-hidden="true">
          <span class="sep-line"></span>
          <span class="sep-ornament">❧ ❀ ☙</span>
          <span class="sep-line"></span>
        </div>
      {/if}

      <section class="notes-zone" aria-label="General project notes">
        <div class="zone-header">
          <span class="zone-eyebrow notes-eyebrow">❧ Notes</span>
          <div class="zone-line notes-line" aria-hidden="true"></div>
        </div>

        <div class="notes-grid">
          {#each notes as note (note.id)}
            <article class="kf-note-card" use:edgeHighlight>
              {#if editingNoteID === note.id}
                <textarea
                  class="kf-textarea note-edit-input"
                  rows="3"
                  bind:value={editingNoteText}
                  onkeydown={handleEditNoteKeydown}
                  disabled={savingNote}
                ></textarea>
                <div class="note-edit-actions">
                  <button
                    type="button"
                    class="note-action-btn"
                    onclick={() => (editingNoteID = null)}
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    class="note-action-btn save"
                    onclick={submitEditNote}
                    disabled={savingNote || !editingNoteText.trim()}
                  >
                    Save
                  </button>
                </div>
              {:else}
                <div class="note-card-head">
                  <span class="note-glyph" aria-hidden="true">❧</span>
                  <div class="note-card-actions">
                    <button
                      type="button"
                      class="note-action-btn"
                      title="Convert this note into a task"
                      onclick={() => onPromoteNote(note)}
                    >
                      ✦ Task
                    </button>
                    <button
                      type="button"
                      class="note-action-btn"
                      title="Edit note"
                      onclick={() => startEditNote(note)}
                    >
                      Edit
                    </button>
                    <button
                      type="button"
                      class="note-action-btn danger"
                      title="Delete note"
                      aria-label="Delete note"
                      onclick={() => onDeleteNote(note.id)}
                    >
                      ×
                    </button>
                  </div>
                </div>
                <button
                  type="button"
                  class="note-text-btn"
                  title="Click to edit note"
                  onclick={() => startEditNote(note)}
                >
                  {note.text}
                </button>
              {/if}
            </article>
          {/each}
        </div>
      </section>
    {/if}
  </div>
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
    padding: 8px 4px 72px;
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
  .still-waters-stage {
    margin: auto;
    width: 100%;
    padding: 88px 16px 12px;
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .still-waters-empty {
    position: relative;
    width: 100%;
    max-width: 440px;
    text-align: center;
    padding: 0 28px 34px;
    border-radius: 120px 120px 24px 24px;
    border: 1.5px solid var(--kf-lead-gold-bright);
    background:
      radial-gradient(ellipse at 50% 14%, rgba(246, 211, 136, calc(var(--kf-opacity) * 0.14)), transparent 55%),
      linear-gradient(
        180deg,
        rgba(12, 34, 38, calc(var(--kf-opacity) * 0.88)) 0%,
        rgba(7, 20, 24, calc(var(--kf-opacity) * 0.84)) 100%
      );
    box-shadow:
      0 18px 46px rgba(0, 0, 0, 0.42),
      inset 0 0 0 3px rgba(220, 162, 72, 0.12),
      inset 0 1px 0 rgba(255, 240, 194, 0.42);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    overflow: visible;
  }

  .still-waters-art-breakout {
    position: relative;
    z-index: 2;
    width: min(600px, calc(100vw - 88px));
    margin-top: -86px;
    margin-bottom: 4px;
    display: flex;
    justify-content: center;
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

  /* General & Long-Term Project Notes Section */
  .tasks-zone {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .tasks-eyebrow {
    color: var(--kf-ivory-soft);
  }

  .tasks-line {
    background: linear-gradient(90deg, rgba(220, 162, 72, 0.38), transparent);
  }

  .notes-separator {
    margin-top: 8px;
  }

  .notes-zone {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .notes-eyebrow {
    color: var(--kf-ochre);
  }

  .notes-line {
    background: linear-gradient(90deg, rgba(246, 211, 136, 0.45), transparent);
  }

  .note-edit-input {
    font-size: 13px;
  }

  .note-edit-actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
  }

  .notes-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
    gap: 12px;
    align-items: start;
  }

  .kf-note-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 11px 14px 13px;
    border-radius: 14px;
    border: 1px dashed rgba(246, 211, 136, 0.44);
    background:
      radial-gradient(ellipse at 0% 0%, rgba(220, 162, 72, calc(var(--kf-opacity) * 0.14 + 0.03)), transparent 64%),
      linear-gradient(
        160deg,
        rgba(20, 30, 32, calc(var(--kf-opacity) * 0.84)) 0%,
        rgba(10, 20, 22, calc(var(--kf-opacity) * 0.78)) 100%
      );
    box-shadow:
      0 4px 14px rgba(0, 0, 0, 0.22),
      inset 0 1px 0 rgba(246, 211, 136, 0.14);
    transition: border-color 150ms ease, box-shadow 150ms ease;
  }

  .kf-note-card:hover {
    border-style: solid;
    border-color: rgba(246, 211, 136, 0.72);
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.3);
  }

  .note-card-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .note-glyph {
    font-size: 13px;
    color: var(--kf-ochre);
    opacity: 0.85;
  }

  .note-card-actions {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    opacity: 0.65;
    transition: opacity 140ms ease;
  }

  .kf-note-card:hover .note-card-actions,
  .kf-note-card:focus-within .note-card-actions {
    opacity: 1;
  }

  .note-action-btn {
    padding: 2px 7px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.36);
    background: rgba(8, 22, 26, 0.6);
    color: var(--kf-ivory-soft);
    font-family: var(--font-mono);
    font-size: 10px;
    cursor: pointer;
    transition: border-color 120ms ease, color 120ms ease, background 120ms ease;
  }

  .note-action-btn:hover {
    border-color: var(--kf-ochre);
    color: var(--kf-ivory);
    background: rgba(220, 162, 72, 0.2);
  }

  .note-action-btn.save {
    border-color: var(--kf-cerulean);
    color: #e6fbff;
    background: rgba(24, 118, 132, 0.45);
  }

  .note-action-btn.danger:hover {
    border-color: var(--kf-vermilion);
    color: #ffcabd;
    background: rgba(230, 93, 56, 0.22);
  }

  .note-text-btn {
    padding: 0;
    margin: 0;
    border: none;
    background: transparent;
    color: var(--kf-ivory);
    font-family: var(--font-sans);
    font-size: 13px;
    line-height: 1.5;
    text-align: left;
    white-space: pre-wrap;
    word-break: break-word;
    cursor: pointer;
  }
</style>
