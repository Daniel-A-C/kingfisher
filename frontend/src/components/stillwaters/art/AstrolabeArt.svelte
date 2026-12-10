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
  accentColor="#60a5fa"
  sideJewelColor="#f59e0b"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau celestial astrolabe stained-glass triptych with rotating brass armillary rings, crescent moon, and sapphire starlight"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="46%" r="66%">
      <stop offset="0%" stop-color="#1e3a8a" />
      <stop offset="50%" stop-color="#111b44" />
      <stop offset="100%" stop-color="#050819" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#1d2f6f" />
      <stop offset="55%" stop-color="#0d173a" />
      <stop offset="100%" stop-color="#040714" />
    </linearGradient>
    <radialGradient id="sw-{uid}-sun" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="#fef9c3" />
      <stop offset="55%" stop-color="#f59e0b" />
      <stop offset="100%" stop-color="#b45309" />
    </radialGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Constellation lines & stars -->
    <g stroke="#93c5fd" stroke-width="0.9" opacity="0.58">
      <path d="M40 96 L68 122 L46 164 L74 202 L52 232" fill="none" />
    </g>
    <circle cx="40" cy="96" r="3" fill="#fef08a" class="anim-sparkle" style="--dur: 3.4s;" />
    <circle cx="68" cy="122" r="2.5" fill="#93c5fd" class="anim-sparkle" style="--dur: 4.1s; --delay: 0.8s;" />
    <circle cx="46" cy="164" r="3.2" fill="#fff4d1" class="anim-sparkle" style="--dur: 3.8s; --delay: 1.5s;" />
    <circle cx="74" cy="202" r="2.4" fill="#60a5fa" class="anim-sparkle" style="--dur: 4.5s; --delay: 0.4s;" />
    <circle cx="52" cy="232" r="2.8" fill="#fef08a" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.32">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g stroke="#93c5fd" stroke-width="0.9" opacity="0.58">
      <path d="M420 96 L392 122 L414 164 L386 202 L408 232" fill="none" />
    </g>
    <circle cx="420" cy="96" r="3" fill="#fef08a" class="anim-sparkle" style="--dur: 3.7s; --delay: 0.6s;" />
    <circle cx="392" cy="122" r="2.5" fill="#93c5fd" class="anim-sparkle" style="--dur: 4.3s; --delay: 1.2s;" />
    <circle cx="414" cy="164" r="3.2" fill="#fff4d1" class="anim-sparkle" style="--dur: 3.2s; --delay: 1.9s;" />
    <circle cx="386" cy="202" r="2.4" fill="#60a5fa" class="anim-sparkle" style="--dur: 4.7s; --delay: 0.9s;" />
    <circle cx="408" cy="232" r="2.8" fill="#fef08a" />
  {/snippet}

  {#snippet centerLancet()}
    <!-- Celestial meridian lines -->
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M230 18 L230 258 M106 140 L354 140 M142 52 L318 228 M318 52 L142 228" />
    </g>

    <!-- Rotating Brass Armillary Sphere -->
    <g class="sw-subject-attention">
      <circle cx="230" cy="140" r="82" fill="none" stroke="url(#sw-{uid}-gold)" stroke-width="3" />
      <circle cx="230" cy="140" r="74" fill="none" stroke="#93c5fd" stroke-width="1" stroke-dasharray="3 5" class="anim-halo-spin" style="--dur: 48s;" />
      <g class="anim-halo-spin-rev" style="--dur: 36s;">
        <ellipse cx="230" cy="140" rx="68" ry="26" fill="none" stroke="#f6d388" stroke-width="1.8" transform="rotate(-28 230 140)" />
        <ellipse cx="230" cy="140" rx="68" ry="26" fill="none" stroke="#60a5fa" stroke-width="1.5" transform="rotate(28 230 140)" />
        <!-- Orbiting planets -->
        <circle cx="288" cy="110" r="6" fill="#60a5fa" stroke="#fff4d1" stroke-width="1.1" />
        <circle cx="172" cy="170" r="5" fill="#f43f5e" stroke="#fff4d1" stroke-width="1.1" />
      </g>
      <circle cx="230" cy="140" r="42" fill="none" stroke="#f6d388" stroke-width="1.3" opacity="0.72" />
      <!-- Central golden sun emblem -->
      <circle cx="230" cy="140" r="20" fill="url(#sw-{uid}-sun)" stroke="#fff4d1" stroke-width="1.5" />
      <!-- Pedestal base -->
      <path d="M214 222 L246 222 L262 256 L198 256 Z" fill="#0f172a" stroke="url(#sw-{uid}-gold)" stroke-width="1.6" />
    </g>
  {/snippet}
</TriptychShell>
