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
  accentColor="#f472b6"
  sideJewelColor="#e11d48"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau botanical haute-couture stained-glass triptych showing a gilded dress silhouette draped in flowing silk ribbons, blooming peonies, and climbing iris vines"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="38%" r="66%">
      <stop offset="0%" stop-color="#5b1f3b" />
      <stop offset="48%" stop-color="#281226" />
      <stop offset="100%" stop-color="#0f0712" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#6b2142" />
      <stop offset="45%" stop-color="#233834" />
      <stop offset="100%" stop-color="#0d1514" />
    </linearGradient>
    <radialGradient id="sw-{uid}-halo" cx="50%" cy="38%" r="44%">
      <stop offset="0%" stop-color="#fce7f3" stop-opacity="0.46" />
      <stop offset="48%" stop-color="#f472b6" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#831843" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-silk" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fbcfe8" />
      <stop offset="45%" stop-color="#db2777" />
      <stop offset="100%" stop-color="#831843" />
    </linearGradient>
    <linearGradient id="sw-{uid}-champagne" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fff7ed" />
      <stop offset="50%" stop-color="#f5c67a" />
      <stop offset="100%" stop-color="#b4782c" />
    </linearGradient>
    <linearGradient id="sw-{uid}-emerald" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#6ee7b7" />
      <stop offset="100%" stop-color="#065f46" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Climbing botanical iris & silk ribbon -->
    <g class="anim-reed" style="--dur: 5.8s;">
      <path d="M40 258 C34 206, 62 162, 54 96" fill="none" stroke="#6ee7b7" stroke-width="2" stroke-linecap="round" />
      <path d="M54 96 C42 86, 40 72, 54 66 C68 72, 66 86, 54 96 Z" fill="url(#sw-{uid}-silk)" stroke="#fff4d1" stroke-width="1" />
      <path d="M54 96 C38 98, 34 112, 46 118 C54 112, 56 104, 54 96 Z" fill="#f9a8d4" stroke="#f6d388" stroke-width="0.9" />
      <path d="M54 96 C70 98, 74 112, 62 118 C54 112, 52 104, 54 96 Z" fill="#f9a8d4" stroke="#f6d388" stroke-width="0.9" />
      <path d="M44 190 C28 176, 28 158, 44 148 C54 162, 54 178, 44 190 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M56 226 C74 214, 78 196, 64 184 C54 198, 50 214, 56 226 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="72" cy="144" r="1.9" fill="#fbcfe8" class="anim-firefly" style="--dur: 4.8s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--dur: 6.1s; --delay: 1.2s;">
      <path d="M420 258 C426 206, 398 162, 406 96" fill="none" stroke="#6ee7b7" stroke-width="2" stroke-linecap="round" />
      <path d="M406 96 C394 86, 392 72, 406 66 C420 72, 418 86, 406 96 Z" fill="url(#sw-{uid}-silk)" stroke="#fff4d1" stroke-width="1" />
      <path d="M406 96 C390 98, 386 112, 398 118 C406 112, 408 104, 406 96 Z" fill="#f9a8d4" stroke="#f6d388" stroke-width="0.9" />
      <path d="M406 96 C422 98, 426 112, 414 118 C406 112, 404 104, 406 96 Z" fill="#f9a8d4" stroke="#f6d388" stroke-width="0.9" />
      <path d="M416 190 C432 176, 432 158, 416 148 C406 162, 406 178, 416 190 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M404 226 C386 214, 382 196, 396 184 C406 198, 410 214, 404 226 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="388" cy="144" r="1.9" fill="#fbcfe8" class="anim-firefly" style="--dur: 5.1s; --delay: 0.9s;" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="112" r="118" fill="url(#sw-{uid}-halo)" />
    <g stroke="#e5ae52" stroke-width="1" opacity="0.42">
      <path d="M230 112 L230 18 M230 112 L170 28 M230 112 L290 28 M230 112 L124 64 M230 112 L336 64" />
    </g>

    <!-- Upper jewel panes -->
    <g opacity="0.65">
      <path d="M230 18 C206 18, 186 24, 172 32 L192 64 C204 58, 218 56, 230 56 Z" fill="url(#sw-{uid}-silk)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.4s;" />
      <path d="M230 18 C254 18, 274 24, 288 32 L268 64 C256 58, 242 56, 230 56 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 6s; --delay: 1s;" />
    </g>

    <!-- Mucha Couture Halo -->
    <circle cx="230" cy="112" r="64" fill="none" stroke="#f6d388" stroke-width="1.3" opacity="0.58" />
    <circle cx="230" cy="112" r="74" fill="none" stroke="#f9a8d4" stroke-width="1" stroke-dasharray="3 5" opacity="0.48" class="anim-halo-spin" />

    <!-- Flowing Art Nouveau silk-thread filigree ribbons -->
    <path d="M110 156 C148 134, 186 168, 230 144 C274 120, 312 158, 350 134" fill="none" stroke="#f9a8d4" stroke-width="1.6" stroke-linecap="round" opacity="0.68" class="anim-wave" />
    <path d="M114 214 C162 192, 198 226, 246 202 C288 182, 322 212, 348 196" fill="none" stroke="#f6d388" stroke-width="1.3" stroke-linecap="round" opacity="0.58" class="anim-wave-rev" />

    <!-- Botanical Haute-Couture Gown & Gilded Mannequin -->
    <g class="anim-float" style="--dur: 5.8s;">
      <g class="sw-subject-attention">
        <!-- Gilded atelier finial & neck stand -->
        <circle cx="230" cy="64" r="5" fill="url(#sw-{uid}-champagne)" stroke="#fff4d1" stroke-width="1.1" />
        <path d="M230 69 L230 82" stroke="url(#sw-{uid}-gold)" stroke-width="2.4" />
        <path d="M214 86 Q230 78, 246 86" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="2" />

        <!-- Sculpted couture bodice -->
        <path d="M212 88 C210 104, 214 118, 220 130 L240 130 C246 118, 250 104, 248 88 C238 94, 222 94, 212 88 Z" fill="url(#sw-{uid}-champagne)" stroke="#fff4d1" stroke-width="1.4" stroke-linejoin="round" />
        <!-- Botanical corset vine embroidery -->
        <path d="M230 92 L230 130 M218 100 Q230 108, 242 100 M220 116 Q230 122, 240 116" fill="none" stroke="#be185d" stroke-width="1.1" opacity="0.78" />

        <!-- Sweeping petal-layered Art Nouveau ballgown skirt -->
        <path d="M220 130 C196 154, 168 194, 152 246 C182 254, 206 244, 230 250 C254 244, 278 254, 308 246 C292 194, 264 154, 240 130 Z" fill="url(#sw-{uid}-silk)" stroke="#f6d388" stroke-width="1.7" stroke-linejoin="round" />
        <!-- Draped inner champagne silk overlay -->
        <path d="M222 132 C210 166, 198 206, 188 246 C206 238, 220 242, 230 248 C240 242, 254 238, 272 246 C262 206, 250 166, 238 132 Z" fill="url(#sw-{uid}-champagne)" stroke="#f6d388" stroke-width="1.2" opacity="0.78" />
        <!-- Emerald botanical leaf peplum at waist -->
        <path d="M220 130 C206 138, 198 152, 204 162 C214 156, 222 146, 226 134 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="1" />
        <path d="M240 130 C254 138, 262 152, 256 162 C246 156, 238 146, 234 134 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="1" />
        <!-- Waist peony rosette -->
        <circle cx="230" cy="132" r="7" fill="#f43f5e" stroke="#fff4d1" stroke-width="1.2" />
        <circle cx="230" cy="132" r="3" fill="#fef08a" />

        <!-- Floating gilded couture needle & golden thread loop -->
        <path d="M266 96 L296 74" stroke="#fff4d1" stroke-width="1.8" stroke-linecap="round" />
        <circle cx="292" cy="77" r="2.2" fill="none" stroke="#f6d388" stroke-width="1" />
        <path d="M294 75 C312 66, 326 88, 304 106 C284 122, 264 114, 248 124" fill="none" stroke="#f6d388" stroke-width="1.1" stroke-dasharray="3 2" opacity="0.82" />
      </g>
    </g>

    <!-- Lower corner peony blooms -->
    <g stroke="#f6d388" stroke-width="1">
      <circle cx="132" cy="238" r="10" fill="url(#sw-{uid}-silk)" />
      <circle cx="132" cy="238" r="4.5" fill="#fbcfe8" />
      <circle cx="328" cy="238" r="10" fill="url(#sw-{uid}-silk)" />
      <circle cx="328" cy="238" r="4.5" fill="#fbcfe8" />
    </g>

    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.1s;">
        <path d="M174 88 L175.8 93 L181 94.8 L175.8 96.6 L174 101.6 L172.2 96.6 L167 94.8 L172.2 93 Z" fill="#fff4d1" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.9s; --delay: 1.1s;">
        <path d="M290 124 L291.8 129 L297 130.8 L291.8 132.6 L290 137.6 L288.2 132.6 L283 130.8 L288.2 129 Z" fill="#fbcfe8" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
