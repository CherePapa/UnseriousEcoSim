<script lang="ts">
  import { createEventDispatcher } from 'svelte';
  import { formatCompact, mixHex, heatColor, contrastText, TERRAIN_TITLE, formatNumber } from './api';

  export let world: any;
  export let state: any;
  export let mode = 'Страны';
  // 0.38: координаты аватара в режиме бога (маркер гуся с нимбом).
  export let avatarQ = -9999;
  export let avatarR = -9999;

  const dispatch = createEventDispatcher();

  // ---------- Геометрия 2.5D-карты ----------
  const SQRT3 = Math.sqrt(3);
  const HEX_V: [number, number][] = [];
  for (let i = 0; i < 6; i++) {
    const a = (Math.PI / 3) * i + Math.PI / 6;
    HEX_V.push([Math.cos(a), Math.sin(a)]);
  }
  // Соседи по стороне i (сторона между вершинами i и i+1).
  const NEIGHBORS: [number, number][] = [
    [0, 1], [-1, 1], [-1, 0], [0, -1], [1, -1], [1, 0],
  ];
  const ISO_YAW = (30 * Math.PI) / 180;
  const COS_Y = Math.cos(ISO_YAW);
  const SIN_Y = Math.sin(ISO_YAW);
  const ISO_SIN_P = 0.78;
  const ELEV_K = 1.08;
  const BOTTOM_ELEV = -1.05;

  type ViewMode = 'iso' | 'top';
  let viewMode: ViewMode = 'iso';
  try {
    const saved = localStorage.getItem('ecosim-map-view');
    if (saved === 'top' || saved === 'iso') viewMode = saved;
  } catch (e) {
    /* localStorage недоступен */
  }
  $: isoMode = viewMode === 'iso';
  function setViewMode(m: ViewMode) {
    viewMode = m;
    pendingFocus = true;
    try {
      localStorage.setItem('ecosim-map-view', m);
    } catch (e) {
      /* ignore */
    }
  }

  let width = 900;
  let height = 640;
  // 0.22: гексы по умолчанию примерно вдвое крупнее прежних (карта сразу
  // приближена в 2.5× к обзорному виду и центрируется на столице игрока),
  // а колесо мыши и кнопки масштаба позволяют приблизить или отдалить карту.
  const DEFAULT_ZOOM = 2.5;
  let zoom = DEFAULT_ZOOM;
  let panX = 0;
  let panY = 0;
  let pendingFocus = true;
  let dragging = false;
  let dragMoved = false;
  let downX = 0;
  let downY = 0;
  let panStartX = 0;
  let panStartY = 0;
  let hoverTile: any = null;
  let hoverX = 0;
  let hoverY = 0;
  let lastWorld: any = null;

  $: if (world && world !== lastWorld) {
    lastWorld = world;
    hoverTile = null;
    zoom = DEFAULT_ZOOM;
    panX = 0;
    panY = 0;
    pendingFocus = true;
  }

  const TERRAIN_COLORS: Record<string, string> = {
    sea: '#173650',
    plains: '#586b4d',
    pasture: '#66724f',
    forest: '#36513f',
    hills: '#746a58',
    mountains: '#6d737c',
  };

  function axialGround(q: number, r: number): [number, number] {
    return [SQRT3 * (q + r / 2), 1.5 * r];
  }

  function terrainElevation(t: any): number {
    switch (t.terrain) {
      case 'sea':
        return -0.5;
      case 'plains':
        return 0.04;
      case 'pasture':
        return 0.07;
      case 'forest':
        return 0.15;
      case 'hills':
        return 0.4;
      case 'mountains':
        return 0.82;
      default:
        return 0.05;
    }
  }

  // Перевод наземных координат (в единицах размера гекса) в экранные единицы.
  function projectUnit(gx: number, gy: number, elev: number, iso: boolean): { x: number; y: number } {
    if (!iso) return { x: gx, y: gy };
    const rx = gx * COS_Y - gy * SIN_Y;
    const rz = gx * SIN_Y + gy * COS_Y;
    return { x: rx, y: rz * ISO_SIN_P - elev * ELEV_K };
  }

  function computeBounds(tiles: any[], iso: boolean): { minX: number; maxX: number; minY: number; maxY: number } {
    let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
    for (const t of tiles) {
      const [gx, gy] = axialGround(t.q, t.r);
      const elev = iso ? terrainElevation(t) : 0;
      const low = iso ? BOTTOM_ELEV : 0;
      for (let i = 0; i < 6; i++) {
        const px = gx + HEX_V[i][0];
        const py = gy + HEX_V[i][1];
        const top = projectUnit(px, py, elev, iso);
        const bot = projectUnit(px, py, low, iso);
        for (const p of [top, bot]) {
          if (p.x < minX) minX = p.x;
          if (p.x > maxX) maxX = p.x;
          if (p.y < minY) minY = p.y;
          if (p.y > maxY) maxY = p.y;
        }
      }
    }
    if (!isFinite(minX)) return { minX: -1, maxX: 1, minY: -1, maxY: 1 };
    minX -= iso ? 0.6 : 0.35;
    maxX += iso ? 0.6 : 0.35;
    minY -= iso ? 1.55 : 0.35;
    maxY += iso ? 0.55 : 0.35;
    return { minX, maxX, minY, maxY };
  }

  function computeBaseSize(b: { minX: number; maxX: number; minY: number; maxY: number }, w: number, h: number): number {
    const bw = Math.max(0.001, b.maxX - b.minX);
    const bh = Math.max(0.001, b.maxY - b.minY);
    return Math.max(4.2, Math.min((w - 22) / bw, (h - 22) / bh));
  }

  function axialRound(qf: number, rf: number): [number, number] {
    const xf = qf;
    const zf = rf;
    const yf = -xf - zf;
    let rx = Math.round(xf);
    let ry = Math.round(yf);
    let rz = Math.round(zf);
    const dx = Math.abs(rx - xf);
    const dy = Math.abs(ry - yf);
    const dz = Math.abs(rz - zf);
    if (dx > dy && dx > dz) rx = -ry - rz;
    else if (dy > dz) ry = -rx - rz;
    else rz = -rx - ry;
    return [rx, rz];
  }

  function shade(hex: string, k: number): string {
    const v = Math.max(0, Math.min(1, k));
    return mixHex(hex, k >= 1 ? '#ffffff' : '#000000', Math.abs(1 - v) * 0.5);
  }

  function tileFill(t: any, m: string, playerId: string, piety?: Map<string, number>): string {
    const terrain = TERRAIN_COLORS[t.terrain] || '#596673';
    // 0.23: режим карты «Вера» для симулятора бога — чем выше благочестие
    // страны, тем ярче золотое сияние её земель.
    if (m === 'Вера') {
      if (t.terrain === 'sea') return t.variant % 2 ? '#122b40' : '#10263a';
      if (t.owner && piety && piety.has(t.owner)) {
        const p = Math.max(0, Math.min(100, piety.get(t.owner) || 0));
        return mixHex('#222d3c', '#f6cd72', 0.12 + 0.78 * (p / 100));
      }
      if (t.hasTribe) return '#3b2f52';
      return '#1d2836';
    }
    // 0.39: слой «Снабжение» — зеленее в радиусе снабжения, краснее вне его.
    if (m === 'Снабжение') {
      if (t.terrain === 'sea') return t.variant % 2 ? '#122b40' : '#10263a';
      if (t.owner && t.supplyReach > 0) {
        if (t.supplyOk) {
          const k = Math.max(0, Math.min(1, 1 - (t.supplyDist || 0) / (t.supplyReach + 1)));
          return mixHex('#1d4a44', '#4fd1b8', 0.25 + 0.7 * k);
        }
        return mixHex('#5a2626', '#e36a6a', 0.25 + (t.variant || 0) * 0.08);
      }
      if (t.hasTribe) return '#3b2f52';
      return '#1d2836';
    }
    if (m === 'Рельеф') {
      if (t.terrain === 'sea') return t.variant % 2 ? '#173953' : '#143149';
      return shade(terrain, 0.86 + (t.variant || 0) * 0.04);
    }
    if (m === 'Население') {
      if (t.terrain === 'sea') return '#132e44';
      const pop = Math.max(t.population || 0, 100);
      const k = (Math.log10(pop) - 2.5) / (Math.log10(200000) - 2.5);
      return mixHex('#243447', heatColor(k), 0.82);
    }
    if (m === 'Доход') {
      if (t.terrain === 'sea') return '#132e44';
      const k = Math.log10(1 + (t.yieldValue || 0)) / Math.log10(1 + 220);
      return mixHex('#243447', heatColor(k), 0.82);
    }
    if (t.terrain === 'sea') return t.variant % 2 ? '#173953' : '#143149';
    if (t.owner) {
      const base = t.occupier && t.occupierColor ? t.occupierColor : t.ownerColor || '#b87352';
      const isPlayer = !!playerId && t.owner === playerId;
      if (isPlayer) {
        // Своя держава — яркая и насыщенная, чтобы её было видно сразу.
        const mixed = mixHex(base, terrain, 0.1);
        return mixHex(mixed, '#fff3d8', 0.14 + (t.variant || 0) * 0.025);
      }
      // Соседи — приглушённые, в холодном графите: их различают по границам.
      const muted = mixHex(base, '#1b2633', 0.42);
      const mixed = mixHex(muted, terrain, 0.32);
      return shade(mixed, 0.86 + (t.variant || 0) * 0.035);
    }
    if (t.hasTribe) {
      const base = mixHex('#1b283a', terrain, 0.44);
      let k = 0.06;
      if (t.tribePop > 500) {
        k = Math.min(0.5, 0.06 + (0.42 * Math.log10(t.tribePop / 500)) / Math.log10(400));
      }
      return mixHex(base, '#8a5aa8', k);
    }
    return mixHex('#17232f', terrain, 0.36);
  }

  function buildTileViews(tiles: any[], iso: boolean, s: number, ox: number, oy: number, m: string, playerId: string, piety?: Map<string, number>): any[] {
    const baseMap = new Map<string, any>();
    for (const t of tiles) {
      const [gx, gy] = axialGround(t.q, t.r);
      baseMap.set(`${t.q}:${t.r}`, {
        gx, gy, elev: iso ? terrainElevation(t) : 0,
        owner: t.owner || '', color: t.ownerColor || '#8fa0b5',
        riverMask: t.riverMask || 0,
      });
    }
    const views: any[] = [];
    for (const t of tiles) {
      const key = `${t.q}:${t.r}`;
      const base = baseMap.get(key)!;
      const fill = tileFill(t, m, playerId, piety);
      const elev = base.elev;
      const isPlayer = !!playerId && t.owner === playerId;
      const topPts: { x: number; y: number }[] = [];
      for (let i = 0; i < 6; i++) {
        const u = projectUnit(base.gx + HEX_V[i][0], base.gy + HEX_V[i][1], elev, iso);
        topPts.push({ x: ox + u.x * s, y: oy + u.y * s });
      }
      const points = topPts.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ');
      const poly = topPts.map((p) => [p.x, p.y] as [number, number]);
      const cu = projectUnit(base.gx, base.gy, elev, iso);
      const cx = ox + cu.x * s;
      const cy = oy + cu.y * s;

      // Границы стран: ребро гекса рисуется, если сосед принадлежит другой стране.
      const borders: any[] = [];
      if (t.owner) {
        for (let i = 0; i < 6; i++) {
          const nb = NEIGHBORS[i];
          const nkey = `${t.q + nb[0]}:${t.r + nb[1]}`;
          const nbase = baseMap.get(nkey);
          if (nbase && nbase.owner === t.owner) continue;
          // На склоне границу рисует более высокий гекс; при равной высоте — один по ключу.
          if (nbase) {
            if (nbase.elev > elev + 0.02) continue;
            if (Math.abs(nbase.elev - elev) <= 0.02 && key > nkey) continue;
          }
          const a = topPts[i];
          const b = topPts[(i + 1) % 6];
          borders.push({ x1: a.x, y1: a.y, x2: b.x, y2: b.y });
        }
      }

      // Реки по рёбрам гексов: общее ребро двух сухопутных гексов рисует
      // только более высокий (при равной высоте — один по ключу).
      const rivers: any[] = [];
      if (t.riverMask) {
        for (let i = 0; i < 6; i++) {
          if (!(t.riverMask & (1 << i))) continue;
          const nb = NEIGHBORS[i];
          const nkey = `${t.q + nb[0]}:${t.r + nb[1]}`;
          const nbase = baseMap.get(nkey);
          if (nbase && nbase.riverMask && (nbase.riverMask & (1 << ((i + 3) % 6)))) {
            if (nbase.elev > elev + 0.02) continue;
            if (Math.abs(nbase.elev - elev) <= 0.02 && key > nkey) continue;
          }
          const a = topPts[i];
          const b = topPts[(i + 1) % 6];
          rivers.push({ x1: a.x, y1: a.y, x2: b.x, y2: b.y });
        }
      }

      const walls: any[] = [];
      if (iso) {
        const wallLo = mixHex(fill, '#07101c', 0.6);
        const wallHi = mixHex(fill, '#07101c', 0.28);
        for (let i = 0; i < 6; i++) {
          const nb = NEIGHBORS[i];
          const nbase = baseMap.get(`${t.q + nb[0]}:${t.r + nb[1]}`);
          const low = nbase ? nbase.elev : BOTTOM_ELEV;
          if (nbase && nbase.elev >= elev - 0.02) continue;
          const a = topPts[i];
          const b = topPts[(i + 1) % 6];
          const ua = projectUnit(base.gx + HEX_V[i][0], base.gy + HEX_V[i][1], low, true);
          const ub = projectUnit(base.gx + HEX_V[(i + 1) % 6][0], base.gy + HEX_V[(i + 1) % 6][1], low, true);
          const a2 = { x: ox + ua.x * s, y: oy + ua.y * s };
          const b2 = { x: ox + ub.x * s, y: oy + ub.y * s };
          const light = 0.5 + 0.5 * Math.cos(((60 + 60 * i - 150) * Math.PI) / 180);
          walls.push({
            points: `${a.x.toFixed(1)},${a.y.toFixed(1)} ${b.x.toFixed(1)},${b.y.toFixed(1)} ${b2.x.toFixed(1)},${b2.y.toFixed(1)} ${a2.x.toFixed(1)},${a2.y.toFixed(1)}`,
            fill: mixHex(wallLo, wallHi, light),
          });
        }
      }

      const trees: any[] = [];
      const waves: any[] = [];
      const houses: any[] = [];
      let road: any = null;
      let peak: any = null;

      if (iso) {
        if (t.terrain === 'forest') {
          const seeds = [
            [-0.4, 0.14, 0.68], [0.02, -0.18, 0.86], [0.36, 0.14, 0.74], [-0.06, 0.34, 0.6], [0.22, 0.36, 0.54],
          ];
          const count = 3 + ((t.variant || 0) % 2);
          const greens = [
            ['#233b30', '#2e4c3d'],
            ['#284336', '#345645'],
            ['#1e342b', '#294538'],
          ];
          for (let j = 0; j < count && j < seeds.length; j++) {
            const [dx, dy, sc] = seeds[(j + (t.variant || 0)) % seeds.length];
            const pal = greens[(j + (t.variant || 0)) % greens.length];
            const ts = s * 0.52 * sc;
            trees.push({
              x: cx + dx * s, y: cy + dy * s * 0.82 - ts * 0.05, s: ts,
              c1: pal[0], c2: pal[1],
            });
          }
        }
        if (t.terrain === 'sea') {
          for (let j = 0; j < 2; j++) {
            const wx = cx + ((((t.variant || 0) + j * 3) % 5) - 2) * s * 0.17;
            const wy = cy + ((((t.variant || 0) * 2 + j * 5) % 5) - 2) * s * 0.1;
            const ww = s * 0.22;
            waves.push({
              d: `M ${(wx - ww).toFixed(1)} ${wy.toFixed(1)} q ${(ww * 0.5).toFixed(1)} ${(-s * 0.075).toFixed(1)} ${ww.toFixed(1)} 0 t ${ww.toFixed(1)} 0`,
              delay: (((t.variant || 0) + j) % 4) * 0.7,
            });
          }
        }
        if (t.road) {
          road = {
            x1: cx - s * 0.58, y1: cy + s * 0.17,
            x2: cx + s * 0.58, y2: cy - s * 0.17,
          };
        }
        if (t.terrain === 'mountains') {
          const px = cx + (((t.variant || 0) % 3) - 1) * s * 0.08;
          const baseY = cy + s * 0.2;
          const halfW = s * 0.58;
          const topY = cy - s * 0.72;
          const snowBase = topY + (baseY - topY) * 0.3;
          peak = {
            x: px, baseY, halfW, topY, snowBase,
            left: `${px.toFixed(1)},${topY.toFixed(1)} ${(px - halfW).toFixed(1)},${baseY.toFixed(1)} ${px.toFixed(1)},${baseY.toFixed(1)}`,
            right: `${px.toFixed(1)},${topY.toFixed(1)} ${(px + halfW).toFixed(1)},${baseY.toFixed(1)} ${px.toFixed(1)},${baseY.toFixed(1)}`,
            snow: `${px.toFixed(1)},${topY.toFixed(1)} ${(px - halfW * 0.34).toFixed(1)},${snowBase.toFixed(1)} ${(px - halfW * 0.1).toFixed(1)},${(snowBase - s * 0.06).toFixed(1)} ${(px + halfW * 0.04).toFixed(1)},${(snowBase + s * 0.05).toFixed(1)} ${(px + halfW * 0.36).toFixed(1)},${snowBase.toFixed(1)}`,
          };
        }
        if (t.terrain !== 'sea' && t.city > 0) {
          // Сдержанная каменная застройка: тёмные кровли с лёгким оттенком
          // цвета страны, приглушённые стены — без лубочной яркости.
          const roofBase = mixHex(t.ownerColor || '#8a7a66', '#20262f', 0.66);
          const roofA = mixHex(roofBase, '#11161d', 0.25);
          const roofB = mixHex(roofBase, '#3a4350', 0.22);
          const layouts = [
            [[-0.32, 0.12, 0.86], [0.18, 0.24, 0.78], [0.06, -0.18, 0.9], [-0.1, 0.36, 0.68]],
            [[-0.26, -0.04, 0.84], [0.24, 0.08, 0.88], [0.0, 0.3, 0.76], [-0.36, 0.3, 0.64]],
            [[-0.32, 0.2, 0.76], [0.1, -0.16, 0.9], [0.32, 0.18, 0.78], [0.04, 0.34, 0.7]],
            [[-0.14, -0.18, 0.86], [0.26, -0.04, 0.82], [-0.28, 0.22, 0.74], [0.16, 0.3, 0.8]],
          ];
          const layout = layouts[(t.variant || 0) % layouts.length];
          const count = Math.min(4, (t.city || 1) + (t.capital ? 0 : 1), layout.length);
          for (let j = 0; j < count; j++) {
            const [dx, dy, sc] = layout[j];
            const hs = s * 0.4 * sc;
            houses.push({
              x: cx + dx * s, y: cy + dy * s * 0.72,
              w: hs * 0.92, h: hs * 0.66, rh: hs * 0.44,
              roof: j % 2 ? roofB : roofA,
              wall: j % 2 ? '#b9b09e' : '#aaa290',
            });
          }
        }
      }

      const depthU = projectUnit(base.gx, base.gy, 0, iso);
      views.push({
        ...t, key, gx: base.gx, gy: base.gy, elev, cx, cy, points, poly, fill, walls, borders, rivers, isPlayer,
        borderColor: mixHex(t.ownerColor || '#8fa0b5', '#dbe6ee', 0.3),
        trees, waves, houses, road, peak, depth: depthU.y, depthX: depthU.x,
      });
    }
    views.sort((a, b) => a.depth - b.depth || a.depthX - b.depthX);
    return views;
  }

  $: tilesRaw = world?.tiles || [];
  $: bounds = computeBounds(tilesRaw, isoMode);
  $: baseSize = computeBaseSize(bounds, width, height);
  $: size = baseSize * zoom;
  $: midX = (bounds.minX + bounds.maxX) / 2;
  $: midY = (bounds.minY + bounds.maxY) / 2;
  $: originX = width / 2 + panX - midX * size;
  $: originY = height / 2 + panY - midY * size;
  // 0.22: при загрузке мира, смене проекции и сбросе вида центрируем карту на
  // столице игрока, чтобы увеличенные гексы не унесли его страну за экран.
  $: if (pendingFocus && world && tilesRaw.length && size > 0) {
    pendingFocus = false;
    const pid = state?.playerId || '';
    const focusTiles = world.tiles || [];
    const target = focusTiles.find((t: any) => t.owner === pid && t.capital) || focusTiles.find((t: any) => t.owner === pid);
    if (target) {
      const [gx, gy] = axialGround(target.q, target.r);
      const u = projectUnit(gx, gy, isoMode ? terrainElevation(target) : 0, isoMode);
      panX = size * (midX - u.x);
      panY = size * (midY - u.y);
      clampPan();
    } else {
      panX = 0;
      panY = 0;
    }
  }
  $: ownerPiety = new Map<string, number>((state?.god?.countriesList || []).map((c: any) => [c.id, c.piety || 0]));
  $: tileViews = buildTileViews(tilesRaw, isoMode, size, originX, originY, mode, state?.playerId || '', ownerPiety);
  $: tileByKey = new Map<string, any>(tileViews.map((t: any) => [t.key, t]));
  $: routeKeys = new Set<string>((state?.route || []).map((c: any) => `${c.q}:${c.r}`));
  $: selKey = state?.selected ? `${state.selected.q}:${state.selected.r}` : '';

  $: markerViews = (state?.markers || [])
    .map((m: any) => {
      const tv = tileByKey.get(`${m.q}:${m.r}`);
      const baseX = tv ? tv.cx : originX;
      const baseY = tv ? tv.cy : originY;
      const isOwn = !!m.player;
      // 0.22: гексы стали вдвое крупнее, а знамя полка — компактнее (примерно
      // вдвое меньше по площади), чтобы не закрывать гекс и не мешать кликам.
      // Цифры и полноценное знамя — только у полков игрока; чужие полки
      // показываются маленькими флажками без числа.
      const w = isOwn ? Math.max(18, Math.min(34, size * 0.5)) : Math.max(8, Math.min(14, size * 0.26));
      const h = isOwn ? Math.max(10, Math.min(17, w * 0.5)) : Math.max(7, Math.min(11, size * 0.2));
      const fs = isOwn ? Math.max(8, Math.min(11, h * 0.78)) : 0;
      const x = isOwn ? baseX : baseX + size * 0.3;
      const y = isOwn ? (isoMode ? baseY - size * 0.62 : baseY + size * 0.26) : (isoMode ? baseY - size * 0.24 : baseY - size * 0.14);
      return {
        ...m, baseX, baseY, x, y, w, h, fs, isOwn,
        fill: m.color || '#db7c53',
        textColor: contrastText(m.color || '#db7c53'),
      };
    })
    .sort((a: any, b: any) => a.baseY - b.baseY);

  $: selectedMarker = markerViews.find((m: any) => m.selected);

  // Достижимые гексы для выбранного полка игрока: свои земли и земли стран,
  // с которыми идёт война (моря, нейтралы, племена и мирные соседи — нельзя).
  $: reach = (() => {
    const sm = markerViews.find((m: any) => m.isOwn && m.selected);
    const set = new Set<string>();
    if (!sm || !state?.selectedArmy || !world?.tiles) return { set, startKey: '' };
    const playerId = state.playerId || '';
    const countries = world.countries || {};
    const atWar = (owner: string) => !!(owner && countries[owner] && countries[owner].atWar);
    const passable = (t: any) => !!t && t.terrain !== 'sea' && !t.hasTribe &&
      (t.owner === playerId || (t.owner && atWar(t.owner)));
    const startKey = `${sm.q}:${sm.r}`;
    const byKey = new Map<string, any>(world.tiles.map((t: any) => [`${t.q}:${t.r}`, t]));
    const dirs = [[0, 1], [-1, 1], [-1, 0], [0, -1], [1, -1], [1, 0]];
    const queue: string[] = [startKey];
    const seen = new Set<string>([startKey]);
    while (queue.length > 0) {
      const cur = queue.shift() as string;
      const [cq, cr] = cur.split(':').map(Number);
      for (const [dq, dr] of dirs) {
        const nk = `${cq + dq}:${cr + dr}`;
        if (seen.has(nk)) continue;
        const nt = byKey.get(nk);
        if (!passable(nt)) continue;
        seen.add(nk);
        set.add(nk);
        queue.push(nk);
      }
    }
    set.add(startKey);
    return { set, startKey };
  })();
  $: hoverBadTarget = !!(state?.selectedArmy && selectedMarker && hoverTile && !reach.set.has(hoverTile.key));
  $: hoverGoodTarget = !!(state?.selectedArmy && selectedMarker && hoverTile && reach.set.has(hoverTile.key) && hoverTile.key !== reach.startKey);
  $: routeLinePoints = (() => {
    const sm = markerViews.find((m: any) => m.isOwn && m.selected);
    const steps = state?.route || [];
    if (!sm || !steps.length) return '';
    const pts: string[] = [`${sm.baseX.toFixed(1)},${sm.baseY.toFixed(1)}`];
    for (const c of steps) {
      const tv = tileByKey.get(`${c.q}:${c.r}`);
      if (tv) pts.push(`${tv.cx.toFixed(1)},${tv.cy.toFixed(1)}`);
    }
    return pts.join(' ');
  })();

  $: weatherViews = (state?.weather || []).map((w: any) => {
    const tv = tileByKey.get(`${w.q}:${w.r}`);
    const x = tv ? tv.cx : originX;
    const y = tv ? tv.cy - (isoMode ? size * 1.15 : 0) : originY;
    return { ...w, x, y, r: size * (isoMode ? 2.55 : 3.1), ry: size * (isoMode ? 1.05 : 3.1) };
  });

  function clampPan() {
    // 0.22: при увеличенной карте границы панорамы зависят от масштаба —
    // так можно дотянуться до любого края карты, не теряя её из виду.
    const limX = Math.max(0, ((width - 22) * zoom - width) / 2) + width * 0.35;
    const limY = Math.max(0, ((height - 22) * zoom - height) / 2) + height * 0.35;
    panX = Math.max(-limX, Math.min(limX, panX));
    panY = Math.max(-limY, Math.min(limY, panY));
  }

  function onPointerDown(e: PointerEvent) {
    if (e.button !== 0) return;
    dragging = true;
    dragMoved = false;
    downX = e.clientX;
    downY = e.clientY;
    panStartX = panX;
    panStartY = panY;
    const svg = e.currentTarget as SVGSVGElement | null;
    if (svg && svg.setPointerCapture) {
      try {
        svg.setPointerCapture(e.pointerId);
      } catch (err) {
        /* захват указателя не критичен */
      }
    }
    e.preventDefault();
  }
  function onPointerMove(e: PointerEvent) {
    if (dragging) {
      const dx = e.clientX - downX;
      const dy = e.clientY - downY;
      if (Math.abs(dx) + Math.abs(dy) > 4) dragMoved = true;
      if (dragMoved) {
        panX = panStartX + dx;
        panY = panStartY + dy;
        clampPan();
        hoverTile = null;
      }
      return;
    }
    updateHover(e);
  }
  function onPointerUp(e: PointerEvent) {
    if (!dragging) return;
    dragging = false;
    const svg = e.currentTarget as SVGSVGElement | null;
    if (svg && svg.hasPointerCapture && svg.hasPointerCapture(e.pointerId)) {
      try {
        svg.releasePointerCapture(e.pointerId);
      } catch (err) {
        /* уже отпущен */
      }
    }
  }

  function svgPoint(e: { clientX: number; clientY: number }): { x: number; y: number } {
    const svg = document.getElementById('hex-svg');
    if (!svg) return { x: 0, y: 0 };
    const rect = svg.getBoundingClientRect();
    return { x: e.clientX - rect.left, y: e.clientY - rect.top };
  }

  function pointInPolygon(px: number, py: number, poly: number[][]): boolean {
    let inside = false;
    for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
      const xi = poly[i][0], yi = poly[i][1];
      const xj = poly[j][0], yj = poly[j][1];
      const intersect = yi > py !== yj > py && px < ((xj - xi) * (py - yi)) / (yj - yi + 1e-12) + xi;
      if (intersect) inside = !inside;
    }
    return inside;
  }

  function tileAtPoint(px: number, py: number): [number, number] | null {
    for (let i = tileViews.length - 1; i >= 0; i--) {
      const t = tileViews[i];
      if (pointInPolygon(px, py, t.poly)) return [t.q, t.r];
    }
    return null;
  }

  function screenToAxial(px: number, py: number): [number, number] {
    const ux = (px - originX) / size;
    const uy = (py - originY) / size;
    let gx: number, gy: number;
    if (!isoMode) {
      gx = ux;
      gy = uy;
    } else {
      const rz = uy / ISO_SIN_P;
      gx = ux * COS_Y + rz * SIN_Y;
      gy = -ux * SIN_Y + rz * COS_Y;
    }
    const rf = gy / 1.5;
    const qf = gx / SQRT3 - rf / 2;
    return axialRound(qf, rf);
  }

  function hexAt(px: number, py: number): [number, number] {
    return tileAtPoint(px, py) || screenToAxial(px, py);
  }

  function updateHover(e: PointerEvent) {
    const p = svgPoint(e);
    hoverX = p.x;
    hoverY = p.y;
    const [q, r] = hexAt(p.x, p.y);
    const t = tileViews.find((tt: any) => tt.q === q && tt.r === r);
    hoverTile = t || null;
  }

  function zoomAt(px: number, py: number, factor: number) {
    const ux = (px - originX) / size;
    const uy = (py - originY) / size;
    const nextZoom = Math.max(0.55, Math.min(5, zoom * factor));
    if (nextZoom === zoom) return;
    zoom = nextZoom;
    const ns = baseSize * nextZoom;
    panX = px - ux * ns - width / 2 + midX * ns;
    panY = py - uy * ns - height / 2 + midY * ns;
    clampPan();
  }

  function onWheel(e: WheelEvent) {
    if (!world) return;
    const p = svgPoint(e);
    zoomAt(p.x, p.y, e.deltaY < 0 ? 1.14 : 1 / 1.14);
  }

  export function zoomBy(factor: number) {
    zoomAt(width / 2, height / 2, factor);
  }
  export function resetView() {
    zoom = DEFAULT_ZOOM;
    panX = 0;
    panY = 0;
    pendingFocus = true;
  }

  function markerAtPoint(px: number, py: number): any | null {
    // Сначала бьём точно по значку/флажку полка.
    for (const m of markerViews) {
      if (Math.abs(px - m.x) <= m.w / 2 + 3 && Math.abs(py - m.y) <= m.h / 2 + 3) return m;
      if (isoMode) {
        const dx = px - m.baseX;
        const dy = py - m.baseY;
        if ((dx * dx) / (m.w * m.w * 0.42) + (dy * dy) / (m.h * m.h * 0.8) <= 1) return m;
      }
    }
    // Если кликнули по гексу со своим полком (рядом со знаменем) — тоже
    // выбираем этот полк: так проще попасть по армии на карте.
    if (!state?.selectedArmy) {
      const [q, r] = hexAt(px, py);
      const own = markerViews.find((m: any) => m.isOwn && m.q === q && m.r === r);
      if (own) return own;
    }
    return null;
  }

  function onClick(e: MouseEvent) {
    if (dragMoved) {
      dragMoved = false;
      return;
    }
    if (!world) return;
    const p = svgPoint(e);
    const m = markerAtPoint(p.x, p.y);
    if (m) {
      dispatch('markerclick', m);
      return;
    }
    const [q, r] = hexAt(p.x, p.y);
    if (!state?.selectedArmy) {
      dispatch('tileclick', { q, r });
    } else {
      dispatch('ordermove', { q, r });
    }
  }

  function hoverLines(t: any): string[] {
    const lines: string[] = [];
    if (t.terrain === 'sea') {
      lines.push('Море — ничейные воды');
      return lines;
    }
    if (t.battle) lines.push('⚔ Идёт битва');
    lines.push((TERRAIN_TITLE[t.terrain] || t.terrain) + (t.featureTitle ? ` · ${t.featureTitle}` : ''));
    const owners = world?.countries || {};
    if (t.owner) {
      const name = owners[t.owner]?.name || t.owner;
      lines.push(`Страна: ${name}${t.capital ? ' · столица' : ''}`);
      if (t.occupier) {
        const occ = owners[t.occupier]?.name || t.occupier;
        lines.push(`Оккупирован: ${occ} (${t.occupation}/${t.occupationNeed})`);
      }
      if (t.city > 0) lines.push(`Город${t.cityName ? ' «' + t.cityName + '»' : ''} уровня ${t.city}${t.citySpecialty ? ' · ' + t.citySpecialty : ''}${t.cityProsperity ? ' · благоустройство ' + t.cityProsperity + '/100' : ''}${t.cityLoyaltyTitle ? ' · верность ' + Math.round(t.cityLoyalty || 0) + ' (' + t.cityLoyaltyTitle + ')' : ''}`);
      if (t.wonder) lines.push(`Чудо света: ${t.wonderTitle || t.wonder}`);
    } else if (t.hasTribe) {
      lines.push(`Племя «${t.tribeName}» · ${formatNumber(t.tribePop)} чел.`);
    } else {
      lines.push('Ничья земля');
    }
    if (t.owner || t.hasTribe) lines.push(`Население: ${formatNumber(t.population || 0)}`);
    if (t.unrest > 0) lines.push(`Обида гекса: ${t.unrest}/100`);
    if (t.riverMask) lines.push('Река (пресная вода)');
    if (t.road) lines.push('Дорога');
    return lines;
  }
</script>

<div class="map-wrap" bind:clientWidth={width} bind:clientHeight={height} class:is-iso={isoMode}>
  {#if world}
    <div class="map-mode" role="group" aria-label="Вид карты">
      <button class:active={isoMode} on:click={() => setViewMode('iso')} title="Объёмная карта 2.5D">2.5D</button>
      <button class:active={!isoMode} on:click={() => setViewMode('top')} title="Вид строго сверху">Сверху</button>
    </div>
    {#if !state?.god}
      <div class="map-legend"><span class="own-line"></span> ваша страна <span class="other-line"></span> соседи</div>
    {/if}
    <svg
      id="hex-svg"
      width={width}
      height={height}
      on:pointerdown={onPointerDown}
      on:pointermove={onPointerMove}
      on:pointerup={onPointerUp}
      on:pointercancel={onPointerUp}
      on:pointerleave={() => (hoverTile = null)}
      on:wheel|preventDefault={onWheel}
      on:click={onClick}
      class:dragging
      class:ordering={!!state?.selectedArmy}
      class:order-bad={hoverBadTarget}
      class:order-good={hoverGoodTarget}
    >
      <defs>
        <pattern id="occ-hatch" patternUnits="userSpaceOnUse" width="7" height="7" patternTransform="rotate(45)">
          <line x1="0" y1="0" x2="0" y2="7" stroke="rgba(6, 11, 20, 0.62)" stroke-width="3.2" />
        </pattern>
        <filter id="sel-glow" x="-40%" y="-40%" width="180%" height="180%">
          <feDropShadow dx="0" dy="0" stdDeviation="2.4" flood-color="#e2c17a" flood-opacity="0.7" />
        </filter>
        <radialGradient id="weather-rain" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stop-color="rgba(130,195,255,0.42)" />
          <stop offset="62%" stop-color="rgba(70,156,255,0.16)" />
          <stop offset="100%" stop-color="rgba(70,156,255,0)" />
        </radialGradient>
        <radialGradient id="weather-heat" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stop-color="rgba(255,180,110,0.4)" />
          <stop offset="62%" stop-color="rgba(255,143,58,0.15)" />
          <stop offset="100%" stop-color="rgba(255,143,58,0)" />
        </radialGradient>
      </defs>

      <!-- Гексы: призмы, верхние грани, объекты -->
      {#each tileViews as t (t.key)}
        <g>
          {#if isoMode}
            {#each t.walls as w}
              <polygon points={w.points} fill={w.fill} stroke="rgba(4, 8, 15, 0.35)" stroke-width="0.5" />
            {/each}
          {/if}
          <polygon
            points={t.points}
            fill={t.fill}
            stroke={hoverTile && hoverTile.key === t.key ? 'rgba(232, 226, 210, 0.5)' : 'rgba(7, 11, 17, 0.62)'}
            stroke-width={size > 16 ? 0.8 : 0.55}
            class="tile"
            class:sea={t.terrain === 'sea'}
            class:hovered={hoverTile && hoverTile.key === t.key}
          />

          <!-- Оккупация -->
          {#if t.occupier && t.terrain !== 'sea'}
            <polygon points={t.points} fill="url(#occ-hatch)" stroke="rgba(232, 178, 74, 0.45)" stroke-width="1.2" pointer-events="none" />
          {/if}

          <!-- Дорога и морские волны -->
          {#if isoMode && t.road}
            <line
              x1={t.road.x1} y1={t.road.y1} x2={t.road.x2} y2={t.road.y2}
              stroke="rgba(201, 184, 148, 0.6)" stroke-width={Math.max(0.9, size * 0.05)} stroke-dasharray={`${Math.max(3, size * 0.16)} ${Math.max(2.5, size * 0.12)}`} stroke-linecap="round"
              pointer-events="none"
            />
          {/if}
          {#if isoMode}
            {#each t.waves as wv}
              <path d={wv.d} class="wave" style={`animation-delay:${wv.delay}s`} stroke="rgba(174, 204, 226, 0.24)" stroke-width={Math.max(0.8, size * 0.045)} fill="none" stroke-linecap="round" pointer-events="none" />
            {/each}
          {/if}

          <!-- Маршрут выбранного полка -->
          {#if routeKeys.has(t.key)}
            <polygon points={t.points} fill="rgba(201, 164, 90, 0.07)" stroke="#c9a45a" stroke-width="1.4" stroke-dasharray="4 4" pointer-events="none" class="route-hex" />
          {/if}

          {#if isoMode}
            <!-- Холмы: мягкие светотени на верхней грани -->
            {#if t.terrain === 'hills'}
              <g pointer-events="none" opacity="0.7">
                <ellipse cx={t.cx - size * 0.16} cy={t.cy + size * 0.02} rx={size * 0.34} ry={size * 0.16} fill="rgba(226, 214, 186, 0.09)" />
                <ellipse cx={t.cx + size * 0.2} cy={t.cy - size * 0.06} rx={size * 0.28} ry={size * 0.13} fill="rgba(0, 0, 0, 0.14)" />
              </g>
            {/if}

            <!-- Горы: сдержанный скальный пик со снежной шапкой -->
            {#if t.peak}
              <g pointer-events="none">
                <ellipse cx={t.peak.x + size * 0.12} cy={t.peak.baseY} rx={t.peak.halfW * 1.02} ry={size * 0.18} fill="rgba(0, 0, 0, 0.2)" />
                <polygon points={t.peak.left} fill="#525b66" stroke="rgba(12, 16, 22, 0.45)" stroke-width={Math.max(0.5, size * 0.022)} />
                <polygon points={t.peak.right} fill="#7f8790" stroke="rgba(12, 16, 22, 0.45)" stroke-width={Math.max(0.5, size * 0.022)} />
                <polygon points={t.peak.snow} fill="#e4e8ee" opacity="0.92" />
              </g>
            {/if}

            <!-- Леса: приземистые хвойные силуэты -->
            {#each t.trees as tr}
              <g pointer-events="none">
                <ellipse cx={tr.x + tr.s * 0.14} cy={tr.y + tr.s * 0.1} rx={tr.s * 0.44} ry={tr.s * 0.17} fill="rgba(0, 0, 0, 0.18)" />
                <rect x={tr.x - tr.s * 0.06} y={tr.y - tr.s * 0.24} width={tr.s * 0.12} height={tr.s * 0.38} fill="#3a2c20" />
                <polygon points={`${tr.x},${tr.y - tr.s * 1.1} ${tr.x - tr.s * 0.36},${tr.y - tr.s * 0.44} ${tr.x + tr.s * 0.36},${tr.y - tr.s * 0.44}`} fill={tr.c1} />
                <polygon points={`${tr.x},${tr.y - tr.s * 0.86} ${tr.x - tr.s * 0.44},${tr.y - tr.s * 0.12} ${tr.x + tr.s * 0.44},${tr.y - tr.s * 0.12}`} fill={tr.c2} />
              </g>
            {/each}

            <!-- Город: каменная застройка, башня столицы, чудо, памятник -->
            {#if t.city > 0}
              {#each t.houses as h}
                <g pointer-events="none">
                  <ellipse cx={h.x + h.w * 0.14} cy={h.y + h.h * 0.08} rx={h.w * 0.72} ry={h.w * 0.22} fill="rgba(0, 0, 0, 0.18)" />
                  <rect x={h.x - h.w / 2} y={h.y - h.h} width={h.w} height={h.h} rx={h.w * 0.05} fill={h.wall} stroke="rgba(32, 28, 24, 0.55)" stroke-width={Math.max(0.45, size * 0.02)} />
                  <polygon points={`${(h.x - h.w * 0.58).toFixed(1)},${(h.y - h.h).toFixed(1)} ${h.x.toFixed(1)},${(h.y - h.h - h.rh).toFixed(1)} ${(h.x + h.w * 0.58).toFixed(1)},${(h.y - h.h).toFixed(1)}`} fill={h.roof} stroke="rgba(20, 22, 26, 0.6)" stroke-width={Math.max(0.45, size * 0.02)} />
                  <rect x={h.x - h.w * 0.12} y={h.y - h.h * 0.46} width={h.w * 0.24} height={h.h * 0.46} fill="rgba(38, 32, 26, 0.6)" />
                </g>
              {/each}
              {#if t.capital}
                <g pointer-events="none">
                  <ellipse cx={t.cx + size * 0.14} cy={t.cy + size * 0.14} rx={size * 0.3} ry={size * 0.12} fill="rgba(0, 0, 0, 0.2)" />
                  <rect x={t.cx - size * 0.14} y={t.cy - size * 0.68} width={size * 0.28} height={size * 0.8} fill="#b6ad9c" stroke="rgba(32, 28, 24, 0.6)" stroke-width={Math.max(0.45, size * 0.025)} />
                  <rect x={t.cx - size * 0.18} y={t.cy - size * 0.78} width={size * 0.36} height={size * 0.14} fill="#9f9684" />
                  <polygon points={`${(t.cx - size * 0.19).toFixed(1)},${(t.cy - size * 0.78).toFixed(1)} ${t.cx.toFixed(1)},${(t.cy - size * 1.2).toFixed(1)} ${(t.cx + size * 0.19).toFixed(1)},${(t.cy - size * 0.78).toFixed(1)}`} fill={mixHex(t.ownerColor || '#6b7785', '#1c232c', 0.58)} stroke="rgba(18, 22, 28, 0.65)" stroke-width={Math.max(0.45, size * 0.025)} />
                  <polygon points={`${t.cx},${(t.cy - size * 1.36).toFixed(1)} ${(t.cx + size * 0.07).toFixed(1)},${(t.cy - size * 1.26).toFixed(1)} ${t.cx},${(t.cy - size * 1.16).toFixed(1)} ${(t.cx - size * 0.07).toFixed(1)},${(t.cy - size * 1.26).toFixed(1)}`} fill="#d9b970" stroke="rgba(40, 30, 10, 0.55)" stroke-width={Math.max(0.4, size * 0.02)} />
                </g>
              {/if}
            {/if}
            {#if t.cityRebelStage > 0}
              <g pointer-events="none" class="rebel-mark">
                <circle cx={t.cx} cy={t.cy - size * 0.82} r={Math.max(4, size * 0.22)} fill={t.cityRebelStage >= 2 ? '#c0392b' : '#d98a2b'} stroke="rgba(20, 10, 5, 0.75)" stroke-width="0.9" />
                <text x={t.cx} y={t.cy - size * 0.82} text-anchor="middle" dominant-baseline="central" font-size={size * 0.28} fill="#fff" font-weight="bold">{t.cityRebelStage >= 2 ? '!' : '▲'}</text>
              </g>
            {/if}
            {#if t.wonder}
              <g pointer-events="none" class="wonder-mark">
                <ellipse cx={t.cx + size * 0.42} cy={t.cy + size * 0.16} rx={size * 0.26} ry={size * 0.1} fill="rgba(0, 0, 0, 0.22)" />
                <polygon points={`${t.cx + size * 0.42},${t.cy - size * 0.64} ${t.cx + size * 0.28},${t.cy + size * 0.08} ${t.cx + size * 0.56},${t.cy + size * 0.08}`} fill="#c2a05c" />
                <polygon points={`${t.cx + size * 0.42},${t.cy - size * 0.64} ${t.cx + size * 0.42},${t.cy + size * 0.08} ${t.cx + size * 0.56},${t.cy + size * 0.08}`} fill="#92753d" />
                <polygon points={`${t.cx + size * 0.42},${t.cy - size * 0.78} ${t.cx + size * 0.53},${t.cy - size * 0.64} ${t.cx + size * 0.42},${t.cy - size * 0.5} ${t.cx + size * 0.31},${t.cy - size * 0.64}`} fill="#dcc086" stroke="rgba(60, 42, 12, 0.65)" stroke-width={Math.max(0.45, size * 0.025)} />
              </g>
            {/if}
            {#if t.landmark}
              <circle cx={t.cx + size * 0.42} cy={t.cy - size * 0.36} r={Math.max(1.3, size * 0.075)} fill="#cbb27b" pointer-events="none" />
            {/if}
            {#if t.unrest >= 40}
              <circle cx={t.cx + size * 0.36} cy={t.cy - size * 0.44} r={Math.max(1.8, size * 0.12)} fill={t.unrest >= 70 ? '#b85a58' : '#c29c52'} class="unrest-dot" pointer-events="none" />
            {/if}
          {:else}
            <!-- Плоский вид сверху: привычные значки -->
            {#if t.terrain !== 'sea'}
              {#if t.capital}
                <text x={t.cx} y={t.cy - size * 0.35} text-anchor="middle" dominant-baseline="central" font-size={size * 0.56} fill="#ffe08a" stroke="rgba(20, 14, 2, 0.7)" stroke-width="0.7" pointer-events="none">★</text>
              {:else if t.city > 0}
                <circle cx={t.cx - size * 0.42} cy={t.cy - size * 0.36} r={size * 0.11} fill="#f4e3b2" opacity="0.85" pointer-events="none" />
              {/if}
              {#if t.cityRebelStage > 0}
                <circle cx={t.cx} cy={t.cy - size * 0.5} r={size * 0.2} fill={t.cityRebelStage >= 2 ? '#c0392b' : '#d98a2b'} pointer-events="none" class="rebel-dot" />
              {/if}
              {#if t.landmark}
                <circle cx={t.cx + size * 0.42} cy={t.cy - size * 0.36} r={size * 0.09} fill="#f6cd72" pointer-events="none" />
              {/if}
              {#if t.unrest >= 40}
                <circle cx={t.cx + size * 0.36} cy={t.cy - size * 0.36} r={size * 0.14} fill={t.unrest >= 70 ? '#e36a6a' : '#e8b24a'} class="unrest-dot" pointer-events="none" />
              {/if}
              {#if t.wonder}
                <polygon
                  points={`${t.cx + size * 0.34},${t.cy - size * 0.62} ${t.cx + size * 0.5},${t.cy - size * 0.46} ${t.cx + size * 0.34},${t.cy - size * 0.3} ${t.cx + size * 0.18},${t.cy - size * 0.46}`}
                  fill="#f6cd72" stroke="rgba(20, 14, 2, 0.8)" stroke-width="0.9" pointer-events="none" class="wonder-mark"
                />
              {/if}
            {/if}
          {/if}

          <!-- Границы стран: своя держава — яркая бирюзовая со свечением, соседи — сдержанным цветом -->
          {#if t.owner && t.borders && t.borders.length > 0}
            {#each t.borders as b}
              <line
                x1={b.x1} y1={b.y1} x2={b.x2} y2={b.y2}
                stroke="rgba(4, 8, 14, 0.8)"
                stroke-width={t.isPlayer ? Math.max(5, size * 0.3) : Math.max(2.4, size * 0.13)}
                stroke-linecap="round"
                pointer-events="none"
              />
              <line
                x1={b.x1} y1={b.y1} x2={b.x2} y2={b.y2}
                stroke={t.isPlayer ? '#8ff6e6' : t.borderColor}
                stroke-width={t.isPlayer ? Math.max(2.8, size * 0.18) : Math.max(1.2, size * 0.07)}
                stroke-linecap="round"
                pointer-events="none"
                class:own-border={t.isPlayer}
              />
              {#if t.isPlayer}
                <line
                  x1={b.x1} y1={b.y1} x2={b.x2} y2={b.y2}
                  stroke="rgba(230, 255, 250, 0.85)"
                  stroke-width={Math.max(0.9, size * 0.055)}
                  stroke-linecap="round"
                  pointer-events="none"
                />
              {/if}
            {/each}
          {/if}

          <!-- Битва на гексе -->
          {#if t.battle}
            <g class="battle-mark" pointer-events="none">
              <circle cx={t.cx} cy={t.cy - (isoMode ? size * 1.02 : 0)} r={Math.max(6, size * 0.36)} fill="rgba(150, 38, 38, 0.26)" stroke="#d98a6a" stroke-width={Math.max(1, size * 0.05)} />
              <text x={t.cx} y={t.cy - (isoMode ? size * 1.02 : 0) + 0.5} text-anchor="middle" dominant-baseline="central" font-size={Math.max(10, size * 0.46)} fill="#ffe0cf" stroke="rgba(40, 10, 8, 0.8)" stroke-width={Math.max(0.6, size * 0.035)} paint-order="stroke">⚔</text>
            </g>
          {/if}

          <!-- Реки: тёмная кайма, вода и бегущий блик -->
          {#if t.rivers && t.rivers.length > 0}
            {#each t.rivers as rv}
              <line x1={rv.x1} y1={rv.y1} x2={rv.x2} y2={rv.y2} stroke="rgba(5, 14, 24, 0.6)" stroke-width={Math.max(2.2, size * 0.17)} stroke-linecap="round" pointer-events="none" />
              <line x1={rv.x1} y1={rv.y1} x2={rv.x2} y2={rv.y2} stroke="#3d739f" stroke-width={Math.max(1.2, size * 0.09)} stroke-linecap="round" pointer-events="none" />
              <line x1={rv.x1} y1={rv.y1} x2={rv.x2} y2={rv.y2} stroke="#a9d4ef" stroke-width={Math.max(0.55, size * 0.03)} stroke-dasharray={`${Math.max(1.6, size * 0.12)} ${Math.max(3.2, size * 0.28)}`} stroke-linecap="round" pointer-events="none" class="river-flow" />
            {/each}
          {/if}

          <!-- Подсказки при выборе полка: достижимые гексы и красный крестик на недоступных -->
          {#if state?.selectedArmy && selectedMarker && reach.set.has(t.key) && t.key !== reach.startKey}
            <circle cx={t.cx} cy={t.cy} r={Math.max(2.2, size * 0.1)} fill={hoverTile && hoverTile.key === t.key ? 'rgba(143, 246, 230, 0.95)' : 'rgba(143, 246, 230, 0.5)'} pointer-events="none" />
          {/if}
          {#if hoverBadTarget && hoverTile && hoverTile.key === t.key}
            <g pointer-events="none" class="bad-target">
              <polygon points={t.points} fill="rgba(227, 106, 106, 0.16)" stroke="rgba(227, 106, 106, 0.9)" stroke-width={Math.max(1.4, size * 0.08)} stroke-dasharray="4 3" />
              <line x1={t.cx - size * 0.3} y1={t.cy - size * 0.3} x2={t.cx + size * 0.3} y2={t.cy + size * 0.3} stroke="#ff9292" stroke-width={Math.max(2, size * 0.13)} stroke-linecap="round" />
              <line x1={t.cx + size * 0.3} y1={t.cy - size * 0.3} x2={t.cx - size * 0.3} y2={t.cy + size * 0.3} stroke="#ff9292" stroke-width={Math.max(2, size * 0.13)} stroke-linecap="round" />
            </g>
          {/if}
          {#if hoverGoodTarget && hoverTile && hoverTile.key === t.key}
            <polygon points={t.points} fill="rgba(143, 246, 230, 0.1)" stroke="#8ff6e6" stroke-width={Math.max(1.6, size * 0.1)} pointer-events="none" />
          {/if}

          <!-- Выбранный гекс -->
          {#if selKey === t.key}
            <polygon points={t.points} fill="rgba(240, 232, 210, 0.06)" stroke="#e2c17a" stroke-width="2.4" pointer-events="none" filter="url(#sel-glow)" />
          {/if}
        </g>
      {/each}

      <!-- 0.38: святые земли и аватар (режим бога) -->
      {#each tileViews as t (t.key + ':holy')}
        {#if t.divineHoly}
          <g pointer-events="none" class="holy-mark" transform={`translate(${t.cx},${t.cy})`}>
            <circle r={Math.max(4, size * 0.17)} fill="rgba(246, 205, 114, 0.16)" />
            <circle r={Math.max(1.6, size * 0.06)} fill="#f6cd72" stroke="rgba(60, 40, 8, 0.75)" stroke-width="0.8" />
            <g stroke="#f6cd72" stroke-width={Math.max(0.8, size * 0.03)} stroke-linecap="round" opacity="0.9">
              <line x1={size * 0.15} y1="0" x2={size * 0.24} y2="0" />
              <line x1={-size * 0.15} y1="0" x2={-size * 0.24} y2="0" />
              <line x1="0" y1={size * 0.15} x2="0" y2={size * 0.24} />
              <line x1="0" y1={-size * 0.15} x2="0" y2={-size * 0.24} />
            </g>
          </g>
        {/if}
      {/each}
      {#each tileViews as t (t.key + ':avatar')}
        {#if t.q === avatarQ && t.r === avatarR}
          <g pointer-events="none" class="avatar-mark" transform={`translate(${t.cx},${t.cy - size * 0.62})`}>
            <ellipse cx="0" cy={size * 0.32} rx={size * 0.3} ry={size * 0.1} fill="rgba(0, 0, 0, 0.35)" />
            <circle cx="0" cy={-size * 0.22} r={Math.max(6, size * 0.22)} fill="rgba(246, 205, 114, 0.16)" stroke="#f6cd72" stroke-width={Math.max(1.2, size * 0.04)} class="avatar-halo" />
            <ellipse cx="0" cy={size * 0.12} rx={size * 0.22} ry={size * 0.14} fill="#f6cd72" stroke="rgba(60, 40, 8, 0.85)" stroke-width={Math.max(0.8, size * 0.03)} />
            <path d={`M ${size * 0.12} ${size * 0.12} Q ${size * 0.28} ${-size * 0.08} ${size * 0.2} ${-size * 0.3}`} fill="none" stroke="#f6cd72" stroke-width={Math.max(2, size * 0.09)} stroke-linecap="round" />
            <circle cx={size * 0.23} cy={-size * 0.36} r={Math.max(2.2, size * 0.09)} fill="#f6cd72" stroke="rgba(60, 40, 8, 0.85)" stroke-width={Math.max(0.8, size * 0.025)} />
            <polygon points={`${size * 0.31},${-size * 0.36} ${size * 0.42},${-size * 0.32} ${size * 0.31},${-size * 0.28}`} fill="#e8813a" />
          </g>
        {/if}
      {/each}

      <!-- Линия маршрута выбранного полка -->
      {#if routeLinePoints}
        <polyline points={routeLinePoints} fill="none" stroke="rgba(8, 12, 18, 0.7)" stroke-width={Math.max(4, size * 0.2)} stroke-linejoin="round" stroke-linecap="round" pointer-events="none" />
        <polyline points={routeLinePoints} fill="none" stroke="#8ff6e6" stroke-width={Math.max(1.8, size * 0.085)} stroke-dasharray={`${Math.max(4, size * 0.2)} ${Math.max(3, size * 0.15)}`} stroke-linejoin="round" stroke-linecap="round" pointer-events="none" class="route-line" />
      {/if}

      <!-- Погода: облака/зоны над картой -->
      {#each weatherViews as w (w.kind + w.q + ':' + w.r)}
        {#if isoMode}
          <ellipse
            cx={w.x}
            cy={w.y}
            rx={w.r}
            ry={w.ry}
            fill={w.kind === 'rain' ? 'url(#weather-rain)' : 'url(#weather-heat)'}
            stroke={w.kind === 'rain' ? 'rgba(122, 196, 255, 0.35)' : 'rgba(255, 176, 106, 0.35)'}
            stroke-width="1.2"
            pointer-events="none"
            class="weather"
          />
        {:else}
          <circle
            cx={w.x}
            cy={w.y}
            r={w.r}
            fill={w.kind === 'rain' ? 'rgba(70, 156, 255, 0.16)' : 'rgba(255, 143, 58, 0.16)'}
            stroke={w.kind === 'rain' ? 'rgba(122, 196, 255, 0.65)' : 'rgba(255, 176, 106, 0.65)'}
            stroke-width="1.6"
            pointer-events="none"
            class="weather"
          />
        {/if}
      {/each}

      <!-- Маркеры полков -->
      {#each markerViews as m (m.q + ':' + m.r + ':' + m.owner)}
        {#if isoMode}
          {#if m.isOwn}
            <!-- Полк игрока: знамя с численностью -->
            <g class="marker" class:selected={m.selected} pointer-events="none">
              {#if m.selected}
                <ellipse cx={m.baseX} cy={m.baseY} rx={size * 0.72} ry={size * 0.32} fill="rgba(226, 193, 122, 0.1)" stroke="#e2c17a" stroke-width="1.8" filter="url(#sel-glow)" />
              {/if}
              <ellipse cx={m.baseX + 2} cy={m.baseY + 2} rx={m.w * 0.28} ry={m.h * 0.18} fill="rgba(0, 0, 0, 0.32)" />
              <line x1={m.baseX} y1={m.baseY} x2={m.x} y2={m.y + m.h * 0.35} stroke="#9d9481" stroke-width={Math.max(1, size * 0.055)} stroke-linecap="round" />
              <polygon
                points={`${m.x.toFixed(1)},${(m.y - m.h * 0.5).toFixed(1)} ${(m.x + m.w * 0.4).toFixed(1)},${(m.y - m.h * 0.56).toFixed(1)} ${(m.x + m.w * 0.4).toFixed(1)},${(m.y - m.h * 0.02).toFixed(1)} ${m.x.toFixed(1)},${(m.y + m.h * 0.1).toFixed(1)}`}
                fill={mixHex(m.fill, '#1c232c', 0.35)}
                opacity="0.9"
                stroke="rgba(8, 11, 16, 0.7)"
                stroke-width="0.9"
              />
              <rect
                x={m.x - m.w / 2}
                y={m.y - m.h / 2}
                width={m.w}
                height={m.h}
                rx={Math.min(5, m.h * 0.24)}
                fill={mixHex(m.fill, '#20262e', 0.28)}
                stroke={m.selected ? '#e2c17a' : 'rgba(8, 11, 16, 0.9)'}
                stroke-width={m.selected ? 2 : 1.2}
              />
              <rect x={m.x - m.w / 2 + 2} y={m.y - m.h / 2 + 1.5} width={m.w - 4} height={m.h * 0.3} rx={Math.min(4, m.h * 0.16)} fill="rgba(255, 255, 255, 0.09)" />
              <text
                x={m.x}
                y={m.y + 0.5}
                text-anchor="middle"
                dominant-baseline="central"
                font-size={m.fs}
                font-weight="700"
                fill={m.textColor}
              >{formatCompact(m.strength)}</text>
            </g>
          {:else}
            <!-- Чужие полки: только небольшой флажок без цифр -->
            <g class="marker enemy" pointer-events="none">
              <ellipse cx={m.baseX + size * 0.24} cy={m.baseY} rx={size * 0.22} ry={size * 0.09} fill="rgba(0, 0, 0, 0.24)" />
              <line x1={m.x} y1={m.y + m.h * 0.55} x2={m.x} y2={m.y - m.h * 0.65} stroke="#777264" stroke-width={Math.max(0.9, size * 0.045)} stroke-linecap="round" />
              <polygon
                points={`${m.x.toFixed(1)},${(m.y - m.h * 1.15).toFixed(1)} ${(m.x + m.w * 1.05).toFixed(1)},${(m.y - m.h * 0.55).toFixed(1)} ${m.x.toFixed(1)},${(m.y + m.h * 0.05).toFixed(1)}`}
                fill={mixHex(m.fill, '#151b23', 0.32)}
                stroke="rgba(6, 10, 16, 0.75)"
                stroke-width="0.8"
                opacity="0.92"
              />
            </g>
          {/if}
        {:else}
          {#if m.isOwn}
            <g class="marker" class:selected={m.selected} pointer-events="none">
              <rect
                x={m.x - m.w / 2}
                y={m.y - m.h / 2}
                width={m.w}
                height={m.h}
                rx={m.h / 2}
                fill={m.fill}
                stroke={m.selected ? '#e2c17a' : 'rgba(8, 13, 21, 0.9)'}
                stroke-width={m.selected ? 2.2 : 1.4}
              />
              <text
                x={m.x}
                y={m.y + 0.5}
                text-anchor="middle"
                dominant-baseline="central"
                font-size={m.fs}
                font-weight="700"
                fill={m.textColor}
              >{formatCompact(m.strength)}</text>
            </g>
          {:else}
            <g class="marker enemy" pointer-events="none">
              <polygon
                points={`${m.x.toFixed(1)},${(m.y - m.h * 1.1).toFixed(1)} ${(m.x + m.w * 1.05).toFixed(1)},${m.y.toFixed(1)} ${m.x.toFixed(1)},${(m.y + m.h * 1.1).toFixed(1)} ${(m.x - m.w * 1.05).toFixed(1)},${m.y.toFixed(1)}`}
                fill={mixHex(m.fill, '#151b23', 0.32)}
                stroke="rgba(6, 10, 16, 0.8)"
                stroke-width="0.9"
                opacity="0.9"
              />
            </g>
          {/if}
        {/if}
      {/each}
    </svg>

    {#if hoverTile && !dragging}
      <div class="tooltip glass" style={`left:${Math.min(hoverX + 16, Math.max(10, width - 270))}px; top:${Math.max(8, Math.min(hoverY + 14, height - 130))}px`}>
        {#each hoverLines(hoverTile) as line, i}
          <div class:tiny={i > 0} class:muted={i > 0} class:strong={i === 0}>{line}</div>
        {/each}
      </div>
    {/if}
  {:else}
    <div class="map-loading muted">Карта загружается…</div>
  {/if}
</div>

<style>
  .map-wrap { position: relative; width: 100%; height: 100%; overflow: hidden; border-radius: 14px; user-select: none; background: radial-gradient(ellipse at 50% 42%, rgba(28, 42, 58, 0.55), rgba(7, 10, 15, 0.86) 72%); }
  svg { display: block; cursor: grab; user-select: none; touch-action: none; }
  svg.dragging { cursor: grabbing; }
  svg.ordering { cursor: crosshair; }
  svg.order-good { cursor: pointer; }
  svg.order-bad { cursor: not-allowed; }
  .route-line { animation: routePulse 1.6s ease-in-out infinite; }
  .bad-target { animation: badTargetPulse 0.9s ease-in-out infinite; }
  @keyframes badTargetPulse { 0%, 100% { opacity: 0.8; } 50% { opacity: 1; } }
  .tile { transition: filter 0.12s ease; }
  .tile.hovered { filter: brightness(1.15); }
  .wave { animation: waveShift 4.5s ease-in-out infinite; }
  .river-flow { animation: riverFlow 3.8s linear infinite; opacity: 0.72; }
  .marker { transition: transform 0.15s ease; }
  .avatar-halo { animation: avatarPulse 1.8s ease-in-out infinite; }
  @keyframes avatarPulse { 0%, 100% { opacity: 0.6; } 50% { opacity: 1; } }
  .marker.selected rect { animation: pulseGold 2s ease-in-out infinite; }
  .unrest-dot { animation: pulseDot 1.6s ease-in-out infinite; }
  .weather { animation: weatherPulse 4.5s ease-in-out infinite; }
  .route-hex { animation: routePulse 1.6s ease-in-out infinite; }
  .wonder-mark { filter: drop-shadow(0 0 3px rgba(246, 205, 114, 0.8)); }
  .battle-mark { animation: battlePulse 1.5s ease-in-out infinite; }
  @keyframes battlePulse { 0%, 100% { opacity: 0.78; } 50% { opacity: 1; } }
  .map-mode { position: absolute; top: 10px; right: 10px; z-index: 6; display: flex; gap: 4px; padding: 4px; border-radius: 11px; background: rgba(10, 17, 28, 0.72); border: 1px solid var(--border); backdrop-filter: blur(8px); }
  .map-mode button { border: 1px solid transparent; background: transparent; color: var(--muted); font-size: 11.5px; font-weight: 800; letter-spacing: 0.02em; padding: 4px 10px; border-radius: 8px; cursor: pointer; transition: all 0.15s ease; }
  .map-mode button:hover { color: var(--text); border-color: var(--border-strong); }
  .map-mode button.active { background: var(--primary-soft); border-color: rgba(63, 182, 168, 0.5); color: var(--primary-hi); }
  .own-border { filter: drop-shadow(0 0 3px rgba(116, 242, 224, 0.8)); }
  .map-legend { position: absolute; left: 12px; bottom: 10px; z-index: 6; display: flex; align-items: center; gap: 7px; padding: 5px 10px; border-radius: 10px; background: rgba(10, 17, 28, 0.72); border: 1px solid var(--border); backdrop-filter: blur(8px); font-size: 11px; font-weight: 700; color: var(--muted); pointer-events: none; }
  .own-line { width: 20px; height: 3px; border-radius: 2px; background: #8ff6e6; box-shadow: 0 0 7px rgba(116, 242, 224, 0.9); }
  .other-line { width: 20px; height: 3px; border-radius: 2px; background: linear-gradient(90deg, #ffffff, #a9bfd2); opacity: 0.85; margin-left: 8px; }
  @keyframes pulseDot { 0%, 100% { opacity: 0.65; } 50% { opacity: 1; } }
  @keyframes weatherPulse { 0%, 100% { opacity: 0.72; } 50% { opacity: 1; } }
  @keyframes routePulse { 0%, 100% { stroke-opacity: 0.65; } 50% { stroke-opacity: 1; } }
  @keyframes waveShift { 0%, 100% { transform: translateX(-1.2px); opacity: 0.45; } 50% { transform: translateX(1.2px); opacity: 0.8; } }
  @keyframes riverFlow { from { stroke-dashoffset: 0; } to { stroke-dashoffset: -28; } }
  .tooltip { position: absolute; z-index: 5; pointer-events: none; padding: 9px 12px; border-radius: 11px; display: flex; flex-direction: column; gap: 3px; min-width: 170px; max-width: 270px; }
  .map-loading { height: 100%; display: flex; align-items: center; justify-content: center; }
</style>
