import type { ReactElement } from 'react'
import { serialText, type Model } from '../../../entities/catalog'
import { countSituations, SITUATIONS, situationOf, type ListedItem, type Summary } from '../../../entities/item'
import { LinkTo } from '../../../shared/ui/panel'

export const GRID_MAX = 100

/** Até 100 itens, cada número é um quadrado; acima disso, ou sem limite, uma barra com os totais. */
export const usesGrid = (m: Model): boolean => m.editionSize !== null && m.editionSize <= GRID_MAX

export function SituationCard({ model, summary, items }: Readonly<{ model: Model; summary: Summary; items: ReadonlyArray<ListedItem> }>): ReactElement {
  const counts = countSituations(summary)
  const todo = model.editionSize === null ? 0 : Math.max(0, model.editionSize - model.generatedCount)
  const grid = usesGrid(model)
  const legend = (
    <div className={`legend ${grid ? '' : 'bar-legend'}`}>
      {SITUATIONS.map((s) => (
        <span key={s.key}>
          <i className={`number--${s.key}`} />
          {s.label}: {counts[s.key]}
        </span>
      ))}
      {todo > 0 && (
        <span>
          <i className="number--todo" />A gerar: {todo}
        </span>
      )}
    </div>
  )
  return (
    <section className="p-card p-stack">
      <h2 className="p-h2">{model.editionSize === null ? `${model.generatedCount} itens gerados, sem limite` : `${model.generatedCount} de ${model.editionSize} itens gerados`}</h2>
      {grid ? (
        <>
          {legend}
          <Numbers model={model} items={items} />
        </>
      ) : (
        <>
          <div className="bar" aria-hidden="true">
            {(['done', 'moving', 'here', 'cancelled'] as const).map((k) => counts[k] > 0 && <i key={k} className={`number--${k}`} style={{ flexGrow: counts[k] }} />)}
            {todo > 0 && <i style={{ flexGrow: todo }} />}
          </div>
          {legend}
        </>
      )}
    </section>
  )
}

function Numbers({ model, items }: Readonly<{ model: Model; items: ReadonlyArray<ListedItem> }>): ReactElement {
  const bySerial = new Map(items.map((i) => [i.serialNumber, i]))
  return (
    <div className="numbers">
      {Array.from({ length: model.editionSize ?? 0 }, (_, n) => n + 1).map((n) => {
        const item = bySerial.get(n)
        if (item === undefined) {
          return (
            <span key={n} className="number number--todo">
              {serialText(n)}
            </span>
          )
        }
        const s = situationOf(item.currentStatus)
        return (
          <LinkTo key={n} to={`/painel/itens/${item.id}`} className={`number number--${s}`} label={`${n}: ${SITUATIONS.find((x) => x.key === s)?.label ?? ''}`}>
            {serialText(n)}
          </LinkTo>
        )
      })}
    </div>
  )
}
