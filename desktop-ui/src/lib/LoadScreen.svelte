<script lang="ts">
  import { ArrowLeft, FolderOpen, Trash2, Clock, Landmark, Save } from 'lucide-svelte';
  import { formatNumber } from './api';
  export let saves: any[] = [];
  export let onback: () => void;
  export let onload: (name: string) => void;
  export let ondelete: (name: string) => void;
  let confirmName = '';
</script>

<div class="page">
  <div class="page-head">
    <div>
      <div class="kicker">СОХРАНЕНИЯ</div>
      <h1>Загрузить игру</h1>
      <p class="muted">Выберите сохранение — показаны страна, эпоха, день и доход.</p>
    </div>
    <button class="btn" on:click={onback}><ArrowLeft size={16} /> Назад</button>
  </div>
  {#if saves.length === 0}
    <div class="empty glass"><Save size={34} /><div><b>Сохранений пока нет</b><p class="muted">Нажмите «Сохранить» в игре или F5 — сейв появится здесь.</p></div></div>
  {:else}
    <div class="list">
      {#each saves as s (s.fileName)}
        <div class="save glass" class:autosave={s.autosave}>
          <div class="save-icon"><FolderOpen size={18} /></div>
          <div class="grow">
            <div class="row wrap">
              <b class="save-label">{s.label}</b>
              {#if s.autosave}<span class="chip teal tiny">авто</span>{/if}
              {#if s.god}<span class="chip gold tiny" title="Сохранение режима бога: загрузится в экран «Божественная канцелярия»">режим бога</span>{/if}
              {#if s.legacy}<span class="chip gold tiny" title="Сейв старого формата (12.0–33.0) загрузится и автоматически мигрирует в 34.0; старые партии получают обычные нравы мира, династии, слои эпох, власть, пантеон, знамения небес, Индустриальную эру, Век тревог и Мировую арену при первом ходе">старый формат · мигрирует</span>{/if}
              {#if !s.valid}<span class="chip danger tiny">несовместимо</span>{/if}
            </div>
            <div class="row wrap meta">
              <span class="chip">{s.country || '—'}</span>
              {#if !s.god}<span class="chip">{s.era || '—'}</span>{/if}
              <span class="chip"><Clock size={12} /> день {s.day}</span>
              {#if !s.god}<span class="chip"><Landmark size={12} /> Доход {formatNumber(s.gdp)}</span>{/if}
            </div>
          </div>
          <div class="row actions">
            {#if confirmName === s.fileName}
              <span class="small danger-text">Удалить?</span>
              <button class="btn danger small" on:click={() => { confirmName = ''; ondelete(s.fileName); }}>Да</button>
              <button class="btn ghost small" on:click={() => (confirmName = '')}>Нет</button>
            {:else}
              <button class="btn ghost small" on:click={() => (confirmName = s.fileName)}><Trash2 size={14} /> Удалить</button>
              <button class="btn primary small" disabled={!s.valid} on:click={() => onload(s.fileName)}><FolderOpen size={14} /> Загрузить</button>
            {/if}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page { position: relative; z-index: 1; height: 100%; display: flex; flex-direction: column; padding: 28px 40px 24px; gap: 18px; }
  .page-head { display: flex; justify-content: space-between; align-items: flex-end; gap: 16px; }
  .kicker { font-size: 11px; font-weight: 800; letter-spacing: 0.16em; color: var(--primary-hi); margin-bottom: 6px; }
  h1 { font-size: 32px; font-weight: 700; }
  .page-head p { margin-top: 4px; }
  .list { display: flex; flex-direction: column; gap: 10px; overflow-y: auto; padding-right: 4px; max-width: 1000px; width: 100%; align-self: center; }
  .save { display: flex; align-items: center; gap: 14px; padding: 14px 16px; }
  .save.autosave { border-color: rgba(63, 182, 168, 0.3); }
  .save-icon { width: 38px; height: 38px; border-radius: 11px; background: var(--primary-soft); color: var(--primary-hi); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
  .save-label { font-size: 14px; }
  .meta { margin-top: 7px; gap: 6px; }
  .actions { flex-shrink: 0; }
  .empty { display: flex; align-items: center; gap: 16px; padding: 26px; max-width: 620px; margin: 40px auto; color: var(--muted); }
  .empty b { color: var(--text); font-size: 15px; }
</style>
