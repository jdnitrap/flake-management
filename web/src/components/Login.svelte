<script lang="ts">
  import { onMount } from 'svelte'
  import { Buf, frame, scene, still } from '../lib/ascii'
  import { ApiError } from '../lib/api'
  import { app, login } from '../lib/state.svelte'

  /** When set, the dialog can be closed (Escape or the link) to go back to the intro behind it. */
  let { dismiss }: { dismiss?: () => void } = $props()

  let password = $state('')
  let error = $state('')
  let busy = $state(false)
  let el: HTMLDialogElement
  let kilnEl: HTMLPreElement
  let emberEl: HTMLPreElement

  // A modal dialog keeps the workspace (and any unsaved edits) behind it but out of reach.
  onMount(() => el.showModal())

  // Copper kiln / ember horizon behind the dialog (static when motion is reduced).
  onMount(() => {
    const W = 72
    const H = 18
    const ART = ['     ╱◇╲', '    ╱─◆─╲', '   ╱──◇──╲', '  ╱───◆───╲', ' ╱────◇────╲', '╱─────◆─────╲']
    const paint = scene(kilnEl, (t) => {
      const hot = still ? 2 : Math.floor(t / 5) % 3
      const kiln = new Buf(W, H)
      const ember = new Buf(W, H)
      const ox = Math.floor((W - 14) / 2)
      const oy = Math.floor(H / 2) - 2
      for (let y = 0; y < ART.length; y++) {
        const row = [...ART[y]]
        for (let x = 0; x < row.length; x++) {
          let c = row[x]
          if (c === '◇' && y === hot) c = '◆'
          else if (c === '◇' && !still) c = '·'
          if (c !== ' ') kiln.set(ox + x, oy + y, c)
        }
      }
      // Ember band on the horizon line.
      const hy = oy + ART.length
      for (let x = 0; x < W; x++) {
        const pulse = still ? 1 : (Math.sin(x * 0.35 + t * 0.2) + 1) / 2
        const ch = pulse > 0.7 ? '◆' : pulse > 0.4 ? '◇' : '·'
        ember.set(x, hy, ch)
        if (pulse > 0.55) ember.set(x, hy - 1, '·')
      }
      emberEl.textContent = ember.toString()
      return kiln.toString()
    })
    return () => paint.stop()
  })

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    error = ''
    try {
      await login(password)
      password = ''
    } catch (err) {
      error = err instanceof ApiError && err.status === 401 ? 'Wrong password.' : err instanceof Error ? err.message : String(err)
    } finally {
      busy = false
    }
  }

  /* Nested diamond mark — matches atelier-login / hero art. */
  const MARK = '      ◇\n    ╱ ◆ ╲\n   ╱  ◇  ╲\n  ╱───◆───╲\n   ╲  ◇  ╱\n    ╲ ◆ ╱\n      ◇'
</script>

<!-- Browsers may close a modal on a repeated Escape despite preventDefault, so reopen it. -->
<dialog
  bind:this={el}
  class="screen"
  oncancel={(e) => !dismiss && e.preventDefault()}
  onclose={() => (dismiss ? dismiss() : app.needLogin && el.isConnected && el.showModal())}
  aria-labelledby="login-title"
>
  <div class="glow" aria-hidden="true"></div>
  <pre class="kiln" aria-hidden="true" bind:this={kilnEl}></pre>
  <pre class="ember" aria-hidden="true" bind:this={emberEl}></pre>
  <form class="modal" onsubmit={submit} use:frame={{ kind: 'double', shadow: true, animate: true, title: '◇ Flake Management' }}>
    <h1 id="login-title" class="sr-only">Flake Management</h1>
    <pre class="mark" aria-hidden="true">{MARK}</pre>
    <p class="brand-name">FLAKE MANAGEMENT</p>
    <p class="tag">Dendritic fleets. One flake. Copper console.</p>
    <div class="field">
      <label for="login-password" class="prompt">Password</label><b class="prompt" aria-hidden="true">›</b>
      <!-- svelte-ignore a11y_autofocus -->
      <input id="login-password" type="password" autocomplete="current-password" bind:value={password} autofocus required />
    </div>
    {#if error}<p class="error-text" role="alert"><span aria-hidden="true">✖&nbsp;</span>{error}</p>{/if}
    <div class="actions">
      <button class="primary" type="submit" disabled={busy || !password}>{busy ? 'Logging in…' : 'Log in'}</button>
      {#if dismiss}<button class="bare back" type="button" onclick={dismiss}><span aria-hidden="true">‹&nbsp;</span>Back to the story</button>{/if}
    </div>
  </form>
</dialog>

<style>
  /* Login matches atelier-login: void black, soft amber orb, nested diamond. */
  dialog.screen {
    background: var(--bg-deep);
  }
  .glow {
    position: absolute;
    inset: 0;
    pointer-events: none;
    background:
      radial-gradient(ellipse 55% 45% at 50% 42%, rgb(232 168 90 / 0.22), transparent 60%),
      radial-gradient(ellipse 90% 40% at 50% 100%, rgb(212 137 58 / 0.15), transparent 50%);
  }
  dialog > pre {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
    opacity: 0.35;
  }
  .kiln {
    color: var(--accent-fill);
  }
  .ember {
    color: var(--accent);
    text-shadow: var(--glow);
  }
  .modal {
    position: relative;
    z-index: 1;
    display: grid;
    gap: var(--lh);
    width: 58ch;
    box-shadow: var(--glow-soft);
  }
  .mark {
    justify-self: center;
    margin: var(--lh) 0 0;
    color: var(--accent);
    font-size: 1.15em;
    line-height: 1.15;
    text-shadow: var(--glow);
  }
  .brand-name {
    color: var(--accent-strong);
    font-weight: 700;
    letter-spacing: 0.18em;
    text-align: center;
    text-shadow: var(--glow-soft);
  }
  .tag {
    color: var(--fg-muted);
    text-align: center;
  }
  .field {
    display: flex;
    gap: 1ch;
  }
  .modal .actions {
    margin-top: 0;
  }
  .back {
    order: -1;
    margin-right: auto;
    color: var(--fg-muted);
  }
</style>
