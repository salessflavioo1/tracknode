import type { EventSeal, Seal } from './types'

/** Etapas e status do backend (event.transitions) em português, como no app. */
export const STAGE_LABEL: Readonly<Record<string, string>> = {
  ORIGIN: 'Origem',
  TRANSPORT: 'Transporte',
  RECEIPT: 'Recebimento',
  DELIVERY: 'Entrega',
  EXCEPTION: 'Exceção',
}

export const EVENT_STATUS_LABEL: Readonly<Record<string, string>> = {
  CREATED: 'Criado',
  MANUFACTURED: 'Fabricado',
  PICKED_UP: 'Coletado',
  IN_TRANSIT: 'Em trânsito',
  ARRIVED_AT_HUB: 'Chegou ao centro',
  STORED: 'Armazenado',
  OUT_FOR_DELIVERY: 'Saiu para entrega',
  DELIVERED: 'Entregue',
  SOLD: 'Vendido',
  RETURNED: 'Devolvido',
  CANCELLED: 'Cancelado',
}

export const PRODUCT_STATUS_LABEL: Readonly<Record<string, string>> = {
  CREATED: 'Criado',
  IN_PRODUCTION: 'Em produção',
  IN_TRANSIT: 'Em trânsito',
  IN_WAREHOUSE: 'Em armazém',
  DELIVERED: 'Entregue',
  SOLD: 'Vendido',
  RETURNED: 'Devolvido',
  CANCELLED: 'Cancelado',
}

/** Valor desconhecido aparece como veio, nunca como "undefined". */
export const labelOf = (table: Readonly<Record<string, string>>, key: string): string => table[key] ?? key

export const eventTitle = (stage: string, status: string): string => `${labelOf(STAGE_LABEL, stage)} · ${labelOf(EVENT_STATUS_LABEL, status)}`

export type SealCopy = Readonly<{ title: string; summary: string }>

/** O texto diz o resultado; a cor só reforça (requisito de acessibilidade do projeto). */
export const SEAL_COPY: Readonly<Record<Seal, SealCopy>> = {
  INTACT: {
    title: 'Íntegro',
    summary: 'Os dados de todos os eventos conferem com a prova gravada e com o registro na Ethereum. Nada foi alterado desde que cada evento aconteceu.',
  },
  PENDING: {
    title: 'Prova pendente',
    summary:
      'Os dados conferem com a prova gravada pelo TrackNode. A confirmação na Ethereum ainda não foi feita porque a rede está indisponível. O registro será tentado de novo automaticamente.',
  },
  TAMPERED: {
    title: 'Adulterado',
    summary:
      'Os dados atuais de um evento não conferem com a prova gravada. A informação foi alterada depois do registro. Não aceite nem revenda este produto até esclarecer com quem o forneceu.',
  },
  NONE: {
    title: 'Sem eventos',
    summary: 'Este produto ainda não tem eventos registrados, então não há o que verificar.',
  },
}

export const EVENT_VERDICT: Readonly<Record<EventSeal, string>> = {
  INTACT: 'Íntegro · prova e registro conferem',
  PENDING: 'Prova pendente · aguardando a Ethereum',
  TAMPERED: 'Adulterado · os dados não conferem com a prova',
}

/** "6 eventos · 1 pendente" / "3 eventos · 1 adulterado". */
export function eventsCountLabel(events: ReadonlyArray<{ readonly seal: EventSeal }>): string {
  const n = events.length
  const base = `${n} ${n === 1 ? 'evento' : 'eventos'}`
  const tampered = events.filter((e) => e.seal === 'TAMPERED').length
  const pending = events.filter((e) => e.seal === 'PENDING').length
  const flags = [
    tampered > 0 ? `${tampered} ${tampered === 1 ? 'adulterado' : 'adulterados'}` : null,
    pending > 0 ? `${pending} ${pending === 1 ? 'pendente' : 'pendentes'}` : null,
  ].filter((f) => f !== null)
  return flags.length === 0 ? base : `${base} · ${flags.join(' · ')}`
}
