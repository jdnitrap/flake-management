<script lang="ts">
  import Icon from '../Icon.svelte'
  import JobLog from '../JobLog.svelte'
  import { frame } from '../../lib/ascii'
  import { fleet, healthy } from '../../lib/fleet.svelte'
  import { app, startJob } from '../../lib/state.svelte'

  /** Push or build selected hosts with Colmena (job kind colmena). */
  let {
    applyBlocked = false,
    applyBlockedReason = '',
  }: {
    /** Live comin rollout on selected targets: disable apply (build still allowed). */
    applyBlocked?: boolean
    applyBlockedReason?: string
  } = $props()

  const hostNames = $derived(healthy().map((h) => h.name).sort())
  let selected = $state<string[]>([])
  let useFleet = $state(false)
  let action = $state<'apply' | 'build' | 'dry-run'>('apply')
  let logOpen = $state(true)

  const targets = $derived(useFleet ? ['@fleet'] : selected)
  const running = $derived(app.jobs.some((j) => j.kind === 'colmena' && (j.state === 'queued' || j.state === 'running')))
  const job = $derived.by(() => {
    const i = app.inspect
    const shown = i?.kind === 'job' ? app.jobs.find((j) => j.id === i.id && j.kind === 'colmena') : undefined
    return shown ?? app.jobs.find((j) => j.kind === 'colmena')
  })
  const blockApply = $derived(applyBlocked && action === 'apply')
  const actionLabel = $derived(action === 'apply' ? 'Colmena apply' : action === 'build' ? 'Colmena build' : 'Colmena dry-run')

  function toggleHost(h: string) {
    useFleet = false
    selected = selected.includes(h) ? selected.filter((x) => x !== h) : [...selected, h].sort()
  }

  async function run() {
    if (!targets.length || blockApply) return
    logOpen = true
    await startJob({ kind: 'colmena', action, targets })
  }
</script>

<div class="colmena" aria-labelledby="colmena-title">
  <h2 id="colmena-title" class="sr-only">Colmena</h2>
  <p class="muted">
    Build or apply selected machines with Colmena against this working copy. Prefer comin for routine deploys; use Colmena for a one-shot push.
  </p>
  <p class="warn" role="status" data-tone="warn" use:frame={{ kind: 'dash', title: 'Caution' }}>
    <Icon name="alert" /> Do not run Colmena while comin is switching the same host — both would fight over the system profile.
  </p>

  <div class="row">
    <span class="label">Action</span>
    <div class="seg" role="group" aria-label="Colmena action">
      <button type="button" class="bare" aria-pressed={action === 'apply'} onclick={() => (action = 'apply')}>apply</button>
      <button type="button" class="bare" aria-pressed={action === 'build'} onclick={() => (action = 'build')}>build</button>
      <button type="button" class="bare" aria-pressed={action === 'dry-run'} onclick={() => (action = 'dry-run')}>dry-run</button>
    </div>
  </div>

  <div class="row">
    <span class="label">Targets</span>
    <label class="pick">
      <input type="checkbox" checked={useFleet} onchange={(e) => ((useFleet = e.currentTarget.checked), useFleet && (selected = []))} />
      <span class="mono">@fleet</span>
      <span class="muted">all hosts Colmena knows</span>
    </label>
  </div>

  {#if !useFleet}
    {#if !hostNames.length}
      <p class="muted">{fleet.model ? 'No evaluated machines.' : 'Waiting for the fleet model…'}</p>
    {:else}
      <ul class="hosts">
        {#each hostNames as h (h)}
          <li>
            <label>
              <input type="checkbox" checked={selected.includes(h)} onchange={() => toggleHost(h)} />
              <span class="mono">{h}</span>
            </label>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}

  {#if blockApply && applyBlockedReason}
    <p class="blocked muted" role="status" data-tone="warn" use:frame={{ kind: 'dash', title: 'Apply paused' }}>
      <Icon name="alert" /> {applyBlockedReason}
    </p>
  {/if}

  <div class="actions">
    <button class="primary" disabled={running || !targets.length || blockApply} onclick={run}>
      <Icon name="deploy" />
      {running ? 'Colmena running…' : actionLabel}
    </button>
    {#if targets.length && !useFleet}<span class="muted small">{targets.join(', ')}</span>{/if}
  </div>

  {#if job}
    <div class="job" data-tone={job.state === 'failed' ? 'err' : job.state === 'passed' ? 'ok' : 'accent'} use:frame={{ title: `Job ${job.action ?? ''}`, animate: true }}>
      <div class="job-head">
        <span class="badge {job.state === 'running' || job.state === 'queued' ? 'busy' : job.state === 'passed' ? 'ok' : job.state === 'failed' ? 'err' : ''}">{job.state}</span>
        {#if job.targets?.length}<span class="mono muted">{job.targets.join(', ')}</span>{/if}
        <span class="spacer"></span>
        <button class="link" onclick={() => (logOpen = !logOpen)} aria-expanded={logOpen}>{logOpen ? 'Hide log' : 'Show log'}</button>
      </div>
      {#if logOpen}<div class="log">{#key job.id}<JobLog jobId={job.id} compact />{/key}</div>{/if}
    </div>
  {/if}
</div>

<style>
  .colmena {
    display: grid;
    gap: calc(var(--lh) / 2);
  }
  .warn,
  .blocked {
    display: flex;
    gap: 1ch;
    align-items: baseline;
  }
  .warn :global(.ic),
  .blocked :global(.ic) {
    color: var(--warn, var(--accent));
  }
  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    align-items: baseline;
  }
  .label {
    flex: none;
    width: 8ch;
    color: var(--fg-muted);
  }
  .pick {
    display: flex;
    gap: 1ch;
    align-items: baseline;
  }
  .hosts {
    display: flex;
    flex-wrap: wrap;
    gap: calc(var(--lh) / 2) 2ch;
    margin: 0;
    padding: 0 0 0 10ch;
    list-style: none;
  }
  .hosts label {
    display: flex;
    gap: 1ch;
    align-items: baseline;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    align-items: baseline;
  }
  .seg > button + button::before {
    content: '│';
  }
  .job {
    margin-top: calc(var(--lh) / 2);
  }
  .job-head {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .log {
    margin-top: calc(var(--lh) / 2);
  }
</style>
