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
  accentColor="#2dd4bf"
  sideJewelColor="#d97706"
  skyFill="url(#sw-{uid}-sky)"
  sideSkyFill="url(#sw-{uid}-sideSky)"
  ariaLabel="Art Nouveau clockwork atelier stained-glass triptych with rotating gilded brass gears, ornate keyhole, and dotfile constellation sigils"
>
  {#snippet defs()}
    <radialGradient id="sw-{uid}-sky" cx="50%" cy="44%" r="66%">
      <stop offset="0%" stop-color="#194a48" />
      <stop offset="52%" stop-color="#0d2629" />
      <stop offset="100%" stop-color="#051114" />
    </radialGradient>
    <linearGradient id="sw-{uid}-sideSky" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#422a14" />
      <stop offset="45%" stop-color="#123638" />
      <stop offset="100%" stop-color="#061316" />
    </linearGradient>
    <radialGradient id="sw-{uid}-core" cx="50%" cy="48%" r="44%">
      <stop offset="0%" stop-color="#99f6e4" stop-opacity="0.46" />
      <stop offset="52%" stop-color="#f59e0b" stop-opacity="0.2" />
      <stop offset="100%" stop-color="#0d2629" stop-opacity="0" />
    </radialGradient>
    <linearGradient id="sw-{uid}-brass" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#fef08a" />
      <stop offset="45%" stop-color="#d97706" />
      <stop offset="100%" stop-color="#78350f" />
    </linearGradient>
    <linearGradient id="sw-{uid}-verdigris" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#5eead4" />
      <stop offset="100%" stop-color="#0f766e" />
    </linearGradient>
  {/snippet}

  {#snippet leftLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M18 118 L96 118 M18 186 L96 186 M57 52 L57 258" />
    </g>
    <!-- Filigree brass conduit & terminal dot nodes -->
    <path d="M36 258 L36 168 C36 146, 57 146, 57 124 L57 86" fill="none" stroke="#e5ae52" stroke-width="2" />
    <path d="M74 258 L74 192 C74 176, 57 170, 57 154" fill="none" stroke="#2dd4bf" stroke-width="1.5" opacity="0.82" />
    <circle cx="57" cy="86" r="5" fill="url(#sw-{uid}-verdigris)" stroke="#fff4d1" stroke-width="1.1" />
    <circle cx="36" cy="176" r="3.5" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.9" />
    <circle cx="74" cy="204" r="3.5" fill="#2dd4bf" stroke="#fff4d1" stroke-width="0.9" />
    <!-- Dotfile tilde emblem -->
    <text x="57" y="236" text-anchor="middle" font-family="Georgia, serif" font-size="22" fill="#f6d388" opacity="0.82">~</text>
  {/snippet}

  {#snippet rightLancet()}
    <g stroke="#e5ae52" stroke-width="0.9" opacity="0.34">
      <path d="M364 118 L442 118 M364 186 L442 186 M403 52 L403 258" />
    </g>
    <path d="M424 258 L424 168 C424 146, 403 146, 403 124 L403 86" fill="none" stroke="#e5ae52" stroke-width="2" />
    <path d="M386 258 L386 192 C386 176, 403 170, 403 154" fill="none" stroke="#2dd4bf" stroke-width="1.5" opacity="0.82" />
    <circle cx="403" cy="86" r="5" fill="url(#sw-{uid}-verdigris)" stroke="#fff4d1" stroke-width="1.1" />
    <circle cx="424" cy="176" r="3.5" fill="#fbbf24" stroke="#fff4d1" stroke-width="0.9" />
    <circle cx="386" cy="204" r="3.5" fill="#2dd4bf" stroke="#fff4d1" stroke-width="0.9" />
    <text x="403" y="234" text-anchor="middle" font-family="Georgia, serif" font-size="22" fill="#f6d388" opacity="0.82">.</text>
  {/snippet}

  {#snippet centerLancet()}
    <circle cx="230" cy="136" r="110" fill="url(#sw-{uid}-core)" />

    <!-- Geometric stained-glass grid -->
    <g stroke="#e5ae52" stroke-width="0.95" opacity="0.36">
      <path d="M230 18 L230 258 M106 136 L354 136 M136 52 L324 220 M324 52 L136 220" />
    </g>

    <!-- Upper jewel panes -->
    <g opacity="0.65">
      <path d="M230 18 C206 18, 186 24, 172 32 L194 64 C206 58, 218 56, 230 56 Z" fill="url(#sw-{uid}-verdigris)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5s;" />
      <path d="M230 18 C254 18, 274 24, 288 32 L266 64 C254 58, 242 56, 230 56 Z" fill="url(#sw-{uid}-brass)" stroke="#f6d388" stroke-width="0.9" class="anim-glass-pulse" style="--dur: 5.6s; --delay: 0.9s;" />
    </g>

    <!-- Satellite interlocking counter-rotating brass gears -->
    <g class="anim-halo-spin-rev" style="--dur: 28s;">
      <circle cx="164" cy="186" r="24" fill="none" stroke="url(#sw-{uid}-brass)" stroke-width="6" stroke-dasharray="6 5" />
      <circle cx="164" cy="186" r="16" fill="#0b2224" stroke="#f6d388" stroke-width="1.3" />
      <circle cx="164" cy="186" r="5" fill="#2dd4bf" stroke="#fff4d1" stroke-width="1" />
    </g>
    <g class="anim-halo-spin-rev" style="--dur: 24s;">
      <circle cx="296" cy="186" r="24" fill="none" stroke="url(#sw-{uid}-brass)" stroke-width="6" stroke-dasharray="6 5" />
      <circle cx="296" cy="186" r="16" fill="#0b2224" stroke="#f6d388" stroke-width="1.3" />
      <circle cx="296" cy="186" r="5" fill="#2dd4bf" stroke="#fff4d1" stroke-width="1" />
    </g>

    <!-- Grand Central Clockwork Gear & Ornate Keyhole -->
    <g class="sw-subject-attention">
      <g class="anim-halo-spin" style="--dur: 38s;">
        <circle cx="230" cy="136" r="52" fill="none" stroke="url(#sw-{uid}-brass)" stroke-width="9" stroke-dasharray="8 6" />
        <circle cx="230" cy="136" r="42" fill="#081d20" stroke="#f6d388" stroke-width="1.8" />
        <g stroke="#e5ae52" stroke-width="2" opacity="0.82">
          <path d="M230 94 L230 178 M188 136 L272 136 M200 106 L260 166 M260 106 L200 166" />
        </g>
      </g>
      <circle cx="230" cy="136" r="26" fill="url(#sw-{uid}-verdigris)" stroke="#fff4d1" stroke-width="1.8" />
      <circle cx="230" cy="136" r="20" fill="#06171a" stroke="#f6d388" stroke-width="1.1" />
      <!-- Ornate keyhole core -->
      <circle cx="230" cy="130" r="6" fill="#fef08a" />
      <path d="M227 134 L224 148 L236 148 L233 134 Z" fill="#fef08a" />
    </g>

    <!-- Lower filigree scroll -->
    <path d="M126 238 C164 222, 198 242, 230 228 C262 242, 296 222, 334 238" fill="none" stroke="#f6d388" stroke-width="1.4" opacity="0.65" />

    <g pointer-events="none">
      <g class="anim-sparkle" style="--dur: 3.2s;">
        <path d="M174 84 L175.8 89 L181 90.8 L175.8 92.6 L174 97.6 L172.2 92.6 L167 90.8 L172.2 89 Z" fill="#99f6e4" />
      </g>
      <g class="anim-sparkle" style="--dur: 3.8s; --delay: 1.3s;">
        <path d="M286 84 L287.8 89 L293 90.8 L287.8 92.6 L286 97.6 L284.2 92.6 L279 90.8 L284.2 89 Z" fill="#fef08a" />
      </g>
    </g>
  {/snippet}
</TriptychShell>
