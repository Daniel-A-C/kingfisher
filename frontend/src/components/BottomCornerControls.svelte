<script lang="ts">
  interface Props {
    settingsOpen: boolean;
    chronicleOpen: boolean;
    hasActiveBoard: boolean;
    doneCount: number;
    chroniclePulse: boolean;
    onToggleSettings: () => void;
    onToggleChronicle: () => void;
  }

  let {
    settingsOpen,
    chronicleOpen,
    hasActiveBoard,
    doneCount,
    chroniclePulse,
    onToggleSettings,
    onToggleChronicle,
  }: Props = $props();

  let settingsSpinTick = $state(0);
  let chronicleFlipTick = $state(0);

  function handleSettingsClick() {
    settingsSpinTick += 1;
    onToggleSettings();
  }

  function handleChronicleClick() {
    if (!hasActiveBoard) return;
    chronicleFlipTick += 1;
    onToggleChronicle();
  }
</script>

<!-- Bottom-Left Unified Art Nouveau Botanical Spandrel + Settings Astrolabe Medallion -->
<div class="kf-corner-cartouche bl" class:is-active={settingsOpen}>
  <svg class="corner-spandrel" viewBox="0 0 112 96" aria-hidden="true">
    <defs>
      <radialGradient id="kfSpandrelFanBL" cx="14%" cy="14%" r="86%">
        <stop offset="0%" stop-color="rgba(16, 48, 54, 0.72)" />
        <stop offset="48%" stop-color="rgba(150, 38, 48, 0.24)" />
        <stop offset="100%" stop-color="rgba(7, 20, 24, 0)" />
      </radialGradient>
      <linearGradient id="kfSpandrelGoldBL" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#fff0c2" />
        <stop offset="48%" stop-color="#e2ab50" />
        <stop offset="100%" stop-color="#b88435" />
      </linearGradient>
    </defs>
    <!-- Vertically mirrored from top-left spandrel -->
    <g transform="translate(0 96) scale(1 -1)">
      <path
        class="spandrel-glass"
        d="M2 2 L106 2 C64 6, 46 20, 42 40 C20 46, 6 64, 2 92 Z"
        fill="url(#kfSpandrelFanBL)"
      />
      <path
        class="spandrel-arch"
        d="M2 92 C2 24, 22 2, 108 2"
        fill="none"
        stroke="url(#kfSpandrelGoldBL)"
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
    class="corner-medallion-btn settings-medallion-btn"
    class:is-active={settingsOpen}
    style="--wails-draggable: no-drag"
    aria-pressed={settingsOpen}
    title="Settings & Accessibility (⌘,)"
    onclick={handleSettingsClick}
  >
    <span class="corner-ribbon settings-ribbon">
      <span>SETTINGS</span>
      <span class="ribbon-kbd" aria-hidden="true">⌘,</span>
    </span>
    <svg
      class="corner-medallion-svg"
      viewBox="0 0 128 128"
      aria-hidden="true"
      data-tick={settingsSpinTick}
    >
      <defs>
        <radialGradient id="kfSetBg" cx="44%" cy="38%" r="70%">
          <stop offset="0%" stop-color="#18525c" />
          <stop offset="56%" stop-color="#0b262e" />
          <stop offset="100%" stop-color="#051115" />
        </radialGradient>
        <radialGradient id="kfSetAura" cx="50%" cy="50%" r="48%">
          <stop offset="0%" stop-color="#f6d388" stop-opacity="0.34" />
          <stop offset="50%" stop-color="#c46d34" stop-opacity="0.18" />
          <stop offset="100%" stop-color="#962630" stop-opacity="0" />
        </radialGradient>
        <linearGradient id="kfSetGold" x1="12%" y1="0%" x2="88%" y2="100%">
          <stop offset="0%" stop-color="#fff0c2" />
          <stop offset="44%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="#8c6122" />
        </linearGradient>
        <linearGradient id="kfSetCopper" x1="10%" y1="0%" x2="90%" y2="100%">
          <stop offset="0%" stop-color="#ffe09e" />
          <stop offset="50%" stop-color="#dca248" />
          <stop offset="100%" stop-color="#9e4522" />
        </linearGradient>
        <linearGradient id="kfSetCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#bdfaff" />
          <stop offset="48%" stop-color="#46d9ec" />
          <stop offset="100%" stop-color="#0f6c7c" />
        </linearGradient>
        <clipPath id="kfSetClip">
          <circle cx="64" cy="64" r="53" />
        </clipPath>
      </defs>

      <!-- Outer gilded stained-glass bezel -->
      <circle
        cx="64"
        cy="64"
        r="56.5"
        fill="url(#kfSetBg)"
        stroke="url(#kfSetGold)"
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

      <g clip-path="url(#kfSetClip)">
        <circle cx="64" cy="64" r="50" fill="url(#kfSetAura)" />

        <!-- Counter-rotating Mucha zodiacal degree ring -->
        <g class="settings-outer-ring">
          <circle
            cx="64"
            cy="64"
            r="42"
            fill="none"
            stroke="#f6d388"
            stroke-width="1.2"
            stroke-dasharray="3.5 4.5"
            opacity="0.62"
          />
          <circle cx="64" cy="22" r="2" fill="#46d9ec" />
          <circle cx="106" cy="64" r="2" fill="#46d9ec" />
          <circle cx="64" cy="106" r="2" fill="#46d9ec" />
          <circle cx="22" cy="64" r="2" fill="#46d9ec" />
        </g>

        <!-- Rotating Art Nouveau sunburst / filigree astrolabe gear -->
        <g class="settings-gear">
          <!-- 8 sculpted Art Nouveau petal-teeth -->
          <path
            d="M58 26 L64 19 L70 26 L73 36 L85 31 L95 33 L97 43 L92 55 L102 58 L109 64 L102 70 L92 73 L97 85 L95 95 L85 97 L73 92 L70 102 L64 109 L58 102 L55 92 L43 97 L33 95 L31 85 L36 73 L26 70 L19 64 L26 58 L36 55 L31 43 L33 33 L43 31 L55 36 Z"
            fill="url(#kfSetCopper)"
            stroke="#fff0c2"
            stroke-width="1.8"
            stroke-linejoin="round"
          />
          <!-- Recessed crimson stained-glass ring -->
          <circle
            cx="64"
            cy="64"
            r="26"
            fill="rgba(12, 30, 35, 0.88)"
            stroke="#f6d388"
            stroke-width="1.6"
          />
          <circle
            cx="64"
            cy="64"
            r="21"
            fill="rgba(150, 38, 48, 0.34)"
            stroke="rgba(70, 217, 236, 0.72)"
            stroke-width="1.2"
          />
        </g>

        <!-- Central luminous cerulean compass jewel -->
        <g class="settings-core">
          <path
            d="M64 47 C66 57, 71 62, 81 64 C71 66, 66 71, 64 81 C62 71, 57 66, 47 64 C57 62, 62 57, 64 47 Z"
            fill="url(#kfSetCerulean)"
            stroke="#fff0c2"
            stroke-width="1.3"
            stroke-linejoin="round"
          />
          <circle cx="64" cy="64" r="5.2" fill="#fff4d4" stroke="#962630" stroke-width="1.2" />
        </g>
      </g>

      <!-- Bottom jewel finial mirroring top-right capture finial -->
      <circle
        cx="64"
        cy="120.5"
        r="2.8"
        fill="#46d9ec"
        stroke="#f6d388"
        stroke-width="1.2"
      />
    </svg>
  </button>
</div>

<!-- Bottom-Right Unified Art Nouveau Botanical Spandrel + Chronicle / Open Tasks Medallion -->
<div
  class="kf-corner-cartouche br"
  class:is-active={chronicleOpen}
  class:is-disabled={!hasActiveBoard}
  class:is-pulsing={chroniclePulse}
>
  <svg class="corner-spandrel" viewBox="0 0 112 96" aria-hidden="true">
    <defs>
      <radialGradient id="kfSpandrelFanBR" cx="14%" cy="14%" r="86%">
        <stop offset="0%" stop-color="rgba(16, 48, 54, 0.72)" />
        <stop offset="48%" stop-color="rgba(150, 38, 48, 0.24)" />
        <stop offset="100%" stop-color="rgba(7, 20, 24, 0)" />
      </radialGradient>
      <linearGradient id="kfSpandrelGoldBR" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#fff0c2" />
        <stop offset="48%" stop-color="#e2ab50" />
        <stop offset="100%" stop-color="#b88435" />
      </linearGradient>
    </defs>
    <!-- Horizontally & vertically mirrored from top-left spandrel -->
    <g transform="translate(112 96) scale(-1 -1)">
      <path
        class="spandrel-glass"
        d="M2 2 L106 2 C64 6, 46 20, 42 40 C20 46, 6 64, 2 92 Z"
        fill="url(#kfSpandrelFanBR)"
      />
      <path
        class="spandrel-arch"
        d="M2 92 C2 24, 22 2, 108 2"
        fill="none"
        stroke="url(#kfSpandrelGoldBR)"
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
    class="corner-medallion-btn chronicle-medallion-btn"
    class:is-active={chronicleOpen}
    disabled={!hasActiveBoard}
    style="--wails-draggable: no-drag"
    aria-pressed={chronicleOpen}
    title={hasActiveBoard
      ? chronicleOpen
        ? 'Return to Open Tasks (⌘L)'
        : `Open Conservatory Chronicle — ${doneCount} landed (⌘L)`
      : 'Open a project to view Chronicle (⌘L)'}
    onclick={handleChronicleClick}
  >
    <span class="corner-ribbon chronicle-ribbon">
      {#if chronicleOpen}
        <span>TASKS</span>
      {:else}
        <span>CHRONICLE</span>
        {#if hasActiveBoard && doneCount > 0}
          <span class="ribbon-count" aria-label="{doneCount} completed">{doneCount}</span>
        {/if}
      {/if}
      <span class="ribbon-kbd" aria-hidden="true">⌘L</span>
    </span>
    <svg
      class="corner-medallion-svg"
      viewBox="0 0 128 128"
      aria-hidden="true"
      data-tick={chronicleFlipTick}
    >
      <defs>
        <radialGradient id="kfChrBg" cx="50%" cy="40%" r="70%">
          <stop offset="0%" stop-color="#1a5864" />
          <stop offset="56%" stop-color="#0b2730" />
          <stop offset="100%" stop-color="#051115" />
        </radialGradient>
        <radialGradient id="kfChrAura" cx="52%" cy="48%" r="48%">
          <stop offset="0%" stop-color="#c83e47" stop-opacity="0.34" />
          <stop offset="48%" stop-color="#f6d388" stop-opacity="0.2" />
          <stop offset="100%" stop-color="#46d9ec" stop-opacity="0" />
        </radialGradient>
        <linearGradient id="kfChrGold" x1="12%" y1="0%" x2="88%" y2="100%">
          <stop offset="0%" stop-color="#fff0c2" />
          <stop offset="44%" stop-color="#e2ab50" />
          <stop offset="100%" stop-color="#8c6122" />
        </linearGradient>
        <linearGradient id="kfChrCrimson" x1="10%" y1="0%" x2="90%" y2="100%">
          <stop offset="0%" stop-color="#ff9b85" />
          <stop offset="48%" stop-color="#c83e47" />
          <stop offset="100%" stop-color="#781922" />
        </linearGradient>
        <linearGradient id="kfChrCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#bdfaff" />
          <stop offset="48%" stop-color="#46d9ec" />
          <stop offset="100%" stop-color="#148698" />
        </linearGradient>
        <clipPath id="kfChrClip">
          <circle cx="64" cy="64" r="53" />
        </clipPath>
      </defs>

      <!-- Outer gilded stained-glass bezel -->
      <circle
        cx="64"
        cy="64"
        r="56.5"
        fill="url(#kfChrBg)"
        stroke="url(#kfChrGold)"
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

      <g clip-path="url(#kfChrClip)">
        <circle cx="64" cy="64" r="50" fill="url(#kfChrAura)" />

        <!-- Orbital conservatory ring -->
        <circle
          class="chronicle-orbit"
          cx="64"
          cy="64"
          r="40"
          fill="none"
          stroke="#f6d388"
          stroke-width="1.2"
          stroke-dasharray="4 5"
          opacity="0.6"
        />

        <!-- Sweeping Conservatory vine stem -->
        <path
          d="M22 92 C40 84, 52 96, 68 88 C84 80, 96 86, 108 78"
          fill="none"
          stroke="#46d9ec"
          stroke-width="1.8"
          stroke-linecap="round"
          opacity="0.52"
        />

        <!-- Mucha Crescent Moon cradling the Chronicle blossom -->
        <g class="chronicle-emblem">
          <path
            class="chronicle-moon"
            d="M74 26 A36 36 0 1 0 74 102 A27 27 0 1 1 74 26 Z"
            fill="url(#kfChrGold)"
            stroke="#fff0c2"
            stroke-width="1.4"
            stroke-linejoin="round"
          />

          <!-- Conservatory 5-petal stained-glass blossom -->
          <g class="chronicle-blossom">
            <path
              d="M76 42 C82 48, 82 56, 76 62 C70 56, 70 48, 76 42 Z"
              fill="url(#kfChrCrimson)"
              stroke="#fff0c2"
              stroke-width="1.1"
            />
            <path
              d="M94 56 C88 62, 80 62, 76 62 C80 56, 88 52, 94 56 Z"
              fill="url(#kfChrCerulean)"
              stroke="#fff0c2"
              stroke-width="1.1"
            />
            <path
              d="M89 77 C81 74, 77 68, 76 62 C82 65, 89 70, 89 77 Z"
              fill="url(#kfChrCrimson)"
              stroke="#fff0c2"
              stroke-width="1.1"
            />
            <path
              d="M65 78 C68 71, 72 66, 76 62 C75 69, 71 75, 65 78 Z"
              fill="url(#kfChrCerulean)"
              stroke="#fff0c2"
              stroke-width="1.1"
            />
            <path
              d="M58 56 C65 53, 71 56, 76 62 C69 63, 62 61, 58 56 Z"
              fill="url(#kfChrCrimson)"
              stroke="#fff0c2"
              stroke-width="1.1"
            />
            <circle cx="76" cy="62" r="5" fill="#fff4d4" stroke="#e2ab50" stroke-width="1.3" />
            <circle cx="76" cy="62" r="2.2" fill="#46d9ec" />
          </g>

          <!-- Delicate starlight accents -->
          <circle cx="88" cy="36" r="2.1" fill="#fff0c2" />
          <circle cx="96" cy="86" r="1.8" fill="#46d9ec" />
        </g>
      </g>

      <!-- Bottom jewel finial -->
      <circle
        cx="64"
        cy="120.5"
        r="2.8"
        fill="#46d9ec"
        stroke="#f6d388"
        stroke-width="1.2"
      />
    </svg>
  </button>
</div>

<style>
  /* Twin Mirrored Bottom-Corner Art Nouveau Cartouches */
  .kf-corner-cartouche {
    position: absolute;
    bottom: 2px;
    width: 112px;
    height: 96px;
    z-index: 25;
    pointer-events: none;
    filter: drop-shadow(0 2px 6px rgba(0, 0, 0, 0.62));
  }

  .kf-corner-cartouche.bl {
    left: 2px;
  }

  .kf-corner-cartouche.br {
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

  .kf-corner-cartouche:has(.corner-medallion-btn:not(:disabled):hover) .corner-spandrel,
  .kf-corner-cartouche.is-active .corner-spandrel {
    filter: drop-shadow(0 0 8px rgba(70, 217, 236, 0.34));
  }

  .kf-corner-cartouche:has(.corner-medallion-btn:not(:disabled):hover) .socket-halo,
  .kf-corner-cartouche.is-active .socket-halo {
    stroke: rgba(70, 217, 236, 0.88);
  }

  .kf-corner-cartouche.is-disabled .corner-medallion-btn {
    opacity: 0.48;
    cursor: default;
  }

  /* Interactive medallion button nestled directly inside the bottom corner spandrel */
  .corner-medallion-btn {
    position: absolute;
    bottom: 14px;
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
      filter 180ms ease,
      opacity 180ms ease;
  }

  .kf-corner-cartouche.bl .corner-medallion-btn {
    left: 44px;
    transform: translateX(-50%);
  }

  .kf-corner-cartouche.br .corner-medallion-btn {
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

  .corner-medallion-btn:not(:disabled):hover .corner-medallion-svg {
    transform: scale(1.05);
    filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.72))
      drop-shadow(0 0 12px rgba(246, 211, 136, 0.44));
  }

  .chronicle-medallion-btn:not(:disabled):hover .corner-medallion-svg,
  .corner-medallion-btn.is-active .corner-medallion-svg {
    filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.72))
      drop-shadow(0 0 14px rgba(70, 217, 236, 0.56));
  }

  .kf-corner-cartouche.bl .corner-medallion-btn:not(:disabled):active {
    transform: translateX(-50%) scale(0.96);
  }

  .kf-corner-cartouche.br .corner-medallion-btn:not(:disabled):active {
    transform: translateX(50%) scale(0.96);
  }

  .corner-medallion-btn:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 3px;
  }

  /* Bottom-Left Settings Astrolabe Animations */
  .settings-gear {
    transform-origin: 64px 64px;
    transition: transform 420ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .settings-outer-ring {
    transform-origin: 64px 64px;
    transition: transform 520ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .settings-core {
    transform-origin: 64px 64px;
    transition: transform 320ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .settings-medallion-btn:hover .settings-gear {
    transform: rotate(45deg) scale(1.04);
  }

  .settings-medallion-btn:hover .settings-outer-ring {
    transform: rotate(-30deg);
  }

  .settings-medallion-btn:hover .settings-core {
    transform: scale(1.12);
  }

  .settings-medallion-btn.is-active .settings-gear {
    transform: rotate(90deg) scale(1.05);
  }

  .settings-medallion-btn.is-active .settings-outer-ring {
    transform: rotate(-60deg);
  }

  /* Bottom-Right Chronicle Moon & Blossom Animations */
  .chronicle-emblem {
    transform-origin: 64px 64px;
    transition: transform 380ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .chronicle-blossom {
    transform-origin: 76px 62px;
    transition: transform 340ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  .chronicle-orbit {
    transform-origin: 64px 64px;
    transition:
      transform 480ms cubic-bezier(0.22, 1, 0.36, 1),
      stroke 220ms ease;
  }

  .chronicle-medallion-btn:not(:disabled):hover .chronicle-emblem {
    transform: rotate(-10deg) scale(1.05);
  }

  .chronicle-medallion-btn:not(:disabled):hover .chronicle-blossom {
    transform: rotate(18deg) scale(1.12);
  }

  .chronicle-medallion-btn:not(:disabled):hover .chronicle-orbit {
    transform: rotate(28deg);
    stroke: #46d9ec;
  }

  .chronicle-medallion-btn.is-active .chronicle-emblem {
    transform: rotate(180deg) scale(1.04);
  }

  .chronicle-medallion-btn.is-active .chronicle-orbit {
    stroke: #46d9ec;
  }

  /* Bloom pulse when a task lands in the Chronicle */
  .kf-corner-cartouche.br.is-pulsing .corner-medallion-svg {
    animation: kfChronicleCornerPulse 620ms cubic-bezier(0.22, 1, 0.36, 1);
  }

  @keyframes kfChronicleCornerPulse {
    0% {
      transform: scale(1);
      filter: drop-shadow(0 3px 8px rgba(0, 0, 0, 0.65));
    }
    35% {
      transform: scale(1.16);
      filter: drop-shadow(0 0 18px rgba(70, 217, 236, 0.85))
        drop-shadow(0 0 10px rgba(246, 211, 136, 0.72));
    }
    100% {
      transform: scale(1);
      filter: drop-shadow(0 3px 8px rgba(0, 0, 0, 0.65));
    }
  }

  /* Sculpted gilded Art Nouveau scroll nameplate tucked into the medallion's upper rim */
  .corner-ribbon {
    position: relative;
    z-index: 2;
    margin-bottom: -7px;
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

  .corner-medallion-btn:not(:disabled):hover .corner-ribbon {
    border-color: var(--kf-ochre);
    color: #fff6df;
    box-shadow:
      0 2px 10px rgba(220, 162, 72, 0.35),
      inset 0 1px 0 rgba(255, 240, 194, 0.5);
  }

  .corner-medallion-btn.is-active .corner-ribbon,
  .chronicle-medallion-btn:not(:disabled):hover .chronicle-ribbon {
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

  .chronicle-ribbon {
    border-color: rgba(70, 217, 236, 0.62);
    color: #c8f6fc;
  }

  .ribbon-count {
    font-family: var(--font-mono);
    font-size: 7.5px;
    letter-spacing: 0;
    padding: 0 4px;
    border-radius: 999px;
    background: rgba(150, 38, 48, 0.72);
    border: 1px solid rgba(246, 211, 136, 0.55);
    color: #fff2cf;
  }

  .ribbon-kbd {
    font-family: var(--font-mono);
    font-size: 7.5px;
    letter-spacing: 0;
    color: var(--kf-ochre);
    opacity: 0.88;
  }
</style>
