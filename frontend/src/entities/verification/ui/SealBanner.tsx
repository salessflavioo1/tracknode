import type { ReactElement } from 'react'
import { formatDateTimeUtc } from '../../../shared/lib/format'
import { CheckIcon, ClockIcon, SearchOffIcon, WarningIcon } from '../../../shared/ui/icons'
import { SEAL_COPY } from '../model/labels'
import type { Seal } from '../model/types'
import './SealBanner.css'

const ICON: Readonly<Record<Seal, (p: { size: number }) => ReactElement>> = {
  INTACT: (p) => <CheckIcon {...p} />,
  PENDING: (p) => <ClockIcon {...p} />,
  TAMPERED: (p) => <WarningIcon {...p} />,
  NONE: (p) => <SearchOffIcon {...p} />,
}

type Props = Readonly<{
  seal: Seal
  /** ISO do instante da conferência; omitido quando não há conferência (ex.: código sem registro). */
  checkedAt?: string
  /** Troca o texto-resumo (ex.: "Sem registro" usa outra explicação). */
  title?: string
  summary?: string
}>

/** Selo de integridade: ícone + palavra + explicação. A cor apenas reforça o veredito. */
export function SealBanner({ seal, checkedAt, title, summary }: Props): ReactElement {
  const copy = SEAL_COPY[seal]
  const Icon = ICON[seal]
  return (
    <section className={`seal seal--${seal.toLowerCase()}`} role="status" aria-live="polite" aria-label="Selo de integridade">
      <div className="seal__head">
        <span className="seal__icon">
          <Icon size={30} />
        </span>
        <div className="seal__titles">
          <p className="seal__eyebrow">Selo de integridade</p>
          <h2 className="seal__title">{title ?? copy.title}</h2>
        </div>
      </div>
      <p className="seal__summary">{summary ?? copy.summary}</p>
      {checkedAt !== undefined && <p className="seal__checked">Conferido agora · {formatDateTimeUtc(checkedAt)}</p>}
    </section>
  )
}
