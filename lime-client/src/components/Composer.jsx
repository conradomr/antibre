import { useRef, useState } from 'react'
import { ArrowUp } from 'lucide-react'

export default function Composer({ disabled, onSend }) {
  const [text, setText] = useState('')
  const [sending, setSending] = useState(false)
  const areaRef = useRef(null)

  function resize() {
    const el = areaRef.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${Math.min(el.scrollHeight, 120)}px`
  }

  async function submit(e) {
    e?.preventDefault()
    const value = text.trim()
    if (!value || sending || disabled) return
    setSending(true)
    try {
      await onSend(value)
      setText('')
      if (areaRef.current) {
        areaRef.current.style.height = 'auto'
      }
    } finally {
      setSending(false)
    }
  }

  function onKeyDown(e) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      submit()
    }
  }

  return (
    <form onSubmit={submit} className="px-3 pb-3 pt-1">
      <div className="flex items-end gap-2 rounded-[20px] bg-surface-2 py-1 pl-4 pr-[5px] ring-1 ring-line transition-all duration-150 focus-within:ring-accent/30">
        <textarea
          ref={areaRef}
          value={text}
          rows={1}
          onChange={(e) => {
            setText(e.target.value)
            resize()
          }}
          onKeyDown={onKeyDown}
          placeholder={disabled ? 'WhatsApp desconectado' : 'Mensagem'}
          disabled={disabled}
          className="max-h-[120px] w-full resize-none bg-transparent py-[6px] text-[13.5px] leading-[1.4] text-text outline-none placeholder:text-text-2 disabled:opacity-50"
        />
        <button
          type="submit"
          disabled={disabled || sending || !text.trim()}
          className="mb-[3px] flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-accent text-white transition-all duration-150 hover:opacity-90 active:scale-95 disabled:opacity-30"
          aria-label="Enviar"
        >
          <ArrowUp size={15} strokeWidth={2.6} />
        </button>
      </div>
    </form>
  )
}
