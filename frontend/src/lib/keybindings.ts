export type ShortcutAction =
  | 'home'
  | 'capture'
  | 'settings'
  | 'chronicle'
  | 'switcher'
  | 'cycle_opacity'
  | 'close_tab';

export interface ShortcutMeta {
  action: ShortcutAction;
  label: string;
  description: string;
  defaultBinding: string;
}

export const SHORTCUT_CATALOG: ShortcutMeta[] = [
  {
    action: 'home',
    label: 'Home Menu (The Grand Aviary)',
    description: 'Top-left Kingfisher crest',
    defaultBinding: 'Meta+0',
  },
  {
    action: 'capture',
    label: 'Quick Capture',
    description: 'Top-right starburst medallion',
    defaultBinding: 'Meta+n',
  },
  {
    action: 'settings',
    label: 'Settings & Accessibility',
    description: 'Bottom-left astrolabe medallion',
    defaultBinding: 'Meta+,',
  },
  {
    action: 'chronicle',
    label: 'Conservatory Chronicle',
    description: 'Bottom-right crescent moon medallion',
    defaultBinding: 'Meta+l',
  },
  {
    action: 'switcher',
    label: 'Quick Project Switcher',
    description: 'Jump to or initialize a project',
    defaultBinding: 'Meta+k',
  },
  {
    action: 'cycle_opacity',
    label: 'Cycle Glass Opacity',
    description: 'Step between Clear, Stained, and Deep glass',
    defaultBinding: 'Meta+Shift+t',
  },
  {
    action: 'close_tab',
    label: 'Close Active Tab',
    description: 'Close the current project tab',
    defaultBinding: 'Meta+w',
  },
];

export const DEFAULT_KEYBINDINGS: Record<ShortcutAction, string> = Object.fromEntries(
  SHORTCUT_CATALOG.map((item) => [item.action, item.defaultBinding])
) as Record<ShortcutAction, string>;

export function resolveKeybindings(
  custom?: Record<string, string>
): Record<ShortcutAction, string> {
  const merged = { ...DEFAULT_KEYBINDINGS };
  if (custom) {
    for (const item of SHORTCUT_CATALOG) {
      const val = custom[item.action]?.trim();
      if (val) {
        merged[item.action] = val;
      }
    }
  }
  return merged;
}

const MODIFIER_KEYS = new Set(['Meta', 'Control', 'Alt', 'Shift', 'CapsLock', 'OS']);

function normalizeKeyName(key: string): string {
  if (key === ' ') return 'Space';
  if (key.length === 1) return key.toLowerCase();
  return key;
}

/** Converts a KeyboardEvent into a canonical binding string like "Meta+Shift+t". */
export function eventToBinding(e: KeyboardEvent): string | null {
  if (MODIFIER_KEYS.has(e.key)) return null;
  if (e.key === 'Escape') return null;

  const parts: string[] = [];
  if (e.metaKey) parts.push('Meta');
  if (e.ctrlKey) parts.push('Ctrl');
  if (e.altKey) parts.push('Alt');
  if (e.shiftKey) parts.push('Shift');

  // Require at least one modifier for global shortcuts so normal typing isn't hijacked
  if (parts.length === 0) return null;

  parts.push(normalizeKeyName(e.key));
  return parts.join('+');
}

/** Checks whether a KeyboardEvent matches a canonical binding string. */
export function matchesBinding(e: KeyboardEvent, binding: string): boolean {
  if (!binding) return false;
  const tokens = binding.split('+').filter(Boolean);
  if (tokens.length === 0) return false;

  const expectedKey = tokens[tokens.length - 1];
  const mods = new Set(tokens.slice(0, -1).map((m) => m.toLowerCase()));

  const wantMeta = mods.has('meta') || mods.has('cmd') || mods.has('command');
  const wantCtrl = mods.has('ctrl') || mods.has('control');
  const wantAlt = mods.has('alt') || mods.has('opt') || mods.has('option');
  const wantShift = mods.has('shift');

  // Allow Ctrl on non-mac if binding only specifies Meta
  const metaMatches = wantMeta ? e.metaKey || (!wantCtrl && e.ctrlKey) : !e.metaKey;
  const ctrlMatches = wantCtrl ? e.ctrlKey : wantMeta ? true : !e.ctrlKey;
  if (!metaMatches || !ctrlMatches) return false;
  if (e.altKey !== wantAlt) return false;
  if (e.shiftKey !== wantShift) return false;

  return normalizeKeyName(e.key) === normalizeKeyName(expectedKey);
}

/** Formats a canonical binding string into compact macOS glyph notation (e.g. "⌘⇧T"). */
export function formatBinding(binding: string): string {
  if (!binding) return 'Unbound';
  const tokens = binding.split('+').filter(Boolean);
  if (tokens.length === 0) return 'Unbound';

  const key = tokens[tokens.length - 1];
  const mods = tokens.slice(0, -1);
  let out = '';
  for (const m of mods) {
    switch (m.toLowerCase()) {
      case 'ctrl':
      case 'control':
        out += '⌃';
        break;
      case 'alt':
      case 'opt':
      case 'option':
        out += '⌥';
        break;
      case 'shift':
        out += '⇧';
        break;
      case 'meta':
      case 'cmd':
      case 'command':
        out += '⌘';
        break;
    }
  }
  if (key.length === 1) {
    out += key.toUpperCase();
  } else if (key === 'Space') {
    out += 'Space';
  } else {
    out += key;
  }
  return out;
}
