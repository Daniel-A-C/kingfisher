<script lang="ts">
  import { resolveStillWatersArt } from '../lib/stillWatersCatalog';

  interface Props {
    artId?: string;
    projectName?: string;
    interactive?: boolean;
  }

  let { artId = '', projectName = '', interactive = true }: Props = $props();

  const uid = `inst-${Math.random().toString(36).slice(2, 9)}`;

  let resolved = $derived(resolveStillWatersArt(artId, projectName));
  let ArtComponent = $derived(resolved.component);
</script>

<ArtComponent {uid} {interactive} />
