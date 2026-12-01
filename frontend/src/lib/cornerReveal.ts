export type CornerOrigin = 'tl' | 'tr' | 'bl' | 'br';

export const CORNER_REVEAL_ORIGIN: Record<CornerOrigin, string> = {
  tl: '46px 41px',
  tr: 'calc(100% - 46px) 41px',
  bl: '46px calc(100% - 41px)',
  br: 'calc(100% - 46px) calc(100% - 41px)',
};

export const CORNER_EXPAND_MS = 580;
export const CORNER_RETRACT_MS = 475;
export const MODAL_RETRACT_MS = 400;

export function prefersReducedMotion(prefReduceMotion: boolean): boolean {
  if (prefReduceMotion) return true;
  if (typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
    return true;
  }
  return false;
}

function easeOutQuart(t: number): number {
  return 1 - Math.pow(1 - t, 3.2);
}

function easeInOutCubic(t: number): number {
  return t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2;
}

/**
 * Drives the feathered radial mask (`--kf-iris-r`) via requestAnimationFrame.
 * This avoids a WKWebView bug where the very first CSS `@property` keyframe
 * animation inside `mask-image` snaps straight to its end frame.
 */
export function runIrisAnimation(opts: {
  targetEl: HTMLElement | null;
  arcEl: HTMLElement | null;
  direction: 'expand' | 'retract';
  durationMs: number;
  onDone: () => void;
}): () => void {
  const { targetEl, arcEl, direction, durationMs, onDone } = opts;
  const fromR = direction === 'expand' ? 0 : 168;
  const toR = direction === 'expand' ? 168 : 0;

  let cancelled = false;
  let rafId = 0;

  // Frame 0: lock initial radius synchronously before first paint
  if (targetEl) {
    targetEl.style.setProperty('--kf-iris-r', `${fromR}%`);
    if (direction === 'retract') {
      targetEl.style.opacity = '1';
    }
  }
  if (arcEl) {
    arcEl.style.setProperty('--kf-iris-r', `${fromR}%`);
    arcEl.style.opacity = direction === 'expand' ? '0.72' : '0.45';
  }

  // Wait one animation frame so the newly mounted view finishes its initial layout/paint at 0%
  rafId = requestAnimationFrame(() => {
    if (cancelled) return;
    const startTime = performance.now();

    const step = (now: number) => {
      if (cancelled) return;
      const rawT = Math.min(1, (now - startTime) / durationMs);
      const eased = direction === 'expand' ? easeOutQuart(rawT) : easeInOutCubic(rawT);
      const r = fromR + (toR - fromR) * eased;
      const rStr = `${r.toFixed(2)}%`;

      if (targetEl) {
        targetEl.style.setProperty('--kf-iris-r', rStr);
        if (direction === 'retract') {
          targetEl.style.opacity = rawT > 0.8 ? String(Math.max(0, (1 - rawT) / 0.2)) : '1';
        }
      }
      if (arcEl) {
        arcEl.style.setProperty('--kf-iris-r', rStr);
        const arcAlpha =
          direction === 'expand'
            ? rawT < 0.65
              ? 0.72 - rawT * 0.45
              : Math.max(0, 0.4275 * (1 - (rawT - 0.65) / 0.35))
            : Math.max(0, 0.45 * (1 - rawT));
        arcEl.style.opacity = arcAlpha.toFixed(3);
      }

      if (rawT < 1) {
        rafId = requestAnimationFrame(step);
      } else {
        if (targetEl) {
          targetEl.style.removeProperty('--kf-iris-r');
          targetEl.style.removeProperty('opacity');
        }
        if (arcEl) {
          arcEl.style.removeProperty('--kf-iris-r');
          arcEl.style.removeProperty('opacity');
        }
        onDone();
      }
    };

    rafId = requestAnimationFrame(step);
  });

  return () => {
    cancelled = true;
    if (rafId) cancelAnimationFrame(rafId);
    if (targetEl) {
      targetEl.style.removeProperty('--kf-iris-r');
      targetEl.style.removeProperty('opacity');
    }
    if (arcEl) {
      arcEl.style.removeProperty('--kf-iris-r');
      arcEl.style.removeProperty('opacity');
    }
  };
}
