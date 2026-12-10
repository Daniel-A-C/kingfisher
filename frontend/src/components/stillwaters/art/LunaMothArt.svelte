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
  accentColor="#a7f3d0"
  sideJewelColor="#818cf8"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a luminous celadon luna moth suspended in a night-blooming jasmine arch"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="42%" r="66%">
      <stop offset="0%" stop-color="#223e54" />
      <stop offset="52%" stop-color="#111d36" />
      <stop offset="100%" stop-color="#070a17" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#2a2859" />
      <stop offset="50%" stop-color="#12283d" />
      <stop offset="100%" stop-color="#070b18" />
    </linearGradient>
    <radialGradient id="sw-{uid}-glow" cx="50%" cy="46%" r="44%">
      <stop offset="0%" stop-color="#d1fae5" stop-opacity="0.46" />
      <stop offset="52%" stop-color="#6ee7b7" stop-opacity="0.2" />
      <stop offset="100%" stop-color="#111d36" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-celadon" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#ecfdf5" />
      <stop offset="45%" stop-color="#6ee7b7" />
      <stop offset="100%" stop-color="#0d9488" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Night-blooming jasmine vine -->
    <g class="anim-reed" style="--dur: 6s;">
      <path d="M36 258 C42 204, 34 156, 56 98" fill="none" stroke="#6ee7b7" stroke-width="1.8" />
      <circle cx="56" cy="98" r="6" fill="#ecfdf5" stroke="#f6d388" stroke-width="1" />
      <circle cx="56" cy="98" r="2.2" fill="#fde047" />
      <circle cx="44" cy="156" r="5" fill="#d1fae5" stroke="#f6d388" stroke-width="0.9" />
      <circle cx="66" cy="206" r="5.5" fill="#ecfdf5" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="72" cy="128" r="1.8" fill="#a7f3d0" class="anim-firefly" style="--dur: 4.8s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--dur: 6.4s; --delay: 1.3s;">
      <path d="M424 258 C418 204, 426 156, 404 98" fill="none" stroke="#6ee7b7" stroke-width="1.8" />
      <circle cx="404" cy="98" r="6" fill="#ecfdf5" stroke="#f6d388" stroke-width="1" />
      <circle cx="404" cy="98" r="2.2" fill="#fde047" />
      <circle cx="416" cy="156" r="5" fill="#d1fae5" stroke="#f6d388" stroke-width="0.9" />
      <circle cx="394" cy="206" r="5.5" fill="#ecfdf5" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="388" cy="128" r="1.8" fill="#a7f3d0" class="anim-firefly" style="--dur: 5.2s; --delay: 1s;" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="134" r="114" fill="url(#sw-{uid}-glow)" />
    <circle cx="230" cy="134" r="68" fill="none" stroke="#f6d388" stroke-width="1.2" opacity="0.5" />
    <circle cx="230" cy="134" r="78" fill="none" stroke="#a7f3d0" stroke-width="1" stroke-dasharray="2 6" opacity="0.46" class="anim-halo-spin" />

    <!-- Crescent moon above moth -->
    <path d="M238 42 A18 18 0 1 0 238 74 A13 13 0 1 1 238 42 Z" fill="#fef9c3" stroke="#e5ae52" stroke-width="1" />

    <!-- Luminous Luna Moth -->
    <g class="anim-hover" style="--dur: 4.4s;">
      <g class="sw-subject-attention anim-wing-breathe" style="--dur: 4.2s;">
        <!-- Forewings -->
        <path d="M226 122 C194 86, 146 74, 124 94 C136 126, 166 144, 224 142 Z" fill="url(#sw-{uid}-celadon)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <path d="M234 122 C266 86, 314 74, 336 94 C324 126, 294 144, 236 142 Z" fill="url(#sw-{uid}-celadon)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <!-- Hindwings with long Art Nouveau streamer tails -->
        <path d="M224 144 C186 148, 164 176, 184 202 C192 214, 186 234, 178 244 C196 238, 206 218, 212 198 C220 184, 224 164, 226 150 Z" fill="url(#sw-{uid}-celadon)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M236 144 C274 148, 296 176, 276 202 C268 214, 274 234, 282 244 C264 238, 254 218, 248 198 C240 184, 236 164, 234 150 Z" fill="url(#sw-{uid}-celadon)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
        <!-- Glowing golden & violet eyespots -->
        <circle cx="172" cy="112" r="9" fill="#fef08a" stroke="#6366f1" stroke-width="2" />
        <circle cx="172" cy="112" r="4" fill="#312e81" />
        <circle cx="288" cy="112" r="9" fill="#fef08a" stroke="#6366f1" stroke-width="2" />
        <circle cx="288" cy="112" r="4" fill="#312e81" />
        <circle cx="196" cy="170" r="6" fill="#fef08a" stroke="#6366f1" stroke-width="1.5" />
        <circle cx="264" cy="170" r="6" fill="#fef08a" stroke="#6366f1" stroke-width="1.5" />
        <!-- Feathered antennae & ivory body -->
        <path d="M226 112 C218 98, 210 92, 204 94 M234 112 C242 98, 250 92, 256 94" fill="none" stroke="#f6d388" stroke-width="1.6" stroke-linecap="round" />
        <ellipse cx="230" cy="138" rx="7.5" ry="26" fill="#ecfdf5" stroke="#e5ae52" stroke-width="1.4" />
      </g>
    </g>

    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.1s;">
        <path d="M158 66 L159.8 71 L165 72.8 L159.8 74.6 L158 79.6 L156.2 74.6 L151 72.8 L156.2 71 Z" fill="#fef9c3" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.8s; --delay: 1.4s;">
        <path d="M302 66 L303.8 71 L309 72.8 L303.8 74.6 L302 79.6 L300.2 74.6 L295 72.8 L300.2 71 Z" fill="#a7f3d0" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
