<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { Play, FolderOpen, Settings, CircleHelp, Power, Sparkles, Globe2, Swords, FlaskConical, Crown } from 'lucide-svelte';
  export let state: any;
  export let onnew: () => void;
  export let ongod: () => void;
  export let onload: () => void;
  export let onsettings: () => void;
  export let onhelp: () => void;
  export let onlanguage: (lang: string) => void;
  export let onquit: () => void;

  let curLang = 'ru';
  $: curLang = state?.settings?.language === 'en' ? 'en' : 'ru';

  const features = [
    { icon: Globe2, text: '', countries: true },
    { icon: FlaskConical, text: '437 технологий, 50 мутаций и 24 безумных изобретения' },
    { icon: Swords, text: 'Придворные, шпионы, экспедиции, 22 чуда, 52 закона и «Мировая на троих»' },
    { icon: Sparkles, text: 'Гусиный советник, три сложности с разным ИИ и автовыбор науки для первых партий' },
    { icon: Sparkles, text: 'Племена и союзы: поручения, клятвы, Великие племена и набеги (F4)' },
    { icon: Crown, text: 'Режим бога 2.0 «Пантеон»: 7 божеств, соперник-бог, избранный народ, сценарии, 17 сил, молитвы, ропот и 18 заслуг' },
    { icon: Sparkles, text: 'Крест, замок и чума: Средневековье — путь короны, твердыни, турниры, ярмарки и Чёрная смерть (F6)' },
    { icon: Sparkles, text: 'Порох и типографии: Новое время — институты, займы, экспедиции и ересь (F7)' },
    { icon: Sparkles, text: 'Знамения небес: нейтральный бог с нейросетью — меняет настроение и шлёт знамения и вам, и ИИ: благословения, кары и мировые события' },
    { icon: Sparkles, text: 'Пар и сталь: Индустриальная эра — стадии, путь развития, 8 предприятий, железные дороги и рабочее движение (F9)' },
    { icon: Sparkles, text: 'Век тревог: экономический цикл, тревожность, трудовые споры, санитария, движения и пакты (T)' },
    { icon: Sparkles, text: 'Города и власть: верность городов, бунты, восстания, свержение власти и Смутное время (F8)' },
    { icon: Sparkles, text: 'Мировая арена: великие державы и гегемон, сферы влияния, кризисы, мировые войны и мирные конференции (M)' },
  ];

  // Оставляем на главном экране только те нижние плашки, которые целиком
  // помещаются над нижней подписью при текущей высоте окна.
  let visibleFeatures = features.length;
  let wrapEl: HTMLDivElement;
  let heroEl: HTMLDivElement;
  let fitSeq = 0;

  async function fits(seq: number): Promise<boolean> {
    await tick();
    if (seq !== fitSeq || !wrapEl || !heroEl) return true;
    const wrapRect = wrapEl.getBoundingClientRect();
    const heroRect = heroEl.getBoundingClientRect();
    const topPad = 8;
    const footerReserve = 38;
    return heroRect.top >= wrapRect.top + topPad && heroRect.bottom <= wrapRect.bottom - footerReserve;
  }

  async function fitFeatures() {
    if (!wrapEl || !heroEl) return;
    const seq = ++fitSeq;
    let count = features.length;
    while (count > 0) {
      if (seq !== fitSeq) return;
      visibleFeatures = count;
      if (await fits(seq)) return;
      count--;
    }
    if (seq === fitSeq) {
      visibleFeatures = 0;
      await tick();
    }
  }

  onMount(() => {
    fitFeatures();
    const onResize = () => { fitFeatures(); };
    window.addEventListener('resize', onResize);
    // После подгрузки шрифтов заголовок может стать выше — пересчитываем.
    document.fonts?.ready.then(() => fitFeatures()).catch(() => {});
    return () => window.removeEventListener('resize', onResize);
  });
</script>

<div class="start-wrap" bind:this={wrapEl}>
  <div class="lang-switch" role="group" aria-label="Язык / Language">
    <button class:active={curLang === 'ru'} title="Русский" on:click={() => onlanguage('ru')}>RU</button>
    <button class:active={curLang === 'en'} title="English" on:click={() => onlanguage('en')}>EN</button>
  </div>
  <div class="hero" bind:this={heroEl}>
    <img class="hero-icon" src="/app-icon.png" alt="Unserious EcoSim" />
    <div class="kicker"><Sparkles size={14} /> СЕРЬЁЗНАЯ ЭКОНОМИКА · НЕСЕРЬЁЗНЫЕ ГУСИ</div>
    <h1 class="title">UNSERIOUS <span class="grad">ECOSIM</span></h1>
    <p class="subtitle">Веди страну сквозь эпохи: ресурсы, стройка, безумные изобретения,<br />праздники, великие чудеса, гуси и большая политика.</p>
    <div class="menu">
      <button class="menu-btn primary" on:click={onnew}><Play size={19} /> Начать игру</button>
      <button class="menu-btn god-btn" on:click={ongod}><Crown size={18} /> Режим бога</button>
      <button class="menu-btn" on:click={onload}><FolderOpen size={18} /> Загрузить игру</button>
      <button class="menu-btn" on:click={onsettings}><Settings size={18} /> Настройки</button>
      <button class="menu-btn" on:click={onhelp}><CircleHelp size={18} /> Справка</button>
      <button class="menu-btn quiet" on:click={onquit}><Power size={18} /> Выход</button>
    </div>
    {#if visibleFeatures > 0}
      <div class="features">
        {#each features.slice(0, visibleFeatures) as f}
          <div class="feat"><svelte:component this={f.icon} size={16} /><span>{f.countries ? `Стран в мире: ${state?.settings?.countryCount ?? 22} на гекс-карте (настраивается)` : f.text}</span></div>
        {/each}
      </div>
    {/if}
  </div>
  <div class="decor" aria-hidden="true">
    <svg viewBox="0 0 400 400" class="hex-decor h1"><polygon points="200,20 355,110 355,290 200,380 45,290 45,110" /></svg>
    <svg viewBox="0 0 400 400" class="hex-decor h2"><polygon points="200,20 355,110 355,290 200,380 45,290 45,110" /></svg>
    <svg viewBox="0 0 400 400" class="hex-decor h3"><polygon points="200,20 355,110 355,290 200,380 45,290 45,110" /></svg>
  </div>
  <div class="footer">{state?.footer || 'v0.39.0 · Всё под контролем'} · <span class="muted">seed {state?.seed ?? 0}</span></div>
</div>

<style>
  .start-wrap { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; overflow: hidden; }
  .hero { display: flex; flex-direction: column; align-items: center; text-align: center; animation: popIn 0.4s ease; }
  .hero-icon { width: 96px; height: 96px; border-radius: 22px; margin-bottom: 12px; box-shadow: 0 14px 40px rgba(0, 0, 0, 0.5), 0 0 0 1px rgba(242, 197, 92, 0.22); }
  .kicker { display: inline-flex; align-items: center; gap: 7px; font-size: 12px; font-weight: 800; letter-spacing: 0.16em; color: var(--primary-hi); margin-bottom: 14px; }
  .title { font-size: clamp(44px, 5.2vw, 74px); line-height: 1.02; font-weight: 700; letter-spacing: -0.02em; text-shadow: 0 10px 40px rgba(0, 0, 0, 0.5); }
  .grad { background: linear-gradient(100deg, #f6cd72 0%, #e8b24a 35%, #4ccbbd 100%); -webkit-background-clip: text; background-clip: text; color: transparent; }
  .subtitle { margin-top: 14px; color: var(--muted); font-size: 15px; line-height: 1.5; }
  .menu { display: flex; flex-direction: column; gap: 8px; width: 330px; margin-top: 22px; }
  .menu-btn {
    display: flex; align-items: center; justify-content: center; gap: 10px; width: 100%; height: 46px;
    border-radius: 13px; border: 1px solid var(--border-strong); cursor: pointer; font-weight: 800; font-size: 15px;
    background: linear-gradient(180deg, rgba(43, 61, 86, 0.9), rgba(24, 36, 54, 0.9)); color: var(--text);
    transition: transform 0.14s ease, filter 0.15s ease, box-shadow 0.2s ease, border-color 0.2s ease;
    box-shadow: 0 8px 22px rgba(0, 0, 0, 0.25);
  }
  .menu-btn:hover { transform: translateY(-2px); filter: brightness(1.14); border-color: rgba(190, 215, 245, 0.5); }
  .menu-btn.primary {
    background: linear-gradient(95deg, #4ccbbd, #2fa093); color: #052320; border-color: rgba(140, 240, 226, 0.55);
    box-shadow: 0 10px 30px rgba(63, 182, 168, 0.35);
  }
  .menu-btn.quiet { background: transparent; box-shadow: none; border-color: var(--border); color: var(--muted); }
  .menu-btn.god-btn { background: linear-gradient(95deg, rgba(232, 178, 74, 0.22), rgba(122, 86, 200, 0.22)); border-color: rgba(232, 178, 74, 0.55); color: #ffe9b8; }
  .menu-btn.god-btn:hover { border-color: rgba(246, 205, 114, 0.85); box-shadow: 0 10px 28px rgba(232, 178, 74, 0.18); }
  .features { display: flex; gap: 8px; margin-top: 20px; flex-wrap: wrap; justify-content: center; max-width: 1240px; }
  .feat { display: inline-flex; align-items: center; gap: 6px; padding: 6px 12px; border-radius: 99px; background: rgba(255, 255, 255, 0.04); border: 1px solid var(--border); color: var(--muted); font-size: 12px; font-weight: 600; }
  .feat :global(svg) { color: var(--accent); }
  .decor { position: absolute; inset: 0; pointer-events: none; z-index: -1; }
  .hex-decor { position: absolute; fill: rgba(255, 255, 255, 0.015); stroke: rgba(120, 180, 200, 0.1); stroke-width: 2; }
  .h1 { width: 560px; left: -150px; top: -140px; animation: float1 14s ease-in-out infinite; }
  .h2 { width: 430px; right: -120px; bottom: -130px; stroke: rgba(232, 178, 74, 0.14); animation: float1 18s ease-in-out infinite reverse; }
  .h3 { width: 240px; right: 14%; top: 12%; stroke: rgba(63, 182, 168, 0.13); animation: float1 11s ease-in-out infinite; }
  @keyframes float1 { 0%, 100% { transform: translateY(0) rotate(0deg); } 50% { transform: translateY(-14px) rotate(2deg); } }
  .footer { position: absolute; bottom: 12px; font-size: 11.5px; color: var(--muted-2); letter-spacing: 0.02em; }
  .lang-switch { position: absolute; top: 14px; right: 18px; z-index: 5; display: flex; gap: 3px; padding: 4px; border-radius: 999px; background: rgba(10, 18, 30, 0.55); border: 1px solid var(--border); backdrop-filter: blur(8px); }
  .lang-switch button { border: none; background: transparent; color: var(--muted); font-size: 11.5px; font-weight: 800; letter-spacing: 0.06em; padding: 5px 11px; border-radius: 999px; cursor: pointer; transition: all 0.15s ease; }
  .lang-switch button:hover { color: var(--text); }
  .lang-switch button.active { background: linear-gradient(95deg, #4ccbbd, #2fa093); color: #052320; box-shadow: 0 2px 10px rgba(63, 182, 168, 0.35); }
</style>
