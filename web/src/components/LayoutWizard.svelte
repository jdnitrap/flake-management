<script lang="ts">
  import { frame } from '../lib/ascii'
  import { app, refresh } from '../lib/state.svelte'
  import Icon from './Icon.svelte'

  /** First-run banner when the working copy is Olympus layout. Plan-only; does not move files. */
  const KEY = 'nixmgr.layout-wizard'

  let dismissed = $state(typeof localStorage !== 'undefined' && localStorage.getItem(KEY) === 'dismissed')
  let showPlan = $state(false)
  let reloading = $state(false)

  const visible = $derived(!!app.info && app.info.layout === 'olympus' && !dismissed)

  const moves = [
    { from: 'hosts/<name>/managed.json', to: 'manager/hosts/<name>/managed.json' },
    { from: 'modules/managed.json', to: 'manager/managed.json' },
    { from: 'modules/fleet/<mod>/…', to: 'manager/fleet/<mod>/…' },
    { from: 'modules/managed.nix (+ managed-configs.py)', to: 'manager/apply.nix (+ nixos/managed-configs.py)' },
  ]

  function stay() {
    dismissed = true
    try {
      localStorage.setItem(KEY, 'dismissed')
    } catch {
      /* ignore */
    }
  }

  async function reloadAfterMove() {
    reloading = true
    try {
      await refresh()
    } finally {
      reloading = false
    }
  }
</script>

{#if visible}
  <section class="wizard card" role="region" aria-labelledby="layout-wizard-title" use:frame={{ kind: 'dash', title: 'Layout' }}>
    <div class="head">
      <span class="mark"><Icon name="layers" /></span>
      <div>
        <h2 id="layout-wizard-title">Olympus layout detected</h2>
        <p class="muted">
          <strong>Olympus</strong> keeps managed state next to each host under <span class="mono">hosts/&lt;name&gt;/managed.json</span>
          (upstream nixos-manager starter). <strong>Dendritic</strong> uses <span class="mono">modules/computers.nix</span>,
          <span class="mono">modules/features/</span>, and a write sink under <span class="mono">manager/</span>. Flake Management can
          edit either; dendritic unlocks the Features matrix and hostExtras assignment.
        </p>
      </div>
    </div>

    {#if !showPlan}
      <div class="acts">
        <button class="primary" type="button" onclick={stay}>Stay on Olympus</button>
        <button type="button" onclick={() => (showPlan = true)}>Plan dendritic move</button>
        <a class="btn" href="#/settings">Olympus import in Settings</a>
      </div>
    {:else}
      <div class="plan" use:frame={{ kind: 'dash', title: 'Read-only plan' }}>
        <p class="muted">
          This console will <strong>not</strong> move files for you (too easy to break a live fleet). Copy or rename in git yourself,
          then reload. Paths and layout detection are documented in
          <span class="mono">FORK.md</span> in the Flake Management repo.
        </p>
        <ol>
          {#each moves as m (m.from)}
            <li>
              <span class="mono">{m.from}</span>
              <span class="arrow" aria-hidden="true">→</span>
              <span class="mono">{m.to}</span>
            </li>
          {/each}
        </ol>
        <p class="muted small">
          Also add <span class="mono">modules/computers.nix</span> with <span class="mono">hostExtras</span>, and set
          <span class="mono">NIXMGR_LAYOUT=dendritic</span> (or leave auto once <span class="mono">manager/</span> or computers.nix exists).
        </p>
        <div class="acts">
          <button class="primary" type="button" disabled={reloading} onclick={reloadAfterMove}>
            <Icon name="refresh" /> {reloading ? 'Reloading…' : "I've moved files — reload"}
          </button>
          <a class="btn" href="#/settings">Olympus import (API) in Settings</a>
          <button type="button" class="ghost" onclick={stay}>Dismiss</button>
          <button type="button" class="ghost" onclick={() => (showPlan = false)}>Back</button>
        </div>
      </div>
    {/if}
  </section>
{/if}

<style>
  .wizard {
    display: grid;
    gap: calc(var(--lh) / 2);
    margin-bottom: var(--lh);
    max-width: 72ch;
  }
  .head {
    display: flex;
    gap: 1ch 2ch;
    align-items: flex-start;
  }
  .mark {
    color: var(--accent);
    flex: none;
  }
  h2 {
    margin: 0 0 calc(var(--lh) / 4);
    font-size: 1em;
    color: var(--fg-strong);
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .plan ol {
    margin: calc(var(--lh) / 2) 0;
    padding-left: 2ch;
  }
  .plan li {
    margin: calc(var(--lh) / 4) 0;
  }
  .arrow {
    margin: 0 0.5ch;
    color: var(--fg-muted);
  }
</style>
