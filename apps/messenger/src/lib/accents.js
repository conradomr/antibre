// Cores de destaque do app. O verde é o padrão.
export const ACCENTS = [
  { id: 'green', label: 'Verde', swatch: '#3d6b4c' },
  { id: 'blue', label: 'Azul', swatch: '#4a6fb0' },
  { id: 'red', label: 'Vermelho', swatch: '#b0493f' },
  { id: 'purple', label: 'Roxo', swatch: '#7a549e' },
]

export const ACCENT_ORDER = ACCENTS.map((accent) => accent.id)

export function accentLabel(id) {
  return ACCENTS.find((accent) => accent.id === id)?.label ?? 'Verde'
}

export function nextAccent(id) {
  const index = ACCENT_ORDER.indexOf(id)
  return ACCENT_ORDER[(index + 1) % ACCENT_ORDER.length]
}

// Aplica no <html>; o CSS resolve as cores por tema.
export function applyAccent(id) {
  const root = document.documentElement
  if (!id || id === 'green') root.removeAttribute('data-accent')
  else root.setAttribute('data-accent', id)
}
