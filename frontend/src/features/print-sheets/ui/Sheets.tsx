import type { ReactElement, ReactNode } from 'react'
import { publicUrl } from '../../../entities/item'
import { inSheets, qrPath, sheetTitle, type Label } from '../model/sheets'

function Sheets({ labels, note, cell }: Readonly<{ labels: ReadonlyArray<Label>; note: string; cell: (l: Label) => ReactNode }>): ReactElement {
  return (
    <>
      {inSheets(labels).map((page) => (
        <section className="sheet" key={page[0]?.id}>
          <header className="sheet__head">
            <strong>{sheetTitle(page)}</strong>
            {note}
          </header>
          <div className="sheet__grid">
            {page.map((l) => (
              <div className="sheet__cell" key={l.id}>
                {cell(l)}
              </div>
            ))}
          </div>
        </section>
      ))}
    </>
  )
}

const Number = ({ label }: Readonly<{ label: Label }>): ReactElement | null =>
  label.serial === null ? null : (
    <span>
      {label.serial}
      {label.edition !== null && <small> / {label.edition}</small>}
    </span>
  )

function Qr({ id }: Readonly<{ id: string }>): ReactElement {
  const { size, path } = qrPath(publicUrl(window.location.origin, id))
  return (
    <svg viewBox={`0 0 ${size} ${size}`} shapeRendering="crispEdges" aria-hidden="true">
      <path d={path} fill="#000" />
    </svg>
  )
}

export const QrSheets = ({ labels }: Readonly<{ labels: ReadonlyArray<Label> }>): ReactElement => (
  <Sheets
    labels={labels}
    note="Folha de QRs. Coloque em local visível do item."
    cell={(l) => (
      <div className="tag">
        <Qr id={l.id} />
        <div>
          <div className="tag__number">
            <Number label={l} />
          </div>
          <strong>{l.name}</strong>
          {l.details.map((d) => (
            <div key={d}>{d}</div>
          ))}
          <span className="p-mono">{l.sku}</span>
        </div>
      </div>
    )}
  />
)

export const CodeSheets = ({ labels, codes }: Readonly<{ labels: ReadonlyArray<Label>; codes: ReadonlyMap<string, string> }>): ReactElement => (
  <Sheets
    labels={labels}
    note="Códigos secretos. Um cartão coberto por item, nunca ao lado do QR."
    cell={(l) => (
      <div className="code">
        <div className="code__head">
          <strong>{l.name}</strong>
          <span>{l.serial === null ? l.sku : <Number label={l} />}</span>
        </div>
        <div className="code__value">{codes.get(l.id)}</div>
        Use este código no aplicativo TrackNode para registrar o item no seu nome. Não mostre a ninguém antes disso.
      </div>
    )}
  />
)
