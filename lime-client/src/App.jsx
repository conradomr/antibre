import { useEffect, useState } from 'react'
import { Moon, Sun } from 'lucide-react'
import Dock from './components/Dock.jsx'
import { navigate, useRoute } from './lib/router.js'
import CrmPage from './pages/CrmPage.jsx'
import ExternalPage from './pages/ExternalPage.jsx'
import WorkshopPage from './pages/WorkshopPage.jsx'
import StorePage from './pages/StorePage.jsx'
import DashboardPage from './pages/DashboardPage.jsx'

const PAGES = {
  crm: CrmPage,
  external: ExternalPage,
  workshop: WorkshopPage,
  store: StorePage,
  dashboard: DashboardPage,
}

export default function App() {
  const route = useRoute()
  const [mode, setMode] = useState(() => document.documentElement.dataset.mode || 'dark')

  useEffect(() => {
    document.documentElement.dataset.mode = mode
    localStorage.setItem('lime-mode', mode)
  }, [mode])

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <div className="relative flex min-h-0 flex-1 overflow-hidden">
        {/* cada aba é uma página própria, mas todas ficam montadas:
            o usuário não nota a troca e o estado (ex.: conversa aberta) se mantém */}
        {Object.entries(PAGES).map(([id, Page]) => (
          <div
            key={id}
            className={id === route ? 'flex min-h-0 flex-1 overflow-hidden' : 'hidden'}
            aria-hidden={id !== route}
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

      <Dock active={route} onChange={navigate} />
    </div>
  )
}
