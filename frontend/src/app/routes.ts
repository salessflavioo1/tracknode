import { isUuid } from '../shared/lib/format'

export type Route =
  | Readonly<{ kind: 'home' }>
  /** /painel e tudo abaixo: a equipe da empresa, carregada à parte. */
  | Readonly<{ kind: 'panel' }>
  | Readonly<{ kind: 'privacy' }>
  | Readonly<{ kind: 'verify'; productId: string }>
  /** Caminho de QR com id que não é UUID (impresso errado ou adulterado) ou rota desconhecida. */
  | Readonly<{ kind: 'unknown' }>

/** /v/{uuid} é o endereço impresso no QR. Qualquer outro caminho não consulta o servidor. */
export function parseRoute(pathname: string): Route {
  const parts = pathname.split('/').filter((p) => p !== '')
  if (parts.length === 0) return { kind: 'home' }
  if (parts[0] === 'painel') return { kind: 'panel' }
  if (parts.length === 1 && parts[0] === 'privacidade') return { kind: 'privacy' }
  if (parts.length === 2 && parts[0] === 'v') {
    const id = parts[1] ?? ''
    return isUuid(id) ? { kind: 'verify', productId: id.toLowerCase() } : { kind: 'unknown' }
  }
  return { kind: 'unknown' }
}
