import type { ReactElement } from 'react'
import type { Attribute } from '../../../entities/catalog'
import { CrossIcon } from '../../../shared/ui/icons'

type Props = Readonly<{ label: string; rows: ReadonlyArray<Attribute>; onChange: (rows: ReadonlyArray<Attribute>) => void; disabled?: boolean }>

export function AttributeRows({ label, rows, onChange, disabled = false }: Props): ReactElement {
  const set = (at: number, patch: Partial<Attribute>): void => onChange(rows.map((r, i) => (i === at ? { ...r, ...patch } : r)))
  return (
    <div className="p-stack" role="group" aria-label={label} style={{ gap: 8 }}>
      <span className="p-label">{label}</span>
      {rows.map((r, i) => (
        <div className="attr" key={i}>
          <input className="p-input" aria-label={`Característica ${i + 1}`} placeholder="Ex.: Tamanho" maxLength={40} value={r.name} disabled={disabled} onChange={(e) => set(i, { name: e.target.value })} />
          <input className="p-input" aria-label={`Valor ${i + 1}`} maxLength={100} value={r.value} disabled={disabled} onChange={(e) => set(i, { value: e.target.value })} />
          <button type="button" className="p-icon-btn" aria-label={`Remover característica ${i + 1}`} disabled={disabled} onClick={() => onChange(rows.filter((_, x) => x !== i))}>
            <CrossIcon size={18} strokeWidth={2} />
          </button>
        </div>
      ))}
      <button type="button" className="p-link" disabled={disabled} onClick={() => onChange([...rows, { name: '', value: '' }])}>
        Adicionar característica
      </button>
    </div>
  )
}
