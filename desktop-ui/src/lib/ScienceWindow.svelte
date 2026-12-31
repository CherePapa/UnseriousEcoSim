<script lang="ts">
  import { onMount } from 'svelte';
  import { FlaskConical, Atom, Dna, Search, Check, Lock, Beaker, Sparkles, Clock, ChevronRight, Star, ListOrdered, X } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import { api, formatNumber } from './api';

  export let state: any;
  export let onclose: () => void;

  let data: any = null;
  let tab = 'tech';
  let selectedTech: any = null;
  let selectedMut: any = null;
  let mutFilter = 'all';
  let search = '';
  let busy = false;
  let lastDay = state?.day ?? 0;
  let lastResearch = state?.research?.id ?? '';

  async function reload() {
    try {
      const prevTechId = selectedTech?.id;
      const prevMutId = selectedMut?.id;
      data = await api.getScience();
      if (prevTechId) {
        selectedTech = findTech(prevTechId) || selectedTech;
      }
      if (prevMutId) {
        selectedMut = data.mutations.find((m: any) => m.id === prevMutId) || selectedMut;
      }
    } catch (e) { console.error(e); }
  }
  function allNodes(d: any): any[] {
    if (!d) return [];
    const nodes: any[] = [...(d.anchors || [])];
    for (const b of d.branches || []) nodes.push(...b.stages);
    for (const m of d.mutations || []) if (m.stages) nodes.push(...m.stages);
    return nodes;
  }
  function findTech(id: string): any {
    return allNodes(data).find((n: any) => n.id === id) || null;
  }
  let nameMap: Record<string, string> = {};
  $: {
    const map: Record<string, string> = {};
    for (const n of allNodes(data)) map[n.id] = n.name;
    for (const m of data?.mutations || []) map[m.id] = m.name;
    nameMap = map;
  }
  function tname(id: string): string {
    return nameMap[id] || id;
  }

  onMount(async () => {
    lastDay = state?.day ?? 0;
    lastResearch = state?.research?.id ?? '';
    await reload();
    if (data) {
      if (data.research) selectedTech = findTech(data.research);
      if (!selectedTech && data.recommended) selectedTech = findTech(data.recommended.id);
      if (!selectedTech && data.anchors?.length) selectedTech = data.anchors[0];
    }
  });
  $: if (state?.day !== undefined && (state.day !== lastDay || (state.research?.id ?? '') !== lastResearch)) {
    lastDay = state.day;
    lastResearch = state.research?.id ?? '';
    if (data) reload();
  }

  async function research(id: string) {
    if (busy) return;
    busy = true;
    try { await api.setResearch(id); } catch (e) { console.error(e); }
    busy = false;
    await reload();
  }

  async function queueTech(id: string) {
    if (busy) return;
    busy = true;
    try { await api.queueResearch(id); } catch (e) { console.error(e); }
    busy = false;
    await reload();
  }

  async function unqueueTech(id: string) {
    if (busy) return;
    busy = true;
    try { await api.unqueueResearch(id); } catch (e) { console.error(e); }
    busy = false;
    await reload();
  }

  $: queuedIds = new Set<string>(data?.queue || []);
  $: selectedQueued = !!(selectedTech && queuedIds.has(selectedTech.id));

  async function resolveInv(id: string, accept: boolean) {
    if (busy) return;
    busy = true;
    try { await api.resolveInvention(id, accept); } catch (e) { console.error(e); }
    busy = false;
    await reload();
  }

  function invLabel(s: string): string {
    switch (s) {
      case 'known': return 'ждёт решения';
      case 'implemented': return 'внедрено';
      case 'archived': return 'в архиве';
      default: return 'ещё не изобретено';
    }
  }

  function stateLabel(s: string): string {
    switch (s) {
      case 'known': return 'изучено';
      case 'research': return 'исследуется';
      case 'available': return 'доступно';
      default: return 'закрыто';
    }
  }
  function pickTech(n: any) {
    selectedTech = n;
    if (!n) return;
  }
  const mutFilters = [
    { id: 'all', label: 'Все' },
    { id: 'known', label: 'Найденные' },
    { id: 'available', label: 'Готовы проявиться' },
    { id: 'locked', label: 'Закрытые' },
  ];
  $: visibleMutations = !data ? [] : data.mutations.filter((m: any) => {
    if (mutFilter !== 'all' && m.state !== mutFilter) return false;
    if (search && !(m.name + ' ' + m.description).toLowerCase().includes(search.toLowerCase())) return false;
    return true;
  });
  $: if (data && !selectedMut) {
    selectedMut = data.mutations.find((m: any) => m.state === 'known') || data.mutations[0] || null;
  }
</script>

<WindowShell title="Наука и мутации" width={1180} height={800} {onclose}
  tabs={[{ id: 'tech', label: 'Древо технологий' }, { id: 'mut', label: 'Древо мутаций' }, { id: 'inv', label: 'Лаборатория абсурда' }]} activeTab={tab} ontab={(id) => (tab = id)}>
  <svelte:fragment slot="icon"><FlaskConical size={20} /></svelte:fragment>

  {#if !data}
    <div class="muted">Загрузка…</div>
  {:else if tab === 'tech'}
    <div class="science">
      <div class="tree-pane">
        <div class="top-strip">
          <span class="chip teal">Изучено: {data.techCount} / {data.techTotal}</span>
          <span class="chip gold"><Beaker size={12} /> {data.rate.toFixed(1)} очк./день</span>
          <span class="chip">{data.era}</span>
          <button class="chip auto-chip" class:teal={state?.settings?.autoResearch}
            title={state?.settings?.autoResearch ? 'Гусиный советник сам выбирает исследование, пока вы не выбрали своё. Нажмите, чтобы выбрать науку вручную.' : 'Наука выбирается вручную. Нажмите, чтобы советник снова подбирал исследования.'}
            on:click={() => api.setAutoResearch(!(state?.settings?.autoResearch ?? true))}>
            <Sparkles size={12} /> автовыбор: {(state?.settings?.autoResearch ?? true) ? 'вкл' : 'выкл'}
          </button>
          <div class="spacer" />
          <span class="tiny muted">Кликните узел, чтобы увидеть описание и открыть исследование</span>
        </div>
        {#if !data.research && data.recommended}
          <div class="rec-banner">
            <span class="rec-ico"><Sparkles size={15} /></span>
            <div class="grow">
              <b>Наука простаивает — советник рекомендует «{data.recommended.name}»</b>
              <div class="tiny muted">{data.recommended.description} · {Math.round(data.recommended.cost)} очков{data.recommended.setsEra ? ' · открывает новую эпоху' : ''}</div>
            </div>
            <button class="btn primary small" disabled={busy} on:click={() => research(data.recommended.id)}><FlaskConical size={14} /> Исследовать</button>
          </div>
        {/if}
        {#if data.queue?.length}
          <div class="queue-strip">
            <span class="tiny muted"><ListOrdered size={12} /> Очередь исследований:</span>
            {#each data.queue as id, idx (id)}
              <span class="chip tiny teal queue-chip">{idx + 1}. {tname(id)}
                <button class="q-x" title="Убрать из очереди" disabled={busy} on:click={() => unqueueTech(id)}><X size={11} /></button>
              </span>
            {/each}
          </div>
        {/if}
        <div class="scroll-y tree-scroll">
          <div class="section-label"><Star size={13} /> ОПОРНЫЕ ВЕХИ ЭПОХ</div>
          <div class="anchors">
            {#each data.anchors as a (a.id)}
              <button class="anchor-node s-{a.state}" class:selected={selectedTech?.id === a.id} class:recommended={!data.research && data.recommended?.id === a.id} class:queued={queuedIds.has(a.id)} on:click={() => pickTech(a)} title={`${a.name} · ${a.era} · ${a.cost} очков${!data.research && data.recommended?.id === a.id ? ' · совет наставника' : ''}${queuedIds.has(a.id) ? ' · в очереди' : ''}`}>
                <span class="anchor-dot"></span>
                <span class="anchor-name">{a.name}</span>
                <span class="anchor-era">{a.era}</span>
              </button>
            {/each}
          </div>

          <div class="section-label mt12"><Dna size={13} /> ВЕТКИ ЗНАНИЙ</div>
          {#each data.branches as b (b.id)}
            <div class="branch-row">
              <div class="branch-title" title={b.title}>{b.title}</div>
              <div class="chain">
                {#each b.stages as st, i (st.id)}
                  {#if i > 0}<span class="link" class:done={b.stages[i - 1].state === 'known'}></span>{/if}
                  <button class="stage-node s-{st.state}" class:selected={selectedTech?.id === st.id} class:recommended={!data.research && data.recommended?.id === st.id} class:queued={queuedIds.has(st.id)} on:click={() => pickTech(st)} title={`${st.name} · ${st.era} · ${st.cost} очков${queuedIds.has(st.id) ? ' · в очереди' : ''}`}>
                    {#if st.state === 'known'}<Check size={13} />{:else if st.state === 'research'}<Clock size={13} />{:else}{st.tier}{/if}
                  </button>
                {/each}
              </div>
            </div>
          {/each}
          <div class="legend-row">
            <span><i class="dot s-known"></i> изучено</span>
            <span><i class="dot s-available"></i> доступно</span>
            <span><i class="dot s-research"></i> исследуется</span>
            <span><i class="dot s-locked"></i> закрыто</span>
          </div>
        </div>
      </div>

      <aside class="detail-pane">
        {#if selectedTech}
          <div class="kicker">{selectedTech.isMutation ? 'МУТИРОВАННАЯ ТЕХНОЛОГИЯ' : 'ТЕХНОЛОГИЯ'}</div>
          <h3>{selectedTech.name}</h3>
          <div class="row wrap mt8">
            <span class="chip gold">{selectedTech.era}</span>
            <span class="chip">{Math.round(selectedTech.cost)} очков</span>
            <span class="chip st-chip s-{selectedTech.state}">{stateLabel(selectedTech.state)}</span>
          </div>
          <p class="small muted mt8 pre-wrap">{selectedTech.description}</p>
          {#if selectedTech.mods}
            <div class="panel mt12">
              <div class="panel-title">Что даёт</div>
              <div class="small">{selectedTech.mods}</div>
            </div>
          {/if}
          {#if selectedTech.requires?.length || selectedTech.requiresMutations?.length}
            <div class="panel mt8">
              <div class="panel-title">Требуется</div>
              {#each selectedTech.requires || [] as r}
                <div class="req-line"><span>{tname(r)}</span><span class="tiny muted">{findTech(r)?.state === 'known' ? '✓' : ''}</span></div>
              {/each}
              {#each selectedTech.requiresMutations || [] as m}
                <div class="req-line"><span class="teal-text">Мутация «{tname(m)}»</span></div>
              {/each}
            </div>
          {/if}
          {#if selectedTech.leadsTo?.length}
            <div class="panel mt8">
              <div class="panel-title">Ведёт к</div>
              <div class="small muted">{selectedTech.leadsTo.slice(0, 8).join(', ')}{selectedTech.leadsTo.length > 8 ? '…' : ''}</div>
            </div>
          {/if}
          {#if selectedTech.setsEra}
            <div class="panel mt8"><div class="panel-title">Эпоха</div><div class="small">Открывает новую эпоху: <b class="gold-text">{selectedTech.setsEra}</b></div></div>
          {/if}
          <div class="detail-action">
            {#if selectedTech.state === 'available'}
              <div class="row wrap">
                <button class="btn primary" disabled={busy} on:click={() => research(selectedTech.id)}><FlaskConical size={16} /> Исследовать</button>
                {#if selectedQueued}
                  <button class="btn ghost" disabled={busy} on:click={() => unqueueTech(selectedTech.id)}><X size={14} /> Убрать из очереди</button>
                {:else}
                  <button class="btn ghost" disabled={busy} on:click={() => queueTech(selectedTech.id)}><ListOrdered size={14} /> В очередь</button>
                {/if}
              </div>
            {:else if selectedTech.state === 'research'}
              <button class="btn gold" disabled><Clock size={16} /> Исследуется…</button>
            {:else if selectedTech.state === 'known'}
              <button class="btn ghost" disabled><Check size={16} /> Уже изучено</button>
            {:else}
              <button class="btn ghost" disabled><Lock size={16} /> Закрыто</button>
            {/if}
          </div>
        {:else}
          <div class="muted small">Выберите технологию на древе, чтобы увидеть подробности.</div>
        {/if}
      </aside>
    </div>
  {:else if tab === 'mut'}
    <div class="science">
      <div class="tree-pane">
        <div class="top-strip">
          <span class="chip teal">Найдено мутаций: {data.mutFound} / {data.mutTotal}</span>
          <div class="spacer" />
          <div class="search-box"><Search size={14} /><input type="text" placeholder="Поиск мутации…" bind:value={search} /></div>
        </div>
        <div class="row wrap mt8 mb8">
          {#each mutFilters as f}
            <button class="pill" class:active={mutFilter === f.id} on:click={() => (mutFilter = f.id)}>{f.label}</button>
          {/each}
        </div>
        <div class="mut-grid scroll-y">
          {#each visibleMutations as m (m.id)}
            <button class="mut-card s-{m.state}" class:selected={selectedMut?.id === m.id} on:click={() => (selectedMut = m)}>
              <div class="row">
                <span class="mut-icon"></span>
                <div class="grow"><b>{m.name}</b><div class="tiny muted">шанс {m.chance}% в день</div></div>
                <span class="chip tiny st-chip s-{m.state}">{m.state === 'known' ? 'найдена' : m.state === 'available' ? 'готова' : 'закрыта'}</span>
              </div>
              <p class="tiny muted mt4 mut-desc">{m.description}</p>
              <div class="row mt4">
                {#each m.stages || [] as st}
                  <span class="stage-pip s-{st.state}">{st.tier}</span>
                {/each}
              </div>
            </button>
          {/each}
          {#if visibleMutations.length === 0}<div class="muted small empty">Мутаций не найдено.</div>{/if}
        </div>
      </div>
      <aside class="detail-pane">
        {#if selectedMut}
          <div class="kicker">МУТАЦИЯ · {selectedMut.state === 'known' ? 'НАЙДЕНА' : selectedMut.state === 'available' ? 'ГОТОВА ПРОЯВИТЬСЯ' : 'ЗАКРЫТА'}</div>
          <h3>{selectedMut.name}</h3>
          <p class="small muted mt8 pre-wrap">{selectedMut.description}</p>
          {#if selectedMut.mods}
            <div class="panel mt12"><div class="panel-title">Что даёт</div><div class="small">{selectedMut.mods}</div></div>
          {/if}
          <div class="panel mt8">
            <div class="panel-title">Как появиться</div>
            <div class="small">{selectedMut.conditions}</div>
            {#if selectedMut.parents?.length}
              <div class="tiny muted mt4">Гибрид: нужны мутации {selectedMut.parents.map(tname).join(' + ')}</div>
            {/if}
          </div>
          <div class="panel mt8">
            <div class="panel-title">Ступени мутированных технологий</div>
            {#each selectedMut.stages || [] as st}
              <div class="mut-stage">
                <div class="grow">
                  <div class="small"><b>{st.name}</b></div>
                  <div class="tiny muted">{st.era} · {Math.round(st.cost)} очков · {stateLabel(st.state)}</div>
                  {#if st.mods}<div class="tiny teal-text mt4">{st.mods}</div>{/if}
                </div>
                {#if st.state === 'available'}
                  <button class="btn primary small" disabled={busy} on:click={() => research(st.id)}>Исследовать</button>
                  {#if queuedIds.has(st.id)}
                    <button class="btn ghost small" disabled={busy} title="Убрать из очереди" on:click={() => unqueueTech(st.id)}><X size={12} /></button>
                  {:else}
                    <button class="btn ghost small" disabled={busy} title="В очередь исследований" on:click={() => queueTech(st.id)}><ListOrdered size={12} /></button>
                  {/if}
                {:else if st.state === 'research'}<span class="chip gold tiny">идёт</span>
                {:else if st.state === 'known'}<span class="chip green tiny">изучено</span>
                {:else}<span class="chip tiny"><Lock size={11} /></span>{/if}
              </div>
            {:else}
              <div class="small muted">У этой мутации нет собственных ступеней технологий.</div>
            {/each}
          </div>
        {:else}
          <div class="muted small">Выберите мутацию слева.</div>
        {/if}
      </aside>
    </div>
  {:else}
    <div class="inv-pane">
      <div class="top-strip">
        <span class="chip gold"><Beaker size={12} /> Очки абсурда: {Math.round(data.inventionPoints || 0)} / {Math.round(data.inventionThreshold || 90)}</span>
        <span class="chip teal">Внедрено: {data.inventionDone || 0}</span>
        <span class="chip">В архиве: {data.inventionArchived || 0}</span>
        {#if (data.inventionKnown || 0) > 0}<span class="chip gold"><Sparkles size={12} /> Ждут решения: {data.inventionKnown}</span>{/if}
        {#if (data.inventionCooldown || 0) > 0}<span class="chip"><Clock size={12} /> Следующее открытие через {data.inventionCooldown} дн.</span>{/if}
        <div class="spacer" />
        <span class="tiny muted">Очки абсурда копятся из науки (20% от очков исследования). Игрок сам решает, внедрять ли изобретение или сдать его в архив курьёзов.</span>
      </div>
      <div class="inv-progress mt8"><div class="bar gold"><i style={`width:${Math.min(100, ((data.inventionPoints || 0) / (data.inventionThreshold || 90)) * 100)}%`} /></div></div>
      <div class="inv-grid mt10 scroll-y">
        {#each data.inventions || [] as inv (inv.id)}
          <div class="inv-card s-{inv.state}">
            <div class="row">
              <div class="grow">
                <b>{inv.title}</b>
                <div class="tiny muted">{inv.minEra}</div>
              </div>
              <span class="chip tiny st-chip s-{inv.state}">{invLabel(inv.state)}</span>
            </div>
            <p class="tiny muted mt6">{inv.description}</p>
            <div class="tiny muted mt4">{inv.quirk}</div>
            <div class="tiny teal-text mt6">{inv.effect}</div>
            {#if inv.state === 'known'}
              <div class="row mt8">
                <button class="btn small primary" disabled={busy} on:click={() => resolveInv(inv.id, true)}><Check size={13} /> Внедрить (+{Math.round(inv.laugh)})</button>
                <button class="btn small ghost" disabled={busy} on:click={() => resolveInv(inv.id, false)}><Lock size={12} /> В архив (+{Math.round(inv.archiveLaugh)})</button>
              </div>
            {:else if inv.state === 'implemented'}
              <div class="tiny green-text mt8">✓ Внедрено и работает</div>
            {:else if inv.state === 'archived'}
              <div class="tiny muted mt8">Сдано в архив курьёзов</div>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/if}
</WindowShell>

<style>
  .auto-chip { cursor: pointer; font-family: inherit; transition: filter 0.15s ease; }
  .auto-chip:hover { filter: brightness(1.15); }
  .science { display: flex; gap: 14px; height: 100%; min-height: 0; }
  .tree-pane { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .detail-pane { width: 300px; flex-shrink: 0; border-left: 1px solid var(--border); padding-left: 14px; overflow-y: auto; display: flex; flex-direction: column; }
  .top-strip { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; flex-shrink: 0; }
  .tree-scroll { flex: 1; min-height: 0; overflow-y: auto; padding-right: 6px; margin-top: 10px; }
  .section-label { display: flex; align-items: center; gap: 6px; font-size: 10px; font-weight: 800; letter-spacing: 0.12em; color: var(--primary); margin-bottom: 8px; }
  .anchors { display: flex; flex-wrap: wrap; gap: 7px; }
  .anchor-node { display: flex; flex-direction: column; align-items: flex-start; gap: 1px; padding: 7px 11px 7px 20px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); cursor: pointer; color: var(--text); position: relative; text-align: left; transition: all 0.15s ease; }
  .anchor-node:hover { border-color: var(--border-strong); transform: translateY(-1px); }
  .anchor-dot { position: absolute; left: 8px; top: 50%; transform: translateY(-50%); width: 7px; height: 7px; border-radius: 50%; background: #4b5d75; }
  .anchor-node.s-known .anchor-dot { background: #5ed39b; box-shadow: 0 0 8px rgba(94, 211, 155, 0.7); }
  .anchor-node.s-available .anchor-dot { background: #4ccbbd; box-shadow: 0 0 8px rgba(76, 203, 189, 0.8); }
  .anchor-node.s-research .anchor-dot { background: #f2c35f; box-shadow: 0 0 8px rgba(242, 195, 95, 0.85); }
  .anchor-node.s-available { border-color: rgba(63, 182, 168, 0.45); }
  .anchor-node.s-research { border-color: rgba(232, 178, 74, 0.6); background: var(--accent-soft); }
  .anchor-node.s-known { border-color: rgba(94, 211, 155, 0.3); }
  .anchor-node.selected { box-shadow: 0 0 0 1.5px var(--accent), 0 6px 18px rgba(232, 178, 74, 0.2); }
  .anchor-node.recommended, .stage-node.recommended { outline: 2px solid rgba(76, 203, 189, 0.85); outline-offset: 1px; box-shadow: 0 0 16px rgba(76, 203, 189, 0.25); }
  .anchor-node.queued, .stage-node.queued { box-shadow: inset 0 -3px 0 rgba(76, 203, 189, 0.95), 0 0 10px rgba(76, 203, 189, 0.25); }
  .queue-strip { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; margin-top: 8px; padding: 6px 8px; border-radius: 10px; border: 1px dashed rgba(76, 203, 189, 0.4); background: rgba(76, 203, 189, 0.05); }
  .queue-strip .tiny { display: inline-flex; align-items: center; gap: 4px; }
  .queue-chip { display: inline-flex; align-items: center; gap: 4px; }
  .q-x { display: inline-flex; align-items: center; justify-content: center; background: transparent; border: none; color: inherit; cursor: pointer; padding: 0 1px; opacity: 0.8; }
  .q-x:hover { opacity: 1; color: #ffd7d7; }
  .rec-banner { display: flex; align-items: center; gap: 10px; margin: 8px 0 4px; padding: 8px 10px; border-radius: 11px; border: 1px solid rgba(76, 203, 189, 0.5); background: linear-gradient(100deg, rgba(76, 203, 189, 0.14), rgba(232, 178, 74, 0.08)); }
  .rec-banner b { font-size: 12.5px; }
  .rec-ico { display: inline-flex; color: var(--primary-hi); flex-shrink: 0; }
  .anchor-name { font-size: 12px; font-weight: 800; white-space: nowrap; }
  .anchor-era { font-size: 10px; color: var(--muted-2); }
  .branch-row { display: flex; align-items: center; gap: 10px; padding: 5px 6px; border-radius: 10px; }
  .branch-row:hover { background: rgba(255, 255, 255, 0.03); }
  .branch-title { width: 142px; flex-shrink: 0; font-size: 11.5px; font-weight: 800; color: var(--muted); line-height: 1.2; }
  .chain { display: flex; align-items: center; gap: 3px; }
  .link { width: 6px; height: 2px; background: rgba(130, 160, 195, 0.22); border-radius: 2px; flex-shrink: 0; }
  .link.done { background: rgba(94, 211, 155, 0.65); }
  .stage-node { width: 31px; height: 31px; border-radius: 9px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.035); color: var(--muted-2); font-size: 11px; font-weight: 800; cursor: pointer; display: flex; align-items: center; justify-content: center; transition: all 0.14s ease; flex-shrink: 0; }
  .stage-node:hover { transform: translateY(-2px) scale(1.06); border-color: var(--border-strong); color: var(--text); }
  .stage-node.s-known { background: linear-gradient(180deg, #2f9e72, #237a57); border-color: rgba(120, 235, 185, 0.5); color: #eafff5; }
  .stage-node.s-available { background: rgba(63, 182, 168, 0.14); border-color: rgba(76, 203, 189, 0.75); color: #8ff0e5; box-shadow: 0 0 10px rgba(63, 182, 168, 0.25); }
  .stage-node.s-research { background: linear-gradient(180deg, #f2c35f, #d49a32); border-color: rgba(255, 230, 160, 0.8); color: #2a1b03; animation: pulseGold 1.8s ease-in-out infinite; }
  .stage-node.selected { outline: 2px solid var(--accent); outline-offset: 1px; }
  .legend-row { display: flex; gap: 16px; margin-top: 12px; font-size: 11px; color: var(--muted); }
  .legend-row .dot { width: 8px; height: 8px; margin-right: 4px; }
  .legend-row .s-known { background: #3fbd8a; }
  .legend-row .s-available { background: #4ccbbd; }
  .legend-row .s-research { background: #f2c35f; }
  .legend-row .s-locked { background: #43536a; }
  .kicker { font-size: 10px; font-weight: 800; letter-spacing: 0.12em; color: var(--primary); }
  h3 { font-family: var(--font-display); font-size: 19px; line-height: 1.2; margin-top: 6px; }
  .st-chip.s-known { color: var(--green); border-color: rgba(94, 211, 155, 0.35); background: rgba(94, 211, 155, 0.1); }
  .st-chip.s-available { color: var(--primary-hi); border-color: rgba(63, 182, 168, 0.4); background: var(--primary-soft); }
  .st-chip.s-research { color: var(--accent); border-color: rgba(232, 178, 74, 0.4); background: var(--accent-soft); }
  .req-line { display: flex; justify-content: space-between; font-size: 12px; padding: 2px 0; }
  .detail-action { margin-top: auto; padding-top: 14px; position: sticky; bottom: 0; }
  .detail-action :global(.btn) { width: 100%; height: 42px; }
  .detail-action .row { gap: 6px; flex-wrap: nowrap; }
  .detail-action .row :global(.btn) { width: auto; flex: 1 1 0; height: 42px; padding-left: 8px; padding-right: 8px; font-size: 12px; }
  .search-box { display: flex; align-items: center; gap: 6px; padding: 5px 10px; border-radius: 9px; border: 1px solid var(--border); background: rgba(0, 0, 0, 0.2); color: var(--muted); }
  .search-box input { background: transparent; border: none; outline: none; color: var(--text); font-size: 12.5px; width: 190px; }
  .pill { border: 1px solid var(--border); background: rgba(255, 255, 255, 0.03); color: var(--muted); border-radius: 99px; padding: 4px 11px; font-size: 12px; font-weight: 700; cursor: pointer; transition: all 0.15s ease; }
  .pill:hover { color: var(--text); border-color: var(--border-strong); }
  .pill.active { background: var(--primary-soft); border-color: rgba(63, 182, 168, 0.5); color: var(--primary-hi); }
  .mut-grid { flex: 1; min-height: 0; overflow-y: auto; display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; align-content: start; padding-right: 4px; }
  .mut-card { text-align: left; padding: 10px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); cursor: pointer; color: var(--text); transition: all 0.15s ease; }
  .mut-card:hover { border-color: var(--border-strong); transform: translateY(-1px); }
  .mut-card.s-known { border-color: rgba(94, 211, 155, 0.32); background: rgba(94, 211, 155, 0.05); }
  .mut-card.s-available { border-color: rgba(63, 182, 168, 0.5); background: rgba(63, 182, 168, 0.07); }
  .mut-card.s-locked { opacity: 0.8; }
  .mut-card.selected { outline: 2px solid var(--accent); outline-offset: 1px; }
  .mut-icon { display: inline-block; width: 14px; height: 14px; margin-right: 6px; border-radius: 4px; background: linear-gradient(135deg, #4ccbbd, #a855f7); flex-shrink: 0; }
  .mut-card .row { align-items: flex-start; }
  .mut-desc { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
  .stage-pip { width: 20px; height: 6px; border-radius: 99px; background: #34445a; display: inline-block; }
  .stage-pip.s-known { background: #3fbd8a; }
  .stage-pip.s-available { background: #4ccbbd; }
  .stage-pip.s-research { background: #f2c35f; }
  .mut-stage { display: flex; align-items: center; gap: 8px; padding: 8px 0; border-top: 1px dashed var(--border); }
  .mut-stage:first-of-type { border-top: none; }
  .empty { grid-column: span 2; text-align: center; padding: 20px; }
  .inv-pane { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .inv-progress .bar { height: 7px; }
  .inv-grid { flex: 1; min-height: 0; overflow-y: auto; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 9px; align-content: start; padding-right: 4px; }
  .inv-card { padding: 11px 12px; border-radius: 12px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.028); display: flex; flex-direction: column; }
  .inv-card.s-known { border-color: rgba(232, 178, 74, 0.55); background: var(--accent-soft); }
  .inv-card.s-implemented { border-color: rgba(94, 211, 155, 0.35); background: rgba(94, 211, 155, 0.05); }
  .inv-card.s-unknown { opacity: 0.7; }
  .inv-card b { font-family: var(--font-display); font-size: 13.5px; }
  .st-chip.s-known { color: var(--accent); border-color: rgba(232, 178, 74, 0.4); background: var(--accent-soft); }
  .st-chip.s-implemented { color: var(--green); border-color: rgba(94, 211, 155, 0.35); background: rgba(94, 211, 155, 0.1); }
</style>
