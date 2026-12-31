<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { api, onState, formatNumber, formatFloat } from './lib/api';
  import { setUiLanguage } from './lib/i18n';
  import StartScreen from './lib/StartScreen.svelte';
  import SelectScreen from './lib/SelectScreen.svelte';
  import LoadScreen from './lib/LoadScreen.svelte';
  import SettingsScreen from './lib/SettingsScreen.svelte';
  import GameScreen from './lib/GameScreen.svelte';
  import DiplomacyWindow from './lib/DiplomacyWindow.svelte';
  import ScienceWindow from './lib/ScienceWindow.svelte';
  import MarketWindow from './lib/MarketWindow.svelte';
  import StatesWindow from './lib/StatesWindow.svelte';
  import LawsWindow from './lib/LawsWindow.svelte';
  import ChronicleWindow from './lib/ChronicleWindow.svelte';
  import BuildWindow from './lib/BuildWindow.svelte';
  import AlmanacWindow from './lib/AlmanacWindow.svelte';
  import DynastyWindow from './lib/DynastyWindow.svelte';
  import StoneAgeWindow from './lib/StoneAgeWindow.svelte';
  import BronzeWindow from './lib/BronzeWindow.svelte';
  import AntiquityWindow from './lib/AntiquityWindow.svelte';
  import MedievalWindow from './lib/MedievalWindow.svelte';
  import EarlyModernWindow from './lib/EarlyModernWindow.svelte';
  import IndustrialWindow from './lib/IndustrialWindow.svelte';
  import AnxietyWindow from './lib/AnxietyWindow.svelte';
  import ArenaWindow from './lib/ArenaWindow.svelte';
  import PowerWindow from './lib/PowerWindow.svelte';
  import TribesWindow from './lib/TribesWindow.svelte';
  import GodSelectScreen from './lib/GodSelectScreen.svelte';
  import GodScreen from './lib/GodScreen.svelte';
  import HelpModal from './lib/HelpModal.svelte';
  import { Trophy, ScrollText, Sparkles, Handshake, Check, X, AlertTriangle, BookOpen, FlaskConical, Swords, Globe2 } from 'lucide-svelte';

  let state: any = null;
  let world: any = null;
  let worldSig = '';
  let startView: 'start' | 'select' | 'load' | 'settings' | 'godselect' = 'start';
  let activeWindow: string | null = null;
  let windowPayload: any = null;
  let helpOpen = false;
  let bootError = '';
  let toast: { text: string; kind: string; id: number } | null = null;
  let toastTimer: any = null;
  let lastToastSeq = -1;
  let busy = false;

  function showToast(text: string, kind = '') {
    if (!text) return;
    toast = { text, kind, id: Date.now() };
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => (toast = null), text.length > 90 ? 6500 : 4800);
  }

  async function applyState(s: any) {
    if (!s) return;
    const prevScreen = state?.screen;
    state = s;
    setUiLanguage(s.settings?.language === 'en' ? 'en' : 'ru');
    if (s.toast && s.toast.seq !== lastToastSeq) {
      lastToastSeq = s.toast.seq;
      const t = s.toast.text || '';
      showToast(t, t.startsWith('!') || t.startsWith('✗') ? 'error' : t.startsWith('✓') ? 'ok' : '');
    }
    if (s.screen === 'select') startView = 'select';
    if (s.screen === 'game' || s.screen === 'god') startView = 'start';
    if (s.screen === 'start' && prevScreen && prevScreen !== 'start') startView = 'start';
    if (s.screen !== 'game' && s.screen !== 'god' && activeWindow) { activeWindow = null; windowPayload = null; }
    if (s.worldSig && s.worldSig !== worldSig) {
      const sig = s.worldSig;
      worldSig = sig;
      try {
        const w = await api.getWorld();
        if (worldSig === sig) world = w;
      } catch (e) { console.error(e); }
    }
  }

  onMount(async () => {
    try {
      const s = await api.getState();
      await applyState(s);
      startView = s.screen === 'select' ? 'select' : 'start';
    } catch (e: any) {
      bootError = e?.message || String(e);
    }
    onState((s: any) => { applyState(s); });
    window.addEventListener('keydown', onKey);
    // 0.34: окно поверх остальных, пока игра активна; при переключении на
    // другое приложение уходит на задний план.
    window.addEventListener('focus', onWinFocus);
    window.addEventListener('blur', onWinBlur);
    setTimeout(() => { if (document.hasFocus()) api.setWindowFocus(true).catch(() => {}); }, 350);
  });
  onDestroy(() => {
    window.removeEventListener('keydown', onKey);
    window.removeEventListener('focus', onWinFocus);
    window.removeEventListener('blur', onWinBlur);
    clearTimeout(toastTimer);
  });
  function onWinFocus() { api.setWindowFocus(true).catch(() => {}); }
  function onWinBlur() { api.setWindowFocus(false).catch(() => {}); }

  async function call(fn: () => Promise<any>) {
    try { return await fn(); } catch (e: any) { showToast('! ' + (e?.message || e), 'error'); }
  }

  async function newGame() {
    await call(() => api.newWorld());
    startView = 'select';
  }
  async function refreshWorld() {
    await call(() => api.newWorld());
  }
  async function startGame(id: string) {
    if (busy) return;
    busy = true;
    try {
      const res = await call(() => api.startGame(id));
      if (res && res.ok === false) showToast(res.message || 'Не удалось начать игру', 'error');
    } finally { busy = false; }
  }
  async function startGodMode(deity: string, chosenPeople = false, scenario = 'sandbox') {
    if (busy) return;
    busy = true;
    try {
      const res = await call(() => api.startGodModeWithOptions(deity, chosenPeople, scenario));
      if (res && res.ok === false) showToast(res.message || 'Не удалось сотворить мир', 'error');
    } finally { busy = false; }
  }
  async function doLoad(name: string) {
    const res = await call(() => api.loadGame(name));
    if (res && res.ok) { startView = 'start'; activeWindow = null; }
  }
  async function doDelete(name: string) {
    await call(() => api.deleteSave(name));
  }
  async function setLanguage(lang: string) {
    await call(() => api.setLanguage(lang));
  }
  function quitApp() {
    api.quitApp().catch(() => { window.close(); });
  }
  async function saveSettings(p: any) {
    const res = await call(() => api.updateSettings(
      p.autosaveDays, p.showTips, p.discordRpc, p.aggression, p.eventRate, p.dilemmaRate, p.researchRate,
    ));
    if (res?.ok) {
      await call(() => api.setAutoResearch(p.autoResearch ?? true));
      await call(() => api.setAutoPause(p.autoPause ?? true));
      await call(() => api.setCountryCount(Number(p.countryCount ?? 22)));
      if (state?.screen === 'game' || state?.screen === 'god') closeWindow();
      else startView = 'start';
    }
  }
  async function welcomeToScience() {
    await call(() => api.dismissWelcome());
    openWindow('science');
  }
  async function goStart() {
    activeWindow = null;
    windowPayload = null;
    await call(() => api.backToStart());
    startView = 'start';
  }
  async function backToMenu() {
    await goStart();
  }
  function openWindow(name: string, payload: any = null) {
    activeWindow = name;
    windowPayload = payload;
  }
  function closeWindow() {
    activeWindow = null;
    windowPayload = null;
  }

  function onKey(e: KeyboardEvent) {
    const tag = (e.target as HTMLElement)?.tagName;
    const typing = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
    // В поле ввода Escape/горячие клавиши обрабатывает само поле: не закрываем
    // окно и не сбрасываем выбранный гекс, пока игрок печатает.
    if (typing) return;
    if (e.key === 'Escape') {
      if (activeWindow) { closeWindow(); return; }
      if (helpOpen) { helpOpen = false; return; }
      if (state?.screen === 'game' && state.selectedArmy) { api.clearArmySelection(); return; }
      if (state?.screen === 'god' && state.selected) { api.clearTile(); return; }
      return;
    }
    if (e.key === 'F1') { e.preventDefault(); helpOpen = !helpOpen; return; }
    if (state && state.screen === 'god') {
      if (activeWindow) return;
      if (e.key === ' ') { e.preventDefault(); api.togglePlay(); return; }
      if (e.key === 'F5') { e.preventDefault(); api.saveGame(); return; }
      if (e.key === 'F10') { e.preventDefault(); openWindow('settings'); return; }
      if (e.key === '+' || e.key === '=') { api.setSpeed(state.speed + 1); return; }
      if (e.key === '-') { api.setSpeed(state.speed - 1); return; }
      return;
    }
    if (!state || state.screen !== 'game') return;
    if (state.gameOver || state.pendingDilemma || state.pendingIdea || state.allyCall) return;
    if (activeWindow) return;
    if (e.key === ' ') { e.preventDefault(); api.togglePlay(); return; }
    if (e.key === 'F5') { e.preventDefault(); api.saveGame(); return; }
    if (e.key === 'F10') { e.preventDefault(); openWindow('settings'); return; }
    if (e.key === 'F2') { e.preventDefault(); openWindow('bronze'); return; }
    if (e.key === 'F3') { e.preventDefault(); openWindow('antiquity'); return; }
    if (e.key === 'F4') { e.preventDefault(); openWindow('tribes'); return; }
    if (e.key === 'F6') { e.preventDefault(); openWindow('medieval'); return; }
    if (e.key === 'F7') { e.preventDefault(); openWindow('earlymodern'); return; }
    if (e.key === 'F8') { e.preventDefault(); openWindow('power'); return; }
    if (e.key === 'F9') { e.preventDefault(); openWindow('industrial'); return; }
    if (e.key === 't' || e.key === 'T') { e.preventDefault(); openWindow('anxiety'); return; }
    if (e.key === 'm' || e.key === 'M') { e.preventDefault(); openWindow('arena'); return; }
    if (e.key === '+' || e.key === '=') { api.setSpeed(state.speed + 1); return; }
    if (e.key === '-') { api.setSpeed(state.speed - 1); return; }
    switch (e.key) {
      case '1': openWindow('states'); break;
      case '2': openWindow('chronicle'); break;
      case '3': openWindow('science'); break;
      case '4': openWindow('market'); break;
      case '5': openWindow('laws'); break;
      case '6': openWindow('diplomacy'); break;
      case '7':
        if (state.selected && state.selected.isOwn) openWindow('build', { q: state.selected.q, r: state.selected.r });
        else showToast('Выберите свой гекс на карте, чтобы открыть постройки');
        break;
      case '8': openWindow('almanac'); break;
      case '9': openWindow('dynasty'); break;
      case '0': openWindow('stoneage'); break;
    }
  }
</script>

<div class="app-bg"></div>

{#if bootError}
  <div class="boot"><b>Не удалось запустить игру</b><p class="muted mt8">{bootError}</p></div>
{:else if !state}
  <div class="boot">
    <div class="boot-hex">U</div>
    <div class="boot-title">UNSERIOUS ECOSIM</div>
    <div class="muted small">СЕРЬЁЗНАЯ ЭКОНОМИКА · НЕСЕРЬЁЗНЫЕ ГУСИ · загружаем движок…</div>
  </div>
{:else if state.screen === 'game'}
  <GameScreen {state} {world} onopen={openWindow} onhelp={() => (helpOpen = true)} onsettings={() => openWindow('settings')} />
{:else if state.screen === 'god'}
  <GodScreen {state} {world} onopen={openWindow} onhelp={() => (helpOpen = true)} onsettings={() => openWindow('settings')} onleave={goStart} />
{:else if startView === 'godselect'}
  <GodSelectScreen {state} onback={() => (startView = 'start')} onstart={startGodMode} />
{:else if startView === 'select'}
  <SelectScreen {state} onback={goStart} onstart={startGame} onrefresh={refreshWorld} />
{:else if startView === 'load'}
  <LoadScreen saves={state.saves || []} onback={() => (startView = 'start')} onload={doLoad} ondelete={doDelete} />
{:else if startView === 'settings'}
  <SettingsScreen {state} onback={() => (startView = 'start')} onsave={saveSettings} onlanguage={setLanguage} />
{:else}
  <StartScreen {state} onnew={newGame} ongod={() => (startView = 'godselect')} onload={() => (startView = 'load')} onsettings={() => (startView = 'settings')} onhelp={() => (helpOpen = true)} onlanguage={setLanguage} onquit={quitApp} />
{/if}

<!-- Окна игры -->
{#if state?.screen === 'game'}
  {#if activeWindow === 'settings'}
    <div class="overlay" style="z-index:60" on:mousedown|self={closeWindow} role="presentation">
      <div class="glass settings-modal">
        <SettingsScreen {state} embedded onback={closeWindow} onsave={saveSettings} onlanguage={setLanguage} />
      </div>
    </div>
  {:else if activeWindow === 'diplomacy'}
    <DiplomacyWindow {state} payload={windowPayload} onclose={closeWindow} onopen={openWindow} />
  {:else if activeWindow === 'science'}
    <ScienceWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'market'}
    <MarketWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'states'}
    <StatesWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'laws'}
    <LawsWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'chronicle'}
    <ChronicleWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'build' && windowPayload}
    <BuildWindow {state} payload={windowPayload} onclose={closeWindow} onopen={openWindow} />
  {:else if activeWindow === 'almanac'}
    <AlmanacWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'dynasty'}
    <DynastyWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'stoneage'}
    <StoneAgeWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'bronze'}
    <BronzeWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'antiquity'}
    <AntiquityWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'medieval'}
    <MedievalWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'earlymodern'}
    <EarlyModernWindow {state} onclose={closeWindow} />
  {:else if activeWindow === 'industrial'}
    <IndustrialWindow onclose={closeWindow} />
  {:else if activeWindow === 'anxiety'}
    <AnxietyWindow onclose={closeWindow} />
  {:else if activeWindow === 'arena'}
    <ArenaWindow onclose={closeWindow} />
  {:else if activeWindow === 'power'}
    <PowerWindow {state} payload={windowPayload} onclose={closeWindow} />
  {:else if activeWindow === 'tribes'}
    <TribesWindow {state} onclose={closeWindow} />
  {/if}
{/if}

<!-- Настройки поверх экрана режима бога -->
{#if state?.screen === 'god' && activeWindow === 'settings'}
  <div class="overlay" style="z-index:60" on:mousedown|self={closeWindow} role="presentation">
    <div class="glass settings-modal">
      <SettingsScreen {state} embedded onback={closeWindow} onsave={saveSettings} />
    </div>
  </div>
{/if}

<!-- Модальные события игры -->
{#if state?.screen === 'game' && state.gameOver}
  {@const g = state.gameOver}
  <div class="overlay" style="z-index:90">
    <div class="glass modal gameover" class:win={g.win} style="width:760px">
      <div class="go-head">
        <div class="go-emblem">{#if g.win}<Trophy size={34} />{:else}<AlertTriangle size={34} />{/if}</div>
        <h1 class:gold-text={g.win} class:danger-text={!g.win}>{g.title}</h1>
        <p class="go-sub">{g.subtitle}</p>
      </div>
      <div class="modal-body">
        <div class="go-grid">
          <div><span class="muted">Дней прошло</span><b>{formatNumber(g.days)}</b></div>
          <div><span class="muted">Эпоха</span><b>{g.era}</b></div>
          <div><span class="muted">Гексов под контролем</span><b>{formatNumber(g.tiles)}</b></div>
          <div><span class="muted">Население</span><b>{formatNumber(g.population)}</b></div>
          <div><span class="muted">Доход</span><b>{formatNumber(g.gdp)}</b></div>
          <div><span class="muted">Казна</span><b>{formatNumber(g.treasury)}</b></div>
          <div><span class="muted">Технологии</span><b>{g.techs} из {g.techsTotal}</b></div>
          <div><span class="muted">Законы / идеи</span><b>{g.laws} / {g.ideas}</b></div>
          <div><span class="muted">Достижения</span><b>{g.achievements} из {g.achievementsTotal}</b></div>
        </div>
        {#if g.mutations?.length}
          <div class="panel mt12">
            <div class="panel-title"><Sparkles size={13} /> Мутации народа</div>
            <div class="row wrap">{#each g.mutations as m}<span class="chip teal">{m}</span>{/each}</div>
          </div>
        {/if}
      </div>
      <div class="modal-foot">
        <button class="btn ghost" on:click={backToMenu}>В главное меню</button>
        <button class="btn" on:click={() => call(() => api.newWorld())}>Новая игра</button>
        <button class="btn primary" on:click={() => call(() => api.continueAfterVictory())}>Продолжить игру <Check size={15} /></button>
      </div>
    </div>
  </div>
{:else if state?.screen === 'game' && state.arena?.pendingCrisis}
  {@const cr = state.arena.pendingCrisis}
  <div class="overlay" style="z-index:87">
    <div class="glass modal" style="width:760px">
      <div class="modal-head"><h2><Globe2 size={19} /> Мировой кризис: {cr.title}</h2></div>
      <div class="modal-body">
        <div class="row wrap">
          <span class="chip danger tiny">напряжение {formatFloat(state.arena.tension || 0, 0)}%</span>
          <span class="chip tiny">осталось {cr.daysLeft} дн.</span>
          {#if cr.countryAName && cr.countryBName}<span class="chip gold tiny">{cr.countryAName} против {cr.countryBName}</span>{/if}
          {#if cr.targetName}<span class="chip tiny">цель: {cr.targetName}</span>{/if}
        </div>
        <p class="dilemma-text mt8">{cr.text}</p>
        {#if cr.flavor}<p class="tiny muted mt8">«{cr.flavor}»</p>{/if}
        <div class="panel gold-panel mt10">
          <div class="tiny muted">Варианты</div>
          <div class="tiny muted mt4">Уступить: напряжение −12, легитимность −2, +2 смеха. Компромисс: {formatFloat(cr.compromiseCost || 30, 0)} казны, напряжение −6, +4 смеха, +1 престижа, отношения сторон +12. Твёрдо стоять: напряжение +{formatFloat(cr.tensionGain || 10, 0)}, +5 смеха, +5 престижа, отношения сторон −20 — и мир может покатиться к войне.</div>
        </div>
        <p class="tiny muted mt8">Если не ответить за {cr.daysLeft} дн., кризис угаснет сам (как уступка). Пока кризис ждёт решения, мир на паузе.</p>
      </div>
      <div class="modal-foot">
        <button class="btn ghost" on:click={() => call(() => api.arenaAction('crisis', '', 'yield'))}>Уступить</button>
        <button class="btn primary" disabled={!cr.canCompromise} title={cr.canCompromise ? 'Компромисс' : (cr.compromiseReason || 'Недоступно')} on:click={() => call(() => api.arenaAction('crisis', '', 'compromise'))}>Компромисс · {formatFloat(cr.compromiseCost || 30, 0)} казны</button>
        <button class="btn gold" on:click={() => call(() => api.arenaAction('crisis', '', 'defy'))}>Твёрдо стоять <Swords size={15} /></button>
      </div>
    </div>
  </div>
{:else if state?.screen === 'game' && state.providence?.pending}
  {@const p = state.providence.pending}
  <div class="overlay" style="z-index:86">
    <div class="glass modal" style="width:720px">
      <div class="modal-head"><h2><Sparkles size={19} /> Знамение небес: {p.title}</h2></div>
      <div class="modal-body">
        <div class="row wrap">
          <span class="chip tiny">{p.kind === 'blessing' ? 'благословение' : p.kind === 'curse' ? 'кара' : 'весь мир'}</span>
          <span class="chip gold tiny">{p.targetName}</span>
          <span class="chip tiny">день {p.day}</span>
          {#if state.providence?.moodTitle}<span class="chip tiny" title={`Настроение Провидения: ${formatFloat(state.providence.mood || 50, 0)}/100`}>настроение небес: {state.providence.moodTitle}</span>{/if}
        </div>
        <p class="dilemma-text mt8">{p.text}</p>
        {#if p.effects}
          <div class="panel gold-panel mt8">
            <div class="tiny muted">Последствия</div>
            <div class="small">{p.effects}</div>
          </div>
        {/if}
        {#if p.flavor}<p class="tiny muted mt8">{p.flavor}</p>{/if}
        <p class="tiny muted mt8">Провидение нейтрально: оно одинаково является и вам, и другим державам — и благословениями, и карами. Его настроение меняет нейросеть по состоянию мира: в благополучные времена оно склоняется к милости, в годы войн и бед — к гневу, а баланс благословений и кар поддерживается сам.</p>
      </div>
      <div class="modal-foot">
        <button class="btn primary" on:click={() => call(() => api.acknowledgeProvidence())}>Принять волю небес <Check size={15} /></button>
      </div>
    </div>
  </div>
{:else if state?.screen === 'game' && state.pendingDilemma}
  {@const d = state.pendingDilemma}
  <div class="overlay" style="z-index:85">
    <div class="glass modal" style="width:700px">
      <div class="modal-head"><h2><BookOpen size={19} /> {d.title}</h2></div>
      <div class="modal-body">
        <p class="dilemma-text">{d.text}</p>
        <div class="col mt12">
          {#each d.options as opt, i}
            <button class="btn primary option-btn" on:click={() => call(() => api.resolveDilemma(i))}>{opt}</button>
          {/each}
        </div>
      </div>
    </div>
  </div>
{:else if state?.screen === 'game' && state.pendingIdea}
  {@const idea = state.pendingIdea}
  <div class="overlay" style="z-index:85">
    <div class="glass modal" style="width:860px">
      <div class="modal-head"><h2><Sparkles size={19} /> Веха развития: {idea.era}</h2></div>
      <div class="modal-body">
        <p class="muted small">Страна вступила в новую эпоху. Выберите национальную идею — она останется с вами навсегда.</p>
        <div class="idea-grid mt12">
          {#each idea.ideas as it, i}
            <div class="idea-card">
              <b>{it.name}</b>
              <p class="small muted mt4">{it.description}</p>
              <button class="btn primary small mt8" on:click={() => call(() => api.chooseIdea(i))}>Выбрать</button>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{:else if state?.screen === 'game' && state.allyCall}
  {@const c = state.allyCall}
  <div class="overlay" style="z-index:85">
    <div class="glass modal" style="width:640px">
      <div class="modal-head"><h2><Handshake size={19} /> Союзник просит помощи</h2></div>
      <div class="modal-body">
        <p>Страна «{c.attackerName}» напала на вашего союзника — страну «{c.defenderName}».</p>
        <p class="small muted mt8">Вступиться — значит объявить войну стране «{c.attackerName}» и прийти на помощь союзнику. Гусь мира — вежливый отказ: союз расторгается, союзник получит +2 смеха, а вы — репутацию человека с гусем.</p>
        <div class="col mt12">
          <button class="btn primary option-btn" on:click={() => call(() => api.resolveAllyCall(true))}>Вступиться!</button>
          <button class="btn option-btn" on:click={() => call(() => api.resolveAllyCall(false))}>Прислать гуся мира</button>
        </div>
      </div>
    </div>
  </div>
{/if}

<!-- Приветственное окно новой партии (0.18) -->
{#if state?.screen === 'game' && state.welcome && !state.gameOver && !state.pendingDilemma && !state.pendingIdea && !state.allyCall}
  <div class="overlay" style="z-index:80">
    <div class="glass modal welcome-modal" style="width:780px">
      <div class="modal-head">
        <h2><Sparkles size={19} /> Добро пожаловать в игру!</h2>
        <div class="spacer" />
        <button class="btn ghost icon" on:click={() => call(() => api.dismissWelcome())} title="Закрыть"><X size={18} /></button>
      </div>
      <div class="modal-body">
        <p class="small muted">Четыре подсказки, чтобы соседи не застали врасплох. Отключить это окно можно в настройках (F10) — переключатель «Совет при старте партии».</p>
        <div class="welcome-grid mt12">
          <div class="welcome-card">
            <b><FlaskConical size={14} /> Наука не ждёт</b>
            <span>Откройте «Науку» (3). Пока вы не выбрали тему, Гусиный советник сам исследует доступные технологии; первую веху можно выбрать вручную.</span>
          </div>
          <div class="welcome-card">
            <b><Handshake size={14} /> Гусиный советник</b>
            <span>Он всегда сверху: подскажет, если кончается хлеб, недовольны сословия, претенденты точат копыта или войско слабее соседей.</span>
          </div>
          <div class="welcome-card">
            <b><Swords size={14} /> Армия и война</b>
            <span>Полки нанимаются в «Дипломатии» (6). Если на вас напали, выберите полк на карте и кликните цель, а если силы неравны — заключите мир в той же «Дипломатии».</span>
          </div>
          <div class="welcome-card">
            <b><BookOpen size={14} /> Стройка и эпохи</b>
            <span>Кликните свой гекс на карте и откройте «Постройки» (7). Окна эпох — «Первый огонь» (0), «Бронза» (F2), «Мрамор» (F3) — ведут к новым технологиям.</span>
          </div>
        </div>
        <div class="welcome-note tiny muted mt10"><Sparkles size={12} /> На спокойной сложности соседи первыми не нападают, а события и дилеммы идут вдвое реже. Сложность выбирается перед стартом партии.</div>
      </div>
      <div class="modal-foot">
        <button class="btn ghost" on:click={() => call(() => api.dismissWelcome())}>Понятно, за работу!</button>
        <button class="btn primary" on:click={welcomeToScience}><FlaskConical size={15} /> Открыть науку</button>
      </div>
    </div>
  </div>
{/if}

{#if helpOpen}
  <HelpModal onclose={() => (helpOpen = false)} />
{/if}

{#if toast}
  <div class="toast {toast.kind}">{toast.text}</div>
{/if}

<style>
  .boot { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; }
  .settings-modal { width: min(940px, 94vw); height: min(88vh, 880px); overflow: hidden; animation: popIn 0.2s cubic-bezier(0.2, 0.9, 0.3, 1.15); }
  .boot-hex { width: 64px; height: 64px; border-radius: 18px; background: linear-gradient(140deg, #4ccbbd, #2f9e92); color: #04201d; display: flex; align-items: center; justify-content: center; font-family: var(--font-display); font-weight: 700; font-size: 30px; box-shadow: 0 10px 34px rgba(63, 182, 168, 0.35); }
  .boot-title { font-family: var(--font-display); font-weight: 700; font-size: 22px; letter-spacing: 0.04em; }
  .dilemma-text { font-size: 14.5px; line-height: 1.6; }
  .option-btn { width: 100%; min-height: 42px; white-space: normal; text-align: left; justify-content: flex-start; padding: 10px 16px; }
  .idea-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
  .idea-card { padding: 13px 14px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); display: flex; flex-direction: column; }
  .idea-card b { font-family: var(--font-display); font-size: 14px; }
  .idea-card :global(.btn) { margin-top: auto; align-self: flex-start; }
  .welcome-modal { border-color: rgba(76, 203, 189, 0.45); box-shadow: 0 24px 70px rgba(0, 0, 0, 0.6), 0 0 60px rgba(76, 203, 189, 0.12); max-height: 92vh; }
  .welcome-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .welcome-card { padding: 12px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; gap: 5px; }
  .welcome-card b { display: inline-flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; }
  .welcome-card b :global(svg) { color: var(--primary-hi); flex-shrink: 0; }
  .welcome-card span { font-size: 12.5px; line-height: 1.5; color: var(--muted); }
  .welcome-note { display: flex; align-items: center; gap: 6px; line-height: 1.45; }
  .welcome-note :global(svg) { color: var(--accent); flex-shrink: 0; }
  @media (max-width: 900px) { .welcome-grid { grid-template-columns: 1fr; } }
  .gameover.win { border-color: rgba(232, 178, 74, 0.55); box-shadow: 0 24px 70px rgba(0, 0, 0, 0.6), 0 0 60px rgba(232, 178, 74, 0.14); }
  .go-head { padding: 24px 24px 10px; text-align: center; }
  .go-emblem { width: 64px; height: 64px; border-radius: 50%; margin: 0 auto 10px; display: flex; align-items: center; justify-content: center; background: rgba(232, 178, 74, 0.14); color: var(--accent); border: 1px solid rgba(232, 178, 74, 0.4); }
  .gameover:not(.win) .go-emblem { background: var(--danger-soft); color: var(--danger); border-color: rgba(227, 106, 106, 0.4); }
  .gameover h1 { font-size: 38px; letter-spacing: 0.02em; }
  .go-sub { margin-top: 8px; color: var(--muted); font-size: 14px; }
  .go-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .go-grid > div { padding: 9px 12px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; gap: 2px; }
  .go-grid span { font-size: 11.5px; }
  .go-grid b { font-size: 14px; font-weight: 800; }
</style>
