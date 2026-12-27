import { useState, type FormEvent, type ReactElement } from 'react'
import { isLocked, MAX_BATCH, remaining, useCollection, useModel, type Model } from '../../../entities/catalog'
import type { Company } from '../../../entities/company'
import { fetchAllItems, useItems, useSummary, type ListedItem } from '../../../entities/item'
import { ModelPhoto } from '../../../features/model-photo'
import { QrSheets, usePrint, type Label } from '../../../features/print-sheets'
import { Button, Failure, Field, Head, LinkTo, Loaded } from '../../../shared/ui/panel'
import { ItemTable } from '../../../widgets/item-table'
import { GRID_MAX, SituationCard, usesGrid } from './Situation'

export function ModelPage({ id, company, writable }: Readonly<{ id: string; company: Company; writable: boolean }>): ReactElement {
  return <Loaded query={useModel(id)}>{(m) => <ModelView model={m} company={company} writable={writable} />}</Loaded>
}

/** A primeira característica que varia de um item para outro (as do modelo são iguais em todos). */
const varying = (model: Model, items: ReadonlyArray<ListedItem>): string | null =>
  items.flatMap((i) => i.attributes).find((a) => !model.attributes.some((m) => m.name === a.name))?.name ?? null

function ModelView({ model, company, writable }: Readonly<{ model: Model; company: Company; writable: boolean }>): ReactElement {
  const collection = useCollection(model.collectionId)
  const summary = useSummary({ model: model.id })
  const items = useItems({ model: model.id }, usesGrid(model) ? GRID_MAX : 50)
  const loaded = items.data?.pages.flatMap((p) => p.value) ?? []
  const archived = collection.data?.archived === true
  return (
    <>
      <Head
        title={model.name}
        back={{ to: `/painel/grupos/${model.collectionId}`, label: collection.data?.name ?? 'Voltar' }}
        sub={
          <>
            <span className="p-mono">{model.code}</span>
            {model.origin !== null && <span>{model.origin}</span>}
            <span>{isLocked(model) ? 'Cadastro travado' : 'Cadastro pode mudar até o primeiro item'}</span>
          </>
        }
      >
        {writable && !isLocked(model) && (
          <LinkTo to={`/painel/modelos/${model.id}/editar`} className="p-btn">
            Editar
          </LinkTo>
        )}
        {isLocked(model) && <PrintQrs model={model} />}
        {writable && !archived && remaining(model) > 0 && (
          <LinkTo to={`/painel/modelos/${model.id}/gerar`} className="p-btn p-btn--main">
            Gerar itens
          </LinkTo>
        )}
      </Head>
      <div className="p-stack" style={{ gap: 24 }}>
        <Loaded query={summary}>{(s) => <SituationCard model={model} summary={s} items={loaded} />}</Loaded>
        <ModelPhoto model={model} writable={writable} />
        <Loaded query={items}>
          {() =>
            loaded.length === 0 ? (
              <p className="p-empty">Nenhum item gerado ainda.</p>
            ) : (
              <>
                <ItemTable items={loaded} steps={company.steps} byModel={{ attribute: varying(model, loaded) }} />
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

export function labelOfItem(i: ListedItem, model: Model): Label {
  const own = i.attributes.filter((a) => !model.attributes.some((m) => m.name === a.name))
  return { id: i.id, sku: i.sku, name: i.name, serial: i.serialNumber, edition: i.editionSize, details: [i.collection, ...own.map((a) => `${a.name} ${a.value}`)].filter((x) => x !== null) }
}

/** Acima de MAX_BATCH etiquetas, pede o intervalo: o navegador não aguenta imprimir milhares de uma vez. */
function PrintQrs({ model }: Readonly<{ model: Model }>): ReactElement {
  const { print, area } = usePrint()
  const [asking, setAsking] = useState(false)
  const [from, setFrom] = useState('1')
  const [to, setTo] = useState(String(MAX_BATCH))
  const [busy, setBusy] = useState(false)
  const [failure, setFailure] = useState<unknown>(null)

  const run = async (first: number, last: number): Promise<void> => {
    setBusy(true)
    setFailure(null)
    try {
      const all = await fetchAllItems({ model: model.id }, Number.MAX_SAFE_INTEGER)
      const chosen = all.filter((i) => i.serialNumber !== null && i.serialNumber >= first && i.serialNumber <= last).toSorted((a, b) => (a.serialNumber ?? 0) - (b.serialNumber ?? 0))
      print(<QrSheets labels={chosen.map((i) => labelOfItem(i, model))} />)
      setAsking(false)
    } catch (e) {
      setFailure(e)
    }
    setBusy(false)
  }
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    void run(Number(from), Number(to))
  }
  const last = Math.min(model.generatedCount, Number(from) + MAX_BATCH - 1)
  return (
    <>
      {asking ? (
        <form className="p-actions" onSubmit={submit}>
          <Field label="Do número" type="number" required min={1} max={model.generatedCount} value={from} onChange={setFrom} />
          <Field label={`Até (máx. ${last})`} type="number" required min={Number(from)} max={last} value={to} onChange={setTo} />
          <Button type="submit" disabled={busy}>
            Imprimir
          </Button>
        </form>
      ) : (
        <Button disabled={busy} onClick={() => (model.generatedCount > MAX_BATCH ? setAsking(true) : void run(1, MAX_BATCH))}>
          Imprimir QRs
        </Button>
      )}
      <Failure error={failure} />
      {area}
    </>
  )
}
