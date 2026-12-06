import type { ReactElement, ReactNode } from 'react'
import { BrandMark } from './BrandMark'
import './PageShell.css'

/** Cabeçalho, conteúdo e rodapé comuns a toda tela pública. */
export function PageShell({ children }: Readonly<{ children: ReactNode }>): ReactElement {
  return (
    <div className="shell">
      <header className="shell__header">
        <BrandMark />
        <span className="shell__tag">Verificação pública</span>
      </header>
      <main className="shell__main">{children}</main>
      <footer className="shell__footer">Página pública. Não mostra dados de pessoas.</footer>
    </div>
  )
}
