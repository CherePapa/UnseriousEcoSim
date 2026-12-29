<script lang="ts">
  import { Hammer, Route, MapPin, Users, Coins, Shield, Swords, Castle, Tent, Handshake, Sparkles, Flag, AlertTriangle, X, Store, Crown, Leaf } from 'lucide-svelte';
  import { api, formatNumber, formatFloat, rgba } from './api';
  import CountryFlag from './CountryFlag.svelte';

  export let state: any;
  export let onopenbuild: (q: number, r: number) => void;
  export let onselectarmy: (id: string) => void;

  let confirmAttack = false;
  let busy = false;
  $: tile = state?.selected;
  $: if (!tile) confirmAttack = false;

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try {
      await fn();
    } catch (e) {
      console.error(e);
    } finally {
      busy = false;
    }
  }
  async function tribe(kind: string) {
    if (!tile?.tribe) return;
    if (kind === 'attack') {
      confirmAttack = true;
      return;
    }
    await act(() => api.tribeAction(kind, tile.q, tile.r));
  }
  async function doAttack() {
    confirmAttack = false;
    await act(() => api.tribeAction('attack', tile.q, tile.r));
  }
</script>

{#if tile}
  <div class="province">
    <div class="prov-head">
      <div>
        <div class="kicker">ГЕКС ({tile.q}; {tile.r})</div>
        <h2>{tile.terrainTitle}{#if tile.featureTitle}<span class="feature"> · {tile.featureTitle}</span>{/if}</h2>
      </div>
      {#if tile.hasCapital}<span class="chip gold"><Crown size={12} /> столица</span>{/if}
    </div>
    {#if tile.featureDesc}<p class="tiny muted mb8">{tile.featureDesc}</p>{/if}

    {#if tile.isSea}
      <div class="panel">
        <div class="panel-title"><MapPin size={13} /> Море</div>
        <p class="small muted">Ничейные воды: страны и племена здесь не живут. На прибрежном гексе можно построить порт — он ловит рыбу и даёт +3% к торговле за уровень.</p>
      </div>
    {:else if tile.isTribe && tile.tribe}
      <div class="panel owner-panel">
        <div class="row"><span class="swatch" style="background:#a855f7" /><b class="owner-name">{tile.tribe.name}</b></div>
        <div class="tiny muted mt4">Население: {formatNumber(tile.tribe.population)} · Местность: {tile.terrainTitle}</div>
        {#if tile.weather}<div class="tiny accent mt4">{tile.weather}</div>{/if}
      </div>
      <div class="panel">
        <div class="panel-title"><Tent size={13} /> Характер племени</div>
        <b>{tile.tribe.traitTitle}</b>
        <p class="small muted mt4">{tile.tribe.traitDesc}</p>
      </div>
      <div class="panel">
        <div class="panel-title"><Handshake size={13} /> Отношения и торговля</div>
        <div class="small">Отношение: <b>{tile.tribe.attitudeTxt}</b></div>
        <div class="small muted mt4">{#if tile.tribe.trade}Торговля: {tile.tribe.tradeYield} в день{:else}Торговля: нет{/if}</div>
        <div class="tiny muted mt4">Присоединить: отношение ≥ {tile.tribe.joinMin} · Выкуп: договор + отношение ≥ {tile.tribe.buyoutMin}</div>
        <div class="actions mt8">
          <button class="btn small" disabled={busy || !tile.tribe.canGift} on:click={() => tribe('gift')}>Подарок · {Math.round(tile.tribe.giftCost)} пш.</button>
          <button class="btn small" disabled={busy || !tile.tribe.canTrade} on:click={() => tribe('trade')}>{tile.tribe.trade ? 'Торговля идёт' : 'Торговый договор'}</button>
          <button class="btn small" disabled={busy || !tile.tribe.canBuyout} on:click={() => tribe('buyout')}>Выкуп земель</button>
          <button class="btn small primary" disabled={busy || !tile.tribe.canJoin} on:click={() => tribe('join')}>Присоединить</button>
          <button class="btn small danger" disabled={busy} on:click={() => tribe('attack')}>Атаковать</button>
        </div>
      </div>
      <div class="panel">
        <div class="panel-title"><Swords size={13} /> Силы</div>
        <div class="small">Ополчение: <b>{Math.round(tile.tribe.armyStrength)}</b> · сила племени: <b>{Math.round(tile.tribe.tribePower)}</b></div>
        <div class="tiny accent mt4">{tile.tribe.assessment}</div>
        {#if tile.tribe.staging}
          <div class="tribe-staging mt8">Племена настороже: пока страна на стадии «Дикое стойбище», их силой не взять. Поднимитесь до «Родовой общины» (очки древности дают технологии) — или действуйте подарками, торговлей и выкупом.</div>
        {/if}
      </div>
    {:else}
      <!-- Владелец -->
      <div class="panel owner-panel">
        <div class="row">
          <CountryFlag color={tile.ownerColor || '#8fa0b5'} name={tile.ownerName} id={tile.ownerId} size={28} radius={5} title={`Флаг страны ${tile.ownerName}`} />
          <b class="owner-name">{tile.ownerName}</b>
          {#if tile.isOwn}<span class="chip teal tiny">ваша земля</span>{/if}
        </div>
        <div class="mini-grid">
          <div><span class="muted">Население</span><b>{formatNumber(tile.population)}</b></div>
          <div><span class="muted">Местность</span><b>{tile.terrainTitle}</b></div>
          {#if tile.coastal}<div><span class="muted">Берег</span><b>можно порт</b></div>{/if}
          {#if tile.weather}<div class="wide accent">{tile.weather}</div>{/if}
          {#if tile.landmark}<div class="wide accent">Памятное место: «{tile.landmark}» (+10% дохода)</div>{/if}
        </div>
        {#if tile.ownerId}
          <div class="tiny muted mt4">
            Прирост: <span class:green-text={(tile.popGrowth || 0) >= 0} class:danger-text={(tile.popGrowth || 0) < 0}>{tile.popGrowth >= 0 ? '+' : ''}{formatFloat(tile.popGrowth || 0, 1)}/день</span>
            {#if tile.popFlow} · переезд за перепись: <span class:green-text={tile.popFlow > 0} class:danger-text={tile.popFlow < 0}>{tile.popFlow > 0 ? '+' : ''}{formatNumber(tile.popFlow)}</span>{/if}
          </div>
        {/if}
      </div>

      {#if tile.city > 0}
        <div class="panel city-panel">
          <div class="panel-title"><Castle size={13} /> Город «{tile.cityName || tile.cityTitle}» · {tile.cityTitle}</div>
          <div class="mini-grid">
            <div><span class="muted">Благоустройство</span><b>{tile.cityProsperity || 0}/100</b></div>
            <div><span class="muted">Устав</span><b>{tile.citySpecialtyTitle || 'не выбран'}</b></div>
          </div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, tile.cityProsperity || 0)}%`} /></div>
          {#if tile.cityLoyaltyTitle}
            <div class="mini-grid mt6">
              <div><span class="muted">Верность</span><b class:danger-text={tile.cityLoyalty < 20 || tile.cityRebelStage > 0}>{Math.round(tile.cityLoyalty || 0)}/100</b></div>
              <div><span class="muted">Настроение</span><b class:danger-text={tile.cityRebelStage > 0}>{tile.cityLoyaltyTitle}</b></div>
            </div>
            <div class="bar mt4" class:danger={tile.cityLoyalty < 20 || tile.cityRebelStage > 0} class:gold={tile.cityLoyalty >= 20 && tile.cityLoyalty < 40}><i style={`width:${Math.min(100, tile.cityLoyalty || 0)}%`} /></div>
            {#if tile.cityLoyaltyReasons && tile.cityLoyaltyReasons.length}
              <div class="tiny muted mt4">Почему: {tile.cityLoyaltyReasons.join(' · ')}</div>
            {/if}
            {#if tile.cityRebelStage > 0}
              <div class="notice danger-box mt6"><span>{tile.cityRebelStage >= 2 ? 'Восстание! Полки рядом подавляют его, иначе город отделится.' : 'Бунт! Налоги и производство города почти стоят.'} Откройте «Города и власть» (F8).</span></div>
            {/if}
          {/if}
          {#if tile.isOwn && !tile.citySpecialty && tile.citySpecialtyOptions && tile.citySpecialtyOptions.length}
            <div class="tiny muted mt8">Выберите устав города — один раз и навсегда:</div>
            <div class="city-options">
              {#each tile.citySpecialtyOptions as opt (opt.id)}
                <div class="city-opt" class:cannot={!opt.available}>
                  <div class="grow">
                    <b class="small">{opt.title}</b>
                    <div class="tiny muted">{opt.effect}</div>
                    {#if opt.description}<div class="tiny muted">{opt.description}</div>{/if}
                    {#if !opt.available && opt.reason}<div class="tiny danger-text">{opt.reason}</div>{/if}
                  </div>
                  <button class="btn small primary" disabled={busy || !opt.available} on:click={() => act(() => api.chooseCitySpecialty(tile.q, tile.r, opt.id))}>Выбрать</button>
                </div>
              {/each}
            </div>
          {:else if tile.citySpecialty}
            <div class="tiny muted mt4">Устав утверждён, грамота висит в ратуше.</div>
          {/if}
          {#if tile.cityBuildingActive}
            <div class="notice gold-box mt8"><Hammer size={13} /><span>Стройка: <b>{tile.cityBuildingActive}</b> — осталось {tile.cityBuildingDays} дн.</span></div>
          {/if}
          {#if tile.cityBuildings && tile.cityBuildings.length}
            <div class="row wrap mt8">
              {#each tile.cityBuildings as b (b.id)}
                <span class="chip teal tiny" title={b.effect || ''}>{b.title}</span>
              {/each}
            </div>
          {/if}
          {#if tile.isOwn && tile.cityBuildOptions && tile.cityBuildOptions.length}
            <div class="tiny muted mt8">Городские здания сословий (одно на город, всего шесть):</div>
            <div class="city-options">
              {#each tile.cityBuildOptions as opt (opt.id)}
                <div class="city-opt" class:cannot={!opt.canBuild && !opt.built}>
                  <div class="grow">
                    <div class="row wrap"><b class="small">{opt.title}</b><span class="chip tiny">{opt.estateTitle}</span>{#if opt.built}<span class="chip green tiny">готово</span>{/if}</div>
                    <div class="tiny muted">{opt.effect}</div>
                    {#if !opt.built}<div class="tiny muted">Цена: {Math.round(opt.costTreasury)} казны{#if opt.costGoods} · {opt.costGoods}{/if} · {opt.days} дн. · +{Math.round(opt.laugh)} смеха</div>{/if}
                    {#if !opt.canBuild && !opt.built && opt.reason}<div class="tiny danger-text">{opt.reason}</div>{/if}
                  </div>
                  {#if !opt.built}
                    <button class="btn small" disabled={busy || !opt.canBuild} title={opt.reason || 'Заложить здание'} on:click={() => act(() => api.startCityBuilding(tile.q, tile.r, opt.id))}>Строить</button>
                  {/if}
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/if}

      <!-- Войска и оккупация -->
      {#if tile.occupierName || (tile.armies && tile.armies.length)}
        <div class="panel war-panel">
          <div class="panel-title"><Shield size={13} /> Войска и оккупация</div>
          {#if tile.occupierName}
            <div class="danger-text strong small">Оккупирован страной «{tile.occupierName}»</div>
            <div class="row mt4">
              <div class="bar gold grow"><i style={`width:${tile.occupationNeed ? Math.min(100, (tile.occupation / tile.occupationNeed) * 100) : 0}%`} /></div>
              <span class="tiny muted">{tile.occupation} / {tile.occupationNeed} дн.</span>
            </div>
            <p class="tiny muted mt4">{#if tile.isOwn}Гекс не приносит вам дохода. Введите свой полк без боя — оккупация снимется сразу.{:else}Закреплённый гекс станет вашим; незакреплённую оккупацию снимет полк владельца.{/if}</p>
          {/if}
          {#each tile.armies as a (a.id)}
            <div class="army-line">
              <span class="swatch" style={`background:${a.color}`} />
              <div class="grow">
                <div class="small"><b>{a.display}</b> <span class="muted">· {a.ownerName}</span></div>
                <div class="tiny muted">{Math.round(a.strength)} чел. · мораль {Math.round(a.morale)}{#if a.moving} · в пути{/if}{#if a.wins >= 3} · гвардейский{/if}</div>
              </div>
              {#if a.player}
                <button class="btn small ghost" on:click={() => onselectarmy(a.id)}>Выбрать</button>
              {/if}
            </div>
          {/each}
        </div>
      {/if}

      <!-- Обида гекса -->
      {#if tile.unrest > 0}
        <div class="panel unrest-panel">
          <div class="panel-title"><AlertTriangle size={13} /> Обида гекса</div>
          <div class="row">
            <b class:danger-text={tile.unrest >= 70} class:gold-text={tile.unrest < 70}>{tile.unrest}/100</b>
            <div class="bar grow {tile.unrest >= 70 ? 'danger' : 'gold'}"><i style={`width:${tile.unrest}%`} /></div>
          </div>
          <p class="small mt4">{tile.unrestMood}</p>
          <p class="tiny muted mt4">Доход гекса: −{Math.floor(tile.unrest / 2)}% (работают спустя рукава){#if tile.formerOwnerName} · помнит прежнего владельца: «{tile.formerOwnerName}»{/if}</p>
          <p class="tiny muted mt4">Гарнизон успокаивает на 2 в день. При обиде 100 без гарнизона гекс вернётся прежнему владельцу.</p>
          {#if tile.isOwn}
            <div class="row mt8">
              <button class="btn small gold" disabled={busy || tile.treasury < tile.fairTreasuryCost || tile.wheat < tile.fairWheatCost} on:click={() => act(() => api.holdFair(tile.q, tile.r))}>
                <Store size={14} /> Ярмарка с шашлыком
              </button>
              <span class="tiny muted">{Math.round(tile.fairTreasuryCost)} казны + {Math.round(tile.fairWheatCost)} пшеницы · обида −25 · +2 смеха</span>
            </div>
          {/if}
        </div>
      {/if}

      <!-- Великое чудо -->
      {#if tile.wonderTitle}
        <div class="panel wonder-panel">
          <div class="panel-title"><Sparkles size={13} /> Чудо света: {tile.wonderTitle}</div>
          <p class="small muted mt4">{tile.wonderDesc}</p>
          <div class="tiny teal-text mt6">{tile.wonderEffect}</div>
        </div>
      {/if}

      <!-- Город и логистика -->
      <div class="panel">
        <div class="panel-title"><Castle size={13} /> Город и логистика</div>
        {#if tile.city > 0}
          <div class="small primary-text strong">{tile.cityTitle} · уровень {tile.city} (+{tile.city * 0.25} казны/день)</div>
        {:else}
          <div class="small muted">Города нет — население гекса меньше 2000.</div>
        {/if}
        {#if tile.hasCapital}<div class="tiny gold-text strong mt4">Столица страны</div>{/if}
        <div class="tiny muted mt4">Логистика: {tile.logisticsPct}% (путь {tile.logDist}, радиус снабжения {tile.logReach})</div>
        {#if tile.road}
          <div class="tiny primary-text mt4">Дорога проложена: +10% к доходу, путь короче на 2</div>
        {:else if tile.isOwn}
          <div class="tiny muted mt4">Дороги нет (стоит {Math.round(tile.roadWoodCost)} дерева и {Math.round(tile.roadStoneCost)} камня)</div>
        {/if}
        {#if tile.canSetCapital}
          <div class="mt8"><button class="btn small ghost" disabled={busy} on:click={() => act(() => api.setCapital(tile.q, tile.r))}>Сделать столицей (100 казны)</button></div>
        {/if}
      </div>

      <!-- Здания и стройка -->
      <div class="panel">
        <div class="panel-title"><Hammer size={13} /> Здания и стройка</div>
        {#if !tile.buildings || tile.buildings.length === 0}
          <div class="small muted">Зданий пока нет.</div>
        {:else}
          <div class="chips">
            {#each tile.buildings as b (b.id)}
              <span class="chip">{b.name}{#if b.level >= 2} · ур. {b.level}{/if}</span>
            {/each}
          </div>
        {/if}
        {#if tile.orders && tile.orders.length > 0}
          <div class="mt8 small"><span class="muted">Стройка:</span> {tile.orders.join(', ')}</div>
          {#if tile.isOwn}
            <div class="mt4"><button class="btn small ghost" disabled={busy} on:click={() => act(() => api.cancelConstructionAt(tile.q, tile.r))}><X size={13} /> Отменить стройку на гексе</button></div>
          {/if}
        {/if}
      </div>

      <!-- Доход -->
      <div class="panel">
        <div class="panel-title"><Coins size={13} /> Доход в день</div>
        {#if !tile.yield || tile.yield.length === 0}
          <div class="small muted">Нет дохода.</div>
        {:else}
          <div class="chips">
            {#each tile.yield as y (y.key)}
              <span class="chip green"><Leaf size={12} /> {y.name} +{y.value}</span>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  </div>

  <!-- Нижние действия -->
  {#if !tile.isSea && !tile.isTribe && tile.isOwn}
    <div class="bottom-actions">
      <button class="btn primary grow" on:click={() => onopenbuild(tile.q, tile.r)}><Hammer size={15} /> Построить…</button>
      {#if tile.road}
        <button class="btn ghost" disabled><Route size={15} /> Дорога есть</button>
      {:else}
        <button class="btn" disabled={busy || tile.wood < tile.roadWoodCost || tile.stone < tile.roadStoneCost} on:click={() => act(() => api.buildRoad(tile.q, tile.r))}>
          <Route size={15} /> Дорога ({Math.round(tile.roadWoodCost)}д/{Math.round(tile.roadStoneCost)}к)
        </button>
      {/if}
    </div>
  {/if}

  {#if confirmAttack && tile.tribe}
    <div class="overlay" on:mousedown|self={() => (confirmAttack = false)} role="presentation">
      <div class="glass modal" style="width:520px">
        <div class="modal-head"><h2><Swords size={19} /> Начать войну?</h2></div>
        <div class="modal-body">
          <p>Напасть на племя «{tile.tribe.name}»? Погибнут люди с обеих сторон, а при поражении племя станет враждебным.</p>
          <p class="tiny muted mt8">Ваши силы: {Math.round(tile.tribe.armyStrength)} · силы племени: {Math.round(tile.tribe.tribePower)} · {tile.tribe.assessment}</p>
          {#if tile.tribe.tribePower >= tile.tribe.armyStrength * 0.87}
            <div class="tribe-warn mt8">
              <AlertTriangle size={15} />
              <span>Советник против: {tile.tribe.tribePower > tile.tribe.armyStrength ? 'племя сильнее вашего ополчения' : 'силы почти равны'}. При поражении погибнет около {formatNumber(Math.ceil((state.stats?.population || 0) * 0.015))} жителей, а племя станет враждебным и перестанет торговать. Сначала наймите полк или заключите союз.</span>
            </div>
          {/if}
        </div>
        <div class="modal-foot">
          <button class="btn ghost" on:click={() => (confirmAttack = false)}>Отмена</button>
          <button class="btn danger" on:click={doAttack}><Swords size={15} /> {tile.tribe.tribePower >= tile.tribe.armyStrength * 0.87 ? 'Всё равно напасть' : 'Атаковать'}</button>
        </div>
      </div>
    </div>
  {/if}
{/if}

<style>
  .province { display: flex; flex-direction: column; gap: 9px; padding-bottom: 6px; }
  .prov-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; }
  .kicker { font-size: 10px; font-weight: 800; letter-spacing: 0.12em; color: var(--muted-2); margin-bottom: 2px; }
  h2 { font-size: 19px; line-height: 1.2; }
  .feature { color: var(--accent); font-weight: 500; }
  .owner-panel { display: flex; flex-direction: column; gap: 6px; }
  .owner-name { font-size: 15px; }
  .mini-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 4px 10px; font-size: 12px; }
  .mini-grid > div { display: flex; flex-direction: column; }
  .mini-grid .wide { grid-column: span 2; }
  .accent { color: var(--accent); }
  .tribe-staging { padding: 8px 10px; border-radius: 10px; border: 1px solid rgba(232, 178, 74, 0.4); background: rgba(232, 178, 74, 0.08); font-size: 11.5px; line-height: 1.45; color: var(--muted); }
  .tribe-warn { display: flex; align-items: flex-start; gap: 8px; padding: 9px 11px; border-radius: 10px; border: 1px solid rgba(227, 106, 106, 0.45); background: rgba(227, 106, 106, 0.1); font-size: 12.5px; line-height: 1.45; }
  .tribe-warn :global(svg) { color: var(--danger); flex-shrink: 0; margin-top: 1px; }
  .primary-text { color: var(--primary-hi); }
  .chips { display: flex; flex-wrap: wrap; gap: 5px; }
  .army-line { display: flex; align-items: center; gap: 8px; padding: 7px 0; border-top: 1px dashed var(--border); }
  .army-line:first-of-type { border-top: none; }
  .war-panel { border-color: rgba(227, 106, 106, 0.26); }
  .unrest-panel { border-color: rgba(232, 178, 74, 0.26); }
  .actions { display: flex; flex-wrap: wrap; gap: 6px; }
  .bottom-actions { display: flex; gap: 8px; padding-top: 10px; border-top: 1px solid var(--border); margin-top: 4px; position: sticky; bottom: 0; background: linear-gradient(180deg, transparent, rgba(13, 20, 32, 0.95) 30%); }
  .city-panel { border-color: rgba(232, 178, 74, 0.28); }
  .city-options { display: flex; flex-direction: column; gap: 6px; margin-top: 6px; }
  .city-opt { display: flex; align-items: center; gap: 8px; padding: 7px 8px; border-radius: 10px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); }
  .city-opt.cannot { opacity: 0.75; }
  .city-opt .grow { flex: 1; min-width: 0; }
  .notice { display: flex; gap: 8px; align-items: flex-start; padding: 7px 9px; border-radius: 10px; border: 1px solid var(--border); font-size: 12px; }
  .gold-box { border-color: rgba(232, 178, 74, 0.35); background: var(--accent-soft); }
</style>
