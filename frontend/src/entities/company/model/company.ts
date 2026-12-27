import { bool, list, object, str, type Decoded } from '../../../shared/lib/decode'
import { EVENT_STATUS_LABEL, labelOf } from '../../../shared/lib/stages'

const decodeStep = object({ status: str, label: str })
export type Step = Decoded<typeof decodeStep>

export const decodeCompany = object({
  id: str,
  name: str,
  active: bool,
  collectionLabel: str,
  itemLabel: str,
  collectionLabelPlural: str,
  itemLabelPlural: str,
  steps: list(decodeStep),
  createdAt: str,
})
export type Company = Decoded<typeof decodeCompany>

/** As que a empresa liga, desliga e renomeia nos Ajustes. */
export const OPTIONAL_STAGES = ['MANUFACTURED', 'PICKED_UP', 'IN_TRANSIT', 'ARRIVED_AT_HUB', 'STORED', 'OUT_FOR_DELIVERY', 'DELIVERED', 'SOLD'] as const
const ALWAYS = ['RETURNED', 'CANCELLED'] as const

/** Nome da etapa para a equipe: o da empresa, ou o padrão. */
export function stageLabel(steps: ReadonlyArray<Step>, status: string): string {
  return steps.find((s) => s.status === status)?.label ?? labelOf(EVENT_STATUS_LABEL, status)
}

/** Etapas oferecidas no registro. Lista vazia = todas; "Criado" nasce com o item e nunca é registrada à mão. */
export function offeredStages(steps: ReadonlyArray<Step>): ReadonlyArray<string> {
  const chosen = OPTIONAL_STAGES.filter((s) => steps.length === 0 || steps.some((x) => x.status === s))
  return [...chosen, ...ALWAYS]
}

/** Status do produto -> etapas que levam a ele (event.transitions no back-end). */
const STAGES_OF: Readonly<Record<string, ReadonlyArray<string>>> = {
  CREATED: ['CREATED'],
  IN_PRODUCTION: ['MANUFACTURED'],
  IN_TRANSIT: ['PICKED_UP', 'IN_TRANSIT', 'ARRIVED_AT_HUB', 'OUT_FOR_DELIVERY'],
  IN_WAREHOUSE: ['STORED'],
  DELIVERED: ['DELIVERED'],
  SOLD: ['SOLD'],
  RETURNED: ['RETURNED'],
  CANCELLED: ['CANCELLED'],
}

/** Opções do filtro. O servidor filtra por status, e várias etapas de transporte caem no mesmo: o nome mostra todas. */
export function statusFilters(steps: ReadonlyArray<Step>): ReadonlyArray<Readonly<{ status: string; label: string }>> {
  const offered = new Set(['CREATED', ...offeredStages(steps)])
  return Object.entries(STAGES_OF).flatMap(([status, stages]) => {
    const labels = stages.filter((s) => offered.has(s)).map((s) => stageLabel(steps, s))
    return labels.length === 0 ? [] : [{ status, label: labels.join(', ') }]
  })
}

export type StageChoice = Readonly<{ status: string; enabled: boolean; label: string }>

export const stageChoices = (steps: ReadonlyArray<Step>): ReadonlyArray<StageChoice> =>
  OPTIONAL_STAGES.map((status) => ({ status, enabled: steps.length === 0 || steps.some((s) => s.status === status), label: stageLabel(steps, status) }))

/** O que gravar. Nome apagado volta ao padrão; o que não está na tela (Devolvido, Cancelado) é mantido. */
export function stepsToSave(choices: ReadonlyArray<StageChoice>, current: ReadonlyArray<Step>): ReadonlyArray<Step> {
  const edited = choices.filter((c) => c.enabled).map((c) => ({ status: c.status, label: c.label.trim() || labelOf(EVENT_STATUS_LABEL, c.status) }))
  const kept = current.filter((s) => !choices.some((c) => c.status === s.status))
  return [...edited, ...kept]
}
