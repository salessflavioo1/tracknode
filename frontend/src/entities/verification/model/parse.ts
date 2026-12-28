import { err, ok, type Result } from '../../../shared/lib/result'
import type { EventSeal, Ownership, Seal, VerificationReport, VerifiedEvent, ProductInfo } from './types'

type Obj = Readonly<Record<string, unknown>>

const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const str = (v: unknown): string | undefined => (typeof v === 'string' ? v : undefined)
const bool = (v: unknown): boolean | undefined => (typeof v === 'boolean' ? v : undefined)
const num = (v: unknown): number | undefined => (typeof v === 'number' && Number.isFinite(v) ? v : undefined)
const strOrNull = (v: unknown): string | null | undefined => (v === null ? null : str(v))

const SEALS: ReadonlyArray<Seal> = ['INTACT', 'PENDING', 'TAMPERED', 'NONE']
const EVENT_SEALS: ReadonlyArray<EventSeal> = ['INTACT', 'PENDING', 'TAMPERED']

/** Campos das fases 3 e 4: ausente conta como null, para a página abrir com um servidor ainda na versão anterior. */
const optional = <T>(v: unknown, read: (v: unknown) => T | undefined): T | null | undefined => (v === null || v === undefined ? null : read(v))

function parseAttributes(v: unknown): ProductInfo['attributes'] | undefined {
  if (!Array.isArray(v)) return undefined
  const out = v.map((a: unknown) => (isObj(a) && typeof a['name'] === 'string' && typeof a['value'] === 'string' ? { name: a['name'], value: a['value'] } : undefined))
  return out.every((a) => a !== undefined) ? out : undefined
}

function parseOwnership(v: unknown): Ownership | undefined {
  if (!isObj(v)) return undefined
  const hasOwner = bool(v['hasOwner']), notice = strOrNull(v['notice']), noticeAt = strOrNull(v['noticeAt'])
  if (hasOwner === undefined || noticeAt === undefined || (notice !== null && notice !== 'LOST' && notice !== 'STOLEN')) return undefined
  return { hasOwner, notice, noticeAt }
}

const photoPath = (v: unknown): string | undefined => {
  const s = str(v)
  return s?.startsWith('/api/v1/public/photos/') === true ? s : undefined
}

function parseProduct(v: unknown): ProductInfo | undefined {
  if (!isObj(v)) return undefined
  const id = str(v['id']), name = str(v['name']), sku = str(v['sku']), status = str(v['status'])
  const origin = strOrNull(v['origin']), lotCode = strOrNull(v['lotCode']), description = strOrNull(v['description'])
  if (id === undefined || name === undefined || sku === undefined || status === undefined) return undefined
  if (origin === undefined || lotCode === undefined || description === undefined) return undefined
  const companyName = optional(v['companyName'], str), collection = optional(v['collection'], str), photoUrl = optional(v['photoUrl'], photoPath)
  const serialNumber = optional(v['serialNumber'], num), editionSize = optional(v['editionSize'], num), attributes = optional(v['attributes'], parseAttributes), ownership = optional(v['ownership'], parseOwnership)
  if (companyName === undefined || collection === undefined || photoUrl === undefined) return undefined
  if (serialNumber === undefined || editionSize === undefined || attributes === undefined || ownership === undefined) return undefined
  return { id, name, sku, origin, lotCode, description, status, companyName, collection, serialNumber, editionSize, attributes: attributes ?? [], photoUrl, ownership }
}

function parseEvent(v: unknown): VerifiedEvent | undefined {
  if (!isObj(v)) return undefined
  const id = str(v['id']), status = str(v['status']), stage = str(v['stage']), timestamp = str(v['timestamp'])
  const proofHash = str(v['proofHash']), seal = str(v['seal'])
  const location = strOrNull(v['location']), description = strOrNull(v['description']), onChainTxHash = strOrNull(v['onChainTxHash'])
  const localMatches = bool(v['localMatches']), onChainChecked = bool(v['onChainChecked']), onChainMatches = bool(v['onChainMatches'])
  if (id === undefined || status === undefined || stage === undefined || timestamp === undefined || proofHash === undefined) return undefined
  if (location === undefined || description === undefined || onChainTxHash === undefined) return undefined
  if (localMatches === undefined || onChainChecked === undefined || onChainMatches === undefined) return undefined
  if (seal === undefined || !EVENT_SEALS.includes(seal as EventSeal)) return undefined

  const lat = v['latitude'], lon = v['longitude']
  let coordinates: VerifiedEvent['coordinates'] = null
  if (lat !== null && lat !== undefined) {
    const latitude = num(lat), longitude = num(lon)
    if (latitude === undefined || longitude === undefined) return undefined
    coordinates = { latitude, longitude }
  }
  return { id, status, stage, location, description, timestamp, coordinates, proofHash, onChainTxHash, seal: seal as EventSeal, localMatches, onChainChecked, onChainMatches }
}

/** Valida o JSON da API antes de a UI confiar nele: formato inesperado vira falha, não tela quebrada. */
export function parseReport(raw: unknown): Result<VerificationReport, 'invalid'> {
  if (!isObj(raw)) return err('invalid')
  const product = parseProduct(raw['product'])
  const seal = str(raw['seal']), checkedAt = str(raw['checkedAt'])
  const rawEvents = raw['events']
  if (product === undefined || seal === undefined || checkedAt === undefined || !SEALS.includes(seal as Seal) || !Array.isArray(rawEvents)) return err('invalid')
  const events: VerifiedEvent[] = []
  for (const e of rawEvents) {
    const parsed = parseEvent(e)
    if (parsed === undefined) return err('invalid')
    events.push(parsed)
  }
  // Ausente conta como null: a página segue sem o link do explorador em vez de falhar.
  const chainId = num(raw['chainId']) ?? null
  return ok({ product, seal: seal as Seal, checkedAt, chainId, events })
}
