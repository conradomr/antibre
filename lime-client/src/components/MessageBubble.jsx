import { Check } from 'lucide-react'
import { fmtMessageTime } from '../lib/format.js'

export default function MessageBubble({ message, first, last }) {
  const mine = message.fromMe

  const corners = mine
    ? `${first ? 'rounded-tr-[17px]' : 'rounded-tr-[5px]'} ${last ? 'rounded-br-[5px]' : 'rounded-br-[17px]'}`
    : `${first ? 'rounded-tl-[17px]' : 'rounded-tl-[5px]'} ${last ? 'rounded-bl-[5px]' : 'rounded-bl-[17px]'}`

  return (
    <div
      className={`flex ${mine ? 'justify-end' : 'justify-start'} ${first ? 'mt-2' : 'mt-[2px]'} animate-[bubble-in_120ms_ease-out]`}
    >
      <div
        className={`max-w-[65%] rounded-[17px] px-3.5 py-[7px] text-[14px] leading-[1.4] ${corners} ${
          mine ? 'bg-accent text-white' : 'bg-bubble-in text-text'
        }`}
      >
        {!mine && first && message.senderName ? (
          <p className="mb-0.5 text-[10.5px] font-semibold text-accent-text">{message.senderName}</p>
        ) : null}
        <p className="whitespace-pre-wrap break-words">{message.text}</p>
        <div
          className={`mt-0.5 flex items-center justify-end gap-1 text-[10px] ${
            mine ? 'text-white/60' : 'text-text-2'
          }`}
        >
          {fmtMessageTime(message.ts)}
          {mine && <Check size={11} strokeWidth={2.5} className="opacity-70" />}
        </div>
      </div>
    </div>
  )
}
