<script lang="ts">
  import type { Host } from '../lib/api'
  import { fleet } from '../lib/fleet.svelte'
  import { arch, firstLine, homeUsers, initial } from '../lib/format'
  import { freshnessOf, tagsOf } from '../lib/ops.svelte'
  import { app } from '../lib/state.svelte'
  import Icon from './Icon.svelte'

  /** Summary of one machine: used as the graph node and on the Machines grid. */
  let { host }: { host: Host } = $props()

  const pending = $derived(fleet.pending.includes(host.name) && fleet.computing)
  const status = $derived(host.error ? 'err' : pending ? 'busy' : 'ok')
  const homes = $derived(homeUsers(host))
  const tags = $derived(tagsOf(host.name))
  const fresh = $derived(freshnessOf(host.name))
  const pathHint = $derived(
    host.managedFile ??
      (app.info?.layout === 'dendritic' ? `manager/hosts/${host.name}/managed.json` : `hosts/${host.name}/managed.json`),
  )
</script>

<div class="mc" class:err={!!host.error}>
  <!-- A framed container puts the name and the system on its frame line and hides this row (MachinesView). -->
  <div class="top">
    <span class="name" title={host.name}>{host.name}</span>
    {#if host.system}<span class="arch mono" title={host.system}>{arch(host.system)}</span>{/if}
  </div>
  <p class="path mono" title={pathHint}>{pathHint}</p>
  {#if host.error}
    <p class="errline" title={host.error}>{firstLine(host.error)}</p>
    <span class="badge err foot-badge">Does not evaluate</span>
  {:else}
    <div class="meta">
      <span class="dot {status}" aria-hidden="true"></span>
      <span class="grow">NixOS {host.release}{#if host.hostName && host.hostName !== host.name}<span class="sep">·</span>{host.hostName}{/if}</span>
      <span class="avatars">
        {#each homes as u (u.name)}<span class="av" title="{u.name} (home-manager)">{initial(u.name)}</span>{/each}
      </span>
    </div>
    <div class="counts num">
      <span title="Packages"><Icon name="package" /> {host.packages.length}</span>
      <span title="Services, programs and other features"><Icon name="services" /> {host.features.length}</span>
      <span title="Users"><Icon name="users" /> {host.users.length}</span>
    </div>
    {#if tags.length}
      <div class="tags">
        {#each tags as t (t)}<span class="chip tag">{t}</span>{/each}
      </div>
    {/if}
    <div class="foot">
      {#if fresh && fresh.behind > 0}
        <span class="badge warn" title="{fresh.behind} commit(s) behind fleet head ({fresh.commit?.slice(0, 7) || '?'})">behind {fresh.behind}</span>
      {/if}
      {#if pending}
        <span class="badge busy">Re-evaluating</span>
      {:else if host.managedFile}
        <span class="badge ok here" title="Packages and options can be changed by clicking ({host.managedFile})">Editable here</span>
      {:else}
        <span class="badge code" title="It does not load a managed.json, so it is changed in its Nix files">Code only</span>
      {/if}
    </div>
  {/if}
</div>

<style>
  .mc {
    display: flex;
    flex-direction: column;
    height: 100%;
    color: var(--fg);
    text-align: left;
  }
  .top {
    display: flex;
    gap: 2ch;
    min-width: 0;
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--fg-strong);
    font-weight: 700;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .arch {
    color: var(--fg-muted);
  }
  .path {
    overflow: hidden;
    color: var(--fg-faint);
    font-size: 0.85em;
    line-height: var(--lh);
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta {
    display: flex;
    gap: 1ch;
    min-width: 0;
    white-space: nowrap;
  }
  .sep {
    margin: 0 1ch;
  }
  .avatars {
    display: flex;
    gap: 1ch;
  }
  /* A home-manager user: its initial in reverse video. */
  .av {
    padding: 0 1ch;
    color: var(--on-accent);
    font-weight: 700;
    background: var(--accent);
  }
  .counts {
    display: flex;
    gap: 2ch;
    white-space: nowrap;
  }
  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5ch 1ch;
  }
  .tag {
    padding: 0 1ch;
    color: var(--fg-muted);
    border: 1px solid var(--line);
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    margin-top: auto;
  }
  .badge.warn {
    color: var(--yellow);
    background: transparent;
    border: 1px solid var(--yellow);
  }
  .badge.here::before {
    content: '✎ ';
  }
  .badge.code {
    padding: 0;
    color: var(--fg-muted);
    background: none;
  }
  .badge.code::before {
    content: 'λ ';
  }
  .errline {
    display: -webkit-box;
    overflow: hidden;
    color: var(--red);
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
  }
  .foot-badge {
    align-self: flex-start;
    margin-top: auto;
  }
</style>
