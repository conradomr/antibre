<script>
  import { onDestroy, onMount } from 'svelte'
  import ChatApp from '../components/ChatApp.svelte'
  import QrCode from '../components/QrCode.svelte'
  import ThemeToggle from '../components/ThemeToggle.svelte'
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
        connected = false
        error = ''
        break
      case 'timeout':
        qr = ''
        break
      case 'paired':
      case 'connected':
        qr = ''
        connected = true
        break
      case 'disconnected':
        connected = false
        qr = ''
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

{#if connected}
  <div class="flex h-dvh flex-col">
    <header
      class="flex items-center justify-between gap-3 border-b border-line bg-panel px-4 py-2.5 md:px-6"
    >
      <div class="flex items-center gap-2.5">
        <span class="font-display text-xl tracking-wide">Messenger</span>
      </div>
      <div class="flex items-center gap-2">
        <span class="hidden items-center gap-1.5 text-xs text-muted sm:flex">
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-600"></span>
          WhatsApp conectado · {user}
        </span>
        <ThemeToggle />
        <button
          onclick={disconnect}
          class="rounded-lg border border-line px-3 py-1.5 text-xs text-ink/80 transition hover:bg-hover"
        >
          Desconectar
        </button>
        <button
          onclick={signOut}
          class="rounded-lg border border-line px-3 py-1.5 text-xs text-ink/80 transition hover:bg-hover"
        >
          Sair
        </button>
      </div>
    </header>
    <ChatApp />
  </div>
{:else}
  <div class="flex h-dvh items-center justify-center px-4">
    <section
      class="relative w-full max-w-md rounded-2xl border border-line bg-panel p-8 text-center shadow-sm"
    >
      <ThemeToggle class="absolute right-3 top-3" />

      <div class="mb-6 flex flex-col items-center gap-2">
        <img src="/icon.png" alt="" class="h-14 w-14 rounded-full" />
        <h1 class="font-display text-3xl tracking-wide">Messenger</h1>
        <p class="text-sm text-muted">Conecte seu WhatsApp para começar.</p>
      </div>

      {#if qr}
        <div class="flex justify-center">
          <QrCode value={qr} />
        </div>
        <p class="mt-5 text-sm text-ink">WhatsApp → Aparelhos conectados → Conectar aparelho</p>
        <p class="mt-1 text-xs text-muted">O código se renova sozinho quando expira.</p>
      {:else}
        <p class="animate-pulse py-10 text-sm text-muted">Gerando QR code…</p>
      {/if}

      {#if error}
        <p class="mt-3 text-xs text-danger">{error}</p>
      {/if}

      <button
        onclick={signOut}
        class="mt-6 text-xs text-muted underline underline-offset-4 transition hover:text-ink"
      >
        Sair
      </button>
    </section>
  </div>
{/if}
