import { useEffect, useState } from 'react'

const STEPS = [
  'Abra o WhatsApp no celular',
  'Toque em Dispositivos conectados',
  'Escaneie o código com a câmera',
]

export default function QRScreen({ hasQR }) {
  const [tick, setTick] = useState(0)
  const [broken, setBroken] = useState(false)

  useEffect(() => {
    const timer = setInterval(() => setTick((t) => t + 1), 3000)
    return () => clearInterval(timer)
  }, [])

  useEffect(() => {
    setBroken(false)
  }, [hasQR])

  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-8 bg-app p-8">
      <div className="flex flex-col items-center gap-1.5 text-center">
        <h2 className="text-[18px] font-semibold tracking-tight text-text">Conecte seu WhatsApp</h2>
        <p className="max-w-xs text-[12.5px] leading-relaxed text-text-2">
          Para receber e enviar mensagens, pareie este app com seu celular.
        </p>
      </div>

      <div className="flex h-60 w-60 items-center justify-center rounded-[24px] bg-white p-5 shadow-[0_24px_70px_rgba(0,0,0,0.22)] ring-1 ring-black/[0.06]">
        {hasQR && !broken ? (
          <img
            src={`/api/qr.png?t=${tick}`}
            alt="QR code do WhatsApp"
            className="h-full w-full object-contain"
            onError={() => setBroken(true)}
          />
        ) : (
          <p className="px-6 text-center text-[13px] text-zinc-500">Gerando QR code…</p>
        )}
      </div>

      <ol className="flex w-full max-w-[280px] flex-col gap-2">
        {STEPS.map((step, index) => (
          <li
            key={step}
            className="flex items-center gap-2.5 rounded-[10px] bg-surface-2/60 px-3 py-2 text-[12.5px] text-text-2 ring-1 ring-line"
          >
            <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-accent/10 text-[10.5px] font-semibold text-accent-text">
              {index + 1}
            </span>
            {step}
          </li>
        ))}
      </ol>

      <p className="text-[11px] text-text-2">O código expira e é renovado automaticamente</p>
    </main>
  )
}
