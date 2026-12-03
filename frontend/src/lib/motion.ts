import type { AIConfig, Priority } from './types';

export const DEFAULT_AI_CONFIG: Readonly<AIConfig> = {
  enabled: true,
  provider: 'ollama',
  endpoint: 'http://127.0.0.1:11434',
  model: 'qwen2.5:1.5b',
  timeout_seconds: 12,
};

const VALID_PRIORITIES = new Set<Priority>(['low', 'medium', 'high', 'critical']);

/**
 * Normalizes a task priority string from YAML/backend against the known allowlist.
 */
export function normalizePriority(value: string | undefined | null): Priority {
  const low = (value ?? '').trim().toLowerCase() as Priority;
  return VALID_PRIORITIES.has(low) ? low : 'medium';
}

/**
 * Validates an AI endpoint URL, returning a trimmed URL string if valid (http/https with host)
 * or null if invalid.
 */
export function validateAIEndpoint(raw: string): string | null {
  const trimmed = raw.trim().replace(/\/+$/, '');
  if (!trimmed) return null;
  try {
    const parsed = new URL(trimmed);
    if ((parsed.protocol !== 'http:' && parsed.protocol !== 'https:') || !parsed.host) {
      return null;
    }
    return trimmed;
  } catch {
    return null;
  }
}

/**
 * Returns true if either the OS prefers reduced motion or Kingfisher's in-app
 * reduce_motion preference is active.
 */
export function prefersReducedMotion(prefReduceMotion?: boolean): boolean {
  if (prefReduceMotion) return true;
  if (typeof document !== 'undefined' && document.querySelector('.kf-shell.reduce-motion')) {
    return true;
  }
  if (
    typeof window !== 'undefined' &&
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  ) {
    return true;
  }
  return false;
}

/**
 * Fast DOM-scoped check for reduced motion inside actions/directives.
 */
export function isElementReducedMotion(el: Element | null): boolean {
  if (el?.closest('.reduce-motion')) return true;
  if (
    typeof window !== 'undefined' &&
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  ) {
    return true;
  }
  return false;
}
