import { useCallback, useEffect, useRef, useState } from 'react'
import { fetchChats, fetchMessages, fetchStatus, sendMessage } from '../api.js'
import Sidebar from '../components/Sidebar.jsx'
import ChatView from '../components/ChatView.jsx'
import { adminUrl } from '../components/LoginScreen.jsx'

// Tela exibida quando o usuário está logado mas o WhatsApp não está pareado.
function DisconnectedScreen() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-3 bg-app p-8 text-center">
      <h2 className="text-[15px] font-semibold tracking-tight text-text">WhatsApp desconectado</h2>
      <p className="max-w-xs text-[12.5px] leading-relaxed text-text-2">
        Pareie o celular pela página administrativa para voltar a usar o CRM.
      </p>
      <a
        href={adminUrl()}
        className="rounded-[10px] bg-accent px-4 py-2 text-[12.5px] font-semibold text-white transition-opacity hover:opacity-90"
      >
        Abrir administração
      </a>
    </main>
  )
}

function LoadingScreen() {
  return (
    <div className="flex flex-1 items-center justify-center bg-app">
      <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
    </div>
  )
}

export default function CrmPage() {
  // null = ainda não sabemos (evita piscar a desconexão antes da primeira resposta)
  const [status, setStatus] = useState(null)
  const [chats, setChats] = useState([])
  const [selected, setSelected] = useState(null)
  const [messages, setMessages] = useState([])
  const selectedRef = useRef(null)
  selectedRef.current = selected

  // status (conexão do WhatsApp)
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
    return <LoadingScreen />
  }

  if (!status.connected) {
    return <DisconnectedScreen />
  }

  return (
    <>
      <Sidebar chats={chats} selected={selected} onSelect={handleSelect} />
      <ChatView chat={selected} messages={messages} connected onSend={handleSend} />
    </>
  )
}
