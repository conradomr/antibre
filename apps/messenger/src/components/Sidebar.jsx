import { useMemo, useState } from 'react'
import { Search } from 'lucide-react'
import Avatar from './Avatar.jsx'
import { chatTitle, fmtTime } from '../lib/format.js'

export default function Sidebar({ chats, selected, onSelect }) {
  const [query, setQuery] = useState('')

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return chats
    return chats.filter((c) =>
      `${c.name || ''} ${c.id} ${c.lastText || ''}`.toLowerCase().includes(q),
    )
  }, [chats, query])

  return (
    <aside className="flex h-full w-[310px] shrink-0 flex-col border-r border-line bg-surface">
      <div className="px-3 pb-1 pt-3">
        <label className="flex h-[30px] items-center gap-2 rounded-[8px] bg-surface-2 px-2.5 ring-1 ring-line transition-all duration-150 focus-within:ring-accent/40">
          <Search size={13} className="text-text-2" strokeWidth={2} />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar"
            className="w-full bg-transparent text-[12.5px] text-text outline-none placeholder:text-text-2"
          />
        </label>
      </div>

      <div className="flex-1 space-y-[2px] overflow-y-auto px-2 py-2">
        {filtered.length === 0 && (
          <div className="flex flex-col items-center gap-2 px-3 py-10 text-center">
            <span className="flex h-10 w-10 items-center justify-center rounded-full bg-surface-2 text-text-2">
              <Search size={15} />
            </span>
            <p className="text-[12px] text-text-2">
              {chats.length === 0 ? 'Nenhuma conversa ainda' : 'Nada encontrado'}
            </p>
          </div>
        )}
        {filtered.map((chat) => {
          const active = selected?.id === chat.id
          return (
            <button
              key={chat.id}
              onClick={() => onSelect(chat)}
              className={`flex w-full items-center gap-2.5 rounded-[10px] px-2.5 py-2 text-left transition-colors duration-150 ${
                active ? 'bg-surface-2' : 'hover:bg-surface-2/60'
              }`}
            >
              <Avatar chat={chat.id} name={chatTitle(chat)} size={38} />
              <div className="min-w-0 flex-1">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="truncate text-[13px] font-medium text-text">
                    {chatTitle(chat)}
                  </span>
                  <span className="shrink-0 text-[10.5px] text-text-2">{fmtTime(chat.lastTs)}</span>
                </div>
                <p className="truncate text-[12px] leading-snug text-text-2">
                  {chat.lastText || 'Sem mensagens'}
                </p>
              </div>
            </button>
          )
        })}
      </div>
    </aside>
  )
}
