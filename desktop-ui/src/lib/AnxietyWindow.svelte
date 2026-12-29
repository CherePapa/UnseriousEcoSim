<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Activity, TrendingUp, Landmark, Coins, Users, AlertTriangle, Check, Megaphone, Droplets, Scale, Handshake, Shield } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let onclose: () => void;

  let data: any = null;
  let tab = 'troubles';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getAnxiety();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.anxietyAction(kind, target, choice);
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
  function sparkline(values: number[], w = 260, h = 48): string {
    if (!values || values.length < 2) return '';
    const min = Math.min(...values, 0);
    const max = Math.max(...values, 100);
    const span = max - min || 1;
    return values.map((v, i) => `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 4 - ((v - min) / span) * (h - 8)).toFixed(1)}`).join(' ');
  }
  $: dispute = data?.dispute || null;
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal aw" style="width: 1160px; height: 90vh">
    <div class="modal-head">
      <h2><Activity size={20} /> Век тревог{data ? ` · ${data.cycleTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      {#if dispute}
        <div class="strike-banner">
          <Megaphone size={20} />
          <div class="strike-text">
            <b>ТРУДОВОЙ СПОР: {dispute.title} · тяжесть {dispute.severity}/3 · осталось {dispute.daysLeft} дн.</b>
            <span class="tiny">{dispute.text}</span>
            <span class="tiny muted">«{dispute.flavor}» · Если спор не решить за {dispute.daysLeft} дн., начнётся забастовка: казна −10%, рабочие недовольны, тревожность растёт.</span>
          </div>
        </div>
      {/if}

      <div class="aw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">ОБЩЕСТВЕННАЯ ТРЕВОЖНОСТЬ</span><div class="spacer" /><span class="chip tiny" class:danger-text={data.anxiety >= 65} class:gold={data.anxiety < 65}>{data.anxietyTitle}</span></div>
          <b class="stage-name" class:danger-text={data.anxiety >= 65}>{formatFloat(data.anxiety, 1)} / 100</b>
          <div class="bar mt4" class:danger={data.anxiety >= 65} class:gold={data.anxiety >= 40 && data.anxiety < 65} class:green={data.anxiety < 40}><i style={`width:${pct(data.anxiety)}%`} /></div>
          <div class="row mt6"><span class="tiny muted">Тянется к отметке</span><div class="spacer" /><b class="tiny">{formatFloat(data.anxietyTarget, 0)}</b></div>
          <div class="row mt4"><span class="tiny muted">Довольство народа</span><div class="spacer" /><b class="tiny">{formatFloat(data.mood, 0)}/100</b></div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ЭКОНОМИЧЕСКИЙ ЦИКЛ</span><div class="spacer" /><span class="chip tiny" class:gold={data.cyclePhase === 'boom' || data.cyclePhase === 'recovery'} class:danger-text={data.cyclePhase === 'panic' || data.cyclePhase === 'recession'}>{data.cycleTitle}</span></div>
          <b class="stage-name">{formatFloat(data.confidence, 0)}% <span class="tiny muted">уверенности</span></b>
          <div class="bar mt4" class:gold={data.confidence >= 50} class:danger={data.confidence < 35}><i style={`width:${pct(data.confidence)}%`} /></div>
          <div class="row mt6"><span class="tiny muted">До смены фазы</span><div class="spacer" /><b class="tiny">{data.cycleDaysLeft} дн. · день {data.cycleDays}</b></div>
          <div class="row mt4"><span class="tiny muted">Циклов / бумов / паник</span><div class="spacer" /><b class="tiny">{data.cycles ?? 0} / {data.booms ?? 0} / {data.panics ?? 0}</b></div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ГОРОДСКАЯ САНИТАРИЯ</span><div class="spacer" /><span class="chip tiny" class:danger-text={data.sanitation < 35} class:gold={data.sanitation >= 35 && data.sanitation < 60}>{data.sanitationTitle}</span></div>
          <b class="stage-name" class:danger-text={data.sanitation < 35}>{formatFloat(data.sanitation, 0)}%</b>
          <div class="bar mt4" class:danger={data.sanitation < 35} class:gold={data.sanitation >= 35 && data.sanitation < 60} class:green={data.sanitation >= 60}><i style={`width:${pct(data.sanitation)}%`} /></div>
          <div class="row mt6"><span class="tiny muted">Казна</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt4"><span class="tiny muted">Камень на стройки</span><div class="spacer" /><b class="tiny">{formatFloat(data.stone, 0)}</b></div>
        </div>
      </div>

      {#if dispute}
        <div class="dispute-card">
          <div class="row wrap">
            <b>{dispute.title}</b>
            <span class="chip danger tiny">тяжесть {dispute.severity}/3</span>
            <span class="chip tiny">осталось {dispute.daysLeft} дн.</span>
          </div>
          <div class="row wrap mt8">
            <button class="btn small {dispute.canNegotiate ? 'primary' : 'ghost'}" disabled={busy || !dispute.canNegotiate} title={dispute.canNegotiate ? 'Переговоры: половина цены и половина уступок' : (dispute.negotiateReason || 'Недоступно')} on:click={() => act('dispute_negotiate')}>
              <Handshake size={13} /> Переговоры · {formatFloat(dispute.negotiateCost, 1)} казны
            </button>
            <button class="btn small {dispute.canConcede ? 'gold' : 'ghost'}" disabled={busy || !dispute.canConcede} title={dispute.canConcede ? 'Принять требования рабочих' : (dispute.concedeReason || 'Недоступно')} on:click={() => act('dispute_concede')}>
              <Check size={13} /> Уступить · {formatFloat(dispute.concedeCost, 1)} казны
            </button>
            <button class="btn small {dispute.canSuppress ? 'ghost' : 'ghost'}" disabled={busy || !dispute.canSuppress} title={dispute.canSuppress ? 'Разогнать забастовку: рабочие недовольны, тревожность и смута растут' : (dispute.suppressReason || 'Недоступно')} on:click={() => act('dispute_suppress')}>
              <Shield size={13} /> Разогнать · {formatFloat(dispute.suppressCost, 0)} казны
            </button>
          </div>
        </div>
      {/if}

      <div class="tabs">
        <button class="tab" class:active={tab === 'troubles'} on:click={() => (tab = 'troubles')}><Activity size={14} /> Тревоги{dispute ? ' · спор' : ''}</button>
        <button class="tab" class:active={tab === 'market'} on:click={() => (tab = 'market')}><TrendingUp size={14} /> Биржа и цикл</button>
        <button class="tab" class:active={tab === 'city'} on:click={() => (tab = 'city')}><Landmark size={14} /> Город{data.sanitation < 35 ? ' · эпидемия близко' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'troubles'}
          <div class="panel mb10">
            <div class="panel-title"><Activity size={13} /> Почему общество нервничает</div>
            <div class="tiny muted">Тревожность плавно движется к цели: рабочее движение (×0,22), смута (×0,20), низкое довольство (до 60), плохая санитария (до 55) и войны (+3 за каждую) поднимают её; фаза биржи и пакты сдвигают цель, а законы о восьмичасовом дне, биржевом надзоре и городской санитарии и чистые улицы (санитария 75+) её снижают. При тревожности 50+ торговля и наука получают −2%, при 75+ — −4%. При санитарии ниже 35 каждые 30 дней случается эпидемия.</div>
            <div class="row wrap mt8">
              <span class="chip tiny">тревожность: {formatFloat(data.anxiety, 1)} → цель {formatFloat(data.anxietyTarget, 0)}</span>
              <span class="chip tiny">рабочее движение: {formatFloat(data.laborMovement || 0, 0)}% · {data.laborTitle || '—'}</span>
              <span class="chip tiny">пакт: {data.pactId ? data.pactTitle : 'не заключён'}</span>
            </div>
            {#if data.pactTitle}
              <div class="row mt8"><span class="small muted">Текущий пакт</span><div class="spacer" /><b class="small gold-text">{data.pactTitle}</b></div>
              <div class="tiny muted mt4">{data.pactDesc}</div>
              <div class="tiny gold-text mt4">{data.pactEffects}</div>
            {:else}
              <div class="tiny muted mt8">Пакт с движением даёт постоянные бонусы и влияет на тревожность. Первый пакт бесплатен; смена — {data.pactChangeCost} казны и {data.pactChangeLaugh} смеха.</div>
            {/if}
          </div>

          {#if data.pactCooldown > 0}
            <div class="tiny muted mb8">Новые переговоры о пакте будут доступны через {data.pactCooldown} дн.</div>
          {/if}
          <div class="section-title"><Users size={14} /> Политические движения и пакты</div>
          <div class="grid2">
            {#each data.movements || [] as m (m.id)}
              <div class="subcard" class:selected={m.selected}>
                <div class="row wrap">
                  <b>{m.title}</b>
                  <span class="chip tiny">поддержка {formatFloat(m.share, 1)}%</span>
                  {#if m.selected}<span class="chip gold tiny"><Check size={11} /> пакт заключён</span>{/if}
                </div>
                <div class="bar mt6"><i style={`width:${pct(m.share)}%`} /></div>
                <div class="tiny gold-text mt6">«{m.motto}»</div>
                <div class="tiny muted mt4">{m.description}</div>
                {#if m.effects}<div class="tiny muted mt6">{m.effects}</div>{/if}
                {#if !m.selected}
                  <button class="btn small {m.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !m.canChoose} title={m.canChoose ? (data.pactId ? `Сменить пакт: ${data.pactChangeCost} казны и ${data.pactChangeLaugh} смеха` : 'Заключить первый пакт (бесплатно)') : (m.reason || 'Недоступно')} on:click={() => act('choose_pact', '', m.id)}>
                    {data.pactId ? `Сменить пакт · ${data.pactChangeCost} казны + ${data.pactChangeLaugh} смеха` : 'Заключить пакт'}
                  </button>
                  {#if !m.canChoose && m.reason}<div class="tiny muted mt4">{m.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>

          <div class="section-title mt12"><Megaphone size={14} /> Успокоить общество</div>
          {#if action('campaign')}
            {@const a = action('campaign')}
            <div class="panel">
              <div class="row wrap">
                <b>{a.title}</b>
                <span class="chip gold tiny">{a.costText}</span>
                {#if a.cooldownLeft > 0}<span class="chip tiny">перезарядка {a.cooldownLeft} дн.</span>{/if}
              </div>
              <div class="tiny muted mt4">{a.description}</div>
              <div class="tiny gold-text mt4">«{a.flavor}»</div>
              <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt8" disabled={busy || !a.canDo} title={a.canDo ? 'Провести кампанию спокойствия' : (a.reason || 'Недоступно')} on:click={() => act('campaign')}><Megaphone size={13} /> Кампания спокойствия</button>
              {#if !a.canDo && a.reason}<div class="tiny muted mt4">{a.reason}</div>{/if}
            </div>
          {/if}
        {:else if tab === 'market'}
          <div class="panel mb10" class:gold-panel={data.cyclePhase === 'panic'}>
            <div class="panel-title"><TrendingUp size={13} /> {data.cycleTitle}</div>
            <div class="row"><span class="small muted">Уверенность биржи</span><div class="spacer" /><b class:danger-text={data.confidence < 35}>{formatFloat(data.confidence, 1)}%</b></div>
            <div class="bar mt4" class:danger={data.confidence < 35} class:gold={data.confidence >= 35 && data.confidence < 60} class:green={data.confidence >= 60}><i style={`width:${pct(data.confidence)}%`} /></div>
            {#if data.history?.length > 1}
              <svg viewBox="0 0 260 48" preserveAspectRatio="none" class="spark"><polyline points={sparkline(data.history)} fill="none" stroke="currentColor" stroke-width="2" /></svg>
            {:else}
              <div class="tiny muted mt6">История уверенности появится по мере хода дней.</div>
            {/if}
            <div class="tiny muted mt6">{data.phaseDesc}</div>
            <div class="tiny gold-text mt4">{data.phaseEffects}</div>
            <div class="row wrap mt8">
              <span class="chip tiny" class:gold={data.cyclePhase === 'boom' || data.cyclePhase === 'recovery'} class:danger-text={data.cyclePhase === 'panic'}>{data.cycleTitle}</span>
              <span class="chip tiny">до смены фазы: {data.cycleDaysLeft} дн.</span>
              <span class="chip tiny">циклов: {data.cycles ?? 0}</span>
              <span class="chip tiny">бумов: {data.booms ?? 0}</span>
              <span class="chip tiny">паник: {data.panics ?? 0}</span>
            </div>
          </div>
          <div class="section-title"><Coins size={14} /> Действия на бирже</div>
          <div class="grid2">
            {#each ['calm_market', 'bailout_banks'] as id}
              {#if action(id)}
                {@const a = action(id)}
                <div class="subcard">
                  <div class="row wrap">
                    <b>{a.title}</b>
                    <span class="chip gold tiny">{a.costText}</span>
                    {#if a.cooldownLeft > 0}<span class="chip tiny">перезарядка {a.cooldownLeft} дн.</span>{/if}
                  </div>
                  <div class="tiny muted mt4">{a.description}</div>
                  <div class="tiny gold-text mt4">«{a.flavor}»</div>
                  <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt8" disabled={busy || !a.canDo} title={a.canDo ? a.title : (a.reason || 'Недоступно')} on:click={() => act(id)}><TrendingUp size={13} /> {a.title}</button>
                  {#if !a.canDo && a.reason}<div class="tiny muted mt4">{a.reason}</div>{/if}
                </div>
              {/if}
            {/each}
          </div>
          <div class="tiny muted mt8">Циклы сменяют друг друга детерминированно: оживление → бум (или спад), бум → спад (иногда паника), спад → паника (при низкой уверенности) или оживление, паника → оживление. Войны в мире снижают цель уверенности. Паника и бум засчитываются в достижения «Пережить панику» и «На гребне».</div>
        {:else}
          <div class="panel mb10" class:gold-panel={data.sanitation < 35}>
            <div class="panel-title"><Droplets size={13} /> Городская санитария</div>
            <div class="row"><span class="small muted">Санитария городов</span><div class="spacer" /><b class:danger-text={data.sanitation < 35}>{formatFloat(data.sanitation, 1)}% · {data.sanitationTitle}</b></div>
            <div class="bar mt4" class:danger={data.sanitation < 35} class:gold={data.sanitation >= 35 && data.sanitation < 60} class:green={data.sanitation >= 60}><i style={`width:${pct(data.sanitation)}%`} /></div>
            <div class="tiny muted mt4">В Индустриальную эру санитария падает на 0,025 в день (ещё −0,01 в больших городах 250 тыс.+), до неё — на 0,01. При санитарии 35%+ каждые 30 дней — эпидемия: население −2%, все сословия −2, тревожность +6, +3 смеха. Закон «Городская санитария» даёт +0,02 в день и снижает тревожность. Санитария 75+ даёт +1% к науке и торговле.</div>
            {#if data.sanitation < 35}
              <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Эпидемия близко: срочно нужны уборка и водопровод!</div>
            {/if}
          </div>
          <div class="section-title"><Droplets size={14} /> Городские работы</div>
          <div class="grid2">
            {#each ['works_small', 'works_big'] as id}
              {#if action(id)}
                {@const a = action(id)}
                <div class="subcard">
                  <div class="row wrap">
                    <b>{a.title}</b>
                    <span class="chip gold tiny">{a.costText}</span>
                    {#if a.cooldownLeft > 0}<span class="chip tiny">перезарядка {a.cooldownLeft} дн.</span>{/if}
                  </div>
                  <div class="tiny muted mt4">{a.description}</div>
                  <div class="tiny gold-text mt4">«{a.flavor}»</div>
                  <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt8" disabled={busy || !a.canDo} title={a.canDo ? a.title : (a.reason || 'Недоступно')} on:click={() => act(id)}><Droplets size={13} /> {a.title}</button>
                  {#if !a.canDo && a.reason}<div class="tiny muted mt4">{a.reason}</div>{/if}
                </div>
              {/if}
            {/each}
          </div>
          <div class="panel mt10">
            <div class="panel-title"><Scale size={13} /> Полезные законы</div>
            <div class="tiny muted">«Восьмичасовой рабочий день» и «Права профсоюзов» замедляют рост рабочего движения (×0,7 и ×0,75) и снижают тревожность; «Биржевой надзор» даёт торговлю и науку; «Городская санитария» останавливает грязь. Все четыре закона — одной группы, поэтому действовать может только один: придётся выбирать, что важнее.</div>
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем биржевые сводки и жалобы рабочих…</div>
    {/if}
  </div>
</div>

<style>
  .aw { max-height: 92vh; }
  .strike-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.65); background: linear-gradient(120deg, rgba(122, 76, 38, 0.42), rgba(60, 40, 22, 0.45)); color: #ffe9c9; flex-shrink: 0; }
  .strike-banner > :global(svg) { color: #f0b36a; flex-shrink: 0; }
  .strike-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .strike-text b { font-family: var(--font-display); font-size: 13px; }
  .aw-top { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .aw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .aw .modal-body { padding: 12px 18px 16px; }
  .dispute-card { margin: 10px 18px 0; padding: 10px 12px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); flex-shrink: 0; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
  .spark { width: 100%; height: 48px; margin-top: 6px; color: var(--accent); }
</style>
