import type { ReactElement } from 'react'
import { RefreshIcon } from '../../../shared/ui/icons'
import './RecheckButton.css'

type Props = Readonly<{ onRecheck: () => void; busy: boolean }>

/** Pede nova conferência ao servidor (o relatório pode estar em cache por poucos segundos). */
export function RecheckButton({ onRecheck, busy }: Props): ReactElement {
  return (
    <button type="button" className="recheck" onClick={onRecheck} disabled={busy} aria-busy={busy}>
      <RefreshIcon className={busy ? 'recheck__spin' : undefined} />
      {busy ? 'Verificando…' : 'Verificar novamente'}
    </button>
  )
}
