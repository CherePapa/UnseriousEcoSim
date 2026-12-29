<script lang="ts">
  import { ArrowLeft, Play, Users, Landmark, Coins, Package, RefreshCw, Swords, Sparkles, FlaskConical, ScrollText, Heart, Flame } from 'lucide-svelte';
  import { api, formatNumber } from './api';
  import CountryFlag from './CountryFlag.svelte';
  export let state: any;
  export let onback: () => void;
  export let onstart: (id: string) => void;
  export let onrefresh: () => void;
  let picked = '';
  let busy = false;
  $: countries = state.countries || [];
  $: pickedCountry = countries.find((c) => c.id === picked);
  const aggressionLabels: Record<string, string> = {
    peaceful: 'Мирные гуси', normal: 'Обычные нравы', aggressive: 'Воинственные', ruthless: 'Бешеные гуси',
  };
  type PresetId = 'calm' | 'normal' | 'hard';
  interface Preset {
    id: PresetId; title: string; hint: string; icon: any;
    rules: { aggression: string; eventRate: number; dilemmaRate: number; researchRate: number };
  }
  const presets: Preset[] = [
    {
      id: 'calm', title: 'Спокойная', icon: Heart,
      hint: 'Для первых партий: ИИ медлит и ошибается, соседи первыми не нападают, события и дилеммы вдвое реже, наука в 1,5 раза быстрее',
      rules: { aggression: 'peaceful', eventRate: 50, dilemmaRate: 50, researchRate: 150 },
    },
    {
      id: 'normal', title: 'Обычная', icon: Swords,
      hint: 'Середнячок: ИИ иногда ошибается и не спешит захватывать племена; соседи могут напасть после 60-го дня',
      rules: { aggression: 'normal', eventRate: 100, dilemmaRate: 100, researchRate: 100 },
    },
    {
      id: 'hard', title: 'Сложная', icon: Flame,
      hint: 'ИИ собран и умён: быстро занимает племена, раньше берёт вехи эпох и не прощает ошибок; события и дилеммы чаще, наука медленнее',
      rules: { aggression: 'aggressive', eventRate: 150, dilemmaRate: 150, researchRate: 75 },
    },
  ];
  function matchPreset(r: any): PresetId | 'custom' {
    const ag = r?.aggression || 'normal';
    for (const p of presets) {
      if (ag === p.rules.aggression && Number(r?.eventRate ?? 100) === p.rules.eventRate &&
          Number(r?.dilemmaRate ?? 100) === p.rules.dilemmaRate && Number(r?.researchRate ?? 100) === p.rules.researchRate) {
        return p.id;
      }
    }
    return 'custom';
  }
  const initialMatch = matchPreset(state?.settings || {});
  // Если настройки ещё стандартные (обычные нравы), новичку по умолчанию
  // предлагаем спокойную партию; свои настройки не трогаем.
  let pickedPreset: PresetId | 'custom' = initialMatch === 'normal' ? 'calm' : initialMatch;
  $: currentPreset = matchPreset(state?.settings || {});
  $: activeRules = pickedPreset === 'custom'
    ? {
        aggression: state?.settings?.aggression || 'normal',
        eventRate: Number(state?.settings?.eventRate ?? 100),
        dilemmaRate: Number(state?.settings?.dilemmaRate ?? 100),
        researchRate: Number(state?.settings?.researchRate ?? 100),
      }
    : presets.find((p) => p.id === pickedPreset)!.rules;
  $: aggressionTitle = aggressionLabels[activeRules.aggression] || 'Обычные нравы';
  async function start() {
    if (!picked || busy) return;
    busy = true;
    try {
      if (pickedPreset !== 'custom') {
        // Сложность новой партии: меняем нравы только для этого мира,
        // не перезаписывая глобальные настройки пользователя.
        await api.applyNewGamePreset(pickedPreset);
      }
      await onstart(picked);
    } finally {
      busy = false;
    }
  }
</script>

<div class="page">
  <div class="page-head">
    <div>
      <div class="kicker">НОВЫЙ МИР · ГОСУДАРСТВ: {state?.settings?.countryCount ?? 22}</div>
      <h1>Выберите страну</h1>
      <p class="muted">Мир сгенерирован случайно — остальными державами управляет ИИ. Число государств и сложность выбираются в настройках и ниже; чем меньше стран, тем просторнее карта.</p>
      <div class="rules-line">
        <span class="chip gold tiny"><Swords size={12} /> ИИ: {aggressionTitle}</span>
        <span class="chip tiny"><Sparkles size={12} /> события {activeRules.eventRate}%</span>
        <span class="chip tiny"><ScrollText size={12} /> дилеммы {activeRules.dilemmaRate}%</span>
        <span class="chip tiny"><FlaskConical size={12} /> наука {activeRules.researchRate}%</span>
      </div>
    </div>
    <div class="row">
      <button class="btn ghost" on:click={onrefresh}><RefreshCw size={15} /> Другой мир</button>
      <button class="btn" on:click={onback}><ArrowLeft size={16} /> Назад</button>
    </div>
  </div>

  <div class="difficulty glass">
    <div class="diff-head">
      <div class="diff-title"><Sparkles size={14} /> Сложность новой партии</div>
      <div class="tiny muted">Нравы мира можно поменять в настройках (F10); у сохранённой партии они свои.</div>
    </div>
    <div class="diff-opts">
      {#each presets as p (p.id)}
        <button class="diff-btn" class:active={pickedPreset === p.id} on:click={() => (pickedPreset = p.id)} title={p.hint}>
          <svelte:component this={p.icon} size={16} />
          <div class="diff-text">
            <b>{p.title}{#if p.id === 'calm'} <span class="chip teal tiny">рекомендуется</span>{/if}</b>
            <span class="tiny muted">{p.hint}</span>
          </div>
        </button>
      {/each}
      {#if currentPreset === 'custom'}
        <button class="diff-btn" class:active={pickedPreset === 'custom'} on:click={() => (pickedPreset = 'custom')}>
          <Sparkles size={16} />
          <div class="diff-text"><b>Свои настройки</b><span class="tiny muted">Использовать выбранные вами нравы мира</span></div>
        </button>
      {/if}
    </div>
  </div>

  <div class="cards">
    {#each countries as c (c.id)}
      <button class="card glass" class:selected={picked === c.id} on:click={() => (picked = c.id)}>
        <div class="card-top">
          <CountryFlag color={c.color} archetype={c.archetype} name={c.name} id={c.id} size={44} radius={9} title={`Флаг страны ${c.name}`} />
          <div>
            <div class="name">{c.name}</div>
            <div class="tiny muted">{c.archetype || 'народ'} · {c.era}</div>
          </div>
          {#if picked === c.id}<span class="chip gold">выбрано</span>{/if}
        </div>
        <div class="stats">
          <div><Users size={13} /><span class="muted">Население</span><b>{formatNumber(c.population)}</b></div>
          <div><Landmark size={13} /><span class="muted">Доход</span><b>{formatNumber(c.gdp)}</b></div>
          <div><Coins size={13} /><span class="muted">Казна</span><b>{formatNumber(c.treasury)}</b></div>
        </div>
        <div class="res">
          <span class="tiny muted res-title"><Package size={12} /> Стартовый склад</span>
          <div class="res-chips">
            {#each c.resources as r (r.key)}
              <span class="chip tiny">{r.name} <b>{formatNumber(r.qty)}</b></span>
            {/each}
          </div>
        </div>
      </button>
    {/each}
  </div>

  <div class="bottom glass">
    <div class="muted small">
      {#if pickedCountry}Выбран народ: <b class="teal-text">{pickedCountry.name}</b>{:else}Кликните по карточке страны, чтобы выбрать её{/if}
    </div>
    <button class="btn primary launch" disabled={!picked || busy} on:click={start}><Play size={17} /> {busy ? 'Запускаем…' : 'Играть'}</button>
  </div>
</div>

<style>
  .page { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 28px 40px 20px; gap: 18px; }
  .page-head { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; }
  .kicker { font-size: 11px; font-weight: 800; letter-spacing: 0.16em; color: var(--primary-hi); margin-bottom: 6px; }
  h1 { font-size: 32px; font-weight: 700; }
  .page-head p { margin-top: 4px; font-size: 13.5px; }
  .rules-line { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; }
  .rules-line .chip :global(svg) { color: var(--accent); }
  .difficulty { padding: 10px 14px; flex-shrink: 0; display: flex; flex-direction: column; gap: 8px; }
  .diff-head { display: flex; align-items: baseline; gap: 10px; flex-wrap: wrap; }
  .diff-title { display: inline-flex; align-items: center; gap: 6px; font-family: var(--font-display); font-size: 13px; font-weight: 700; }
  .diff-title :global(svg) { color: var(--accent); }
  .diff-opts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .diff-btn { display: flex; align-items: flex-start; gap: 9px; text-align: left; padding: 9px 11px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); color: var(--text); cursor: pointer; transition: all 0.15s ease; min-width: 0; }
  .diff-btn:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.055); }
  .diff-btn.active { border-color: rgba(232, 178, 74, 0.72); background: var(--accent-soft); box-shadow: 0 0 0 1px rgba(232, 178, 74, 0.25); }
  .diff-btn > :global(svg) { color: var(--primary-hi); flex-shrink: 0; margin-top: 2px; }
  .diff-text { display: flex; flex-direction: column; gap: 3px; min-width: 0; }
  .diff-text b { font-size: 12.5px; display: inline-flex; align-items: center; gap: 5px; flex-wrap: wrap; }
  .diff-text .tiny { line-height: 1.35; }
  @media (max-width: 1100px) { .diff-opts { grid-template-columns: 1fr; } }
  .cards { flex: 1; overflow-y: auto; display: grid; grid-template-columns: repeat(auto-fill, minmax(330px, 1fr)); gap: 12px; padding: 4px 6px 10px 2px; align-content: start; }
  .card { text-align: left; padding: 14px 16px; cursor: pointer; color: var(--text); display: flex; flex-direction: column; gap: 10px; transition: transform 0.14s ease, border-color 0.16s ease, box-shadow 0.16s ease; }
  .card:hover { transform: translateY(-2px); border-color: var(--border-strong); }
  .card.selected { border-color: rgba(232, 178, 74, 0.75); box-shadow: 0 0 0 1px rgba(232, 178, 74, 0.35), 0 14px 34px rgba(232, 178, 74, 0.14); background: linear-gradient(160deg, rgba(46, 48, 46, 0.85), rgba(18, 26, 38, 0.78)); }
  .card-top { display: flex; align-items: center; gap: 11px; }
  .badge { width: 38px; height: 38px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-family: var(--font-display); font-weight: 700; font-size: 17px; color: #0b1220; flex-shrink: 0; box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35); }
  .name { font-family: var(--font-display); font-weight: 700; font-size: 16px; }
  .stats { display: flex; flex-wrap: wrap; gap: 6px 14px; font-size: 12px; }
  .stats > div { display: inline-flex; align-items: center; gap: 5px; }
  .stats :global(svg) { color: var(--muted-2); }
  .stats b { font-weight: 800; }
  .res-title { display: inline-flex; align-items: center; gap: 5px; margin-bottom: 5px; }
  .res-chips { display: flex; flex-wrap: wrap; gap: 4px; }
  .bottom { display: flex; align-items: center; justify-content: space-between; padding: 12px 18px; flex-shrink: 0; }
  .launch { min-width: 200px; height: 42px; font-size: 14.5px; }
</style>
