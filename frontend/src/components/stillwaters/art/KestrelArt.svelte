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
  accentColor="#fb923c"
  sideJewelColor="#ea580c"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau stained-glass triptych of a copper-and-slate kestrel falcon hovering over sunlit moorland wind currents"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="38%" r="66%">
      <stop offset="0%" stop-color="#c26a28" />
      <stop offset="42%" stop-color="#22576b" />
      <stop offset="100%" stop-color="#091b24" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#8c4218" />
      <stop offset="44%" stop-color="#194557" />
      <stop offset="100%" stop-color="#091920" />
    </linearGradient>
    <radialGradient id="sw-{uid}-sun" cx="50%" cy="40%" r="44%">
      <stop offset="0%" stop-color="#fef08a" stop-opacity="0.52" />
      <stop offset="48%" stop-color="#fb923c" stop-opacity="0.24" />
      <stop offset="100%" stop-color="#9a3412" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-russet" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fdba74" />
      <stop offset="45%" stop-color="#c2410c" />
      <stop offset="100%" stop-color="#7c2d12" />
    </linearGradient>
    <linearGradient id="sw-{uid}-slate" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#93c5fd" />
      <stop offset="50%" stop-color="#334155" />
      <stop offset="100%" stop-color="#0f172a" />
    </linearGradient>
    <linearGradient id="sw-{uid}-moor" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#854d0e" />
      <stop offset="55%" stop-color="#422006" />
      <stop offset="100%" stop-color="#1c1108" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <rect x="18" y="186" width="78" height="72" fill="url(#sw-{uid}-moor)" opacity="0.92" />
    <!-- Swaying golden wheat stalks -->
    <g class="anim-reed" style="--dur: 4.8s;">
      <path d="M36 258 C38 206, 46 164, 54 108" fill="none" stroke="#f6d388" stroke-width="1.8" stroke-linecap="round" />
      <ellipse cx="52" cy="118" rx="4" ry="12" fill="#f59e0b" stroke="#fff4d1" stroke-width="0.9" />
      <path d="M64 258 C62 214, 72 174, 78 134" fill="none" stroke="#dca248" stroke-width="1.6" stroke-linecap="round" />
      <ellipse cx="77" cy="144" rx="3.4" ry="10" fill="#fb923c" stroke="#fff4d1" stroke-width="0.85" />
    </g>
    <path d="M22 152 Q56 142, 92 154" fill="none" stroke="#fef08a" stroke-width="1.1" opacity="0.55" class="anim-wave" />
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <rect x="364" y="186" width="78" height="72" fill="url(#sw-{uid}-moor)" opacity="0.92" />
    <g class="anim-reed" style="--dur: 5.2s; --delay: 1s;">
      <path d="M424 258 C422 206, 414 164, 406 108" fill="none" stroke="#f6d388" stroke-width="1.8" stroke-linecap="round" />
      <ellipse cx="408" cy="118" rx="4" ry="12" fill="#f59e0b" stroke="#fff4d1" stroke-width="0.9" />
      <path d="M396 258 C398 214, 388 174, 382 134" fill="none" stroke="#dca248" stroke-width="1.6" stroke-linecap="round" />
      <ellipse cx="383" cy="144" rx="3.4" ry="10" fill="#fb923c" stroke="#fff4d1" stroke-width="0.85" />
    </g>
    <path d="M368 152 Q404 142, 438 154" fill="none" stroke="#fef08a" stroke-width="1.1" opacity="0.55" class="anim-wave-rev" />
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="112" r="116" fill="url(#sw-{uid}-sun)" />
    <g stroke="#f6d388" stroke-width="1.1" opacity="0.46">
      <path d="M230 112 L230 18 M230 112 L172 28 M230 112 L288 28 M230 112 L126 60 M230 112 L334 60 M230 112 L106 112 M230 112 L354 112" />
    </g>
    <circle cx="230" cy="112" r="58" fill="none" stroke="#fef08a" stroke-width="1.3" opacity="0.56" />
    <circle cx="230" cy="112" r="70" fill="none" stroke="#fb923c" stroke-width="1" stroke-dasharray="5 5" opacity="0.5" class="anim-halo-spin" />

    <!-- Rolling golden moorland hills -->
    <path d="M106 258 L106 202 Q168 178, 230 198 Q292 216, 354 188 L354 258 Z" fill="url(#sw-{uid}-moor)" stroke="#f6d388" stroke-width="1.2" />
    <path d="M106 232 Q180 214, 244 232 Q302 246, 354 224" fill="none" stroke="#fb923c" stroke-width="1.1" opacity="0.52" />

    <!-- Sweeping golden wind ribbons -->
    <path d="M114 166 C158 152, 198 172, 242 162 C284 152, 316 168, 348 156" fill="none" stroke="#fef08a" stroke-width="1.3" stroke-linecap="round" opacity="0.6" class="anim-wave" />
    <path d="M122 184 C166 174, 208 188, 256 178 C294 170, 322 184, 346 176" fill="none" stroke="#93c5fd" stroke-width="1.1" stroke-linecap="round" opacity="0.48" class="anim-wave-rev" />

    <!-- Hovering Kestrel Falcon (wings arched, tail fanned) -->
    <g class="anim-hover" style="--dur: 3.1s;">
      <g class="sw-subject-attention">
        <!-- Fanned slate-and-gold tail with dark terminal band -->
        <path d="M230 132 L206 168 C222 174, 238 174, 254 168 Z" fill="url(#sw-{uid}-slate)" stroke="#f6d388" stroke-width="1.4" stroke-linejoin="round" />
        <path d="M210 162 C222 166, 238 166, 250 162" fill="none" stroke="#0f172a" stroke-width="4" />
        <path d="M208 167 C222 172, 238 172, 252 167" fill="none" stroke="#fef08a" stroke-width="1.3" />

        <!-- Swept pointed falcon wings -->
        <g class="anim-wing-breathe" style="--dur: 2.2s;">
          <path d="M222 106 C192 84, 152 76, 122 92 C142 110, 174 122, 214 122 Z" fill="url(#sw-{uid}-russet)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          <path d="M238 106 C268 84, 308 76, 338 92 C318 110, 286 122, 246 122 Z" fill="url(#sw-{uid}-russet)" stroke="#f6d388" stroke-width="1.6" stroke-linejoin="round" />
          <!-- Wingtip dark primaries -->
          <path d="M122 92 C136 96, 152 104, 166 114 C150 112, 134 104, 122 92 Z" fill="url(#sw-{uid}-slate)" stroke="#f6d388" stroke-width="1" />
          <path d="M338 92 C324 96, 308 104, 294 114 C310 112, 326 104, 338 92 Z" fill="url(#sw-{uid}-slate)" stroke="#f6d388" stroke-width="1" />
        </g>

        <!-- Falcon chest & slate crown -->
        <path d="M218 106 C222 98, 238 98, 242 106 C244 122, 238 136, 230 140 C222 136, 216 122, 218 106 Z" fill="#fef3c7" stroke="#f6d388" stroke-width="1.5" />
        <path d="M222 102 C222 90, 238 90, 238 102 C234 108, 226 108, 222 102 Z" fill="url(#sw-{uid}-slate)" stroke="#f6d388" stroke-width="1.4" />
        <!-- Hooked kestrel beak & dark malar stripe -->
        <path d="M227 104 L230 113 L233 104 Z" fill="#f59e0b" stroke="#fff4d1" stroke-width="0.9" />
        <circle cx="226" cy="99" r="2" fill="#091b24" stroke="#fef08a" stroke-width="0.8" />
        <circle cx="234" cy="99" r="2" fill="#091b24" stroke="#fef08a" stroke-width="0.8" />
      </g>
    </g>

    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3s;">
        <path d="M174 64 L175.8 69 L181 70.8 L175.8 72.6 L174 77.6 L172.2 72.6 L167 70.8 L172.2 69 Z" fill="#fef08a" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.8s; --delay: 1.2s;">
        <path d="M286 64 L287.8 69 L293 70.8 L287.8 72.6 L286 77.6 L284.2 72.6 L279 70.8 L284.2 69 Z" fill="#fdba74" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
