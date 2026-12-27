import { useState, type FormEvent, type ReactElement } from 'react'
import { cleanAttributes, isLocked, itemCode, useCollection, useModel, useSaveModel, type Attribute, type Collection, type Model } from '../../../entities/catalog'
import { navigate } from '../../../shared/lib/router'
import { Alert, Button, Failure, Field, Head, LinkTo, Loaded } from '../../../shared/ui/panel'
import { AttributeRows } from './AttributeRows'

export function NewModelPage({ collectionId }: Readonly<{ collectionId: string }>): ReactElement {
  return <Loaded query={useCollection(collectionId)}>{(c) => <ModelForm collection={c} />}</Loaded>
}

export function EditModelPage({ id }: Readonly<{ id: string }>): ReactElement {
  return <Loaded query={useModel(id)}>{(m) => <EditModel model={m} />}</Loaded>
}

function EditModel({ model }: Readonly<{ model: Model }>): ReactElement {
  const collection = useCollection(model.collectionId)
  if (isLocked(model)) return <Alert warn>Este cadastro travou quando o primeiro item foi gerado, porque ele faz parte da prova de cada item.</Alert>
  return <Loaded query={collection}>{(c) => <ModelForm collection={c} model={model} />}</Loaded>
}

function ModelForm({ collection, model }: Readonly<{ collection: Collection; model?: Model }>): ReactElement {
  const [name, setName] = useState(model?.name ?? '')
  const [code, setCode] = useState(model?.code ?? '')
  const [origin, setOrigin] = useState(model?.origin ?? '')
  const [edition, setEdition] = useState(model?.editionSize?.toString() ?? '')
  const [description, setDescription] = useState(model?.description ?? '')
  const [rows, setRows] = useState<ReadonlyArray<Attribute>>(model?.attributes ?? [])
  const [halfRow, setHalfRow] = useState(false)
  const save = useSaveModel()
  const back = model === undefined ? { to: `/painel/grupos/${collection.id}`, label: collection.name } : { to: `/painel/modelos/${model.id}`, label: model.name }

  const submit = (e: FormEvent): void => {
    e.preventDefault()
    const attributes = cleanAttributes(rows)
    setHalfRow(attributes === null)
    if (attributes === null) return
    save.mutate(
      {
        target: model === undefined ? { collectionId: collection.id } : { id: model.id },
        draft: { name: name.trim(), code: code.trim(), origin: origin.trim(), description: description.trim(), editionSize: Number(edition || 0), attributes },
      },
      { onSuccess: (m) => navigate(`/painel/modelos/${m.id}`) },
    )
  }
  return (
    <>
      <Head title={model === undefined ? 'Novo modelo' : 'Editar modelo'} back={back} />
      <div className="p-split">
        <form className="p-stack" onSubmit={submit}>
          <div className="duo">
            <Field label="Nome" required maxLength={200} value={name} onChange={setName} />
            <Field label="Código" required maxLength={16} value={code} onChange={(v) => setCode(v.toUpperCase())} hint="Ex.: JAQX" />
          </div>
          <div className="duo">
            <Field label="Origem" maxLength={200} value={origin} onChange={setOrigin} />
            <Field label="Tiragem" type="number" min={1} step={1} inputMode="numeric" value={edition} onChange={setEdition} hint="Vazio: sem limite" />
          </div>
          <label className="p-field">
            <span>Descrição</span>
            <textarea className="p-input" maxLength={2000} value={description} onChange={(e) => setDescription(e.target.value)} />
          </label>
          <AttributeRows label="Características iguais em todos os itens" rows={rows} onChange={setRows} />
          <p className="p-note">O que muda de um item para outro, como tamanho, cor ou voltagem, entra na hora de gerar.</p>
          {halfRow && <Alert>Preencha o nome e o valor de cada característica, ou remova a linha.</Alert>}
          <Failure error={save.error} />
          <div className="p-actions">
            <Button main type="submit" disabled={save.isPending}>
              Salvar modelo
            </Button>
            <LinkTo to={back.to} className="p-btn">
              Cancelar
            </LinkTo>
          </div>
        </form>
        <aside className="p-stack">
          <span className="p-label">Como o item vai aparecer</span>
          <div className="p-card">
            <div className="preview__number">
              01{Number(edition) > 0 && <small> de {edition}</small>}
            </div>
            <strong>{name || 'Nome do modelo'}</strong>
            <p className="p-note">{collection.name}</p>
            <p className="p-mono">{itemCode(code || 'CÓDIGO', 1)}</p>
          </div>
          <p className="p-note">Confira com calma: depois do primeiro item gerado, este cadastro não muda mais.</p>
        </aside>
      </div>
    </>
  )
}

