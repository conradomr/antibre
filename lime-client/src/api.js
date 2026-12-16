const PREFIX = import.meta.env.VITE_API_BASE || ''

async function request(path, options = {}) {
  const res = await fetch(PREFIX + path, { cache: 'no-store', ...options })
  if (!res.ok) {
    const text = (await res.text()).trim()
    throw new Error(text || `Erro ${res.status}`)
  }
  return res.json()
}

export const fetchStatus = () => request('/api/status')

export const fetchChats = () => request('/api/chats')

export const fetchMessages = (chat) =>
  request(`/api/messages?chat=${encodeURIComponent(chat)}`)

export const sendMessage = (chat, text) =>
  request('/api/send', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ chat, text }),
  })

export const avatarUrl = (chat) => `${PREFIX}/api/avatar?chat=${encodeURIComponent(chat)}`
