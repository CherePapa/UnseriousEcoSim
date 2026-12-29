<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Landmark, Sparkles, Swords, Users, Coins, Heart, Shield, ScrollText, Globe2, AlertTriangle, Check, Crown, Store, BookOpen } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'polis';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getAntiquityAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.antiquityAction(kind, target, choice);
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
  <div class="glass modal aw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Landmark size={20} /> Мрамор и форум{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      <div class="aw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ АНТИЧНОСТИ</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inAntiquity && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.hasMedieval}
            <div class="tiny green-text mt4">«Феодальный строй» изучен — Средневековье!</div>
          {:else if data.inAntiquity}
            <div class="tiny green-text mt4">Стадия «Империя» достигнута — путь в Средневековье открыт!</div>
          {:else}
            <div class="tiny muted mt4">Античность ещё впереди: сначала пройдите Бронзовый век и изучите «Античную цивилизацию».</div>
          {/if}
          {#if data.medievalBlocked}
            <div class="tiny gold-text mt4"><AlertTriangle size={11} /> {data.medievalReason}</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков античности`}>
                {#if st.reached}<Check size={11} />{/if} {st.title}
              </span>
            {/each}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ФИЛОСОФСКАЯ ШКОЛА</span><div class="spacer" /><span class="tiny gold-text">{data.schoolTitle || 'не выбрана'}</span></div>
          {#if data.schoolTitle}
            <div class="tiny muted mt4">«{data.schoolMotto}»</div>
            <div class="tiny muted mt4">{data.schoolDesc}</div>
          {:else}
            <div class="tiny muted mt4">Выберите школу на вкладке «Полис»: она даёт постоянные бонусы и усиливает великие посольства.</div>
          {/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt8"><span class="tiny muted">ШЕДЕВРЫ</span><div class="spacer" /><b class="tiny">{data.monumentsBuilt} / {data.monuments.length}</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.monumentsBuilt, data.monuments.length)}%`} /></div>
          {#if data.activeEmbassy}
            <div class="tiny gold-text mt4"><Globe2 size={11} /> Посольство в {data.activeEmbassy.targetName}: {data.activeEmbassy.daysLeft} дн., шанс {data.activeEmbassy.success}%</div>
          {:else}
            <div class="tiny muted mt4">Посольства: успешно {data.embassiesDone}, провалено {data.embassiesFailed}</div>
          {/if}
          <div class="row wrap mt6"><span class="chip tiny">триумфов: {data.triumphs}</span></div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'polis'} on:click={() => (tab = 'polis')}><Landmark size={14} /> Полис</button>
        <button class="tab" class:active={tab === 'monuments'} on:click={() => (tab = 'monuments')}><ScrollText size={14} /> Монументы ({data.monumentsBuilt}/{data.monuments.length})</button>
        <button class="tab" class:active={tab === 'embassies'} on:click={() => (tab = 'embassies')}><Globe2 size={14} /> Посольства{data.activeEmbassy ? ' · в пути' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'polis'}
          {#if !data.inAntiquity}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Landmark size={13} /> Античность ещё впереди</div>
              <div class="tiny muted">Сначала пройдите Бронзовый век до стадии «Первая держава» и изучите «Античную цивилизацию». После этого откроются философские школы, мраморные шедевры, триумфы и великие посольства.</div>
            </div>
          {/if}
          <div class="panel mb10">
            <div class="panel-title"><Landmark size={13} /> Античный полис</div>
            <div class="tiny muted">Стадии Античности растут за очки античности: античные технологии (+5), античные постройки (+2), мраморные шедевры (+8), выбранная школа (+5), триумфы (+5), успешные посольства (+2, до 10), торговые пути (+4, до 4) и античные законы (+4). «Феодальный строй» в живой партии открывается только на стадии «Империя».</div>
            <div class="row wrap mt8">
              <span class="chip tiny">очки античности: {data.progress}</span>
              {#if data.nextThreshold > 0}<span class="chip gold tiny">до следующей стадии: {data.nextThreshold}</span>{/if}
              <span class="chip tiny">триумфов: {data.triumphs}</span>
              <span class="chip tiny">посольств: {data.embassiesDone} / {data.embassiesFailed}</span>
            </div>
          </div>

          <div class="section-title"><BookOpen size={14} /> Философские школы</div>
          <div class="grid2">
            {#each data.schools || [] as s (s.id)}
              <div class="subcard" class:selected={s.selected}>
                <div class="row wrap">
                  <b>{s.title}</b>
                  {#if s.selected}<span class="chip gold tiny"><Check size={11} /> избрана</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{s.motto}»</div>
                <div class="tiny muted mt4">{s.description}</div>
                <div class="row wrap mt6">
                  {#if s.mods}<span class="chip tiny">{s.mods}</span>{/if}
                  {#if s.embassyBonus > 0}<span class="chip tiny">посольства +{s.embassyBonus}%</span>{/if}
                  {#if s.laughPerTick > 0}<span class="chip tiny">смех +{formatFloat(s.laughPerTick, 2)}/день</span>{/if}
                </div>
                {#if !s.selected}
                  <button class="btn small {s.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !s.canChoose} title={s.canChoose ? (data.schoolId ? `Смена школы: ${s.costTreasury} казны и ${s.costLaugh} смеха` : 'Выбрать школу навсегда (первый выбор бесплатен)') : (s.reason || 'Недоступно')} on:click={() => act('choose_school', '', s.id)}>
                    {data.schoolId ? `Сменить · ${s.costTreasury} казны + ${s.costLaugh} смеха` : 'Выбрать школу'}
                  </button>
                  {#if !s.canChoose && s.reason}<div class="tiny muted mt4">{s.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>

          <div class="section-title mt12"><Crown size={14} /> Триумфы</div>
          <div class="panel">
            <div class="row wrap">
              <b>Триумфов проведено: {data.triumphs}</b>
              <span class="chip gold tiny">+8 очков античности</span>
              <span class="chip tiny">+8 смеха</span>
              <span class="chip tiny">+1 легитимности и престижа</span>
            </div>
            <div class="tiny muted mt4">Триумф требует хотя бы один боеспособный полк и стоит {data.triumphCostText}; кулдаун 30 дней.</div>
            <div class="row wrap mt8">
              <button class="btn small gold" disabled={busy || !data.canTriumph} title={data.canTriumph ? 'Устроить триумф в честь армии' : (data.triumphReason || 'Недоступно')} on:click={() => act('hold_triumph', '', '')}><Crown size={13} /> Устроить триумф · {data.triumphCostText}</button>
              {#if data.triumphCooldown > 0}<span class="tiny muted">следующий триумф через {data.triumphCooldown} дн.</span>{/if}
            </div>
            {#if !data.canTriumph && data.triumphReason && data.triumphCooldown === 0}<div class="tiny muted mt4">{data.triumphReason}</div>{/if}
          </div>
        {:else if tab === 'monuments'}
          <div class="panel mb10">
            <div class="panel-title"><ScrollText size={13} /> Мраморные шедевры</div>
            <div class="tiny muted">Закажите шедевр, чтобы получить постоянный бонус, +10 очков античности, смех и (некоторым) легитимность, престиж и лояльность сословий. Технология «Гражданская архитектура» снижает цену на 15%.</div>
          </div>
          <div class="grid2">
            {#each data.monuments || [] as m (m.id)}
              <div class="subcard" class:inscribed={m.built}>
                <div class="row wrap">
                  <b>{m.title}</b>
                  {#if m.built}<span class="chip green tiny"><Check size={11} /> создан</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{m.motto}»</div>
                <div class="tiny muted mt4">{m.description}</div>
                <div class="tiny muted mt6">{m.mods}{#if m.laugh > 0} · смех +{formatFloat(m.laugh, 0)}{/if}{#if m.legitimacy} · легитимность +{m.legitimacy}{/if}{#if m.prestige} · престиж +{m.prestige}{/if}</div>
                <div class="tiny muted mt4">Цена: {m.costText}</div>
                {#if !m.built}
                  <button class="btn small {m.canCommission ? 'primary' : 'ghost'} mt8" disabled={busy || !m.canCommission} title={m.canCommission ? 'Создать мраморный шедевр' : (m.reason || 'Недоступно')} on:click={() => act('commission_monument', '', m.id)}><ScrollText size={13} /> Создать шедевр</button>
                  {#if !m.canCommission && m.reason}<div class="tiny muted mt4">{m.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          {#if data.activeEmbassy}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Globe2 size={13} /> Великое посольство в страну {data.activeEmbassy.targetName}</div>
              <div class="row"><span class="small muted">Осталось дней</span><div class="spacer" /><b>{data.activeEmbassy.daysLeft}</b></div>
              <div class="row mt4"><span class="small muted">Шанс успеха</span><div class="spacer" /><b class="small gold-text">{data.activeEmbassy.success}%</b></div>
              <div class="bar gold mt4"><i style={`width:${data.activeEmbassy.success}%`} /></div>
              <div class="tiny muted mt4">Успех: отношение +12, +10 очков античности, +6 смеха и +2 престижа дома. Провал: +2 очка античности и +1 смеха.</div>
            </div>
          {:else}
            <div class="panel mb10">
              <div class="panel-title"><Globe2 size={13} /> Великие посольства</div>
              <div class="tiny muted">Снаряжение посольства: {data.embassyCostText}. В пути {data.embassyDays} дн. («Республиканское право» ускоряет на 2 дня). Шанс успеха = 50 + отношение/5 + 8% за союз + 5% за торговый договор + 8% за «Риторику» + бонус школы + 1% за каждый мраморный шедевр (15–95%).</div>
            </div>
          {/if}
          <div class="heir-list">
            {#each data.targets || [] as t (t.id)}
              <div class="subcard">
                <div class="row wrap">
                  <b>{t.name}</b>
                  <span class="chip tiny" class:gold-text={t.relation >= 20} class:danger-text={t.relation <= -30}>отношение {t.relation >= 0 ? '+' : ''}{t.relation}</span>
                  {#if t.ally}<span class="chip green tiny"><Heart size={11} /> союзник</span>{/if}
                  {#if t.trade}<span class="chip teal tiny"><Store size={11} /> торговля</span>{/if}
                </div>
                <div class="row wrap mt6">
                  <span class="chip tiny">шанс успеха {t.success}%</span>
                </div>
                <button class="btn small {t.canSend ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canSend} title={t.canSend ? `Отправить великое посольство в страну ${t.name}` : (t.reason || 'Недоступно')} on:click={() => act('send_embassy', t.id, '')}><Globe2 size={13} /> Отправить посольство</button>
                {#if !t.canSend && t.reason}<div class="tiny muted mt4">{t.reason}</div>{/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем античные свитки…</div>
    {/if}
  </div>
</div>

<style>
  .aw { max-height: 92vh; }
  .aw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .aw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .aw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .heir-list { display: flex; flex-direction: column; gap: 9px; }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .subcard.inscribed { border-color: rgba(94, 211, 155, 0.5); background: linear-gradient(150deg, rgba(94, 211, 155, 0.08), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
</style>
