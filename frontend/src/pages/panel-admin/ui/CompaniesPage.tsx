import { useState, type FormEvent, type ReactElement } from 'react'
import { useCompanies, useSaveCompany, type Company } from '../../../entities/company'
import { formatDay } from '../../../shared/lib/when'
import { Button, Failure, Field, Head, Loaded } from '../../../shared/ui/panel'

export function CompaniesPage(): ReactElement {
  const companies = useCompanies()
  const [editing, setEditing] = useState<Company | null>(null)
  return (
    <>
      <Head title="Empresas" />
      <div className="p-split">
        <Loaded query={companies}>
          {(cs) => (
            <div className="p-stack">
              <div className="p-table-wrap">
                <table className="p-table">
                  <thead>
                    <tr>
                      <th>Empresa</th>
                      <th className="p-hide-sm">Desde</th>
                      <th>Situação</th>
                      <th aria-label="Ação" />
                    </tr>
                  </thead>
                  <tbody>
                    {cs.map((c) => (
                      <tr key={c.id}>
                        <td>
                          <strong>{c.name}</strong>
                        </td>
                        <td className="p-hide-sm">{formatDay(c.createdAt)}</td>
                        <td>{c.active ? 'Ativa' : 'Desativada'}</td>
                        <td>
                          <button type="button" className="p-link" aria-label={`Editar ${c.name}`} onClick={() => setEditing(c)}>
                            Editar
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <p className="p-note">Desativar impede a equipe de entrar. Os QRs já impressos continuam funcionando.</p>
            </div>
          )}
        </Loaded>
        {editing === null ? <NewCompanyForm /> : <EditCompanyForm key={editing.id} company={editing} onClose={() => setEditing(null)} />}
      </div>
    </>
  )
}

function NewCompanyForm(): ReactElement {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const save = useSaveCompany()
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    save.mutate(
      { name: name.trim(), adminEmail: email.trim(), adminPassword: password },
      {
        onSuccess: () => {
          setName('')
          setEmail('')
          setPassword('')
        },
      },
    )
  }
  return (
    <form className="p-card p-stack" onSubmit={submit}>
      <h2 className="p-h2">Nova empresa</h2>
      <Field label="Nome da empresa" required maxLength={200} value={name} onChange={setName} />
      <Field label="E-mail do primeiro administrador" type="email" required autoComplete="off" value={email} onChange={setEmail} />
      <Field label="Senha inicial" type="password" required minLength={12} autoComplete="new-password" value={password} onChange={setPassword} hint="Mínimo de 12 caracteres. Entregue a senha direto à pessoa." />
      <Failure error={save.error} />
      <div className="p-actions">
        <Button main type="submit" disabled={save.isPending}>
          Criar empresa
        </Button>
        {save.isSuccess && (
          <span className="p-note" role="status">
            Empresa criada.
          </span>
        )}
      </div>
    </form>
  )
}

function EditCompanyForm({ company, onClose }: Readonly<{ company: Company; onClose: () => void }>): ReactElement {
  const [name, setName] = useState(company.name)
  const [active, setActive] = useState(company.active)
  const save = useSaveCompany()
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    save.mutate({ id: company.id, name: name.trim(), active }, { onSuccess: onClose })
  }
  return (
    <form className="p-card p-stack" onSubmit={submit}>
      <h2 className="p-h2">Editar empresa</h2>
      <Field label="Nome da empresa" required maxLength={200} value={name} onChange={setName} />
      <label className="p-check">
        <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
        Ativa: a equipe pode entrar
      </label>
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
