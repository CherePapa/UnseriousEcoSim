<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { Tent, RefreshCw, Heart, Handshake, Users, AlertTriangle, Crown, ScrollText, Check, Gift, Coins } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let filter = 'border';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  const filters = [
    { id: 'border', label: 'Соседние' },
    { id: 'quests', label: 'С поручениями' },
    { id: 'friendly', label: 'Дружелюбные' },
    { id: 'hostile', label: 'Враждебные' },
    { id: 'great', label: 'Великие' },
    { id: 'pledged', label: 'Союзники' },
    { id: 'all', label: 'Все' },
  ];

  async function load() {
    try {
      data = await api.getTribes(filter);
    } catch (e) { console.error(e); }
  }
  async function setFilter(id: string) {
    if (filter === id) return;
    filter = id;
    data = null;
    await load();
  }
  async function act(kind: string, it: any) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.tribeAction(kind, it.q, it.r);
      if (res?.message) {
        msg = String(res.message).replace(/^[!✓]\s*/, '');
        msgBad = res.ok === false;
      }
    } catch (e: any) {
      msg = e?.message || String(e);
      msgBad = true;
    }
    busy = false;
    await load();
  }
  onMount(async () => {
    await load();
    timer = setInterval(() => { if (!busy) load(); }, 3000);
  });
  onDestroy(() => { if (timer) clearInterval(timer); });
</script>

<WindowShell title="Племена и союзы" width={1180} height={840} {onclose}>
  <svelte:fragment slot="icon"><Tent size={20} /></svelte:fragment>
  <div class="tw">
    {#if !data}
      <div class="muted">Собираем племенные предания…</div>
    {:else}
      {@const sm = data.summary}
      <div class="tw-top">
        <div class="row wrap">
          <span class="chip tiny">племён: {sm.total}</span>
          <span class="chip tiny">соседних: {sm.border}</span>
          <span class="chip teal tiny"><Heart size={11} /> дружелюбных: {sm.friendly}</span>
          <span class="chip danger tiny"><AlertTriangle size={11} /> враждебных: {sm.hostile}</span>
          <span class="chip gold tiny"><Crown size={11} /> великих: {sm.great}</span>
          <span class="chip teal tiny"><Handshake size={11} /> клятв: {sm.pledged}</span>
          <span class="chip tiny">поручений выполнено: {sm.questsDone}</span>
          <span class="chip tiny">обычаев: {sm.gifts}/{sm.giftsTotal}</span>
          <div class="spacer" />
          <button class="btn ghost small" on:click={load} disabled={busy}><RefreshCw size={13} /> Обновить</button>
        </div>
        <div class="tw-filters">
          {#each filters as f (f.id)}
            <button class="fchip" class:active={filter === f.id} on:click={() => setFilter(f.id)}>{f.label}</button>
          {/each}
        </div>
        {#if msg}<div class="notice tw-msg" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}
      </div>

      <div class="tw-list">
        {#if !data.items?.length}
          <div class="empty muted">
            {#if filter === 'border'}Соседних племён нет — расширьте границы или выберите другой фильтр.{:else}В этом фильтре пока пусто.{/if}
          </div>
        {:else}
          <div class="tw-grid">
            {#each data.items as it (it.id)}
              <div class="tcard" class:great={it.great} class:pledged={it.pledged}>
                <div class="tc-head">
                  <div class="tc-title">
                    <div class="tc-name">{#if it.great}<Crown size={14} />{/if} {it.name}</div>
                    <div class="tiny muted">{it.traitTitle} · {formatNumber(it.population)} жителей{#if it.border} · граница{/if} · {it.distance} от столицы</div>
                  </div>
                  <div class="tc-chips">
                    {#if it.great}<span class="chip gold tiny"><Crown size={11} /> Великое</span>{/if}
                    {#if it.pledged}<span class="chip teal tiny"><Handshake size={11} /> клятва</span>{/if}
                    {#if it.kin}<span class="chip teal tiny"><Heart size={11} /> родня</span>{/if}
                    {#if it.trade}<span class="chip tiny">торговля</span>{/if}
                    <span class="chip tiny" class:gold-text={it.attitude >= 40} class:danger-text={it.attitude <= -15}>отношение {it.attitude >= 0 ? '+' : ''}{it.attitude}</span>
                  </div>
                </div>
                <div class="tiny muted">{it.traitDesc}</div>
                <div class="tc-stats">
                  <span>Ополчение <b>{formatNumber(it.armyStrength)}</b></span>
                  <span>Сила племени <b>{formatNumber(it.tribePower)}</b></span>
                  <span class="muted">{it.assessment}</span>
                </div>
                {#if it.staging}
                  <div class="tc-warn tiny"><AlertTriangle size={12} /> Племена настороже: пока страна на «Диком стойбище», силой их не взять.</div>
                {/if}
                {#if it.giftTitle}
                  <div class="tiny muted">Обычай: <b class="gold-text">{it.giftTitle}</b>{#if it.giftDesc} — {it.giftDesc}{/if}</div>
                {/if}

                {#if it.quest}
                  {@const q = it.quest}
                  <div class="quest" class:done={q.canComplete}>
                    <div class="row wrap">
                      <b class="tiny"><ScrollText size={12} /> Поручение {it.questTier + 1}/{it.questsMax}: {q.title}</b>
                      <div class="spacer" />
                      {#if q.canComplete}<span class="chip green tiny"><Check size={11} /> можно выполнить</span>{/if}
                    </div>
                    <div class="tiny muted mt4">{q.description}</div>
                    <div class="tiny mt4">
                      {#if q.kind === 'trial'}
                        Нужно ополчение ≥ <b>{formatNumber(q.needArmy)}</b> (сейчас {formatNumber(q.have)})
                      {:else}
                        Нужно: <b>{q.resourceName} — {formatNumber(q.amount)}</b> (на складе {formatNumber(q.have)})
                      {/if}
                    </div>
                    <div class="tiny gold-text mt4">{q.summary}</div>
                    {#if q.reason && !q.canComplete}<div class="tiny muted mt4">{q.reason}</div>{/if}
                    <button class="btn small {q.canComplete ? 'primary' : 'ghost'} mt8" disabled={busy || !q.canComplete} on:click={() => act('quest', it)}>
                      <ScrollText size={13} /> Выполнить поручение
                    </button>
                  </div>
                {:else if it.questAllDone}
                  <div class="quest done tiny"><Check size={12} /> Все три поручения выполнены — племя считает вас лучшими друзьями.</div>
                {:else if it.questLocked}
                  <div class="quest locked tiny"><AlertTriangle size={12} /> {it.questLockReason || 'Племя обижено — сначала поднимите отношение.'}</div>
                {/if}

                <div class="tc-actions">
                  {#if it.canGift}<button class="btn small" disabled={busy} on:click={() => act('gift', it)}><Gift size={13} /> Подарок · {Math.round(it.giftCost)} пш.</button>{/if}
                  {#if it.canTrade}<button class="btn small" disabled={busy} on:click={() => act('trade', it)}><Handshake size={13} /> Торговля</button>{/if}
                  {#if it.canBuyout}<button class="btn small" disabled={busy} on:click={() => act('buyout', it)}><Coins size={13} /> Выкуп · {Math.round(it.buyoutWheat)} пш. + {Math.round(it.buyoutIron)} жел.</button>{/if}
                  {#if it.canJoin}<button class="btn small primary" disabled={busy} on:click={() => act('join', it)}><Users size={13} /> Присоединить</button>{/if}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  </div>
</WindowShell>

<style>
  .tw { display: flex; flex-direction: column; height: 100%; min-height: 0; gap: 10px; }
  .tw-top { flex-shrink: 0; display: flex; flex-direction: column; gap: 8px; }
  .tw-filters { display: flex; flex-wrap: wrap; gap: 6px; }
  .fchip { padding: 5px 11px; border-radius: 99px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); cursor: pointer; font-weight: 700; font-size: 11.5px; transition: all 0.15s ease; }
  .fchip:hover { border-color: var(--border-strong); color: var(--text); }
  .fchip.active { border-color: rgba(232, 178, 74, 0.7); background: var(--accent-soft); color: var(--text); }
  .tw-msg { margin-top: 2px; }
  .tw-list { flex: 1; min-height: 0; overflow-y: auto; padding-right: 4px; }
  .tw-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; align-content: start; }
  .empty { padding: 30px 10px; text-align: center; }
  .tcard { padding: 12px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; gap: 6px; min-width: 0; }
  .tcard.great { border-color: rgba(232, 178, 74, 0.45); background: linear-gradient(160deg, rgba(232, 178, 74, 0.07), rgba(255, 255, 255, 0.02)); }
  .tcard.pledged { box-shadow: inset 0 0 0 1px rgba(76, 203, 189, 0.35); }
  .tc-head { display: flex; flex-direction: column; gap: 5px; }
  .tc-title { min-width: 0; }
  .tc-name { display: inline-flex; align-items: center; gap: 5px; font-family: var(--font-display); font-weight: 700; font-size: 14.5px; line-height: 1.2; }
  .tc-name :global(svg) { color: var(--accent); flex-shrink: 0; }
  .tc-chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .tc-stats { display: flex; flex-wrap: wrap; gap: 4px 12px; font-size: 12px; }
  .tc-stats b { font-weight: 800; }
  .tc-warn { display: flex; align-items: flex-start; gap: 5px; padding: 6px 8px; border-radius: 9px; border: 1px solid rgba(232, 178, 74, 0.35); background: rgba(232, 178, 74, 0.07); line-height: 1.4; }
  .tc-warn :global(svg) { color: var(--accent); flex-shrink: 0; margin-top: 2px; }
  .quest { padding: 9px 10px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); display: flex; flex-direction: column; align-items: stretch; gap: 2px; }
  .quest.done { border-color: rgba(94, 211, 155, 0.45); background: rgba(94, 211, 155, 0.06); }
  .quest.locked { border-color: rgba(227, 106, 106, 0.35); background: rgba(227, 106, 106, 0.06); }
  .quest b { display: inline-flex; align-items: center; gap: 5px; }
  .quest b :global(svg) { color: var(--accent); flex-shrink: 0; }
  .quest .btn { align-self: flex-start; }
  .tc-actions { display: flex; flex-wrap: wrap; gap: 6px; margin-top: auto; padding-top: 2px; }
  @media (max-width: 900px) { .tw-grid { grid-template-columns: 1fr; } }
</style>
