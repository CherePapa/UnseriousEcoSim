<script lang="ts">
  import { X } from 'lucide-svelte';
  export let title = '';
  export let width = 920;
  export let height = 720;
  export let onclose: () => void = () => {};
  export let tabs: { id: string; label: string }[] | null = null;
  export let activeTab = '';
  export let ontab: (id: string) => void = () => {};
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal" style={`width:${width}px; height:${height}px`}>
    <div class="modal-head">
      <h2><span class="head-icon"><slot name="icon" /></span>{title}</h2>
      <div class="spacer" />
      <button class="btn ghost icon" on:click={onclose} aria-label="Закрыть"><X size={18} /></button>
    </div>
    {#if tabs}
      <div class="tabs">
        {#each tabs as t (t.id)}
          <button class:active={t.id === activeTab} class="tab" on:click={() => ontab(t.id)}>{t.label}</button>
        {/each}
      </div>
    {/if}
    <div class="modal-body"><slot /></div>
    {#if $$slots.footer}
      <div class="modal-foot"><slot name="footer" /></div>
    {/if}
  </div>
</div>

<style>
  .head-icon { display: inline-flex; color: var(--primary-hi); }
</style>
