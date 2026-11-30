<script lang="ts">
  import type { Board } from '../lib/types';

  interface Props {
    openTabs: string[];
    activeTab: string;
    homeActive: boolean;
    boards: Record<string, Board>;
    onToggleHome: () => void;
    onSelectTab: (path: string) => void;
    onCloseTab: (path: string) => void;
    onOpenSwitcher: () => void;
    onOpenSettings: () => void;
    onQuickCapture: () => void;
  }

  let {
    openTabs,
    activeTab,
    homeActive,
    boards,
    onToggleHome,
    onSelectTab,
    onCloseTab,
    onOpenSwitcher,
    onOpenSettings,
    onQuickCapture,
  }: Props = $props();

  function tabLabel(path: string): { name: string; prefix: string; activeCount: number } {
    const b = boards[path];
    if (b) {
      const activeCount = b.tasks.filter((t) => t.status === 'active').length;
      return { name: b.project.name, prefix: b.project.prefix, activeCount };
    }
    const parts = path.split('/').filter(Boolean);
    return { name: parts[parts.length - 1] ?? path, prefix: 'KF', activeCount: 0 };
  }

  function shortcutHint(idx: number, total: number): string {
    if (idx < 8) return `⌘${idx + 1}`;
    if (idx === total - 1) return '⌘9';
    return '';
  }
</script>

<header class="kf-header" style="--wails-draggable: drag">
  <button
    type="button"
    class="kf-brand"
    class:home-active={homeActive}
    style="--wails-draggable: no-drag"
    aria-pressed={homeActive}
    title="Home Menu — Project Overview (⌘0 / ⌘⇧H)"
    onclick={onToggleHome}
  >
    <svg class="brand-crest" viewBox="0 0 128 128" aria-hidden="true">
      <defs>
        <radialGradient id="kfBrandBg" cx="42%" cy="34%" r="70%">
          <stop offset="0%" stop-color="#17515c" />
          <stop offset="56%" stop-color="#0b262e" />
          <stop offset="100%" stop-color="#051115" />
        </radialGradient>
        <radialGradient id="kfBrandAura" cx="56%" cy="48%" r="48%">
          <stop offset="0%" stop-color="#f6d388" stop-opacity="0.32" />
          <stop offset="48%" stop-color="#b84a24" stop-opacity="0.16" />
          <stop offset="100%" stop-color="#962630" stop-opacity="0" />
        </radialGradient>
        <linearGradient id="kfBrandGold" x1="12%" y1="0%" x2="88%" y2="100%">
          <stop offset="0%" stop-color="#fff0c2" />
          <stop offset="42%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="#8c6122" />
        </linearGradient>
        <linearGradient id="kfBrandCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#8cf8ff" />
          <stop offset="45%" stop-color="#22bfd0" />
          <stop offset="100%" stop-color="#0b5c6b" />
        </linearGradient>
        <linearGradient id="kfBrandTealMid" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#46d9ec" />
          <stop offset="55%" stop-color="#148698" />
          <stop offset="100%" stop-color="#083c48" />
        </linearGradient>
        <linearGradient id="kfBrandTealDeep" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#1b8c9e" />
          <stop offset="65%" stop-color="#0c4f5c" />
          <stop offset="100%" stop-color="#06252e" />
        </linearGradient>
        <linearGradient id="kfBrandCopper" x1="15%" y1="0%" x2="80%" y2="100%">
          <stop offset="0%" stop-color="#ffd084" />
          <stop offset="42%" stop-color="#eb733a" />
          <stop offset="100%" stop-color="#9e381d" />
        </linearGradient>
        <linearGradient id="kfBrandBeakTop" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#355563" />
          <stop offset="100%" stop-color="#0f232b" />
        </linearGradient>
        <linearGradient id="kfBrandBeakBot" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#16303b" />
          <stop offset="100%" stop-color="#071318" />
        </linearGradient>
        <clipPath id="kfBrandClip">
          <circle cx="64" cy="64" r="53" />
        </clipPath>
      </defs>
      <circle cx="64" cy="64" r="56.5" fill="url(#kfBrandBg)" stroke="url(#kfBrandGold)" stroke-width="4" />
      <circle cx="64" cy="64" r="51" fill="none" stroke="#f6d388" stroke-width="1" opacity="0.45" />
      <g clip-path="url(#kfBrandClip)">
        <circle cx="66" cy="58" r="49" fill="url(#kfBrandAura)" />
        <circle cx="68" cy="48" r="23.5" fill="none" stroke="#f6d388" stroke-width="1.3" opacity="0.46" />
        <path d="M14 96 C32 88, 50 92, 67 98 C84 103, 99 100, 114 92" fill="none" stroke="#46d9ec" stroke-width="2" stroke-linecap="round" opacity="0.5" />
        <path d="M42 74 L23 92 C29 93, 36 91, 42 87 L52 78 Z" fill="url(#kfBrandTealDeep)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <path d="M58 47 C68 49, 76 56, 76 67 C76 79, 64 88, 49 87 C42 86, 38 82, 40 75 C45 67, 51 56, 58 47 Z" fill="url(#kfBrandCopper)" stroke="#f6d388" stroke-width="1.7" stroke-linejoin="round" />
        <path d="M57 52 C43 56, 30 65, 19 79 C30 80, 43 76, 55 68 C60 64, 61 57, 57 52 Z" fill="url(#kfBrandTealDeep)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <path d="M62 46 C49 44, 34 49, 19 64 C30 65, 43 62, 54 57 C59 54, 62 50, 62 46 Z" fill="url(#kfBrandTealMid)" stroke="#f6d388" stroke-width="1.7" stroke-linejoin="round" />
        <path d="M61 45 C50 41, 38 43, 27 52.5 C37 52, 47 51, 56 49 Z" fill="url(#kfBrandCerulean)" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
        <path d="M77 37 L110 42.5 L77 43 Z" fill="url(#kfBrandBeakTop)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M77 43 L109.5 42.5 L76 46.8 Z" fill="url(#kfBrandBeakBot)" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
        <path d="M42 43.5 C48 31.5, 60 26.5, 71.5 30.5 C77.5 32.5, 80.5 36.5, 79.5 43 C75.5 48, 66.5 51, 57 50 C50 49, 45 47, 42 43.5 Z" fill="url(#kfBrandCerulean)" stroke="#f6d388" stroke-width="1.7" stroke-linejoin="round" />
        <path d="M59 43 C62.5 41.2, 66.5 42, 67 44.5 C64 45.5, 60 45, 59 43 Z" fill="#e86f38" />
        <path d="M58.5 46 C63.5 43.5, 69.5 43.5, 75.5 45 C72.5 50, 65.5 53, 58.5 51.5 C55.5 50.5, 56 48, 58.5 46 Z" fill="#f8f1e2" stroke="#dca248" stroke-width="1" />
        <circle cx="71" cy="38.4" r="3.2" fill="#061216" stroke="#f6d388" stroke-width="1.1" />
        <circle cx="72" cy="37.5" r="1.1" fill="#fffdf7" />
      </g>
      <circle cx="64" cy="7.5" r="2.8" fill="#46d9ec" stroke="#f6d388" stroke-width="1.2" />
    </svg>
    <div class="brand-wordmark">
      <span class="brand-name">KINGFISHER</span>
      <span class="brand-flourish" aria-hidden="true">❧ {homeActive ? 'HOME' : '✦'} ☙</span>
    </div>
  </button>

  <nav class="kf-tabs kf-scroll" aria-label="Project tabs" style="--wails-draggable: no-drag">
    {#each openTabs as path, i (path)}
      {@const info = tabLabel(path)}
      {@const isActive = !homeActive && path === activeTab}
      {@const hint = shortcutHint(i, openTabs.length)}
      <div class="kf-tab" class:active={isActive}>
        {#if isActive}
          <svg class="tab-crown" viewBox="0 0 120 8" preserveAspectRatio="none" aria-hidden="true">
            <path d="M4 7 Q 60 -2, 116 7" fill="none" stroke="#f6d388" stroke-width="1.3" />
            <circle cx="60" cy="2.5" r="2" fill="#46d9ec" />
          </svg>
        {/if}
        <button
          type="button"
          class="tab-select"
          onclick={() => onSelectTab(path)}
          title={path}
        >
          <span class="tab-prefix">{info.prefix}</span>
          <span class="tab-title">{info.name}</span>
          {#if info.activeCount > 0}
            <span class="tab-flight" title="{info.activeCount} in flight">❧ {info.activeCount}</span>
          {/if}
          {#if hint}
            <span class="tab-hint">{hint}</span>
          {/if}
        </button>
        <button
          type="button"
          class="tab-close"
          aria-label="Close {info.name} tab"
          onclick={() => onCloseTab(path)}
        >
          ×
        </button>
      </div>
    {/each}

    <button
      type="button"
      class="tab-add"
      title="Open or switch project (⌘T / ⌘K)"
      aria-label="Open project switcher"
      onclick={onOpenSwitcher}
    >
      +
    </button>
  </nav>

  <div class="kf-actions" style="--wails-draggable: no-drag">
    <button
      type="button"
      class="kf-btn settings-btn"
      onclick={onOpenSettings}
      title="Settings &amp; Accessibility (⌘,)"
      aria-label="Open settings"
    >
      ⚙
    </button>

    <button
      type="button"
      class="kf-btn kf-btn-primary capture-btn"
      onclick={onQuickCapture}
      title="Project-Agnostic Capture (⌘N)"
    >
      <span>✦ Capture</span>
      <span class="kf-kbd">⌘N</span>
    </button>
  </div>
</header>

<!-- Ornate Symmetrical Art Nouveau Floral & Whiplash Frieze -->
<div class="vine-frieze" aria-hidden="true">
  <svg viewBox="0 0 1200 22" preserveAspectRatio="none">
    <defs>
      <linearGradient id="friezeGold" x1="0" y1="0" x2="1" y2="0">
        <stop offset="0%" stop-color="rgba(220,162,72,0.18)" />
        <stop offset="20%" stop-color="rgba(220,162,72,0.72)" />
        <stop offset="50%" stop-color="#f6d388" />
        <stop offset="80%" stop-color="rgba(220,162,72,0.72)" />
        <stop offset="100%" stop-color="rgba(220,162,72,0.18)" />
      </linearGradient>
    </defs>
    <!-- Primary whiplash vine -->
    <path
      d="M12 11 C 90 2, 160 20, 240 11 C 320 2, 400 20, 480 11 C 535 5, 565 16, 600 11 C 635 16, 665 5, 720 11 C 800 20, 880 2, 960 11 C 1040 20, 1110 2, 1188 11"
      fill="none"
      stroke="url(#friezeGold)"
      stroke-width="1.4"
    />
    <!-- Counter-curving teal tendril -->
    <path
      d="M36 11 C 120 20, 200 2, 280 11 C 360 20, 440 2, 520 11 C 555 15, 578 7, 600 11 C 622 7, 645 15, 680 11 C 760 2, 840 20, 920 11 C 1000 2, 1080 20, 1164 11"
      fill="none"
      stroke="rgba(70, 217, 236, 0.38)"
      stroke-width="1"
    />
    <!-- Center lotus & kingfisher jewel medallion -->
    <path d="M582 11 Q 600 1, 618 11 Q 600 21, 582 11 Z" fill="rgba(14, 48, 52, 0.9)" stroke="#f6d388" stroke-width="1.2" />
    <circle cx="600" cy="11" r="3.4" fill="#46d9ec" stroke="#f6d388" stroke-width="0.9" />
    <circle cx="566" cy="11" r="1.8" fill="#f6d388" />
    <circle cx="634" cy="11" r="1.8" fill="#f6d388" />
    <circle cx="300" cy="11" r="1.6" fill="rgba(246, 211, 136, 0.7)" />
    <circle cx="900" cy="11" r="1.6" fill="rgba(246, 211, 136, 0.7)" />
  </svg>
</div>

<style>
  .kf-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 16px 6px 80px; /* Clears native macOS TitleBarHiddenInset traffic lights */
    min-height: 58px;
    background: linear-gradient(
      180deg,
      rgba(12, 34, 35, calc(var(--kf-opacity) * 0.85)) 0%,
      rgba(7, 21, 21, calc(var(--kf-opacity) * 0.45)) 100%
    );
  }

  .kf-brand {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 10px 4px 6px;
    flex-shrink: 0;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 999px;
    cursor: pointer;
    color: inherit;
    transition: border-color 150ms ease, background 150ms ease, box-shadow 150ms ease;
  }

  .kf-brand:hover {
    border-color: rgba(246, 211, 136, 0.52);
    background: rgba(220, 162, 72, 0.12);
    box-shadow: 0 0 12px rgba(220, 162, 72, 0.18);
  }

  .kf-brand.home-active {
    border-color: var(--kf-cerulean);
    background: linear-gradient(135deg, rgba(30, 168, 184, 0.26), rgba(11, 34, 37, 0.56));
    box-shadow:
      0 0 16px rgba(70, 217, 236, 0.28),
      inset 0 1px 0 rgba(246, 211, 136, 0.42);
  }

  .kf-brand:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 2px;
  }

  .brand-crest {
    width: 32px;
    height: 32px;
    filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.55));
  }

  .brand-wordmark {
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1;
  }

  .brand-name {
    font-family: var(--font-display);
    font-size: 13.5px;
    letter-spacing: 0.22em;
    color: var(--kf-ochre);
    font-weight: 600;
  }

  .brand-flourish {
    font-size: 8.5px;
    letter-spacing: 0.25em;
    color: var(--kf-cerulean);
    margin-top: 2px;
    opacity: 0.85;
  }

  .kf-tabs {
    display: flex;
    align-items: flex-end;
    gap: 7px;
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    padding: 4px 2px 2px;
  }

  .kf-tab {
    position: relative;
    display: inline-flex;
    align-items: center;
    border-radius: 18px 18px 5px 5px;
    border: 1px solid rgba(220, 162, 72, 0.34);
    background: linear-gradient(
      180deg,
      rgba(14, 36, 37, calc(var(--kf-opacity) * 0.82)) 0%,
      rgba(8, 22, 23, calc(var(--kf-opacity) * 0.72)) 100%
    );
    box-shadow: inset 0 1px 0 rgba(246, 211, 136, 0.16);
    transition: border-color 150ms ease, background 150ms ease, box-shadow 150ms ease;
    flex-shrink: 0;
  }

  .tab-crown {
    position: absolute;
    top: -6px;
    left: 10%;
    width: 80%;
    height: 8px;
    pointer-events: none;
  }

  .kf-tab:hover {
    border-color: rgba(246, 211, 136, 0.65);
    background: rgba(18, 46, 48, calc(var(--kf-opacity) * 0.84 + 0.15));
  }

  .kf-tab.active {
    border-color: var(--kf-cerulean);
    background: linear-gradient(
      180deg,
      rgba(30, 168, 184, calc(var(--kf-opacity) * 0.48 + 0.2)) 0%,
      rgba(11, 32, 35, calc(var(--kf-opacity) * 0.86 + 0.12)) 100%
    );
    box-shadow:
      0 0 16px rgba(70, 217, 236, 0.24),
      inset 0 1px 0 rgba(246, 211, 136, 0.52);
  }

  .tab-select {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 6px 8px 6px 12px;
    background: transparent;
    border: none;
    color: var(--kf-ivory);
    cursor: pointer;
    font-size: 12.5px;
  }

  .tab-prefix {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ochre);
    padding: 1px 6px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.45);
    background: rgba(220, 162, 72, 0.14);
  }

  .kf-tab.active .tab-prefix {
    border-color: rgba(70, 217, 236, 0.65);
    color: #b7f5fd;
    background: rgba(70, 217, 236, 0.16);
  }

  .tab-title {
    font-family: var(--font-display);
    font-size: 14px;
    letter-spacing: 0.04em;
    max-width: 150px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tab-flight {
    font-size: 11px;
    color: var(--kf-cerulean);
    font-family: var(--font-mono);
  }

  .tab-hint {
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ivory-dim);
    opacity: 0.85;
  }

  .tab-close {
    background: transparent;
    border: none;
    color: var(--kf-ivory-dim);
    font-size: 15px;
    line-height: 1;
    padding: 4px 8px 4px 2px;
    cursor: pointer;
    opacity: 0.72;
    transition: opacity 120ms ease, color 120ms ease;
  }

  .tab-close:hover {
    opacity: 1;
    color: var(--kf-ochre);
  }

  .tab-add {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    border: 1px dashed rgba(220, 162, 72, 0.56);
    background: rgba(220, 162, 72, 0.1);
    color: var(--kf-ochre);
    font-size: 16px;
    line-height: 1;
    cursor: pointer;
    flex-shrink: 0;
    transition: background 140ms ease, border-color 140ms ease;
  }

  .tab-add:hover {
    background: rgba(220, 162, 72, 0.24);
    border-style: solid;
    border-color: var(--kf-ochre);
  }

  .kf-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .settings-btn {
    width: 31px;
    height: 31px;
    padding: 0;
    font-size: 15px;
    color: var(--kf-ochre);
  }

  .capture-btn {
    padding: 5px 12px;
  }

  .vine-frieze {
    height: 18px;
    width: 100%;
    flex-shrink: 0;
    overflow: hidden;
  }

  .vine-frieze svg {
    width: 100%;
    height: 100%;
    display: block;
  }
</style>
