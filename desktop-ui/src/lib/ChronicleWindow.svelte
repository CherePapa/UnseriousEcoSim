<script lang="ts">
  import { onMount } from 'svelte';
  import { BookOpen, Trophy, Newspaper, Globe2, ScrollText, Target, Sparkles, Check, Lock } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'news';
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;

  // 0.35: «Курс державы» — пять путей к победе. Победа открывается только в
  // последней (Индустриальной) эре и растянута на всю партию, как в Civ V.
  const courses: any[] = [
    { id: 'laugh', title: 'Цивилизация юмористов', desc: 'Путь смеха: праздники, дилеммы, чудеса и довольные сословия.', perk: 'Цель курса: 3000 смеха за всю партию (свободный курс — 3500)' },
    { id: 'science', title: 'Научная гегемония', desc: 'Путь знаний: школы, мастерские и исследования.', perk: 'Цель курса: 8 технологий Индустриальной эры (свободный курс — 9)' },
    { id: 'diplomacy', title: 'Дипломатическая победа', desc: 'Путь мира: дарите подарки и заключайте союзы — торговля только начало.', perk: 'Цель курса: 12 союзов (свободный курс — 14) и ни одной войны; на малой карте — все соседи' },
    { id: 'military', title: 'Военная гегемония', desc: 'Путь силы: полки, племена, войны и вассалы.', perk: 'Цель курса: 20% земель мира (свободный курс — 30%), земли вассалов засчитываются' },
    { id: 'industrial', title: 'Индустриальная держава', desc: 'Путь пара: изучите «Паровой двигатель» и вырвитесь в лидеры по доходу.', perk: 'Цель курса: «Паровой двигатель» и первое место по доходу' },
  ];
  function courseTitle(id: string): string {
    return courses.find((c) => c.id === id)?.title || id;
  }
  async function setGoal(id: string) {
    if (busy || data?.playerGoal === id) return;
    busy = true;
    try { await api.setPlayerGoal(id); } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 600) return;
    lastReload = now;
    try { data = await api.getChronicle(); } catch (e) { console.error(e); }
  }
  onMount(async () => { lastDay = state?.day ?? 0; await reload(true); });
  $: if (state?.day !== undefined && state.day !== lastDay) { lastDay = state.day; if (data) reload(); }

  const tabs = [
    { id: 'news', label: 'Вестник' },
    { id: 'goals', label: 'Цели' },
    { id: 'achievements', label: 'Достижения' },
    { id: 'world', label: 'Мировые вести' },
    { id: 'chronicle', label: 'Летопись' },
  ];
</script>

<WindowShell title="Хроника" width={1020} height={780} {onclose} {tabs} activeTab={tab} ontab={(id) => (tab = id)}>
  <svelte:fragment slot="icon"><BookOpen size={20} /></svelte:fragment>
  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else}
    <div class="head-strip">
      <span class="chip teal">{data.nickname}</span>
      <span class="chip gold"><Sparkles size={12} /> Смех: {Math.round(data.laughPoints)}</span>
      {#each data.memes as m}<span class="chip tiny">веяние: {m}</span>{/each}
    </div>

    {#if tab === 'news'}
      <div class="news-list mt12">
        {#each data.news as h, i}
          <div class="news-card" class:lead={i === 0}>
            {#if i === 0}<div class="tiny muted strong">СВЕЖИЙ ВЫПУСК · ВЕСТНИК ДЕРЖАВЫ</div>{/if}
            <p class="headline">{h}</p>
          </div>
        {/each}
      </div>
    {:else if tab === 'goals'}
      <div class="course-box mt12">
        <div class="row wrap">
          <div class="grow">
            <b class="name">Курс державы</b>
            <div class="tiny muted mt2">Победа откроется только в Индустриальной эре — последней эпохе. Выберите путь к победе: у курса своя финальная цель, а победа другим путём не завершит партию, пока курс выбран.</div>
          </div>
          {#if data.playerGoal}<span class="chip gold tiny">выбран: {courseTitle(data.playerGoal)}</span>{/if}
        </div>
        <div class="course-grid mt8">
          {#each courses as c (c.id)}
            <div class="course-card" class:active={data.playerGoal === c.id}>
              <b>{c.title}</b>
              <span class="tiny muted">{c.desc}</span>
              <span class="tiny teal-text">{c.perk}</span>
              <button class="btn small {data.playerGoal === c.id ? 'ghost' : 'primary'}" disabled={busy || data.playerGoal === c.id} on:click={() => setGoal(c.id)}>
                {#if data.playerGoal === c.id}<Check size={12} /> Курс выбран{:else}Выбрать курс{/if}
              </button>
            </div>
          {/each}
        </div>
      </div>
      <div class="goals mt12">
        {#each data.goals as g (g.title)}
          <div class="goal-card" class:done={g.done}>
            <div class="row">
              <div class="grow">
                <div class="row"><b class="name">{g.title}</b>{#if g.done}<span class="chip green tiny"><Check size={11} /> выполнено</span>{/if}</div>
                {#if g.note}<div class="tiny muted mt4">{g.note}</div>{/if}
              </div>
              <div class="goal-num">{formatNumber(g.current)} <span class="muted">/ {formatNumber(g.target)} {g.unit}</span></div>
            </div>
            <div class="bar mt8 {g.done ? 'green' : ''}"><i style={`width:${Math.min(100, g.target > 0 ? (g.current / g.target) * 100 : 0)}%`} /></div>
          </div>
        {/each}
      </div>
    {:else if tab === 'achievements'}
      <div class="ach-grid mt12">
        {#each data.achievements as a (a.id)}
          <div class="ach-card" class:earned={a.earned}>
            <div class="row">
              <div class="ach-icon" class:earned={a.earned}>{#if a.earned}<Trophy size={17} />{:else}<Lock size={15} />{/if}</div>
              <div class="grow">
                <b>{a.title}</b>
                <div class="tiny muted">{a.description}</div>
              </div>
              <span class="chip tiny" class:gold={a.earned}>+{a.laugh} смеха</span>
            </div>
          </div>
        {/each}
      </div>
    {:else if tab === 'world'}
      <div class="world-list mt12">
        {#each data.worldNews as n, i}
          <div class="world-line" class:fresh={i === 0}>
            <span class="chip tiny">день {n.time}</span>
            <span class="grow">{n.text}</span>
          </div>
        {:else}<div class="muted small">Мировых вестей пока нет.</div>{/each}
      </div>
    {:else}
      <div class="chron-list mt12">
        {#each data.chronicle as c, i}
          <div class="chron-line" class:fresh={i === 0}>
            <span class="tiny muted chron-date">{c.date}</span>
            <span class="grow">{c.text}</span>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</WindowShell>

<style>
  .head-strip { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .name { font-family: var(--font-display); font-size: 15px; }
  .news-list { display: flex; flex-direction: column; gap: 9px; }
  .news-card { padding: 12px 15px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .news-card.lead { border-color: rgba(232, 178, 74, 0.4); background: linear-gradient(150deg, rgba(232, 178, 74, 0.09), rgba(255, 255, 255, 0.02)); }
  .headline { font-size: 14.5px; font-weight: 700; margin-top: 3px; }
  .course-box { padding: 12px 14px; border-radius: 13px; border: 1px solid rgba(232, 178, 74, 0.35); background: linear-gradient(150deg, rgba(232, 178, 74, 0.06), rgba(255, 255, 255, 0.02)); }
  .course-box .name { font-size: 14px; }
  .course-grid { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 7px; }
  .course-card { display: flex; flex-direction: column; gap: 4px; padding: 9px 10px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); }
  .course-card b { font-size: 11.5px; line-height: 1.25; }
  .course-card .tiny { line-height: 1.3; }
  .course-card.active { border-color: rgba(232, 178, 74, 0.65); background: var(--accent-soft); }
  .course-card .btn { margin-top: auto; padding: 5px 7px; font-size: 10.5px; gap: 4px; }
  @media (max-width: 1100px) { .course-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
  .goals { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .goal-card { padding: 13px 15px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .goal-card.done { border-color: rgba(94, 211, 155, 0.4); background: rgba(94, 211, 155, 0.05); }
  .goal-num { font-weight: 800; white-space: nowrap; }
  .goal-num span { font-weight: 600; font-size: 11.5px; }
  .ach-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .ach-card { padding: 11px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); opacity: 0.78; }
  .ach-card.earned { opacity: 1; border-color: rgba(232, 178, 74, 0.45); background: var(--accent-soft); }
  .ach-icon { width: 34px; height: 34px; border-radius: 10px; background: rgba(255, 255, 255, 0.05); color: var(--muted-2); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
  .ach-icon.earned { background: rgba(232, 178, 74, 0.2); color: var(--accent); }
  .world-list, .chron-list { display: flex; flex-direction: column; gap: 6px; }
  .world-line, .chron-line { display: flex; align-items: flex-start; gap: 9px; padding: 8px 11px; border-radius: 10px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); font-size: 12.5px; }
  .world-line.fresh, .chron-line.fresh { border-color: rgba(63, 182, 168, 0.4); background: var(--primary-soft); }
  .chron-date { width: 112px; flex-shrink: 0; padding-top: 1px; }
</style>
