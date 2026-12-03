/**
 * Inside-out radial breathing wave controller for Kingfisher's opening/summon animation.
 *
 * Measures visible UI elements relative to the window center in a single batched read pass,
 * then assigns radial delay, outward breathing vector, and shimmer classes in a single write
 * pass so the animation radiates organically from the center out to Kingfisher's outer edge.
 */

export type BreathSource = 'launch' | 'activate' | 'raycast' | 'spotlight' | 'ipc' | string;

const SURFACE_SELECTOR = [
  '.kf-specimen',
  '.project-card',
  '.medallion',
  '.home-banner',
  '.still-waters-empty',
  '.aviary-arch',
  '.chronicle-header',
  '.day-panel',
  '.day-folio',
  '.completed-card',
  '.kf-tab',
].join(', ');

const NODE_ONLY_SELECTOR = [
  '.zone-header',
  '.vine-separator',
  '.vine-stage',
  '.chronicle-toolbar',
  '.header-action',
  '.new-tab-btn',
].join(', ');

const ORNAMENT_SELECTOR = [
  '.kf-corner',
  '.kf-corner-cartouche',
  '.kf-side-rail',
].join(', ');

const ALL_TARGETS_SELECTOR = `${SURFACE_SELECTOR}, ${NODE_ONLY_SELECTOR}, ${ORNAMENT_SELECTOR}`;

interface MeasuredTarget {
  el: HTMLElement;
  normR: number;
  ux: number;
  uy: number;
  isSurface: boolean;
  isOrnament: boolean;
}

export interface BreathWaveController {
  trigger: (shell: HTMLElement | null, source: BreathSource, reduceMotion: boolean) => void;
  cleanup: () => void;
}

export function createBreathWaveController(): BreathWaveController {
  let activeNodes: HTMLElement[] = [];
  let activeShell: HTMLElement | null = null;
  let rafId1: number | undefined;
  let rafId2: number | undefined;
  let cleanupTimer: number | undefined;
  let lastTriggerAt = 0;

  function clearActiveNodes() {
    for (const el of activeNodes) {
      el.classList.remove('kf-breath-node', 'kf-breath-surface', 'kf-breath-ornament');
      el.style.removeProperty('--kf-breath-delay');
      el.style.removeProperty('--kf-breath-dx');
      el.style.removeProperty('--kf-breath-dy');
      el.style.removeProperty('--kf-breath-scale');
    }
    activeNodes = [];

    if (activeShell) {
      activeShell.classList.remove('kf-breathing', 'kf-breathing-raycast');
      activeShell.style.removeProperty('--kf-edge-delay');
      activeShell.style.removeProperty('--kf-wave-duration');
      activeShell = null;
    }
  }

  function cancelPending() {
    if (rafId1 !== undefined) {
      cancelAnimationFrame(rafId1);
      rafId1 = undefined;
    }
    if (rafId2 !== undefined) {
      cancelAnimationFrame(rafId2);
      rafId2 = undefined;
    }
    if (cleanupTimer !== undefined) {
      window.clearTimeout(cleanupTimer);
      cleanupTimer = undefined;
    }
  }

  function trigger(shell: HTMLElement | null, source: BreathSource, reduceMotion: boolean) {
    if (!shell || reduceMotion) {
      cancelPending();
      clearActiveNodes();
      return;
    }

    if (
      typeof window !== 'undefined' &&
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    ) {
      cancelPending();
      clearActiveNodes();
      return;
    }

    const now = performance.now();
    // Coalesce back-to-back startup + macOS activate events within 140ms
    if (now - lastTriggerAt < 140 && activeShell === shell) {
      return;
    }
    lastTriggerAt = now;

    cancelPending();
    clearActiveNodes();

    const isRaycast = source === 'raycast' || source === 'spotlight';
    const waveSpreadMs = isRaycast ? 230 : 200;
    const nodeDurationMs = isRaycast ? 380 : 340;
    const edgeDelayMs = Math.round(waveSpreadMs * 0.85);
    const totalDurationMs = waveSpreadMs + nodeDurationMs + 140;

    // Frame 1: clear state settled; Frame 2: measure & start wave cleanly
    rafId1 = requestAnimationFrame(() => {
      rafId1 = undefined;
      const shellRect = shell.getBoundingClientRect();
      if (shellRect.width <= 0 || shellRect.height <= 0) return;

      const cx = shellRect.left + shellRect.width / 2;
      const cy = shellRect.top + shellRect.height / 2;
      const maxRadius = Math.max(1, Math.hypot(shellRect.width / 2, shellRect.height / 2));

      const rawTargets = shell.querySelectorAll<HTMLElement>(ALL_TARGETS_SELECTOR);
      const measured: MeasuredTarget[] = [];

      // Single batched DOM read pass
      for (const el of rawTargets) {
        const r = el.getBoundingClientRect();
        if (r.width <= 0 || r.height <= 0) continue;
        // Skip elements scrolled completely outside the visible shell
        if (
          r.bottom < shellRect.top - 24 ||
          r.top > shellRect.bottom + 24 ||
          r.right < shellRect.left - 24 ||
          r.left > shellRect.right + 24
        ) {
          continue;
        }

        const ex = r.left + r.width / 2;
        const ey = r.top + r.height / 2;
        const vx = ex - cx;
        const vy = ey - cy;
        const dist = Math.hypot(vx, vy);
        const normR = Math.min(1, dist / maxRadius);
        const ux = dist > 1 ? vx / dist : 0;
        const uy = dist > 1 ? vy / dist : 0;

        measured.push({
          el,
          normR,
          ux,
          uy,
          isSurface: el.matches(SURFACE_SELECTOR),
          isOrnament: el.matches(ORNAMENT_SELECTOR),
        });
      }

      // Single batched DOM write pass
      activeShell = shell;
      shell.style.setProperty('--kf-edge-delay', `${edgeDelayMs}ms`);
      shell.style.setProperty('--kf-wave-duration', `${waveSpreadMs + 140}ms`);

      for (const item of measured) {
        // Crisp ease-out radial timing: center lights up immediately, wave ripples swiftly outward
        const delayMs = Math.round(Math.pow(item.normR, 0.9) * waveSpreadMs);
        const pushPx = item.isOrnament
          ? 1.3
          : item.isSurface
            ? 1.4 + (1 - item.normR * 0.35) * 1.1
            : 1.1;
        const scalePeak = item.isOrnament ? 1.018 : item.isSurface ? 1.008 : 1.006;

        item.el.style.setProperty('--kf-breath-delay', `${delayMs}ms`);
        item.el.style.setProperty('--kf-breath-dx', `${(item.ux * pushPx).toFixed(2)}px`);
        item.el.style.setProperty('--kf-breath-dy', `${(item.uy * pushPx).toFixed(2)}px`);
        item.el.style.setProperty('--kf-breath-scale', scalePeak.toFixed(3));

        item.el.classList.add('kf-breath-node');
        if (item.isSurface) {
          item.el.classList.add('kf-breath-surface');
        }
        if (item.isOrnament) {
          item.el.classList.add('kf-breath-ornament');
        }
        activeNodes.push(item.el);
      }

      // Next frame toggles the shell breathing class so all animations begin in lockstep
      rafId2 = requestAnimationFrame(() => {
        rafId2 = undefined;
        shell.classList.add('kf-breathing');
        if (isRaycast) {
          shell.classList.add('kf-breathing-raycast');
        }

        cleanupTimer = window.setTimeout(() => {
          cleanupTimer = undefined;
          clearActiveNodes();
        }, totalDurationMs);
      });
    });
  }

  function cleanup() {
    cancelPending();
    clearActiveNodes();
  }

  return { trigger, cleanup };
}
