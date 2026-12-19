<script>
  import { onDestroy, onMount } from 'svelte'
  import QrCode from '../components/QrCode.svelte'
  import { fetchStatus, logout, whatsappLogout } from '../lib/api.js'
  import { subscribeQR } from '../lib/sse.js'

  let { user = '', onLoggedOut } = $props()

  let connected = $state(false)
  let qr = $state('')
  let error = $state('')
  let unsubscribe = null

  onMount(async () => {
    try {
      const status = await fetchStatus()
      connected = Boolean(status.connected)
    } catch (err) {
      error = err.message
    }
    unsubscribe = subscribeQR(handleEvent)
  })

  onDestroy(() => unsubscribe?.())

  function handleEvent(event) {
    switch (event.type) {
      case 'qr':
        qr = event.code
        error = ''
        break
      case 'timeout':
        qr = ''
        break
      case 'paired':
        qr = ''
        connected = true
        break
      case 'error':
        error = 'Erro no pareamento. Aguardando novo código…'
        break
    }
  }

  async function disconnect() {
    try {
      await whatsappLogout()
      connected = false
      qr = ''
      error = ''
    } catch (err) {
      error = err.message
    }
  }

  async function signOut() {
    try {
      await logout()
    } finally {
      onLoggedOut()
    }
  }
</script>

<div class="w-full max-w-md space-y-4">
  <header class="flex items-center justify-between">
    <div>
      <h1 class="text-lg font-semibold">Antibre Messenger</h1>
      <p class="text-xs text-slate-400">Conectado como {user}</p>
    </div>
    <button
      onclick={signOut}
      class="rounded-lg border border-slate-700 px-3 py-1.5 text-xs text-slate-300 transition hover:bg-slate-800"
    >
      Sair
    </button>
  </header>

  <section class="space-y-4 rounded-2xl border border-slate-800 bg-slate-900 p-6 text-center">
    {#if connected}
      <p class="text-sm text-emerald-400">WhatsApp conectado ✅</p>
      <p class="text-xs text-slate-400">As mensagens já estão chegando no server.</p>
      <button
        onclick={disconnect}
        class="rounded-lg border border-slate-700 px-3 py-1.5 text-xs text-slate-300 transition hover:bg-slate-800"
      >
        Desconectar WhatsApp
      </button>
    {:else if qr}
      <p class="text-sm text-slate-300">Escaneie com o WhatsApp:</p>
      <div class="flex justify-center">
        <QrCode value={qr} />
      </div>
      <p class="text-xs text-slate-500">O código se renova sozinho quando expira.</p>
    {:else}
      <p class="animate-pulse text-sm text-slate-400">Gerando QR code…</p>
    {/if}

    {#if error}
      <p class="text-xs text-red-400">{error}</p>
    {/if}
  </section>
</div>
