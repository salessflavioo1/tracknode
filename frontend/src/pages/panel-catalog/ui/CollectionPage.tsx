import { useState, type ReactElement } from 'react'
import { isLocked, useCollection, useModels } from '../../../entities/catalog'
import type { Company } from '../../../entities/company'
import { Button, Head, LinkTo, Loaded } from '../../../shared/ui/panel'
import { CollectionForm, Progress } from './CollectionsPage'

export function CollectionPage({ id, company, writable }: Readonly<{ id: string; company: Company; writable: boolean }>): ReactElement {
  const collection = useCollection(id)
  const models = useModels(id)
  const [editing, setEditing] = useState(false)
  return (
    <Loaded query={collection}>
      {(c) => (
        <>
          <Head title={c.name} back={{ to: '/painel', label: company.collectionLabelPlural }} sub={c.archived ? 'Arquivada: não gera itens novos' : c.description}>
            {writable && !editing && <Button onClick={() => setEditing(true)}>Editar</Button>}
            {writable && !c.archived && (
              <LinkTo to={`/painel/grupos/${id}/novo-modelo`} className="p-btn p-btn--main">
                Novo modelo
              </LinkTo>
            )}
          </Head>
          <div className={editing ? 'p-split' : ''}>
            <Loaded query={models}>
              {(ms) => (
                <div className="p-stack">
                  <div className="p-table-wrap">
                    {ms.length === 0 ? (
                      <p className="p-empty">Nenhum modelo ainda.</p>
                    ) : (
                      <table className="p-table">
                        <thead>
                          <tr>
                            <th>Modelo</th>
                            <th className="p-hide-sm">Código</th>
                            <th>Itens gerados</th>
                            <th>Cadastro</th>
                            <th className="p-cell-go p-hide-sm" aria-label="Abrir" />
                          </tr>
                        </thead>
                        <tbody>
                          {ms.map((m) => (
                            <tr key={m.id}>
                              <td>
                                <LinkTo to={`/painel/modelos/${m.id}`} className="p-row-link">
                                  {m.name}
                                </LinkTo>
                                {m.attributes[0] !== undefined && <small>{m.attributes[0].value}</small>}
                              </td>
                              <td className="p-mono p-hide-sm">{m.code}</td>
                              <td>
                                <Progress models={[m]} />
                              </td>
                              <td>{isLocked(m) ? 'Travado' : 'Pode editar'}</td>
                              <td className="p-cell-go p-hide-sm" aria-hidden="true">
                                ›
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    )}
                  </div>
                  <p className="p-note">O cadastro de um modelo trava quando o primeiro item é gerado, porque ele faz parte da prova de cada item.</p>
                </div>
              )}
            </Loaded>
            {editing && <CollectionForm company={company} value={c} onClose={() => setEditing(false)} />}
          </div>
        </>
      )}
    </Loaded>
  )
}
