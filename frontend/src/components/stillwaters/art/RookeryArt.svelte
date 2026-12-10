<script lang="ts">
  import TriptychShell from '../TriptychShell.svelte';

  interface Props {
    uid: string;
    interactive?: boolean;
  }

  let { uid, interactive = true }: Props = $props();
</script>

<TriptychShell
  {uid}
  {interactive}
  accentColor="#f59e0b"
  sideJewelColor="#d97706"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a rookery perched across a twilight cathedral belfry arch with glowing amber lanterns"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="46%" r="68%">
      <stop offset="0%" stop-color="#b45309" />
      <stop offset="38%" stop-color="#3b264d" />
      <stop offset="78%" stop-color="#19162e" />
      <stop offset="100%" stop-color="#0a0914" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#2c1f42" />
      <stop offset="52%" stop-color="#6b3414" />
      <stop offset="100%" stop-color="#120d1a" />
    </linearGradient>
    <radialGradient id="sw-{uid}-lantern" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="#fef3c7" stop-opacity="0.95" />
      <stop offset="45%" stop-color="#f59e0b" stop-opacity="0.55" />
      <stop offset="100%" stop-color="#b45309" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-stone" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#312945" />
      <stop offset="100%" stop-color="#120f1e" />
    </linearGradient>
    <linearGradient id="sw-{uid}-rook" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#475569" />
      <stop offset="45%" stop-color="#1e293b" />
      <stop offset="100%" stop-color="#090d16" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Gothic turret silhouette & glowing stained-glass window -->
    <path d="M18 258 L18 164 L40 132 L62 164 L62 258 Z" fill="url(#sw-{uid}-stone)" stroke="#e5ae52" stroke-width="1.1" />
    <path d="M33 196 L33 176 C33 168, 47 168, 47 176 L47 196 Z" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 4.8s;" />
    <!-- Perched sentry rook -->
    <g transform="translate(46, 114) scale(0.72)">
      <path d="M10 26 C12 16, 22 14, 28 20 C24 28, 16 32, 6 34 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.3" />
      <circle cx="24" cy="16" r="5" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.2" />
      <path d="M28 15 L37 17 L28 19 Z" fill="#e5ae52" />
    </g>
    <!-- Drifting autumn leaf -->
    <path d="M72 104 C78 98, 84 102, 82 110 C76 112, 70 108, 72 104 Z" fill="#ea580c" stroke="#f6d388" stroke-width="0.8" class="anim-drift-down" style="--dur: 5.8s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <path d="M442 258 L442 164 L420 132 L398 164 L398 258 Z" fill="url(#sw-{uid}-stone)" stroke="#e5ae52" stroke-width="1.1" />
    <path d="M413 196 L413 176 C413 168, 427 168, 427 176 L427 196 Z" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.3s; --delay: 1s;" />
    <g transform="translate(384, 114) scale(-0.72, 0.72) translate(-40, 0)">
      <path d="M10 26 C12 16, 22 14, 28 20 C24 28, 16 32, 6 34 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.3" />
      <circle cx="24" cy="16" r="5" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.2" />
      <path d="M28 15 L37 17 L28 19 Z" fill="#e5ae52" />
    </g>
    <path d="M380 112 C386 106, 392 110, 390 118 C384 120, 378 116, 380 112 Z" fill="#d97706" stroke="#f6d388" stroke-width="0.8" class="anim-drift-down" style="--dur: 6.4s; --delay: 1.8s;" />
  {/snippet}

  {#snippet centerLancet()}
    <!-- Twilight rose-window halo -->
    <circle cx="230" cy="134" r="96" fill="url(#sw-{uid}-lantern)" opacity="0.58" />
    <circle cx="230" cy="116" r="64" fill="none" stroke="#f6d388" stroke-width="1.2" opacity="0.52" />
    <circle cx="230" cy="116" r="76" fill="none" stroke="#f59e0b" stroke-width="1" stroke-dasharray="4 5" opacity="0.45" class="anim-halo-spin" />

    <!-- Radiating stained-glass twilight rays -->
    <g stroke="#e5ae52" stroke-width="1" opacity="0.38">
      <path d="M230 116 L230 18 M230 116 L168 32 M230 116 L292 32 M230 116 L124 72 M230 116 L336 72" />
    </g>

    <!-- Cathedral Belfry Stone Arch & Hanging Amber Lantern -->
    <path d="M106 258 L106 186 L156 186 L156 142 C156 96, 190 74, 230 74 C270 74, 304 96, 304 142 L304 186 L354 186 L354 258 Z" fill="url(#sw-{uid}-stone)" stroke="#e5ae52" stroke-width="1.6" />
    <path d="M170 258 L170 148 C170 110, 198 90, 230 90 C262 90, 290 110, 290 148 L290 258 Z" fill="url(#sw-{uid}-sky)" stroke="#f6d388" stroke-width="1.4" />
    <!-- Glowing hanging lantern -->
    <g class="anim-float" style="--dur: 4.8s;">
      <line x1="230" y1="90" x2="230" y2="128" stroke="#f6d388" stroke-width="1.4" />
      <circle cx="230" cy="144" r="34" fill="url(#sw-{uid}-lantern)" class="anim-glass-pulse" style="--dur: 3.8s;" />
      <path d="M222 132 L238 132 L242 152 L230 160 L218 152 Z" fill="#fef3c7" stroke="#e5ae52" stroke-width="1.4" />
      <path d="M230 132 L230 160 M219 144 L241 144" stroke="#b45309" stroke-width="0.9" />
    </g>

    <!-- Stone Balustrade & Colony of Three Rooks -->
    <rect x="106" y="218" width="248" height="40" fill="#120f1e" stroke="#e5ae52" stroke-width="1.3" />
    <g stroke="#e5ae52" stroke-width="1" opacity="0.5">
      <path d="M140 218 L140 258 M185 218 L185 258 M230 218 L230 258 M275 218 L275 258 M320 218 L320 258" />
    </g>

    <g class="sw-subject-attention">
      <!-- Left perched rook -->
      <g transform="translate(148, 172)">
        <path d="M24 38 L22 46 M28 38 L30 46" stroke="#f6d388" stroke-width="1.6" />
        <path d="M14 34 L2 46 C10 46, 16 42, 22 36 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.2" />
        <path d="M22 16 C32 18, 36 28, 32 38 C26 42, 16 40, 14 32 C14 24, 18 18, 22 16 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.4" />
        <circle cx="29" cy="14" r="6.5" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.3" />
        <path d="M35 12 L46 15 L34 17 Z" fill="#cbd5e1" stroke="#f6d388" stroke-width="1" />
        <circle cx="31" cy="13" r="1.4" fill="#fef3c7" />
      </g>
      <!-- Right perched rook (facing inward toward lantern) -->
      <g transform="translate(312, 172) scale(-1, 1)">
        <path d="M24 38 L22 46 M28 38 L30 46" stroke="#f6d388" stroke-width="1.6" />
        <path d="M14 34 L2 46 C10 46, 16 42, 22 36 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.2" />
        <path d="M22 16 C32 18, 36 28, 32 38 C26 42, 16 40, 14 32 C14 24, 18 18, 22 16 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.4" />
        <circle cx="29" cy="14" r="6.5" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.3" />
        <path d="M35 12 L46 15 L34 17 Z" fill="#cbd5e1" stroke="#f6d388" stroke-width="1" />
        <circle cx="31" cy="13" r="1.4" fill="#fef3c7" />
      </g>
      <!-- Soaring rook in upper arch -->
      <g class="anim-hover" style="--dur: 4.2s;">
        <path d="M230 62 C214 48, 194 46, 178 56 C194 56, 210 62, 224 70 L230 76 L236 70 C250 62, 266 56, 282 56 C266 46, 246 48, 230 62 Z" fill="url(#sw-{uid}-rook)" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
      </g>
    </g>

    <!-- Warm twilight embers & stars -->
    <g pointer-events="none">
      <circle cx="204" cy="166" r="1.8" fill="#fef3c7" class="anim-firefly" style="--dur: 4.6s;" />
      <circle cx="256" cy="172" r="1.6" fill="#fbbf24" class="anim-firefly" style="--dur: 5.4s; --delay: 1.3s;" />
      <g class="anim-sparkle" style="--dur: 3.4s;">
        <path d="M148 92 L149.8 97 L155 98.8 L149.8 100.6 L148 105.6 L146.2 100.6 L141 98.8 L146.2 97 Z" fill="#fef3c7" />
      </g>
      <g class="anim-sparkle" style="--dur: 4s; --delay: 1.5s;">
        <path d="M312 92 L313.8 97 L319 98.8 L313.8 100.6 L312 105.6 L310.2 100.6 L305 98.8 L310.2 97 Z" fill="#fbbf24" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
