<script lang="ts">
  import { Swords, Shield, ScrollText, LogOut, Crown, Flag } from 'lucide-svelte';
  import WindowShell from './WindowShell.svelte';
  import CountryFlag from './CountryFlag.svelte';
  import { api, formatNumber, formatFloat } from './api';

  export let state: any;
  export let onclose: () => void;

  let busy = false;
  let lastMsg = '';
  $: b = state?.battle;

  async function act(fn: () => Promise<any>) {
    if (busy) return;
    busy = true;
    try {
      const res = await fn();
      lastMsg = res?.message || '';
    } catch (e) {
      lastMsg = String((e as any)?.message || e);
    }
    busy = false;
  }
  function moraleClass(v: number): string {
    return v >= 65 ? 'green' : v <= 35 ? 'danger' : 'gold';
  }
  function sideName(side: string): string {
    return side === 'attacker' ? 'атакующая сторона' : 'защитники';
  }
</script>

{#if b}
  <WindowShell title={`Битва за гекс (${b.q}; ${b.r}) · день ${b.days}/${b.maxDays}`} width={1080} height={800} {onclose}>
    <svelte:fragment slot="icon"><Swords size={20} /></svelte:fragment>

    <div class="battle-head">
      <div class="side panel" class:player={b.playerSide === 'attacker'}>
        <div class="row">
          <CountryFlag color={b.attackerColor} name={b.attackerName} id={b.attackerId} size={36} radius={7} />
          <div class="grow">
            <div class="row wrap"><b>{b.attackerName}</b>{#if b.playerSide === 'attacker'}<span class="chip teal tiny">ваша страна</span>{/if}</div>
            <div class="tiny muted">Атакует · тактика «{b.attackerTacticName}» · потери {b.attackerLosses}</div>
          </div>
        </div>
        <div class="row mt6">
          <span class="tiny muted">Сила: <b>{formatFloat(b.attackerPower, 0)}</b></span>
          <div class="spacer" />
          <span class="tiny">мораль: <b>{Math.round(b.attackerMorale)}/100</b></span>
        </div>
        <div class="bar mt4 {moraleClass(b.attackerMorale)}"><i style={`width:${Math.max(0, Math.min(100, b.attackerMorale))}%`} /></div>
        <div class="army-list mt6">
          {#each b.attackerArmies || [] as a (a.id)}
            <div class="army-line" class:reserve={!a.front}>
              <span class="chip tiny" class:gold={a.front}>{a.front ? 'фронт' : 'резерв'}</span>
              <b>{a.display || a.name}</b>
              <span class="muted">· {formatNumber(a.strength)}/{formatNumber(a.maxStrength)} чел.</span>
              <span class="muted">· мораль {Math.round(a.morale)}</span>
              {#if a.wins > 0}<span class="tiny gold-text">· побед {a.wins}</span>{/if}
            </div>
          {:else}<div class="tiny muted">Полков не осталось.</div>{/each}
        </div>
      </div>

      <div class="vs">
        <div class="vs-icon">⚔</div>
        <div class="tiny muted">день {b.days} из {b.maxDays}</div>
        <div class="tiny muted">фронт: {b.frontage}</div>
        <div class="tiny muted">{b.tileTitle}</div>
      </div>

      <div class="side panel" class:player={b.playerSide === 'defender'}>
        <div class="row">
          <CountryFlag color={b.defenderColor} name={b.defenderName} id={b.defenderId} size={36} radius={7} />
          <div class="grow">
            <div class="row wrap"><b>{b.defenderName}</b>{#if b.playerSide === 'defender'}<span class="chip teal tiny">ваша страна</span>{/if}</div>
            <div class="tiny muted">Защищается · тактика «{b.defenderTacticName}» · потери {b.defenderLosses}</div>
          </div>
        </div>
        <div class="row mt6">
          <span class="tiny muted">Сила: <b>{formatFloat(b.defenderPower, 0)}</b></span>
          <div class="spacer" />
          <span class="tiny">мораль: <b>{Math.round(b.defenderMorale)}/100</b></span>
        </div>
        <div class="bar mt4 {moraleClass(b.defenderMorale)}"><i style={`width:${Math.max(0, Math.min(100, b.defenderMorale))}%`} /></div>
        <div class="army-list mt6">
          {#each b.defenderArmies || [] as a (a.id)}
            <div class="army-line" class:reserve={!a.front}>
              <span class="chip tiny" class:gold={a.front}>{a.front ? 'фронт' : 'резерв'}</span>
              <b>{a.display || a.name}</b>
              <span class="muted">· {formatNumber(a.strength)}/{formatNumber(a.maxStrength)} чел.</span>
              <span class="muted">· мораль {Math.round(a.morale)}</span>
              {#if a.wins > 0}<span class="tiny gold-text">· побед {a.wins}</span>{/if}
            </div>
          {:else}<div class="tiny muted">Полков не осталось.</div>{/each}
        </div>
      </div>
    </div>

    {#if lastMsg}
      <div class="notice mt8" class:danger-box={lastMsg.startsWith('✗') || lastMsg.startsWith('!') || lastMsg.startsWith('Нельзя') || lastMsg.includes('нельзя')} class:gold-box={!lastMsg.startsWith('✗') && !lastMsg.startsWith('!') && !lastMsg.includes('нельзя')}><span>{lastMsg}</span></div>
    {/if}

    {#if b.tacticOptions && b.tacticOptions.length > 0}
      <div class="panel mt10">
        <div class="panel-title"><Shield size={13} /> Ваша тактика ({sideName(b.playerSide)})</div>
        <div class="tactic-grid mt6">
          {#each b.tacticOptions as opt (opt.id)}
            <button
              class="tactic"
              class:active={opt.selected}
              class:cannot={!opt.available}
              disabled={busy || !opt.available}
              title={opt.reason || opt.effect}
              on:click={() => act(() => api.setBattleTactic(b.id, opt.id))}
            >
              <div class="row wrap">
                <b>{opt.title}</b>
                {#if opt.selected}<span class="chip gold tiny">выбрано</span>{/if}
                {#if opt.used}<span class="chip tiny">уже звучал</span>{/if}
              </div>
              <div class="tiny teal-text mt2">{opt.effect}</div>
              <div class="tiny muted mt2">{opt.reason || opt.description}</div>
            </button>
          {/each}
        </div>
        <div class="row wrap mt8">
          <span class="tiny muted">{b.hint}</span>
          <div class="spacer" />
          <button class="btn small danger" disabled={busy} title="Отвести все свои полки с поля боя" on:click={() => act(() => api.retreatFromBattle(b.id))}><LogOut size={14} /> Отступить</button>
        </div>
      </div>
    {:else}
      <div class="notice mt10"><Flag size={14} /><span>Вы наблюдаете за битвой со стороны. Исход решит тактика сторон, рельеф и стойкость полков.</span></div>
    {/if}

    <div class="panel mt10">
      <div class="panel-title"><ScrollText size={13} /> Ход битвы</div>
      <div class="battle-log mt6">
        {#each [...(b.log || [])].reverse() as line}
          <div class="log-line">{line}</div>
        {/each}
      </div>
    </div>
  </WindowShell>
{:else}
  <div class="overlay" role="presentation">
    <div class="glass modal" style="width:420px">
      <div class="modal-head"><h2><Swords size={18} /> Битва завершена</h2></div>
      <div class="modal-body">
        <p class="small muted">Полки уже разошлись, знамёна сложены, гуси доедены.</p>
        <div class="row mt12"><div class="spacer" /><button class="btn primary" on:click={onclose}>Закрыть</button></div>
      </div>
    </div>
  </div>
{/if}

<style>
  .battle-head { display: grid; grid-template-columns: minmax(0, 1fr) 86px minmax(0, 1fr); gap: 10px; align-items: stretch; }
  .side { display: flex; flex-direction: column; }
  .side.player { border-color: rgba(116, 242, 224, 0.45); background: rgba(63, 182, 168, 0.06); }
  .vs { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 3px; text-align: center; }
  .vs-icon { font-size: 28px; color: var(--accent); line-height: 1; }
  .army-list { display: flex; flex-direction: column; gap: 4px; }
  .army-line { display: flex; flex-wrap: wrap; align-items: center; gap: 5px; font-size: 11.5px; padding: 4px 6px; border-radius: 8px; background: rgba(255, 255, 255, 0.03); border: 1px solid var(--border); }
  .army-line.reserve { opacity: 0.72; }
  .tactic-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(185px, 1fr)); gap: 7px; }
  .tactic { text-align: left; padding: 8px 10px; border-radius: 11px; border: 1px solid var(--border); background: rgba(255, 255, 255, 0.025); color: var(--text); cursor: pointer; transition: border-color 0.15s ease, background 0.15s ease; }
  .tactic:hover:not(:disabled) { border-color: var(--border-strong); background: rgba(255, 255, 255, 0.045); }
  .tactic.active { border-color: rgba(232, 178, 74, 0.65); background: var(--accent-soft); }
  .tactic.cannot { opacity: 0.58; cursor: not-allowed; }
  .notice { display: flex; gap: 8px; align-items: flex-start; padding: 8px 11px; border-radius: 10px; border: 1px solid var(--border); font-size: 12.5px; background: rgba(255, 255, 255, 0.035); }
  .gold-box { border-color: rgba(232, 178, 74, 0.35); background: var(--accent-soft); }
  .danger-box { border-color: rgba(227, 106, 106, 0.4); background: var(--danger-soft); }
  .battle-log { max-height: 170px; overflow-y: auto; display: flex; flex-direction: column; gap: 2px; }
  .log-line { font-size: 12px; padding: 4px 0; border-bottom: 1px dashed var(--border); }
  .log-line:last-child { border-bottom: none; }
</style>
