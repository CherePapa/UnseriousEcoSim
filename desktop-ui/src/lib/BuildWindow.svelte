<script lang="ts">
  import { onMount } from 'svelte';
  import { Hammer, Coins, Clock, X, Package, ArrowUpCircle, Check, Ban, Landmark, Sparkles, Info } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: { q: number; r: number };
  export let onopen: (name: string, payload?: any) => void = () => {};

  let data: any = null;
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 450) return;
    lastReload = now;
    try { data = await api.getBuild(payload.q, payload.r); } catch (e) { console.error(e); }
  }
  let lastTileKey = '';
  async function syncTile() {
    const key = payload.q + ':' + payload.r;
    if (key === lastTileKey) return;
    lastTileKey = key;
    try { await api.selectTile(payload.q, payload.r); } catch (e) { console.error(e); }
  }
  onMount(async () => { lastDay = state?.day ?? 0; await syncTile(); await reload(true); });
  $: if (payload) { const key = payload.q + ':' + payload.r; if (key !== lastTileKey) { lastTileKey = key; syncTile(); reload(true); } }
  $: if (state?.day !== undefined && state.day !== lastDay) { lastDay = state.day; if (data) reload(); }

  async function build(card: any) {
    if (busy) return;
    busy = true;
    try {
      if (card.upgrade) await api.queueUpgrade(payload.q, payload.r, card.id);
      else await api.queueBuilding(payload.q, payload.r, card.id);
    } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }
  async function cancel(index: number) {
    if (busy) return;
    busy = true;
    try { await api.cancelConstruction(index); } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }
  async function goTile(q: number, r: number) {
    try { await api.selectTile(q, r); } catch (e) { console.error(e); }
    onopen('build', { q, r });
  }
  async function startWonder(id: string) {
    if (busy) return;
    busy = true;
    try { await api.startWonder(payload.q, payload.r, id); } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }
</script>

<WindowShell title={`Постройки на гексе (${payload.q}; ${payload.r})`} width={1040} height={780} {onclose}>
  <svelte:fragment slot="icon"><Hammer size={20} /></svelte:fragment>
  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else if !data.canBuild}
    <div class="notice danger-box"><Ban size={16} /><span>{data.reason || 'Здесь нельзя строить'}</span></div>
  {:else}
    <div class="row mb8">
      <span class="chip gold"><Coins size={12} /> Казна: {formatNumber(data.treasury)}</span>
      <span class="chip" class:danger={data.slotsUsed >= data.slotsMax} title="Улучшения место не занимают"><Package size={12} /> Мест под застройку: {data.slotsUsed} / {data.slotsMax}</span>
      <div class="spacer" />
      <span class="tiny muted">Постройка занимает место на гексе (улучшения — нет), списывает ресурсы со склада и платит подрядчикам из казны. Очередь и площадки общие для страны: сейчас занято {data.sitesUsed || 0} из {data.sites || 1} площадок, заказы можно ставить на разные гексы.</span>
    </div>
    {#if data.slotsHint}
      <div class="notice gold-box mb12"><Info size={15} /><span>{data.slotsHint}</span></div>
    {/if}
    {#if data.otherTiles && data.otherTiles.length > 0}
      <div class="notice gold-box mb12 other-tiles">
        <Info size={15} />
        <div class="grow">
          <b>Свободные места на других ваших гексах{data.slotsUsed >= data.slotsMax ? ' — жмите и стройте там' : ''}:</b>
          <div class="row wrap mt4">
            {#each data.otherTiles as tl (tl.q + ':' + tl.r)}
              <button class="btn small {data.slotsUsed >= data.slotsMax ? 'gold' : 'ghost'}" disabled={busy} title={`Строить на (${tl.q}; ${tl.r}): свободно ${tl.freeSlots} из ${tl.totalSlots}`} on:click={() => goTile(tl.q, tl.r)}>
                {tl.cityName ? tl.cityName : `Гекс (${tl.q}; ${tl.r})`} · свободно {tl.freeSlots}{#if tl.queue} · в стройке {tl.queue}{/if}
              </button>
            {/each}
          </div>
        </div>
      </div>
    {:else if data.slotsUsed >= data.slotsMax}
      <div class="notice gold-box mb12"><Info size={15} /><span>На других ваших гексах свободных мест тоже нет: растите город, меняйте эпоху или занимайте новые земли.</span></div>
    {/if}
    {#if data.queue && data.queue.length > 0}
      <div class="queue panel mb12">
        <div class="panel-title"><Clock size={13} /> Очередь стройки{#if data.sites}&nbsp;· площадок: {data.sitesUsed || 0} / {data.sites}{/if}</div>
        {#each data.queue as line (line.index)}
          <div class="queue-line">
            <span class="grow">{line.building} на ({line.q}; {line.r}) · осталось {line.daysLeft} дн.{#if line.council} <span class="chip tiny teal">линия Совета</span>{/if}</span>
            <button class="btn small ghost" disabled={busy} on:click={() => cancel(line.index)}><X size={13} /> Отменить</button>
          </div>
        {/each}
      </div>
    {/if}
    {#if data.wonders && data.wonders.length > 0}
      <div class="wonders panel mb12">
        <div class="panel-title"><Landmark size={13} /> Великие стройки</div>
        {#if data.wonderOrder}
          <div class="tiny gold-text mb8">Страна строит чудо «{data.wonderOrder.title}» на ({data.wonderOrder.q}; {data.wonderOrder.r}) — осталось {data.wonderOrder.daysLeft} дн. Пока идёт стройка, новое чудо не заложить.</div>
        {/if}
        <div class="wonder-grid">
          {#each data.wonders as w (w.id)}
            <div class="wonder-card" class:cant={!w.canBuild && !w.onThisTile} class:built={w.onThisTile}>
              <div class="row">
                <div class="grow">
                  <b class="name">{w.title}</b>
                  <div class="tiny muted">{w.minEra} · город ≥ {w.minCity}{#if w.coastal} · только у моря{/if} · {w.days} дн.</div>
                </div>
                <span class="chip tiny" class:green={w.status === 'yours'} class:gold={w.status === 'building'}>
                  {#if w.status === 'yours'}ваше чудо{:else if w.status === 'foreign'}чужая гордость{:else if w.status === 'building'}строится у вас{:else if w.status === 'building_foreign'}строится у соседей{:else}свободно{/if}
                </span>
              </div>
              <p class="tiny muted mt6">{w.description}</p>
              <div class="tiny teal-text mt4"><Sparkles size={11} /> {w.effect}</div>
              <div class="chips mt6">
                <span class="chip tiny gold">{Math.round(w.costTreasury)} казны</span>
                {#each w.costGoods || [] as c (c.key)}<span class="chip tiny">{c.name}: {Math.round(c.qty)}</span>{/each}
                <span class="chip tiny teal">+{Math.round(w.laugh)} смеха</span>
              </div>
              {#if w.onThisTile}
                <div class="tiny green-text mt6">✓ Чудо света стоит на этом гексе</div>
              {:else}
                <div class="row mt6">
                  <button class="btn small {w.canBuild ? 'primary' : 'ghost'}" disabled={busy || !w.canBuild} title={w.reason || ''} on:click={() => startWonder(w.id)}>
                    <Landmark size={13} /> Заложить
                  </button>
                  {#if w.reason}<span class="tiny danger-text">{w.reason}</span>{/if}
                </div>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    {/if}
    <div class="build-grid">
      {#each data.cards || [] as card (card.id)}
        <div class="build-card" class:upgrade={card.upgrade} class:cant={!card.canQueue} class:recommended={card.recommended}>
          <div class="row">
            <div class="b-icon" class:upgrade={card.upgrade}>{#if card.upgrade}<ArrowUpCircle size={17} />{:else}<Package size={16} />{/if}</div>
            <div class="grow">
              <b class="name">{card.name}</b>
              <div class="tiny muted">{#if card.level >= 2}уровень {card.level} · {:else}базовая постройка · {/if}{card.days} дн.</div>
            </div>
            {#if card.recommended}<span class="chip tiny gold rec-chip" title="Следующий шаг наставника"><Sparkles size={11} /> Совет наставника</span>{/if}
            <button class="btn small {card.canQueue ? 'primary' : 'ghost'}" disabled={busy || !card.canQueue} title={card.reason || ''} on:click={() => build(card)}>
              {#if card.upgrade}Улучшить{:else}Построить{/if}
            </button>
          </div>
          <p class="small muted mt8">{card.description}</p>
          {#if card.outputs}<div class="tiny teal-text mt4">Производит: {card.outputs}</div>{/if}
          {#if card.inputs}<div class="tiny gold-text mt4">Потребляет: {card.inputs}</div>{/if}
          <div class="chips mt8">
            {#each card.cost as c (c.key)}
              <span class="chip tiny" class:danger={c.qty > 0 && !card.canQueue && (card.reason || '').includes('не хватает')}>{c.name}: {c.qty}</span>
            {/each}
            {#if card.treasuryCost > 0}
              <span class="chip tiny gold" class:danger={!card.canQueue && (card.reason || '').includes('подрядчик')}>Подрядчикам: {card.treasuryCost} казны</span>
            {/if}
          </div>
          {#if card.reason}<div class="tiny danger-text mt4">{card.reason}</div>{/if}
          {#if card.hint && card.hint !== data.slotsHint}<div class="tiny card-hint mt4"><Info size={11} /> {card.hint}</div>{/if}
        </div>
      {/each}
      {#if !data.cards || data.cards.length === 0}<div class="muted small empty">На этом гексе всё уже построено и улучшено.</div>{/if}
    </div>
  {/if}
</WindowShell>

<style>
  .notice { display: flex; gap: 9px; align-items: flex-start; padding: 10px 13px; border-radius: 11px; background: rgba(255, 255, 255, 0.035); border: 1px solid var(--border); font-size: 12.5px; }
  .danger-box { border-color: rgba(227, 106, 106, 0.4); background: var(--danger-soft); }
  .danger-box :global(svg) { color: var(--danger); flex-shrink: 0; margin-top: 2px; }
  .queue-line { display: flex; align-items: center; gap: 8px; font-size: 12.5px; padding: 4px 0; border-top: 1px dashed var(--border); }
  .queue-line:first-of-type { border-top: none; }
  .build-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .build-card { padding: 12px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .build-card:hover { border-color: var(--border-strong); }
  .build-card.upgrade { border-color: rgba(232, 178, 74, 0.3); }
  .build-card.cant { opacity: 0.82; }
  .build-card.recommended { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(160deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.025)); }
  .rec-chip { flex-shrink: 0; align-self: flex-start; margin-top: 2px; }
  .card-hint { display: flex; align-items: flex-start; gap: 4px; color: var(--primary-hi); line-height: 1.35; }
  .card-hint :global(svg) { flex-shrink: 0; margin-top: 2px; }
  .b-icon { width: 34px; height: 34px; border-radius: 10px; background: var(--primary-soft); color: var(--primary-hi); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
  .b-icon.upgrade { background: var(--accent-soft); color: var(--accent); }
  .name { font-family: var(--font-display); font-size: 14px; }
  .chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .empty { grid-column: span 2; text-align: center; padding: 24px; }
  .wonder-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .wonder-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; }
  .wonder-card:hover { border-color: var(--border-strong); }
  .wonder-card.built { border-color: rgba(94, 211, 155, 0.4); background: rgba(94, 211, 155, 0.06); }
  .wonder-card.cant { opacity: 0.82; }
  .wonder-card .name { font-size: 13.5px; }
  .wonder-card .chips { display: flex; flex-wrap: wrap; gap: 4px; }
</style>
