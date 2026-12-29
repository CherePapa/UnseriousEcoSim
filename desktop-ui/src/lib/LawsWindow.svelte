<script lang="ts">
  import { onMount } from 'svelte';
  import { Scale, Check, X, Clock, Coins, ScrollText, Gavel, Landmark } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'active';
  let group = 'all';
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;
  let autoTabbed = false;

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 350) return;
    lastReload = now;
    try { data = await api.getLaws(); } catch (e) { console.error(e); }
    // 0.34: если законов ещё нет, сразу открываем вкладку «Реформы».
    if (!autoTabbed && data && data.activeCount === 0 && !data.enacting && tab === 'active') {
      tab = 'reforms';
      autoTabbed = true;
    }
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
  const groupNames: Record<string, string> = { trade: 'Торговля', science: 'Наука', army: 'Армия', faith: 'Вера', social: 'Общество', economy: 'Экономика', state: 'Государство', stone_customs: 'Каменные обычаи', bronze_order: 'Бронзовые законы', antiquity_laws: 'Античность', medieval_laws: 'Средневековье', early_modern_laws: 'Новое время', power_laws: 'Власть и смута', industrial_laws: 'Индустрия', anxiety_laws: 'Век тревог', arena_laws: 'Мировая арена', city_power_laws: 'Города и власть' };
  $: groups = data ? Array.from(new Set(data.laws.map((l) => l.group))) : [];
  $: activeLaws = data ? data.laws.filter((l) => l.active || l.enacting) : [];
  $: reformLaws = data ? data.laws.filter((l) => !l.active && (group === 'all' || l.group === group)) : [];
  $: enactingLaw = data ? data.laws.find((l) => l.enacting) : null;
  $: recLaw = data ? data.laws.find((l) => l.recommended) : null;
  const estateNames: Record<string, string> = {
    nobility: 'Дворянство', clergy: 'Духовенство', burghers: 'Купцы и горожане',
    peasants: 'Крестьянство', workers: 'Рабочие', capitalists: 'Предприниматели',
  };
  function entries(m: Record<string, number> | null | undefined): { key: string; name: string; val: number }[] {
    return Object.entries(m || {}).map(([key, val]) => ({ key, name: estateNames[key] || key, val: Number(val) }));
  }
  const tabs = [
    { id: 'active', label: 'Действующие' },
    { id: 'reforms', label: 'Реформы' },
  ];
</script>

<WindowShell title="Законы и реформы" width={1020} height={760} {onclose} {tabs} activeTab={tab} ontab={(id) => (tab = id)}>
  <svelte:fragment slot="icon"><Scale size={20} /></svelte:fragment>
  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else}
    <div class="head-strip">
      <span class="chip teal"><Gavel size={12} /> Действует законов: {data.activeCount}</span>
      {#if enactingLaw}<span class="chip gold"><Clock size={12} /> Идёт реформа: {enactingLaw.name} (осталось {enactingLaw.daysLeft} дн.)</span>{/if}
      <div class="spacer" />
      <span class="tiny muted">В каждой группе действует только один закон · реформу рассматривает Совет сословий (нужно 50 голосов «за») · отмена стоит 80 казны</span>
    </div>

    {#if recLaw && !enactingLaw && recLaw.available && recLaw.councilPasses}
      <div class="rec-banner mt12">
        <span class="rec-ico"><ScrollText size={16} /></span>
        <div class="grow">
          <b>Совет наставника: начните с закона «{recLaw.name}»</b>
          <div class="tiny muted">{recLaw.description} · {recLaw.councilNote || 'Совет сословий одобрит реформу'}</div>
        </div>
        <button class="btn primary small" disabled={busy} on:click={() => act(() => api.enactLaw(recLaw.id))}><ScrollText size={14} /> Внести в Совет</button>
      </div>
    {/if}

    {#if tab === 'active'}
      <div class="list mt12">
        {#each activeLaws as law (law.id)}
          <div class="law-card" class:active={law.active} class:enacting={law.enacting}>
            <div class="row">
              <div class="grow">
                <div class="row wrap">
                  <b class="name">{law.name}</b>
                  <span class="chip tiny">{groupNames[law.group] || law.group}</span>
                  {#if law.active}<span class="chip green tiny"><Check size={11} /> действует</span>{/if}
                  {#if law.enacting}<span class="chip gold tiny"><Clock size={11} /> принимается · {law.daysLeft} дн.</span>{/if}
                </div>
                <p class="small muted mt4">{law.description}</p>
                <div class="chips mt4">
                  {#each entries(law.loyalty) as e (e.key)}
                    <span class="chip tiny" class:green={e.val > 0} class:danger={e.val < 0}>{e.name} {e.val > 0 ? '+' : ''}{e.val}</span>
                  {/each}
                </div>
                <div class="tiny teal-text mt4">{law.effects}</div>
              </div>
              {#if law.active}
                <button class="btn small danger" disabled={busy} on:click={() => act(() => api.repealLaw(law.id))}><X size={14} /> Отменить · {Math.round(law.repealCost)}</button>
              {/if}
            </div>
          </div>
        {/each}
        {#if activeLaws.length === 0}<div class="empty muted small">Пока не принято ни одного закона. Откройте вкладку «Реформы».</div>{/if}
      </div>
    {:else}
      <div class="row wrap mt12 mb8">
        <button class="pill" class:active={group === 'all'} on:click={() => (group = 'all')}>Все группы</button>
        {#each groups as g}<button class="pill" class:active={group === g} on:click={() => (group = g)}>{groupNames[g] || g}</button>{/each}
      </div>
      <div class="list">
        {#each reformLaws as law (law.id)}
          <div class="law-card" class:recommended={law.recommended}>
            <div class="row">
              <div class="grow">
                <div class="row wrap">
                  <b class="name">{law.name}</b>
                  <span class="chip tiny">{groupNames[law.group] || law.group}</span>
                  {#if law.recommended}<span class="chip gold tiny"><ScrollText size={11} /> Совет наставника</span>{/if}
                  <span class="chip tiny"><Coins size={11} /> {Math.round(law.cost)}</span>
                  <span class="chip tiny"><Clock size={11} /> {law.days} дн.</span>
                </div>
                <p class="small muted mt4">{law.description}</p>
                <div class="chips mt4">
                  {#each entries(law.loyalty) as e (e.key)}
                    <span class="chip tiny" class:green={e.val > 0} class:danger={e.val < 0}>{e.name} {e.val > 0 ? '+' : ''}{e.val}</span>
                  {/each}
                </div>
                <div class="tiny teal-text mt4">{law.effects}</div>
                {#if law.councilNote}
                  <div class="tiny mt4" class:green-text={law.councilPasses} class:danger-text={!law.councilPasses}>🏛 {law.councilNote}</div>
                {/if}
                {#if !law.available && law.reason}<div class="tiny danger-text mt4">{law.reason}</div>{/if}
              </div>
              <button class="btn small primary" disabled={busy || !law.available || !law.councilPasses} title={law.reason || ''} on:click={() => act(() => api.enactLaw(law.id))}><ScrollText size={14} /> Внести в Совет</button>
            </div>
          </div>
        {/each}
        {#if reformLaws.length === 0}<div class="empty muted small">В этой группе реформ больше нет.</div>{/if}
      </div>
    {/if}
  {/if}
</WindowShell>

<style>
  .head-strip { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .list { display: flex; flex-direction: column; gap: 8px; }
  .law-card { padding: 12px 14px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .law-card:hover { border-color: var(--border-strong); }
  .law-card.active { border-color: rgba(94, 211, 155, 0.3); background: rgba(94, 211, 155, 0.045); }
  .law-card.enacting { border-color: rgba(232, 178, 74, 0.45); background: var(--accent-soft); }
  .law-card.recommended { border-color: rgba(232, 178, 74, 0.6); background: linear-gradient(160deg, rgba(232, 178, 74, 0.09), rgba(255, 255, 255, 0.025)); }
  .rec-banner { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.55); background: linear-gradient(100deg, rgba(232, 178, 74, 0.14), rgba(76, 203, 189, 0.07)); }
  .rec-banner b { font-size: 12.5px; }
  .rec-banner .btn { flex-shrink: 0; }
  .rec-ico { display: inline-flex; color: var(--accent); flex-shrink: 0; }
  .name { font-family: var(--font-display); font-size: 14.5px; }
  .chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .pill { border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); border-radius: 99px; padding: 4px 11px; font-size: 12px; font-weight: 700; cursor: pointer; }
  .pill:hover { color: var(--text); border-color: var(--border-strong); }
  .pill.active { background: var(--primary-soft); border-color: rgba(63, 182, 168, 0.5); color: var(--primary-hi); }
  .empty { text-align: center; padding: 24px; }
</style>
