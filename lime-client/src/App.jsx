import { useEffect, useState } from 'react'
import { Moon, Sun } from 'lucide-react'
import Dock from './components/Dock.jsx'
import LoginScreen from './components/LoginScreen.jsx'
import { fetchMe } from './api.js'
import { navigate, normalizeLegacyHash, useRoute } from './lib/router.js'
import CrmPage from './pages/CrmPage.jsx'
import ClientsPage from './pages/ClientsPage.jsx'
import ActivitiesPage from './pages/ActivitiesPage.jsx'
import DashboardPage from './pages/DashboardPage.jsx'

const PAGES = {
  crm: CrmPage,
  clients: ClientsPage,
  activities: ActivitiesPage,
  dashboard: DashboardPage,
}

function LoadingScreen() {
  return (
    <div className="flex h-full items-center justify-center bg-app">
      <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
    </div>
  )
}

export default function App() {
  const route = useRoute()
  const page = route.split('/')[0]
  const [mode, setMode] = useState(() => document.documentElement.dataset.mode || 'dark')
  // null = ainda não sabemos; { auth, user?, needsSetup? } = resposta de /api/me
  const [me, setMe] = useState(null)

  useEffect(() => {
    document.documentElement.dataset.mode = mode
    localStorage.setItem('lime-mode', mode)
  }, [mode])

  useEffect(() => {
    normalizeLegacyHash()
  }, [])

  // sessão: quem somos / se já há usuário cadastrado
  useEffect(() => {
    let stop = false
    fetchMe()
      .then((data) => {
        if (!stop) setMe(data)
      })
      .catch(() => {
        if (!stop) setMe({ auth: false, needsSetup: false })
      })
    return () => {
      stop = true
    }
  }, [])

  // qualquer 401 derruba para a tela de login
  useEffect(() => {
    const onUnauthorized = () =>
      setMe((current) => (current?.auth ? { auth: false, needsSetup: false } : current))
    window.addEventListener('lime:unauthorized', onUnauthorized)
    return () => window.removeEventListener('lime:unauthorized', onUnauthorized)
  }, [])

  if (!me) {
    return <LoadingScreen />
  }

  // Sem sessão: só a tela de login, sem dock nem navegação.
  if (!me.auth) {
    return <LoginScreen needsSetup={Boolean(me.needsSetup)} onLoggedIn={setMe} />
  }

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <div className="relative flex min-h-0 flex-1 overflow-hidden">
        {/* cada aba é uma página própria, mas todas ficam montadas:
            o usuário não nota a troca e o estado (ex.: conversa aberta) se mantém */}
        {Object.entries(PAGES).map(([id, Page]) => (
          <div
            key={id}
            className={id === page ? 'flex min-h-0 flex-1 overflow-hidden' : 'hidden'}
            aria-hidden={id !== page}
          >
            <Page />
          </div>
        ))}

        <button
          onClick={() => setMode((m) => (m === 'dark' ? 'light' : 'dark'))}
          title={mode === 'dark' ? 'Tema claro' : 'Tema escuro'}
          aria-label={mode === 'dark' ? 'Mudar para tema claro' : 'Mudar para tema escuro'}
          className="absolute right-3 top-3 z-10 flex h-8 w-8 items-center justify-center rounded-full bg-surface/70 text-text-2 ring-1 ring-line backdrop-blur-xl transition-colors duration-150 hover:text-text"
        >
          {mode === 'dark' ? <Sun size={15} /> : <Moon size={15} />}
        </button>
      </div>

      <Dock active={page} onChange={navigate} />
    </div>
  )
}
