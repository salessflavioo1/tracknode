import type { ReactElement, ReactNode } from 'react'
import { stageLabel, type Step } from '../../../entities/company'
import { numberText, type ListedItem } from '../../../entities/item'
import { formatWhen } from '../../../shared/lib/when'
import { Badge, LinkTo } from '../../../shared/ui/panel'

/** Se o último registro já está na blockchain. Não é o selo: ele exige conferir a prova, e isso só o detalhe faz. */
export const ProofState = ({ registered }: Readonly<{ registered: boolean }>): ReactElement =>
  registered ? <Badge tone="none">Registrada</Badge> : <Badge tone="pending">Pendente</Badge>

export type Selection = Readonly<{ has: (id: string) => boolean; toggle: (i: ListedItem) => void; all: boolean; toggleAll: () => void; busy: boolean }>

type Props = Readonly<{
  items: ReadonlyArray<ListedItem>
  steps: ReadonlyArray<Step>
  /** Na tela de um modelo, a primeira coluna é o número e não há coluna de modelo. */
  byModel?: Readonly<{ attribute: string | null }>
  selection?: Selection
}>

export function ItemTable({ items, steps, byModel, selection }: Props): ReactElement {
  const attribute = byModel?.attribute ?? null
  const first = (i: ListedItem): ReactNode => (byModel === undefined ? i.sku : (numberText(i) ?? i.sku))
  return (
    <div className="p-table-wrap">
      <table className="p-table">
        <thead>
          <tr>
            {selection !== undefined && (
              <th className="p-cell-check">
                <input type="checkbox" aria-label="Marcar todos os itens do filtro" checked={selection.all} disabled={selection.busy} onChange={selection.toggleAll} />
              </th>
            )}
            <th>{byModel === undefined ? 'Código' : 'Número'}</th>
            {byModel === undefined && <th>Modelo</th>}
            {byModel === undefined && <th className="p-hide-sm">Número</th>}
            {attribute !== null && <th>{attribute}</th>}
            <th>Etapa</th>
            <th className="p-hide-sm">Último registro</th>
            <th className="p-hide-sm">Prova</th>
            <th className="p-cell-go p-hide-sm" aria-label="Abrir" />
          </tr>
        </thead>
        <tbody>
          {items.map((i) => (
            <tr key={i.id}>
              {selection !== undefined && (
                <td className="p-cell-check">
                  <input type="checkbox" aria-label={`Marcar ${i.sku}`} checked={selection.has(i.id)} onChange={() => selection.toggle(i)} />
                </td>
              )}
              <td>
                <LinkTo to={`/painel/itens/${i.id}`} className="p-row-link">
                  {first(i)}
                </LinkTo>
              </td>
              {byModel === undefined && <td>{i.name}</td>}
              {byModel === undefined && <td className="p-hide-sm">{numberText(i) ?? '–'}</td>}
              {attribute !== null && <td>{i.attributes.find((a) => a.name === attribute)?.value ?? '–'}</td>}
              <td>{i.lastEvent === null ? '–' : stageLabel(steps, i.lastEvent.status)}</td>
              <td className="p-hide-sm">{i.lastEvent === null ? '–' : [formatWhen(i.lastEvent.timestamp), i.lastEvent.location].filter((x) => x !== null).join(', ')}</td>
              <td className="p-hide-sm">{i.lastEvent !== null && <ProofState registered={i.lastEvent.onChainTxHash !== null} />}</td>
              <td className="p-cell-go p-hide-sm" aria-hidden="true">
                ›
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
