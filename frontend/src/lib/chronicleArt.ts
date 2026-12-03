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

/**
 * Generates a graceful arched gossamer Bézier arc connecting a hovered task
 * blossom to its auto-linked commit leaf across the vine canvas.
 */
export function buildGossamerLinkArc(ax: number, ay: number, bx: number, by: number): string {
  const mx = (ax + bx) / 2;
  const my = (ay + by) / 2;
  const dx = bx - ax;
  const dy = by - ay;
  const dist = Math.hypot(dx, dy);
  const arch = Math.min(72, Math.max(24, dist * 0.24));
  // Bow subtly upward if both nodes are in the lower half, otherwise downward/outward
  const bowDir = my > 185 ? -1 : 1;
  const cx = mx - (dy / Math.max(dist, 1)) * (arch * 0.28);
  const cy = my + bowDir * arch;
  return `M ${f(ax)} ${f(ay)} Q ${f(cx)} ${f(cy)}, ${f(bx)} ${f(by)}`;
}
