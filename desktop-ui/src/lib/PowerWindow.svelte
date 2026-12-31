<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Scale, Coins, Megaphone, Shield, Heart, AlertTriangle, Crown, Swords, Users, Flame, Landmark, ScrollText } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'cities';
  let cityFilter = 'all';
  $: focusQ = payload?.q ?? null;
  $: focusR = payload?.r ?? null;
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;

  async function load() {
    try {
      data = await api.getPower();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.powerAction(kind);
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
  async function cityAct(kind: string, q: number, r: number) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.powerCityAction(kind, q, r);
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

  function action(id: string): any {
    return (data?.actions || []).find((a: any) => a.id === id);
  }
  function pct(v: number) { return Math.max(0, Math.min(100, v || 0)); }
  $: cities = (data?.cities || []) as any[];
  $: rebels = cities.filter((c: any) => c.rebelStage > 0);
  $: minLoyalty = cities.length ? Math.min(...cities.map((c: any) => c.loyalty)) : 0;
  $: loyalCount = cities.filter((c: any) => c.loyalty >= 65 && c.rebelStage === 0).length;
  $: if (tab === 'rebels' && data && rebels.length === 0) tab = 'cities';
  $: troubleCities = cities.filter((c: any) => c.rebelStage > 0 || c.loyalty < 40);
  $: shownCities = cityFilter === 'trouble' ? troubleCities : cities;
  function cityName(c: any) { return c.name || `Город (${c.q}; ${c.r})`; }
  function loyaltyClass(v: number, stage: number) {
    return stage > 0 ? 'danger' : v < 40 ? 'gold' : v >= 65 ? 'good' : '';
  }
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal pw" style="width: 1120px; height: 90vh">
    <div class="modal-head">
      <h2><Scale size={20} /> Города и власть{data?.ready ? ` · ${data.turmoilStageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost small" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data?.ready}
      {#if data.overthrowDays > 0}
        <div class="unrest-banner">
          <AlertTriangle size={20} />
          <div class="banner-text">
            <b>СМУТНОЕ ВРЕМЯ: осталось {data.overthrowDays} дн.</b>
            <span class="tiny">{data.overthrowNote || 'Власть свергнута, новая ещё не окрепла: налоги −30%, наука −25%, торговля −20%, армия −20%.'}</span>
          </div>
          <div class="spacer" />
          <span class="chip danger tiny">пережито смут: {data.smutaSurvived || 0}</span>
        </div>
      {:else if data.turmoilStage >= 3}
        <div class="unrest-banner">
          <AlertTriangle size={20} />
          <div class="banner-text">
            <b>СМУТА: {data.turmoilStageTitle} (смута {formatFloat(data.turmoil, 0)}%)</b>
            <span class="tiny">При 100% власть будет свергнута, а страна на 90 дней погрузится в Смутное время. Подавите смуту, дайте амнистию или обратитесь к народу.</span>
          </div>
          <div class="spacer" />
          <button class="btn small gold" on:click={() => (tab = 'turmoil')}><Scale size={13} /> К действиям</button>
        </div>
      {:else if (data.cityUprisings || 0) > 0 || (data.cityRiots || 0) > 0}
        <div class="unrest-banner">
          <Flame size={20} />
          <div class="banner-text">
            <b>{#if data.cityUprisings > 0}Восстаний: {data.cityUprisings}{/if}{#if data.cityUprisings > 0 && data.cityRiots > 0} · {/if}{#if data.cityRiots > 0}Бунтов: {data.cityRiots}{/if}</b>
            <span class="tiny">Мятежные города не платят налоги, мастерские почти стоят, торговля и смута страдают. Подавите бунт хлебом, уступками, судом или осадой.</span>
          </div>
          <div class="spacer" />
          <button class="btn small gold" on:click={() => (tab = 'rebels')}><Flame size={13} /> К мятежам</button>
        </div>
      {/if}

      <div class="pw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">ГОРОДА</span><div class="spacer" /><span class="tiny muted">благополучных: {loyalCount} / {cities.length}</span></div>
          <b class="big-val" class:danger-text={minLoyalty < 20 || (data.cityRiots || 0) + (data.cityUprisings || 0) > 0} class:gold-text={minLoyalty >= 20 && minLoyalty < 40}>{formatFloat(minLoyalty, 0)}</b>
          <div class="bar mt4" class:danger={minLoyalty < 20} class:gold={minLoyalty >= 20 && minLoyalty < 40}><i style={`width:${pct(minLoyalty)}%`} /></div>
          <div class="tiny muted mt6">минимальная верность города · бунтов: {data.cityRiots || 0} · восстаний: {data.cityUprisings || 0}</div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">СМУТА</span><div class="spacer" /><span class="tiny muted">{data.turmoilStageTitle}</span></div>
          <b class="big-val" class:danger-text={data.turmoil >= 50}>{formatFloat(data.turmoil, 1)}%</b>
          <div class="bar mt4" class:danger={data.turmoil >= 50} class:gold={data.turmoil < 50}><i style={`width:${pct(data.turmoil)}%`} /></div>
          <div class="tiny muted mt6">Цель смуты: {formatFloat(data.targetTurmoil, 1)}% · производство −{formatFloat(data.prodPenaltyPct, 1)}% · войско −{formatFloat(data.armyPenaltyPct, 1)}%</div>
          {#if data.revolutions > 0}<div class="tiny danger-text mt4">Свержений власти: {data.revolutions}{#if data.lastRevolutionDay} · последнее на дне {data.lastRevolutionDay}{/if}</div>{/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ВЛАСТЬ</span><div class="spacer" /><span class="tiny muted">казна {formatNumber(data.treasury)}</span></div>
          <div class="row mt6"><span class="tiny muted">Коррупция</span><div class="spacer" /><b class="tiny" class:danger-text={data.corruption >= 50}>{formatFloat(data.corruption, 1)}%</b></div>
          <div class="row mt4"><span class="tiny muted">Довольство</span><div class="spacer" /><b class="tiny">{formatFloat(data.mood, 0)}</b></div>
          <div class="row mt4"><span class="tiny muted">Легитимность</span><div class="spacer" /><b class="tiny">{data.legitimacy}</b></div>
          <div class="row mt4"><span class="tiny muted">Законы власти</span><div class="spacer" /><b class="tiny">{data.powerLaws} / {data.powerLawsTotal}</b></div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'cities'} on:click={() => (tab = 'cities')}><Landmark size={14} /> Города</button>
        <button class="tab" class:active={tab === 'rebels'} on:click={() => (tab = 'rebels')}><Flame size={14} /> Бунты и восстания{#if rebels.length} <span class="chip danger tiny">{rebels.length}</span>{/if}</button>
        <button class="tab" class:active={tab === 'turmoil'} on:click={() => (tab = 'turmoil')}><Scale size={14} /> Смута и народ</button>
        <button class="tab" class:active={tab === 'corruption'} on:click={() => (tab = 'corruption')}><Coins size={14} /> Аппарат и коррупция</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'cities' || tab === 'rebels'}
          {#if tab === 'cities'}
            <div class="panel mb10">
              <div class="panel-title"><Landmark size={13} /> Верность городов</div>
              <div class="tiny muted">Верность (0–100) растёт от сытости (еда и с Бронзы одежда), благоустройства, довольства сословий, городских зданий, гарнизона рядом, легитимности и законов; падает от налогов, коррупции, смуты, войн, дефицита товаров и соседних мятежей. Ниже 20 три дня подряд — бунт: город не платит налоги, мастерские почти стоят (×0,25), стройка заморожена, торговля −5%, смута растёт. Через 15 дней бунта или при верности 0 — восстание: мятежники берут город, налоги и производство останавливаются. Полки рядом подавляют восстание, иначе через 15 дней город отделится Вольным городом или вернётся прежнему владельцу, а потеря столицы свергнет власть и включит Смутное время (90 дней: налоги −30%, наука −25%, торговля −20%, армия −20%).</div>
            </div>
          {:else}
            <div class="panel mb10">
              <div class="panel-title"><Flame size={13} /> Мятежи</div>
              {#if rebels.length === 0}
                <div class="tiny muted">Сейчас всё тихо: ни бунтов, ни восстаний. Города с верностью ниже 40 стоит подкормить раздачами или уступками, пока не грянул гром.</div>
              {:else}
                <div class="tiny muted">Бунт: налоги города 0, мастерские на гексе города ×0,25, стройка заморожена, торговля страны −5%, смута +6 к цели. Восстание: всё это сильнее (производство 0, торговля −10%, смута +12), мятежники дерутся с полками рядом и через 15 дней отделяют город. Осада подавляет мятеж, если полков рядом хватает по силе; иначе полки теряют людей.</div>
              {/if}
            </div>
          {/if}
          {#if tab === 'cities'}
            <div class="row wrap mb8">
              <button class="btn small {cityFilter === 'all' ? 'gold' : 'ghost'}" on:click={() => (cityFilter = 'all')}>Все города ({cities.length})</button>
              <button class="btn small {cityFilter === 'trouble' ? 'gold' : 'ghost'}" on:click={() => (cityFilter = 'trouble')}>Неблагополучные ({troubleCities.length})</button>
            </div>
          {/if}
          {#if (tab === 'cities' ? shownCities : rebels).length === 0}
            <div class="empty muted small">{tab === 'cities' && cityFilter === 'trouble' ? 'Неблагополучных городов нет: все города довольны (верность 40+).' : 'В стране пока нет городов: город вырастает на гексе с населением 2000.'}</div>
          {/if}
          {#each (tab === 'cities' ? shownCities : rebels) as c (c.q + ':' + c.r)}
            <div class="act-card city-card" class:ready={c.rebelStage === 0 && c.loyalty >= 40} class:rebel={c.rebelStage > 0} class:focus={focusQ === c.q && focusR === c.r}>
              <div class="row wrap">
                {#if c.rebelStage > 0}<Flame size={16} />{:else}<Landmark size={16} />{/if}
                <b>{cityName(c)}</b>
                <span class="tiny muted">({c.q}; {c.r}) · уровень {c.level}</span>
                {#if c.rebelStage === 1}<span class="chip danger tiny">БУНТ · день {c.rebelDays || 0} из 15</span>{/if}
                {#if c.rebelStage >= 2}<span class="chip danger tiny">ВОССТАНИЕ · день {c.rebelDays || 0} · мятежников {formatNumber(c.rebelStrength || 0)}</span>{/if}
                {#if c.hasGarrison}<span class="chip tiny"><Users size={10} /> гарнизон рядом</span>{/if}
                <div class="spacer" />
                <span class="chip {loyaltyClass(c.loyalty, c.rebelStage)} tiny">верность {formatFloat(c.loyalty, 0)} ({c.loyaltyTitle})</span>
              </div>
              <div class="bar mt6" class:danger={c.loyalty < 20 || c.rebelStage > 0} class:gold={c.loyalty >= 20 && c.loyalty < 40}><i style={`width:${pct(c.loyalty)}%`} /></div>
              <div class="tiny muted mt4">Цель верности: {formatFloat(c.loyaltyTarget, 0)} · благоустройство: {c.prosperity}/100{#if c.needs} · не хватает: <span class="danger-text">{c.needs}</span>{/if}</div>
              {#if c.loyaltyReasons && c.loyaltyReasons.length}
                <div class="tiny muted mt4">Почему: {c.loyaltyReasons.join(' · ')}</div>
              {/if}
              <div class="row wrap mt8 city-actions">
                <button class="btn small {c.canDole ? 'primary' : 'ghost'}" disabled={busy || !c.canDole} title={c.canDole ? '15 казны + 15 пшеницы: верность +15, бунт может угаснуть' : (c.doleReason || 'Недоступно')} on:click={() => cityAct('dole', c.q, c.r)}>
                  <Coins size={13} /> Хлебные раздачи{#if c.doleCd} <span class="tiny">({c.doleCd} дн.)</span>{/if}
                </button>
                <button class="btn small {c.canConcession ? 'primary' : 'ghost'}" disabled={busy || !c.canConcession} title={c.canConcession ? '40 казны: верность +12, горожане довольны, знать ворчит' : (c.concessionReason || 'Недоступно')} on:click={() => cityAct('concession', c.q, c.r)}>
                  <ScrollText size={13} /> Уступки городу{#if c.concessionCd} <span class="tiny">({c.concessionCd} дн.)</span>{/if}
                </button>
                <button class="btn small {c.canTrial ? 'primary' : 'ghost'}" disabled={busy || !c.canTrial} title={c.canTrial ? '20 казны: бунт гаснет, восстание слабеет (×0,6), верность −10, знать довольна, +4 смеха' : (c.trialReason || 'Недоступно')} on:click={() => cityAct('trial', c.q, c.r)}>
                  <Crown size={13} /> Суд над зачинщиками{#if c.trialCd} <span class="tiny">({c.trialCd} дн.)</span>{/if}
                </button>
                <button class="btn small {c.canSiege ? 'primary' : 'ghost'}" disabled={busy || !c.canSiege} title={c.canSiege ? 'Нужен полк рядом: подавляет бунт или восстание (если хватает силы), город теряет благоустройство' : (c.siegeReason || 'Недоступно')} on:click={() => cityAct('siege', c.q, c.r)}>
                  <Swords size={13} /> Осадить{#if c.siegeCd} <span class="tiny">({c.siegeCd} дн.)</span>{/if}
                </button>
              </div>
              {#if c.canDole}
                <div class="tiny muted mt4">
                  После раздач зерна останется <b>{formatFloat(c.doleWheatAfter, 0)}</b>{#if c.doleWheatDaysAfter > 0} — полкам хватит на <b class:danger-text={c.doleWheatDaysAfter < 5} class:gold-text={c.doleWheatDaysAfter < 10 && c.doleWheatDaysAfter >= 5}>{formatFloat(c.doleWheatDaysAfter, 1)} дн.</b> (сейчас {formatFloat(c.doleWheatDaysNow, 1)} дн.){:else if c.doleWheatDaysNow > 0} — полкам зерна не останется{:else} — полкам зерно не требуется{/if}
                </div>
              {/if}
              {#if tab === 'cities' && c.rebelStage === 0 && c.loyalty < 40}
                {#if c.doleReason}<div class="tiny pc-reason mt4">Раздачи: {c.doleReason}</div>{/if}
                {#if c.concessionReason}<div class="tiny pc-reason mt4">Уступки: {c.concessionReason}</div>{/if}
              {/if}
            </div>
          {/each}
        {:else if tab === 'turmoil'}
          <div class="panel mb10">
            <div class="panel-title"><Scale size={13} /> Как растёт и падает смута</div>
            <div class="tiny muted">Смута каждый день плавно движется к цели: (58 − довольство)×1,2 + (55 − легитимность)×0,8 + (коррупция − 20)×0,6 + 8 за каждую войну + 14 за драконовские налоги (+6 за высокие, −4 за низкие) + 10 за чуму + 4 за каждый кризис + 6 за каждый бунтующий город + 12 за восстание + 12 в Смутное время («Право петиций» −4). Законы «Полицейский устав» (−10), «Закон о печати» (−7) и «Хартия вольностей» (−6) снижают цель. Стадии: Спокойствие → Брожение (25) → Волнения (50) → Смута (75) → Революция (100): свержение власти и 90 дней Смутного времени.</div>
            <div class="row wrap mt8">
              <span class="chip tiny">смута: {formatFloat(data.turmoil, 1)}%</span>
              <span class="chip gold tiny">цель: {formatFloat(data.targetTurmoil, 1)}%</span>
              <span class="chip tiny">довольство: {formatFloat(data.mood, 0)}</span>
              <span class="chip tiny">легитимность: {data.legitimacy}</span>
              {#if data.wars > 0}<span class="chip danger tiny">войн: {data.wars}</span>{/if}
            </div>
          </div>

          {#each ['suppress', 'amnesty', 'speech'] as id (id)}
            {@const a = action(id)}
            {#if a}
              <div class="act-card" class:ready={a.canDo}>
                <div class="row wrap">
                  {#if id === 'suppress'}<Shield size={16} />{:else if id === 'amnesty'}<Heart size={16} />{:else}<Megaphone size={16} />{/if}
                  <b>{a.title}</b>
                  <div class="spacer" />
                  <span class="chip gold tiny"><Coins size={10} /> {a.costText}</span>
                  {#if a.cooldownLeft > 0}<span class="chip tiny">через {a.cooldownLeft} дн.</span>{/if}
                </div>
                <div class="tiny muted mt4">{a.description}</div>
                <div class="tiny pc-flavor mt4">«{a.flavor}»</div>
                {#if !a.canDo && a.reason}<div class="tiny pc-reason mt4">{a.reason}</div>{/if}
                <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt6" disabled={busy || !a.canDo} title={a.canDo ? a.title : (a.reason || 'Недоступно')} on:click={() => act(a.id)}>
                  {#if id === 'suppress'}<Shield size={13} />{:else if id === 'amnesty'}<Heart size={13} />{:else}<Megaphone size={13} />{/if} {a.title}
                </button>
              </div>
            {/if}
          {/each}
        {:else}
          <div class="panel mb10">
            <div class="panel-title"><Coins size={13} /> Коррупция аппарата</div>
            <div class="tiny muted">Коррупция растёт на 0,02 в день, ещё +0,03 за каждую войну, +0,02 при высоких налогах и +0,04 при драконовских. «Устав о чистоте власти» даёт −0,03 в день. Каждые 10% коррупции отнимают 4% налоговых сборов (до −40% на 100%), а также до 6% торговли и 5% науки. «Чистка аппарата» мгновенно снимает 22% коррупции, но обижает знать и горожан.</div>
            <div class="row wrap mt8">
              <span class="chip tiny" class:danger-text={data.corruption >= 50}>коррупция: {formatFloat(data.corruption, 1)}%</span>
              <span class="chip danger tiny">налоги −{data.taxPenaltyPct}%</span>
              <span class="chip danger tiny">торговля −{formatFloat(data.tradePenaltyPct, 1)}%</span>
              <span class="chip danger tiny">наука −{formatFloat(data.researchPenaltyPct, 1)}%</span>
            </div>
          </div>

          {@const a = action('purge')}
          {#if a}
            <div class="act-card" class:ready={a.canDo}>
              <div class="row wrap">
                <Coins size={16} />
                <b>{a.title}</b>
                <div class="spacer" />
                <span class="chip gold tiny"><Coins size={10} /> {a.costText}</span>
                {#if a.cooldownLeft > 0}<span class="chip tiny">через {a.cooldownLeft} дн.</span>{/if}
              </div>
              <div class="tiny muted mt4">{a.description}</div>
              <div class="tiny pc-flavor mt4">«{a.flavor}»</div>
              {#if !a.canDo && a.reason}<div class="tiny pc-reason mt4">{a.reason}</div>{/if}
              <button class="btn small {a.canDo ? 'primary' : 'ghost'} mt6" disabled={busy || !a.canDo} title={a.canDo ? a.title : (a.reason || 'Недоступно')} on:click={() => act(a.id)}>
                <Coins size={13} /> {a.title}
              </button>
            </div>
          {/if}

          <div class="panel mt10">
            <div class="panel-title"><ScrollText size={13} /> Законы власти и городов</div>
            <div class="tiny muted">В окне «Законы» (5) доступны группы «Власть и смута» («Закон о печати», «Полицейский устав», «Хартия вольностей», «Устав о чистоте власти») и «Города и власть» («Городское самоуправление», «Комендантский час», «Продовольственный резерв», «Право петиций»). Городские здания «Городская стража» и «Хлебный амбар» строятся в самом городе. Принято законов власти: {data.powerLaws} из {data.powerLawsTotal}.</div>
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем государственные тайны…</div>
    {/if}
  </div>
</div>

<style>
  .pw { max-height: 92vh; }
  .unrest-banner { display: flex; align-items: center; gap: 10px; margin: 10px 18px 0; padding: 9px 12px; border-radius: 12px; border: 1px solid rgba(227, 106, 106, 0.65); background: linear-gradient(120deg, rgba(122, 40, 38, 0.42), rgba(60, 22, 30, 0.45)); color: #ffe3da; flex-shrink: 0; }
  .unrest-banner > :global(svg) { color: #f08a7a; flex-shrink: 0; }
  .banner-text { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
  .banner-text b { font-family: var(--font-display); font-size: 13px; }
  .pw-top { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .big-val { font-family: var(--font-display); font-size: 22px; display: block; margin: 3px 0 2px; }
  .pw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .pw .modal-body { padding: 12px 18px 16px; }
  .act-card { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); margin-bottom: 8px; }
  .act-card.ready { border-color: rgba(232, 178, 74, 0.45); background: linear-gradient(150deg, rgba(232, 178, 74, 0.07), rgba(255, 255, 255, 0.02)); }
  .act-card.rebel { border-color: rgba(227, 106, 106, 0.6); background: linear-gradient(150deg, rgba(122, 40, 38, 0.22), rgba(255, 255, 255, 0.02)); }
  .act-card .row > :global(svg) { color: var(--accent); }
  .act-card.rebel .row > :global(svg) { color: #f08a7a; }
  .pc-flavor { color: var(--muted-2); font-style: italic; line-height: 1.35; }
  .pc-reason { color: #e6b86a; line-height: 1.35; }
  .act-card .btn { align-self: flex-start; }
  .city-actions { gap: 6px; }
  .city-card.focus { box-shadow: 0 0 0 1px var(--accent), 0 0 18px rgba(232, 178, 74, 0.25); }
  .bar.good i { background: var(--green, #5ed39b); }
  .mb8 { margin-bottom: 8px; }
  .mb10 { margin-bottom: 10px; }
  .mt4 { margin-top: 4px; }
  .mt6 { margin-top: 6px; }
  .mt8 { margin-top: 8px; }
  .mt10 { margin-top: 10px; }
</style>
