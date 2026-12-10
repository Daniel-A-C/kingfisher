<script lang="ts">
  import {
    GENERIC_ART_ITEMS,
    PROJECT_ART_ITEMS,
    getAutoMatchedArt,
    resolveStillWatersArt,
  } from '../lib/stillWatersCatalog';

  interface Props {
    value?: string;
    projectName?: string;
    compact?: boolean;
    disabled?: boolean;
    onChange: (artId: string) => void;
  }

  let {
    value = '',
    projectName = '',
    compact = false,
    disabled = false,
    onChange,
  }: Props = $props();

  const selectId = `sw-art-picker-${Math.random().toString(36).slice(2, 8)}`;

  let autoArt = $derived(getAutoMatchedArt(projectName));
  let activeArt = $derived(resolveStillWatersArt(value, projectName));

  function handleChange(e: Event) {
    const next = (e.currentTarget as HTMLSelectElement).value;
    onChange(next);
  }
</script>

<div class="art-picker" class:compact>
  <label class="art-picker-label" for={selectId}>
    <span class="label-gem" style:background={activeArt.accentColor} aria-hidden="true"></span>
    <span>{compact ? 'Artwork' : 'Still Waters Stained Glass'}</span>
  </label>

  <div class="art-select-shell">
    <select
      id={selectId}
      name="still-waters-art"
      class="kf-select art-select"
      value={value ?? ''}
      {disabled}
      onchange={handleChange}
    >
      <option value="">✦ Auto ({autoArt.name})</option>
      <optgroup label="Project Emblems">
        {#each PROJECT_ART_ITEMS as item (item.id)}
          <option value={item.id}>{item.name} — {item.subtitle}</option>
        {/each}
      </optgroup>
      <optgroup label="Generic Stained Glass">
        {#each GENERIC_ART_ITEMS as item (item.id)}
          <option value={item.id}>{item.name} — {item.subtitle}</option>
        {/each}
      </optgroup>
    </select>
  </div>
</div>

<style>
  .art-picker {
    display: flex;
    flex-direction: column;
    gap: 6px;
    width: 100%;
  }

  .art-picker.compact {
    flex-direction: row;
    align-items: center;
    justify-content: center;
    gap: 8px;
    width: auto;
    max-width: 100%;
  }

  .art-picker-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    color: var(--kf-ochre);
    flex-shrink: 0;
  }

  .label-gem {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    border: 1px solid #fff4d1;
    box-shadow: 0 0 8px currentColor;
    flex-shrink: 0;
  }

  .art-select-shell {
    position: relative;
    min-width: 0;
    flex: 1;
  }

  .art-picker.compact .art-select-shell {
    flex: 0 1 250px;
  }

  .art-select {
    width: 100%;
    max-width: 100%;
    font-size: 12.5px;
    padding: 7px 28px 7px 11px;
    border-radius: 999px;
    border: 1px solid rgba(246, 211, 136, 0.45);
    background: rgba(7, 21, 25, 0.82);
    color: var(--kf-ivory);
    cursor: pointer;
    transition: border-color 140ms ease, box-shadow 140ms ease, background 140ms ease;
  }

  .art-select:hover:not(:disabled) {
    border-color: rgba(246, 211, 136, 0.82);
    background: rgba(11, 30, 36, 0.9);
  }

  .art-select:focus-visible {
    outline: 2px solid var(--kf-cerulean);
    outline-offset: 2px;
  }

  /* Progressive enhancement for Customizable <select> (base-select) where supported */
  @supports (appearance: base-select) {
    .art-select,
    .art-select::picker(select) {
      appearance: base-select;
    }

    .art-select {
      display: inline-flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      padding: 7px 12px;
    }

    .art-select::picker(select) {
      background: rgba(8, 22, 27, 0.96);
      border: 1.5px solid rgba(246, 211, 136, 0.65);
      border-radius: 14px;
      padding: 6px;
      box-shadow: 0 16px 36px rgba(0, 0, 0, 0.65);
      color: var(--kf-ivory);
      max-height: 280px;
      overflow-y: auto;
    }

    .art-select::picker-icon {
      color: var(--kf-ochre);
    }

    .art-select option {
      padding: 7px 10px;
      border-radius: 8px;
      color: var(--kf-ivory);
      cursor: pointer;
    }

    .art-select option:hover {
      background: rgba(246, 211, 136, 0.16);
    }

    .art-select option:checked {
      background: rgba(70, 217, 236, 0.22);
      color: #ffffff;
      font-weight: 600;
    }

    .art-select option::checkmark {
      color: var(--kf-cerulean);
    }
  }
</style>
