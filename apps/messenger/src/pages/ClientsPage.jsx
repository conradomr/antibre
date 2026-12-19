import { useCallback, useEffect, useRef, useState } from 'react'
import {
  CalendarDays,
  ChevronLeft,
  ChevronRight,
  Contact,
  FileText,
  Mail,
  MapPin,
  MessageSquare,
  Package,
  Phone,
  Receipt,
  Search,
  Users,
  Wallet,
  Wrench,
} from 'lucide-react'
import Avatar from '../components/Avatar.jsx'
import { fetchClientProfile, fetchClients } from '../api.js'
import { fmtDate, fmtMoney, fmtPhone } from '../lib/format.js'

const PAGE_SIZE = 50

// status vindos do Field Control (em inglês)
const STATUS_LABEL = {
  Done: 'Concluída',
  Canceled: 'Cancelada',
  'In progress': 'Em andamento',
  'On route': 'Em deslocamento',
  Reported: 'Reportada',
  Scheduled: 'Agendada',
}

const STATUS_DOT = {
  Done: 'bg-emerald-500',
  Canceled: 'bg-red-400',
  'In progress': 'bg-amber-400',
  'On route': 'bg-sky-400',
  Reported: 'bg-violet-400',
  Scheduled: 'bg-text-2',
}

// "51999982791, 51988887777" -> "(51) 99998-2791 · (51) 98888-7777"
function fmtPhoneList(raw) {
  return String(raw || '')
    .split(/[,;/]+/)
    .map((part) => fmtPhone(part.trim()))
    .filter(Boolean)
    .join(' · ')
}

function InfoRow({ icon: Icon, label, value }) {
  if (!value) return null
  return (
    <div className="flex items-start gap-2.5">
      <Icon size={14} className="mt-[3px] shrink-0 text-text-2" />
      <div className="min-w-0">
        <p className="text-[10.5px] font-medium uppercase tracking-wide text-text-2">{label}</p>
        <p className="break-words text-[12.5px] text-text">{value}</p>
      </div>
    </div>
  )
}

function Stat({ label, value, hint }) {
  return (
    <div className="rounded-[10px] bg-surface-2/60 px-3 py-2.5 ring-1 ring-line">
      <p className="text-[10.5px] font-medium uppercase tracking-wide text-text-2">{label}</p>
      <p className="mt-0.5 truncate text-[13px] font-semibold text-text">{value}</p>
      {hint && <p className="text-[11px] text-text-2">{hint}</p>}
    </div>
  )
}

function Section({ icon: Icon, title, count, children }) {
  return (
    <section>
      <h3 className="mb-2 flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wide text-text-2">
        <Icon size={12} /> {title}
        {count != null && <span className="font-normal normal-case">· {count}</span>}
      </h3>
      {children}
    </section>
  )
}

// só mostra o CEP separado se ele ainda não estiver no endereço
function cepSuffix(address, cep) {
  const digits = String(cep || '').replace(/\D/g, '')
  if (!digits) return ''
  if (String(address || '').replace(/\D/g, '').includes(digits)) return ''
  return digits.length === 8 ? `${digits.slice(0, 5)}-${digits.slice(5)}` : cep
}

export default function ClientsPage() {
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(0)
  const [list, setList] = useState(null) // { clients, total }
  const [selected, setSelected] = useState(null)
  const [profile, setProfile] = useState(null)
  const selectedRef = useRef(null)
  selectedRef.current = selected

  // lista: busca + página (no servidor)
  useEffect(() => {
    let stop = false
    const timer = setTimeout(async () => {
      try {
        const data = await fetchClients({
          query: query.trim(),
          limit: PAGE_SIZE,
          offset: page * PAGE_SIZE,
        })
        if (!stop) setList(data)
      } catch {
        /* mantém a última lista */
      }
    }, 250)
    return () => {
      stop = true
      clearTimeout(timer)
    }
  }, [query, page])

  const select = useCallback(async (client) => {
    setSelected(client)
    setProfile(null)
    try {
      const data = await fetchClientProfile(client.id)
      if (selectedRef.current?.id === client.id) setProfile(data)
    } catch {
      /* mantém o carregamento */
    }
  }, [])

  const total = list?.total ?? 0
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE))
  const client = profile?.client
  const title = client?.name ?? selected?.name ?? ''
  const place = [client?.city ?? selected?.city, client?.state ?? selected?.state]
    .filter(Boolean)
    .join(' · ')

  return (
    <>
      <aside className="flex h-full w-[310px] shrink-0 flex-col border-r border-line bg-surface">
        <div className="space-y-1.5 px-3 pb-2 pt-3">
          <label className="flex h-[30px] items-center gap-2 rounded-[8px] bg-surface-2 px-2.5 ring-1 ring-line transition-all duration-150 focus-within:ring-accent/40">
            <Search size={13} className="text-text-2" strokeWidth={2} />
            <input
              value={query}
              onChange={(event) => {
                setQuery(event.target.value)
                setPage(0)
              }}
              placeholder="Buscar por nome, telefone, e-mail…"
              className="w-full bg-transparent text-[12.5px] text-text outline-none placeholder:text-text-2"
            />
          </label>
        </div>

        <div className="flex-1 space-y-[2px] overflow-y-auto px-2 py-1">
          {list === null && (
            <div className="flex justify-center py-10">
              <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
            </div>
          )}
          {list?.clients.length === 0 && (
            <div className="flex flex-col items-center gap-2 px-3 py-10 text-center">
              <span className="flex h-10 w-10 items-center justify-center rounded-full bg-surface-2 text-text-2">
                <Users size={15} />
              </span>
              <p className="text-[12px] text-text-2">Nenhum cliente encontrado</p>
            </div>
          )}
          {list?.clients.map((item) => {
            const active = selected?.id === item.id
            return (
              <button
                key={item.id}
                onClick={() => select(item)}
                className={`flex w-full items-center gap-2.5 rounded-[10px] px-2.5 py-2 text-left transition-colors duration-150 ${
                  active ? 'bg-surface-2' : 'hover:bg-surface-2/60'
                }`}
              >
                <Avatar name={item.name} size={38} />
                <div className="min-w-0 flex-1">
                  <span className="block truncate text-[13px] font-medium text-text">{item.name}</span>
                  <p className="truncate text-[12px] leading-snug text-text-2">
                    {[fmtPhone(item.phone), item.city].filter(Boolean).join(' · ')}
                  </p>
                </div>
              </button>
            )
          })}
        </div>

        <div className="flex items-center justify-between border-t border-line px-3 py-2">
          <span className="text-[11px] text-text-2">
            {list === null ? 'Carregando…' : `${total.toLocaleString('pt-BR')} ${total === 1 ? 'cliente' : 'clientes'}`}
          </span>
          <div className="flex items-center gap-1">
            <button
              onClick={() => setPage((current) => Math.max(0, current - 1))}
              disabled={page === 0}
              aria-label="Página anterior"
              className="flex h-6 w-6 items-center justify-center rounded-[6px] text-text-2 ring-1 ring-line transition-colors hover:bg-surface-2 hover:text-text disabled:opacity-40 disabled:hover:bg-transparent"
            >
              <ChevronLeft size={13} />
            </button>
            <span className="min-w-[56px] text-center text-[11px] text-text-2">
              {page + 1} / {pages.toLocaleString('pt-BR')}
            </span>
            <button
              onClick={() => setPage((current) => current + 1)}
              disabled={page + 1 >= pages}
              aria-label="Próxima página"
              className="flex h-6 w-6 items-center justify-center rounded-[6px] text-text-2 ring-1 ring-line transition-colors hover:bg-surface-2 hover:text-text disabled:opacity-40 disabled:hover:bg-transparent"
            >
              <ChevronRight size={13} />
            </button>
          </div>
        </div>
      </aside>

      <main className="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto bg-app">
        {!selected ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-2 p-8 text-center">
            <span className="flex h-11 w-11 items-center justify-center rounded-full bg-surface-2 text-text-2">
              <Users size={18} />
            </span>
            <p className="text-[13px] text-text-2">Selecione um cliente para ver a ficha</p>
          </div>
        ) : (
          <div className="mx-auto w-full max-w-3xl p-6">
            <header className="flex items-start gap-4">
              <Avatar name={title} size={56} />
              <div className="min-w-0 flex-1">
                <h2 className="truncate text-[17px] font-semibold tracking-tight text-text">{title}</h2>
                <p className="text-[12.5px] text-text-2">{place || 'Sem endereço'}</p>
              </div>
              {client?.mergedRecords > 1 && (
                <span className="shrink-0 rounded-full bg-accent-soft px-2.5 py-1 text-[10.5px] font-medium text-accent-text">
                  {client.mergedRecords} cadastros unificados
                </span>
              )}
            </header>

            {!profile ? (
              <div className="flex justify-center py-16">
                <span className="h-3 w-3 animate-pulse rounded-full bg-accent" />
              </div>
            ) : (
              <div className="mt-5 space-y-5">
                <section className="grid grid-cols-2 gap-x-5 gap-y-3 rounded-[12px] bg-surface p-4 ring-1 ring-line">
                  <InfoRow icon={Phone} label="Telefone" value={fmtPhone(client.phone)} />
                  <InfoRow icon={Phone} label="Outros telefones" value={fmtPhoneList(client.phonesAlt)} />
                  <InfoRow icon={Mail} label="E-mail" value={client.email} />
                  <InfoRow icon={Mail} label="Outros e-mails" value={client.emailsAlt} />
                  <InfoRow icon={FileText} label="CPF/CNPJ" value={client.cpf} />
                  <InfoRow
                    icon={MapPin}
                    label="Endereço"
                    value={[
                      client.address || [client.neighborhood, place].filter(Boolean).join(', '),
                      cepSuffix(client.address, client.cep),
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  />
                  <InfoRow icon={CalendarDays} label="Primeiro serviço" value={fmtDate(client.firstService)} />
                  <InfoRow icon={FileText} label="Origem" value={client.origin} />
                </section>

                <section className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                  <Stat label="Serviços" value={client.totalServices} />
                  <Stat label="Último serviço" value={fmtDate(client.lastService) || '—'} />
                  <Stat
                    label="Orçamentos"
                    value={client.budgetsCount}
                    hint={client.budgetsValue ? fmtMoney(client.budgetsValue) : null}
                  />
                  <Stat
                    label="Aprovados"
                    value={client.budgetsApproved}
                    hint={client.budgetsApprovedValue ? fmtMoney(client.budgetsApprovedValue) : null}
                  />
                </section>

                {client.notes && (
                  <section className="rounded-[12px] bg-surface p-4 ring-1 ring-line">
                    <h3 className="mb-1 text-[11px] font-semibold uppercase tracking-wide text-text-2">Notas</h3>
                    <p className="whitespace-pre-wrap text-[12.5px] leading-relaxed text-text">{client.notes}</p>
                  </section>
                )}

                <Section icon={Receipt} title="Orçamentos" count={profile.budgets.length}>
                  {profile.budgets.length === 0 ? (
                    <p className="rounded-[10px] bg-surface px-3 py-4 text-center text-[12px] text-text-2 ring-1 ring-line">
                      Nenhum orçamento registrado
                    </p>
                  ) : (
                    <ul className="space-y-1.5">
                      {profile.budgets.map((item) => (
                        <li key={item.id} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <div className="flex items-baseline justify-between gap-3">
                            <span className="truncate text-[12.5px] font-medium text-text">
                              {item.name || `Orçamento ${item.id}`}
                              {item.osNumber && <span className="font-normal text-text-2"> · OS {item.osNumber}</span>}
                            </span>
                            <span className="shrink-0 text-[12.5px] font-semibold text-text">{fmtMoney(item.value)}</span>
                          </div>
                          <p className="mt-0.5 text-[11.5px] text-text-2">
                            {[item.status, item.items > 0 ? `${item.items} itens` : '', item.createdAt && `criado ${fmtDate(item.createdAt)}`, item.approvedAt && `aprovado ${fmtDate(item.approvedAt)}`]
                              .filter(Boolean)
                              .join(' · ')}
                          </p>
                        </li>
                      ))}
                    </ul>
                  )}
                </Section>

                <Section icon={Wrench} title="Ordens de serviço" count={profile.orders.length}>
                  {profile.orders.length === 0 ? (
                    <p className="rounded-[10px] bg-surface px-3 py-4 text-center text-[12px] text-text-2 ring-1 ring-line">
                      Nenhuma OS registrada para este cliente
                    </p>
                  ) : (
                    <ul className="space-y-1.5">
                      {profile.orders.map((order) => (
                        <li key={order.id} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <div className="flex items-baseline justify-between gap-3">
                            <span className="truncate text-[12.5px] font-medium text-text">
                              OS {order.id}
                              {order.type && <span className="font-normal text-text-2"> · {order.type}</span>}
                            </span>
                            <span className="flex shrink-0 items-center gap-1.5 text-[11px] text-text-2">
                              <span className={`h-1.5 w-1.5 rounded-full ${STATUS_DOT[order.status] || 'bg-text-2'}`} />
                              {STATUS_LABEL[order.status] || order.status || 'Sem status'}
                            </span>
                          </div>
                          <p className="mt-0.5 flex flex-wrap items-center gap-1 text-[11.5px] text-text-2">
                            <CalendarDays size={11} />
                            {[fmtDate(order.firstActivity), fmtDate(order.lastActivity)].filter(Boolean).join(' → ') || 'Sem data'}
                            <span>· {order.activities} atividades</span>
                            {order.conclusion && <span>· concluída em {fmtDate(order.conclusion)}</span>}
                            {order.budgets > 0 && (
                              <span className="flex items-center gap-0.5">
                                · <Wallet size={10} /> {order.budgets}
                              </span>
                            )}
                          </p>
                        </li>
                      ))}
                    </ul>
                  )}
                </Section>

                {profile.activities.length > 0 && (
                  <Section
                    icon={CalendarDays}
                    title="Atividades"
                    count={profile.activityTotal > profile.activities.length ? `últimas ${profile.activities.length} de ${profile.activityTotal}` : profile.activities.length}
                  >
                    <ul className="space-y-1.5">
                      {profile.activities.map((activity) => (
                        <li key={activity.id} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <div className="flex items-baseline justify-between gap-3">
                            <span className="truncate text-[12.5px] font-medium text-text">
                              {activity.task || activity.status || 'Atividade'}
                            </span>
                            <span className="shrink-0 text-[11px] text-text-2">
                              {fmtDate(activity.date)}
                              {activity.time && ` ${activity.time.slice(0, 5)}`}
                            </span>
                          </div>
                          {activity.description && (
                            <p className="mt-0.5 line-clamp-2 text-[11.5px] leading-snug text-text-2">{activity.description}</p>
                          )}
                          <p className="mt-0.5 text-[11px] text-text-2">
                            {[`OS ${activity.os}`, activity.employee, activity.minutes > 0 && `${Math.round(activity.minutes)} min`, activity.rating > 0 && `★ ${activity.rating}`]
                              .filter(Boolean)
                              .join(' · ')}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </Section>
                )}

                {profile.equipment.length > 0 && (
                  <Section icon={Package} title="Equipamentos" count={profile.equipment.length}>
                    <ul className="space-y-1.5">
                      {profile.equipment.map((item, index) => (
                        <li key={index} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <p className="text-[12.5px] font-medium text-text">
                            {[item.type, [item.brand, item.model].filter(Boolean).join(' ')].filter(Boolean).join(' · ') || 'Equipamento'}
                          </p>
                          <p className="mt-0.5 text-[11.5px] text-text-2">
                            {[item.serial && `Série ${item.serial}`, item.os && `OS ${item.os}`, item.notes].filter(Boolean).join(' · ')}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </Section>
                )}

                {profile.contacts.length > 0 && (
                  <Section icon={Contact} title="Contatos" count={profile.contacts.length}>
                    <ul className="space-y-1.5">
                      {profile.contacts.map((item, index) => (
                        <li key={index} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <p className="text-[12.5px] font-medium text-text">
                            {item.name || 'Contato'}
                            {item.kind && <span className="font-normal text-text-2"> · {item.kind}</span>}
                          </p>
                          <p className="mt-0.5 text-[11.5px] text-text-2">
                            {[fmtPhone(item.phone), item.email, item.os && `OS ${item.os}`].filter(Boolean).join(' · ')}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </Section>
                )}

                {profile.comments.length > 0 && (
                  <Section icon={MessageSquare} title="Comentários" count={profile.comments.length}>
                    <ul className="space-y-1.5">
                      {profile.comments.map((item, index) => (
                        <li key={index} className="rounded-[10px] bg-surface px-3 py-2.5 ring-1 ring-line">
                          <p className="whitespace-pre-wrap text-[12px] leading-relaxed text-text">{item.comment}</p>
                          <p className="mt-1 text-[11px] text-text-2">
                            {[item.author, item.role, fmtDate(item.date), item.os && `OS ${item.os}`].filter(Boolean).join(' · ')}
                          </p>
                        </li>
                      ))}
                    </ul>
                  </Section>
                )}
              </div>
            )}
          </div>
        )}
      </main>
    </>
  )
}
