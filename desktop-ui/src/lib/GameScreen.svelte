<script lang="ts">
  import {
    Play, Pause, Users, BookOpen, FlaskConical, Store, Scale, Globe2, Save, CircleHelp,
    Minus, Plus, RotateCcw, Map as MapIcon, CalendarDays, Swords, AlertTriangle, Sparkles, Coins, Landmark, ChevronRight, Trophy, Settings, Crown, Flame, Hammer, Tent, Castle, Compass, Factory, Activity, Layers, ChevronDown
  } from 'lucide-svelte';
  import HexMap from './HexMap.svelte';
  import ProvincePanel from './ProvincePanel.svelte';
  import OverviewPanel from './OverviewPanel.svelte';
  import BattleWindow from './BattleWindow.svelte';
  import AdvisorBar from './AdvisorBar.svelte';
  import MentorBar from './MentorBar.svelte';
  import { api, formatNumber, formatFloat } from './api';

  // 0.34: будущие эпохи и слои прячем в выпадающее меню «Эпохи», чтобы
  // в шапке остались только основные кнопки. Клавиши-стрелки работают как раньше.
  let eraMenuOpen = false;
  const eraItems: any[] = [
    { id: 'stoneage', label: 'Первый огонь', icon: Flame, key: '0', era: 'stone', title: 'Каменный век: стадии, тотем, шаман, охота, племена и пещеры (0)' },
    { id: 'bronze', label: 'Бронза и клинопись', icon: Hammer, key: 'F2', era: 'bronze', title: 'Бронзовый век: стадии, писец, таблички, колесницы и караваны (F2)' },
    { id: 'antiquity', label: 'Мрамор и форум', icon: Landmark, key: 'F3', era: 'antiquity', title: 'Античность: полисы, философские школы, шедевры, триумфы и посольства (F3)' },
    { id: 'medieval', label: 'Крест, замок и чума', icon: Castle, key: 'F6', era: 'medieval', title: 'Средневековье: путь короны, твердыни, турниры, ярмарки и Чёрная смерть (F6)' },
    { id: 'earlymodern', label: 'Порох и типографии', icon: Compass, key: 'F7', era: 'early_modern', title: 'Раннее Новое время: институты, займы, экспедиции и ересь (F7)' },
    { id: 'industrial', label: 'Пар и сталь', icon: Factory, key: 'F9', era: 'industrial', title: 'Индустриальная эра: предприятия, железные дороги и рабочий вопрос (F9)' },
    { id: 'anxiety', label: 'Век тревог', icon: Activity, key: 'T', era: 'industrial', layer: true, title: 'Экономический цикл, тревожность, трудовые споры, санитария и движения (T)' },
    { id: 'arena', label: 'Мировая арена', icon: Globe2, key: 'M', era: 'industrial', layer: true, title: 'Великие державы, сферы влияния, кризисы, мировые войны и конференции (M)' },
    { id: 'power', label: 'Города и власть', icon: Scale, key: 'F8', era: 'all', layer: true, title: 'Верность городов, бунты, восстания, свержение власти, коррупция и смута (F8)' },
    { id: 'dynasty', label: 'Корона и кровь', icon: Crown, key: '9', era: 'all', layer: true, title: 'Династия, наследники, заговоры и унии (9)' },
    { id: 'tribes', label: 'Племена и союзы', icon: Tent, key: 'F4', era: 'all', layer: true, title: 'Поручения, клятвы дружбы, Великие племена, обычаи и набеги (F4)' },
  ];
  $: currentEraItem = eraItems.find((i: any) => !i.layer && i.era === state?.eraKey) || eraItems[0];

  export let state: any;
  export let world: any;
  export let onopen: (name: string, payload?: any) => void;
  export let onhelp: () => void;
  export let onsettings: () => void;

  let hexMap: HexMap;
  let mode = 'Страны';
  const modes = ['Страны', 'Рельеф', 'Население', 'Доход', 'Снабжение'];
  const modeLegend: Record<string, string> = {
    'Страны': 'цвет гекса — страна · штриховка — оккупация · фиолетовый — племя · плашка с числом — полк',
    'Рельеф': 'цвет гекса — местность · синие оттенки — море',
    'Население': 'население гекса: синий — мало · жёлтый — средне · красный — много',
    'Доход': 'доход с гекса: синий — низкий · жёлтый — средний · красный — высокий',
    'Снабжение': 'снабжение из столицы: зелёный — в радиусе (2 + эпоха), красный — вне радиуса; дорога сокращает путь на 2',
  };

  $: stats = state?.stats;
  $: selectedArmyMarker = (state?.markers || []).find((m: any) => m.selected);
  let battleOpen = false;
  let lastBattleId = '';
  $: activeBattle = state?.battle;
  $: if (activeBattle?.id && activeBattle.id !== lastBattleId) {
    lastBattleId = activeBattle.id;
    battleOpen = true;
  }
  $: if (!activeBattle && lastBattleId) {
    lastBattleId = '';
    battleOpen = false;
  }

  let mapMsg = '';
  $: if (!state?.selectedArmy && mapMsg) mapMsg = '';
  async function orderArmy(q: number, r: number) {
    const res = await api.orderSelectedArmy(q, r);
    if (res && res.ok === false) {
      mapMsg = String(res.message || 'Туда нельзя пройти').replace(/^!\s*/, '');
    } else {
      mapMsg = '';
    }
  }
  async function onSelectTile(e: CustomEvent) {
    const { q, r } = e.detail;
    mapMsg = '';
    await api.selectTile(q, r);
  }
  async function onMarkerClick(e: CustomEvent) {
    const m = e.detail;
    if (m.selected) {
      mapMsg = '';
      await api.clearArmySelection();
      return;
    }
    if (m.playerArmyId) {
      mapMsg = '';
      await api.selectArmy(m.playerArmyId);
      return;
    }
    if (state.selectedArmy) {
      await orderArmy(m.q, m.r);
      return;
    }
    mapMsg = '';
    await api.selectTile(m.q, m.r);
  }
  async function onOrderMove(e: CustomEvent) {
    const { q, r } = e.detail;
    await orderArmy(q, r);
  }
  async function save() {
    try { await api.saveGame(); } catch (e) { console.error(e); }
  }
  function openBuild(q: number, r: number) {
    onopen('build', { q, r });
  }
  function pickArmy(id: string) {
    api.selectArmy(id);
  }
</script>

<div class="game" on:click={() => { if (eraMenuOpen) eraMenuOpen = false; }}>
  <!-- Шапка -->
  <header class="glass header">
    <div class="brand">
      <div class="logo" style={`background:${state.playerColor}`}>{state.playerName.slice(0, 1)}</div>
      <div class="brand-text">
        <div class="country-name">{state.playerName}</div>
        <div class="stats-line">
          <span title="Естественный прирост в день"><Users size={12} /> {formatNumber(stats.population)} <span class="tiny" class:green-text={(stats.popGrowth || 0) >= 0} class:danger-text={(stats.popGrowth || 0) < 0}>{stats.popGrowth >= 0 ? '+' : ''}{formatFloat(stats.popGrowth || 0, 1)}/д</span></span>
          <span><Landmark size={12} /> {formatNumber(stats.gdp)}</span>
          <span><Coins size={12} /> {formatNumber(stats.treasury)}</span>
          <span class="gold-text"><Sparkles size={12} /> {Math.round(stats.laugh)}</span>
          {#if stats.warCount > 0}<span class="chip danger tiny"><Swords size={11} /> {stats.warCount}</span>{/if}
          {#if stats.crises > 0}<span class="chip gold tiny"><AlertTriangle size={11} /> {stats.crises}</span>{/if}
        </div>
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

    <div class="era-block">
      <div class="row"><span class="chip gold"><Sparkles size={12} /> {state.era}</span><div class="spacer" /></div>
      <button class="research" class:idle={!state.research?.name} on:click={() => onopen('science')} title={state.research?.idle ? 'Наука простаивает — откройте древо и выберите технологию (3)' : 'Открыть древо наук'}>
        {#if state.research?.name}
          <div class="row tiny"><span class="muted">Наука:</span><b class="teal-text research-name">{state.research.name}</b><div class="spacer" /><span class="muted">{state.research.percent}%</span></div>
          <div class="bar mt4"><i style={`width:${state.research.percent}%`} /></div>
          {#if state.research.queueLen}
            <div class="tiny muted mt2">в очереди: {state.research.queueLen}{#if state.research.nextName} · далее «{state.research.nextName}»{/if}</div>
          {/if}
        {:else}
          <div class="row tiny"><b class="idle-title"><AlertTriangle size={11} /> Наука простаивает</b><div class="spacer" /><span class="tiny muted">выбрать (3)</span></div>
          {#if state.research?.hintName}
            <div class="tiny teal-text research-name idle-hint" title={state.research.hintDescription}>Совет: {state.research.hintName}</div>
          {:else}
            <div class="tiny muted">Нажмите, чтобы выбрать технологию</div>
          {/if}
          <div class="bar mt4"><i style="width:0%" /></div>
        {/if}
      </button>
    </div>

    <button class="play-btn" class:playing={state.playing} on:click={() => api.togglePlay()} title={state.playing ? 'Пауза (Пробел)' : 'Играть (Пробел)'}>
      {#if state.playing}<Pause size={20} />{:else}<Play size={20} />{/if}
    </button>

    <nav class="nav">
      <button class="nav-btn" on:click={() => onopen('states')} title="Сословия и власть (1)"><Users size={17} /><span>Сословия</span></button>
      <button class="nav-btn" on:click={() => onopen('chronicle')} title="Хроника (2)"><BookOpen size={17} /><span>Хроника</span></button>
      <button class="nav-btn" on:click={() => onopen('science')} title="Наука и мутации (3)"><FlaskConical size={17} /><span>Наука</span></button>
      <button class="nav-btn" on:click={() => onopen('market')} title="Рынок и склад (4)"><Store size={17} /><span>Рынок</span></button>
      <button class="nav-btn" on:click={() => onopen('laws')} title="Законы (5)"><Scale size={17} /><span>Законы</span></button>
      <button class="nav-btn accent" on:click={() => onopen('diplomacy')} title="Дипломатия и войска (6)"><Globe2 size={17} /><span>Дипломатия</span></button>
      <button class="nav-btn" on:click={() => onopen('almanac')} title="Альманах: праздники, чудеса, изобретения, достижения (8)"><Trophy size={17} /><span>Альманах</span></button>
      <div class="era-menu">
        <button class="nav-btn accent" class:open={eraMenuOpen} on:click|stopPropagation={() => (eraMenuOpen = !eraMenuOpen)} title="Эпохи и окна державы: Первый огонь (0), Бронза (F2), Античность (F3), Племена (F4), Средневековье (F6)…">
          <svelte:component this={currentEraItem.icon} size={17} /><span>Эпохи</span><ChevronDown size={11} class="era-caret" />
        </button>
        {#if eraMenuOpen}
          <div class="era-pop glass" role="menu" on:click|stopPropagation>
            <div class="era-pop-title">Эпохи и слои державы</div>
            {#each eraItems as item (item.id)}
              <button class="era-item" class:current={!item.layer && item.era === state.eraKey} role="menuitem" on:click={() => { eraMenuOpen = false; onopen(item.id); }} title={item.title}>
                <span class="era-item-ico"><svelte:component this={item.icon} size={15} /></span>
                <span class="era-item-text"><b>{item.label}</b>{#if !item.layer && item.era === state.eraKey}<i class="tiny gold-text">текущая эпоха</i>{/if}</span>
                <span class="era-key">{item.key}</span>
              </button>
            {/each}
          </div>
        {/if}
      </div>
      <button class="nav-btn" on:click={save} title="Сохранить (F5)"><Save size={17} /></button>
      <button class="nav-btn" on:click={onsettings} title="Настройки игры (F10)"><Settings size={17} /></button>
      <button class="nav-btn" on:click={onhelp} title="Справка (F1)"><CircleHelp size={17} /></button>
    </nav>
  </header>

  <!-- Наставник (0.34): первые шаги новичка -->
  <MentorBar mentor={state.mentor} onopen={onopen} />

  <!-- Гусиный советник (0.18): что горит и куда нажать -->
  {#if state.advisor?.length}
    <AdvisorBar tips={state.advisor} onopen={onopen} />
  {/if}

  <!-- 0.39: авто-пауза при угрозе -->
  {#if !state.playing && state.autoPauseReason}
    <div class="auto-pause glass">
      <Pause size={14} />
      <span>{state.autoPauseReason}</span>
      <div class="spacer" />
      <button class="btn small primary" on:click={() => api.togglePlay()}><Play size={13} /> Продолжить</button>
    </div>
  {/if}

  <!-- Карта + провинция -->
  <main class="main">
    <section class="glass map-panel">
      <div class="map-head">
        <div class="map-title"><MapIcon size={14} /> КАРТА МИРА</div>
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
        <HexMap bind:this={hexMap} {world} {state} {mode} on:tileclick={onSelectTile} on:markerclick={onMarkerClick} on:ordermove={onOrderMove} />
        {#if state.selectedArmy}
          <div class="army-hint">
            <Swords size={14} />
            <span>
              Полк «<b>{selectedArmyMarker?.armyName || 'полк'}</b>» выбран — кликните гекс на карте, чтобы отдать приказ
              {#if selectedArmyMarker?.moving && selectedArmyMarker?.hasDest}
                · в пути: до шага {selectedArmyMarker.daysLeft} дн., цель ({selectedArmyMarker.destQ}; {selectedArmyMarker.destR})
              {/if}
              {#if !state.playing}
                · <span class="gold-text">пауза — нажмите Пробел, чтобы полк пошёл</span>
              {/if}
              <span class="hint-dots"> · <i class="dot-ok" /> можно идти · <i class="dot-bad">✕</i> нельзя</span>
            </span>
            <button class="btn danger small" on:click={() => api.clearArmySelection()}>Esc — отмена</button>
          </div>
        {/if}
        {#if mapMsg}
          <div class="map-msg"><AlertTriangle size={14} /> {mapMsg}</div>
        {/if}
      </div>
      <div class="map-legend">{modeLegend[mode]}</div>
    </section>

    <aside class="glass sidebar">
      <div class="side-head">
        <span class="side-title">ПРОВИНЦИЯ</span>
        {#if state.selected}
          <button class="btn ghost small" on:click={() => api.clearTile()} title="Снять выбор гекса">Обзор державы <ChevronRight size={13} /></button>
        {/if}
      </div>
      <div class="side-scroll">
        {#if state.selected}
          <ProvincePanel {state} onopenbuild={openBuild} onselectarmy={pickArmy} />
        {:else}
          <OverviewPanel {state} {onopen} />
        {/if}
      </div>
    </aside>
  </main>

  <!-- Строка состояния -->
  <footer class="status">
    <div class="status-left">
      {#if state.selectedArmy}
        <span class="gold-text">Полк выбран: кликните гекс на карте, чтобы отдать приказ · Esc — отмена выбора</span>
      {:else if state.selected}
        <span class="muted">Гекс ({state.selected.q}; {state.selected.r}) · {state.selected.ownerName}{#if state.selected.isTribe} · племя «{state.selected.tribe?.name}»{/if}</span>
      {:else}
        <span class="muted">Выберите гекс на карте, чтобы управлять провинцией</span>
      {/if}
    </div>
    <div class="hints muted tiny">Пробел — пауза · 1–9 и 0 — окна · F2 — Бронза · F3 — Античность · F4 — Племена · F5 — сохранить · F10 — настройки · Esc — отмена</div>
  </footer>

  {#if activeBattle && !battleOpen}
    <button class="battle-reopen" on:click={() => (battleOpen = true)} title="Открыть окно битвы — тактику можно менять в любой момент">
      <Swords size={16} /> Битва за гекс ({activeBattle.q}; {activeBattle.r}) · день {activeBattle.days}/{activeBattle.maxDays} — открыть
    </button>
  {/if}
  {#if battleOpen && activeBattle}
    <BattleWindow {state} onclose={() => (battleOpen = false)} />
  {/if}
</div>

<style>
  .game { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 10px 12px 8px; gap: 10px; }
  .battle-reopen { position: fixed; right: 24px; bottom: 60px; z-index: 35; display: inline-flex; align-items: center; gap: 8px; padding: 10px 15px; border-radius: 13px; border: 1px solid rgba(227, 106, 106, 0.55); background: linear-gradient(180deg, rgba(122, 40, 38, 0.94), rgba(74, 24, 24, 0.94)); color: #ffe5dc; font-weight: 800; font-size: 12.5px; cursor: pointer; box-shadow: 0 10px 30px rgba(0, 0, 0, 0.45), 0 0 22px rgba(227, 106, 106, 0.25); animation: battleButtonPulse 1.8s ease-in-out infinite; }
  .battle-reopen:hover { filter: brightness(1.12); }
  @keyframes battleButtonPulse { 0%, 100% { box-shadow: 0 10px 30px rgba(0, 0, 0, 0.45), 0 0 14px rgba(227, 106, 106, 0.2); } 50% { box-shadow: 0 10px 30px rgba(0, 0, 0, 0.45), 0 0 26px rgba(227, 106, 106, 0.45); } }
  .header { display: flex; align-items: center; gap: 14px; padding: 9px 14px; flex-shrink: 0; }
  .auto-pause { display: flex; align-items: center; gap: 8px; padding: 6px 10px; border-radius: 11px; border: 1px solid rgba(232, 178, 74, 0.55); background: rgba(232, 178, 74, 0.12); font-size: 12px; font-weight: 700; color: #ffe1a1; flex-shrink: 0; }
  .auto-pause :global(svg) { color: var(--accent); flex-shrink: 0; }
  .brand { display: flex; align-items: center; gap: 10px; min-width: 220px; max-width: 320px; }
  .brand-text { min-width: 0; }
  .logo { width: 40px; height: 40px; border-radius: 12px; display: flex; align-items: center; justify-content: center; font-family: var(--font-display); font-weight: 700; font-size: 18px; color: #0b1220; box-shadow: 0 6px 18px rgba(0, 0, 0, 0.35); flex-shrink: 0; }
  .country-name { font-family: var(--font-display); font-weight: 700; font-size: 16px; line-height: 1.15; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .stats-line { display: flex; align-items: center; gap: 9px; font-size: 11.5px; color: var(--muted); margin-top: 2px; flex-wrap: wrap; }
  .stats-line span { display: inline-flex; align-items: center; gap: 4px; }
  .date-block { display: flex; flex-direction: column; gap: 4px; padding-left: 8px; border-left: 1px solid var(--border); }
  .date-label { display: flex; align-items: center; gap: 6px; font-weight: 800; font-size: 13.5px; white-space: nowrap; }
  .date-label :global(svg) { color: var(--accent); }
  .speed-row { display: flex; align-items: center; gap: 4px; }
  .speed-pips { display: flex; gap: 4px; align-items: center; margin: 0 2px; }
  .pip { width: 9px; height: 9px; border-radius: 50%; border: none; padding: 0; background: rgba(255, 255, 255, 0.14); cursor: pointer; transition: background 0.15s ease, transform 0.15s ease; }
  .pip.on { background: linear-gradient(180deg, #f2c35f, #d49a32); box-shadow: 0 0 8px rgba(232, 178, 74, 0.55); }
  .pip:hover { transform: scale(1.25); }
  .day-num { margin-left: 4px; white-space: nowrap; }
  .era-block { display: flex; flex-direction: column; gap: 5px; min-width: 190px; }
  .research { border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); border-radius: 9px; padding: 4px 8px 6px; cursor: pointer; text-align: left; transition: border-color 0.15s ease; width: 210px; }
  .research:hover { border-color: var(--border-strong); }
  .research.idle { border-color: rgba(232, 178, 74, 0.68); background: linear-gradient(160deg, rgba(232, 178, 74, 0.15), rgba(255, 255, 255, 0.03)); animation: idlePulse 1.9s ease-in-out infinite; }
  .research.idle:hover { border-color: rgba(255, 225, 150, 0.95); }
  .idle-title { display: inline-flex; align-items: center; gap: 4px; color: #ffe1a1; font-size: 11px; }
  .idle-title :global(svg) { color: var(--accent); }
  .idle-hint { font-size: 10.5px; max-width: 185px; }
  @keyframes idlePulse { 0%, 100% { box-shadow: 0 0 0 0 rgba(232, 178, 74, 0); } 50% { box-shadow: 0 0 0 3px rgba(232, 178, 74, 0.2); } }
  .research-name { max-width: 125px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; display: inline-block; vertical-align: bottom; }
  .era-menu { position: relative; display: flex; }
  .era-caret { margin-left: -1px; opacity: 0.8; }
  .era-pop { position: absolute; right: 0; top: calc(100% + 8px); z-index: 60; width: 330px; max-height: 480px; overflow-y: auto; padding: 8px; display: flex; flex-direction: column; gap: 3px; box-shadow: 0 18px 46px rgba(0, 0, 0, 0.55); }
  .era-pop-title { font-size: 10px; font-weight: 800; letter-spacing: 0.12em; text-transform: uppercase; color: var(--muted); padding: 3px 7px 6px; }
  .era-item { display: flex; align-items: center; gap: 9px; width: 100%; padding: 7px 8px; border-radius: 9px; border: 1px solid transparent; background: transparent; color: var(--text); text-align: left; cursor: pointer; transition: all 0.14s ease; }
  .era-item:hover { background: rgba(255, 255, 255, 0.06); border-color: var(--border); }
  .era-item.current { background: var(--accent-soft); border-color: rgba(232, 178, 74, 0.4); }
  .era-item-ico { display: inline-flex; color: var(--accent); flex-shrink: 0; }
  .era-item-text { display: flex; flex-direction: column; gap: 1px; flex: 1; min-width: 0; }
  .era-item-text b { font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .era-item-text i { font-style: normal; }
  .era-key { flex-shrink: 0; font-size: 10px; font-weight: 700; color: var(--muted-2); border: 1px solid var(--border); border-radius: 6px; padding: 1px 6px; background: rgba(0, 0, 0, 0.2); }
  .play-btn { width: 44px; height: 44px; border-radius: 13px; border: 1px solid rgba(140, 240, 226, 0.55); background: linear-gradient(180deg, #4ccbbd, #2f9e92); color: #05201e; display: flex; align-items: center; justify-content: center; cursor: pointer; flex-shrink: 0; box-shadow: 0 6px 20px rgba(63, 182, 168, 0.3); transition: transform 0.12s ease, filter 0.15s ease; }
  .play-btn:hover { transform: scale(1.05); filter: brightness(1.1); }
  .play-btn.playing { background: linear-gradient(180deg, #f2c35f, #d49a32); border-color: rgba(255, 225, 150, 0.6); color: #2a1b03; box-shadow: 0 6px 20px rgba(232, 178, 74, 0.3); }
  .nav { display: flex; align-items: center; gap: 4px; margin-left: auto; flex-wrap: nowrap; }
  .nav-btn { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; min-width: 44px; height: 46px; padding: 4px 6px; border-radius: 10px; border: 1px solid transparent; background: transparent; color: var(--muted); cursor: pointer; font-size: 9px; font-weight: 700; transition: all 0.15s ease; }
  .nav-btn:hover { background: rgba(255, 255, 255, 0.06); color: var(--text); border-color: var(--border); }
  .nav-btn.accent { color: var(--accent); background: var(--accent-soft); border-color: rgba(232, 178, 74, 0.25); }
  .nav-btn.accent:hover { background: rgba(232, 178, 74, 0.22); color: #ffe1a1; }
  /* В шапке много окон: на средней ширине оставляем только иконки с подсказками. */
  @media (max-width: 1660px) {
    .nav { gap: 2px; }
    .nav-btn span { display: none; }
    .nav-btn { min-width: 36px; height: 42px; padding: 4px 4px; }
  }
  @media (max-width: 1380px) {
    .header { gap: 8px; padding: 8px 10px; }
    .brand { min-width: 170px; }
    .era-block { min-width: 150px; }
    .research { width: 190px; }
    .nav-btn { min-width: 32px; padding: 4px 3px; font-size: 8px; }
  }
  @media (max-width: 1240px) {
    .nav-btn { min-width: 30px; height: 40px; }
    .date-block { display: none; }
  }

  .main { flex: 1; min-height: 0; display: flex; gap: 10px; }
  .map-panel { flex: 1; min-width: 0; display: flex; flex-direction: column; padding: 10px 12px 8px; overflow: hidden; }
  .map-head { display: flex; align-items: center; gap: 10px; flex-shrink: 0; margin-bottom: 4px; }
  .map-title { display: flex; align-items: center; gap: 6px; font-size: 10.5px; font-weight: 800; letter-spacing: 0.12em; color: var(--muted); }
  .mode-switch { display: flex; gap: 2px; background: rgba(0, 0, 0, 0.25); border: 1px solid var(--border); border-radius: 9px; padding: 2px; }
  .mode-btn { border: none; background: transparent; color: var(--muted); font-size: 11.5px; font-weight: 700; padding: 4px 9px; border-radius: 7px; cursor: pointer; transition: all 0.15s ease; }
  .mode-btn:hover { color: var(--text); }
  .mode-btn.active { background: linear-gradient(180deg, rgba(63, 182, 168, 0.9), rgba(42, 140, 130, 0.9)); color: #04201d; box-shadow: 0 2px 8px rgba(63, 182, 168, 0.25); }
  .map-zoom { display: flex; align-items: center; gap: 4px; }
  .map-area { position: relative; flex: 1; min-height: 0; border-radius: 14px; overflow: hidden; background: radial-gradient(ellipse at 50% 40%, rgba(30, 54, 82, 0.45), rgba(8, 13, 21, 0.55)); border: 1px solid rgba(120, 160, 200, 0.1); }
  .army-hint { position: absolute; left: 12px; top: 10px; display: flex; align-items: center; gap: 8px; padding: 7px 10px 7px 12px; border-radius: 11px; background: rgba(15, 23, 36, 0.92); border: 1px solid rgba(232, 178, 74, 0.55); box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45); font-size: 12px; font-weight: 700; z-index: 6; }
  .army-hint :global(svg) { color: var(--accent); }
  .hint-dots { display: inline-flex; align-items: center; gap: 4px; font-weight: 600; color: var(--muted); }
  .dot-ok { display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: #8ff6e6; box-shadow: 0 0 6px rgba(143, 246, 230, 0.8); }
  .dot-bad { font-style: normal; color: #ff9292; font-weight: 800; }
  .map-msg { position: absolute; left: 50%; transform: translateX(-50%); bottom: 14px; z-index: 25; display: inline-flex; align-items: center; gap: 8px; max-width: 80%; padding: 9px 14px; border-radius: 12px; border: 1px solid rgba(227, 106, 106, 0.55); background: rgba(62, 20, 20, 0.94); color: #ffe1d8; font-size: 12.5px; font-weight: 700; box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45); }
  .map-msg :global(svg) { color: #ff9b8f; flex-shrink: 0; }
  .map-legend { text-align: center; font-size: 11px; color: var(--muted-2); padding-top: 5px; flex-shrink: 0; }

  .sidebar { width: 402px; flex-shrink: 0; display: flex; flex-direction: column; overflow: hidden; }
  .side-head { display: flex; align-items: center; justify-content: space-between; padding: 12px 14px 6px; flex-shrink: 0; }
  .side-title { font-size: 10.5px; font-weight: 800; letter-spacing: 0.12em; color: var(--primary); }
  .side-scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 4px 12px 12px; }

  .status { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 5px 14px; border-radius: 10px; background: rgba(14, 22, 35, 0.7); border: 1px solid var(--border); font-size: 12px; flex-shrink: 0; }
  .status-left { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hints { white-space: nowrap; }
</style>
