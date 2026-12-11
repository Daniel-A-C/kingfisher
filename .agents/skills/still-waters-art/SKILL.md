---
name: still-waters-art
description: Craft and register new Art Nouveau stained-glass triptych artworks for Kingfisher's Still Waters screen. Use when adding custom project art or new generic stained-glass pieces to Kingfisher.
---

# Creating Still Waters Stained-Glass Triptych Art

Kingfisher's **Still Waters** screen (shown when all tasks in a project have landed) displays an ornate, animated Art Nouveau stained-glass triptych (`viewBox="0 0 460 278"`). Users can pick any registered piece per project (stored in `.kingfisher.yaml` under `project.art`) or leave it on **Auto** to match by project slug.

Follow this guide whenever creating a new project-specific or generic Still Waters artwork.

---

## 1. Architecture & File Locations

- **Shared Frame Shell**: `frontend/src/components/stillwaters/TriptychShell.svelte`
  - Provides the `460x278` cathedral triptych geometry, leaded gold borders, apex crown cabochon jewel, sill bar & Horta scroll terminals, sweeping cathedral sunbeam, interactive click ripples, and shared GPU-friendly CSS animations.
- **Art Piece Components**: `frontend/src/components/stillwaters/art/<PascalName>Art.svelte`
- **Catalog & Auto-Matching**: `frontend/src/lib/stillWatersCatalog.ts`
- **Host Component**: `frontend/src/components/StillWatersArt.svelte`

---

## 2. Coordinate System & Lancet Geometry

All artwork is drawn inside `TriptychShell`'s `viewBox="0 0 460 278"` using three clipped lancet panels:

| Panel | Clip Bounds (`x`, `y`) | Apex Center | Recommended Horizon |
| --- | --- | --- | --- |
| **Left Lancet** | `x: 18..96`, `y: 52..258` | `(57, 52)` | `y = 186` |
| **Center Cathedral Lancet** | `x: 106..354`, `y: 18..258` | `(230, 18)` | `y = 186` |
| **Right Lancet** | `x: 364..442`, `y: 52..258` | `(403, 52)` | `y = 186` |

- Keep the primary focal subject centered around `(230, 115..165)` in the central lancet so it reads clearly both at full size on Still Waters and as a 176px miniature preview in Settings.
- Mirror or harmonize the left and right lancets (reeds, vines, architecture, constellations, foliage) so the three panels feel unified across the `y = 186` horizon and `y = 258` gold sill bar.

---

## 3. Art Nouveau Stained-Glass Craft Rules

1. **Unique `uid`-Prefixed `<defs>` IDs**:
   - Every component receives `{ uid, interactive = true }` props.
   - Prefix **every** `<linearGradient>` / `<radialGradient>` / `<clipPath>` ID with `sw-{uid}-` (e.g., `id="sw-{uid}-sky"`), and reference it as `url(#sw-{uid}-sky)`.
   - Never hardcode bare IDs like `#sky` — multiple previews (Still Waters + Settings) can coexist in the DOM.
2. **Leaded Gold & Jewel Palette**:
   - Use rich dark-to-luminous gradients (`#050a14` shadows to jewel midtones and `#fff4d1` / `#f6d388` gilded highlights).
   - Outline stained-glass shapes with gilded leading (`stroke="#f6d388"` or `stroke="#e5ae52"`, `stroke-width="0.9"`–`1.7"`, `stroke-linejoin="round"`).
   - Include subtle leaded pane mullions (`opacity="0.30"`–`0.48"`) and an Alphonse Mucha–style concentric halo behind the focal subject.
   - Pass matching `accentColor` (tints apex jewel, mullion rivets, sunbeam, and click ripples) and `sideJewelColor` to `TriptychShell`.
3. **Compositor-Friendly Motion & Reduced Motion**:
   - Animate **only `transform` and `opacity`**.
   - Prefer the built-in utility classes provided by `TriptychShell.svelte` (all automatically disabled under `prefers-reduced-motion: reduce` and Kingfisher's `.reduce-motion` setting):
     - `.anim-float` — gentle bob & tilt (perched subjects, hanging lanterns)
     - `.anim-hover` — vertical hover bob (hummingbirds, kestrels, moths)
     - `.anim-reed` — bottom-anchored botanical sway (reeds, vines, pines, wheat)
     - `.anim-wave` / `.anim-wave-rev` — horizontal ribbon/water drift
     - `.anim-ripple-1` / `-2` / `-3` — staggered expanding pond ripples
     - `.anim-halo-spin` / `.anim-halo-spin-rev` — slow celestial ring or gear rotation (customize speed with `style="--dur: 36s;"`)
     - `.anim-glass-pulse` — subtle stained-glass shimmer
     - `.anim-sparkle` — twinkling 4-point star
     - `.anim-firefly` — rising luminous motes
     - `.anim-drift-down` — falling feathers or autumn leaves
     - `.anim-flutter` — rapid wing flutter
     - `.anim-wing-breathe` — slow wing expansion
     - `.anim-beam` — sweeping lighthouse beam
   - Wrap the focal subject in `<g class="sw-subject-attention">` so it subtly perks up whenever the user focuses or summons Kingfisher.

---

## 4. Component Template

```svelte
<script lang="ts">
  import TriptychShell from '../TriptychShell.svelte';

  interface Props {
    uid: string;
    interactive?: boolean;
  }

  let { uid, interactive = true }: Props = $props();
</script>

<TriptychShell
  {uid}
  {interactive}
  accentColor="#46d9ec"
  sideJewelColor="#c83e47"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Concise description of the stained-glass triptych"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="38%" r="66%">
      <stop offset="0%" stop-color="#226875" />
      <stop offset="100%" stop-color="#061419" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#174854" />
      <stop offset="100%" stop-color="#051318" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <!-- Left lancet glasswork (x: 18..96, y: 52..258) -->
  {/snippet}

  {#snippet rightLancet()}
    <!-- Right lancet glasswork (x: 364..442, y: 52..258) -->
  {/snippet}

  {#snippet centerLancet()}
    <!-- Central cathedral composition (x: 106..354, y: 18..258) -->
    <g class="sw-subject-attention">
      <!-- Focal subject -->
    </g>
  {/snippet}
</TriptychShell>
```

---

## 5. Registering in the Catalog & Board Theme Palette

Every Still Waters artwork also defines the **living stained-glass board theme** (`theme: StillWatersTheme`) for any project that uses it. When a project board is active, `App.svelte` resolves its artwork and cascades `--kf-theme-*` custom properties across the window shell, backdrop tapestry, side rails, task specimen cards, pinned glows, notes, perimeter hover ripples (`edgeHighlight.ts`), bottom corner medallions, tabs, and Grand Aviary project cards.

1. Import the new component in `frontend/src/lib/stillWatersCatalog.ts`.
2. Add an entry to `STILL_WATERS_CATALOG`:
   - `id`: kebab-case identifier matching `^[a-z0-9-]{1,48}$` (validated by Go's `SetProjectArt`).
   - `name`: Short display name shown in the dropdown.
   - `subtitle`: Concise visual tagline shown alongside the name.
   - `category`: `'project'` (for a specific repo emblem) or `'generic'` (for universal artwork).
   - `matchSlugs`: Optional array of project slugs/prefixes (e.g. `['owl']`) for automatic matching when `project.art` is unset.
   - `accentColor`: Hex color matching the piece's apex jewel (same as `theme.primary`).
   - `theme`: A `StillWatersTheme` object derived directly from the artwork's stained-glass gradients:
     - `primary`: Luminous jewel highlight (matches `accentColor`; drives borders, active glows, filigree gems, and hover ripples).
     - `primaryDeep`: Saturated deeper jewel midtone (primary buttons, upper-left shell wash).
     - `secondary`: Complementary stained-glass jewel (matches `sideJewelColor`; drives secondary corner washes, tab ribbons, and note tints).
     - `surfaceRgb`: Deep translucent stained-glass base RGB triplet (`"r, g, b"`, keep luminance very low — ~6–24 per channel — so ivory typography stays crisp over any wallpaper).
     - `cardRgb`: Slightly lighter dark-glass RGB triplet (`"r, g, b"`, ~10–38 per channel) for task specimen cards and notes.
     - `pinnedRgb`: Richer jewel-dark RGB triplet (`"r, g, b"`, ~14–56 per channel) for queued/pinned cards.
     - `motifGlyph`: Single distinctive decorative Unicode glyph (e.g., `◆`, `☽`, `❀`, `❖`, `✧`, `☾`, `✿`, `⚙`) rendered in task specimen divider gems.
   - `component`: The imported Svelte component.

---

## 6. Verification Checklist

1. Run Svelte type-checking and production build:
   ```sh
   cd frontend && npm run check && npm run build
   ```
2. Run Go tests:
   ```sh
   go test ./...
   ```
3. Rebuild and install the macOS app bundle to preview live:
   ```sh
   make install
   ```
4. Visually verify the piece across all surfaces:
   - **Still Waters** (full size + click ripple + focus animation + arch backdrop harmony)
   - **Open Tasks & Notes** (task specimen card tints, divider motif glyph, pinned glow, tag chips, hover perimeter ripple, and crisp ivory text & semantic priority legibility)
   - **Tabs & Grand Aviary (Home)** (tab cameo crown/ribbon colors and Home project card jewel glow)
   - **Settings** (176px miniature preview), plus **Reduce Motion**, **High Contrast**, and **0% Fully Transparent** modes.
