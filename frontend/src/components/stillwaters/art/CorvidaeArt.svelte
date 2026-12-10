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
  accentColor="#b794f6"
  sideJewelColor="#8b5cf6"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of an iridescent obsidian and violet raven perched on a gilded oak bough beneath a crescent moon"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="34%" r="68%">
      <stop offset="0%" stop-color="#3b2667" />
      <stop offset="48%" stop-color="#1b1438" />
      <stop offset="100%" stop-color="#090714" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#482569" />
      <stop offset="40%" stop-color="#1f1740" />
      <stop offset="100%" stop-color="#090714" />
    </linearGradient>
    <radialGradient id="sw-{uid}-moonHalo" cx="50%" cy="40%" r="46%">
      <stop offset="0%" stop-color="#f3e8ff" stop-opacity="0.46" />
      <stop offset="48%" stop-color="#9f7aea" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#3b2667" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-raven" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#5b4b8a" />
      <stop offset="45%" stop-color="#1f1b38" />
      <stop offset="100%" stop-color="#0a0914" />
    </linearGradient>
    <linearGradient id="sw-{uid}-sheen" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#c4b5fd" />
      <stop offset="50%" stop-color="#4c3d82" />
      <stop offset="100%" stop-color="#151226" />
    </linearGradient>
    <linearGradient id="sw-{uid}-amethyst" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#a78bfa" />
      <stop offset="100%" stop-color="#3b1d6b" />
    </linearGradient>
    <linearGradient id="sw-{uid}-mist" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#2b2152" />
      <stop offset="100%" stop-color="#0c0a1b" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-{uid}-mist)" opacity="0.9" />
    <line x1="18" y1="186" x2="96" y2="186" stroke="#c4b5fd" stroke-width="1.1" opacity="0.65" />
    <!-- Gnarled oak branch & nightshade berries -->
    <g class="anim-reed" style="--delay: 0s;">
      <path d="M24 258 C34 214, 42 162, 56 106 C62 84, 72 78, 82 88" fill="none" stroke="#e5ae52" stroke-width="2" stroke-linecap="round" />
      <path d="M44 162 C62 152, 74 146, 86 134" fill="none" stroke="#a78bfa" stroke-width="1.3" />
      <circle cx="80" cy="96" r="4.5" fill="url(#sw-{uid}-amethyst)" stroke="#fff4d1" stroke-width="0.9" />
      <circle cx="72" cy="108" r="3.4" fill="#7c3aed" stroke="#f6d388" stroke-width="0.8" />
      <circle cx="84" cy="136" r="3.8" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.8" />
    </g>
    <!-- Drifting raven feather -->
    <g class="anim-drift-down" style="--dur: 6.4s; --delay: 0.4s;">
      <path d="M42 126 C48 116, 56 114, 60 120 C56 128, 48 134, 42 126 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="0.8" />
    </g>
    <circle cx="44" cy="86" r="1.8" fill="#fff4d1" class="anim-sparkle" style="--dur: 3.8s;" />
    <circle cx="74" cy="170" r="1.6" fill="#c4b5fd" class="anim-firefly" style="--dur: 5.2s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-{uid}-mist)" opacity="0.9" />
    <line x1="364" y1="186" x2="442" y2="186" stroke="#c4b5fd" stroke-width="1.1" opacity="0.65" />
    <g class="anim-reed" style="--delay: 1.4s;">
      <path d="M436 258 C426 214, 418 162, 404 106 C398 84, 388 78, 378 88" fill="none" stroke="#e5ae52" stroke-width="2" stroke-linecap="round" />
      <path d="M416 162 C398 152, 386 146, 374 134" fill="none" stroke="#a78bfa" stroke-width="1.3" />
      <circle cx="380" cy="96" r="4.5" fill="url(#sw-{uid}-amethyst)" stroke="#fff4d1" stroke-width="0.9" />
      <circle cx="388" cy="108" r="3.4" fill="#7c3aed" stroke="#f6d388" stroke-width="0.8" />
      <circle cx="376" cy="136" r="3.8" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.8" />
    </g>
    <g class="anim-drift-down" style="--dur: 6.8s; --delay: 2.1s;">
      <path d="M418 134 C412 124, 404 122, 400 128 C404 136, 412 142, 418 134 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="0.8" />
    </g>
    <circle cx="416" cy="86" r="1.8" fill="#fff4d1" class="anim-sparkle" style="--dur: 4.1s; --delay: 0.9s;" />
    <circle cx="386" cy="172" r="1.6" fill="#c4b5fd" class="anim-firefly" style="--dur: 4.8s; --delay: 1.5s;" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="108" r="118" fill="url(#sw-{uid}-moonHalo)" />

    <!-- Radiating stained-glass starlight panes -->
    <g stroke="#e5ae52" stroke-width="1" opacity="0.42">
      <path d="M230 108 L230 16 M230 108 L168 28 M230 108 L292 28 M230 108 L122 64 M230 108 L338 64 M230 108 L106 122 M230 108 L354 122" />
    </g>

    <!-- Upper jewel panes -->
    <g opacity="0.65">
      <path d="M230 18 C206 18, 186 24, 170 32 L194 64 C206 58, 218 55, 230 55 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.5s;" />
      <path d="M230 18 C254 18, 274 24, 290 32 L266 64 C254 58, 242 55, 230 55 Z" fill="#312e81" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 6s; --delay: 1s;" />
    </g>

    <!-- Mucha Celestial Halo & Crescent Moon -->
    <circle cx="230" cy="108" r="64" fill="none" stroke="#f6d388" stroke-width="1.2" opacity="0.54" />
    <circle cx="230" cy="108" r="74" fill="none" stroke="#c4b5fd" stroke-width="1" stroke-dasharray="3 6" opacity="0.48" class="anim-halo-spin" />
    <path
      d="M254 58 A44 44 0 1 0 254 148 A34 34 0 1 1 254 58 Z"
      fill="#f5e6c8"
      stroke="#e5ae52"
      stroke-width="1.3"
      opacity="0.88"
    />

    <!-- Misty nocturnal valley below horizon -->
    <rect x="106" y="186" width="248" height="72" fill="url(#sw-{uid}-mist)" />
    <line x1="106" y1="186" x2="354" y2="186" stroke="#c4b5fd" stroke-width="1.2" opacity="0.65" />
    <path d="M112 208 Q170 198, 230 208 Q290 218, 348 206" fill="none" stroke="#a78bfa" stroke-width="1.2" opacity="0.45" class="anim-wave" />
    <path d="M118 232 Q180 240, 242 230 Q296 222, 344 234" fill="none" stroke="#f6d388" stroke-width="1" opacity="0.38" class="anim-wave-rev" />

    <!-- Gnarled Gilded Oak Bough & Perched Raven -->
    <g class="anim-float">
      <path d="M104 176 C152 164, 198 160, 246 168 C278 173, 308 184, 348 178" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="3.4" stroke-linecap="round" />
      <path d="M150 166 C138 178, 134 190, 144 196 C152 186, 156 176, 150 166 Z" fill="#4c1d95" stroke="#f6d388" stroke-width="0.9" />
      <path d="M294 174 C306 164, 318 164, 326 170 C316 176, 304 178, 294 174 Z" fill="#4c1d95" stroke="#f6d388" stroke-width="0.9" />

      <g class="sw-subject-attention">
        <!-- Claws gripping bough -->
        <path d="M222 158 L220 167 M228 158 L230 168" stroke="#f6d388" stroke-width="2" stroke-linecap="round" />
        <!-- Sweeping wedge tail -->
        <path d="M204 146 L162 184 C174 186, 190 180, 206 164 Z" fill="url(#sw-{uid}-raven)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <!-- Raven torso -->
        <path d="M222 104 C240 108, 250 122, 246 142 C242 156, 224 164, 206 156 C198 150, 200 132, 210 116 Z" fill="url(#sw-{uid}-raven)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <!-- Iridescent folded wing -->
        <path d="M220 112 C202 122, 186 140, 174 162 C192 160, 212 150, 228 136 C234 128, 232 116, 220 112 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M214 124 C202 132, 192 142, 184 152" fill="none" stroke="#c4b5fd" stroke-width="1.1" opacity="0.72" />
        <!-- Shaggy throat hackles -->
        <path d="M242 108 L250 114 L244 118 L251 124 L242 126" fill="none" stroke="#c4b5fd" stroke-width="1.1" stroke-linecap="round" opacity="0.75" />
        <!-- Regal head & heavy curved raven beak -->
        <path d="M218 106 C220 90, 234 82, 248 86 C256 89, 258 96, 254 104 C248 110, 234 112, 218 106 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <path d="M254 90 C266 90, 276 94, 282 100 C272 101, 262 100, 253 98 Z" fill="#1e1b2e" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
        <path d="M253 98 L276 101 L252 104 Z" fill="#0d0b18" stroke="#f6d388" stroke-width="1.2" stroke-linejoin="round" />
        <!-- Luminous golden eye -->
        <circle cx="244" cy="94" r="3.2" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.9" />
        <circle cx="244.8" cy="93.5" r="1.4" fill="#090714" />
        <circle cx="245.6" cy="92.8" r="0.6" fill="#ffffff" />
      </g>
    </g>

    <!-- Starlight sparkles -->
    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.1s;">
        <path d="M168 78 L170 84 L176 86 L170 88 L168 94 L166 88 L160 86 L166 84 Z" fill="#fff4d1" />
      </g>
      <g class="anim-sparkle" style="--dur: 4.3s; --delay: 1.2s;">
        <path d="M306 96 L308 101 L313 103 L308 105 L306 110 L304 105 L299 103 L304 101 Z" fill="#c4b5fd" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.7s; --delay: 2.1s;">
        <path d="M274 214 L275.5 218.5 L280 220 L275.5 221.5 L274 226 L272.5 221.5 L268 220 L272.5 218.5 Z" fill="#fff4d1" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
