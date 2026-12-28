import type { ReactElement } from 'react'
import { formatDateUtc } from '../../../shared/lib/format'
import { WarningIcon } from '../../../shared/ui/icons'
import type { Ownership } from '../model/types'
import './OwnerNotice.css'

/** Aviso de perda ou roubo, antes de tudo na página. É a palavra do dono: não muda o selo. */
export function OwnerNotice({ ownership }: Readonly<{ ownership: Ownership | null }>): ReactElement | null {
  if (ownership === null || ownership.notice === null) return null
  return (
    <section className="owner-notice" role="alert">
      <WarningIcon size={28} strokeWidth={2} />
      <div>
        <h2>O dono avisou que este item foi {ownership.notice === 'STOLEN' ? 'roubado' : 'perdido'}</h2>
        <p>
          {ownership.noticeAt !== null && `Desde ${formatDateUtc(ownership.noticeAt)}. `}Não compre. O aviso é do dono registrado e não foi conferido pelo TrackNode.
        </p>
      </div>
    </section>
  )
}
