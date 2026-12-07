<script lang="ts">
  import { onMount } from 'svelte'
  import { api, type MeshSecretScope, type MeshSecretsStatus } from '../lib/api'
  import { frame } from '../lib/ascii'
  import { confirmBox, toast } from '../lib/ui.svelte'
  import Icon from './Icon.svelte'

  /** Design B mesh secrets: common + per-host files and host tokens under NIXMGR_MESH_SECRETS_DIR. */
  let st = $state<MeshSecretsStatus | null>(null)
  let error = $state('')
  let busy = $state('')
  let shown = $state<Record<string, string>>({})

  let scope = $state<MeshSecretScope>('common')
  let host = $state('')
  let name = $state('')
  let value = $state('')
  let tokenHost = $state('')
  let tokenValue = $state('')

  const show = (e: unknown) => (error = e instanceof Error ? e.message : String(e))
  const keyOf = (s: MeshSecretScope, n: string, h?: string) => (s === 'host' ? `host/${h ?? ''}/${n}` : `common/${n}`)

  async function load() {
    try {
      st = await api.meshSecrets()
      error = ''
      if (st.enabled && !host) {
        const first = Object.keys(st.hosts).sort()[0]
        if (first) host = first
      }
    } catch (e) {
      show(e)
    }
  }
  onMount(load)

  async function run(what: string, fn: () => Promise<unknown>, done: string) {
    busy = what
    error = ''
    try {
      await fn()
      toast(done, 'ok')
      await load()
      return true
    } catch (e) {
      show(e)
      return false
    } finally {
      busy = ''
    }
  }

  async function saveSecret(e: SubmitEvent) {
    e.preventDefault()
    const n = name.trim()
    if (!n) return
    if (scope === 'host' && !host.trim()) {
      error = 'Pick a host for a host-scoped secret.'
      return
    }
    const body = scope === 'host' ? { scope, host: host.trim(), name: n, value } : { scope, name: n, value }
    if (await run('secret', () => api.meshSecretPut(body), `Saved ${n}`)) {
      delete shown[keyOf(scope, n, host.trim())]
      name = value = ''
    }
  }

  async function deleteSecret(s: MeshSecretScope, n: string, h?: string) {
    const label = s === 'host' ? `${n} on ${h}` : n
    const ok = await confirmBox({ title: `Delete ${n}`, message: `Delete mesh secret ${label}?`, ok: 'Delete', danger: true })
    if (!ok) return
    const body = s === 'host' ? { scope: s, host: h, name: n } : { scope: s, name: n }
    if (await run('delete', () => api.meshSecretDelete(body), `Deleted ${n}`)) delete shown[keyOf(s, n, h)]
  }

  async function reveal(s: MeshSecretScope, n: string, h?: string) {
    const ok = await confirmBox({
      title: `Reveal ${n}`,
      message: 'Show the secret value on this page? Anyone looking at the screen can read it.',
      ok: 'Reveal',
      danger: true,
    })
    if (!ok) return
    error = ''
    try {
      const r = await api.meshSecretGet(s, n, h)
      shown[keyOf(s, n, h)] = r.value
    } catch (e) {
      show(e)
    }
  }

  function hide(s: MeshSecretScope, n: string, h?: string) {
    delete shown[keyOf(s, n, h)]
    shown = { ...shown }
  }

  async function saveToken(e: SubmitEvent) {
    e.preventDefault()
    const h = tokenHost.trim()
    if (!h || !tokenValue) return
    if (await run('token', () => api.meshTokenPut(h, tokenValue), `Saved token for ${h}`)) {
      tokenHost = tokenValue = ''
    }
  }

  async function deleteToken(h: string) {
    const ok = await confirmBox({ title: `Delete token for ${h}`, message: `Remove the mesh token stored for ${h}?`, ok: 'Delete', danger: true })
    if (ok) await run('tokendel', () => api.meshTokenDelete(h), `Deleted token for ${h}`)
  }

  const hostNames = $derived(st ? [...new Set([...Object.keys(st.hosts), ...st.tokens])].sort() : [])
</script>

<section class="card block" aria-labelledby="set-mesh" use:frame={{ title: 'Mesh secrets' }}>
  <h2 id="set-mesh" class="sr-only">Mesh secrets</h2>
  <p class="muted">
    Design B: plain-file secrets for the mesh VPN under a directory the console can read and write. Separate from sops-nix Secrets above.
  </p>

  {#if !st}
    {#if error}<p class="error-text" role="alert">{error}</p>{:else}<span class="skel" style:width="36ch"></span>{/if}
  {:else if !st.enabled}
    <p class="muted">
      Mesh secrets are off. Set <span class="mono">NIXMGR_MESH_SECRETS_DIR</span> on the server (or the matching module option) to a writable directory, then restart the console.
    </p>
    {#if st.error}<p class="error-text" role="alert">{st.error}</p>{/if}
  {:else}
    <dl class="kv">
      <dt>Directory</dt>
      <dd><span class="mono">{st.dir ?? '—'}</span></dd>
      <dt>Status</dt>
      <dd>
        {#if st.healthy === false}<span class="error-text">unhealthy</span>{:else if st.healthy}<span class="ok">healthy</span>{:else}<span class="muted">unknown</span>{/if}
        {#if st.error}<span class="error-text"> · {st.error}</span>{/if}
      </dd>
    </dl>
    {#if error}<p class="error-text" role="alert">{error}</p>{/if}

    <h3>Common</h3>
    {#if !st.common.length}
      <p class="muted">No common secrets yet.</p>
    {:else}
      <ul class="plain">
        {#each st.common as n (n)}
          {@const k = keyOf('common', n)}
          <li>
            <b class="mono">{n}</b>
            <span class="spacer"></span>
            {#if shown[k]}
              <code class="val wrap">{shown[k]}</code>
              <button class="small ghost" type="button" onclick={() => hide('common', n)}>Hide</button>
            {:else}
              <button class="small" type="button" onclick={() => reveal('common', n)} disabled={!!busy}>Reveal</button>
            {/if}
            <button class="small" type="button" onclick={() => ((scope = 'common'), (name = n), (value = ''), document.getElementById('mesh-secret-value')?.focus())}>Edit</button>
            <button class="small ghost" type="button" onclick={() => deleteSecret('common', n)} disabled={!!busy}>Delete</button>
          </li>
        {/each}
      </ul>
    {/if}

    <h3>Per host</h3>
    {#if !Object.keys(st.hosts).length}
      <p class="muted">No host secrets yet.</p>
    {:else}
      {#each Object.keys(st.hosts).sort() as h (h)}
        <div class="host-block">
          <strong class="mono">{h}</strong>
          <ul class="plain">
            {#each st.hosts[h] as n (n)}
              {@const k = keyOf('host', n, h)}
              <li>
                <b class="mono">{n}</b>
                <span class="spacer"></span>
                {#if shown[k]}
                  <code class="val wrap">{shown[k]}</code>
                  <button class="small ghost" type="button" onclick={() => hide('host', n, h)}>Hide</button>
                {:else}
                  <button class="small" type="button" onclick={() => reveal('host', n, h)} disabled={!!busy}>Reveal</button>
                {/if}
                <button class="small" type="button" onclick={() => ((scope = 'host'), (host = h), (name = n), (value = ''), document.getElementById('mesh-secret-value')?.focus())}>Edit</button>
                <button class="small ghost" type="button" onclick={() => deleteSecret('host', n, h)} disabled={!!busy}>Delete</button>
              </li>
            {/each}
          </ul>
        </div>
      {/each}
    {/if}

    <form class="sub" onsubmit={saveSecret} use:frame={{ kind: 'dash', title: 'Add or update secret' }}>
      <div class="seg" role="group" aria-label="Scope">
        <button type="button" class="bare" aria-pressed={scope === 'common'} onclick={() => (scope = 'common')}>common</button>
        <button type="button" class="bare" aria-pressed={scope === 'host'} onclick={() => (scope = 'host')}>host</button>
      </div>
      {#if scope === 'host'}
        <label>
          <span>Host</span>
          <input class="mono" list="mesh-hosts" bind:value={host} required placeholder="hostname" />
        </label>
      {/if}
      <label>
        <span>Name</span>
        <input class="mono" bind:value={name} required placeholder="wg-private" />
      </label>
      <label>
        <span>Value</span>
        <textarea id="mesh-secret-value" class="mono" rows="2" bind:value spellcheck="false" autocomplete="off" required></textarea>
      </label>
      <button class="primary" type="submit" disabled={!!busy || !name.trim()}>{busy === 'secret' ? 'Saving…' : 'Save secret'}</button>
    </form>

    <h3>Tokens</h3>
    <p class="muted small">Hostnames that have a mesh token stored (values never listed here).</p>
    {#if !st.tokens.length}
      <p class="muted">No tokens yet.</p>
    {:else}
      <ul class="plain">
        {#each st.tokens as h (h)}
          <li>
            <b class="mono">{h}</b>
            <span class="spacer"></span>
            <button class="small ghost" type="button" onclick={() => deleteToken(h)} disabled={!!busy}>Delete</button>
          </li>
        {/each}
      </ul>
    {/if}
    <form class="sub" onsubmit={saveToken} use:frame={{ kind: 'dash', title: 'Set token' }}>
      <label>
        <span>Host</span>
        <input class="mono" list="mesh-hosts" bind:value={tokenHost} required placeholder="hostname" />
      </label>
      <label>
        <span>Token</span>
        <input class="mono" type="password" bind:value={tokenValue} required autocomplete="off" />
      </label>
      <button class="primary" type="submit" disabled={!!busy || !tokenHost.trim() || !tokenValue}>{busy === 'token' ? 'Saving…' : 'Save token'}</button>
    </form>
    <datalist id="mesh-hosts">
      {#each hostNames as h (h)}<option value={h}></option>{/each}
    </datalist>
  {/if}
</section>

<style>
  .block {
    display: grid;
    gap: calc(var(--lh) / 2);
  }
  .kv {
    display: grid;
    grid-template-columns: 12ch minmax(0, 1fr);
    gap: 0 2ch;
  }
  .ok {
    color: var(--ok, var(--accent));
  }
  h3 {
    margin: calc(var(--lh) / 2) 0 0;
    color: var(--accent);
    font-size: 1em;
  }
  .plain {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .plain li {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5ch 1ch;
    align-items: baseline;
    padding: calc(var(--lh) / 4) 0;
  }
  .spacer {
    flex: 1;
  }
  .host-block {
    margin-bottom: calc(var(--lh) / 2);
  }
  .sub {
    display: grid;
    gap: calc(var(--lh) / 2);
    margin-top: calc(var(--lh) / 2);
    max-width: 64ch;
  }
  .sub label {
    display: grid;
    grid-template-columns: 8ch 1fr;
    gap: 1ch;
    align-items: baseline;
  }
  .val {
    max-width: 48ch;
    overflow-wrap: anywhere;
  }
  .seg > button + button::before {
    content: '│';
  }
</style>
