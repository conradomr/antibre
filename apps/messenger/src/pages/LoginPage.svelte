<script>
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
  class="w-full max-w-sm space-y-4 rounded-2xl border border-slate-800 bg-slate-900 p-6"
>
  <div class="space-y-1">
    <h1 class="text-lg font-semibold">Antibre Messenger</h1>
    <p class="text-sm text-slate-400">
      {needsSetup ? 'Crie o primeiro usuário.' : 'Entre para continuar.'}
    </p>
  </div>

  <label class="block space-y-1 text-sm">
    <span class="text-slate-300">Usuário</span>
    <input
      bind:value={user}
      autocomplete="username"
      required
      class="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 outline-none focus:border-slate-500"
    />
  </label>

  <label class="block space-y-1 text-sm">
    <span class="text-slate-300">Senha</span>
    <input
      type="password"
      bind:value={password}
      required
      minlength="8"
      autocomplete={needsSetup ? 'new-password' : 'current-password'}
      class="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 outline-none focus:border-slate-500"
    />
  </label>

  {#if error}
    <p class="text-sm text-red-400">{error}</p>
  {/if}

  <button
    type="submit"
    disabled={busy}
    class="w-full rounded-lg bg-emerald-600 px-3 py-2 text-sm font-medium text-white transition hover:bg-emerald-500 disabled:opacity-50"
  >
    {needsSetup ? 'Criar usuário' : 'Entrar'}
  </button>
</form>
