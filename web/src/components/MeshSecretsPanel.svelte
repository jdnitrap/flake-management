<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { api, type MeshSecretScope, type MeshSecretsStatus } from '../lib/api'
  import { frame } from '../lib/ascii'
  import { confirmBox, toast } from '../lib/ui.svelte'
  import { copyText } from '../lib/util'
  import Icon from './Icon.svelte'

  /** Design B mesh secrets: common + per-host files and host tokens under NIXMGR_MESH_SECRETS_DIR. */
  const AUDIT_KEY = 'nixmgr.mesh-audit'
  type AuditEntry = { at: string; action: string; name: string }

  let st = $state<MeshSecretsStatus | null>(null)
  let error = $state('')
  let busy = $state('')
  let shown = $state<Record<string, string>>({})
  let clearTimers = $state<Record<string, ReturnType<typeof setTimeout>>>({})
  let clientAudit = $state<AuditEntry[]>(loadClientAudit())
  let serverAudit = $state<string[]>([])
  let rotated = $state<{ host: string; token: string } | null>(null)
  let rotateClear: ReturnType<typeof setTimeout> | undefined

  let scope = $state<MeshSecretScope>('common')
  let host = $state('')
  let name = $state('')
  let value = $state('')
  let tokenHost = $state('')
  let tokenValue = $state('')

  const show = (e: unknown) => (error = e instanceof Error ? e.message : String(e))
  const keyOf = (s: MeshSecretScope, n: string, h?: string) => (s === 'host' ? `host/${h ?? ''}/${n}` : `common/${n}`)

  function loadClientAudit(): AuditEntry[] {
    try {
      const raw = localStorage.getItem(AUDIT_KEY)
      const parsed = raw ? (JSON.parse(raw) as AuditEntry[]) : []
      return Array.isArray(parsed) ? parsed.slice(-40) : []
    } catch {
      return []
    }
  }

  function pushAudit(action: string, name: string) {
    const entry = { at: new Date().toISOString(), action, name }
    clientAudit = [...clientAudit, entry].slice(-40)
    try {
      localStorage.setItem(AUDIT_KEY, JSON.stringify(clientAudit))
    } catch {
      /* ignore quota */
    }
  }

  function clearShownKey(k: string) {
    if (clearTimers[k]) clearTimeout(clearTimers[k])
    delete clearTimers[k]
    delete shown[k]
    shown = { ...shown }
    clearTimers = { ...clearTimers }
  }

  function scheduleClear(k: string) {
    if (clearTimers[k]) clearTimeout(clearTimers[k])
    clearTimers[k] = setTimeout(() => clearShownKey(k), 15_000)
    clearTimers = { ...clearTimers }
  }

  function onRevealBlur() {
    for (const k of Object.keys(shown)) clearShownKey(k)
    if (rotated) {
      rotated = null
      if (rotateClear) clearTimeout(rotateClear)
    }
  }

  async function load() {
    try {
      st = await api.meshSecrets()
      error = ''
      serverAudit = st.audit ?? (await api.meshSecretsAudit().catch(() => []))
      if (st.enabled && !host) {
        const first = Object.keys(st.hosts).sort()[0]
        if (first) host = first
      }
    } catch (e) {
      show(e)
    }
  }
  onMount(load)
  onDestroy(() => {
    for (const t of Object.values(clearTimers)) clearTimeout(t)
    if (rotateClear) clearTimeout(rotateClear)
  })

  async function run(what: string, fn: () => Promise<unknown>, done: string, audit?: { action: string; name: string }) {
    busy = what
    error = ''
    try {
      await fn()
      if (audit) pushAudit(audit.action, audit.name)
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
    const label = scope === 'host' ? `${n}@${host.trim()}` : n
    if (await run('secret', () => api.meshSecretPut(body), `Saved ${n}`, { action: 'write', name: label })) {
      clearShownKey(keyOf(scope, n, host.trim()))
      name = value = ''
    }
  }

  async function deleteSecret(s: MeshSecretScope, n: string, h?: string) {
    const label = s === 'host' ? `${n} on ${h}` : n
    const ok = await confirmBox({ title: `Delete ${n}`, message: `Delete mesh secret ${label}?`, ok: 'Delete', danger: true })
    if (!ok) return
    const body = s === 'host' ? { scope: s, host: h, name: n } : { scope: s, name: n }
    if (await run('delete', () => api.meshSecretDelete(body), `Deleted ${n}`, { action: 'delete', name: label })) clearShownKey(keyOf(s, n, h))
  }

  async function reveal(s: MeshSecretScope, n: string, h?: string) {
    const ok = await confirmBox({
      title: `Reveal ${n}`,
      message: 'Show the secret value on this page? Anyone looking at the screen can read it. It clears after 15 seconds or when you leave the panel.',
      ok: 'Reveal',
      danger: true,
    })
    if (!ok) return
    error = ''
    try {
      const r = await api.meshSecretGet(s, n, h)
      const k = keyOf(s, n, h)
      shown[k] = r.value
      shown = { ...shown }
      scheduleClear(k)
    } catch (e) {
      show(e)
    }
  }

  function hide(s: MeshSecretScope, n: string, h?: string) {
    clearShownKey(keyOf(s, n, h))
  }

  async function saveToken(e: SubmitEvent) {
    e.preventDefault()
    const h = tokenHost.trim()
    if (!h || !tokenValue) return
    if (await run('token', () => api.meshTokenPut(h, tokenValue), `Saved token for ${h}`, { action: 'write', name: `token:${h}` })) {
      tokenHost = tokenValue = ''
    }
  }

  async function deleteToken(h: string) {
    const ok = await confirmBox({ title: `Delete token for ${h}`, message: `Remove the mesh token stored for ${h}?`, ok: 'Delete', danger: true })
    if (ok) await run('tokendel', () => api.meshTokenDelete(h), `Deleted token for ${h}`, { action: 'delete', name: `token:${h}` })
  }

  function randomToken(): string {
    const bytes = new Uint8Array(32)
    crypto.getRandomValues(bytes)
    return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
  }

  async function rotateToken(h: string) {
    const hostName = h.trim() || tokenHost.trim()
    if (!hostName) {
      error = 'Pick a host to rotate a token for.'
      return
    }
    const ok = await confirmBox({
      title: `Rotate token for ${hostName}?`,
      message: 'A new random token is stored. The previous value is replaced. You will see the new token once.',
      ok: 'Rotate',
      danger: true,
    })
    if (!ok) return
    const token = randomToken()
    if (await run('rotate', () => api.meshTokenPut(hostName, token), `Rotated token for ${hostName}`, { action: 'rotate', name: `token:${hostName}` })) {
      rotated = { host: hostName, token }
      if (rotateClear) clearTimeout(rotateClear)
      rotateClear = setTimeout(() => (rotated = null), 15_000)
    }
  }

  async function copyRotated() {
    if (!rotated) return
    if (await copyText(rotated.token)) toast('Token copied', 'ok')
  }

  const hostNames = $derived(st ? [...new Set([...Object.keys(st.hosts), ...st.tokens])].sort() : [])
  const recentClient = $derived(clientAudit.slice(-10).reverse())
  const recentServer = $derived((serverAudit.length ? serverAudit : st?.audit ?? []).slice(-10).reverse())
</script>

<section class="card block" aria-labelledby="set-mesh" use:frame={{ title: 'Mesh secrets' }} onfocusout={(e) => {
  const next = e.relatedTarget
  if (next instanceof Node && e.currentTarget.contains(next)) return
  onRevealBlur()
}}>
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
    <p class="muted small">Hostnames that have a mesh token stored (values never listed here). Reveal is not offered; rotate generates a new one.</p>
    {#if !st.tokens.length}
      <p class="muted">No tokens yet.</p>
    {:else}
      <ul class="plain">
        {#each st.tokens as h (h)}
          {@const meta = st.tokenMeta?.find((t) => t.host === h)}
          <li>
            <b class="mono">{h}</b>
            {#if meta?.expiringSoon}
              <span class="chip warn-chip" title={meta.expires ? `Expires ${meta.expires}` : 'Expiring soon'}>expiring soon</span>
            {:else if meta?.expires}
              <span class="muted small" title="Token expiry">exp {meta.expires}</span>
            {/if}
            <span class="spacer"></span>
            <button class="small" type="button" onclick={() => rotateToken(h)} disabled={!!busy}>Rotate token</button>
            <button class="small ghost" type="button" onclick={() => deleteToken(h)} disabled={!!busy}>Delete</button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if rotated}
      <div class="rotated" role="status" data-tone="warn" use:frame={{ kind: 'dash', title: `New token · ${rotated.host}` }}>
        <code class="val wrap mono">{rotated.token}</code>
        <button class="small" type="button" onclick={copyRotated}><Icon name="copy" /> Copy</button>
        <button class="small ghost" type="button" onclick={() => (rotated = null)}>Hide</button>
        <span class="muted small">Clears in 15s</span>
      </div>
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
      <div class="row">
        <button class="primary" type="submit" disabled={!!busy || !tokenHost.trim() || !tokenValue}>{busy === 'token' ? 'Saving…' : 'Save token'}</button>
        <button type="button" disabled={!!busy || !tokenHost.trim()} onclick={() => rotateToken(tokenHost)}>{busy === 'rotate' ? 'Rotating…' : 'Rotate token'}</button>
      </div>
    </form>
    <datalist id="mesh-hosts">
      {#each hostNames as h (h)}<option value={h}></option>{/each}
    </datalist>

    <h3>Audit</h3>
    <p class="muted small">Recent writes and deletes (names only). Server log under the mesh dir; this browser keeps the last actions too.</p>
    {#if recentServer.length}
      <ul class="audit mono small">
        {#each recentServer as line (line)}<li>{line}</li>{/each}
      </ul>
    {/if}
    {#if recentClient.length}
      <ul class="audit muted small">
        {#each recentClient as e (e.at + e.action + e.name)}
          <li>{e.at} · {e.action} · {e.name}</li>
        {/each}
      </ul>
    {:else if !recentServer.length}
      <p class="muted">No audit entries yet.</p>
    {/if}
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
  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .rotated {
    display: flex;
    flex-wrap: wrap;
    gap: 1ch;
    align-items: baseline;
  }
  .audit {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .audit li {
    padding: 0.1em 0;
  }
  .warn-chip {
    padding: 0 1ch;
    color: var(--yellow);
    border: 1px solid var(--yellow);
  }
</style>
