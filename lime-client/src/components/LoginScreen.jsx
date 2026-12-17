import { useState } from 'react'
import { Citrus } from 'lucide-react'
import { login } from '../api.js'

// Endereço da página administrativa: em produção o próprio servidor serve o
// cliente na mesma porta; no dev o Vite roda na 5173 e o server na 8787.
export function adminUrl() {
  const { protocol, hostname, port } = window.location
  return port === '8787' ? '/admin' : `${protocol}//${hostname}:8787/admin`
}

export default function LoginScreen({ needsSetup, onLoggedIn }) {
  const [user, setUser] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async (event) => {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      const me = await login(user, password)
      onLoggedIn(me)
    } catch (err) {
      setError(err.message || 'Não foi possível entrar')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="flex flex-1 items-center justify-center bg-app p-8">
      <form onSubmit={submit} className="flex w-full max-w-[320px] flex-col gap-4">
        <div className="flex flex-col items-center gap-2 pb-2 text-center">
          <span className="flex h-11 w-11 items-center justify-center rounded-2xl bg-accent-soft text-accent-text">
            <Citrus size={22} />
          </span>
          <h1 className="text-[18px] font-semibold tracking-tight text-text">Entrar no Lime</h1>
          <p className="text-[12.5px] leading-relaxed text-text-2">
            {needsSetup
              ? 'Nenhum usuário cadastrado ainda. Crie o primeiro usuário na página administrativa.'
              : 'Use o usuário e a senha cadastrados no servidor.'}
          </p>
        </div>

        <label className="flex flex-col gap-1.5 text-[11.5px] font-medium text-text-2">
          Usuário
          <input
            value={user}
            onChange={(event) => setUser(event.target.value)}
            autoComplete="username"
            autoFocus
            required
            className="rounded-[10px] bg-surface-2 px-3 py-2.5 text-[13px] text-text ring-1 ring-line outline-none transition-shadow focus:ring-accent/60"
          />
        </label>

        <label className="flex flex-col gap-1.5 text-[11.5px] font-medium text-text-2">
          Senha
          <input
            type="password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            autoComplete="current-password"
            required
            className="rounded-[10px] bg-surface-2 px-3 py-2.5 text-[13px] text-text ring-1 ring-line outline-none transition-shadow focus:ring-accent/60"
          />
        </label>

        {error && <p className="text-[12px] text-red-400">{error}</p>}

        <button
          type="submit"
          disabled={busy || needsSetup}
          className="rounded-[10px] bg-accent px-4 py-2.5 text-[13px] font-semibold text-white transition-opacity hover:opacity-90 disabled:opacity-50"
        >
          {busy ? 'Entrando…' : 'Entrar'}
        </button>

        <p className="pt-1 text-center text-[11px] leading-relaxed text-text-2">
          Pareamento do WhatsApp e usuários ficam na{' '}
          <a href={adminUrl()} className="text-accent-text underline-offset-2 hover:underline">
            página administrativa
          </a>
        </p>
      </form>
    </main>
  )
}
