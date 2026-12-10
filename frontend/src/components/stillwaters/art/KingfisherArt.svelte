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
  accentColor="#46d9ec"
  sideJewelColor="#c83e47"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Ornate Art Nouveau stained-glass triptych showing the Kingfisher perched on a willow bough above still water, flanked by reed and water-lily lancets"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="38%" r="65%">
      <stop offset="0%" stop-color="#226875" />
      <stop offset="45%" stop-color="#0f343e" />
      <stop offset="100%" stop-color="#061419" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#5d1d29" />
      <stop offset="30%" stop-color="#174854" />
      <stop offset="68%" stop-color="#0b2833" />
      <stop offset="100%" stop-color="#051318" />
    </linearGradient>
    <radialGradient id="sw-{uid}-halo" cx="50%" cy="42%" r="44%">
      <stop offset="0%" stop-color="#ffe7a8" stop-opacity="0.46" />
      <stop offset="48%" stop-color="#d87538" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#962630" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-water" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#145664" />
      <stop offset="50%" stop-color="#0a2e38" />
      <stop offset="100%" stop-color="#05161c" />
    </linearGradient>
    <linearGradient id="sw-{uid}-cerulean" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#8cf8ff" />
      <stop offset="45%" stop-color="#22bfd0" />
      <stop offset="100%" stop-color="#0b5c6b" />
    </linearGradient>
    <linearGradient id="sw-{uid}-tealMid" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#46d9ec" />
      <stop offset="55%" stop-color="#148698" />
      <stop offset="100%" stop-color="#083c48" />
    </linearGradient>
    <linearGradient id="sw-{uid}-tealDeep" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#1b8c9e" />
      <stop offset="65%" stop-color="#0c4f5c" />
      <stop offset="100%" stop-color="#06252e" />
    </linearGradient>
    <linearGradient id="sw-{uid}-copper" x1="15%" y1="0%" x2="80%" y2="100%">
      <stop offset="0%" stop-color="#ffd084" />
      <stop offset="42%" stop-color="#eb733a" />
      <stop offset="100%" stop-color="#9e381d" />
    </linearGradient>
    <linearGradient id="sw-{uid}-crimson" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#d44a54" />
      <stop offset="100%" stop-color="#69141d" />
    </linearGradient>
    <linearGradient id="sw-{uid}-emerald" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#5cd1a8" />
      <stop offset="100%" stop-color="#125240" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-{uid}-water)" opacity="0.92" />
    <line x1="18" y1="186" x2="96" y2="186" stroke="#8cf8ff" stroke-width="1.2" opacity="0.72" />
    <path d="M22 206 Q57 200, 92 208" fill="none" stroke="#46d9ec" stroke-width="1" opacity="0.45" class="anim-wave" />
    <path d="M24 232 Q57 238, 90 230" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.35" class="anim-wave-rev" />

    <g class="anim-reed" style="--delay: 0s;">
      <path d="M36 258 C38 202, 32 152, 43 98" fill="none" stroke="#5cd1a8" stroke-width="2" stroke-linecap="round" />
      <ellipse cx="43" cy="112" rx="4" ry="12" fill="#c46d34" stroke="#f6d388" stroke-width="0.95" />
      <path d="M58 258 C54 208, 68 166, 76 122" fill="none" stroke="#2f9e7a" stroke-width="1.8" stroke-linecap="round" />
      <path d="M38 224 C54 204, 72 192, 88 178" fill="none" stroke="#5cd1a8" stroke-width="1.3" opacity="0.72" />
    </g>

    <path d="M36 236 C46 230, 68 230, 78 236 C68 242, 46 242, 36 236 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.82" />
    <path d="M46 234 C52 220, 62 220, 68 234 C62 240, 52 240, 46 234 Z" fill="url(#sw-{uid}-crimson)" stroke="#f6d388" stroke-width="1" />
    <path d="M57 234 C55 224, 56 220, 57 218 C58 220, 59 224, 57 234 Z" fill="#ffd89e" />

    <g pointer-events="none">
      <circle cx="48" cy="152" r="2.2" fill="#ffe7a8" class="anim-firefly" style="--dur: 4.8s; --delay: 0s;" />
      <circle cx="74" cy="172" r="1.8" fill="#8cf8ff" class="anim-firefly" style="--dur: 5.4s; --delay: 1.7s;" />
      <circle cx="34" cy="180" r="1.5" fill="#fff4d1" class="anim-firefly" style="--dur: 4.2s; --delay: 2.8s;" />
    </g>
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-{uid}-water)" opacity="0.92" />
    <line x1="364" y1="186" x2="442" y2="186" stroke="#8cf8ff" stroke-width="1.2" opacity="0.72" />
    <path d="M368 206 Q403 200, 438 208" fill="none" stroke="#46d9ec" stroke-width="1" opacity="0.45" class="anim-wave-rev" />
    <path d="M370 232 Q403 238, 436 230" fill="none" stroke="#f6d388" stroke-width="0.9" opacity="0.35" class="anim-wave" />

    <g class="anim-reed" style="--delay: 1.3s;">
      <path d="M424 258 C422 202, 428 152, 417 98" fill="none" stroke="#5cd1a8" stroke-width="2" stroke-linecap="round" />
      <ellipse cx="417" cy="112" rx="4" ry="12" fill="#c46d34" stroke="#f6d388" stroke-width="0.95" />
      <path d="M402 258 C406 208, 392 166, 384 122" fill="none" stroke="#2f9e7a" stroke-width="1.8" stroke-linecap="round" />
      <path d="M422 224 C406 204, 388 192, 372 178" fill="none" stroke="#5cd1a8" stroke-width="1.3" opacity="0.72" />
    </g>

    <path d="M382 236 C392 230, 414 230, 424 236 C414 242, 392 242, 382 236 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.82" />
    <path d="M392 234 C398 220, 408 220, 414 234 C408 240, 398 240, 392 234 Z" fill="url(#sw-{uid}-crimson)" stroke="#f6d388" stroke-width="1" />
    <path d="M403 234 C401 224, 402 220, 403 218 C404 220, 405 224, 403 234 Z" fill="#ffd89e" />

    <g pointer-events="none">
      <circle cx="410" cy="154" r="2.2" fill="#ffe7a8" class="anim-firefly" style="--dur: 5.1s; --delay: 0.7s;" />
      <circle cx="386" cy="174" r="1.8" fill="#8cf8ff" class="anim-firefly" style="--dur: 4.5s; --delay: 2.2s;" />
      <circle cx="426" cy="178" r="1.5" fill="#fff4d1" class="anim-firefly" style="--dur: 5.6s; --delay: 1.4s;" />
    </g>
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="116" r="118" fill="url(#sw-{uid}-halo)" />

    <g stroke="#e5ae52" stroke-width="1.1" opacity="0.48">
      <path d="M230 116 L230 14 M230 116 L174 24 M230 116 L286 24 M230 116 L128 56 M230 116 L332 56 M230 116 L102 104 M230 116 L358 104 M230 116 L102 156 M230 116 L358 156" />
    </g>

    <g opacity="0.68">
      <path d="M230 18 C208 18, 188 23, 174 29 L194 64 C206 58, 218 56, 230 56 Z" fill="#1b6b7a" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.4s; --delay: 0s;" />
      <path d="M230 18 C252 18, 272 23, 286 29 L266 64 C254 58, 242 56, 230 56 Z" fill="#175b69" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.8s; --delay: 0.9s;" />
      <path d="M174 29 C152 38, 136 50, 125 65 L160 85 C170 75, 180 68, 194 64 Z" fill="url(#sw-{uid}-crimson)" stroke="#f6d388" stroke-width="0.9" opacity="0.74" />
      <path d="M286 29 C308 38, 324 50, 335 65 L300 85 C290 75, 280 68, 266 64 Z" fill="url(#sw-{uid}-crimson)" stroke="#f6d388" stroke-width="0.9" opacity="0.74" />
      <path d="M125 65 C113 82, 108 102, 106 124 L144 115 C148 103, 153 93, 160 85 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.46" />
      <path d="M335 65 C347 82, 352 102, 354 124 L316 115 C312 103, 307 93, 300 85 Z" fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="0.9" opacity="0.46" />
    </g>

    <circle cx="230" cy="116" r="62" fill="none" stroke="#f6d388" stroke-width="1.25" opacity="0.52" />
    <circle cx="230" cy="116" r="72" fill="none" stroke="#dca248" stroke-width="1" stroke-dasharray="3 5" opacity="0.46" class="anim-halo-spin" />
    <circle cx="230" cy="116" r="45" fill="none" stroke="#46d9ec" stroke-width="0.9" opacity="0.35" />

    <rect x="106" y="186" width="248" height="72" fill="url(#sw-{uid}-water)" />
    <g stroke="#e5ae52" stroke-width="0.85" opacity="0.34">
      <line x1="106" y1="186" x2="354" y2="186" stroke="#8cf8ff" stroke-width="1.4" opacity="0.82" />
      <path d="M106 204 Q168 198, 230 205 Q292 212, 354 202" fill="none" />
      <path d="M106 224 Q174 232, 230 222 Q286 214, 354 226" fill="none" />
      <path d="M106 244 Q170 238, 230 246 Q290 252, 354 242" fill="none" />
      <path d="M166 186 L154 258 M230 186 L230 258 M294 186 L306 258" opacity="0.5" />
    </g>

    <g opacity="0.4" class="anim-reflect">
      <ellipse cx="238" cy="216" rx="28" ry="8" fill="#eb733a" opacity="0.55" />
      <ellipse cx="214" cy="226" rx="22" ry="6" fill="#22bfd0" opacity="0.6" />
      <ellipse cx="246" cy="238" rx="16" ry="4" fill="#ffe7a8" opacity="0.45" />
    </g>

    <g fill="none">
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#46d9ec" stroke-width="1.2" class="anim-ripple-1" />
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#f6d388" stroke-width="1.1" class="anim-ripple-2" />
      <ellipse cx="240" cy="214" rx="34" ry="8" stroke="#8cf8ff" stroke-width="1" class="anim-ripple-3" />
    </g>

    <path d="M114 202 C152 194, 188 206, 228 201 C270 196, 312 205, 346 198" fill="none" stroke="#46d9ec" stroke-width="1.35" stroke-linecap="round" class="anim-wave" />
    <path d="M124 232 C164 224, 200 236, 246 230 C282 225, 316 235, 340 228" fill="none" stroke="#f6d388" stroke-width="1.15" stroke-linecap="round" class="anim-wave-rev" />

    <g stroke="#f6d388" stroke-width="1.05">
      <path d="M112 246 C124 238, 150 238, 162 246 C152 254, 122 254, 112 246 Z" fill="url(#sw-{uid}-emerald)" opacity="0.82" />
      <path d="M134 244 C128 232, 132 222, 138 218 C144 222, 148 232, 142 244 Z" fill="url(#sw-{uid}-crimson)" />
      <path d="M138 244 C136 232, 137 224, 138 220 C139 224, 140 232, 138 244 Z" fill="#ffd89e" />
      <path d="M298 246 C310 238, 336 238, 348 246 C338 254, 308 254, 298 246 Z" fill="url(#sw-{uid}-emerald)" opacity="0.82" />
      <path d="M320 244 C314 232, 318 222, 324 218 C330 222, 334 232, 328 244 Z" fill="url(#sw-{uid}-crimson)" />
      <path d="M324 244 C322 232, 323 224, 324 220 C325 224, 326 232, 324 244 Z" fill="#ffd89e" />
    </g>

    <g class="anim-float">
      <path d="M98 164 C142 152, 188 148, 236 154 C264 157, 284 165, 298 170" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="3.2" stroke-linecap="round" />
      <path d="M98 164 C142 152, 188 148, 236 154" fill="none" stroke="#6b4514" stroke-width="1.3" stroke-linecap="round" />

      <g fill="url(#sw-{uid}-emerald)" stroke="#f6d388" stroke-width="1">
        <path d="M140 154 C130 166, 128 178, 134 186 C142 176, 146 164, 140 154 Z" />
        <path d="M168 151 C158 162, 158 174, 166 180 C172 170, 174 158, 168 151 Z" />
        <path d="M272 160 C284 152, 296 152, 304 158 C294 164, 282 164, 272 160 Z" />
        <path d="M284 166 C292 174, 302 178, 312 176 C304 168, 294 164, 284 166 Z" />
      </g>

      <g transform="translate(164, 56) scale(1.12) rotate(10 64 64)">
        <path d="M56 85 L54 91 M60 86 L61 92" stroke="#f6d388" stroke-width="2" stroke-linecap="round" />
        <g class="sw-bird-body">
          <path class="sw-bird-tail" d="M42 74 L23 92 C29 93, 36 91, 42 87 L52 78 Z" fill="url(#sw-{uid}-tealDeep)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
          <path d="M58 47 C68 49, 76 56, 76 67 C76 79, 64 88, 49 87 C42 86, 38 82, 40 75 C45 67, 51 56, 58 47 Z" fill="url(#sw-{uid}-copper)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          <path d="M64.5 55 C71 60, 71 71.5, 61.5 80 C66.5 72, 66.5 62, 60.5 56 Z" fill="#ffe6b0" opacity="0.42" />
          <g class="sw-bird-wing-outer">
            <path d="M57 52 C43 56, 30 65, 19 79 C30 80, 43 76, 55 68 C60 64, 61 57, 57 52 Z" fill="url(#sw-{uid}-tealDeep)" stroke="#f6d388" stroke-width="1.5" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-wing-mid">
            <path d="M62 46 C49 44, 34 49, 19 64 C30 65, 43 62, 54 57 C59 54, 62 50, 62 46 Z" fill="url(#sw-{uid}-tealMid)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-wing-covert">
            <path d="M61 45 C50 41, 38 43, 27 52.5 C37 52, 47 51, 56 49 Z" fill="url(#sw-{uid}-cerulean)" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
          </g>
          <g class="sw-bird-head">
            <path d="M77 37 L110 42.5 L77 43 Z" fill="#223e4a" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
            <path d="M77 43 L109.5 42.5 L76 46.8 Z" fill="#0d2129" stroke="#f6d388" stroke-width="1.3" stroke-linejoin="round" />
            <path d="M42 43.5 C48 31.5, 60 26.5, 71.5 30.5 C77.5 32.5, 80.5 36.5, 79.5 43 C75.5 48, 66.5 51, 57 50 C50 49, 45 47, 42 43.5 Z" fill="url(#sw-{uid}-cerulean)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
            <path d="M52 33.5 C59 29.5, 67.5 29.5, 73.5 33.5" fill="none" stroke="#d6feff" stroke-width="1.3" stroke-linecap="round" opacity="0.78" />
            <path d="M59 43 C62.5 41.2, 66.5 42, 67 44.5 C64 45.5, 60 45, 59 43 Z" fill="#e86f38" />
            <path d="M58.5 46 C63.5 43.5, 69.5 43.5, 75.5 45 C72.5 50, 65.5 53, 58.5 51.5 C55.5 50.5, 56 48, 58.5 46 Z" fill="#f8f1e2" stroke="#dca248" stroke-width="0.95" />
            <circle cx="71" cy="38.4" r="3.1" fill="#061216" stroke="#f6d388" stroke-width="1" />
            <circle cx="72" cy="37.5" r="1.1" fill="#fffdf7" />
          </g>
        </g>
      </g>
    </g>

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
  {/snippet}
</TriptychShell>

<style>
  /* Perched Kingfisher attention pivot origins (in local 0..128 bird coordinates) */
  .sw-bird-body { transform-origin: 58px 86px; }
  .sw-bird-wing-covert { transform-origin: 60px 46px; }
  .sw-bird-wing-mid { transform-origin: 60px 48px; }
  .sw-bird-wing-outer { transform-origin: 58px 52px; }
  .sw-bird-tail { transform-origin: 48px 76px; }
  .sw-bird-head { transform-origin: 64px 44px; }

  @media (prefers-reduced-motion: no-preference) {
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
