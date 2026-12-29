<script lang="ts">
  import { Crown, Landmark, Users, Coins, Shield, Swords, AlertTriangle, Newspaper, Sparkles, MapPin, Star, ScrollText, Flame, Hammer, Tent, Castle, Biohazard, Compass, Scale, Factory, TrainFront, Activity, Megaphone, Globe2, Handshake } from 'lucide-svelte';
  import { formatNumber, formatFloat } from './api';
  import CountryFlag from './CountryFlag.svelte';

  export let state: any;
  export let onopen: (name: string, payload?: any) => void = () => {};
  $: ov = state?.overview;
  $: stats = state?.stats;

  function sparkline(values: number[], w = 170, h = 36): string {
    if (!values || values.length < 2) return '';
    const min = Math.min(...values);
    const max = Math.max(...values);
    const span = max - min || 1;
    return values
      .map((v, i) => {
        const x = (i / (values.length - 1)) * w;
        const y = h - 3 - ((v - min) / span) * (h - 6);
        return `${x.toFixed(1)},${y.toFixed(1)}`;
      })
      .join(' ');
  }
</script>

{#if ov}
  <div class="overview">
    <div class="hero-card">
      <div class="row">
        <CountryFlag color={state.playerColor || '#db7c53'} archetype={ov.archetype || ''} name={state.playerName || ''} id={state.playerId || ''} size={44} radius={9} title={`Флаг страны ${state.playerName || ''}`} />
        <div class="grow">
          <div class="kicker">ВАША ДЕРЖАВА</div>
          <h2>{ov.nickname || state.playerName}</h2>
          <div class="tiny muted">{ov.archetype ? ov.archetype + ' · ' : ''}{ov.government}</div>
        </div>
      </div>
      <div class="row wrap mt8">
        <span class="chip gold"><Crown size={12} /> {ov.rulerTitle}</span>
        {#if ov.quirkDesc}<span class="chip tiny" title={ov.quirkDesc}>«{ov.rulerQuirk}»</span>{/if}
      </div>
      <div class="mood mt8">
        <div class="row"><span class="muted small">Народное довольство</span><div class="spacer" /><b>{Math.round(ov.mood)}/100</b></div>
        <div class="bar mt4 {ov.mood >= 65 ? 'green' : ov.mood <= 35 ? 'danger' : 'gold'}"><i style={`width:${ov.mood}%`} /></div>
        <div class="tiny muted mt4">{ov.moodNote}</div>
      </div>
    </div>

    {#if state.tribes?.total}
      <div class="panel stone-panel">
        <div class="panel-title"><Tent size={13} /> Племена и союзы</div>
        <div class="row"><span class="small muted">Соседних племён</span><div class="spacer" /><b class="small">{state.tribes.border ?? 0}</b></div>
        <div class="row mt4"><span class="small muted">Дружелюбные / враждебные</span><div class="spacer" /><b class="small"><span class="teal-text">{state.tribes.friendly ?? 0}</span> / <span class="danger-text">{state.tribes.hostile ?? 0}</span></b></div>
        <div class="row mt4"><span class="small muted">Великие племена</span><div class="spacer" /><b class="small gold-text">{state.tribes.great ?? 0}</b></div>
        <div class="row mt4"><span class="small muted">Клятвы дружбы / поручения</span><div class="spacer" /><b class="small">{state.tribes.pledged ?? 0} / {state.tribes.questsDone ?? 0}</b></div>
        <div class="row mt4"><span class="small muted">Обычаи племён</span><div class="spacer" /><b class="small">{state.tribes.gifts ?? 0} / {state.tribes.giftsTotal ?? 12}</b></div>
        {#if (state.tribes.hostile ?? 0) > 0}<div class="tiny gold-text mt4"><AlertTriangle size={11} /> Обиженные племена могут совершать набеги — задобрите их подарком или обрядом</div>{/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('tribes')}><Tent size={13} /> Племена и союзы (F4)</button>
        </div>
      </div>
    {/if}

    {#if state.stone?.ready && state.stone?.inStoneAge}
      <div class="panel stone-panel">
        <div class="panel-title"><Flame size={13} /> Первый огонь · Каменный век</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.stone.stageTitle}</b></div>
        {#if state.stone.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.stone.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.stone.progress} / {state.stone.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.stone.progress / Math.max(1, state.stone.nextThreshold)) * 100)}%`} /></div>
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Бронза откроется на стадии «Вождество»</div>
        {:else}
          <div class="tiny green-text mt4">Вождество достигнуто — «Бронзовая обработка» открыта!</div>
        {/if}
        <div class="row mt4"><span class="small muted">Тотем</span><div class="spacer" />{#if state.stone.totemTitle}<b class="small">{state.stone.totemTitle}</b>{:else}<span class="tiny gold-text">не выбран</span>{/if}</div>
        {#if state.stone.shamanName}<div class="row mt4"><span class="small muted">Шаман</span><div class="spacer" /><b class="small">{state.stone.shamanName} · {state.stone.shamanTrait}</b></div>{/if}
        {#if state.stone.huntTitle}
          <div class="row mt4"><span class="small muted">Охота</span><div class="spacer" /><span class="tiny gold-text">{state.stone.huntTitle} · {state.stone.huntDays} дн. · {state.stone.huntSuccess}%</span></div>
        {:else if state.stone.huntHelp > 0}
          <div class="tiny green-text mt4">Помощь на охоте: +{state.stone.huntHelp}% ({state.stone.huntHelpBy})</div>
        {/if}
        <div class="row wrap mt8">
          <span class="chip tiny">трофеи {state.stone.trophies ?? 0}/{state.stone.trophiesTotal ?? 5}</span>
          <span class="chip tiny">рисунки {state.stone.murals ?? 0}/{state.stone.muralsTotal ?? 8}</span>
          {#if state.stone.kinTribes > 0}<span class="chip gold tiny">племена-родня {state.stone.kinTribes}</span>{/if}
        </div>
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('stoneage')}><Flame size={13} /> Первый огонь (0)</button>
        </div>
      </div>
    {/if}

    {#if state.bronze?.ready && state.bronze?.inBronzeAge}
      <div class="panel stone-panel">
        <div class="panel-title"><Hammer size={13} /> Бронза и клинопись</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.bronze.stageTitle}</b></div>
        {#if state.bronze.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.bronze.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.bronze.progress} / {state.bronze.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.bronze.progress / Math.max(1, state.bronze.nextThreshold)) * 100)}%`} /></div>
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Античность откроется на стадии «Первая держава»</div>
        {:else}
          <div class="tiny green-text mt4">Первая держава достигнута — «Античная цивилизация» открыта!</div>
        {/if}
        {#if state.bronze.scribeName}<div class="row mt4"><span class="small muted">Главный писец</span><div class="spacer" /><b class="small">{state.bronze.scribeName} · {state.bronze.scribeTrait}</b></div>{/if}
        <div class="row mt4"><span class="small muted">Колесницы</span><div class="spacer" /><b class="small">{state.bronze.chariots ?? 0} / {state.bronze.chariotCap ?? 5}</b></div>
        {#if state.bronze.caravanTitle}
          <div class="row mt4"><span class="small muted">Караван</span><div class="spacer" /><span class="tiny gold-text">в {state.bronze.caravanTitle} · {state.bronze.caravanDays} дн. · {state.bronze.caravanSuccess}%</span></div>
        {/if}
        <div class="row wrap mt8">
          <span class="chip tiny">таблички {state.bronze.tablets ?? 0}/{state.bronze.tabletsTotal ?? 8}</span>
          <span class="chip tiny">караваны {state.bronze.caravansDone ?? 0}</span>
        </div>
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('bronze')}><Hammer size={13} /> Бронза и клинопись (F2)</button>
        </div>
      </div>
    {/if}

    {#if state.antiquity?.ready && state.antiquity?.inAntiquity}
      <div class="panel stone-panel">
        <div class="panel-title"><Landmark size={13} /> Мрамор и форум · Античность</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.antiquity.stageTitle}</b></div>
        {#if state.antiquity.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.antiquity.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.antiquity.progress} / {state.antiquity.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.antiquity.progress / Math.max(1, state.antiquity.nextThreshold)) * 100)}%`} /></div>
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Средневековье откроется на стадии «Империя»</div>
        {:else}
          <div class="tiny green-text mt4">Империя достигнута — «Феодальный строй» открыт!</div>
        {/if}
        <div class="row mt4"><span class="small muted">Философская школа</span><div class="spacer" />{#if state.antiquity.schoolTitle}<b class="small">{state.antiquity.schoolTitle}</b>{:else}<span class="tiny gold-text">не выбрана</span>{/if}</div>
        <div class="row mt4"><span class="small muted">Шедевры и триумфы</span><div class="spacer" /><b class="small">{state.antiquity.monuments ?? 0}/{state.antiquity.monumentsTotal ?? 8} · {state.antiquity.triumphs ?? 0}</b></div>
        {#if state.antiquity.embassyTitle}
          <div class="row mt4"><span class="small muted">Посольство</span><div class="spacer" /><span class="tiny gold-text">в {state.antiquity.embassyTitle} · {state.antiquity.embassyDays} дн. · {state.antiquity.embassySuccess}%</span></div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('antiquity')}><Landmark size={13} /> Мрамор и форум (F3)</button>
        </div>
      </div>
    {/if}

    {#if state.medieval?.ready && (state.medieval?.inMedieval || state.medieval?.plagueActive)}
      <div class="panel stone-panel">
        <div class="panel-title"><Castle size={13} /> Крест, замок и чума · Средневековье</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.medieval.stageTitle}</b></div>
        {#if state.medieval.inMedieval && state.medieval.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.medieval.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.medieval.progress} / {state.medieval.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.medieval.progress / Math.max(1, state.medieval.nextThreshold)) * 100)}%`} /></div>
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Раннее Новое время откроется на стадии «Позднее Средневековье»</div>
        {:else if state.medieval.inMedieval}
          <div class="tiny green-text mt4">Позднее Средневековье достигнуто — «Книгопечатание» открыто!</div>
        {/if}
        <div class="row mt4"><span class="small muted">Путь короны</span><div class="spacer" />{#if state.medieval.pathTitle}<b class="small">{state.medieval.pathTitle}</b>{:else}<span class="tiny gold-text">не выбран</span>{/if}</div>
        <div class="row mt4"><span class="small muted">Твердыни и турниры</span><div class="spacer" /><b class="small">{state.medieval.keeps ?? 0}/{state.medieval.keepsTotal ?? 8} · {state.medieval.tournaments ?? 0}</b></div>
        {#if state.medieval.fairTitle}
          <div class="row mt4"><span class="small muted">Ярмарка</span><div class="spacer" /><span class="tiny gold-text">в {state.medieval.fairTitle} · {state.medieval.fairDays} дн. · {state.medieval.fairSuccess}%</span></div>
        {/if}
        {#if state.medieval.plagueActive}
          <div class="row mt4"><span class="small muted"><Biohazard size={12} /> Чёрная смерть</span><div class="spacer" /><b class="small danger-text">{state.medieval.plagueDays} / 45 дн. · −{formatFloat(state.medieval.plagueRate || 0, 2)}%/д</b></div>
          {#if state.medieval.plagueQuarantined}
            <div class="tiny green-text mt4">Карантин введён{#if state.medieval.plagueQuarantine > 0} · ещё {state.medieval.plagueQuarantine} дн.{/if}</div>
          {:else}
            <div class="tiny gold-text mt4">Врачи советуют карантин в окне Средневековья (F6)</div>
          {/if}
        {:else if (state.medieval.plagueSurvived ?? 0) > 0}
          <div class="tiny green-text mt4">Чёрная смерть пережита · выживших эпидемий: {state.medieval.plagueSurvived}</div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('medieval')}><Castle size={13} /> Крест, замок и чума (F6)</button>
        </div>
      </div>
    {/if}

    {#if state.earlyModern?.ready && (state.earlyModern?.inEarlyModern || state.earlyModern?.heresyUnrest)}
      <div class="panel stone-panel">
        <div class="panel-title"><Compass size={13} /> Порох и типографии · Раннее Новое время</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.earlyModern.stageTitle}</b></div>
        {#if state.earlyModern.inEarlyModern && state.earlyModern.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.earlyModern.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.earlyModern.progress} / {state.earlyModern.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.earlyModern.progress / Math.max(1, state.earlyModern.nextThreshold)) * 100)}%`} /></div>
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Индустриальная эра откроется на стадии «Просвещённый век»</div>
        {:else if state.earlyModern.inEarlyModern}
          <div class="tiny green-text mt4">Просвещённый век достигнут — «Паровой двигатель» открыт!</div>
        {/if}
        <div class="row mt4"><span class="small muted">Путь развития</span><div class="spacer" />{#if state.earlyModern.pathTitle}<b class="small">{state.earlyModern.pathTitle}</b>{:else}<span class="tiny gold-text">не выбран</span>{/if}</div>
        <div class="row mt4"><span class="small muted">Институты и займы</span><div class="spacer" /><b class="small">{state.earlyModern.institutions ?? 0}/{state.earlyModern.institutionsTotal ?? 8} · {state.earlyModern.loans ?? 0}</b></div>
        {#if state.earlyModern.expeditionDays > 0}
          <div class="row mt4"><span class="small muted">Экспедиция</span><div class="spacer" /><span class="tiny gold-text">{state.earlyModern.expeditionDays} дн. · {state.earlyModern.expeditionSuccess}%</span></div>
        {/if}
        <div class="row mt4"><span class="small muted">Ересь</span><div class="spacer" /><b class="small" class:danger-text={state.earlyModern.heresy >= 60}>{formatFloat(state.earlyModern.heresy || 0, 0)}% · {state.earlyModern.heresyStanceTitle || 'не решено'}</b></div>
        {#if state.earlyModern.heresyUnrest}
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Религиозные волнения: выберите стойкость к ереси (F7)</div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('earlymodern')}><Compass size={13} /> Порох и типографии (F7)</button>
        </div>
      </div>
    {/if}

    {#if state.industrial?.ready && (state.industrial?.inIndustrial || state.industrial?.strikeRisk)}
      <div class="panel stone-panel">
        <div class="panel-title"><Factory size={13} /> Пар и сталь · Индустриальная эра</div>
        <div class="row"><span class="small muted">Стадия</span><div class="spacer" /><b class="small gold-text">{state.industrial.stageTitle}</b></div>
        {#if state.industrial.inIndustrial && state.industrial.nextStageTitle}
          <div class="row mt4"><span class="small muted">До «{state.industrial.nextStageTitle}»</span><div class="spacer" /><b class="small">{state.industrial.progress} / {state.industrial.nextThreshold}</b></div>
          <div class="bar gold mt4"><i style={`width:${Math.min(100, (state.industrial.progress / Math.max(1, state.industrial.nextThreshold)) * 100)}%`} /></div>
        {:else if state.industrial.inIndustrial}
          <div class="tiny green-text mt4">Всемирная мастерская достигнута — заводы работают на весь мир!</div>
        {/if}
        {#if state.industrial.strikeRisk}
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Стачки: рабочее движение {formatFloat(state.industrial.laborMovement || 0, 0)}% — решите рабочий вопрос (F9)</div>
        {/if}
        <div class="row mt4"><span class="small muted">Путь развития</span><div class="spacer" />{#if state.industrial.pathTitle}<b class="small">{state.industrial.pathTitle}</b>{:else}<span class="tiny gold-text">не выбран</span>{/if}</div>
        <div class="row mt4"><span class="small muted">Предприятия и дороги</span><div class="spacer" /><b class="small">{state.industrial.enterprises ?? 0}/{state.industrial.enterprisesTotal ?? 8} · {state.industrial.railways ?? 0}</b></div>
        {#if state.industrial.railwayDays > 0}
          <div class="row mt4"><span class="small muted"><TrainFront size={12} /> Железная дорога</span><div class="spacer" /><span class="tiny gold-text">{state.industrial.railwayDays} дн. · {state.industrial.railwaySuccess}%</span></div>
        {/if}
        <div class="row mt4"><span class="small muted">Рабочий вопрос</span><div class="spacer" /><b class="small" class:danger-text={state.industrial.strikeRisk}>{formatFloat(state.industrial.laborMovement || 0, 0)}% · {state.industrial.laborStanceTitle || 'не решён'}</b></div>
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('industrial')}><Factory size={13} /> Пар и сталь (F9)</button>
          {#if state.anxiety?.dispute}<span class="chip danger tiny"><Megaphone size={11} /> трудовой спор: {state.anxiety.dispute.title}</span>{/if}
        </div>
      </div>
    {/if}

    {#if state.anxiety?.ready}
      <div class="panel stone-panel">
        <div class="panel-title"><Activity size={13} /> Век тревог · {state.anxiety.cycleTitle}</div>
        <div class="row"><span class="small muted">Тревожность общества</span><div class="spacer" /><b class="small" class:danger-text={state.anxiety.anxiety >= 65} class:gold-text={state.anxiety.anxiety < 65}>{formatFloat(state.anxiety.anxiety || 0, 0)}% · {state.anxiety.anxietyTitle}</b></div>
        <div class="bar mt4" class:danger={state.anxiety.anxiety >= 65} class:gold={state.anxiety.anxiety < 65}><i style={`width:${Math.min(100, state.anxiety.anxiety || 0)}%`} /></div>
        <div class="row mt4"><span class="small muted">Биржа</span><div class="spacer" /><b class="small" class:danger-text={state.anxiety.confidence < 35}>{state.anxiety.cycleTitle} · {formatFloat(state.anxiety.confidence || 0, 0)}%</b></div>
        <div class="row mt4"><span class="small muted">Санитария городов</span><div class="spacer" /><b class="small" class:danger-text={state.anxiety.sanitation < 35}>{formatFloat(state.anxiety.sanitation || 0, 0)}% · {state.anxiety.sanitationTitle}</b></div>
        {#if state.anxiety.pactTitle}
          <div class="row mt4"><span class="small muted">Пакт с движением</span><div class="spacer" /><b class="small gold-text">{state.anxiety.pactTitle}</b></div>
        {/if}
        {#if state.anxiety.dispute}
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Трудовой спор: {state.anxiety.dispute.title} · {state.anxiety.dispute.daysLeft} дн. на решение</div>
        {:else if state.anxiety.sanitation < 35}
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Грязные улицы: близка эпидемия — нужны уборка и водопровод</div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('anxiety')}><Activity size={13} /> Век тревог (T)</button>
        </div>
      </div>
    {/if}

    {#if state.arena?.ready}
      <div class="panel stone-panel" class:gold-panel={state.arena.pendingCrisis || state.arena.worldWarActive}>
        <div class="panel-title"><Globe2 size={13} /> Мировая арена · {state.arena.tensionTitle}</div>
        <div class="row"><span class="small muted">Напряжение в мире</span><div class="spacer" /><b class="small" class:danger-text={state.arena.tension >= 75}>{formatFloat(state.arena.tension || 0, 0)}%</b></div>
        <div class="bar mt4" class:danger={state.arena.tension >= 75} class:gold={state.arena.tension < 75}><i style={`width:${Math.min(100, state.arena.tension || 0)}%`} /></div>
        <div class="row mt4"><span class="small muted">Гегемон</span><div class="spacer" /><b class="small" class:gold-text={state.arena.playerIsHegemon}>{state.arena.hegemonName || '—'}</b></div>
        <div class="row mt4"><span class="small muted">Ваша держава</span><div class="spacer" /><b class="small">{state.arena.playerGreatPower ? `великая держава · #${state.arena.playerRank}` : `место #${state.arena.playerRank || '—'}`} · сфер: {state.arena.spheres ?? 0}</b></div>
        {#if state.arena.worldWarActive}
          <div class="tiny danger-text mt4"><Swords size={11} /> Мировая война! Нужна мирная конференция великой державы</div>
        {/if}
        {#if state.arena.pendingCrisis}
          <div class="tiny gold-text mt4"><AlertTriangle size={11} /> Мировой кризис: «{state.arena.pendingCrisis.title}» · {state.arena.pendingCrisis.daysLeft} дн. на ответ</div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('arena')}><Globe2 size={13} /> Мировая арена (M)</button>
          {#if state.arena.worldWarActive}<span class="chip danger tiny"><Handshake size={11} /> идёт война</span>{/if}
        </div>
      </div>
    {/if}

    {#if ov.buildSites}
      <div class="panel stone-panel">
        <div class="panel-title"><Hammer size={13} /> Стройка страны</div>
        <div class="row"><span class="small muted">Площадки</span><div class="spacer" /><b class="small" class:gold-text={(ov.buildSitesUsed || 0) < ov.buildSites}>{ov.buildSitesUsed || 0} / {ov.buildSites}</b></div>
        <div class="row mt4"><span class="small muted">Свободных мест на гексах</span><div class="spacer" /><b class="small" class:danger-text={(ov.buildFreeSlots || 0) === 0}>{ov.buildFreeSlots || 0}</b></div>
        {#if ov.buildQueue && ov.buildQueue.length}
          <div class="tiny muted mt6">В работе:</div>
          {#each ov.buildQueue.slice(0, 4) as q (q.index)}
            <div class="row tiny"><span class="muted">{q.building}{#if q.council} · Совет{/if}</span><div class="spacer" /><span>{q.daysLeft} дн. · ({q.q}; {q.r})</span></div>
          {/each}
          {#if ov.buildQueue.length > 4}<div class="tiny muted">…и ещё {ov.buildQueue.length - 4}</div>{/if}
        {/if}
        <div class="row wrap mt8">
          {#if (ov.buildFreeSlots || 0) > 0 && ov.buildBestTitle}
            <button class="btn small gold" on:click={() => onopen('build', { q: ov.buildBestQ, r: ov.buildBestR })}><Hammer size={13} /> Строить: {ov.buildBestTitle}</button>
          {:else}
            <span class="tiny muted">Свободных мест нет — расширяйте земли или растите город.</span>
          {/if}
        </div>
      </div>
    {/if}

    {#if state.power?.ready}
      <div class="panel stone-panel">
        <div class="panel-title"><Scale size={13} /> Города и власть</div>
        <div class="row"><span class="small muted">Коррупция</span><div class="spacer" /><b class="small" class:danger-text={state.power.corruption >= 50}>{formatFloat(state.power.corruption || 0, 0)}% · {state.power.corruptionTitle}</b></div>
        <div class="bar mt4 {state.power.corruption >= 50 ? 'danger' : 'gold'}"><i style={`width:${Math.min(100, state.power.corruption || 0)}%`} /></div>
        <div class="row mt4"><span class="small muted">Смута</span><div class="spacer" /><b class="small" class:danger-text={state.power.turmoil >= 50}>{formatFloat(state.power.turmoil || 0, 0)}% · {state.power.turmoilTitle}</b></div>
        <div class="bar mt4 {state.power.turmoil >= 50 ? 'danger' : 'gold'}"><i style={`width:${Math.min(100, state.power.turmoil || 0)}%`} /></div>
        <div class="row wrap mt6">
          {#if state.power.taxPenaltyPct > 0}<span class="chip danger tiny">налоги −{state.power.taxPenaltyPct}%</span>{/if}
          {#if state.power.tradePenaltyPct > 0}<span class="chip danger tiny">торговля −{formatFloat(state.power.tradePenaltyPct, 1)}%</span>{/if}
          {#if state.power.researchPenaltyPct > 0}<span class="chip danger tiny">наука −{formatFloat(state.power.researchPenaltyPct, 1)}%</span>{/if}
          {#if state.power.productionPenaltyPct > 0}<span class="chip danger tiny">производство −{formatFloat(state.power.productionPenaltyPct, 1)}%</span>{/if}
          {#if (state.power.revolutions ?? 0) > 0}<span class="chip tiny">революций: {state.power.revolutions}</span>{/if}
          {#if (state.power.cityRiots ?? 0) > 0}<span class="chip danger tiny">бунтов: {state.power.cityRiots}</span>{/if}
          {#if (state.power.cityUprisings ?? 0) > 0}<span class="chip danger tiny">восстаний: {state.power.cityUprisings}</span>{/if}
        </div>
        {#if (state.power.overthrowDays ?? 0) > 0}
          <div class="notice danger-box mt6"><span>Смутное время: ещё {state.power.overthrowDays} дн. — налоги −30%, наука −25%, торговля −20%, армия −20%.</span></div>
        {/if}
        {#if (state.power.cities ?? 0) > 0}
          <div class="row mt4"><span class="small muted">Города: мин. верность</span><div class="spacer" /><b class="small" class:danger-text={(state.power.cityLoyaltyMin ?? 100) < 20} class:gold-text={(state.power.cityLoyaltyMin ?? 100) >= 20 && (state.power.cityLoyaltyMin ?? 100) < 40}>{formatFloat(state.power.cityLoyaltyMin ?? 0, 0)} / 100</b></div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('power')}><Scale size={13} /> Города и власть (F8)</button>
          <button class="btn small" on:click={() => onopen('power', { tab: 'cities' })}>Города</button>
        </div>
      </div>
    {/if}

    {#if state.dynasty?.dynasty}
      <div class="panel">
        <div class="panel-title"><Crown size={13} /> Корона и кровь</div>
        <div class="row"><span class="small muted">Правящий дом</span><div class="spacer" /><b class="small">{state.dynasty.dynasty} · {state.dynasty.prestigeTitle || 'дом'}</b></div>
        <div class="row mt4"><span class="small muted">Легитимность</span><div class="spacer" /><b class="small" class:danger-text={state.dynasty.legitimacy < 35} class:green-text={state.dynasty.legitimacy >= 75}>{state.dynasty.legitimacy}/100</b></div>
        <div class="bar mt4 {state.dynasty.legitimacy >= 75 ? 'green' : state.dynasty.legitimacy < 35 ? 'danger' : 'gold'}"><i style={`width:${state.dynasty.legitimacy}%`} /></div>
        <div class="row mt4">
          <span class="small muted">Наследник</span><div class="spacer" />
          {#if state.dynasty.heirName}<b class="small">{state.dynasty.heirName} · {state.dynasty.heirStatus}</b>{:else}<span class="tiny danger-text">нет наследника — кризис близко</span>{/if}
        </div>
        {#if state.dynasty.regencyName}
          <div class="row mt4"><span class="small muted">Регент</span><div class="spacer" /><b class="small gold-text">{state.dynasty.regencyName} · ещё {state.dynasty.regencyDays} дн.</b></div>
        {/if}
        {#if state.dynasty.election}
          <div class="tiny gold-text mt4">Идут выборы государя — Совет знати ждёт вашего слова</div>
        {/if}
        {#if state.dynasty.pretenders > 0}
          <div class="row mt4"><span class="small muted">Претенденты и заговоры</span><div class="spacer" /><b class="small" class:danger-text={state.dynasty.plotRisk >= 50}>{state.dynasty.pretenders} · макс. заговор {state.dynasty.plotRisk}/100</b></div>
        {/if}
        {#if state.dynasty.unions > 0}
          <div class="tiny gold-text mt4">Держава связана личной унией — младшая корона платит дань и ждёт интеграции</div>
        {/if}
        <div class="row wrap mt8">
          <button class="btn small gold" on:click={() => onopen('dynasty')}><Crown size={13} /> Корона и кровь (9)</button>
        </div>
      </div>
    {/if}

    <div class="stat-grid">
      <div class="stat panel"><Users size={15} /><span class="muted tiny">Население <span class:green-text={(ov.popGrowth || 0) >= 0} class:danger-text={(ov.popGrowth || 0) < 0}>{ov.popGrowth >= 0 ? '+' : ''}{formatFloat(ov.popGrowth || 0, 1)}/д</span></span><b>{formatNumber(stats.population)}</b></div>
      <div class="stat panel"><Landmark size={15} /><span class="muted tiny">Доход</span><b>{formatNumber(stats.gdp)}</b></div>
      <div class="stat panel"><Coins size={15} /><span class="muted tiny">Казна</span><b>{formatNumber(stats.treasury)}</b></div>
      <div class="stat panel"><MapPin size={15} /><span class="muted tiny">Гексов</span><b>{ov.tiles}</b></div>
      <div class="stat panel"><Shield size={15} /><span class="muted tiny">Армия</span><b>{formatNumber(stats.armyTotal)} / {formatNumber(stats.armyLimit)}</b></div>
      <div class="stat panel"><Sparkles size={15} /><span class="muted tiny">Смех</span><b class="gold-text">{Math.round(stats.laugh)}</b></div>
    </div>

    <div class="panel">
      <div class="panel-title"><Users size={13} /> Демография</div>
      <div class="row"><span class="small muted">Естественный прирост</span><div class="spacer" /><b class="small" class:green-text={(ov.popGrowth || 0) >= 0} class:danger-text={(ov.popGrowth || 0) < 0}>{ov.popGrowth >= 0 ? '+' : ''}{formatFloat(ov.popGrowth || 0, 1)} душ/день</b></div>
      <div class="row mt4"><span class="small muted">За прошлую перепись (7 дней)</span><div class="spacer" /><b class="small" class:green-text={(ov.popGrowthLast || 0) >= 0} class:danger-text={(ov.popGrowthLast || 0) < 0}>{ov.popGrowthLast > 0 ? '+' : ''}{formatNumber(ov.popGrowthLast || 0)} чел.</b></div>
      <div class="row mt4"><span class="small muted">Переехало внутри страны</span><div class="spacer" /><b class="small">{formatNumber(ov.popMoved || 0)} чел.</b></div>
      {#if ov.popEstateDrift}
        <div class="row mt4"><span class="small muted">Социальный лифт</span><div class="spacer" /><b class="small gold-text">{ov.popEstateDrift}</b></div>
      {/if}
      <div class="tiny muted mt4">Раз в неделю переписчики обходят дворы: люди рождаются, если хватает пшеницы, довольства и места (ёмкость растёт с городом, постройками и дорогами), переезжают в города и меняют сословие. При голоде, обиде гекса или драконовском налоге народ бежит за границу.</div>
    </div>

    <div class="panel">
      <div class="panel-title"><Sparkles size={13} /> Праздники и великие стройки</div>
      {#if ov.festivalTitle}
        <div class="row"><span class="small">Праздник: <b>{ov.festivalTitle}</b></span><div class="spacer" /><b class="small green-text">ещё {ov.festivalDays} дн.</b></div>
        {#if ov.festivalTotal > 0}<div class="bar gold mt4"><i style={`width:${Math.min(100, (ov.festivalDays / ov.festivalTotal) * 100)}%`} /></div>{/if}
      {:else if ov.festivalCooldown > 0}
        <div class="row"><span class="small muted">Праздник</span><div class="spacer" /><span class="tiny muted">можно через {ov.festivalCooldown} дн.</span></div>
      {:else}
        <div class="row"><span class="small muted">Праздник</span><div class="spacer" /><span class="tiny green-text">можно устроить хоть сейчас</span></div>
      {/if}
      {#if ov.wonderOrderTitle}
        <div class="row mt4"><span class="small">Стройка века: <b>{ov.wonderOrderTitle}</b></span><div class="spacer" /><span class="tiny gold-text">ещё {ov.wonderOrderDays} дн.</span></div>
      {/if}
      <div class="row mt4"><span class="small muted">Чудес построено</span><div class="spacer" /><b class="small">{ov.wondersBuilt || 0}</b></div>
      <div class="row mt4"><span class="small muted">Изобретений внедрено</span><div class="spacer" /><b class="small">{ov.inventionsDone || 0}{#if (ov.inventionsKnown || 0) > 0} <span class="chip gold tiny">+{ov.inventionsKnown} ждут решения</span>{/if}</b></div>
      <div class="row wrap mt8">
        <button class="btn small gold" on:click={() => onopen('almanac')}><Sparkles size={13} /> Альманах (8)</button>
        {#if (ov.inventionsKnown || 0) > 0}<button class="btn small" on:click={() => onopen('science')}>Лаборатория абсурда</button>{/if}
      </div>
    </div>

    <div class="panel">
      <div class="panel-title"><Sparkles size={13} /> Двор, интриги и экспедиции</div>
      <div class="row"><span class="small muted">Придворные должности</span><div class="spacer" /><b class="small">{ov.courtFilled || 0} / {ov.courtTotal || 4} · жалованье {formatFloat(ov.courtSalary || 0, 2)}/день</b></div>
      <div class="row mt4"><span class="small muted">Тайная канцелярия</span><div class="spacer" /><b class="small">успехов {ov.spySuccesses || 0} · провалов {ov.spyFailures || 0}{#if (ov.spyCooldown || 0) > 0} · через {ov.spyCooldown} дн.{/if}</b></div>
      {#if ov.expeditionTitle}
        <div class="row mt4"><span class="small">Экспедиция: <b>{ov.expeditionTitle}</b></span><div class="spacer" /><span class="tiny gold-text">ещё {ov.expeditionDays} дн.</span></div>
      {:else}
        <div class="row mt4"><span class="small muted">Экспедиции</span><div class="spacer" /><span class="tiny muted">завершено {ov.expeditionsDone || 0} · диковин {ov.relics || 0}</span></div>
      {/if}
      <div class="row mt4"><span class="small muted">Вассалы / династические браки</span><div class="spacer" /><b class="small">{ov.vassals || 0} / {ov.royalTies || 0}</b></div>
      {#if ov.congressActive}
        <div class="row mt4"><span class="small">Великий конгресс: <b>{ov.congressTitle}</b></span><div class="spacer" /><span class="tiny gold-text">голосование ещё {ov.congressDays} дн.</span></div>
      {/if}
      <div class="row wrap mt8">
        <button class="btn small" on:click={() => onopen('states', { tab: 'court' })}>Двор (1)</button>
        <button class="btn small" on:click={() => onopen('diplomacy', { tab: 'espionage' })}>Тайная канцелярия (6)</button>
        <button class="btn small" on:click={() => onopen('diplomacy', { tab: 'congress' })}>Конгресс (5)</button>
        <button class="btn small" on:click={() => onopen('almanac', { tab: 'expeditions' })}>Экспедиции (8)</button>
      </div>
    </div>

    <div class="panel">
      <div class="panel-title"><Coins size={13} /> Совет сословий и банк</div>
      <div class="row"><span class="small muted">Совет</span><div class="spacer" /><b class="small">настроение {Math.round(ov.councilMood || 50)}/100 · одобрено реформ: {ov.councilApproved || 0}</b></div>
      {#if (ov.loanDebt || 0) > 0}
        <div class="row mt4"><span class="small">Кредит: <b>{formatNumber(ov.loanDebt)}</b></span><div class="spacer" /><span class="tiny danger-text">−{formatFloat(ov.loanDailyInterest, 2)}/день · {formatFloat(ov.loanRatePct, 2)}% · {ov.loanDaysLeft} дн.</span></div>
      {:else}
        <div class="row mt4"><span class="small muted">Кредит</span><div class="spacer" /><span class="tiny muted">долгов нет — банк скучает</span></div>
      {/if}
      <div class="row wrap mt8">
        <button class="btn small" on:click={() => onopen('states', { tab: 'council' })}>Совет (1)</button>
        <button class="btn small" on:click={() => onopen('market', { tab: 'bank' })}>Банк и кредиты (4)</button>
      </div>
      <div class="tiny muted mt4">Реформы голосует Совет сословий (нужно 50 голосов «за»). Кредит даёт казну сразу, но проценты капают каждый день, а в конце срока долг надо погасить — иначе банк продлит его на кабальных условиях.</div>
    </div>

    <div class="panel">
      <div class="panel-title"><Coins size={13} /> Содержание державы</div>
      <div class="row"><span class="small muted">Чиновники, писцы и склады</span><div class="spacer" /><b class="small danger-text">−{formatFloat(ov.adminCost, 1)}/день</b></div>
      <div class="row mt4"><span class="small muted">Содержание полков</span><div class="spacer" /><b class="small danger-text">−{formatFloat(ov.armyUpkeep, 1)}/день</b></div>
      <div class="row mt4"><span class="small muted">Жалованье двора</span><div class="spacer" /><b class="small danger-text">−{formatFloat(ov.courtSalary || 0, 2)}/день</b></div>
      {#if (ov.loanDebt || 0) > 0}
        <div class="row mt4"><span class="small muted">Проценты по кредиту</span><div class="spacer" /><b class="small danger-text">−{formatFloat(ov.loanDailyInterest || 0, 2)}/день</b></div>
      {/if}
      <div class="tiny muted mt4">Расходы растут с числом земель, городов и эпохой. Внешний рынок конечен: излишки выгоднее везти по торговым путям и продавать соседям. На гексе — ограниченное число мест под застройку, зато улучшения место не занимают.</div>
    </div>

    <div class="panel">
      <div class="panel-title"><Shield size={13} /> Бурчание на кухнях</div>
      <div class="row">
        <b class:danger-text={stats.weariness >= 80} class:gold-text={stats.weariness >= 40 && stats.weariness < 80}>{stats.weariness}/100</b>
        <div class="bar grow {stats.weariness >= 80 ? 'danger' : 'gold'}"><i style={`width:${stats.weariness}%`} /></div>
      </div>
      <div class="tiny muted mt4">{stats.kitchen}</div>
      {#if stats.gooseDays > 0}<div class="tiny gold-text mt4">Трофейный гусь: ещё {stats.gooseDays} дн. (+5% к силе полков, +1 смех/день)</div>{/if}
      {#if stats.chat && stats.chat.length > 0}
        <div class="tiny danger-text mt4">Соседский чат против вас: {stats.chat.join(', ')} (99+ сообщений)</div>
      {/if}
      {#each stats.tributesIn || [] as line}<div class="tiny gold-text mt4">Дань: {line}</div>{/each}
      {#each stats.tributesOut || [] as line}<div class="tiny muted mt4">Вы платите дань: {line}</div>{/each}
    </div>

    {#if (ov.wars && ov.wars.length > 0) || (ov.crises && ov.crises.length > 0)}
      <div class="panel">
        <div class="panel-title"><Swords size={13} /> Войны и кризисы</div>
        {#each ov.wars || [] as w}<div class="small danger-text">{w}</div>{/each}
        {#each ov.crises || [] as c}<div class="small gold-text"><AlertTriangle size={12} /> {c}</div>{/each}
      </div>
    {/if}

    <div class="panel">
      <div class="panel-title"><Users size={13} /> Сословия</div>
      <div class="estates">
        {#each ov.estates || [] as e (e.id)}
          <div class="estate-row">
            <div class="row"><span class="small strong">{e.name}</span><div class="spacer" /><span class="tiny muted">{Math.round(e.share * 100)}% · {Math.round(e.loyalty)}/100</span></div>
            <div class="bar {e.loyalty >= 65 ? 'green' : e.loyalty <= 35 ? 'danger' : 'gold'} mt4"><i style={`width:${e.loyalty}%`} /></div>
          </div>
        {/each}
      </div>
    </div>

    <div class="panel">
      <div class="panel-title"><Newspaper size={13} /> Вестник державы</div>
      {#each ov.headlines || [] as h}<div class="news-line">• {h}</div>{/each}
    </div>

    {#if ov.greatPeople && ov.greatPeople.length > 0}
      <div class="panel">
        <div class="panel-title"><Star size={13} /> Великие люди</div>
        {#each ov.greatPeople as gp}<div class="small">• {gp}</div>{/each}
      </div>
    {/if}
    {#if ov.activeMemes && ov.activeMemes.length > 0}
      <div class="panel">
        <div class="panel-title"><ScrollText size={13} /> Веяния</div>
        <div class="row wrap">{#each ov.activeMemes as m}<span class="chip teal">{m}</span>{/each}</div>
      </div>
    {/if}

    {#if ov.gdpHistory && ov.gdpHistory.length > 1}
      <div class="panel">
        <div class="panel-title"><Landmark size={13} /> Динамика дохода</div>
        <svg viewBox="0 0 170 36" width="100%" height="44" preserveAspectRatio="none">
          <polyline points={sparkline(ov.gdpHistory)} fill="none" stroke="#4ccbbd" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
        </svg>
      </div>
    {/if}
    {#if ov.popHistory && ov.popHistory.length > 1}
      <div class="panel">
        <div class="panel-title"><Users size={13} /> Динамика населения</div>
        <svg viewBox="0 0 170 36" width="100%" height="44" preserveAspectRatio="none">
          <polyline points={sparkline(ov.popHistory)} fill="none" stroke="#e8b24a" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
        </svg>
      </div>
    {/if}
  </div>
{:else}
  <div class="muted small">Выберите гекс на карте, чтобы управлять провинцией.</div>
{/if}

<style>
  .overview { display: flex; flex-direction: column; gap: 9px; }
  .hero-card { padding: 13px 14px; border-radius: var(--radius-sm); border: 1px solid var(--border); background: linear-gradient(150deg, rgba(34, 52, 74, 0.7), rgba(15, 24, 38, 0.6)); }
  .hero-badge { width: 42px; height: 42px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-family: var(--font-display); font-weight: 700; font-size: 19px; color: #0b1220; flex-shrink: 0; box-shadow: 0 4px 16px rgba(0,0,0,0.35); }
  .kicker { font-size: 10px; font-weight: 800; letter-spacing: 0.12em; color: var(--muted-2); }
  h2 { font-size: 18px; }
  .stat-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
  .stat { display: grid; grid-template-columns: auto 1fr; grid-template-rows: auto auto; column-gap: 7px; align-items: center; padding: 9px 11px; }
  .stat :global(svg) { color: var(--muted-2); grid-row: span 2; }
  .stat b { font-size: 14px; font-weight: 800; }
  .estates { display: flex; flex-direction: column; gap: 7px; }
  .news-line { font-size: 12px; color: var(--text); padding: 3px 0; border-bottom: 1px dashed var(--border); }
  .news-line:last-child { border-bottom: none; }
</style>
