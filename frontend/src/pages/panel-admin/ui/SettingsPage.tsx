import { useState, type FormEvent, type ReactElement } from 'react'
import { stageChoices, stepsToSave, useSaveSettings, type Company, type StageChoice } from '../../../entities/company'
import { EVENT_STATUS_LABEL, labelOf } from '../../../shared/lib/stages'
import { Alert, Button, Failure, Field, Head } from '../../../shared/ui/panel'
import './admin.css'

export function SettingsPage({ company }: Readonly<{ company: Company }>): ReactElement {
  const [group, setGroup] = useState(company.collectionLabel)
  const [groups, setGroups] = useState(company.collectionLabelPlural)
  const [item, setItem] = useState(company.itemLabel)
  const [items, setItems] = useState(company.itemLabelPlural)
  const [choices, setChoices] = useState(() => stageChoices(company.steps))
  const save = useSaveSettings()
  const none = choices.every((c) => !c.enabled)

  const set = (status: string, patch: Partial<StageChoice>): void => {
    save.reset()
    setChoices((cs) => cs.map((c) => (c.status === status ? { ...c, ...patch } : c)))
  }
  const submit = (e: FormEvent): void => {
    e.preventDefault()
    save.mutate({ collectionLabel: group, collectionLabelPlural: groups, itemLabel: item, itemLabelPlural: items, steps: stepsToSave(choices, company.steps) })
  }
  const limits = { required: true, maxLength: 40 }
  return (
    <>
      <Head title="Ajustes" />
      <form className="p-split p-split--even" onSubmit={submit}>
        <section className="p-stack">
          <div>
            <h2 className="p-h2">Como sua empresa chama</h2>
            <p className="p-note">Aparece no menu e nos títulos do painel e do aplicativo.</p>
          </div>
          <div className="pair">
            <Field label="O agrupador" {...limits} value={group} onChange={setGroup} />
            <Field label="No plural" {...limits} value={groups} onChange={setGroups} />
          </div>
          <div className="pair">
            <Field label="O item" {...limits} value={item} onChange={setItem} />
            <Field label="No plural" {...limits} value={items} onChange={setItems} />
          </div>
          <p className="p-note">Outros exemplos: Safra e Garrafa, Linha e Unidade, Lote e Caixa.</p>
          <Failure error={save.error} />
          {none && <Alert warn>Marque pelo menos uma etapa.</Alert>}
          <div className="p-actions">
            <Button main type="submit" disabled={save.isPending || none}>
              Salvar ajustes
            </Button>
            {save.isSuccess && (
              <span className="p-note" role="status">
                Ajustes salvos.
              </span>
            )}
          </div>
        </section>
        <section className="p-card p-stack">
          <div>
            <h2 className="p-h2">Etapas que a equipe usa</h2>
            <p className="p-note">Marque as que fazem sentido e dê o nome que preferir.</p>
          </div>
          <div className="stages">
            {choices.map((c) => {
              const standard = labelOf(EVENT_STATUS_LABEL, c.status)
              return (
                <div key={c.status}>
                  <label className="p-check">
                    <input type="checkbox" checked={c.enabled} onChange={(e) => set(c.status, { enabled: e.target.checked })} />
                    {standard}
                  </label>
                  <input className="p-input" aria-label={`Nome de ${standard}`} maxLength={40} disabled={!c.enabled} value={c.label} onChange={(e) => set(c.status, { label: e.target.value })} />
                </div>
              )
            })}
          </div>
          <p className="p-note">Criado, Devolvido e Cancelado ficam sempre disponíveis. A página pública mostra o nome padrão.</p>
        </section>
      </form>
    </>
  )
}
