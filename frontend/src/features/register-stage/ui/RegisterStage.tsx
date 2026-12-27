import { useRef, useState, type FormEvent, type ReactElement } from 'react'
import { offeredStages, stageLabel, type Step } from '../../../entities/company'
import { MAX_STAGE_BATCH, registerStage, useInvalidateItems, type BatchResult, type StageDraft, type StageTarget } from '../../../entities/item'
import { pluralize } from '../../../shared/lib/format'
import { Alert, Button, Failure, Field, Head, useLeaveWarning } from '../../../shared/ui/panel'
import { runBatches } from '../model/run'
import './RegisterStage.css'

export type StageItem = Readonly<{ id: string; sku: string }>
type Props = Readonly<{ items: ReadonlyArray<StageItem>; steps: ReadonlyArray<Step>; backLabel: string; onBack: () => void }>
type Plan = Readonly<{ key: string; draft: StageDraft; left: ReadonlyArray<StageTarget> }>

export function RegisterStage({ items, steps, backLabel, onBack }: Props): ReactElement {
  const [status, setStatus] = useState('')
  const [location, setLocation] = useState('')
  const [description, setDescription] = useState('')
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState<ReadonlyArray<BatchResult>>([])
  const [failure, setFailure] = useState<unknown>(null)
  const plan = useRef<Plan | null>(null)
  const invalidate = useInvalidateItems()
  useLeaveWarning(busy)

  const total = items.length
  const count = pluralize(total, 'item', 'itens')
  const finished = done.length === total
  const partial = done.length > 0 && !finished

  const submit = async (e: FormEvent): Promise<void> => {
    e.preventDefault()
    // Mesmo registro, mesmas chaves: uma resposta perdida não vira evento em dobro. Mudou algo, é outro registro.
    const key = JSON.stringify([status, location, description])
    if (plan.current?.key !== key) {
      plan.current = {
        key,
        draft: { status, location: location.trim(), description: description.trim(), recordedAt: new Date().toISOString() },
        left: items.map((i) => ({ productId: i.id, clientEventId: crypto.randomUUID() })),
      }
    }
    const { draft, left } = plan.current
    const before = done
    setBusy(true)
    setFailure(null)
    const out = await runBatches(left, MAX_STAGE_BATCH, async (part) => {
      const r = await registerStage(draft, part)
      setDone((d) => [...d, ...r])
      return r
    })
    plan.current = { key, draft, left: out.left }
    setDone([...before, ...out.results])
    setFailure(out.failure)
    setBusy(false)
    await invalidate()
  }

  const refused = done.filter((r) => r.error !== null)
  const skuOf = new Map(items.map((i) => [i.id, i.sku]))
  return (
    <>
      <button type="button" className="p-back p-link" onClick={onBack} disabled={busy}>
        <span aria-hidden="true">←</span> {backLabel}
      </button>
      <Head title={`Registrar etapa em ${count}`} />
      <div className="p-split">
        <form className="p-stack" onSubmit={(e) => void submit(e)}>
          <fieldset className="stage__options" disabled={busy || done.length > 0}>
            <legend className="p-label">Etapa</legend>
            {offeredStages(steps).map((s) => (
              <label key={s} className="stage__option">
                <input type="radio" name="etapa" value={s} required checked={status === s} onChange={() => setStatus(s)} />
                {stageLabel(steps, s)}
              </label>
            ))}
          </fieldset>
          {status === 'CANCELLED' && !finished && <Alert warn>Cancelar é definitivo: o item não recebe mais nenhuma etapa e o número não volta.</Alert>}
          <Field label="Local (opcional)" maxLength={200} value={location} onChange={setLocation} disabled={busy || done.length > 0} />
          <Field label="Descrição (opcional)" maxLength={500} value={description} onChange={setDescription} disabled={busy || done.length > 0} />
          <Failure error={failure} />
          {!finished && (
            <div className="p-actions">
              <Button main type="submit" disabled={busy || status === ''}>
                {busy ? `Registrando ${done.length} de ${total}…` : partial ? `Continuar: faltam ${total - done.length}` : `Registrar em ${count}`}
              </Button>
              <Button onClick={onBack} disabled={busy}>
                {partial ? 'Parar aqui' : 'Cancelar'}
              </Button>
            </div>
          )}
        </form>
        {done.length > 0 && !busy && (
          <section className="p-card p-stack" role="status">
            <h2 className="p-title">
              {done.length - refused.length} de {total} registrados
            </h2>
            {refused.length > 0 && (
              <>
                <p className="p-note">{refused.length === 1 ? '1 item não aceitou esta etapa.' : `${refused.length} itens não aceitaram esta etapa.`} Os outros já estão gravados.</p>
                <div className="stage__refused">
                  {refused.map((r) => (
                    <div key={r.productId} className="p-alert p-alert--warn">
                      <strong>{skuOf.get(r.productId)}</strong>
                      <br />
                      {r.error?.message}
                    </div>
                  ))}
                </div>
              </>
            )}
            {finished && (
              <div>
                <Button onClick={onBack}>Voltar</Button>
              </div>
            )}
          </section>
        )}
      </div>
    </>
  )
}
