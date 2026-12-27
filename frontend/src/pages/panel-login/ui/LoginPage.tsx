import { useState, type FormEvent, type ReactElement } from 'react'
import { signIn } from '../../../entities/session'
import { errorText } from '../../../shared/api/panel'
import { Alert, Button, Field } from '../../../shared/ui/panel'
import './LoginPage.css'

export function LoginPage({ expired }: Readonly<{ expired: boolean }>): ReactElement {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState<string | null>(expired ? errorText({ kind: 'signed_out' }) : null)

  const submit = async (e: FormEvent): Promise<void> => {
    e.preventDefault()
    setBusy(true)
    const res = await signIn(email.trim(), password)
    setBusy(false)
    if (!res.ok) setProblem(errorText(res.error))
  }
  return (
    <main className="login">
      <form className="login__form" onSubmit={(e) => void submit(e)}>
        <span className="login__brand">TrackNode</span>
        <div>
          <h1>Painel da empresa</h1>
          <p className="p-note">Entre com a mesma conta do aplicativo.</p>
        </div>
        {problem !== null && <Alert>{problem}</Alert>}
        <Field label="E-mail" type="email" autoComplete="username" required value={email} onChange={setEmail} />
        <Field label="Senha" type="password" autoComplete="current-password" required value={password} onChange={setPassword} />
        <Button main type="submit" disabled={busy}>
          {busy ? 'Entrando…' : 'Entrar'}
        </Button>
        <p className="p-note">Perdeu o acesso? Peça ao administrador da sua empresa.</p>
      </form>
      <div className="login__side" aria-hidden="true">
        <div className="login__grid">
          {Array.from({ length: 50 }, (_, i) => (
            <span key={i}>{String(i + 1).padStart(2, '0')}</span>
          ))}
        </div>
        Cada item tem um número, um QR e um histórico que qualquer pessoa confere.
      </div>
    </main>
  )
}
