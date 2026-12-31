<script lang="ts">
  import { ArrowLeft, Save, Clock, Lightbulb, Gamepad2, Info, Globe2, Swords, Sparkles, ScrollText, FlaskConical, PauseCircle } from 'lucide-svelte';
  export let state: any;
  export let onback: () => void;
  export let onsave: (settings: any) => void;
  export let onlanguage: (lang: string) => void;
  export let embedded = false;

  let lang = state?.settings?.language === 'en' ? 'en' : 'ru';
  $: if (state?.settings?.language) lang = state.settings.language === 'en' ? 'en' : 'ru';
  function chooseLanguage(code: string) {
    lang = code;
    onlanguage(code);
  }

  let autosave = Number(state?.settings?.autosaveDays ?? 120);
  let tips = state?.settings?.showTips ?? true;
  let discord = state?.settings?.discordRpc ?? true;
  let autoResearch = state?.settings?.autoResearch ?? true;
  let autoPause = state?.settings?.autoPause ?? true;
  let aggression = state?.settings?.aggression || 'normal';
  let eventRate = Number(state?.settings?.eventRate ?? 100);
  let dilemmaRate = Number(state?.settings?.dilemmaRate ?? 100);
  let researchRate = Number(state?.settings?.researchRate ?? 100);
  let countryCount = Number(state?.settings?.countryCount ?? 22);

  const countryOptions = [
    { value: 6, label: '6 государств', hint: 'Компактный мирок: соседей мало, но каждый на виду' },
    { value: 10, label: '10 государств', hint: 'Просторно: больше племён и свободных земель' },
    { value: 14, label: '14 государств', hint: 'Золотая середина для неспешной партии' },
    { value: 18, label: '18 государств', hint: 'Почти как раньше, но с запасом места' },
    { value: 22, label: '22 государства', hint: 'Классика: как в прежних версиях' },
    { value: 26, label: '26 государств', hint: 'Многолюдно: соседей много, карта ещё больше' },
    { value: 30, label: '30 государств', hint: 'Большой мир: 30 держав делят просторы' },
  ];
  const autosaveOptions = [
    { value: 60, label: '60 дней', hint: 'Очень часто — для параноиков и больших империй' },
    { value: 120, label: '120 дней', hint: 'Рекомендуется: раз в четыре месяца' },
    { value: 300, label: '300 дней', hint: 'Редко — почти как ручные сохранения' },
    { value: 0, label: 'Выключено', hint: 'Только вручную через «Сохранить» или F5' },
  ];
  const aggressionOptions = [
    { value: 'peaceful', label: 'Мирные гуси', hint: 'Спокойная партия: соседи не нападают на игрока первыми, а ИИ медлит и ошибается' },
    { value: 'normal', label: 'Обычные нравы', hint: 'Середнячок: ИИ иногда ошибается и не спешит с захватами; напасть могут после 60-го дня' },
    { value: 'aggressive', label: 'Воинственные', hint: 'Умный и собранный ИИ: быстро занимает племена, раньше берёт вехи эпох, войны без пощады' },
    { value: 'ruthless', label: 'Бешеные гуси', hint: 'Всё то же, но ещё быстрее и злее: ошибок не прощает, чаты выходят во двор постоянно' },
  ];
  const eventOptions = [
    { value: 50, label: 'Редко', hint: 'Вдвое реже обычного: тишь, гладь и гуси' },
    { value: 100, label: 'Обычно', hint: 'Как задумано: события и кризисы идут своим чередом' },
    { value: 150, label: 'Часто', hint: 'В полтора раза чаще: скучать не придётся' },
    { value: 250, label: 'Каждый день', hint: 'Праздник абсурда: события и кризисы сыплются как из рога изобилия' },
  ];
  const dilemmaOptions = [
    { value: 50, label: 'Редко', hint: 'Судьбоносные решения вдвое реже' },
    { value: 100, label: 'Обычно', hint: 'Как задумано' },
    { value: 150, label: 'Часто', hint: 'В полтора раза чаще: придётся думать быстрее' },
    { value: 250, label: 'Хоть каждый день', hint: 'Совет мудрецов не успевает вытирать пот' },
  ];
  const researchOptions = [
    { value: 75, label: 'Медленно', hint: 'Наука идёт на четверть медленнее: эпохи не торопятся' },
    { value: 100, label: 'Обычно', hint: 'Как задумано' },
    { value: 150, label: 'Быстро', hint: 'В полтора раза быстрее: изобретения не залёживаются' },
    { value: 200, label: 'Безумные изобретатели', hint: 'Вдвое быстрее: прогресс не остановить даже гусём' },
  ];

  function save() {
    onsave({
      autosaveDays: autosave,
      showTips: tips,
      discordRpc: discord,
      aggression,
      eventRate,
      dilemmaRate,
      researchRate,
      autoResearch,
      autoPause,
      countryCount,
    });
  }
</script>

<div class="page" class:embedded>
  <div class="page-head">
    <div>
      <div class="kicker">НАСТРОЙКИ</div>
      <h1>Настройки игры</h1>
      <p class="muted">
        {#if embedded}
          Нравы мира и автовыбор науки применяются к текущей партии сразу после сохранения; число государств — при создании нового мира; автосохранение и интерфейс — ко всей игре.
        {:else}
          Нравы мира и автовыбор науки применяются к текущим и новым партиям, число государств — к новым мирам, а автосохранение и интерфейс — ко всей игре. Всё сохраняется между запусками.
        {/if}
      </p>
    </div>
    <button class="btn" on:click={onback}><ArrowLeft size={16} /> Назад</button>
  </div>

  <div class="settings">
    <div class="glass section">
      <div class="panel-title"><Globe2 size={14} /> Язык игры</div>
      <p class="tiny muted section-note">Язык интерфейса и текстов игры. Переключается сразу и запоминается между запусками — движок и сохранения остаются прежними.</p>
      <div class="opts">
        <button class="opt" class:active={lang === 'ru'} on:click={() => chooseLanguage('ru')}>
          <b>Русский</b><span class="tiny muted">Оригинальный язык игры</span>
        </button>
        <button class="opt" class:active={lang === 'en'} on:click={() => chooseLanguage('en')}>
          <b>English</b><span class="tiny muted">English interface and texts</span>
        </button>
      </div>
    </div>

    <div class="glass section">
      <div class="panel-title"><Globe2 size={14} /> Мир и карта</div>
      <p class="tiny muted section-note">Сколько государств будет в новом мире. Карта растёт вместе с числом стран: чем меньше государств, тем просторнее и тем больше места для племён и экспансии. Выбор применяется при создании нового мира — «Начать игру» или «Другой мир».</p>
      <div class="subhead"><Globe2 size={14} /> Число государств</div>
      <div class="opts">
        {#each countryOptions as o (o.value)}
          <button class="opt" class:active={countryCount === o.value} on:click={() => (countryCount = o.value)}>
            <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
          </button>
        {/each}
      </div>
    </div>

    <div class="glass section">
      <div class="panel-title"><Globe2 size={14} /> Нравы мира</div>
      <p class="tiny muted section-note">Какой характер у мира: насколько злы и сообразительны соседи, как часто случаются события и дилеммы и как быстро идёт наука. На спокойных нравах ИИ медлит и ошибается, на воинственных — играет собранно и не прощает ошибок.</p>

      <div class="subblock">
        <div class="subhead"><Swords size={14} /> Агрессивность ИИ</div>
        <div class="opts">
          {#each aggressionOptions as o (o.value)}
            <button class="opt" class:active={aggression === o.value} on:click={() => (aggression = o.value)}>
              <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
            </button>
          {/each}
        </div>
      </div>

      <div class="subblock">
        <div class="subhead"><Sparkles size={14} /> Частота событий и кризисов</div>
        <div class="opts">
          {#each eventOptions as o (o.value)}
            <button class="opt" class:active={eventRate === o.value} on:click={() => (eventRate = o.value)}>
              <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
            </button>
          {/each}
        </div>
      </div>

      <div class="subblock">
        <div class="subhead"><ScrollText size={14} /> Частота дилемм</div>
        <div class="opts">
          {#each dilemmaOptions as o (o.value)}
            <button class="opt" class:active={dilemmaRate === o.value} on:click={() => (dilemmaRate = o.value)}>
              <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
            </button>
          {/each}
        </div>
      </div>

      <div class="subblock last">
        <div class="subhead"><FlaskConical size={14} /> Скорость науки</div>
        <div class="opts">
          {#each researchOptions as o (o.value)}
            <button class="opt" class:active={researchRate === o.value} on:click={() => (researchRate = o.value)}>
              <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
            </button>
          {/each}
        </div>
      </div>
    </div>

    <div class="glass section">
      <div class="panel-title"><Clock size={14} /> Автосохранение и интерфейс</div>
      <div class="subhead"><Clock size={14} /> Автосохранение</div>
      <div class="opts">
        {#each autosaveOptions as o (o.value)}
          <button class="opt" class:active={autosave === o.value} on:click={() => (autosave = o.value)}>
            <b>{o.label}</b><span class="tiny muted">{o.hint}</span>
          </button>
        {/each}
      </div>

      <div class="toggles">
        <button class="toggle-row" on:click={() => (autoResearch = !autoResearch)}>
          <div>
            <b><FlaskConical size={14} /> Гусиный советник выбирает науку</b>
            <div class="tiny muted">Пока вы не выбрали тему, советник сам исследует доступные технологии; первую веху можно выбрать вручную в «Науке» (3)</div>
          </div>
          <span class="switch" class:on={autoResearch}><i /></span>
        </button>

        <button class="toggle-row" on:click={() => (autoPause = !autoPause)}>
          <div>
            <b><PauseCircle size={14} /> Авто-пауза при угрозе</b>
            <div class="tiny muted">Игра сама встанет на паузу, когда начнётся бой или новая война, полки останутся без снабжения, в городе вспыхнет бунт или восстание, начнётся Смутное время</div>
          </div>
          <span class="switch" class:on={autoPause}><i /></span>
        </button>

        <button class="toggle-row" on:click={() => (tips = !tips)}>
          <div>
            <b><Lightbulb size={14} /> Совет при старте партии</b>
            <div class="tiny muted">Показывать приветственное окно с первыми шагами и советами</div>
          </div>
          <span class="switch" class:on={tips}><i /></span>
        </button>

        <button class="toggle-row" on:click={() => (discord = !discord)}>
          <div>
            <b><Gamepad2 size={14} /> Discord Rich Presence</b>
            <div class="tiny muted">Статус «Играет в Unserious EcoSim» в Discord, когда он запущен. Бот не нужен.</div>
          </div>
          <span class="switch" class:on={discord}><i /></span>
        </button>
      </div>
    </div>

    <div class="glass section">
      <div class="panel-title"><Info size={14} /> О сборке</div>
      <div class="small muted">Wails 2 · WebView2 · Go-движок Unserious EcoSim · сейвы формата 34.0 (33.0, 32.0, 31.0, 30.0, 29.0, 28.0, 27.0, 26.0, 25.0, 24.0, 23.0, 22.0, 21.0, 20.0, 19.0, 18.0, 17.0, 16.0, 15.0, 14.0, 13.0 и 12.0 мигрируют) · версия v0.39.0 «Всё под контролем»</div>
    </div>

    <div class="row actions">
      <button class="btn primary" on:click={save}><Save size={16} /> Сохранить настройки</button>
      <button class="btn" on:click={onback}><ArrowLeft size={16} /> Назад</button>
    </div>
  </div>
</div>

<style>
  .page { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 28px 40px 24px; gap: 18px; }
  .page.embedded { padding: 20px 26px 18px; gap: 12px; }
  .page.embedded h1 { font-size: 27px; }
  .page-head { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; flex-shrink: 0; }
  .kicker { font-size: 11px; font-weight: 800; letter-spacing: 0.16em; color: var(--primary-hi); margin-bottom: 6px; }
  h1 { font-size: 32px; font-weight: 700; }
  .page-head p { margin-top: 4px; max-width: 700px; }
  .settings { width: 860px; max-width: 100%; align-self: center; display: flex; flex-direction: column; gap: 14px; overflow-y: auto; padding-right: 4px; min-height: 0; }
  .section { padding: 16px 18px; }
  .section-note { margin-bottom: 12px; line-height: 1.5; }
  .subblock { margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--border); }
  .subblock.last { margin-bottom: 2px; }
  .subhead { display: flex; align-items: center; gap: 6px; font-size: 12.5px; font-weight: 800; color: var(--text); margin-bottom: 8px; }
  .subhead :global(svg) { color: var(--primary-hi); flex-shrink: 0; }
  .opts { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
  .opt { display: flex; flex-direction: column; align-items: flex-start; gap: 3px; text-align: left; padding: 11px 13px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); cursor: pointer; color: var(--text); transition: all 0.15s ease; }
  .opt:hover { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.06); }
  .opt.active { border-color: rgba(232, 178, 74, 0.7); background: var(--accent-soft); box-shadow: 0 0 0 1px rgba(232, 178, 74, 0.25); }
  .toggles { margin-top: 14px; padding-top: 12px; border-top: 1px solid var(--border); display: flex; flex-direction: column; gap: 12px; }
  .toggle-row { width: 100%; display: flex; align-items: center; justify-content: space-between; gap: 14px; background: transparent; border: none; cursor: pointer; color: var(--text); text-align: left; padding: 0; }
  .toggle-row b { display: inline-flex; align-items: center; gap: 6px; }
  .toggle-row b :global(svg) { color: var(--accent); }
  .switch { width: 44px; height: 24px; border-radius: 99px; background: rgba(255, 255, 255, 0.12); position: relative; transition: background 0.18s ease; flex-shrink: 0; }
  .switch i { position: absolute; top: 3px; left: 3px; width: 18px; height: 18px; border-radius: 50%; background: #dfe8f2; transition: transform 0.18s ease; }
  .switch.on { background: linear-gradient(90deg, #2f9e92, #4ccbbd); }
  .switch.on i { transform: translateX(20px); background: #06201d; }
  .actions { padding-bottom: 8px; flex-shrink: 0; }
</style>
