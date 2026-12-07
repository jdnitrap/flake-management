<script lang="ts">
  import { onMount } from 'svelte'
  import { frame } from '../lib/ascii'

  let open = $state(false)

  const rows: { keys: string; what: string }[] = [
    { keys: 'g f', what: 'Fleet' },
    { keys: 'g m', what: 'Machines' },
    { keys: 'g t', what: 'Features (dendritic)' },
    { keys: 'g c', what: 'Changes' },
    { keys: 'g d', what: 'Deployments / Colmena' },
    { keys: 'g a', what: 'Health' },
    { keys: 'g e', what: 'Code' },
    { keys: 'g ,', what: 'Settings' },
    { keys: '⌘/Ctrl K', what: 'Command palette' },
    { keys: '/', what: 'Search on this page' },
    { keys: '?', what: 'This keymap' },
  ]

  onMount(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return
      const t = e.target as HTMLElement | null
      if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
      if (e.key === '?' || (e.key === '/' && e.shiftKey)) {
        e.preventDefault()
        open = !open
      } else if (e.key === 'Escape' && open) {
        e.preventDefault()
        open = false
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })
</script>

{#if open}
  <dialog class="help" open onclose={() => (open = false)} onclick={(e) => e.target === e.currentTarget && (open = false)}>
    <div class="panel" use:frame={{ kind: 'double', shadow: true, title: '◇ Keymap' }} role="document">
      <h2 class="sr-only">Keyboard map</h2>
      <p class="muted">Flake Management — go chords and atelier shortcuts.</p>
      <table class="data">
        <thead><tr><th>Keys</th><th>Action</th></tr></thead>
        <tbody>
          {#each rows as r (r.keys)}
            <tr><td class="mono">{r.keys}</td><td>{r.what}</td></tr>
          {/each}
        </tbody>
      </table>
      <p class="row"><button class="primary" onclick={() => (open = false)}>Close</button></p>
    </div>
  </dialog>
{/if}

<style>
  .help {
    position: fixed;
    inset: 0;
    z-index: 80;
    display: grid;
    place-items: center;
    margin: 0;
    padding: 2ch;
    border: none;
    background: var(--scrim);
  }
  .panel {
    max-width: 56ch;
    padding: var(--lh) 2ch;
    color: var(--fg);
    background: var(--bg-raised);
  }
  .panel table {
    width: 100%;
    margin: var(--lh) 0;
  }
</style>
