<script lang="ts">
  import { onDestroy } from "svelte";
  import { edgeHighlight } from "../lib/edgeHighlight";
  import { formatBinding, resolveKeybindings } from "../lib/keybindings";
  import { prefersReducedMotion } from "../lib/motion";
  import { resolveStillWatersArt } from "../lib/stillWatersCatalog";
  import type { Board } from "../lib/types";

  interface Props {
    openTabs: string[];
    activeTab: string;
    homeActive: boolean;
    birdFlapTick?: number;
    boards: Record<string, Board>;
    keybindings?: Record<string, string>;
    onToggleHome: () => void;
    onSelectTab: (path: string) => void;
    onCloseTab: (path: string) => void;
    onOpenSwitcher: () => void;
    onQuickCapture: () => void;
  }

  let {
    openTabs,
    activeTab,
    homeActive,
    birdFlapTick = 0,
    boards,
    keybindings,
    onToggleHome,
    onSelectTab,
    onCloseTab,
    onOpenSwitcher,
    onQuickCapture,
  }: Props = $props();

  let resolvedKeys = $derived(resolveKeybindings(keybindings));

  function tabLabel(path: string): {
    name: string;
    prefix: string;
    activeCount: number;
  } {
    const b = boards[path];
    if (b) {
      const activeCount = b.tasks.filter((t) => t.status === "active").length;
      return { name: b.project.name, prefix: b.project.prefix, activeCount };
    }
    const parts = path.split("/").filter(Boolean);
    return {
      name: parts[parts.length - 1] ?? path,
      prefix: "KF",
      activeCount: 0,
    };
  }

  let birdFlapping = $state(false);
  let birdHoverFlapping = $state(false);
  let flapTimer: number | undefined;
  let flapRaf: number | undefined;
  let hoverFlapTimer: number | undefined;
  let hoverFlapRaf: number | undefined;
  let lastFlapTick = 0;
  let tabsNavEl: HTMLElement | null = $state(null);

  $effect(() => {
    const current = activeTab;
    const isHome = homeActive;
    if (!tabsNavEl || isHome || !current) return;
    const activeEl = tabsNavEl.querySelector<HTMLElement>(".kf-tab.active");
    if (!activeEl) return;
    activeEl.scrollIntoView({
      block: "nearest",
      inline: "nearest",
      behavior: prefersReducedMotion() ? "auto" : "smooth",
    });
  });

  function clearHoverFlap() {
    if (hoverFlapTimer !== undefined) {
      window.clearTimeout(hoverFlapTimer);
      hoverFlapTimer = undefined;
    }
    if (hoverFlapRaf !== undefined) {
      window.cancelAnimationFrame(hoverFlapRaf);
      hoverFlapRaf = undefined;
    }
    birdHoverFlapping = false;
  }

  function triggerBirdFlap() {
    clearHoverFlap();
    birdFlapping = false;
    if (flapTimer !== undefined) {
      window.clearTimeout(flapTimer);
      flapTimer = undefined;
    }
    if (flapRaf !== undefined) {
      window.cancelAnimationFrame(flapRaf);
      flapRaf = undefined;
    }
    flapRaf = requestAnimationFrame(() => {
      flapRaf = undefined;
      birdFlapping = true;
      flapTimer = window.setTimeout(() => {
        birdFlapping = false;
        flapTimer = undefined;
      }, 580);
    });
  }

  $effect(() => {
    const tick = birdFlapTick;
    if (tick > lastFlapTick) {
      lastFlapTick = tick;
      triggerBirdFlap();
    }
  });

  function handleBrandPointerEnter() {
    if (birdFlapping) return;
    clearHoverFlap();
    hoverFlapRaf = requestAnimationFrame(() => {
      hoverFlapRaf = undefined;
      if (birdFlapping) return;
      birdHoverFlapping = true;
      hoverFlapTimer = window.setTimeout(() => {
        birdHoverFlapping = false;
        hoverFlapTimer = undefined;
      }, 690);
    });
  }

  function handleBrandPointerLeave() {
    clearHoverFlap();
  }

  function handleBrandClick() {
    onToggleHome();
  }

  onDestroy(() => {
    clearHoverFlap();
    if (flapTimer !== undefined) window.clearTimeout(flapTimer);
    if (flapRaf !== undefined) window.cancelAnimationFrame(flapRaf);
  });
</script>

<header class="kf-header" style="--wails-draggable: drag">
  <!-- Top-Left Unified Art Nouveau Botanical Spandrel + Kingfisher Crest (Home) -->
  <div class="kf-corner-cartouche tl" class:home-active={homeActive}>
    <svg class="corner-spandrel" viewBox="0 0 112 96" aria-hidden="true">
      <defs>
        <radialGradient id="kfSpandrelFanTL" cx="14%" cy="14%" r="86%">
          <stop offset="0%" stop-color="rgba(16, 48, 54, 0.72)" />
          <stop offset="48%" stop-color="rgba(150, 38, 48, 0.24)" />
          <stop offset="100%" stop-color="rgba(7, 20, 24, 0)" />
        </radialGradient>
        <linearGradient
          id="kfSpandrelGoldTL"
          x1="0%"
          y1="0%"
          x2="100%"
          y2="100%"
        >
          <stop offset="0%" stop-color="#fff0c2" />
          <stop offset="48%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="#b88435" />
        </linearGradient>
      </defs>
      <!-- Stained-glass corner spandrel pocket -->
      <path
        class="spandrel-glass"
        d="M2 2 L106 2 C64 6, 46 20, 42 40 C20 46, 6 64, 2 92 Z"
        fill="url(#kfSpandrelFanTL)"
      />
      <!-- Outer sweeping gilded whiplash arch -->
      <path
        class="spandrel-arch"
        d="M2 92 C2 24, 22 2, 108 2"
        fill="none"
        stroke="url(#kfSpandrelGoldTL)"
        stroke-width="2.1"
        stroke-linecap="round"
      />
      <!-- Secondary crimson leaded-glass fillet -->
      <path
        d="M8 80 C8 30, 28 8, 94 8"
        fill="none"
        stroke="rgba(150, 38, 48, 0.78)"
        stroke-width="1.35"
        stroke-linecap="round"
      />
      <!-- Cerulean whiplash tendril embracing the medallion socket -->
      <path
        class="spandrel-tendril"
        d="M10 66 C18 58, 22 50, 22 39 C22 26, 31 17, 45 17 C58 17, 69 13, 86 6"
        fill="none"
        stroke="rgba(70, 217, 236, 0.72)"
        stroke-width="1.2"
        stroke-linecap="round"
      />
      <!-- Botanical laurel leaves flanking the medallion -->
      <path
        d="M70 12 C80 6, 91 6, 98 10 C89 15, 78 16, 70 12 Z"
        fill="rgba(220, 162, 72, 0.3)"
        stroke="#f6d388"
        stroke-width="0.9"
      />
      <path
        d="M12 64 C6 73, 6 83, 10 90 C15 82, 16 72, 12 64 Z"
        fill="rgba(220, 162, 72, 0.3)"
        stroke="#f6d388"
        stroke-width="0.9"
      />
      <!-- Corner crimson lotus & cerulean cabochon jewel -->
      <path
        d="M6 6 C18 6, 24 14, 19 19 C14 24, 6 18, 6 6 Z"
        fill="rgba(150, 38, 48, 0.54)"
        stroke="#f6d388"
        stroke-width="1"
      />
      <circle
        class="spandrel-jewel"
        cx="12.5"
        cy="12.5"
        r="3"
        fill="#46d9ec"
        stroke="#f6d388"
        stroke-width="0.95"
      />
      <!-- Gilded bead finials -->
      <circle cx="101" cy="7" r="1.8" fill="#f6d388" />
      <circle cx="7" cy="87" r="1.8" fill="#f6d388" />
      <circle cx="78" cy="18" r="1.4" fill="rgba(70, 217, 236, 0.85)" />
      <!-- Medallion socket outer filigree halo -->
      <circle
        class="socket-halo"
        cx="44"
        cy="39"
        r="28.5"
        fill="none"
        stroke="rgba(246, 211, 136, 0.42)"
        stroke-width="1"
        stroke-dasharray="3.5 3"
      />
    </svg>

    <button
      type="button"
      class="corner-medallion-btn brand-medallion-btn"
      class:home-active={homeActive}
      class:is-flapping={birdFlapping}
      class:is-hover-flapping={birdHoverFlapping}
      style="--wails-draggable: no-drag"
      aria-pressed={homeActive}
      title="Home Menu — Project Overview ({formatBinding(resolvedKeys.home)} / ⌘⇧H)"
      onpointerenter={handleBrandPointerEnter}
      onpointerleave={handleBrandPointerLeave}
      onclick={handleBrandClick}
    >
      <svg
        class="corner-medallion-svg"
        viewBox="0 0 128 128"
        aria-hidden="true"
      >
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
          <linearGradient
            id="kfBrandCerulean"
            x1="0%"
            y1="0%"
            x2="100%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#8cf8ff" />
            <stop offset="45%" stop-color="#22bfd0" />
            <stop offset="100%" stop-color="#0b5c6b" />
          </linearGradient>
          <linearGradient
            id="kfBrandTealMid"
            x1="0%"
            y1="0%"
            x2="100%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#46d9ec" />
            <stop offset="55%" stop-color="#148698" />
            <stop offset="100%" stop-color="#083c48" />
          </linearGradient>
          <linearGradient
            id="kfBrandTealDeep"
            x1="0%"
            y1="0%"
            x2="100%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#1b8c9e" />
            <stop offset="65%" stop-color="#0c4f5c" />
            <stop offset="100%" stop-color="#06252e" />
          </linearGradient>
          <linearGradient
            id="kfBrandCopper"
            x1="15%"
            y1="0%"
            x2="80%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#ffd084" />
            <stop offset="42%" stop-color="#eb733a" />
            <stop offset="100%" stop-color="#9e381d" />
          </linearGradient>
          <linearGradient
            id="kfBrandBeakTop"
            x1="0%"
            y1="0%"
            x2="100%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#355563" />
            <stop offset="100%" stop-color="#0f232b" />
          </linearGradient>
          <linearGradient
            id="kfBrandBeakBot"
            x1="0%"
            y1="0%"
            x2="100%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#16303b" />
            <stop offset="100%" stop-color="#071318" />
          </linearGradient>
          <clipPath id="kfBrandClip">
            <circle cx="64" cy="64" r="53" />
          </clipPath>
        </defs>
        <circle
          cx="64"
          cy="64"
          r="56.5"
          fill="url(#kfBrandBg)"
          stroke="url(#kfBrandGold)"
          stroke-width="4"
        />
        <circle
          cx="64"
          cy="64"
          r="51"
          fill="none"
          stroke="#f6d388"
          stroke-width="1"
          opacity="0.45"
        />
        <g clip-path="url(#kfBrandClip)">
          <circle cx="66" cy="58" r="49" fill="url(#kfBrandAura)" />
          <circle
            cx="68"
            cy="48"
            r="23.5"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.3"
            opacity="0.46"
          />
          <path
            class="kf-bird-ripple"
            d="M14 96 C32 88, 50 92, 67 98 C84 103, 99 100, 114 92"
            fill="none"
            stroke="#46d9ec"
            stroke-width="2"
            stroke-linecap="round"
            opacity="0.5"
          />
          <g class="kf-bird-body">
            <path
              class="kf-bird-tail"
              d="M42 74 L23 92 C29 93, 36 91, 42 87 L52 78 Z"
              fill="url(#kfBrandTealDeep)"
              stroke="#f6d388"
              stroke-width="1.6"
              stroke-linejoin="round"
            />
            <path
              d="M58 47 C68 49, 76 56, 76 67 C76 79, 64 88, 49 87 C42 86, 38 82, 40 75 C45 67, 51 56, 58 47 Z"
              fill="url(#kfBrandCopper)"
              stroke="#f6d388"
              stroke-width="1.7"
              stroke-linejoin="round"
            />
            <g class="kf-bird-wing kf-bird-wing-outer">
              <path
                d="M57 52 C43 56, 30 65, 19 79 C30 80, 43 76, 55 68 C60 64, 61 57, 57 52 Z"
                fill="url(#kfBrandTealDeep)"
                stroke="#f6d388"
                stroke-width="1.6"
                stroke-linejoin="round"
              />
            </g>
            <g class="kf-bird-wing kf-bird-wing-mid">
              <path
                d="M62 46 C49 44, 34 49, 19 64 C30 65, 43 62, 54 57 C59 54, 62 50, 62 46 Z"
                fill="url(#kfBrandTealMid)"
                stroke="#f6d388"
                stroke-width="1.7"
                stroke-linejoin="round"
              />
            </g>
            <g class="kf-bird-wing kf-bird-wing-covert">
              <path
                d="M61 45 C50 41, 38 43, 27 52.5 C37 52, 47 51, 56 49 Z"
                fill="url(#kfBrandCerulean)"
                stroke="#f6d388"
                stroke-width="1.4"
                stroke-linejoin="round"
              />
            </g>
            <g class="kf-bird-head">
              <path
                d="M77 37 L110 42.5 L77 43 Z"
                fill="url(#kfBrandBeakTop)"
                stroke="#f6d388"
                stroke-width="1.5"
                stroke-linejoin="round"
              />
              <path
                d="M77 43 L109.5 42.5 L76 46.8 Z"
                fill="url(#kfBrandBeakBot)"
                stroke="#f6d388"
                stroke-width="1.4"
                stroke-linejoin="round"
              />
              <path
                d="M42 43.5 C48 31.5, 60 26.5, 71.5 30.5 C77.5 32.5, 80.5 36.5, 79.5 43 C75.5 48, 66.5 51, 57 50 C50 49, 45 47, 42 43.5 Z"
                fill="url(#kfBrandCerulean)"
                stroke="#f6d388"
                stroke-width="1.7"
                stroke-linejoin="round"
              />
              <path
                d="M59 43 C62.5 41.2, 66.5 42, 67 44.5 C64 45.5, 60 45, 59 43 Z"
                fill="#e86f38"
              />
              <path
                d="M58.5 46 C63.5 43.5, 69.5 43.5, 75.5 45 C72.5 50, 65.5 53, 58.5 51.5 C55.5 50.5, 56 48, 58.5 46 Z"
                fill="#f8f1e2"
                stroke="#dca248"
                stroke-width="1"
              />
              <circle
                cx="71"
                cy="38.4"
                r="3.2"
                fill="#061216"
                stroke="#f6d388"
                stroke-width="1.1"
              />
              <circle cx="72" cy="37.5" r="1.1" fill="#fffdf7" />
            </g>
          </g>
        </g>
        <circle
          cx="64"
          cy="7.5"
          r="2.8"
          fill="#46d9ec"
          stroke="#f6d388"
          stroke-width="1.2"
        />
      </svg>
      <span class="corner-ribbon">
        <span>{homeActive ? "HOME" : "KINGFISHER"}</span>
        <span class="visually-hidden"> — Toggle Home Menu</span>
      </span>
    </button>
  </div>

  <nav
    bind:this={tabsNavEl}
    class="kf-tabs kf-scroll"
    aria-label="Project tabs"
    style="--wails-draggable: no-drag"
  >
    <div class="kf-tabs-track">
    {#each openTabs as path (path)}
      {@const info = tabLabel(path)}
      {@const isActive = !homeActive && path === activeTab}
      {@const tabArt = resolveStillWatersArt(boards[path]?.project.art, info.name)}
      <div
        class="kf-tab"
        class:active={isActive}
        style="--tab-accent: {tabArt.theme.primary}; --tab-deep: {tabArt.theme.primaryDeep}; --tab-secondary: {tabArt.theme.secondary}; --tab-card-rgb: {tabArt.theme.cardRgb}; --tab-surface-rgb: {tabArt.theme.surfaceRgb};"
      >
        <!-- Belle Époque Jewel & Gold Ribbon Tails (unfurl on active) -->
        <svg
          class="tab-ribbon-tail left"
          viewBox="0 0 18 24"
          aria-hidden="true"
        >
          <path
            d="M18 3 L2 3 L8 12 L2 21 L18 21 Z"
            fill={tabArt.theme.secondary}
            fill-opacity="0.88"
            stroke="#f6d388"
            stroke-width="1.15"
            stroke-linejoin="round"
          />
          <path
            d="M16 7 L7 7 M16 17 L7 17"
            stroke="rgba(255, 240, 194, 0.45)"
            stroke-width="0.75"
          />
        </svg>
        <svg
          class="tab-ribbon-tail right"
          viewBox="0 0 18 24"
          aria-hidden="true"
        >
          <path
            d="M18 3 L2 3 L8 12 L2 21 L18 21 Z"
            fill={tabArt.theme.secondary}
            fill-opacity="0.88"
            stroke="#f6d388"
            stroke-width="1.15"
            stroke-linejoin="round"
          />
          <path
            d="M16 7 L7 7 M16 17 L7 17"
            stroke="rgba(255, 240, 194, 0.45)"
            stroke-width="0.75"
          />
        </svg>

        <!-- Mucha Whiplash Filigree Ears hugging the lower flanks -->
        <svg
          class="tab-filigree-ear left"
          viewBox="0 0 20 28"
          aria-hidden="true"
        >
          <path
            d="M18 3 C8 7, 6 18, 2 26 C10 24, 15 20, 18 14"
            fill="none"
            stroke="#dca248"
            stroke-width="1.35"
            stroke-linecap="round"
          />
          <path
            d="M16 10 C11 12, 9 16, 7 21"
            fill="none"
            stroke="rgba(246, 211, 136, 0.55)"
            stroke-width="0.85"
            stroke-linecap="round"
          />
          <circle cx="7" cy="21" r="1.7" fill={tabArt.theme.primary} stroke="#f6d388" stroke-width="0.6" />
        </svg>
        <svg
          class="tab-filigree-ear right"
          viewBox="0 0 20 28"
          aria-hidden="true"
        >
          <path
            d="M18 3 C8 7, 6 18, 2 26 C10 24, 15 20, 18 14"
            fill="none"
            stroke="#dca248"
            stroke-width="1.35"
            stroke-linecap="round"
          />
          <path
            d="M16 10 C11 12, 9 16, 7 21"
            fill="none"
            stroke="rgba(246, 211, 136, 0.55)"
            stroke-width="0.85"
            stroke-linecap="round"
          />
          <circle cx="7" cy="21" r="1.7" fill={tabArt.theme.primary} stroke="#f6d388" stroke-width="0.6" />
        </svg>

        <!-- Grand Mucha Cathedral-Cameo Apex Crown -->
        <svg
          class="tab-apex-crown"
          viewBox="0 0 128 24"
          aria-hidden="true"
        >
          <!-- Outer gilded ogee arch -->
          <path
            d="M8 22 C24 20, 40 6, 64 3 C88 6, 104 20, 120 22"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.6"
            stroke-linecap="round"
          />
          <!-- Inner stained-glass jewel fillet -->
          <path
            d="M22 22 C37 16, 50 11, 64 8.5 C78 11, 91 16, 106 22"
            fill="none"
            stroke={tabArt.theme.primary}
            stroke-width="1.15"
            stroke-linecap="round"
          />
          <!-- Secondary jewel triple-arch cameo pediment -->
          <path
            d="M44 21 C49 14, 56 11, 64 11 C72 11, 79 14, 84 21 Z"
            fill={tabArt.theme.secondary}
            fill-opacity="0.72"
            stroke="#f6d388"
            stroke-width="1"
          />
          <!-- Flanking whiplash scroll curls -->
          <path
            d="M48 12.5 C43 6, 35 6, 31 11.5"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.05"
            stroke-linecap="round"
          />
          <path
            d="M80 12.5 C85 6, 93 6, 97 11.5"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.05"
            stroke-linecap="round"
          />
          <!-- Central jewel & gold lotus finial -->
          <path
            d="M64 1 C68.5 7, 72 12.5, 64 18.5 C56 12.5, 59.5 7, 64 1 Z"
            fill={tabArt.theme.secondary}
            stroke="#f6d388"
            stroke-width="1.15"
            stroke-linejoin="round"
          />
          <circle
            cx="64"
            cy="10.5"
            r="3"
            fill={tabArt.theme.primary}
            stroke="#fff0c2"
            stroke-width="0.95"
          />
          <!-- Gilded bead finials -->
          <circle cx="39" cy="14" r="1.7" fill="#f6d388" />
          <circle cx="89" cy="14" r="1.7" fill="#f6d388" />
          <circle cx="24" cy="18.5" r="1.3" fill={tabArt.theme.primary} fill-opacity="0.85" />
          <circle cx="104" cy="18.5" r="1.3" fill={tabArt.theme.primary} fill-opacity="0.85" />
        </svg>

        <!-- Arched Stained-Glass Cameo Lunette Body -->
        <div class="tab-cameo-shell" use:edgeHighlight>
          <svg
            class="tab-glass-lattice"
            viewBox="0 0 160 36"
            preserveAspectRatio="none"
            aria-hidden="true"
          >
            <path
              d="M0 36 L26 0 L52 36 M108 36 L134 0 L160 36"
              fill="none"
              stroke="rgba(246, 211, 136, 0.28)"
              stroke-width="0.95"
            />
            <path
              d="M14 19 Q 80 -3, 146 19"
              fill="none"
              stroke="rgba(70, 217, 236, 0.36)"
              stroke-width="1"
            />
          </svg>
          <button
            type="button"
            class="tab-select"
            aria-current={isActive ? "page" : undefined}
            onclick={() => onSelectTab(path)}
            title={path}
          >
            <span class="tab-title">{info.name}</span>
            {#if info.activeCount > 0}
              <span class="tab-flight" title="{info.activeCount} in flight"
                >❧ {info.activeCount}</span
              >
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
          {#if isActive}
            <span class="tab-active-rail" aria-hidden="true"></span>
          {/if}
        </div>

        <!-- Lower Faceted Drop-Pendant Jewel (kisses the vine frieze) -->
        <svg
          class="tab-pendant"
          viewBox="0 0 28 15"
          aria-hidden="true"
        >
          <path
            d="M4 1 L14 13.5 L24 1 Z"
            fill="rgba(12, 42, 48, 0.96)"
            stroke="#f6d388"
            stroke-width="1.2"
            stroke-linejoin="round"
          />
          <circle
            cx="14"
            cy="6"
            r="2.6"
            fill="#46d9ec"
            stroke="#fff0c2"
            stroke-width="0.85"
          />
        </svg>
      </div>
    {/each}

    <button
      type="button"
      class="tab-add"
      title="Open or switch project ({formatBinding(resolvedKeys.switcher)} / ⌘T)"
      aria-label="Open project switcher"
      onclick={onOpenSwitcher}
    >
      <svg class="tab-add-svg" viewBox="0 0 32 32" aria-hidden="true">
        <circle
          cx="16"
          cy="16"
          r="13.5"
          fill="none"
          stroke="rgba(246, 211, 136, 0.65)"
          stroke-width="1.1"
          stroke-dasharray="3 2.5"
        />
        <path
          d="M16 9.5 V22.5 M9.5 16 H22.5"
          stroke="currentColor"
          stroke-width="1.7"
          stroke-linecap="round"
        />
        <circle cx="16" cy="16" r="2.1" fill="#46d9ec" />
      </svg>
    </button>
    </div>
  </nav>

  <!-- Top-Right Mirrored Art Nouveau Botanical Spandrel + Celestial Capture Medallion -->
  <div class="kf-corner-cartouche tr">
    <svg class="corner-spandrel" viewBox="0 0 112 96" aria-hidden="true">
      <defs>
        <radialGradient id="kfSpandrelFanTR" cx="14%" cy="14%" r="86%">
          <stop offset="0%" stop-color="rgba(16, 48, 54, 0.72)" />
          <stop offset="48%" stop-color="rgba(150, 38, 48, 0.24)" />
          <stop offset="100%" stop-color="rgba(7, 20, 24, 0)" />
        </radialGradient>
        <linearGradient
          id="kfSpandrelGoldTR"
          x1="0%"
          y1="0%"
          x2="100%"
          y2="100%"
        >
          <stop offset="0%" stop-color="#fff0c2" />
          <stop offset="48%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="#b88435" />
        </linearGradient>
      </defs>
      <g transform="translate(112 0) scale(-1 1)">
        <path
          class="spandrel-glass"
          d="M2 2 L106 2 C64 6, 46 20, 42 40 C20 46, 6 64, 2 92 Z"
          fill="url(#kfSpandrelFanTR)"
        />
        <path
          class="spandrel-arch"
          d="M2 92 C2 24, 22 2, 108 2"
          fill="none"
          stroke="url(#kfSpandrelGoldTR)"
          stroke-width="2.1"
          stroke-linecap="round"
        />
        <path
          d="M8 80 C8 30, 28 8, 94 8"
          fill="none"
          stroke="rgba(150, 38, 48, 0.78)"
          stroke-width="1.35"
          stroke-linecap="round"
        />
        <path
          class="spandrel-tendril"
          d="M10 66 C18 58, 22 50, 22 39 C22 26, 31 17, 45 17 C58 17, 69 13, 86 6"
          fill="none"
          stroke="rgba(70, 217, 236, 0.72)"
          stroke-width="1.2"
          stroke-linecap="round"
        />
        <path
          d="M70 12 C80 6, 91 6, 98 10 C89 15, 78 16, 70 12 Z"
          fill="rgba(220, 162, 72, 0.3)"
          stroke="#f6d388"
          stroke-width="0.9"
        />
        <path
          d="M12 64 C6 73, 6 83, 10 90 C15 82, 16 72, 12 64 Z"
          fill="rgba(220, 162, 72, 0.3)"
          stroke="#f6d388"
          stroke-width="0.9"
        />
        <path
          d="M6 6 C18 6, 24 14, 19 19 C14 24, 6 18, 6 6 Z"
          fill="rgba(150, 38, 48, 0.54)"
          stroke="#f6d388"
          stroke-width="1"
        />
        <circle
          class="spandrel-jewel"
          cx="12.5"
          cy="12.5"
          r="3"
          fill="#46d9ec"
          stroke="#f6d388"
          stroke-width="0.95"
        />
        <circle cx="101" cy="7" r="1.8" fill="#f6d388" />
        <circle cx="7" cy="87" r="1.8" fill="#f6d388" />
        <circle cx="78" cy="18" r="1.4" fill="rgba(70, 217, 236, 0.85)" />
        <circle
          class="socket-halo"
          cx="44"
          cy="39"
          r="28.5"
          fill="none"
          stroke="rgba(246, 211, 136, 0.42)"
          stroke-width="1"
          stroke-dasharray="3.5 3"
        />
      </g>
    </svg>

    <button
      type="button"
      class="corner-medallion-btn capture-medallion-btn"
      style="--wails-draggable: no-drag"
      title="Project-Agnostic Capture ({formatBinding(resolvedKeys.capture)})"
      onclick={onQuickCapture}
    >
      <svg
        class="corner-medallion-svg"
        viewBox="0 0 128 128"
        aria-hidden="true"
      >
        <defs>
          <radialGradient id="kfCapBg" cx="50%" cy="42%" r="68%">
            <stop offset="0%" stop-color="#195c68" />
            <stop offset="56%" stop-color="#0b2830" />
            <stop offset="100%" stop-color="#051115" />
          </radialGradient>
          <radialGradient id="kfCapAura" cx="50%" cy="50%" r="48%">
            <stop offset="0%" stop-color="#46d9ec" stop-opacity="0.38" />
            <stop offset="48%" stop-color="#f6d388" stop-opacity="0.18" />
            <stop offset="100%" stop-color="#962630" stop-opacity="0" />
          </radialGradient>
          <linearGradient id="kfCapGold" x1="12%" y1="0%" x2="88%" y2="100%">
            <stop offset="0%" stop-color="#fff0c2" />
            <stop offset="42%" stop-color="#e2ab50" />
            <stop offset="100%" stop-color="#8c6122" />
          </linearGradient>
          <linearGradient
            id="kfCapCerulean"
            x1="10%"
            y1="0%"
            x2="90%"
            y2="100%"
          >
            <stop offset="0%" stop-color="#bdfaff" />
            <stop offset="45%" stop-color="#46d9ec" />
            <stop offset="100%" stop-color="#148698" />
          </linearGradient>
          <linearGradient id="kfCapCopper" x1="15%" y1="0%" x2="85%" y2="100%">
            <stop offset="0%" stop-color="#ffd084" />
            <stop offset="50%" stop-color="#eb733a" />
            <stop offset="100%" stop-color="#9e381d" />
          </linearGradient>
          <clipPath id="kfCapClip">
            <circle cx="64" cy="64" r="53" />
          </clipPath>
        </defs>
        <circle
          cx="64"
          cy="64"
          r="56.5"
          fill="url(#kfCapBg)"
          stroke="url(#kfCapGold)"
          stroke-width="4"
        />
        <circle
          cx="64"
          cy="64"
          r="51"
          fill="none"
          stroke="#f6d388"
          stroke-width="1"
          opacity="0.48"
        />
        <g clip-path="url(#kfCapClip)">
          <circle cx="64" cy="64" r="50" fill="url(#kfCapAura)" />
          <!-- Mucha zodiacal orbital rings -->
          <circle
            cx="64"
            cy="64"
            r="39"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.2"
            stroke-dasharray="4 5"
            opacity="0.58"
          />
          <circle
            cx="64"
            cy="64"
            r="26"
            fill="none"
            stroke="#46d9ec"
            stroke-width="1.1"
            opacity="0.46"
          />
          <!-- Subtle river-ripple arc echoing the Kingfisher crest -->
          <path
            d="M16 95 C34 89, 50 93, 64 97 C78 101, 94 98, 112 91"
            fill="none"
            stroke="#46d9ec"
            stroke-width="1.8"
            stroke-linecap="round"
            opacity="0.45"
          />
          <!-- Diagonal copper-gold Art Nouveau lotus petals -->
          <g class="capture-petals">
            <path
              d="M64 64 L40 40 C48 42, 56 49, 64 64 Z"
              fill="url(#kfCapCopper)"
              stroke="#f6d388"
              stroke-width="1.2"
              stroke-linejoin="round"
            />
            <path
              d="M64 64 L88 40 C86 48, 79 56, 64 64 Z"
              fill="url(#kfCapCopper)"
              stroke="#f6d388"
              stroke-width="1.2"
              stroke-linejoin="round"
            />
            <path
              d="M64 64 L88 88 C80 86, 72 79, 64 64 Z"
              fill="url(#kfCapCopper)"
              stroke="#f6d388"
              stroke-width="1.2"
              stroke-linejoin="round"
            />
            <path
              d="M64 64 L40 88 C42 80, 49 72, 64 64 Z"
              fill="url(#kfCapCopper)"
              stroke="#f6d388"
              stroke-width="1.2"
              stroke-linejoin="round"
            />
          </g>
          <!-- Primary 4-point cerulean stained-glass Capture starburst -->
          <g class="capture-starburst">
            <path
              d="M64 22 C67 45, 73 57, 106 64 C73 71, 67 83, 64 106 C61 83, 55 71, 22 64 C55 57, 61 45, 64 22 Z"
              fill="url(#kfCapCerulean)"
              stroke="#f6d388"
              stroke-width="2"
              stroke-linejoin="round"
            />
            <!-- Inner golden faceted compass cross -->
            <path
              d="M64 38 L70 58 L90 64 L70 70 L64 90 L58 70 L38 64 L58 58 Z"
              fill="rgba(12, 34, 38, 0.72)"
              stroke="#fff0c2"
              stroke-width="1.4"
              stroke-linejoin="round"
            />
            <!-- Luminous pearl-gold spark core -->
            <circle
              cx="64"
              cy="64"
              r="7.2"
              fill="#fff4d4"
              stroke="#e2ab50"
              stroke-width="1.6"
            />
            <circle cx="64" cy="64" r="3.2" fill="#46d9ec" />
          </g>
          <!-- Cardinal orbital jewels -->
          <circle cx="64" cy="25" r="2.2" fill="#fff0c2" />
          <circle cx="103" cy="64" r="2.2" fill="#fff0c2" />
          <circle cx="64" cy="103" r="2.2" fill="#fff0c2" />
          <circle cx="25" cy="64" r="2.2" fill="#fff0c2" />
        </g>
        <circle
          cx="64"
          cy="7.5"
          r="2.8"
          fill="#46d9ec"
          stroke="#f6d388"
          stroke-width="1.2"
        />
      </svg>
      <span class="corner-ribbon capture-ribbon">
        <span>CAPTURE</span>
        <span class="visually-hidden"> new task</span>
      </span>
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
    <path
      d="M582 11 Q 600 1, 618 11 Q 600 21, 582 11 Z"
      fill="rgba(14, 48, 52, 0.9)"
      stroke="#f6d388"
      stroke-width="1.2"
    />
    <circle
      cx="600"
      cy="11"
      r="3.4"
      fill="#46d9ec"
      stroke="#f6d388"
      stroke-width="0.9"
    />
    <circle cx="566" cy="11" r="1.8" fill="#f6d388" />
    <circle cx="634" cy="11" r="1.8" fill="#f6d388" />
    <circle cx="300" cy="11" r="1.6" fill="rgba(246, 211, 136, 0.7)" />
    <circle cx="900" cy="11" r="1.6" fill="rgba(246, 211, 136, 0.7)" />
  </svg>
</div>

<style>
  .kf-header {
    position: relative;
    display: flex;
    align-items: flex-end;
    gap: 10px;
    padding: 8px 96px 2px 96px; /* Symmetrically framed between the twin corner medallions */
    min-height: 68px;
    background: linear-gradient(
      180deg,
      rgba(12, 34, 35, calc(var(--kf-opacity) * 0.85)) 0%,
      rgba(7, 21, 21, calc(var(--kf-opacity) * 0.45)) 100%
    );
  }

  /* Twin Mirrored Top-Corner Art Nouveau Cartouches */
  .kf-corner-cartouche {
    position: absolute;
    top: 2px;
    width: 112px;
    height: 96px;
    z-index: 25;
    pointer-events: none;
    filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.62));
  }

  .kf-corner-cartouche.tl {
    left: 2px;
  }

  .kf-corner-cartouche.tr {
    right: 2px;
  }

  .corner-spandrel {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    transition: filter 180ms ease;
  }

  .corner-spandrel .socket-halo {
    transition:
      stroke 180ms ease,
      opacity 180ms ease;
  }

  .kf-corner-cartouche:has(.corner-medallion-btn:hover) .corner-spandrel,
  .kf-corner-cartouche.home-active .corner-spandrel {
    filter: drop-shadow(0 0 8px rgba(70, 217, 236, 0.32));
  }

  .kf-corner-cartouche:has(.corner-medallion-btn:hover) .socket-halo,
  .kf-corner-cartouche.home-active .socket-halo {
    stroke: rgba(70, 217, 236, 0.88);
  }

  /* Interactive medallion button nestled directly inside the corner spandrel */
  .corner-medallion-btn {
    position: absolute;
    top: 14px;
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0;
    margin: 0;
    background: transparent;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    color: inherit;
    pointer-events: auto;
    width: 50px;
    min-width: 50px;
    min-height: 50px;
    transition:
      transform 160ms ease,
      filter 180ms ease;
  }

  .kf-corner-cartouche.tl .corner-medallion-btn {
    left: 44px;
    transform: translateX(-50%);
  }

  .kf-corner-cartouche.tr .corner-medallion-btn {
    right: 44px;
    transform: translateX(50%);
  }

  .corner-medallion-svg {
    width: 50px;
    height: 50px;
    display: block;
    filter: drop-shadow(0 3px 8px rgba(0, 0, 0, 0.65));
    transition:
      transform 180ms ease,
      filter 180ms ease;
  }

  .corner-medallion-btn:hover .corner-medallion-svg {
    filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.72))
      drop-shadow(0 0 12px rgba(246, 211, 136, 0.42));
  }

  .capture-medallion-btn:hover .corner-medallion-svg {
    transform: scale(1.05);
    filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.72))
      drop-shadow(0 0 14px rgba(70, 217, 236, 0.56));
  }

  /* Kingfisher Bird Hover & Click Wing-Flap Animations (KNG-26) */
  .kf-bird-body {
    transform-origin: 64px 62px;
  }

  .kf-bird-wing-covert {
    transform-origin: 60px 46px;
  }

  .kf-bird-wing-mid {
    transform-origin: 60px 48px;
  }

  .kf-bird-wing-outer {
    transform-origin: 58px 52px;
  }

  .kf-bird-tail {
    transform-origin: 48px 76px;
  }

  .kf-bird-head {
    transform-origin: 64px 44px;
  }

  .kf-bird-ripple {
    transform-origin: 64px 96px;
  }

  @media (prefers-reduced-motion: no-preference) {
    /* Hover: poised, buoyant double wing-flutter */
    .brand-medallion-btn.is-hover-flapping:not(.is-flapping) .kf-bird-body {
      animation: kfBirdHoverBody 620ms ease-in-out both;
    }

    .brand-medallion-btn.is-hover-flapping:not(.is-flapping) .kf-bird-wing-covert {
      animation: kfBirdHoverWingCovert 620ms ease-in-out 0ms both;
    }

    .brand-medallion-btn.is-hover-flapping:not(.is-flapping) .kf-bird-wing-mid {
      animation: kfBirdHoverWingMid 620ms ease-in-out 24ms both;
    }

    .brand-medallion-btn.is-hover-flapping:not(.is-flapping) .kf-bird-wing-outer {
      animation: kfBirdHoverWingOuter 620ms ease-in-out 48ms both;
    }

    .brand-medallion-btn.is-hover-flapping:not(.is-flapping) .kf-bird-tail {
      animation: kfBirdHoverTail 620ms ease-in-out 20ms both;
    }

    /* Click: expressive power-stroke takeoff / dive flap */
    .brand-medallion-btn.is-flapping .kf-bird-body {
      animation: kfBirdClickBody 520ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-wing-covert {
      animation: kfBirdClickWingCovert 520ms cubic-bezier(0.22, 1, 0.36, 1) 0ms both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-wing-mid {
      animation: kfBirdClickWingMid 520ms cubic-bezier(0.22, 1, 0.36, 1) 20ms both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-wing-outer {
      animation: kfBirdClickWingOuter 520ms cubic-bezier(0.22, 1, 0.36, 1) 42ms both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-head {
      animation: kfBirdClickHead 520ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-tail {
      animation: kfBirdClickTail 520ms cubic-bezier(0.22, 1, 0.36, 1) 18ms both;
    }

    .brand-medallion-btn.is-flapping .kf-bird-ripple {
      animation: kfBirdRipplePulse 520ms ease-out both;
    }
  }

  @keyframes kfBirdHoverBody {
    0%, 100% { transform: translate(0, 0); }
    24% { transform: translate(0, -1.8px); }
    48% { transform: translate(0, 0.6px); }
    72% { transform: translate(0, -1.2px); }
  }

  @keyframes kfBirdHoverWingCovert {
    0%, 100% { transform: rotate(0deg); }
    22% { transform: rotate(-15deg); }
    44% { transform: rotate(7deg); }
    68% { transform: rotate(-11deg); }
    86% { transform: rotate(3deg); }
  }

  @keyframes kfBirdHoverWingMid {
    0%, 100% { transform: rotate(0deg); }
    22% { transform: rotate(-19deg); }
    44% { transform: rotate(9deg); }
    68% { transform: rotate(-14deg); }
    86% { transform: rotate(4deg); }
  }

  @keyframes kfBirdHoverWingOuter {
    0%, 100% { transform: rotate(0deg); }
    22% { transform: rotate(-23deg); }
    44% { transform: rotate(11deg); }
    68% { transform: rotate(-16deg); }
    86% { transform: rotate(5deg); }
  }

  @keyframes kfBirdHoverTail {
    0%, 100% { transform: rotate(0deg); }
    26% { transform: rotate(6deg); }
    52% { transform: rotate(-3deg); }
    74% { transform: rotate(4deg); }
  }

  @keyframes kfBirdClickBody {
    0%, 100% { transform: translate(0, 0) scale(1); }
    22% { transform: translate(1.2px, -3.4px) scale(1.03); }
    54% { transform: translate(2px, 1.2px) scale(0.99); }
    78% { transform: translate(0.6px, -1px) scale(1.01); }
  }

  @keyframes kfBirdClickWingCovert {
    0%, 100% { transform: rotate(0deg); }
    20% { transform: rotate(-28deg); }
    48% { transform: rotate(15deg); }
    74% { transform: rotate(-9deg); }
  }

  @keyframes kfBirdClickWingMid {
    0%, 100% { transform: rotate(0deg); }
    20% { transform: rotate(-34deg); }
    48% { transform: rotate(19deg); }
    74% { transform: rotate(-11deg); }
  }

  @keyframes kfBirdClickWingOuter {
    0%, 100% { transform: rotate(0deg); }
    20% { transform: rotate(-40deg); }
    48% { transform: rotate(22deg); }
    74% { transform: rotate(-13deg); }
  }

  @keyframes kfBirdClickHead {
    0%, 100% { transform: rotate(0deg); }
    24% { transform: rotate(-4deg); }
    50% { transform: rotate(7deg); }
    78% { transform: rotate(-1.5deg); }
  }

  @keyframes kfBirdClickTail {
    0%, 100% { transform: rotate(0deg); }
    22% { transform: rotate(12deg); }
    50% { transform: rotate(-9deg); }
    76% { transform: rotate(4deg); }
  }

  @keyframes kfBirdRipplePulse {
    0%, 100% { opacity: 0.5; transform: scaleX(1); }
    42% { opacity: 0.95; transform: scaleX(1.12); }
  }

  .brand-medallion-btn.home-active .corner-medallion-svg {
    filter: drop-shadow(0 3px 9px rgba(0, 0, 0, 0.7))
      drop-shadow(0 0 14px rgba(70, 217, 236, 0.58));
  }

  .kf-corner-cartouche.tl .corner-medallion-btn:active {
    transform: translateX(-50%) scale(0.96);
  }

  .kf-corner-cartouche.tr .corner-medallion-btn:active {
    transform: translateX(50%) scale(0.96);
  }

  .corner-medallion-btn:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 3px;
  }

  /* Subtle Art Nouveau starburst bloom on Capture hover */
  .capture-starburst {
    transform-origin: 64px 64px;
    transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .capture-medallion-btn:hover .capture-starburst {
    transform: rotate(22.5deg) scale(1.06);
  }

  /* Sculpted gilded Art Nouveau scroll nameplate tucked into the medallion's lower rim */
  .corner-ribbon {
    position: relative;
    z-index: 2;
    margin-top: -7px;
    display: inline-flex;
    align-items: center;
    gap: 3px;
    padding: 2px 7px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.78);
    background: linear-gradient(
      180deg,
      rgba(16, 44, 48, 0.94) 0%,
      rgba(7, 20, 24, 0.96) 100%
    );
    box-shadow:
      0 2px 6px rgba(0, 0, 0, 0.65),
      inset 0 1px 0 rgba(246, 211, 136, 0.32);
    font-family: var(--font-display);
    font-size: 8.5px;
    font-weight: 600;
    letter-spacing: 0.14em;
    line-height: 1.1;
    color: var(--kf-ochre);
    white-space: nowrap;
    transition:
      border-color 160ms ease,
      background 160ms ease,
      color 160ms ease,
      box-shadow 160ms ease;
  }

  .corner-medallion-btn:hover .corner-ribbon {
    border-color: var(--kf-ochre);
    color: #fff6df;
    box-shadow:
      0 2px 10px rgba(220, 162, 72, 0.35),
      inset 0 1px 0 rgba(255, 240, 194, 0.5);
  }

  .brand-medallion-btn.home-active .corner-ribbon,
  .capture-medallion-btn:hover .capture-ribbon {
    border-color: var(--kf-cerulean);
    background: linear-gradient(
      135deg,
      rgba(24, 118, 132, 0.94) 0%,
      rgba(9, 34, 40, 0.96) 100%
    );
    color: #e6fbff;
    box-shadow:
      0 0 12px rgba(70, 217, 236, 0.42),
      inset 0 1px 0 rgba(180, 246, 255, 0.45);
  }

  .capture-ribbon {
    border-color: rgba(70, 217, 236, 0.62);
    color: #c8f6fc;
  }

  /* Ornate Art Nouveau Tab Bar — Mucha Stained-Glass Cameo Lunettes & Belle Époque Ribbons (KNG-33) */
  .kf-tabs {
    display: flex;
    align-items: flex-end;
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    scroll-snap-type: inline proximity;
    /* Generous padding box so active apex crowns, side ribbon tails, and drop pendants never clip */
    padding: 19px 22px 11px;
  }

  /* Centered track that gracefully degrades to full left-to-right scrolling when tabs overflow */
  .kf-tabs-track {
    display: inline-flex;
    align-items: flex-end;
    gap: 26px;
    margin-inline: auto;
    flex-shrink: 0;
  }

  .kf-tab {
    position: relative;
    display: inline-flex;
    align-items: center;
    flex-shrink: 0;
    scroll-snap-align: start;
    transition: translate 240ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .kf-tab:hover {
    translate: 0 -2px;
    z-index: 3;
  }

  .kf-tab.active {
    translate: 0 -2px;
    z-index: 5;
  }

  /* Belle Époque royal-crimson & gold ribbon tails tucked behind each flank */
  .tab-ribbon-tail {
    position: absolute;
    top: 52%;
    width: 16px;
    height: 22px;
    pointer-events: none;
    opacity: 0;
    z-index: 0;
    transition:
      opacity 260ms ease,
      transform 280ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .tab-ribbon-tail.left {
    left: -5px;
    transform: translateY(-50%) translateX(8px);
  }

  .tab-ribbon-tail.right {
    right: -5px;
    transform: translateY(-50%) scaleX(-1) translateX(8px);
  }

  .kf-tab.active .tab-ribbon-tail.left {
    opacity: 1;
    transform: translateY(-50%) translateX(-7px);
    filter: drop-shadow(0 2px 5px rgba(0, 0, 0, 0.55));
  }

  .kf-tab.active .tab-ribbon-tail.right {
    opacity: 1;
    transform: translateY(-50%) scaleX(-1) translateX(-7px);
    filter: drop-shadow(0 2px 5px rgba(0, 0, 0, 0.55));
  }

  /* Mucha whiplash filigree ears curling along lower flanks */
  .tab-filigree-ear {
    position: absolute;
    bottom: -2px;
    width: 18px;
    height: 26px;
    pointer-events: none;
    z-index: 3;
    opacity: 0.48;
    transition:
      opacity 220ms ease,
      filter 220ms ease;
  }

  .tab-filigree-ear.left {
    left: -10px;
  }

  .tab-filigree-ear.right {
    right: -10px;
    transform: scaleX(-1);
  }

  .kf-tab:hover .tab-filigree-ear {
    opacity: 0.9;
  }

  .kf-tab.active .tab-filigree-ear {
    opacity: 1;
    filter: drop-shadow(0 0 5px rgba(246, 211, 136, 0.45));
  }

  /* Grand Mucha Cathedral-Cameo Apex Crown */
  .tab-apex-crown {
    position: absolute;
    left: 50%;
    top: -17px;
    width: 122px;
    height: 23px;
    pointer-events: none;
    z-index: 4;
    opacity: 0;
    transform: translateX(-50%) translateY(5px) scale(0.84);
    transition:
      opacity 260ms ease,
      transform 300ms cubic-bezier(0.22, 1, 0.36, 1);
    filter: drop-shadow(0 0 6px rgba(246, 211, 136, 0.48));
  }

  .kf-tab.active .tab-apex-crown {
    opacity: 1;
    transform: translateX(-50%) translateY(0) scale(1);
  }

  /* Arched stained-glass cameo lunette shell — fixed dimensions prevent layout shift */
  .tab-cameo-shell {
    position: relative;
    z-index: 2;
    display: inline-flex;
    align-items: center;
    border-radius: 22px 22px 5px 5px;
    border: 1.5px solid rgba(220, 162, 72, 0.46);
    background:
      radial-gradient(
        ellipse at 50% 0%,
        color-mix(in srgb, var(--tab-accent, #46d9ec) calc(var(--kf-opacity) * 24% + 4%), transparent) 0%,
        transparent 68%
      ),
      linear-gradient(
        180deg,
        rgba(var(--tab-card-rgb, 15, 40, 44), calc(var(--kf-opacity) * 0.86 + 0.06)) 0%,
        rgba(var(--tab-surface-rgb, 7, 20, 24), calc(var(--kf-opacity) * 0.88 + 0.04)) 100%
      );
    box-shadow:
      inset 0 0 0 2px rgba(7, 20, 24, 0.56),
      inset 0 0 0 3px rgba(246, 211, 136, 0.16),
      0 3px 10px rgba(0, 0, 0, 0.36);
    overflow: hidden;
    transition:
      border-color 220ms ease,
      background 240ms ease,
      box-shadow 240ms ease;
  }

  .kf-tab:hover .tab-cameo-shell {
    border-color: rgba(246, 211, 136, 0.84);
    background:
      radial-gradient(
        ellipse at 50% 0%,
        rgba(246, 211, 136, 0.16) 0%,
        transparent 68%
      ),
      linear-gradient(
        180deg,
        rgba(20, 52, 56, calc(var(--kf-opacity) * 0.88 + 0.1)) 0%,
        rgba(9, 25, 29, calc(var(--kf-opacity) * 0.92 + 0.06)) 100%
      );
    box-shadow:
      inset 0 0 0 2px rgba(9, 26, 30, 0.52),
      inset 0 0 0 3px rgba(246, 211, 136, 0.34),
      0 0 14px rgba(220, 162, 72, 0.24);
  }

  .kf-tab.active .tab-cameo-shell {
    border-color: var(--kf-ochre);
    background:
      radial-gradient(
        ellipse at 50% 6%,
        color-mix(in srgb, var(--tab-secondary, #962630) 44%, transparent) 0%,
        rgba(220, 162, 72, 0.2) 38%,
        color-mix(in srgb, var(--tab-deep, #1ea8b8) 38%, transparent) 72%,
        rgba(var(--tab-surface-rgb, 9, 28, 34), calc(var(--kf-opacity) * 0.88 + 0.12)) 100%
      );
    box-shadow:
      inset 0 0 0 2px rgba(var(--tab-surface-rgb, 7, 20, 24), 0.62),
      inset 0 0 0 3.5px color-mix(in srgb, var(--tab-accent, #46d9ec) 58%, transparent),
      0 0 20px color-mix(in srgb, var(--tab-accent, #46d9ec) 32%, transparent),
      0 0 10px rgba(246, 211, 136, 0.28);
  }

  /* Non-color active bottom rail (WCAG 1.4.1) using an explicit element so ::before/::after stay free for breath highlight */
  .tab-active-rail {
    position: absolute;
    inset: auto 10px 0;
    border-block-end: 2px solid var(--tab-accent, var(--kf-cerulean));
    pointer-events: none;
    z-index: 3;
  }

  /* Subtle internal Tiffany leaded-glass lattice */
  .tab-glass-lattice {
    position: absolute;
    inset: 2px;
    width: calc(100% - 4px);
    height: calc(100% - 4px);
    pointer-events: none;
    opacity: 0.22;
    transition: opacity 240ms ease;
  }

  .kf-tab:hover .tab-glass-lattice {
    opacity: 0.42;
  }

  .kf-tab.active .tab-glass-lattice {
    opacity: 0.72;
  }

  /* Lower faceted drop-pendant jewel kissing the vine frieze */
  .tab-pendant {
    position: absolute;
    left: 50%;
    bottom: -10px;
    width: 24px;
    height: 13px;
    pointer-events: none;
    z-index: 4;
    opacity: 0;
    transform: translateX(-50%) translateY(-4px) scale(0.5);
    transition:
      opacity 240ms ease,
      transform 280ms cubic-bezier(0.22, 1, 0.36, 1);
    filter: drop-shadow(0 2px 5px rgba(70, 217, 236, 0.45));
  }

  .kf-tab.active .tab-pendant {
    opacity: 1;
    transform: translateX(-50%) translateY(0) scale(1);
  }

  .tab-select {
    position: relative;
    z-index: 1;
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 7px 8px 7px 14px;
    background: transparent;
    border: none;
    color: var(--kf-ivory);
    cursor: pointer;
    font-size: 12.5px;
  }

  .tab-select:focus-visible {
    outline: 2px solid var(--kf-cerulean);
    outline-offset: -2px;
    border-radius: 18px 4px 4px 4px;
  }

  .tab-title {
    font-family: var(--font-display);
    font-size: 14px;
    letter-spacing: 0.045em;
    max-width: 155px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .kf-tab.active .tab-title {
    color: #fff8e6;
    text-shadow:
      0 1px 3px rgba(0, 0, 0, 0.9),
      0 0 10px rgba(246, 211, 136, 0.38);
  }

  .tab-flight {
    font-size: 11px;
    color: var(--kf-cerulean);
    font-family: var(--font-mono);
    text-shadow: 0 0 8px rgba(70, 217, 236, 0.5);
  }

  .tab-close {
    position: relative;
    z-index: 1;
    background: transparent;
    border: none;
    color: var(--kf-ivory-dim);
    font-size: 15px;
    line-height: 1;
    padding: 5px 10px 5px 2px;
    cursor: pointer;
    opacity: 0.68;
    transition:
      opacity 140ms ease,
      color 140ms ease,
      transform 140ms ease;
  }

  .tab-close:hover {
    opacity: 1;
    color: var(--kf-ochre);
    transform: scale(1.14);
  }

  .tab-close:focus-visible {
    outline: 2px solid var(--kf-cerulean);
    outline-offset: -2px;
    border-radius: 4px;
  }

  /* Ornate gilded stained-glass rosette (+) switcher button */
  .tab-add {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 31px;
    height: 31px;
    padding: 0;
    margin-bottom: 2px;
    border-radius: 50%;
    border: 1.3px solid rgba(246, 211, 136, 0.62);
    background: radial-gradient(
      circle,
      rgba(220, 162, 72, 0.2) 0%,
      rgba(12, 34, 38, calc(var(--kf-opacity) * 0.86 + 0.1)) 100%
    );
    box-shadow:
      0 2px 8px rgba(0, 0, 0, 0.42),
      inset 0 1px 0 rgba(255, 240, 194, 0.32);
    color: var(--kf-ochre);
    cursor: pointer;
    flex-shrink: 0;
    transition:
      transform 240ms cubic-bezier(0.22, 1, 0.36, 1),
      background 160ms ease,
      border-color 160ms ease,
      box-shadow 180ms ease,
      color 160ms ease;
  }

  .tab-add-svg {
    width: 26px;
    height: 26px;
    display: block;
  }

  .tab-add:hover {
    transform: rotate(90deg) scale(1.07);
    border-color: var(--kf-cerulean);
    background: radial-gradient(
      circle,
      rgba(70, 217, 236, 0.24) 0%,
      rgba(14, 46, 52, 0.92) 100%
    );
    color: #fff6df;
    box-shadow:
      0 0 14px rgba(70, 217, 236, 0.42),
      inset 0 1px 0 rgba(255, 240, 194, 0.5);
  }

  .tab-add:focus-visible {
    outline: 2px solid var(--kf-cerulean);
    outline-offset: 2px;
  }

  @media (prefers-reduced-motion: reduce) {
    .kf-tab,
    .tab-ribbon-tail,
    .tab-filigree-ear,
    .tab-apex-crown,
    .tab-cameo-shell,
    .tab-glass-lattice,
    .tab-pendant,
    .tab-add {
      transition: none;
    }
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
