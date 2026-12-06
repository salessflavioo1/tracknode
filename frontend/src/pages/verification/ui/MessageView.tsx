import type { ReactElement, ReactNode } from 'react'
import { RefreshIcon } from '../../../shared/ui/icons'
import './MessageView.css'

type Props = Readonly<{ title: string; children: ReactNode; onRetry?: () => void }>

/** Painel neutro para estados sem relatório (carregando, erro de rede, limite de taxa). */
export function MessageView({ title, children, onRetry }: Props): ReactElement {
  return (
    <section className="message" role="status" aria-live="polite">
      <h1 className="message__title">{title}</h1>
      <div className="message__body">{children}</div>
      {onRetry !== undefined && (
        <button type="button" className="message__retry" onClick={onRetry}>
          <RefreshIcon /> Tentar novamente
        </button>
      )}
    </section>
  )
}
