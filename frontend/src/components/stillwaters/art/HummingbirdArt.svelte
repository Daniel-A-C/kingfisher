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
  accentColor="#34d399"
  sideJewelColor="#f43f5e"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of an emerald and ruby-throated hummingbird hovering beside crimson trumpet blossoms"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="38%" r="65%">
      <stop offset="0%" stop-color="#196b59" />
      <stop offset="48%" stop-color="#0b362e" />
      <stop offset="100%" stop-color="#051714" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#6b1d35" />
      <stop offset="38%" stop-color="#11463b" />
      <stop offset="100%" stop-color="#061915" />
    </linearGradient>
    <radialGradient id="sw-{uid}-halo" cx="48%" cy="44%" r="44%">
      <stop offset="0%" stop-color="#fef08a" stop-opacity="0.44" />
      <stop offset="52%" stop-color="#34d399" stop-opacity="0.2" />
      <stop offset="100%" stop-color="#064e3b" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-jade" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#6ee7b7" />
      <stop offset="50%" stop-color="#10b981" />
      <stop offset="100%" stop-color="#065f46" />
    </linearGradient>
    <linearGradient id="sw-{uid}-ruby" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fda4af" />
      <stop offset="45%" stop-color="#e11d48" />
      <stop offset="100%" stop-color="#881337" />
    </linearGradient>
    <linearGradient id="sw-{uid}-wing" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#a7f3d0" stop-opacity="0.88" />
      <stop offset="50%" stop-color="#14b8a6" stop-opacity="0.72" />
      <stop offset="100%" stop-color="#0f766e" stop-opacity="0.88" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Climbing trumpet vine & blossoms -->
    <g class="anim-reed" style="--delay: 0s;">
      <path d="M36 258 C32 204, 58 164, 46 106 C42 84, 54 68, 66 64" fill="none" stroke="#34d399" stroke-width="2" stroke-linecap="round" />
      <path d="M46 142 C60 130, 74 134, 82 146 C70 152, 56 150, 46 142 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1" />
      <path d="M44 196 C62 184, 78 188, 86 202 C72 208, 56 206, 44 196 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1" />
      <path d="M34 166 C24 156, 24 142, 34 136 C42 144, 42 158, 34 166 Z" fill="url(#sw-{uid}-jade)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="72" cy="128" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 4.4s;" />
    <circle cx="48" cy="220" r="1.7" fill="#6ee7b7" class="anim-firefly" style="--dur: 5.1s; --delay: 1.5s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--delay: 1.1s;">
      <path d="M424 258 C428 204, 402 164, 414 106 C418 84, 406 68, 394 64" fill="none" stroke="#34d399" stroke-width="2" stroke-linecap="round" />
      <path d="M414 142 C400 130, 386 134, 378 146 C390 152, 404 150, 414 142 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1" />
      <path d="M416 196 C398 184, 382 188, 374 202 C388 208, 404 206, 416 196 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1" />
      <path d="M426 166 C436 156, 436 142, 426 136 C418 144, 418 158, 426 166 Z" fill="url(#sw-{uid}-jade)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="388" cy="132" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 4.8s; --delay: 0.7s;" />
    <circle cx="412" cy="218" r="1.7" fill="#6ee7b7" class="anim-firefly" style="--dur: 4.3s; --delay: 2s;" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="222" cy="118" r="116" fill="url(#sw-{uid}-halo)" />
    <g stroke="#e5ae52" stroke-width="1" opacity="0.44">
      <path d="M222 118 L230 18 M222 118 L170 28 M222 118 L290 28 M222 118 L120 68 M222 118 L340 68 M222 118 L106 130 M222 118 L354 130" />
    </g>

    <!-- Upper jewel panes -->
    <g opacity="0.68">
      <path d="M230 18 C206 18, 186 24, 172 32 L192 64 C204 58, 218 56, 230 56 Z" fill="url(#sw-{uid}-jade)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.2s;" />
      <path d="M230 18 C254 18, 274 24, 288 32 L268 64 C256 58, 242 56, 230 56 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.8s; --delay: 1s;" />
    </g>

    <circle cx="222" cy="118" r="60" fill="none" stroke="#f6d388" stroke-width="1.2" opacity="0.5" />
    <circle cx="222" cy="118" r="72" fill="none" stroke="#6ee7b7" stroke-width="1" stroke-dasharray="2 5" opacity="0.46" class="anim-halo-spin" />

    <!-- Botanical conservatory lower foliage -->
    <path d="M106 258 L106 202 Q178 190, 230 206 Q290 220, 354 196 L354 258 Z" fill="#072821" stroke="#e5ae52" stroke-width="0.9" opacity="0.9" />

    <!-- Large Art Nouveau Crimson Trumpet Blossom (right side) -->
    <g class="anim-reed" style="--dur: 6.4s;">
      <path d="M354 238 C326 218, 314 184, 304 150" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="2.6" stroke-linecap="round" />
      <path d="M308 158 C294 148, 280 140, 266 142 C276 154, 288 168, 304 176 C318 182, 326 170, 322 158 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1.4" />
      <path d="M266 142 C272 130, 284 128, 296 138 C286 146, 276 146, 266 142 Z" fill="#fda4af" stroke="#f6d388" stroke-width="1" />
      <path d="M266 142 C270 156, 282 166, 294 166" fill="none" stroke="#fef08a" stroke-width="1.2" />
      <!-- Stamen golden filaments -->
      <path d="M276 144 L258 139 M278 148 L260 148" stroke="#fef08a" stroke-width="1.1" stroke-linecap="round" />
      <circle cx="258" cy="139" r="2" fill="#fff4d1" />
      <circle cx="260" cy="148" r="1.8" fill="#fff4d1" />
    </g>

    <!-- Hovering Hummingbird -->
    <g class="anim-hover" style="--dur: 2.8s;">
      <g class="sw-subject-attention">
        <!-- Rapid-flutter stained-glass wings (pivoted at shoulder base) -->
        <g class="anim-flutter" style="--dur: 0.22s; --origin: 94% 90%;">
          <path d="M196 124 C172 90, 146 72, 130 76 C138 98, 158 118, 188 132 Z" fill="url(#sw-{uid}-wing)" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
          <path d="M192 128 C164 106, 140 98, 126 106 C138 122, 162 132, 188 136 Z" fill="url(#sw-{uid}-wing)" stroke="#f6d388" stroke-width="1.2" opacity="0.82" />
        </g>
        <!-- Forked iridescent tail -->
        <path d="M188 146 L154 176 L168 178 L184 162 L176 184 L196 154 Z" fill="#065f46" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
        <!-- Sleek emerald body -->
        <path d="M188 146 C194 128, 206 116, 222 114 C232 114, 236 122, 230 132 C222 146, 204 154, 188 146 Z" fill="url(#sw-{uid}-jade)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
        <!-- Ruby gorget throat -->
        <path d="M218 118 C226 118, 232 124, 228 132 C222 136, 214 132, 214 124 Z" fill="url(#sw-{uid}-ruby)" stroke="#f6d388" stroke-width="1.1" />
        <!-- Long slender needle beak sipping nectar -->
        <path d="M234 118 L266 136 L232 122 Z" fill="#134e4a" stroke="#f6d388" stroke-width="1.2" stroke-linejoin="round" />
        <!-- Crown & bright eye -->
        <path d="M214 114 C218 106, 228 106, 235 114 C234 120, 226 122, 218 120 Z" fill="url(#sw-{uid}-jade)" stroke="#f6d388" stroke-width="1.4" />
        <circle cx="227" cy="114" r="2.6" fill="#051714" stroke="#f6d388" stroke-width="0.9" />
        <circle cx="227.8" cy="113.3" r="0.9" fill="#ffffff" />
      </g>
    </g>

    <!-- Nectar shimmer sparkles -->
    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 2.6s;">
        <path d="M256 118 L257.8 123 L263 124.8 L257.8 126.6 L256 131.6 L254.2 126.6 L249 124.8 L254.2 123 Z" fill="#fef08a" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.4s; --delay: 0.8s;">
        <path d="M160 144 L161.5 148.5 L166 150 L161.5 151.5 L160 156 L158.5 151.5 L154 150 L158.5 148.5 Z" fill="#6ee7b7" />
      </g>
      <circle cx="244" cy="178" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 4.5s;" />
      <circle cx="194" cy="196" r="1.8" fill="#fda4af" class="anim-firefly" style="--dur: 5.2s; --delay: 1.4s;" />
    </g>
  {/snippet}
</TriptychShell>
