<script lang="ts">
  export let color = '#db7c53';
  export let archetype = '';
  export let name = '';
  export let id = '';
  export let size = 36;
  export let radius = 7;
  export let title = '';

  function normHex(input: string): string {
    let h = (input || '').trim();
    if (!h.startsWith('#')) h = '#' + h;
    if (h.length === 4) h = '#' + h[1] + h[1] + h[2] + h[2] + h[3] + h[3];
    return /^#[0-9a-fA-F]{6}$/.test(h) ? h : '#db7c53';
  }
  function toRgb(hex: string): [number, number, number] {
    const h = normHex(hex).slice(1);
    return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)];
  }
  function toHex(r: number, g: number, b: number): string {
    const c = (v: number) => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, '0');
    return '#' + c(r) + c(g) + c(b);
  }
  function mix(hex: string, target: string, amount: number): string {
    const a = toRgb(hex), b = toRgb(target);
    return toHex(a[0] + (b[0] - a[0]) * amount, a[1] + (b[1] - a[1]) * amount, a[2] + (b[2] - a[2]) * amount);
  }
  function hashStr(s: string): number {
    let h = 2166136261;
    for (let i = 0; i < s.length; i++) {
      h ^= s.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return h >>> 0;
  }

  $: base = normHex(color);
  $: seed = hashStr(`${id}|${name}|${archetype}|${base}`);
  $: variant = seed % 6;
  $: light = mix(base, '#fff4d6', 0.58);
  $: dark = mix(base, '#0b1320', 0.5);
  $: gold = '#f2c55c';
  $: emblem = emblemFor(archetype, seed);
  $: width = Math.round(size * 1.5);
  $: rx = Math.max(2, Math.round(radius));

  function emblemFor(arch: string, s: number): string {
    const a = (arch || '').toLowerCase();
    if (a.includes('земледел')) return 'wheat';
    if (a.includes('рудокоп')) return 'pick';
    if (a.includes('лесоруб')) return 'tree';
    if (a.includes('торгов')) return 'coin';
    if (a.includes('кочевник')) return 'sun';
    if (a.includes('мореход')) return 'anchor';
    if (a.includes('мастер')) return 'anvil';
    const all = ['wheat', 'pick', 'tree', 'coin', 'sun', 'anchor', 'anvil', 'star'];
    return all[s % all.length];
  }
</script>

<svg viewBox="0 0 60 40" width={width} height={size} class="country-flag" role="img" aria-label={title || name || 'Флаг страны'}>
  {#if title}<title>{title}</title>{/if}
  <rect x="0" y="0" width="60" height="40" rx={rx} fill={base} />
  {#if variant === 0}
    <rect x="0" y="25" width="60" height="15" rx={rx} fill={light} />
    <rect x="0" y="23.2" width="60" height="2.2" fill={gold} />
    <rect x="0" y="0" width="60" height="15" rx={rx} fill={base} />
  {:else if variant === 1}
    <rect x="0" y="0" width="21" height="40" rx={rx} fill={light} />
    <rect x="19.5" y="0" width="2.6" height="40" fill={gold} />
    <rect x="22" y="0" width="38" height="40" rx={rx} fill={base} />
    <rect x="22" y="0" width="8" height="40" fill={base} />
  {:else if variant === 2}
    <polygon points="0,40 0,26 40,0 54,0 54,6 12,40" fill={light} />
    <polygon points="0,31 0,26 40,0 46,0" fill={gold} />
    <polygon points="0,40 0,35 48,2 54,2 54,8 8,40" fill={base} opacity="0" />
  {:else if variant === 3}
    <rect x="22" y="0" width="16" height="40" fill={light} />
    <rect x="0" y="15" width="60" height="10" fill={light} />
    <rect x="27.5" y="0" width="5" height="40" fill={gold} />
    <rect x="0" y="17.5" width="60" height="5" fill={gold} />
  {:else if variant === 4}
    <rect x="0" y="0" width="60" height="11" fill={light} />
    <rect x="0" y="29" width="60" height="11" fill={dark} />
    <rect x="0" y="11" width="60" height="2" fill={gold} />
    <rect x="0" y="27" width="60" height="2" fill={gold} />
  {:else}
    <polygon points="30,0 60,20 30,40 0,20" fill={light} />
    <polygon points="30,5.5 51.5,20 30,34.5 8.5,20" fill="none" stroke={gold} stroke-width="1.8" />
    <polygon points="30,10 42,20 30,30 18,20" fill={base} opacity="0.75" />
  {/if}

  <!-- Золотая кайма и гербовая медаль -->
  <rect x="0.7" y="0.7" width="58.6" height="38.6" rx={Math.max(1.5, rx - 0.7)} fill="none" stroke={gold} stroke-width="1.4" opacity="0.8" />
  <circle cx="30" cy="20" r="10.3" fill="#101b2d" opacity="0.94" />
  <circle cx="30" cy="20" r="10.3" fill="none" stroke={gold} stroke-width="1.5" />

  <g transform="translate(30 20)">
    {#if emblem === 'wheat'}
      <path d="M0 8 V-7" stroke="#f8d77c" stroke-width="1.7" stroke-linecap="round" />
      <ellipse cx="-3.4" cy="-1.5" rx="2.3" ry="1.4" transform="rotate(-35 -3.4 -1.5)" fill="#fff4d6" />
      <ellipse cx="3.4" cy="-1.5" rx="2.3" ry="1.4" transform="rotate(35 3.4 -1.5)" fill="#fff4d6" />
      <ellipse cx="-3.1" cy="-4.8" rx="2.2" ry="1.35" transform="rotate(-35 -3.1 -4.8)" fill="#fff4d6" />
      <ellipse cx="3.1" cy="-4.8" rx="2.2" ry="1.35" transform="rotate(35 3.1 -4.8)" fill="#fff4d6" />
      <ellipse cx="0" cy="-7.2" rx="1.6" ry="2.4" fill="#fff4d6" />
    {:else if emblem === 'pick'}
      <path d="M-6 7 L6 -7 M6 7 L-6 -7" stroke="#f8d77c" stroke-width="2.1" stroke-linecap="round" />
      <path d="M2 -8 Q6 -7 8 -3 M-2 -8 Q-6 -7 -8 -3" stroke="#fff4d6" stroke-width="1.8" fill="none" stroke-linecap="round" />
    {:else if emblem === 'tree'}
      <polygon points="0,-8 -6,0 6,0" fill="#fff4d6" />
      <polygon points="0,-3.5 -7,5 7,5" fill="#fff4d6" />
      <rect x="-1.4" y="5" width="2.8" height="3.4" fill="#f8d77c" />
    {:else if emblem === 'coin'}
      <circle cx="0" cy="0" r="7" fill="#f8d77c" />
      <polygon points="0,-4.2 4.2,0 0,4.2 -4.2,0" fill="#101b2d" />
      <circle cx="0" cy="0" r="1.3" fill="#fff4d6" />
    {:else if emblem === 'sun'}
      <circle cx="0" cy="0" r="3.8" fill="#fff4d6" />
      <g stroke="#f8d77c" stroke-width="1.7" stroke-linecap="round">
        <path d="M0 -7.2 V-5.2 M0 7.2 V5.2 M-7.2 0 H-5.2 M7.2 0 H5.2" />
        <path d="M-5.1 -5.1 L-3.7 -3.7 M5.1 5.1 L3.7 3.7 M5.1 -5.1 L3.7 -3.7 M-5.1 5.1 L-3.7 3.7" />
      </g>
    {:else if emblem === 'anchor'}
      <circle cx="0" cy="-6.2" r="2" fill="none" stroke="#f8d77c" stroke-width="1.7" />
      <path d="M0 -4.2 V7 M-4.2 -1.5 H4.2 M-5.4 2.5 Q-4.5 7 0 7 Q4.5 7 5.4 2.5" stroke="#fff4d6" stroke-width="1.8" fill="none" stroke-linecap="round" />
    {:else if emblem === 'anvil'}
      <path d="M-6 -3.5 H5.5 Q5 0 2.5 0.8 H2.5 V2.5 H5 V4.5 H-5 V2.5 H-2.5 V0.8 H-3.8 Q-6 0 -6 -3.5 Z" fill="#fff4d6" />
      <path d="M5 -8 L8 -5 M4.5 -6.5 L7 -7.5" stroke="#f8d77c" stroke-width="1.7" stroke-linecap="round" />
    {:else}
      <polygon points="0,-7.5 2.2,-2.3 7.6,-2.3 3.2,1 4.8,6.4 0,3.4 -4.8,6.4 -3.2,1 -7.6,-2.3 -2.2,-2.3" fill="#f8d77c" />
    {/if}
  </g>
</svg>

<style>
  .country-flag { display: block; flex-shrink: 0; border-radius: 7px; overflow: hidden; box-shadow: 0 0 0 1.5px rgba(255, 255, 255, 0.14), 0 4px 12px rgba(0, 0, 0, 0.32); }
</style>
