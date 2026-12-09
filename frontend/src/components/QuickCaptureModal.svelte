<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { api } from '../lib/api';
  import type { AIConfig, AIStatus, Priority } from '../lib/types';
  import { attachLightDismissFallback } from '../lib/dialog';
  import { MODAL_RETRACT_MS, prefersReducedMotion } from '../lib/cornerReveal';
  import { DEFAULT_AI_CONFIG, validateAIEndpoint } from '../lib/motion';

  interface Props {
    open: boolean;
    reduceMotion?: boolean;
    defaultStatus: string;
    projectName: string;
    projectCount: number;
    aiConfig: AIConfig;
    onClose: () => void;
    onCapture: (rawContext: string, defaultStatus: string) => Promise<void>;
    onCaptureNote: (rawContext: string) => Promise<void>;
    onSaveAIConfig: (cfg: AIConfig) => Promise<void>;
  }

  let {
    open,
    reduceMotion = false,
    defaultStatus,
    projectName,
    projectCount,
    aiConfig,
    onClose,
    onCapture,
    onCaptureNote,
    onSaveAIConfig,
  }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let textareaEl: HTMLTextAreaElement | undefined = $state();
  let closing = $state(false);
  let closeTimer: number | undefined;

  let rawContext = $state('');
  let processing = $state(false);
  let showSettings = $state(false);
  let aiStatus = $state<AIStatus | null>(null);
  let openCount = $state(0);

  // Typing-reactive bioluminescent circle rim shimmer
  let pulseEpoch = $state(0);
  let lastPulseAt = 0;

  type CaptureKind = 'task' | 'note';
  let selectedKind = $state<CaptureKind>('task');
  let selectedPriority = $state<Priority | ''>('');

  let editProvider = $state(DEFAULT_AI_CONFIG.provider);
  let editEndpoint = $state(DEFAULT_AI_CONFIG.endpoint);
  let editModel = $state(DEFAULT_AI_CONFIG.model);
  let editEnabled = $state(DEFAULT_AI_CONFIG.enabled);
  let endpointError = $state('');

  // Consistent orbital ellipse around pond mirror center (420, 274) in 840x600 viewBox
  const VIEW_W = 840;
  const VIEW_H = 600;
  const MIRROR_CX = 420;
  const MIRROR_CY = 274;
  const ORBIT_RX = 284;
  const ORBIT_RY = 248;

  function orbitPos(angleDeg: number): { left: string; top: string } {
    const rad = (angleDeg * Math.PI) / 180;
    const x = MIRROR_CX + Math.cos(rad) * ORBIT_RX;
    const y = MIRROR_CY + Math.sin(rad) * ORBIT_RY;
    return {
      left: `${((x / VIEW_W) * 100).toFixed(3)}%`,
      top: `${((y / VIEW_H) * 100).toFixed(3)}%`,
    };
  }

  const taskPos = orbitPos(164);
  const notePos = orbitPos(196);
  const aiOrbPos = orbitPos(-52);

  interface PriorityBud {
    id: Priority;
    label: string;
    color: string;
    deep: string;
    glow: string;
    tint: string;
    pos: { left: string; top: string };
  }

  const priorityBuds: PriorityBud[] = [
    {
      id: 'critical',
      label: 'Critical',
      color: '#e65d38',
      deep: '#781d18',
      glow: 'rgba(230, 93, 56, 0.72)',
      tint: 'rgba(230, 93, 56, 0.16)',
      pos: orbitPos(-27),
    },
    {
      id: 'high',
      label: 'High',
      color: '#f6d388',
      deep: '#8a5d1c',
      glow: 'rgba(246, 211, 136, 0.72)',
      tint: 'rgba(246, 211, 136, 0.15)',
      pos: orbitPos(-9),
    },
    {
      id: 'medium',
      label: 'Medium',
      color: '#46d9ec',
      deep: '#0c5864',
      glow: 'rgba(70, 217, 236, 0.72)',
      tint: 'rgba(70, 217, 236, 0.16)',
      pos: orbitPos(9),
    },
    {
      id: 'low',
      label: 'Low',
      color: '#6bb594',
      deep: '#1b5845',
      glow: 'rgba(107, 181, 148, 0.72)',
      tint: 'rgba(107, 181, 148, 0.15)',
      pos: orbitPos(27),
    },
  ];

  // 14 asymmetrically tilted, varied-scale stained-glass leaves looping around the halo
  interface HaloLeaf {
    angle: number;
    dist: number;
    tilt: number;
    scale: number;
    grad: string;
  }

  const haloLeaves: HaloLeaf[] = [
    { angle: -158, dist: 208, tilt: 16, scale: 1.08, grad: 'capPadEmerald' },
    { angle: -136, dist: 214, tilt: 22, scale: 0.94, grad: 'capGlassCerulean' },
    { angle: -112, dist: 208, tilt: 14, scale: 1.15, grad: 'capGlassAmber' },
    { angle: -86, dist: 202, tilt: 18, scale: 0.9, grad: 'capGlassAmethyst' },
    { angle: -62, dist: 212, tilt: 25, scale: 1.12, grad: 'capPadEmerald' },
    { angle: -38, dist: 216, tilt: 15, scale: 0.96, grad: 'capGlassCerulean' },
    { angle: -16, dist: 210, tilt: 20, scale: 1.06, grad: 'capGlassAmber' },
    { angle: 12, dist: 214, tilt: 24, scale: 0.92, grad: 'capGlassAmethyst' },
    { angle: 36, dist: 210, tilt: 18, scale: 1.14, grad: 'capPadEmerald' },
    { angle: 64, dist: 218, tilt: 22, scale: 0.92, grad: 'capGlassCerulean' },
    { angle: 94, dist: 212, tilt: 14, scale: 1.04, grad: 'capGlassAmber' },
    { angle: 126, dist: 216, tilt: 20, scale: 0.96, grad: 'capGlassAmethyst' },
    { angle: 156, dist: 210, tilt: 16, scale: 1.1, grad: 'capPadEmerald' },
    { angle: 182, dist: 214, tilt: 24, scale: 0.92, grad: 'capGlassCerulean' },
  ];

  // Outward-spread veined lily pads framing the lower pond margin
  const lilyPads = [
    { cx: 170, cy: 466, rx: 66, ry: 26, rot: -16, grad: 'capPadEmerald', flip: 1 },
    { cx: 670, cy: 460, rx: 68, ry: 27, rot: 14, grad: 'capPadEmerald', flip: -1 },
    { cx: 270, cy: 504, rx: 50, ry: 20, rot: 8, grad: 'capPadTeal', flip: 1 },
    { cx: 570, cy: 502, rx: 50, ry: 20, rot: -8, grad: 'capPadTeal', flip: -1 },
  ];

  const flankingLotuses = [
    { cx: 160, cy: 450, scale: 0.94, grad: 'capLotusIvory', delay: 200 },
    { cx: 680, cy: 446, scale: 0.94, grad: 'capLotusCrimson', delay: 250 },
  ];

  const activeAuraTint = $derived(
    priorityBuds.find((b) => b.id === selectedPriority)?.tint ?? 'rgba(70, 217, 236, 0.11)'
  );

  const distillTooltip = $derived.by(() => {
    if (selectedKind === 'note') {
      return `Inscribe General Note${projectName ? ` (${projectName})` : ''} · ⌘↵`;
    }
    const projPart = `${projectCount} project${projectCount === 1 ? '' : 's'}${projectName ? ` (${projectName})` : ''}`;
    const prioPart = selectedPriority ? ` · ${selectedPriority}` : '';
    return `Auto-route across ${projPart}${prioPart} · ⌘↵`;
  });

  const aiTooltip = $derived(
    aiStatus?.available
      ? `Local AI · ${aiStatus.model}`
      : 'Local AI · Fallback (click to configure)'
  );

  function triggerTypingEffect() {
    if (prefersReducedMotion(reduceMotion)) return;
    const now = Date.now();
    if (now - lastPulseAt < 180) return;
    lastPulseAt = now;
    pulseEpoch += 1;
  }

  function requestAnimatedClose() {
    if (!dialogEl || !dialogEl.open || closing) return;
    if (prefersReducedMotion(reduceMotion)) {
      dialogEl.close();
      return;
    }
    closing = true;
    if (closeTimer !== undefined) window.clearTimeout(closeTimer);
    closeTimer = window.setTimeout(() => {
      closeTimer = undefined;
      closing = false;
      if (dialogEl?.open) dialogEl.close();
    }, MODAL_RETRACT_MS);
  }

  onMount(() => {
    if (!dialogEl) return;
    return attachLightDismissFallback(dialogEl, requestAnimatedClose);
  });

  onDestroy(() => {
    if (closeTimer !== undefined) window.clearTimeout(closeTimer);
  });

  $effect(() => {
    if (!dialogEl) return;
    if (open && !dialogEl.open) {
      untrack(() => {
        if (closeTimer !== undefined) {
          window.clearTimeout(closeTimer);
          closeTimer = undefined;
        }
        closing = false;
        rawContext = '';
        processing = false;
        showSettings = false;
        endpointError = '';
        selectedKind = 'task';
        selectedPriority = '';
        pulseEpoch = 0;
        editProvider = aiConfig.provider || DEFAULT_AI_CONFIG.provider;
        editEndpoint = aiConfig.endpoint || DEFAULT_AI_CONFIG.endpoint;
        editModel = aiConfig.model || DEFAULT_AI_CONFIG.model;
        editEnabled = aiConfig.enabled ?? DEFAULT_AI_CONFIG.enabled;
        openCount += 1;
        dialogEl?.showModal();
        queueMicrotask(() => textareaEl?.focus());
        api
          .getAIStatus()
          .then((st) => (aiStatus = st))
          .catch(() => (aiStatus = null));
      });
    } else if (!open && dialogEl.open && !closing) {
      requestAnimatedClose();
    }
  });

  function handleCancel(e: Event) {
    e.preventDefault();
    if (showSettings) {
      showSettings = false;
      queueMicrotask(() => textareaEl?.focus());
      return;
    }
    requestAnimatedClose();
  }

  function handleClose() {
    closing = false;
    if (dialogEl) dialogEl.returnValue = '';
    if (open) onClose();
  }

  async function submitCapture() {
    const trimmed = rawContext.trim();
    if (!trimmed || processing) return;
    processing = true;
    try {
      if (selectedKind === 'note') {
        await onCaptureNote(trimmed);
      } else {
        const payload = selectedPriority ? `[priority:${selectedPriority}] ${trimmed}` : trimmed;
        await onCapture(payload, defaultStatus || 'ready');
      }
      requestAnimatedClose();
    } finally {
      processing = false;
    }
  }

  function handleFormSubmit(e: SubmitEvent) {
    e.preventDefault();
    submitCapture();
  }

  function handleKeyDown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
      e.preventDefault();
      submitCapture();
    }
  }

  async function saveSettings() {
    const validEndpoint = validateAIEndpoint(editEndpoint);
    if (!validEndpoint) {
      endpointError = 'Enter a valid http:// or https:// URL';
      return;
    }
    endpointError = '';
    try {
      await onSaveAIConfig({
        enabled: editEnabled,
        provider: editProvider,
        endpoint: validEndpoint,
        model: editModel.trim(),
      });
      aiStatus = await api.getAIStatus().catch(() => null);
      showSettings = false;
      queueMicrotask(() => textareaEl?.focus());
    } catch (err) {
      endpointError = `Could not save: ${err}`;
    }
  }
</script>

<dialog
  bind:this={dialogEl}
  class="capture-stage-dialog kf-corner-modal kf-corner-tr"
  class:is-closing={closing}
  aria-labelledby="capture-title"
  closedby="any"
  oncancel={handleCancel}
  onclose={handleClose}
>
  <h1 id="capture-title" class="visually-hidden">Capture Context</h1>

  {#if open || closing}
    {#key openCount}
    <form
      class="capture-cosmos"
      class:is-processing={processing}
      class:motion-off={reduceMotion}
      onsubmit={handleFormSubmit}
    >
      <!-- Mucha Nymphéas Halo: Multi-Layer Art Nouveau Water-Lily Mirror SVG -->
      <svg
        class="nympheas-halo-svg"
        viewBox="0 0 840 600"
        preserveAspectRatio="xMidYMid meet"
        aria-hidden="true"
      >
        <defs>
          <linearGradient id="capGoldCame" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="#fff0bc" />
            <stop offset="38%" stop-color="#f6d388" />
            <stop offset="72%" stop-color="#c48a34" />
            <stop offset="100%" stop-color="#7c521b" />
          </linearGradient>
          <linearGradient id="capPondDeep" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="rgba(14, 44, 52, 0.94)" />
            <stop offset="52%" stop-color="rgba(7, 22, 28, 0.97)" />
            <stop offset="100%" stop-color="rgba(11, 32, 36, 0.98)" />
          </linearGradient>
          <linearGradient id="capPadEmerald" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(64, 186, 142, 0.72)" />
            <stop offset="55%" stop-color="rgba(26, 112, 94, 0.82)" />
            <stop offset="100%" stop-color="rgba(10, 56, 56, 0.90)" />
          </linearGradient>
          <linearGradient id="capPadTeal" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(70, 217, 236, 0.52)" />
            <stop offset="60%" stop-color="rgba(18, 98, 108, 0.78)" />
            <stop offset="100%" stop-color="rgba(8, 44, 54, 0.88)" />
          </linearGradient>
          <linearGradient id="capLotusCrimson" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#ffbe9e" />
            <stop offset="45%" stop-color="#d64e52" />
            <stop offset="100%" stop-color="#6e1a24" />
          </linearGradient>
          <linearGradient id="capLotusIvory" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#fff8e4" />
            <stop offset="55%" stop-color="#f0d59c" />
            <stop offset="100%" stop-color="#8c6838" />
          </linearGradient>
          <linearGradient id="capGlassAmethyst" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(176, 136, 224, 0.68)" />
            <stop offset="100%" stop-color="rgba(74, 46, 116, 0.76)" />
          </linearGradient>
          <linearGradient id="capGlassAmber" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(255, 224, 142, 0.70)" />
            <stop offset="100%" stop-color="rgba(182, 110, 36, 0.72)" />
          </linearGradient>
          <linearGradient id="capGlassCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(84, 228, 244, 0.68)" />
            <stop offset="100%" stop-color="rgba(16, 96, 114, 0.78)" />
          </linearGradient>
          <radialGradient id="capMoodAura" cx="50%" cy="46%" r="50%">
            <stop offset="0%" stop-color={activeAuraTint} />
            <stop offset="68%" stop-color="rgba(246, 211, 136, 0.06)" />
            <stop offset="100%" stop-color="transparent" />
          </radialGradient>
        </defs>

        <!-- LAYER 0 (Backmost): Priority-tinted Ambient Pond Aura -->
        <ellipse class="halo-aura" cx="420" cy="274" rx="374" ry="270" fill="url(#capMoodAura)" />

        <!-- LAYER 1 (Strictly Behind All Petals, Mirror, & Pads): Smooth Asymmetrical Loopy Gold Ring -->
        <g class="back-whiplash" opacity="0.88">
          <path
            class="anim-stem"
            pathLength="1200"
            d="M172 448
               C92 384, 72 246, 128 134
               C168 54, 248 22, 314 38
               C352 48, 356 84, 326 88
               C294 92, 286 52, 336 30
               C408 -2, 548 16, 646 92
               C738 164, 756 302, 704 402
               C674 460, 616 492, 578 468
               C550 450, 568 416, 600 426
               C632 436, 634 484, 572 508
               C482 544, 266 522, 172 448 Z"
            fill="none"
            stroke="url(#capGoldCame)"
            stroke-width="2.3"
            stroke-linecap="round"
          />
          <path
            class="anim-stem"
            style="animation-delay: 120ms"
            pathLength="1200"
            d="M116 320
               C86 218, 146 82, 264 42
               C394 -2, 572 34, 672 146
               C748 232, 742 368, 654 452
               C586 518, 464 548, 344 532
               C232 516, 144 420, 116 320 Z"
            fill="none"
            stroke="rgba(246, 211, 136, 0.36)"
            stroke-width="1.2"
          />
        </g>

        <!-- LAYER 2: 14 Asymmetrically Tilted & Veined Stained-Glass Leaves (outer <g> positions, inner <g> animates for WKWebView) -->
        <g>
          {#each haloLeaves as leaf, idx}
            {@const rad = (leaf.angle * Math.PI) / 180}
            {@const lx = MIRROR_CX + Math.cos(rad) * leaf.dist}
            {@const ly = MIRROR_CY + Math.sin(rad) * (leaf.dist * 0.94)}
            {@const rot = leaf.angle + 90 + leaf.tilt}
            <g transform="translate({lx.toFixed(1)} {ly.toFixed(1)}) rotate({rot.toFixed(1)}) scale({leaf.scale})">
              <g class="anim-leaf" style="animation-delay: {70 + idx * 24}ms">
                <path
                  d="M0 16 C-18 4, -22 -22, -4 -44 C4 -54, 10 -56, 12 -52 C22 -30, 18 2, 0 16 Z"
                  fill="url(#{leaf.grad})"
                  stroke="url(#capGoldCame)"
                  stroke-width="1.35"
                  opacity="0.84"
                />
                <path
                  d="M0 14 C-1 -6, 2 -28, 9 -49"
                  fill="none"
                  stroke="rgba(255, 240, 188, 0.75)"
                  stroke-width="0.95"
                />
                <path
                  d="M0 2 C-7 -4, -12 -10, -14 -16 M1 -10 C-6 -16, -11 -22, -12 -28 M3 -23 C-3 -28, -6 -34, -6 -39"
                  fill="none"
                  stroke="rgba(255, 240, 188, 0.48)"
                  stroke-width="0.65"
                />
                <path
                  d="M1 0 C8 -5, 13 -11, 15 -18 M2 -12 C9 -17, 13 -23, 14 -30 M4 -24 C9 -29, 12 -34, 12 -40"
                  fill="none"
                  stroke="rgba(255, 240, 188, 0.48)"
                  stroke-width="0.65"
                />
                <circle cx="5" cy="-35" r="1.7" fill="rgba(255, 250, 230, 0.72)" />
              </g>
            </g>
          {/each}
        </g>

        <!-- LAYER 3: Inner Pond-Mirror Aperture + Bioluminescent Circle Typing Shimmer -->
        <ellipse
          class="anim-stem mirror-bezel"
          pathLength="1200"
          cx={MIRROR_CX}
          cy={MIRROR_CY}
          rx="194"
          ry="184"
          fill="url(#capPondDeep)"
          stroke="url(#capGoldCame)"
          stroke-width="2.8"
        />
        {#key pulseEpoch}
          <ellipse
            class="rim-shimmer"
            class:is-pulsing={pulseEpoch > 0}
            cx={MIRROR_CX}
            cy={MIRROR_CY}
            rx="184"
            ry="174"
            fill="none"
            stroke="#46d9ec"
            stroke-opacity="0.35"
            stroke-width="1.6"
          />
          <g class="crest-glint" class:is-pulsing={pulseEpoch > 0}>
            <path
              d="M420 72 A16 16 0 1 0 420 104 A11.5 11.5 0 1 1 420 72 Z"
              fill="#fff0bc"
              stroke="#dca248"
              stroke-width="1"
            />
            <circle cx="426" cy="88" r="3" fill="#46d9ec" />
          </g>
        {/key}

        <!-- LAYER 4: Outward-Spread Veined Lily Pads & Twin Blooming Lotuses -->
        {#each lilyPads as pad}
          <g transform="translate({pad.cx} {pad.cy}) rotate({pad.rot}) scale({pad.flip} 1)">
            <path
              d="M0 0 L{-pad.rx * 0.92} {-pad.ry * 0.25} A{pad.rx} {pad.ry} 0 1 1 {-pad.rx * 0.88} {pad.ry * 0.34} Z"
              fill="url(#{pad.grad})"
              stroke="url(#capGoldCame)"
              stroke-width="1.35"
            />
            <g stroke="rgba(246, 211, 136, 0.44)" stroke-width="0.7" fill="none">
              <path d="M0 0 Q{pad.rx * 0.45} {-pad.ry * 0.25}, {pad.rx * 0.88} {-pad.ry * 0.2}" />
              <path d="M0 0 Q{pad.rx * 0.5} {pad.ry * 0.25}, {pad.rx * 0.85} {pad.ry * 0.3}" />
              <path d="M0 0 Q{pad.rx * 0.1} {-pad.ry * 0.55}, {pad.rx * 0.2} {-pad.ry * 0.9}" />
              <path d="M0 0 Q{-pad.rx * 0.35} {-pad.ry * 0.52}, {-pad.rx * 0.45} {-pad.ry * 0.82}" />
              <path d="M0 0 Q{pad.rx * 0.05} {pad.ry * 0.55}, {pad.rx * 0.18} {pad.ry * 0.9}" />
              <path d="M0 0 Q{-pad.rx * 0.35} {pad.ry * 0.5}, {-pad.rx * 0.48} {pad.ry * 0.82}" />
            </g>
            <circle cx={pad.rx * 0.38} cy={-pad.ry * 0.14} r="2.2" fill="rgba(255, 255, 255, 0.65)" />
          </g>
        {/each}

        {#each flankingLotuses as lotus}
          <g transform="translate({lotus.cx} {lotus.cy}) scale({lotus.scale})">
            <g class="anim-leaf" style="animation-delay: {lotus.delay}ms">
              <path d="M0 10 C-26 8, -42 -4, -46 -18 C-30 -16, -14 -8, 0 10 Z" fill="url(#capPadEmerald)" stroke="#f6d388" stroke-width="0.9" />
              <path d="M0 10 C26 8, 42 -4, 46 -18 C30 -16, 14 -8, 0 10 Z" fill="url(#capPadEmerald)" stroke="#f6d388" stroke-width="0.9" />
              <path d="M0 8 C-24 2, -36 -18, -32 -34 C-18 -26, -6 -10, 0 8 Z" fill="url(#{lotus.grad})" stroke="#ffe9ad" stroke-width="1" />
              <path d="M0 8 C24 2, 36 -18, 32 -34 C18 -26, 6 -10, 0 8 Z" fill="url(#{lotus.grad})" stroke="#ffe9ad" stroke-width="1" />
              <path d="M0 8 C-18 -2, -24 -26, -16 -42 C-6 -30, -2 -14, 0 8 Z" fill="url(#{lotus.grad})" stroke="#fff0bc" stroke-width="1.1" />
              <path d="M0 8 C18 -2, 24 -26, 16 -42 C6 -30, 2 -14, 0 8 Z" fill="url(#{lotus.grad})" stroke="#fff0bc" stroke-width="1.1" />
              <path d="M0 8 C-11 -10, -10 -32, 0 -48 C10 -32, 11 -10, 0 8 Z" fill="url(#{lotus.grad})" stroke="#fff0bc" stroke-width="1.2" />
              <path d="M0 6 L0 -40 M-2 5 C-10 -12, -14 -24, -15 -36 M2 5 C10 -12, 14 -24, 15 -36" stroke="rgba(255, 240, 188, 0.48)" stroke-width="0.6" fill="none" />
              <circle cx="0" cy="-6" r="4.5" fill="#ffe9ad" stroke="#dca248" stroke-width="0.8" />
              <circle cx="-6" cy="-4" r="2" fill="#fff0bc" />
              <circle cx="6" cy="-4" r="2" fill="#fff0bc" />
              <circle cx="-3" cy="-10" r="1.8" fill="#46d9ec" />
              <circle cx="3" cy="-10" r="1.8" fill="#46d9ec" />
            </g>
          </g>
        {/each}
      </svg>

      <!-- Left Orbit: Enlarged Ornate Art Nouveau Stained-Glass Kind Brooches (Task & Note) -->
      <div
        class="orbit-slot whisper-wrap"
        style="left: {taskPos.left}; top: {taskPos.top};"
      >
        <button
          type="button"
          class="jewel-ctrl"
          aria-label="Capture as Task"
          aria-pressed={selectedKind === 'task'}
          onclick={() => {
            selectedKind = 'task';
            textareaEl?.focus();
          }}
        >
          <svg width="56" height="56" viewBox="0 0 56 56" fill="none" aria-hidden="true">
            <!-- Ornate scalloped bronze brooch bezel -->
            <path
              d="M28 4 C38 8, 48 16, 50 28 C48 40, 38 48, 28 52 C18 48, 8 40, 6 28 C8 16, 18 8, 28 4 Z"
              fill={selectedKind === 'task' ? 'rgba(18, 82, 96, 0.92)' : 'rgba(8, 24, 30, 0.94)'}
              stroke={selectedKind === 'task' ? '#46d9ec' : '#dca248'}
              stroke-width={selectedKind === 'task' ? '2.2' : '1.5'}
              style={selectedKind === 'task' ? 'filter: drop-shadow(0 0 12px rgba(70, 217, 236, 0.65));' : ''}
            />
            <!-- Inner leaded stained-glass quatrefoil frame -->
            <path
              d="M28 10 C35 14, 42 20, 44 28 C42 36, 35 42, 28 46 C21 42, 14 36, 12 28 C14 20, 21 14, 28 10 Z"
              fill={selectedKind === 'task' ? 'rgba(70, 217, 236, 0.28)' : 'rgba(14, 38, 44, 0.85)'}
              stroke="rgba(255, 240, 188, 0.72)"
              stroke-width="1"
            />
            <!-- Four-point radiant Art Nouveau star-crest -->
            <path
              d="M28 15 L31.2 24.8 L41 28 L31.2 31.2 L28 41 L24.8 31.2 L15 28 L24.8 24.8 Z"
              fill={selectedKind === 'task' ? '#fff8e4' : '#f6d388'}
              stroke="#dca248"
              stroke-width="0.8"
            />
            <circle cx="28" cy="28" r="3" fill={selectedKind === 'task' ? '#46d9ec' : '#1ea8b8'} />
            <!-- Apex & base gold beads -->
            <circle cx="28" cy="5.5" r="2" fill="#fff0bc" />
            <circle cx="28" cy="50.5" r="2" fill="#fff0bc" />
          </svg>
        </button>
        <span class="whisper-tip">Task</span>
      </div>

      <div
        class="orbit-slot whisper-wrap"
        style="left: {notePos.left}; top: {notePos.top};"
      >
        <button
          type="button"
          class="jewel-ctrl"
          aria-label="Capture as General Note"
          aria-pressed={selectedKind === 'note'}
          onclick={() => {
            selectedKind = 'note';
            textareaEl?.focus();
          }}
        >
          <svg width="56" height="56" viewBox="0 0 56 56" fill="none" aria-hidden="true">
            <path
              d="M28 4 C38 8, 48 16, 50 28 C48 40, 38 48, 28 52 C18 48, 8 40, 6 28 C8 16, 18 8, 28 4 Z"
              fill={selectedKind === 'note' ? 'rgba(92, 58, 134, 0.90)' : 'rgba(8, 24, 30, 0.94)'}
              stroke={selectedKind === 'note' ? '#ffe9ad' : '#dca248'}
              stroke-width={selectedKind === 'note' ? '2.2' : '1.5'}
              style={selectedKind === 'note' ? 'filter: drop-shadow(0 0 12px rgba(176, 136, 224, 0.65));' : ''}
            />
            <path
              d="M28 10 C35 14, 42 20, 44 28 C42 36, 35 42, 28 46 C21 42, 14 36, 12 28 C14 20, 21 14, 28 10 Z"
              fill={selectedKind === 'note' ? 'rgba(176, 136, 224, 0.30)' : 'rgba(14, 38, 44, 0.85)'}
              stroke="rgba(255, 240, 188, 0.72)"
              stroke-width="1"
            />
            <!-- Illuminated botanical feather / leaf fleuron -->
            <path
              d="M19 37 C22 25, 29 18, 38 17 C36 27, 29 35, 19 37 Z"
              fill={selectedKind === 'note' ? '#fff8e4' : '#f6d388'}
              stroke="#dca248"
              stroke-width="0.9"
            />
            <path d="M17 39 C23 32, 30 24, 37 18" stroke="#6e4b1c" stroke-width="1.2" stroke-linecap="round" />
            <circle cx="28" cy="5.5" r="2" fill="#fff0bc" />
            <circle cx="28" cy="50.5" r="2" fill="#fff0bc" />
          </svg>
        </button>
        <span class="whisper-tip">Note</span>
      </div>

      <!-- Right Orbit: 4 Enlarged Faceted Art Nouveau Priority Cabochon Medallions (Equidistant from Center) -->
      {#each priorityBuds as bud (bud.id)}
        {@const active = selectedPriority === bud.id}
        <div
          class="orbit-slot whisper-wrap"
          class:is-dimmed={selectedKind === 'note'}
          style="left: {bud.pos.left}; top: {bud.pos.top};"
        >
          <button
            type="button"
            class="jewel-ctrl"
            aria-label="{bud.label} priority"
            aria-pressed={active}
            disabled={selectedKind === 'note'}
            onclick={() => {
              selectedPriority = active ? '' : bud.id;
              textareaEl?.focus();
            }}
          >
            <svg width="48" height="48" viewBox="0 0 48 48" fill="none" aria-hidden="true">
              <!-- Sculpted Art Nouveau bronze calyx frame -->
              <path
                d="M24 3 C31 9, 39 16, 39 25 C39 34, 32 42, 24 45 C16 42, 9 34, 9 25 C9 16, 17 9, 24 3 Z"
                fill="rgba(8, 24, 30, 0.94)"
                stroke={active ? '#fff0bc' : 'rgba(246, 211, 136, 0.72)'}
                stroke-width={active ? '2' : '1.4'}
                style={active ? `filter: drop-shadow(0 0 11px ${bud.glow});` : ''}
              />
              <!-- Faceted stained-glass jewel body -->
              <path
                d="M24 9 C29 14, 34 19, 34 25 C34 31.5, 29.5 37, 24 39.5 C18.5 37, 14 31.5, 14 25 C14 19, 19 14, 24 9 Z"
                fill={active ? bud.color : bud.deep}
                stroke={active ? '#fff8e4' : bud.color}
                stroke-width="1.2"
              />
              <!-- Internal leaded-glass diamond facet -->
              <path
                d="M24 13 L29.5 25 L24 36 L18.5 25 Z"
                fill={active ? 'rgba(255, 255, 255, 0.28)' : bud.color}
                opacity={active ? '0.95' : '0.72'}
                stroke="rgba(255, 240, 188, 0.7)"
                stroke-width="0.8"
              />
              <!-- Specular jewel glint -->
              <ellipse cx="21" cy="21" rx="2" ry="3.5" fill="rgba(255, 255, 255, 0.58)" transform="rotate(-14 21 21)" />
              <!-- Crown & base gold filigree dots -->
              <circle cx="24" cy="4.5" r="1.8" fill="#fff0bc" />
              <circle cx="24" cy="43.5" r="1.6" fill="#dca248" />
            </svg>
          </button>
          <span class="whisper-tip">{bud.label}</span>
        </div>
      {/each}

      <!-- Upper-Right Orbit: Enlarged Tiffany Sun-Moon Astrolabe AI Button + Anchored Popover -->
      <div
        class="orbit-slot ai-orbit-slot whisper-wrap"
        class:popover-open={showSettings}
        style="left: {aiOrbPos.left}; top: {aiOrbPos.top};"
      >
        <button
          type="button"
          class="jewel-ctrl"
          aria-label="Configure local AI model"
          aria-expanded={showSettings}
          onclick={() => (showSettings = !showSettings)}
        >
          <svg width="58" height="58" viewBox="0 0 58 58" fill="none" aria-hidden="true">
            <!-- Rotating brass astrolabe halo -->
            <g class="ai-orbit-ring" class:is-fast={processing}>
              <circle
                cx="29"
                cy="29"
                r="25"
                stroke="rgba(246, 211, 136, 0.65)"
                stroke-width="1.15"
                stroke-dasharray="4 4"
              />
              <circle cx="29" cy="4" r="2.3" fill="#fff0bc" />
              <circle cx="54" cy="29" r="2" fill={aiStatus?.available ? '#46d9ec' : '#dca248'} />
              <circle cx="29" cy="54" r="1.8" fill="#f6d388" />
              <circle cx="4" cy="29" r="1.8" fill="#f6d388" />
            </g>
            <!-- Scalloped stained-glass medallion bezel -->
            <circle
              cx="29"
              cy="29"
              r="18.5"
              fill="rgba(8, 24, 30, 0.95)"
              stroke={showSettings ? '#46d9ec' : '#f6d388'}
              stroke-width="1.8"
            />
            <!-- Gilded crescent moon cradling the core -->
            <path
              d="M17 36 C13 27, 17 16, 28 14 C21 19, 20 31, 28 39 C23 40, 19 39, 17 36 Z"
              fill="#f6d388"
              opacity="0.92"
            />
            <!-- Luminous stained-glass iris core -->
            <circle
              cx="31"
              cy="29"
              r="9.2"
              fill={aiStatus?.available ? 'rgba(70, 217, 236, 0.80)' : 'rgba(220, 162, 72, 0.78)'}
              stroke="#fff0bc"
              stroke-width="1.2"
              style={aiStatus?.available
                ? 'filter: drop-shadow(0 0 9px rgba(70, 217, 236, 0.8));'
                : 'filter: drop-shadow(0 0 8px rgba(220, 162, 72, 0.7));'}
            />
            <path
              d="M31 22.5 L32.6 27.4 L37.5 29 L32.6 30.6 L31 35.5 L29.4 30.6 L24.5 29 L29.4 27.4 Z"
              fill="#fff8e4"
            />
          </svg>
        </button>
        <span class="whisper-tip">{aiTooltip}</span>

        <!-- Anchored AI Model Picker Popover (appears beside the model button without shifting prompt text) -->
        {#if showSettings}
          <div class="ai-settings-popover" role="dialog" aria-label="Local AI model settings">
            <div class="ai-settings-head">
              <span>✦ Local AI · {aiStatus?.available ? aiStatus.model : 'Fallback'}</span>
              <button
                type="button"
                class="ai-close-btn"
                aria-label="Close AI settings"
                onclick={() => {
                  showSettings = false;
                  queueMicrotask(() => textareaEl?.focus());
                }}
              >
                ✕
              </button>
            </div>
            <div class="settings-row">
              <label class="field">
                <span class="field-label">Provider</span>
                <select bind:value={editProvider} class="kf-select">
                  <option value="ollama">Ollama</option>
                  <option value="openai">OpenAI-compatible</option>
                </select>
              </label>
              <label class="field">
                <span class="field-label">Model</span>
                <input bind:value={editModel} class="kf-input" type="text" placeholder="qwen2.5:1.5b" />
              </label>
            </div>
            <div class="settings-row">
              <label class="field">
                <span class="field-label">Endpoint</span>
                <input
                  bind:value={editEndpoint}
                  class="kf-input"
                  type="url"
                  placeholder="http://127.0.0.1:11434"
                />
              </label>
              <button type="button" class="kf-btn kf-btn-primary save-ai-btn" onclick={saveSettings}>
                Save
              </button>
            </div>
            {#if endpointError}
              <p class="ai-hint" role="alert">{endpointError}</p>
            {:else if aiStatus?.message}
              <p class="ai-hint">{aiStatus.message}</p>
            {/if}
          </div>
        {/if}
      </div>

      <!-- Center Pond-Mirror Writing Surface (Centered, Zero PowerPoint Chrome) -->
      <div class="pond-writing-aperture">
        <label for="capture-context-input" class="visually-hidden">
          Capture context for one or more tickets
        </label>
        <textarea
          id="capture-context-input"
          bind:this={textareaEl}
          bind:value={rawContext}
          class="pond-textarea"
          rows="6"
          disabled={processing}
          placeholder={selectedKind === 'note'
            ? 'Make a lasting note for this project'
            : 'Drop a thought into the still water'}
          oninput={triggerTypingEffect}
          onkeydown={handleKeyDown}
        ></textarea>
      </div>

      <!-- Bottom Outward Blooming Lotus Submit Clasp -->
      <div class="distill-clasp-anchor whisper-wrap">
        <button
          type="submit"
          class="jewel-ctrl distill-btn"
          disabled={processing || !rawContext.trim()}
          aria-label={selectedKind === 'note' ? 'Inscribe Note' : 'Distill Task'}
        >
          <svg width="182" height="58" viewBox="0 0 182 58" fill="none" aria-hidden="true">
            <path
              d="M14 34 C36 12, 68 6, 91 6 C114 6, 146 12, 168 34 C146 48, 114 52, 91 52 C68 52, 36 48, 14 34 Z"
              fill="rgba(8, 24, 30, 0.95)"
              stroke="#f6d388"
              stroke-width="2"
            />
            <path
              d="M22 33 C37 22, 53 18, 64 28 C52 36, 37 38, 22 33 Z"
              fill="#b83a44"
              stroke="#ffe9ad"
              stroke-width="0.9"
            />
            <path
              d="M160 33 C145 22, 129 18, 118 28 C130 36, 145 38, 160 33 Z"
              fill="#b83a44"
              stroke="#ffe9ad"
              stroke-width="0.9"
            />
            <ellipse
              cx="91"
              cy="29"
              rx="40"
              ry="15"
              fill="rgba(22, 86, 98, 0.76)"
              stroke="#fff0bc"
              stroke-width="1.25"
            />
            <text
              x="91"
              y="33.5"
              text-anchor="middle"
              fill="#fff8e4"
              class="clasp-label"
              font-size="14"
              letter-spacing="1.6"
            >
              {#if processing}
                {selectedKind === 'note' ? 'Saving…' : 'Distilling…'}
              {:else if selectedKind === 'note'}
                Inscribe
              {:else}
                Distill
              {/if}
            </text>
            <circle cx="91" cy="8" r="3.5" fill="#46d9ec" stroke="#fff0bc" stroke-width="1" />
          </svg>
        </button>
        <span class="whisper-tip">{distillTooltip}</span>
      </div>
    </form>
    {/key}
  {/if}
</dialog>

<style>
  .capture-stage-dialog {
    padding: 0;
    border: none;
    background: transparent;
    color: var(--kf-ivory);
    max-width: min(880px, 96vw);
    width: 100%;
    max-height: 94vh;
    overflow: visible;
    box-shadow: none;
  }

  .capture-stage-dialog[open] {
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .capture-stage-dialog::backdrop {
    background: radial-gradient(
      ellipse at 50% 50%,
      rgba(12, 22, 28, 0.56),
      rgba(4, 10, 14, 0.80)
    );
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .capture-cosmos {
    position: relative;
    width: min(840px, 100%, calc(90vh * 840 / 600));
    aspect-ratio: 840 / 600;
    max-height: 90vh;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .nympheas-halo-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    z-index: 0;
  }

  /* Entrance & Living Animations (opt-in when motion is allowed) */
  .anim-stem {
    stroke-dasharray: 1200;
    stroke-dashoffset: 0;
  }

  @media (prefers-reduced-motion: no-preference) {
    .capture-cosmos:not(.motion-off) .halo-aura {
      animation: capAuraIn 480ms ease-out both;
    }
    .capture-cosmos:not(.motion-off) .anim-stem {
      animation: capStemGrow 880ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    .capture-cosmos:not(.motion-off) .anim-leaf {
      transform-box: fill-box;
      transform-origin: center;
      animation: capLeafBloom 520ms cubic-bezier(0.16, 1, 0.3, 1) both;
    }
    .capture-cosmos:not(.motion-off) .rim-shimmer.is-pulsing {
      animation: capRimPulse 680ms ease-out;
    }
    .capture-cosmos:not(.motion-off) .crest-glint.is-pulsing {
      animation: capCrestGlint 680ms ease-out;
    }
    .capture-cosmos:not(.motion-off) .ai-orbit-ring {
      transform-box: fill-box;
      transform-origin: center;
      animation: capLanternOrbit 22s linear infinite;
    }
    .capture-cosmos:not(.motion-off) .ai-orbit-ring.is-fast {
      animation-duration: 2.6s;
    }
  }

  @keyframes capAuraIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }
  @keyframes capStemGrow {
    from { stroke-dashoffset: 1200; opacity: 0.12; }
    to { stroke-dashoffset: 0; opacity: 1; }
  }
  @keyframes capLeafBloom {
    from { opacity: 0; transform: scale(0.74); }
    to { opacity: 1; transform: scale(1); }
  }
  @keyframes capRimPulse {
    0% {
      stroke-opacity: 0.35;
      filter: drop-shadow(0 0 2px rgba(70, 217, 236, 0.2));
    }
    35% {
      stroke-opacity: 0.95;
      filter: drop-shadow(0 0 12px rgba(70, 217, 236, 0.8));
    }
    100% {
      stroke-opacity: 0.35;
      filter: drop-shadow(0 0 2px rgba(70, 217, 236, 0.2));
    }
  }
  @keyframes capCrestGlint {
    0% { filter: drop-shadow(0 0 2px rgba(255, 240, 188, 0.2)); }
    40% { filter: drop-shadow(0 0 14px rgba(255, 240, 188, 0.95)); }
    100% { filter: drop-shadow(0 0 2px rgba(255, 240, 188, 0.2)); }
  }
  @keyframes capLanternOrbit {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  /* Consistent Radial Orbital Slots */
  .orbit-slot {
    position: absolute;
    transform: translate(-50%, -50%);
    z-index: 20;
    transition: opacity 180ms ease;
  }

  .orbit-slot.is-dimmed {
    opacity: 0.26;
    pointer-events: none;
  }

  .ai-orbit-slot {
    z-index: 30;
  }

  /* Sculpted Art Nouveau SVG Controls */
  .jewel-ctrl {
    display: block;
    background: transparent;
    border: none;
    padding: 0;
    cursor: pointer;
    transition: transform 180ms cubic-bezier(0.16, 1, 0.3, 1), filter 180ms ease, opacity 160ms ease;
  }

  .jewel-ctrl:hover:not(:disabled) {
    transform: scale(1.1);
    filter: brightness(1.18) drop-shadow(0 0 10px rgba(246, 211, 136, 0.55));
  }

  .jewel-ctrl:active:not(:disabled) {
    transform: scale(0.95);
  }

  .jewel-ctrl:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 4px;
    border-radius: 999px;
  }

  .distill-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .clasp-label {
    font-family: var(--font-display);
  }

  /* Subtle hover whisper tooltips (every .whisper-wrap is already positioned via .orbit-slot or .distill-clasp-anchor) */
  .whisper-tip {
    position: absolute;
    bottom: calc(100% + 7px);
    left: 50%;
    transform: translateX(-50%) translateY(4px);
    opacity: 0;
    pointer-events: none;
    white-space: nowrap;
    padding: 3px 10px;
    border-radius: 999px;
    background: rgba(6, 18, 22, 0.96);
    border: 1px solid rgba(246, 211, 136, 0.58);
    color: var(--kf-ochre);
    font-family: var(--font-mono);
    font-size: 11px;
    letter-spacing: 0.04em;
    transition: opacity 140ms ease, transform 140ms ease;
    z-index: 40;
    box-shadow: 0 4px 14px rgba(0, 0, 0, 0.65);
  }

  .whisper-wrap:not(.popover-open):hover .whisper-tip,
  .whisper-wrap:not(.popover-open):focus-within .whisper-tip {
    opacity: 1;
    transform: translateX(-50%) translateY(0);
  }

  .distill-clasp-anchor {
    position: absolute;
    bottom: 2%;
    left: 50%;
    transform: translateX(-50%);
    z-index: 22;
  }

  /* Center Pond-Mirror Writing Aperture — aligned with inner mirror ellipse (cx=420, cy=274, rx=186, ry=176 in 840x600) */
  .pond-writing-aperture {
    position: absolute;
    left: 50%;
    top: 45.667%;
    transform: translate(-50%, -50%);
    z-index: 10;
    width: 44.286%;
    height: 58.667%;
    border-radius: 50%;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    align-items: center;
    mask-image: radial-gradient(
      ellipse 50% 50% at 50% 50%,
      #000 78%,
      rgba(0, 0, 0, 0.72) 88%,
      transparent 100%
    );
  }

  .pond-textarea {
    width: 100%;
    height: 100%;
    box-sizing: border-box;
    padding: 27% 13% 22%;
    background: transparent;
    border: none;
    outline: none;
    resize: none;
    color: var(--kf-ivory);
    caret-color: var(--kf-cerulean);
    font-family: var(--font-sans);
    font-size: 16px;
    line-height: 1.65;
    text-align: center;
    text-shadow: 0 1px 4px rgba(0, 0, 0, 0.85);
    overflow-y: auto;
    scrollbar-width: none;
  }

  .pond-textarea::-webkit-scrollbar {
    display: none;
  }

  .pond-textarea::placeholder {
    color: rgba(222, 210, 188, 0.48);
    font-style: italic;
    font-family: var(--font-display);
    text-align: center;
  }

  /* Floating AI Model Picker Popover anchored beside the Model Button */
  .ai-settings-popover {
    position: absolute;
    top: calc(100% + 10px);
    right: 0;
    width: 312px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 13px 14px 14px;
    border-radius: 16px;
    border: 1.5px solid rgba(246, 211, 136, 0.68);
    background:
      radial-gradient(ellipse at 20% 0%, rgba(70, 217, 236, 0.16), transparent 60%),
      radial-gradient(ellipse at 90% 100%, rgba(220, 162, 72, 0.14), transparent 55%),
      rgba(6, 18, 23, 0.97);
    box-shadow:
      0 18px 42px rgba(0, 0, 0, 0.8),
      0 0 24px rgba(70, 217, 236, 0.16),
      inset 0 0 0 3px rgba(220, 162, 72, 0.12),
      inset 0 1px 0 rgba(255, 240, 188, 0.36);
    z-index: 45;
  }

  .ai-settings-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 7px;
    border-bottom: 1px solid rgba(246, 211, 136, 0.24);
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--kf-ochre);
  }

  .ai-close-btn {
    background: transparent;
    border: none;
    color: var(--kf-ivory-dim);
    cursor: pointer;
    font-size: 12px;
    padding: 0 4px;
    line-height: 1;
  }

  .ai-close-btn:hover {
    color: var(--kf-ivory);
  }

  .settings-row {
    display: flex;
    gap: 8px;
    align-items: flex-end;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex: 1;
    min-width: 0;
  }

  .field-label {
    font-family: var(--font-mono);
    font-size: 9.5px;
    text-transform: uppercase;
    letter-spacing: 0.09em;
    color: var(--kf-ivory-dim);
  }

  .ai-settings-popover :global(.kf-select),
  .ai-settings-popover :global(.kf-input) {
    height: 34px;
    line-height: 1.2;
    padding: 0 10px;
    font-size: 12.5px;
    border-radius: 8px;
    border: 1px solid rgba(220, 162, 72, 0.42);
    background-color: rgba(10, 28, 34, 0.94);
    color: var(--kf-ivory);
    box-sizing: border-box;
    width: 100%;
  }

  .ai-settings-popover :global(.kf-select) {
    appearance: none;
    -webkit-appearance: none;
    padding-right: 26px;
    background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12' fill='none'%3E%3Cpath d='M3 4.5L6 7.5L9 4.5' stroke='%23f6d388' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
    background-repeat: no-repeat;
    background-position: right 8px center;
    cursor: pointer;
  }

  .ai-settings-popover :global(.kf-select:focus),
  .ai-settings-popover :global(.kf-input:focus) {
    outline: none;
    border-color: var(--kf-cerulean);
    box-shadow: 0 0 0 2px rgba(70, 217, 236, 0.22);
  }

  .save-ai-btn {
    height: 34px;
    padding: 0 14px;
    border-radius: 8px;
    flex-shrink: 0;
  }

  .ai-hint {
    margin: 0;
    font-family: var(--font-mono);
    font-size: 10px;
    color: var(--kf-ivory-dim);
    line-height: 1.4;
  }

  /* Responsive fallback for narrow windows */
  @media (max-width: 740px) {
    .capture-cosmos {
      aspect-ratio: auto;
      min-height: 460px;
      flex-direction: column;
      padding: 28px 18px 24px;
      gap: 12px;
    }
    .orbit-slot:not(.ai-orbit-slot) {
      position: static;
      transform: none;
    }
    .ai-orbit-slot {
      left: auto !important;
      top: 12px !important;
      right: 12px;
      transform: none;
    }
    .distill-clasp-anchor {
      position: static;
      transform: none;
    }
    .pond-writing-aperture {
      position: static;
      transform: none;
      width: min(340px, 90%);
      height: 320px;
    }
  }
</style>
