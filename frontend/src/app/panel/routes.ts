import type { Role } from '../../entities/session'
import { isUuid } from '../../shared/lib/format'

export type PanelRoute =
  | Readonly<{ kind: 'collections' | 'items' | 'team' | 'settings' | 'companies' | 'unknown' }>
  | Readonly<{ kind: 'collection' | 'new-model' | 'model' | 'edit-model' | 'generate' | 'item'; id: string }>

/** Rota do painel. A conta da plataforma só tem Empresas; Equipe e Ajustes são do administrador. */
export function parsePanelRoute(pathname: string, role: Role): PanelRoute {
  const [, area, id, action, ...rest] = pathname.split('/').filter((p) => p !== '')
  if (role === 'PLATFORM') return area === undefined ? { kind: 'companies' } : { kind: 'unknown' }
  if (area === undefined) return { kind: 'collections' }
  if (id === undefined) {
    if (area === 'itens') return { kind: 'items' }
    if (role === 'ADMIN' && area === 'equipe') return { kind: 'team' }
    if (role === 'ADMIN' && area === 'ajustes') return { kind: 'settings' }
    return { kind: 'unknown' }
  }
  if (!isUuid(id) || rest.length > 0) return { kind: 'unknown' }
  switch (`${area}/${action ?? ''}`) {
    case 'grupos/':
      return { kind: 'collection', id }
    case 'modelos/':
      return { kind: 'model', id }
    case 'itens/':
      return { kind: 'item', id }
  }
  if (role === 'AUDITOR') return { kind: 'unknown' }
  switch (`${area}/${action ?? ''}`) {
    case 'grupos/novo-modelo':
      return { kind: 'new-model', id }
    case 'modelos/editar':
      return { kind: 'edit-model', id }
    case 'modelos/gerar':
      return { kind: 'generate', id }
    default:
      return { kind: 'unknown' }
  }
}
