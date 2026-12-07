<script lang="ts">
  import { scene, still } from '../lib/ascii'
  import { deploys, watchDeployments } from '../lib/deployments.svelte'
  import { health } from '../lib/health.svelte'
  import { serious } from '../lib/insights'
  import { link, route, type View } from '../lib/router.svelte'
  import { app, showJob } from '../lib/state.svelte'
  import { palette } from './CommandPalette.svelte'
  import Icon, { type IconName } from './Icon.svelte'

  let { collapsed = $bindable() }: { collapsed: boolean } = $props()

  const primary: { view: View; label: string; icon: IconName; key: string }[] = [
    { view: 'fleet', label: 'Fleet', icon: 'fleet', key: 'f' },
    { view: 'machines', label: 'Machines', icon: 'server', key: 'm' },
    { view: 'features', label: 'Features', icon: 'box', key: 't' },
    { view: 'changes', label: 'Changes', icon: 'diff', key: 'c' },
    { view: 'deployments', label: 'Deployments', icon: 'deploy', key: 'd' },
  ]
  const moreItems: { view: View; label: string; icon: IconName; key: string }[] = [
    { view: 'packages', label: 'Packages', icon: 'package', key: 'p' },
    { view: 'services', label: 'Services', icon: 'services', key: 's' },
    { view: 'modules', label: 'Modules', icon: 'layers', key: 'u' },
    { view: 'options', label: 'Options', icon: 'sliders', key: 'o' },
    { view: 'health', label: 'Health', icon: 'activity', key: 'a' },
    { view: 'dependencies', label: 'Deps', icon: 'grid', key: 'n' },
    { view: 'inputs', label: 'Inputs', icon: 'input', key: 'i' },
    { view: 'history', label: 'History', icon: 'history', key: 'h' },
    { view: 'code', label: 'Code', icon: 'code', key: 'e' },
    { view: 'settings', label: 'Settings', icon: 'settings', key: ',' },
  ]
  const moreViews = new Set(moreItems.map((i) => i.view))

  let moreOpen = $state(false)
  let moreEl = $state<HTMLElement>()
  // A saved rail preference, or a toggle this session, wins over the width heuristic.
  let userToggled = $state(typeof localStorage !== 'undefined' && !!localStorage.getItem('nixmgr.rail'))

  const changes = $derived(app.status?.files.length ?? 0)
  const findings = $derived(serious(health.insights))
  const errors = $derived(findings.some((i) => i.severity === 'error'))
  $effect(() => watchDeployments())
  const failedDeploys = $derived(deploys.overview?.machines.filter((m) => m.state === 'failed').length ?? 0)
  const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)
  const JOB_KINDS = new Set(['check', 'colmena', 'lock', 'update', 'update-branch', 'iso'])
  const activeJob = $derived(app.jobs.find((j) => JOB_KINDS.has(j.kind) && (j.state === 'queued' || j.state === 'running')))
  const moreActive = $derived(moreViews.has(route.view))

  function toggle() {
    userToggled = true
    collapsed = !collapsed
    localStorage.setItem('nixmgr.rail', collapsed ? 'collapsed' : 'open')
  }

  function fitWidth() {
    if (userToggled || typeof window === 'undefined') return
    collapsed = window.innerWidth < 1400
  }

  $effect(() => {
    fitWidth()
    if (typeof window === 'undefined' || typeof matchMedia !== 'function') return
    const mq = matchMedia('(max-width: 1399px)')
    const onChange = () => fitWidth()
    mq.addEventListener?.('change', onChange)
    window.addEventListener('resize', onChange)
    return () => {
      mq.removeEventListener?.('change', onChange)
      window.removeEventListener('resize', onChange)
    }
  })

  function onOutside(e: MouseEvent) {
    if (!moreOpen || !moreEl) return
    if (!moreEl.contains(e.target as Node)) moreOpen = false
  }
  function onKey(e: KeyboardEvent) {
    if (e.key === 'Escape' && moreOpen) moreOpen = false
  }
  function toggleMore(e: MouseEvent) {
    e.stopPropagation()
    moreOpen = !moreOpen
  }

  function openJob() {
    const j = activeJob
    if (!j) return
    showJob(j.id, j.kind)
  }

  // Nested diamond — matches atelier-hero mark (static when still).
  const ART = ['  ◇  ', ' ╱◆╲ ', '╱ ◇ ╲', ' ╲◆╱ ', '  ◇  ']
  const HOT = [0, 1, 2, 3, 4]
  function kiln(pre: HTMLElement) {
    if (still) {
      pre.textContent = '◇'
      return { destroy() {} }
    }
    const paint = scene(pre, (t) => {
      const hot = HOT[Math.floor(t / 5) % HOT.length]
      return ART.map((row, y) =>
        [...row]
          .map((c) => {
            if ((c === '◇' || c === '◆') && y === hot) return '◆'
            if (c === '◇') return '·'
            return c
          })
          .join(''),
      ).join('\n')
    })
    return { destroy: paint.stop }
  }
</script>

<svelte:window onpointerdown={onOutside} onkeydown={onKey} />

{#snippet item(view: View, label: string, icon: IconName, key: string)}
  <a class="item" href={link(view)} aria-current={route.view === view ? 'page' : undefined} title={`${label} (g ${key})`} onclick={() => (moreOpen = false)}>
    <Icon name={icon} />
    {#if !collapsed}
      <span class="label">{label}</span>
      <kbd class="hint" aria-hidden="true">g {key}</kbd>
    {/if}
    {#if view === 'changes' && activeJob}<span class="dot busy" aria-label="A job is running"></span>{/if}
    {#if view === 'changes' && changes}<span class="count num" aria-label="{changes} changed files">{changes}</span>
    {:else if view === 'deployments' && failedDeploys}<span class="count num err" aria-label="{failedDeploys} failed deployments">{failedDeploys}</span>
    {:else if view === 'health' && findings.length}<span class="count num" class:warn={!errors} class:err={errors} aria-label="{findings.length} errors and warnings">{findings.length}</span>
    {/if}
  </a>
{/snippet}

<header class="strip" class:collapsed aria-label="Main">
  <a class="brand" href="#/fleet" aria-label="Flake Management, fleet">
    <pre class="mark-art nofx" aria-hidden="true" use:kiln></pre>
    <span class="name">flake·mgmt</span>
  </a>
  <nav class="primary" aria-label="Browse">
    {#each primary as i (i.view)}{@render item(i.view, i.label, i.icon, i.key)}{/each}
  </nav>

  <div class="more pop" bind:this={moreEl}>
    <button
      class="item more-btn bare"
      class:active={moreActive}
      aria-haspopup="menu"
      aria-expanded={moreOpen}
      aria-controls="nav-more-menu"
      aria-current={moreActive ? 'true' : undefined}
      title="More views"
      onclick={toggleMore}
    >
      <Icon name="more" />
      {#if !collapsed}<span class="label">More ▾</span>{/if}
    </button>
    {#if moreOpen}
      <div id="nav-more-menu" class="menu" role="menu" aria-label="More views" onpointerdown={(e) => e.stopPropagation()}>
        {#each moreItems as i (i.view)}
          <a
            class="menu-item"
            role="menuitem"
            href={link(i.view)}
            aria-current={route.view === i.view ? 'page' : undefined}
            title={`${i.label} (g ${i.key})`}
            onclick={() => (moreOpen = false)}
          >
            <Icon name={i.icon} />
            <span class="label">{i.label}</span>
            <kbd class="hint-always" aria-hidden="true">g {i.key}</kbd>
            {#if i.view === 'health' && findings.length}<span class="count num" class:warn={!errors} class:err={errors}>{findings.length}</span>{/if}
          </a>
        {/each}
      </div>
    {/if}
  </div>

  <span class="spacer"></span>

  {#if activeJob}
    <button class="job-chip bare" onclick={openJob} title="Open job log" aria-label="{activeJob.kind} {activeJob.state}">
      <span class="dot busy"></span>
      <span class="job-kind">{activeJob.kind}</span>
      <span class="job-state">{activeJob.state}</span>
    </button>
  {/if}

  <button class="find bare" onclick={() => (palette.open = true)} title={`Search and run (${mac ? '⌘' : 'Ctrl'} K)`} aria-label="Search and run commands" aria-keyshortcuts={mac ? 'Meta+K' : 'Control+K'}>
    <Icon name="search" />
    {#if !collapsed}<span class="label">Search</span>{/if}
    <kbd class="keys" aria-hidden="true">{mac ? '⌘' : '^'}K</kbd>
  </button>
  <a class="item gear" href={link('settings')} aria-current={route.view === 'settings' ? 'page' : undefined} title="Settings (g ,)" aria-label="Settings">
    <Icon name="settings" />
  </a>
  <button class="item collapse bare" onclick={toggle} aria-label={collapsed ? 'Show nav labels' : 'Hide nav labels'} aria-expanded={!collapsed} title={collapsed ? 'Show labels' : 'Compact'}>
    <Icon name="sidebar" />
  </button>
</header>

<style>
  .strip {
    display: flex;
    flex: none;
    align-items: stretch;
    gap: 0;
    width: 100%;
    height: calc(var(--lh) * 3);
    /* overflow must stay visible so the More menu is not clipped */
    overflow: visible;
    padding: 0 1ch;
    border-bottom: 1px solid color-mix(in srgb, var(--accent) 35%, var(--line));
    background: linear-gradient(to bottom, color-mix(in srgb, var(--accent) 6%, var(--bg-rail)), var(--bg-rail));
    box-shadow: 0 1px 24px rgb(232 168 90 / 0.08);
  }
  .strip.collapsed {
    height: calc(var(--lh) * 2);
  }
  .brand {
    display: flex;
    flex: none;
    gap: 1ch;
    align-items: center;
    padding: 0 1ch 0 0;
    color: var(--fg-strong);
    font-weight: 700;
    white-space: nowrap;
  }
  .brand:hover {
    color: var(--on-accent);
    background: var(--accent);
  }
  .mark-art {
    margin: 0;
    color: var(--accent);
    font-size: 9px;
    line-height: 10px;
    text-shadow: var(--glow);
  }
  .brand:hover .mark-art {
    color: inherit;
    text-shadow: none;
  }
  .name {
    letter-spacing: 0.12em;
    text-transform: lowercase;
    text-shadow: var(--glow-soft);
  }
  .collapsed .name {
    display: none;
  }
  .primary {
    display: flex;
    flex: none;
    align-items: stretch;
  }
  .spacer {
    flex: 1;
    min-width: 1ch;
  }
  .find {
    display: flex;
    flex: none;
    gap: 1ch;
    align-items: center;
    padding: 0 1ch;
    color: var(--fg-muted);
    font-weight: 400;
    background: var(--bg-input);
  }
  .find:hover {
    color: var(--fg-strong);
    background: var(--bg-active);
  }
  .keys {
    padding: 0;
    color: inherit;
    background: none;
  }
  .item {
    display: flex;
    flex: none;
    gap: 0.5ch;
    align-items: center;
    height: 100%;
    padding: 0 1ch;
    overflow: hidden;
    color: var(--fg);
    font-weight: 400;
    white-space: nowrap;
    text-align: left;
    border-bottom: 2px solid transparent;
  }
  .item :global(.ic) {
    width: 2ch;
    color: var(--accent);
  }
  .item:hover {
    color: var(--fg-strong);
    background: var(--bg-hover);
  }
  .item[aria-current='page'],
  .more-btn.active {
    color: var(--fg-strong);
    font-weight: 700;
    border-bottom-color: var(--accent);
    background: var(--bg-raised);
  }
  .item[aria-current='page'] :global(.ic),
  .more-btn.active :global(.ic) {
    color: var(--accent-strong);
  }
  .label {
    color: inherit;
  }
  .hint {
    display: none;
    margin-left: 0.5ch;
    padding: 0;
    color: var(--fg-faint);
    font-weight: 400;
    background: none;
  }
  .item:hover .hint,
  .item:focus-visible .hint {
    display: inline;
  }
  .hint-always {
    margin-left: auto;
    padding: 0 0 0 1ch;
    color: var(--fg-faint);
    font-weight: 400;
    background: none;
  }
  .item .count {
    min-width: 2ch;
    margin-left: 0.5ch;
  }
  .collapse,
  .gear {
    padding: 0 1ch;
  }
  .pop {
    position: relative;
    display: flex;
    flex: none;
    align-items: stretch;
  }
  .more-btn {
    height: 100%;
  }
  .menu {
    position: absolute;
    top: calc(100% - 1px);
    left: 0;
    z-index: 60;
    display: flex;
    flex-direction: column;
    min-width: 28ch;
    max-height: min(70vh, calc(var(--lh) * 24));
    overflow-y: auto;
    padding: calc(var(--lh) * 0.5) 0;
    border: 1px solid var(--line);
    background: var(--bg-raised);
    box-shadow: 0 4px 0 var(--shade);
  }
  .menu-item {
    display: flex;
    gap: 1ch;
    align-items: center;
    width: 100%;
    padding: 0 1ch;
    color: var(--fg);
    font-weight: 400;
    text-align: left;
  }
  .menu-item :global(.ic) {
    width: 2ch;
    color: var(--accent);
  }
  .menu-item:hover {
    color: var(--fg-strong);
    background: var(--bg-hover);
  }
  .menu-item[aria-current='page'] {
    color: var(--fg-strong);
    font-weight: 700;
    background: var(--bg-active);
  }
  .job-chip {
    display: flex;
    flex: none;
    gap: 0.5ch;
    align-items: center;
    height: calc(var(--lh) * 1.5);
    align-self: center;
    margin: 0 1ch;
    padding: 0 1ch;
    color: var(--accent);
    font-weight: 400;
    white-space: nowrap;
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }
  .job-chip:hover {
    color: var(--on-accent);
    background: var(--accent);
  }
  .job-kind {
    text-transform: lowercase;
  }
  .job-state {
    color: inherit;
    opacity: 0.85;
  }
</style>
