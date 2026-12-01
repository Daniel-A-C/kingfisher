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
