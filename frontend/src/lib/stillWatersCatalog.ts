import type { Component } from 'svelte';
import KingfisherArt from '../components/stillwaters/art/KingfisherArt.svelte';
import CorvidaeArt from '../components/stillwaters/art/CorvidaeArt.svelte';
import HummingbirdArt from '../components/stillwaters/art/HummingbirdArt.svelte';
import RookeryArt from '../components/stillwaters/art/RookeryArt.svelte';
import KestrelArt from '../components/stillwaters/art/KestrelArt.svelte';
import OwlArt from '../components/stillwaters/art/OwlArt.svelte';
import BisArt from '../components/stillwaters/art/BisArt.svelte';
import DotconfigArt from '../components/stillwaters/art/DotconfigArt.svelte';
import KoiSanctuaryArt from '../components/stillwaters/art/KoiSanctuaryArt.svelte';
import LunaMothArt from '../components/stillwaters/art/LunaMothArt.svelte';
import LighthouseArt from '../components/stillwaters/art/LighthouseArt.svelte';
import AstrolabeArt from '../components/stillwaters/art/AstrolabeArt.svelte';
import OrchidArt from '../components/stillwaters/art/OrchidArt.svelte';

export type StillWatersArtComponent = Component<{
  uid: string;
  interactive?: boolean;
}>;

export interface StillWatersTheme {
  /** Primary luminous jewel highlight (borders, active glows, filigree gems, ripples) */
  primary: string;
  /** Deeper saturated jewel midtone (primary buttons, pinned gradients, top-left wash) */
  primaryDeep: string;
  /** Complementary stained-glass jewel (secondary wash, ribbon tails, accent gems) */
  secondary: string;
  /** Translucent dark stained-glass shell base RGB ("r, g, b") */
  surfaceRgb: string;
  /** Translucent dark stained-glass task card RGB ("r, g, b") */
  cardRgb: string;
  /** Richer jewel-dark surface RGB for queued/pinned cards ("r, g, b") */
  pinnedRgb: string;
  /** Signature decorative glyph for task card divider gems & subtle accents */
  motifGlyph: string;
}

export interface StillWatersArtMeta {
  id: string;
  name: string;
  subtitle: string;
  category: 'project' | 'generic';
  matchSlugs?: string[];
  accentColor: string;
  theme: StillWatersTheme;
  component: StillWatersArtComponent;
}

export const STILL_WATERS_CATALOG: StillWatersArtMeta[] = [
  // Project-Specific Emblems
  {
    id: 'kingfisher',
    name: 'Kingfisher',
    subtitle: 'Willow bough & cerulean still water',
    category: 'project',
    matchSlugs: ['kingfisher', 'kng'],
    accentColor: '#46d9ec',
    theme: {
      primary: '#46d9ec',
      primaryDeep: '#1ea8b8',
      secondary: '#c83e47',
      surfaceRgb: '7, 20, 24',
      cardRgb: '11, 27, 32',
      pinnedRgb: '14, 42, 48',
      motifGlyph: '◆',
    },
    component: KingfisherArt,
  },
  {
    id: 'corvidae',
    name: 'Corvidae',
    subtitle: 'Obsidian raven & crescent moon',
    category: 'project',
    matchSlugs: ['corvidae', 'crv'],
    accentColor: '#b794f6',
    theme: {
      primary: '#b794f6',
      primaryDeep: '#6d28d9',
      secondary: '#8b5cf6',
      surfaceRgb: '11, 8, 24',
      cardRgb: '18, 13, 38',
      pinnedRgb: '32, 22, 62',
      motifGlyph: '☽',
    },
    component: CorvidaeArt,
  },
  {
    id: 'hummingbird',
    name: 'Hummingbird',
    subtitle: 'Emerald wings & crimson trumpet vine',
    category: 'project',
    matchSlugs: ['hummingbird', 'hmm'],
    accentColor: '#34d399',
    theme: {
      primary: '#34d399',
      primaryDeep: '#059669',
      secondary: '#f43f5e',
      surfaceRgb: '6, 22, 19',
      cardRgb: '10, 32, 27',
      pinnedRgb: '14, 48, 39',
      motifGlyph: '❀',
    },
    component: HummingbirdArt,
  },
  {
    id: 'rookery',
    name: 'Rookery',
    subtitle: 'Twilight belfry & amber lantern rooks',
    category: 'project',
    matchSlugs: ['rookery', 'rkr'],
    accentColor: '#f59e0b',
    theme: {
      primary: '#f59e0b',
      primaryDeep: '#b45309',
      secondary: '#d97706',
      surfaceRgb: '17, 13, 24',
      cardRgb: '26, 20, 34',
      pinnedRgb: '44, 30, 24',
      motifGlyph: '❖',
    },
    component: RookeryArt,
  },
  {
    id: 'kestrel',
    name: 'Kestrel',
    subtitle: 'Hovering falcon & sunlit moorland wind',
    category: 'project',
    matchSlugs: ['kestrel', 'kst'],
    accentColor: '#fb923c',
    theme: {
      primary: '#fb923c',
      primaryDeep: '#c2410c',
      secondary: '#ea580c',
      surfaceRgb: '22, 14, 16',
      cardRgb: '32, 21, 22',
      pinnedRgb: '50, 28, 22',
      motifGlyph: '✧',
    },
    component: KestrelArt,
  },
  {
    id: 'owl',
    name: 'Owl',
    subtitle: 'Nocturnal horned owl & full moon halo',
    category: 'project',
    matchSlugs: ['owl'],
    accentColor: '#fde047',
    theme: {
      primary: '#fde047',
      primaryDeep: '#ca8a04',
      secondary: '#38bdf8',
      surfaceRgb: '8, 18, 26',
      cardRgb: '13, 27, 36',
      pinnedRgb: '24, 38, 44',
      motifGlyph: '☾',
    },
    component: OwlArt,
  },
  {
    id: 'bis',
    name: 'BIS Couture',
    subtitle: 'Botanical haute-couture & silk peonies',
    category: 'project',
    matchSlugs: ['bis'],
    accentColor: '#f472b6',
    theme: {
      primary: '#f472b6',
      primaryDeep: '#be185d',
      secondary: '#e11d48',
      surfaceRgb: '22, 10, 20',
      cardRgb: '33, 15, 30',
      pinnedRgb: '52, 20, 42',
      motifGlyph: '✿',
    },
    component: BisArt,
  },
  {
    id: 'dotconfig',
    name: 'dotconfig',
    subtitle: 'Clockwork atelier & gilded brass gears',
    category: 'project',
    matchSlugs: ['dotconfig', 'dtc', 'dotfiles'],
    accentColor: '#2dd4bf',
    theme: {
      primary: '#2dd4bf',
      primaryDeep: '#0f766e',
      secondary: '#d97706',
      surfaceRgb: '7, 20, 22',
      cardRgb: '12, 30, 32',
      pinnedRgb: '16, 46, 46',
      motifGlyph: '⚙',
    },
    component: DotconfigArt,
  },

  // Generic Stained Glass Pieces
  {
    id: 'koi-sanctuary',
    name: 'Koi Sanctuary',
    subtitle: 'Circling vermilion & gold koi pond',
    category: 'generic',
    accentColor: '#fb7185',
    theme: {
      primary: '#fb7185',
      primaryDeep: '#e11d48',
      secondary: '#ea580c',
      surfaceRgb: '8, 22, 26',
      cardRgb: '14, 30, 34',
      pinnedRgb: '36, 24, 32',
      motifGlyph: '❂',
    },
    component: KoiSanctuaryArt,
  },
  {
    id: 'luna-moth',
    name: 'Luna Moth',
    subtitle: 'Celadon wings & night-blooming jasmine',
    category: 'generic',
    accentColor: '#a7f3d0',
    theme: {
      primary: '#a7f3d0',
      primaryDeep: '#10b981',
      secondary: '#818cf8',
      surfaceRgb: '10, 14, 28',
      cardRgb: '16, 22, 40',
      pinnedRgb: '22, 40, 48',
      motifGlyph: '✵',
    },
    component: LunaMothArt,
  },
  {
    id: 'stained-lighthouse',
    name: 'Coastal Beacon',
    subtitle: 'Golden lighthouse beam & cobalt waves',
    category: 'generic',
    accentColor: '#fbbf24',
    theme: {
      primary: '#fbbf24',
      primaryDeep: '#d97706',
      secondary: '#38bdf8',
      surfaceRgb: '7, 17, 30',
      cardRgb: '12, 26, 44',
      pinnedRgb: '26, 36, 52',
      motifGlyph: '✺',
    },
    component: LighthouseArt,
  },
  {
    id: 'celestial-astrolabe',
    name: 'Celestial Astrolabe',
    subtitle: 'Brass armillary rings & sapphire stars',
    category: 'generic',
    accentColor: '#60a5fa',
    theme: {
      primary: '#60a5fa',
      primaryDeep: '#2563eb',
      secondary: '#f59e0b',
      surfaceRgb: '7, 12, 28',
      cardRgb: '12, 20, 42',
      pinnedRgb: '20, 34, 66',
      motifGlyph: '✴',
    },
    component: AstrolabeArt,
  },
  {
    id: 'glasshouse-orchid',
    name: 'Glasshouse Orchid',
    subtitle: 'Crimson orchid in a conservatory dome',
    category: 'generic',
    accentColor: '#fb7185',
    theme: {
      primary: '#fb7185',
      primaryDeep: '#be123c',
      secondary: '#34d399',
      surfaceRgb: '20, 10, 20',
      cardRgb: '30, 16, 28',
      pinnedRgb: '48, 22, 38',
      motifGlyph: '✾',
    },
    component: OrchidArt,
  },
];

/** Builds an inline CSS custom-property string to cascade a Still Waters palette across the board. */
export function getThemeStyleVars(art: StillWatersArtMeta): string {
  const { theme } = art;
  return [
    `--kf-theme-primary: ${theme.primary}`,
    `--kf-theme-primary-deep: ${theme.primaryDeep}`,
    `--kf-theme-secondary: ${theme.secondary}`,
    `--kf-theme-surface-rgb: ${theme.surfaceRgb}`,
    `--kf-theme-card-rgb: ${theme.cardRgb}`,
    `--kf-theme-pinned-rgb: ${theme.pinnedRgb}`,
    `--kf-moss-rgb: ${theme.surfaceRgb}`,
    `--kf-card-rgb: ${theme.cardRgb}`,
  ].join('; ');
}

export const PROJECT_ART_ITEMS = STILL_WATERS_CATALOG.filter((a) => a.category === 'project');
export const GENERIC_ART_ITEMS = STILL_WATERS_CATALOG.filter((a) => a.category === 'generic');

const ART_BY_ID = new Map<string, StillWatersArtMeta>(
  STILL_WATERS_CATALOG.map((item) => [item.id, item])
);

function normalizeSlug(input?: string): string {
  return (input ?? '').toLowerCase().replace(/[^a-z0-9]+/g, '');
}

/** Returns the automatic artwork matched to a project name or slug (falling back to Kingfisher). */
export function getAutoMatchedArt(projectNameOrSlug?: string): StillWatersArtMeta {
  const norm = normalizeSlug(projectNameOrSlug);
  if (norm) {
    const matched = STILL_WATERS_CATALOG.find((item) =>
      item.matchSlugs?.some((slug) => normalizeSlug(slug) === norm)
    );
    if (matched) return matched;
  }
  return ART_BY_ID.get('kingfisher') ?? STILL_WATERS_CATALOG[0];
}

/** Resolves the effective Still Waters artwork given an explicit project.art ID and project name. */
export function resolveStillWatersArt(
  explicitArt?: string,
  projectNameOrSlug?: string
): StillWatersArtMeta {
  const clean = (explicitArt ?? '').trim().toLowerCase();
  if (clean) {
    const exact = ART_BY_ID.get(clean);
    if (exact) return exact;
  }
  return getAutoMatchedArt(projectNameOrSlug);
}
