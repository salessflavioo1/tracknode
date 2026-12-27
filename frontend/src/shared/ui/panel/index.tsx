import { useEffect, type ComponentProps, type MouseEvent, type ReactElement, type ReactNode } from 'react'
import { failureText } from '../../api/panel'
import { navigate } from '../../lib/router'
import './panel.css'

type LinkProps = Readonly<{ to: string; className?: string; children: ReactNode; current?: boolean; label?: string }>

/** Link de verdade (abre em nova aba com Ctrl), sem recarregar a página no clique comum. */
export function LinkTo({ to, className, children, current, label }: LinkProps): ReactElement {
  const onClick = (e: MouseEvent): void => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    navigate(to)
  }
  return (
    <a href={to} className={className} onClick={onClick} aria-label={label} aria-current={current === true ? 'page' : undefined}>
      {children}
    </a>
  )
}

export function Button({ main = false, className = '', ...rest }: Readonly<ComponentProps<'button'> & { main?: boolean }>): ReactElement {
  return <button type="button" {...rest} className={`p-btn ${main ? 'p-btn--main' : ''} ${className}`} />
}

type FieldProps = Readonly<Omit<ComponentProps<'input'>, 'onChange'> & { label: string; hint?: string; onChange: (v: string) => void }>
export function Field({ label, hint, onChange, ...rest }: FieldProps): ReactElement {
  return (
    <label className="p-field">
      <span>{label}</span>
      <input className="p-input" {...rest} onChange={(e) => onChange(e.target.value)} />
      {hint !== undefined && <small>{hint}</small>}
    </label>
  )
}

export function Head({ title, back, sub, children }: Readonly<{ title: ReactNode; back?: Readonly<{ to: string; label: string }>; sub?: ReactNode; children?: ReactNode }>): ReactElement {
  return (
    <header className="p-head">
      <div>
        {back !== undefined && (
          <LinkTo to={back.to} className="p-back">
            <span aria-hidden="true">←</span> {back.label}
          </LinkTo>
        )}
        <h1>{title}</h1>
        {sub !== undefined && <div className="p-head__sub">{sub}</div>}
      </div>
      {children !== undefined && <div className="p-actions">{children}</div>}
    </header>
  )
}

export const Alert = ({ children, warn = false }: Readonly<{ children: ReactNode; warn?: boolean }>): ReactElement => (
  <div className={`p-alert ${warn ? 'p-alert--warn' : ''}`} role="alert">
    {children}
  </div>
)

export const Failure = ({ error }: Readonly<{ error: unknown }>): ReactElement | null => (error === null || error === undefined ? null : <Alert>{failureText(error)}</Alert>)

type Query<T> = Readonly<{ data: T | undefined; error: unknown; refetch: () => unknown }>

/** Carregando, falha com nova tentativa, ou os dados. Dado antigo continua na tela se a atualização falhar. */
export function Loaded<T>({ query, children }: Readonly<{ query: Query<T>; children: (data: T) => ReactNode }>): ReactElement {
  if (query.data !== undefined) return <>{children(query.data)}</>
  if (query.error !== null) {
    return (
      <div className="p-stack">
        <Failure error={query.error} />
        <div>
          <Button onClick={() => void query.refetch()}>Tentar de novo</Button>
        </div>
      </div>
    )
  }
  return (
    <p className="p-note" role="status">
      Carregando…
    </p>
  )
}

export type Tone = 'intact' | 'pending' | 'tampered' | 'none'
export const Badge = ({ tone, children }: Readonly<{ tone: Tone; children: ReactNode }>): ReactElement => <span className={`p-badge p-badge--${tone}`}>{children}</span>

/** Avisa antes de fechar ou recarregar a página enquanto há algo que se perderia. */
export function useLeaveWarning(active: boolean): void {
  useEffect(() => {
    if (!active) return
    const warn = (e: BeforeUnloadEvent): void => e.preventDefault()
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [active])
}
