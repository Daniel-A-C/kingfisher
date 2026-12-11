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
    <linearGradient id="sw-{uid}-petal" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#f5e6ff" />
      <stop offset="48%" stop-color="#c4b5fd" />
      <stop offset="100%" stop-color="#6d28d9" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <!-- Leaded lancet mullions -->
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M18 104 L96 104 M18 186 L96 186 M57 52 L57 258" />
    </g>

    <!-- Upper apex jewel panes -->
    <g opacity="0.72">
      <path d="M57 52 C43 52, 26 68, 22 86 L57 86 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.4s;" />
      <path d="M57 52 C71 52, 88 68, 92 86 L57 86 Z" fill="#312e81" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 6s; --delay: 0.9s;" />
    </g>

    <!-- Waxing Moon Medallion Rosette -->
    <g>
      <circle cx="57" cy="106" r="19" fill="#171130" fill-opacity="0.78" stroke="#f6d388" stroke-width="1.15" />
      <circle cx="57" cy="106" r="24" fill="none" stroke="#c4b5fd" stroke-width="0.85" stroke-dasharray="2 4" opacity="0.55" class="anim-halo-spin" style="--dur: 42s;" />
      <!-- Waxing crescent moon -->
      <path d="M60 95 A11 11 0 1 1 60 117 A8.5 8.5 0 1 0 60 95 Z" fill="#f5e6c8" stroke="#e5ae52" stroke-width="0.9" opacity="0.9" />
      <circle cx="49" cy="102" r="1.4" fill="#fff4d1" class="anim-sparkle" style="--dur: 3.6s;" />
    </g>

    <!-- Misty nocturnal valley below horizon -->
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-{uid}-mist)" opacity="0.92" />
    <path d="M18 206 Q44 192, 68 202 Q84 208, 96 198 L96 258 L18 258 Z" fill="#161030" stroke="#e5ae52" stroke-width="0.85" opacity="0.75" />
    <line x1="18" y1="186" x2="96" y2="186" stroke="#c4b5fd" stroke-width="1.1" opacity="0.65" />
    <path d="M22 214 Q56 206, 92 216" fill="none" stroke="#a78bfa" stroke-width="1.05" opacity="0.48" class="anim-wave" />
    <path d="M24 236 Q58 242, 90 234" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.38" class="anim-wave-rev" />

    <!-- Art Nouveau Night-Blooming Moonflower & Foliage -->
    <g class="anim-reed" style="--dur: 6.2s; --delay: 0s;">
      <!-- Graceful gilded whiplash stem -->
      <path d="M30 258 C26 226, 42 198, 54 166 C58 156, 60 150, 62 144" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="2" stroke-linecap="round" />
      <!-- Sculpted stained-glass leaves -->
      <path d="M40 226 C26 216, 22 200, 32 190 C42 198, 46 212, 40 226 Z" fill="#4c1d95" stroke="#f6d388" stroke-width="0.95" stroke-linejoin="round" />
      <path d="M46 200 C60 192, 74 196, 82 208 C68 214, 54 210, 46 200 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" stroke-linejoin="round" />
      <path d="M52 174 C38 168, 32 156, 38 146 C48 152, 54 162, 52 174 Z" fill="#3b1d6b" stroke="#f6d388" stroke-width="0.9" stroke-linejoin="round" />
      <!-- Luminous Moonflower Chalice -->
      <path d="M60 152 C48 144, 48 130, 58 126 C64 134, 64 144, 60 152 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" />
      <path d="M62 152 C74 146, 80 134, 72 126 C66 134, 62 142, 62 152 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" />
      <path d="M61 154 C54 142, 56 128, 64 122 C70 130, 68 144, 61 154 Z" fill="url(#sw-{uid}-petal)" stroke="#fff4d1" stroke-width="1" />
      <circle cx="63" cy="136" r="2.2" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.7" />
    </g>

    <!-- Drifting raven feather with golden quill -->
    <g class="anim-drift-down" style="--dur: 6.6s; --delay: 0.4s;">
      <path d="M32 140 C38 128, 48 122, 54 124 C50 130, 48 134, 42 138 L44 134 C38 138, 34 140, 32 140 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="0.85" stroke-linejoin="round" />
      <path d="M30 142 L53 125" stroke="#f6d388" stroke-width="0.7" stroke-linecap="round" />
    </g>
    <circle cx="76" cy="166" r="1.7" fill="#c4b5fd" class="anim-firefly" style="--dur: 5.2s;" />
    <circle cx="38" cy="242" r="1.4" fill="#fff4d1" class="anim-firefly" style="--dur: 4.6s; --delay: 1.8s;" />
  {/snippet}

  {#snippet rightLancet()}
    <!-- Leaded lancet mullions -->
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M364 104 L442 104 M364 186 L442 186 M403 52 L403 258" />
    </g>

    <!-- Upper apex jewel panes -->
    <g opacity="0.72">
      <path d="M403 52 C417 52, 434 68, 438 86 L403 86 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.7s; --delay: 0.4s;" />
      <path d="M403 52 C389 52, 372 68, 368 86 L403 86 Z" fill="#312e81" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 6.2s; --delay: 1.2s;" />
    </g>

    <!-- Waning Moon Medallion Rosette -->
    <g>
      <circle cx="403" cy="106" r="19" fill="#171130" fill-opacity="0.78" stroke="#f6d388" stroke-width="1.15" />
      <circle cx="403" cy="106" r="24" fill="none" stroke="#c4b5fd" stroke-width="0.85" stroke-dasharray="2 4" opacity="0.55" class="anim-halo-spin-rev" style="--dur: 44s;" />
      <!-- Waning crescent moon -->
      <path d="M400 95 A11 11 0 1 0 400 117 A8.5 8.5 0 1 1 400 95 Z" fill="#f5e6c8" stroke="#e5ae52" stroke-width="0.9" opacity="0.9" />
      <circle cx="411" cy="102" r="1.4" fill="#fff4d1" class="anim-sparkle" style="--dur: 4s; --delay: 0.8s;" />
    </g>

    <!-- Misty nocturnal valley below horizon -->
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-{uid}-mist)" opacity="0.92" />
    <path d="M442 206 Q416 192, 392 202 Q376 208, 364 198 L364 258 L442 258 Z" fill="#161030" stroke="#e5ae52" stroke-width="0.85" opacity="0.75" />
    <line x1="364" y1="186" x2="442" y2="186" stroke="#c4b5fd" stroke-width="1.1" opacity="0.65" />
    <path d="M368 214 Q404 206, 438 216" fill="none" stroke="#a78bfa" stroke-width="1.05" opacity="0.48" class="anim-wave-rev" />
    <path d="M370 236 Q402 242, 436 234" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.38" class="anim-wave" />

    <!-- Art Nouveau Night-Blooming Moonflower & Foliage -->
    <g class="anim-reed" style="--dur: 6.5s; --delay: 1.3s;">
      <!-- Graceful gilded whiplash stem -->
      <path d="M430 258 C434 226, 418 198, 406 166 C402 156, 400 150, 398 144" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="2" stroke-linecap="round" />
      <!-- Sculpted stained-glass leaves -->
      <path d="M420 226 C434 216, 438 200, 428 190 C418 198, 414 212, 420 226 Z" fill="#4c1d95" stroke="#f6d388" stroke-width="0.95" stroke-linejoin="round" />
      <path d="M414 200 C400 192, 386 196, 378 208 C392 214, 406 210, 414 200 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" stroke-linejoin="round" />
      <path d="M408 174 C422 168, 428 156, 422 146 C412 152, 406 162, 408 174 Z" fill="#3b1d6b" stroke="#f6d388" stroke-width="0.9" stroke-linejoin="round" />
      <!-- Luminous Moonflower Chalice -->
      <path d="M400 152 C412 144, 412 130, 402 126 C396 134, 396 144, 400 152 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" />
      <path d="M398 152 C386 146, 380 134, 388 126 C394 134, 398 142, 398 152 Z" fill="url(#sw-{uid}-amethyst)" stroke="#f6d388" stroke-width="0.95" />
      <path d="M399 154 C406 142, 404 128, 396 122 C390 130, 392 144, 399 154 Z" fill="url(#sw-{uid}-petal)" stroke="#fff4d1" stroke-width="1" />
      <circle cx="397" cy="136" r="2.2" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.7" />
    </g>

    <!-- Drifting raven feather with golden quill -->
    <g class="anim-drift-down" style="--dur: 7s; --delay: 2.1s;">
      <path d="M428 140 C422 128, 412 122, 406 124 C410 130, 412 134, 418 138 L416 134 C422 138, 426 140, 428 140 Z" fill="url(#sw-{uid}-sheen)" stroke="#f6d388" stroke-width="0.85" stroke-linejoin="round" />
      <path d="M430 142 L407 125" stroke="#f6d388" stroke-width="0.7" stroke-linecap="round" />
    </g>
    <circle cx="384" cy="168" r="1.7" fill="#c4b5fd" class="anim-firefly" style="--dur: 4.8s; --delay: 1.5s;" />
    <circle cx="422" cy="240" r="1.4" fill="#fff4d1" class="anim-firefly" style="--dur: 5.4s; --delay: 0.6s;" />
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
