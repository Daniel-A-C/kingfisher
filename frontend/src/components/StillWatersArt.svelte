<script lang="ts">
  import { onDestroy } from 'svelte';
  import { isElementReducedMotion } from '../lib/motion';

  interface ClickFx {
    id: number;
    x: number;
    y: number;
  }

  let svgEl: SVGSVGElement | undefined = $state();
  let clickEffects = $state<ClickFx[]>([]);
  let nextFxId = 1;
  const fxTimers = new Set<number>();

  onDestroy(() => {
    for (const id of fxTimers) {
      window.clearTimeout(id);
    }
    fxTimers.clear();
  });

  function handleArtClick(e: MouseEvent) {
    if (!svgEl || isElementReducedMotion(svgEl)) return;
    const ctm = svgEl.getScreenCTM();
    if (!ctm) return;

    const pt = svgEl.createSVGPoint();
    pt.x = e.clientX;
    pt.y = e.clientY;
    const svgPt = pt.matrixTransform(ctm.inverse());

    const id = nextFxId++;
    clickEffects = [...clickEffects, { id, x: svgPt.x, y: svgPt.y }];

    const timerId = window.setTimeout(() => {
      fxTimers.delete(timerId);
      clickEffects = clickEffects.filter((fx) => fx.id !== id);
    }, 1050);
    fxTimers.add(timerId);
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<svg
  bind:this={svgEl}
  class="still-waters-triptych"
  viewBox="0 0 460 278"
  xmlns="http://www.w3.org/2000/svg"
  role="img"
  aria-label="Ornate Art Nouveau stained-glass triptych showing the Kingfisher perched on a willow bough above still water, flanked by reed and water-lily lancets"
  onclick={handleArtClick}
>
  <defs>
    <linearGradient id="sw-gold" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fff4d1" />
      <stop offset="38%" stop-color="#e5ae52" />
      <stop offset="74%" stop-color="#9e6d24" />
      <stop offset="100%" stop-color="#f8d88e" />
    </linearGradient>
    <radialGradient id="sw-sky" cx="50%" cy="38%" r="65%">
      <stop offset="0%" stop-color="#226875" />
      <stop offset="45%" stop-color="#0f343e" />
      <stop offset="100%" stop-color="#061419" />
    </radialGradient>
    <linearGradient id="sw-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#5d1d29" />
      <stop offset="30%" stop-color="#174854" />
      <stop offset="68%" stop-color="#0b2833" />
      <stop offset="100%" stop-color="#051318" />
    </linearGradient>
    <radialGradient id="sw-halo" cx="50%" cy="42%" r="44%">
      <stop offset="0%" stop-color="#ffe7a8" stop-opacity="0.46" />
      <stop offset="48%" stop-color="#d87538" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#962630" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-water" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#145664" />
      <stop offset="50%" stop-color="#0a2e38" />
      <stop offset="100%" stop-color="#05161c" />
    </linearGradient>
    <linearGradient id="sw-cerulean" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#8cf8ff" />
      <stop offset="45%" stop-color="#22bfd0" />
      <stop offset="100%" stop-color="#0b5c6b" />
    </linearGradient>
    <linearGradient id="sw-tealMid" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#46d9ec" />
      <stop offset="55%" stop-color="#148698" />
      <stop offset="100%" stop-color="#083c48" />
    </linearGradient>
    <linearGradient id="sw-tealDeep" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#1b8c9e" />
      <stop offset="65%" stop-color="#0c4f5c" />
      <stop offset="100%" stop-color="#06252e" />
    </linearGradient>
    <linearGradient id="sw-copper" x1="15%" y1="0%" x2="80%" y2="100%">
      <stop offset="0%" stop-color="#ffd084" />
      <stop offset="42%" stop-color="#eb733a" />
      <stop offset="100%" stop-color="#9e381d" />
    </linearGradient>
    <linearGradient id="sw-crimson" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#d44a54" />
      <stop offset="100%" stop-color="#69141d" />
    </linearGradient>
    <linearGradient id="sw-emerald" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#5cd1a8" />
      <stop offset="100%" stop-color="#125240" />
    </linearGradient>
    <linearGradient id="sw-sunbeam" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#fff4d1" stop-opacity="0" />
      <stop offset="50%" stop-color="#fff4d1" stop-opacity="0.42" />
      <stop offset="100%" stop-color="#46d9ec" stop-opacity="0" />
    </linearGradient>

    <clipPath id="sw-leftClip">
      <path d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z" />
    </clipPath>
    <clipPath id="sw-centerClip">
      <path d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z" />
    </clipPath>
    <clipPath id="sw-rightClip">
      <path d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z" />
    </clipPath>
  </defs>

  <!-- ==================== LEFT LANCET PANEL ==================== -->
  <path d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z" fill="url(#sw-sideSky)" />
  <g clip-path="url(#sw-leftClip)">
    <!-- Leaded pane grid -->
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Still water matching central horizon -->
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-water)" opacity="0.92" />
    <line x1="18" y1="186" x2="96" y2="186" stroke="#8cf8ff" stroke-width="1.2" opacity="0.72" />
    <path d="M22 206 Q57 200, 92 208" fill="none" stroke="#46d9ec" stroke-width="1" opacity="0.45" class="anim-wave" />
    <path d="M24 232 Q57 238, 90 230" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.35" class="anim-wave-rev" />

    <!-- Swaying stained-glass reeds & cattail -->
    <g class="anim-reed" style="--delay: 0s;">
      <path d="M36 258 C38 202, 32 152, 43 98" fill="none" stroke="#5cd1a8" stroke-width="2" stroke-linecap="round" />
      <ellipse cx="43" cy="112" rx="4" ry="12" fill="#c46d34" stroke="#f6d388" stroke-width="0.95" />
      <path d="M58 258 C54 208, 68 166, 76 122" fill="none" stroke="#2f9e7a" stroke-width="1.8" stroke-linecap="round" />
      <path d="M38 224 C54 204, 72 192, 88 178" fill="none" stroke="#5cd1a8" stroke-width="1.3" opacity="0.72" />
    </g>

    <!-- Lantern water lily -->
    <path d="M36 236 C46 230, 68 230, 78 236 C68 242, 46 242, 36 236 Z" fill="url(#sw-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.82" />
    <path d="M46 234 C52 220, 62 220, 68 234 C62 240, 52 240, 46 234 Z" fill="url(#sw-crimson)" stroke="#f6d388" stroke-width="1" />
    <path d="M57 234 C55 224, 56 220, 57 218 C58 220, 59 224, 57 234 Z" fill="#ffd89e" />

    <!-- Rising golden & cerulean fireflies -->
    <g pointer-events="none">
      <circle cx="48" cy="152" r="2.2" fill="#ffe7a8" class="anim-firefly" style="--dur: 4.8s; --delay: 0s;" />
      <circle cx="74" cy="172" r="1.8" fill="#8cf8ff" class="anim-firefly" style="--dur: 5.4s; --delay: 1.7s;" />
      <circle cx="34" cy="180" r="1.5" fill="#fff4d1" class="anim-firefly" style="--dur: 4.2s; --delay: 2.8s;" />
    </g>
  </g>
  <!-- Left Lancet Leaded Gold Frame -->
  <path d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z" fill="none" stroke="url(#sw-gold)" stroke-width="2.8" />
  <path d="M23 253 L23 107 C23 75, 46 58, 57 58 C68 58, 91 75, 91 107 L91 253 Z" fill="none" stroke="#f6d388" stroke-width="0.8" opacity="0.45" />
  <circle cx="57" cy="52" r="3.6" fill="#c83e47" stroke="#fff4d1" stroke-width="1.1" />

  <!-- ==================== RIGHT LANCET PANEL ==================== -->
  <path d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z" fill="url(#sw-sideSky)" />
  <g clip-path="url(#sw-rightClip)">
    <!-- Leaded pane grid -->
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <!-- Still water matching central horizon -->
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-water)" opacity="0.92" />
    <line x1="364" y1="186" x2="442" y2="186" stroke="#8cf8ff" stroke-width="1.2" opacity="0.72" />
    <path d="M368 206 Q403 200, 438 208" fill="none" stroke="#46d9ec" stroke-width="1" opacity="0.45" class="anim-wave-rev" />
    <path d="M370 232 Q403 238, 436 230" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.35" class="anim-wave" />

    <!-- Swaying stained-glass reeds & cattail (mirrored) -->
    <g class="anim-reed" style="--delay: 1.3s;">
      <path d="M424 258 C422 202, 428 152, 417 98" fill="none" stroke="#5cd1a8" stroke-width="2" stroke-linecap="round" />
      <ellipse cx="417" cy="112" rx="4" ry="12" fill="#c46d34" stroke="#f6d388" stroke-width="0.95" />
      <path d="M402 258 C406 208, 392 166, 384 122" fill="none" stroke="#2f9e7a" stroke-width="1.8" stroke-linecap="round" />
      <path d="M422 224 C406 204, 388 192, 372 178" fill="none" stroke="#5cd1a8" stroke-width="1.3" opacity="0.72" />
    </g>

    <!-- Lantern water lily -->
    <path d="M382 236 C392 230, 414 230, 424 236 C414 242, 392 242, 382 236 Z" fill="url(#sw-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.82" />
    <path d="M392 234 C398 220, 408 220, 414 234 C408 240, 398 240, 392 234 Z" fill="url(#sw-crimson)" stroke="#f6d388" stroke-width="1" />
    <path d="M403 234 C401 224, 402 220, 403 218 C404 220, 405 224, 403 234 Z" fill="#ffd89e" />

    <!-- Rising golden & cerulean fireflies -->
    <g pointer-events="none">
      <circle cx="410" cy="154" r="2.2" fill="#ffe7a8" class="anim-firefly" style="--dur: 5.1s; --delay: 0.7s;" />
      <circle cx="386" cy="174" r="1.8" fill="#8cf8ff" class="anim-firefly" style="--dur: 4.5s; --delay: 2.2s;" />
      <circle cx="426" cy="178" r="1.5" fill="#fff4d1" class="anim-firefly" style="--dur: 5.6s; --delay: 1.4s;" />
    </g>
  </g>
  <!-- Right Lancet Leaded Gold Frame -->
  <path d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z" fill="none" stroke="url(#sw-gold)" stroke-width="2.8" />
  <path d="M369 253 L369 107 C369 75, 392 58, 403 58 C414 58, 437 75, 437 107 L437 253 Z" fill="none" stroke="#f6d388" stroke-width="0.8" opacity="0.45" />
  <circle cx="403" cy="52" r="3.6" fill="#c83e47" stroke="#fff4d1" stroke-width="1.1" />

  <!-- ==================== CENTRAL CATHEDRAL LANCET (OPTION 1) ==================== -->
  <path d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z" fill="url(#sw-sky)" />

  <g clip-path="url(#sw-centerClip)">
    <!-- Warm Mucha Halo -->
    <circle cx="230" cy="116" r="118" fill="url(#sw-halo)" />

    <!-- Radiating Stained-Glass Sunburst Panes -->
    <g stroke="#e5ae52" stroke-width="1.1" opacity="0.48">
      <path d="M230 116 L230 14" />
      <path d="M230 116 L174 24" />
      <path d="M230 116 L286 24" />
      <path d="M230 116 L128 56" />
      <path d="M230 116 L332 56" />
      <path d="M230 116 L102 104" />
      <path d="M230 116 L358 104" />
      <path d="M230 116 L102 156" />
      <path d="M230 116 L358 156" />
    </g>

    <!-- Glowing Jewel Mosaic Glass Panes in Upper Arch -->
    <g opacity="0.68">
      <path d="M230 18 C208 18, 188 23, 174 29 L194 64 C206 58, 218 56, 230 56 Z" fill="#1b6b7a" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.4s; --delay: 0s;" />
      <path d="M230 18 C252 18, 272 23, 286 29 L266 64 C254 58, 242 56, 230 56 Z" fill="#175b69" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.8s; --delay: 0.9s;" />
      <path d="M174 29 C152 38, 136 50, 125 65 L160 85 C170 75, 180 68, 194 64 Z" fill="url(#sw-crimson)" stroke="#f6d388" stroke-width="0.9" opacity="0.74" />
      <path d="M286 29 C308 38, 324 50, 335 65 L300 85 C290 75, 280 68, 266 64 Z" fill="url(#sw-crimson)" stroke="#f6d388" stroke-width="0.9" opacity="0.74" />
      <path d="M125 65 C113 82, 108 102, 106 124 L144 115 C148 103, 153 93, 160 85 Z" fill="url(#sw-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.46" />
      <path d="M335 65 C347 82, 352 102, 354 124 L316 115 C312 103, 307 93, 300 85 Z" fill="url(#sw-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.46" />
    </g>

    <!-- Concentric Mucha Celestial Halo Rings -->
    <circle cx="230" cy="116" r="62" fill="none" stroke="#f6d388" stroke-width="1.25" opacity="0.52" />
    <circle cx="230" cy="116" r="72" fill="none" stroke="#dca248" stroke-width="1" stroke-dasharray="3 5" opacity="0.46" class="anim-halo-spin" />
    <circle cx="230" cy="116" r="45" fill="none" stroke="#46d9ec" stroke-width="0.9" opacity="0.35" />

    <!-- Still Water Basin (Faceted Stained-Glass Lake) -->
    <rect x="106" y="186" width="248" height="72" fill="url(#sw-water)" />
    <g stroke="#e5ae52" stroke-width="0.85" opacity="0.34">
      <line x1="106" y1="186" x2="354" y2="186" stroke="#8cf8ff" stroke-width="1.4" opacity="0.82" />
      <path d="M106 204 Q168 198, 230 205 Q292 212, 354 202" fill="none" />
      <path d="M106 224 Q174 232, 230 222 Q286 214, 354 226" fill="none" />
      <path d="M106 244 Q170 238, 230 246 Q290 252, 354 242" fill="none" />
      <path d="M166 186 L154 258 M230 186 L230 258 M294 186 L306 258" opacity="0.5" />
    </g>

    <!-- Shimmering Inverted Kingfisher Reflection in Still Water -->
    <g opacity="0.4" class="anim-reflect">
      <ellipse cx="238" cy="216" rx="28" ry="8" fill="#eb733a" opacity="0.55" />
      <ellipse cx="214" cy="226" rx="22" ry="6" fill="#22bfd0" opacity="0.6" />
      <ellipse cx="246" cy="238" rx="16" ry="4" fill="#ffe7a8" opacity="0.45" />
    </g>

    <!-- Animated Concentric Water Ripples -->
    <g fill="none">
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#46d9ec" stroke-width="1.2" class="anim-ripple-1" />
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#f6d388" stroke-width="1.1" class="anim-ripple-2" />
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#8cf8ff" stroke-width="1" class="anim-ripple-3" />
    </g>

    <!-- Flowing Art Nouveau Water Ribbons -->
    <path d="M114 202 C152 194, 188 206, 228 201 C270 196, 312 205, 346 198" fill="none" stroke="#46d9ec" stroke-width="1.35" stroke-linecap="round" class="anim-wave" />
    <path d="M124 232 C164 224, 200 236, 246 230 C282 225, 316 235, 340 228" fill="none" stroke="#f6d388" stroke-width="1.15" stroke-linecap="round" class="anim-wave-rev" />

    <!-- Ornate Water Lilies framing lower corners of center pane -->
    <g stroke="#f6d388" stroke-width="1.05">
      <path d="M112 246 C124 238, 150 238, 162 246 C152 254, 122 254, 112 246 Z" fill="url(#sw-emerald)" opacity="0.82" />
      <path d="M134 244 C128 232, 132 222, 138 218 C144 222, 148 232, 142 244 Z" fill="url(#sw-crimson)" />
      <path d="M138 244 C136 232, 137 224, 138 220 C139 224, 140 232, 138 244 Z" fill="#ffd89e" />

      <path d="M298 246 C310 238, 336 238, 348 246 C338 254, 308 254, 298 246 Z" fill="url(#sw-emerald)" opacity="0.82" />
      <path d="M320 244 C314 232, 318 222, 324 218 C330 222, 334 232, 328 244 Z" fill="url(#sw-crimson)" />
      <path d="M324 244 C322 232, 323 224, 324 220 C325 224, 326 232, 324 244 Z" fill="#ffd89e" />
    </g>

    <!-- Willow Branch & Perched Kingfisher -->
    <g class="anim-float">
      <path d="M98 164 C142 152, 188 148, 236 154 C264 157, 284 165, 298 170" fill="none" stroke="url(#sw-gold)" stroke-width="3.2" stroke-linecap="round" />
      <path d="M98 164 C142 152, 188 148, 236 154" fill="none" stroke="#6b4514" stroke-width="1.3" stroke-linecap="round" />

      <g fill="url(#sw-emerald)" stroke="#f6d388" stroke-width="1">
        <path d="M140 154 C130 166, 128 178, 134 186 C142 176, 146 164, 140 154 Z" />
        <path d="M168 151 C158 162, 158 174, 166 180 C172 170, 174 158, 168 151 Z" />
        <path d="M272 160 C284 152, 296 152, 304 158 C294 164, 282 164, 272 160 Z" />
        <path d="M284 166 C292 174, 302 178, 312 176 C304 168, 294 164, 284 166 Z" />
      </g>

      <!-- Perched Logo Kingfisher gazing serenely at the still water -->
      <g transform="translate(164, 56) scale(1.12) rotate(10 64 64)">
        <path d="M56 85 L54 91 M60 86 L61 92" stroke="#f6d388" stroke-width="2" stroke-linecap="round" />
        <g class="sw-bird-body">
          <path class="sw-bird-tail" d="M42 74 L23 92 C29 93, 36 91, 42 87 L52 78 Z" fill="url(#sw-tealDeep)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
          <path d="M58 47 C68 49, 76 56, 76 67 C76 79, 64 88, 49 87 C42 86, 38 82, 40 75 C45 67, 51 56, 58 47 Z" fill="url(#sw-copper)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          <path d="M64.5 55 C71 60, 71 71.5, 61.5 80 C66.5 72, 66.5 62, 60.5 56 Z" fill="#ffe6b0" opacity="0.42" />
          <g class="sw-bird-wing-outer">
            <path d="M57 52 C43 56, 30 65, 19 79 C30 80, 43 76, 55 68 C60 64, 61 57, 57 52 Z" fill="url(#sw-tealDeep)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-wing-mid">
            <path d="M62 46 C49 44, 34 49, 19 64 C30 65, 43 62, 54 57 C59 54, 62 50, 62 46 Z" fill="url(#sw-tealMid)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-wing-covert">
            <path d="M61 45 C50 41, 38 43, 27 52.5 C37 52, 47 51, 56 49 Z" fill="url(#sw-cerulean)" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-head">
            <path d="M77 37 L110 42.5 L77 43 Z" fill="#223e4a" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
            <path d="M77 43 L109.5 42.5 L76 46.8 Z" fill="#0d2129" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
            <path d="M42 43.5 C48 31.5, 60 26.5, 71.5 30.5 C77.5 32.5, 80.5 36.5, 79.5 43 C75.5 48, 66.5 51, 57 50 C50 49, 45 47, 42 43.5 Z" fill="url(#sw-cerulean)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
            <path d="M52 33.5 C59 29.5, 67.5 29.5, 73.5 33.5" fill="none" stroke="#d6feff" stroke-width="1.3" stroke-linecap="round" opacity="0.78" />
            <path d="M59 43 C62.5 41.2, 66.5 42, 67 44.5 C64 45.5, 60 45, 59 43 Z" fill="#e86f38" />
            <path d="M58.5 46 C63.5 43.5, 69.5 43.5, 75.5 45 C72.5 50, 65.5 53, 58.5 51.5 C55.5 50.5, 56 48, 58.5 46 Z" fill="#f8f1e2" stroke="#dca248" stroke-width="0.95" />
            <circle cx="71" cy="38.4" r="3.1" fill="#061216" stroke="#f6d388" stroke-width="1" />
            <circle cx="72" cy="37.5" r="1.1" fill="#fffdf7" />
          </g>
        </g>
      </g>
    </g>

    <!-- Sweeping Cathedral Sunbeam -->
    <rect x="106" y="0" width="90" height="278" fill="url(#sw-sunbeam)" class="anim-sunbeam" pointer-events="none" />

    <!-- Twinkling 4-Point Sparkle Layer -->
    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.2s; --delay: 0s;">
        <path d="M292 98 L294.2 104.2 L300.5 106.5 L294.2 108.8 L292 115 L289.8 108.8 L283.5 106.5 L289.8 104.2 Z" fill="#fff4d1" />
      </g>
      <g class="anim-sparkle" style="--dur: 4.1s; --delay: 1.1s;">
        <path d="M174 72 L175.6 76.6 L180 78 L175.6 79.4 L174 84 L172.4 79.4 L168 78 L172.4 76.6 Z" fill="#8cf8ff" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.6s; --delay: 2.2s;">
        <path d="M264 202 L265.5 206.5 L270 208 L265.5 209.5 L264 214 L262.5 209.5 L258 208 L262.5 206.5 Z" fill="#fff4d1" />
      </g>
      <g class="anim-sparkle" style="--dur: 2.9s; --delay: 0.6s;">
        <path d="M188 220 L189.2 223.8 L193 225 L189.2 226.2 L188 230 L186.8 226.2 L183 225 L186.8 223.8 Z" fill="#46d9ec" />
      </g>
      <g class="anim-sparkle" style="--dur: 4.5s; --delay: 1.7s;">
        <path d="M314 192 L315.2 195.8 L319 197 L315.2 198.2 L314 202 L312.8 198.2 L309 197 L312.8 195.8 Z" fill="#ffe7a8" />
      </g>
    </g>
  </g>

  <!-- Central Lancet Ornate Double Gold Frame -->
  <path d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z" fill="none" stroke="url(#sw-gold)" stroke-width="3.8" />
  <path d="M113 252 L113 135 C113 64, 166 25, 230 25 C294 25, 347 64, 347 135 L347 252 Z" fill="none" stroke="#f6d388" stroke-width="1" opacity="0.52" />

  <!-- Apex Crown Cabochon Jewel -->
  <path d="M212 20 Q230 4, 248 20 Q230 30, 212 20 Z" fill="#0c343d" stroke="url(#sw-gold)" stroke-width="1.6" />
  <circle cx="230" cy="18" r="5" fill="#46d9ec" stroke="#fff4d1" stroke-width="1.3" />
  <circle cx="231.5" cy="16.5" r="1.6" fill="#ffffff" />
  <circle cx="196" cy="24" r="2.3" fill="#e5ae52" />
  <circle cx="264" cy="24" r="2.3" fill="#e5ae52" />

  <!-- Unifying Triptych Sill Bar & Horta Scroll Terminals -->
  <g fill="none" stroke="url(#sw-gold)" stroke-linecap="round">
    <path d="M10 258 L450 258" stroke-width="3.2" />
    <path d="M10 258 C4 258, 4 247, 12 245" stroke-width="1.6" />
    <path d="M450 258 C456 258, 456 247, 448 245" stroke-width="1.6" />
  </g>
  <!-- Mullion Rosette Rivets -->
  <circle cx="101" cy="258" r="3" fill="#46d9ec" stroke="#fff4d1" stroke-width="1" />
  <circle cx="359" cy="258" r="3" fill="#46d9ec" stroke="#fff4d1" stroke-width="1" />

  <!-- Interactive Click Ripple & Sparkle Bursts -->
  <g pointer-events="none">
    {#each clickEffects as fx (fx.id)}
      <g transform="translate({fx.x}, {fx.y})">
        <circle cx="0" cy="0" r="18" fill="none" stroke="#8cf8ff" stroke-width="1.4" class="click-ripple" />
        <path
          d="M0 -8 L2.2 -2.2 L8 0 L2.2 2.2 L0 8 L-2.2 2.2 L-8 0 L-2.2 -2.2 Z"
          fill="#fff4d1"
          class="click-star"
        />
      </g>
    {/each}
  </g>
</svg>

<style>
  .still-waters-triptych {
    width: 100%;
    max-width: 100%;
    height: auto;
    display: block;
    cursor: pointer;
    user-select: none;
    filter:
      drop-shadow(0 18px 34px rgba(0, 0, 0, 0.72))
      drop-shadow(0 0 22px rgba(70, 217, 236, 0.14));
  }

  /* Static defaults so reduced-motion users see a rich, complete composition */
  .anim-sunbeam {
    opacity: 0;
  }

  .anim-ripple-1 { opacity: 0.42; }
  .anim-ripple-2 { opacity: 0.28; }
  .anim-ripple-3 { opacity: 0.16; }

  .anim-sparkle { opacity: 0.78; }
  .anim-firefly { opacity: 0.72; }

  /* Perched Kingfisher attention pivot origins (in local 0..128 bird coordinates) */
  .sw-bird-body { transform-origin: 58px 86px; }
  .sw-bird-wing-covert { transform-origin: 60px 46px; }
  .sw-bird-wing-mid { transform-origin: 60px 48px; }
  .sw-bird-wing-outer { transform-origin: 58px 52px; }
  .sw-bird-tail { transform-origin: 48px 76px; }
  .sw-bird-head { transform-origin: 64px 44px; }

  /* Opt in to compositor-friendly motion (transform + opacity only) */
  @media (prefers-reduced-motion: no-preference) {
    .anim-float {
      animation: swFloatGentle 5.6s ease-in-out infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-ripple-1 {
      animation: swRippleExpand 4.2s ease-out infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-ripple-2 {
      animation: swRippleExpand 4.2s ease-out 1.4s infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-ripple-3 {
      animation: swRippleExpand 4.2s ease-out 2.8s infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-wave {
      animation: swWaveDrift 5.4s ease-in-out infinite;
    }

    .anim-wave-rev {
      animation: swWaveDriftRev 6.2s ease-in-out infinite;
    }

    .anim-sparkle {
      animation: swSparkleTwinkle var(--dur, 3.4s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-halo-spin {
      animation: swHaloSpin 52s linear infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-sunbeam {
      animation: swSunbeamSweep 9s ease-in-out infinite;
    }

    .anim-glass-pulse {
      animation: swGlassPulse var(--dur, 5.4s) ease-in-out var(--delay, 0s) infinite;
    }

    .anim-firefly {
      animation: swFireflyRise var(--dur, 5s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .anim-reed {
      animation: swReedSway 5.8s ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: bottom center;
    }

    .anim-reflect {
      animation: swReflectShimmer 4.5s ease-in-out infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .click-ripple {
      animation: swClickRipple 950ms ease-out forwards;
      transform-box: fill-box;
      transform-origin: center;
    }

    .click-star {
      animation: swClickStar 760ms ease-out forwards;
      transform-box: fill-box;
      transform-origin: center;
    }

    /* Window focus / Raycast summon: perched Kingfisher perks up with a buoyant wing-rustle */
    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-body {
      animation: swBirdAttentionBody 600ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }

    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-wing-covert {
      animation: swBirdAttentionWingCovert 600ms cubic-bezier(0.22, 1, 0.36, 1) 0ms both;
    }

    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-wing-mid {
      animation: swBirdAttentionWingMid 600ms cubic-bezier(0.22, 1, 0.36, 1) 22ms both;
    }

    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-wing-outer {
      animation: swBirdAttentionWingOuter 600ms cubic-bezier(0.22, 1, 0.36, 1) 44ms both;
    }

    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-head {
      animation: swBirdAttentionHead 600ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }

    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .sw-bird-tail {
      animation: swBirdAttentionTail 600ms cubic-bezier(0.22, 1, 0.36, 1) 18ms both;
    }

    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-body,
    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-wing-covert,
    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-wing-mid,
    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-wing-outer,
    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-head,
    :global(.kf-shell.kf-breathing-raycast:not(.reduce-motion)) .sw-bird-tail {
      animation-duration: 660ms;
    }
  }

  @keyframes swFloatGentle {
    0%, 100% { transform: translateY(0px) rotate(0deg); }
    50% { transform: translateY(-2.4px) rotate(0.6deg); }
  }

  @keyframes swRippleExpand {
    0% { transform: scale(0.45); opacity: 0.76; }
    70% { opacity: 0.26; }
    100% { transform: scale(1.52); opacity: 0; }
  }

  @keyframes swWaveDrift {
    0%, 100% { transform: translateX(0px); opacity: 0.55; }
    50% { transform: translateX(5px); opacity: 0.85; }
  }

  @keyframes swWaveDriftRev {
    0%, 100% { transform: translateX(0px); opacity: 0.45; }
    50% { transform: translateX(-5px); opacity: 0.78; }
  }

  @keyframes swSparkleTwinkle {
    0%, 100% { opacity: 0.16; transform: scale(0.55) rotate(0deg); }
    45% { opacity: 1; transform: scale(1.16) rotate(22deg); }
    65% { opacity: 0.72; transform: scale(0.95) rotate(35deg); }
  }

  @keyframes swHaloSpin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  @keyframes swSunbeamSweep {
    0% { transform: translateX(-130px) skewX(-18deg); opacity: 0; }
    25% { opacity: 0.2; }
    60% { opacity: 0.14; }
    100% { transform: translateX(270px) skewX(-18deg); opacity: 0; }
  }

  @keyframes swGlassPulse {
    0%, 100% { opacity: 0.58; }
    50% { opacity: 0.92; }
  }

  @keyframes swFireflyRise {
    0% { transform: translate(0px, 10px) scale(0.5); opacity: 0; }
    25% { opacity: 0.95; }
    75% { opacity: 0.7; }
    100% { transform: translate(6px, -28px) scale(1.1); opacity: 0; }
  }

  @keyframes swReedSway {
    0%, 100% { transform: rotate(0deg); }
    50% { transform: rotate(2.2deg); }
  }

  @keyframes swReflectShimmer {
    0%, 100% { transform: scaleX(0.96); opacity: 0.4; }
    50% { transform: scaleX(1.06); opacity: 0.72; }
  }

  @keyframes swClickRipple {
    0% { transform: scale(0.2); opacity: 0.95; }
    100% { transform: scale(2.2); opacity: 0; }
  }

  @keyframes swClickStar {
    0% { transform: scale(0.2) rotate(0deg); opacity: 1; }
    50% { transform: scale(1.25) rotate(45deg); opacity: 0.95; }
    100% { transform: scale(0.1) rotate(90deg); opacity: 0; }
  }

  @keyframes swBirdAttentionBody {
    0%, 100% { transform: translate(0, 0) rotate(0deg); }
    26% { transform: translate(0, -2.4px) rotate(-2.5deg); }
    54% { transform: translate(0, 0.8px) rotate(0.8deg); }
    76% { transform: translate(0, -1px) rotate(-0.8deg); }
  }

  @keyframes swBirdAttentionWingCovert {
    0%, 100% { transform: rotate(0deg); }
    24% { transform: rotate(-14deg); }
    48% { transform: rotate(6deg); }
    70% { transform: rotate(-9deg); }
    88% { transform: rotate(2deg); }
  }

  @keyframes swBirdAttentionWingMid {
    0%, 100% { transform: rotate(0deg); }
    24% { transform: rotate(-18deg); }
    48% { transform: rotate(8deg); }
    70% { transform: rotate(-12deg); }
    88% { transform: rotate(3deg); }
  }

  @keyframes swBirdAttentionWingOuter {
    0%, 100% { transform: rotate(0deg); }
    24% { transform: rotate(-22deg); }
    48% { transform: rotate(10deg); }
    70% { transform: rotate(-14deg); }
    88% { transform: rotate(4deg); }
  }

  @keyframes swBirdAttentionHead {
    0%, 100% { transform: translate(0, 0) rotate(0deg); }
    28% { transform: translate(0.5px, -0.8px) rotate(-6deg); }
    62% { transform: translate(0, 0.3px) rotate(1.5deg); }
  }

  @keyframes swBirdAttentionTail {
    0%, 100% { transform: rotate(0deg); }
    28% { transform: rotate(9deg); }
    56% { transform: rotate(-3.5deg); }
    78% { transform: rotate(4deg); }
  }
</style>
