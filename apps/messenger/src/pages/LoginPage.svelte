<script>
  import ThemeToggle from '../components/ThemeToggle.svelte'
  import { login, setup } from '../lib/api.js'

  let { needsSetup = false, onLoggedIn } = $props()

  let user = $state('')
  let password = $state('')
  let error = $state('')
  let busy = $state(false)

  async function submit(event) {
    event.preventDefault()
    if (busy) return
    busy = true
    error = ''
    try {
      const me = needsSetup ? await setup(user, password) : await login(user, password)
      onLoggedIn(me)
    } catch (err) {
      error = err.message
    } finally {
      busy = false
    }
  }
</script>

<form
  onsubmit={submit}
  class="relative w-full max-w-sm rounded-2xl border border-line bg-panel p-8 shadow-sm"
>
  <ThemeToggle class="absolute right-3 top-3" />

  <div class="mb-6 flex flex-col items-center gap-2 text-center">
    <img src="/icon.png" alt="" class="h-14 w-14 rounded-full" />
    <h1 class="font-display text-3xl tracking-wide">Messenger</h1>
    <p class="text-sm text-muted">
      {needsSetup ? 'Crie o primeiro usuário.' : 'Entre para continuar.'}
    </p>
  </div>

  <div class="space-y-4">
    <label class="block space-y-1 text-sm">
      <span class="text-ink/80">Usuário</span>
      <input
        bind:value={user}
        autocomplete="username"
        required
        class="w-full rounded-lg border border-line bg-field px-3 py-2 outline-none transition focus:border-brand"
      />
    </label>

    <label class="block space-y-1 text-sm">
      <span class="text-ink/80">Senha</span>
      <input
        type="password"
        bind:value={password}
        required
        minlength={needsSetup ? 8 : undefined}
        autocomplete={needsSetup ? 'new-password' : 'current-password'}
        class="w-full rounded-lg border border-line bg-field px-3 py-2 outline-none transition focus:border-brand"
      />
    </label>

    {#if error}
      <p class="text-sm text-danger">{error}</p>
    {/if}

    <button
      type="submit"
      disabled={busy}
      class="w-full rounded-lg bg-brand px-3 py-2 text-sm font-medium text-white transition hover:bg-brand-strong disabled:opacity-50"
    >
      {needsSetup ? 'Criar usuário' : 'Entrar'}
    </button>
  </div>
</form>
