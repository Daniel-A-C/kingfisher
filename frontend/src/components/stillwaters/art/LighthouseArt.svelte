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
  accentColor="#fbbf24"
  sideJewelColor="#38bdf8"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a coastal lighthouse casting a golden beacon beam over cobalt waves"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="32%" r="68%">
      <stop offset="0%" stop-color="#1d4ed8" />
      <stop offset="50%" stop-color="#0f2557" />
      <stop offset="100%" stop-color="#060f26" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#17387a" />
      <stop offset="60%" stop-color="#0c2047" />
      <stop offset="100%" stop-color="#050e24" />
    </linearGradient>
    <linearGradient id="sw-{uid}-beam" x1="0%" y1="50%" x2="100%" y2="50%">
      <stop offset="0%" stop-color="#fef08a" stop-opacity="0.72" />
      <stop offset="65%" stop-color="#fbbf24" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#fbbf24" stop-opacity="0" />
    </linearGradient>
    <linearGradient id="sw-{uid}-sea" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#0284c7" />
      <stop offset="55%" stop-color="#0c4a6e" />
      <stop offset="100%" stop-color="#082038" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-{uid}-sea)" />
    <path d="M18 194 Q42 184, 62 194 T96 192" fill="none" stroke="#bae6fd" stroke-width="1.3" class="anim-wave" />
    <path d="M18 220 Q46 212, 72 222 T96 220" fill="none" stroke="#38bdf8" stroke-width="1.1" class="anim-wave-rev" />
    <circle cx="48" cy="88" r="1.8" fill="#fef08a" class="anim-sparkle" style="--dur: 3.5s;" />
    <circle cx="74" cy="116" r="1.4" fill="#bae6fd" class="anim-sparkle" style="--dur: 4.4s; --delay: 1s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-{uid}-sea)" />
    <path d="M364 194 Q388 184, 408 194 T442 192" fill="none" stroke="#bae6fd" stroke-width="1.3" class="anim-wave-rev" />
    <path d="M364 220 Q392 212, 418 222 T442 220" fill="none" stroke="#38bdf8" stroke-width="1.1" class="anim-wave" />
    <circle cx="412" cy="88" r="1.8" fill="#fef08a" class="anim-sparkle" style="--dur: 3.9s; --delay: 0.7s;" />
    <circle cx="386" cy="116" r="1.4" fill="#bae6fd" class="anim-sparkle" style="--dur: 4.1s; --delay: 1.8s;" />
  {/snippet}

  {#snippet centerLancet()}
    <!-- Sweeping beacon light beams -->
    <g class="anim-beam" style="transform-origin: 230px 92px;">
      <polygon points="230,92 362,48 362,134" fill="url(#sw-{uid}-beam)" />
      <polygon points="230,92 98,58 98,126" fill="url(#sw-{uid}-beam)" opacity="0.45" />
    </g>

    <circle cx="230" cy="92" r="46" fill="none" stroke="#fef08a" stroke-width="1.1" opacity="0.5" />
    <circle cx="230" cy="92" r="58" fill="none" stroke="#38bdf8" stroke-width="1" stroke-dasharray="3 6" opacity="0.46" class="anim-halo-spin" />

    <!-- Faceted cobalt sea -->
    <rect x="106" y="186" width="248" height="72" fill="url(#sw-{uid}-sea)" />
    <path d="M106 196 Q152 184, 194 196 T282 194 T354 196" fill="none" stroke="#bae6fd" stroke-width="1.5" class="anim-wave" />
    <path d="M106 222 Q160 210, 214 224 T312 220 T354 224" fill="none" stroke="#38bdf8" stroke-width="1.2" class="anim-wave-rev" />
    <path d="M106 244 Q170 236, 230 246 T354 242" fill="none" stroke="#f6d388" stroke-width="1" opacity="0.45" />

    <!-- Rocky promontory & Art Nouveau Lighthouse Tower -->
    <g class="sw-subject-attention">
      <path d="M158 258 C172 222, 196 206, 230 204 C264 206, 288 222, 302 258 Z" fill="#0f172a" stroke="#e5ae52" stroke-width="1.4" />
      <!-- Striped lighthouse shaft -->
      <path d="M214 206 L220 106 L240 106 L246 206 Z" fill="#fef3c7" stroke="#e5ae52" stroke-width="1.5" />
      <path d="M217 174 L243 174 L241 154 L219 154 Z" fill="#dc2626" stroke="#e5ae52" stroke-width="1" />
      <path d="M219 134 L241 134 L240 118 L220 118 Z" fill="#dc2626" stroke="#e5ae52" stroke-width="1" />
      <!-- Lantern gallery & glowing Fresnel lens -->
      <rect x="215" y="102" width="30" height="5" rx="2" fill="#e5ae52" />
      <rect x="221" y="84" width="18" height="18" fill="#fef08a" stroke="#e5ae52" stroke-width="1.4" />
      <circle cx="230" cy="92" r="6" fill="#ffffff" class="anim-glass-pulse" style="--dur: 2.6s;" />
      <!-- Copper cupola dome -->
      <path d="M218 84 C218 72, 242 72, 242 84 Z" fill="#0d9488" stroke="#f6d388" stroke-width="1.3" />
      <line x1="230" y1="73" x2="230" y2="62" stroke="#f6d388" stroke-width="1.6" stroke-linecap="round" />
    </g>
  {/snippet}
</TriptychShell>
