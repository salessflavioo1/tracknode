export type Seal = 'INTACT' | 'PENDING' | 'TAMPERED' | 'NONE'
/** Selo de um evento: nunca NONE (sem eventos não há o que selar). */
export type EventSeal = Exclude<Seal, 'NONE'>

/** O que a página diz sobre o dono: se existe e o que ele avisou. Nunca quem é. */
export type Ownership = Readonly<{ hasOwner: boolean; notice: 'LOST' | 'STOLEN' | null; noticeAt: string | null }>

export type ProductInfo = Readonly<{
  id: string
  name: string
  sku: string
  origin: string | null
  lotCode: string | null
  description: string | null
  status: string
  companyName: string | null
  collection: string | null
  serialNumber: number | null
  editionSize: number | null
  attributes: ReadonlyArray<Readonly<{ name: string; value: string }>>
  /** Caminho no nosso servidor; null sem foto. */
  photoUrl: string | null
  /** null = o servidor não conseguiu consultar. */
  ownership: Ownership | null
}>

export type Coordinates = Readonly<{ latitude: number; longitude: number }>

export type VerifiedEvent = Readonly<{
  id: string
  status: string
  stage: string
  location: string | null
  description: string | null
  timestamp: string
  coordinates: Coordinates | null
  proofHash: string
  onChainTxHash: string | null
  seal: EventSeal
  localMatches: boolean
  onChainChecked: boolean
  onChainMatches: boolean
}>

export type VerificationReport = Readonly<{
  product: ProductInfo
  seal: Seal
  checkedAt: string
  /** Rede das provas on-chain; null com a blockchain desligada. */
  chainId: number | null
  /** Mais recente primeiro. */
  events: ReadonlyArray<VerifiedEvent>
}>
