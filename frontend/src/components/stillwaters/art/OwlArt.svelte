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
  accentColor="#fde047"
  sideJewelColor="#eab308"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a golden-eyed horned owl perched on a cedar bough before a luminous full moon"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="36%" r="66%">
      <stop offset="0%" stop-color="#1e3a5f" />
      <stop offset="50%" stop-color="#0f1d38" />
      <stop offset="100%" stop-color="#060b17" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#172c4d" />
      <stop offset="55%" stop-color="#0d1b30" />
      <stop offset="100%" stop-color="#050a14" />
    </linearGradient>
    <radialGradient id="sw-{uid}-moon" cx="50%" cy="42%" r="48%">
      <stop offset="0%" stop-color="#fef9c3" stop-opacity="0.95" />
      <stop offset="52%" stop-color="#fde047" stop-opacity="0.34" />
      <stop offset="100%" stop-color="#1e3a5f" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-plumage" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#d6b482" />
      <stop offset="50%" stop-color="#8c6239" />
      <stop offset="100%" stop-color="#3e2715" />
    </linearGradient>
    <linearGradient id="sw-{uid}-chest" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#fef3c7" />
      <stop offset="100%" stop-color="#b48652" />
    </linearGradient>
    <linearGradient id="sw-{uid}-pine" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#347a6c" />
      <stop offset="100%" stop-color="#0d2e29" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Nocturnal pine boughs -->
    <g class="anim-reed" style="--dur: 6.4s;">
      <path d="M18 258 L38 144 L56 258 Z" fill="url(#sw-{uid}-pine)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M46 258 L68 168 L90 258 Z" fill="#133d36" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <!-- Drifting nocturnal star-moth -->
    <g class="anim-firefly" style="--dur: 5.2s;">
      <path d="M56 122 C48 114, 44 122, 52 126 C46 130, 52 134, 56 126 C60 134, 66 130, 60 126 C68 122, 64 114, 56 122 Z" fill="#fef08a" stroke="#f6d388" stroke-width="0.7" />
    </g>
    <circle cx="42" cy="88" r="1.7" fill="#fef9c3" class="anim-sparkle" style="--dur: 3.4s;" />
    <circle cx="76" cy="106" r="1.4" fill="#93c5fd" class="anim-sparkle" style="--dur: 4.2s; --delay: 1.1s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--dur: 6.8s; --delay: 1.2s;">
      <path d="M442 258 L422 144 L404 258 Z" fill="url(#sw-{uid}-pine)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M414 258 L392 168 L370 258 Z" fill="#133d36" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <g class="anim-firefly" style="--dur: 5.6s; --delay: 1.4s;">
      <path d="M402 126 C394 118, 390 126, 398 130 C392 134, 398 138, 402 130 C406 138, 412 134, 406 130 C414 126, 410 118, 402 126 Z" fill="#fef08a" stroke="#f6d388" stroke-width="0.7" />
    </g>
    <circle cx="418" cy="88" r="1.7" fill="#fef9c3" class="anim-sparkle" style="--dur: 3.9s; --delay: 0.7s;" />
    <circle cx="384" cy="108" r="1.4" fill="#93c5fd" class="anim-sparkle" style="--dur: 4.6s; --delay: 1.9s;" />
  {/snippet}

  {#snippet centerLancet()}
    <!-- Luminous Full Moon & Halo -->
    <circle cx="230" cy="108" r="108" fill="url(#sw-{uid}-moon)" />
    <circle cx="230" cy="108" r="54" fill="#fef9c3" stroke="#e5ae52" stroke-width="1.5" opacity="0.88" />
    <circle cx="230" cy="108" r="66" fill="none" stroke="#f6d388" stroke-width="1.1" opacity="0.55" />
    <circle cx="230" cy="108" r="76" fill="none" stroke="#fde047" stroke-width="1" stroke-dasharray="3 6" opacity="0.48" class="anim-halo-spin" />

    <g stroke="#e5ae52" stroke-width="1" opacity="0.34">
      <path d="M230 108 L230 18 M230 108 L168 30 M230 108 L292 30 M230 108 L120 74 M230 108 L340 74" />
    </g>

    <!-- Distant moonlit pine canopy -->
    <path d="M106 258 L106 206 L138 184 L168 212 L202 192 L230 210 L258 192 L292 212 L322 184 L354 206 L354 258 Z" fill="url(#sw-{uid}-pine)" stroke="#e5ae52" stroke-width="1" opacity="0.92" />

    <!-- Cedar Bough & Perched Horned Owl -->
    <g class="anim-float" style="--dur: 6s;">
      <path d="M106 196 C158 184, 206 184, 254 188 C292 192, 326 198, 354 190" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="3.6" stroke-linecap="round" />

      <g class="sw-subject-attention">
        <!-- Talons gripping bough -->
        <path d="M218 182 L216 190 M222 182 L222 190 M238 182 L238 190 M242 182 L244 190" stroke="#f6d388" stroke-width="2" stroke-linecap="round" />
        <!-- Tail feathers below bough -->
        <path d="M218 188 L214 216 L230 222 L246 216 L242 188 Z" fill="url(#sw-{uid}-plumage)" stroke="#f6d388" stroke-width="1.3" />
        <!-- Wing cloaks flanking chest -->
        <path d="M204 118 C192 136, 192 164, 208 184 C216 176, 220 156, 218 128 Z" fill="url(#sw-{uid}-plumage)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M256 118 C268 136, 268 164, 252 184 C244 176, 240 156, 242 128 Z" fill="url(#sw-{uid}-plumage)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <!-- Scalloped feathered breast -->
        <path d="M208 120 C216 112, 244 112, 252 120 C256 146, 250 174, 230 186 C210 174, 204 146, 208 120 Z" fill="url(#sw-{uid}-chest)" stroke="#f6d388" stroke-width="1.6" />
        <!-- Feather chevrons -->
        <g fill="none" stroke="#8c6239" stroke-width="1.1" opacity="0.65">
          <path d="M216 138 Q223 144, 230 138 Q237 144, 244 138" />
          <path d="M214 152 Q222 158, 230 152 Q238 158, 246 152" />
          <path d="M218 166 Q224 171, 230 166 Q236 171, 242 166" />
        </g>
        <!-- Owl head & prominent ear tufts -->
        <path d="M204 106 L194 82 L216 94 C224 91, 236 91, 244 94 L266 82 L256 106 C258 118, 248 126, 230 126 C212 126, 202 118, 204 106 Z" fill="url(#sw-{uid}-plumage)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <!-- Facial discs -->
        <circle cx="218" cy="109" r="10.5" fill="#fef3c7" stroke="#e5ae52" stroke-width="1.2" opacity="0.92" />
        <circle cx="242" cy="109" r="10.5" fill="#fef3c7" stroke="#e5ae52" stroke-width="1.2" opacity="0.92" />
        <!-- Luminous golden eyes -->
        <circle cx="218" cy="109" r="6" fill="#f59e0b" stroke="#3e2715" stroke-width="1" />
        <circle cx="218" cy="109" r="3" fill="#060b17" />
        <circle cx="219.5" cy="107.5" r="1.2" fill="#ffffff" />
        <circle cx="242" cy="109" r="6" fill="#f59e0b" stroke="#3e2715" stroke-width="1" />
        <circle cx="242" cy="109" r="3" fill="#060b17" />
        <circle cx="243.5" cy="107.5" r="1.2" fill="#ffffff" />
        <!-- Curved golden beak -->
        <path d="M226 113 L234 113 L230 122 Z" fill="#f59e0b" stroke="#3e2715" stroke-width="1" />
      </g>
    </g>

    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.3s;">
        <path d="M150 76 L151.8 81 L157 82.8 L151.8 84.6 L150 89.6 L148.2 84.6 L143 82.8 L148.2 81 Z" fill="#fef9c3" />
      </g>
      <g class="anim-sparkle" style="--dur: 4.1s; --delay: 1.2s;">
        <path d="M310 78 L311.8 83 L317 84.8 L311.8 86.6 L310 91.6 L308.2 86.6 L303 84.8 L308.2 83 Z" fill="#fde047" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
