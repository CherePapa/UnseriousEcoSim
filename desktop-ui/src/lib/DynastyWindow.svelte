<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { X, Crown, RefreshCw, Swords, Shield, Heart, Users, Coins, AlertTriangle, Sparkles, ScrollText, Globe2, Check } from 'lucide-svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'dynasty';
  let busy = false;
  let msg = '';
  let msgBad = false;
  let confirmExec = '';
  let timer: any = null;

  async function load() {
    try {
      data = await api.getDynasty();
    } catch (e) { console.error(e); }
  }
  async function act(kind: string, target = '', choice = '') {
    if (busy) return;
    busy = true;
    confirmExec = '';
    try {
      const res = await api.dynastyAction(kind, target, choice);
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

  function pct(v: number) { return Math.max(0, Math.min(100, v || 0)); }
  function barClass(v: number, good = 65, bad = 35) { return v >= good ? 'green' : v <= bad ? 'danger' : 'gold'; }
  function ageLabel(n: number) {
    const a = Math.abs(n) % 100;
    const b = a % 10;
    if (a > 10 && a < 20) return `${n} лет`;
    if (b === 1) return `${n} год`;
    if (b >= 2 && b <= 4) return `${n} года`;
    return `${n} лет`;
  }
</script>

<div class="overlay" on:mousedown|self={onclose} role="presentation">
  <div class="glass modal dw" style="width: 1120px; height: 88vh">
    <div class="modal-head">
      <h2><Crown size={20} /> Корона и кровь{data?.dynasty ? ` · дом ${data.dynasty}` : ''}</h2>
      <div class="spacer" />
      <button class="btn ghost small" on:click={load} title="Обновить"><RefreshCw size={14} /> Обновить</button>
      <button class="btn ghost icon" on:click={onclose}><X size={18} /></button>
    </div>

    {#if data}
      <div class="dw-top">
        <div class="top-card">
          <div class="tiny muted">ПРАВИТЕЛЬ</div>
          <b class="ruler-name">{data.rulerName}</b>
          <div class="tiny muted">{ageLabel(data.rulerAge)} · {data.government}{#if data.rulerAge >= 60} · почтенный возраст{/if}</div>
          <div class="row wrap mt4">
            <span class="chip gold tiny" title={data.rulerQuirkDesc}>«{data.rulerQuirk || 'без причуд'}»</span>
            {#if data.isElective}<span class="chip teal tiny">выборная монархия</span>{/if}
            {#if data.regency}<span class="chip danger tiny">регентство</span>{/if}
            {#if data.election}<span class="chip gold tiny">выборы!</span>{/if}
          </div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">ЛЕГИТИМНОСТЬ</span><div class="spacer" /><b>{data.legitimacy}/100</b></div>
          <div class="bar mt4 {barClass(data.legitimacy)}"><i style={`width:${pct(data.legitimacy)}%`} /></div>
          <div class="tiny muted mt4">{data.legitimacy >= 75 ? 'Помазанник: +3% к науке, торговле и армии' : data.legitimacy < 35 ? 'Слабая власть: −5% к науке, торговле и армии' : 'Трон стоит, придворные делают вид, что верят'}</div>
          <div class="row mt8"><span class="tiny muted">ПРЕСТИЖ ДОМА · {data.prestigeTitle}</span><div class="spacer" /><b>{data.prestige}/100</b></div>
          <div class="bar gold mt4"><i style={`width:${pct(data.prestige)}%`} /></div>
        </div>
        <div class="top-card">
          <div class="row"><span class="tiny muted">КАЗНА</span><div class="spacer" /><b><Coins size={12} /> {formatNumber(data.treasury)}</b></div>
          <div class="tiny muted mt4">Взросление: {data.adultAge} дворцовых лет (год = 30 дн.)</div>
          <div class="tiny muted mt4">Заговор опасен с {data.plotTrigger}/100; до переворота {data.plotDaysToCoup} дн.</div>
          <div class="row wrap mt8">
            <span class="chip tiny">смен власти: {data.rulerChanges}</span>
            <span class="chip tiny">регентств: {data.regenciesSurvived}</span>
            <span class="chip tiny">раскрыто заговоров: {data.plotsFoiled}</span>
          </div>
        </div>
      </div>

      <div class="tabs">
        <button class="tab" class:active={tab === 'dynasty'} on:click={() => (tab = 'dynasty')}><Crown size={14} /> Династия и наследники</button>
        <button class="tab" class:active={tab === 'plots'} on:click={() => (tab = 'plots')}><AlertTriangle size={14} /> Заговоры{data.pretenders?.length ? ` (${data.pretenders.length})` : ''}</button>
        <button class="tab" class:active={tab === 'unions'} on:click={() => (tab = 'unions')}><Globe2 size={14} /> Унии и наследство{data.unions?.length || data.claims?.length ? ` (${(data.unions?.length || 0) + (data.claims?.length || 0)})` : ''}</button>
      </div>

      <div class="modal-body">
        {#if msg}<div class="notice mb8" class:danger-box={msgBad} class:gold-box={!msgBad}><span>{msg}</span></div>{/if}

        {#if tab === 'dynasty'}
          {#if data.election}
            <div class="panel gold-panel mb10">
              <div class="panel-title"><Crown size={13} /> Выборы государя · осталось {data.election.daysLeft} дн.</div>
              <div class="tiny muted mb8">Выборная монархия: Совет знати выбирает нового правителя из наследников и претендентов. Если не выбрать, гусиный жребий решит сам — по притязаниям и лояльности.</div>
              <div class="grid2">
                {#each data.election.candidates as cnd (cnd.id)}
                  <div class="subcard">
                    <div class="row wrap"><b>{cnd.name}</b><span class="chip tiny">{ageLabel(cnd.age)}</span>{#if cnd.designated}<span class="chip gold tiny">назначенный</span>{/if}</div>
                    <div class="tiny muted mt4">{cnd.status} · {cnd.quirkTitle || 'без характера'}{#if cnd.upbringing} · воспитание: {cnd.upbringing}{/if}</div>
                    <div class="row wrap mt8">
                      <span class="chip tiny">Притязания {cnd.claim}</span>
                      <span class="chip tiny">Легитимность {cnd.legitimacy}</span>
                      <span class="chip tiny">Лояльность {cnd.loyalty}</span>
                    </div>
                    <button class="btn primary small mt8" disabled={busy} on:click={() => act('elect', cnd.id)}><Check size={14} /> Избрать</button>
                  </div>
                {/each}
              </div>
            </div>
          {/if}

          {#if data.regency}
            <div class="panel warn-panel mb10">
              <div class="panel-title"><Shield size={13} /> Регентство: {data.regency.regentName} ({data.regency.regentRoleTitle})</div>
              <div class="tiny muted mb8">Малолетний правитель ещё не правит. Регент правит вовсю: до совершеннолетия {data.regency.daysLeft} дн. Если риск узурпации дойдёт до 100 — регент заберёт корону себе.</div>
              <div class="row"><span class="small muted">Риск узурпации</span><div class="spacer" /><b class="small" class:danger-text={data.regency.usurpRisk >= 60}>{data.regency.usurpRisk}/100 · {data.regency.riskLabel}</b></div>
              <div class="bar mt4 {barClass(100 - data.regency.usurpRisk, 65, 35)}"><i style={`width:${pct(data.regency.usurpRisk)}%`} /></div>
              <div class="row mt8"><span class="small muted">Лояльность регента</span><div class="spacer" /><b class="small">{data.regency.loyalty}/100</b></div>
              <div class="row wrap mt8">
                {#each data.regentRoles || [] as r (r.id)}
                  <button class="btn small ghost" disabled={busy || !r.available || data.treasury < data.changeRegentCost} title={r.available ? `${r.name} · сменить регента за ${data.changeRegentCost} казны (риск −15)` : 'На этой должности никого нет'} on:click={() => act('change_regent', '', r.id)}>
                    {r.title}{#if r.name}: {r.name}{/if} · {data.changeRegentCost}
                  </button>
                {/each}
              </div>
            </div>
          {/if}

          <div class="section-title"><Users size={14} /> Наследники и преемники</div>
          {#if data.heirs.length === 0}
            <div class="panel muted small">Наследников нет. Если правитель умрёт, корона достанется случайному дворянину, легитимность рухнет, а претенденты потирают руки. Новый наследник может родиться — но лучше не доводить до этого.</div>
          {/if}
          <div class="heir-list">
            {#each data.heirs as h (h.id)}
              <div class="subcard heir-card" class:designated={h.designated}>
                <div class="row wrap">
                  <b class="heir-name">{h.name}</b>
                  {#if h.designated}<span class="chip gold tiny"><Crown size={11} /> наследник</span>{/if}
                  <span class="chip tiny">{ageLabel(h.age)}</span>
                  <span class="chip tiny" class:gold-text={!h.adult} class:green-text={h.adult}>{h.status}</span>
                  {#if h.married}<span class="chip teal tiny"><Heart size={11} /> {h.spouseLine || 'в браке'}</span>{/if}
                  {#if h.dynasty && h.dynasty !== data.dynasty}<span class="chip tiny">дом {h.dynasty}</span>{/if}
                </div>
                <div class="row wrap mt6">
                  <span class="chip tiny">Характер: {h.quirkTitle || 'не проявился'}</span>
                  {#if h.upbringingTitle}<span class="chip teal tiny">Воспитание: {h.upbringingTitle}</span>{/if}
                  {#if h.designated}<span class="chip gold tiny">официальный наследник</span>{/if}
                </div>
                <div class="mini-bars mt8">
                  <div><span class="tiny muted">Притязания</span><div class="bar gold"><i style={`width:${pct(h.claim)}%`} /></div><b class="tiny">{h.claim}</b></div>
                  <div><span class="tiny muted">Лояльность</span><div class="bar"><i style={`width:${pct(h.loyalty)}%`} /></div><b class="tiny">{h.loyalty}</b></div>
                  <div><span class="tiny muted">Легитимность</span><div class="bar green"><i style={`width:${pct(h.legitimacy)}%`} /></div><b class="tiny">{h.legitimacy}</b></div>
                </div>
                <div class="row wrap mt8">
                  {#if !h.designated}
                    <button class="btn small" disabled={busy} on:click={() => act('designate', h.id)}><Crown size={13} /> Назначить наследником</button>
                  {/if}
                  {#if !h.married}
                    <button class="btn small ghost" disabled={busy || data.treasury < data.marryNobleCost} title={`Брак с местной знатью: ${data.marryNobleCost} казны, +лояльность знати и легитимность наследника`} on:click={() => act('marry_noble', h.id)}><Heart size={13} /> Знатный брак · {data.marryNobleCost}</button>
                    <button class="btn small ghost" disabled={busy || data.treasury < data.marryForeignCost} title={`Иностранный брак: ${data.marryForeignCost} казны, династический брак с лучшей державой, задел для личной унии`} on:click={() => act('marry_foreign', h.id)}><Globe2 size={13} /> Иностранный брак · {data.marryForeignCost}</button>
                  {/if}
                </div>
                {#if !h.upbringing}
                  <div class="tiny muted mt8">Воспитание (один раз, придаёт характер и бонусы при восхождении):</div>
                  <div class="row wrap mt4">
                    {#each data.upbringings as up (up.id)}
                      <button class="btn small ghost" disabled={busy || data.treasury < up.cost} title={`${up.description} · притязания +${up.claimBonus}, легитимность +${up.legitimacyBonus}`} on:click={() => act('educate', h.id, up.id)}>
                        {up.title} · {up.cost}
                      </button>
                    {/each}
                  </div>
                {/if}
              </div>
            {/each}
          </div>

          <div class="row wrap mt12">
            <button class="btn primary" disabled={busy || !data.canCoronation} title={data.canCoronation ? `Коронация и пир: ${data.coronationCost} казны, легитимность +10, престиж +5, смех +5` : (data.coronationReason || 'Коронация недоступна')} on:click={() => act('coronation')}>
              <Crown size={15} /> Коронация и пир · {data.coronationCost}
            </button>
            <button class="btn" disabled={busy || !data.canAbdicate} title={data.canAbdicate ? 'Передать корону совершеннолетнему наследнику' : (data.abdicateReason || 'Отречение недоступно')} on:click={() => act('abdicate')}>
              Отречься в пользу наследника
            </button>
            {#if !data.canCoronation && data.coronationReason}<span class="tiny muted">{data.coronationReason}</span>{/if}
          </div>
        {:else if tab === 'plots'}
          <div class="panel mb10">
            <div class="panel-title"><Shield size={13} /> Претенденты и заговоры</div>
            <div class="tiny muted">Заговор растёт при слабой легитимности (&lt; 45), регентстве (&lt; 55), пустой казне и отсутствии наследников. Когда шкала доходит до {data.plotTrigger}, у вас есть {data.plotDaysToCoup} дн., чтобы раскрыть, купить или обезвредить заговорщика, — иначе переворот. Раскрытие стоит {data.exposeCost} казны, покупка — {data.buyPretenderCost}, монастырь — {data.tonsureCost}, ссылка — {data.exileCost}; казнь бесплатна, но бьёт по легитимности, знати и нервам.</div>
          </div>
          {#if data.pretenders.length === 0}
            <div class="panel muted small">Активных претендентов нет. Придворные пока просто сплетничают на кухне и пересчитывают чужие поместья.</div>
          {/if}
          <div class="heir-list">
            {#each data.pretenders as p (p.id)}
              <div class="subcard" class:danger-panel={p.plotReady}>
                <div class="row wrap">
                  <b class="heir-name">{p.name}</b>
                  <span class="chip tiny">{p.originTitle}</span>
                  {#if p.house}<span class="chip tiny">дом {p.house}</span>{/if}
                  {#if p.sponsorName}<span class="chip tiny">покровитель: {p.sponsorName}</span>{/if}
                  {#if p.plotReady}<span class="chip danger tiny"><AlertTriangle size={11} /> заговор на грани · {p.daysToCoup} дн.</span>{/if}
                </div>
                <div class="mini-bars mt8">
                  <div><span class="tiny muted">Заговор</span><div class="bar {p.plotReady ? 'danger' : p.plot >= 50 ? 'gold' : ''}"><i style={`width:${pct(p.plot)}%`} /></div><b class="tiny">{p.plot}</b></div>
                  <div><span class="tiny muted">Притязания</span><div class="bar gold"><i style={`width:${pct(p.claim)}%`} /></div><b class="tiny">{p.claim}</b></div>
                  <div><span class="tiny muted">Поддержка</span><div class="bar"><i style={`width:${pct(p.support)}%`} /></div><b class="tiny">{p.support}</b></div>
                </div>
                <div class="row wrap mt8">
                  <button class="btn small" disabled={busy || data.treasury < data.exposeCost} title={`Раскрыть заговор: ${data.exposeCost} казны, легитимность +3, смех +4`} on:click={() => act('expose', p.id)}><Shield size={13} /> Раскрыть · {data.exposeCost}</button>
                  <button class="btn small" disabled={busy || data.treasury < data.buyPretenderCost} title={`Купить претендента: ${data.buyPretenderCost} казны, легитимность +5`} on:click={() => act('buy_pretender', p.id)}><Coins size={13} /> Купить · {data.buyPretenderCost}</button>
                  <button class="btn small ghost" disabled={busy || data.treasury < data.tonsureCost} title={`Постричь в монахи: ${data.tonsureCost} казны, духовенство +4, знать −2, легитимность −3`} on:click={() => act('tonsure', p.id)}><ScrollText size={13} /> В монахи · {data.tonsureCost}</button>
                  <button class="btn small ghost" disabled={busy || data.treasury < data.exileCost} title={`Сослать: ${data.exileCost} казны, знать −3, легитимность −2`} on:click={() => act('exile', p.id)}><Globe2 size={13} /> Сослать · {data.exileCost}</button>
                  {#if confirmExec === p.id}
                    <span class="tiny danger-text">Казнить? Это легитимность −8, знать −8, зато следующие заговорщики притихнут.</span>
                    <button class="btn small danger" disabled={busy} on:click={() => act('execute', p.id)}><Swords size={13} /> Да, казнить</button>
                    <button class="btn small ghost" disabled={busy} on:click={() => (confirmExec = '')}>Передумать</button>
                  {:else}
                    <button class="btn small danger" disabled={busy} title="Казнить претендента: без казны, но легитимность −8, знать −8, крестьяне −3" on:click={() => (confirmExec = p.id)}><Swords size={13} /> Казнить</button>
                  {/if}
                </div>
              </div>
            {/each}
          </div>
          <div class="row wrap mt12">
            <span class="chip tiny">Раскрыто заговоров: {data.plotsFoiled}</span>
            <span class="chip tiny" class:danger-text={data.usurpations > 0}>Переворотов пережито: {data.usurpations}</span>
            <span class="chip tiny">Смен власти: {data.rulerChanges}</span>
          </div>
        {:else}
          <div class="panel mb10">
            <div class="panel-title"><Globe2 size={13} /> Личные унии и войны за наследство</div>
            <div class="tiny muted">Личная уния объединяет две короны: младшая платит дань, вступает в войны старшей и через {data.unions?.[0]?.integrationDays || 90} дн. интеграции может быть мирно присоединена. Унию можно предложить в окне «Дипломатия» стране с династическим браком и отношением ≥ 65 (нужен совершеннолетний наследник и достаточный престиж дома). «Права на корону» начинают войну за наследство: победа с военным счётом ≥ {data.claims?.[0]?.needed || 40} соединяет короны унией.</div>
          </div>
          <div class="section-title"><Crown size={14} /> Ваши унии</div>
          {#if data.unions.length === 0}
            <div class="panel muted small">Личных уний пока нет. Породитесь с соседом (брак наследника с иностранным домом), поднимите престиж коронацией — и в «Дипломатии» появится кнопка «Уния».</div>
          {/if}
          <div class="heir-list">
            {#each data.unions as u (u.id)}
              <div class="subcard">
                <div class="row wrap">
                  <b>{u.seniorName}</b> <Crown size={14} /> <b>{u.juniorName}</b>
                  {#if u.isSenior}<span class="chip gold tiny">ваша старшая корона</span>{:else}<span class="chip tiny">ваша младшая корона</span>{/if}
                </div>
                <div class="tiny muted mt4">С {u.since} дня · дань ~{formatFloat(u.tribute, 1)} казны/день · интеграция {u.integration}/{u.integrationDays} дн.</div>
                <div class="bar mt4"><i style={`width:${pct((u.integration / u.integrationDays) * 100)}%`} /></div>
                {#if u.isSenior}
                  <div class="row wrap mt8">
                    {#if u.canAnnex}
                      <button class="btn primary small" disabled={busy} on:click={() => act('annex_union', u.otherId)}><Crown size={13} /> Присоединить младшую корону</button>
                    {:else}
                      <span class="tiny muted">{u.annexReason || 'Уния ещё не интегрирована'}</span>
                    {/if}
                    <button class="btn small ghost" disabled={busy} title="Расторгнуть унию: отношения −15" on:click={() => act('dissolve_union', u.otherId)}>Расторгнуть</button>
                  </div>
                {:else}
                  <div class="tiny muted mt4">Младшая корона не может сама расторгнуть унию или присоединиться — этим распоряжается старшая.</div>
                {/if}
              </div>
            {/each}
          </div>

          {#if data.claims.length > 0}
            <div class="section-title mt12"><Swords size={14} /> Войны за наследство</div>
            <div class="heir-list">
              {#each data.claims as cl (cl.otherId + cl.direction)}
                <div class="subcard">
                  <div class="row wrap">
                    {#if cl.direction === 'our'}
                      <span class="chip gold tiny"><Crown size={11} /> ваши права на корону</span>
                    {:else}
                      <span class="chip danger tiny"><AlertTriangle size={11} /> чужие права на вашу корону</span>
                    {/if}
                    <b>{cl.otherName}</b>
                    <span class="tiny muted">с {cl.since} дня</span>
                  </div>
                  <div class="row mt8"><span class="small muted">Военный счёт</span><div class="spacer" /><b class="small" class:gold-text={cl.warScore >= cl.needed}>{cl.warScore} / {cl.needed}</b></div>
                  <div class="bar gold mt4"><i style={`width:${pct((Math.max(0, cl.warScore) / Math.max(1, cl.needed)) * 100)}%`} /></div>
                  <div class="tiny muted mt4">{cl.warScore >= cl.needed ? 'Победа близка: как только счёт удержится, короны соединятся унией!' : 'Доведите военный счёт до ' + cl.needed + ', чтобы выиграть войну за наследство.'}</div>
                </div>
              {/each}
            </div>
          {/if}
          <div class="row wrap mt12">
            <span class="chip tiny">Уний заключено: {data.unionsFormed}</span>
            <span class="chip tiny">Присоединено корон: {data.annexedUnions}</span>
          </div>
        {/if}
      </div>
    {:else}
      <div class="modal-body muted">Загружаем дворцовые тайны…</div>
    {/if}
  </div>
</div>

<style>
  .dw { max-height: 91vh; }
  .dw-top { display: grid; grid-template-columns: 1.05fr 1.2fr 1.2fr; gap: 10px; padding: 12px 18px 0; flex-shrink: 0; }
  .top-card { padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); min-width: 0; }
  .ruler-name { font-family: var(--font-display); font-size: 16px; display: block; margin: 2px 0; }
  .dw .tabs { padding: 10px 18px 0; flex-shrink: 0; }
  .dw .modal-body { padding: 12px 18px 16px; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 4px 0 8px; color: var(--text); }
  .section-title :global(svg) { color: var(--accent); }
  .heir-list { display: flex; flex-direction: column; gap: 9px; }
  .subcard { padding: 11px 13px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); }
  .subcard.designated { border-color: rgba(232, 178, 74, 0.5); background: linear-gradient(150deg, rgba(232, 178, 74, 0.08), rgba(255, 255, 255, 0.02)); }
  .subcard.danger-panel { border-color: rgba(227, 106, 106, 0.6); background: linear-gradient(150deg, rgba(122, 40, 38, 0.22), rgba(255, 255, 255, 0.02)); }
  .heir-name { font-size: 15px; font-family: var(--font-display); }
  .mini-bars { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; align-items: center; }
  .mini-bars > div { display: grid; grid-template-columns: 1fr auto; gap: 3px 6px; align-items: center; }
  .mini-bars > div > span { grid-column: 1 / -1; }
  .mt6 { margin-top: 6px; }
  .mb10 { margin-bottom: 10px; }
  .gold-panel { border-color: rgba(232, 178, 74, 0.55); background: linear-gradient(150deg, rgba(232, 178, 74, 0.1), rgba(15, 24, 38, 0.5)); }
  .warn-panel { border-color: rgba(227, 106, 106, 0.5); background: linear-gradient(150deg, rgba(122, 40, 38, 0.18), rgba(15, 24, 38, 0.5)); }
</style>
