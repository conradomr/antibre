import { useEffect, useState } from 'react'
import { MoreHorizontal, Pencil, Plus, Trash2, X } from 'lucide-react'

// Paleta de cores das colunas (sem verde).
const COLORS = [
  '#374C86', // azul
  '#5B6BD6', // índigo
  '#7C4DBE', // roxo
  '#C2518E', // rosa
  '#B4453A', // vermelho
  '#B86B2A', // laranja
  '#A97C1F', // âmbar
  '#2A7F7F', // petróleo
]

function uid() {
  if (globalThis.crypto?.randomUUID) return crypto.randomUUID()
  return `id-${Date.now()}-${Math.random().toString(36).slice(2)}`
}

function defaultColumns() {
  return [
    { id: uid(), title: 'A fazer', cards: [] },
    { id: uid(), title: 'Em andamento', cards: [] },
    { id: uid(), title: 'Concluído', cards: [] },
  ]
}

function loadColumns(storageKey) {
  try {
    const raw = localStorage.getItem(storageKey)
    if (!raw) return defaultColumns()
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return defaultColumns()
    return parsed
  } catch {
    return defaultColumns()
  }
}

export default function KanbanBoard({
  storageKey = 'lime-kanban',
  title = 'Quadro',
  subtitle = 'Quadro de acompanhamento',
}) {
  const [columns, setColumns] = useState(() => loadColumns(storageKey))
  const [addingCard, setAddingCard] = useState(null)
  const [cardText, setCardText] = useState('')
  const [addingColumn, setAddingColumn] = useState(false)
  const [columnTitle, setColumnTitle] = useState('')
  const [drag, setDrag] = useState(null)
  const [dragColumn, setDragColumn] = useState(null)
  const [menuFor, setMenuFor] = useState(null)
  const [renaming, setRenaming] = useState(null)
  const [renameText, setRenameText] = useState('')

  useEffect(() => {
    try {
      localStorage.setItem(storageKey, JSON.stringify(columns))
    } catch {
      /* armazenamento cheio ou indisponível */
    }
  }, [columns, storageKey])

  function addCard(columnId) {
    const title = cardText.trim()
    setAddingCard(null)
    setCardText('')
    if (!title) return
    setColumns((cols) =>
      cols.map((col) =>
        col.id === columnId ? { ...col, cards: [...col.cards, { id: uid(), title }] } : col,
      ),
    )
  }

  function removeCard(columnId, cardId) {
    setColumns((cols) =>
      cols.map((col) =>
        col.id === columnId ? { ...col, cards: col.cards.filter((c) => c.id !== cardId) } : col,
      ),
    )
  }

  function addColumn() {
    const title = columnTitle.trim()
    setAddingColumn(false)
    setColumnTitle('')
    if (!title) return
    setColumns((cols) => [...cols, { id: uid(), title, cards: [] }])
  }

  function renameColumn(columnId) {
    const title = renameText.trim()
    setRenaming(null)
    setRenameText('')
    if (!title) return
    setColumns((cols) => cols.map((col) => (col.id === columnId ? { ...col, title } : col)))
  }

  function removeColumn(columnId) {
    const column = columns.find((c) => c.id === columnId)
    if (!column) return
    const ok = window.confirm(`Apagar a coluna "${column.title}" e seus ${column.cards.length} cartão(ões)?`)
    if (!ok) return
    setColumns((cols) => cols.filter((c) => c.id !== columnId))
  }

  function setColumnColor(columnId, color) {
    setColumns((cols) => cols.map((col) => (col.id === columnId ? { ...col, color } : col)))
  }

  function moveColumn(targetId) {
    if (!dragColumn || dragColumn === targetId) return
    setColumns((cols) => {
      const from = cols.findIndex((c) => c.id === dragColumn)
      const to = cols.findIndex((c) => c.id === targetId)
      if (from < 0 || to < 0) return cols
      const next = [...cols]
      const [moved] = next.splice(from, 1)
      next.splice(to, 0, moved)
      return next
    })
  }

  function handleDrop(e, targetColumnId, targetIndex) {
    e.preventDefault()
    const payload = drag
    setDrag(null)
    if (!payload) return

    setColumns((cols) => {
      const from = cols.find((c) => c.id === payload.fromColumnId)
      const card = from?.cards.find((c) => c.id === payload.cardId)
      if (!card) return cols

      const without = cols.map((col) =>
        col.id === payload.fromColumnId
          ? { ...col, cards: col.cards.filter((c) => c.id !== payload.cardId) }
          : col,
      )
      let index = targetIndex
      if (payload.fromColumnId === targetColumnId && payload.fromIndex < targetIndex) {
        index -= 1
      }
      return without.map((col) => {
        if (col.id !== targetColumnId) return col
        const cards = [...col.cards]
        cards.splice(Math.max(0, Math.min(index, cards.length)), 0, card)
        return { ...col, cards }
      })
    })
  }

  return (
    <main className="flex min-h-0 flex-1 flex-col bg-app">
      <header className="flex h-[52px] shrink-0 items-center border-b border-line bg-surface px-4">
        <div>
          <h2 className="text-[13px] font-semibold text-text">{title}</h2>
          <p className="text-[11px] text-text-2">{subtitle}</p>
        </div>
      </header>

      <div className="flex min-h-0 flex-1 gap-3 overflow-x-auto p-4">
        {columns.map((col) => (
          <section
            key={col.id}
            onDragOver={(e) => e.preventDefault()}
            onDrop={(e) => {
              if (dragColumn) {
                e.preventDefault()
                moveColumn(col.id)
                setDragColumn(null)
              } else {
                handleDrop(e, col.id, col.cards.length)
              }
            }}
            className={`flex h-full w-[280px] shrink-0 flex-col rounded-[12px] bg-surface-2/60 ring-1 ring-line transition ${
              dragColumn && dragColumn !== col.id ? 'ring-accent/30' : ''
            } ${dragColumn === col.id ? 'opacity-50' : ''}`}
          >
            <header
              className="relative flex items-center justify-between rounded-t-[12px] px-3 py-2.5"
              style={col.color ? { backgroundColor: `${col.color}22` } : undefined}
            >
              <div className="flex min-w-0 flex-1 items-center gap-2">
                <span
                  className="h-1.5 w-1.5 shrink-0 rounded-full"
                  style={{ backgroundColor: col.color || 'var(--color-accent)' }}
                />
                {renaming === col.id ? (
                  <input
                    autoFocus
                    value={renameText}
                    onChange={(e) => setRenameText(e.target.value)}
                    onBlur={() => renameColumn(col.id)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') renameColumn(col.id)
                      if (e.key === 'Escape') {
                        setRenaming(null)
                        setRenameText('')
                      }
                    }}
                    className="min-w-0 flex-1 rounded-md bg-surface px-1.5 py-0.5 text-[11.5px] font-semibold uppercase tracking-wide text-text outline-none ring-1 ring-accent/40"
                  />
                ) : (
                  <h3
                    draggable
                    onDragStart={() => setDragColumn(col.id)}
                    onDragEnd={() => setDragColumn(null)}
                    onDoubleClick={() => {
                      setRenaming(col.id)
                      setRenameText(col.title)
                    }}
                    title="Arraste para reordenar, clique duas vezes para renomear"
                    className="cursor-grab truncate text-[11.5px] font-semibold uppercase tracking-wide text-text-2 active:cursor-grabbing"
                  >
                    {col.title}
                  </h3>
                )}
                <span className="shrink-0 rounded-full bg-surface px-1.5 py-[1px] text-[10px] text-text-2 ring-1 ring-line">
                  {col.cards.length}
                </span>
              </div>

              <div className="flex shrink-0 items-center">
                <button
                  onClick={() => {
                    setAddingCard(col.id)
                    setCardText('')
                  }}
                  title="Adicionar cartão"
                  className="flex h-6 w-6 items-center justify-center rounded-md text-text-2 transition hover:bg-surface hover:text-text"
                >
                  <Plus size={14} />
                </button>
                <button
                  onClick={() => setMenuFor(menuFor === col.id ? null : col.id)}
                  title="Opções da coluna"
                  className="flex h-6 w-6 items-center justify-center rounded-md text-text-2 transition hover:bg-surface hover:text-text"
                >
                  <MoreHorizontal size={14} />
                </button>

                {menuFor === col.id && (
                  <>
                    <div className="fixed inset-0 z-10" onClick={() => setMenuFor(null)} />
                    <div className="absolute right-2 top-9 z-20 w-44 rounded-[10px] border border-line bg-surface p-1 shadow-[0_10px_30px_rgba(0,0,0,0.25)]">
                      <button
                        onClick={() => {
                          setRenaming(col.id)
                          setRenameText(col.title)
                          setMenuFor(null)
                        }}
                        className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[12px] text-text transition hover:bg-surface-2"
                      >
                        <Pencil size={12} /> Renomear
                      </button>
                      <button
                        onClick={() => {
                          removeColumn(col.id)
                          setMenuFor(null)
                        }}
                        className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[12px] text-red-500 transition hover:bg-red-500/10"
                      >
                        <Trash2 size={12} /> Apagar
                      </button>

                      <div className="mt-1 border-t border-line px-2 pb-1 pt-1.5">
                        <p className="mb-1.5 text-[10px] font-medium uppercase tracking-wide text-text-2">
                          Cor da coluna
                        </p>
                        <div className="grid grid-cols-5 gap-1.5">
                          <button
                            onClick={() => setColumnColor(col.id, null)}
                            title="Sem cor"
                            className={`flex h-[18px] w-[18px] items-center justify-center rounded-full bg-surface-2 ring-2 transition ${
                              !col.color ? 'ring-text' : 'ring-transparent hover:ring-line'
                            }`}
                          >
                            <X size={9} className="text-text-2" />
                          </button>
                          {COLORS.map((color) => (
                            <button
                              key={color}
                              onClick={() => setColumnColor(col.id, color)}
                              title={color}
                              style={{ backgroundColor: color }}
                              className={`h-[18px] w-[18px] rounded-full ring-2 transition ${
                                col.color === color ? 'ring-text' : 'ring-transparent hover:ring-line'
                              }`}
                            />
                          ))}
                        </div>
                      </div>
                    </div>
                  </>
                )}
              </div>
            </header>

            <div className="flex-1 space-y-2 overflow-y-auto px-2 pb-2 pt-1">
              {col.cards.map((card, index) => (
                <article
                  key={card.id}
                  draggable
                  onDragStart={() => setDrag({ cardId: card.id, fromColumnId: col.id, fromIndex: index })}
                  onDragEnd={() => setDrag(null)}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={(e) => {
                    e.stopPropagation()
                    if (!drag) return
                    handleDrop(e, col.id, index)
                  }}
                  className={`group cursor-grab rounded-[10px] bg-surface p-2.5 shadow-sm ring-1 ring-line transition active:cursor-grabbing ${
                    drag?.cardId === card.id ? 'opacity-40' : ''
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <p className="text-[12.5px] leading-snug text-text">{card.title}</p>
                    <button
                      onClick={() => removeCard(col.id, card.id)}
                      title="Remover cartão"
                      className="mt-[1px] flex h-5 w-5 shrink-0 items-center justify-center rounded text-text-2 opacity-0 transition hover:bg-surface-2 hover:text-text group-hover:opacity-100"
                    >
                      <X size={12} />
                    </button>
                  </div>
                </article>
              ))}

              {addingCard === col.id && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault()
                    addCard(col.id)
                  }}
                >
                  <textarea
                    autoFocus
                    rows={2}
                    value={cardText}
                    onChange={(e) => setCardText(e.target.value)}
                    onBlur={() => addCard(col.id)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && !e.shiftKey) {
                        e.preventDefault()
                        addCard(col.id)
                      }
                      if (e.key === 'Escape') {
                        setAddingCard(null)
                        setCardText('')
                      }
                    }}
                    placeholder="Título do cartão"
                    className="w-full resize-none rounded-[10px] bg-surface p-2.5 text-[12.5px] text-text outline-none ring-1 ring-accent/40 placeholder:text-text-2"
                  />
                </form>
              )}

              {col.cards.length === 0 && addingCard !== col.id && (
                <p className="px-1 py-4 text-center text-[11.5px] text-text-2">Sem cartões</p>
              )}
            </div>
          </section>
        ))}

        <div className="w-[280px] shrink-0">
          {addingColumn ? (
            <form
              onSubmit={(e) => {
                e.preventDefault()
                addColumn()
              }}
            >
              <input
                autoFocus
                value={columnTitle}
                onChange={(e) => setColumnTitle(e.target.value)}
                onBlur={addColumn}
                onKeyDown={(e) => {
                  if (e.key === 'Escape') {
                    setAddingColumn(false)
                    setColumnTitle('')
                  }
                }}
                placeholder="Nome da coluna"
                className="w-full rounded-[10px] bg-surface-2/60 px-3 py-2.5 text-[12.5px] text-text outline-none ring-1 ring-accent/40 placeholder:text-text-2"
              />
            </form>
          ) : (
            <button
              onClick={() => {
                setAddingColumn(true)
                setColumnTitle('')
              }}
              className="flex w-full items-center justify-center gap-1.5 rounded-[12px] border border-dashed border-line py-2.5 text-[12px] text-text-2 transition hover:border-accent/40 hover:text-text"
            >
              <Plus size={14} /> Nova coluna
            </button>
          )}
        </div>
      </div>
    </main>
  )
}
