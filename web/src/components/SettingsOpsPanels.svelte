<script lang="ts">
  import { onMount } from 'svelte'
  import {
    api,
    BACKEND_UPDATING,
    type FeaturePack,
    type MaintenanceStatus,
    type MaintenanceWindow,
    type OlympusMigratePlan,
  } from '../lib/api'
  import { frame } from '../lib/ascii'
  import { healthy } from '../lib/fleet.svelte'
  import { codeLink, go } from '../lib/router.svelte'
  import { saveSubstitutersHint, substitutersHint } from '../lib/ops.svelte'
  import { app } from '../lib/state.svelte'
  import { confirmBox, report, toast } from '../lib/ui.svelte'
  import Icon from './Icon.svelte'

  const hosts = $derived(healthy().map((h) => h.name).sort())

  // ---- maintenance ----
  let maint = $state<MaintenanceStatus | null>(null)
  let maintStub = $state(false)
  let maintBusy = $state(false)
  let maintNote = $state('')
  let maintEnabled = $state(false)
  let windowsText = $state('[{"days":[6,0],"start":"02:00","end":"06:00","label":"weekend mornings"}]')

  // ---- feature packs ----
  let packs = $state<FeaturePack[]>([])
  let packsStub = $state(false)
  let packsJson = $state('[]')
  let packsBusy = $state(false)

  // ---- host tags ----
  let tags = $state<Record<string, string[]>>({})
  let tagsStub = $state(false)
  let tagsJson = $state('{}')
  let tagsBusy = $state(false)

  // ---- feature↔secret bindings ----
  let bindings = $state<Record<string, string[]>>({})
  let bindingsStub = $state(false)
  let bindingsJson = $state('{}')
  let bindingsBusy = $state(false)

  // ---- olympus migrate ----
  let olympus = $state<OlympusMigratePlan | null>(null)
  let olympusStub = $state(false)
  let olympusBusy = $state(false)

  // ---- sops browse ----
  let secretFiles = $state<string[]>([])
  let secretBusy = $state(false)

  // ---- offline mirror / substituters ----
  let substText = $state(substitutersHint().join('\n'))

  // ---- audit ----
  let auditBusy = $state(false)

  const reviewMode = $derived(!!(app.info?.review || app.info?.readOnly || app.info?.scope === 'read'))

  onMount(loadAll)

  async function loadAll() {
    const [m, p, t, b, o] = await Promise.all([
      api.maintenance().catch(() => null),
      api.featurePacks().catch(() => null),
      api.hostTags().catch(() => null),
      api.featureSecrets().catch(() => null),
      api.migrateOlympusPlan().catch(() => null),
    ])
    maintStub = m === null
    maint = m
    if (m) {
      maintEnabled = m.enabled
      maintNote = m.note ?? ''
      windowsText = JSON.stringify(m.windows?.length ? m.windows : [], null, 2)
    }
    packsStub = p === null
    packs = p ?? []
    packsJson = JSON.stringify(packs, null, 2)
    tagsStub = t === null
    tags = t ?? {}
    tagsJson = JSON.stringify(tags, null, 2)
    bindingsStub = b === null
    bindings = b ?? {}
    bindingsJson = JSON.stringify(bindings, null, 2)
    olympusStub = o === null
    olympus = o

    secretBusy = true
    try {
      const entries = await api.tree()
      secretFiles = entries
        .filter((e) => !e.dir)
        .map((e) => e.path)
        .filter((p) => /(^|\/)secrets(\/|$)/i.test(p) || /secrets[^/]*\.ya?ml$/i.test(p) || /\.sops\.ya?ml$/i.test(p))
        .sort()
        .slice(0, 80)
    } catch {
      secretFiles = []
    } finally {
      secretBusy = false
    }
  }

  function parseWindows(): MaintenanceWindow[] | null {
    try {
      const v = JSON.parse(windowsText) as unknown
      return Array.isArray(v) ? (v as MaintenanceWindow[]) : null
    } catch {
      return null
    }
  }

  async function saveMaint() {
    const windows = parseWindows()
    if (!windows) {
      toast('Windows JSON is invalid', 'error')
      return
    }
    maintBusy = true
    try {
      const body: MaintenanceStatus = { enabled: maintEnabled, windows, note: maintNote }
      const r = await api.saveMaintenance(body)
      if (r === null) {
        toast(`Maintenance API is ${BACKEND_UPDATING}`, 'info')
        return
      }
      maint = r
      if (app.info) app.info.maintenanceActive = !!r.active
      toast('Maintenance settings saved', 'ok')
    } catch (e) {
      report(e, 'Cannot save maintenance')
    } finally {
      maintBusy = false
    }
  }

  async function savePacks() {
    packsBusy = true
    try {
      const parsed = JSON.parse(packsJson) as FeaturePack[]
      if (!Array.isArray(parsed)) throw new Error('packs must be an array')
      const r = await api.saveFeaturePacks(parsed)
      if (r === null) {
        toast(`Feature packs API is ${BACKEND_UPDATING}`, 'info')
        return
      }
      packs = r.packs ?? parsed
      packsJson = JSON.stringify(packs, null, 2)
      toast('Feature packs saved', 'ok')
    } catch (e) {
      report(e, 'Cannot save feature packs')
    } finally {
      packsBusy = false
    }
  }

  async function saveTags() {
    tagsBusy = true
    try {
      const parsed = JSON.parse(tagsJson) as Record<string, string[]>
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error('tags must be an object')
      const r = await api.saveHostTags(parsed)
      if (r === null) {
        toast(`Host tags API is ${BACKEND_UPDATING}`, 'info')
        return
      }
      tags = r.tags ?? parsed
      tagsJson = JSON.stringify(tags, null, 2)
      toast('Host tags saved', 'ok')
    } catch (e) {
      report(e, 'Cannot save host tags')
    } finally {
      tagsBusy = false
    }
  }

  async function saveBindings() {
    bindingsBusy = true
    try {
      const parsed = JSON.parse(bindingsJson) as Record<string, string[]>
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) throw new Error('bindings must be an object')
      const r = await api.saveFeatureSecrets(parsed)
      if (r === null) {
        toast(`Feature secrets API is ${BACKEND_UPDATING}`, 'info')
        return
      }
      bindings = r.bindings ?? parsed
      bindingsJson = JSON.stringify(bindings, null, 2)
      toast('Feature↔secret bindings saved', 'ok')
    } catch (e) {
      report(e, 'Cannot save feature secrets')
    } finally {
      bindingsBusy = false
    }
  }

  async function confirmOlympus() {
    if (!olympus?.ready) return
    const ok = await confirmBox({
      title: 'Run Olympus import?',
      message: 'Scope note: this applies the migrate plan on the working copy. Review the steps, then confirm. Prefer a clean git tree.',
      pre: olympus.steps.join('\n'),
      ok: 'Confirm migrate',
      danger: true,
      wide: true,
    })
    if (!ok) return
    olympusBusy = true
    try {
      const r = await api.migrateOlympusConfirm()
      if (r === null) {
        toast(`Olympus migrate API is ${BACKEND_UPDATING}`, 'info')
        return
      }
      toast(`Olympus import done (${r.done.length} steps)`, 'ok', undefined, { label: 'Changes', run: () => go('#/changes') })
      olympus = await api.migrateOlympusPlan()
    } catch (e) {
      report(e, 'Olympus migrate failed')
    } finally {
      olympusBusy = false
    }
  }

  function saveSubst() {
    const urls = substText
      .split(/[\n,]+/)
      .map((s) => s.trim())
      .filter(Boolean)
    saveSubstitutersHint(urls)
    toast('Substituter hint list saved locally', 'ok')
  }

  async function downloadAudit() {
    auditBusy = true
    try {
      const blob = await api.auditExport()
      if (!blob) {
        toast(`Audit export is ${BACKEND_UPDATING}`, 'info')
        return
      }
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `flake-management-audit-${new Date().toISOString().slice(0, 10)}.txt`
      a.click()
      URL.revokeObjectURL(url)
      toast('Audit export downloaded', 'ok')
    } catch (e) {
      report(e, 'Cannot export audit')
    } finally {
      auditBusy = false
    }
  }
</script>

{#if reviewMode}
  <section class="card banner" role="status" data-tone="warn" use:frame={{ kind: 'dash', title: 'Review mode' }}>
    <p>
      <Icon name="alert" />
      This session is read-only{#if app.info?.scope} (token scope <span class="mono">{app.info.scope}</span>){/if}. Edits and Colmena apply are blocked until you use a full-access login.
    </p>
  </section>
{/if}

<section class="card" aria-labelledby="set-maint" use:frame={{ title: 'Maintenance window' }}>
  <h2 id="set-maint" class="sr-only">Maintenance window</h2>
  {#if maintStub}
    <p class="muted">Maintenance API is {BACKEND_UPDATING}.</p>
  {:else}
    <label class="row">
      <input type="checkbox" bind:checked={maintEnabled} />
      <span>Enforce maintenance windows for Colmena apply</span>
    </label>
    {#if maint?.active}<p class="warn-text"><Icon name="alert" /> Currently outside the window — apply blocked unless forced.</p>{/if}
    {#if maint?.next}<p class="muted small">Next window: <span class="mono">{maint.next}</span></p>{/if}
    <label class="stack">
      <span class="muted">Note</span>
      <input bind:value={maintNote} placeholder="Optional operator note" />
    </label>
    <label class="stack">
      <span class="muted">Windows (JSON)</span>
      <textarea class="mono" rows="5" bind:value={windowsText} spellcheck="false"></textarea>
    </label>
    <button class="primary" type="button" disabled={maintBusy} onclick={saveMaint}>{maintBusy ? 'Saving…' : 'Save maintenance'}</button>
  {/if}
</section>

<section class="card" aria-labelledby="set-packs" use:frame={{ title: 'Feature packs' }}>
  <h2 id="set-packs" class="sr-only">Feature packs</h2>
  {#if packsStub}
    <p class="muted">Feature packs API is {BACKEND_UPDATING}.</p>
  {:else}
    <p class="muted small">Array of <span class="mono">{`{ name, description, features[] }`}</span>. Apply from the Features page.</p>
    <textarea class="mono" rows="8" bind:value={packsJson} spellcheck="false"></textarea>
    <button class="primary" type="button" disabled={packsBusy} onclick={savePacks}>{packsBusy ? 'Saving…' : 'Save packs'}</button>
  {/if}
</section>

<section class="card" aria-labelledby="set-tags" use:frame={{ title: 'Host tags' }}>
  <h2 id="set-tags" class="sr-only">Host tags</h2>
  {#if tagsStub}
    <p class="muted">Host tags API is {BACKEND_UPDATING}.</p>
  {:else}
    <p class="muted small">Object map <span class="mono">host → string[]</span>. Shown on machine cards. Hosts: {hosts.join(', ') || '—'}</p>
    <textarea class="mono" rows="6" bind:value={tagsJson} spellcheck="false"></textarea>
    <button class="primary" type="button" disabled={tagsBusy} onclick={saveTags}>{tagsBusy ? 'Saving…' : 'Save tags'}</button>
  {/if}
</section>

<section class="card" aria-labelledby="set-fsec" use:frame={{ title: 'Feature ↔ secret bindings' }}>
  <h2 id="set-fsec" class="sr-only">Feature secret bindings</h2>
  {#if bindingsStub}
    <p class="muted">Feature secrets API is {BACKEND_UPDATING}.</p>
  {:else}
    <p class="muted small">Object map <span class="mono">feature → secret names[]</span>. Missing secrets show as badges on Features.</p>
    <textarea class="mono" rows="6" bind:value={bindingsJson} spellcheck="false"></textarea>
    <button class="primary" type="button" disabled={bindingsBusy} onclick={saveBindings}>{bindingsBusy ? 'Saving…' : 'Save bindings'}</button>
  {/if}
</section>

<section class="card" aria-labelledby="set-olympus" use:frame={{ title: 'Olympus import' }}>
  <h2 id="set-olympus" class="sr-only">Olympus import</h2>
  {#if olympusStub}
    <p class="muted">Olympus migrate API is {BACKEND_UPDATING}. Layout wizard still offers a read-only plan.</p>
  {:else if !olympus}
    <p class="muted">No migrate plan.</p>
  {:else}
    <p class="muted">
      Scope note: applies an Olympus→dendritic import on the working copy when ready. Review steps carefully; prefer a clean tree and a branch you can discard.
    </p>
    <ol class="steps">
      {#each olympus.steps as s, i (i)}<li class="mono">{s}</li>{/each}
    </ol>
    <p class="muted small">{olympus.ready ? 'Plan is ready to confirm.' : 'Plan is not ready yet.'}</p>
    <button class="primary" type="button" disabled={!olympus.ready || olympusBusy} onclick={confirmOlympus}>
      {olympusBusy ? 'Migrating…' : 'Confirm Olympus import'}
    </button>
  {/if}
</section>

<section class="card" aria-labelledby="set-sops" use:frame={{ title: 'sops files' }}>
  <h2 id="set-sops" class="sr-only">sops files</h2>
  <p class="muted small">Browse-only: paths matching <span class="mono">secrets/</span> or <span class="mono">*secrets*.yaml</span>. Open in Code to edit.</p>
  {#if secretBusy}
    <span class="skel" style:width="28ch"></span>
  {:else if !secretFiles.length}
    <p class="muted">No matching secret files in the tree.</p>
  {:else}
    <ul class="plain">
      {#each secretFiles as p (p)}
        <li><a class="mono" href={codeLink(p)}>{p}</a></li>
      {/each}
    </ul>
  {/if}
</section>

<section class="card" aria-labelledby="set-mirror" use:frame={{ title: 'Offline mirror / substituters' }}>
  <h2 id="set-mirror" class="sr-only">Offline mirror</h2>
  <p class="muted small">
    Documented as <span class="mono">NIXMGR_SUBSTITUTERS</span> / Harmonia. Stored in this browser as a hint list shown on Health → Ops health until a dedicated ops-settings API exists.
  </p>
  <label class="stack">
    <span class="muted">Substituter URLs (one per line)</span>
    <textarea class="mono" rows="3" bind:value={substText} placeholder="http://harmonia.example:5000" spellcheck="false"></textarea>
  </label>
  <button type="button" onclick={saveSubst}>Save locally</button>
</section>

<section class="card" aria-labelledby="set-audit" use:frame={{ title: 'Audit export' }}>
  <h2 id="set-audit" class="sr-only">Audit export</h2>
  <p class="muted small">Download the server audit log for offline review.</p>
  <button type="button" disabled={auditBusy} onclick={downloadAudit}>
    <Icon name="external" /> {auditBusy ? 'Exporting…' : 'Download audit export'}
  </button>
</section>

<style>
  .banner {
    display: flex;
    gap: 1ch;
    margin-bottom: 0;
  }
  .banner :global(.ic) {
    color: var(--yellow);
  }
  .row {
    display: flex;
    gap: 1ch;
    align-items: baseline;
  }
  .stack {
    display: grid;
    gap: calc(var(--lh) / 4);
    margin: calc(var(--lh) / 2) 0;
  }
  textarea.mono {
    width: 100%;
    min-height: calc(var(--lh) * 4);
    font-family: inherit;
  }
  .warn-text {
    color: var(--yellow);
  }
  .steps {
    margin: calc(var(--lh) / 2) 0;
    padding-left: 2ch;
  }
  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .plain li {
    padding: 0.1em 0;
  }
</style>
