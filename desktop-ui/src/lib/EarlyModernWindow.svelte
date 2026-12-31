<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Compass, Sparkles, Swords, Coins, Heart, Shield, ScrollText, Globe2, AlertTriangle, Check, Crown, Store, BookOpen, Flame, Landmark, Users } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'realm';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getEarlyModernAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.earlyModernAction(kind, target, choice);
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
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal emw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Compass size={20} /> Порох и типографии{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      {#if data.heresyUnrest}
        <div class="heresy-banner">
          <Flame size={20} />
          <div class="plague-text">
            <b>РЕЛИГИОЗНЫЕ ВОЛНЕНИЯ: ересь {formatFloat(data.heresy, 0)}%</b>
            <span class="tiny">Духовенство и крестьяне ропщут каждые 30 дней. Выберите стойкость к ереси на вкладке «Вера и ересь» или возглавьте Реформацию.</span>
          </div>
          <div class="spacer" />
          <button class="btn small gold" on:click={() => (tab = 'heresy')}><Flame size={13} /> К вере и ереси</button>
        </div>
      {/if}

      <div class="emw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ РАННЕГО НОВОГО ВРЕМЕНИ</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inEarlyModern && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.hasIndustrial}
            <div class="tiny green-text mt4">«Паровой двигатель» изучен — Индустриальная эра!</div>
          {:else if data.inEarlyModern}
            <div class="tiny green-text mt4">Стадия «Просвещённый век» достигнута — путь в Индустриальную эру открыт!</div>
          {:else}
            <div class="tiny muted mt4">Раннее Новое время ещё впереди: сначала пройдите Средневековье до стадии «Позднее Средневековье» и изучите «Книгопечатание».</div>
          {/if}
          {#if data.industrialBlocked}
            <div class="tiny gold-text mt4"><AlertTriangle size={11} /> {data.industrialReason}</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков Раннего Нового времени`}>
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
            <div class="tiny muted mt4">Выберите путь на вкладке «Держава»: он даёт постоянные бонусы, влияет на займы и экспедиции.</div>
          {/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt8"><span class="tiny muted">ИНСТИТУТЫ</span><div class="spacer" /><b class="tiny">{data.institutionsBuilt} / {data.institutions.length}</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.institutionsBuilt, data.institutions.length)}%`} /></div>
          {#if data.activeExpedition}
            <div class="tiny gold-text mt4"><Globe2 size={11} /> Экспедиция: {data.activeExpedition.daysLeft} дн., шанс {data.activeExpedition.success}%</div>
          {:else}
            <div class="tiny muted mt4">Экспедиции: успешно {data.expeditionsDone}, провалено {data.expeditionsFailed}</div>
          {/if}
          <div class="row wrap mt6">
            <span class="chip tiny" class:danger-text={data.heresy >= 60}>ересь {formatFloat(data.heresy, 0)}%</span>
            <span class="chip tiny">займов: {data.loans}</span>
          </div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'realm'} on:click={() => (tab = 'realm')}><Compass size={14} /> Держава</button>
        <button class="tab" class:active={tab === 'institutions'} on:click={() => (tab = 'institutions')}><Landmark size={14} /> Институты ({data.institutionsBuilt}/{data.institutions.length})</button>
        <button class="tab" class:active={tab === 'heresy'} on:click={() => (tab = 'heresy')}><Flame size={14} /> Вера и ересь{data.heresyUnrest ? ' · волнения' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'realm'}
          {#if !data.inEarlyModern}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Compass size={13} /> Раннее Новое время ещё впереди</div>
              <div class="tiny muted">Сначала пройдите Средневековье до стадии «Позднее Средневековье» и изучите «Книгопечатание». После этого откроются путь развития, институты, королевские займы, колониальные экспедиции и Реформация.</div>
            </div>
          {/if}
          <div class="panel mb10">
            <div class="panel-title"><Compass size={13} /> Порох и типографии</div>
            <div class="tiny muted">Стадии Раннего Нового времени растут за очки: технологии эпохи (+5), институты (+8), путь развития (+5), займы (+2, до 10), экспедиции (+2, до 10), стойкость к ереси (+5), торговые пути (+4, до 4) и законы эпохи (+4). «Паровой двигатель» в живой партии открывается только на стадии «Просвещённый век».</div>
            <div class="row wrap mt8">
              <span class="chip tiny">очков: {data.progress}</span>
              {#if data.nextThreshold > 0}<span class="chip gold tiny">до следующей стадии: {data.nextThreshold}</span>{/if}
              <span class="chip tiny">институтов: {data.institutionsBuilt}</span>
              <span class="chip tiny">экспедиций: {data.expeditionsDone} / {data.expeditionsFailed}</span>
              <span class="chip tiny">ересь: {formatFloat(data.heresy, 0)}%</span>
            </div>
          </div>

          <div class="section-title"><Crown size={14} /> Пути развития</div>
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
                  {#if p.loanBonus > 0}<span class="chip tiny">заём +{p.loanBonus} казны</span>{/if}
                  {#if p.expeditionBonus > 0}<span class="chip tiny">экспедиции +{p.expeditionBonus}%</span>{/if}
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

          <div class="section-title mt12"><Coins size={14} /> Королевский заём</div>
          <div class="panel">
            <div class="row wrap">
              <b>Займов взято: {data.loans}</b>
              <span class="chip gold tiny">казна +{formatNumber(data.loanAmount)}</span>
              <span class="chip tiny">+6 очков Раннего Нового времени</span>
              <span class="chip danger tiny">{data.loanLoyalty}</span>
            </div>
            <div class="tiny muted mt4">Королевский заём даёт казну сразу, но бьёт по лояльности горожан и крестьян. Кулдаун {data.loanCooldownDays} дней. «Королевский абсолютизм» добавляет +40 казны.</div>
            <div class="row wrap mt8">
              <button class="btn small gold" disabled={busy || !data.canLoan} title={data.canLoan ? 'Взять королевский заём' : (data.loanReason || 'Недоступно')} on:click={() => act('take_loan', '', '')}><Coins size={13} /> Взять заём · +{formatNumber(data.loanAmount)}</button>
              {#if data.loanCooldown > 0}<span class="tiny muted">следующий заём через {data.loanCooldown} дн.</span>{/if}
            </div>
            {#if !data.canLoan && data.loanReason && data.loanCooldown === 0}<div class="tiny muted mt4">{data.loanReason}</div>{/if}
          </div>

          <div class="section-title mt12"><Globe2 size={14} /> Колониальные экспедиции</div>
          <div class="panel">
            {#if data.activeExpedition}
              <div class="row wrap">
                <b>Экспедиция в пути</b>
                <span class="chip tiny">осталось {data.activeExpedition.daysLeft} дн.</span>
                <span class="chip gold tiny">шанс успеха {data.activeExpedition.success}%</span>
              </div>
              <div class="bar gold mt4"><i style={`width:${data.activeExpedition.success}%`} /></div>
              <div class="tiny muted mt4">Успех: заморские товары (чай +25, соль +25), казна +160, +10 очков Раннего Нового времени, +6 смеха и +2 престижа дома. Провал: +2 очка и +1 смеха.</div>
            {:else}
              <div class="row wrap">
                <b>Экспедиций успешно: {data.expeditionsDone} · провалено: {data.expeditionsFailed}</b>
                <span class="chip gold tiny">шанс успеха {data.expeditionSuccess}%</span>
                <span class="chip tiny">в пути {data.expeditionDays} дн.</span>
              </div>
              <div class="tiny muted mt4">Снаряжение: {data.expeditionCostText}. Шанс успеха = 50 + бонус пути + 8% за «Акционерные компании» + 8% за «Картографию» + 5% за выход к морю + 1% за каждый институт (15–95%). «Картография» сокращает путь на 2 дня.</div>
            {/if}
            <div class="row wrap mt8">
              <button class="btn small {data.canExpedition ? 'primary' : 'ghost'}" disabled={busy || !data.canExpedition} title={data.canExpedition ? 'Снарядить колониальную экспедицию' : (data.expeditionReason || 'Недоступно')} on:click={() => act('start_expedition', '', '')}><Globe2 size={13} /> Снарядить экспедицию · {data.expeditionCostText}</button>
              {#if !data.canExpedition && data.expeditionReason && !data.activeExpedition}<span class="tiny muted">{data.expeditionReason}</span>{/if}
            </div>
          </div>
        {:else if tab === 'institutions'}
          <div class="panel mb10">
            <div class="panel-title"><Landmark size={13} /> Институты Раннего Нового времени</div>
            <div class="tiny muted">Учредите институт, чтобы получить постоянный бонус, +10 очков Раннего Нового времени, смех и (некоторым) легитимность, престиж и лояльность сословий. Технология «Научный метод» снижает цену на 15%.</div>
          </div>
          <div class="grid2">
            {#each data.institutions || [] as k (k.id)}
              <div class="subcard" class:inscribed={k.built}>
                <div class="row wrap">
                  <b>{k.title}</b>
                  {#if k.built}<span class="chip green tiny"><Check size={11} /> учреждён</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{k.motto}»</div>
                <div class="tiny muted mt4">{k.description}</div>
                <div class="tiny muted mt6">{k.mods}{#if k.laugh > 0} · смех +{formatFloat(k.laugh, 0)}{/if}{#if k.legitimacy} · легитимность +{k.legitimacy}{/if}{#if k.prestige} · престиж +{k.prestige}{/if}</div>
                <div class="tiny muted mt4">Цена: {k.costText}</div>
                {#if !k.built}
                  <button class="btn small {k.canCommission ? 'primary' : 'ghost'} mt8" disabled={busy || !k.canCommission} title={k.canCommission ? 'Учредить институт' : (k.reason || 'Недоступно')} on:click={() => act('commission_institution', '', k.id)}><Landmark size={13} /> Учредить институт</button>
                  {#if !k.canCommission && k.reason}<div class="tiny muted mt4">{k.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="panel mb10" class:gold-panel={data.heresy >= 60}>
            <div class="panel-title"><Flame size={13} /> Реформация и ересь</div>
            <div class="row mt6"><span class="small muted">Ересь в стране</span><div class="spacer" /><b class:danger-text={data.heresy >= 60}>{formatFloat(data.heresy, 1)}%</b></div>
            <div class="bar mt4" class:danger={data.heresy >= 60} class:gold={data.heresy < 60}><i style={`width:${pct(data.heresy)}%`} /></div>
            <div class="tiny muted mt4">
              Ересь растёт на 0,25% в день: медленнее с путём «Реформация» (×0,6) и «Своей церковью» (×0,5), быстрее при веротерпимости (×1,15), почти замирает при «Костре инквизиции» (×0,35). Законы «Веротерпимость» и «Эдикт о веротерпимости» ускоряют рост ереси (×1,15), «Государственная церковь», «Имперский культ» и «Монастырский устав» замедляют (×0,85 и ×0,9). При ереси 60%+ и без веротерпимости или своей церкви каждые 30 дней случаются религиозные волнения (−3 к духовенству, −2 к крестьянам, но +2 смеха).
            </div>
            <div class="row wrap mt8">
              <span class="chip tiny">текущая стойкость: {data.heresyStanceTitle || 'не выбрана'}</span>
              <span class="chip tiny">смена стойкости: {data.heresyChangeCost} казны + {data.heresyChangeLaugh} смеха</span>
            </div>
          </div>
          <div class="section-title"><Flame size={14} /> Стойкость к ереси</div>
          <div class="grid2">
            {#each data.heresyStances || [] as s (s.id)}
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
                  <button class="btn small {s.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !s.canChoose} title={s.canChoose ? (data.heresyStanceId ? `Смена стойкости: ${s.costTreasury} казны и ${s.costLaugh} смеха` : 'Выбрать стойкость (первый выбор бесплатен)') : (s.reason || 'Недоступно')} on:click={() => act('choose_heresy', '', s.id)}>
                    {data.heresyStanceId ? `Сменить · ${s.costTreasury} казны + ${s.costLaugh} смеха` : 'Выбрать стойкость'}
                  </button>
                  {#if !s.canChoose && s.reason}<div class="tiny muted mt4">{s.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем пороховые реестры…</div>
    {/if}
  </div>
</div>

<style>
  .emw { max-height: 92vh; }
  .heresy-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.65); background: linear-gradient(120deg, rgba(122, 76, 38, 0.42), rgba(60, 40, 22, 0.45)); color: #ffe9c9; flex-shrink: 0; }
  .heresy-banner > :global(svg) { color: #f0b36a; flex-shrink: 0; }
  .plague-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .plague-text b { font-family: var(--font-display); font-size: 13px; }
  .emw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .emw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .emw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .subcard.inscribed { border-color: rgba(94, 211, 155, 0.5); background: linear-gradient(150deg, rgba(94, 211, 155, 0.08), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
</style>
