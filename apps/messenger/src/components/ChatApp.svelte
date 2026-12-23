<script>
  import { onDestroy, onMount } from 'svelte'
  import {
    fetchChats,
    fetchMessages,
    sendMessage,
    sendMedia,
    reactTo,
    setDone,
    archiveChat,
    addLabel,
    removeLabel,
    fetchLists,
    createList,
    renameList,
    deleteList,
    assignList,
  } from '../lib/api.js'
  import Avatar from './Avatar.svelte'
  import { WALLPAPERS } from '../lib/wallpapers.js'

  let { wallpaper = 'none', sound = true } = $props()

  const wallpaperEntry = $derived(WALLPAPERS.find((item) => item.id === wallpaper) ?? null)
  const wallpaperStyle = $derived(
    wallpaperEntry
      ? `background-image: linear-gradient(color-mix(in srgb, var(--surface) 18%, transparent), color-mix(in srgb, var(--surface) 18%, transparent)), url('${wallpaperEntry.url}')`
      : '',
  )

  let chats = $state([])
  let active = $state(null)
  let messages = $state([])
  let draft = $state('')
  let error = $state('')
  let primedChats = false // não toca som na primeira carga
  let audioCtx = null
  let search = $state('')
  let scrollEl = $state(null)
  let sideWidth = $state(640)
  let fileInput = $state(null)
  let attachment = $state(null) // { file, name, preview }
  let reacting = $state(null) // id da mensagem com a paleta aberta
  let replyTarget = $state(null) // mensagem sendo respondida
  let messageMenu = $state(null) // { id, x, y }
  let chatMenu = $state(null) // { chatId, x, y }
  let labelMenu = $state(null) // { chatId, x, y, label, color }
  let lists = $state([])
  let selectedList = $state(0) // id da lista selecionada (0 até carregar)
  let showDone = $state(false) // visão de concluídos
  let showArchived = $state(false) // visão de arquivados
  let listMenu = $state(null) // { chatId, x, y }
  let chipMenu = $state(null) // { list, x, y }
  let listEditor = $state(null) // { mode, id, name, x, y }

  const menuChat = $derived(
    chatMenu ? (chats.find((chat) => chat.id === chatMenu.chatId) ?? null) : null,
  )
  const labelChat = $derived(
    labelMenu ? (chats.find((chat) => chat.id === labelMenu.chatId) ?? null) : null,
  )

  let chatsTimer = null
  let messagesTimer = null

  const activeChat = $derived(chats.find((chat) => chat.id === active) ?? null)

  const entradaId = $derived(lists.find((list) => list.fixed && list.name === 'Entrada')?.id ?? 0)
  const meusId = $derived(lists.find((list) => list.fixed && list.name === 'Meus')?.id ?? 0)

  // conversas visíveis numa lista; Entrada é o inbox (sem lista + entrada);
  // concluídas saem das listas normais.
  function chatsInList(id) {
    let result = chats
    if (id) {
      if (id === entradaId) result = chats.filter((chat) => !chat.listId || chat.listId === id)
      else result = chats.filter((chat) => chat.listId === id)
    }
    return result.filter((chat) => !chat.done && !chat.archived)
  }

  const filteredChats = $derived.by(() => {
    let result = showArchived
      ? chats.filter((chat) => chat.archived)
      : showDone
        ? chats.filter((chat) => chat.done && !chat.archived)
        : chatsInList(selectedList)
    const term = search.trim().toLowerCase()
    if (term) {
      result = result.filter(
        (chat) =>
          (chat.name || chat.id).toLowerCase().includes(term) ||
          chat.lastText.toLowerCase().includes(term),
      )
    }
    return result
  })

  onMount(() => {
    const saved = Number(localStorage.getItem('antibre-side-width'))
    if (saved >= 280) sideWidth = saved
    loadChats()
    loadLists()
    chatsTimer = setInterval(loadChats, 5000)
  })

  onDestroy(() => {
    clearInterval(chatsTimer)
    clearInterval(messagesTimer)
  })

  async function loadChats() {
    try {
      // sons: entrada de conversa na Entrada, e qualquer movimento/mensagem no Meus
      const beforeEntrada = new Set(chatsInList(entradaId).map((chat) => chat.id))
      const beforeMeus = new Set(chatsInList(meusId).map((chat) => chat.id))
      const beforeTs = new Map(chats.map((chat) => [chat.id, chat.lastTs]))
      chats = await fetchChats()
      const enteredEntrada = chatsInList(entradaId).some((chat) => !beforeEntrada.has(chat.id))
      const meusChats = chatsInList(meusId)
      const enteredMeus = meusChats.some((chat) => !beforeMeus.has(chat.id))
      // mensagem no Meus só soa se a conversa não for a que está aberta
      const meusMessage = meusChats.some(
        (chat) => chat.id !== active && beforeTs.has(chat.id) && chat.lastTs > beforeTs.get(chat.id),
      )
      if (primedChats && sound) {
        if (enteredEntrada) chime()
        if (enteredMeus || meusMessage) setTimeout(meusTone, enteredEntrada ? 320 : 0)
      }
      primedChats = true
      if (!active && chats.length > 0) selectChat(chats[0].id)
    } catch (err) {
      error = err.message
    }
  }

  // Som curto de notificação (dois tons ascendentes), via Web Audio.
  function primeAudio() {
    const Ctx = window.AudioContext || window.webkitAudioContext
    if (!Ctx) return
    if (!audioCtx) audioCtx = new Ctx()
    if (audioCtx.state === 'suspended') audioCtx.resume().catch(() => {})
  }

  function chime() {
    playNotes([
      { freq: 987.77, at: 0, dur: 0.18 },
      { freq: 1318.51, at: 0.1, dur: 0.26 },
    ])
  }

  // som de conclusão: dois tons descendentes
  function doneTone() {
    playNotes([
      { freq: 987.77, at: 0, dur: 0.16 },
      { freq: 659.25, at: 0.1, dur: 0.26 },
    ])
  }

  // som do "Meus": algo chegou para você (registro mais grave, quarta ascendente)
  function meusTone() {
    playNotes([
      { freq: 659.25, at: 0, dur: 0.14 },
      { freq: 880, at: 0.08, dur: 0.22 },
    ])
  }

  function playNotes(notes) {
    if (!audioCtx || audioCtx.state !== 'running') return
    const start = audioCtx.currentTime + 0.01
    for (const note of notes) {
      const osc = audioCtx.createOscillator()
      const gain = audioCtx.createGain()
      osc.type = 'sine'
      osc.frequency.value = note.freq
      const t0 = start + note.at
      gain.gain.setValueAtTime(0.0001, t0)
      gain.gain.exponentialRampToValueAtTime(0.28, t0 + 0.012)
      gain.gain.exponentialRampToValueAtTime(0.0001, t0 + note.dur)
      osc.connect(gain)
      gain.connect(audioCtx.destination)
      osc.start(t0)
      osc.stop(t0 + note.dur + 0.02)
    }
  }

  async function selectChat(chatID) {
    active = chatID
    replyTarget = null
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
    if ((!text && !attachment) || !active) return

    if (attachment) {
      const file = attachment.file
      const caption = text
      clearAttachment()
      draft = ''
      try {
        await sendMedia(active, file, caption)
        await loadMessages()
        await loadChats()
        scrollToEnd()
      } catch (err) {
        error = err.message
        draft = caption
      }
      return
    }

    draft = ''
    const replyTo = replyTarget?.id
    try {
      await sendMessage(active, text, replyTo)
      replyTarget = null
      await loadMessages()
      await loadChats()
      scrollToEnd()
    } catch (err) {
      error = err.message
      draft = text
    }
  }

  function pickFile(event) {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ''
    if (!file) return
    clearAttachment()
    attachment = {
      file,
      name: file.name,
      preview: file.type.startsWith('image/') ? URL.createObjectURL(file) : '',
    }
  }

  function clearAttachment() {
    if (attachment?.preview) URL.revokeObjectURL(attachment.preview)
    attachment = null
  }

  // arrasta a divisória para redimensionar a lista de conversas
  function startResize(event) {
    event.preventDefault()
    const startX = event.clientX
    const startWidth = sideWidth
    const onMove = (moveEvent) => {
      const max = window.innerWidth * 0.65
      sideWidth = Math.min(Math.max(startWidth + moveEvent.clientX - startX, 280), max)
    }
    const onUp = () => {
      window.removeEventListener('pointermove', onMove)
      window.removeEventListener('pointerup', onUp)
      try {
        localStorage.setItem('antibre-side-width', String(Math.round(sideWidth)))
      } catch {}
    }
    window.addEventListener('pointermove', onMove)
    window.addEventListener('pointerup', onUp)
  }

  const REACT_EMOJIS = ['👍', '❤️', '😂', '😮', '😢', '🙏']

  function openMessageMenu(event, message) {
    event.preventDefault()
    messageMenu = { id: message.id, ...menuPosition(event, 170, 112) }
    chatMenu = null
    labelMenu = null
    listMenu = null
    chipMenu = null
    listEditor = null
  }

  // Reage (ou remove a própria reação, se for o mesmo emoji).
  async function react(message, emoji) {
    reacting = null
    const mine = message.reactions?.find(
      (reaction) => reaction.mine && reaction.emoji === emoji,
    )
    try {
      await reactTo(active, message.id, mine ? '' : emoji)
      await loadMessages()
    } catch (err) {
      error = err.message
    }
  }

  function onKeydown(event) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      submit()
    }
  }

  // --- menu de contexto (botão direito na conversa) ---

  const DEFAULT_LABEL_COLOR = '#245e3c'

  // posição do menu limitada à janela
  function menuPosition(event, width, height) {
    return {
      x: Math.max(8, Math.min(event.clientX, window.innerWidth - width - 12)),
      y: Math.max(8, Math.min(event.clientY, window.innerHeight - height)),
    }
  }

  function openChatMenu(event, chat) {
    event.preventDefault()
    chatMenu = { chatId: chat.id, ...menuPosition(event, 180, 176) }
    labelMenu = null
  }

  function openLabelEditor() {
    if (!chatMenu) return
    const { chatId, x, y } = chatMenu
    const chat = chats.find((item) => item.id === chatId)
    chatMenu = null
    labelMenu = { chatId, x, y, label: '', color: chat?.labels?.[0]?.color || DEFAULT_LABEL_COLOR }
  }

  function closeMenus() {
    chatMenu = null
    labelMenu = null
    listMenu = null
    chipMenu = null
    listEditor = null
    messageMenu = null
  }

  async function applyLabel() {
    if (!labelMenu) return
    const label = labelMenu.label.trim()
    if (!label) return
    const { chatId, color } = labelMenu
    try {
      const created = await addLabel(chatId, label, color)
      chats = chats.map((item) =>
        item.id === chatId
          ? { ...item, labels: [...(item.labels ?? []), { id: created.id, label, color }] }
          : item,
      )
      labelMenu.label = ''
    } catch (err) {
      error = err.message
    }
  }

  async function removeChatLabel(chatId, tag) {
    try {
      await removeLabel(tag.id)
      chats = chats.map((item) =>
        item.id === chatId
          ? { ...item, labels: (item.labels ?? []).filter((entry) => entry.id !== tag.id) }
          : item,
      )
    } catch (err) {
      error = err.message
    }
  }

  // --- listas de conversas ---

  const listAssignChat = $derived(
    listMenu ? (chats.find((chat) => chat.id === listMenu.chatId) ?? null) : null,
  )

  async function loadLists() {
    try {
      lists = await fetchLists()
      if (!lists.some((list) => list.id === selectedList)) {
        selectedList =
          lists.find((list) => list.fixed && list.name === 'Entrada')?.id ?? lists[0]?.id ?? 0
      }
    } catch (err) {
      error = err.message
    }
  }

  function countInList(id) {
    return chatsInList(id).length
  }

  async function toggleDone() {
    if (!chatMenu || !menuChat) return
    const { id, done } = menuChat
    try {
      await setDone(id, !done)
      chats = chats.map((chat) => (chat.id === id ? { ...chat, done: !done } : chat))
      chatMenu = null
      // concluir desce o tom; reabrir devolve a conversa à Entrada com o tom de entrada
      if (sound) {
        if (done) chime()
        else doneTone()
      }
    } catch (err) {
      error = err.message
    }
  }

  async function toggleArchived() {
    if (!chatMenu || !menuChat) return
    const { id, archived } = menuChat
    try {
      await archiveChat(id, !archived)
      chats = chats.map((chat) => (chat.id === id ? { ...chat, archived: !archived } : chat))
      chatMenu = null
    } catch (err) {
      error = err.message
    }
  }

  function openListMenu() {
    if (!chatMenu) return
    const position = menuPosition({ clientX: chatMenu.x, clientY: chatMenu.y }, 200, 220)
    listMenu = { chatId: chatMenu.chatId, ...position }
    chatMenu = null
  }

  async function assignChat(listId) {
    if (!listMenu) return
    const { chatId } = listMenu
    try {
      await assignList(chatId, listId)
      chats = chats.map((chat) => (chat.id === chatId ? { ...chat, listId } : chat))
      listMenu = null
    } catch (err) {
      error = err.message
    }
  }

  function openChipMenu(event, list) {
    event.preventDefault()
    if (list.fixed) return
    chipMenu = { list, ...menuPosition(event, 150, 100) }
    chatMenu = null
    labelMenu = null
    listMenu = null
  }

  function openListEditor(event, list = null) {
    const position = event
      ? menuPosition(event, 230, 140)
      : { x: chipMenu?.x ?? 200, y: chipMenu?.y ?? 200 }
    listEditor = {
      mode: list ? 'rename' : 'create',
      id: list?.id ?? 0,
      name: list?.name ?? '',
      ...position,
    }
    chipMenu = null
  }

  async function saveList() {
    if (!listEditor) return
    const name = listEditor.name.trim()
    if (!name) return
    const { mode, id } = listEditor
    try {
      if (mode === 'create') {
        const created = await createList(name)
        lists = [...lists, created]
        selectedList = created.id
      } else {
        await renameList(id, name)
        lists = lists.map((list) => (list.id === id ? { ...list, name } : list))
      }
      listEditor = null
    } catch (err) {
      error = err.message
    }
  }

  async function removeList(list) {
    chipMenu = null
    if (!window.confirm(`Excluir a lista "${list.name}"?`)) return
    try {
      await deleteList(list.id)
      lists = lists.filter((item) => item.id !== list.id)
      chats = chats.map((chat) => (chat.listId === list.id ? { ...chat, listId: 0 } : chat))
      if (selectedList === list.id) selectedList = 0
    } catch (err) {
      error = err.message
    }
  }

  // cor de texto que contrasta com a cor escolhida (pode ser qualquer uma)
  function contrastColor(hex) {
    const value = hex.replace('#', '')
    const r = parseInt(value.slice(0, 2), 16)
    const g = parseInt(value.slice(2, 4), 16)
    const b = parseInt(value.slice(4, 6), 16)
    const luminance = (0.299 * r + 0.587 * g + 0.114 * b) / 255
    return luminance > 0.6 ? '#1b1815' : '#ffffff'
  }

  function formatTime(ts) {
    return new Date(ts * 1000).toLocaleTimeString('pt-BR', {
      hour: '2-digit',
      minute: '2-digit',
    })
  }

  // Resumo curto de uma mensagem, para citações e prévias.
  function messageSnippet(message) {
    if (!message) return ''
    if (message.text) return message.text
    switch (message.mediaKind) {
      case 'sticker':
        return '[figurinha]'
      case 'audio':
        return '[áudio]'
      case 'video':
        return '[vídeo]'
      case 'document':
        return '[documento]'
      default:
        return message.hasMedia ? '[imagem]' : '[mensagem]'
    }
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

  <aside
    class="flex shrink-0 flex-col bg-panel"
    style="width: {sideWidth}px"
  >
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

    <div class="flex items-center gap-1.5 border-b border-line px-3 py-2">
      <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1.5">
        {#each lists as list (list.id)}
          <button
            onclick={() => {
              selectedList = list.id
              showDone = false
            }}
            oncontextmenu={(event) => openChipMenu(event, list)}
            class="rounded-full px-2.5 py-1 text-xs transition {selectedList === list.id
              ? 'bg-brand text-white'
              : 'border border-line text-ink/80 hover:bg-hover'}"
          >
            {list.name}
            <span class="ml-1 opacity-60">{countInList(list.id)}</span>
          </button>
        {/each}
      </div>
      <button
        onclick={() => {
          showDone = !showDone
          showArchived = false
        }}
        aria-label="Concluídos"
        title="Concluídos"
        class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full transition {showDone
          ? 'bg-brand text-white'
          : 'border border-line text-ink/70 hover:bg-hover'}"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
          <circle cx="12" cy="12" r="9" />
          <path d="m8.5 12.5 2.5 2.5 4.5-5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
      <button
        onclick={() => {
          showArchived = !showArchived
          showDone = false
        }}
        aria-label="Arquivados"
        title="Arquivados"
        aria-pressed={showArchived}
        class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full transition {showArchived
          ? 'bg-brand text-white'
          : 'border border-line text-ink/70 hover:bg-hover'}"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
          <rect x="3" y="4" width="18" height="4" rx="1" />
          <path d="M5 8v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8" />
          <path d="M10 12h4" stroke-linecap="round" />
        </svg>
      </button>
    </div>
    <ul class="min-h-0 flex-1 overflow-y-auto">
      {#each filteredChats as chat (chat.id)}
        <li>
          <button
            onclick={() => selectChat(chat.id)}
            oncontextmenu={(event) => openChatMenu(event, chat)}
            class="flex w-full items-center gap-3 px-6 py-2.5 text-left transition {chat.id ===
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
              {#if chat.labels?.length}
                <span class="mt-1 flex flex-wrap gap-1">
                  {#each chat.labels as tag (tag.id)}
                    <span
                      class="inline-flex w-fit items-center rounded-full px-2 py-0.5 text-[10px] font-medium"
                      style="background: {tag.color}; color: {contrastColor(tag.color)}"
                    >
                      {tag.label}
                    </span>
                  {/each}
                </span>
              {/if}
              <span class="mt-0.5 block truncate text-xs text-muted">{chat.lastText}</span>
            </span>
          </button>
        </li>
      {:else}
        <li class="px-4 py-10 text-center text-xs text-muted">
          {search
            ? 'Nada encontrado.'
            : showArchived
              ? 'Nenhuma conversa arquivada.'
              : showDone
                ? 'Nenhuma conversa concluída.'
                : selectedList
                  ? 'Nenhuma conversa nesta lista.'
                  : 'Nenhuma conversa ainda. Mensagens novas aparecem aqui.'}
        </li>
      {/each}
    </ul>
  </aside>

  <div
    class="w-1 cursor-col-resize bg-transparent transition hover:bg-brand/40 active:bg-brand/60"
    onpointerdown={startResize}
    role="separator"
    aria-orientation="vertical"
    aria-label="Redimensionar lista de conversas"
  ></div>

  <section class="flex min-h-0 min-w-0 flex-1 flex-col">
    {#if activeChat}
      <header class="flex items-center gap-3 border-b border-line bg-panel px-4 py-2.5">
        <Avatar name={activeChat.name || activeChat.id} chat={activeChat} />
        <div class="min-w-0">
          <p class="truncate text-sm font-medium text-ink">{activeChat.name || activeChat.id}</p>
        </div>
      </header>

      <div
        bind:this={scrollEl}
        class="min-h-0 flex-1 overflow-y-auto bg-cover bg-center px-20 py-4"
        style={wallpaperStyle}
      >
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
            {@const next = messages[i + 1]}
            {@const lastOfGroup =
              !next ||
              !sameDay(next.ts, message.ts) ||
              next.fromMe !== message.fromMe ||
              next.sender !== message.sender ||
              next.ts - message.ts >= 300}
            {#if showDate}
              <div class="my-3 flex justify-center">
                <span class="rounded-full bg-hover px-3 py-0.5 text-[11px] text-muted">
                  {dateLabel(message.ts)}
                </span>
              </div>
            {/if}
            <div
              class="flex items-end gap-1 {message.fromMe ? 'justify-end' : 'justify-start'} {grouped
                ? 'mt-0.5'
                : 'mt-2'}"
              oncontextmenu={(event) => openMessageMenu(event, message)}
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
                class="max-w-[85%] rounded-[16px] p-1.5 text-sm md:max-w-[560px] {message.fromMe
                  ? 'bg-brand text-white'
                  : 'bg-raised text-ink shadow-[0_1px_1px_rgb(0_0_0/0.06)]'} {lastOfGroup
                  ? message.fromMe
                    ? 'rounded-br-[4px]'
                    : 'rounded-bl-[4px]'
                  : ''}"
              >
                {#if !message.fromMe && !grouped}
                  <p class="mb-0.5 truncate px-1.5 text-[11px] font-semibold text-brand">
                    {message.senderName}
                  </p>
                {/if}
                {#if message.replyTo}
                  <div
                    class="mb-1 rounded-[8px] px-2 py-1 text-[11px] leading-snug {message.fromMe
                      ? 'bg-black/20 text-white/75'
                      : 'bg-ink/5 text-muted'}"
                  >
                    <p
                      class="truncate font-semibold {message.fromMe
                        ? 'text-white/90'
                        : 'text-brand'}"
                    >
                      {message.replyAuthor || 'Mensagem'}
                    </p>
                    <p class="line-clamp-2">{message.replyPreview || '[mídia]'}</p>
                  </div>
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
                      class="max-h-72 w-auto max-w-full rounded-[10px] object-cover"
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
                      class="mb-1 max-h-72 max-w-full rounded-[10px] bg-black"
                    ></video>
                  {:else}
                    <video
                      controls
                      preload="metadata"
                      src={`/api/media?id=${encodeURIComponent(message.id)}`}
                      class="mb-1 max-h-72 max-w-full rounded-[10px] bg-black"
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
                    class="mb-1 max-h-72 w-auto max-w-full rounded-[10px]"
                  />
                {/if}
                {#if message.hasMedia && message.mediaKind === 'document'}
                  <a
                    href={`/api/media?id=${encodeURIComponent(message.id)}`}
                    download={message.fileName || undefined}
                    class="mb-1 flex items-center gap-2 rounded-[10px] border border-line bg-ink/5 px-2.5 py-2 text-xs transition hover:bg-ink/10"
                  >
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                      class="h-4 w-4 shrink-0"
                    >
                      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" stroke-linejoin="round" />
                      <path d="M14 2v6h6" stroke-linejoin="round" />
                    </svg>
                    <span class="min-w-0 flex-1 truncate">{message.fileName || 'arquivo'}</span>
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                      class="h-4 w-4 shrink-0"
                    >
                      <path d="M12 3v12m0 0 4-4m-4 4-4-4M5 21h14" stroke-linecap="round" stroke-linejoin="round" />
                    </svg>
                  </a>
                {/if}
                {#if message.text}
                  <p class="whitespace-pre-wrap break-words px-1.5 py-0.5">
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
                    <!-- horário flutua no fim da última linha, como nos mensageiros -->
                    <span
                      class="float-right ml-2 mt-[5px] inline-flex items-center gap-0.5 text-[10px] leading-none {message.fromMe
                        ? 'text-white/65'
                        : 'text-muted'}"
                    >
                      {formatTime(message.ts)}{@render statusTicks(message)}
                    </span>
                  </p>
                {:else}
                  <p
                    class="px-1.5 pb-0.5 pt-0.5 text-right text-[10px] {message.fromMe
                      ? 'text-white/65'
                      : 'text-muted'}"
                  >
                    {formatTime(message.ts)}{@render statusTicks(message)}
                  </p>
                {/if}
              </div>
            {/if}
            </div>

            {#if reacting === message.id}
              <div class="mt-1 flex {message.fromMe ? 'justify-end' : 'justify-start'}">
                <div
                  class="flex items-center gap-1 rounded-full border border-line bg-panel px-2 py-1 shadow-lg"
                >
                  {#each REACT_EMOJIS as emoji}
                    <button
                      onclick={() => react(message, emoji)}
                      class="text-base transition hover:scale-110"
                    >
                      {emoji}
                    </button>
                  {/each}
                  <button
                    onclick={() => (reacting = null)}
                    aria-label="Fechar"
                    class="ml-1 text-xs text-muted transition hover:text-ink"
                  >
                    ×
                  </button>
                </div>
              </div>
            {/if}

            {#if message.reactions?.length}
              <div
                class="mt-1 flex flex-wrap gap-1 {message.fromMe
                  ? 'justify-end'
                  : 'justify-start'}"
              >
                {#each message.reactions as reaction (reaction.emoji)}
                  <button
                    onclick={() => react(message, reaction.emoji)}
                    class="flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-[11px] transition {reaction.mine
                      ? 'border-brand bg-brand-soft'
                      : 'border-line bg-panel hover:bg-hover'}"
                    title={reaction.mine ? 'Remover sua reação' : 'Reagir também'}
                  >
                    <span>{reaction.emoji}</span>
                    <span class="text-muted">{reaction.count}</span>
                  </button>
                {/each}
              </div>
            {/if}
          {/each}
        </div>
      </div>

      <form onsubmit={submit} class="border-t border-line bg-panel p-3">
        {#if replyTarget}
          <div
            class="mx-auto mb-2 flex max-w-2xl items-start gap-2 rounded-[10px] border border-line bg-field px-3 py-2 text-xs"
          >
            <div class="min-w-0 flex-1">
              <p class="truncate font-semibold text-brand">
                {replyTarget.fromMe ? 'Você' : replyTarget.senderName}
              </p>
              <p class="mt-0.5 line-clamp-1 text-muted">{messageSnippet(replyTarget)}</p>
            </div>
            <button
              type="button"
              onclick={() => (replyTarget = null)}
              aria-label="Cancelar resposta"
              class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-muted transition hover:bg-hover hover:text-ink"
            >
              ×
            </button>
          </div>
        {/if}
        {#if attachment}
          <div
            class="mx-auto mb-2 flex max-w-2xl items-center gap-2 rounded-lg border border-line bg-field px-3 py-1.5 text-xs"
          >
            {#if attachment.preview}
              <img src={attachment.preview} alt="" class="h-8 w-8 rounded object-cover" />
            {:else}
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                class="h-4 w-4 shrink-0 text-muted"
              >
                <path
                  d="m21.4 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            {/if}
            <span class="min-w-0 flex-1 truncate">{attachment.name}</span>
            <button
              type="button"
              onclick={clearAttachment}
              aria-label="Remover anexo"
              class="text-muted transition hover:text-ink"
            >
              ×
            </button>
          </div>
        {/if}
        <div class="flex items-end gap-2">
          <input bind:this={fileInput} type="file" class="hidden" onchange={pickFile} />
          <button
            type="button"
            onclick={() => fileInput?.click()}
            aria-label="Anexar arquivo"
            title="Anexar arquivo"
            class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full border border-line text-ink/70 transition hover:bg-hover"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-4 w-4">
              <path
                d="m21.4 11.05-9.19 9.19a6 6 0 0 1-8.49-8.49l8.57-8.57A4 4 0 1 1 18 8.84l-8.59 8.57a2 2 0 0 1-2.83-2.83l8.49-8.48"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </button>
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
            disabled={!draft.trim() && !attachment}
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

  {#if messageMenu}
    <!-- ações da mensagem (botão direito) -->
    <div
      class="fixed z-50 w-40 rounded-xl border border-line bg-panel py-1 shadow-lg"
      style="left: {messageMenu.x}px; top: {messageMenu.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <button
        onclick={() => {
          replyTarget = messages.find((item) => item.id === messageMenu.id) ?? null
          messageMenu = null
        }}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
          class="h-4 w-4 text-muted"
        >
          <path d="M9 7 4 12l5 5" />
          <path d="M4 12h9a6 6 0 0 1 6 6v1" />
        </svg>
        Responder
      </button>
      <button
        onclick={() => {
          reacting = messageMenu.id
          messageMenu = null
        }}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          class="h-4 w-4 text-muted"
        >
          <circle cx="12" cy="12" r="9" />
          <path d="M8.5 14.5c1 1.2 2.2 1.8 3.5 1.8s2.5-.6 3.5-1.8" stroke-linecap="round" />
          <path d="M9 9.5h.01M15 9.5h.01" stroke-linecap="round" stroke-width="2.5" />
        </svg>
        Reagir
      </button>
    </div>
  {/if}

  {#if chatMenu && menuChat}
    <!-- ações da conversa (botão direito) -->
    <div
      class="fixed z-50 w-44 rounded-xl border border-line bg-panel py-1 shadow-lg"
      style="left: {chatMenu.x}px; top: {chatMenu.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <button
        onclick={openLabelEditor}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          class="h-4 w-4 text-muted"
        >
          <path
            d="M20.6 13.4 13.4 20.6a2 2 0 0 1-2.8 0L3 13V3h10l7.6 7.6a2 2 0 0 1 0 2.8z"
            stroke-linejoin="round"
          />
          <circle cx="7.5" cy="7.5" r="1" />
        </svg>
        Etiqueta
      </button>
      <button
        onclick={openListMenu}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          class="h-4 w-4 text-muted"
        >
          <path d="M8 6h13M8 12h13M8 18h13M3.5 6h.01M3.5 12h.01M3.5 18h.01" />
        </svg>
        Lista
      </button>
      <button
        onclick={toggleDone}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          class="h-4 w-4 text-muted"
        >
          <circle cx="12" cy="12" r="9" />
          <path d="m8.5 12.5 2.5 2.5 4.5-5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
        {menuChat?.done ? 'Reabrir' : 'Concluir'}
      </button>
      <button
        onclick={toggleArchived}
        class="flex w-full items-center gap-2 px-3 py-2 text-left text-sm transition hover:bg-hover"
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          class="h-4 w-4 text-muted"
        >
          <rect x="3" y="4" width="18" height="4" rx="1" />
          <path d="M5 8v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8" />
          <path d="M10 12h4" stroke-linecap="round" />
        </svg>
        {menuChat?.archived ? 'Desarquivar' : 'Arquivar'}
      </button>
    </div>
  {/if}

  {#if labelMenu && labelChat}
    <!-- etiquetas da conversa (botão direito → Etiqueta) -->
    <div
      class="fixed z-50 w-64 rounded-xl border border-line bg-panel p-3 shadow-lg"
      style="left: {labelMenu.x}px; top: {labelMenu.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <p class="mb-2 truncate text-xs text-muted">
        Etiquetas de {labelChat.name || labelChat.id}
      </p>

      {#if labelChat.labels?.length}
        <div class="mb-2 flex flex-wrap gap-1">
          {#each labelChat.labels as tag (tag.id)}
            <span
              class="inline-flex items-center gap-1 rounded-full py-0.5 pl-2 pr-1 text-[10px] font-medium"
              style="background: {tag.color}; color: {contrastColor(tag.color)}"
            >
              {tag.label}
              <button
                onclick={() => removeChatLabel(labelChat.id, tag)}
                aria-label="Remover etiqueta {tag.label}"
                title="Remover"
                class="rounded-full px-1 leading-none opacity-70 transition hover:opacity-100"
              >
                ×
              </button>
            </span>
          {/each}
        </div>
      {/if}

      <input
        bind:value={labelMenu.label}
        maxlength="32"
        placeholder="Nome da etiqueta"
        class="w-full rounded-lg border border-line bg-field px-2.5 py-1.5 text-sm outline-none transition focus:border-brand"
        onkeydown={(event) => {
          if (event.key === 'Enter') applyLabel()
        }}
      />
      <div class="mt-2 flex items-center gap-2">
        <input
          type="color"
          bind:value={labelMenu.color}
          aria-label="Cor da etiqueta"
          class="h-8 w-10 cursor-pointer rounded border border-line bg-field p-0.5"
        />
        <span class="text-xs text-muted">{labelMenu.color}</span>
        {#if labelMenu.label.trim()}
          <span
            class="ml-auto truncate rounded-full px-2 py-0.5 text-[10px] font-medium"
            style="background: {labelMenu.color}; color: {contrastColor(labelMenu.color)}"
          >
            {labelMenu.label.trim()}
          </span>
        {/if}
      </div>
      <div class="mt-3 flex justify-end">
        <button
          onclick={applyLabel}
          disabled={!labelMenu.label.trim()}
          class="rounded-lg bg-brand px-3 py-1.5 text-xs font-medium text-white transition hover:bg-brand-strong disabled:opacity-50"
        >
          Adicionar
        </button>
      </div>
    </div>
  {/if}

  {#if listMenu && listAssignChat}
    <!-- lista da conversa (botão direito → Lista) -->
    <div
      class="fixed z-50 w-48 rounded-xl border border-line bg-panel py-1 shadow-lg"
      style="left: {listMenu.x}px; top: {listMenu.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <p class="truncate px-3 pb-1 pt-2 text-xs text-muted">
        Lista de {listAssignChat.name || listAssignChat.id}
      </p>
      {#each lists as list (list.id)}
        <button
          onclick={() => assignChat(list.id)}
          class="flex w-full items-center justify-between px-3 py-1.5 text-left text-sm transition hover:bg-hover {listAssignChat.listId ===
          list.id ||
          (list.id === entradaId && listAssignChat.listId === 0)
            ? 'text-brand'
            : ''}"
        >
          {list.name}
          {#if listAssignChat.listId === list.id || (list.id === entradaId && listAssignChat.listId === 0)}
            <span>✓</span>
          {/if}
        </button>
      {/each}
      {#if lists.length === 0}
        <p class="px-3 py-2 text-xs text-muted">Nenhuma lista criada ainda.</p>
      {/if}
    </div>
  {/if}

  {#if chipMenu}
    <!-- ações da lista (botão direito no chip) -->
    <div
      class="fixed z-50 w-36 rounded-xl border border-line bg-panel py-1 shadow-lg"
      style="left: {chipMenu.x}px; top: {chipMenu.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <button
        onclick={() => openListEditor(null, chipMenu.list)}
        class="w-full px-3 py-1.5 text-left text-sm transition hover:bg-hover"
      >
        Renomear
      </button>
      <button
        onclick={() => removeList(chipMenu.list)}
        class="w-full px-3 py-1.5 text-left text-sm text-danger transition hover:bg-hover"
      >
        Excluir
      </button>
    </div>
  {/if}

  {#if listEditor}
    <!-- criar/renomear lista -->
    <div
      class="fixed z-50 w-56 rounded-xl border border-line bg-panel p-3 shadow-lg"
      style="left: {listEditor.x}px; top: {listEditor.y}px"
      role="menu"
      onclick={(event) => event.stopPropagation()}
    >
      <p class="mb-2 text-xs text-muted">
        {listEditor.mode === 'create' ? 'Nova lista' : 'Renomear lista'}
      </p>
      <input
        bind:value={listEditor.name}
        maxlength="24"
        placeholder="Nome da lista"
        class="w-full rounded-lg border border-line bg-field px-2.5 py-1.5 text-sm outline-none transition focus:border-brand"
        onkeydown={(event) => {
          if (event.key === 'Enter') saveList()
        }}
      />
      <div class="mt-3 flex justify-end">
        <button
          onclick={saveList}
          disabled={!listEditor.name.trim()}
          class="rounded-lg bg-brand px-3 py-1.5 text-xs font-medium text-white transition hover:bg-brand-strong disabled:opacity-50"
        >
          {listEditor.mode === 'create' ? 'Criar' : 'Salvar'}
        </button>
      </div>
    </div>
  {/if}
</div>

<svelte:window
  onclick={closeMenus}
  onpointerdown={primeAudio}
  onkeydown={(event) => {
    primeAudio()
    if (event.key === 'Escape') {
      replyTarget = null
      closeMenus()
    }
  }}
/>
