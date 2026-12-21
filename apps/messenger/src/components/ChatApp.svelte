<script>
  import { onDestroy, onMount } from 'svelte'
  import { fetchChats, fetchMessages, sendMessage } from '../lib/api.js'
  import Avatar from './Avatar.svelte'

  let chats = $state([])
  let active = $state(null)
  let messages = $state([])
  let draft = $state('')
  let error = $state('')
  let search = $state('')
  let scrollEl = $state(null)

  let chatsTimer = null
  let messagesTimer = null

  const activeChat = $derived(chats.find((chat) => chat.id === active) ?? null)

  const filteredChats = $derived.by(() => {
    const term = search.trim().toLowerCase()
    if (!term) return chats
    return chats.filter(
      (chat) =>
        (chat.name || chat.id).toLowerCase().includes(term) ||
        chat.lastText.toLowerCase().includes(term),
    )
  })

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
      const nearBottom =
        !scrollEl || scrollEl.scrollHeight - scrollEl.scrollTop - scrollEl.clientHeight < 120
      messages = await fetchMessages(active)
      if (nearBottom) scrollToEnd()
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
    event?.preventDefault()
    const text = draft.trim()
    if (!text || !active) return
    draft = ''
    try {
      await sendMessage(active, text)
      await loadMessages()
      await loadChats()
      scrollToEnd()
    } catch (err) {
      error = err.message
      draft = text
    }
  }

  function onKeydown(event) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      submit()
    }
  }

  function formatTime(ts) {
    return new Date(ts * 1000).toLocaleTimeString('pt-BR', {
      hour: '2-digit',
      minute: '2-digit',
    })
  }

  // Horário curto na lista de conversas: hora hoje, "Ontem", data depois.
  function formatWhen(ts) {
    if (!ts) return ''
    const date = new Date(ts * 1000)
    const now = new Date()
    const yesterday = new Date(now)
    yesterday.setDate(now.getDate() - 1)
    if (date.toDateString() === now.toDateString()) {
      return formatTime(ts)
    }
    if (date.toDateString() === yesterday.toDateString()) {
      return 'Ontem'
    }
    return date.toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      ...(date.getFullYear() !== now.getFullYear() ? { year: '2-digit' } : {}),
    })
  }

  function dateLabel(ts) {
    const date = new Date(ts * 1000)
    const now = new Date()
    const yesterday = new Date(now)
    yesterday.setDate(now.getDate() - 1)
    if (date.toDateString() === now.toDateString()) return 'Hoje'
    if (date.toDateString() === yesterday.toDateString()) return 'Ontem'
    return date.toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      ...(date.getFullYear() !== now.getFullYear() ? { year: 'numeric' } : {}),
    })
  }

  function sameDay(a, b) {
    return new Date(a * 1000).toDateString() === new Date(b * 1000).toDateString()
  }

  const URL_RE = /(https?:\/\/[^\s<>"']+|www\.[^\s<>"']+)/g

  // Separa o texto em trechos normais e links (http(s):// ou www.).
  function linkify(text) {
    const parts = []
    let last = 0
    for (const match of text.matchAll(URL_RE)) {
      // pontuação colada no fim do link fica fora dele
      const url = match[0].replace(/[.,;:!?)\]}]+$/, '')
      const start = match.index
      if (start > last) parts.push({ text: text.slice(last, start) })
      parts.push({ href: url.startsWith('www.') ? `https://${url}` : url, text: url })
      last = start + url.length
    }
    if (last < text.length) parts.push({ text: text.slice(last) })
    return parts
  }
</script>

<div class="flex min-h-0 flex-1 overflow-hidden bg-surface">
  {#snippet statusTicks(message)}
    {#if message.fromMe}
      <svg
        viewBox="0 0 16 11"
        fill="none"
        stroke="currentColor"
        stroke-width="1.5"
        stroke-linecap="round"
        stroke-linejoin="round"
        class="ml-1 inline-block h-2.5 w-3.5 align-[-1px] {message.status === 'read'
          ? 'text-sky-300'
          : ''}"
        aria-label={message.status === 'read'
          ? 'Lida'
          : message.status === 'delivered'
            ? 'Entregue'
            : 'Enviada'}
      >
        <path d="M1 5.5 4.5 9 10 2" />
        {#if message.status === 'delivered' || message.status === 'read'}
          <path d="M6 5.5 9.5 9 15 2" />
        {/if}
      </svg>
    {/if}
  {/snippet}
  <aside class="flex w-80 shrink-0 flex-col border-r border-line bg-panel md:w-96">
    <div class="border-b border-line p-3">
      <label
        class="flex items-center gap-2 rounded-lg border border-line bg-field px-3 py-2 transition focus-within:border-brand"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4 text-muted">
          <circle cx="11" cy="11" r="7" />
          <path d="m20 20-3.5-3.5" />
        </svg>
        <input
          bind:value={search}
          placeholder="Buscar conversa"
          class="w-full bg-transparent text-sm outline-none placeholder:text-muted"
        />
      </label>
    </div>
    <ul class="min-h-0 flex-1 overflow-y-auto">
      {#each filteredChats as chat (chat.id)}
        <li>
          <button
            onclick={() => selectChat(chat.id)}
            class="flex w-full items-center gap-3 px-3 py-2.5 text-left transition {chat.id ===
            active
              ? 'bg-brand-soft'
              : 'hover:bg-hover'}"
          >
            <Avatar name={chat.name || chat.id} {chat} />
            <span class="min-w-0 flex-1">
              <span class="flex items-baseline justify-between gap-2">
                <span class="truncate text-sm font-medium text-ink">{chat.name || chat.id}</span>
                <span class="shrink-0 text-[11px] text-muted">{formatWhen(chat.lastTs)}</span>
              </span>
              <span class="block truncate text-xs text-muted">{chat.lastText}</span>
            </span>
          </button>
        </li>
      {:else}
        <li class="px-4 py-10 text-center text-xs text-muted">
          {search
            ? 'Nada encontrado.'
            : 'Nenhuma conversa ainda. Mensagens novas aparecem aqui.'}
        </li>
      {/each}
    </ul>
  </aside>

  <section class="flex min-h-0 min-w-0 flex-1 flex-col">
    {#if activeChat}
      <header class="flex items-center gap-3 border-b border-line bg-panel px-4 py-2.5">
        <Avatar name={activeChat.name || activeChat.id} chat={activeChat} />
        <div class="min-w-0">
          <p class="truncate text-sm font-medium text-ink">{activeChat.name || activeChat.id}</p>
        </div>
      </header>

      <div bind:this={scrollEl} class="min-h-0 flex-1 overflow-y-auto px-4 py-4">
        <div class="flex flex-col gap-0.5">
          {#each messages as message, i (message.id)}
            {@const prev = messages[i - 1]}
            {@const showDate = !prev || !sameDay(prev.ts, message.ts)}
            {@const grouped =
              !showDate &&
              prev &&
              prev.fromMe === message.fromMe &&
              prev.sender === message.sender &&
              message.ts - prev.ts < 300}
            {#if showDate}
              <div class="my-3 flex justify-center">
                <span class="rounded-full bg-hover px-3 py-0.5 text-[11px] text-muted">
                  {dateLabel(message.ts)}
                </span>
              </div>
            {/if}
            <div
              class="flex {message.fromMe ? 'justify-end' : 'justify-start'} {grouped
                ? ''
                : 'mt-2'}"
            >
            {#if message.mediaKind === 'sticker' && message.hasMedia}
              <div class="flex flex-col {message.fromMe ? 'items-end' : 'items-start'}">
                <img
                  src={`/api/media?id=${encodeURIComponent(message.id)}`}
                  alt="Figurinha"
                  loading="lazy"
                  class="h-36 w-36 object-contain"
                />
                <p class="text-[10px] text-muted">{formatTime(message.ts)}{@render statusTicks(message)}</p>
              </div>
            {:else}
              <div
                class="max-w-[85%] rounded-2xl px-3 py-1.5 text-sm md:max-w-[560px] {message.fromMe
                  ? 'rounded-br-md bg-brand text-white'
                  : 'rounded-bl-md border border-line bg-raised text-ink'}"
              >
                {#if !message.fromMe && !grouped}
                  <p class="mb-0.5 text-[11px] font-semibold text-brand">{message.senderName}</p>
                {/if}
                {#if message.hasMedia && message.mime?.startsWith('image/') && message.mediaKind !== 'gif'}
                  <a
                    href={`/api/media?id=${encodeURIComponent(message.id)}`}
                    target="_blank"
                    rel="noreferrer"
                    class="mb-1 block"
                  >
                    <img
                      src={`/api/media?id=${encodeURIComponent(message.id)}`}
                      alt="Imagem"
                      loading="lazy"
                      class="max-h-72 w-auto max-w-full rounded-lg object-cover"
                    />
                  </a>
                {/if}
                {#if message.hasMedia && message.mime?.startsWith('video/')}
                  {#if message.mediaKind === 'gif'}
                    <video
                      autoplay
                      loop
                      muted
                      playsinline
                      src={`/api/media?id=${encodeURIComponent(message.id)}`}
                      class="mb-1 max-h-72 max-w-full rounded-lg bg-black"
                    ></video>
                  {:else}
                    <video
                      controls
                      preload="metadata"
                      src={`/api/media?id=${encodeURIComponent(message.id)}`}
                      class="mb-1 max-h-72 max-w-full rounded-lg bg-black"
                    ></video>
                  {/if}
                {/if}
                {#if message.hasMedia && message.mime?.startsWith('audio/')}
                  <audio
                    controls
                    preload="metadata"
                    src={`/api/media?id=${encodeURIComponent(message.id)}`}
                    class="mb-1 max-w-full"
                  ></audio>
                {/if}
                {#if message.hasMedia && message.mediaKind === 'gif' && message.mime === 'image/gif'}
                  <img
                    src={`/api/media?id=${encodeURIComponent(message.id)}`}
                    alt="GIF"
                    loading="lazy"
                    class="mb-1 max-h-72 w-auto max-w-full rounded-lg"
                  />
                {/if}
                {#if message.text}
                  <p class="whitespace-pre-wrap break-words">
                    {#each linkify(message.text) as part}
                      {#if part.href}
                        <a
                          href={part.href}
                          target="_blank"
                          rel="noreferrer"
                          class="underline underline-offset-2 {message.fromMe
                            ? 'text-white'
                            : 'text-brand'}"
                        >
                          {part.text}
                        </a>
                      {:else}
                        {part.text}
                      {/if}
                    {/each}
                  </p>
                {/if}
                <p
                  class="mt-0.5 text-right text-[10px] {message.fromMe
                    ? 'text-white/60'
                    : 'text-muted'}"
                >
                  {formatTime(message.ts)}{@render statusTicks(message)}
                </p>
              </div>
            {/if}
            </div>
          {/each}
        </div>
      </div>

      <form onsubmit={submit} class="border-t border-line bg-panel p-3">
        <div class="flex items-end gap-2">
          <textarea
            bind:value={draft}
            onkeydown={onKeydown}
            rows="1"
            placeholder="Mensagem"
            class="field-sizing-content max-h-40 min-h-[40px] min-w-0 flex-1 resize-none rounded-xl border border-line bg-field px-3.5 py-2.5 text-sm outline-none transition placeholder:text-muted focus:border-brand"
          ></textarea>
          <button
            type="submit"
            aria-label="Enviar"
            disabled={!draft.trim()}
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-brand text-white transition hover:bg-brand-strong disabled:opacity-40"
          >
            <svg viewBox="0 0 24 24" fill="currentColor" class="h-4 w-4">
              <path d="M2.01 21 23 12 2.01 3 2 10l15 2-15 2z" />
            </svg>
          </button>
        </div>
      </form>
    {:else}
      <div class="flex flex-1 items-center justify-center text-sm text-muted">
        Selecione uma conversa
      </div>
    {/if}

    {#if error}
      <p class="px-4 pb-2 text-xs text-danger">{error}</p>
    {/if}
  </section>
</div>
