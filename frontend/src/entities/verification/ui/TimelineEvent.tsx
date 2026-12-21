import type { ReactElement } from 'react'
import { formatCoordinates, formatDateTimeUtc, shortHash } from '../../../shared/lib/format'
import { CheckIcon, ClockIcon, CrossIcon } from '../../../shared/ui/icons'
import { txExplorerUrl } from '../model/explorer'
import { EVENT_VERDICT, eventTitle } from '../model/labels'
import type { EventSeal, VerifiedEvent } from '../model/types'
import './TimelineEvent.css'

const DOT_ICON: Readonly<Record<EventSeal, ReactElement>> = {
  INTACT: <CheckIcon size={13} strokeWidth={3.2} />,
  PENDING: <ClockIcon size={14} strokeWidth={3} />,
  TAMPERED: <CrossIcon size={13} strokeWidth={3.4} />,
}

type Props = Readonly<{ event: VerifiedEvent; isLast: boolean; chainId: number | null }>

/** Um evento da linha do tempo. A trilha (`isLast`) liga o ponto ao próximo evento; a transação leva ao explorador da rede. */
export function TimelineEvent({ event, isLast, chainId }: Props): ReactElement {
  const txUrl = event.onChainTxHash === null ? null : txExplorerUrl(chainId, event.onChainTxHash)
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
            {event.onChainTxHash === null ? (
              <dd>aguardando a rede</dd>
            ) : txUrl !== null ? (
              <dd>
                <a href={txUrl} target="_blank" rel="noopener noreferrer" title={event.onChainTxHash} aria-label="Ver a transação no Etherscan">
                  <span className="mono">{shortHash(event.onChainTxHash)}</span> ↗
                </a>
              </dd>
            ) : (
              <dd className="mono" title={event.onChainTxHash}>{shortHash(event.onChainTxHash)}</dd>
            )}
          </div>
        </dl>
        <p className="tl__verdict">{EVENT_VERDICT[event.seal]}</p>
      </div>
    </li>
  )
}
