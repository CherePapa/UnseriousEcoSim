<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Globe2, Swords, Crown, Coins, AlertTriangle, Check, Target, Handshake, ScrollText, Sparkles } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let onclose: () => void;

  let data: any = null;
  let tab = 'powers';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getArena();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.arenaAction(kind, target, choice);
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
    timer = setInterval(() => { if (!busy) load(); }, 2500);
  });
  onDestroy(() => { if (timer) clearInterval(timer); });

  function pct(v: number, max = 100) { return Math.max(0, Math.min(100, ((v || 0) / (max || 1)) * 100)); }
  function action(id: string) { return (data?.actions || []).find((a: any) => a.id === id); }
  function sparkline(values: number[], w = 300, h = 48): string {
    if (!values || values.length < 2) return '';
    const min = Math.min(...values, 0);
    const max = Math.max(...values, 100);
    const span = max - min || 1;
    return values.map((v, i) => `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 4 - ((v - min) / span) * (h - 8)).toFixed(1)}`).join(' ');
  }
  $: crisis = data?.pendingCrisis || null;
  $: targetsCanClaim = (data?.targets || []).filter((t: any) => t.canClaim).length;
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal arw" style="width: 1180px; height: 90vh">
    <div class="modal-head">
      <h2><Globe2 size={20} /> Мировая арена{data ? ` · гегемон: ${data.hegemonName || '—'}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      {#if data.worldWarActive}
        <div class="war-banner">
          <Swords size={20} />
          <div class="war-text">
            <b>МИРОВАЯ ВОЙНА! {data.worldWar?.leaderAName} против {data.worldWar?.leaderBName}</b>
            <span class="tiny">Лагерь А: {data.worldWar?.campA?.join(', ')} · Лагерь Б: {data.worldWar?.campB?.join(', ')}. Великая держава может созвать мирную конференцию на вкладке «Кризисы».</span>
          </div>
          <div class="spacer" />
          <button class="btn small gold" on:click={() => (tab = 'crises')}><Handshake size={13} /> К конференции</button>
        </div>
      {/if}

      <div class="arw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">МИРОВОЕ НАПРЯЖЕНИЕ</span><div class="spacer" /><span class="chip tiny" class:danger-text={data.tension >= 70} class:gold={data.tension < 70}>{data.tensionTitle}</span></div>
          <b class="stage-name" class:danger-text={data.tension >= 75}>{formatFloat(data.tension, 1)} / 100</b>
          <div class="bar mt4" class:danger={data.tension >= 75} class:gold={data.tension >= 35 && data.tension < 75} class:green={data.tension < 35}><i style={`width:${pct(data.tension)}%`} /></div>
          <div class="row mt6"><span class="tiny muted">Тянется к отметке</span><div class="spacer" /><b class="tiny">{formatFloat(data.tensionTarget, 0)}</b></div>
          <div class="tiny muted mt4">При 75+ торговля и наука −2%, при 20− торговля +1%; при 75+ и двух великих державах может начаться мировая война.</div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ВАША ДЕРЖАВА</span><div class="spacer" /><span class="chip tiny" class:gold={data.playerGreatPower}>{data.playerGreatPower ? 'великая держава' : 'вне клуба'}</span></div>
          <b class="stage-name">#{data.playerRank || '—'} <span class="tiny muted">в мире</span></b>
          <div class="row mt6"><span class="tiny muted">Сферы влияния</span><div class="spacer" /><b class="tiny">{data.spheres ?? 0} закреплено · {data.claimsByPlayer}/{data.maxClaims} заявлено</b></div>
          <div class="row mt4"><span class="tiny muted">Казна</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          {#if data.claimCooldown > 0}<div class="tiny gold-text mt4">Новая сфера будет доступна через {data.claimCooldown} дн.</div>{/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ГЕГЕМОН</span><div class="spacer" />{#if data.playerIsHegemon}<span class="chip gold tiny"><Crown size={11} /> это вы</span>{/if}</div>
          <b class="stage-name">{data.hegemonName || '—'}</b>
          <div class="row mt6"><span class="tiny muted">Кризисы</span><div class="spacer" /><b class="tiny">{data.resolvedCrises ?? 0} решено из {data.crises ?? 0}</b></div>
          <div class="row mt4"><span class="tiny muted">Мировые войны / конференции</span><div class="spacer" /><b class="tiny">{data.worldWars ?? 0} / {data.summits ?? 0}</b></div>
          {#if data.pendingCrisis}<div class="tiny gold-text mt4"><AlertTriangle size={11} /> Ждёт решения: «{data.pendingCrisis.title}» ({data.pendingCrisis.daysLeft} дн.)</div>{/if}
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'powers'} on:click={() => (tab = 'powers')}><Crown size={14} /> Великие державы (5)</button>
        <button class="tab" class:active={tab === 'spheres'} on:click={() => (tab = 'spheres')}><Target size={14} /> Сферы и цели{targetsCanClaim > 0 ? ` · доступно ${targetsCanClaim}` : ''}</button>
        <button class="tab" class:active={tab === 'crises'} on:click={() => (tab = 'crises')}><Swords size={14} /> Кризисы и конференции{data.worldWarActive ? ' · война' : crisis ? ' · ждёт ответа' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'powers'}
          <div class="panel mb10">
            <div class="panel-title"><Crown size={13} /> Клуб великих держав</div>
            <div class="tiny muted">Пятёрка сильнейших определяется по очкам: доход/1000 + армия/2 + 25 за технологию + 20 за очко престижа дома + 120 за чудо света + 150 за закреплённую сферу влияния. Сильнейшая держава — гегемон; только великие державы могут заявлять сферы и созывать мировые конференции.</div>
          </div>
          <div class="powers-list">
            {#each data.greatPowers || [] as g (g.id)}
              <div class="power-row" class:player={g.isPlayer}>
                <div class="rank">{g.rank}</div>
                <div class="grow">
                  <div class="row wrap">
                    <b>{g.name}</b>
                    {#if g.isHegemon}<span class="chip gold tiny"><Crown size={11} /> гегемон</span>{/if}
                    {#if g.isPlayer}<span class="chip tiny">ваша держава</span>{/if}
                  </div>
                  <div class="row wrap mt4 meta-chips">
                    <span class="chip tiny">очки {formatNumber(g.score)}</span>
                    <span class="chip tiny">Доход {formatNumber(g.gdp)}</span>
                    <span class="chip tiny">армия {formatNumber(g.army)}</span>
                    <span class="chip tiny">технологий {g.techs}</span>
                    <span class="chip tiny">чудес {g.wonders}</span>
                    <span class="chip tiny">сфер {g.spheres}</span>
                  </div>
                </div>
              </div>
            {/each}
          </div>
          <div class="panel mt10">
            <div class="panel-title"><Sparkles size={13} /> Как попасть в клуб</div>
            <div class="tiny muted">Растите доход и армию, изучайте технологии, стройте чудеса света, копите престиж дома и закрепляйте сферы влияния. Гегемон — не пожизненный титул: если вас обгонит сосед, он заберёт корону (и достижение «Гегемон» останется у вас только пока вы на вершине).</div>
          </div>
        {:else if tab === 'spheres'}
          <div class="panel mb10">
            <div class="panel-title"><Target size={13} /> Сферы влияния</div>
            <div class="tiny muted">Заявить сферу стоит {data.claimCost} казны (кулдаун 20 дней, не больше {data.maxClaims} сфер). Влияние растёт на 0,5 в день (+0,25 при торговом договоре или союзе, +0,1 при законе «Третейские суды»); при 100 влияния сфера закрепляется: разовая контрибуция до 80 казны из казны цели, +6 смеха, +4 престижа дома, а каждая закреплённая сфера даёт +3% к торговле и +1% к науке (до трёх). Великие державы не становятся чьими-то сферами, а ИИ не посягает на страну игрока.</div>
            {#if data.claimCooldown > 0}<div class="tiny gold-text mt4">Новую сферу можно заявить через {data.claimCooldown} дн.</div>{/if}
          </div>
          <div class="section-title"><Handshake size={14} /> Заявленные сферы ({data.claims?.length || 0})</div>
          {#if (data.claims || []).length === 0}
            <div class="panel mb10 tiny muted">Пока ни одна держава не заявила сфер влияния. Самое время начать — или помешать соседу.</div>
          {:else}
            <div class="claims-list mb10">
              {#each data.claims || [] as cl}
                <div class="claim-row" class:mine={cl.playerOwner}>
                  <div class="row wrap">
                    <b>{cl.ownerName} → {cl.targetName}</b>
                    {#if cl.playerOwner}<span class="chip tiny">ваша сфера</span>{/if}
                    {#if cl.consolidated}<span class="chip green tiny"><Check size={11} /> закреплена</span>{:else}<span class="chip gold tiny">{formatFloat(cl.influence, 1)}% влияния</span>{/if}
                  </div>
                  <div class="bar mt4" class:green={cl.consolidated} class:gold={!cl.consolidated}><i style={`width:${pct(cl.influence)}%`} /></div>
                </div>
              {/each}
            </div>
          {/if}
          <div class="section-title"><Globe2 size={14} /> Выбрать цель для сферы</div>
          <div class="grid2">
            {#each data.targets || [] as t (t.id)}
              <div class="subcard" class:available={t.canClaim} class:claimed={t.claimed}>
                <div class="row wrap">
                  <b>{t.name}</b>
                  {#if t.greatPower}<span class="chip gold tiny">великая держава</span>{/if}
                  {#if t.claimed}<span class="chip green tiny"><Check size={11} /> сфера заявлена</span>{/if}
                  {#if t.atWar}<span class="chip danger tiny">война</span>{/if}
                </div>
                <div class="row wrap mt6">
                  <span class="chip tiny">отношение {t.relation > 0 ? '+' : ''}{t.relation}</span>
                  <span class="chip gold tiny">{formatFloat(t.cost, 0)} казны</span>
                </div>
                {#if !t.claimed && !t.greatPower}
                  <button class="btn small {t.canClaim ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canClaim} title={t.canClaim ? 'Заявить сферу влияния' : (t.reason || 'Недоступно')} on:click={() => act('claim_sphere', t.id, '')}><Target size={13} /> Заявить сферу влияния</button>
                  {#if !t.canClaim && t.reason}<div class="tiny muted mt4">{t.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="panel mb10" class:gold-panel={data.worldWarActive || crisis}>
            <div class="panel-title"><Swords size={13} /> Мировое напряжение</div>
            <div class="row"><span class="small muted">Напряжение</span><div class="spacer" /><b class:danger-text={data.tension >= 75}>{formatFloat(data.tension, 1)}% · {data.tensionTitle}</b></div>
            <div class="bar mt4" class:danger={data.tension >= 75} class:gold={data.tension >= 35 && data.tension < 75} class:green={data.tension < 35}><i style={`width:${pct(data.tension)}%`} /></div>
            {#if data.tensionHistory?.length > 1}
              <svg viewBox="0 0 300 48" preserveAspectRatio="none" class="spark"><polyline points={sparkline(data.tensionHistory)} fill="none" stroke="currentColor" stroke-width="2" /></svg>
            {:else}
              <div class="tiny muted mt6">История напряжения появится по мере хода дней.</div>
            {/if}
            <div class="tiny muted mt6">Напряжение растёт от войн, заявленных сфер, конкурирующих сфер в одной стране, кризисов, мировой войны и твёрдой позиции в кризисах (каждый такой ответ оставляет след до +45 к цели); без них оно медленно спадает к 8. При 75+ и двух великих державах вспыхивает мировая война (не чаще раза в 120 дней).</div>
          </div>

          {#if crisis}
            <div class="section-title"><AlertTriangle size={14} /> Кризис ждёт решения: «{crisis.title}»</div>
            <div class="crisis-card mb10">
              <div class="row wrap">
                <b>{crisis.title}</b>
                <span class="chip danger tiny">осталось {crisis.daysLeft} дн.</span>
                {#if crisis.targetName}<span class="chip tiny">цель: {crisis.targetName}</span>{/if}
              </div>
              <div class="tiny muted mt4">{crisis.text}</div>
              <div class="tiny gold-text mt4">«{crisis.flavor}»</div>
              <div class="row wrap mt8">
                <button class="btn small ghost" disabled={busy || !crisis.canYield} title="Уступить: напряжение −12, легитимность −2, +2 смеха" on:click={() => act('crisis', '', 'yield')}>
                  <Handshake size={13} /> Уступить
                </button>
                <button class="btn small {crisis.canCompromise ? 'primary' : 'ghost'}" disabled={busy || !crisis.canCompromise} title={crisis.canCompromise ? `Компромисс: ${crisis.compromiseCost} казны, напряжение −6, +4 смеха, +1 престижа` : (crisis.compromiseReason || 'Недоступно')} on:click={() => act('crisis', '', 'compromise')}>
                  <Check size={13} /> Компромисс · {formatFloat(crisis.compromiseCost, 0)} казны
                </button>
                <button class="btn small gold" disabled={busy || !crisis.canDefy} title={`Твёрдо стоять: напряжение +${formatFloat(crisis.tensionGain, 0)}, +5 смеха, +5 престижа, отношения −20`} on:click={() => act('crisis', '', 'defy')}>
                  <Swords size={13} /> Твёрдо стоять
                </button>
              </div>
              {#if !crisis.canCompromise && crisis.compromiseReason}<div class="tiny muted mt4">{crisis.compromiseReason}</div>{/if}
            </div>
          {/if}

          {#if data.worldWarActive && data.worldWar}
            <div class="section-title"><Swords size={14} /> Мировая война</div>
            <div class="crisis-card mb10">
              <div class="row wrap">
                <b>{data.worldWar.leaderAName} против {data.worldWar.leaderBName}</b>
                <span class="chip danger tiny">с дня {data.worldWar.startedAt}</span>
              </div>
              <div class="row wrap mt6">
                <span class="chip tiny">Лагерь А: {data.worldWar.campA?.join(', ')}</span>
                <span class="chip tiny">Лагерь Б: {data.worldWar.campB?.join(', ')}</span>
              </div>
              <div class="tiny muted mt4">Война идёт между лагерями: лидеры воюют друг с другом, а каждый союзник — с чужим лидером. Мирная конференция великой державы заканчивает войну и все эти конфликты.</div>
            </div>
          {/if}

          <div class="section-title"><Handshake size={14} /> Конференции и мирные инициативы</div>
          <div class="grid2">
            {#each data.actions || [] as a (a.id)}
              <div class="subcard">
                <div class="row wrap">
                  <b>{a.title}</b>
                  <span class="chip gold tiny">{a.costText}</span>
                  {#if a.cooldownLeft > 0}<span class="chip tiny">перезарядка {a.cooldownLeft} дн.</span>{/if}
                </div>
                <div class="tiny muted mt4">{a.description}</div>
                <div class="tiny gold-text mt4">«{a.flavor}»</div>
                <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt8" disabled={busy || !a.canDo} title={a.canDo ? a.title : (a.reason || 'Недоступно')} on:click={() => act('summit', '', a.id.replace('summit_', ''))}><Handshake size={13} /> {a.title}</button>
                {#if !a.canDo && a.reason}<div class="tiny muted mt4">{a.reason}</div>{/if}
              </div>
            {/each}
          </div>

          <div class="section-title mt12"><ScrollText size={14} /> Летопись кризисов</div>
          <div class="panel">
            {#if (data.crisisHistory || []).length === 0}
              <div class="tiny muted">Мировых кризисов пока не было. Первый случится примерно через 40 дней после начала партии, а дальше — каждые 45–65 дней, если мир не занят войной.</div>
            {:else}
              {#each [...(data.crisisHistory || [])].reverse() as h}
                <div class="tiny history-line">• {h}</div>
              {/each}
            {/if}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем дипломатические депеши и биржевые сводки…</div>
    {/if}
  </div>
</div>

<style>
  .arw { max-height: 92vh; }
  .war-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(224, 92, 92, 0.65); background: linear-gradient(120deg, rgba(122, 38, 38, 0.5), rgba(60, 22, 22, 0.5)); color: #ffe1e1; flex-shrink: 0; }
  .war-banner > :global(svg) { color: #ff8a8a; flex-shrink: 0; }
  .war-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .war-text b { font-family: var(--font-display); font-size: 13px; }
  .arw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .arw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .arw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.available { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }
  .subcard.claimed { border-color: rgba(94, 211, 155, 0.45); }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
  .powers-list { display: flex; flex-direction: column; gap: 8px; }
  .power-row { display: flex; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .power-row.player { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .rank { width: 34px; height: 34px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-family: var(--font-display); font-size: 16px; font-weight: 700; color: var(--accent); border: 1px solid rgba(232, 178, 74, 0.5); background: rgba(232, 178, 74, 0.08); flex-shrink: 0; }
  .meta-chips { gap: 4px; }
  .claims-list { display: flex; flex-direction: column; gap: 8px; }
  .claim-row { padding: 9px 11px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .claim-row.mine { border-color: rgba(232, 178, 74, 0.55); }
  .crisis-card { padding: 11px 13px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
  .history-line { padding: 3px 0; color: var(--muted); }
  .spark { width: 100%; height: 48px; margin-top: 6px; color: var(--accent); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .mb8 { margin-bottom: 8px; }
  .mt10 { margin-top: 10px; }
  .mt12 { margin-top: 12px; }
</style>
