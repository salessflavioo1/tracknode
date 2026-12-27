import { useState, type ReactElement, type ReactNode } from 'react'
import { signOut, type User } from '../../../entities/session'
import { errorText } from '../../../shared/api/panel'
import { Alert, LinkTo } from '../../../shared/ui/panel'
import './PanelShell.css'

export type NavLink = Readonly<{ to: string; label: string; current: boolean }>

export function PanelShell({ user, owner, links, children }: Readonly<{ user: User; owner: string; links: ReadonlyArray<NavLink>; children: ReactNode }>): ReactElement {
  const [problem, setProblem] = useState<string | null>(null)
  const leave = async (): Promise<void> => {
    const res = await signOut()
    if (!res.ok) setProblem(`Você ainda não saiu. ${errorText(res.error)}`)
  }
  return (
    <>
      <div className="p-shell__bar">
        <div className="p-shell__in">
          <LinkTo to="/painel" className="p-shell__brand">
            TrackNode
          </LinkTo>
          <nav className="p-shell__nav" aria-label="Painel">
            {links.map((l) => (
              <LinkTo key={l.to} to={l.to} current={l.current}>
                {l.label}
              </LinkTo>
            ))}
          </nav>
          <div className="p-shell__who">
            <strong>{owner}</strong>
            <span>{user.email}</span>
            <button type="button" className="p-link" onClick={() => void leave()}>
              Sair
            </button>
          </div>
        </div>
      </div>
      <main className="p-page">
        {problem !== null && <Alert>{problem}</Alert>}
        {children}
      </main>
    </>
  )
}
