const PREFIX = import.meta.env.VITE_API_BASE || ''

async function request(path, options = {}) {
  const res = await fetch(PREFIX + path, { cache: 'no-store', ...options })
  if (res.status === 401) {
    // avisa a aplicação para voltar à tela de login
    window.dispatchEvent(new Event('lime:unauthorized'))
    const text = (await res.text()).trim()
    const error = new Error(text || 'Não autenticado')
    error.status = 401
    throw error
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

export const logout = () => postJSON('/api/logout')

export const fetchStatus = () => request('/api/status')

export const fetchChats = () => request('/api/chats')

export const fetchMessages = (chat) =>
  request(`/api/messages?chat=${encodeURIComponent(chat)}`)

export const sendMessage = (chat, text) => postJSON('/api/send', { chat, text })

export const avatarUrl = (chat) => `${PREFIX}/api/avatar?chat=${encodeURIComponent(chat)}`

export const fetchClients = ({ query = '', limit = 50, offset = 0 } = {}) => {
  const params = new URLSearchParams()
  if (query) params.set('q', query)
  params.set('limit', String(limit))
  params.set('offset', String(offset))
  return request(`/api/clients?${params}`)
}

export const fetchClientProfile = (id) => request(`/api/clients/${encodeURIComponent(id)}/profile`)
