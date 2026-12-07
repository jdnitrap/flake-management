<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import Icon from '../components/Icon.svelte'
  import Switch from '../components/Switch.svelte'
  import { api, BACKEND_UPDATING, type DendriticFeature, type FeaturePack, type MissingFeatureSecret } from '../lib/api'
  import { bigText, frame } from '../lib/ascii'
  import { fleet, healthy } from '../lib/fleet.svelte'
  import { plural } from '../lib/format'
  import { moduleNameOk } from '../lib/modules'
  import { codeLink, go, link, route } from '../lib/router.svelte'
  import { app } from '../lib/state.svelte'
  import { confirmBox, report, toast } from '../lib/ui.svelte'

  /** Dendritic feature modules under modules/features, assigned per host in computers.nix. */
  let features = $state<DendriticFeature[] | null>(null)
  let packs = $state<FeaturePack[] | null>(null)
  let packsStub = $state(false)
  let missing = $state<MissingFeatureSecret[]>([])
  let packHost = $state('')
  let packBusy = $state('')
  let error = $state('')
  let filter = $state(route.query.feature ?? route.query.q ?? '')
  let busy = $state('') // `${feature}|${host}` while toggling
  let creating = $state(false)
  let newName = $state('')
  let newCategory = $state('custom')
  let createBusy = $state(false)

  const hosts = $derived(healthy().map((h) => h.name).sort())
  const dendritic = $derived(app.info?.layout === 'dendritic' || !!features?.length)
  const olympus = $derived(app.info?.layout === 'olympus' || (!!app.info?.layout && app.info.layout !== 'dendritic'))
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
  const missingByFeature = $derived.by(() => {
    const m = new Map<string, string[]>()
    for (const row of missing) {
      const xs = m.get(row.feature) ?? []
      xs.push(row.secret)
      m.set(row.feature, xs)
    }
    return m
  })
  const nameProblem = $derived(
    !newName
      ? ''
      : !moduleNameOk(newName)
        ? 'Letters, digits, _ and -, starting with a letter or _'
        : (features ?? []).some((f) => f.name === newName)
          ? `There is already a feature ${newName}`
          : '',
  )
  const categoryProblem = $derived(!newCategory.trim() || moduleNameOk(newCategory.trim()) ? '' : 'Letters, digits, _ and -, starting with a letter or _')

  // Fleet and palette link here with ?q= or ?feature=.
  $effect(() => {
    const seed = route.query.feature ?? route.query.q
    if (seed !== undefined) untrack(() => (filter = seed))
  })

  async function load() {
    try {
      features = await api.features()
      error = ''
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
      if (!features) features = []
    }
    const [p, miss] = await Promise.all([
      api.featurePacks().catch(() => null),
      api.missingFeatureSecrets().catch(() => null),
    ])
    packsStub = p === null
    packs = p ?? []
    missing = miss ?? []
    if (!packHost && hosts[0]) packHost = hosts[0]
  }
  onMount(load)

  const COMPUTERS = 'modules/computers.nix'
  function viewComputers() {
    app.inspect = { kind: 'diff', staged: false, path: COMPUTERS }
    go(link('changes', [], { path: COMPUTERS }))
  }

  async function assign(f: DendriticFeature, host: string, enable: boolean, opts?: { quiet?: boolean }) {
    const key = `${f.name}|${host}`
    const prev = f.hosts
    const next = new Set(prev)
    if (enable) next.add(host)
    else next.delete(host)
    f.hosts = [...next].sort()
    features = features ? [...features] : features
    busy = key
    try {
      await api.assignFeature(host, f.name, enable)
      if (!opts?.quiet) {
        toast(`${enable ? 'Enabled' : 'Disabled'} ${f.name} on ${host}`, 'ok', undefined, [
          { label: 'Undo', run: () => void assign(f, host, !enable, { quiet: true }) },
          { label: 'View changes', run: viewComputers },
        ])
      } else {
        toast(`${enable ? 'Enabled' : 'Disabled'} ${f.name} on ${host}`, 'ok', undefined, { label: 'View changes', run: viewComputers })
      }
      void api.missingFeatureSecrets().then((m) => (missing = m ?? []))
    } catch (e) {
      f.hosts = prev
      features = features ? [...features] : features
      report(e, `Cannot ${enable ? 'enable' : 'disable'} ${f.name}`)
    } finally {
      busy = ''
    }
  }

  async function toggle(f: DendriticFeature, host: string, enable: boolean) {
    if (!enable) {
      await assign(f, host, false)
      return
    }
    busy = `${f.name}|${host}`
    try {
      const preview = await api.previewFeature(host, f.name, enable)
      if (preview && (preview.diff || preview.after)) {
        const ok = await confirmBox({
          title: `Enable ${f.name} on ${host}?`,
          message: 'Preview of computers.nix after this assignment:',
          pre: preview.diff || `--- before ---\n${preview.before}\n--- after ---\n${preview.after}`,
          ok: 'Enable',
          wide: true,
        })
        if (!ok) return
      } else if (preview === null) {
        const ok = await confirmBox({
          title: `Enable ${f.name} on ${host}?`,
          message: `Preview unavailable (${BACKEND_UPDATING}). Enable anyway?`,
          ok: 'Enable',
        })
        if (!ok) return
      }
      await assign(f, host, true)
    } catch (e) {
      report(e, `Cannot preview ${f.name}`)
    } finally {
      if (busy === `${f.name}|${host}`) busy = ''
    }
  }

  async function applyPack(pack: FeaturePack) {
    if (!packHost) return
    packBusy = pack.name
    try {
      const r = await api.applyFeaturePack(packHost, pack.name)
      if (r === null) {
        toast(`Feature packs ${BACKEND_UPDATING}`, 'info')
        return
      }
      toast(`Applied pack ${pack.name} on ${packHost}`, 'ok', undefined, { label: 'View changes', run: viewComputers })
      await load()
    } catch (e) {
      report(e, `Cannot apply pack ${pack.name}`)
    } finally {
      packBusy = ''
    }
  }

  async function create(e: SubmitEvent) {
    e.preventDefault()
    if (!newName || nameProblem || categoryProblem) return
    createBusy = true
    try {
      await api.createFeature(newName.trim(), newCategory.trim() || 'custom')
      toast(`Created feature ${newName.trim()}`, 'ok', undefined, { label: 'View changes', run: () => go('#/changes') })
      creating = false
      newName = ''
      newCategory = 'custom'
      await load()
    } catch (err) {
      report(err, 'Cannot create feature')
    } finally {
      createBusy = false
    }
  }

  async function remove(f: DendriticFeature) {
    const hostsNote = f.hosts.length ? ` It will also be removed from ${f.hosts.join(', ')} in computers.nix.` : ''
    const ok = await confirmBox({
      title: `Delete ${f.name}?`,
      message: `Delete ${f.path}?${hostsNote}`,
      ok: 'Delete',
      danger: true,
    })
    if (!ok) return
    busy = `del|${f.name}`
    try {
      await api.deleteFeature(f.name)
      toast(`Deleted ${f.name}`, 'ok', undefined, { label: 'View changes', run: () => go('#/changes') })
      await load()
    } catch (err) {
      report(err, `Cannot delete ${f.name}`)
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
        {#if dendritic || app.info?.layout === 'dendritic'}
          <button class="primary" onclick={() => (creating = !creating)} aria-expanded={creating}><Icon name="plus" /> New feature</button>
        {/if}
        <button onclick={load} title="Reload features"><Icon name="refresh" /> Refresh</button>
      </div>
    </div>

    {#if creating}
      <form class="card create" use:frame={{ title: 'New feature' }} onsubmit={create}>
        <label>
          <span>Name</span>
          <input class="mono" bind:value={newName} placeholder="my-vpn" required aria-invalid={!!nameProblem} />
        </label>
        <span class="small" class:err={!!nameProblem} class:muted={!nameProblem}>{nameProblem || `Writes modules/features/${newCategory.trim() || 'custom'}/${newName || '<name>'}.nix`}</span>
        <label>
          <span>Category</span>
          <input class="mono" bind:value={newCategory} placeholder="custom" aria-invalid={!!categoryProblem} />
        </label>
        <span class="small" class:err={!!categoryProblem} class:muted={!categoryProblem}>{categoryProblem || 'Folder under modules/features/'}</span>
        <div class="row">
          <button class="primary" type="submit" disabled={createBusy || !newName || !!nameProblem || !!categoryProblem}>{createBusy ? 'Creating…' : 'Create feature'}</button>
          <button type="button" class="ghost" onclick={() => (creating = false)}>Cancel</button>
        </div>
      </form>
    {/if}

    <section class="card packs" aria-labelledby="packs-title" use:frame={{ title: 'Feature packs' }}>
      <h2 id="packs-title" class="sr-only">Feature packs</h2>
      {#if packsStub}
        <p class="muted">Feature packs API is {BACKEND_UPDATING}. Edit packs in Settings once the backend lands.</p>
      {:else if !packs?.length}
        <p class="muted">No packs yet. Define named feature groups in <a href="#/settings">Settings</a>.</p>
      {:else}
        <div class="pack-tools">
          <label>
            <span class="muted">Apply to</span>
            <select class="mono" bind:value={packHost} aria-label="Host for pack apply">
              {#each hosts as h (h)}<option value={h}>{h}</option>{/each}
            </select>
          </label>
        </div>
        <ul class="pack-list">
          {#each packs as p (p.name)}
            <li>
              <div>
                <b class="mono">{p.name}</b>
                {#if p.description}<span class="muted"> — {p.description}</span>{/if}
                <p class="small muted mono">{p.features.join(', ') || 'no features'}</p>
              </div>
              <button class="small primary" type="button" disabled={!packHost || packBusy === p.name} onclick={() => applyPack(p)}>
                {packBusy === p.name ? 'Applying…' : 'Apply'}
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      <p class="muted small"><a href="#/settings">Edit packs in Settings</a></p>
    </section>

    {#if error && !features?.length}
      <div class="empty card" role="alert" use:frame={'dash'}>
        <p><strong>Cannot load features.</strong></p>
        <pre class="err">{error}</pre>
        <p class="muted">The features API is for a dendritic fleet. Backend may still be wiring up.</p>
        <button class="primary" onclick={load}><Icon name="refresh" /> Try again</button>
      </div>
    {:else if features === null}
      <p class="muted">Reading features…</p>
    {:else if !features.length && olympus}
      <div class="empty card teach" use:frame={{ kind: 'dash', title: app.info?.layout === 'olympus' ? 'Olympus layout' : 'Not dendritic' }}>
        <p>
          <strong>
            {#if app.info?.layout === 'olympus'}
              This repo is Olympus layout.
            {:else}
              This working copy looks like <span class="mono">{app.info?.layout}</span>, not dendritic.
            {/if}
          </strong>
        </p>
        <p class="muted">
          Dendritic fleets keep reusable modules under <span class="mono">modules/features/</span> and assign them to hosts in
          <span class="mono">modules/computers.nix</span>. Non-dendritic layouts configure machines directly — there is no feature
          assignment matrix here.
        </p>
        <p class="muted">
          To use dendritic features, structure the flake that way (or switch layout in settings). Then this page lists each feature and
          which hosts enable it; toggles write <span class="mono">computers.nix</span>.
        </p>
        <div class="row">
          <a class="btn primary" href="#/settings"><Icon name="settings" /> Open settings</a>
          {#if !fleet.model}<span class="muted small">Fleet model not loaded yet.</span>{/if}
        </div>
      </div>
    {:else if !features.length}
      <div class="empty card" use:frame={'dash'}>
        <p><strong>No features yet.</strong></p>
        <p class="muted">
          Create one here, or add Nix modules under <span class="mono">modules/features/</span>; assign them to hosts in
          <span class="mono">modules/computers.nix</span>.
        </p>
        <button class="primary" onclick={() => (creating = true)}><Icon name="plus" /> New feature</button>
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
                <thead><tr><th>Feature</th><th>Path</th><th>Hosts</th><th></th></tr></thead>
                <tbody>
                  {#each items as f (f.name)}
                    {@const miss = missingByFeature.get(f.name) ?? []}
                    <tr>
                      <td class="name">
                        <b class="mono">{f.name}</b>
                        {#if miss.length}
                          <span class="chip warn-chip" title="Missing secrets: {miss.join(', ')}">secrets · {miss.length}</span>
                        {/if}
                      </td>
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
                      <td class="ops">
                        <button class="small ghost" type="button" disabled={busy === `del|${f.name}`} onclick={() => remove(f)} title="Delete feature file">Delete</button>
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
  .teach .row,
  .create .row {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    align-items: baseline;
    margin-top: calc(var(--lh) / 2);
  }
  .create {
    display: grid;
    gap: calc(var(--lh) / 2);
    margin-bottom: var(--lh);
    max-width: 56ch;
  }
  .create label {
    display: grid;
    grid-template-columns: 10ch 1fr;
    gap: 1ch;
    align-items: baseline;
  }
  .create .err {
    color: var(--danger);
  }
  .ops {
    white-space: nowrap;
    text-align: right;
  }
  .packs {
    margin-bottom: var(--lh);
    max-width: 72ch;
  }
  .pack-tools {
    margin-bottom: calc(var(--lh) / 2);
  }
  .pack-tools label {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .pack-list {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .pack-list li {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    align-items: baseline;
    justify-content: space-between;
    padding: calc(var(--lh) / 4) 0;
    border-top: 1px solid var(--line);
  }
  .warn-chip {
    margin-left: 1ch;
    padding: 0 1ch;
    color: var(--yellow);
    border: 1px solid var(--yellow);
    background: transparent;
  }
</style>
