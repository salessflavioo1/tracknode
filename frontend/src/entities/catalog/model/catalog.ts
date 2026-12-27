import { bool, list, nullable, num, object, str, type Decoded } from '../../../shared/lib/decode'

export const decodeCollection = object({ id: str, name: str, description: nullable(str), archived: bool })
export type Collection = Decoded<typeof decodeCollection>

export const decodeAttribute = object({ name: str, value: str })
export type Attribute = Decoded<typeof decodeAttribute>

export const decodeModel = object({
  id: str,
  collectionId: str,
  name: str,
  code: str,
  origin: nullable(str),
  description: nullable(str),
  editionSize: nullable(num),
  attributes: list(decodeAttribute),
  generatedCount: num,
  photoUrl: nullable(str),
})
export type Model = Decoded<typeof decodeModel>

export const decodeGenerated = object({
  firstSerial: num,
  quantity: num,
  items: list(object({ id: str, sku: str, serialNumber: num, secretCode: nullable(str) })),
})
export type Generated = Decoded<typeof decodeGenerated>

/** O cadastro faz parte da prova de cada item, então trava no primeiro gerado. */
export const isLocked = (m: Model): boolean => m.generatedCount > 0

export type Progress = Readonly<{ generated: number; planned: number | null }>

/** Soma dos modelos. Basta um sem limite para o total não ter fim. */
export function progressOf(models: ReadonlyArray<Model>): Progress {
  return {
    generated: models.reduce((n, m) => n + m.generatedCount, 0),
    planned: models.some((m) => m.editionSize === null) ? null : models.reduce((n, m) => n + (m.editionSize ?? 0), 0),
  }
}

export const MAX_BATCH = 500

/** Quantos ainda cabem num pedido de geração. */
export const remaining = (m: Model): number => (m.editionSize === null ? MAX_BATCH : Math.min(MAX_BATCH, Math.max(0, m.editionSize - m.generatedCount)))

/** Mesmo formato do servidor: CÓDIGO-0001. */
export const itemCode = (code: string, serial: number): string => `${code}-${String(serial).padStart(4, '0')}`

/** "01", "07", "112": dois dígitos ou mais. */
export const serialText = (n: number): string => String(n).padStart(2, '0')

/** Linhas em branco somem; linha pela metade é erro de preenchimento. */
export function cleanAttributes(rows: ReadonlyArray<Attribute>): ReadonlyArray<Attribute> | null {
  const filled = rows.map((r) => ({ name: r.name.trim(), value: r.value.trim() })).filter((r) => r.name !== '' || r.value !== '')
  return filled.every((r) => r.name !== '' && r.value !== '') ? filled : null
}
