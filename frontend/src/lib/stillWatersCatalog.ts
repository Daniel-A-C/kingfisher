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

export interface StillWatersArtMeta {
  id: string;
  name: string;
  subtitle: string;
  category: 'project' | 'generic';
  matchSlugs?: string[];
  accentColor: string;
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
    component: KingfisherArt,
  },
  {
    id: 'corvidae',
    name: 'Corvidae',
    subtitle: 'Obsidian raven & crescent moon',
    category: 'project',
    matchSlugs: ['corvidae', 'crv'],
    accentColor: '#b794f6',
    component: CorvidaeArt,
  },
  {
    id: 'hummingbird',
    name: 'Hummingbird',
    subtitle: 'Emerald wings & crimson trumpet vine',
    category: 'project',
    matchSlugs: ['hummingbird', 'hmm'],
    accentColor: '#34d399',
    component: HummingbirdArt,
  },
  {
    id: 'rookery',
    name: 'Rookery',
    subtitle: 'Twilight belfry & amber lantern rooks',
    category: 'project',
    matchSlugs: ['rookery', 'rkr'],
    accentColor: '#f59e0b',
    component: RookeryArt,
  },
  {
    id: 'kestrel',
    name: 'Kestrel',
    subtitle: 'Hovering falcon & sunlit moorland wind',
    category: 'project',
    matchSlugs: ['kestrel', 'kst'],
    accentColor: '#fb923c',
    component: KestrelArt,
  },
  {
    id: 'owl',
    name: 'Owl',
    subtitle: 'Nocturnal horned owl & full moon halo',
    category: 'project',
    matchSlugs: ['owl'],
    accentColor: '#fde047',
    component: OwlArt,
  },
  {
    id: 'bis',
    name: 'BIS Couture',
    subtitle: 'Botanical haute-couture & silk peonies',
    category: 'project',
    matchSlugs: ['bis'],
    accentColor: '#f472b6',
    component: BisArt,
  },
  {
    id: 'dotconfig',
    name: 'dotconfig',
    subtitle: 'Clockwork atelier & gilded brass gears',
    category: 'project',
    matchSlugs: ['dotconfig', 'dtc', 'dotfiles'],
    accentColor: '#2dd4bf',
    component: DotconfigArt,
  },

  // Generic Stained Glass Pieces
  {
    id: 'koi-sanctuary',
    name: 'Koi Sanctuary',
    subtitle: 'Circling vermilion & gold koi pond',
    category: 'generic',
    accentColor: '#fb7185',
    component: KoiSanctuaryArt,
  },
  {
    id: 'luna-moth',
    name: 'Luna Moth',
    subtitle: 'Celadon wings & night-blooming jasmine',
    category: 'generic',
    accentColor: '#a7f3d0',
    component: LunaMothArt,
  },
  {
    id: 'stained-lighthouse',
    name: 'Coastal Beacon',
    subtitle: 'Golden lighthouse beam & cobalt waves',
    category: 'generic',
    accentColor: '#fbbf24',
    component: LighthouseArt,
  },
  {
    id: 'celestial-astrolabe',
    name: 'Celestial Astrolabe',
    subtitle: 'Brass armillary rings & sapphire stars',
    category: 'generic',
    accentColor: '#60a5fa',
    component: AstrolabeArt,
  },
  {
    id: 'glasshouse-orchid',
    name: 'Glasshouse Orchid',
    subtitle: 'Crimson orchid in a conservatory dome',
    category: 'generic',
    accentColor: '#fb7185',
    component: OrchidArt,
  },
];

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
