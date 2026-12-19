const STORAGE_KEY = 'lime-spaces'

// Espaços iniciais, herdados das antigas abas separadas.
const DEFAULT_SPACES = [
  { id: 'externas', name: 'Externas', icon: 'pin' },
  { id: 'oficina', name: 'Oficina', icon: 'wrench' },
  { id: 'loja', name: 'Loja', icon: 'store' },
]

// Ícone padrão para espaços salvos antes de existir o campo icon.
const FALLBACK_ICONS = { externas: 'pin', oficina: 'wrench', loja: 'store' }

// Quadros que viviam em outras chaves antes da unificação em espaços.
const LEGACY_BOARDS = {
  externas: 'lime-kanban',
}

export function boardKey(spaceId) {
  return `lime-kanban-${spaceId}`
}

function migrate() {
  try {
    for (const [id, oldKey] of Object.entries(LEGACY_BOARDS)) {
      const key = boardKey(id)
      const old = localStorage.getItem(oldKey)
      if (!localStorage.getItem(key) && old) localStorage.setItem(key, old)
    }
  } catch {
    /* armazenamento indisponível */
  }
}

export function loadSpaces() {
  migrate()
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return [...DEFAULT_SPACES]
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return [...DEFAULT_SPACES]
    return parsed
      .filter((s) => s && typeof s.id === 'string' && typeof s.name === 'string')
      .map((s) => ({ ...s, icon: s.icon || FALLBACK_ICONS[s.id] || 'folder' }))
  } catch {
    return [...DEFAULT_SPACES]
  }
}

export function saveSpaces(spaces) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(spaces))
  } catch {
    /* armazenamento cheio ou indisponível */
  }
}

export function slugId(name, taken) {
  const base =
    name
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '') || `espaco-${Date.now().toString(36)}`
  let id = base
  let n = 2
  while (taken.includes(id)) id = `${base}-${n++}`
  return id
}
