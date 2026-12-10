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
  sideJewelColor="#34d399"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a luminous crimson-and-gold botanical orchid blooming inside a Victorian glasshouse conservatory"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="40%" r="66%">
      <stop offset="0%" stop-color="#195245" />
      <stop offset="50%" stop-color="#0b2c27" />
      <stop offset="100%" stop-color="#041311" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#144439" />
      <stop offset="100%" stop-color="#051613" />
    </linearGradient>
    <radialGradient id="sw-{uid}-halo" cx="50%" cy="44%" r="44%">
      <stop offset="0%" stop-color="#ffe4e6" stop-opacity="0.45" />
      <stop offset="50%" stop-color="#fb7185" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#0b2c27" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-petal" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#ffe4e6" />
      <stop offset="42%" stop-color="#f43f5e" />
      <stop offset="100%" stop-color="#881337" />
    </linearGradient>
    <linearGradient id="sw-{uid}-fern" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#6ee7b7" />
      <stop offset="100%" stop-color="#065f46" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Conservatory stained-glass fern frond -->
    <g class="anim-reed" style="--dur: 5.8s;">
      <path d="M44 258 C42 204, 52 152, 58 92" fill="none" stroke="#6ee7b7" stroke-width="2" stroke-linecap="round" />
      <path d="M52 134 C34 128, 28 116, 40 112 C48 116, 52 126, 52 134 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M50 174 C70 166, 78 154, 66 148 C56 154, 52 164, 50 174 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M46 212 C28 204, 24 190, 36 186 C44 192, 46 202, 46 212 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="72" cy="140" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 4.6s;" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <g class="anim-reed" style="--dur: 6.2s; --delay: 1.2s;">
      <path d="M416 258 C418 204, 408 152, 402 92" fill="none" stroke="#6ee7b7" stroke-width="2" stroke-linecap="round" />
      <path d="M408 134 C426 128, 432 116, 420 112 C412 116, 408 126, 408 134 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M410 174 C390 166, 382 154, 394 148 C404 154, 408 164, 410 174 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
      <path d="M414 212 C432 204, 436 190, 424 186 C416 192, 414 202, 414 212 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="0.9" />
    </g>
    <circle cx="388" cy="140" r="2" fill="#fef08a" class="anim-firefly" style="--dur: 5s; --delay: 1s;" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="128" r="114" fill="url(#sw-{uid}-halo)" />
    <!-- Victorian glasshouse dome ribs -->
    <g fill="none" stroke="#e5ae52" stroke-width="1" opacity="0.44">
      <path d="M138 258 C138 118, 178 40, 230 24 C282 40, 322 118, 322 258" />
      <path d="M180 258 C180 132, 200 46, 230 24 C260 46, 280 132, 280 258" />
      <path d="M114 140 L346 140 M120 198 L340 198" />
    </g>

    <!-- Stem & Basal Orchid Leaves -->
    <path d="M230 258 C226 218, 234 186, 230 144" fill="none" stroke="#34d399" stroke-width="3" stroke-linecap="round" />
    <path d="M230 246 C192 224, 166 226, 152 246 C178 254, 206 254, 230 246 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="1.2" />
    <path d="M230 246 C268 224, 294 226, 308 246 C282 254, 254 254, 230 246 Z" fill="url(#sw-{uid}-fern)" stroke="#f6d388" stroke-width="1.2" />

    <!-- Grand Blooming Orchid -->
    <g class="anim-float" style="--dur: 5.6s;">
      <g class="sw-subject-attention">
        <!-- Upper dorsal sepal -->
        <path d="M230 128 C214 96, 214 66, 230 52 C246 66, 246 96, 230 128 Z" fill="url(#sw-{uid}-petal)" stroke="#f6d388" stroke-width="1.5" />
        <!-- Sweeping lateral petals -->
        <path d="M226 128 C188 106, 156 112, 148 134 C166 154, 198 154, 226 138 Z" fill="url(#sw-{uid}-petal)" stroke="#f6d388" stroke-width="1.6" />
        <path d="M234 128 C272 106, 304 112, 312 134 C294 154, 262 154, 234 138 Z" fill="url(#sw-{uid}-petal)" stroke="#f6d388" stroke-width="1.6" />
        <!-- Lower lateral sepals -->
        <path d="M226 138 C196 152, 178 178, 192 194 C210 184, 224 164, 228 144 Z" fill="#be123c" stroke="#f6d388" stroke-width="1.3" />
        <path d="M234 138 C264 152, 282 178, 268 194 C250 184, 236 164, 232 144 Z" fill="#be123c" stroke="#f6d388" stroke-width="1.3" />
        <!-- Golden-ivory ruffled orchid lip (labellum) -->
        <path d="M230 124 C216 132, 214 156, 230 168 C246 156, 244 132, 230 124 Z" fill="#fef08a" stroke="#e5ae52" stroke-width="1.5" />
        <circle cx="230" cy="138" r="6" fill="#f43f5e" stroke="#fff4d1" stroke-width="1" />
      </g>
    </g>

    <g pointer-events="none">
      <circle cx="176" cy="186" r="1.9" fill="#fef08a" class="anim-firefly" style="--dur: 4.8s;" />
      <circle cx="284" cy="182" r="1.8" fill="#6ee7b7" class="anim-firefly" style="--dur: 5.4s; --delay: 1.5s;" />
      <g class="anim-sparkle" style="--dur: 3.4s;">
        <path d="M230 34 L231.5 38.5 L236 40 L231.5 41.5 L230 46 L228.5 41.5 L224 40 L228.5 38.5 Z" fill="#fff4d1" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
