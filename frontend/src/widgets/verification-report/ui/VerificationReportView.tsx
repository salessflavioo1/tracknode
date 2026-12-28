import { useState, type ReactElement } from 'react'
import { eventsCountLabel, OwnerNotice, ProductFacts, ProductPhoto, ProductTitle, SealBanner, TimelineEvent, type VerificationReport } from '../../../entities/verification'
import { RecheckButton } from '../../../features/recheck-verification'
import { pluralize } from '../../../shared/lib/format'
import { eventWindow } from '../model/visibleEvents'
import './VerificationReportView.css'

type Props = Readonly<{ report: VerificationReport; refreshing: boolean; onRecheck: () => void }>

export function VerificationReportView({ report, refreshing, onRecheck }: Props): ReactElement {
  const [expanded, setExpanded] = useState(false)
  const { visible, hiddenCount, canExpand } = eventWindow(report.events, expanded)

  return (
    <div className="report">
      <OwnerNotice ownership={report.product.ownership} />
      <ProductPhoto product={report.product} />
      <SealBanner seal={report.seal} checkedAt={report.checkedAt} />
      <div className="report__story">
        <ProductTitle product={report.product} />
        <ProductFacts product={report.product} seal={report.seal} />
        <section className="report__timeline" aria-labelledby="timeline-title">
          <div className="report__timeline-head">
            <h2 id="timeline-title">Linha do tempo</h2>
            <span>{eventsCountLabel(report.events)}</span>
          </div>
          {report.events.length === 0 ? (
            <p className="report__empty">Nenhum evento registrado.</p>
          ) : (
            <ol className="report__events">
              {visible.map((event, i) => (
                <TimelineEvent key={event.id} event={event} chainId={report.chainId} isLast={i === visible.length - 1 && !canExpand} />
              ))}
            </ol>
          )}
        </section>
      </div>

      <div className="report__actions">
        {canExpand && (
          <button type="button" className="report__older" onClick={() => setExpanded(true)}>
            Ver {hiddenCount === 1 ? 'o evento anterior' : `os ${pluralize(hiddenCount, 'evento', 'eventos')} anteriores`}
          </button>
        )}
        <RecheckButton onRecheck={onRecheck} busy={refreshing} />
      </div>

      <section className="report__how" aria-labelledby="how-title">
        <h2 id="how-title">Como esta verificação funciona</h2>
        <p>
          Cada evento da cadeia gera uma impressão digital (SHA-256) dos seus dados. Essa impressão é guardada pelo TrackNode e registrada na
          Ethereum. Aqui, os dados atuais são comparados com as duas. Qualquer alteração muda a impressão e o selo deixa de ser verde.
        </p>
      </section>
    </div>
  )
}
