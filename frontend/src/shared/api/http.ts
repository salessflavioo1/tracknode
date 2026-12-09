import { err, ok, type Result } from '../lib/result'

/** Falhas de rede/HTTP como união discriminada; a UI decide o texto de cada uma. */
export type ApiError =
  | { readonly kind: 'not_found' }
  | { readonly kind: 'rate_limited'; readonly retryAfterSeconds: number | null }
  | { readonly kind: 'network' }
  | { readonly kind: 'server'; readonly status: number }
  | { readonly kind: 'invalid_response' }

export const API_BASE = '/api/v1'

/** GET JSON tipado em `unknown`: quem chama valida o formato antes de confiar nos dados. */
export async function getJson(path: string, signal?: AbortSignal): Promise<Result<unknown, ApiError>> {
  let res: Response
  try {
    res = await fetch(`${API_BASE}${path}`, { headers: { Accept: 'application/json' }, credentials: 'omit', ...(signal ? { signal } : {}) })
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e // cancelamento não é falha de rede
    return err({ kind: 'network' })
  }
  if (res.status === 404) return err({ kind: 'not_found' })
  if (res.status === 429) return err({ kind: 'rate_limited', retryAfterSeconds: parseRetryAfter(res.headers.get('Retry-After')) })
  if (!res.ok) return err({ kind: 'server', status: res.status })
  try {
    return ok(await res.json())
  } catch {
    return err({ kind: 'invalid_response' })
  }
}

export function parseRetryAfter(header: string | null): number | null {
  if (header === null) return null
  const n = Number(header)
  return Number.isInteger(n) && n >= 0 ? n : null
}
