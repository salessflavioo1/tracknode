import { describe, expect, it } from 'vitest'
import type { Role } from '../../entities/session'
import { parsePanelRoute } from './routes'

const ID = '11111111-1111-4111-a111-111111111111'

describe('parsePanelRoute', () => {
  it.each<[string, Role, string]>([
    ['/painel', 'ADMIN', 'collections'],
    ['/painel/', 'AUDITOR', 'collections'],
    ['/painel', 'PLATFORM', 'companies'],
    ['/painel/itens', 'PLATFORM', 'unknown'],
    [`/painel/itens/${ID}`, 'AUDITOR', 'item'],
    ['/painel/itens/123', 'ADMIN', 'unknown'],
    [`/painel/modelos/${ID}/gerar`, 'OPERATOR', 'generate'],
    [`/painel/modelos/${ID}/gerar`, 'AUDITOR', 'unknown'],
    [`/painel/modelos/${ID}/gerar/x`, 'ADMIN', 'unknown'],
    [`/painel/grupos/${ID}/novo-modelo`, 'ADMIN', 'new-model'],
    ['/painel/equipe', 'ADMIN', 'team'],
    ['/painel/equipe', 'OPERATOR', 'unknown'],
    ['/painel/ajustes', 'OPERATOR', 'unknown'],
  ])('%s como %s', (path, role, kind) => {
    expect(parsePanelRoute(path, role).kind).toBe(kind)
  })
})
