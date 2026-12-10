<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { api } from '../lib/api';
  import type { AIStatus, Preferences } from '../lib/types';
  import { attachLightDismissFallback } from '../lib/dialog';
  import { MODAL_RETRACT_MS, prefersReducedMotion } from '../lib/cornerReveal';
  import { DEFAULT_AI_CONFIG, validateAIEndpoint } from '../lib/motion';
  import {
    DEFAULT_KEYBINDINGS,
    SHORTCUT_CATALOG,
    eventToBinding,
    formatBinding,
    resolveKeybindings,
    type ShortcutAction,
  } from '../lib/keybindings';
  import StillWatersArt from './StillWatersArt.svelte';
  import StillWatersArtPicker from './StillWatersArtPicker.svelte';

  interface Props {
    open: boolean;
    preferences: Preferences;
    activeProjectName?: string;
    activeProjectArt?: string;
    onClose: () => void;
    onLivePreview: (partial: Partial<Preferences>) => void;
    onSave: (prefs: Preferences) => Promise<void>;
    onSelectProjectArt?: (artID: string) => Promise<void>;
    onRecordingChange?: (recording: boolean) => void;
  }

  let {
    open,
    preferences,
    activeProjectName = '',
    activeProjectArt = '',
    onClose,
    onLivePreview,
    onSave,
    onSelectProjectArt,
    onRecordingChange,
  }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let aiStatus = $state<AIStatus | null>(null);
  let closing = $state(false);
  let closeTimer: number | undefined;
  let openCount = $state(0);

  let opacity = $state(0.35);
  let blur = $state(0.25);
  let highContrast = $state(false);
  let reduceMotion = $state(false);
  let scanDirsRaw = $state('~/Documents/programs');

  let aiEnabled = $state(DEFAULT_AI_CONFIG.enabled);
  let aiProvider = $state(DEFAULT_AI_CONFIG.provider);
  let aiEndpoint = $state(DEFAULT_AI_CONFIG.endpoint);
  let aiModel = $state(DEFAULT_AI_CONFIG.model);
  let endpointError = $state('');
  let keybindings = $state<Record<ShortcutAction, string>>({ ...DEFAULT_KEYBINDINGS });
  let recordingAction = $state<ShortcutAction | null>(null);
  let saving = $state(false);
  let initialOpacity = 0.35;
  let initialBlur = 0.25;
  let initialHighContrast = false;
  let initialReduceMotion = false;
  let didSave = false;

  $effect(() => {
    onRecordingChange?.(recordingAction !== null);
  });

  // Perimeter stained-glass botanical leaves framing the atelier panel (760x820 viewBox)
  interface FrameLeaf {
    x: number;
    y: number;
    rot: number;
    scale: number;
    grad: string;
    delay: number;
  }

  const frameLeaves: FrameLeaf[] = [
    // Upper-left shoulder
    { x: 108, y: 74, rot: -48, scale: 0.96, grad: 'setPadEmerald', delay: 80 },
    { x: 64, y: 128, rot: -76, scale: 0.88, grad: 'setGlassCerulean', delay: 115 },
    // Upper-right shoulder
    { x: 652, y: 74, rot: 48, scale: 0.96, grad: 'setPadEmerald', delay: 95 },
    { x: 696, y: 128, rot: 76, scale: 0.88, grad: 'setGlassCerulean', delay: 130 },
    // Mid-left botanical accents
    { x: 46, y: 282, rot: -84, scale: 0.92, grad: 'setGlassAmber', delay: 155 },
    { x: 44, y: 454, rot: -98, scale: 0.86, grad: 'setGlassAmethyst', delay: 185 },
    { x: 52, y: 618, rot: -112, scale: 0.94, grad: 'setPadEmerald', delay: 215 },
    // Mid-right botanical accents
    { x: 714, y: 282, rot: 84, scale: 0.92, grad: 'setGlassAmber', delay: 170 },
    { x: 716, y: 454, rot: 98, scale: 0.86, grad: 'setGlassAmethyst', delay: 200 },
    { x: 708, y: 618, rot: 112, scale: 0.94, grad: 'setPadEmerald', delay: 230 },
  ];

  // Outward-spread veined lily pads anchoring the lower margin (matching QuickCaptureModal)
  const lowerPads = [
    { cx: 92, cy: 752, rx: 56, ry: 22, rot: -18, grad: 'setPadEmerald', flip: 1 },
    { cx: 668, cy: 752, rx: 56, ry: 22, rot: 18, grad: 'setPadEmerald', flip: -1 },
    { cx: 186, cy: 780, rx: 40, ry: 16, rot: 8, grad: 'setPadTeal', flip: 1 },
    { cx: 574, cy: 780, rx: 40, ry: 16, rot: -8, grad: 'setPadTeal', flip: -1 },
  ];

  const cornerLotuses = [
    { cx: 78, cy: 738, scale: 0.84, grad: 'setLotusIvory', delay: 220 },
    { cx: 682, cy: 738, scale: 0.84, grad: 'setLotusCrimson', delay: 260 },
  ];

  const opacityPct = $derived(`${Math.round(opacity * 100)}%`);
  const blurPct = $derived(`${Math.round(blur * 100)}%`);

  function requestAnimatedClose() {
    if (!dialogEl || !dialogEl.open || closing) return;
    if (prefersReducedMotion(reduceMotion || preferences.reduce_motion)) {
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
        endpointError = '';
        opacity = preferences.opacity;
        blur = preferences.blur ?? 0.25;
        highContrast = preferences.high_contrast;
        reduceMotion = preferences.reduce_motion;
        initialOpacity = opacity;
        initialBlur = blur;
        initialHighContrast = highContrast;
        initialReduceMotion = reduceMotion;
        didSave = false;
        scanDirsRaw = (preferences.scan_dirs ?? []).join('\n');
        aiEnabled = preferences.ai?.enabled ?? DEFAULT_AI_CONFIG.enabled;
        aiProvider = preferences.ai?.provider || DEFAULT_AI_CONFIG.provider;
        aiEndpoint = preferences.ai?.endpoint || DEFAULT_AI_CONFIG.endpoint;
        aiModel = preferences.ai?.model || DEFAULT_AI_CONFIG.model;
        keybindings = resolveKeybindings(preferences.keybindings);
        recordingAction = null;
        openCount += 1;
        dialogEl?.showModal();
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
    requestAnimatedClose();
  }

  function handleClose() {
    closing = false;
    if (dialogEl) dialogEl.returnValue = '';
    if (!didSave) {
      onLivePreview({
        opacity: initialOpacity,
        blur: initialBlur,
        high_contrast: initialHighContrast,
        reduce_motion: initialReduceMotion,
      });
    }
    if (open) onClose();
  }

  function previewOpacity(val: number) {
    opacity = val;
    onLivePreview({ opacity: val });
  }

  function previewBlur(val: number) {
    blur = val;
    onLivePreview({ blur: val });
  }

  function previewHighContrast(val: boolean) {
    highContrast = val;
    onLivePreview({ high_contrast: val });
  }

  function previewReduceMotion(val: boolean) {
    reduceMotion = val;
    onLivePreview({ reduce_motion: val });
  }

  function handleShortcutKeyDown(e: KeyboardEvent) {
    if (!recordingAction) return;
    e.preventDefault();
    e.stopPropagation();
    if (e.key === 'Escape') {
      recordingAction = null;
      return;
    }
    const combo = eventToBinding(e);
    if (!combo) return;
    keybindings = { ...keybindings, [recordingAction]: combo };
    recordingAction = null;
  }

  function resetKeybindings() {
    keybindings = { ...DEFAULT_KEYBINDINGS };
    recordingAction = null;
  }

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    const validEndpoint = validateAIEndpoint(aiEndpoint);
    if (aiEnabled && !validEndpoint) {
      endpointError = 'Enter a valid http:// or https:// URL';
      return;
    }
    endpointError = '';
    saving = true;
    try {
      const scan_dirs = scanDirsRaw
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean);
      await onSave({
        opacity,
        blur,
        high_contrast: highContrast,
        reduce_motion: reduceMotion,
        show_header_opacity: preferences.show_header_opacity ?? false,
        scan_dirs,
        keybindings: { ...keybindings },
        ai: {
          enabled: aiEnabled,
          provider: aiProvider,
          endpoint: validEndpoint ?? DEFAULT_AI_CONFIG.endpoint,
          model: aiModel.trim(),
        },
      });
      didSave = true;
      requestAnimatedClose();
    } finally {
      saving = false;
    }
  }
</script>

<dialog
  bind:this={dialogEl}
  class="settings-stage-dialog kf-corner-modal kf-corner-bl"
  class:is-closing={closing}
  aria-labelledby="settings-title"
  closedby="any"
  oncancel={handleCancel}
  onclose={handleClose}
>
  {#if open || closing}
    <div class="settings-atelier" class:motion-off={reduceMotion}>
    <!-- Multi-Layer Mucha / Horta Stained-Glass & Astrolabe Frame Surround -->
    {#key openCount}
      <svg
        class="atelier-frame-svg"
        viewBox="0 0 760 820"
        preserveAspectRatio="none"
        aria-hidden="true"
      >
        <defs>
          <linearGradient id="setGoldCame" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="#fff0bc" />
            <stop offset="38%" stop-color="#f6d388" />
            <stop offset="72%" stop-color="#c48a34" />
            <stop offset="100%" stop-color="#7c521b" />
          </linearGradient>
          <linearGradient id="setPadEmerald" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(64, 186, 142, 0.72)" />
            <stop offset="55%" stop-color="rgba(26, 112, 94, 0.82)" />
            <stop offset="100%" stop-color="rgba(10, 56, 56, 0.90)" />
          </linearGradient>
          <linearGradient id="setPadTeal" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(70, 217, 236, 0.52)" />
            <stop offset="60%" stop-color="rgba(18, 98, 108, 0.78)" />
            <stop offset="100%" stop-color="rgba(8, 44, 54, 0.88)" />
          </linearGradient>
          <linearGradient id="setLotusCrimson" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#ffbe9e" />
            <stop offset="45%" stop-color="#d64e52" />
            <stop offset="100%" stop-color="#6e1a24" />
          </linearGradient>
          <linearGradient id="setLotusIvory" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#fff8e4" />
            <stop offset="55%" stop-color="#f0d59c" />
            <stop offset="100%" stop-color="#8c6838" />
          </linearGradient>
          <linearGradient id="setGlassAmethyst" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(176, 136, 224, 0.68)" />
            <stop offset="100%" stop-color="rgba(74, 46, 116, 0.76)" />
          </linearGradient>
          <linearGradient id="setGlassAmber" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(255, 224, 142, 0.70)" />
            <stop offset="100%" stop-color="rgba(182, 110, 36, 0.72)" />
          </linearGradient>
          <linearGradient id="setGlassCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="rgba(84, 228, 244, 0.68)" />
            <stop offset="100%" stop-color="rgba(16, 96, 114, 0.78)" />
          </linearGradient>
          <radialGradient id="setAtelierAura" cx="50%" cy="48%" r="52%">
            <stop offset="0%" stop-color="rgba(70, 217, 236, 0.14)" />
            <stop offset="54%" stop-color="rgba(246, 211, 136, 0.08)" />
            <stop offset="82%" stop-color="rgba(150, 38, 48, 0.05)" />
            <stop offset="100%" stop-color="transparent" />
          </radialGradient>
        </defs>

        <!-- LAYER 0: Ambient Stained-Glass Aura -->
        <ellipse class="atelier-aura" cx="380" cy="410" rx="372" ry="396" fill="url(#setAtelierAura)" />

        <!-- LAYER 1: Sweeping Horta Whiplash Gold Came Arch & Side Loops -->
        <g class="atelier-whiplash" opacity="0.88">
          <path
            class="anim-stem"
            pathLength="1400"
            d="M84 744
               C28 666, 22 544, 34 416
               C46 286, 24 156, 76 82
               C116 26, 206 16, 272 44
               C306 58, 304 88, 276 86
               C248 84, 246 46, 298 28
               C344 12, 416 12, 462 28
               C514 46, 512 84, 484 86
               C456 88, 454 58, 488 44
               C554 16, 644 26, 684 82
               C736 156, 714 286, 726 416
               C738 544, 732 666, 676 744
               C620 812, 496 802, 380 806
               C264 802, 140 812, 84 744 Z"
            fill="none"
            stroke="url(#setGoldCame)"
            stroke-width="2.2"
            stroke-linecap="round"
          />
          <path
            class="anim-stem"
            style="animation-delay: 130ms"
            pathLength="1400"
            d="M54 568
               C24 460, 26 312, 54 198
               C78 96, 162 42, 264 36
               C340 32, 420 32, 496 36
               C598 42, 682 96, 706 198
               C734 312, 736 460, 706 568
               C680 666, 616 760, 502 786
               C422 804, 338 804, 258 786
               C144 760, 80 666, 54 568 Z"
            fill="none"
            stroke="rgba(246, 211, 136, 0.36)"
            stroke-width="1.2"
          />
          <!-- Delicate cerulean water-tendril accents along left & right flanks -->
          <path
            class="anim-stem"
            style="animation-delay: 210ms"
            pathLength="600"
            d="M42 224 C18 296, 22 362, 40 426 C56 484, 24 554, 48 632"
            fill="none"
            stroke="rgba(70, 217, 236, 0.42)"
            stroke-width="1.2"
            stroke-linecap="round"
          />
          <path
            class="anim-stem"
            style="animation-delay: 230ms"
            pathLength="600"
            d="M718 224 C742 296, 738 362, 720 426 C704 484, 736 554, 712 632"
            fill="none"
            stroke="rgba(70, 217, 236, 0.42)"
            stroke-width="1.2"
            stroke-linecap="round"
          />
        </g>

        <!-- LAYER 2: Veined Stained-Glass Botanical Leaves Along the Perimeter -->
        <g>
          {#each frameLeaves as leaf}
            <g transform="translate({leaf.x} {leaf.y}) rotate({leaf.rot}) scale({leaf.scale})">
              <g class="anim-leaf" style="animation-delay: {leaf.delay}ms">
                <path
                  d="M0 16 C-18 4, -22 -22, -4 -44 C4 -54, 10 -56, 12 -52 C22 -30, 18 2, 0 16 Z"
                  fill="url(#{leaf.grad})"
                  stroke="url(#setGoldCame)"
                  stroke-width="1.35"
                  opacity="0.86"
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
                  stroke="rgba(255, 240, 188, 0.46)"
                  stroke-width="0.65"
                />
                <path
                  d="M1 0 C8 -5, 13 -11, 15 -18 M2 -12 C9 -17, 13 -23, 14 -30 M4 -24 C9 -29, 12 -34, 12 -40"
                  fill="none"
                  stroke="rgba(255, 240, 188, 0.46)"
                  stroke-width="0.65"
                />
                <circle cx="5" cy="-35" r="1.7" fill="rgba(255, 250, 230, 0.72)" />
              </g>
            </g>
          {/each}
        </g>

        <!-- LAYER 3: Lower Veined Lily Pads & Twin Blooming Lotuses -->
        {#each lowerPads as pad}
          <g transform="translate({pad.cx} {pad.cy}) rotate({pad.rot}) scale({pad.flip} 1)">
            <path
              d="M0 0 L{-pad.rx * 0.92} {-pad.ry * 0.25} A{pad.rx} {pad.ry} 0 1 1 {-pad.rx * 0.88} {pad.ry * 0.34} Z"
              fill="url(#{pad.grad})"
              stroke="url(#setGoldCame)"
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
            <circle cx={pad.rx * 0.38} cy={-pad.ry * 0.14} r="2.1" fill="rgba(255, 255, 255, 0.65)" />
          </g>
        {/each}

        {#each cornerLotuses as lotus}
          <g transform="translate({lotus.cx} {lotus.cy}) scale({lotus.scale})">
            <g class="anim-leaf" style="animation-delay: {lotus.delay}ms">
              <path d="M0 10 C-26 8, -42 -4, -46 -18 C-30 -16, -14 -8, 0 10 Z" fill="url(#setPadEmerald)" stroke="#f6d388" stroke-width="0.9" />
              <path d="M0 10 C26 8, 42 -4, 46 -18 C30 -16, 14 -8, 0 10 Z" fill="url(#setPadEmerald)" stroke="#f6d388" stroke-width="0.9" />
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
    {/key}

    <!-- Crowning Art Nouveau Astrolabe Medallion (echoes bottom-left Settings medallion) -->
    <div class="atelier-crown" aria-hidden="true">
      <svg width="212" height="68" viewBox="0 0 212 68" fill="none">
        <defs>
          <linearGradient id="crownGold" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="#fff0bc" />
            <stop offset="48%" stop-color="#e2ab50" />
            <stop offset="100%" stop-color="#8c6122" />
          </linearGradient>
          <linearGradient id="crownCerulean" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stop-color="#bdfaff" />
            <stop offset="50%" stop-color="#46d9ec" />
            <stop offset="100%" stop-color="#0f6c7c" />
          </linearGradient>
          <linearGradient id="crownCrimson" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#ff9b85" />
            <stop offset="55%" stop-color="#c83e47" />
            <stop offset="100%" stop-color="#6e1a24" />
          </linearGradient>
        </defs>
        <!-- Sweeping gilded arch wings -->
        <path
          d="M12 52 C38 26, 68 18, 106 18 C144 18, 174 26, 200 52"
          stroke="url(#crownGold)"
          stroke-width="2"
          stroke-linecap="round"
        />
        <path
          d="M28 52 C52 34, 78 28, 106 28 C134 28, 160 34, 184 52"
          stroke="rgba(70, 217, 236, 0.52)"
          stroke-width="1.2"
          stroke-linecap="round"
        />
        <!-- Flanking stained-glass petals -->
        <path d="M40 44 C52 32, 66 28, 76 36 C64 44, 52 47, 40 44 Z" fill="url(#crownCrimson)" stroke="#ffe9ad" stroke-width="0.9" />
        <path d="M172 44 C160 32, 146 28, 136 36 C148 44, 160 47, 172 44 Z" fill="url(#crownCrimson)" stroke="#ffe9ad" stroke-width="0.9" />
        <circle cx="24" cy="48" r="2.5" fill="#fff0bc" />
        <circle cx="188" cy="48" r="2.5" fill="#fff0bc" />

        <!-- Central Astrolabe Medallion -->
        <circle cx="106" cy="34" r="27" fill="rgba(8, 24, 30, 0.96)" stroke="url(#crownGold)" stroke-width="2.2" />
        <g class="astrolabe-orbit">
          <circle
            cx="106"
            cy="34"
            r="22"
            stroke="rgba(246, 211, 136, 0.7)"
            stroke-width="1.15"
            stroke-dasharray="3.5 4"
          />
          <circle cx="106" cy="12" r="2" fill="#46d9ec" />
          <circle cx="128" cy="34" r="1.8" fill="#fff0bc" />
          <circle cx="106" cy="56" r="2" fill="#46d9ec" />
          <circle cx="84" cy="34" r="1.8" fill="#fff0bc" />
        </g>
        <!-- Sunburst gear ring -->
        <circle cx="106" cy="34" r="14.5" fill="rgba(150, 38, 48, 0.34)" stroke="#f6d388" stroke-width="1.25" />
        <!-- Four-point cerulean compass jewel -->
        <path
          d="M106 21 C108 29, 111 32, 119 34 C111 36, 108 39, 106 47 C104 39, 101 36, 93 34 C101 32, 104 29, 106 21 Z"
          fill="url(#crownCerulean)"
          stroke="#fff0bc"
          stroke-width="1"
          stroke-linejoin="round"
        />
        <circle cx="106" cy="34" r="3.4" fill="#fff8e4" stroke="#962630" stroke-width="0.9" />
      </svg>
    </div>

    <!-- Main Leaded Stained-Glass Settings Panel -->
    <form class="settings-panel" onsubmit={handleSubmit}>
      <!-- Delicate Inner Leaded Corner Filigree -->
      <svg class="panel-corner tl" viewBox="0 0 48 48" aria-hidden="true">
        <path d="M2 44 C2 16, 16 2, 44 2" fill="none" stroke="rgba(246, 211, 136, 0.62)" stroke-width="1.5" stroke-linecap="round" />
        <path d="M8 34 C10 18, 18 10, 34 8" fill="none" stroke="rgba(70, 217, 236, 0.45)" stroke-width="1" stroke-linecap="round" />
        <circle cx="12" cy="12" r="2.4" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
      </svg>
      <svg class="panel-corner tr" viewBox="0 0 48 48" aria-hidden="true">
        <path d="M2 44 C2 16, 16 2, 44 2" fill="none" stroke="rgba(246, 211, 136, 0.62)" stroke-width="1.5" stroke-linecap="round" />
        <path d="M8 34 C10 18, 18 10, 34 8" fill="none" stroke="rgba(70, 217, 236, 0.45)" stroke-width="1" stroke-linecap="round" />
        <circle cx="12" cy="12" r="2.4" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
      </svg>
      <svg class="panel-corner bl" viewBox="0 0 48 48" aria-hidden="true">
        <path d="M2 44 C2 16, 16 2, 44 2" fill="none" stroke="rgba(246, 211, 136, 0.62)" stroke-width="1.5" stroke-linecap="round" />
        <path d="M8 34 C10 18, 18 10, 34 8" fill="none" stroke="rgba(70, 217, 236, 0.45)" stroke-width="1" stroke-linecap="round" />
        <circle cx="12" cy="12" r="2.4" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
      </svg>
      <svg class="panel-corner br" viewBox="0 0 48 48" aria-hidden="true">
        <path d="M2 44 C2 16, 16 2, 44 2" fill="none" stroke="rgba(246, 211, 136, 0.62)" stroke-width="1.5" stroke-linecap="round" />
        <path d="M8 34 C10 18, 18 10, 34 8" fill="none" stroke="rgba(70, 217, 236, 0.45)" stroke-width="1" stroke-linecap="round" />
        <circle cx="12" cy="12" r="2.4" fill="#46d9ec" stroke="#f6d388" stroke-width="0.8" />
      </svg>

      <header class="modal-header">
        <div class="header-spacer" aria-hidden="true"></div>
        <div class="header-title-block">
          <span class="modal-eyebrow">✦ Atelier Preferences ✦</span>
          <h1 id="settings-title" class="modal-title">Settings &amp; Accessibility</h1>
        </div>
        <button
          type="button"
          class="jewel-close-btn"
          aria-label="Close settings (Esc)"
          title="Close (Esc)"
          onclick={requestAnimatedClose}
        >
          <svg width="36" height="36" viewBox="0 0 36 36" fill="none" aria-hidden="true">
            <path
              d="M18 3 C25 6, 31 11, 33 18 C31 25, 25 30, 18 33 C11 30, 5 25, 3 18 C5 11, 11 6, 18 3 Z"
              fill="rgba(8, 24, 30, 0.92)"
              stroke="#dca248"
              stroke-width="1.4"
            />
            <path
              d="M13.5 13.5 L22.5 22.5 M22.5 13.5 L13.5 22.5"
              stroke="#f6d388"
              stroke-width="1.6"
              stroke-linecap="round"
            />
            <circle cx="18" cy="4.2" r="1.4" fill="#fff0bc" />
            <circle cx="18" cy="31.8" r="1.4" fill="#fff0bc" />
          </svg>
        </button>
      </header>

      <!-- Ornate Filigree Header Rule -->
      <svg class="filigree-rule" viewBox="0 0 560 16" preserveAspectRatio="none" aria-hidden="true">
        <path d="M12 8 C96 8, 172 3, 252 8" fill="none" stroke="rgba(246, 211, 136, 0.45)" stroke-width="1.1" />
        <path d="M308 8 C388 3, 464 8, 548 8" fill="none" stroke="rgba(246, 211, 136, 0.45)" stroke-width="1.1" />
        <path d="M266 8 L280 2.5 L294 8 L280 13.5 Z" fill="rgba(70, 217, 236, 0.32)" stroke="#f6d388" stroke-width="1.1" />
        <circle cx="280" cy="8" r="2.2" fill="#46d9ec" />
        <circle cx="258" cy="8" r="1.5" fill="#fff0bc" />
        <circle cx="302" cy="8" r="1.5" fill="#fff0bc" />
      </svg>

      <div class="settings-body kf-scroll">
        <!-- Section 1: Accessibility & Stained-Glass Transparency -->
        <section class="settings-section">
          <div class="section-header-row">
            <h2 class="section-heading">
              <svg class="section-emblem" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="M12 2 L20 12 L12 22 L4 12 Z" fill="rgba(70, 217, 236, 0.24)" stroke="#f6d388" stroke-width="1.3" />
                <path d="M12 5.5 L16.5 12 L12 18.5 L7.5 12 Z" fill="rgba(70, 217, 236, 0.42)" stroke="#46d9ec" stroke-width="1" />
                <circle cx="12" cy="12" r="2.2" fill="#fff8e4" />
              </svg>
              <span>Stained-Glass Transparency &amp; Accessibility</span>
            </h2>
          </div>

          <div class="opacity-block">
            <div class="opacity-label-row">
              <label for="settings-opacity-range" class="field-label">
                Window Glass Opacity
              </label>
              <span class="opacity-readout">
                {opacity <= 0.001 ? '0% · Fully Transparent' : `${Math.round(opacity * 100)}%`}
              </span>
            </div>
            <input
              id="settings-opacity-range"
              type="range"
              min="0"
              max="1"
              step="0.01"
              value={opacity}
              class="settings-range"
              style="--range-pct: {opacityPct};"
              oninput={(e) => previewOpacity(parseFloat((e.currentTarget as HTMLInputElement).value))}
            />
            <div class="preset-row">
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={opacity <= 0.001}
                onclick={() => previewOpacity(0)}
              >
                Clear (0%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={opacity > 0.001 && opacity <= 0.15}
                onclick={() => previewOpacity(0.1)}
              >
                Whisper (10%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={opacity > 0.15 && opacity <= 0.35}
                onclick={() => previewOpacity(0.25)}
              >
                Light (25%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={opacity > 0.35 && opacity <= 0.65}
                onclick={() => previewOpacity(0.55)}
              >
                Stained (55%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={opacity >= 0.8}
                onclick={() => previewOpacity(0.85)}
              >
                Deep (85%)
              </button>
            </div>
            <p class="opacity-help">
              Scales smoothly in 1% steps from completely clear glass (0%) to solid stained glass (100%).
            </p>
          </div>

          <div class="opacity-block blur-block">
            <div class="opacity-label-row">
              <label for="settings-blur-range" class="field-label">
                Background Blur
              </label>
              <span class="opacity-readout">
                {blur <= 0.001 ? '0% · Sharp' : `${Math.round(blur * 100)}%`}
              </span>
            </div>
            <input
              id="settings-blur-range"
              type="range"
              min="0"
              max="1"
              step="0.01"
              value={blur}
              class="settings-range"
              style="--range-pct: {blurPct};"
              oninput={(e) => previewBlur(parseFloat((e.currentTarget as HTMLInputElement).value))}
            />
            <div class="preset-row">
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={blur <= 0.001}
                onclick={() => previewBlur(0)}
              >
                Sharp (0%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={blur > 0.001 && blur <= 0.35}
                onclick={() => previewBlur(0.25)}
              >
                Soft (25%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={blur > 0.35 && blur <= 0.7}
                onclick={() => previewBlur(0.55)}
              >
                Frosted (55%)
              </button>
              <button
                type="button"
                class="kf-btn preset-btn"
                class:active-preset={blur > 0.7}
                onclick={() => previewBlur(1)}
              >
                Deep Blur (100%)
              </button>
            </div>
            <p class="opacity-help">
              Controls behind-window macOS blur independently of opacity (just like iTerm2).
            </p>
          </div>

          <div class="toggle-group">
            <label class="toggle-row">
              <input
                type="checkbox"
                class="kf-switch"
                checked={highContrast}
                switch
                onchange={(e) => previewHighContrast((e.currentTarget as HTMLInputElement).checked)}
              />
              <span class="toggle-copy">
                <strong>High-Contrast Typography &amp; Leaded Borders</strong>
                <small>Strengthens text halos, ivory brightness, and gilded borders for bright wallpapers.</small>
              </span>
            </label>

            <label class="toggle-row">
              <input
                type="checkbox"
                class="kf-switch"
                checked={reduceMotion}
                switch
                onchange={(e) => previewReduceMotion((e.currentTarget as HTMLInputElement).checked)}
              />
              <span class="toggle-copy">
                <strong>Reduce Motion</strong>
                <small>Disables card hover lifts and transitions across the board.</small>
              </span>
            </label>
          </div>
        </section>

        {#if activeProjectName && onSelectProjectArt}
          <!-- Section 1b: Still Waters Project Artwork -->
          <section class="settings-section">
            <div class="section-header-row">
              <h2 class="section-heading">
                <svg class="section-emblem" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <path d="M5 19 L5 11 C5 6.5, 8.5 4, 12 4 C15.5 4, 19 6.5, 19 11 L19 19 Z" fill="rgba(12, 46, 54, 0.9)" stroke="#f6d388" stroke-width="1.3" />
                  <circle cx="12" cy="10" r="2.6" fill="#46d9ec" stroke="#fff4d1" stroke-width="0.9" />
                  <path d="M5 16 L19 16" stroke="#f6d388" stroke-width="1" opacity="0.7" />
                </svg>
                <span>Still Waters Artwork</span>
              </h2>
              <span class="status-badge online">
                <span class="status-dot" aria-hidden="true"></span>
                {activeProjectName}
              </span>
            </div>

            <div class="settings-art-row">
              <div class="settings-art-preview">
                <StillWatersArt
                  artId={activeProjectArt}
                  projectName={activeProjectName}
                  interactive={false}
                />
              </div>
              <div class="settings-art-controls">
                <StillWatersArtPicker
                  value={activeProjectArt}
                  projectName={activeProjectName}
                  onChange={onSelectProjectArt}
                />
                <p class="opacity-help">
                  Saved to <code>.kingfisher.yaml</code> for <strong>{activeProjectName}</strong>. Choose
                  <strong>Auto</strong> to match this project's emblem automatically, or pick any custom or generic triptych.
                </p>
              </div>
            </div>
          </section>
        {/if}

        <!-- Section 2: Local AI Capture -->
        <section class="settings-section">
          <div class="section-header-row">
            <h2 class="section-heading">
              <svg class="section-emblem" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <circle cx="12" cy="12" r="9.5" fill="rgba(8, 24, 30, 0.9)" stroke="#f6d388" stroke-width="1.2" />
                <path d="M7.5 15.5 C5.8 11.5, 7.6 6.8, 12 6 C9.2 8.2, 8.8 13, 12 16.5 C10 17, 8.4 16.6, 7.5 15.5 Z" fill="#f6d388" />
                <circle
                  cx="13.5"
                  cy="12"
                  r="4.2"
                  fill={aiStatus?.available ? 'rgba(70, 217, 236, 0.78)' : 'rgba(220, 162, 72, 0.74)'}
                  stroke="#fff0bc"
                  stroke-width="0.9"
                />
                <circle cx="13.5" cy="12" r="1.4" fill="#fff8e4" />
              </svg>
              <span>Local Open-Source AI Capture</span>
            </h2>
            {#if aiStatus}
              <span class="status-badge" class:online={aiStatus.available}>
                <span class="status-dot" aria-hidden="true"></span>
                {aiStatus.available ? `Online · ${aiStatus.model}` : 'Offline · Fallback'}
              </span>
            {/if}
          </div>

          <label class="toggle-row">
            <input
              type="checkbox"
              class="kf-switch"
              bind:checked={aiEnabled}
              switch
            />
            <span class="toggle-copy">
              <strong>Enable Local LLM Triage on Capture</strong>
              <small>Automatically extracts title, column, priority, tags, and formatting.</small>
            </span>
          </label>

          <div class="field-row">
            <label class="field">
              <span class="field-label">Provider</span>
              <select bind:value={aiProvider} class="kf-select">
                <option value="ollama">Ollama</option>
                <option value="openai">OpenAI-compatible (llama-server / LM Studio)</option>
              </select>
            </label>
            <label class="field">
              <span class="field-label">Model</span>
              <input bind:value={aiModel} class="kf-input" type="text" placeholder="qwen2.5:1.5b" />
            </label>
          </div>

          <label class="field">
            <span class="field-label">Local Endpoint</span>
            <input
              bind:value={aiEndpoint}
              class="kf-input"
              type="url"
              placeholder="http://127.0.0.1:11434"
            />
            {#if endpointError}
              <small class="field-hint" role="alert">{endpointError}</small>
            {/if}
          </label>
        </section>

        <!-- Section 3: Keyboard Shortcuts -->
        <section class="settings-section">
          <div class="section-head-row">
            <h2 class="section-heading">
              <svg class="section-emblem" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="M12 2.5 L14.4 9.6 L21.5 12 L14.4 14.4 L12 21.5 L9.6 14.4 L2.5 12 L9.6 9.6 Z" fill="rgba(246, 211, 136, 0.28)" stroke="#f6d388" stroke-width="1.2" />
                <circle cx="12" cy="12" r="2.6" fill="#46d9ec" stroke="#fff0bc" stroke-width="0.9" />
              </svg>
              <span>Keyboard Shortcuts</span>
            </h2>
            <button type="button" class="kf-btn reset-keys-btn" onclick={resetKeybindings}>
              ↺ Reset Defaults
            </button>
          </div>
          <p class="shortcut-help">
            Click any shortcut below and press a modifier + key combination (e.g. ⌘N, ⌘⇧H). Press Esc to cancel.
          </p>
          <div class="shortcut-list">
            {#each SHORTCUT_CATALOG as item (item.action)}
              {@const isRec = recordingAction === item.action}
              <div class="shortcut-row" class:is-recording={isRec}>
                <div class="shortcut-meta">
                  <span class="shortcut-name">{item.label}</span>
                  <span class="shortcut-desc">{item.description}</span>
                </div>
                <button
                  type="button"
                  class="shortcut-capture-btn"
                  class:is-recording={isRec}
                  onclick={() => (recordingAction = isRec ? null : item.action)}
                  onkeydown={handleShortcutKeyDown}
                  onblur={() => {
                    if (recordingAction === item.action) recordingAction = null;
                  }}
                  title="Click to rebind {item.label}"
                >
                  {#if isRec}
                    Press keys…
                  {:else}
                    {formatBinding(keybindings[item.action])}
                  {/if}
                </button>
              </div>
            {/each}
          </div>
        </section>

        <!-- Section 4: Project Auto-Discovery -->
        <section class="settings-section">
          <div class="section-header-row">
            <h2 class="section-heading">
              <svg class="section-emblem" width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <path d="M5 19 C7 11, 12 6, 19 5 C18 12, 13 17, 5 19 Z" fill="rgba(64, 186, 142, 0.42)" stroke="#f6d388" stroke-width="1.25" />
                <path d="M5 19 C10 14, 14 10, 18.5 5.5" stroke="#fff0bc" stroke-width="1" stroke-linecap="round" />
                <circle cx="15" cy="9" r="1.4" fill="#46d9ec" />
              </svg>
              <span>Project Discovery Directories</span>
            </h2>
          </div>
          <label class="field">
            <span class="field-label">Root Folders to Scan for .kingfisher.yaml (one per line)</span>
            <textarea
              bind:value={scanDirsRaw}
              class="kf-textarea"
              rows="2"
              placeholder="~/Documents/programs"
            ></textarea>
          </label>
        </section>
      </div>

      <!-- Ornate Filigree Footer Rule -->
      <svg class="filigree-rule footer-rule" viewBox="0 0 560 12" preserveAspectRatio="none" aria-hidden="true">
        <path d="M16 6 L256 6 M304 6 L544 6" stroke="rgba(246, 211, 136, 0.36)" stroke-width="1" />
        <path d="M270 6 L280 2 L290 6 L280 10 Z" fill="rgba(246, 211, 136, 0.35)" stroke="#f6d388" stroke-width="0.9" />
      </svg>

      <footer class="modal-footer">
        <span class="shortcut-note">
          <span class="kf-kbd">{formatBinding(keybindings.settings)}</span> Settings ·
          <span class="kf-kbd">{formatBinding(keybindings.cycle_opacity)}</span> Cycle Glass
        </span>
        <div class="footer-actions">
          <button type="button" class="kf-btn close-pill-btn" onclick={requestAnimatedClose}>Close</button>
          <button
            type="submit"
            class="save-clasp-btn"
            disabled={saving}
            aria-label={saving ? 'Saving preferences' : 'Save Preferences'}
          >
            <svg width="196" height="48" viewBox="0 0 196 48" fill="none" aria-hidden="true">
              <path
                d="M12 27 C34 8, 68 4, 98 4 C128 4, 162 8, 184 27 C162 40, 128 44, 98 44 C68 44, 34 40, 12 27 Z"
                fill="rgba(8, 24, 30, 0.96)"
                stroke="#f6d388"
                stroke-width="1.8"
              />
              <path
                d="M20 26 C34 17, 48 14, 58 22 C47 29, 34 31, 20 26 Z"
                fill="#b83a44"
                stroke="#ffe9ad"
                stroke-width="0.85"
              />
              <path
                d="M176 26 C162 17, 148 14, 138 22 C149 29, 162 31, 176 26 Z"
                fill="#b83a44"
                stroke="#ffe9ad"
                stroke-width="0.85"
              />
              <ellipse
                cx="98"
                cy="24"
                rx="52"
                ry="13"
                fill="rgba(22, 86, 98, 0.8)"
                stroke="#fff0bc"
                stroke-width="1.15"
              />
              <text
                x="98"
                y="28"
                text-anchor="middle"
                fill="#fff8e4"
                class="clasp-label"
                font-size="12.5"
                letter-spacing="0.9"
              >
                {saving ? 'Saving…' : 'Save Preferences'}
              </text>
              <circle cx="98" cy="6.5" r="3" fill="#46d9ec" stroke="#fff0bc" stroke-width="0.9" />
            </svg>
          </button>
        </div>
      </footer>
    </form>
  </div>
  {/if}
</dialog>

<style>
  .settings-stage-dialog {
    padding: 0;
    border: none;
    background: transparent;
    color: var(--kf-ivory);
    max-width: min(760px, 95vw);
    width: 100%;
    max-height: 94vh;
    overflow: visible;
    box-shadow: none;
  }

  .settings-stage-dialog[open] {
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .settings-stage-dialog::backdrop {
    background: radial-gradient(
      ellipse at 50% 50%,
      rgba(12, 22, 28, 0.56),
      rgba(4, 10, 14, 0.82)
    );
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .settings-atelier {
    position: relative;
    width: 100%;
    max-width: 740px;
    padding: 36px 56px 38px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .atelier-frame-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    z-index: 0;
    filter: drop-shadow(0 8px 24px rgba(0, 0, 0, 0.55));
  }

  /* Crowning Astrolabe Medallion perched at top center */
  .atelier-crown {
    position: absolute;
    top: 4px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 18;
    pointer-events: none;
    filter: drop-shadow(0 6px 14px rgba(0, 0, 0, 0.72));
  }

  /* Entrance & Living Animations (opt-in when motion is allowed) */
  .anim-stem {
    stroke-dasharray: 1400;
    stroke-dashoffset: 0;
  }

  @media (prefers-reduced-motion: no-preference) {
    .settings-atelier:not(.motion-off) .atelier-aura {
      animation: setAuraIn 460ms ease-out both;
    }
    .settings-atelier:not(.motion-off) .anim-stem {
      animation: setStemGrow 860ms cubic-bezier(0.22, 1, 0.36, 1) both;
    }
    .settings-atelier:not(.motion-off) .anim-leaf {
      transform-box: fill-box;
      transform-origin: center;
      animation: setLeafBloom 520ms cubic-bezier(0.16, 1, 0.3, 1) both;
    }
    .settings-atelier:not(.motion-off) .astrolabe-orbit {
      transform-box: fill-box;
      transform-origin: center;
      animation: setAstrolabeOrbit 28s linear infinite;
    }
  }

  @keyframes setAuraIn {
    from { opacity: 0; }
    to { opacity: 1; }
  }
  @keyframes setStemGrow {
    from { stroke-dashoffset: 1400; opacity: 0.14; }
    to { stroke-dashoffset: 0; opacity: 1; }
  }
  @keyframes setLeafBloom {
    from { opacity: 0; transform: scale(0.74); }
    to { opacity: 1; transform: scale(1); }
  }
  @keyframes setAstrolabeOrbit {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }

  /* Main Leaded Stained-Glass Panel */
  .settings-panel {
    position: relative;
    z-index: 10;
    display: flex;
    flex-direction: column;
    width: 100%;
    max-height: 82vh;
    border: 2px solid var(--kf-lead-gold-bright);
    border-radius: 22px;
    background:
      radial-gradient(ellipse at 18% 0%, rgba(70, 217, 236, 0.18), transparent 52%),
      radial-gradient(ellipse at 84% 4%, rgba(150, 38, 48, 0.16), transparent 48%),
      radial-gradient(ellipse at 50% 100%, rgba(220, 162, 72, 0.16), transparent 56%),
      linear-gradient(168deg, rgba(14, 38, 42, 0.96) 0%, rgba(7, 20, 24, 0.98) 100%);
    box-shadow:
      0 28px 72px rgba(0, 0, 0, 0.78),
      0 0 0 1px rgba(70, 217, 236, 0.24),
      inset 0 0 0 4px rgba(220, 162, 72, 0.12),
      inset 0 0 0 6px rgba(10, 24, 28, 0.65),
      inset 0 1px 0 rgba(255, 240, 188, 0.45);
    overflow: hidden;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65);
  }

  .panel-corner {
    position: absolute;
    width: 44px;
    height: 44px;
    pointer-events: none;
    z-index: 12;
    opacity: 0.85;
  }
  .panel-corner.tl { top: 4px; left: 4px; }
  .panel-corner.tr { top: 4px; right: 4px; transform: scaleX(-1); }
  .panel-corner.bl { bottom: 4px; left: 4px; transform: scaleY(-1); }
  .panel-corner.br { bottom: 4px; right: 4px; transform: scale(-1, -1); }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 34px 24px 8px;
    position: relative;
    z-index: 14;
  }

  .header-spacer {
    width: 36px;
    flex-shrink: 0;
  }

  .header-title-block {
    text-align: center;
    flex: 1;
  }

  .modal-eyebrow {
    font-family: var(--font-mono);
    font-size: 10.5px;
    color: var(--kf-cerulean);
    letter-spacing: 0.14em;
    text-transform: uppercase;
  }

  .modal-title {
    margin: 2px 0 0;
    font-family: var(--font-display);
    font-size: 22px;
    color: var(--kf-ochre);
    letter-spacing: 0.06em;
  }

  .jewel-close-btn {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    padding: 0;
    background: transparent;
    border: none;
    border-radius: 999px;
    cursor: pointer;
    transition: transform 170ms cubic-bezier(0.16, 1, 0.3, 1), filter 170ms ease;
  }

  .jewel-close-btn:hover {
    transform: scale(1.1);
    filter: brightness(1.18) drop-shadow(0 0 10px rgba(246, 211, 136, 0.52));
  }

  .jewel-close-btn:active {
    transform: scale(0.94);
  }

  .jewel-close-btn:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 3px;
  }

  .filigree-rule {
    width: 100%;
    height: 16px;
    flex-shrink: 0;
    display: block;
    pointer-events: none;
  }

  .filigree-rule.footer-rule {
    height: 12px;
  }

  .settings-body {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 10px 24px 16px;
    overflow-y: auto;
  }

  .settings-section {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 11px;
    padding: 15px 17px;
    border-radius: 16px;
    border: 1px solid rgba(220, 162, 72, 0.34);
    background:
      radial-gradient(ellipse at 10% 0%, rgba(70, 217, 236, 0.08), transparent 55%),
      radial-gradient(ellipse at 92% 100%, rgba(220, 162, 72, 0.07), transparent 55%),
      rgba(6, 18, 22, 0.66);
    box-shadow:
      inset 0 1px 0 rgba(255, 240, 188, 0.16),
      0 4px 16px rgba(0, 0, 0, 0.28);
  }

  .section-header-row,
  .section-head-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-bottom: 7px;
    border-bottom: 1px solid rgba(246, 211, 136, 0.18);
  }

  .section-heading {
    margin: 0;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-family: var(--font-display);
    font-size: 15.5px;
    letter-spacing: 0.05em;
    color: var(--kf-ochre);
  }

  .section-emblem {
    flex-shrink: 0;
    filter: drop-shadow(0 0 6px rgba(246, 211, 136, 0.25));
  }

  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    padding: 3px 10px;
    border-radius: 999px;
    border: 1px solid rgba(217, 161, 74, 0.48);
    background: rgba(14, 30, 34, 0.72);
    color: var(--kf-ivory-soft);
  }

  .status-dot {
    width: 6px;
    height: 6px;
    border-radius: 999px;
    background: #dca248;
    box-shadow: 0 0 6px rgba(220, 162, 72, 0.7);
  }

  .status-badge.online {
    border-color: var(--kf-cerulean);
    color: #c8f7fc;
    background: rgba(30, 168, 184, 0.22);
  }

  .status-badge.online .status-dot {
    background: #46d9ec;
    box-shadow: 0 0 8px rgba(70, 217, 236, 0.85);
  }

  .opacity-block {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .opacity-label-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .opacity-readout {
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: var(--kf-ochre);
    padding: 1px 8px;
    border-radius: 999px;
    background: rgba(246, 211, 136, 0.1);
    border: 1px solid rgba(246, 211, 136, 0.26);
  }

  .settings-range {
    width: 100%;
    height: 8px;
    accent-color: var(--kf-cerulean);
    cursor: pointer;
    -webkit-appearance: none;
    appearance: none;
    border-radius: 999px;
    background: linear-gradient(
      to right,
      rgba(70, 217, 236, 0.86) 0%,
      rgba(246, 211, 136, 0.9) var(--range-pct, 35%),
      rgba(14, 38, 44, 0.88) var(--range-pct, 35%),
      rgba(14, 38, 44, 0.88) 100%
    );
    border: 1px solid rgba(246, 211, 136, 0.38);
    box-shadow: inset 0 1px 3px rgba(0, 0, 0, 0.65);
  }

  .settings-range::-webkit-slider-thumb {
    -webkit-appearance: none;
    appearance: none;
    width: 18px;
    height: 18px;
    border-radius: 999px;
    background: radial-gradient(circle at 38% 35%, #fff8e4 0%, #46d9ec 58%, #0c5864 100%);
    border: 2px solid #f6d388;
    box-shadow:
      0 0 10px rgba(70, 217, 236, 0.55),
      0 2px 5px rgba(0, 0, 0, 0.65);
    cursor: pointer;
    transition: transform 140ms ease, box-shadow 140ms ease;
  }

  .settings-range::-webkit-slider-thumb:hover {
    transform: scale(1.14);
    box-shadow:
      0 0 14px rgba(70, 217, 236, 0.8),
      0 2px 6px rgba(0, 0, 0, 0.7);
  }

  .settings-range::-moz-range-thumb {
    width: 18px;
    height: 18px;
    border-radius: 999px;
    background: radial-gradient(circle at 38% 35%, #fff8e4 0%, #46d9ec 58%, #0c5864 100%);
    border: 2px solid #f6d388;
    box-shadow:
      0 0 10px rgba(70, 217, 236, 0.55),
      0 2px 5px rgba(0, 0, 0, 0.65);
    cursor: pointer;
  }

  .settings-range:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 4px;
  }

  .preset-row {
    display: flex;
    gap: 7px;
    flex-wrap: wrap;
  }

  .preset-btn {
    flex: 1;
    font-size: 11.5px;
    padding: 5px 10px;
  }

  .preset-btn.active-preset {
    border-color: var(--kf-cerulean);
    background: linear-gradient(
      135deg,
      rgba(30, 168, 184, 0.34) 0%,
      rgba(12, 68, 78, 0.55) 100%
    );
    color: #ffffff;
    box-shadow:
      0 0 12px rgba(70, 217, 236, 0.28),
      inset 0 1px 0 rgba(189, 250, 255, 0.38);
  }

  .opacity-help {
    margin: 0;
    font-size: 11.5px;
    color: var(--kf-ivory-dim);
    line-height: 1.4;
  }

  .toggle-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 2px;
  }

  .toggle-row {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    cursor: pointer;
    padding: 9px 12px;
    border-radius: 12px;
    border: 1px solid rgba(220, 162, 72, 0.22);
    background: rgba(9, 25, 29, 0.56);
    transition: border-color 150ms ease, background 150ms ease, box-shadow 150ms ease;
  }

  .toggle-row:hover {
    border-color: rgba(246, 211, 136, 0.45);
    background: rgba(13, 35, 40, 0.72);
  }

  .toggle-row:has(input:checked) {
    border-color: rgba(70, 217, 236, 0.48);
    background: rgba(14, 42, 48, 0.68);
    box-shadow: inset 0 1px 0 rgba(70, 217, 236, 0.16);
  }

  .kf-switch {
    margin: 2px 0 0;
    accent-color: var(--kf-cerulean);
    cursor: pointer;
    flex-shrink: 0;
  }

  .kf-switch:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 3px;
  }

  .toggle-copy {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 13px;
    color: var(--kf-ivory);
  }

  .toggle-copy small {
    font-size: 11.5px;
    color: var(--kf-ivory-dim);
  }

  .reset-keys-btn {
    padding: 3px 10px;
    font-size: 11px;
  }

  .shortcut-help {
    margin: -3px 0 0;
    font-size: 11.5px;
    color: var(--kf-ivory-dim);
    line-height: 1.4;
  }

  .shortcut-list {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .shortcut-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 8px 12px;
    border-radius: 11px;
    border: 1px solid rgba(220, 162, 72, 0.24);
    background: rgba(8, 22, 26, 0.62);
    transition: border-color 140ms ease, background 140ms ease;
  }

  .shortcut-row:hover {
    border-color: rgba(246, 211, 136, 0.42);
    background: rgba(12, 32, 37, 0.72);
  }

  .shortcut-row.is-recording {
    border-color: rgba(70, 217, 236, 0.65);
    background: rgba(16, 48, 56, 0.72);
  }

  .shortcut-meta {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
  }

  .shortcut-name {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--kf-ivory);
  }

  .shortcut-desc {
    font-size: 11px;
    color: var(--kf-ivory-dim);
  }

  .shortcut-capture-btn {
    flex-shrink: 0;
    min-width: 86px;
    padding: 5px 12px;
    border-radius: 999px;
    border: 1px solid rgba(220, 162, 72, 0.58);
    background: rgba(12, 34, 38, 0.88);
    color: var(--kf-ochre);
    font-family: var(--font-mono);
    font-size: 11.5px;
    font-weight: 600;
    letter-spacing: 0.04em;
    cursor: pointer;
    box-shadow: inset 0 1px 0 rgba(246, 211, 136, 0.22);
    transition: border-color 140ms ease, background 140ms ease, box-shadow 140ms ease, color 140ms ease;
  }

  .shortcut-capture-btn:hover {
    border-color: var(--kf-ochre);
    color: #fff6df;
    background: rgba(24, 58, 64, 0.92);
    box-shadow: 0 0 10px rgba(246, 211, 136, 0.22);
  }

  .shortcut-capture-btn.is-recording {
    border-color: var(--kf-cerulean);
    background: rgba(24, 118, 132, 0.45);
    color: #e6fbff;
    box-shadow: 0 0 14px rgba(70, 217, 236, 0.45);
  }

  .shortcut-capture-btn:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 2px;
  }

  .field-row {
    display: flex;
    gap: 10px;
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
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--kf-ivory-dim);
  }

  .modal-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 8px 24px 14px;
    position: relative;
    z-index: 14;
  }

  .shortcut-note {
    font-size: 11.5px;
    color: var(--kf-ivory-dim);
  }

  .footer-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .close-pill-btn {
    padding: 7px 16px;
  }

  .save-clasp-btn {
    display: block;
    background: transparent;
    border: none;
    padding: 0;
    cursor: pointer;
    transition: transform 170ms cubic-bezier(0.16, 1, 0.3, 1), filter 170ms ease, opacity 160ms ease;
  }

  .save-clasp-btn:hover:not(:disabled) {
    transform: scale(1.05);
    filter: brightness(1.14) drop-shadow(0 0 12px rgba(246, 211, 136, 0.5));
  }

  .save-clasp-btn:active:not(:disabled) {
    transform: scale(0.96);
  }

  .save-clasp-btn:disabled {
    opacity: 0.52;
    cursor: not-allowed;
  }

  .save-clasp-btn:focus-visible {
    outline: 2.5px solid var(--kf-cerulean);
    outline-offset: 3px;
    border-radius: 999px;
  }

  .clasp-label {
    font-family: var(--font-display);
  }

  .settings-art-row {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .settings-art-preview {
    width: 176px;
    flex-shrink: 0;
  }

  .settings-art-controls {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  @media (max-width: 620px) {
    .settings-art-row {
      flex-direction: column;
      align-items: stretch;
    }
    .settings-art-preview {
      width: min(220px, 100%);
      margin: 0 auto;
    }
  }

  /* Responsive fallback for narrow viewports */
  @media (max-width: 720px) {
    .settings-atelier {
      padding: 28px 14px 20px;
    }
    .atelier-frame-svg {
      opacity: 0.45;
    }
    .modal-header {
      padding: 30px 16px 6px;
    }
    .settings-body {
      padding: 10px 16px 14px;
    }
    .modal-footer {
      flex-direction: column;
      align-items: stretch;
      padding: 8px 16px 14px;
    }
    .footer-actions {
      justify-content: flex-end;
    }
    .field-row {
      flex-direction: column;
    }
  }
</style>
