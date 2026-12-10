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
  accentColor="#fb7185"
  sideJewelColor="#ea580c"
  skyFill="url(#sw-{uid}-pond)"
  sideSkyFill="url(#sw-{uid}-sidePond)"
  ariaLabel="Art Nouveau stained-glass triptych of twin golden and vermilion koi circling in a still pond beneath lotus blossoms"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-pond" cx="50%" cy="50%" r="65%">
      <stop offset="0%" stop-color="#155e63" />
      <stop offset="55%" stop-color="#0a323a" />
      <stop offset="100%" stop-color="#04151a" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sidePond" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#0f474d" />
      <stop offset="100%" stop-color="#05181d" />
    </linearGradient>
    <linearGradient id="sw-{uid}-koiRed" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fed7aa" />
      <stop offset="40%" stop-color="#f97316" />
      <stop offset="100%" stop-color="#b91c1c" />
    </linearGradient>
    <linearGradient id="sw-{uid}-koiGold" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fef9c3" />
      <stop offset="50%" stop-color="#f59e0b" />
      <stop offset="100%" stop-color="#b45309" />
    </linearGradient>
    <linearGradient id="sw-{uid}-pad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#34d399" />
      <stop offset="100%" stop-color="#065f46" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Weeping willow fronds draping from top -->
    <g class="anim-reed" style="--dur: 5.4s;">
      <path d="M36 56 C32 108, 42 152, 34 204" fill="none" stroke="#6ee7b7" stroke-width="1.6" />
      <path d="M62 54 C68 102, 56 144, 68 192" fill="none" stroke="#34d399" stroke-width="1.5" />
    </g>
    <!-- Floating lotus pad & blossom -->
    <circle cx="56" cy="222" r="22" fill="url(#sw-{uid}-pad)" stroke="#f6d388" stroke-width="1.1" opacity="0.86" />
    <path d="M44 222 C50 206, 62 206, 68 222 C60 228, 52 228, 44 222 Z" fill="#fda4af" stroke="#fff4d1" stroke-width="0.9" />
    <circle cx="56" cy="218" r="3" fill="#fef08a" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.3">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--dur: 5.8s; --delay: 1.2s;">
      <path d="M424 56 C428 108, 418 152, 426 204" fill="none" stroke="#6ee7b7" stroke-width="1.6" />
      <path d="M398 54 C392 102, 404 144, 392 192" fill="none" stroke="#34d399" stroke-width="1.5" />
    </g>
    <circle cx="404" cy="222" r="22" fill="url(#sw-{uid}-pad)" stroke="#f6d388" stroke-width="1.1" opacity="0.86" />
    <path d="M392 222 C398 206, 410 206, 416 222 C408 228, 400 228, 392 222 Z" fill="#fda4af" stroke="#fff4d1" stroke-width="0.9" />
    <circle cx="404" cy="218" r="3" fill="#fef08a" />
  {/snippet}

  {#snippet centerLancet()}
    <!-- Concentric pond ripples -->
    <g fill="none">
      <circle cx="230" cy="144" r="74" stroke="#f6d388" stroke-width="1.1" opacity="0.45" />
      <circle cx="230" cy="144" r="56" stroke="#5eead4" stroke-width="1.2" class="anim-ripple-1" />
      <circle cx="230" cy="144" r="56" stroke="#f6d388" stroke-width="1.1" class="anim-ripple-2" />
      <circle cx="230" cy="144" r="56" stroke="#fda4af" stroke-width="1" class="anim-ripple-3" />
    </g>

    <!-- Circling Twin Koi (slow graceful rotation) -->
    <g class="sw-subject-attention">
      <g class="anim-halo-spin" style="--dur: 34s;">
        <!-- Vermilion Koi (upper arc) -->
        <path d="M180 128 C192 94, 242 84, 274 106 C284 114, 286 126, 276 130 C256 116, 214 114, 194 134 Z" fill="url(#sw-{uid}-koiRed)" stroke="#fff4d1" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M180 128 L160 116 L166 134 L156 146 L186 136 Z" fill="#fdba74" stroke="#f6d388" stroke-width="1.1" opacity="0.9" />
        <circle cx="272" cy="116" r="2.2" fill="#04151a" stroke="#fff4d1" stroke-width="0.8" />

        <!-- Golden Koi (lower arc) -->
        <path d="M280 160 C268 194, 218 204, 186 182 C176 174, 174 162, 184 158 C204 172, 246 174, 266 154 Z" fill="url(#sw-{uid}-koiGold)" stroke="#fff4d1" stroke-width="1.5" stroke-linejoin="round" />
        <path d="M280 160 L300 172 L294 154 L304 142 L274 152 Z" fill="#fef08a" stroke="#f6d388" stroke-width="1.1" opacity="0.9" />
        <circle cx="188" cy="172" r="2.2" fill="#04151a" stroke="#fff4d1" stroke-width="0.8" />
      </g>
    </g>

    <!-- Upper crown lotus blossom -->
    <g stroke="#f6d388" stroke-width="1.1">
      <path d="M230 34 C218 46, 218 62, 230 68 C242 62, 242 46, 230 34 Z" fill="#fb7185" />
      <path d="M230 68 C210 62, 202 48, 210 40 C220 46, 226 56, 230 68 Z" fill="#fda4af" />
      <path d="M230 68 C250 62, 258 48, 250 40 C240 46, 234 56, 230 68 Z" fill="#fda4af" />
      <circle cx="230" cy="56" r="4" fill="#fef08a" />
    </g>

    <g pointer-events="none">
      <circle cx="164" cy="218" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 4.8s;" />
      <circle cx="296" cy="214" r="1.8" fill="#5eead4" class="anim-firefly" style="--dur: 5.4s; --delay: 1.2s;" />
    </g>
  {/snippet}
</TriptychShell>
