<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Castle, Sparkles, Swords, Coins, Heart, Shield, ScrollText, Globe2, AlertTriangle, Check, Crown, Store, BookOpen, Biohazard } from 'lucide-svelte';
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
      data = await api.getMedievalAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.medievalAction(kind, target, choice);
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
  <div class="glass modal mw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Castle size={20} /> Крест, замок и чума{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      {#if data.plagueActive}
        <div class="plague-banner">
          <Biohazard size={20} />
          <div class="plague-text">
            <b>ЧЁРНАЯ СМЕРТЬ (Гусиная чума): день {data.plagueDays} из {data.plagueDuration}</b>
            <span class="tiny">Умирает −{formatFloat(data.plagueRate, 2)}% населения в день · умерло {formatNumber(data.plagueDeaths)} · лазарет {data.hasLazaret ? 'есть' : 'нет'}{#if data.plagueQuarantine > 0} · карантин ещё {data.plagueQuarantine} дн.{/if}</span>
          </div>
          <div class="spacer" />
          {#if data.canQuarantine}
            <button class="btn small gold" disabled={busy} title={`Закрыть ворота: смертность вдвое ниже ${data.quarantineDays} дней`} on:click={() => act('quarantine', '', '')}><Shield size={13} /> Ввести карантин · {data.quarantineCost} казны</button>
          {:else if data.plagueQuarantined}
            <span class="chip green tiny"><Check size={11} /> карантин уже введён</span>
          {:else if data.quarantineReason}
            <span class="tiny muted">{data.quarantineReason}</span>
          {/if}
        </div>
      {/if}

      <div class="mw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ СРЕДНЕВЕКОВЬЯ</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inMedieval && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.hasEarlyModern}
            <div class="tiny green-text mt4">«Книгопечатание» изучено — Раннее Новое время!</div>
          {:else if data.inMedieval}
            <div class="tiny green-text mt4">Стадия «Позднее Средневековье» достигнута — путь в Раннее Новое время открыт!</div>
          {:else}
            <div class="tiny muted mt4">Средневековье ещё впереди: сначала пройдите Античность до стадии «Империя» и изучите «Феодальный строй».</div>
          {/if}
          {#if data.earlyModernBlocked}
            <div class="tiny gold-text mt4"><AlertTriangle size={11} /> {data.earlyModernReason}</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков Средневековья`}>
                {#if st.reached}<Check size={11} />{/if} {st.title}
              </span>
            {/each}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ПУТЬ КОРОНЫ</span><div class="spacer" /><span class="tiny gold-text">{data.pathTitle || 'не выбран'}</span></div>
          {#if data.pathTitle}
            <div class="tiny muted mt4">«{data.pathMotto}»</div>
            <div class="tiny muted mt4">{data.pathDesc}</div>
          {:else}
            <div class="tiny muted mt4">Выберите путь на вкладке «Держава»: он даёт постоянные бонусы, усиливает турниры или ярмарки.</div>
          {/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt8"><span class="tiny muted">ТВЕРДЫНИ</span><div class="spacer" /><b class="tiny">{data.keepsBuilt} / {data.keeps.length}</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.keepsBuilt, data.keeps.length)}%`} /></div>
          {#if data.activeFair}
            <div class="tiny gold-text mt4"><Store size={11} /> Ярмарка в {data.activeFair.targetName}: {data.activeFair.daysLeft} дн., шанс {data.activeFair.success}%</div>
          {:else}
            <div class="tiny muted mt4">Ярмарки: успешно {data.fairsDone}, провалено {data.fairsFailed}</div>
          {/if}
          <div class="row wrap mt6">
            <span class="chip tiny">турниров: {data.tournaments}</span>
            {#if data.plagueSurvived > 0}<span class="chip tiny">пережито эпидемий: {data.plagueSurvived}</span>{/if}
          </div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'realm'} on:click={() => (tab = 'realm')}><Castle size={14} /> Держава</button>
        <button class="tab" class:active={tab === 'keeps'} on:click={() => (tab = 'keeps')}><ScrollText size={14} /> Твердыни ({data.keepsBuilt}/{data.keeps.length})</button>
        <button class="tab" class:active={tab === 'fairs'} on:click={() => (tab = 'fairs')}><Store size={14} /> Ярмарки{data.activeFair ? ' · в пути' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'realm'}
          {#if !data.inMedieval}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Castle size={13} /> Средневековье ещё впереди</div>
              <div class="tiny muted">Сначала пройдите Античность до стадии «Империя» и изучите «Феодальный строй». После этого откроются путь короны, твердыни, королевские турниры, великие ярмарки и (на поздней стадии) Чёрная смерть.</div>
            </div>
          {/if}
          <div class="panel mb10">
            <div class="panel-title"><Castle size={13} /> Крест, замок и чума</div>
            <div class="tiny muted">Стадии Средневековья растут за очки Средневековья: средневековые технологии (+5), твердыни (+8), выбранный путь (+5), турниры (+5), успешные ярмарки (+2, до 10), торговые пути (+4, до 4), средневековые законы (+4) и пережитая чума (+6). «Книгопечатание» в живой партии открывается только на стадии «Позднее Средневековье».</div>
            <div class="row wrap mt8">
              <span class="chip tiny">очки Средневековья: {data.progress}</span>
              {#if data.nextThreshold > 0}<span class="chip gold tiny">до следующей стадии: {data.nextThreshold}</span>{/if}
              <span class="chip tiny">турниров: {data.tournaments}</span>
              <span class="chip tiny">ярмарок: {data.fairsDone} / {data.fairsFailed}</span>
              {#if data.plagueActive}<span class="chip danger tiny">чума: {data.plagueDays}/{data.plagueDuration} дн.</span>{/if}
            </div>
          </div>

          <div class="section-title"><Crown size={14} /> Пути короны</div>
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
                  {#if p.tournamentBonus > 0}<span class="chip tiny">турниры: +{p.tournamentBonus} смеха</span>{/if}
                  {#if p.fairBonus > 0}<span class="chip tiny">ярмарки +{p.fairBonus}%</span>{/if}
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

          <div class="section-title mt12"><Swords size={14} /> Королевские турниры</div>
          <div class="panel">
            <div class="row wrap">
              <b>Турниров проведено: {data.tournaments}</b>
              <span class="chip gold tiny">+8 очков Средневековья</span>
              <span class="chip tiny">+8 смеха (и больше с путём «Рыцарский орден»)</span>
              <span class="chip tiny">+1 легитимности и престижа</span>
            </div>
            <div class="tiny muted mt4">Турнир требует хотя бы один боеспособный полк и стоит {data.tournamentCostText}; кулдаун 30 дней. «Геральдика» добавляет +2 смеха.</div>
            <div class="row wrap mt8">
              <button class="btn small gold" disabled={busy || !data.canTournament} title={data.canTournament ? 'Устроить турнир в честь армии' : (data.tournamentReason || 'Недоступно')} on:click={() => act('hold_tournament', '', '')}><Crown size={13} /> Устроить турнир · {data.tournamentCostText}</button>
              {#if data.tournamentCooldown > 0}<span class="tiny muted">следующий турнир через {data.tournamentCooldown} дн.</span>{/if}
            </div>
            {#if !data.canTournament && data.tournamentReason && data.tournamentCooldown === 0}<div class="tiny muted mt4">{data.tournamentReason}</div>{/if}
          </div>

          <div class="section-title mt12"><Biohazard size={14} /> Чёрная смерть и карантин</div>
          <div class="panel" class:plague-panel={data.plagueActive}>
            {#if data.plagueActive}
              <div class="row wrap">
                <b class="danger-text">Эпидемия идёт: день {data.plagueDays} из {data.plagueDuration}</b>
                <span class="chip tiny">смертность −{formatFloat(data.plagueRate, 2)}%/день</span>
                <span class="chip tiny">умерло: {formatNumber(data.plagueDeaths)}</span>
                <span class="chip tiny" class:green-text={data.hasLazaret}>чумной лазарет: {data.hasLazaret ? 'есть' : 'нет'}</span>
                {#if data.plagueQuarantine > 0}<span class="chip green tiny">карантин ещё {data.plagueQuarantine} дн.</span>{/if}
              </div>
              <div class="tiny muted mt4">Чума приходит на стадии «Позднее Средневековье» и длится {data.plagueDuration} дней. Смертность снижают чумной лазарет (×0,6), путь «Монастырский орден» (×0,85), технология «Нищенствующие ордены» (×0,9) и карантин (×0,5 на {data.quarantineDays} дней). Пережитая эпидемия даёт +6 очков Средневековья.</div>
              <div class="row wrap mt8">
                <button class="btn small {data.canQuarantine ? 'gold' : 'ghost'}" disabled={busy || !data.canQuarantine} title={data.canQuarantine ? 'Закрыть городские ворота' : (data.quarantineReason || 'Недоступно')} on:click={() => act('quarantine', '', '')}><Shield size={13} /> Ввести карантин · {data.quarantineCost} казны</button>
                {#if !data.canQuarantine && data.quarantineReason}<span class="tiny muted">{data.quarantineReason}</span>{/if}
              </div>
            {:else if data.plagueSeen}
              <div class="row wrap">
                <b class="green-text">Чёрная смерть пережита</b>
                <span class="chip tiny">выживших эпидемий: {data.plagueSurvived ?? 0}</span>
                <span class="chip tiny">всего умерло: {formatNumber(data.plagueDeaths)}</span>
              </div>
              <div class="tiny muted mt4">Чума отступила, гуси сняли траур и вернулись к турнирам. В эту эпоху эпидемия больше не вернётся.</div>
            {:else}
              <div class="tiny muted">Чёрная смерть ещё не приходила. Она постучится на стадии «Позднее Средневековье» — готовьте лазарет, казну на карантин и крепкие нервы.</div>
            {/if}
          </div>
        {:else if tab === 'keeps'}
          <div class="panel mb10">
            <div class="panel-title"><ScrollText size={13} /> Твердыни Средневековья</div>
            <div class="tiny muted">Возведите твердыню, чтобы получить постоянный бонус, +10 очков Средневековья, смех и (некоторым) легитимность, престиж и лояльность сословий. Технология «Готическая архитектура» снижает цену на 15%. Чумной лазарет снижает смертность от Чёрной смерти на 40%.</div>
          </div>
          <div class="grid2">
            {#each data.keeps || [] as k (k.id)}
              <div class="subcard" class:inscribed={k.built}>
                <div class="row wrap">
                  <b>{k.title}</b>
                  {#if k.built}<span class="chip green tiny"><Check size={11} /> возведена</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{k.motto}»</div>
                <div class="tiny muted mt4">{k.description}</div>
                <div class="tiny muted mt6">{k.mods}{#if k.laugh > 0} · смех +{formatFloat(k.laugh, 0)}{/if}{#if k.legitimacy} · легитимность +{k.legitimacy}{/if}{#if k.prestige} · престиж +{k.prestige}{/if}</div>
                <div class="tiny muted mt4">Цена: {k.costText}</div>
                {#if !k.built}
                  <button class="btn small {k.canCommission ? 'primary' : 'ghost'} mt8" disabled={busy || !k.canCommission} title={k.canCommission ? 'Возвести твердыню' : (k.reason || 'Недоступно')} on:click={() => act('commission_keep', '', k.id)}><Castle size={13} /> Возвести твердыню</button>
                  {#if !k.canCommission && k.reason}<div class="tiny muted mt4">{k.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          {#if data.activeFair}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Store size={13} /> Великая ярмарка в стране {data.activeFair.targetName}</div>
              <div class="row"><span class="small muted">Осталось дней</span><div class="spacer" /><b>{data.activeFair.daysLeft}</b></div>
              <div class="row mt4"><span class="small muted">Шанс успеха</span><div class="spacer" /><b class="small gold-text">{data.activeFair.success}%</b></div>
              <div class="bar gold mt4"><i style={`width:${data.activeFair.success}%`} /></div>
              <div class="tiny muted mt4">Успех: отношение +12, +10 очков Средневековья, +6 смеха, выручка +50 казны и +2 престижа дома. Провал: +2 очка Средневековья и +1 смеха.</div>
            </div>
          {:else}
            <div class="panel mb10">
              <div class="panel-title"><Store size={13} /> Великие ярмарки</div>
              <div class="tiny muted">Снаряжение ярмарки: {data.fairCostText}. В пути {data.fairDays} дн. («Цеховой устав» ускоряет на 2 дня и даёт +8% к успеху). Шанс успеха = 50 + отношение/5 + 8% за союз + 5% за торговый договор + бонус пути + 1% за каждую твердыню (15–95%).</div>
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
                <button class="btn small {t.canSend ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canSend} title={t.canSend ? `Снарядить ярмарку в страну ${t.name}` : (t.reason || 'Недоступно')} on:click={() => act('start_fair', t.id, '')}><Store size={13} /> Снарядить ярмарку</button>
                {#if !t.canSend && t.reason}<div class="tiny muted mt4">{t.reason}</div>{/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем средневековые хроники…</div>
    {/if}
  </div>
</div>

<style>
  .mw { max-height: 92vh; }
  .plague-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(227, 106, 106, 0.65); background: linear-gradient(120deg, rgba(122, 40, 38, 0.42), rgba(60, 22, 30, 0.45)); color: #ffe3da; flex-shrink: 0; }
  .plague-banner > :global(svg) { color: #f08a7a; flex-shrink: 0; }
  .plague-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .plague-text b { font-family: var(--font-display); font-size: 13px; }
  .plague-panel { border-color: rgba(227, 106, 106, 0.5); background: linear-gradient(150deg, rgba(122, 40, 38, 0.12), rgba(15, 24, 38, 0.5)); }
  .mw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .mw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .mw .modal-body { padding: 12px 18px 16px; }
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
