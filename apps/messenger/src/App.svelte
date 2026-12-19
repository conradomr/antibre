<script>
  import { onMount } from 'svelte'
  import LoginPage from './pages/LoginPage.svelte'
  import WhatsAppPage from './pages/WhatsAppPage.svelte'
  import { fetchMe } from './lib/api.js'

  let me = $state(null)

  onMount(async () => {
    try {
      me = await fetchMe()
    } catch {
      me = { auth: false, needsSetup: false }
    }
  })

  $effect(() => {
    const onUnauthorized = () => (me = { auth: false, needsSetup: false })
    window.addEventListener('antibre:unauthorized', onUnauthorized)
    return () => window.removeEventListener('antibre:unauthorized', onUnauthorized)
  })

  function onLoggedIn(data) {
    me = data
  }

  function onLoggedOut() {
    me = { auth: false, needsSetup: false }
  }
</script>

<main class="bg-slate-950 text-slate-100 {me?.auth ? 'h-dvh w-full' : 'flex min-h-screen items-center justify-center px-4'}">
  {#if me === null}
    <p class="animate-pulse text-sm text-slate-400">Carregando…</p>
  {:else if !me.auth}
    <LoginPage needsSetup={Boolean(me.needsSetup)} {onLoggedIn} />
  {:else}
    <WhatsAppPage user={me.user} onLoggedOut={onLoggedOut} />
  {/if}
</main>
