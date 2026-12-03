/**
 * Subtle mouse-following ripple shimmer for Kingfisher's background Art Nouveau tapestry.
 *
 * Projects pointer movement on `.kf-shell` into the `.kf-tapestry` SVG viewBox
 * (`1400 × 900`, `xMidYMid slice`) and drives a lightweight SVG `<mask>` composed of:
 *   1. A soft, spring-lagged proximity glow that gently illuminates nearby gold & cerulean lines.
 *   2. Up to 4 pooled expanding annular ripple rings spawned along the pointer's wake so the
 *      faint background filigree lines catch passing ripples of light.
 *
 * Completely idles (cancels requestAnimationFrame) once the cursor rests and ripples dissipate,
 * and respects both OS `prefers-reduced-motion: reduce` and Kingfisher's `.reduce-motion` class.
 */

import { isElementReducedMotion } from './motion';

const VIEW_W = 1400;
const VIEW_H = 900;
const MAX_RIPPLES = 4;
const RIPPLE_SPAWN_DIST = 62; // SVG units of pointer travel between spawned ripples
const RIPPLE_MIN_INTERVAL_MS = 135;
const RIPPLE_DURATION_MS = 1250;
const RIPPLE_START_R = 22;
const RIPPLE_END_R = 310;

interface RippleSlot {
  el: SVGCircleElement;
  active: boolean;
  x: number;
  y: number;
  startTime: number;
}

function isMotionDisabled(shell: HTMLElement): boolean {
  if (shell.classList.contains('fully-transparent')) return true;
  return isElementReducedMotion(shell);
}

function easeOutQuad(t: number): number {
  return 1 - (1 - t) * (1 - t);
}

/**
 * Svelte action: attach to `<svg class="kf-tapestry" use:tapestryRipple>`.
 * Expects the SVG to contain `#kfTapestryProxCircle` and `.kf-tapestry-ring-circle`
 * elements inside its ripple `<mask>`.
 */
export function tapestryRipple(svg: SVGSVGElement) {
  const shell = svg.parentElement;
  if (!shell) return {};

  const proxCircle = svg.querySelector<SVGCircleElement>('#kfTapestryProxCircle');
  const ringNodes = Array.from(
    svg.querySelectorAll<SVGCircleElement>('.kf-tapestry-ring-circle')
  ).slice(0, MAX_RIPPLES);

  if (!proxCircle || ringNodes.length === 0) return {};

  const ripples: RippleSlot[] = ringNodes.map((el) => ({
    el,
    active: false,
    x: 0,
    y: 0,
    startTime: 0,
  }));

  let rafId = 0;
  let pointerInside = false;
  let targetX = VIEW_W * 0.5;
  let targetY = VIEW_H * 0.5;
  let smoothX = targetX;
  let smoothY = targetY;
  let proxAlpha = 0;
  let hasInitialPos = false;

  let lastSpawnX = 0;
  let lastSpawnY = 0;
  let lastSpawnTime = 0;
  let nextSlot = 0;
  let lastFrameTime = 0;

  let cachedRect = svg.getBoundingClientRect();
  function updateRect() {
    cachedRect = svg.getBoundingClientRect();
  }
  const resizeObserver =
    typeof ResizeObserver !== 'undefined' ? new ResizeObserver(updateRect) : null;
  resizeObserver?.observe(svg);
  window.addEventListener('resize', updateRect, { passive: true });

  function clientToSvg(clientX: number, clientY: number): { x: number; y: number } {
    const rect = cachedRect;
    if (rect.width <= 0 || rect.height <= 0) {
      return { x: VIEW_W * 0.5, y: VIEW_H * 0.5 };
    }
    // Exact inverse of preserveAspectRatio="xMidYMid slice"
    const scale = Math.max(rect.width / VIEW_W, rect.height / VIEW_H);
    const offsetX = (rect.width - VIEW_W * scale) * 0.5;
    const offsetY = (rect.height - VIEW_H * scale) * 0.5;
    return {
      x: (clientX - rect.left - offsetX) / scale,
      y: (clientY - rect.top - offsetY) / scale,
    };
  }

  function resetAll() {
    if (rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
    proxAlpha = 0;
    proxCircle?.setAttribute('opacity', '0');
    for (const r of ripples) {
      r.active = false;
      r.el.setAttribute('opacity', '0');
    }
  }

  function spawnRipple(x: number, y: number, now: number) {
    const slot = ripples[nextSlot];
    nextSlot = (nextSlot + 1) % ripples.length;
    slot.active = true;
    slot.x = x;
    slot.y = y;
    slot.startTime = now;
    slot.el.setAttribute('cx', x.toFixed(1));
    slot.el.setAttribute('cy', y.toFixed(1));
    lastSpawnX = x;
    lastSpawnY = y;
    lastSpawnTime = now;
  }

  function ensureRunning() {
    if (!rafId) {
      lastFrameTime = performance.now();
      rafId = requestAnimationFrame(tick);
    }
  }

  function tick(now: number) {
    rafId = 0;

    if (isMotionDisabled(shell!)) {
      resetAll();
      return;
    }

    const dt = Math.min(48, Math.max(4, now - lastFrameTime));
    lastFrameTime = now;

    // Frame-rate-independent gentle spring follow for the proximity glow
    const lerp = 1 - Math.exp(-dt * 0.01);
    smoothX += (targetX - smoothX) * lerp;
    smoothY += (targetY - smoothY) * lerp;

    const targetProx = pointerInside ? 0.68 : 0;
    const alphaLerp = 1 - Math.exp(-dt * (pointerInside ? 0.008 : 0.005));
    proxAlpha += (targetProx - proxAlpha) * alphaLerp;
    if (!pointerInside && proxAlpha < 0.004) proxAlpha = 0;

    proxCircle!.setAttribute('cx', smoothX.toFixed(1));
    proxCircle!.setAttribute('cy', smoothY.toFixed(1));
    proxCircle!.setAttribute('opacity', proxAlpha.toFixed(3));

    let anyRippleActive = false;

    for (const r of ripples) {
      if (!r.active) continue;
      const t = (now - r.startTime) / RIPPLE_DURATION_MS;
      if (t >= 1) {
        r.active = false;
        r.el.setAttribute('opacity', '0');
        continue;
      }

      anyRippleActive = true;
      const eased = easeOutQuad(t);
      const radius = RIPPLE_START_R + (RIPPLE_END_R - RIPPLE_START_R) * eased;

      // Soft rise over the first 16%, then unhurried dissipation across the rest
      const fadeIn = Math.min(1, t / 0.16);
      const fadeOut = Math.pow(Math.max(0, 1 - t), 1.55);
      const opacity = fadeIn * fadeOut * 0.85;

      r.el.setAttribute('r', radius.toFixed(1));
      r.el.setAttribute('opacity', opacity.toFixed(3));
    }

    const stillSettling =
      Math.abs(targetX - smoothX) > 0.4 ||
      Math.abs(targetY - smoothY) > 0.4 ||
      Math.abs(targetProx - proxAlpha) > 0.005;

    if (anyRippleActive || stillSettling) {
      rafId = requestAnimationFrame(tick);
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (e.pointerType === 'touch') return;
    if (isMotionDisabled(shell!)) {
      if (rafId || proxAlpha > 0) resetAll();
      return;
    }

    const pt = clientToSvg(e.clientX, e.clientY);
    targetX = pt.x;
    targetY = pt.y;
    pointerInside = true;

    const now = performance.now();

    if (!hasInitialPos) {
      hasInitialPos = true;
      smoothX = pt.x;
      smoothY = pt.y;
      lastSpawnX = pt.x;
      lastSpawnY = pt.y;
      lastSpawnTime = now - RIPPLE_MIN_INTERVAL_MS;
    } else {
      const dist = Math.hypot(pt.x - lastSpawnX, pt.y - lastSpawnY);
      if (dist >= RIPPLE_SPAWN_DIST && now - lastSpawnTime >= RIPPLE_MIN_INTERVAL_MS) {
        spawnRipple(pt.x, pt.y, now);
      }
    }

    ensureRunning();
  }

  function handlePointerLeave() {
    pointerInside = false;
    hasInitialPos = false;
    if (proxAlpha > 0 || ripples.some((r) => r.active)) {
      ensureRunning();
    }
  }

  shell.addEventListener('pointermove', handlePointerMove, { passive: true });
  shell.addEventListener('pointerleave', handlePointerLeave);

  return {
    destroy() {
      shell.removeEventListener('pointermove', handlePointerMove);
      shell.removeEventListener('pointerleave', handlePointerLeave);
      window.removeEventListener('resize', updateRect);
      resizeObserver?.disconnect();
      resetAll();
    },
  };
}
