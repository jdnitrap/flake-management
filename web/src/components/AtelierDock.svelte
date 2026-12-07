<script lang="ts">
  import { link } from '../lib/router.svelte'
  import { app } from '../lib/state.svelte'
  import Icon from './Icon.svelte'

  /** Fleet landing strip — dendritic/ops shortcuts Olympus does not have. */
  const layout = $derived(app.info?.layout || 'auto')
  const mesh = $derived(!!app.info?.meshSecrets)
  const dns = $derived((app.info?.checkDns ?? []).length > 0)
</script>

<aside class="dock" aria-label="Atelier shortcuts">
  <div class="chips" role="list">
    <span class="chip layout" role="listitem" title="Fleet layout detected for managed writes">
      <Icon name="layers" /> layout <b class="mono">{layout}</b>
    </span>
    {#if dns}
      <span class="chip ok" role="listitem" title="Checks use public DNS inside the console service">
        <Icon name="activity" /> check dns
      </span>
    {/if}
    {#if mesh}
      <span class="chip ok" role="listitem" title="Design B mesh-secrets store is configured">
        <Icon name="key" /> mesh secrets
      </span>
    {/if}
  </div>
  <nav class="acts" aria-label="Quick actions">
    <a class="act" href={link('features')} title="Dendritic features (g t)"><Icon name="box" /> Features</a>
    <a class="act" href={link('deployments', [], { colmena: '1' })} title="Colmena push/build"><Icon name="deploy" /> Colmena</a>
    <a class="act" href={link('settings')} title="Mesh secrets and console settings"><Icon name="settings" /> Settings</a>
    <a class="act" href={link('changes')} title="Review computers.nix and managed edits (g c)"><Icon name="diff" /> Changes</a>
  </nav>
</aside>

<style>
  .dock {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch 2ch;
    align-items: center;
    justify-content: space-between;
    padding: calc(var(--lh) / 2) 1ch;
    border-bottom: 1px solid color-mix(in srgb, var(--accent) 30%, var(--line));
    background: linear-gradient(to right, color-mix(in srgb, var(--accent) 8%, var(--bg-raised)), var(--bg-raised) 40%);
    box-shadow: inset 0 -1px 0 rgb(232 168 90 / 0.12);
  }
  .chips,
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: center;
  }
  .chip {
    display: inline-flex;
    gap: 0.5ch;
    align-items: baseline;
    padding: 0 1ch;
    color: var(--fg-muted);
    border: 1px solid var(--line);
    background: var(--bg);
  }
  .chip.layout b {
    color: var(--accent);
    font-weight: 700;
  }
  .chip.ok {
    color: var(--fg-strong);
    border-color: color-mix(in srgb, var(--accent) 45%, var(--line));
  }
  .chip :global(.ic) {
    color: var(--accent);
  }
  .act {
    display: inline-flex;
    gap: 0.5ch;
    align-items: baseline;
    padding: 0 1ch;
    color: var(--fg-strong);
    border-bottom: 2px solid transparent;
  }
  .act:hover {
    color: var(--on-accent);
    background: var(--accent);
  }
  .act:focus-visible {
    border-bottom-color: var(--accent);
  }
  .act :global(.ic) {
    color: var(--accent);
  }
  .act:hover :global(.ic) {
    color: inherit;
  }
</style>
