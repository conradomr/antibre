import { useEffect, useRef } from 'react'
import { MessagesSquare } from 'lucide-react'
import Avatar from './Avatar.jsx'
import MessageBubble from './MessageBubble.jsx'
import Composer from './Composer.jsx'
import { chatTitle, dayKey, dayLabel, shortJid } from '../lib/format.js'

export default function ChatView({ chat, messages, connected, onSend }) {
  const scrollRef = useRef(null)
  const lastKey = useRef('')

  useEffect(() => {
    const el = scrollRef.current
    if (!el) return
    const key = messages.length ? `${messages.length}:${messages[messages.length - 1]?.id}` : ''
    if (key !== lastKey.current) {
      lastKey.current = key
      el.scrollTop = el.scrollHeight
    }
  }, [messages])

  if (!chat) {
    return (
      <main className="flex flex-1 flex-col items-center justify-center gap-4 bg-app text-text-2">
        <span className="flex h-16 w-16 items-center justify-center rounded-[22px] bg-surface-2/70 text-text-2 ring-1 ring-line">
          <MessagesSquare size={30} strokeWidth={1.3} />
        </span>
        <div className="text-center">
          <p className="text-[14px] font-medium text-text">Nenhuma conversa aberta</p>
          <p className="mt-1 text-[12.5px] text-text-2">Escolha uma conversa na lista ao lado</p>
        </div>
      </main>
    )
  }

  let lastDay = ''

  return (
    <main className="flex min-w-0 flex-1 flex-col">
      <header className="flex h-[52px] items-center gap-2.5 border-b border-line bg-surface px-4">
        <Avatar chat={chat.id} name={chatTitle(chat)} size={32} />
        <div className="min-w-0">
          <h2 className="truncate text-[13px] font-semibold text-text">{chatTitle(chat)}</h2>
          <p className="truncate text-[11px] text-text-2">{shortJid(chat.id)}</p>
        </div>
      </header>

      <div ref={scrollRef} className="flex-1 overflow-y-auto bg-app px-5 pb-3 pt-1">
        {messages.map((message, index) => {
          const key = dayKey(message.ts)
          const showDay = key !== lastDay
          lastDay = key

          const prev = messages[index - 1]
          const next = messages[index + 1]
          const samePrev =
            prev && prev.fromMe === message.fromMe && prev.sender === message.sender && !showDay
          const sameNext =
            next && next.fromMe === message.fromMe && next.sender === message.sender &&
            dayKey(next.ts) === key

          return (
            <div key={message.id || `${message.ts}-${message.text}`}>
              {showDay && (
                <div className="flex justify-center py-2">
                  <span className="text-[10.5px] font-medium uppercase tracking-wider text-text-2">
                    {dayLabel(message.ts)}
                  </span>
                </div>
              )}
              <MessageBubble message={message} first={!samePrev} last={!sameNext} />
            </div>
          )
        })}
        {messages.length === 0 && (
          <p className="pt-10 text-center text-[13px] text-text-2">Nenhuma mensagem nesta conversa</p>
        )}
      </div>

      <Composer disabled={!connected} onSend={onSend} />
    </main>
  )
}
