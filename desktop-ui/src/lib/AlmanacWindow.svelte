<script lang="ts">
  import { onMount } from 'svelte';
  import { Trophy, CalendarDays, Landmark, FlaskConical, Sparkles, Check, Lock, Clock, Coins, Hammer, Compass } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'festivals';
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 450) return;
    lastReload = now;
    try { data = await api.getAlmanac(); } catch (e) { console.error(e); }
  }
  onMount(async () => { lastDay = state?.day ?? 0; await reload(true); });
  $: if (state?.day !== undefined && state.day !== lastDay) { lastDay = state.day; if (data) reload(); }

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try { await fn(); } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }
  function startFestival(id: string) { return act(() => api.startFestival(id)); }
  function resolveInvention(id: string, accept: boolean) { return act(() => api.resolveInvention(id, accept)); }

  const tabs = [
    { id: 'festivals', label: 'Праздники' },
    { id: 'wonders', label: 'Великие стройки' },
    { id: 'expeditions', label: 'Экспедиции' },
    { id: 'inventions', label: 'Лаборатория абсурда' },
    { id: 'achievements', label: 'Достижения' },
  ];

  function invLabel(s: string): string {
    switch (s) {
      case 'known': return 'ждёт решения';
      case 'implemented': return 'внедрено';
      case 'archived': return 'в архиве';
      default: return 'ещё не изобретено';
    }
  }
  function wonderStatus(w: any): string {
    switch (w.status) {
      case 'yours': return 'ваше чудо · гекс (' + w.tileQ + '; ' + w.tileR + ')';
      case 'foreign': return 'построено: ' + (w.ownerName || w.ownerId);
      case 'building': return 'строится у вас · ' + w.daysLeft + ' дн.';
      case 'building_foreign': return 'строится: ' + (w.ownerName || w.ownerId) + ' · ' + w.daysLeft + ' дн.';
      default: return 'свободно — можно заложить';
    }
  }
</script>

<WindowShell title="Альманах Unserious EcoSim" width={1120} height={800} {onclose} {tabs} activeTab={tab} ontab={(id) => (tab = id)}>
  <svelte:fragment slot="icon"><Trophy size={20} /></svelte:fragment>
  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else if tab === 'festivals'}
    <div class="top-strip">
      <span class="chip gold"><Coins size={12} /> Казна: {formatNumber(data.treasury)}</span>
      {#if data.festivalTitle}
        <span class="chip green"><Sparkles size={12} /> Идёт: {data.festivalTitle} · ещё {data.festivalDays} дн.</span>
      {:else if data.festivalCooldown > 0}
        <span class="chip"><Clock size={12} /> Следующий праздник через {data.festivalCooldown} дн.</span>
      {:else}
        <span class="chip teal"><CalendarDays size={12} /> Праздник можно устроить прямо сейчас</span>
      {/if}
      <div class="spacer" />
      <span class="tiny muted">Праздники дают смех, лояльность, временные бонусы и ускоряют прирост населения.</span>
    </div>
    <div class="grid mt12">
      {#each data.festivals || [] as f (f.id)}
        <div class="card" class:active={f.active} class:cannot={!f.canStart && !f.active}>
          <div class="row">
            <div class="grow">
              <b class="name">{f.title}</b>
              <div class="tiny muted">{f.durationDays} дн. веселья · кулдаун {f.cooldownDays} дн. · +{Math.round(f.laugh)} смеха</div>
            </div>
            {#if f.active}<span class="chip green tiny">идёт · {f.daysLeft} дн.</span>{/if}
          </div>
          <p class="small muted mt8">{f.description}</p>
          <div class="effect mt8"><Sparkles size={12} /> {f.effect}</div>
          <div class="chips mt8">
            <span class="chip tiny gold">{Math.round(f.costTreasury)} казны</span>
            {#each f.costGoods || [] as g (g.key)}
              <span class="chip tiny">{g.name}: {Math.round(g.qty)}</span>
            {/each}
          </div>
          <div class="row mt10">
            {#if f.active}
              <span class="tiny green-text">Праздник в разгаре — осталось {f.daysLeft} дн.</span>
            {:else}
              <button class="btn small primary" disabled={busy || !f.canStart} title={f.reason || ''} on:click={() => startFestival(f.id)}>
                <CalendarDays size={14} /> Устроить праздник
              </button>
              {#if f.reason}<span class="tiny danger-text">{f.reason}</span>{/if}
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {:else if tab === 'wonders'}
    <div class="top-strip">
      {#if data.wonderOrder}
        <span class="chip gold"><Hammer size={12} /> Строится: {data.wonderOrder.title} на ({data.wonderOrder.q}; {data.wonderOrder.r}) · осталось {data.wonderOrder.daysLeft} дн.</span>
      {:else}
        <span class="chip teal"><Landmark size={12} /> Великая стройка свободна</span>
      {/if}
      <div class="spacer" />
      <span class="tiny muted">Чудо уникально в мире. Заложить его можно в окне «Постройки на гексе» (клавиша 7).</span>
    </div>
    <div class="grid mt12">
      {#each data.wonders || [] as w (w.id)}
        <div class="card" class:yours={w.status === 'yours'} class:foreign={w.status === 'foreign' || w.status === 'building_foreign'} class:building={w.status === 'building'}>
          <div class="row">
            <div class="grow">
              <b class="name">{w.title}</b>
              <div class="tiny muted">{w.minEra} · город ≥ {w.minCity}{#if w.coastal} · только у моря{/if} · {w.days} дн. стройки</div>
            </div>
            <span class="chip tiny" class:green={w.status === 'yours'} class:gold={w.status === 'building'}>{wonderStatus(w)}</span>
          </div>
          <p class="small muted mt8">{w.description}</p>
          <div class="effect mt8"><Sparkles size={12} /> {w.effect}</div>
          <div class="chips mt8">
            <span class="chip tiny gold">{Math.round(w.costTreasury)} казны</span>
            {#each w.costGoods || [] as g (g.key)}
              <span class="chip tiny">{g.name}: {Math.round(g.qty)}</span>
            {/each}
            <span class="chip tiny teal">+{Math.round(w.laugh)} смеха</span>
          </div>
        </div>
      {/each}
    </div>
  {:else if tab === 'inventions'}
    <div class="top-strip">
      <span class="chip gold"><FlaskConical size={12} /> Очки абсурда: {Math.round(data.inventionPoints)} / {Math.round(data.inventionThreshold)}</span>
      <span class="chip teal">Внедрено: {data.inventionDone}</span>
      <span class="chip">В архиве: {data.inventionArchived}</span>
      {#if data.inventionKnown > 0}<span class="chip gold">Ждут решения: {data.inventionKnown}</span>{/if}
      {#if data.inventionCooldown > 0}<span class="chip"><Clock size={12} /> Следующее открытие через {data.inventionCooldown} дн.</span>{/if}
      <div class="spacer" />
      <span class="tiny muted">Очки абсурда копятся из науки. Внедрённые изобретения дают постоянные бонусы (и немного странностей).</span>
    </div>
    <div class="grid mt12">
      {#each data.inventions || [] as inv (inv.id)}
        <div class="card inv s-{inv.state}">
          <div class="row">
            <div class="grow">
              <b class="name">{inv.title}</b>
              <div class="tiny muted">{inv.minEra}</div>
            </div>
            <span class="chip tiny" class:gold={inv.state === 'known'} class:green={inv.state === 'implemented'}>{invLabel(inv.state)}</span>
          </div>
          <p class="small muted mt8">{inv.description}</p>
          <div class="tiny muted mt4">{inv.quirk}</div>
          <div class="effect mt8"><Sparkles size={12} /> {inv.effect}</div>
          {#if inv.state === 'known'}
            <div class="row mt10">
              <button class="btn small primary" disabled={busy} on:click={() => resolveInvention(inv.id, true)}><Check size={14} /> Внедрить (+{Math.round(inv.laugh)} смеха)</button>
              <button class="btn small ghost" disabled={busy} on:click={() => resolveInvention(inv.id, false)}><Lock size={13} /> В архив (+{Math.round(inv.archiveLaugh)} смеха)</button>
            </div>
          {:else if inv.state === 'implemented'}
            <div class="tiny green-text mt8">✓ Работает на благо державы (и во вред здравому смыслу)</div>
          {:else if inv.state === 'archived'}
            <div class="tiny muted mt8">Пылится в архиве курьёзов</div>
          {:else}
            <div class="tiny muted mt8">Лаборатория абсурда ещё не додумалась до этого</div>
          {/if}
        </div>
      {/each}
    </div>
  {:else if tab === 'expeditions'}
    <div class="top-strip">
      <span class="chip gold"><Coins size={12} /> Казна: {formatNumber(data.treasury)}</span>
      <span class="chip teal"><Compass size={12} /> Диковины: {data.relicsCollected || 0} / {data.relicsTotal || 0}</span>
      <span class="chip">Экспедиций завершено: {data.expeditionsDone || 0}</span>
      {#if data.expedition}<span class="chip gold"><Clock size={12} /> В пути: {data.expedition.title} · ещё {data.expedition.daysLeft} дн.</span>{/if}
      <div class="spacer" />
      <span class="tiny muted">Одна экспедиция за раз. Каждое направление проходится один раз и приносит диковину с постоянным бонусом.</span>
    </div>
    {#if data.expedition}
      <div class="exp-active mt10">
        <div class="row"><b>{data.expedition.title}</b><div class="spacer" /><span class="tiny gold-text">осталось {data.expedition.daysLeft} из {data.expedition.total} дн.</span></div>
        <div class="bar gold mt6"><i style={`width:${data.expedition.total > 0 ? Math.min(100, ((data.expedition.total - data.expedition.daysLeft) / data.expedition.total) * 100) : 0}%`} /></div>
      </div>
    {/if}
    <div class="grid mt12">
      {#each data.expeditions || [] as ex (ex.id)}
        <div class="card" class:active={ex.active} class:yours={ex.status === 'done'} class:cannot={ex.status === 'locked'}>
          <div class="row">
            <div class="grow">
              <b class="name">{ex.title}</b>
              <div class="tiny muted">{ex.minEra} · {ex.days} дн. в пути</div>
            </div>
            {#if ex.status === 'done'}<span class="chip green tiny"><Check size={11} /> диковина в коллекции</span>
            {:else if ex.active}<span class="chip gold tiny"><Compass size={12} /> в пути</span>
            {:else if ex.status === 'locked'}<span class="chip tiny"><Lock size={11} /> закрыто</span>
            {:else}<span class="chip teal tiny">доступно</span>{/if}
          </div>
          <p class="small muted mt8">{ex.description}</p>
          <div class="effect mt8"><Sparkles size={12} /> Диковина «{ex.relicTitle}»: {ex.relicEffect}</div>
          <div class="tiny muted mt4">{ex.relicDesc}</div>
          <div class="chips mt8">
            <span class="chip tiny gold">{Math.round(ex.costTreasury)} казны</span>
            {#each ex.costGoods || [] as g (g.key)}<span class="chip tiny">{g.name}: {Math.round(g.qty)}</span>{/each}
            <span class="chip tiny teal">+{Math.round(ex.laugh)} смеха</span>
            {#if ex.lootTreasury > 0}<span class="chip tiny">+{Math.round(ex.lootTreasury)} казны в награду</span>{/if}
            {#each ex.lootGoods || [] as g (g.key)}<span class="chip tiny">{g.name} +{Math.round(g.qty)}</span>{/each}
          </div>
          {#if ex.status === 'done'}
            <div class="tiny muted mt8">Экспедиция завершена. {ex.outcome}</div>
          {:else if ex.active}
            <div class="tiny gold-text mt8">Экспедиция уже в пути — ждём возвращения.</div>
          {:else}
            <div class="row mt10">
              <button class="btn small primary" disabled={busy || !ex.canStart} title={ex.reason || ''} on:click={() => act(() => api.startExpedition(ex.id))}><Compass size={14} /> Снарядить экспедицию</button>
              {#if ex.reason}<span class="tiny danger-text">{ex.reason}</span>{/if}
            </div>
          {/if}
        </div>
      {/each}
    </div>
  {:else}
    <div class="top-strip">
      <span class="chip gold"><Trophy size={12} /> Открыто достижений: {data.achievementsUnlocked} / {data.achievementsTotal}</span>
      <div class="spacer" />
      <span class="tiny muted">Достижения дают смех и остаются с державой навсегда.</span>
    </div>
    <div class="grid mt12">
      {#each data.achievements || [] as a (a.id)}
        <div class="card ach" class:unlocked={a.unlocked}>
          <div class="row">
            <div class="grow">
              <b class="name">{a.title}</b>
              <div class="tiny muted">{a.description}</div>
            </div>
            {#if a.unlocked}<span class="chip green tiny"><Check size={11} /> открыто</span>{:else}<span class="chip tiny"><Lock size={11} /></span>{/if}
          </div>
          <div class="tiny gold-text mt6">Награда: +{Math.round(a.laugh)} смеха</div>
        </div>
      {/each}
    </div>
  {/if}
</WindowShell>

<style>
  .top-strip { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .card { padding: 12px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; }
  .card:hover { border-color: var(--border-strong); }
  .card.active, .card.yours, .card.unlocked { border-color: rgba(94, 211, 155, 0.35); background: rgba(94, 211, 155, 0.05); }
  .card.building { border-color: rgba(232, 178, 74, 0.45); background: var(--accent-soft); }
  .card.foreign { opacity: 0.78; }
  .card.cannot { opacity: 0.86; }
  .name { font-family: var(--font-display); font-size: 14px; }
  .effect { display: flex; align-items: flex-start; gap: 5px; font-size: 12px; color: var(--primary-hi); line-height: 1.4; }
  .effect :global(svg) { flex-shrink: 0; margin-top: 2px; }
  .chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .row { align-items: flex-start; }
  .inv.s-known { border-color: rgba(232, 178, 74, 0.55); background: var(--accent-soft); }
  .inv.s-implemented { border-color: rgba(94, 211, 155, 0.35); background: rgba(94, 211, 155, 0.05); }
  .inv.s-unknown { opacity: 0.72; }
  .ach:not(.unlocked) { opacity: 0.62; }
  .exp-active { padding: 10px 13px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.4); background: var(--accent-soft); }
</style>
