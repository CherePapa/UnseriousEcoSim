<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Store, Search, TrendingUp, TrendingDown, Minus, Package, Wallet, ArrowDownToLine, ArrowUpFromLine,
    Route, ArrowRightLeft, ScrollText, Plus, X, ArrowUp, ArrowDown, Scale, Ship, Sparkles, AlertTriangle
  } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import CountryFlag from './CountryFlag.svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;
  export let payload: any = null;

  let data: any = null;
  let tab = payload?.tab || 'market';
  let search = '';
  let category = 'all';
  let kind = 'all';
  let amount = 50;
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastReload = 0;
  let newPartner = '';
  let newGood = 'wheat';
  let routeMsg = '';
  let routeOK = false;
  let repayAmount = 0;

  $: if (data?.bank?.loan) {
    const max = data.bank.loan.maxRepay;
    if (!(repayAmount > 0) || repayAmount > max) repayAmount = max;
  } else if (data && repayAmount !== 0) {
    repayAmount = 0;
  }

  async function reload(force = false) {
    const now = Date.now();
    if (!force && now - lastReload < 300) return;
    lastReload = now;
    try {
      data = await api.getMarket();
      if (!newPartner && data.partners && data.partners.length > 0) {
        newPartner = data.partners[0].id;
      }
    } catch (e) { console.error(e); }
  }
  onMount(async () => {
    lastDay = state?.day ?? 0;
    await reload(true);
  });
  $: if (state?.day !== undefined && state.day !== lastDay) {
    lastDay = state.day;
    if (data) reload();
  }

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try { await fn(); } catch (e) { console.error(e); }
    busy = false;
    await reload(true);
  }
  async function toggleAutoAll() {
    await act(() => api.setAutoTradeAll(!data?.autoAll));
  }
  async function createRoute() {
    if (!newPartner) return;
    routeMsg = '';
    busy = true;
    try {
      const res = await api.createTradeRoute(newPartner, newGood);
      routeMsg = res?.message || '';
      routeOK = !!res?.ok;
    } catch (e: any) { routeMsg = '! ' + (e?.message || e); routeOK = false; }
    busy = false;
    await reload(true);
  }
  async function cancelRoute(id: string) {
    await act(() => api.cancelTradeRoute(id));
  }
  async function buyToNorm(g: any) {
    const need = Math.max(0, Math.ceil(g.target - g.qty));
    if (need <= 0) return;
    await act(() => api.buy(g.id, need));
  }

  const kinds = [
    { id: 'all', label: 'Все товары' },
    { id: 'stock', label: 'На складе' },
    { id: 'deficit', label: 'Дефицит' },
  ];
  $: filteredGoods = !data ? [] : data.goods.filter((g: any) => {
    if (category !== 'all' && g.category !== category) return false;
    if (kind === 'stock' && g.qty <= 0) return false;
    if (kind === 'deficit' && g.qty >= g.target) return false;
    if (search && !(g.name + ' ' + g.id).toLowerCase().includes(search.toLowerCase())) return false;
    return true;
  });
  const tabs = [
    { id: 'market', label: 'Рынок' },
    { id: 'routes', label: 'Торговые пути' },
    { id: 'budget', label: 'Бюджет и налоги' },
    { id: 'bank', label: 'Банк и кредиты' },
    { id: 'deals', label: 'Лента сделок' },
  ];

  function sparkline(values: number[]): string {
    if (!values || values.length < 2) return '';
    const w = 150, h = 34;
    const min = Math.min(...values), max = Math.max(...values);
    const span = max - min || 1;
    return values.map((v, i) => `${((i / (values.length - 1)) * w).toFixed(1)},${(h - 3 - ((v - min) / span) * (h - 6)).toFixed(1)}`).join(' ');
  }
  function trendColor(t: string): string {
    return t === 'up' ? '#5ed39b' : t === 'down' ? '#e36a6a' : '#8fa0b5';
  }
  function kindLabel(k: string): string {
    switch (k) {
      case 'deal': return 'сделка';
      case 'buy': return 'покупка';
      case 'sell': return 'продажа';
      case 'route': return 'путь';
      default: return k;
    }
  }
  function kindClass(k: string): string {
    switch (k) {
      case 'deal': return 'teal';
      case 'buy': return 'gold';
      case 'sell': return 'green';
      case 'route': return 'danger';
      default: return '';
    }
  }
  $: goodOptions = data ? data.goods : [];
  // 0.39: прогноз запасов — товары, которые кончатся в ближайшие 10 дней.
  $: stockAlerts = !data ? [] : data.goods
    .filter((g: any) => g.stockTrend === 'fall' && g.daysLeft > 0 && g.daysLeft <= 10)
    .sort((a: any, b: any) => a.daysLeft - b.daysLeft);
</script>

<WindowShell title="Рынок и склад" width={1160} height={800} {onclose} {tabs} activeTab={tab} ontab={(id) => { if (id !== tab) routeMsg = ''; tab = id; }}>
  <svelte:fragment slot="icon"><Store size={20} /></svelte:fragment>

  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else}
    <div class="top">
      <div class="stat glass-lite"><Wallet size={16} /><div><span class="tiny muted">Казна</span><b>{formatNumber(data.treasury)}</b></div></div>
      <div class="stat glass-lite"><Package size={16} /><div><span class="tiny muted">Стоимость склада</span><b>{formatNumber(data.totalValue)}</b></div></div>
      <div class="stat glass-lite"><ArrowRightLeft size={16} /><div><span class="tiny muted">Оборот торговли за день</span><b class="gold-text">{formatNumber(data.tradeValue)}</b></div></div>
      <div class="stat glass-lite"><Scale size={16} /><div><span class="tiny muted">Спрос / предложение</span><b>{formatFloat(data.marketBuy)} / {formatFloat(data.marketSell)}</b></div></div>
      <div class="stat glass-lite"><Route size={16} /><div><span class="tiny muted">Торговые пути</span><b>{data.routeUsed} / {data.routeCap}</b></div></div>
      <div class="stat glass-lite"><TrendingDown size={16} /><div><span class="tiny muted">Содержание державы</span><b class="danger-text">−{formatFloat(data.adminCost, 1)}/день</b></div></div>
    </div>
    <div class="auto-buy glass-lite mt10">
      <Sparkles size={15} />
      <b>Автоскупка</b>
      <span class="tiny muted">{data.autoAll ? `включена: только нужное эпохе, до ${formatFloat(data.autoDailyLimit, 1)} казны/день на все товары` : 'выключена: покупайте и продавайте вручную'}</span>
      {#if data.autoAll && data.autoBuyGoods && data.autoBuyGoods.length}
        <span class="tiny muted">· докупает в эту эпоху: {data.autoBuyGoods.join(', ')}</span>
      {/if}
      <div class="spacer" />
      <button class="btn small {data.autoAll ? 'gold' : 'ghost'}" disabled={busy} on:click={toggleAutoAll} title="Общий тумблер: автоскупка нужного эпохе и продажа излишков по всем товарам">{data.autoAll ? 'Выключить' : 'Включить'}</button>
    </div>

    {#if stockAlerts.length}
      <div class="stock-alerts mt10">
        <span class="tiny muted"><AlertTriangle size={12} /> Тают запасы:</span>
        {#each stockAlerts as g (g.id)}
          <button class="chip tiny {g.daysLeft <= 3 ? 'danger' : 'gold'}" on:click={() => { tab = 'market'; search = g.name; kind = 'all'; category = 'all'; }} title="Показать товар «{g.name}»: запас {formatFloat(g.qty)} тает на {formatFloat(-g.delta, 1)} в день">
            {g.name} — {formatFloat(g.daysLeft, 1)} дн.
          </button>
        {/each}
      </div>
    {/if}

    {#if tab === 'market'}
      <div class="row wrap mt10 mb8">
        <div class="search-box"><Search size={14} /><input type="text" placeholder="Поиск товара…" bind:value={search} /></div>
        <div class="seg">
          {#each kinds as k}<button class="seg-btn" class:active={kind === k.id} on:click={() => (kind = k.id)}>{k.label}</button>{/each}
        </div>
        <div class="seg">
          {#each [10, 50, 100] as a}<button class="seg-btn" class:active={amount === a} on:click={() => (amount = a)}>×{a}</button>{/each}
        </div>
        <div class="spacer" />
        <span class="tiny muted">Цены двигаются каждый день от запасов и перекоса спроса/предложения. Внешний рынок конечен: излишки выгоднее везти по путям и продавать соседям. Автоскупка — общий тумблер выше: страна сама продаёт излишки и докупает только нужное эпохе в пределах дневного лимита казны.</span>
      </div>
      <div class="row wrap mb8">
        <button class="pill" class:active={category === 'all'} on:click={() => (category = 'all')}>Все категории</button>
        {#each data.categories as c}<button class="pill" class:active={category === c} on:click={() => (category = c)}>{c}</button>{/each}
      </div>

      <div class="goods">
        {#each filteredGoods as g (g.id)}
          <div class="good" class:auto={g.autoWanted}>
            <div class="good-head">
              <div>
                <div class="name">{g.name}{#if g.autoWanted} <span class="chip tiny gold" title="Автоскупка докупает этот товар в эту эпоху">авто</span>{/if}</div>
                <div class="tiny muted">{g.category}</div>
              </div>
              <div class="price-col">
                <div class="price">{g.price.toFixed(2)}</div>
                <div class="tiny change" class:up={g.priceChange > 0.005} class:down={g.priceChange < -0.005}>
                  {#if Math.abs(g.priceChange) > 0.005}
                    {g.priceChange > 0 ? '+' : ''}{g.priceChange.toFixed(2)} ({g.priceChangePct > 0 ? '+' : ''}{g.priceChangePct.toFixed(1)}%)
                  {:else}
                    <Minus size={12} /> без изменений
                  {/if}
                </div>
              </div>
            </div>

            <div class="spark">
              {#if g.history && g.history.length > 1}
                <svg viewBox="0 0 150 34" preserveAspectRatio="none" width="100%" height="34">
                  <polyline points={sparkline(g.history)} fill="none" stroke={trendColor(g.trend)} stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
              {:else}
                <div class="tiny muted spark-empty">история цены копится…</div>
              {/if}
            </div>

            <div class="stock-row">
              <div class="grow">
                <div class="row tiny"><span class="muted">На складе</span><div class="spacer" /><b>{formatFloat(g.qty)}</b><span class="muted">/ цель {formatFloat(g.target)}</span></div>
                <div class="bar mt4 {g.qty >= g.target ? 'green' : g.qty < g.target * 0.5 ? 'danger' : 'gold'}"><i style={`width:${Math.min(100, g.target > 0 ? (g.qty / g.target) * 100 : 0)}%`} /></div>
              </div>
              <div class="value"><span class="tiny muted">запас</span><b>{formatNumber(g.value)}</b></div>
            </div>

            <!-- Стакан заявок -->
            <div class="orderbook">
              <div class="ob-head">
                <span class="tiny muted">Стакан за день</span>
                <div class="spacer" />
                {#if g.pressure > 0.08}
                  <span class="chip tiny gold"><ArrowUp size={11} /> дефицит {g.pressure.toFixed(2)}</span>
                {:else if g.pressure < -0.08}
                  <span class="chip tiny teal"><ArrowDown size={11} /> избыток {(-g.pressure).toFixed(2)}</span>
                {:else}
                  <span class="chip tiny"><Scale size={11} /> баланс</span>
                {/if}
              </div>
              <div class="ob-bars">
                <div class="ob-row"><span class="ob-label">Спрос</span><div class="bar gold ob-bar"><i style={`width:${Math.min(100, (g.buyVolume / Math.max(1, g.buyVolume + g.sellVolume)) * 100)}%`} /></div><b>{formatFloat(g.buyVolume)}</b></div>
                <div class="ob-row"><span class="ob-label">Предл.</span><div class="bar ob-bar"><i style={`width:${Math.min(100, (g.sellVolume / Math.max(1, g.buyVolume + g.sellVolume)) * 100)}%`} /></div><b>{formatFloat(g.sellVolume)}</b></div>
              </div>
              <div class="tiny muted ob-foot">
                своп {formatFloat(g.matched)} · мир: куплено {formatFloat(g.worldBought)} / продано {formatFloat(g.worldSold)}{#if g.routeVolume > 0} · по путям {formatFloat(g.routeVolume)}{/if} · оборот {formatFloat(g.tradeValue)}
              </div>
              <div class="row tiny">
                <span class="muted">за день на складе: <b class:green-text={g.delta > 0} class:danger-text={g.delta < 0}>{g.delta > 0 ? '+' : ''}{formatFloat(g.delta, 1)}</b></span>
                {#if g.stockTrend === 'fall' && g.daysLeft > 0}
                  <span class="muted"> · хватит на <b class:danger-text={g.daysLeft <= 3} class:gold-text={g.daysLeft > 3 && g.daysLeft <= 7}>{formatFloat(g.daysLeft, 1)} дн.</b></span>
                {:else if g.stockTrend === 'grow'}
                  <span class="muted"> · запас растёт</span>
                {/if}
                <div class="spacer" />
                <span class="muted">база: {formatFloat(g.basePrice, 2)}</span>
              </div>
            </div>

            <div class="good-actions">
              <div class="spacer" />
              <button class="btn small primary" disabled={busy || !g.canBuy} on:click={() => act(() => api.buy(g.id, amount))}><ArrowDownToLine size={14} /> Купить ×{amount}</button>
              <button class="btn small" disabled={busy || !g.canSell} on:click={() => act(() => api.sell(g.id, Math.min(amount, g.qty)))}><ArrowUpFromLine size={14} /> Продать ×{Math.min(amount, Math.floor(g.qty))}</button>
              <button class="btn small ghost" disabled={busy || g.qty >= g.target || !g.canBuy} title="Докупить до целевого запаса" on:click={() => buyToNorm(g)}>До цели</button>
              <button class="btn small ghost" disabled={busy || g.qty <= 0} on:click={() => act(() => api.sell(g.id, g.qty))}>Продать всё</button>
            </div>
          </div>
        {/each}
        {#if filteredGoods.length === 0}<div class="muted small empty">Товары не найдены.</div>{/if}
      </div>
    {:else if tab === 'routes'}
      <div class="routes-layout mt10">
        <div class="routes-main">
          {#if routeMsg}<div class="notice mb8" class:danger-box={!routeOK} class:gold-box={routeOK}><span>{routeMsg}</span></div>{/if}
          {#if data.routes.length === 0}
            <div class="empty-card glass-lite">
              <Ship size={30} />
              <b>Торговых путей пока нет</b>
              <p class="small muted">Откройте путь с торговым партнёром справа: кто богаче товаром относительно цели, тот и везёт. Цена по пути — 97% рыночной, выгоднее внешнего рынка обеим сторонам.</p>
            </div>
          {:else}
            <div class="route-list">
              {#each data.routes as r (r.id)}
                <div class="route-card" class:own={r.canCancel}>
                  <div class="route-line">
                    <span class="chip tiny" style={`border-color:${r.fromColor}; color:${r.fromColor}`}><CountryFlag color={r.fromColor} name={r.fromName} size={12} radius={3} /> {r.fromName}</span>
                    <ArrowRightLeft size={15} />
                    <span class="chip tiny" style={`border-color:${r.toColor}; color:${r.toColor}`}><CountryFlag color={r.toColor} name={r.toName} size={12} radius={3} /> {r.toName}</span>
                    <span class="chip tiny gold">{r.goodName}</span>
                    {#if r.exporting}<span class="chip tiny green">вы экспортируете</span>{:else if r.canCancel}<span class="chip tiny gold">вы импортируете</span>{/if}
                    {#if r.idle}<span class="chip tiny danger">простаивает</span>{/if}
                    <div class="spacer" />
                    {#if r.canCancel}
                      <button class="btn small ghost" disabled={busy} on:click={() => cancelRoute(r.id)}><X size={13} /> Закрыть</button>
                    {/if}
                  </div>
                  <div class="route-stats">
                    <div><span class="tiny muted">Объём в день</span><b>{formatFloat(r.volume, 1)}</b></div>
                    <div><span class="tiny muted">Вчера провезено</span><b>{formatFloat(r.lastQty, 1)}</b></div>
                    <div><span class="tiny muted">Цена пути</span><b>{formatFloat(r.lastPrice, 2)}</b></div>
                    <div><span class="tiny muted">Выручка экспортёра</span><b class="gold-text">{formatFloat(r.revenue, 1)}</b></div>
                    <div><span class="tiny muted">Работает</span><b>{r.days} дн.</b></div>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </div>
        <aside class="route-create glass-lite">
          <div class="panel-title"><Plus size={13} /> Открыть торговый путь</div>
          {#if data.partners.length === 0}
            <p class="small muted">Нет торговых партнёров. Заключите торговый договор в «Дипломатии» при отношении ≥ 35.</p>
          {:else if data.routeUsed >= data.routeCap}
            <p class="small danger-text">Лимит путей исчерпан: {data.routeUsed} из {data.routeCap}. Лимит растёт с эпохой (+1 за порт).</p>
          {:else}
            <label class="tiny muted">Партнёр по договору</label>
            <select bind:value={newPartner}>
              {#each data.partners as p (p.id)}
                <option value={p.id}>{p.name} (отношение {p.relation >= 0 ? '+' : ''}{p.relation}, путей: {p.routes})</option>
              {/each}
            </select>
            <label class="tiny muted mt8">Товар</label>
            <select bind:value={newGood}>
              {#each goodOptions as g (g.id)}
                <option value={g.id}>{g.name} — у вас {formatFloat(g.qty)} / цель {formatFloat(g.target)}</option>
              {/each}
            </select>
            <button class="btn primary mt10" disabled={busy || !newPartner} on:click={createRoute}><Route size={15} /> Открыть путь</button>
          {/if}
          <div class="divider"></div>
          <div class="tiny muted">
            Путь сам набирает обороты: объём растёт, пока у экспортёра есть излишек, а импортёр может платить.
            Путь закроется сам, если товар кончился, договор расторгнут или началась война.
          </div>
          <div class="tiny muted mt8">Пути: {data.routeUsed} / {data.routeCap} · всего в мире: {data.routes.length}</div>
        </aside>
      </div>
    {:else if tab === 'budget'}
      <div class="budget mt10">
        <div class="panel glass-lite">
          <div class="panel-title"><Scale size={13} /> Налоговая ставка — сейчас «{data.taxTitle}»</div>
          <div class="tax-grid">
            {#each data.taxOptions || [] as opt (opt.id)}
              <button class="tax-card" class:active={opt.current} disabled={busy || (opt.current === false && data.taxCooldown > 0)} on:click={() => act(() => api.setTaxRate(opt.id))}>
                <div class="row">
                  <b>{opt.title}</b>
                  <div class="spacer" />
                  <span class="chip tiny">×{opt.multiplier.toFixed(1)}</span>
                  {#if opt.current}<span class="chip tiny gold">действует</span>{/if}
                </div>
                <div class="tiny muted mt4">{opt.description}</div>
                {#if opt.loyaltyStep !== 0}
                  <div class="tiny mt4" class:danger-text={opt.loyaltyStep < 0} class:green-text={opt.loyaltyStep > 0}>
                    Лояльность всех сословий: {opt.loyaltyStep > 0 ? '+' : ''}{opt.loyaltyStep} каждые 15 дней
                  </div>
                {/if}
              </button>
            {/each}
          </div>
          {#if data.taxCooldown > 0}
            <div class="tiny muted mt8">Ставку можно менять раз в 30 дней — осталось {data.taxCooldown} дн.</div>
          {/if}
        </div>
        <div class="budget-cols">
          <div class="panel glass-lite">
            <div class="panel-title"><ArrowDownToLine size={13} /> Доходы в день</div>
            <div class="budget-row"><span class="small muted">Налог с городов</span><div class="spacer" /><b class="green-text">+{formatFloat(data.incomeCity, 1)}</b></div>
            <div class="budget-row"><span class="small muted">Подушная подать</span><div class="spacer" /><b class="green-text">+{formatFloat(data.incomePoll, 1)}</b></div>
            <div class="budget-row"><span class="small muted">Торговые договоры</span><div class="spacer" /><b class="green-text">+{formatFloat(data.incomePartners, 1)}</b></div>
            <div class="budget-row"><span class="small muted">Законы</span><div class="spacer" /><b class="green-text">+{formatFloat(data.incomeLaws, 1)}</b></div>
            <div class="tiny muted mt8">Сделки на рынке, торговые пути и дани идут сверх этой таблицы.</div>
          </div>
          <div class="panel glass-lite">
            <div class="panel-title"><ArrowUpFromLine size={13} /> Расходы в день</div>
            <div class="budget-row"><span class="small muted">Содержание державы</span><div class="spacer" /><b class="danger-text">−{formatFloat(data.adminCost, 1)}</b></div>
            <div class="budget-row"><span class="small muted">Содержание полков</span><div class="spacer" /><b class="danger-text">−{formatFloat(data.expenseArmy, 1)}</b></div>
            <div class="budget-row"><span class="small muted">Жалованье двора</span><div class="spacer" /><b class="danger-text">−{formatFloat(data.expenseCourt || 0, 2)}</b></div>
            {#if (data.expenseLoan || 0) > 0}
              <div class="budget-row"><span class="small muted">Проценты по кредиту</span><div class="spacer" /><b class="danger-text">−{formatFloat(data.expenseLoan || 0, 2)}</b></div>
            {/if}
            <div class="divider"></div>
            <div class="budget-row"><b>Сальдо бюджета</b><div class="spacer" /><b class:green-text={data.netBudget >= 0} class:danger-text={data.netBudget < 0}>{data.netBudget >= 0 ? '+' : ''}{formatFloat(data.netBudget, 1)}/день</b></div>
            <div class="tiny muted mt8">Высокая ставка пополняет казну, но злит сословия; низкая — наоборот. Стройка тоже требует казны подрядчикам, а горожане скупают дрова, уголь, инструменты и железо. В расходах учтены жалованье двора и проценты по кредиту.</div>
          </div>
        </div>
      </div>
    {:else if tab === 'bank'}
      <div class="bank mt10">
        <div class="row wrap mb8">
          <span class="chip gold"><Wallet size={12} /> Казна: {formatNumber(data.bank.treasury)}</span>
          <span class="chip teal">Ставка для новых кредитов: {formatFloat(data.bank.dailyRatePct, 2)}%/день</span>
          <span class="chip">Срок: {data.bank.termDays} дн.</span>
          <span class="chip">Взято: {data.bank.loansTaken} · погашено: {data.bank.loansRepaid}{#if data.bank.defaults > 0} · продлений: {data.bank.defaults}{/if}</span>
        </div>
        {#if data.bank.loan}
          {@const l = data.bank.loan}
          <div class="panel glass-lite loan-active">
            <div class="panel-title"><TrendingDown size={13} /> Текущий кредит</div>
            <div class="loan-grid">
              <div><span class="muted">Долг</span><b class="gold-text">{formatNumber(l.principal)}</b></div>
              <div><span class="muted">Ставка</span><b>{formatFloat(l.dailyRatePct, 2)}%/день</b></div>
              <div><span class="muted">Проценты в день</span><b class="danger-text">−{formatFloat(l.dailyInterest, 2)}</b></div>
              <div><span class="muted">Осталось</span><b>{l.daysLeft} из {l.term} дн.</b></div>
              <div><span class="muted">К уплате в срок</span><b>{formatNumber(l.totalDue)}</b></div>
              <div><span class="muted">Продлений</span><b class:danger-text={l.restructured > 0}>{l.restructured}</b></div>
            </div>
            <div class="bar gold mt8"><i style={`width:${l.term > 0 ? Math.min(100, ((l.term - l.daysLeft) / l.term) * 100) : 0}%`} /></div>
            <div class="row wrap mt10">
              <input class="num-input" type="number" min="1" max={l.principal} step="10" bind:value={repayAmount} />
              <button class="btn small primary" disabled={busy || !l.canRepay || !(repayAmount > 0)} on:click={() => act(() => api.repayLoan(repayAmount))}>Погасить {formatNumber(repayAmount || 0)}</button>
              {#if l.canRepayFull}
                <button class="btn small gold" disabled={busy} on:click={() => act(() => api.repayLoan(l.principal))}>Погасить всё ({formatNumber(l.principal)})</button>
              {:else}
                <span class="tiny muted">На всё не хватает: в казне {formatNumber(data.bank.treasury)}</span>
              {/if}
            </div>
            {#if l.restructured > 0}<div class="tiny danger-text mt6">Кредит уже продлевался: банк смотрит на вас как на старого знакомого и добавляет проценты.</div>{/if}
          </div>
        {:else}
          <div class="panel glass-lite">
            <div class="panel-title"><TrendingUp size={13} /> Взять кредит</div>
            <div class="loan-offers">
              {#each data.bank.offers || [] as o (o.amount)}
                <div class="loan-offer">
                  <b class="loan-sum">{formatNumber(o.amount)}</b>
                  <div class="tiny muted">казны сразу</div>
                  <div class="tiny mt6">Проценты: <b>{formatFloat(o.dailyInterest, 2)}</b>/день</div>
                  <div class="tiny muted">За {o.termDays} дн.: {formatNumber(o.totalInterest)}</div>
                  <div class="tiny teal-text mt4">Вернуть всего: {formatNumber(o.totalDue)}</div>
                  <button class="btn small primary mt8" disabled={busy || !o.canTake} title={o.reason || ''} on:click={() => act(() => api.takeLoan(o.amount))}><Wallet size={13} /> Взять</button>
                  {#if o.reason}<div class="tiny danger-text mt4">{o.reason}</div>{/if}
                </div>
              {/each}
            </div>
          </div>
        {/if}
        <div class="tiny muted mt8">Кредит — один за раз. Проценты списываются каждый день; если казна пуста, они добавляются к долгу. В конце срока долг нужно погасить из казны, иначе банк продлит его на кабальных условиях (+40% к ставке), испортит кредитную историю и разозлит горожан и предпринимателей. «Банковский устав» снижает ставку на 0.03% в день, а мягкие налоги, торговые партнёры и довольные купцы тоже делают кредит дешевле.</div>
      </div>
    {:else}
      <div class="deals mt10">
        {#each data.deals as d, i}
          <div class="deal-row" class:fresh={i === 0}>
            <span class="chip tiny {kindClass(d.kind)}">{kindLabel(d.kind)}</span>
            <span class="tiny muted deal-date">{d.date}</span>
            <span class="deal-text">
              {#if d.kind === 'deal'}
                <b>{d.fromName}</b> продал(а) <b>{d.toName}</b>: {formatFloat(d.qty)} × {d.goodName} по {formatFloat(d.price, 2)}
              {:else if d.kind === 'buy'}
                <b>{d.toName}</b> купил(а) на внешнем рынке: {formatFloat(d.qty)} × {d.goodName} по {formatFloat(d.price, 2)}
              {:else if d.kind === 'sell'}
                <b>{d.fromName}</b> продал(а) на внешнем рынке: {formatFloat(d.qty)} × {d.goodName} по {formatFloat(d.price, 2)}
              {:else if d.kind === 'route'}
                Путь <b>{d.fromName}</b> → <b>{d.toName}</b>: {formatFloat(d.qty)} × {d.goodName} по {formatFloat(d.price, 2)}
              {:else}
                {d.goodName}: {formatFloat(d.qty)} по {formatFloat(d.price, 2)}
              {/if}
            </span>
          </div>
        {:else}
          <div class="muted small empty">Сделок пока не было — запустите время, и рынок оживёт.</div>
        {/each}
      </div>
    {/if}
  {/if}
</WindowShell>

<style>
  .top { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .glass-lite { background: rgba(15, 24, 38, 0.55); border: 1px solid var(--border); border-radius: 11px; padding: 7px 11px; }
  .stat { display: flex; align-items: center; gap: 7px; }
  .stat :global(svg) { color: var(--muted-2); }
  .stat div { display: flex; flex-direction: column; line-height: 1.2; }
  .stat b { font-size: 13px; font-weight: 800; white-space: nowrap; }
  .search-box { display: flex; align-items: center; gap: 6px; padding: 5px 10px; border-radius: 9px; border: 1px solid var(--border); background: rgba(0, 0, 0, 0.2); color: var(--muted); }
  .search-box input { background: transparent; border: none; outline: none; color: var(--text); font-size: 12.5px; width: 150px; }
  .seg { display: flex; gap: 2px; background: rgba(0, 0, 0, 0.25); border: 1px solid var(--border); border-radius: 9px; padding: 2px; }
  .seg-btn { border: none; background: transparent; color: var(--muted); font-size: 11.5px; font-weight: 700; padding: 4px 9px; border-radius: 7px; cursor: pointer; }
  .seg-btn.active { background: linear-gradient(180deg, rgba(63, 182, 168, 0.9), rgba(42, 140, 130, 0.9)); color: #04201d; }
  .pill { border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); border-radius: 99px; padding: 4px 11px; font-size: 12px; font-weight: 700; cursor: pointer; }
  .pill:hover { color: var(--text); border-color: var(--border-strong); }
  .pill.active { background: var(--primary-soft); border-color: rgba(63, 182, 168, 0.5); color: var(--primary-hi); }
  .goods { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .good { padding: 11px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; gap: 6px; transition: border-color 0.15s ease; }
  .good:hover { border-color: var(--border-strong); }
  .good.auto { border-left: 3px solid rgba(232, 178, 74, 0.7); }
  .auto-buy { display: flex; align-items: center; gap: 8px; padding: 8px 12px; border-radius: 12px; flex-wrap: wrap; }
  .stock-alerts { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
  .stock-alerts :global(svg) { color: var(--accent); vertical-align: -2px; }
  .stock-alerts .chip { cursor: pointer; font-family: inherit; }
  .auto-buy :global(svg) { color: var(--accent); flex-shrink: 0; }
  .good-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 8px; }
  .name { font-family: var(--font-display); font-size: 14.5px; font-weight: 700; }
  .price-col { text-align: right; }
  .price { font-size: 18px; font-weight: 800; color: var(--accent); line-height: 1.1; }
  .change { display: inline-flex; align-items: center; gap: 3px; font-weight: 700; color: var(--muted); justify-content: flex-end; }
  .change.up { color: var(--green); }
  .change.down { color: var(--danger); }
  .spark { height: 32px; border-radius: 8px; background: rgba(0, 0, 0, 0.18); padding: 0 4px; }
  .spark-empty { height: 100%; display: flex; align-items: center; justify-content: center; }
  .stock-row { display: flex; align-items: center; gap: 10px; }
  .value { text-align: right; display: flex; flex-direction: column; line-height: 1.2; }
  .value b { font-size: 12.5px; }
  .orderbook { border-radius: 9px; background: rgba(0, 0, 0, 0.16); border: 1px solid rgba(130, 160, 195, 0.1); padding: 7px 9px; display: flex; flex-direction: column; gap: 4px; }
  .ob-head { display: flex; align-items: center; gap: 6px; }
  .ob-bars { display: flex; flex-direction: column; gap: 3px; }
  .ob-row { display: flex; align-items: center; gap: 6px; font-size: 11px; }
  .ob-label { width: 40px; color: var(--muted); font-weight: 700; }
  .ob-bar { flex: 1; height: 5px; }
  .ob-row b { width: 42px; text-align: right; font-weight: 800; }
  .ob-foot { line-height: 1.35; }
  .good-actions { display: flex; flex-wrap: wrap; gap: 5px; align-items: center; }
  .empty { grid-column: span 2; text-align: center; padding: 24px; }
  .routes-layout { display: flex; gap: 12px; align-items: flex-start; }
  .routes-main { flex: 1; min-width: 0; }
  .route-create { width: 300px; flex-shrink: 0; padding: 13px 14px; display: flex; flex-direction: column; gap: 4px; }
  .route-create select { width: 100%; background: rgba(0, 0, 0, 0.3); color: var(--text); border: 1px solid var(--border-strong); border-radius: 8px; padding: 7px 8px; font-size: 12.5px; outline: none; }
  .route-list { display: flex; flex-direction: column; gap: 8px; }
  .route-card { padding: 11px 13px; border-radius: 13px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; gap: 8px; }
  .route-card.own { border-color: rgba(232, 178, 74, 0.35); }
  .route-line { display: flex; align-items: center; gap: 7px; flex-wrap: wrap; }
  .route-line .swatch { width: 9px; height: 9px; box-shadow: none; }
  .route-stats { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 8px; }
  .route-stats div { display: flex; flex-direction: column; gap: 1px; }
  .route-stats b { font-size: 13px; font-weight: 800; }
  .empty-card { display: flex; flex-direction: column; align-items: center; text-align: center; gap: 8px; padding: 26px 30px; color: var(--muted); }
  .empty-card b { color: var(--text); font-size: 15px; font-family: var(--font-display); }
  .notice { display: flex; gap: 8px; align-items: flex-start; padding: 8px 11px; border-radius: 10px; border: 1px solid var(--border); font-size: 12.5px; }
  .gold-box { border-color: rgba(232, 178, 74, 0.4); background: var(--accent-soft); }
  .danger-box { border-color: rgba(227, 106, 106, 0.4); background: var(--danger-soft); }
  .deals { display: flex; flex-direction: column; gap: 5px; }
  .deal-row { display: flex; align-items: center; gap: 9px; padding: 7px 11px; border-radius: 10px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); }
  .deal-row.fresh { border-color: rgba(63, 182, 168, 0.4); background: var(--primary-soft); }
  .deal-date { width: 128px; flex-shrink: 0; }
  .deal-text { font-size: 12.5px; }
  .empty { text-align: center; padding: 24px; }
  .budget { display: flex; flex-direction: column; gap: 9px; }
  .budget .glass-lite { padding: 12px 14px; }
  .tax-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .tax-card { text-align: left; padding: 10px 12px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--text); cursor: pointer; font-family: inherit; transition: border-color 0.15s ease, background 0.15s ease; }
  .tax-card:hover { border-color: var(--border-strong); }
  .tax-card.active { border-color: rgba(232, 178, 74, 0.55); background: var(--accent-soft); }
  .tax-card:disabled { opacity: 0.55; cursor: default; }
  .budget-cols { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; }
  .budget-row { display: flex; align-items: center; gap: 8px; padding: 4px 0; }
  .bank { display: flex; flex-direction: column; gap: 9px; }
  .bank .glass-lite { padding: 12px 14px; }
  .loan-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .loan-grid div { display: flex; flex-direction: column; gap: 2px; }
  .loan-grid span { font-size: 11.5px; }
  .loan-grid b { font-size: 14px; }
  .loan-offers { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px; }
  .loan-offer { padding: 10px 11px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); display: flex; flex-direction: column; align-items: flex-start; }
  .loan-offer:hover { border-color: var(--border-strong); }
  .loan-sum { font-family: var(--font-display); font-size: 19px; color: var(--accent); }
  .num-input { width: 120px; background: rgba(0, 0, 0, 0.3); color: var(--text); border: 1px solid var(--border-strong); border-radius: 8px; padding: 6px 8px; font-size: 12.5px; outline: none; }
</style>
