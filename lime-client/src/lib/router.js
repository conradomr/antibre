import { useSyncExternalStore } from 'react'

export const ROUTES = ['crm', 'external', 'workshop', 'store', 'dashboard']

function current() {
  const hash = location.hash.replace(/^#\/?/, '')
  return ROUTES.includes(hash) ? hash : 'crm'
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
