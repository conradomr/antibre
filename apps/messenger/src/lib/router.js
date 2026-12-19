import { useSyncExternalStore } from 'react'

export const ROUTES = ['crm', 'clients', 'activities', 'dashboard']

// rotas antigas (abas separadas) redirecionam para os espaços equivalentes
const LEGACY = {
  external: 'activities/externas',
  workshop: 'activities/oficina',
  store: 'activities/loja',
}

function current() {
  const hash = location.hash.replace(/^#\/?/, '')
  if (LEGACY[hash]) return LEGACY[hash]
  const [route] = hash.split('/')
  return ROUTES.includes(route) ? hash : 'crm'
}

function subscribe(callback) {
  window.addEventListener('hashchange', callback)
  return () => window.removeEventListener('hashchange', callback)
}

export function useRoute() {
  return useSyncExternalStore(subscribe, current)
}

export function navigate(route) {
  if (route === current()) return
  location.hash = `/${route}`
}

// troca a rota antiga na barra de endereço pela rota nova (sem evento: a tela já resolve certo)
export function normalizeLegacyHash() {
  const hash = location.hash.replace(/^#\/?/, '')
  if (LEGACY[hash]) history.replaceState(null, '', `#/${LEGACY[hash]}`)
}
