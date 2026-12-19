export default function Placeholder({ title, icon: Icon }) {
  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-3 bg-ink-950 p-8 text-center">
      {Icon && (
        <span className="mb-1 flex h-14 w-14 items-center justify-center rounded-[20px] bg-white/[0.04] text-ink-300 ring-1 ring-white/[0.06]">
          <Icon size={26} strokeWidth={1.5} />
        </span>
      )}
      <h2 className="text-[17px] font-semibold tracking-tight text-ink-100">{title}</h2>
      <p className="max-w-xs text-[12.5px] leading-relaxed text-ink-400">
        Essa funcionalidade será aplicada no futuro.
      </p>
    </main>
  )
}
