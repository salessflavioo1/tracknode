import { useRef, useState, type FormEvent, type ReactElement } from 'react'
import { cleanAttributes, itemCode, remaining, serialText, useCollection, useGenerate, useModel, type Attribute, type Collection, type Generated, type Model } from '../../../entities/catalog'
import { useIssueCodes } from '../../../entities/item'
import { CodeSheets, QrSheets, usePrint, type Label } from '../../../features/print-sheets'
import { pluralize } from '../../../shared/lib/format'
import { navigate } from '../../../shared/lib/router'
import { Alert, Button, Failure, Field, Head, LinkTo, Loaded, useLeaveWarning } from '../../../shared/ui/panel'
import { AttributeRows } from './AttributeRows'
import { usesGrid } from './Situation'

export function GeneratePage({ id }: Readonly<{ id: string }>): ReactElement {
  return <Loaded query={useModel(id)}>{(m) => <Generate model={m} />}</Loaded>
}

type Done = Readonly<{ generated: Generated; attributes: ReadonlyArray<Attribute> }>

function Generate({ model }: Readonly<{ model: Model }>): ReactElement {
  const collection = useCollection(model.collectionId)
  const [done, setDone] = useState<Done | null>(null)
  if (done !== null) return <Loaded query={collection}>{(c) => <GeneratedView model={model} collection={c} done={done} />}</Loaded>
  return <GenerateForm model={model} onDone={setDone} />
}

const range = (first: number, count: number): string => (count === 1 ? String(first) : `${first} a ${first + count - 1}`)

function GenerateForm({ model, onDone }: Readonly<{ model: Model; onDone: (d: Done) => void }>): ReactElement {
  const max = remaining(model)
  const [quantity, setQuantity] = useState(String(Math.min(10, max)))
  const [rows, setRows] = useState<ReadonlyArray<Attribute>>([{ name: '', value: '' }])
  const [halfRow, setHalfRow] = useState(false)
  const generate = useGenerate()
  const batch = useRef({ key: '', id: '' })
  const wanted = Number(quantity)
  const valid = Number.isInteger(wanted) && wanted >= 1 && wanted <= max
  const first = model.generatedCount + 1

  const submit = (e: FormEvent): void => {
    e.preventDefault()
    const attributes = cleanAttributes(rows)
    setHalfRow(attributes === null)
    if (attributes === null || !valid) return
    // Mesmo pedido, mesma chave: se a resposta se perdeu, tentar de novo devolve os itens já criados.
    const key = JSON.stringify([wanted, attributes])
    if (batch.current.key !== key) batch.current = { key, id: crypto.randomUUID() }
    generate.mutate({ modelId: model.id, quantity: wanted, attributes, clientBatchId: batch.current.id }, { onSuccess: (generated) => onDone({ generated, attributes }) })
  }
  return (
    <>
      <Head
        title="Gerar itens"
        back={{ to: `/painel/modelos/${model.id}`, label: model.name }}
        sub={model.editionSize === null ? 'Sem limite de tiragem.' : `Restam ${model.editionSize - model.generatedCount} de ${model.editionSize} nesta tiragem.`}
      />
      <div className="p-split p-split--even">
        <form className="p-stack" onSubmit={submit}>
          <div style={{ maxWidth: 200 }}>
            <Field label="Quantidade" type="number" required min={1} max={max} step={1} inputMode="numeric" value={quantity} onChange={setQuantity} hint={`Até ${max} por vez`} disabled={generate.isPending} />
          </div>
          <AttributeRows label="O que estes itens têm em comum" rows={rows} onChange={setRows} disabled={generate.isPending} />
          <p className="p-note">Para outro tamanho ou cor, gere outro grupo em seguida.</p>
          {halfRow && <Alert>Preencha o nome e o valor de cada característica, ou remova a linha.</Alert>}
          <Failure error={generate.error} />
          <div className="p-actions">
            <Button main type="submit" disabled={!valid || generate.isPending}>
              {generate.isPending ? 'Gerando…' : `Gerar ${valid ? pluralize(wanted, 'item', 'itens') : 'itens'}`}
            </Button>
            <LinkTo to={`/painel/modelos/${model.id}`} className="p-btn">
              Cancelar
            </LinkTo>
          </div>
        </form>
        {valid && (
          <aside className="p-stack">
            <span className="p-note">{wanted === 1 ? 'Será criado o item' : 'Serão criados os itens'}</span>
            <div className="preview__number">{range(first, wanted)}</div>
            {usesGrid(model) && (
              <div className="numbers" aria-hidden="true">
                {Array.from({ length: model.editionSize ?? 0 }, (_, i) => i + 1).map((n) => (
                  <span key={n} className={`number number--${n < first ? 'here' : n < first + wanted ? 'next' : 'todo'}`}>
                    {serialText(n)}
                  </span>
                ))}
              </div>
            )}
            <p className="p-note">
              Código {itemCode(model.code, first)}
              {wanted > 1 && ` até ${itemCode(model.code, first + wanted - 1)}`}. Um item gerado não se apaga: se houver erro, ele é cancelado e o número não volta.
            </p>
          </aside>
        )}
      </div>
    </>
  )
}

function GeneratedView({ model, collection, done }: Readonly<{ model: Model; collection: Collection; done: Done }>): ReactElement {
  const { items, firstSerial, quantity } = done.generated
  const [codes, setCodes] = useState<ReadonlyMap<string, string>>(() => new Map(items.flatMap((i) => (i.secretCode === null ? [] : [[i.id, i.secretCode] as const]))))
  const [saved, setSaved] = useState(false)
  const issue = useIssueCodes()
  const { print, area } = usePrint()
  useLeaveWarning(!saved)

  const labels: ReadonlyArray<Label> = items.map((i) => ({
    id: i.id,
    sku: i.sku,
    name: model.name,
    serial: i.serialNumber,
    edition: model.editionSize,
    details: [collection.name, ...done.attributes.map((a) => `${a.name} ${a.value}`)],
  }))
  // Só falta código quando a primeira resposta se perdeu e o pedido foi repetido: o servidor guarda só o hash.
  const missing = codes.size < items.length
  const issueAgain = (): void =>
    issue.mutate(
      items.map((i) => i.id),
      { onSuccess: (cs) => setCodes(new Map(cs.map((c) => [c.productId, c.secretCode]))) },
    )
  return (
    <>
      <Head title={`${quantity === 1 ? '1 item gerado' : `${quantity} itens gerados`}: ${range(firstSerial, quantity)}`} sub={`${[model.name, ...done.attributes.map((a) => `${a.name} ${a.value}`)].join(', ')}. Agora imprima as duas folhas.`} />
      <div className="p-stack" style={{ gap: 24 }}>
        <div className="sheets">
          <section className="p-card">
            <h2 className="p-h2">Folha de QRs</h2>
            <b>Pode imprimir de novo quando quiser</b>
            <p className="p-note">Uma etiqueta por item, para ficar em local visível. Quem escaneia vê a origem e o histórico.</p>
            <Button main onClick={() => print(<QrSheets labels={labels} />)}>
              Imprimir QRs
            </Button>
          </section>
          <section className="p-card sheets__secret">
            <h2 className="p-h2">Folha de códigos secretos</h2>
            <b>Aparece só agora</b>
            <p className="p-note">Um cartão por item, para seguir coberto junto com ele. É com o código que o cliente registra o item no próprio nome. Nem nós conseguimos mostrar de novo.</p>
            {missing ? (
              <>
                <Alert warn>Os itens foram criados, mas a resposta com os códigos se perdeu no caminho. Emita códigos novos para imprimir.</Alert>
                <Failure error={issue.error} />
                <Button main onClick={issueAgain} disabled={issue.isPending}>
                  Emitir códigos
                </Button>
              </>
            ) : (
              <Button main onClick={() => print(<CodeSheets labels={labels} codes={codes} />)}>
                Imprimir códigos
              </Button>
            )}
          </section>
        </div>
        <label className="p-check">
          <input type="checkbox" checked={saved} disabled={missing} onChange={(e) => setSaved(e.target.checked)} />
          Já imprimi ou salvei a folha de códigos secretos
        </label>
        <div className="p-actions">
          <Button main disabled={!saved} onClick={() => navigate(`/painel/modelos/${model.id}`)}>
            Concluir
          </Button>
          <span className="p-note">Se perder a folha, dá para emitir códigos novos enquanto o item não tiver dono.</span>
        </div>
      </div>
      {area}
    </>
  )
}
