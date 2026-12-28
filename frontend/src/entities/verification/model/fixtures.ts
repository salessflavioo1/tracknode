import type { VerificationReport, VerifiedEvent } from './types'

/** Dados de teste no formato exato do JSON da API (docs/api.md). */
export const eventJson = (over: Record<string, unknown> = {}): Record<string, unknown> => ({
  id: 'e1',
  status: 'STORED',
  stage: 'RECEIPT',
  location: 'CD São Luís, rua C, nível 3',
  description: null,
  timestamp: '2026-12-05T11:20:00.123456Z',
  latitude: null,
  longitude: null,
  proofHash: '9f3a1c0123456789abcdef0123456789abcdef0123456789abcdef0123e07b52',
  onChainTxHash: '0x4be2d80123456789abcdef0123456789abcdef0123456789abcdef0123a91c03',
  seal: 'INTACT',
  localMatches: true,
  onChainChecked: true,
  onChainMatches: true,
  ...over,
})

export const reportJson = (over: Record<string, unknown> = {}): Record<string, unknown> => ({
  product: { id: '11111111-1111-4111-a111-111111111111', name: 'Café especial torrado 250 g', sku: '7891000100011', origin: 'Patrocínio, MG', lotCode: 'L2026-11A', description: null, status: 'IN_WAREHOUSE' },
  seal: 'INTACT',
  checkedAt: '2026-12-05T14:32:10.000000Z',
  chainId: 11155111,
  events: [eventJson()],
  ...over,
})

/** Item numerado de uma empresa, com foto. */
export const itemJson = (over: Record<string, unknown> = {}): Record<string, unknown> => ({
  id: '11111111-1111-4111-a111-111111111111', name: 'Jaqueta X', sku: 'JAQX-0007', origin: 'São Paulo, SP', lotCode: null, description: 'Alfaiataria em sarja, com forro de lã.', status: 'SOLD',
  companyName: 'Ateliê Norte', collection: 'Coleção Inverno', serialNumber: 7, editionSize: 50,
  attributes: [{ name: 'Tecido', value: 'Sarja 100% algodão' }, { name: 'Tamanho', value: 'G' }],
  photoUrl: '/api/v1/public/photos/22222222-2222-4222-a222-222222222222', ...over,
})

export const event = (over: Partial<VerifiedEvent> = {}): VerifiedEvent => ({
  id: 'e1', status: 'STORED', stage: 'RECEIPT', location: null, description: null, timestamp: '2026-12-05T11:20:00.000000Z',
  coordinates: null, proofHash: 'a'.repeat(64), onChainTxHash: '0x' + 'b'.repeat(64), seal: 'INTACT', localMatches: true, onChainChecked: true, onChainMatches: true, ...over,
})

export const report = (over: Partial<VerificationReport> = {}): VerificationReport => ({
  product: { id: 'p1', name: 'Café', sku: '1', origin: null, lotCode: null, description: null, status: 'CREATED', companyName: null, collection: null, serialNumber: null, editionSize: null, attributes: [], photoUrl: null, ownership: null },
  seal: 'INTACT', checkedAt: '2026-12-05T14:32:10.000000Z', chainId: 11155111, events: [event()], ...over,
})
