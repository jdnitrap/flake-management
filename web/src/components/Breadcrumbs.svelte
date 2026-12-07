<script lang="ts">
  import { targetName } from '../lib/fleet.svelte'
  import { HOME } from '../lib/packages'
  import { link, machineLink, route, type View } from '../lib/router.svelte'

  type Crumb = { label: string; href?: string }

  const titles: Partial<Record<View, string>> = {
    fleet: 'Fleet',
    machines: 'Machines',
    packages: 'Packages',
    services: 'Services',
    modules: 'Modules',
    features: 'Features',
    options: 'Options',
    health: 'Health',
    deployments: 'Deployments',
    dependencies: 'Deps',
    inputs: 'Inputs',
    changes: 'Changes',
    history: 'History',
    code: 'Code',
    settings: 'Settings',
  }

  const crumbs = $derived.by((): Crumb[] => {
    const view = route.view
    const parts = route.parts
    const out: Crumb[] = [{ label: 'Fleet', href: link('fleet') }]

    if (view === 'fleet') {
      out[0] = { label: 'Fleet' }
      return out
    }

    if (view === 'machines') {
      out.push({ label: 'Machines', href: parts[0] ? link('machines') : undefined })
      if (parts[0]) {
        const host = parts[0]
        const name = host.startsWith(HOME) ? host.slice(HOME.length) : targetName(host)
        out.push({ label: name, href: parts[1] ? machineLink(host) : undefined })
        if (parts[1]) out.push({ label: parts[1] })
      }
      return out
    }

    if (view === 'features') {
      out.push({ label: 'Features' })
      const q = route.query.q || route.query.filter
      if (q) out.push({ label: q })
      return out
    }

    if (view === 'modules') {
      out.push({ label: 'Modules', href: parts[0] ? link('modules') : undefined })
      if (parts[0]) out.push({ label: parts[0] })
      return out
    }

    if (view === 'options') {
      out.push({ label: 'Options' })
      if (parts[0]) out.push({ label: parts[0] })
      return out
    }

    if (view === 'history') {
      out.push({ label: 'History', href: parts.length ? link('history') : undefined })
      if (parts.length) out.push({ label: parts.join('/') })
      return out
    }

    if (view === 'code') {
      out.push({ label: 'Code', href: parts.length ? link('code') : undefined })
      if (parts.length) out.push({ label: parts.join('/') })
      return out
    }

    const title = titles[view] ?? view
    out.push({ label: title })
    return out
  })
</script>

<nav class="crumbs" aria-label="Breadcrumb">
  {#each crumbs as c, i (i + c.label)}
    {#if i > 0}<span class="sep" aria-hidden="true">◇</span>{/if}
    {#if c.href && i < crumbs.length - 1}
      <a class="crumb" href={c.href}>{c.label}</a>
    {:else}
      <span class="crumb" class:here={i === crumbs.length - 1} aria-current={i === crumbs.length - 1 ? 'page' : undefined}>{c.label}</span>
    {/if}
  {/each}
</nav>

<style>
  .crumbs {
    display: flex;
    gap: 0.5ch;
    align-items: baseline;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
  }
  .sep {
    flex: none;
    color: var(--accent);
  }
  .crumb {
    flex: none;
    max-width: 28ch;
    overflow: hidden;
    color: var(--fg-muted);
    text-overflow: ellipsis;
  }
  a.crumb:hover {
    color: var(--on-accent);
    background: var(--accent);
  }
  .crumb.here {
    color: var(--fg-strong);
    font-weight: 700;
  }
</style>
