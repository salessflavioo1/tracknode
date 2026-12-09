import type { ReactElement } from 'react'
import { formatCoordinates, formatDateTimeUtc, shortHash } from '../../../shared/lib/format'
import { CheckIcon, ClockIcon, CrossIcon } from '../../../shared/ui/icons'
import { EVENT_VERDICT, eventTitle } from '../model/labels'
import type { EventSeal, VerifiedEvent } from '../model/types'
import './TimelineEvent.css'

const DOT_ICON: Readonly<Record<EventSeal, ReactElement>> = {
  INTACT: <CheckIcon size={13} strokeWidth={3.2} />,
  PENDING: <ClockIcon size={14} strokeWidth={3} />,
  TAMPERED: <CrossIcon size={13} strokeWidth={3.4} />,
}

/** Um evento da linha do tempo. A trilha (`isLast`) liga o ponto ao próximo evento. */
export function TimelineEvent({ event, isLast }: Readonly<{ event: VerifiedEvent; isLast: boolean }>): ReactElement {
  const when = [formatDateTimeUtc(event.timestamp), event.coordinates ? formatCoordinates(event.coordinates.latitude, event.coordinates.longitude) : null]
  return (
    <li className={`tl tl--${event.seal.toLowerCase()}`}>
      <div className="tl__rail" aria-hidden="true">
        <span className="tl__dot">{DOT_ICON[event.seal]}</span>
        {!isLast && <span className="tl__line" />}
      </div>
      <div className="tl__body">
        <h3 className="tl__title">{eventTitle(event.stage, event.status)}</h3>
        {event.location !== null && <p className="tl__place">{event.location}</p>}
        {event.description !== null && <p className="tl__note">{event.description}</p>}
        <p className="tl__when">{when.filter((p) => p !== null).join(' · ')}</p>
        <dl className="tl__proof">
          <div>
            <dt>Prova</dt>
            <dd className="mono" title={event.proofHash}>{shortHash(event.proofHash)}</dd>
          </div>
          <div>
            <dt>Ethereum</dt>
            {event.onChainTxHash !== null ? (
              <dd className="mono" title={event.onChainTxHash}>{shortHash(event.onChainTxHash)}</dd>
            ) : (
              <dd>aguardando a rede</dd>
            )}
          </div>
        </dl>
        <p className="tl__verdict">{EVENT_VERDICT[event.seal]}</p>
      </div>
    </li>
  )
}
