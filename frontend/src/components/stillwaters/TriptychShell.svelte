<script lang="ts">
  import { onDestroy, type Snippet } from 'svelte';
  import { isElementReducedMotion } from '../../lib/motion';

  interface ClickFx {
    id: number;
    x: number;
    y: number;
  }

  interface Props {
    uid: string;
    ariaLabel: string;
    accentColor?: string;
    sideJewelColor?: string;
    skyFill?: string;
    sideSkyFill?: string;
    interactive?: boolean;
    defs?: Snippet;
    leftLancet?: Snippet;
    rightLancet?: Snippet;
    centerLancet?: Snippet;
  }

  let {
    uid,
    ariaLabel,
    accentColor = '#46d9ec',
    sideJewelColor = '#c83e47',
    skyFill,
    sideSkyFill,
    interactive = true,
    defs,
    leftLancet,
    rightLancet,
    centerLancet,
  }: Props = $props();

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
    if (!interactive || !svgEl || isElementReducedMotion(svgEl)) return;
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
  class:is-preview={!interactive}
  style:--sw-accent={accentColor}
  viewBox="0 0 460 278"
  xmlns="http://www.w3.org/2000/svg"
  role="img"
  aria-label={ariaLabel}
  onclick={handleArtClick}
>
  <defs>
    <linearGradient id="sw-{uid}-gold" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fff4d1" />
      <stop offset="38%" stop-color="#e5ae52" />
      <stop offset="74%" stop-color="#9e6d24" />
      <stop offset="100%" stop-color="#f8d88e" />
    </linearGradient>
    <linearGradient id="sw-{uid}-sunbeam" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#fff4d1" stop-opacity="0" />
      <stop offset="50%" stop-color="#fff4d1" stop-opacity="0.42" />
      <stop offset="100%" stop-color={accentColor} stop-opacity="0" />
    </linearGradient>
    <clipPath id="sw-{uid}-leftClip">
      <path d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z" />
    </clipPath>
    <clipPath id="sw-{uid}-centerClip">
      <path d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z" />
    </clipPath>
    <clipPath id="sw-{uid}-rightClip">
      <path d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z" />
    </clipPath>
    {#if defs}
      {@render defs()}
    {/if}
  </defs>

  <!-- ==================== LEFT LANCET PANEL ==================== -->
  <path
    d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z"
    fill={sideSkyFill ?? '#0b2833'}
  />
  <g clip-path="url(#sw-{uid}-leftClip)">
    {#if leftLancet}
      {@render leftLancet()}
    {/if}
  </g>
  <path
    d="M18 258 L18 106 C18 70, 44 52, 57 52 C70 52, 96 70, 96 106 L96 258 Z"
    fill="none"
    stroke="url(#sw-{uid}-gold)"
    stroke-width="2.8"
  />
  <path
    d="M23 253 L23 107 C23 75, 46 58, 57 58 C68 58, 91 75, 91 107 L91 253 Z"
    fill="none"
    stroke="#f6d388"
    stroke-width="0.8"
    opacity="0.45"
  />
  <circle cx="57" cy="52" r="3.6" fill={sideJewelColor} stroke="#fff4d1" stroke-width="1.1" />

  <!-- ==================== RIGHT LANCET PANEL ==================== -->
  <path
    d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z"
    fill={sideSkyFill ?? '#0b2833'}
  />
  <g clip-path="url(#sw-{uid}-rightClip)">
    {#if rightLancet}
      {@render rightLancet()}
    {/if}
  </g>
  <path
    d="M364 258 L364 106 C364 70, 390 52, 403 52 C416 52, 442 70, 442 106 L442 258 Z"
    fill="none"
    stroke="url(#sw-{uid}-gold)"
    stroke-width="2.8"
  />
  <path
    d="M369 253 L369 107 C369 75, 392 58, 403 58 C414 58, 437 75, 437 107 L437 253 Z"
    fill="none"
    stroke="#f6d388"
    stroke-width="0.8"
    opacity="0.45"
  />
  <circle cx="403" cy="52" r="3.6" fill={sideJewelColor} stroke="#fff4d1" stroke-width="1.1" />

  <!-- ==================== CENTRAL CATHEDRAL LANCET ==================== -->
  <path
    d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z"
    fill={skyFill ?? '#0f343e'}
  />
  <g clip-path="url(#sw-{uid}-centerClip)">
    {#if centerLancet}
      {@render centerLancet()}
    {/if}
    <!-- Sweeping Cathedral Sunbeam -->
    <rect
      x="106"
      y="0"
      width="90"
      height="278"
      fill="url(#sw-{uid}-sunbeam)"
      class="anim-sunbeam"
      pointer-events="none"
    />
  </g>

  <!-- Central Lancet Ornate Double Gold Frame -->
  <path
    d="M106 258 L106 134 C106 58, 162 18, 230 18 C298 18, 354 58, 354 134 L354 258 Z"
    fill="none"
    stroke="url(#sw-{uid}-gold)"
    stroke-width="3.8"
  />
  <path
    d="M113 252 L113 135 C113 64, 166 25, 230 25 C294 25, 347 64, 347 135 L347 252 Z"
    fill="none"
    stroke="#f6d388"
    stroke-width="1"
    opacity="0.52"
  />

  <!-- Apex Crown Cabochon Jewel -->
  <path
    d="M212 20 Q230 4, 248 20 Q230 30, 212 20 Z"
    fill="#0c343d"
    stroke="url(#sw-{uid}-gold)"
    stroke-width="1.6"
  />
  <circle cx="230" cy="18" r="5" fill={accentColor} stroke="#fff4d1" stroke-width="1.3" />
  <circle cx="231.5" cy="16.5" r="1.6" fill="#ffffff" />
  <circle cx="196" cy="24" r="2.3" fill="#e5ae52" />
  <circle cx="264" cy="24" r="2.3" fill="#e5ae52" />

  <!-- Unifying Triptych Sill Bar & Horta Scroll Terminals -->
  <g fill="none" stroke="url(#sw-{uid}-gold)" stroke-linecap="round">
    <path d="M10 258 L450 258" stroke-width="3.2" />
    <path d="M10 258 C4 258, 4 247, 12 245" stroke-width="1.6" />
    <path d="M450 258 C456 258, 456 247, 448 245" stroke-width="1.6" />
  </g>
  <!-- Mullion Rosette Rivets -->
  <circle cx="101" cy="258" r="3" fill={accentColor} stroke="#fff4d1" stroke-width="1" />
  <circle cx="359" cy="258" r="3" fill={accentColor} stroke="#fff4d1" stroke-width="1" />

  <!-- Interactive Click Ripple & Sparkle Bursts -->
  {#if interactive}
    <g pointer-events="none">
      {#each clickEffects as fx (fx.id)}
        <g transform="translate({fx.x}, {fx.y})">
          <circle
            cx="0"
            cy="0"
            r="18"
            fill="none"
            stroke={accentColor}
            stroke-width="1.4"
            class="click-ripple"
          />
          <path
            d="M0 -8 L2.2 -2.2 L8 0 L2.2 2.2 L0 8 L-2.2 2.2 L-8 0 L-2.2 -2.2 Z"
            fill="#fff4d1"
            class="click-star"
          />
        </g>
      {/each}
    </g>
  {/if}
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
      drop-shadow(0 0 22px color-mix(in srgb, var(--sw-accent, #46d9ec) 22%, transparent));
  }

  .still-waters-triptych.is-preview {
    cursor: default;
    filter:
      drop-shadow(0 8px 16px rgba(0, 0, 0, 0.58))
      drop-shadow(0 0 12px color-mix(in srgb, var(--sw-accent, #46d9ec) 18%, transparent));
  }

  /* Static defaults so reduced-motion users see a rich, complete composition */
  .still-waters-triptych :global(.anim-sunbeam) {
    opacity: 0;
  }

  .still-waters-triptych :global(.anim-ripple-1) { opacity: 0.42; }
  .still-waters-triptych :global(.anim-ripple-2) { opacity: 0.28; }
  .still-waters-triptych :global(.anim-ripple-3) { opacity: 0.16; }

  .still-waters-triptych :global(.anim-sparkle) { opacity: 0.78; }
  .still-waters-triptych :global(.anim-firefly) { opacity: 0.72; }

  /* Opt in to compositor-friendly motion (transform + opacity only) */
  @media (prefers-reduced-motion: no-preference) {
    .still-waters-triptych :global(.anim-float) {
      animation: swFloatGentle var(--dur, 5.6s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-hover) {
      animation: swHoverBob var(--dur, 3.2s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-ripple-1) {
      animation: swRippleExpand 4.2s ease-out infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-ripple-2) {
      animation: swRippleExpand 4.2s ease-out 1.4s infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-ripple-3) {
      animation: swRippleExpand 4.2s ease-out 2.8s infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-wave) {
      animation: swWaveDrift 5.4s ease-in-out infinite;
    }

    .still-waters-triptych :global(.anim-wave-rev) {
      animation: swWaveDriftRev 6.2s ease-in-out infinite;
    }

    .still-waters-triptych :global(.anim-sparkle) {
      animation: swSparkleTwinkle var(--dur, 3.4s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-halo-spin) {
      animation: swHaloSpin var(--dur, 52s) linear infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-halo-spin-rev) {
      animation: swHaloSpinRev var(--dur, 44s) linear infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-sunbeam) {
      animation: swSunbeamSweep 9s ease-in-out infinite;
    }

    .still-waters-triptych :global(.anim-glass-pulse) {
      animation: swGlassPulse var(--dur, 5.4s) ease-in-out var(--delay, 0s) infinite;
    }

    .still-waters-triptych :global(.anim-firefly) {
      animation: swFireflyRise var(--dur, 5s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-drift-down) {
      animation: swDriftDown var(--dur, 6.2s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-reed) {
      animation: swReedSway var(--dur, 5.8s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: bottom center;
    }

    .still-waters-triptych :global(.anim-reflect) {
      animation: swReflectShimmer 4.5s ease-in-out infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-flutter) {
      animation: swWingFlutter var(--dur, 0.24s) ease-in-out var(--delay, 0s) infinite alternate;
      transform-box: fill-box;
      transform-origin: var(--origin, right bottom);
    }

    .still-waters-triptych :global(.anim-wing-breathe) {
      animation: swWingBreathe var(--dur, 4.4s) ease-in-out var(--delay, 0s) infinite;
      transform-box: fill-box;
      transform-origin: center;
    }

    .still-waters-triptych :global(.anim-beam) {
      animation: swBeamSweep var(--dur, 6.4s) ease-in-out infinite;
      transform-box: fill-box;
      transform-origin: left center;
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

    /* Generic focus/summon perk-up hook for all custom subjects */
    :global(.kf-shell.kf-breathing:not(.reduce-motion)) .still-waters-triptych :global(.sw-subject-attention) {
      animation: swSubjectAttention 620ms cubic-bezier(0.22, 1, 0.36, 1) both;
      transform-box: fill-box;
      transform-origin: center;
    }
  }

  /* Respect in-app Reduce Motion preference */
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-float),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-hover),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-ripple-1),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-ripple-2),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-ripple-3),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-wave),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-wave-rev),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-sparkle),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-halo-spin),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-halo-spin-rev),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-sunbeam),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-glass-pulse),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-firefly),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-drift-down),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-reed),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-reflect),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-flutter),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-wing-breathe),
  :global(.kf-shell.reduce-motion) .still-waters-triptych :global(.anim-beam) {
    animation: none !important;
  }

  @keyframes swFloatGentle {
    0%, 100% { transform: translateY(0px) rotate(0deg); }
    50% { transform: translateY(-2.4px) rotate(0.6deg); }
  }

  @keyframes swHoverBob {
    0%, 100% { transform: translateY(0px); }
    50% { transform: translateY(-4.5px); }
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

  @keyframes swHaloSpinRev {
    from { transform: rotate(360deg); }
    to { transform: rotate(0deg); }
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

  @keyframes swDriftDown {
    0% { transform: translate(-4px, -18px) rotate(-10deg); opacity: 0; }
    22% { opacity: 0.88; }
    80% { opacity: 0.65; }
    100% { transform: translate(8px, 24px) rotate(16deg); opacity: 0; }
  }

  @keyframes swReedSway {
    0%, 100% { transform: rotate(0deg); }
    50% { transform: rotate(2.2deg); }
  }

  @keyframes swReflectShimmer {
    0%, 100% { transform: scaleX(0.96); opacity: 0.4; }
    50% { transform: scaleX(1.06); opacity: 0.72; }
  }

  @keyframes swWingFlutter {
    0% { transform: rotate(-16deg) scaleY(0.92); opacity: 0.82; }
    100% { transform: rotate(18deg) scaleY(1.04); opacity: 1; }
  }

  @keyframes swWingBreathe {
    0%, 100% { transform: scaleX(1) scaleY(1); }
    50% { transform: scaleX(1.04) scaleY(0.97); }
  }

  @keyframes swBeamSweep {
    0%, 100% { transform: rotate(-7deg); opacity: 0.42; }
    50% { transform: rotate(7deg); opacity: 0.82; }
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

  @keyframes swSubjectAttention {
    0%, 100% { transform: translateY(0) scale(1); }
    28% { transform: translateY(-3px) scale(1.03); }
    62% { transform: translateY(0.8px) scale(0.99); }
  }
</style>
