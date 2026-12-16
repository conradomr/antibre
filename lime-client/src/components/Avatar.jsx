import { useState } from 'react'
import { avatarUrl } from '../api.js'
import { initials } from '../lib/format.js'

export default function Avatar({ chat, name, size = 40 }) {
  const [broken, setBroken] = useState(false)
  const title = name || chat
  const style = { width: size, height: size, fontSize: Math.max(11, size * 0.32) }

  if (chat && !broken) {
    return (
      <img
        src={avatarUrl(chat)}
        alt={title}
        style={style}
        className="shrink-0 rounded-full object-cover ring-1 ring-black/30"
        onError={() => setBroken(true)}
      />
    )
  }

  return (
    <div
      style={style}
      className="flex shrink-0 items-center justify-center rounded-full bg-ink-600 font-semibold text-ink-200 ring-1 ring-black/30"
      aria-hidden="true"
    >
      {initials(title)}
    </div>
  )
}
