import { describe, expect, it } from 'vitest'
import { event } from './fixtures'
import { EVENT_STATUS_LABEL, EVENT_VERDICT, eventsCountLabel, eventTitle, labelOf, PRODUCT_STATUS_LABEL, SEAL_COPY, STAGE_LABEL } from './labels'

// Espelho de event.transitions e product.Status no back-end: se um status novo surgir lá, este teste lembra de rotulá-lo aqui.
const BACKEND_EVENT_STATUS = ['CREATED', 'MANUFACTURED', 'PICKED_UP', 'IN_TRANSIT', 'OUT_FOR_DELIVERY', 'ARRIVED_AT_HUB', 'STORED', 'DELIVERED', 'SOLD', 'RETURNED', 'CANCELLED', 'CLAIMED', 'TRANSFERRED']
const BACKEND_STAGES = ['ORIGIN', 'TRANSPORT', 'RECEIPT', 'DELIVERY', 'EXCEPTION', 'OWNERSHIP']
const BACKEND_PRODUCT_STATUS = ['CREATED', 'IN_PRODUCTION', 'IN_TRANSIT', 'IN_WAREHOUSE', 'DELIVERED', 'SOLD', 'RETURNED', 'CANCELLED']

describe('rótulos cobrem tudo o que o back-end emite', () => {
  it.each([
    ['status de evento', BACKEND_EVENT_STATUS, EVENT_STATUS_LABEL],
    ['etapa', BACKEND_STAGES, STAGE_LABEL],
    ['status de produto', BACKEND_PRODUCT_STATUS, PRODUCT_STATUS_LABEL],
  ])('%s', (_n, keys, table) => {
    for (const k of keys) expect(table[k], k).toBeTruthy()
    expect(Object.keys(table).sort()).toEqual([...keys].sort())
  })
})

describe('labelOf e eventTitle', () => {
  it('valor desconhecido aparece como veio', () => {
    expect(labelOf(STAGE_LABEL, 'NOVA_ETAPA')).toBe('NOVA_ETAPA')
  })
  it('junta etapa e status', () => {
    expect(eventTitle('RECEIPT', 'ARRIVED_AT_HUB')).toBe('Recebimento · Chegou ao centro')
  })
})

describe('textos dos selos dizem o resultado (não dependem de cor)', () => {
  it('cada selo tem título próprio e explicação', () => {
    const titles = Object.values(SEAL_COPY).map((c) => c.title)
    expect(new Set(titles).size).toBe(4)
    expect(SEAL_COPY.INTACT.title).toBe('Íntegro')
    expect(SEAL_COPY.PENDING.title).toBe('Prova pendente')
    expect(SEAL_COPY.TAMPERED.title).toBe('Adulterado')
    for (const c of Object.values(SEAL_COPY)) expect(c.summary.length).toBeGreaterThan(20)
  })
  it('o veredito de cada evento nomeia o resultado', () => {
    expect(EVENT_VERDICT.INTACT).toMatch(/^Íntegro/)
    expect(EVENT_VERDICT.PENDING).toMatch(/^Prova pendente/)
    expect(EVENT_VERDICT.TAMPERED).toMatch(/^Adulterado/)
  })
})

describe('eventsCountLabel', () => {
  const e = (seal: 'INTACT' | 'PENDING' | 'TAMPERED') => event({ seal })
  it.each([
    [[], '0 eventos'],
    [[e('INTACT')], '1 evento'],
    [[e('INTACT'), e('INTACT')], '2 eventos'],
    [[e('INTACT'), e('PENDING')], '2 eventos · 1 pendente'],
    [[e('PENDING'), e('PENDING'), e('INTACT')], '3 eventos · 2 pendentes'],
    [[e('TAMPERED'), e('INTACT')], '2 eventos · 1 adulterado'],
    [[e('TAMPERED'), e('PENDING'), e('INTACT')], '3 eventos · 1 adulterado · 1 pendente'],
  ])('%j -> %s', (events, want) => expect(eventsCountLabel(events)).toBe(want))
})
