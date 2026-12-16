import { useCallback, useEffect, useRef, useState } from 'react'
import { fetchChats, fetchMessages, fetchStatus, sendMessage } from './api.js'
import Sidebar from './components/Sidebar.jsx'
import ChatView from './components/ChatView.jsx'
import QRScreen from './components/QRScreen.jsx'
import Dock, { TABS } from './components/Dock.jsx'
import Placeholder from './components/Placeholder.jsx'
import { Moon, Sun } from 'lucide-react'

export default function App() {
  // null = ainda não sabemos (evita piscar o QR antes da primeira resposta)
  const [status, setStatus] = useState(null)
  const [tab, setTab] = useState('crm')
  const [mode, setMode] = useState(() => document.documentElement.dataset.mode || 'dark')
  const [chats, setChats] = useState([])
  const [selected, setSelected] = useState(null)
  const [messages, setMessages] = useState([])
  const selectedRef = useRef(null)
  selectedRef.current = selected

  // tema claro/escuro
  useEffect(() => {
    document.documentElement.dataset.mode = mode
    localStorage.setItem('lime-mode', mode)
  }, [mode])

  // status (QR / conexão)
  useEffect(() => {
    let stop = false
    const tick = async () => {
      try {
        const data = await fetchStatus()
        if (!stop) setStatus(data)
      } catch {
        /* servidor reiniciando */
      }
    }
    tick()
    const timer = setInterval(tick, 2000)
    return () => {
      stop = true
      clearInterval(timer)
    }
  }, [])

  // lista de conversas
  useEffect(() => {
    if (!status?.connected) return
    let stop = false
    const tick = async () => {
      try {
        const data = await fetchChats()
        if (!stop) setChats(data)
      } catch {
        /* mantém a última lista */
      }
    }
    tick()
    const timer = setInterval(tick, 3000)
    return () => {
      stop = true
      clearInterval(timer)
    }
  }, [status?.connected])

  // mensagens da conversa aberta
  useEffect(() => {
    if (!status?.connected || !selected) return
    let stop = false
    const tick = async () => {
      try {
        const data = await fetchMessages(selected.id)
        if (!stop && selectedRef.current?.id === selected.id) setMessages(data)
      } catch {
        /* mantém as últimas mensagens */
      }
    }
    tick()
    const timer = setInterval(tick, 2000)
    return () => {
      stop = true
      clearInterval(timer)
    }
  }, [status?.connected, selected])

  const handleSelect = useCallback((chat) => {
    setSelected(chat)
    setMessages([])
  }, [])

  const handleSend = useCallback(async (text) => {
    const chat = selectedRef.current
    if (!chat) return
    await sendMessage(chat.id, text)
    const data = await fetchMessages(chat.id)
    setMessages(data)
    const list = await fetchChats()
    setChats(list)
  }, [])

  if (!status) {
    return (
      <div className="flex h-full items-center justify-center bg-ink-950">
        <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
      </div>
    )
  }

  const activeTab = TABS.find((t) => t.id === tab)

  return (
    <div className="flex h-full flex-col overflow-hidden">
      <div key={tab} className="relative flex min-h-0 flex-1 animate-[tab-in_150ms_ease-out] overflow-hidden">
        {tab === 'crm' ? (
          status.connected ? (
            <>
              <Sidebar chats={chats} selected={selected} onSelect={handleSelect} />
              <ChatView chat={selected} messages={messages} connected onSend={handleSend} />
            </>
          ) : (
            <QRScreen hasQR={Boolean(status.qr)} />
          )
        ) : (
          <Placeholder title={activeTab.label} icon={activeTab.icon} />
        )}

        <button
          onClick={() => setMode((m) => (m === 'dark' ? 'light' : 'dark'))}
          title={mode === 'dark' ? 'Tema claro' : 'Tema escuro'}
          aria-label={mode === 'dark' ? 'Mudar para tema claro' : 'Mudar para tema escuro'}
          className="absolute right-3 top-3 z-10 flex h-8 w-8 items-center justify-center rounded-full bg-surface/70 text-text-2 ring-1 ring-line backdrop-blur-xl transition-colors duration-150 hover:text-text"
        >
          {mode === 'dark' ? <Sun size={15} /> : <Moon size={15} />}
        </button>
      </div>

      <Dock active={tab} onChange={setTab} />
    </div>
  )
}
