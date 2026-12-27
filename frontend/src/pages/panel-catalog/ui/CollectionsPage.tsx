import { useState, type FormEvent, type ReactElement } from 'react'
import { progressOf, useCollections, useModels, useSaveCollection, type Collection, type Model } from '../../../entities/catalog'
import type { Company } from '../../../entities/company'
import { pluralize } from '../../../shared/lib/format'
import { Button, Failure, Field, Head, LinkTo, Loaded } from '../../../shared/ui/panel'
import './catalog.css'

export function Progress({ models }: Readonly<{ models: ReadonlyArray<Model> }>): ReactElement {
  const { generated, planned } = progressOf(models)
  if (planned === null || planned === 0) return <>{planned === 0 ? '–' : `${generated}, sem limite`}</>
  return (
    <>
      {generated} de {planned}
      <span className="progress" aria-hidden="true">
        <i style={{ width: `${Math.min(100, (generated / planned) * 100)}%` }} />
      </span>
    </>
  )
}

export function CollectionForm({ company, value, onClose }: Readonly<{ company: Company; value?: Collection; onClose: () => void }>): ReactElement {
  const [name, setName] = useState(value?.name ?? '')
  const [description, setDescription] = useState(value?.description ?? '')
  const [archived, setArchived] = useState(value?.archived ?? false)
  const save = useSaveCollection()
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    save.mutate({ name: name.trim(), description: description.trim(), ...(value !== undefined && { id: value.id, archived }) }, { onSuccess: onClose })
  }
  return (
    <form className="p-card p-stack" onSubmit={submit}>
      <h2 className="p-h2">{value === undefined ? `Adicionar: ${company.collectionLabel}` : 'Editar'}</h2>
      <Field label="Nome" required maxLength={200} value={name} onChange={setName} />
      <Field label="Descrição (opcional)" maxLength={500} value={description} onChange={setDescription} />
      {value !== undefined && (
        <label className="p-check">
          <input type="checkbox" checked={archived} onChange={(e) => setArchived(e.target.checked)} />
          Arquivar: não gera itens novos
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

export function CollectionsPage({ company, writable }: Readonly<{ company: Company; writable: boolean }>): ReactElement {
  const collections = useCollections()
  const models = useModels()
  const [adding, setAdding] = useState(false)
  return (
    <>
      <Head title={company.collectionLabelPlural}>
        {writable && !adding && (
          <Button main onClick={() => setAdding(true)}>
            Adicionar
          </Button>
        )}
      </Head>
      <div className={adding ? 'p-split' : ''}>
        <Loaded query={collections}>
          {(cs) => (
            <div className="p-stack">
              <div className="p-table-wrap">
                {cs.length === 0 ? (
                  <p className="p-empty">Nada cadastrado ainda.{writable && ' Use “Adicionar” para começar.'}</p>
                ) : (
                  <table className="p-table">
                    <thead>
                      <tr>
                        <th>{company.collectionLabel}</th>
                        <th className="p-hide-sm">Modelos</th>
                        <th>Itens gerados</th>
                        <th>Situação</th>
                        <th className="p-cell-go p-hide-sm" aria-label="Abrir" />
                      </tr>
                    </thead>
                    <tbody>
                      {cs.map((c) => {
                        const own = models.data?.filter((m) => m.collectionId === c.id)
                        return (
                          <tr key={c.id}>
                            <td>
                              <LinkTo to={`/painel/grupos/${c.id}`} className="p-row-link">
                                {c.name}
                              </LinkTo>
                              {c.description !== null && <small>{c.description}</small>}
                            </td>
                            <td className="p-hide-sm">{own === undefined ? '…' : pluralize(own.length, 'modelo', 'modelos')}</td>
                            <td>{own === undefined ? '…' : <Progress models={own} />}</td>
                            <td>{c.archived ? 'Arquivada' : 'Ativa'}</td>
                            <td className="p-cell-go p-hide-sm" aria-hidden="true">
                              ›
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                )}
              </div>
              <Failure error={models.error} />
              <p className="p-note">O que está arquivado não gera itens novos. Os que já existem continuam com QR e histórico.</p>
            </div>
          )}
        </Loaded>
        {adding && <CollectionForm company={company} onClose={() => setAdding(false)} />}
      </div>
    </>
  )
}
