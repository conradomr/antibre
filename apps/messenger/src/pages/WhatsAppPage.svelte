<script>
  import { onDestroy, onMount } from 'svelte'
  import Avatar from '../components/Avatar.svelte'
  import ChatApp from '../components/ChatApp.svelte'
  import ProfileEditor from '../components/ProfileEditor.svelte'
  import QrCode from '../components/QrCode.svelte'
  import { fetchProfile, fetchStatus, logout, whatsappLogout } from '../lib/api.js'
  import { subscribeQR } from '../lib/sse.js'
  import { nextWallpaper, wallpaperLabel } from '../lib/wallpapers.js'
  import { accentLabel, applyAccent, nextAccent } from '../lib/accents.js'

  let { user = '', onLoggedOut } = $props()

  let connected = $state(false)
  let qr = $state('')
  let error = $state('')
  let profileOpen = $state(false)
  let editingProfile = $state(false)
  let profile = $state({ name: user, nickname: '', hasAvatar: false })
  let wallpaper = $state('none')
  let accent = $state('green')
  let soundOn = $state(true)
  let unsubscribe = null

  onMount(async () => {
    try {
      wallpaper = localStorage.getItem('antibre-wallpaper') || 'none'
      accent = localStorage.getItem('antibre-accent') || 'green'
      soundOn = localStorage.getItem('antibre-sound') !== 'off'
      applyAccent(accent)
    } catch {}
    try {
      const status = await fetchStatus()
      connected = Boolean(status.connected)
    } catch (err) {
      error = err.message
    }
    try {
      profile = await fetchProfile()
    } catch {
      // sem perfil: cai no nome de usuário
    }
    unsubscribe = subscribeQR(handleEvent)
  })

  function cycleWallpaper() {
    wallpaper = nextWallpaper(wallpaper)
    try {
      localStorage.setItem('antibre-wallpaper', wallpaper)
    } catch {}
  }

  function cycleAccent() {
    accent = nextAccent(accent)
    applyAccent(accent)
    try {
      localStorage.setItem('antibre-accent', accent)
    } catch {}
  }

  function toggleSound() {
    soundOn = !soundOn
    try {
      localStorage.setItem('antibre-sound', soundOn ? 'on' : 'off')
    } catch {}
  }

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
  <div class="flex h-dvh">
    <!-- barra vertical: conta e ícones, à esquerda de tudo -->
    <nav
      class="flex w-14 shrink-0 flex-col items-center gap-2 border-r border-line bg-surface py-3"
      aria-label="Conta e preferências"
    >
      <div class="relative">
        <button
          onclick={(event) => {
            event.stopPropagation()
            profileOpen = !profileOpen
          }}
          aria-label="Perfil de {user}"
          aria-expanded={profileOpen}
          class="relative flex h-9 w-9 items-center justify-center rounded-full border border-line text-ink/80 transition hover:bg-hover"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
            <circle cx="12" cy="8" r="4" />
            <path d="M4 21c0-4 3.6-6.5 8-6.5s8 2.5 8 6.5" stroke-linecap="round" />
          </svg>
          <span
            role="img"
            aria-label="WhatsApp conectado"
            class="absolute -right-0.5 -top-0.5 h-2.5 w-2.5 rounded-full border-2 border-panel bg-emerald-600"
          ></span>
        </button>

        {#if profileOpen}
          <div
            class="absolute left-full top-0 z-50 ml-2 w-64 rounded-xl border border-line bg-panel p-3 shadow-lg"
            role="menu"
            onclick={(event) => event.stopPropagation()}
          >
            <div class="mb-3 border-b border-line pb-3">
              <div class="flex items-center gap-2.5">
                {#if profile.hasAvatar}
                  <img src="/api/profile/avatar" alt="" class="h-10 w-10 rounded-full object-cover" />
                {:else}
                  <Avatar name={profile.name || user} />
                {/if}
                <div class="min-w-0">
                  <p class="truncate text-sm font-medium">{profile.name || user}</p>
                  {#if profile.nickname}
                    <p class="truncate text-[11px] text-muted">{profile.nickname}</p>
                  {/if}
                </div>
              </div>
              <button
                onclick={() => {
                  editingProfile = true
                  profileOpen = false
                }}
                class="mt-2.5 flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-xs text-ink/80 transition hover:bg-hover"
              >
                <svg
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  class="h-3.5 w-3.5 text-muted"
                >
                  <path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5z" />
                </svg>
                Editar meus dados
              </button>
            </div>

            <button
              onclick={disconnect}
              class="w-full rounded-lg border border-line px-3 py-1.5 text-xs text-ink/80 transition hover:bg-hover"
            >
              Desconectar WhatsApp
            </button>

            <button
              onclick={signOut}
              class="mt-2 w-full rounded-lg border border-line px-3 py-1.5 text-xs text-danger transition hover:bg-hover"
            >
              Sair
            </button>
          </div>
        {/if}
      </div>

      <div class="mt-auto flex flex-col items-center gap-2">
        <button
          type="button"
          onclick={toggleSound}
          aria-label={soundOn ? 'Desativar som das mensagens' : 'Ativar som das mensagens'}
          aria-pressed={soundOn}
          title="Som das mensagens: {soundOn ? 'ativado' : 'desativado'}"
          class="flex h-8 w-8 items-center justify-center rounded-lg border border-line text-ink/70 transition hover:bg-hover hover:text-ink"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="h-4 w-4">
            <path d="M11 5 6.5 9H3v6h3.5L11 19V5z" />
            {#if soundOn}
              <path d="M15.5 8.5a5 5 0 0 1 0 7" />
              <path d="M18.5 5.5a9 9 0 0 1 0 13" />
            {:else}
              <path d="m16 9 5 6M21 9l-5 6" />
            {/if}
          </svg>
        </button>
        <button
          type="button"
          onclick={cycleAccent}
          aria-label="Trocar cor de destaque"
          title="Cor de destaque: {accentLabel(accent)}"
          class="flex h-8 w-8 items-center justify-center rounded-lg border border-line text-ink/70 transition hover:bg-hover hover:text-ink"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
            <path
              d="M12 3a9 9 0 1 0 0 18h1.5a2.5 2.5 0 0 0 0-5H13a2 2 0 0 1 0-4h4a3 3 0 0 0 3-3c0-3.3-3.6-6-8-6z"
              stroke-linejoin="round"
            />
            <circle cx="7.5" cy="10.5" r="1" />
            <circle cx="10" cy="7" r="1" />
            <circle cx="14.5" cy="7.5" r="1" />
          </svg>
        </button>
        <button
          type="button"
          onclick={cycleWallpaper}
          aria-label="Trocar papel de parede do chat"
          title="Papel de parede: {wallpaperLabel(wallpaper)}"
          class="flex h-8 w-8 items-center justify-center rounded-lg border border-line text-ink/70 transition hover:bg-hover hover:text-ink"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
            <rect x="3" y="4" width="18" height="16" rx="2" />
            <circle cx="8.5" cy="9.5" r="1.5" />
            <path d="m21 16-5-5L6 20" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </button>
      </div>
    </nav>

    <ChatApp {wallpaper} sound={soundOn} />
  </div>
{:else}
  <div class="flex h-dvh items-center justify-center px-4">
    <section
      class="relative w-full max-w-md rounded-2xl border border-line bg-panel p-8 text-center shadow-sm"
    >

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

{#if editingProfile}
  <ProfileEditor
    profile={profile}
    onClose={() => (editingProfile = false)}
    onSaved={(updated) => {
      profile = updated
      editingProfile = false
    }}
  />
{/if}

<svelte:window
  onclick={() => (profileOpen = false)}
  onkeydown={(event) => {
    if (event.key === 'Escape') profileOpen = false
  }}
/>
