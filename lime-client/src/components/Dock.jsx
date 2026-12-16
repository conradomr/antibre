import { Contact, LayoutDashboard, MapPin, Store, Wrench } from 'lucide-react'

export const TABS = [
  { id: 'crm', label: 'CRM', icon: Contact },
  { id: 'external', label: 'Atividades externas', icon: MapPin },
  { id: 'workshop', label: 'Oficina', icon: Wrench },
  { id: 'store', label: 'Loja', icon: Store },
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
]

export default function Dock({ active, onChange }) {
  return (
    <nav className="flex justify-center px-4 pb-3 pt-1" aria-label="Seções">
      <div className="flex items-end gap-1 rounded-[18px] border border-line bg-surface/80 p-1.5 shadow-[0_10px_35px_rgba(0,0,0,0.18)] backdrop-blur-2xl">
        {TABS.map(({ id, label, icon: Icon }) => {
          const isActive = id === active
          return (
            <button
              key={id}
              onClick={() => onChange(id)}
              title={label}
              aria-label={label}
              aria-current={isActive ? 'page' : undefined}
              className={`group relative flex h-12 w-12 items-center justify-center rounded-[13px] transition-all duration-200 ease-out active:scale-95 ${
                isActive
                  ? 'bg-accent text-white shadow-[0_4px_14px_rgba(55,76,134,0.45)]'
                  : 'text-text-2 hover:-translate-y-1 hover:scale-105 hover:bg-surface-2 hover:text-text'
              }`}
            >
              <Icon size={24} strokeWidth={isActive ? 2 : 1.7} />
              <span
                className={`absolute -bottom-[3px] left-1/2 h-[4px] w-[4px] -translate-x-1/2 rounded-full transition-all duration-200 ${
                  isActive ? 'bg-accent opacity-100' : 'opacity-0'
                }`}
              />
            </button>
          )
        })}
      </div>
    </nav>
  )
}
