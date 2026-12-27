import { useDeferredValue, useState, type ReactElement } from 'react'
import { useCollections } from '../../../entities/catalog'
import { statusFilters, type Company } from '../../../entities/company'
import { fetchAllItems, useItems, useSummary } from '../../../entities/item'
import { RegisterStage } from '../../../features/register-stage'
import { Button, Failure, Head, Loaded } from '../../../shared/ui/panel'
import { ItemTable } from '../../../widgets/item-table'
import { allPicked, MAX_PICKED, toggle, type Picked } from '../model/selection'
import './items.css'

export function ItemsPage({ company, writable }: Readonly<{ company: Company; writable: boolean }>): ReactElement {
  const [text, setText] = useState('')
  const [collection, setCollection] = useState('')
  const [status, setStatus] = useState('')
  const [picked, setPicked] = useState<Picked>(new Map())
  const [registering, setRegistering] = useState(false)
  const [marking, setMarking] = useState(false)
  const [failure, setFailure] = useState<unknown>(null)

  const filter = { q: useDeferredValue(text.trim()), collection, status }
  const collections = useCollections()
  const items = useItems(filter, 50)
  const summary = useSummary(filter)
  const shown = items.data?.pages.flatMap((p) => p.value) ?? []
  const total = summary.data?.total ?? 0

  if (registering) {
    return (
      <RegisterStage
        items={[...picked].map(([id, sku]) => ({ id, sku }))}
        steps={company.steps}
        backLabel={company.itemLabelPlural}
        onBack={() => {
          setRegistering(false)
          setPicked(new Map())
        }}
      />
    )
  }

  const all = allPicked(picked, shown, total)
  const toggleAll = async (): Promise<void> => {
    if (all) {
      setPicked(new Map())
      return
    }
    setMarking(true)
    setFailure(null)
    try {
      const found = await fetchAllItems(filter, MAX_PICKED)
      setPicked(new Map(found.map((i) => [i.id, i.sku])))
    } catch (e) {
      setFailure(e)
    }
    setMarking(false)
  }
  return (
    <>
      <Head title={company.itemLabelPlural} />
      <div className="filters" role="search">
        <input className="p-input" type="search" aria-label="Buscar" placeholder="Buscar por código, número ou modelo" maxLength={100} value={text} onChange={(e) => setText(e.target.value)} />
        <select className="p-input" aria-label={company.collectionLabel} value={collection} onChange={(e) => setCollection(e.target.value)}>
          <option value="">{company.collectionLabelPlural}: tudo</option>
          {collections.data?.map((c) => (
            <option key={c.id} value={c.name}>
              {c.name}
            </option>
          ))}
        </select>
        <select className="p-input" aria-label="Etapa" value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">Todas as etapas</option>
          {statusFilters(company.steps).map((s) => (
            <option key={s.status} value={s.status}>
              {s.label}
            </option>
          ))}
        </select>
      </div>
      <div className="p-stack">
        <Failure error={failure} />
        {picked.size > 0 && (
          <div className="picked" role="status">
            {picked.size === 1 ? '1 selecionado' : `${picked.size} selecionados`}
            <div className="p-actions">
              <button type="button" className="p-link" onClick={() => setPicked(new Map())}>
                Limpar seleção
              </button>
              <Button main onClick={() => setRegistering(true)}>
                Registrar etapa
              </Button>
            </div>
          </div>
        )}
        <Loaded query={items}>
          {() =>
            shown.length === 0 ? (
              <p className="p-empty">{text === '' && collection === '' && status === '' ? 'Nada gerado ainda. Os itens nascem dentro de um modelo.' : 'Nada encontrado com esse filtro.'}</p>
            ) : (
              <>
                <ItemTable
                  items={shown}
                  steps={company.steps}
                  {...(writable && {
                    selection: { has: (id: string) => picked.has(id), toggle: (i) => setPicked((p) => toggle(p, i)), all: all || marking, toggleAll: () => void toggleAll(), busy: marking || summary.data === undefined },
                  })}
                />
                {writable && total > 0 && (
                  <p className="p-note">
                    {total > MAX_PICKED ? `A primeira caixa marca os ${MAX_PICKED} itens mais recentes do filtro, de ${total}.` : `A primeira caixa marca todos os ${total} itens do filtro, não só os que aparecem na tela.`}
                  </p>
                )}
                {items.hasNextPage && (
                  <div className="p-actions" style={{ justifyContent: 'center' }}>
                    <Button onClick={() => void items.fetchNextPage()} disabled={items.isFetchingNextPage}>
                      Carregar mais
                    </Button>
                  </div>
                )}
              </>
            )
          }
        </Loaded>
      </div>
    </>
  )
}
