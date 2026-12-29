<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Factory, TrainFront, Wrench, HardHat, Gauge, TrendingUp, Users, Coins, Landmark, Check, AlertTriangle, Flame, Compass, Hammer, Shield, Swords, Sparkles, Scale } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let onclose: () => void;

  let data: any = null;
  let tab = 'realm';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getIndustrialAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.industrialAction(kind, target, choice);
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
  $: strikeRisk = !!data && (data.laborMovement || 0) >= (data.laborStrikeAt || 60) && data.laborStanceId !== 'partnership' && data.laborStanceId !== 'soviets';
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal iw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Factory size={20} /> Пар и сталь{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      {#if strikeRisk}
        <div class="strike-banner">
          <Flame size={20} />
          <div class="strike-text">
            <b>ЗАБАСТОВКИ: рабочее движение {formatFloat(data.laborMovement, 0)}%</b>
            <span class="tiny">Каждые 30 дней стачки бьют по казне (−5%) и рабочим (−2), зато добавляют +3 смеха. Выберите «Социальное партнёрство» или «Рабочий контроль» на вкладке «Рабочий вопрос».</span>
          </div>
          <div class="spacer" />
          <button class="btn small gold" on:click={() => (tab = 'labor')}><Flame size={13} /> К рабочему вопросу</button>
        </div>
      {/if}

      <div class="iw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ ИНДУСТРИАЛЬНОЙ ЭРЫ</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inIndustrial && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.inIndustrial}
            <div class="tiny green-text mt4">«Всемирная мастерская» достигнута — заводы работают на весь мир!</div>
          {:else}
            <div class="tiny muted mt4">Индустриальная эра ещё впереди: доведите Раннее Новое время до стадии «Просвещённый век» и изучите «Паровой двигатель».</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков Индустриальной эры`}>
                {#if st.reached}<Check size={11} />{/if} {st.title}
              </span>
            {/each}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ПУТЬ РАЗВИТИЯ</span><div class="spacer" /><span class="tiny gold-text">{data.pathTitle || 'не выбран'}</span></div>
          {#if data.pathTitle}
            <div class="tiny muted mt4">«{data.pathMotto}»</div>
            <div class="tiny muted mt4">{data.pathDesc}</div>
          {:else}
            <div class="tiny muted mt4">Выберите путь на вкладке «Держава»: он даёт постоянные бонусы, влияет на железные дороги и приносит смех.</div>
          {/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt8"><span class="tiny muted">ПРЕДПРИЯТИЯ</span><div class="spacer" /><b class="tiny">{data.enterprisesBuilt} / {data.enterprises.length}</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.enterprisesBuilt, data.enterprises.length)}%`} /></div>
          {#if data.activeRailway}
            <div class="tiny gold-text mt4"><TrainFront size={11} /> Стройка: {data.activeRailway.daysLeft} дн., шанс {data.activeRailway.success}%</div>
          {:else}
            <div class="tiny muted mt4">Железных дорог построено: {data.railways} · труд: {formatFloat(data.laborMovement, 0)}%</div>
          {/if}
          <div class="row wrap mt6">
            <span class="chip tiny" class:danger-text={strikeRisk}>рабочее движение {formatFloat(data.laborMovement, 0)}%</span>
            <span class="chip tiny">{data.laborStanceTitle || 'рабочий вопрос не решён'}</span>
          </div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'realm'} on:click={() => (tab = 'realm')}><Factory size={14} /> Держава</button>
        <button class="tab" class:active={tab === 'enterprises'} on:click={() => (tab = 'enterprises')}><Wrench size={14} /> Предприятия ({data.enterprisesBuilt}/{data.enterprises.length})</button>
        <button class="tab" class:active={tab === 'labor'} on:click={() => (tab = 'labor')}><Users size={14} /> Рабочий вопрос{strikeRisk ? ' · стачки' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'realm'}
          {#if !data.inIndustrial}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Factory size={13} /> Индустриальная эра ещё впереди</div>
              <div class="tiny muted">Сначала доведите Раннее Новое время до стадии «Просвещённый век» и изучите «Паровой двигатель». После этого откроются путь развития, предприятия, железные дороги и рабочий вопрос.</div>
            </div>
          {/if}
          <div class="panel mb10">
            <div class="panel-title"><Factory size={13} /> Пар и сталь</div>
            <div class="tiny muted">Стадии Индустриальной эры растут за очки: технологии эпохи (+5), предприятия (+8), путь развития (+5), стойкость к рабочему движению (+5), железные дороги (+3, до 18), торговые пути (+4, до 4) и законы эпохи (+4). «Всемирная мастерская» даёт +3% к науке и торговле и +2% к армии.</div>
            <div class="row wrap mt8">
              <span class="chip tiny">очков: {data.progress}</span>
              {#if data.nextThreshold > 0}<span class="chip gold tiny">до следующей стадии: {data.nextThreshold}</span>{/if}
              <span class="chip tiny">предприятий: {data.enterprisesBuilt}</span>
              <span class="chip tiny">железных дорог: {data.railways}</span>
              <span class="chip tiny" class:danger-text={strikeRisk}>рабочее движение: {formatFloat(data.laborMovement, 0)}%</span>
            </div>
          </div>

          <div class="section-title"><Compass size={14} /> Пути развития</div>
          <div class="grid2">
            {#each data.paths || [] as p (p.id)}
              <div class="subcard" class:selected={p.selected}>
                <div class="row wrap">
                  <b>{p.title}</b>
                  {#if p.selected}<span class="chip gold tiny"><Check size={11} /> избран</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{p.motto}»</div>
                <div class="tiny muted mt4">{p.description}</div>
                <div class="row wrap mt6">
                  {#if p.mods}<span class="chip tiny">{p.mods}</span>{/if}
                  {#if p.railwayBonus > 0}<span class="chip tiny">железные дороги +{p.railwayBonus}%</span>{/if}
                  {#if p.laughPerTick > 0}<span class="chip tiny">смех +{formatFloat(p.laughPerTick, 2)}/день</span>{/if}
                </div>
                {#if !p.selected}
                  <button class="btn small {p.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !p.canChoose} title={p.canChoose ? (data.pathId ? `Смена пути: ${p.costTreasury} казны и ${p.costLaugh} смеха` : 'Выбрать путь навсегда (первый выбор бесплатен)') : (p.reason || 'Недоступно')} on:click={() => act('choose_path', '', p.id)}>
                    {data.pathId ? `Сменить · ${p.costTreasury} казны + ${p.costLaugh} смеха` : 'Выбрать путь'}
                  </button>
                  {#if !p.canChoose && p.reason}<div class="tiny muted mt4">{p.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>

          <div class="section-title mt12"><TrainFront size={14} /> Железные дороги</div>
          <div class="panel">
            {#if data.activeRailway}
              <div class="row wrap">
                <b>Стройка в пути</b>
                <span class="chip tiny">осталось {data.activeRailway.daysLeft} дн.</span>
                <span class="chip gold tiny">шанс успеха {data.activeRailway.success}%</span>
              </div>
              <div class="bar gold mt4"><i style={`width:${data.activeRailway.success}%`} /></div>
              <div class="tiny muted mt4">Успех: железная дорога +1, +12 очков Индустриальной эры, казна +220, +6 смеха и +2 престижа дома. Провал (паровоз ушёл в трясину): +2 очка и +1 смеха.</div>
            {:else}
              <div class="row wrap">
                <b>Железных дорог построено: {data.railways}</b>
                <span class="chip gold tiny">шанс успеха {data.railwaySuccess}%</span>
                <span class="chip tiny">в пути {data.railwayDays} дн.</span>
                <span class="chip tiny">каждая дорога (до шести): +1,5% к торговле</span>
              </div>
              <div class="tiny muted mt4">Снаряжение: {data.railwayCostText}. Шанс успеха = 55 + бонус пути + 10% за «Железнодорожное дело» + 1% за каждое предприятие (25–95%). «Железнодорожное дело» сокращает стройку на 2 дня.</div>
            {/if}
            <div class="row wrap mt8">
              <button class="btn small {data.canRailway ? 'primary' : 'ghost'}" disabled={busy || !data.canRailway} title={data.canRailway ? 'Начать железнодорожную стройку' : (data.railwayReason || 'Недоступно')} on:click={() => act('start_railway', '', '')}><TrainFront size={13} /> Начать стройку · {data.railwayCostText}</button>
              {#if !data.canRailway && data.railwayReason && !data.activeRailway}<span class="tiny muted">{data.railwayReason}</span>{/if}
            </div>
          </div>
        {:else if tab === 'enterprises'}
          <div class="panel mb10">
            <div class="panel-title"><Wrench size={13} /> Предприятия Индустриальной эры</div>
            <div class="tiny muted">Постройте предприятие, чтобы получить постоянный бонус, +10 очков Индустриальной эры, смех и (некоторым) легитимность, престиж и лояльность сословий. Технология «Конвейер» снижает цену на 15%.</div>
          </div>
          <div class="grid2">
            {#each data.enterprises || [] as k (k.id)}
              <div class="subcard" class:built={k.built}>
                <div class="row wrap">
                  <b>{k.title}</b>
                  {#if k.built}<span class="chip green tiny"><Check size={11} /> построено</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{k.motto}»</div>
                <div class="tiny muted mt4">{k.description}</div>
                <div class="tiny muted mt6">{k.mods}{#if k.laugh > 0} · смех +{formatFloat(k.laugh, 0)}{/if}{#if k.legitimacy} · легитимность +{k.legitimacy}{/if}{#if k.prestige} · престиж +{k.prestige}{/if}</div>
                <div class="tiny muted mt4">Цена: {k.costText}</div>
                {#if !k.built}
                  <button class="btn small {k.canCommission ? 'primary' : 'ghost'} mt8" disabled={busy || !k.canCommission} title={k.canCommission ? 'Построить предприятие' : (k.reason || 'Недоступно')} on:click={() => act('commission_enterprise', '', k.id)}><Wrench size={13} /> Построить предприятие</button>
                  {#if !k.canCommission && k.reason}<div class="tiny muted mt4">{k.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="panel mb10" class:gold-panel={strikeRisk}>
            <div class="panel-title"><Users size={13} /> Рабочий вопрос</div>
            <div class="row mt6"><span class="small muted">Рабочее движение</span><div class="spacer" /><b class:danger-text={strikeRisk}>{formatFloat(data.laborMovement, 1)}% · {data.laborTitle}</b></div>
            <div class="bar mt4" class:danger={strikeRisk} class:gold={!strikeRisk}><i style={`width:${pct(data.laborMovement)}%`} /></div>
            <div class="tiny muted mt4">
              Рабочее движение растёт на 0,015% в день: быстрее при «Промышленном капитализме» (×1,15) и «Потогонной системе» (×1,3), медленнее при «Трудовом кодексе» (×0,6), «Социальном партнёрстве» и «Рабочем контроле» (×0,5). При 60%+ и без партнёрства или рабочего контроля каждые 30 дней случаются стачки (−5% казны, −2 рабочим, но +3 смеха).
            </div>
            <div class="row wrap mt8">
              <span class="chip tiny">текущая стойкость: {data.laborStanceTitle || 'не выбрана'}</span>
              <span class="chip tiny">смена стойкости: {data.laborChangeCost} казны + {data.laborChangeLaugh} смеха</span>
            </div>
          </div>
          <div class="section-title"><HardHat size={14} /> Стойкость к рабочему движению</div>
          <div class="grid2">
            {#each data.laborStances || [] as s (s.id)}
              <div class="subcard" class:selected={s.selected}>
                <div class="row wrap">
                  <b>{s.title}</b>
                  {#if s.selected}<span class="chip gold tiny"><Check size={11} /> выбрана</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{s.motto}»</div>
                <div class="tiny muted mt4">{s.description}</div>
                <div class="row wrap mt6">
                  {#if s.mods}<span class="chip tiny">{s.mods}</span>{/if}
                  {#if s.laughPerTick > 0}<span class="chip tiny">смех +{formatFloat(s.laughPerTick, 2)}/день</span>{/if}
                </div>
                {#if !s.selected}
                  <button class="btn small {s.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !s.canChoose} title={s.canChoose ? (data.laborStanceId ? `Смена стойкости: ${s.costTreasury} казны и ${s.costLaugh} смеха` : 'Выбрать стойкость (первый выбор бесплатен)') : (s.reason || 'Недоступно')} on:click={() => act('choose_labor', '', s.id)}>
                    {data.laborStanceId ? `Сменить · ${s.costTreasury} казны + ${s.costLaugh} смеха` : 'Выбрать стойкость'}
                  </button>
                  {#if !s.canChoose && s.reason}<div class="tiny muted mt4">{s.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем паровые реестры…</div>
    {/if}
  </div>
</div>

<style>
  .iw { max-height: 92vh; }
  .strike-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.65); background: linear-gradient(120deg, rgba(122, 76, 38, 0.42), rgba(60, 40, 22, 0.45)); color: #ffe9c9; flex-shrink: 0; }
  .strike-banner > :global(svg) { color: #f0b36a; flex-shrink: 0; }
  .strike-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .strike-text b { font-family: var(--font-display); font-size: 13px; }
  .iw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .iw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .iw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .subcard.built { border-color: rgba(94, 211, 155, 0.5); background: linear-gradient(150deg, rgba(94, 211, 155, 0.08), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
</style>
