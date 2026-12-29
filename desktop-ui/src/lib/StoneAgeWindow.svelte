<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, RefreshCw, Flame, Sparkles, Swords, Users, Coins, Heart, Shield, ScrollText, Globe2, AlertTriangle, Check, Landmark, Crown } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'camp';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let timer: any = null;
  $: ownedTrophies = data ? (data.trophies || []).filter((t: any) => t.owned).length : 0;

  async function load() {
    try {
      data = await api.getStoneAge();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    try {
      const res = await api.stoneAgeAction(kind, target, choice);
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
  function attitudePct(v: number) { return Math.max(0, Math.min(100, ((v || 0) + 100) / 2)); }
  function attitudeClass(v: number) { return v >= 50 ? 'green' : v <= -20 ? 'danger' : 'gold'; }
  function barClass(v: number, good = 65, bad = 35) { return v >= good ? 'green' : v <= bad ? 'danger' : 'gold'; }
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal sw" style="width: 1140px; height: 90vh">
    <div class="modal-head">
      <h2><Flame size={20} /> Первый огонь{data ? ` · ${data.stageTitle}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      <div class="sw-top">
        <div class="top-card">
          <div class="row"><span class="tiny muted">СТАДИЯ КАМЕННОГО ВЕКА</span><div class="spacer" /><span class="chip tiny">{data.era}</span></div>
          <b class="stage-name">{data.stageTitle}</b>
          {#if data.inStoneAge && data.nextStageTitle}
            <div class="row mt4"><span class="tiny muted">До стадии «{data.nextStageTitle}»</span><div class="spacer" /><b class="tiny">{data.progress} / {data.nextThreshold}</b></div>
            <div class="bar gold mt4"><i style={`width:${pct(data.progress, data.nextThreshold)}%`} /></div>
          {:else if data.hasBronze}
            <div class="tiny green-text mt4">«Бронзовая обработка» изучена — Бронзовый век!</div>
          {:else}
            <div class="tiny green-text mt4">Стадия «Вождество» достигнута — путь к бронзе открыт!</div>
          {/if}
          {#if data.bronzeBlocked}
            <div class="tiny gold-text mt4"><AlertTriangle size={11} /> {data.bronzeReason}</div>
          {/if}
          <div class="row wrap mt8">
            {#each data.stages || [] as st (st.index)}
              <span class="chip tiny" class:gold={st.current} class:green-text={st.reached && !st.current} title={`${st.threshold} очков древности`}>
                {#if st.reached}<Check size={11} />{/if} {st.title}
              </span>
            {/each}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ТОТЕМ</span><div class="spacer" /><span class="tiny gold-text">{data.totemTitle || 'не выбран'}</span></div>
          {#if data.totemTitle}
            <div class="tiny muted mt4">«{data.totemMotto}»</div>
            <div class="tiny muted mt4">{data.totemDesc}</div>
          {:else}
            <div class="tiny muted mt4">Выберите тотем на вкладке «Стойбище»: он даёт бонусы, помогает на охоте и в общении с племенами.</div>
          {/if}
          <div class="row mt8"><span class="tiny muted">ШАМАН</span><div class="spacer" /><b class="tiny">{data.shaman?.name || '—'}</b></div>
          {#if data.shaman}
            <div class="tiny muted mt4">{data.shaman.traitTitle}: {data.shaman.traitDesc}</div>
          {/if}
          {#if data.ritualCooldown > 0}<div class="tiny gold-text mt4">Шаман отдыхает: обряд через {data.ritualCooldown} дн.</div>{/if}
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ОХОТА И ПЕЩЕРЫ</span><div class="spacer" /><b class="tiny"><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          {#if data.activeHunt}
            <div class="tiny gold-text mt4"><Swords size={11} /> В походе: {data.activeHunt.title}</div>
            <div class="tiny muted mt4">осталось {data.activeHunt.daysLeft} дн. · шанс успеха {data.activeHunt.success}%</div>
            <div class="bar gold mt4"><i style={`width:${data.activeHunt.success}%`} /></div>
          {:else}
            <div class="tiny muted mt4">Охотники дома и готовы к великой охоте.</div>
          {/if}
          {#if data.huntHelp > 0}<div class="tiny green-text mt4">Помощь: +{data.huntHelp}% ({data.huntHelpBy})</div>{/if}
          <div class="row wrap mt8">
            <span class="chip tiny">трофеи {ownedTrophies}/{data.trophies.length}</span>
            <span class="chip tiny">рисунки {data.muralsFound}/{data.murals.length}</span>
            <span class="chip tiny">племена-родня {data.kinTribes}</span>
          </div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'camp'} on:click={() => (tab = 'camp')}><Flame size={14} /> Стойбище</button>
        <button class="tab" class:active={tab === 'hunt'} on:click={() => (tab = 'hunt')}><Swords size={14} /> Охота{data.activeHunt ? ' · в походе' : ''}</button>
        <button class="tab" class:active={tab === 'tribes'} on:click={() => (tab = 'tribes')}><Users size={14} /> Племена{data.tribes.length ? ` (${data.tribes.length})` : ''}</button>
        <button class="tab" class:active={tab === 'caves'} on:click={() => (tab = 'caves')}><Landmark size={14} /> Стены пещер ({data.muralsFound}/{data.murals.length})</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'camp'}
          {#if !data.inStoneAge}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Crown size={13} /> Каменный век позади</div>
              <div class="tiny muted">Страна уже вступила в новую эпоху. Каменные обряды, охота и племенные обычаи остались в летописи, а тотем и трофеи продолжают давать бонусы.</div>
            </div>
          {/if}

          <div class="section-title"><Sparkles size={14} /> Тотем стойбища</div>
          <div class="totem-grid">
            {#each data.totems || [] as t (t.id)}
              <div class="subcard" class:selected={t.selected} class:recommended={t.recommended}>
                <div class="row wrap">
                  <b>{t.title}</b>
                  {#if t.selected}<span class="chip gold tiny"><Check size={11} /> выбран</span>{/if}
                  {#if t.recommended}<span class="chip gold tiny"><Sparkles size={11} /> Совет наставника</span>{/if}
                </div>
                <div class="tiny gold-text mt4">«{t.motto}»</div>
                <div class="tiny muted mt4">{t.description}</div>
                <div class="tiny muted mt6">{t.mods}</div>
                <div class="row wrap mt6">
                  <span class="chip tiny">охота +{t.huntBonus}%</span>
                  {#if t.tribeBonus}<span class="chip tiny">племена +{t.tribeBonus}</span>{/if}
                  {#if t.laughPerTick > 0}<span class="chip tiny">смех +{formatFloat(t.laughPerTick, 2)}/день</span>{/if}
                </div>
                {#if !t.selected}
                  <button class="btn small {t.canChoose ? 'primary' : 'ghost'} mt8" disabled={busy || !t.canChoose} title={t.canChoose ? (data.totemId ? `Смена тотема: ${t.costTreasury} казны и ${t.costLaugh} смеха` : 'Выбрать тотем навсегда (первый выбор бесплатен)') : (t.reason || 'Недоступно')} on:click={() => act('choose_totem', '', t.id)}>
                    {data.totemId ? `Сменить · ${t.costTreasury} казны + ${t.costLaugh} смеха` : 'Выбрать тотем'}
                  </button>
                {/if}
              </div>
            {/each}
          </div>

          <div class="section-title mt12"><Flame size={14} /> Обряды шамана {data.shaman ? `· ${data.shaman.name} (${data.shaman.traitTitle})` : ''}</div>
          <div class="grid2">
            {#each data.rituals || [] as r (r.id)}
              <div class="subcard">
                <div class="row wrap">
                  <b>{r.title}</b>
                  <span class="chip tiny">+{r.points} очков</span>
                  <span class="chip gold tiny">+{formatFloat(r.laugh, 0)} смеха</span>
                </div>
                <div class="tiny muted mt4">{r.description}</div>
                <div class="tiny muted mt4">Цена: {r.costText}</div>
                <button class="btn small {r.available ? 'primary' : 'ghost'} mt8" disabled={busy || !r.available} title={r.available ? r.description : (r.reason || 'Недоступно')} on:click={() => act('ritual', '', r.id)}>
                  <Sparkles size={13} /> Провести обряд
                </button>
                {#if !r.available && r.reason}<span class="tiny muted ml6">{r.reason}</span>{/if}
              </div>
            {/each}
          </div>

          <div class="row wrap mt12">
            <span class="chip tiny">Обрядов: {data.ritualsDone}</span>
            <span class="chip tiny">Охот: {data.huntsDone} удачных / {data.huntsFailed} провальных</span>
            <span class="chip tiny">Художников: {data.artistsSent}</span>
            <span class="chip tiny">Племён-родни: {data.kinTribes}</span>
          </div>
        {:else if tab === 'hunt'}
          {#if data.activeHunt}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Swords size={13} /> Охотники в походе: {data.activeHunt.title}</div>
              <div class="row"><span class="small muted">Осталось дней</span><div class="spacer" /><b>{data.activeHunt.daysLeft}</b></div>
              <div class="row mt4"><span class="small muted">Шанс успеха</span><div class="spacer" /><b class="small gold-text">{data.activeHunt.success}%</b></div>
              <div class="bar gold mt4"><i style={`width:${data.activeHunt.success}%`} /></div>
              <div class="tiny muted mt4">Охота разрешится сама, когда истечёт срок. Игра при этом не останавливается.</div>
            </div>
          {:else}
            <div class="panel mb10">
              <div class="panel-title"><Swords size={13} /> Великая охота</div>
              <div class="tiny muted">Охота занимает несколько дней и требует припасов: пшеницы (приманка), дерева (рогатины) и инструментов (наконечники). Успех зависит от тотема, трофеев, стадии, помощи племени и выученных технологий. {#if data.huntHelp > 0}<b class="green-text">Сейчас помощь: +{data.huntHelp}% ({data.huntHelpBy}).</b>{/if}</div>
            </div>
          {/if}
          <div class="grid2">
            {#each data.hunts || [] as h (h.id)}
              <div class="subcard" class:owned={h.owned}>
                <div class="row wrap">
                  <b>{h.title}</b>
                  {#if h.owned}<span class="chip green tiny"><Check size={11} /> трофей добыт</span>{/if}
                </div>
                <div class="tiny muted mt4">{h.description}</div>
                <div class="row wrap mt6">
                  <span class="chip tiny">Угодья: {h.terrainsText}</span>
                  <span class="chip tiny">{h.days} дн.</span>
                  <span class="chip tiny">шанс {h.baseSuccess}%</span>
                </div>
                <div class="tiny muted mt4">Цена: {h.costText}</div>
                <div class="tiny muted mt4">Награда: +{h.points} очков древности, +{formatFloat(h.laugh, 0)} смеха, трофей «{h.trophyTitle}»</div>
                <button class="btn small {h.canStart ? 'primary' : 'ghost'} mt8" disabled={busy || !h.canStart} title={h.canStart ? h.description : (h.reason || 'Охота недоступна')} on:click={() => act('start_hunt', '', h.id)}>
                  <Swords size={13} /> Начать охоту
                </button>
                {#if !h.canStart && h.reason}<div class="tiny muted mt4">{h.reason}</div>{/if}
              </div>
            {/each}
          </div>
          <div class="section-title mt12"><Crown size={14} /> Трофеи</div>
          <div class="row wrap">
            {#each data.trophies || [] as t (t.id)}
              <span class="chip tiny" class:gold={t.owned} class:muted={!t.owned}>{#if t.owned}🏆{/if} {t.title}</span>
            {/each}
          </div>
        {:else if tab === 'tribes'}
          <div class="panel mb10">
            <div class="panel-title"><Users size={13} /> Племена рядом</div>
            <div class="tiny muted">Показаны {data.tribes.length} ближайших племён из {data.tribesTotal}. «Обряд» (10 казны, 10 пшеницы, 5 дерева) поднимает отношение. «Породниться» (60 казны, 20 пшеницы, 10 дерева, отношение ≥ 55) делает племя роднёй: оно не нападает, помогает на охоте и даёт очки древности. «Позвать на охоту» (10 пшеницы) добавляет бонус к следующей охоте.</div>
          </div>
          {#if data.tribes.length === 0}
            <div class="panel muted small">Поблизости нет племён — возможно, они уже стали частью великих держав.</div>
          {/if}
          <div class="heir-list">
            {#each data.tribes || [] as tr (`${tr.q}:${tr.r}`)}
              <div class="subcard" class:kin={tr.kin}>
                <div class="row wrap">
                  <b>{tr.name}</b>
                  <span class="chip tiny">{tr.traitTitle}</span>
                  <span class="chip tiny">{formatNumber(tr.population)} душ</span>
                  {#if tr.kin}<span class="chip gold tiny"><Heart size={11} /> родня</span>{/if}
                  {#if tr.trade}<span class="chip teal tiny"><Globe2 size={11} /> торговля</span>{/if}
                  {#if tr.giftTitle}<span class="chip tiny">дар: {tr.giftTitle}</span>{/if}
                </div>
                <div class="row mt8"><span class="small muted">Отношение</span><div class="spacer" /><b class="small {tr.attitude >= 50 ? 'green-text' : tr.attitude <= -20 ? 'danger-text' : 'gold-text'}">{tr.attitude >= 0 ? '+' : ''}{tr.attitude}</b></div>
                <div class="bar mt4 {attitudeClass(tr.attitude)}"><i style={`width:${attitudePct(tr.attitude)}%`} /></div>
                <div class="row wrap mt8">
                  <button class="btn small" disabled={busy || !tr.ritualAvailable} title={tr.ritualAvailable ? 'Обряд с племенем: 10 казны, 10 пшеницы, 5 дерева; отношение +8 и больше, +4 очка древности, +5 смеха' : (tr.ritualReason || 'Недоступно')} on:click={() => act('tribe_ritual', `${tr.q}:${tr.r}`)}><Sparkles size={13} /> Обряд</button>
                  <button class="btn small {tr.kinAvailable ? 'primary' : 'ghost'}" disabled={busy || !tr.kinAvailable} title={tr.kinAvailable ? 'Породниться с вождём: 60 казны, 20 пшеницы, 10 дерева; +15 очков древности, +10 смеха' : (tr.kinReason || 'Недоступно')} on:click={() => act('tribe_kinship', `${tr.q}:${tr.r}`)}><Heart size={13} /> Породниться</button>
                  <button class="btn small ghost" disabled={busy || !tr.helpAvailable} title={tr.helpAvailable ? 'Позвать племя на охоту: 10 пшеницы, бонус к следующей охоте' : (tr.helpReason || 'Недоступно')} on:click={() => act('tribe_hunt_help', `${tr.q}:${tr.r}`)}><Swords size={13} /> Позвать на охоту</button>
                </div>
                {#if tr.kinReason && !tr.kin}<div class="tiny muted mt4">{tr.kinReason}</div>{/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="panel mb10">
            <div class="panel-title"><Landmark size={13} /> Наскальная галерея</div>
            <div class="tiny muted">Художник находит следующую пещеру и рисует то, что видит. Каждый рисунок даёт +12 очков древности (с «Наскальной живописью» — +16), +12 смеха и +0,5% к науке навсегда.</div>
            <div class="row wrap mt8">
              <button class="btn primary" disabled={busy || !data.canArtist} title={data.canArtist ? 'Отправить художника к новой пещере' : (data.artistReason || 'Недоступно')} on:click={() => act('cave_artist', '', '')}><Sparkles size={14} /> Отправить художника · {data.artistCostText}</button>
              <span class="chip tiny">Найдено {data.muralsFound} из {data.murals.length}</span>
              {#if !data.canArtist && data.artistReason}<span class="tiny muted">{data.artistReason}</span>{/if}
            </div>
          </div>
          <div class="grid2">
            {#each data.murals || [] as m (m.id)}
              <div class="subcard mural" class:found={m.found}>
                <div class="row wrap">
                  {#if m.found}
                    <b>{m.title}</b><span class="chip green tiny"><Check size={11} /> найдено</span>
                  {:else}
                    <b class="muted">Неизвестный рисунок</b><span class="chip tiny">ещё не найден</span>
                  {/if}
                </div>
                <div class="tiny muted mt4">{m.found ? m.description : 'Художник пока не добрался до этой пещеры. Отправьте его к стенам — и рисунок появится в галерее.'}</div>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем древние тайны…</div>
    {/if}
  </div>
</div>

<style>
  .sw { max-height: 92vh; }
  .sw-top { display: grid; grid-template-columns: 1.15fr 1fr 1fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .stage-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .sw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .sw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .totem-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 9px; }
  .heir-list { display: flex; flex-direction: column; gap: 9px; }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.selected { border-color: rgba(232, 178, 74, 0.65); background: linear-gradient(150deg, rgba(232, 178, 74, 0.11), rgba(255, 255, 255, 0.02)); }
  .subcard.recommended { border-color: rgba(232, 178, 74, 0.6); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(76, 203, 189, 0.05)); }
  .subcard.kin { border-color: rgba(232, 178, 74, 0.45); }
  .subcard.owned { border-color: rgba(94, 211, 155, 0.45); }
  .subcard.mural.found { border-color: rgba(232, 178, 74, 0.45); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .ml6 { margin-left: 6px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
  .chip.muted { opacity: 0.6; }
</style>
