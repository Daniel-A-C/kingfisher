/**
 * Perimeter edge-entry light ripple for Kingfisher cards.
 *
 * When the pointer enters a card, projects the entry point onto the card's exact
 * rounded-rectangle perimeter, illuminates that contact edge, and sends two
 * luminous stained-glass light crests breaking outward in opposite directions
 * (clockwise and counter-clockwise) around the perimeter until they gently
 * dissipate into the card's hover border.
 *
 * Driven via requestAnimationFrame on an ephemeral SVG overlay (removed cleanly
 * upon completion) for silky 60/120fps stability in macOS WKWebView.
 */

const SVG_NS = 'http://www.w3.org/2000/svg';

let gradSeq = 0;

interface LineSeg {
  kind: 'line';
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  len: number;
  startS: number;
}

interface ArcSeg {
  kind: 'arc';
  cx: number;
  cy: number;
  r: number;
  a0: number; // start angle (radians, clockwise in screen coords)
  a1: number; // end angle (a0 + PI/2)
  len: number;
  startS: number;
}

type PerimSeg = LineSeg | ArcSeg;

interface Palette {
  core: string;
  ribbon: string;
  bloomInner: string;
  bloomMid: string;
}

const GOLD_PALETTE: Palette = {
  core: '#fff7db',
  ribbon: '#f6d388',
  bloomInner: 'rgba(255, 243, 204, 0.26)',
  bloomMid: 'rgba(246, 211, 136, 0.10)',
};

const CERULEAN_PALETTE: Palette = {
  core: '#e8fdff',
  ribbon: '#46d9ec',
  bloomInner: 'rgba(216, 250, 255, 0.24)',
  bloomMid: 'rgba(70, 217, 236, 0.09)',
};

function hexToRgb(hex: string): [number, number, number] | null {
  const clean = hex.trim().replace(/^#/, '');
  if (clean.length === 3) {
    const r = parseInt(clean[0] + clean[0], 16);
    const g = parseInt(clean[1] + clean[1], 16);
    const b = parseInt(clean[2] + clean[2], 16);
    return Number.isNaN(r) || Number.isNaN(g) || Number.isNaN(b) ? null : [r, g, b];
  }
  if (clean.length === 6) {
    const r = parseInt(clean.slice(0, 2), 16);
    const g = parseInt(clean.slice(2, 4), 16);
    const b = parseInt(clean.slice(4, 6), 16);
    return Number.isNaN(r) || Number.isNaN(g) || Number.isNaN(b) ? null : [r, g, b];
  }
  return null;
}

function buildJewelPalette(hex: string, mixGold = false): Palette {
  const rgb = hexToRgb(hex);
  if (!rgb) return mixGold ? GOLD_PALETTE : CERULEAN_PALETTE;
  const [rawR, rawG, rawB] = rgb;
  // For regular cards, blend the board's jewel hue gently with warm Art Nouveau gold
  const r = mixGold ? Math.round(rawR * 0.48 + 246 * 0.52) : rawR;
  const g = mixGold ? Math.round(rawG * 0.48 + 211 * 0.52) : rawG;
  const b = mixGold ? Math.round(rawB * 0.48 + 136 * 0.52) : rawB;
  const coreR = Math.min(255, Math.round(r + (255 - r) * 0.72));
  const coreG = Math.min(255, Math.round(g + (255 - g) * 0.72));
  const coreB = Math.min(255, Math.round(b + (255 - b) * 0.72));
  return {
    core: `rgb(${coreR}, ${coreG}, ${coreB})`,
    ribbon: `rgb(${r}, ${g}, ${b})`,
    bloomInner: `rgba(${coreR}, ${coreG}, ${coreB}, 0.25)`,
    bloomMid: `rgba(${r}, ${g}, ${b}, 0.11)`,
  };
}

function resolveRipplePalette(node: HTMLElement, cs: CSSStyleDeclaration): Palette {
  const localAccent =
    cs.getPropertyValue('--kf-card-accent').trim() ||
    cs.getPropertyValue('--tab-accent').trim();
  const themeAccent = localAccent || cs.getPropertyValue('--kf-theme-primary').trim();
  const isAccentFocused =
    node.matches('.pinned, .is-flight, .is-active, .in-flight') ||
    Boolean(node.closest('.kf-tab.active'));

  if (themeAccent) {
    return buildJewelPalette(themeAccent, !isAccentFocused);
  }
  return isAccentFocused ? CERULEAN_PALETTE : GOLD_PALETTE;
}

import { isElementReducedMotion } from './motion';

function parseRadius(val: string): number {
  const n = parseFloat(val);
  return Number.isFinite(n) && n > 0 ? n : 0;
}

/**
 * Builds the 8 ordered clockwise segments (4 straight edges + 4 quarter-circle arcs)
 * representing a rounded rectangle inset by `pad` inside `w × h`.
 */
function buildRoundedRectSegments(
  w: number,
  h: number,
  pad: number,
  radii: [number, number, number, number]
): { segments: PerimSeg[]; totalLen: number } {
  const x0 = pad;
  const y0 = pad;
  const x1 = Math.max(pad + 1, w - pad);
  const y1 = Math.max(pad + 1, h - pad);
  const rw = x1 - x0;
  const rh = y1 - y0;

  let [rTL, rTR, rBR, rBL] = radii.map((r) => Math.max(0, r));
  const scale = Math.min(
    1,
    rTL + rTR > 0 ? rw / (rTL + rTR) : 1,
    rBL + rBR > 0 ? rw / (rBL + rBR) : 1,
    rTL + rBL > 0 ? rh / (rTL + rBL) : 1,
    rTR + rBR > 0 ? rh / (rTR + rBR) : 1
  );
  rTL *= scale;
  rTR *= scale;
  rBR *= scale;
  rBL *= scale;

  const segments: PerimSeg[] = [];
  let cursor = 0;

  const pushLine = (lx0: number, ly0: number, lx1: number, ly1: number) => {
    const len = Math.hypot(lx1 - lx0, ly1 - ly0);
    if (len > 0.01) {
      segments.push({ kind: 'line', x0: lx0, y0: ly0, x1: lx1, y1: ly1, len, startS: cursor });
      cursor += len;
    }
  };

  const pushArc = (cx: number, cy: number, r: number, a0: number, a1: number) => {
    if (r > 0.01) {
      const len = r * Math.abs(a1 - a0);
      segments.push({ kind: 'arc', cx, cy, r, a0, a1, len, startS: cursor });
      cursor += len;
    }
  };

  // Top edge -> TR corner -> Right edge -> BR corner -> Bottom edge -> BL corner -> Left edge -> TL corner
  pushLine(x0 + rTL, y0, x1 - rTR, y0);
  pushArc(x1 - rTR, y0 + rTR, rTR, -Math.PI / 2, 0);
  pushLine(x1, y0 + rTR, x1, y1 - rBR);
  pushArc(x1 - rBR, y1 - rBR, rBR, 0, Math.PI / 2);
  pushLine(x1 - rBR, y1, x0 + rBL, y1);
  pushArc(x0 + rBL, y1 - rBL, rBL, Math.PI / 2, Math.PI);
  pushLine(x0, y1 - rBL, x0, y0 + rTL);
  pushArc(x0 + rTL, y0 + rTL, rTL, Math.PI, (3 * Math.PI) / 2);

  return { segments, totalLen: cursor };
}

function pointOnSeg(seg: PerimSeg, localS: number): { x: number; y: number } {
  const t = Math.max(0, Math.min(1, seg.len > 0 ? localS / seg.len : 0));
  if (seg.kind === 'line') {
    return {
      x: seg.x0 + (seg.x1 - seg.x0) * t,
      y: seg.y0 + (seg.y1 - seg.y0) * t,
    };
  }
  const a = seg.a0 + (seg.a1 - seg.a0) * t;
  return {
    x: seg.cx + seg.r * Math.cos(a),
    y: seg.cy + seg.r * Math.sin(a),
  };
}

/**
 * Projects a pointer coordinate (px, py) onto the closest point on the perimeter,
 * returning its arc-length position `s` and projected `(x, y)` coordinates.
 */
function projectOntoPerimeter(
  segments: PerimSeg[],
  px: number,
  py: number
): { s: number; x: number; y: number } {
  let bestDistSq = Infinity;
  let bestS = 0;
  let bestX = px;
  let bestY = py;

  for (const seg of segments) {
    let localS = 0;
    let cx = 0;
    let cy = 0;

    if (seg.kind === 'line') {
      const dx = seg.x1 - seg.x0;
      const dy = seg.y1 - seg.y0;
      const lenSq = dx * dx + dy * dy;
      const t = lenSq > 0 ? Math.max(0, Math.min(1, ((px - seg.x0) * dx + (py - seg.y0) * dy) / lenSq)) : 0;
      cx = seg.x0 + dx * t;
      cy = seg.y0 + dy * t;
      localS = t * seg.len;
    } else {
      // Angle from arc center to pointer, normalized into the quarter-circle span [a0, a1]
      let angle = Math.atan2(py - seg.cy, px - seg.cx);
      // Shift angle near [a0, a1]
      while (angle < seg.a0 - Math.PI) angle += Math.PI * 2;
      while (angle > seg.a1 + Math.PI) angle -= Math.PI * 2;
      const clamped = Math.max(seg.a0, Math.min(seg.a1, angle));
      cx = seg.cx + seg.r * Math.cos(clamped);
      cy = seg.cy + seg.r * Math.sin(clamped);
      localS = ((clamped - seg.a0) / (seg.a1 - seg.a0)) * seg.len;
    }

    const dSq = (px - cx) * (px - cx) + (py - cy) * (py - cy);
    if (dSq < bestDistSq) {
      bestDistSq = dSq;
      bestS = seg.startS + localS;
      bestX = cx;
      bestY = cy;
    }
  }

  return { s: bestS, x: bestX, y: bestY };
}

function findSegmentIndex(segments: PerimSeg[], s: number): number {
  for (let i = 0; i < segments.length; i++) {
    const seg = segments[i];
    if (s >= seg.startS && s <= seg.startS + seg.len + 1e-4) {
      return i;
    }
  }
  return 0;
}

/**
 * Constructs an exact SVG path `d` string starting at arc-length `startS` and
 * walking `walkLen` pixels in direction `dir` (+1 clockwise, -1 counter-clockwise).
 */
function buildDirectionalPath(
  segments: PerimSeg[],
  totalLen: number,
  startS: number,
  walkLen: number,
  dir: 1 | -1
): string {
  if (segments.length === 0 || totalLen <= 0 || walkLen <= 0) return '';

  const n = segments.length;
  const normStart = ((startS % totalLen) + totalLen) % totalLen;
  let idx = findSegmentIndex(segments, normStart);
  let localS = Math.max(0, Math.min(segments[idx].len, normStart - segments[idx].startS));

  const startPt = pointOnSeg(segments[idx], localS);
  const parts: string[] = [`M ${startPt.x.toFixed(2)} ${startPt.y.toFixed(2)}`];

  let remaining = walkLen;
  let guard = 0;

  while (remaining > 0.05 && guard++ < n + 4) {
    const seg = segments[idx];
    const available = dir === 1 ? seg.len - localS : localS;

    if (available > 0.01) {
      const step = Math.min(remaining, available);
      const nextLocalS = dir === 1 ? localS + step : localS - step;
      const endPt = pointOnSeg(seg, nextLocalS);

      if (seg.kind === 'line') {
        parts.push(`L ${endPt.x.toFixed(2)} ${endPt.y.toFixed(2)}`);
      } else {
        const sweep = dir === 1 ? 1 : 0;
        parts.push(
          `A ${seg.r.toFixed(2)} ${seg.r.toFixed(2)} 0 0 ${sweep} ${endPt.x.toFixed(2)} ${endPt.y.toFixed(2)}`
        );
      }

      remaining -= step;
    }

    idx = (idx + dir + n) % n;
    localS = dir === 1 ? 0 : segments[idx].len;
  }

  return parts.join(' ');
}

function createSvgEl<K extends keyof SVGElementTagNameMap>(
  tag: K,
  attrs: Record<string, string>
): SVGElementTagNameMap[K] {
  const el = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    el.setAttribute(k, v);
  }
  return el;
}

function easeOutCubic(t: number): number {
  return 1 - Math.pow(1 - t, 2.75);
}

/**
 * Svelte action: attach to any positioned card element (`use:edgeHighlight`)
 * to enable the directional edge-entry perimeter light ripple on mouseover.
 */
export function edgeHighlight(node: HTMLElement) {
  let activeRaf = 0;
  let activeSvg: SVGSVGElement | null = null;

  function cleanupOverlay() {
    if (activeRaf) {
      cancelAnimationFrame(activeRaf);
      activeRaf = 0;
    }
    if (activeSvg) {
      activeSvg.remove();
      activeSvg = null;
    }
  }

  function handlePointerEnter(e: PointerEvent) {
    // Only trigger for mouse/pen hover, never touch taps
    if (e.pointerType === 'touch') return;
    if (isElementReducedMotion(node)) return;

    const w = node.clientWidth;
    const h = node.clientHeight;
    if (w < 16 || h < 16) return;

    const rect = node.getBoundingClientRect();
    const cs = getComputedStyle(node);
    const bl = parseFloat(cs.borderLeftWidth) || 0;
    const bt = parseFloat(cs.borderTopWidth) || 0;
    const br = parseFloat(cs.borderRightWidth) || 0;
    const bb = parseFloat(cs.borderBottomWidth) || 0;

    // Pointer position in the card's padding-box coordinate space
    const px = Math.max(0, Math.min(w, e.clientX - rect.left - bl));
    const py = Math.max(0, Math.min(h, e.clientY - rect.top - bt));

    const pad = 0.8;
    const radii: [number, number, number, number] = [
      Math.max(0, parseRadius(cs.borderTopLeftRadius) - Math.max(bl, bt) * 0.5 - pad),
      Math.max(0, parseRadius(cs.borderTopRightRadius) - Math.max(br, bt) * 0.5 - pad),
      Math.max(0, parseRadius(cs.borderBottomRightRadius) - Math.max(br, bb) * 0.5 - pad),
      Math.max(0, parseRadius(cs.borderBottomLeftRadius) - Math.max(bl, bb) * 0.5 - pad),
    ];

    const { segments, totalLen } = buildRoundedRectSegments(w, h, pad, radii);
    if (totalLen < 20) return;

    const entry = projectOntoPerimeter(segments, px, py);
    const halfLen = totalLen * 0.5;
    const dCW = buildDirectionalPath(segments, totalLen, entry.s, halfLen, 1);
    const dCCW = buildDirectionalPath(segments, totalLen, entry.s, halfLen, -1);

    // Match the card, tab, or board's active Still Waters stained-glass jewel palette
    const palette = resolveRipplePalette(node, cs);

    cleanupOverlay();

    const gradId = `kf-edge-bloom-${++gradSeq}`;
    const bloomRadius = Math.max(20, Math.min(48, Math.min(w, h) * 0.34));

    const svg = createSvgEl('svg', {
      class: 'kf-edge-ripple',
      viewBox: `0 0 ${w} ${h}`,
      preserveAspectRatio: 'none',
      'aria-hidden': 'true',
    });

    const defs = createSvgEl('defs', {});
    const radial = createSvgEl('radialGradient', {
      id: gradId,
      gradientUnits: 'userSpaceOnUse',
      cx: entry.x.toFixed(2),
      cy: entry.y.toFixed(2),
      r: bloomRadius.toFixed(2),
    });
    radial.appendChild(createSvgEl('stop', { offset: '0%', 'stop-color': palette.bloomInner }));
    radial.appendChild(createSvgEl('stop', { offset: '42%', 'stop-color': palette.bloomMid }));
    radial.appendChild(createSvgEl('stop', { offset: '100%', 'stop-color': 'rgba(0, 0, 0, 0)' }));
    defs.appendChild(radial);
    svg.appendChild(defs);

    // Soft entry-edge ignition bloom right where the cursor touched the border
    const bloomCircle = createSvgEl('circle', {
      cx: entry.x.toFixed(2),
      cy: entry.y.toFixed(2),
      r: bloomRadius.toFixed(2),
      fill: `url(#${gradId})`,
      opacity: '0',
    });
    svg.appendChild(bloomCircle);

    const makeWavePair = (d: string) => {
      const aura = createSvgEl('path', {
        d,
        fill: 'none',
        stroke: palette.ribbon,
        'stroke-width': '4.2',
        'stroke-linecap': 'round',
        opacity: '0',
      });
      const core = createSvgEl('path', {
        d,
        fill: 'none',
        stroke: palette.core,
        'stroke-width': '1.6',
        'stroke-linecap': 'round',
        opacity: '0',
      });
      svg.appendChild(aura);
      svg.appendChild(core);
      return { aura, core };
    };

    const cw = makeWavePair(dCW);
    const ccw = makeWavePair(dCCW);

    node.appendChild(svg);
    activeSvg = svg;

    // Tune travel distance and crest length proportionally to the element's perimeter
    const durationMs = 880;
    const travelDist = Math.min(halfLen * 0.84, Math.max(90, totalLen * 0.38));
    const maxRibbonLen = Math.max(26, Math.min(82, totalLen * 0.13));
    const gap = halfLen + 40;

    const startTime = performance.now();

    const tick = (now: number) => {
      if (!activeSvg) return;

      const rawT = Math.min(1, (now - startTime) / durationMs);
      const eased = easeOutCubic(rawT);

      // 1. Entry-edge bloom: gentle swell on contact, then unhurried soft dissipation
      const bloomInRaw = Math.min(1, rawT / 0.18);
      const bloomIn = 1 - Math.pow(1 - bloomInRaw, 2);
      const bloomOut = rawT < 0.18 ? 1 : Math.pow(Math.max(0, 1 - (rawT - 0.18) / 0.82), 1.35);
      const bloomAlpha = bloomIn * bloomOut;
      bloomCircle.setAttribute('opacity', bloomAlpha.toFixed(3));

      // 2. Dual breaking light crests: ignite at s0, stretch slightly as they break apart,
      //    glide smoothly around the rounded corners, and gently taper + dissipate.
      const rise = Math.min(1, rawT / 0.11);
      const decay = Math.pow(Math.max(0, 1 - rawT), 1.65);
      const waveAlpha = rise * decay;

      // Length swells quickly after entry, then gently thins as the light dissipates
      const lenEnvelope = Math.sin(Math.min(1, rawT * 1.15) * Math.PI * 0.85);
      const auraLen = Math.max(6, 12 + maxRibbonLen * lenEnvelope * (1 - rawT * 0.35));
      const coreLen = Math.max(4, auraLen * 0.62);

      // Advance the leading head along the perimeter; offset is negative in SVG stroke-dashoffset
      // to push the dash forward from s = 0 along the path.
      const headPos = eased * travelDist;
      const auraStart = Math.max(0, headPos - auraLen * 0.55);
      const coreStart = Math.max(0, headPos - coreLen * 0.42);

      const auraDash = `${auraLen.toFixed(1)} ${gap.toFixed(1)}`;
      const coreDash = `${coreLen.toFixed(1)} ${gap.toFixed(1)}`;
      const auraOffset = (-auraStart).toFixed(2);
      const coreOffset = (-coreStart).toFixed(2);
      const auraOpacity = (waveAlpha * 0.52).toFixed(3);
      const coreOpacity = (waveAlpha * 0.92).toFixed(3);

      cw.aura.setAttribute('stroke-dasharray', auraDash);
      cw.aura.setAttribute('stroke-dashoffset', auraOffset);
      cw.aura.setAttribute('opacity', auraOpacity);
      cw.core.setAttribute('stroke-dasharray', coreDash);
      cw.core.setAttribute('stroke-dashoffset', coreOffset);
      cw.core.setAttribute('opacity', coreOpacity);

      ccw.aura.setAttribute('stroke-dasharray', auraDash);
      ccw.aura.setAttribute('stroke-dashoffset', auraOffset);
      ccw.aura.setAttribute('opacity', auraOpacity);
      ccw.core.setAttribute('stroke-dasharray', coreDash);
      ccw.core.setAttribute('stroke-dashoffset', coreOffset);
      ccw.core.setAttribute('opacity', coreOpacity);

      if (rawT < 1) {
        activeRaf = requestAnimationFrame(tick);
      } else {
        cleanupOverlay();
      }
    };

    activeRaf = requestAnimationFrame(tick);
  }

  node.addEventListener('pointerenter', handlePointerEnter);

  return {
    destroy() {
      node.removeEventListener('pointerenter', handlePointerEnter);
      cleanupOverlay();
    },
  };
}
