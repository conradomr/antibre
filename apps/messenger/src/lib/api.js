const PREFIX = import.meta.env.VITE_API_BASE || ''

async function request(path, options = {}) {
  const res = await fetch(PREFIX + path, { cache: 'no-store', ...options })
  if (res.status === 401) {
    // avisa a aplicação para voltar à tela de login
    window.dispatchEvent(new Event('antibre:unauthorized'))
    const text = (await res.text()).trim()
    throw new Error(text || 'Não autenticado')
  }
  if (!res.ok) {
    const text = (await res.text()).trim()
    throw new Error(text || `Erro ${res.status}`)
  }
  return res.status === 204 ? null : res.json()
}

function postJSON(path, body = {}) {
  return request(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
}

export const fetchMe = () => request('/api/me')

export const login = (user, password) => postJSON('/api/login', { user, password })

export const setup = (user, password) => postJSON('/api/setup', { user, password })

export const logout = () => postJSON('/api/logout')

export const fetchStatus = () => request('/api/status')

export const whatsappLogout = () => postJSON('/api/whatsapp/logout')

export const fetchChats = () => request('/api/chats')

export const addLabel = (chat, label, color) => postJSON('/api/label', { chat, label, color })

export const removeLabel = (id) => request(`/api/label?id=${id}`, { method: 'DELETE' })

export const fetchLists = () => request('/api/lists')

export const createList = (name) => postJSON('/api/lists', { name })

export const renameList = (id, name) =>
  request('/api/lists', {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ id, name }),
  })

export const deleteList = (id) => request(`/api/lists?id=${id}`, { method: 'DELETE' })

export const assignList = (chat, listId) => postJSON('/api/lists/assign', { chat, listId })

export const fetchProfile = () => request('/api/profile')

export const saveProfile = (data) => postJSON('/api/profile', data)

export const fetchMessages = (chat, limit = 200) =>
  request(`/api/messages?chat=${encodeURIComponent(chat)}&limit=${limit}`)

export const sendMessage = (chat, text, replyTo) =>
  postJSON('/api/send', { chat, text, ...(replyTo ? { replyTo } : {}) })

export const reactTo = (chat, messageId, emoji) => postJSON('/api/react', { chat, messageId, emoji })

export const setDone = (chat, done) => postJSON('/api/done', { chat, done })

export const archiveChat = (chat, archived) => postJSON('/api/archive', { chat, archived })

// Envia arquivo (foto, vídeo, áudio ou documento) via multipart.
export async function sendMedia(chat, file, caption = '') {
  const form = new FormData()
  form.append('chat', chat)
  form.append('caption', caption)
  form.append('file', file)
  const res = await fetch(PREFIX + '/api/send-media', { method: 'POST', body: form })
  if (res.status === 401) {
    window.dispatchEvent(new Event('antibre:unauthorized'))
    throw new Error('Não autenticado')
  }
  if (!res.ok) {
    const text = (await res.text()).trim()
    throw new Error(text || `Erro ${res.status}`)
  }
  return res.json()
}
