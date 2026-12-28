import { bool, list, nullable, num, object, record, str, type Decoded } from '../../../shared/lib/decode'

const fields = {
  id: str,
  name: str,
  sku: str,
  origin: nullable(str),
  lotCode: nullable(str),
  description: nullable(str),
  currentStatus: str,
  modelId: nullable(str),
  collection: nullable(str),
  serialNumber: nullable(num),
  editionSize: nullable(num),
  attributes: list(object({ name: str, value: str })),
}
export const decodeItem = object(fields)
export type Item = Decoded<typeof decodeItem>

export const decodeListed = object({
  ...fields,
  lastEvent: nullable(object({ status: str, location: nullable(str), timestamp: str, onChainTxHash: nullable(str) })),
})
export type ListedItem = Decoded<typeof decodeListed>

export const decodeSummary = object({ total: num, byStatus: record(num) })
export type Summary = Decoded<typeof decodeSummary>

export const decodeItemEvent = object({ id: str, status: str, location: nullable(str), description: nullable(str), timestamp: str, onChainTxHash: nullable(str) })
export type ItemEvent = Decoded<typeof decodeItemEvent>

export const decodeOwnership = object({ hasOwner: bool, since: nullable(str), notice: nullable(str), noticeAt: nullable(str) })
export type ItemOwnership = Decoded<typeof decodeOwnership>

export const decodeBatch = object({
  results: list(object({ productId: str, event: nullable(object({ id: str })), error: nullable(object({ code: str, message: str })) })),
})
export type BatchResult = Decoded<typeof decodeBatch>['results'][number]

export const decodeCodes = object({ codes: list(object({ productId: str, sku: str, secretCode: str })) })
export type IssuedCode = Decoded<typeof decodeCodes>['codes'][number]

/** "14 de 50", "320" sem limite, ou null no produto avulso. */
export function numberText(i: Pick<Item, 'serialNumber' | 'editionSize'>): string | null {
  if (i.serialNumber === null) return null
  return i.editionSize === null ? String(i.serialNumber) : `${i.serialNumber} de ${i.editionSize}`
}

export type Situation = 'here' | 'moving' | 'done' | 'cancelled'
export const SITUATIONS: ReadonlyArray<Readonly<{ key: Situation; label: string }>> = [
  { key: 'here', label: 'Na empresa' },
  { key: 'moving', label: 'Em movimento' },
  { key: 'done', label: 'Entregue ou vendido' },
  { key: 'cancelled', label: 'Cancelado' },
]

export function situationOf(status: string): Situation {
  switch (status) {
    case 'IN_TRANSIT':
      return 'moving'
    case 'DELIVERED':
    case 'SOLD':
      return 'done'
    case 'CANCELLED':
      return 'cancelled'
    default:
      return 'here' // criado, em produção, armazenado ou devolvido
  }
}

export function countSituations(s: Summary): Readonly<Record<Situation, number>> {
  const out = { here: 0, moving: 0, done: 0, cancelled: 0 }
  for (const [status, n] of Object.entries(s.byStatus)) out[situationOf(status)] += n
  return out
}

/** Endereço impresso no QR: o mesmo que o app gera. */
export const publicUrl = (origin: string, id: string): string => `${origin}/v/${id.toLowerCase()}`
