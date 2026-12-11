/**
 * Procedural Victor Horta / Alphonse Mucha Art Nouveau SVG geometry helpers
 * for Kingfisher's Conservatory Chronicle.
 */

export interface RosetteGeometry {
  outerPath: string;
  innerPath: string | null;
  starburstPath: string | null;
}

export interface BotanicalLeafGeometry {
  leafPath: string;
  veinPath: string;
  twinLeafPath: string | null;
  twinVeinPath: string | null;
}

export interface WildTendril {
  curlPath: string;
  budX: number;
  budY: number;
}

export interface BranchNodePlacement {
  cx: number;
  cy: number;
  stemPath: string;
}

export interface BranchLayoutOptions {
  count: number;
  anchorX: number;
  anchorY: number;
  dir: -1 | 1;
  svgHeight: number;
  minReach: number;
  edgeMargin: number;
  maxSpread: number;
  idealRowGap: number;
  idealColGap: number;
  /** Tilt direction & intensity in [-1, 1] (negative leans left, positive leans right). */
  lean?: number;
  /** Deterministic seed for organic Art Nouveau stem & bloom variation. */
  seed?: number;
}

function f(n: number): string {
  return n.toFixed(1);
}

/**
 * Generates multi-petal Art Nouveau lotus/rosette paths for task blossoms.
 */
export function buildRosetteGeometry(
  cx: number,
  cy: number,
  r: number,
  priority: string
): RosetteGeometry {
  const petals =
    priority === 'critical' || priority === 'high' ? 6 : priority === 'medium' ? 5 : 4;

  const buildPetalRing = (count: number, radius: number, widthRatio: number, rotOffset: number) => {
    const segs: string[] = [];
    for (let i = 0; i < count; i++) {
      const a = rotOffset + (i * Math.PI * 2) / count - Math.PI / 2;
      const tipX = cx + Math.cos(a) * radius;
      const tipY = cy + Math.sin(a) * radius;
      const perp = a + Math.PI / 2;
      const w = radius * widthRatio;
      const midR = radius * 0.56;
      const c1x = cx + Math.cos(a) * midR + Math.cos(perp) * w;
      const c1y = cy + Math.sin(a) * midR + Math.sin(perp) * w;
      const c2x = cx + Math.cos(a) * midR - Math.cos(perp) * w;
      const c2y = cy + Math.sin(a) * midR - Math.sin(perp) * w;
      segs.push(
        `M ${f(cx)} ${f(cy)} Q ${f(c1x)} ${f(c1y)}, ${f(tipX)} ${f(tipY)} Q ${f(c2x)} ${f(c2y)}, ${f(cx)} ${f(cy)} Z`
      );
    }
    return segs.join(' ');
  };

  const outerPath = buildPetalRing(petals, r * 1.18, 0.44, 0);
  const innerPath =
    priority === 'critical' || priority === 'high'
      ? buildPetalRing(petals, r * 0.72, 0.36, Math.PI / petals)
      : null;

  let starburstPath: string | null = null;
  if (priority === 'critical') {
    const rays: string[] = [];
    const rayCount = 8;
    for (let i = 0; i < rayCount; i++) {
      const a = (i * Math.PI * 2) / rayCount + Math.PI / 8;
      const r1 = r * 1.15;
      const r2 = r * (i % 2 === 0 ? 1.56 : 1.38);
      rays.push(
        `M ${f(cx + Math.cos(a) * r1)} ${f(cy + Math.sin(a) * r1)} L ${f(cx + Math.cos(a) * r2)} ${f(cy + Math.sin(a) * r2)}`
      );
    }
    starburstPath = rays.join(' ');
  }

  return { outerPath, innerPath, starburstPath };
}

/**
 * Generates an outward-pointing Art Nouveau botanical leaf + gilt midrib vein
 * (with a paired twin leaflet for merge commits).
 */
export function buildBotanicalLeafGeometry(
  cx: number,
  cy: number,
  size: number,
  anchorX: number,
  anchorY: number,
  isMerge = false
): BotanicalLeafGeometry {
  const angle = Math.atan2(cy - anchorY, cx - anchorX);

  const makeLeaf = (ox: number, oy: number, len: number, width: number, theta: number) => {
    const cos = Math.cos(theta);
    const sin = Math.sin(theta);
    const pCos = -sin;
    const pSin = cos;

    // Base slightly back from center, tip extending outward
    const baseX = ox - cos * (len * 0.55);
    const baseY = oy - sin * (len * 0.55);
    const tipX = ox + cos * (len * 0.95);
    const tipY = oy + sin * (len * 0.95);

    const midX = ox + cos * (len * 0.14);
    const midY = oy + sin * (len * 0.14);

    const leftX = midX + pCos * width;
    const leftY = midY + pSin * width;
    const rightX = midX - pCos * width;
    const rightY = midY - pSin * width;

    const leafPath = `M ${f(baseX)} ${f(baseY)} Q ${f(leftX)} ${f(leftY)}, ${f(tipX)} ${f(tipY)} Q ${f(rightX)} ${f(rightY)}, ${f(baseX)} ${f(baseY)} Z`;
    const veinTipX = ox + cos * (len * 0.72);
    const veinTipY = oy + sin * (len * 0.72);
    const veinPath = `M ${f(baseX)} ${f(baseY)} L ${f(veinTipX)} ${f(veinTipY)}`;
    return { leafPath, veinPath };
  };

  if (!isMerge) {
    const primary = makeLeaf(cx, cy, size * 1.45, size * 0.76, angle);
    return {
      leafPath: primary.leafPath,
      veinPath: primary.veinPath,
      twinLeafPath: null,
      twinVeinPath: null,
    };
  }

  // Merge commit: paired twin botanical leaflets splayed symmetrically
  const left = makeLeaf(cx, cy, size * 1.32, size * 0.62, angle - 0.36);
  const right = makeLeaf(cx, cy, size * 1.32, size * 0.62, angle + 0.36);
  return {
    leafPath: left.leafPath,
    veinPath: left.veinPath,
    twinLeafPath: right.leafPath,
    twinVeinPath: right.veinPath,
  };
}

/**
 * Generates delicate Horta whiplash curls and tiny gilt buds along the empty
 * spans between consecutive vine anchor points.
 */
export function buildWildTendrils(points: { x: number; y: number }[]): WildTendril[] {
  if (points.length < 2) return [];
  const tendrils: WildTendril[] = [];
  for (let i = 0; i < points.length - 1; i++) {
    const a = points[i];
    const b = points[i + 1];
    const span = Math.hypot(b.x - a.x, b.y - a.y);
    if (span < 110) continue;

    const mx = (a.x + b.x) / 2;
    const my = (a.y + b.y) / 2;
    const dir = i % 2 === 0 ? -1 : 1;

    const c1x = mx - 16;
    const c1y = my + dir * 18;
    const c2x = mx + 12;
    const c2y = my + dir * 32;
    const endX = mx + 22;
    const endY = my + dir * 16;

    tendrils.push({
      curlPath: `M ${f(mx - 12)} ${f(my)} C ${f(c1x)} ${f(c1y)}, ${f(c2x)} ${f(c2y)}, ${f(endX)} ${f(endY)}`,
      budX: endX,
      budY: endY,
    });
  }
  return tendrils;
}

/** Deterministic pseudo-random in [-1, 1] for organic botanical variation without render jitter. */
function organicNoise(seed: number, salt: number): number {
  const x = Math.sin(seed * 127.1 + salt * 311.7) * 43758.5453123;
  return (x - Math.floor(x)) * 2 - 1;
}

/**
 * Arranges a day's task blossoms or commit leaves into an organic Art Nouveau
 * botanical spray/bouquet. Small counts stay close and intimate near the vine,
 * while larger counts unfurl across multiple arched, gently tilted tiers with
 * subtle deterministic randomness and sinuous whiplash stems.
 */
export function layoutBranchNodes(opts: BranchLayoutOptions): BranchNodePlacement[] {
  const {
    count,
    anchorX,
    anchorY,
    dir,
    svgHeight,
    minReach,
    edgeMargin,
    maxSpread,
    idealRowGap,
    idealColGap,
    lean = 0.75,
    seed = 1,
  } = opts;

  if (count <= 0) return [];

  const rawMaxReach = dir === -1 ? anchorY - edgeMargin : svgHeight - edgeMargin - anchorY;
  const maxReach = Math.max(minReach + 12, rawMaxReach);
  const availSpan = Math.max(0, maxReach - minReach);

  // Graceful Art Nouveau bouquet lean (~10°–15°) with subtle per-branch variation
  const leanSign = lean === 0 ? 1 : Math.sign(lean);
  const tiltAngle = lean * (0.19 + 0.05 * Math.abs(organicNoise(seed, 3)));
  const sinTilt = Math.sin(tiltAngle);
  const cosTilt = Math.cos(tiltAngle);
  const maxHorizontalOffset = maxSpread * 0.62;

  let nodeIndex = 0;
  const makePlacement = (
    localX: number,
    localReach: number,
    xJitterAmp: number,
    yJitterAmp: number
  ): BranchNodePlacement => {
    const idx = nodeIndex++;
    const nX = organicNoise(seed + idx * 17, 11);
    const nY = organicNoise(seed + idx * 17, 23);
    const nC1 = organicNoise(seed + idx * 17, 37);
    const nC2 = organicNoise(seed + idx * 17, 53);

    // Apply bouquet tilt (outer tiers drift gracefully in the lean direction and rows angle subtly)
    const tiltedX = localX * cosTilt + localReach * sinTilt + nX * xJitterAmp;
    const tiltedReach = localReach * cosTilt - localX * sinTilt * 0.42 + nY * yJitterAmp;

    const clampedX = Math.max(-maxHorizontalOffset, Math.min(maxHorizontalOffset, tiltedX));
    const clampedReach = Math.min(maxReach, Math.max(minReach * 0.84, tiltedReach));
    const cx = anchorX + clampedX;
    const cy = Math.max(edgeMargin, Math.min(svgHeight - edgeMargin, anchorY + dir * clampedReach));

    // Sinuous Victor Horta whiplash S-curve cubic Bézier stem
    const dx = cx - anchorX;
    const dy = cy - anchorY;
    const c1x = anchorX + dx * (0.18 + 0.08 * nC1) + leanSign * (5 + 3 * Math.abs(nC1));
    const c1y = anchorY + dy * (0.42 + 0.08 * nC2);
    const c2x = anchorX + dx * (0.76 + 0.08 * nC2) - leanSign * (3 + 2 * Math.abs(nC2));
    const c2y = anchorY + dy * (0.68 + 0.08 * nC1);

    return {
      cx,
      cy,
      stemPath: `M ${f(anchorX)} ${f(anchorY)} C ${f(c1x)} ${f(c1y)}, ${f(c2x)} ${f(c2y)}, ${f(cx)} ${f(cy)}`,
    };
  };

  if (count === 1) {
    return [makePlacement(0, minReach + 6, 4, 4)];
  }

  if (count === 2) {
    const half = Math.min(maxSpread * 0.44, idealColGap * 0.68);
    const reach = minReach + 8;
    return [
      makePlacement(-half, reach - 3, 4, 5),
      makePlacement(half, reach + 5, 4, 5),
    ];
  }

  if (count === 3) {
    const half = Math.min(maxSpread * 0.48, idealColGap * 1.05);
    const lift = Math.min(availSpan * 0.42, idealRowGap * 0.74);
    return [
      makePlacement(-half, minReach, 5, 5),
      makePlacement(0, minReach + lift, 5, 6),
      makePlacement(half, minReach + 4, 5, 5),
    ];
  }

  // Multi-tier expanding floral bouquet for 4+ nodes
  const maxPerTier = Math.max(2, Math.floor(maxSpread / (idealColGap * 0.86)) + 1);
  const minTiers = Math.ceil(count / maxPerTier);
  const maxTiersByHeight = Math.max(2, Math.floor(availSpan / (idealRowGap * 0.68)) + 1);
  const desiredTiers = Math.max(2, Math.round(Math.sqrt(count * 1.05)));
  const tierCount = Math.min(
    count,
    Math.max(2, Math.max(minTiers, Math.min(maxTiersByHeight, desiredTiers)))
  );

  // Distribute nodes across tiers so inner tiers (near vine) are slightly narrower
  // and outer tiers (out in the open space) bloom wider like a natural floral spray.
  const weights = Array.from({ length: tierCount }, (_, t) =>
    tierCount === 1 ? 1 : 0.78 + 0.44 * (t / (tierCount - 1))
  );
  const sumW = weights.reduce((acc, w) => acc + w, 0);
  const tierSizes = weights.map((w) => Math.max(1, Math.round((count * w) / sumW)));

  let assigned = tierSizes.reduce((acc, s) => acc + s, 0);
  while (assigned < count) {
    for (let t = tierCount - 1; t >= 0 && assigned < count; t--) {
      tierSizes[t]++;
      assigned++;
    }
  }
  while (assigned > count) {
    let maxIdx = 0;
    for (let t = 1; t < tierCount; t++) {
      if (tierSizes[t] > tierSizes[maxIdx]) maxIdx = t;
    }
    if (tierSizes[maxIdx] > 1) {
      tierSizes[maxIdx]--;
      assigned--;
    } else {
      break;
    }
  }

  // Leave a small headroom cushion (~8px) so tilted/jittered outer blooms don't flatten on the edge
  const effectiveAvailSpan = Math.max(0, availSpan - 8);
  const maxTierStep = idealRowGap * 1.45;
  const usedSpan = Math.min(effectiveAvailSpan, (tierCount - 1) * maxTierStep);
  const tierStep = tierCount > 1 ? usedSpan / (tierCount - 1) : 0;

  const placements: BranchNodePlacement[] = [];
  for (let t = 0; t < tierCount; t++) {
    const k = tierSizes[t];
    const tierFrac = tierCount > 1 ? t / (tierCount - 1) : 1;
    const baseReach = minReach + t * tierStep;

    // Fan flares gracefully outward on higher tiers, with a slight alternating stagger
    const tierMaxSpread = maxSpread * (0.6 + 0.34 * tierFrac);
    const naturalSpan = (k - 1) * idealColGap * (1.04 + 0.14 * tierFrac);
    const tierSpan = Math.min(tierMaxSpread, naturalSpan);
    const tierStagger = ((t % 2 === 0 ? -1 : 1) * idealColGap * 0.14) + organicNoise(seed + t * 29, 7) * 5;
    const xJitter = Math.min(idealColGap * 0.16, 6.5);
    const yJitter = Math.min(tierStep * 0.2, 8.5);

    for (let j = 0; j < k; j++) {
      const u = k === 1 ? 0 : (j / (k - 1)) * 2 - 1;
      const localX = u * (tierSpan / 2) + tierStagger;
      const archLift = k >= 3 ? Math.min(11, tierStep * 0.24) * (1 - u * u) : 0;
      placements.push(makePlacement(localX, baseReach + archLift, xJitter, yJitter));
    }
  }

  return placements;
}

/**
 * Generates a graceful arched gossamer Bézier arc connecting a hovered task
 * blossom to its auto-linked commit leaf across the vine canvas.
 */
export function buildGossamerLinkArc(
  ax: number,
  ay: number,
  bx: number,
  by: number,
  midY = 185
): string {
  const mx = (ax + bx) / 2;
  const my = (ay + by) / 2;
  const dx = bx - ax;
  const dy = by - ay;
  const dist = Math.hypot(dx, dy);
  const arch = Math.min(72, Math.max(24, dist * 0.24));
  // Bow subtly upward if both nodes are in the lower half, otherwise downward/outward
  const bowDir = my > midY ? -1 : 1;
  const cx = mx - (dy / Math.max(dist, 1)) * (arch * 0.28);
  const cy = my + bowDir * arch;
  return `M ${f(ax)} ${f(ay)} Q ${f(cx)} ${f(cy)}, ${f(bx)} ${f(by)}`;
}
