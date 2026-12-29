<script lang="ts">
  import { onMount } from 'svelte';
  import { Users, Crown, Landmark, Shield, Star, Sparkles, Check, X, AlertTriangle, Scale, ScrollText, Heart, Coins } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'estates';
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;
  let lastMsg = '';

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 450) return;
    lastReload = now;
    try { data = await api.getStates(); } catch (e) { console.error(e); }
  }
  onMount(async () => { lastDay = state?.day ?? 0; await reload(true); });
  $: if (state?.day !== undefined && state.day !== lastDay) { lastDay = state.day; if (data) reload(); }

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try {
      const res = await fn();
      lastMsg = res?.message || '';
    } catch (e) {
      lastMsg = String((e as any)?.message || e);
      console.error(e);
    }
    busy = false;
    await reload(true);
  }
  function loyaltyClass(v: number): string {
    return v >= 65 ? 'green' : v <= 35 ? 'danger' : 'gold';
  }
  const estateNames: Record<string, string> = {
    nobility: 'Дворянство', clergy: 'Духовенство', burghers: 'Купцы и горожане',
    peasants: 'Крестьянство', workers: 'Рабочие', capitalists: 'Предприниматели',
  };
  function entries(m: Record<string, number> | null | undefined): { key: string; name: string; val: number }[] {
    return Object.entries(m || {}).map(([key, val]) => ({ key, name: estateNames[key] || key, val: Number(val) }));
  }
  const tabs = [
    { id: 'estates', label: 'Сословия' },
    { id: 'council', label: 'Совет' },
    { id: 'privileges', label: 'Привилегии' },
    { id: 'power', label: 'Власть' },
    { id: 'court', label: 'Двор' },
  ];
</script>

<WindowShell title="Сословия и власть" width={1080} height={780} {onclose} {tabs} activeTab={tab} ontab={(id) => { if (id !== tab) lastMsg = ''; tab = id; }}>
  <svelte:fragment slot="icon"><Users size={20} /></svelte:fragment>
  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else}
    <div class="head-strip">
      <span class="chip gold"><Crown size={12} /> {data.rulerTitle}</span>
      {#if data.quirkDesc}<span class="chip" title={data.quirkDesc}>«{data.rulerQuirk}»</span>{/if}
      <span class="chip teal"><Heart size={12} /> Довольство {Math.round(data.mood)}/100</span>
      <div class="spacer" />
      <span class="chip"><Scale size={12} /> {data.government}</span>
    </div>
    {#if lastMsg}
      <div class="notice mt8" class:danger-box={lastMsg.startsWith('✗') || lastMsg.startsWith('!') || lastMsg.startsWith('Совет сословий отклонил') || lastMsg.startsWith('Не удалось')} class:gold-box={!lastMsg.startsWith('✗') && !lastMsg.startsWith('!') && !lastMsg.startsWith('Совет сословий отклонил') && !lastMsg.startsWith('Не удалось')}><span>{lastMsg}</span></div>
    {/if}

    {#if tab === 'estates'}
      <div class="row wrap mt10">
        <span class="chip tiny"><Users size={11} /> {formatNumber(data.population)} чел.</span>
        <span class="chip tiny" class:green={(data.popGrowth || 0) >= 0} class:danger={(data.popGrowth || 0) < 0}>{data.popGrowth >= 0 ? '+' : ''}{Math.round((data.popGrowth || 0) * 10) / 10} душ/день</span>
        {#if data.migrationHint}
          <span class="chip tiny gold">Социальный лифт: {data.migrationHint}</span>
        {:else}
          <span class="chip tiny">Социальный лифт: пока стоит</span>
        {/if}
      </div>
      <div class="tiny muted mt6">Люди перетекают из сословия в сословие каждый день — туда, где сытнее, свободнее и почётнее. Доля меняется плавно; при недовольстве люди бегут за границу.</div>
      <div class="estate-grid mt12">
        {#each data.estates as e (e.id)}
          <div class="estate-card">
            <div class="row">
              <div class="grow">
                <b class="name">{e.name}</b>
                <div class="tiny muted">{formatNumber(e.population)} чел. · доля {Math.round(e.share * 100)}%</div>
              </div>
              <div class="loyalty">{Math.round(e.loyalty)}<span>/100</span></div>
            </div>
            <div class="bar mt8 {loyaltyClass(e.loyalty)}"><i style={`width:${e.loyalty}%`} /></div>
            <p class="tiny muted mt8">{e.description}</p>
            <div class="wants mt8">
              <div class="tiny muted strong">Хотелки:</div>
              {#each e.wants || [] as w}
                <div class="want" class:met={w.met}>
                  {#if w.met}<Check size={13} />{:else}<X size={13} />{/if}
                  <span>{w.description}</span>
                </div>
              {/each}
              {#if !e.wants || e.wants.length === 0}<div class="tiny muted">Особых пожеланий нет.</div>{/if}
            </div>
          </div>
        {/each}
      </div>
    {:else if tab === 'council'}
      <div class="row wrap mt10">
        <span class="chip gold"><Scale size={12} /> Мест в Совете: {data.council.seats}</span>
        <span class="chip teal"><Heart size={12} /> Настроение совета: {Math.round(data.council.mood)}/100</span>
        <span class="chip"><Crown size={12} /> Одобрено реформ: {data.council.approved}</span>
        <span class="chip">Порог: {data.council.yesThreshold} голосов «за»</span>
        <span class="chip teal"><ScrollText size={12} /> Петиций исполнено: {data.council.petitionsPassed || 0}</span>
      </div>
      <div class="council-bar mt12" title="Расстановка мест по сословиям">
        {#each data.council.estates as e (e.id)}
          <div class="seat" class:pro={e.loyalty >= 65} class:con={e.loyalty <= 35} style={`width:${e.share * 100}%`} title={`${e.name}: ${e.seats} мест`}></div>
        {/each}
      </div>
      <div class="council-grid mt12">
        {#each data.council.estates as e (e.id)}
          <div class="panel council-card">
            <div class="row">
              <div class="grow">
                <b class="name">{e.name}</b>
                <div class="tiny muted">{e.seats} мест · доля {Math.round(e.share * 100)}%</div>
              </div>
              <span class="chip tiny" class:green={e.stance === 'благосклонно'} class:danger={e.stance === 'строптиво'}>{e.stance}</span>
            </div>
            <div class="bar mt6 {e.loyalty >= 65 ? 'green' : e.loyalty <= 35 ? 'danger' : 'gold'}"><i style={`width:${e.loyalty}%`} /></div>
          </div>
        {/each}
      </div>
      <div class="panel-title mt12"><ScrollText size={13} /> Петиции сословий: постройки, улучшения и проекты</div>
      <div class="tiny muted mt4">Сословия сами предлагают, что построить или улучшить. Совет голосует по петиции; при 50 голосах «за» она сразу оплачивается из казны и ресурсов и запускается. Неугодную петицию можно отклонить канцелярией — вместо неё появится новая.</div>
      {#if data.council.petitions && data.council.petitions.length > 0}
        <div class="council-grid mt8">
          {#each data.council.petitions as p (p.id)}
            <div class="panel council-card">
              <div class="row wrap">
                <div class="grow">
                  <div class="row wrap">
                    <b class="name">{p.title}</b>
                    <span class="chip tiny gold">{p.estateName}</span>
                    <span class="chip tiny">{p.kindTitle}</span>
                  </div>
                  <div class="tiny muted mt2">{p.location}</div>
                </div>
                <span class="chip tiny" class:green={p.passes} class:danger={!p.passes}>прогноз: за {p.yesSeats} · против {p.noSeats} ({p.forecast})</span>
              </div>
              <p class="small muted mt4">{p.description}</p>
              <div class="tiny teal-text mt4">{p.effect}</div>
              <div class="tiny muted mt4">Цена: {Math.round(p.costTreasury)} казны{#if p.costGoods} · {p.costGoods}{/if}{#if p.days > 0} · {p.days} дн.{/if}</div>
              {#if !p.canVote && p.reason}<div class="tiny danger-text mt4">{p.reason}</div>{/if}
              <div class="row mt8">
                <div class="bar grow {p.passes ? 'green' : 'gold'}" title={`За: ${p.yesSeats} из 100`}><i style={`width:${Math.min(100, p.supportPct || 0)}%`} /></div>
                <button class="btn small primary" disabled={busy || !p.canVote} title={p.reason || 'Вынести петицию на голосование Совета'} on:click={() => act(() => api.voteCouncilProposal(p.id))}>Вынести на голосование</button>
                <button class="btn small ghost" disabled={busy} title="Отклонить канцелярией и получить новую петицию" on:click={() => act(() => api.dismissCouncilProposal(p.id))}>Отклонить</button>
              </div>
            </div>
          {/each}
        </div>
      {:else}
        <div class="small muted mt8">Петиций пока нет — сословия присматриваются к казне.</div>
      {/if}
      <p class="tiny muted mt10">{data.council.hint}</p>
    {:else if tab === 'privileges'}
      <div class="priv-grid mt12">
        {#each data.privileges as p (p.id)}
          <div class="priv-card" class:active={p.active}>
            <div class="row">
              <div class="grow">
                <b class="name">{p.name}</b>
                <div class="tiny muted">{p.estateName}</div>
              </div>
              {#if p.active}<span class="chip green tiny">действует</span>{/if}
            </div>
            <p class="small muted mt4">{p.description}</p>
            {#if p.mods}<div class="tiny teal-text mt4">{p.mods}</div>{/if}
            <div class="row mt8">
              {#each entries(p.loyalty) as e (e.key)}
                <span class="chip tiny" class:green={e.val > 0} class:danger={e.val < 0}>{e.name} {e.val > 0 ? '+' : ''}{e.val}</span>
              {/each}
              <div class="spacer" />
              {#if p.active}
                <button class="btn small ghost" disabled={busy} on:click={() => act(() => api.revokePrivilege(p.id))}>Отозвать</button>
              {:else}
                <button class="btn small primary" disabled={busy || !p.allowed} title={p.reason || ''} on:click={() => act(() => api.grantPrivilege(p.id))}>Выдать</button>
              {/if}
            </div>
            {#if !p.allowed && p.reason}<div class="tiny danger-text mt4">{p.reason}</div>{/if}
          </div>
        {/each}
      </div>
    {:else if tab === 'power'}
      <div class="power-grid mt12">
        <div class="panel ruler-card">
          <div class="panel-title"><Crown size={13} /> Правитель</div>
          <b class="ruler-name">{data.rulerTitle}</b>
          {#if data.quirkDesc}<p class="small muted mt4">«{data.rulerQuirk}» — {data.quirkDesc}</p>{/if}
        </div>
        {#each data.governments as g (g.id)}
          <div class="panel gov-card" class:current={g.current}>
            <div class="row">
              <b class="name">{g.name}</b>
              {#if g.current}<span class="chip gold tiny">сейчас</span>{/if}
              <div class="spacer" />
              {#if !g.current}
                <button class="btn small primary" disabled={busy || !g.allowed} title={g.reason || ''} on:click={() => act(() => api.changeGovernment(g.id))}>
                  <Landmark size={13} /> Сменить · {Math.round(data.changeCost)}
                </button>
              {/if}
            </div>
            <p class="small muted mt4">{g.description}</p>
            {#if g.mods}<div class="tiny teal-text mt4">{g.mods}</div>{/if}
            {#if g.reason}<div class="tiny danger-text mt4">{g.reason}</div>{/if}
          </div>
        {/each}
      </div>
    {:else}
      <div class="row wrap mt10">
        <span class="chip gold"><Crown size={12} /> Придворные должности: {data.court.filled} / {data.court.total}</span>
        <span class="chip"><Coins size={12} /> Жалованье двора: {formatFloat(data.court.salary, 2)} казны/день</span>
        {#if data.court.salary > data.treasury}
          <span class="chip danger tiny">Казна не покрывает жалованье — двор ждёт денег</span>
        {/if}
        <div class="spacer" />
        <span class="tiny muted">Должность даёт базовый бонус, придворный — бонус характера</span>
      </div>
      <div class="court-slots mt10">
        {#each data.court.slots || [] as slot (slot.id)}
          <div class="court-slot" class:filled={slot.courtier}>
            <div class="row">
              <div class="grow">
                <b class="name">{slot.title}</b>
                <div class="tiny muted">{slot.description}</div>
              </div>
              {#if slot.courtier}
                <button class="btn small ghost" disabled={busy} on:click={() => act(() => api.dismissCourtier(slot.id))}>Освободить</button>
              {:else}
                <span class="chip tiny">свободна</span>
              {/if}
            </div>
            <div class="tiny teal-text mt4">Должность: {slot.baseEffect}{#if slot.loyaltyBonus > 0}; лояльность сословий +{slot.loyaltyBonus}{/if}</div>
            {#if slot.courtier}
              <div class="court-occupant mt6">
                <b>{slot.courtier.name}</b> <span class="tiny gold-text">· {slot.courtier.traitTitle}</span>
                <div class="tiny muted mt4">{slot.courtier.traitDesc}</div>
                <div class="tiny mt4">{slot.courtier.effect}</div>
                <div class="tiny muted mt4">Жалованье: {formatFloat(slot.courtier.salary, 2)} казны/день</div>
              </div>
            {/if}
          </div>
        {/each}
      </div>
      <p class="tiny muted mt8">{data.court.hint}</p>
      <div class="panel mt10">
        <div class="panel-title"><Users size={13} /> Свободные придворные</div>
        {#if data.court.candidates && data.court.candidates.length > 0}
          {#if data.court.filled >= data.court.total}
            <div class="small muted mb8">Все должности заняты — освободите место, чтобы позвать нового придворного.</div>
          {/if}
          <div class="cand-grid">
            {#each data.court.candidates as ct (ct.id)}
              <div class="cand-card">
                <b>{ct.name}</b> <span class="tiny gold-text">· {ct.traitTitle}</span>
                <div class="tiny muted mt4">{ct.traitDesc}</div>
                <div class="tiny mt4">{ct.effect}</div>
                <div class="tiny muted mt4">Жалованье: {formatFloat(ct.salary, 2)} казны/день</div>
                <div class="row wrap mt6">
                  {#each data.court.slots || [] as slot (slot.id)}
                    {#if !slot.courtier}
                      <button class="btn small" disabled={busy} on:click={() => act(() => api.appointCourtier(slot.id, ct.id))}>→ {slot.title}</button>
                    {/if}
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        {:else}
          <div class="small muted">Свободных кандидатов нет — все при деле.</div>
        {/if}
      </div>
      <div class="court-grid mt12">
        <div class="panel">
          <div class="panel-title"><Star size={13} /> Великие люди</div>
          {#each data.greatPeople || [] as gp}
            <div class="court-line"><b>{gp.role}</b> {gp.name} <span class="tiny muted">· ещё {gp.ticksLeft} дн.</span></div>
          {:else}<div class="small muted">Великих людей пока нет.</div>{/each}
        </div>
        <div class="panel">
          <div class="panel-title"><AlertTriangle size={13} /> Кризисы</div>
          {#each data.crises || [] as c}
            <div class="court-line"><b class="gold-text">{c.title}</b> · шаг {c.step + 1} из {c.steps}{#if c.due > 0} · следующий через {c.due} дн.{/if}<div class="tiny muted">{c.description}</div></div>
          {:else}<div class="small muted">Кризисов нет — кухни спокойны.</div>{/each}
        </div>
        <div class="panel">
          <div class="panel-title"><Sparkles size={13} /> Веяния-мемы</div>
          {#each data.memes || [] as m}<span class="chip teal mr">{m}</span>{:else}<div class="small muted">Активных веяний нет.</div>{/each}
        </div>
      </div>
    {/if}
  {/if}
</WindowShell>

<style>
  .head-strip { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .name { font-family: var(--font-display); font-size: 14px; }
  .estate-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .estate-card, .priv-card { padding: 12px 14px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .estate-card:hover, .priv-card:hover { border-color: var(--border-strong); }
  .priv-card.active { border-color: rgba(94, 211, 155, 0.32); background: rgba(94, 211, 155, 0.05); }
  .loyalty { font-size: 22px; font-weight: 800; font-family: var(--font-display); }
  .loyalty span { font-size: 11px; color: var(--muted-2); font-family: var(--font-body); font-weight: 600; }
  .wants { border-top: 1px dashed var(--border); padding-top: 7px; display: flex; flex-direction: column; gap: 4px; }
  .want { display: flex; align-items: flex-start; gap: 6px; font-size: 12px; color: var(--muted); }
  .want :global(svg) { flex-shrink: 0; margin-top: 2px; }
  .want.met { color: var(--green); }
  .want.met :global(svg) { color: var(--green); }
  .priv-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .power-grid { display: flex; flex-direction: column; gap: 9px; }
  .gov-card.current { border-color: rgba(232, 178, 74, 0.5); background: var(--accent-soft); }
  .ruler-card { border-color: rgba(232, 178, 74, 0.35); }
  .ruler-name { font-family: var(--font-display); font-size: 17px; }
  .court-grid { display: flex; flex-direction: column; gap: 10px; }
  .court-line { font-size: 13px; padding: 6px 0; border-bottom: 1px dashed var(--border); }
  .court-line:last-child { border-bottom: none; }
  .mr { margin-right: 6px; margin-bottom: 4px; }
  .council-bar { display: flex; height: 16px; border-radius: 99px; overflow: hidden; border: 1px solid var(--border); background: rgba(0, 0, 0, 0.25); }
  .seat { height: 100%; background: rgba(232, 178, 74, 0.55); border-right: 1px solid rgba(8, 13, 21, 0.65); }
  .seat:last-child { border-right: none; }
  .seat.pro { background: rgba(94, 211, 155, 0.75); }
  .seat.con { background: rgba(227, 106, 106, 0.75); }
  .council-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .council-card { padding: 10px 12px; }
  .council-card .row { align-items: flex-start; }
  .court-slots { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .court-slot { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .court-slot.filled { border-color: rgba(232, 178, 74, 0.4); background: var(--accent-soft); }
  .court-slot .row { align-items: flex-start; }
  .court-occupant { padding: 7px 9px; border-radius: 9px; background: rgba(0, 0, 0, 0.18); border: 1px dashed var(--border); }
  .cand-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .cand-card { padding: 9px 11px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); }
  .notice { display: flex; gap: 9px; align-items: flex-start; padding: 9px 12px; border-radius: 11px; background: rgba(255, 255, 255, 0.035); border: 1px solid var(--border); font-size: 12.5px; }
  .gold-box { border-color: rgba(232, 178, 74, 0.35); background: var(--accent-soft); }
  .danger-box { border-color: rgba(227, 106, 106, 0.4); background: var(--danger-soft); }
</style>
