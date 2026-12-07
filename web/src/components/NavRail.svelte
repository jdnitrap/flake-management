<script lang="ts">
  import { scene } from '../lib/ascii'
  import { deploys, watchDeployments } from '../lib/deployments.svelte'
  import { health } from '../lib/health.svelte'
  import { serious } from '../lib/insights'
  import { link, route, type View } from '../lib/router.svelte'
  import { app } from '../lib/state.svelte'
  import { palette } from './CommandPalette.svelte'
  import Icon, { type IconName } from './Icon.svelte'

  let { collapsed = $bindable() }: { collapsed: boolean } = $props()

  const primary: { view: View; label: string; icon: IconName; key: string }[] = [
    { view: 'fleet', label: 'Fleet', icon: 'fleet', key: 'f' },
    { view: 'machines', label: 'Machines', icon: 'server', key: 'm' },
    { view: 'packages', label: 'Packages', icon: 'package', key: 'p' },
    { view: 'services', label: 'Services', icon: 'services', key: 's' },
    { view: 'modules', label: 'Modules', icon: 'layers', key: 'u' },
    { view: 'features', label: 'Features', icon: 'box', key: 't' },
    { view: 'options', label: 'Options', icon: 'sliders', key: 'o' },
  ]
  const ops: { view: View; label: string; icon: IconName; key: string }[] = [
    { view: 'health', label: 'Health', icon: 'activity', key: 'a' },
    { view: 'deployments', label: 'Deployments', icon: 'deploy', key: 'd' },
    { view: 'dependencies', label: 'Deps', icon: 'grid', key: 'n' },
    { view: 'inputs', label: 'Inputs', icon: 'input', key: 'i' },
    { view: 'changes', label: 'Changes', icon: 'diff', key: 'c' },
    { view: 'history', label: 'History', icon: 'history', key: 'h' },
    { view: 'code', label: 'Code', icon: 'code', key: 'e' },
  ]
  const changes = $derived(app.status?.files.length ?? 0)
  const findings = $derived(serious(health.insights))
  const errors = $derived(findings.some((i) => i.severity === 'error'))
  // Machines report deployments at any time: check gently everywhere, for this badge and the graph's.
  $effect(() => watchDeployments())
  const failedDeploys = $derived(deploys.overview?.machines.filter((m) => m.state === 'failed').length ?? 0)
  const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)
  const running = $derived(app.jobs.some((j) => ['check', 'lock', 'update'].includes(j.kind) && (j.state === 'running' || j.state === 'queued')))

  function toggle() {
    collapsed = !collapsed
    localStorage.setItem('nixmgr.rail', collapsed ? 'collapsed' : 'open')
  }

  // Compact kiln glyph for the brand strip — copper pulse.
  const ART = ['╱◇╲', '─◆─', '╲◇╱']
  const HOT = [0, 1, 2]
  function kiln(pre: HTMLElement) {
    const paint = scene(pre, (t) => {
      const hot = HOT[Math.floor(t / 6) % HOT.length]
      return ART.map((row, y) =>
        [...row]
          .map((c) => {
            if (c === '◇' && y === hot) return '◆'
            if (c === '◇') return '·'
            return c
          })
          .join(''),
      ).join('\n')
    })
    return { destroy: paint.stop }
  }
</script>

{#snippet item(view: View, label: string, icon: IconName, key: string)}
  <a class="item" href={link(view)} aria-current={route.view === view ? 'page' : undefined} title={`${label} (g ${key})`}>
    <Icon name={icon} />
    {#if !collapsed}<span class="label">{label}</span>{/if}
    {#if view === 'changes' && running}<span class="dot busy" aria-label="A check is running"></span>{/if}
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
  <div class="rule" aria-hidden="true"></div>
  <nav class="ops" aria-label="Operate">
    {#each ops as i (i.view)}{@render item(i.view, i.label, i.icon, i.key)}{/each}
  </nav>
  <span class="spacer"></span>
  <button class="find bare" onclick={() => (palette.open = true)} title={`Search and run (${mac ? '⌘' : 'Ctrl'} K)`} aria-label="Search and run commands" aria-keyshortcuts={mac ? 'Meta+K' : 'Control+K'}>
    <Icon name="search" />
    {#if !collapsed}<span class="label">Search</span>{/if}
    <kbd class="keys" aria-hidden="true">{mac ? '⌘' : '^'}K</kbd>
  </button>
  {@render item('settings', 'Settings', 'settings', ',')}
  <button class="item collapse bare" onclick={toggle} aria-label={collapsed ? 'Show nav labels' : 'Hide nav labels'} aria-expanded={!collapsed} title={collapsed ? 'Show labels' : 'Compact'}>
    <Icon name="sidebar" />
  </button>
</header>

<style>
  /* Top brand strip — horizontal atelier chrome, not a left Cellwork rail. */
  .strip {
    display: flex;
    flex: none;
    align-items: stretch;
    gap: 0;
    width: 100%;
    height: calc(var(--lh) * 3);
    overflow-x: auto;
    overflow-y: hidden;
    padding: 0 1ch;
    border-bottom: 1px solid var(--line);
    background: var(--bg-rail);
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
    font-size: 10px;
    line-height: 11px;
  }
  .brand:hover .mark-art {
    color: inherit;
  }
  .name {
    letter-spacing: 0.04em;
    text-transform: lowercase;
  }
  .collapsed .name {
    display: none;
  }
  .primary,
  .ops {
    display: flex;
    flex: none;
    align-items: stretch;
  }
  .rule {
    flex: none;
    width: 1px;
    margin: calc(var(--lh) * 0.5) 1ch;
    background: var(--line);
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
  /* Where you are: copper underline, not full reverse-video block. */
  .item[aria-current='page'] {
    color: var(--fg-strong);
    font-weight: 700;
    border-bottom-color: var(--accent);
    background: var(--bg-raised);
  }
  .item[aria-current='page'] :global(.ic) {
    color: var(--accent-strong);
  }
  .label {
    color: inherit;
  }
  .item .count {
    min-width: 2ch;
    margin-left: 0.5ch;
  }
  .collapse {
    padding: 0 1ch;
  }
</style>
