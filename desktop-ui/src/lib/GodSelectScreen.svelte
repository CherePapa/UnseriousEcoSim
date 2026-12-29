<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowLeft, Play, Sparkles, Globe2, Swords, Heart, Flame, ScrollText, FlaskConical, Crown, Users, Sun, Waves, Skull, Check, Target } from 'lucide-svelte';
  import { api } from './api';

  export let state: any;
  export let onback: () => void;
  export let onstart: (deity: string, chosenPeople: boolean, scenario: string) => void;

  let deities: any[] = [];
  let scenarios: any[] = [];
  let picked = 'great_goose';
  let scenario = 'sandbox';
  let chosenPeople = false;
  let busy = false;
  let err = '';

  const deityIcons: Record<string, any> = {
    great_goose: Heart,
    thunderer: Swords,
    chaos: Sparkles,
    ancient: Flame,
    sun: Sun,
    sea: Waves,
    death: Skull,
  };
  function pickScenario(id: string) {
    scenario = id;
    if (id === 'chosen') chosenPeople = true;
  }
  const aggressionLabels: Record<string, string> = {
    peaceful: 'Мирные гуси', normal: 'Обычные нравы', aggressive: 'Воинственные', ruthless: 'Бешеные гуси',
  };

  onMount(async () => {
    try {
      const [ds, scs] = await Promise.all([api.getGodDeities(), api.getGodScenarios()]);
      deities = ds || [];
      scenarios = scs || [];
      if (deities.length && !deities.some((d) => d.id === picked)) picked = deities[0].id;
      if (scenarios.length && !scenarios.some((s: any) => s.id === scenario)) scenario = scenarios[0].id;
    } catch (e: any) {
      err = e?.message || String(e);
    }
  });

  $: rules = state?.settings || {};
  $: countryCount = Number(rules.countryCount ?? 22);
  $: aggressionTitle = aggressionLabels[rules.aggression] || 'Обычные нравы';
  $: pickedDeity = deities.find((d) => d.id === picked);

  async function start() {
    if (busy || !picked) return;
    busy = true;
    try {
      await onstart(picked, chosenPeople || scenario === 'chosen', scenario);
    } finally {
      busy = false;
    }
  }
</script>

<div class="page">
  <div class="page-head">
    <div>
      <div class="kicker">РЕЖИМ БОГА · БОЖЕСТВЕННАЯ КАНЦЕЛЯРИЯ</div>
      <h1>Симулятор бога</h1>
      <p class="muted">
        Здесь вы не правите страной — вы творите мир. Смертные сами строят, торгуют, воюют и молятся,
        а вы отвечаете на их молитвы чудесами, карами и пророчествами. Зарабатывайте веру, растите ранг,
        исполняйте заповеди и решите, чем закончится история: Золотым веком или Концом света.
      </p>
    </div>
    <button class="btn" on:click={onback}><ArrowLeft size={16} /> Назад</button>
  </div>

  <div class="god-setup">
    <div class="glass section">
      <div class="panel-title"><Crown size={15} /> Кем вы будете?</div>
      <p class="tiny muted section-note">Личность бога задаёт характер чудес и цены: милость, гром, случайность или древний ужас.</p>
      {#if err}
        <div class="notice danger-box mb8"><span>{err}</span></div>
      {/if}
      {#if !deities.length}
        <div class="muted small">Загружаем пантеон…</div>
      {:else}
        <div class="deity-grid">
          {#each deities as d (d.id)}
            <button class="deity-card" class:active={picked === d.id} on:click={() => (picked = d.id)}>
              <div class="deity-icon"><svelte:component this={deityIcons[d.id] || Sparkles} size={24} /></div>
              <div class="deity-body">
                <div class="deity-title"><b>{d.title}</b>{#if picked === d.id}<span class="chip gold tiny">выбран</span>{/if}</div>
                <div class="tiny gold-text">«{d.motto}»</div>
                <div class="tiny muted deity-desc">{d.description}</div>
                <div class="row wrap deity-meta mt4">
                  <span class="chip gold tiny">Вера ×{Number(d.faithMult || 1).toFixed(2)}</span>
                  {#if d.costSummary}<span class="chip tiny">{d.costSummary}</span>{/if}
                </div>
                {#if d.passiveTitle}
                  <div class="deity-passive tiny"><b>{d.passiveTitle}:</b> <span class="muted">{d.passiveDesc}</span></div>
                {/if}
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    <div class="glass section">
      <div class="panel-title"><Globe2 size={15} /> Мир, который вы сотворите</div>
      <div class="row wrap mt8">
        <span class="chip teal"><Users size={12} /> Государств: {countryCount}</span>
        <span class="chip gold"><Swords size={12} /> ИИ: {aggressionTitle}</span>
        <span class="chip tiny"><Sparkles size={12} /> События: {rules.eventRate ?? 100}%</span>
        <span class="chip tiny"><ScrollText size={12} /> Дилеммы: {rules.dilemmaRate ?? 100}%</span>
        <span class="chip tiny"><FlaskConical size={12} /> Наука: {rules.researchRate ?? 100}%</span>
      </div>
      <p class="tiny muted mt8">
        Число государств и нравы мира берутся из настроек (в игре — F10). Все страны управляются ИИ:
        на спокойных нравах они медлительны и ошибаются, на сложных — собранны и безжалостны.
        Карта растёт вместе с числом держав.
      </p>
      <div class="god-features">
        <div class="gf"><Sparkles size={15} /><div><b>Вера и ранги</b><span class="tiny muted">Искра → Дух (−10% кулдаунов) → Божок (+1 слот молитв) → Творец (+10% веры) → Абсолют (+15% веры, метеор вдвое чаще, финалы).</span></div></div>
        <div class="gf"><Flame size={15} /><div><b>17 божественных сил</b><span class="tiny muted">Благословения, пророчества, природа, кары, племена, «Божественный диспут» с соперником и два финала. У каждой силы — цена в вере, кулдаун и ранг открытия.</span></div></div>
        <div class="gf"><Target size={15} /><div><b>Пантеон и соперник</b><span class="tiny muted">7 божеств с уникальными пассивками. У вас есть соперник-бог: его влияние режет доход веры, но его можно победить молитвами, диспутом и праведной жизнью.</span></div></div>
        <div class="gf"><Heart size={15} /><div><b>Молитвы смертных</b><span class="tiny muted">Страны просят хлеба, дождя, исцеления от Чёрной смерти и мира. Услышьте их нужной силой — получите веру, благочестие и минус ропот.</span></div></div>
        <div class="gf"><ScrollText size={15} /><div><b>Ропот и расплата</b><span class="tiny muted">Кары и бедствия поднимают ропот смертных: он режет доход веры и ускоряет остывание благочестия. Благословения и молитвы его снимают.</span></div></div>
        <div class="gf"><Crown size={15} /><div><b>Заповеди, заслуги и финалы</b><span class="tiny muted">9 заповедей, 18 заслуг канцелярии, «Золотой век» и «Конец света» на ранге «Абсолют» — а после финала можно продолжить песочницу.</span></div></div>
        <div class="gf"><ScrollText size={15} /><div><b>Избранный народ и сценарии</b><span class="tiny muted">Опция «Избранный народ»: выберите любимую страну в мире — она получает бонусы и ценится в вере. 5 сценариев: песочница, «Золотой век», «Сумерки богов», «Спор богов» и «Избранный народ».</span></div></div>
        <div class="gf"><Globe2 size={15} /><div><b>Живой мир</b><span class="tiny muted">Эпохи, династии, войны, племена, святыни, чудеса, Чёрная смерть и кризисы идут сами. Вы лишь слегка (или сильно) вмешиваетесь.</span></div></div>
      </div>
      <div class="section-title mt12"><Target size={15} /> Сценарий и опции</div>
      {#if scenarios.length}
        <div class="scenario-grid">
          {#each scenarios as s (s.id)}
            <button class="scenario-card" class:active={scenario === s.id} on:click={() => pickScenario(s.id)} title={s.description}>
              <div class="row wrap">
                <b>{s.title}</b>
                {#if scenario === s.id}<span class="chip gold tiny"><Check size={10} /> выбран</span>{/if}
                {#if s.deadlineDays > 0}<span class="chip tiny">{s.deadlineDays} дн.</span>{/if}
              </div>
              <div class="tiny muted mt4 sc-desc">{s.description}</div>
              <div class="tiny gold-text mt4">{s.goal}</div>
            </button>
          {/each}
        </div>
      {/if}
      <label class="chosen-toggle mt8" class:disabled={scenario === 'chosen'}>
        <input type="checkbox" bind:checked={chosenPeople} disabled={scenario === 'chosen'} />
        <span>
          <b>Избранный народ</b>
          <span class="tiny muted"> — выбрать любимую страну в мире: +10 благочестия при избрании, +5 лояльности сословий, благочестие ценится в 1,8 раза сильнее, а благословения дают +1 благочестия. Остальные смертные будут завидовать (влияние соперника +5).</span>
        </span>
      </label>
      {#if pickedDeity}
        <div class="chosen-line tiny muted mt8">Ваш выбор: <b class="gold-text">{pickedDeity.title}</b> — {pickedDeity.motto}. Мир стартует с 40 веры, чтобы первое чудо не заставило ждать.</div>
      {/if}
      <div class="row actions mt12">
        <button class="btn ghost" on:click={onback}><ArrowLeft size={16} /> Назад</button>
        <button class="btn primary launch" disabled={busy || !picked} on:click={start}><Play size={17} /> {busy ? 'Творим мир…' : 'Сотворить мир'}</button>
      </div>
    </div>
  </div>
</div>

<style>
  .page { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 26px 38px 20px; gap: 14px; overflow-y: auto; }
  .page-head { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; flex-shrink: 0; }
  .page-head p { margin-top: 5px; max-width: 960px; line-height: 1.5; font-size: 13.5px; }
  .kicker { font-size: 11px; font-weight: 800; letter-spacing: 0.16em; color: var(--accent); margin-bottom: 6px; }
  h1 { font-size: 32px; font-weight: 700; }
  .god-setup { width: 1120px; max-width: 100%; align-self: center; display: flex; flex-direction: column; gap: 14px; }
  .section { padding: 16px 18px; }
  .section-note { margin-bottom: 12px; line-height: 1.5; }
  .mb8 { margin-bottom: 8px; }
  .mt8 { margin-top: 8px; }
  .mt12 { margin-top: 12px; }
  .deity-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .deity-card { display: flex; align-items: flex-start; gap: 12px; text-align: left; padding: 13px 14px; border-radius: 14px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); color: var(--text); cursor: pointer; transition: all 0.15s ease; }
  .deity-card:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.055); }
  .deity-card.active { border-color: rgba(232, 178, 74, 0.75); background: linear-gradient(150deg, rgba(232, 178, 74, 0.13), rgba(122, 86, 200, 0.08)); box-shadow: 0 0 0 1px rgba(232, 178, 74, 0.25); }
  .deity-icon { width: 44px; height: 44px; border-radius: 12px; flex-shrink: 0; display: flex; align-items: center; justify-content: center; color: #1b1408; background: linear-gradient(150deg, #f6cd72, #d89a3c); }
  .deity-body { min-width: 0; display: flex; flex-direction: column; gap: 4px; }
  .deity-title { display: inline-flex; align-items: center; gap: 7px; flex-wrap: wrap; }
  .deity-title b { font-family: var(--font-display); font-size: 15px; }
  .deity-desc { line-height: 1.45; }
  .deity-meta { gap: 5px; }
  .deity-passive { line-height: 1.4; margin-top: 2px; }
  .deity-passive b { color: var(--accent); }
  .god-features { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 9px; margin-top: 12px; }
  .gf { display: flex; align-items: flex-start; gap: 8px; padding: 9px 10px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); }
  .gf > :global(svg) { color: var(--accent); flex-shrink: 0; margin-top: 2px; }
  .gf b { display: block; font-size: 12.5px; margin-bottom: 2px; }
  .gf span { line-height: 1.4; display: block; }
  .chosen-line { line-height: 1.45; }
  .section-title { display: flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; margin: 12px 0 8px; }
  .section-title :global(svg) { color: var(--accent); }
  .scenario-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .scenario-card { text-align: left; padding: 9px 10px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); color: var(--text); cursor: pointer; transition: all 0.15s ease; }
  .scenario-card:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.05); }
  .scenario-card.active { border-color: rgba(232, 178, 74, 0.75); background: linear-gradient(150deg, rgba(232, 178, 74, 0.12), rgba(255, 255, 255, 0.02)); box-shadow: 0 0 0 1px rgba(232, 178, 74, 0.22); }
  .scenario-card b { font-family: var(--font-display); font-size: 13px; }
  .sc-desc { line-height: 1.4; }
  .chosen-toggle { display: flex; align-items: flex-start; gap: 9px; padding: 9px 11px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); cursor: pointer; line-height: 1.45; }
  .chosen-toggle.disabled { opacity: 0.75; cursor: default; }
  .chosen-toggle input { margin-top: 3px; accent-color: #e8b24a; }
  .chosen-toggle b { color: var(--accent); }
  .actions { justify-content: space-between; align-items: center; }
  .launch { min-width: 220px; height: 42px; font-size: 14.5px; }
  @media (max-width: 900px) {
    .deity-grid, .god-features { grid-template-columns: 1fr; }
  }
</style>
