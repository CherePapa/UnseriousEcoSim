<script lang="ts">
  import { Compass, ChevronDown, ChevronUp, ArrowRight, Check, Circle, Award } from 'lucide-svelte';

  export let mentor: any = null;
  export let onopen: (name: string, payload?: any) => void = () => {};

  let expanded = false;
  $: tasks = mentor?.tasks || [];
  $: total = mentor?.total || 0;
  $: done = mentor?.done || 0;
  $: current = tasks.find((t: any) => !t.done) || null;
  $: visible = !!mentor && total > 0 && done < total;

  function act(t: any) {
    if (t?.window) onopen(t.window, t.payload || null);
  }
</script>

{#if visible}
  <div class="mentor glass" class:open={expanded}>
    <div class="mentor-row">
      <div class="mentor-head" title="Первые шаги: что сделать в начале партии">
        <Compass size={15} />
        <span class="m-label">Наставник</span>
        <span class="m-count">{done}/{total}</span>
        <div class="m-progress"><i style={`width:${total ? Math.round((done / total) * 100) : 0}%`} /></div>
      </div>
      {#if current}
        <div class="mentor-current">
          <div class="m-text">
            <b>{current.title}</b>
            <span class="tiny muted m-desc">{current.text}</span>
          </div>
          {#if current.window}
            <button class="btn primary small m-act" on:click={() => act(current)} title={current.text}>
              {current.action || 'Открыть'} <ArrowRight size={12} />
            </button>
          {/if}
        </div>
      {/if}
      <button class="btn ghost small m-toggle" on:click={() => (expanded = !expanded)} title={expanded ? 'Свернуть список первых шагов' : 'Показать все первые шаги'}>
        {#if expanded}<ChevronUp size={14} /> Свернуть{:else}<ChevronDown size={14} /> Все шаги{/if}
      </button>
    </div>
    {#if expanded}
      <div class="mentor-list">
        {#each tasks as t (t.id)}
          <div class="m-task" class:done={t.done} class:current={current && current.id === t.id}>
            <span class="m-ico">
              {#if t.done}<Check size={13} />{:else}<Circle size={11} />{/if}
            </span>
            <div class="m-task-text">
              <b>{t.title}</b>
              <span class="tiny muted">{t.text}</span>
              {#if t.done && t.claimed}<span class="tiny gold-text">+{Math.round(t.reward || 0)} смеха</span>{/if}
            </div>
            {#if !t.done && t.window}
              <button class="btn small m-act" on:click={() => act(t)}>{t.action || 'Открыть'} <ArrowRight size={12} /></button>
            {/if}
          </div>
        {/each}
        <div class="m-foot tiny muted">
          <Award size={12} /> За каждую задачу — +5 смеха, за все первые шаги — ещё +10.
        </div>
      </div>
    {/if}
  </div>
{/if}

<style>
  .mentor { padding: 6px 9px; flex-shrink: 0; min-width: 0; border-color: rgba(232, 178, 74, 0.32); background: linear-gradient(100deg, rgba(232, 178, 74, 0.07), rgba(15, 23, 36, 0.5) 55%); }
  .mentor-row { display: flex; align-items: center; gap: 10px; min-width: 0; }
  .mentor-head { display: inline-flex; align-items: center; gap: 6px; padding: 4px 9px; border-radius: 10px; border: 1px solid rgba(232, 178, 74, 0.35); background: rgba(232, 178, 74, 0.09); color: #ffe1a1; font-weight: 800; font-size: 11.5px; white-space: nowrap; flex-shrink: 0; }
  .m-count { min-width: 30px; text-align: center; padding: 0 5px; height: 18px; line-height: 18px; border-radius: 99px; background: rgba(232, 178, 74, 0.9); color: #1a1204; font-size: 10.5px; font-weight: 800; }
  .m-progress { width: 46px; height: 5px; border-radius: 99px; background: rgba(255, 255, 255, 0.12); overflow: hidden; }
  .m-progress i { display: block; height: 100%; border-radius: 99px; background: linear-gradient(90deg, #f2c35f, #4ccbbd); transition: width 0.25s ease; }
  .mentor-current { display: flex; align-items: center; gap: 9px; flex: 1; min-width: 0; padding-left: 4px; }
  .m-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .m-text b { font-size: 12px; line-height: 1.25; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .m-desc { display: -webkit-box; -webkit-line-clamp: 1; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.3; }
  .m-act { flex-shrink: 0; padding: 5px 8px; font-size: 10.5px; gap: 4px; }
  .m-toggle { flex-shrink: 0; padding: 5px 8px; font-size: 10.5px; gap: 4px; color: var(--muted); }
  .mentor-list { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 6px; margin-top: 8px; padding-top: 8px; border-top: 1px dashed var(--border); max-height: 250px; overflow-y: auto; }
  .m-task { display: flex; align-items: flex-start; gap: 7px; padding: 6px 8px; border-radius: 10px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); min-width: 0; }
  .m-task.current { border-color: rgba(232, 178, 74, 0.55); background: rgba(232, 178, 74, 0.08); }
  .m-task.done { opacity: 0.72; }
  .m-task.done .m-ico { color: #7de3b4; }
  .m-ico { flex-shrink: 0; display: inline-flex; margin-top: 2px; color: var(--accent); }
  .m-task-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .m-task-text b { font-size: 11.5px; line-height: 1.25; }
  .m-task-text .tiny { line-height: 1.3; }
  .m-task .m-act { flex-shrink: 0; padding: 4px 7px; font-size: 10px; }
  .m-foot { grid-column: 1 / -1; display: inline-flex; align-items: center; gap: 5px; padding: 2px 4px; }
  @media (max-width: 1100px) {
    .m-desc { -webkit-line-clamp: 1; }
    .m-label { display: none; }
  }
</style>
