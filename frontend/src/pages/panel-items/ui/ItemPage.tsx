import { useState, type ReactElement, type ReactNode } from 'react'
import { stageLabel, type Company } from '../../../entities/company'
import { useIssueCodes, useItem, useItemEvents, useItemOwnership, type Item, type ItemEvent } from '../../../entities/item'
import { useVerification, type VerificationState } from '../../../entities/verification'
import { CodeSheets, QrSheets, usePrint, type Label } from '../../../features/print-sheets'
import { RegisterStage } from '../../../features/register-stage'
import { formatDay, formatWhen } from '../../../shared/lib/when'
import { Alert, Badge, Button, Failure, Head, Loaded, useLeaveWarning } from '../../../shared/ui/panel'

export function ItemPage({ id, company, writable }: Readonly<{ id: string; company: Company; writable: boolean }>): ReactElement {
  return <Loaded query={useItem(id)}>{(i) => <ItemView item={i} company={company} writable={writable} />}</Loaded>
}

/** O selo de cada registro vem da verificação, que confere a prova local e a blockchain. Sem resposta, não há veredito. */
function EventSeal({ event, state }: Readonly<{ event: ItemEvent; state: VerificationState }>): ReactElement {
  if (state.status === 'loading') return <Badge tone="none">Conferindo…</Badge>
  if (state.status === 'failed') return <Badge tone="none">Não conferido</Badge>
  // Registro mais novo que o relatório (guardado por alguns segundos no servidor): a prova ainda vai ser conferida.
  switch (state.report.events.find((e) => e.id === event.id)?.seal) {
    case 'INTACT':
      return <Badge tone="intact">Íntegro</Badge>
    case 'TAMPERED':
      return <Badge tone="tampered">Adulterado</Badge>
    default:
      return <Badge tone="pending">Prova pendente</Badge>
  }
}

function ItemView({ item, company, writable }: Readonly<{ item: Item; company: Company; writable: boolean }>): ReactElement {
  const events = useItemEvents(item.id)
  const { state, recheck } = useVerification(item.id)
  const { print, area } = usePrint()
  const [registering, setRegistering] = useState(false)
  if (registering) {
    return (
      <RegisterStage
        items={[item]}
        steps={company.steps}
        backLabel={item.sku}
        onBack={() => {
          setRegistering(false)
          recheck()
        }}
      />
    )
  }
  const label: Label = {
    id: item.id,
    sku: item.sku,
    name: item.name,
    serial: item.serialNumber,
    edition: item.editionSize,
    details: [item.collection, ...item.attributes.slice(-1).map((a) => `${a.name} ${a.value}`)].filter((x) => x !== null),
  }
  const facts: ReadonlyArray<readonly [string, string | null]> = [
    ['Modelo', item.name],
    [company.collectionLabel, item.collection],
    ['Código', item.sku],
    ['Origem', item.origin],
    ['Lote', item.lotCode],
    ...item.attributes.map((a) => [a.name, a.value] as const),
  ]
  const cancelled = item.currentStatus === 'CANCELLED'
  return (
    <>
      <Head
        back={item.modelId === null ? { to: '/painel/itens', label: company.itemLabelPlural } : { to: `/painel/modelos/${item.modelId}`, label: item.name }}
        title={
          item.serialNumber === null ? (
            item.name
          ) : (
            <span className="item__number">
              {item.serialNumber}
              {item.editionSize !== null && <small> de {item.editionSize}</small>}
            </span>
          )
        }
      >
        <a className="p-btn" href={`/v/${item.id}`} target="_blank" rel="noreferrer">
          Ver página pública
        </a>
        <Button onClick={() => print(<QrSheets labels={[label]} />)}>Imprimir QR</Button>
        {writable && !cancelled && (
          <Button main onClick={() => setRegistering(true)}>
            Registrar etapa
          </Button>
        )}
      </Head>
      <div className="p-split">
        <section className="p-card p-stack">
          <h2 className="p-h2">Histórico</h2>
          {state.status === 'failed' && (
            <div className="p-actions">
              <span className="p-note">Não foi possível conferir as provas agora.</span>
              <button type="button" className="p-link" onClick={recheck}>
                Conferir de novo
              </button>
            </div>
          )}
          <Loaded query={events}>
            {(es) => (
              <ol className="trail">
                {es.map((e) => (
                  <li key={e.id}>
                    <div>
                      <strong>{stageLabel(company.steps, e.status)}</strong>
                      <p className="p-note">{[formatWhen(e.timestamp), e.location].filter((x) => x !== null).join(', ')}</p>
                      {e.description !== null && <p className="p-note">{e.description}</p>}
                    </div>
                    <div>
                      <EventSeal event={e} state={state} />
                    </div>
                  </li>
                ))}
              </ol>
            )}
          </Loaded>
        </section>
        <div className="p-stack">
          <section className="p-card p-stack">
            <h2 className="p-h2">Ficha</h2>
            <dl className="facts">
              {facts.map(
                ([k, v]) =>
                  v !== null && (
                    <div key={k} style={{ display: 'contents' }}>
                      <dt>{k}</dt>
                      <dd>{v}</dd>
                    </div>
                  ),
              )}
            </dl>
          </section>
          <Possession id={item.id}>
            {writable && !cancelled && <SecretCode label={label} onPrint={(code) => print(<CodeSheets labels={[label]} codes={new Map([[item.id, code]])} />)} />}
          </Possession>
        </div>
      </div>
      {area}
    </>
  )
}

const NOTICE_LABEL: Readonly<Record<string, string>> = { LOST: 'perdido', STOLEN: 'roubado' }

/** Se o item tem dono, nunca quem é. `children`: a emissão do código, que só cabe enquanto não há dono. */
function Possession({ id, children }: Readonly<{ id: string; children: ReactNode }>): ReactElement {
  const query = useItemOwnership(id)
  const title = query.data === undefined ? 'Posse' : !query.data.hasOwner ? 'Posse: sem dono' : `Posse: tem dono${query.data.since === null ? '' : ` desde ${formatDay(query.data.since)}`}`
  return (
    <section className="p-card p-stack">
      <h2 className="p-h2">{title}</h2>
      <Loaded query={query}>
        {(o) =>
          o.hasOwner ? (
            <>
              {o.notice !== null && (
                <Alert>
                  O dono avisou que este item foi {NOTICE_LABEL[o.notice] ?? o.notice}
                  {o.noticeAt !== null && ` em ${formatDay(o.noticeAt)}`}.
                </Alert>
              )}
              <p className="p-note">Por privacidade, o TrackNode não mostra quem é. Um código novo só pode ser emitido se o dono devolver o item pelo app.</p>
            </>
          ) : (
            children
          )
        }
      </Loaded>
    </section>
  )
}

function SecretCode({ label, onPrint }: Readonly<{ label: Label; onPrint: (code: string) => void }>): ReactElement {
  const [asking, setAsking] = useState(false)
  const issue = useIssueCodes()
  const code = issue.data?.[0]?.secretCode
  useLeaveWarning(code !== undefined)
  return (
    <>
      {code !== undefined ? (
        <>
          <span className="secret">{code}</span>
          <p className="p-note">Imprima ou anote agora: ele não aparece de novo.</p>
          <div>
            <Button onClick={() => onPrint(code)}>Imprimir código</Button>
          </div>
        </>
      ) : (
        <>
          <p className="p-note">O cliente registra o item no app com o código secreto. Se a etiqueta se perdeu, emita outro: o código anterior deixa de valer.</p>
          <Failure error={issue.error} />
          {asking ? (
            <div className="p-actions">
              <Button main disabled={issue.isPending} onClick={() => issue.mutate([label.id])}>
                Trocar o código
              </Button>
              <Button onClick={() => setAsking(false)}>Cancelar</Button>
            </div>
          ) : (
            <div>
              <Button onClick={() => setAsking(true)}>Emitir código novo</Button>
            </div>
          )}
        </>
      )}
    </>
  )
}
