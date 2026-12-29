<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Hammer, Sparkles, Swords, Users, Coins, Heart, Shield, ScrollText, Globe2, AlertTriangle, Check, Landmark, Crown, Store } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'kingdom';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getBronzeAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.bronzeAction(kind, target, choice);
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
  function barClass(v: number, good = 65, bad = 35) { return v >= good ? 'green' : v <= bad ? 'danger' : 'gold'; }
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal bw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Hammer size={20} /> Бронза и клинопись{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      <div class="bw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ БРОНЗОВОГО ВЕКА</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inBronzeAge && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.hasAntiquity}
            <div class="tiny green-text mt4">«Античная цивилизация» изучена — Античность!</div>
          {:else if data.inBronzeAge}
            <div class="tiny green-text mt4">Стадия «Первая держава» достигнута — путь к Античности открыт!</div>
          {:else}
            <div class="tiny muted mt4">Бронзовый век ещё впереди: сначала нужно пройти Каменный век и изучить «Бронзовую обработку».</div>
          {/if}
          {#if data.antiquityBlocked}
            <div class="tiny gold-text mt4"><AlertTriangle size={11} /> {data.antiquityReason}</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков бронзы`}>
                {#if st.reached}<Check size={11} />{/if} {st.title}
              </span>
            {/each}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ГЛАВНЫЙ ПИСЕЦ</span><div class="spacer" /><b class="tiny">{data.scribe?.name || '—'}</b></div>
          {#if data.scribe}
            <div class="tiny gold-text mt4">{data.scribe.traitTitle}</div>
            <div class="tiny muted mt4">{data.scribe.traitDesc}</div>
          {:else}
            <div class="tiny muted mt4">Писец появится, когда страна вступит в Бронзовый век.</div>
          {/if}
          <div class="row mt8"><span class="tiny muted">ТАБЛИЧКИ</span><div class="spacer" /><b class="tiny">{data.tabletsInscribed} / {data.tablets.length}</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.tabletsInscribed, data.tablets.length)}%`} /></div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="row mt8"><span class="tiny muted">КОЛЕСНИЦЫ</span><div class="spacer" /><b class="tiny">{data.chariots} / {data.chariotCap}</b></div>
          <div class="bar mt4"><i style={`width:${pct(data.chariots, data.chariotCap)}%`} /></div>
          {#if data.activeCaravan}
            <div class="tiny gold-text mt4"><Store size={11} /> Караван в {data.activeCaravan.targetName}: {data.activeCaravan.daysLeft} дн., шанс {data.activeCaravan.success}%</div>
          {:else}
            <div class="tiny muted mt4">Караваны: успешно {data.caravansDone}, провалено {data.caravansFailed}</div>
          {/if}
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'kingdom'} on:click={() => (tab = 'kingdom')}><Crown size={14} /> Царство</button>
        <button class="tab" class:active={tab === 'tablets'} on:click={() => (tab = 'tablets')}><ScrollText size={14} /> Клинопись ({data.tabletsInscribed}/{data.tablets.length})</button>
        <button class="tab" class:active={tab === 'caravans'} on:click={() => (tab = 'caravans')}><Store size={14} /> Караваны{data.activeCaravan ? ' · в пути' : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'kingdom'}
          {#if !data.inBronzeAge}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Hammer size={13} /> Бронзовый век ещё впереди</div>
              <div class="tiny muted">Сначала пройдите стадии Каменного века до «Вождества» и изучите «Бронзовую обработку». После этого откроются писец, клинописные таблички, колесницы и караваны.</div>
            </div>
          {/if}
          <div class="panel mb10">
            <div class="panel-title"><Crown size={13} /> Царство бронзы</div>
            <div class="tiny muted">Стадии Бронзового века растут за очки бронзы: бронзовые технологии (+5), бронзовые постройки (+2), таблички (+8), колесницы (+6), успешные караваны (+2, до 10), торговые пути (+4, до 4) и бронзовые законы (+4). «Античная цивилизация» в живой партии открывается только на стадии «Первая держава».</div>
            <div class="row wrap mt8">
              <span class="chip tiny">очки бронзы: {data.progress}</span>
              {#if data.nextThreshold > 0}<span class="chip gold tiny">до следующей стадии: {data.nextThreshold}</span>{/if}
              <span class="chip tiny">смотров колесниц: {data.parades}</span>
              <span class="chip tiny">караванов: {data.caravansDone} / {data.caravansFailed}</span>
            </div>
          </div>

          <div class="section-title"><Swords size={14} /> Колесницы</div>
          <div class="panel mb10">
            <div class="row wrap">
              <b>{data.chariots} из {data.chariotCap} колесниц</b>
              <span class="chip gold tiny">+4% к войску за каждую</span>
              <span class="chip tiny">+6 очков бронзы за постройку</span>
            </div>
            <div class="tiny muted mt4">Постройка колесницы: {data.chariotCostText}. Нужна технология «Колесо»; «Колесничное дело» поднимает предел до 8.</div>
            <div class="row wrap mt8">
              <button class="btn small {data.canBuildChariot ? 'primary' : 'ghost'}" disabled={busy || !data.canBuildChariot} title={data.canBuildChariot ? 'Построить колесницу' : (data.buildChariotReason || 'Недоступно')} on:click={() => act('build_chariot', '', '')}><Hammer size={13} /> Построить колесницу</button>
              <button class="btn small gold" disabled={busy || !data.canParade} title={data.canParade ? 'Смотр колесниц: +8 очков бронзы, +6 смеха, +1 легитимности и престижа' : (data.paradeReason || 'Недоступно')} on:click={() => act('chariot_parade', '', '')}><Crown size={13} /> Смотр колесниц · {data.paradeCostText}</button>
              {#if data.chariotCooldown > 0}<span class="tiny muted">следующий смотр через {data.chariotCooldown} дн.</span>{/if}
            </div>
            {#if !data.canBuildChariot && data.buildChariotReason}<div class="tiny muted mt4">{data.buildChariotReason}</div>{/if}
            {#if !data.canParade && data.paradeReason && data.chariotCooldown === 0}<div class="tiny muted mt4">{data.paradeReason}</div>{/if}
          </div>

          <div class="tiny muted">Подсказка: таблички и караваны — на соседних вкладках. Бронзовые законы («Кодекс гуся», «Царская дорога», «Колесничная повинность», «Дом табличек») доступны в окне «Законы».</div>
        {:else if tab === 'tablets'}
          <div class="panel mb10">
            <div class="panel-title"><ScrollText size={13} /> Клинописные таблички</div>
            <div class="tiny muted">Впишите табличку, чтобы получить постоянный бонус. Цена зависит от писца («Счётчик» даёт −10%) и технологии «Клинопись» (−15%). Каждая табличка даёт +10 очков бронзы, смех и бонусы; некоторые — легитимность, престиж и лояльность сословий.</div>
          </div>
          <div class="grid2">
            {#each data.tablets || [] as t (t.id)}
              <div class="subcard" class:inscribed={t.inscribed}>
                <div class="row wrap">
                  <b>{t.title}</b>
                  {#if t.inscribed}<span class="chip green tiny"><Check size={11} /> вписана</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{t.motto}»</div>
                <div class="tiny muted mt4">{t.description}</div>
                <div class="tiny muted mt6">{t.mods}{#if t.laugh > 0} · смех +{formatFloat(t.laugh, 0)}{/if}{#if t.legitimacy} · легитимность +{t.legitimacy}{/if}{#if t.prestige} · престиж +{t.prestige}{/if}</div>
                <div class="tiny muted mt4">Цена: {t.costText}</div>
                {#if !t.inscribed}
                  <button class="btn small {t.canInscribe ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canInscribe} title={t.canInscribe ? 'Вписать табличку' : (t.reason || 'Недоступно')} on:click={() => act('inscribe_tablet', '', t.id)}><ScrollText size={13} /> Вписать табличку</button>
                  {#if !t.canInscribe && t.reason}<div class="tiny muted mt4">{t.reason}</div>{/if}
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          {#if data.activeCaravan}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Store size={13} /> Караван в страну {data.activeCaravan.targetName}</div>
              <div class="row"><span class="small muted">Осталось дней</span><div class="spacer" /><b>{data.activeCaravan.daysLeft}</b></div>
              <div class="row mt4"><span class="small muted">Шанс успеха</span><div class="spacer" /><b class="small gold-text">{data.activeCaravan.success}%</b></div>
              <div class="bar gold mt4"><i style={`width:${data.activeCaravan.success}%`} /></div>
              <div class="row mt4"><span class="small muted">Ожидаемая выручка</span><div class="spacer" /><b class="small green-text">~{formatFloat(data.activeCaravan.profit, 0)} казны</b></div>
              <div class="tiny muted mt4">Караван вернётся сам через {data.activeCaravan.daysLeft} дн. Успех даёт казну, +10 очков бронзы, +8 смеха и +5 к отношению; провал — +2 очка бронзы и +1 смеха.</div>
            </div>
          {:else}
            <div class="panel mb10">
              <div class="panel-title"><Store size={13} /> Торговые караваны</div>
              <div class="tiny muted">Снаряжение каравана: {data.caravanCostText}. В пути {data.caravanDays} дн. (с «Звёздным календарём» — на 2 дня меньше). Шанс успеха зависит от отношения, торгового договора, технологий «Караванные дороги» (+8%) и «Звёздный календарь» (+5%), писца-посла (+8%) и числа вписанных табличек (+1% за каждую).</div>
            </div>
          {/if}
          <div class="heir-list">
            {#each data.targets || [] as t (t.id)}
              <div class="subcard">
                <div class="row wrap">
                  <b>{t.name}</b>
                  <span class="chip tiny" class:gold-text={t.relation >= 20} class:danger-text={t.relation <= -30}>отношение {t.relation >= 0 ? '+' : ''}{t.relation}</span>
                  {#if t.trade}<span class="chip teal tiny"><Globe2 size={11} /> торговый договор</span>{/if}
                </div>
                <div class="row wrap mt6">
                  <span class="chip tiny">шанс успеха {t.success}%</span>
                  <span class="chip gold tiny">выручка ~{formatFloat(t.profit, 0)} казны</span>
                </div>
                <button class="btn small {t.canSend ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canSend} title={t.canSend ? `Отправить караван в страну ${t.name}` : (t.reason || 'Недоступно')} on:click={() => act('send_caravan', t.id, '')}><Store size={13} /> Отправить караван</button>
                {#if !t.canSend && t.reason}<div class="tiny muted mt4">{t.reason}</div>{/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем глиняные таблички…</div>
    {/if}
  </div>
</div>

<style>
  .bw { max-height: 92vh; }
  .bw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .bw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .bw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .heir-list { display: flex; flex-direction: column; gap: 9px; }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.inscribed { border-color: rgba(94, 211, 155, 0.5); background: linear-gradient(150deg, rgba(94, 211, 155, 0.08), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
</style>
