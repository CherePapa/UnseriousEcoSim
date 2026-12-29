<script lang="ts">
  import {
    Play, Pause, Minus, Plus, CalendarDays, Sparkles, Crown, Heart, ScrollText, Users, Globe2,
    Save, Settings, CircleHelp, ArrowLeft, RotateCcw, Map as MapIcon, Check, Trophy,
    Flame, Tent, Swords, BookOpen, Clock, Lock, Biohazard, AlertTriangle, Target,
  } from 'lucide-svelte';
  import HexMap from './HexMap.svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let world: any;
  export let onopen: (name: string) => void;
  export let onhelp: () => void;
  export let onsettings: () => void;
  export let onleave: () => void;

  let hexMap: HexMap;
  let mode = 'Страны';
  const modes = ['Страны', 'Вера', 'Рельеф', 'Население', 'Доход'];
  let tab = 'powers';
  let cat = 'all';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let msgTimer: any = null;
  let confirmPower: any = null;
  let renameOpen = false;
  let renameText = '';
  let renameFor = '';

  let g: any = null;
  let prayers: any[] = [];
  let powers: any[] = [];
  let categories: any[] = [];
  let visiblePowers: any[] = [];
  $: g = state?.god;
  $: if (g?.target?.countryId !== renameFor) { renameOpen = false; }
  $: powers = g?.powers || [];
  $: prayers = g?.prayers || [];
  $: {
    const seen: Record<string, string> = {};
    for (const p of powers) if (!seen[p.category]) seen[p.category] = p.categoryTitle || p.category;
    categories = [{ id: 'all', label: 'Все' }, { id: 'available', label: 'Доступно' }, ...Object.keys(seen).map((id) => ({ id, label: seen[id] }))];
  }
  $: visiblePowers = cat === 'all' ? powers : cat === 'available' ? powers.filter((p) => p.canCast) : powers.filter((p) => p.category === cat);

  function showMsg(text: string, bad = false) {
    msg = text || '';
    msgBad = bad;
    clearTimeout(msgTimer);
    msgTimer = setTimeout(() => { msg = ''; }, 9000);
  }

  async function act(powerId: string) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.godAction(powerId);
      if (res?.message) {
        showMsg(String(res.message).replace(/^[!✓]\s*/, ''), res.ok === false);
      }
    } catch (e: any) {
      showMsg(e?.message || String(e), true);
    }
    busy = false;
  }
  async function askFinal(p: any) {
    if (busy || !p.canCast) return;
    confirmPower = p;
  }
  async function confirmFinal() {
    if (!confirmPower) return;
    const id = confirmPower.id;
    confirmPower = null;
    await act(id);
  }
  async function answerPrayer(id: string) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.godAnswerPrayer(id);
      if (res?.message) {
        showMsg(String(res.message).replace(/^[!✓]\s*/, ''), res.ok === false);
      }
    } catch (e: any) {
      showMsg(e?.message || String(e), true);
    }
    busy = false;
  }
  async function onSelectTile(e: CustomEvent) {
    const { q, r } = e.detail;
    await api.selectTile(q, r);
  }
  async function onMarkerClick(e: CustomEvent) {
    const m = e.detail;
    await api.selectTile(m.q, m.r);
  }
  async function pickCountry(c: any) {
    await api.selectTile(c.capitalQ, c.capitalR);
  }
  async function save() {
    try { await api.saveGame(); } catch (e) { console.error(e); }
  }
  async function dismissEnding() {
    try { await api.dismissDivineEnding(); } catch (e) { console.error(e); }
  }
  async function choosePeople(countryId: string) {
    if (busy) return;
    busy = true;
    try {
      const res = await api.chooseGodPeople(countryId);
      if (res?.message) showMsg(String(res.message).replace(/^[!✓]\s*/, ''), res.ok === false);
    } catch (e: any) {
      showMsg(e?.message || String(e), true);
    }
    busy = false;
  }
  async function dismissScenario() {
    try { await api.dismissGodScenario(); } catch (e) { console.error(e); }
  }
  async function runCmd(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try {
      const res = await fn();
      if (res?.message) showMsg(String(res.message).replace(/^[!✓]\s*/, ''), res.ok === false);
    } catch (e: any) {
      showMsg(e?.message || String(e), true);
    }
    busy = false;
  }
  function descendAvatar(countryId: string) { runCmd(() => api.godDescendAvatar(countryId)); }
  function moveAvatar(countryId: string) { runCmd(() => api.godMoveAvatar(countryId)); }
  function ascendAvatar() { runCmd(() => api.godAscendAvatar()); }
  function sealCovenant(countryId: string, kind: string) { runCmd(() => api.godSealCovenant(countryId, kind)); }
  function sendProdigy(kind: string, countryId: string) { runCmd(() => api.godSendProdigy(kind, countryId)); }
  function startRename(countryId: string, name: string) { renameFor = countryId; renameText = name; renameOpen = true; }
  function cancelRename() { renameOpen = false; }
  function submitRename(countryId: string) { renameOpen = false; runCmd(() => api.godRenameCountry(countryId, renameText)); }
  function catIcon(category: string): any {
    switch (category) {
      case 'blessing': return Heart;
      case 'prophecy': return BookOpen;
      case 'nature': return Flame;
      case 'wrath': return Swords;
      case 'tribes': return Tent;
      case 'creation': return Globe2;
      case 'final': return Crown;
      default: return Sparkles;
    }
  }
</script>

{#if !g?.active}
  <div class="boot"><div class="boot-title">РЕЖИМ БОГА</div><div class="muted small">Мир ещё не сотворён…</div></div>
{:else}
  <div class="god-screen">
    <header class="glass header">
      <div class="brand" title={`${g.passiveTitle || ''}: ${g.passiveDesc || ''}`}>
        <div class="logo god-logo"><Crown size={20} /></div>
        <div class="brand-text">
          <div class="country-name">Режим бога · {g.deityTitle}</div>
          <div class="tiny muted motto">«{g.deityMotto}»{#if g.passiveTitle} · {g.passiveTitle}{/if}</div>
        </div>
      </div>

      <div class="date-block">
        <div class="date-label"><CalendarDays size={14} /> {state.date}</div>
        <div class="speed-row">
          <button class="btn ghost small icon" on:click={() => api.setSpeed(state.speed - 1)} disabled={state.speed <= 1} title="Медленнее"><Minus size={14} /></button>
          <div class="speed-pips" title={`Скорость ${state.speed} из 5`}>
            {#each [1, 2, 3, 4, 5] as s}
              <button class="pip" class:on={s <= state.speed} on:click={() => api.setSpeed(s)} aria-label={`Скорость ${s}`}></button>
            {/each}
          </div>
          <button class="btn ghost small icon" on:click={() => api.setSpeed(state.speed + 1)} disabled={state.speed >= 5} title="Быстрее"><Plus size={14} /></button>
          <span class="tiny muted day-num">день {state.day}</span>
        </div>
      </div>

      <button class="play-btn" class:playing={state.playing} on:click={() => api.togglePlay()} title={state.playing ? 'Пауза (Пробел)' : 'Пусть мир живёт (Пробел)'}>
        {#if state.playing}<Pause size={20} />{:else}<Play size={20} />{/if}
      </button>

      <div class="faith-block">
        <div class="row tiny">
          <span class="muted">Вера</span>
          <b class="gold-text"><Sparkles size={12} /> {formatNumber(g.faith)}</b>
          <span class="teal-text">+{formatFloat(g.faithPerDay, 1)}/д</span>
          <div class="spacer" />
          <span class="muted">Ранг:</span><b class="gold-text" title={g.rankPerk}>{g.rankTitle}</b>
        </div>
        <div class="row tiny mt4">
          {#if g.nextRankTitle}
            <span class="muted" title={g.nextRankPerk}>До «{g.nextRankTitle}»: {formatNumber(g.faithEarned)} / {formatNumber(g.nextRankFaith)}</span>
          {:else}
            <span class="gold-text">Высший ранг — Абсолют!</span>
          {/if}
        </div>
        <div class="bar gold mt4"><i style={`width:${g.rankProgress}%`} /></div>
        <div class="row tiny mt4" title={g.rankPerk}>
          <span class="muted">Ропот смертных</span>
          <b class:danger-text={(g.wrath || 0) >= 70} class:gold-text={(g.wrath || 0) < 70}>{formatFloat(g.wrath || 0, 0)}/100 · {g.wrathTitle}</b>
          <div class="spacer" />
          {#if g.wrathPenaltyPct > 0}<span class="danger-text">−{g.wrathPenaltyPct}% веры</span>{/if}
        </div>
        <div class="bar mt4" class:danger={(g.wrath || 0) >= 70} class:gold={(g.wrath || 0) < 70}><i style={`width:${Math.max(0, Math.min(100, g.wrath || 0))}%`} /></div>
      </div>

      <nav class="nav">
        <button class="nav-btn accent" on:click={save} title="Сохранить (F5)"><Save size={17} /></button>
        <button class="nav-btn" on:click={onsettings} title="Настройки (F10)"><Settings size={17} /></button>
        <button class="nav-btn" on:click={onhelp} title="Справка (F1)"><CircleHelp size={17} /></button>
        <button class="nav-btn" on:click={onleave} title="В главное меню"><ArrowLeft size={17} /></button>
      </nav>
    </header>

    <main class="main">
      <section class="glass map-panel">
        <div class="map-head">
          <div class="map-title"><MapIcon size={14} /> МИР ПОД ВАШИМ ПРИСМОТРОМ</div>
          <div class="mode-switch">
            {#each modes as m}
              <button class="mode-btn" class:active={mode === m} on:click={() => (mode = m)}>{m}</button>
            {/each}
          </div>
          <div class="spacer" />
          <div class="map-zoom">
            <button class="btn ghost small icon" on:click={() => hexMap?.zoomBy(1 / 1.2)} title="Уменьшить"><Minus size={14} /></button>
            <button class="btn ghost small icon" on:click={() => hexMap?.zoomBy(1.2)} title="Увеличить"><Plus size={14} /></button>
            <button class="btn ghost small" on:click={() => hexMap?.resetView()} title="Сбросить вид"><RotateCcw size={13} /> Сброс</button>
          </div>
        </div>
        <div class="map-area">
          <HexMap bind:this={hexMap} {world} {state} {mode} avatarQ={g?.avatar?.active ? g.avatar.q : -9999} avatarR={g?.avatar?.active ? g.avatar.r : -9999} on:tileclick={onSelectTile} on:markerclick={onMarkerClick} />
          {#if msg}
            <div class="god-msg" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>
          {/if}
        </div>
        <div class="map-legend">
          {#if mode === 'Вера'}
            золото — высокое благочестие · тёмный — равнодушие · фиолетовый — племена
          {:else}
            цвет гекса — страна · штриховка — оккупация · фиолетовый — племя · плашка — полк · сияние — святая земля · гусь с нимбом — аватар · клик — выбрать цель
          {/if}
        </div>
      </section>

      <aside class="glass sidebar god-side">
        <div class="side-head">
          <span class="side-title">БОЖЕСТВЕННАЯ КАНЦЕЛЯРИЯ</span>
          <span class="tiny muted">{g.miraclesCast} чудес · {g.prayersAnswered || 0} молитв · {g.worldWars} войн</span>
        </div>

        <div class="pantheon-strip">
          <div class="row wrap">
            <span class="chip tiny" title="Соперник-бог забирает часть веры; отвечайте на молитвы и проводите диспуты">
              <Swords size={10} /> соперник: {g.rivalTitle} · {g.rivalStatus} ({formatFloat(g.rivalFavor || 0, 0)}%{#if g.rivalPenaltyPct > 0}, −{g.rivalPenaltyPct}% веры{/if})
            </span>
            {#if g.chosenCountryId}<span class="chip gold tiny"><Crown size={10} /> избранный народ: {g.chosenCountryName}</span>{/if}
            {#if g.scenario && g.scenario !== 'sandbox'}
              <span class="chip tiny" title={g.scenarioDesc}><Target size={10} /> {g.scenarioTitle}{#if g.scenarioDaysLeft > 0} · {g.scenarioDaysLeft} дн.{/if}</span>
            {/if}
            {#if g.avatar?.active}
              <span class="chip gold tiny" title="Аватар в мире: благословения его стране дешевле на 20%, каждые 10 дней +2 благочестия и смеха, соперник не шепчет этой стране">
                <Crown size={10} /> аватар: {g.avatar.countryName} · {g.avatar.daysInWorld} дн.
              </span>
            {:else if (g.avatar?.cooldown || 0) > 0}
              <span class="chip tiny" title="Аватар отдыхает на небесах"><Crown size={10} /> аватар вернётся через {g.avatar.cooldown} дн.</span>
            {/if}
            {#if g.rivalChampionName}
              <span class="chip danger tiny" title="Лжепророк соперника подтачивает благочестие страны. Изобличьте его аватаром или «Божественным диспутом»">
                <Flame size={10} /> лжепророк {g.rivalChampionName} · {g.rivalChampionCountryName} · {g.rivalChampionDaysLeft} дн.
              </span>
            {/if}
            {#if g.covenants?.length}
              <span class="chip tiny" title="Активные заветы со странами"><ScrollText size={10} /> заветов: {g.covenants.length}/{g.covenantSlots}</span>
            {/if}
          </div>
          {#if g.scenario && g.scenario !== 'sandbox'}
            <div class="tiny muted mt4" title={g.scenarioGoal}>{g.scenarioText} · цель: {g.scenarioGoal}</div>
            <div class="bar gold mt4"><i style={`width:${g.scenarioGoalMax > 0 ? Math.min(100, ((g.scenarioProgress || 0) / g.scenarioGoalMax) * 100) : 0}%`} /></div>
          {/if}
        </div>

        <div class="target-card" class:selected={!!g.target}>
          {#if g.target}
            <div class="row">
              <span class="tiny muted">ВЫБРАННАЯ ЦЕЛЬ</span>
              <div class="spacer" />
              <span class="chip tiny">
                {g.target.kind === 'country' ? 'страна' : g.target.kind === 'tribe' ? 'племя' : g.target.kind === 'sea' ? 'море' : g.target.kind === 'land' ? 'земля' : 'гекс'}
              </span>
            </div>
            <div class="target-name">{g.target.title}</div>
            <div class="tiny muted">{g.target.subtitle}</div>
            {#if g.target.isCountry}
              <div class="row wrap mt6">
                <span class="chip tiny"><Users size={11} /> {formatNumber(g.target.population)}</span>
                <span class="chip gold tiny">благочестие {formatFloat(g.target.piety, 1)}</span>
                {#if g.target.eraStage}<span class="chip tiny">{g.target.eraStage}</span>{/if}
                {#if g.target.plague}<span class="chip danger tiny"><Biohazard size={11} /> чума</span>{/if}
                {#if g.target.holySites > 0}<span class="chip tiny"><Crown size={11} /> святынь: {g.target.holySites}</span>{/if}
                {#if g.target.cult}<span class="chip tiny">{g.target.cult}</span>{/if}
                {#if g.target.chosen}<span class="chip gold tiny"><Crown size={11} /> избранный народ</span>{/if}
                {#if g.target.wars > 0}
                  <span class="chip danger tiny"><Swords size={11} /> войн: {g.target.wars}</span>
                {:else}
                  <span class="chip teal tiny">мир</span>
                {/if}
              </div>
            {/if}
            <div class="tiny gold-text mt6">{g.target.hint}</div>
            {#if g.chosenPeopleEnabled && !g.chosenCountryId && g.target.isCountry}
              <button class="btn small gold mt6" disabled={busy} title="Избрать этот народ любимцем богов (один раз за партию)" on:click={() => choosePeople(g.target.countryId)}>
                <Crown size={13} /> Избрать избранным народом
              </button>
            {/if}
            {#if g.chosenPeopleEnabled && !g.chosenCountryId && !g.target.isCountry}
              <div class="tiny muted mt4">Чтобы избрать народ, кликните по гексу страны.</div>
            {/if}
            {#if g.target.isCountry}
              <div class="row wrap mt6">
                {#if g.avatar?.active && g.avatar.countryId === g.target.countryId}
                  <span class="chip gold tiny"><Crown size={11} /> здесь аватар</span>
                  <button class="btn small" disabled={busy} title="Вернуть аватара на небеса (+3 смеха стране)" on:click={ascendAvatar}><ArrowLeft size={12} /> Вознестись</button>
                {:else if g.avatar?.active}
                  <button class="btn small {g.avatarMoveCan ? 'gold' : 'ghost'}" disabled={busy || !g.avatarMoveCan} title={g.avatarMoveReason || 'Перенести аватара в эту страну (20 веры)'} on:click={() => moveAvatar(g.target.countryId)}>
                    <Crown size={12} /> Направить аватара сюда · {formatNumber(g.avatarMoveCost || 20)} веры
                  </button>
                {:else}
                  <button class="btn small {g.avatarDescendCan ? 'gold' : 'ghost'}" disabled={busy || !g.avatarDescendCan} title={g.avatarDescendReason || 'Сойти в мир аватаром'} on:click={() => descendAvatar(g.target.countryId)}>
                    <Crown size={12} /> Сойти в мир · {formatNumber(g.avatarDescendCost || g.avatar?.cost || 80)} веры
                  </button>
                {/if}
              </div>
              {#if !(g.avatar?.active && g.avatar.countryId === g.target.countryId) && !(g.avatar?.active ? g.avatarMoveCan : g.avatarDescendCan)}
                <div class="tiny muted mt4">{g.avatar?.active ? g.avatarMoveReason : g.avatarDescendReason}</div>
              {/if}
              {#if !renameOpen || renameFor !== g.target.countryId}
                <button class="btn ghost small mt6" disabled={busy} title="Дать стране новое имя (15 веры)" on:click={() => startRename(g.target.countryId, g.target.title)}>Наречь · 15 веры</button>
              {:else}
                <div class="row wrap mt6">
                  <input class="god-input" type="text" maxlength="24" placeholder="Новое имя страны" bind:value={renameText} on:keydown={(e) => { if (e.key === 'Enter') submitRename(g.target.countryId); if (e.key === 'Escape') cancelRename(); }} />
                  <button class="btn small gold" disabled={busy || !renameText.trim()} on:click={() => submitRename(g.target.countryId)}>Сохранить</button>
                  <button class="btn ghost small" on:click={cancelRename}>Отмена</button>
                </div>
              {/if}
            {/if}
          {:else}
            <div class="tiny muted">ЦЕЛЬ НЕ ВЫБРАНА</div>
            <div class="small mt4">Кликните по гексу на карте, чтобы выбрать страну или землю для чуда.</div>
            <div class="tiny muted mt4">Мировые силы (финалы) работают без цели.</div>
          {/if}
        </div>

        <div class="god-tabs">
          <button class="gtab" class:active={tab === 'powers'} on:click={() => (tab = 'powers')} title="Силы"><Sparkles size={13} /><span>Силы</span></button>
          <button class="gtab" class:active={tab === 'prayers'} on:click={() => (tab = 'prayers')} title="Молитвы смертных"><Heart size={13} /><span>Молитвы{#if prayers.length} · {prayers.length}{/if}</span></button>
          <button class="gtab" class:active={tab === 'countries'} on:click={() => (tab = 'countries')} title="Народы"><Globe2 size={13} /><span>Народы</span></button>
          <button class="gtab" class:active={tab === 'covenants'} on:click={() => (tab = 'covenants')} title="Заветы со странами"><ScrollText size={13} /><span>Заветы{#if g.covenants?.length} · {g.covenants.length}{/if}</span></button>
          <button class="gtab" class:active={tab === 'court'} on:click={() => (tab = 'court')} title="Небесный суд: души и великие люди"><Crown size={13} /><span>Суд · {formatNumber(g.souls || 0)}</span></button>
          <button class="gtab" class:active={tab === 'commandments'} on:click={() => (tab = 'commandments')} title="Заповеди"><ScrollText size={13} /><span>Заповеди</span></button>
          <button class="gtab" class:active={tab === 'feats'} on:click={() => (tab = 'feats')} title="Заслуги канцелярии"><Trophy size={13} /><span>Заслуги · {g.featsDone || 0}/{g.featsTotal || 32}</span></button>
          <button class="gtab" class:active={tab === 'chronicle'} on:click={() => (tab = 'chronicle')} title="Летопись"><BookOpen size={13} /><span>Летопись</span></button>
        </div>

        <div class="side-scroll god-scroll">
          {#if tab === 'powers'}
            <div class="cat-row">
              {#each categories as c (c.id)}
                <button class="fchip" class:active={cat === c.id} on:click={() => (cat = c.id)}>{c.label}</button>
              {/each}
            </div>
            {#if !visiblePowers.length}
              <div class="tiny muted mb8">Под этот фильтр сейчас ничего не подходит: подождите кулдаун, накопите веру или выберите другую категорию.</div>
            {/if}
            {#each visiblePowers as p (p.id)}
              <div class="power-card" class:locked={!p.canCast} class:final={p.category === 'final'}>
                <div class="pc-head">
                  <span class="pc-ico"><svelte:component this={catIcon(p.category)} size={14} /></span>
                  <b>{p.title}</b>
                  <div class="spacer" />
                  <span class="chip gold tiny" title={p.cost !== p.baseCost ? `Базовая цена ${p.baseCost}, с поправкой на божество ${p.cost}` : `Цена ${p.cost} веры`}>
                    <Sparkles size={10} /> {formatNumber(p.cost)}{#if p.cost !== p.baseCost}<s class="base-cost">{formatNumber(p.baseCost)}</s>{/if}
                  </span>
                  {#if p.cooldown > 0}
                    <span class="chip tiny" title="Кулдаун"><Clock size={10} /> {p.cooldownLeft > 0 ? `${p.cooldownLeft} дн.` : `${p.cooldown} дн.`}</span>
                  {/if}
                </div>
                <div class="tiny muted mt4">{p.description}</div>
                <div class="tiny pc-flavor mt4">«{p.flavor}»</div>
                <div class="row wrap mt6">
                  {#if p.unlockRank > g.rank}<span class="chip tiny"><Lock size={10} /> ранг «{p.unlockRankTitle}»</span>{/if}
                  <span class="chip tiny">{p.categoryTitle}</span>
                  <span class="chip tiny">{p.target === 'country' ? 'цель: страна' : p.target === 'tile' ? 'цель: гекс' : 'весь мир'}</span>
                </div>
                {#if !p.canCast && p.reason}<div class="tiny pc-reason mt4">{p.reason}</div>{/if}
                {#if p.category === 'final'}
                  <button class="btn small {p.canCast ? 'gold' : 'ghost'} mt6" disabled={busy || !p.canCast} on:click={() => askFinal(p)}>
                    <Crown size={12} /> {p.canCast ? 'Провозгласить финал…' : 'Провозгласить'}
                  </button>
                {:else}
                  <button class="btn small {p.canCast ? 'primary' : 'ghost'} mt6" disabled={busy || !p.canCast} on:click={() => act(p.id)}>
                    <Sparkles size={12} /> Сотворить
                  </button>
                {/if}
              </div>
            {/each}
          {:else if tab === 'prayers'}
            <div class="tiny muted mb8">
              Смертные присылают прошения: успейте ответить нужной силой, пока молитва не остыла (30 дней). За ответ — вера, благочестие просителя +4, ропот −6 и +3 смеха. Проигнорированная молитва бьёт по благочестию.
            </div>
            <div class="row wrap mb8">
              <span class="chip tiny">слотов: {g.prayerSlots}</span>
              <span class="chip tiny">отвечено: {g.prayersAnswered || 0}</span>
              <span class="chip tiny">проигнорировано: {g.prayersIgnored || 0}</span>
            </div>
            {#if !prayers.length}
              <div class="panel">
                <div class="tiny muted">Сейчас прошений нет. Смертные ещё не поняли, что можно просить, или уже всё получили. Новая почта придёт в ближайшие дни — а пока загляните в «Народы» и «Силы».</div>
              </div>
            {/if}
            {#each prayers as p (p.id)}
              <div class="prayer-card" class:answered={p.canAnswer}>
                <div class="row wrap">
                  <span class="pc-ico"><Heart size={14} /></span>
                  <b>{p.title}</b>
                  <div class="spacer" />
                  <span class="chip tiny" class:danger-text={p.daysLeft <= 7}><Clock size={10} /> {p.daysLeft} дн.</span>
                </div>
                <div class="tiny muted mt4">{p.text}</div>
                {#if p.flavor}<div class="tiny pc-flavor mt4">{p.flavor}</div>{/if}
                <div class="row wrap mt6">
                  <span class="chip tiny">просит: {p.countryName}</span>
                  <span class="chip gold tiny"><Sparkles size={10} /> {p.powerTitle} · {formatNumber(p.powerCost)}</span>
                  {#if p.powerCooldown > 0}<span class="chip tiny"><Clock size={10} /> {p.powerCooldownLeft > 0 ? `${p.powerCooldownLeft} дн.` : `${p.powerCooldown} дн.`}</span>{/if}
                  <span class="chip teal tiny">награда +{formatNumber(p.rewardFaith)} веры</span>
                  <span class="chip danger tiny">просрочка: благочестие −{p.penaltyPiety}</span>
                </div>
                {#if !p.canAnswer && p.reason}<div class="tiny pc-reason mt4">{p.reason}</div>{/if}
                <button class="btn small {p.canAnswer ? 'primary' : 'ghost'} mt6" disabled={busy || !p.canAnswer} title={p.canAnswer ? `Ответить силой «${p.powerTitle}»` : (p.reason || 'Сейчас недоступно')} on:click={() => answerPrayer(p.id)}>
                  <Heart size={12} /> Услышать молитву
                </button>
              </div>
            {/each}
          {:else if tab === 'countries'}
            <div class="tiny muted mb8">Страны отсортированы по благочестию. Клик по карточке выбирает целью столицу. Благочестие растёт от благословений, пророчеств, соборов, монастырей и чумы, а приносит веру. У каждой страны свой культ — от «Забывших богов» до «Правоверного культа».</div>
            {#if g.chosenPeopleEnabled && !g.chosenCountryId}
              <div class="notice gold-box mb8"><span>Избранный народ ещё не выбран: кликните по стране на карте и нажмите «Избрать избранным народом» в карточке цели.</span></div>
            {/if}
            {#each g.countriesList || [] as c (c.id)}
              <button class="country-row" class:selected={c.selected} on:click={() => pickCountry(c)}>
                <span class="dot" style={`background:${c.color}`}></span>
                <div class="cr-main">
                  <div class="row">
                    <b>{c.name}</b>
                    {#if c.chosen}<span class="chip gold tiny"><Crown size={10} /> избранный</span>{/if}
                    {#if c.avatarHost}<span class="chip gold tiny" title="Здесь стоит аватар"><Crown size={10} /> аватар</span>{/if}
                    {#if c.falseProphet}<span class="chip danger tiny" title="Лжепророк соперника смущает страну">лжепророк</span>{/if}
                    {#if c.covenant}<span class="chip tiny" title="Активный завет"><ScrollText size={10} /> {c.covenant}</span>{/if}
                    {#if c.prayerTitle}<span class="chip gold tiny"><Heart size={10} /> молитва</span>{/if}
                    <div class="spacer" />
                    {#if c.plague}<span class="chip danger tiny"><Biohazard size={10} /> чума</span>{/if}
                    {#if c.wars > 0}<span class="chip danger tiny"><Swords size={10} /> {c.wars}</span>{/if}
                  </div>
                  <div class="tiny muted">{c.archetype} · {c.era}{#if c.eraStage} · {c.eraStage}{/if}{#if c.cult} · {c.cult}{/if}</div>
                  <div class="tiny muted">{formatNumber(c.population)} жителей · святынь: {c.holySites || 0}{#if c.wonderCount} · чудес: {c.wonderCount}{/if}{#if c.pledged > 0} · клятв: {c.pledged}{/if}</div>
                  {#if c.prayerTitle}<div class="tiny gold-text mt4">просит: «{c.prayerTitle}»</div>{/if}
                  <div class="row mt4">
                    <span class="tiny gold-text">благочестие {formatFloat(c.piety, 1)}</span>
                    <div class="spacer" />
                    <span class="tiny muted">армия {formatNumber(c.army)}</span>
                  </div>
                  <div class="bar gold mt4"><i style={`width:${Math.max(0, Math.min(100, c.piety))}%`} /></div>
                </div>
              </button>
            {/each}
          {:else if tab === 'covenants'}
            <div class="tiny muted mb8">
              Завет — договор бога со страной на 60 дней. Выберите страну на карте и предложите ей один из трёх заветов: за исполнение — +30 веры, +10 благочестия стране и +5 смеха; за нарушение — благочестие −8 и ропот +3. Печать завета стоит 20 веры, одновременно можно вести не больше {g.covenantSlots || 2} заветов.
            </div>
            <div class="row wrap mb8">
              <span class="chip gold tiny">заключено: {g.covenantsSealed || 0}</span>
              <span class="chip teal tiny">исполнено: {g.covenantsFulfilled || 0}</span>
              <span class="chip danger tiny">нарушено: {g.covenantsBroken || 0}</span>
              <span class="chip tiny">активных: {g.covenants?.length || 0} / {g.covenantSlots || 2}</span>
            </div>
            {#if g.covenants?.length}
              <div class="log-title tiny muted">АКТИВНЫЕ ЗАВЕТЫ</div>
              {#each g.covenants as cov (cov.id)}
                <div class="power-card" class:locked={!cov.onTrack}>
                  <div class="pc-head">
                    <span class="pc-ico"><ScrollText size={14} /></span>
                    <b>{cov.title} · {cov.countryName}</b>
                    <div class="spacer" />
                    <span class="chip tiny"><Clock size={10} /> {cov.daysLeft} дн.</span>
                  </div>
                  <div class="tiny muted mt4">{cov.condition}</div>
                  <div class="row wrap mt6">
                    <span class="chip tiny" class:danger-text={!cov.onTrack} class:teal-text={cov.onTrack}>{#if cov.onTrack}<Check size={10} />{/if} {cov.progressText}</span>
                    <span class="chip gold tiny">награда: {g.covenantReward}</span>
                  </div>
                </div>
              {/each}
            {/if}
            <div class="log-title tiny muted mt10">ПРЕДЛОЖЕНИЯ {g.target?.isCountry ? '· ' + g.target.title : ''}</div>
            {#if !g.target?.isCountry}
              <div class="panel"><div class="tiny muted">Кликните по гексу страны на карте — небеса предложат ей три завета на выбор.</div></div>
            {:else if !g.covenantOffers?.length}
              <div class="panel"><div class="tiny muted">Для этой страны сейчас нет подходящих заветов (например, у неё нет городов для завета верности).</div></div>
            {:else}
              {#each g.covenantOffers as off (off.kind)}
                <div class="power-card" class:locked={!off.canSeal}>
                  <div class="pc-head">
                    <span class="pc-ico"><ScrollText size={14} /></span>
                    <b>{off.title}</b>
                    <div class="spacer" />
                    <span class="chip gold tiny"><Sparkles size={10} /> {formatNumber(off.costFaith || 20)}</span>
                  </div>
                  <div class="tiny muted mt4">Условие: {off.condition}</div>
                  <div class="tiny pc-flavor mt4">Награда: {off.reward} · нарушение: {g.covenantFailure}</div>
                  {#if !off.canSeal && off.reason}<div class="tiny pc-reason mt4">{off.reason}</div>{/if}
                  <button class="btn small {off.canSeal ? 'primary' : 'ghost'} mt6" disabled={busy || !off.canSeal} title={off.reason || 'Заключить завет'} on:click={() => sealCovenant(g.target.countryId, off.kind)}>
                    <ScrollText size={12} /> Заключить завет
                  </button>
                </div>
              {/each}
            {/if}
          {:else if tab === 'court'}
            <div class="tiny muted mb8">
              Небесный суд собирает души смертных: чем больше населения, эпидемий и войн в мире, тем щедрее жатва. За души суд посылает в выбранную страну великого человека — мудреца, пророка или воителя.
            </div>
            <div class="row wrap mb8">
              <span class="chip gold tiny"><Sparkles size={10} /> душ: {formatFloat(g.souls || 0, 1)}</span>
              <span class="chip teal tiny">+{formatFloat(g.soulsPerDay || 0, 2)}/д</span>
              <span class="chip tiny">собрано за партию: {formatNumber(g.soulsEarned || 0)}</span>
              <span class="chip tiny">послано: {g.prodigiesSent || 0}</span>
            </div>
            {#if !g.target?.isCountry}
              <div class="panel"><div class="tiny muted">Кликните по гексу страны на карте — туда Небесный суд и пошлёт великого человека.</div></div>
            {/if}
            {#each g.prodigies || [] as pr (pr.id)}
              <div class="power-card" class:locked={!pr.canSend}>
                <div class="pc-head">
                  <span class="pc-ico"><Crown size={14} /></span>
                  <b>{pr.title}</b>
                  <div class="spacer" />
                  <span class="chip gold tiny" title="Цена в душах"><Sparkles size={10} /> {formatNumber(pr.cost)} душ</span>
                  {#if pr.cooldown > 0}<span class="chip tiny" title="Кулдаун"><Clock size={10} /> {pr.cooldownLeft > 0 ? pr.cooldownLeft + ' дн.' : pr.cooldown + ' дн.'}</span>{/if}
                </div>
                <div class="tiny muted mt4">{pr.description}</div>
                <div class="tiny pc-flavor mt4">{pr.effectText}</div>
                {#if !pr.canSend && pr.reason}<div class="tiny pc-reason mt4">{pr.reason}</div>{/if}
                <button class="btn small {pr.canSend ? 'primary' : 'ghost'} mt6" disabled={busy || !pr.canSend} title={pr.reason || 'Послать великого человека в выбранную страну'} on:click={() => sendProdigy(pr.id, g.target?.countryId || '')}>
                  <Crown size={12} /> Послать
                </button>
              </div>
            {/each}
          {:else if tab === 'commandments'}
            <div class="tiny muted mb8">Заповеди — божественные цели. За каждую дают веру; выполненные остаются в летописи.</div>
            {#each g.commandments || [] as cm (cm.id)}
              <div class="cmd-card" class:done={cm.done}>
                <div class="row">
                  <b class="small"><span class="cmd-check" class:done={cm.done}>{#if cm.done}<Check size={12} />{/if}</span> {cm.title}</b>
                  <div class="spacer" />
                  <span class="chip gold tiny">+{cm.rewardFaith} веры</span>
                </div>
                <div class="tiny muted mt4">{cm.description}</div>
                <div class="row mt6">
                  <span class="tiny muted">{cm.progressText}</span>
                  <div class="spacer" />
                  <span class="tiny">{cm.progress}/{cm.goal}</span>
                </div>
                <div class="bar mt4" class:green={cm.done} class:gold={!cm.done}>
                  <i style={`width:${cm.goal > 0 ? Math.min(100, (cm.progress / cm.goal) * 100) : 0}%`} />
                </div>
              </div>
            {/each}
          {:else if tab === 'feats'}
            <div class="tiny muted mb8">Заслуги канцелярии — божественные свершения. Каждая даёт веру один раз и остаётся в послужном списке.</div>
            <div class="row wrap mb8">
              <span class="chip gold tiny">заслуг: {g.featsDone || 0} / {g.featsTotal || 32}</span>
              {#if g.plaguesHealed > 0}<span class="chip tiny">чума исцелена: {g.plaguesHealed}</span>{/if}
            </div>
            {#each g.feats || [] as f (f.id)}
              <div class="cmd-card" class:done={f.done}>
                <div class="row">
                  <b class="small"><span class="cmd-check" class:done={f.done}>{#if f.done}<Check size={12} />{/if}</span> {f.title}</b>
                  <div class="spacer" />
                  <span class="chip gold tiny">+{f.rewardFaith} веры</span>
                </div>
                <div class="tiny muted mt4">{f.description}</div>
                <div class="row mt6">
                  <span class="tiny muted">{f.progressText}</span>
                  <div class="spacer" />
                  <span class="tiny">{f.progress}/{f.goal}</span>
                </div>
                <div class="bar mt4" class:green={f.done} class:gold={!f.done}>
                  <i style={`width:${f.goal > 0 ? Math.min(100, (f.progress / f.goal) * 100) : 0}%`} />
                </div>
              </div>
            {/each}
          {:else}
            <div class="log-title tiny muted">ДЕЯНИЯ БОГА</div>
            {#if !g.history?.length}<div class="tiny muted mb8">Вы ещё ничего не сотворили. Самое время начать.</div>{/if}
            {#each [...(g.history || [])].reverse() as h, i (i)}
              <div class="log-row">
                <span class="chip tiny">{h.day}</span>
                <div><b class="tiny gold-text">{h.title}</b><div class="tiny muted">{h.text}</div></div>
              </div>
            {/each}
            <div class="log-title tiny muted mt10">ЛЕТОПИСЬ МИРА</div>
            {#each [...(g.chronicle || [])].reverse() as ch, i (i)}
              <div class="log-row">
                <span class="chip tiny">{ch.time}</span>
                <div class="tiny muted">{ch.text}</div>
              </div>
            {/each}
          {/if}
        </div>
      </aside>
    </main>

    <footer class="status">
      <div class="status-left">
        <span class="muted">Клик по гексу — выбрать цель · Пробел — пауза · F5 — сохранить · F10 — настройки · F1 — справка</span>
      </div>
      <div class="hints muted tiny">Стран: {g.countries} · населения: {formatNumber(g.worldPopulation)} · чудес: {g.miraclesCast} · кар: {g.cursesCast} · заслуг: {g.featsDone || 0}/{g.featsTotal || 32} · войн: {g.worldWars}</div>
    </footer>
  </div>

  {#if confirmPower}
    <div class="overlay" style="z-index:85">
      <div class="glass modal" style="width:640px">
        <div class="modal-head"><h2><Crown size={20} /> {confirmPower.title}: вы уверены?</h2></div>
        <div class="modal-body">
          <p class="ending-text">{confirmPower.description}</p>
          <p class="tiny pc-flavor">«{confirmPower.flavor}»</p>
          <div class="row wrap mt10">
            <span class="chip gold tiny"><Sparkles size={11} /> цена: {formatNumber(confirmPower.cost)} веры</span>
            <span class="chip tiny">цель: весь мир</span>
            <span class="chip tiny">финал останется в летописи</span>
          </div>
          <div class="tiny gold-text mt10"><AlertTriangle size={12} /> Финал затронет все страны сразу. После него можно продолжить песочницу — или начать новый мир.</div>
        </div>
        <div class="modal-foot">
          <button class="btn ghost" on:click={() => (confirmPower = null)}>Отмена</button>
          <button class="btn primary" disabled={busy} on:click={confirmFinal}><Crown size={15} /> Провозгласить «{confirmPower.title}»</button>
        </div>
      </div>
    </div>
  {/if}

  {#if g.scenarioResult && !g.scenarioResultDismissed}
    <div class="overlay" style="z-index:88">
      <div class="glass modal" style="width:700px">
        <div class="modal-head"><h2><Target size={20} /> {g.scenarioResultTitle}</h2></div>
        <div class="modal-body">
          <p class="ending-text">{g.scenarioResultText}</p>
          <div class="row wrap mt12">
            <span class="chip tiny">сценарий: {g.scenarioTitle}</span>
            <span class="chip gold tiny">итог: {g.scenarioResult === 'won' ? 'исполнен' : 'провален'}</span>
            {#if g.scenarioEndDay}<span class="chip tiny">день {g.scenarioEndDay}</span>{/if}
            <span class="chip tiny">соперник: {formatFloat(g.rivalFavor || 0, 0)}%</span>
          </div>
        </div>
        <div class="modal-foot">
          <button class="btn ghost" on:click={onleave}>В главное меню</button>
          <button class="btn primary" on:click={dismissScenario}>Продолжить песочницу <Check size={15} /></button>
        </div>
      </div>
    </div>
  {/if}

  {#if g.ending}
    <div class="overlay" style="z-index:90">
      <div class="glass modal" style="width:760px">
        <div class="modal-head"><h2><Crown size={20} /> {g.endingTitle}</h2></div>
        <div class="modal-body">
          <p class="ending-text">{g.endingText}</p>
          <div class="row wrap mt12">
            <span class="chip gold tiny">день {g.endingDay}</span>
            <span class="chip tiny">чудес: {g.miraclesCast}</span>
            <span class="chip tiny">молитв: {g.prayersAnswered || 0}</span>
            <span class="chip tiny">заслуг: {g.featsDone || 0}/{g.featsTotal || 32}</span>
            <span class="chip tiny">ранг: {g.rankTitle}</span>
            <span class="chip tiny">стран: {g.countries}</span>
          </div>
        </div>
        <div class="modal-foot">
          <button class="btn ghost" on:click={onleave}>В главное меню</button>
          <button class="btn primary" on:click={dismissEnding}>Продолжить песочницу <Check size={15} /></button>
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  .boot { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; }
  .boot-title { font-family: var(--font-display); font-weight: 700; font-size: 22px; letter-spacing: 0.04em; }
  .god-screen { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 10px 12px 8px; gap: 10px; }

  .header { display: flex; align-items: center; gap: 14px; padding: 9px 14px; flex-shrink: 0; }
  .brand { display: flex; align-items: center; gap: 10px; min-width: 270px; max-width: 400px; flex-shrink: 0; }
  .brand-text { min-width: 0; }
  .logo { width: 40px; height: 40px; border-radius: 12px; display: flex; align-items: center; justify-content: center; flex-shrink: 0; box-shadow: 0 6px 18px rgba(0, 0, 0, 0.35); }
  .god-logo { background: linear-gradient(150deg, #f6cd72, #b9832f); color: #211607; }
  .country-name { font-family: var(--font-display); font-weight: 700; font-size: 15px; line-height: 1.15; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .motto { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .date-block { display: flex; flex-direction: column; gap: 4px; padding-left: 10px; border-left: 1px solid var(--border); }
  .date-label { display: flex; align-items: center; gap: 6px; font-weight: 800; font-size: 13.5px; white-space: nowrap; }
  .date-label :global(svg) { color: var(--accent); }
  .speed-row { display: flex; align-items: center; gap: 4px; }
  .speed-pips { display: flex; gap: 4px; align-items: center; margin: 0 2px; }
  .pip { width: 9px; height: 9px; border-radius: 50%; border: none; padding: 0; background: rgba(255, 255, 255, 0.14); cursor: pointer; }
  .pip.on { background: linear-gradient(180deg, #f2c35f, #d49a32); box-shadow: 0 0 8px rgba(232, 178, 74, 0.55); }
  .day-num { margin-left: 4px; white-space: nowrap; }
  .play-btn { width: 44px; height: 44px; border-radius: 13px; border: 1px solid rgba(140, 240, 226, 0.55); background: linear-gradient(180deg, #4ccbbd, #2f9e92); color: #05201e; display: flex; align-items: center; justify-content: center; cursor: pointer; flex-shrink: 0; box-shadow: 0 6px 20px rgba(63, 182, 168, 0.3); }
  .play-btn:hover { filter: brightness(1.1); }
  .play-btn.playing { background: linear-gradient(180deg, #f2c35f, #d49a32); border-color: rgba(255, 225, 150, 0.6); color: #2a1b03; }
  .faith-block { flex: 1; min-width: 230px; max-width: 380px; padding: 5px 10px; border-radius: 11px; border: 1px solid rgba(232, 178, 74, 0.32); background: rgba(232, 178, 74, 0.055); }
  .nav { display: flex; align-items: center; gap: 4px; margin-left: auto; flex-wrap: nowrap; }
  .nav-btn { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; min-width: 40px; height: 42px; padding: 4px 6px; border-radius: 10px; border: 1px solid transparent; background: transparent; color: var(--muted); cursor: pointer; font-size: 9px; font-weight: 700; transition: all 0.15s ease; }
  .nav-btn:hover { background: rgba(255, 255, 255, 0.06); color: var(--text); border-color: var(--border); }
  .nav-btn.accent { color: #ffe1a1; background: rgba(232, 178, 74, 0.14); border-color: rgba(232, 178, 74, 0.3); }
  @media (max-width: 1460px) {
    .header { gap: 8px; padding: 8px 10px; }
    .brand { min-width: 200px; max-width: 300px; }
    .motto { display: none; }
  }
  @media (max-width: 1200px) {
    .date-block { display: none; }
    .faith-block { min-width: 190px; }
  }

  .main { flex: 1; min-height: 0; display: flex; gap: 10px; }
  .map-panel { flex: 1; min-width: 0; display: flex; flex-direction: column; padding: 10px 12px 8px; overflow: hidden; }
  .map-head { display: flex; align-items: center; gap: 10px; flex-shrink: 0; margin-bottom: 4px; }
  .map-title { display: flex; align-items: center; gap: 6px; font-size: 10.5px; font-weight: 800; letter-spacing: 0.12em; color: var(--muted); white-space: nowrap; }
  .mode-switch { display: flex; gap: 2px; background: rgba(0, 0, 0, 0.25); border: 1px solid var(--border); border-radius: 9px; padding: 2px; }
  .mode-btn { border: none; background: transparent; color: var(--muted); font-size: 11.5px; font-weight: 700; padding: 4px 9px; border-radius: 7px; cursor: pointer; }
  .mode-btn:hover { color: var(--text); }
  .mode-btn.active { background: linear-gradient(180deg, rgba(63, 182, 168, 0.9), rgba(42, 140, 130, 0.9)); color: #04201d; }
  .map-zoom { display: flex; align-items: center; gap: 4px; }
  .map-area { position: relative; flex: 1; min-height: 0; border-radius: 14px; overflow: hidden; background: radial-gradient(ellipse at 50% 40%, rgba(30, 54, 82, 0.45), rgba(8, 13, 21, 0.55)); border: 1px solid rgba(120, 160, 200, 0.1); }
  .map-legend { text-align: center; font-size: 11px; color: var(--muted-2); padding-top: 5px; flex-shrink: 0; }
  .god-msg { position: absolute; left: 50%; transform: translateX(-50%); bottom: 14px; z-index: 25; max-width: 86%; padding: 9px 14px; border-radius: 12px; border: 1px solid rgba(232, 178, 74, 0.55); background: rgba(20, 26, 38, 0.95); color: var(--text); font-size: 12.5px; font-weight: 700; box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45); }
  .god-msg.danger-box { border-color: rgba(227, 106, 106, 0.6); color: #ffe1d8; }

  .sidebar { width: 460px; flex-shrink: 0; display: flex; flex-direction: column; overflow: hidden; }
  .god-side { border-color: rgba(232, 178, 74, 0.22); }
  .side-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 11px 13px 5px; flex-shrink: 0; }
  .side-title { font-size: 10.5px; font-weight: 800; letter-spacing: 0.12em; color: var(--accent); }
  .pantheon-strip { padding: 0 12px 6px; flex-shrink: 0; }
  .side-scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 4px 12px 12px; }

  .target-card { margin: 4px 12px 6px; padding: 9px 11px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); flex-shrink: 0; }
  .target-card.selected { border-color: rgba(232, 178, 74, 0.45); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }
  .target-name { font-family: var(--font-display); font-weight: 700; font-size: 15px; margin-top: 3px; line-height: 1.2; }

  .god-tabs { display: grid; grid-template-columns: repeat(4, 1fr); gap: 4px; padding: 2px 12px 6px; flex-shrink: 0; }
  .gtab { display: flex; align-items: center; justify-content: center; gap: 5px; padding: 5px 4px; border-radius: 9px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); color: var(--muted); font-size: 10.5px; font-weight: 800; cursor: pointer; white-space: nowrap; overflow: hidden; }
  .gtab:hover { color: var(--text); border-color: var(--border-strong); }
  .gtab.active { color: var(--text); border-color: rgba(232, 178, 74, 0.65); background: var(--accent-soft); }
  .gtab :global(svg) { color: var(--accent); flex-shrink: 0; }

  .cat-row { display: flex; flex-wrap: wrap; gap: 5px; margin-bottom: 8px; }
  .fchip { padding: 4px 9px; border-radius: 99px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); cursor: pointer; font-weight: 700; font-size: 10.5px; }
  .fchip:hover { color: var(--text); }
  .fchip.active { border-color: rgba(232, 178, 74, 0.7); background: var(--accent-soft); color: var(--text); }

  .power-card { padding: 9px 10px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); margin-bottom: 8px; }
  .power-card.final { border-color: rgba(232, 178, 74, 0.45); background: linear-gradient(155deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }
  .power-card.locked { opacity: 0.86; }
  .pc-head { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
  .pc-head b { font-family: var(--font-display); font-size: 13px; }
  .pc-ico { display: inline-flex; color: var(--accent); }
  .pc-flavor { color: var(--muted-2); font-style: italic; line-height: 1.35; }
  .pc-reason { color: #e6b86a; line-height: 1.35; }
  .power-card .btn { align-self: flex-start; }
  .base-cost { opacity: 0.6; margin-left: 4px; font-weight: 500; }
  .god-input { flex: 1; min-width: 140px; padding: 6px 9px; border-radius: 9px; border: 1px solid var(--border-strong); background: rgba(8, 12, 18, 0.55); color: var(--text); font-size: 12px; outline: none; }
  .god-input:focus { border-color: rgba(232, 178, 74, 0.7); }

  .prayer-card { padding: 9px 10px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); margin-bottom: 8px; }
  .prayer-card.answered { border-color: rgba(232, 178, 74, 0.5); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }

  .country-row { width: 100%; display: flex; align-items: flex-start; gap: 9px; text-align: left; padding: 8px 9px; margin-bottom: 6px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.022); color: var(--text); cursor: pointer; }
  .country-row:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.045); }
  .country-row.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(255, 255, 255, 0.02)); }
  .country-row .dot { width: 12px; height: 12px; border-radius: 50%; margin-top: 3px; flex-shrink: 0; box-shadow: 0 0 0 2px rgba(0, 0, 0, 0.25); }
  .cr-main { flex: 1; min-width: 0; }

  .cmd-card { padding: 9px 10px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); margin-bottom: 7px; }
  .cmd-card.done { border-color: rgba(94, 211, 155, 0.45); background: rgba(94, 211, 155, 0.06); }
  .cmd-check { display: inline-flex; align-items: center; justify-content: center; width: 15px; height: 15px; border-radius: 50%; border: 1px solid var(--border-strong); vertical-align: -2px; margin-right: 3px; color: #062017; }
  .cmd-check.done { background: #5ed39b; border-color: #5ed39b; }

  .log-title { font-weight: 800; letter-spacing: 0.1em; margin: 4px 0 6px; }
  .log-row { display: flex; gap: 7px; align-items: flex-start; padding: 5px 0; border-bottom: 1px dashed rgba(255, 255, 255, 0.06); }
  .log-row > div { min-width: 0; line-height: 1.4; }

  .status { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 5px 14px; border-radius: 10px; background: rgba(14, 22, 35, 0.7); border: 1px solid var(--border); font-size: 12px; flex-shrink: 0; }
  .status-left { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hints { white-space: nowrap; }
  .ending-text { font-size: 14.5px; line-height: 1.65; }
  .mt4 { margin-top: 4px; }
  .mt6 { margin-top: 6px; }
  .mt8 { margin-top: 8px; }
  .mt10 { margin-top: 10px; }
  .mt12 { margin-top: 12px; }
  .mb8 { margin-bottom: 8px; }
  @media (max-width: 1180px) {
    .sidebar { width: 380px; }
    .hints { display: none; }
  }
</style>
