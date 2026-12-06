import type { ReactElement } from 'react'
import { useVerification } from '../../../entities/verification'
import type { ApiError } from '../../../shared/api/http'
import { VerificationReportView } from '../../../widgets/verification-report'
import { MessageView } from './MessageView'
import { NotFoundView } from './NotFoundView'

export function VerificationPage({ productId }: Readonly<{ productId: string }>): ReactElement {
  const { state, recheck } = useVerification(productId)

  switch (state.status) {
    case 'loading':
      return <MessageView title="Verificando…">Conferindo as provas deste produto. Isso leva alguns segundos.</MessageView>
    case 'ready':
      return <VerificationReportView report={state.report} refreshing={state.refreshing} onRecheck={recheck} />
    case 'failed':
      return <FailureView error={state.error} onRetry={recheck} />
  }
}

function FailureView({ error, onRetry }: Readonly<{ error: ApiError; onRetry: () => void }>): ReactElement {
  switch (error.kind) {
    case 'not_found':
      return <NotFoundView onRetry={onRetry} />
    case 'rate_limited':
      return (
        <MessageView title="Muitas consultas" onRetry={onRetry}>
          Faça uma pausa e tente de novo{error.retryAfterSeconds !== null ? ` em ${error.retryAfterSeconds} segundos` : ' em instantes'}.
        </MessageView>
      )
    case 'network':
      return (
        <MessageView title="Sem conexão" onRetry={onRetry}>
          Não foi possível falar com o servidor. Confira sua internet e tente de novo.
        </MessageView>
      )
    case 'server':
    case 'invalid_response':
      return (
        <MessageView title="Não foi possível verificar agora" onRetry={onRetry}>
          O servidor não respondeu como esperado. Isso não indica que o produto seja falso. Tente de novo em instantes.
        </MessageView>
      )
  }
}
