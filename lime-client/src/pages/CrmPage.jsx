import { useCallback, useEffect, useRef, useState } from 'react'
import { fetchChats, fetchMessages, fetchStatus, sendMessage } from '../api.js'
import Sidebar from '../components/Sidebar.jsx'
import ChatView from '../components/ChatView.jsx'
import QRScreen from '../components/QRScreen.jsx'

export default function CrmPage() {
  // null = ainda não sabemos (evita piscar o QR antes da primeira resposta)
  const [status, setStatus] = useState(null)
  const [chats, setChats] = useState([])
  const [selected, setSelected] = useState(null)
  const [messages, setMessages] = useState([])
  const selectedRef = useRef(null)
  selectedRef.current = selected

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
      <div className="flex flex-1 items-center justify-center bg-app">
        <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
      </div>
    )
  }

  if (!status.connected) {
    return <QRScreen hasQR={Boolean(status.qr)} />
  }

  return (
    <>
      <Sidebar chats={chats} selected={selected} onSelect={handleSelect} />
      <ChatView chat={selected} messages={messages} connected onSend={handleSend} />
    </>
  )
}
