import { useEffect, useRef, useState } from 'react'
import {
  BarChart3,
  Factory,
  Folder,
  MapPin,
  Package,
  Plus,
  Store,
  Trash2,
  Users,
  Wrench,
} from 'lucide-react'
import KanbanBoard from '../components/KanbanBoard.jsx'
import { navigate, useRoute } from '../lib/router.js'
import { boardKey, loadSpaces, saveSpaces, slugId } from '../lib/spaces.js'

const ICONS = [
  { id: 'pin', Icon: MapPin, label: 'Local' },
  { id: 'wrench', Icon: Wrench, label: 'Oficina' },
  { id: 'store', Icon: Store, label: 'Loja' },
  { id: 'factory', Icon: Factory, label: 'Produção' },
  { id: 'users', Icon: Users, label: 'Pessoas' },
  { id: 'box', Icon: Package, label: 'Pacotes' },
  { id: 'chart', Icon: BarChart3, label: 'Indicadores' },
  { id: 'folder', Icon: Folder, label: 'Geral' },
]

function iconOf(id) {
  return (ICONS.find((i) => i.id === id) ?? ICONS[ICONS.length - 1]).Icon
}

export default function ActivitiesPage() {
  const route = useRoute()
  const spaceId = route.split('/')[1]
  const [spaces, setSpaces] = useState(loadSpaces)
  const [panel, setPanel] = useState(null) // { id: 'new' | spaceId, top }
  const [panelText, setPanelText] = useState('')
  const [panelIcon, setPanelIcon] = useState('folder')
  const createdRef = useRef(null)

  const active = spaces.find((s) => s.id === spaceId) ?? spaces[0]
  const isActive = route === 'activities' || route.startsWith('activities/')
  const ActiveIcon = active ? iconOf(active.icon) : null

  useEffect(() => {
    saveSpaces(spaces)
  }, [spaces])

  // mantém a URL coerente: espaço recém-criado ou rota inválida caem no espaço certo
  // (só quando a aba Atividades está aberta; senão roubaria a navegação do dock)
  useEffect(() => {
    if (!isActive) return
    if (createdRef.current) {
      if (spaces.some((s) => s.id === createdRef.current)) {
        const id = createdRef.current
        createdRef.current = null
        navigate(`activities/${id}`)
      }
      return
    }
    if (!active || spaceId === active.id) return
    navigate(`activities/${active.id}`)
  }, [spaceId, spaces, active, isActive])

  function openPanel(id, name, icon, el) {
    const rect = el.getBoundingClientRect()
    const top = Math.min(Math.max(60, rect.top + rect.height / 2), window.innerHeight - 160)
    setPanel({ id, top })
    setPanelText(name)
    setPanelIcon(icon || 'folder')
  }

  function closePanel() {
    setPanel(null)
    setPanelText('')
  }

  function submitPanel() {
    const name = panelText.trim()
    if (!panel || !name) return closePanel()
    if (panel.id === 'new') {
      const id = slugId(name, spaces.map((s) => s.id))
      createdRef.current = id
      setSpaces((list) => [...list, { id, name, icon: panelIcon }])
    } else {
      setSpaces((list) =>
        list.map((s) => (s.id === panel.id ? { ...s, name, icon: panelIcon } : s)),
      )
    }
    closePanel()
  }

  function removeSpace(id) {
    const space = spaces.find((s) => s.id === id)
    if (!space) return
    const ok = window.confirm(`Apagar o espaço "${space.name}" da lista?`)
    if (!ok) return
    setSpaces((list) => list.filter((s) => s.id !== id))
    closePanel()
  }

  return (
    <main className="flex min-h-0 flex-1 flex-col bg-app">
      <header className="flex h-[52px] shrink-0 items-center gap-2 border-b border-line bg-surface px-4">
        {ActiveIcon && <ActiveIcon size={14} className="shrink-0 text-text-2" />}
        <h2 className="truncate text-[13px] font-semibold text-text">{active?.name ?? 'Atividades'}</h2>
      </header>

      <div className="flex min-h-0 flex-1">
        <aside className="flex w-[60px] shrink-0 flex-col border-r border-line bg-surface">
          <nav
            aria-label="Espaços"
            className="flex min-h-0 flex-1 flex-col items-center gap-2 overflow-y-auto py-3"
          >
            {spaces.map((space) => {
              const isSpaceActive = space.id === active?.id
              const Icon = iconOf(space.icon)
              return (
                <div key={space.id} className="group relative flex h-10 w-10 shrink-0">
                  {isSpaceActive && (
                    <span className="absolute -left-[10px] top-1/2 h-5 w-1 -translate-y-1/2 rounded-r-full bg-accent" />
                  )}
                  <button
                    onClick={() => navigate(`activities/${space.id}`)}
                    onDoubleClick={(e) =>
                      openPanel(space.id, space.name, space.icon, e.currentTarget)
                    }
                    title={space.name}
                    className={`flex h-10 w-10 items-center justify-center rounded-full transition-all duration-150 ${
                      isSpaceActive
                        ? 'bg-accent text-white'
                        : 'bg-surface-2 text-text-2 ring-1 ring-line hover:rounded-[14px] hover:text-text'
                    }`}
                  >
                    <Icon size={16} />
                  </button>
                </div>
              )
            })}

            <div className="flex h-10 w-10 shrink-0 items-center justify-center">
              <button
                onClick={(e) => openPanel('new', '', 'folder', e.currentTarget)}
                title="Novo espaço"
                className="flex h-10 w-10 items-center justify-center rounded-full text-text-2 ring-1 ring-line transition-all duration-150 hover:rounded-[14px] hover:bg-surface-2 hover:text-text"
              >
                <Plus size={16} />
              </button>
            </div>
          </nav>
        </aside>

        <div className="relative flex min-h-0 flex-1">
          {spaces.map((space) => (
            <div
              key={space.id}
              className={space.id === active?.id ? 'flex min-h-0 flex-1' : 'hidden'}
              aria-hidden={space.id !== active?.id}
            >
              <KanbanBoard storageKey={boardKey(space.id)} />
            </div>
          ))}

          {spaces.length === 0 && (
            <div className="flex flex-1 flex-col items-center justify-center gap-3">
              <p className="text-[12.5px] text-text-2">Nenhum espaço ainda.</p>
              <button
                onClick={(e) => openPanel('new', '', 'folder', e.currentTarget)}
                className="flex items-center gap-1.5 rounded-full bg-accent px-3.5 py-1.5 text-[12px] text-white transition hover:opacity-90"
              >
                <Plus size={13} /> Criar espaço
              </button>
            </div>
          )}
        </div>
      </div>

      {panel && (
        <>
          <div className="fixed inset-0 z-40" onClick={closePanel} />
          <div
            className="fixed z-50 w-60 -translate-y-1/2 rounded-[10px] border border-line bg-surface p-2 shadow-[0_10px_30px_rgba(0,0,0,0.25)]"
            style={{ left: 68, top: panel.top }}
          >
            <input
              autoFocus
              value={panelText}
              onChange={(e) => setPanelText(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') submitPanel()
                if (e.key === 'Escape') closePanel()
              }}
              placeholder="Nome do espaço"
              className="h-8 w-full rounded-md bg-surface-2 px-2.5 text-[12px] text-text outline-none ring-1 ring-accent/40 placeholder:text-text-2"
            />

            <div className="mt-2 grid grid-cols-4 gap-1">
              {ICONS.map(({ id, Icon, label }) => (
                <button
                  key={id}
                  onClick={() => setPanelIcon(id)}
                  title={label}
                  className={`flex h-7 items-center justify-center rounded-md transition ${
                    panelIcon === id
                      ? 'bg-accent text-white'
                      : 'text-text-2 hover:bg-surface-2 hover:text-text'
                  }`}
                >
                  <Icon size={14} />
                </button>
              ))}
            </div>

            <p className="mt-1.5 px-1 text-[10px] text-text-2">Enter para salvar · Esc para cancelar</p>
            {panel.id !== 'new' && (
              <button
                onClick={() => removeSpace(panel.id)}
                className="mt-1 flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[12px] text-red-500 transition hover:bg-red-500/10"
              >
                <Trash2 size={12} /> Apagar espaço
              </button>
            )}
          </div>
        </>
      )}
    </main>
  )
}
