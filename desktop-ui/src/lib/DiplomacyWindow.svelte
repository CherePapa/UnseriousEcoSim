<script lang="ts">
  import { onMount } from 'svelte';
  import { Globe2, Handshake, Swords, Coins, Users, Shield, Heart, Package, Store, Flag, X, AlertTriangle, Sparkles, Home, UserPlus, Crown, ScrollText, Megaphone, Hammer } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import CountryFlag from './CountryFlag.svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;
  export let onopen: (name: string, payload?: any) => void = () => {};
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'countries';
  let targetId = '';
  let filter = 'all';
  let peaceRow: any = null;
  let peaceMsg = '';
  let peaceOK = false;
  let confirmWar: any = null;
  let busy = false;
  let lastDay = state?.day ?? 0;

  async function reload() {
    try {
      data = await api.getDiplomacy();
      if (peaceRow) {
        peaceRow = data.countries.find((c: any) => c.id === peaceRow.id) || null;
      }
    } catch (e) { console.error(e); }
  }
  onMount(async () => {
    lastDay = state?.day ?? 0;
    await reload();
  });
  $: if (state?.day !== undefined && state.day !== lastDay) {
    lastDay = state.day;
    if (data) reload();
  }

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try {
      const res = await fn();
      if (res?.message) lastAction = res.message;
    } catch (e) { console.error(e); }
    busy = false;
    await reload();
  }
  let lastAction = '';

  const filters = [
    { id: 'all', label: 'Все' },
    { id: 'borders', label: 'Соседи' },
    { id: 'allies', label: 'Союзники' },
    { id: 'trade', label: 'Торговля' },
    { id: 'wars', label: 'Войны' },
    { id: 'vassals', label: 'Вассалы и родня' },
  ];
  $: visibleCountries = !data ? [] : data.countries.filter((c: any) => {
    switch (filter) {
      case 'borders': return c.borders;
      case 'allies': return c.ally;
      case 'trade': return c.partner;
      case 'wars': return c.atWar;
      case 'vassals': return c.isVassal || c.isOverlord || c.royalTie;
      default: return true;
    }
  });
  async function voteCongress(v: number) {
    await act(() => api.voteCongress(v));
  }
  async function lobbyCongress() {
    await act(() => api.lobbyCongress());
  }
  $: if (data?.espionage?.targets && !data.espionage.targets.some((t: any) => t.id === targetId)) {
    targetId = data.espionage.targets[0]?.id || '';
  }
  $: spyTarget = data?.espionage?.targets?.find((t: any) => t.id === targetId) || null;
  function scoreText(score: number): string {
    if (score >= 10) return `перевес ваш (+${score})`;
    if (score <= -10) return `перевес у противника (${score})`;
    return 'равный бой';
  }
  function openWar(c: any) {
    confirmWar = c;
  }
  async function doWar() {
    const c = confirmWar;
    confirmWar = null;
    if (c) await act(() => api.diplomacyAction('war', c.id));
  }
  async function propose(term: string) {
    if (!peaceRow) return;
    const res = await api.proposePeace(peaceRow.id, term);
    peaceMsg = res?.message || '';
    peaceOK = !!res?.ok;
    await reload();
    if (res?.ok) {
      setTimeout(() => { peaceRow = null; peaceMsg = ''; }, 900);
    }
  }
  async function chooseArmy(id: string) {
    await api.selectArmy(id);
    onclose();
  }
</script>

<WindowShell title="Дипломатия и войска" width={1040} height={780} {onclose}
  tabs={[{ id: 'countries', label: 'Страны' }, { id: 'army', label: 'Войска' }, { id: 'espionage', label: 'Тайная канцелярия' }, { id: 'congress', label: 'Конгресс' }]} activeTab={tab} ontab={(id) => { if (id !== tab) lastAction = ''; tab = id; }}>
  <svelte:fragment slot="icon"><Globe2 size={20} /></svelte:fragment>

  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else if tab === 'countries'}
    <div class="summary glass-lite">
      <div class="sum-item"><Coins size={15} /><div><span class="muted tiny">Казна</span><b>{formatNumber(data.treasury)}</b></div></div>
      <div class="sum-item"><Heart size={15} /><div><span class="muted tiny">Бурчание на кухнях</span><b class:danger-text={data.weariness >= 80} class:gold-text={data.weariness >= 40}>{data.weariness}/100</b></div></div>
      <div class="sum-item"><Swords size={15} /><div><span class="muted tiny">Наглость</span><b>{data.aggression}/100</b></div></div>
      {#if data.gooseDays > 0}<div class="sum-item"><Sparkles size={15} /><div><span class="muted tiny">Трофейный гусь</span><b class="gold-text">ещё {data.gooseDays} дн.</b></div></div>{/if}
    </div>
    {#if data.chat && data.chat.length > 0}
      <div class="notice danger-box mt8"><AlertTriangle size={15} /><div><b>Соседский чат против вас: {data.chat.join(', ')}</b><div class="tiny muted">99+ сообщений. Подарок участнику поднимает отношение выше 0 — и он выходит из чата: «Я тут ни при чём».</div></div></div>
    {/if}
    {#each data.tributesIn || [] as line}<div class="notice gold-box mt8"><Coins size={14} /><span>Вам платят дань: {line}</span></div>{/each}
    {#each data.tributesOut || [] as line}<div class="notice mt8"><Coins size={14} /><span class="muted">Вы платите дань: {line}</span></div>{/each}
    {#if data.overlordName}<div class="notice mt8"><Crown size={14} /><span>Вы — вассал страны <b>{data.overlordName}</b>. Платите дань и воюете с её врагами; при отношениях не ниже 40 идёт интеграция.</span></div>{/if}
    {#if data.vassals && data.vassals.length > 0}<div class="notice gold-box mt8"><Crown size={14} /><span>Ваши вассалы: <b>{data.vassals.join(', ')}</b>. Они платят дань, ходят в ваши походы и мечтают о повышении по службе.</span></div>{/if}
    {#if data.marriageCooldown > 0}<div class="notice mt8"><Heart size={14} /><span class="muted">Сваха отдыхает: следующий династический брак возможен через {data.marriageCooldown} дн.</span></div>{/if}
    {#if lastAction}<div class="notice mt8" class:danger-box={lastAction.startsWith('✗') || lastAction.startsWith('!')} class:gold-box={!lastAction.startsWith('✗') && !lastAction.startsWith('!')}><span>{lastAction}</span></div>{/if}

    <div class="row wrap mt12 mb8">
      {#each filters as f}
        <button class="pill" class:active={filter === f.id} on:click={() => (filter = f.id)}>{f.label}</button>
      {/each}
      <div class="spacer" />
      <span class="tiny muted">Воевать можно только с соседями; союзникам нужна верность, а гусям — уважение.</span>
    </div>

    <div class="list">
      {#each visibleCountries as c (c.id)}
        <div class="row-card" class:at-war={c.atWar}>
          <CountryFlag color={c.color} archetype={c.archetype} name={c.name} id={c.id} size={38} radius={7} title={`Флаг страны ${c.name}`} />
          <div class="row-main">
            <div class="row wrap">
              <b class="name">{c.name}</b>
              <span class="chip tiny">{c.relation >= 0 ? '+' : ''}{c.relation}</span>
              {#if c.atWar}<span class="chip danger tiny"><Swords size={11} /> ВОЙНА</span>{/if}
              {#if c.ally && !c.atWar}<span class="chip green tiny"><Handshake size={11} /> СОЮЗ</span>{/if}
              {#if c.partner && !c.atWar}<span class="chip teal tiny"><Package size={11} /> ТОРГОВЛЯ</span>{/if}
              {#if c.truce > 0 && !c.atWar}<span class="chip tiny">перемирие {c.truce} дн.</span>{/if}
              {#if c.borders}<span class="chip tiny">общая граница</span>{/if}
              {#if c.isVassal}<span class="chip gold tiny"><Crown size={11} /> ВАССАЛ · интеграция {c.vassalIntegration || 0}/120</span><span class="chip tiny">дань ~{c.vassalTribute || 0}/день</span>{/if}
              {#if c.isOverlord}<span class="chip danger tiny"><Crown size={11} /> ВАШ СЮЗЕРЕН</span>{/if}
              {#if c.royalTie}<span class="chip teal tiny"><Heart size={11} /> ДИН. БРАК</span>{/if}
              {#if c.inUnion}<span class="chip gold tiny"><Crown size={11} /> {c.unionSenior ? 'ВАША УНИЯ' : 'ЛИЧНАЯ УНИЯ'} · {c.unionIntegration || 0}/90</span><span class="chip tiny">дань ~{c.unionTribute || 0}/день</span>{/if}
              {#if c.hasClaim}<span class="chip danger tiny"><Swords size={11} /> ВОЙНА ЗА НАСЛЕДСТВО</span>{/if}
            </div>
            <div class="tiny muted mt4">{c.archetype || 'народ'} · {c.era} · Доход {formatNumber(c.gdp)} · войска {formatNumber(c.army)} чел.{#if c.dynasty} · дом {c.dynasty}{/if}{#if c.heirLine} · {c.heirLine}{/if}{#if c.overlordName && !c.isVassal} · под властью {c.overlordName}{/if}</div>
            {#if c.atWar}
              <div class="war-line small mt4">
                <span class="gold-text">Война: {scoreText(c.warScore)}, идёт {c.warDays} дн.</span>
                <span class="chip tiny" title="Бурчание на кухнях противника">противник ворчит: {c.enemyWear}/100</span>
              </div>
            {/if}
          </div>
          <div class="row-actions">
            {#if c.isVassal}
              <button class="btn small" disabled={busy || !c.canGift} title={c.canGift ? '80 казны → +10 к отношению (пригодится для интеграции)' : 'Недостаточно казны или максимум отношения'} on:click={() => act(() => api.diplomacyAction('gift', c.id))}><Coins size={14} /> Подарок</button>
              <button class="btn primary small" disabled={busy || !c.canAnnex} title={c.canAnnex ? 'Присоединить интегрированного вассала' : (c.annexReason || 'Нужна полная интеграция (120 дн.)')} on:click={() => act(() => api.diplomacyAction('annex_vassal', c.id))}><Crown size={14} /> Присоединить</button>
              <button class="btn small ghost" disabled={busy} title="Отпустить вассала на волю" on:click={() => act(() => api.diplomacyAction('release_vassal', c.id))}>Отпустить</button>
            {:else if c.atWar}
              <button class="btn primary small" on:click={() => { peaceRow = c; peaceMsg = ''; }}><Handshake size={15} /> Мир…</button>
            {:else if !c.isOverlord}
              <button class="btn small" disabled={busy || !c.canGift} title={c.canGift ? '80 казны → +10 к отношению' : 'Недостаточно казны или максимум отношения'} on:click={() => act(() => api.diplomacyAction('gift', c.id))}><Coins size={14} /> Подарок</button>
              {#if !c.partner}<button class="btn small" disabled={busy || !c.canTrade} title={c.canTrade ? 'Отношение ≥ 35' : 'Нужно отношение ≥ 35 и мир'} on:click={() => act(() => api.diplomacyAction('trade', c.id))}><Package size={14} /> Торговля</button>{/if}
              {#if c.ally}
                <button class="btn small ghost" disabled={busy} on:click={() => act(() => api.diplomacyAction('break', c.id))}>Расторгнуть</button>
              {:else}
                <button class="btn small" disabled={busy || !c.canAlly} title={c.canAlly ? 'Отношение ≥ 60' : 'Нужно отношение ≥ 60 и мир'} on:click={() => act(() => api.diplomacyAction('ally', c.id))}><Handshake size={14} /> Союз</button>
                <button class="btn small danger" disabled={busy || !c.canWar} title={c.canWar ? 'Объявить войну' : 'Нужны общая граница, отсутствие перемирия и союза'} on:click={() => openWar(c)}><Swords size={14} /> Война</button>
              {/if}
              {#if !c.royalTie}
                <button class="btn small" disabled={busy || !c.canMarry} title={c.canMarry ? 'Династический брак: 60 казны, +3% торговли и +2% науки (бонусы — максимум от трёх браков)' : (c.marriageReason || 'Брак недоступен')} on:click={() => act(() => api.diplomacyAction('marriage', c.id))}><Heart size={14} /> Брак</button>
              {/if}
              <button class="btn small" disabled={busy || !c.canVassal} title={c.canVassal ? 'Принять присягу: отношение ≥ 25 и перевес сил 1.35× по доходу и войску' : (c.vassalReason || 'Вассалитет недоступен')} on:click={() => act(() => api.diplomacyAction('vassal', c.id))}><Crown size={14} /> Вассал</button>
              {#if c.inUnion && c.unionSenior}
                <button class="btn primary small" disabled={busy || !c.canAnnexUnion} title={c.canAnnexUnion ? 'Мирно присоединить интегрированную младшую корону' : (c.annexUnionReason || 'Уния ещё не интегрирована (90 дн.)')} on:click={() => act(() => api.dynastyAction('annex_union', c.id))}><Crown size={14} /> Присоединить унию</button>
              {:else if !c.inUnion && !c.isVassal && !c.ally}
                {#if c.canUnion || c.royalTie || c.dynasty}
                  <button class="btn small" disabled={busy || !c.canUnion} title={c.canUnion ? 'Личная уния: 40 казны; младшая корона платит дань и вступает в ваши войны' : (c.unionReason || 'Для унии нужен династический брак и отношение ≥ 65')} on:click={() => act(() => api.dynastyAction('offer_union', c.id))}><Heart size={14} /> Уния</button>
                {/if}
                {#if c.canPressClaim || c.royalTie}
                  <button class="btn small ghost" disabled={busy || !c.canPressClaim} title={c.canPressClaim ? 'Предъявить права на корону: 50 казны и война за наследство; победа (счёт ≥ 40) соединит короны унией' : (c.claimReason || 'Права на корону пока не на что предъявить')} on:click={() => act(() => api.dynastyAction('press_claim', c.id))}><Swords size={14} /> Права на корону</button>
                {/if}
              {/if}
            {/if}
          </div>
        </div>
      {/each}
      {#if visibleCountries.length === 0}<div class="muted small empty">Подходящих стран нет.</div>{/if}
    </div>
  {:else if tab === 'espionage'}
    <div class="summary glass-lite">
      <div class="sum-item"><Coins size={15} /><div><span class="muted tiny">Казна</span><b>{formatNumber(data.treasury)}</b></div></div>
      <div class="sum-item"><Sparkles size={15} /><div><span class="muted tiny">Успешных операций</span><b>{data.espionage.successes}</b></div></div>
      <div class="sum-item"><AlertTriangle size={15} /><div><span class="muted tiny">Провалов</span><b class:danger-text={data.espionage.failures > 0}>{data.espionage.failures}</b></div></div>
      <div class="sum-item"><Shield size={15} /><div><span class="muted tiny">Готовность канцелярии</span><b class:gold-text={data.espionage.cooldown > 0}>{data.espionage.cooldown > 0 ? 'через ' + data.espionage.cooldown + ' дн.' : 'готова'}</b></div></div>
    </div>
    {#if lastAction}
      <div class="notice mt8" class:danger-box={lastAction.startsWith('✗') || lastAction.startsWith('!')} class:gold-box={!lastAction.startsWith('✗') && !lastAction.startsWith('!')}><span>{lastAction}</span></div>
    {/if}
    <div class="row wrap mt12 mb8">
      <span class="small muted">Цель операции:</span>
      <select class="spy-select" bind:value={targetId} on:change={() => (lastAction = '')}>
        {#each data.espionage.targets || [] as t (t.id)}
          <option value={t.id}>{t.name} · отношение {t.relation >= 0 ? '+' : ''}{t.relation}{#if t.atWar} · война{/if}</option>
        {/each}
      </select>
      <div class="spacer" />
      <span class="tiny muted">{data.espionage.hint}</span>
    </div>
    {#if spyTarget}
      <div class="list">
        {#each spyTarget.missions || [] as m (m.id)}
          <div class="row-card" class:cannot={!m.available}>
            <div class="row-main">
              <div class="row wrap">
                <b class="name">{m.title}</b>
                <span class="chip tiny"><Coins size={11} /> {Math.round(m.cost)}</span>
                <span class="chip tiny" class:green={m.chancePct >= 65} class:gold={m.chancePct >= 45 && m.chancePct < 65} class:danger={m.chancePct < 45}>шанс {m.chancePct}%</span>
                {#if m.laugh > 0}<span class="chip tiny">+{Math.round(m.laugh)} смеха</span>{/if}
                <span class="chip tiny danger-text">провал: отношения −{m.failRelation}</span>
              </div>
              <div class="tiny muted mt4">{m.description}</div>
              {#if !m.available && m.reason}<div class="tiny danger-text mt4">{m.reason}</div>{/if}
            </div>
            <div class="row-actions">
              <button class="btn primary small" disabled={busy || !m.available} title={m.reason || ''} on:click={() => act(() => api.runEspionage(targetId, m.id))}>Провести операцию</button>
            </div>
          </div>
        {/each}
      </div>
    {:else}
      <div class="muted small empty">Нет доступных целей.</div>
    {/if}
  {:else if tab === 'congress'}
    {@const cg = data.congress}
    <div class="summary glass-lite">
      <div class="sum-item"><Coins size={15} /><div><span class="muted tiny">Казна</span><b>{formatNumber(data.treasury)}</b></div></div>
      <div class="sum-item"><ScrollText size={15} /><div><span class="muted tiny">Конгресс</span><b>{cg.active ? '№' + cg.number + ' · заседает' : 'не заседает'}</b></div></div>
      <div class="sum-item"><Crown size={15} /><div><span class="muted tiny">Ваш вес голоса</span><b>{cg.playerWeight || 0}</b></div></div>
      {#if cg.active}
        <div class="sum-item"><Sparkles size={15} /><div><span class="muted tiny">До итогов</span><b class:gold-text={cg.daysLeft <= 3}>{cg.daysLeft} дн.</b></div></div>
      {/if}
    </div>
    {#if lastAction}
      <div class="notice mt8" class:danger-box={lastAction.startsWith('✗') || lastAction.startsWith('!')} class:gold-box={!lastAction.startsWith('✗') && !lastAction.startsWith('!')}><span>{lastAction}</span></div>
    {/if}
    {#if cg.active}
      <div class="panel mt12">
        <div class="panel-title"><ScrollText size={13} /> Резолюция «{cg.topicTitle}»</div>
        <p class="small muted">{cg.topicDescription}</p>
        <div class="notice gold-box mt8"><Sparkles size={14} /><span><b>Эффект:</b> {cg.topicEffect}</span></div>
        <div class="row wrap mt12">
          <span class="chip tiny">делегаты «за»: {cg.aiFor}</span>
          <span class="chip tiny">делегаты «против»: {cg.aiAgainst}</span>
          <span class="chip tiny">ваш голос: <b>{cg.playerWeight}</b> (вес = доход + армия + союзники)</span>
          {#if cg.playerVoted}<span class="chip gold tiny">вы уже проголосовали: {cg.playerVote > 0 ? 'за' : cg.playerVote < 0 ? 'против' : 'воздержались'}</span>{/if}
        </div>
        <div class="row wrap mt8">
          <span class="chip" class:green={cg.forecastPasses} class:danger={!cg.forecastPasses}>прогноз: «за» {cg.forecastFor} · «против» {cg.forecastAgainst} → {cg.forecastPasses ? 'примется' : 'провалится'}</span>
          <span class="chip tiny">агитация: {cg.lobby}/{cg.maxLobby} · {Math.round(cg.lobbyCost)} казны за печенье</span>
        </div>
        <div class="row wrap mt12">
          <button class="btn small primary" class:selected={cg.playerVote === 1 && cg.playerVoted} disabled={busy || (cg.playerVoted && cg.playerVote === 1)} title={cg.playerVoted && cg.playerVote === 1 ? 'Ваш текущий голос' : 'Поддержать резолюцию'} on:click={() => voteCongress(1)}>Голосовать «за»</button>
          <button class="btn small" class:selected={cg.playerVote === 0 && cg.playerVoted} disabled={busy || (cg.playerVoted && cg.playerVote === 0)} title={cg.playerVoted && cg.playerVote === 0 ? 'Ваш текущий голос' : 'Воздержаться'} on:click={() => voteCongress(0)}>Воздержаться</button>
          <button class="btn small danger" class:selected={cg.playerVote === -1 && cg.playerVoted} disabled={busy || (cg.playerVoted && cg.playerVote === -1)} title={cg.playerVoted && cg.playerVote === -1 ? 'Ваш текущий голос' : 'Выступить против'} on:click={() => voteCongress(-1)}>Голосовать «против»</button>
          <div class="spacer" />
          <button class="btn small" disabled={busy || !cg.canLobby} title={cg.canLobby ? 'Чай и печенье делегатам: +35% вашего веса к выбранной стороне' : (cg.lobbyReason || 'Агитация недоступна')} on:click={lobbyCongress}><Megaphone size={14} /> Агитировать</button>
        </div>
        {#if cg.playerVoted}
          <div class="tiny muted mt8">Голос можно поменять до конца сессии — делегаты делают вид, что давно этого ждали.</div>
        {/if}
        {#if cg.canLobby || cg.lobby < cg.maxLobby}
          <div class="tiny muted mt8">Агитация усиливает вашу сторону (а без голоса — сторону «за»): делегаты очень любят печенье. За сессию — не больше {cg.maxLobby} раз.</div>
        {/if}
      </div>
    {:else}
      <div class="notice mt12"><AlertTriangle size={14} /><span>Великий конгресс соберётся через <b>{cg.nextIn}</b> дн.{#if cg.number} Последний конгресс был №{cg.number}.{/if} Пока делегаты разъезжают по домам и рассказывают, как они спасли мир.</span></div>
    {/if}
    {#if cg.activeResolutions && cg.activeResolutions.length > 0}
      <div class="panel-title mt12"><Sparkles size={13} /> Действующие резолюции</div>
      <div class="list mt8">
        {#each cg.activeResolutions as r (r.id)}
          <div class="row-card">
            <div class="row-main">
              <div class="row wrap"><b class="name">{r.title}</b><span class="chip tiny">ещё {r.daysLeft} дн.</span></div>
              <div class="tiny muted mt4">{r.effect}</div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
    {#if cg.history && cg.history.length > 0}
      <div class="panel-title mt12"><ScrollText size={13} /> Летопись конгрессов</div>
      <div class="list mt8">
        {#each [...cg.history].reverse() as line}
          <div class="notice"><span>{line}</span></div>
        {/each}
      </div>
    {/if}
    <div class="hints-box mt12 tiny muted">{cg.hint}</div>
  {:else}
    <!-- Вкладка «Войска» -->
    {@const army = data.army}
    <div class="summary glass-lite">
      <div class="sum-item"><Users size={15} /><div><span class="muted tiny">Полков</span><b>{army.count}</b></div></div>
      <div class="sum-item"><Shield size={15} /><div><span class="muted tiny">Солдат / лимит</span><b>{formatNumber(army.total)} / {formatNumber(army.limit)}</b></div></div>
      <div class="sum-item"><Coins size={15} /><div><span class="muted tiny">Содержание</span><b>{army.upkeep.toFixed(1)} казны/день</b></div></div>
      <div class="sum-item"><Heart size={15} /><div><span class="muted tiny">Бурчание на кухнях</span><b class:danger-text={data.weariness >= 80} class:gold-text={data.weariness >= 40}>{data.weariness}/100</b></div></div>
    </div>
    <div class="notice gold-box mt8"><Coins size={14} /><div><b>Лимит армии</b> — 6% населения с поправкой на эпоху. <span class="muted">Содержание — 0.008 казны за солдата в день: без денег падает мораль и бегут солдаты.</span></div></div>
    <div class="notice mt8"><Sparkles size={14} /><span>{data.kitchen}</span></div>
    {#if army.supplyLines && army.supplyLines.length > 0}
      <div class="notice mt8" class:danger-box={army.unsupplied} class:gold-box={!army.unsupplied}>
        <Shield size={14} />
        <div>
          <b>Снабжение полков{#if army.unsupplied} — БЕЗ СНАБЖЕНИЯ {army.unsuppliedDays} дн.{/if}:</b>
          <div class="row wrap mt4">
            {#each army.supplyLines as l (l.good)}
              <span class="chip tiny" class:danger={!l.ok} class:green={l.ok}>{l.name}: {l.amount.toFixed(1)}/день (есть {Math.floor(l.have)})</span>
            {/each}
          </div>
          {#if army.unsupplied}
            <div class="tiny danger-text mt4">Нет снабжения: мораль −5 в день, бой ×0.3, найм и пополнение недоступны; через 5 дней начнётся дезертирство. Постройте нужные мастерские или купите припасы на «Рынке» (4).</div>
          {:else}
            <div class="tiny muted mt4">Каждый день полки съедают провиант, обмундирование и инструменты (с Нового времени — порох, в Индустрии — сталь). Без снабжения полк теряет мораль и дерётся вполсилы.</div>
          {/if}
        </div>
      </div>
    {/if}

    <div class="recruit panel mt12">
      <div class="panel-title"><UserPlus size={13} /> Наём полка в столице</div>
      <div class="row wrap between">
        <div class="small">
          Следующий полк: <b>{army.offer.size} чел.</b> · казна <b>{Math.round(army.offer.treasury)}</b> · инструменты <b>{Math.round(army.offer.tools)}</b> · железо <b>{Math.round(army.offer.iron)}</b>{#if army.offer.cloth} · ткани <b>{Math.round(army.offer.cloth)}</b>{/if}
          {#if army.offer.cloth > 0}
            <div class="tiny muted mt4">
              После найма останется ткани: <b class:green-text={(army.offer.clothDaysAfter || 0) >= 10} class:danger-text={(army.offer.clothDaysAfter || 0) < 5}>{formatFloat(army.offer.clothAfter, 0)}</b>
              {#if army.offer.clothDaysAfter > 0} — полкам хватит на <b>{formatFloat(army.offer.clothDaysAfter, 1)} дн.</b> (сейчас {formatFloat(army.offer.clothDaysNow, 1)} дн.){:else if army.offer.clothAfter <= 0} — на обмундирование нового полка ткани хватит, а на снабжение не останется{:else if army.offer.clothDaysNow > 0} — полкам ткани не останется{/if}
            </div>
          {/if}
          {#if army.offer.reason}<div class="tiny danger-text mt4">Наём недоступен: {army.offer.reason}</div>{/if}
          {#if army.toolsHint}
            <div class="tiny teal-text mt4">{army.toolsHint}</div>
            <div class="row wrap mt6">
              <button class="btn small" on:click={() => onopen('build', { q: army.capitalQ, r: army.capitalR })}><Hammer size={13} /> Постройки столицы (7)</button>
              <button class="btn small" on:click={() => onopen('market')}><Store size={13} /> Рынок (4)</button>
            </div>
          {/if}
        </div>
        <button class="btn primary" disabled={busy || !army.canRaise} on:click={() => act(() => api.raiseArmy())}><UserPlus size={16} /> Создать полк</button>
      </div>
    </div>

    {#if !army.armies || army.armies.length === 0}
      <div class="muted small empty">Полков нет. Наберите первый полк в столице — он сразу появится на карте.</div>
    {/if}
    <div class="list mt8">
      {#each army.armies || [] as a (a.id)}
        <div class="row-card" class:selected={a.selected}>
          <div class="row-main">
            <div class="row wrap">
              <b class="name">{a.display}</b>
              {#if a.wins > 0}<span class="chip tiny">побед: {a.wins}</span>{/if}
              {#if a.selected}<span class="chip gold tiny">выбран на карте</span>{/if}
              {#if a.inBattle}<span class="chip danger tiny"><Swords size={11} /> бой на гексе</span>{/if}
              {#if a.moving && a.hasDest}<span class="chip gold tiny">в пути: {a.daysLeft} дн. → ({a.destQ}; {a.destR})</span>{/if}
              {#if a.occupying}<span class="chip teal tiny">оккупирует гекс</span>{/if}
            </div>
            <div class="row wrap mt4">
              <span class="tiny">Бойцов: <b>{Math.round(a.strength)} / {Math.round(a.max)}</b> · мораль {Math.round(a.morale)}/100</span>
              <div class="bar gold morale"><i style={`width:${a.morale}%`} /></div>
            </div>
            <div class="tiny muted mt4">Гекс ({a.q}; {a.r}) · {a.tileOwner} · {#if a.onOwn}своя земля{:else}чужая земля{/if}</div>
          </div>
          <div class="row-actions">
            <button class="btn small primary" disabled={a.selected} on:click={() => chooseArmy(a.id)}>Выбрать</button>
            {#if a.strength < a.max - 0.5}
              <button class="btn small" disabled={busy || !a.canReinforce} title={a.canReinforce ? `Пополнить на ${a.reinforceMissing} чел.: ${Math.round(a.reinforceTreasury)} казны, ${Math.round(a.reinforceTools)} инстр., ${Math.round(a.reinforceIron)} железа${a.reinforceWheat ? ', ' + Math.round(a.reinforceWheat) + ' пшеницы' : ''}` : (a.reinforceReason || 'Пополнение недоступно')} on:click={() => act(() => api.reinforceArmy(a.id))}>Пополнить</button>
            {/if}
            {#if a.canMerge}
              <button class="btn small" disabled={busy} title="Объединить все стоящие здесь полки в один" on:click={() => act(() => api.mergeArmies(a.id))}>Объединить ({a.mergeCount})</button>
            {/if}
            {#if a.canSplit}
              <button class="btn small" disabled={busy} title="Разделить полк на два отряда" on:click={() => act(() => api.splitArmy(a.id))}>Разделить</button>
            {/if}
            <button class="btn small" disabled={busy} on:click={() => act(() => api.orderArmyHome(a.id))}><Home size={14} /> Домой</button>
            <button class="btn small danger" disabled={busy} on:click={() => act(() => api.disbandArmy(a.id))}>Распустить</button>
          </div>
        </div>
      {/each}
    </div>
    <div class="hints-box mt12 tiny muted">
      Как воевать: нажмите «Выбрать», затем кликните гекс на карте. Свои гексы и земля врага проходимы; море, чужая мирная земля и племена — нет. При встрече с вражескими полками начинается многодневная битва: окно битвы открывается само, тактику («Строй», «Натиск», «Обход», «Окоп», «Гусиный клич») можно менять в любой момент. На вражеском гексе без защитников полк начинает оккупацию и закрепляет его за 2–4 дня, а после победы в битве — сразу двигается к закреплению. Пополнение доступно в своём городе или столице, объединение и разделение — для стоящих на одном гексе полков. Esc снимает выбор полка.
    </div>
  {/if}
</WindowShell>

{#if confirmWar}
  <div class="overlay" style="z-index:70" on:mousedown|self={() => (confirmWar = null)} role="presentation">
    <div class="glass modal" style="width:560px">
      <div class="modal-head"><h2><Swords size={19} /> Объявить войну?</h2></div>
      <div class="modal-body">
        <p>Напасть на страну «{confirmWar.name}»? Война разорвёт торговый договор и испортит отношения. Полки смогут занимать вражеские гексы и закреплять их за собой.</p>
        <p class="tiny muted mt8">Союзники защитника могут вступиться — или прислать гуся мира.</p>
      </div>
      <div class="modal-foot">
        <button class="btn ghost" on:click={() => (confirmWar = null)}>Отмена</button>
        <button class="btn danger" on:click={doWar}><Swords size={15} /> Начать войну</button>
      </div>
    </div>
  </div>
{/if}

{#if peaceRow}
  <div class="overlay" style="z-index:70" on:mousedown|self={() => (peaceRow = null)} role="presentation">
    <div class="glass modal" style="width:820px; height:700px">
      <div class="modal-head">
        <h2><Handshake size={20} /> Мировая на троих со страной «{peaceRow.name}»</h2>
        <div class="spacer" />
        <button class="btn ghost icon" on:click={() => (peaceRow = null)}><X size={18} /></button>
      </div>
      <div class="modal-body">
        <div class="peace-head">
          <span class="chip gold">Перевес: {peaceRow.warScore >= 0 ? '+' : ''}{peaceRow.warScore}</span>
          <span class="chip">Бурчание: у вас {data.weariness}/100 · у противника {peaceRow.enemyWear}/100</span>
        </div>
        {#if peaceMsg}
          <div class="notice mt8" class:danger-box={!peaceOK} class:gold-box={peaceOK}><span>{peaceMsg}</span></div>
        {/if}
        <div class="peace-list mt12">
          {#each peaceRow.peace as opt (opt.term)}
            <div class="peace-card" class:unavailable={!opt.available}>
              <div class="grow">
                <b>{opt.title}</b>
                <p class="small muted mt4">{opt.description}</p>
                {#if !opt.available}<div class="tiny danger-text mt4">{opt.reason}</div>{/if}
              </div>
              <button class="btn primary small" disabled={!opt.available} on:click={() => propose(opt.term)}>Предложить</button>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .glass-lite { background: rgba(15, 24, 38, 0.55); border: 1px solid var(--border); border-radius: 12px; padding: 10px 12px; }
  .summary { display: flex; gap: 18px; flex-wrap: wrap; }
  .sum-item { display: flex; align-items: center; gap: 8px; }
  .sum-item :global(svg) { color: var(--muted-2); }
  .sum-item div { display: flex; flex-direction: column; line-height: 1.25; }
  .sum-item b { font-size: 13.5px; font-weight: 800; }
  .spy-select { background: rgba(0, 0, 0, 0.3); color: var(--text); border: 1px solid var(--border-strong); border-radius: 8px; padding: 6px 9px; font-size: 12.5px; outline: none; max-width: 360px; }
  .row-card.cannot { opacity: 0.78; }
  .notice { display: flex; gap: 9px; align-items: flex-start; padding: 9px 12px; border-radius: 11px; background: rgba(255, 255, 255, 0.035); border: 1px solid var(--border); font-size: 12.5px; }
  .notice :global(svg) { flex-shrink: 0; margin-top: 2px; color: var(--muted); }
  .gold-box { border-color: rgba(232, 178, 74, 0.35); background: var(--accent-soft); }
  .gold-box :global(svg) { color: var(--accent); }
  .danger-box { border-color: rgba(227, 106, 106, 0.4); background: var(--danger-soft); }
  .danger-box :global(svg) { color: var(--danger); }
  .pill { border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); border-radius: 99px; padding: 4px 12px; font-size: 12px; font-weight: 700; cursor: pointer; transition: all 0.15s ease; }
  .pill:hover { color: var(--text); border-color: var(--border-strong); }
  .pill.active { background: var(--primary-soft); border-color: rgba(63, 182, 168, 0.5); color: var(--primary-hi); }
  .list { display: flex; flex-direction: column; gap: 7px; }
  .row-card { display: flex; align-items: center; gap: 12px; padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); transition: border-color 0.15s ease, background 0.15s ease; }
  .row-card:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.045); }
  .row-card.at-war { border-color: rgba(227, 106, 106, 0.32); background: rgba(227, 106, 106, 0.045); }
  .row-card.selected { border-color: rgba(232, 178, 74, 0.55); background: var(--accent-soft); }
  .swatch.big { width: 34px; height: 34px; box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.12), 0 4px 12px rgba(0, 0, 0, 0.3); flex-shrink: 0; }
  .row-main { flex: 1; min-width: 0; }
  .name { font-family: var(--font-display); font-size: 14.5px; }
  .row-actions { display: flex; gap: 6px; flex-wrap: wrap; justify-content: flex-end; max-width: 420px; flex-shrink: 0; }
  .btn.selected { border-color: rgba(232, 178, 74, 0.65); background: var(--accent-soft); color: var(--accent); }
  .war-line { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .recruit .between { justify-content: space-between; }
  .morale { width: 88px; }
  .empty { padding: 20px 0; text-align: center; }
  .hints-box { padding: 10px 12px; border-radius: 11px; border: 1px dashed var(--border); line-height: 1.55; }
  .peace-head { display: flex; gap: 8px; flex-wrap: wrap; }
  .peace-list { display: flex; flex-direction: column; gap: 8px; }
  .peace-card { display: flex; align-items: center; gap: 12px; padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .peace-card.unavailable { opacity: 0.62; }
</style>
