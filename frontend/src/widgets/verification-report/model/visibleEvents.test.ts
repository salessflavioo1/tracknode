import { describe, expect, it } from 'vitest'
import { event } from '../../../entities/verification/model/fixtures'
import type { EventSeal } from '../../../entities/verification'
import { eventWindow } from './visibleEvents'

const list = (...seals: EventSeal[]) => seals.map((seal, i) => event({ id: `e${i}`, seal }))

describe('eventWindow', () => {
  it('até 3 eventos aparecem todos e não há o que expandir', () => {
    const w = eventWindow(list('INTACT', 'INTACT', 'INTACT'), false)
    expect(w).toMatchObject({ hiddenCount: 0, canExpand: false })
    expect(w.visible).toHaveLength(3)
  })
  it('eventos antigos íntegros ficam recolhidos', () => {
    const w = eventWindow(list('INTACT', 'INTACT', 'INTACT', 'INTACT', 'INTACT', 'INTACT'), false)
    expect(w.visible.map((e) => e.id)).toEqual(['e0', 'e1', 'e2'])
    expect(w).toMatchObject({ hiddenCount: 3, canExpand: true })
  })
  it('expandido mostra tudo', () => {
    const w = eventWindow(list('INTACT', 'INTACT', 'INTACT', 'INTACT'), true)
    expect(w.visible).toHaveLength(4)
    expect(w.canExpand).toBe(false)
  })
  it.each(['PENDING', 'TAMPERED'] as const)('nunca esconde evento antigo %s (falsa tranquilidade)', (bad) => {
    const w = eventWindow(list('INTACT', 'INTACT', 'INTACT', 'INTACT', bad, 'INTACT'), false)
    expect(w.visible).toHaveLength(6)
    expect(w).toMatchObject({ hiddenCount: 0, canExpand: false })
  })
  it('problema nos 3 mais recentes não impede de recolher os antigos íntegros', () => {
    const w = eventWindow(list('TAMPERED', 'INTACT', 'INTACT', 'INTACT', 'INTACT'), false)
    expect(w.visible).toHaveLength(3)
    expect(w.canExpand).toBe(true)
  })
})
