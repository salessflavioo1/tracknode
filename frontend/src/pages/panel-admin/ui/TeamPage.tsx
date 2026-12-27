import { useState, type FormEvent, type ReactElement } from 'react'
import { useMembers, useSaveMember, type Member } from '../../../entities/member'
import { ROLE_LABEL, type Role } from '../../../entities/session'
import { Button, Failure, Field, Head, Loaded } from '../../../shared/ui/panel'

const TEAM_ROLES = ['ADMIN', 'OPERATOR', 'AUDITOR'] as const

export function TeamPage({ me }: Readonly<{ me: string }>): ReactElement {
  const members = useMembers()
  const [open, setOpen] = useState<Member | 'new' | null>(null)
  return (
    <>
      <Head title="Equipe">
        {open !== 'new' && (
          <Button main onClick={() => setOpen('new')}>
            Adicionar pessoa
          </Button>
        )}
      </Head>
      <div className={open === null ? '' : 'p-split'}>
        <Loaded query={members}>
          {(ms) => (
            <div className="p-stack">
              <div className="p-table-wrap">
                <table className="p-table">
                  <thead>
                    <tr>
                      <th>E-mail</th>
                      <th>Perfil</th>
                      <th className="p-hide-sm">Situação</th>
                      <th aria-label="Ação" />
                    </tr>
                  </thead>
                  <tbody>
                    {ms.map((m) => (
                      <tr key={m.id}>
                        <td>
                          <strong>{m.email}</strong>
                        </td>
                        <td>{ROLE_LABEL[m.role as Role] ?? m.role}</td>
                        <td className="p-hide-sm">{m.active ? 'Ativa' : 'Desativada'}</td>
                        <td>
                          {m.id === me ? (
                            <span className="p-note">Você</span>
                          ) : (
                            <button type="button" className="p-link" aria-label={`Editar ${m.email}`} onClick={() => setOpen(m)}>
                              Editar
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <p className="p-note">
                Administrador: tudo na empresa, inclusive a equipe.
                <br />
                Operador: cadastra, gera itens e registra etapas.
                <br />
                Auditor: só consulta.
              </p>
            </div>
          )}
        </Loaded>
        {open !== null && <MemberForm key={open === 'new' ? 'new' : open.id} {...(open !== 'new' && { member: open })} onClose={() => setOpen(null)} />}
      </div>
    </>
  )
}

function MemberForm({ member, onClose }: Readonly<{ member?: Member; onClose: () => void }>): ReactElement {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState(member?.role ?? 'OPERATOR')
  const [active, setActive] = useState(member?.active ?? true)
  const save = useSaveMember()
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    save.mutate(member === undefined ? { email: email.trim(), password, role } : { id: member.id, role, active, ...(password !== '' && { password }) }, { onSuccess: onClose })
  }
  return (
    <form className="p-card p-stack" onSubmit={submit}>
      <h2 className="p-h2">{member === undefined ? 'Adicionar pessoa' : member.email}</h2>
      {member === undefined && <Field label="E-mail" type="email" required autoComplete="off" value={email} onChange={setEmail} />}
      <label className="p-field">
        <span>Perfil</span>
        <select className="p-input" value={role} onChange={(e) => setRole(e.target.value)}>
          {TEAM_ROLES.map((r) => (
            <option key={r} value={r}>
              {ROLE_LABEL[r]}
            </option>
          ))}
        </select>
      </label>
      <Field
        label={member === undefined ? 'Senha inicial' : 'Nova senha (opcional)'}
        type="password"
        autoComplete="new-password"
        required={member === undefined}
        minLength={12}
        value={password}
        onChange={setPassword}
        hint="Mínimo de 12 caracteres. Entregue a senha direto à pessoa."
      />
      {member !== undefined && (
        <label className="p-check">
          <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
          Pode entrar
        </label>
      )}
      <Failure error={save.error} />
      <div className="p-actions">
        <Button main type="submit" disabled={save.isPending}>
          Salvar
        </Button>
        <Button onClick={onClose}>Cancelar</Button>
      </div>
    </form>
  )
}
