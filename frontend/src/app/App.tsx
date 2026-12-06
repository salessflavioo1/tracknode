import type { ReactElement } from 'react'
import { NotFoundView, VerificationPage } from '../pages/verification'
import { PageShell } from '../shared/ui/PageShell'
import { parseRoute } from './routes'

export function App({ pathname }: Readonly<{ pathname: string }>): ReactElement {
  const route = parseRoute(pathname)
  return (
    <PageShell>
      {route.kind === 'verify' && <VerificationPage key={route.productId} productId={route.productId} />}
      {route.kind === 'unknown' && <NotFoundView />}
      {route.kind === 'home' && <HomeHint />}
    </PageShell>
  )
}

function HomeHint(): ReactElement {
  return (
    <section style={{ padding: '32px var(--gutter)', maxWidth: 560 }}>
      <h1 style={{ font: '700 26px/32px var(--font-display)', letterSpacing: '-0.02em', marginBottom: 12 }}>Verifique a autenticidade</h1>
      <p style={{ color: 'var(--muted)' }}>Aponte a câmera do celular para o QR code impresso no produto para ver a linha do tempo e o selo de integridade.</p>
    </section>
  )
}
