<script>
  import { onDestroy, onMount } from 'svelte'
  import { fetchChats, fetchMessages, sendMessage } from '../lib/api.js'

  let chats = $state([])
  let active = $state(null)
  let messages = $state([])
  let draft = $state('')
  let error = $state('')
  let scrollEl = $state(null)

  let chatsTimer = null
  let messagesTimer = null

  const activeChat = $derived(chats.find((chat) => chat.id === active) ?? null)

  onMount(() => {
    loadChats()
    chatsTimer = setInterval(loadChats, 5000)
  })

  onDestroy(() => {
    clearInterval(chatsTimer)
    clearInterval(messagesTimer)
  })

  async function loadChats() {
    try {
      chats = await fetchChats()
      if (!active && chats.length > 0) selectChat(chats[0].id)
    } catch (err) {
      error = err.message
    }
  }

  async function selectChat(chatID) {
    active = chatID
    clearInterval(messagesTimer)
    await loadMessages()
    messagesTimer = setInterval(loadMessages, 3000)
  }

  async function loadMessages() {
    if (!active) return
    try {
      messages = await fetchMessages(active)
      scrollToEnd()
    } catch (err) {
      error = err.message
    }
  }

  function scrollToEnd() {
    if (!scrollEl) return
    requestAnimationFrame(() => {
      scrollEl.scrollTop = scrollEl.scrollHeight
    })
  }

  async function submit(event) {
    event.preventDefault()
    const text = draft.trim()
    if (!text || !active) return
    draft = ''
    try {
      await sendMessage(active, text)
      await loadMessages()
      await loadChats()
    } catch (err) {
      error = err.message
      draft = text
    }
  }

  function formatTime(ts) {
    return new Date(ts * 1000).toLocaleTimeString('pt-BR', {
      hour: '2-digit',
      minute: '2-digit',
    })
  }
</script>

<div class="flex min-h-0 flex-1 overflow-hidden rounded-2xl border border-slate-800 bg-slate-900">
  <aside class="flex w-72 shrink-0 flex-col border-r border-slate-800">
    <h2 class="border-b border-slate-800 px-4 py-3 text-sm font-semibold">Conversas</h2>
    <ul class="min-h-0 flex-1 overflow-y-auto">
      {#each chats as chat (chat.id)}
        <li>
          <button
            onclick={() => selectChat(chat.id)}
            class="flex w-full flex-col gap-0.5 px-4 py-2.5 text-left transition hover:bg-slate-800 {chat.id ===
            active
              ? 'bg-slate-800'
              : ''}"
          >
            <span class="truncate text-sm text-slate-100">{chat.name || chat.id}</span>
            <span class="truncate text-xs text-slate-400">{chat.lastText}</span>
          </button>
        </li>
      {:else}
        <li class="px-4 py-6 text-center text-xs text-slate-500">
          Nenhuma conversa ainda. Mensagens novas aparecem aqui.
        </li>
      {/each}
    </ul>
  </aside>

  <section class="flex min-h-0 min-w-0 flex-1 flex-col">
    {#if activeChat}
      <header class="border-b border-slate-800 px-4 py-3">
        <p class="truncate text-sm font-medium">{activeChat.name || activeChat.id}</p>
      </header>

      <div bind:this={scrollEl} class="min-h-0 flex-1 space-y-2 overflow-y-auto p-4">
        {#each messages as message (message.id)}
          <div class="flex {message.fromMe ? 'justify-end' : 'justify-start'}">
            <div
              class="max-w-[75%] rounded-xl px-3 py-2 text-sm {message.fromMe
                ? 'bg-emerald-700 text-white'
                : 'bg-slate-800 text-slate-100'}"
            >
              {#if !message.fromMe}
                <p class="mb-0.5 text-[11px] font-medium text-slate-400">{message.senderName}</p>
              {/if}
              <p class="whitespace-pre-wrap break-words">{message.text}</p>
              <p class="mt-0.5 text-right text-[10px] opacity-60">{formatTime(message.ts)}</p>
            </div>
          </div>
        {/each}
      </div>

      <form onsubmit={submit} class="flex gap-2 border-t border-slate-800 p-3">
        <input
          bind:value={draft}
          placeholder="Mensagem"
          class="min-w-0 flex-1 rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm outline-none focus:border-slate-500"
        />
        <button
          type="submit"
          class="rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-emerald-500"
        >
          Enviar
        </button>
      </form>
    {:else}
      <div class="flex flex-1 items-center justify-center text-sm text-slate-500">
        Selecione uma conversa
      </div>
    {/if}

    {#if error}
      <p class="px-4 pb-2 text-xs text-red-400">{error}</p>
    {/if}
  </section>
</div>
