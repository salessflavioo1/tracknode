import { describe, expect, it } from 'vitest'
import { offeredStages, stageChoices, stageLabel, statusFilters, stepsToSave } from './company'

const steps = [
  { status: 'STORED', label: 'No ateliê' },
  { status: 'IN_TRANSIT', label: 'A caminho' },
]

describe('etapas da empresa', () => {
  it('oferece só as escolhidas, com Devolvido e Cancelado sempre', () => {
    expect(offeredStages(steps)).toEqual(['IN_TRANSIT', 'STORED', 'RETURNED', 'CANCELLED'])
    expect(offeredStages([])).toHaveLength(10)
  })
  it('nome da empresa ou o padrão', () => {
    expect(stageLabel(steps, 'STORED')).toBe('No ateliê')
    expect(stageLabel(steps, 'SOLD')).toBe('Vendido')
  })
  it('o filtro junta as etapas que caem no mesmo status', () => {
    expect(statusFilters(steps)).toContainEqual({ status: 'IN_TRANSIT', label: 'A caminho' })
    expect(statusFilters([])).toContainEqual({ status: 'IN_TRANSIT', label: 'Coletado, Em trânsito, Chegou ao centro, Saiu para entrega' })
    expect(statusFilters(steps).map((s) => s.status)).not.toContain('SOLD')
  })
  it('grava as marcadas, devolve o nome padrão ao apagado e mantém o que a tela não mostra', () => {
    const current = [...steps, { status: 'RETURNED', label: 'Troca' }]
    const choices = stageChoices(current).map((c) => (c.status === 'STORED' ? { ...c, label: '  ' } : c))
    expect(stepsToSave(choices, current)).toEqual([
      { status: 'IN_TRANSIT', label: 'A caminho' },
      { status: 'STORED', label: 'Armazenado' },
      { status: 'RETURNED', label: 'Troca' },
    ])
  })
})
