<script lang="ts">
  import { AlertTriangle, Info, ChevronDown, ChevronUp, ArrowRight, LifeBuoy } from 'lucide-svelte';

  export let tips: any[] = [];
  export let onopen: (name: string, payload?: any) => void;

  let collapsed = false;
  $: list = tips || [];
  $: visible = collapsed ? [] : list.slice(0, 3);

  function openTip(t: any) {
    if (t?.window) onopen(t.window, t.payload || null);
  }
</script>

{#if list.length}
  <div class="advisor glass" class:collapsed>
    <button class="adv-head" on:click={() => (collapsed = !collapsed)} title={collapsed ? 'Показать советы' : 'Свернуть советы'}>
      <LifeBuoy size={15} />
      <span class="adv-label">Гусиный советник</span>
      <span class="adv-count">{list.length}</span>
      {#if collapsed}<ChevronDown size={14} />{:else}<ChevronUp size={14} />{/if}
    </button>
    {#if !collapsed}
      <div class="adv-list">
        {#each visible as t (t.id)}
          <div class="adv-tip s-{t.severity || 'info'}">
            <span class="adv-ico">
              {#if t.severity === 'danger' || t.severity === 'warn'}<AlertTriangle size={14} />{:else}<Info size={14} />{/if}
            </span>
            <div class="adv-text">
              <div class="adv-title">
                <b>{t.title}</b>
                {#if t.deadlineDays}<span class="chip tiny {t.severity === 'danger' ? 'danger' : 'gold'}" title="Срок: через сколько дней сработает угроза">⏳ {t.deadlineDays} дн.</span>{/if}
              </div>
              <span class="tiny muted adv-desc">{t.text}</span>
            </div>
            {#if t.window}
              <button class="btn small adv-btn" on:click={() => openTip(t)} title={t.text}>
                {t.action || 'Открыть'} <ArrowRight size={12} />
              </button>
            {/if}
          </div>
        {/each}
      </div>
    {/if}
  </div>
{/if}

<style>
  .advisor { display: flex; align-items: stretch; gap: 8px; padding: 7px 9px; flex-shrink: 0; min-width: 0; }
  .advisor.collapsed { align-self: flex-start; padding: 4px 8px; }
  .adv-head {
    display: inline-flex; align-items: center; gap: 6px; padding: 4px 9px; border-radius: 10px;
    border: 1px solid rgba(76, 203, 189, 0.35); background: rgba(76, 203, 189, 0.08);
    color: var(--text); font-weight: 800; font-size: 11.5px; cursor: pointer; white-space: nowrap; flex-shrink: 0;
  }
  .adv-head:hover { filter: brightness(1.12); }
  .adv-head :global(svg) { color: var(--primary-hi); }
  .adv-count {
    min-width: 18px; height: 18px; padding: 0 5px; border-radius: 99px; display: inline-flex;
    align-items: center; justify-content: center; background: var(--accent); color: #1a1204; font-size: 10.5px; font-weight: 800;
  }
  .adv-list { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 7px; flex: 1; min-width: 0; }
  .adv-tip {
    display: flex; align-items: center; gap: 8px; padding: 6px 9px; border-radius: 11px;
    border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); min-width: 0;
  }
  .adv-tip.s-danger { border-color: rgba(227, 106, 106, 0.5); background: linear-gradient(160deg, rgba(227, 106, 106, 0.11), rgba(255, 255, 255, 0.02)); }
  .adv-tip.s-warn { border-color: rgba(232, 178, 74, 0.48); background: linear-gradient(160deg, rgba(232, 178, 74, 0.09), rgba(255, 255, 255, 0.02)); }
  .adv-tip.s-info { border-color: rgba(76, 203, 189, 0.35); }
  .adv-ico { flex-shrink: 0; display: inline-flex; color: var(--accent); }
  .s-danger .adv-ico { color: var(--danger); }
  .s-info .adv-ico { color: var(--primary-hi); }
  .adv-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .adv-title { display: flex; align-items: center; gap: 5px; min-width: 0; }
  .adv-title b { font-size: 11.5px; line-height: 1.25; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-width: 0; }
  .adv-title .chip { flex-shrink: 0; font-size: 9.5px; padding: 1px 5px; }
  .adv-desc { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.3; }
  .adv-btn { flex-shrink: 0; padding: 5px 8px; font-size: 10.5px; gap: 4px; }
  @media (max-width: 1100px) {
    .adv-desc { -webkit-line-clamp: 1; }
    .adv-label { display: none; }
  }
</style>
