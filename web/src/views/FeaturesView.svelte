<script lang="ts">
  import { onMount } from 'svelte'
  import Icon from '../components/Icon.svelte'
  import Switch from '../components/Switch.svelte'
  import { api, type DendriticFeature } from '../lib/api'
  import { bigText, frame } from '../lib/ascii'
  import { fleet, healthy } from '../lib/fleet.svelte'
  import { plural } from '../lib/format'
  import { codeLink, go } from '../lib/router.svelte'
  import { app } from '../lib/state.svelte'
  import { report, toast } from '../lib/ui.svelte'

  /** Dendritic feature modules under modules/features, assigned per host in computers.nix. */
  let features = $state<DendriticFeature[] | null>(null)
  let error = $state('')
  let filter = $state('')
  let busy = $state('') // `${feature}|${host}` while toggling

  const hosts = $derived(healthy().map((h) => h.name).sort())
  const dendritic = $derived(app.info?.layout === 'dendritic' || !!features?.length)
  const q = $derived(filter.trim().toLowerCase())
  const list = $derived((features ?? []).filter((f) => !q || [f.name, f.path, f.category, ...f.hosts].join(' ').toLowerCase().includes(q)))
  const byCategory = $derived.by(() => {
    const m = new Map<string, DendriticFeature[]>()
    for (const f of list) {
      const c = f.category || 'other'
      const xs = m.get(c) ?? []
      xs.push(f)
      m.set(c, xs)
    }
    return [...m.entries()].sort(([a], [b]) => a.localeCompare(b))
  })

  async function load() {
    try {
      features = await api.features()
      error = ''
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
      if (!features) features = []
    }
  }
  onMount(load)

  async function toggle(f: DendriticFeature, host: string, enable: boolean) {
    const key = `${f.name}|${host}`
    busy = key
    try {
      await api.assignFeature(host, f.name, enable)
      const next = new Set(f.hosts)
      if (enable) next.add(host)
      else next.delete(host)
      f.hosts = [...next].sort()
      features = features ? [...features] : features
      toast(`${enable ? 'Enabled' : 'Disabled'} ${f.name} on ${host}`, 'ok', undefined, { label: 'View changes', run: () => go('#/changes') })
    } catch (e) {
      report(e, `Cannot ${enable ? 'enable' : 'disable'} ${f.name}`)
    } finally {
      busy = ''
    }
  }
</script>

<div class="page">
  <div class="page-inner">
    <div class="page-head">
      <div>
        <h1 class="big" aria-label="Features" use:bigText={'Features'}></h1>
        <p class="sub">
          Dendritic feature modules under <span class="mono">modules/features/</span>, turned on per machine in
          <span class="mono">modules/computers.nix</span>.
        </p>
      </div>
      <span class="spacer"></span>
      <div class="tools">
        <span class="field"><Icon name="filter" /><input class="search" type="search" placeholder="Filter features" aria-label="Filter features" data-search bind:value={filter} /></span>
        <button onclick={load} title="Reload features"><Icon name="refresh" /> Refresh</button>
      </div>
    </div>

    {#if error && !features?.length}
      <div class="empty card" role="alert" use:frame={'dash'}>
        <p><strong>Cannot load features.</strong></p>
        <pre class="err">{error}</pre>
        <p class="muted">The features API is for a dendritic fleet. Backend may still be wiring up.</p>
        <button class="primary" onclick={load}><Icon name="refresh" /> Try again</button>
      </div>
    {:else if features === null}
      <p class="muted">Reading features…</p>
    {:else if !features.length}
      <div class="empty card" use:frame={'dash'}>
        <p><strong>No features yet.</strong></p>
        <p class="muted">
          {#if app.info?.layout && app.info.layout !== 'dendritic'}
            This working copy looks like <span class="mono">{app.info.layout}</span>, not dendritic. Features live under
            <span class="mono">modules/features/</span> and are assigned in <span class="mono">modules/computers.nix</span>.
          {:else}
            Add Nix modules under <span class="mono">modules/features/</span>; assign them to hosts in
            <span class="mono">modules/computers.nix</span>. Edits here write that assignment file.
          {/if}
        </p>
        {#if !fleet.model}<p class="muted small">Fleet model not loaded yet.</p>{/if}
      </div>
    {:else}
      {#if error}<p class="error-text" role="alert">{error}</p>{/if}
      <p class="note muted" use:frame={{ kind: 'dash', title: 'computers.nix' }}>
        <Icon name="info" /> Toggles edit <span class="mono">modules/computers.nix</span>. Check, commit and push as usual.
        {#if !dendritic && app.info?.layout}<span> Layout: <span class="mono">{app.info.layout}</span>.</span>{/if}
      </p>

      {#if !byCategory.length}
        <p class="muted">No features match the filter.</p>
      {:else}
        {#each byCategory as [category, items] (category)}
          <section class="section" aria-labelledby="cat-{category}">
            <h2 id="cat-{category}">{category}</h2>
            <div class="table-wrap">
              <table class="data">
                <thead><tr><th>Feature</th><th>Path</th><th>Hosts</th></tr></thead>
                <tbody>
                  {#each items as f (f.name)}
                    <tr>
                      <td class="name"><b class="mono">{f.name}</b></td>
                      <td class="path"><a class="mono" href={codeLink(f.path)} title="Open in Code">{f.path}</a></td>
                      <td class="hosts">
                        {#if !hosts.length}
                          <span class="muted">{f.hosts.length ? f.hosts.join(', ') : 'No machines evaluated'}</span>
                        {:else}
                          <ul class="host-list">
                            {#each hosts as h (h)}
                              {@const on = f.hosts.includes(h)}
                              <li>
                                <Switch
                                  checked={on}
                                  label="{on ? 'Disable' : 'Enable'} {f.name} on {h}"
                                  busy={busy === `${f.name}|${h}`}
                                  onchange={(enable) => toggle(f, h, enable)} />
                                <span class="host-label" class:on>{h}</span>
                              </li>
                            {/each}
                          </ul>
                        {/if}
                      </td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          </section>
        {/each}
        <p class="muted small">{plural(list.length, 'feature')}{#if list.length !== features.length} of {features.length}{/if}.</p>
      {/if}
    {/if}
  </div>
</div>

<style>
  .page-head .tools {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .note {
    margin-bottom: var(--lh);
  }
  .note :global(.ic) {
    color: var(--accent);
  }
  .section {
    margin-bottom: var(--lh);
  }
  .section h2 {
    margin: 0 0 calc(var(--lh) / 2);
    color: var(--accent);
    font-weight: 700;
    text-transform: lowercase;
    letter-spacing: 0.04em;
  }
  .name {
    white-space: nowrap;
  }
  .path a {
    color: var(--fg-muted);
  }
  .path a:hover {
    color: var(--on-accent);
    background: var(--accent);
  }
  .host-list {
    display: flex;
    flex-wrap: wrap;
    gap: calc(var(--lh) / 2) 2ch;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .host-list li {
    display: flex;
    gap: 1ch;
    align-items: baseline;
  }
  .host-label {
    color: var(--fg-muted);
  }
  .host-label.on {
    color: var(--fg-strong);
    font-weight: 700;
  }
  .err {
    color: var(--danger);
    white-space: pre-wrap;
  }
  .empty {
    max-width: 72ch;
  }
</style>
