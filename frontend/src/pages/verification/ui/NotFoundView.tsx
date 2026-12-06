import type { ReactElement } from 'react'
import { SealBanner } from '../../../entities/verification'
import { RefreshIcon } from '../../../shared/ui/icons'
import './NotFoundView.css'

type Props = Readonly<{ onRetry?: () => void }>

/** Código lido não corresponde a nenhum produto: nada de verde nem vermelho, só orientação. */
export function NotFoundView({ onRetry }: Props): ReactElement {
  return (
    <div className="notfound">
      <SealBanner seal="NONE" title="Sem registro" summary="Não encontramos nenhum produto do TrackNode para este código. Não é possível confirmar que ele é autêntico." />
      <section className="notfound__help" aria-labelledby="help-title">
        <h2 id="help-title">O que você pode fazer</h2>
        <ol>
          <li><span aria-hidden="true">1</span>Confira se o QR está inteiro, sem rasgos ou manchas, e leia de novo.</li>
          <li><span aria-hidden="true">2</span>Se o endereço da página não começar com o domínio oficial do TrackNode, feche e não digite dados.</li>
          <li><span aria-hidden="true">3</span>Se continuar sem registro, fale com quem vendeu o produto. Um QR que não verifica pode indicar falsificação.</li>
        </ol>
        {onRetry !== undefined && (
          <button type="button" className="notfound__retry" onClick={onRetry}>
            <RefreshIcon /> Tentar novamente
          </button>
        )}
      </section>
    </div>
  )
}
