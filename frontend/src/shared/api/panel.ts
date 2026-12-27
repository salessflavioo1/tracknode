import type { Decoder } from '../lib/decode'
import { err, ok, type Result } from '../lib/result'
import { API_BASE, parseRetryAfter } from './http'

/** Falhas das rotas autenticadas. `rejected` traz o motivo que o servidor já escreveu para a pessoa. */
export type PanelError =
  | { readonly kind: 'signed_out' }
  | { readonly kind: 'account_changed' }
  | { readonly kind: 'rejected'; readonly status: number; readonly code: string; readonly message: string }
  | { readonly kind: 'rate_limited'; readonly retryAfterSeconds: number | null }
  | { readonly kind: 'network' }
  | { readonly kind: 'server' }
  | { readonly kind: 'invalid_response' }

export function errorText(e: PanelError): string {
  switch (e.kind) {
    case 'signed_out':
      return 'Sua sessão terminou. Entre de novo.'
    case 'account_changed':
      return 'Outra conta entrou neste navegador. Nada foi gravado: confira a conta e repita.'
    case 'rejected':
      return e.message.charAt(0).toUpperCase() + e.message.slice(1)
    case 'rate_limited':
      return e.retryAfterSeconds === null ? 'Muitas tentativas. Espere um pouco.' : `Muitas tentativas. Espere ${e.retryAfterSeconds} s.`
    case 'network':
      return 'Sem conexão com o servidor. Confira a internet e tente de novo.'
    case 'server':
    case 'invalid_response':
      return 'O servidor não respondeu como esperado. Tente de novo em instantes.'
  }
}

/** Para o TanStack Query, que trabalha com exceções. */
export class PanelFailure extends Error {
  constructor(readonly error: PanelError) {
    super(errorText(error))
  }
}

/** Falha que pode passar sozinha: vale tentar de novo. */
export const isPassing = (e: unknown): boolean => e instanceof PanelFailure && (e.error.kind === 'network' || e.error.kind === 'server')

export const failureText = (e: unknown): string => (e instanceof PanelFailure ? e.message : errorText({ kind: 'server' }))

export type Page<T> = Readonly<{ value: T; nextCursor: string | null }>
type Method = 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'

// O access token vive só na memória desta página (decisão sessao-do-painel). O refresh está num cookie que o
// JavaScript não lê.
let accessToken: string | null = null
let accountId: string | null = null
let onSignedOut: () => void = () => {}
let onRenewed: (session: unknown) => void = () => {}
let renewing: Promise<Result<unknown, PanelError>> | null = null

export const setAccessToken = (t: string | null, account: string | null = null): void => {
  accessToken = t
  accountId = account
}
export const setSignedOutHandler = (f: () => void): void => {
  onSignedOut = f
}

/** Chamado a cada renovação: outra aba pode ter entrado com outra conta, e a tela precisa acompanhar o cookie. */
export const setRenewedHandler = (f: (session: unknown) => void): void => {
  onRenewed = f
}

async function send(method: Method, path: string, body: unknown, withToken: boolean, signal?: AbortSignal): Promise<Result<Response, PanelError>> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  const file = body instanceof Blob // arquivo vai como está; o resto é JSON
  if (body !== undefined) headers['Content-Type'] = file ? body.type : 'application/json'
  if (withToken && accessToken !== null) headers['Authorization'] = `Bearer ${accessToken}`
  try {
    return ok(
      await fetch(`${API_BASE}${path}`, {
        method,
        headers,
        credentials: 'same-origin',
        ...(body !== undefined && { body: file ? body : JSON.stringify(body) }),
        ...(signal && { signal }),
      }),
    )
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e // cancelamento não é falha de rede
    return err({ kind: 'network' })
  }
}

async function failureOf(res: Response): Promise<PanelError> {
  if (res.status === 429) return { kind: 'rate_limited', retryAfterSeconds: parseRetryAfter(res.headers.get('Retry-After')) }
  if (res.status >= 500) return { kind: 'server' }
  try {
    const { error } = (await res.json()) as { error?: { code?: unknown; message?: unknown } }
    if (typeof error?.code === 'string' && typeof error.message === 'string') {
      return { kind: 'rejected', status: res.status, code: error.code, message: error.message }
    }
  } catch {
    // corpo fora do formato: cai no caso geral
  }
  return { kind: 'invalid_response' }
}

/** Rotas de sessão: usam o cookie, não o token. */
export async function sessionCall(route: 'login' | 'refresh' | 'logout', body?: unknown): Promise<Result<unknown, PanelError>> {
  const res = await send('POST', `/auth/panel/${route}`, body, false)
  if (!res.ok) return res
  if (!res.value.ok) return err(await failureOf(res.value))
  if (res.value.status === 204) return ok(null)
  try {
    return ok((await res.value.json()) as unknown)
  } catch {
    return err({ kind: 'invalid_response' })
  }
}

/** Uma troca de cookie por vez, também entre abas (Web Locks): entrar, renovar e sair nunca se cruzam. */
export function oneAtATime<T>(run: () => Promise<T>): Promise<T> {
  const locks = (globalThis.navigator as Navigator | undefined)?.locks as LockManager | undefined
  return locks === undefined ? run() : (locks.request('tracknode-sessao', run) as Promise<T>)
}

/**
 * Renova a sessão. O refresh é de uso único, e apresentar um já usado encerra a sessão: por isso há uma renovação por
 * vez. A aba que esperou manda o cookie que a outra acabou de receber.
 */
export function renewSession(): Promise<Result<unknown, PanelError>> {
  if (renewing === null) {
    const run = async (): Promise<Result<unknown, PanelError>> => {
      const res = await sessionCall('refresh')
      const session = res.ok ? (res.value as { accessToken?: unknown; user?: { id?: unknown } } | null) : null
      if (typeof session?.accessToken === 'string') setAccessToken(session.accessToken, typeof session.user?.id === 'string' ? session.user.id : null)
      if (res.ok) onRenewed(res.value)
      return res
    }
    renewing = oneAtATime(run).finally(() => {
      renewing = null
    })
  }
  return renewing
}

/** Pedido autenticado: valida o corpo e, com o token vencido, renova a sessão e repete uma vez. */
export async function call<T>(method: Method, path: string, decode: Decoder<T>, body?: unknown, signal?: AbortSignal): Promise<Result<Page<T>, PanelError>> {
  const account = accountId
  let res = await send(method, path, body, true, signal)
  if (res.ok && res.value.status === 401) {
    const renewed = await renewSession()
    if (!renewed.ok && renewed.error.kind !== 'rejected') return renewed // rede fora: a sessão pode estar boa
    // Outra aba entrou com outra conta: repetir gravaria na conta (e talvez na empresa) errada.
    if (renewed.ok && accountId !== account) return err({ kind: 'account_changed' })
    if (renewed.ok) res = await send(method, path, body, true, signal)
    if (res.ok && res.value.status === 401) {
      accessToken = null
      onSignedOut()
      return err({ kind: 'signed_out' })
    }
  }
  if (!res.ok) return res
  if (!res.value.ok) return err(await failureOf(res.value))
  let raw: unknown
  try {
    raw = await res.value.json()
  } catch {
    return err({ kind: 'invalid_response' })
  }
  const value = decode(raw)
  return value === undefined ? err({ kind: 'invalid_response' }) : ok({ value, nextCursor: res.value.headers.get('X-Next-Cursor') })
}

/** Versão que lança PanelFailure, para queryFn e mutationFn. */
export async function request<T>(method: Method, path: string, decode: Decoder<T>, body?: unknown, signal?: AbortSignal): Promise<T> {
  return (await requestPage(method, path, decode, body, signal)).value
}

export async function requestPage<T>(method: Method, path: string, decode: Decoder<T>, body?: unknown, signal?: AbortSignal): Promise<Page<T>> {
  const res = await call(method, path, decode, body, signal)
  if (!res.ok) throw new PanelFailure(res.error)
  return res.value
}

/** Monta "?a=1&b=2" só com o que foi preenchido. */
export function queryString(params: Readonly<Record<string, string | number | null | undefined>>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v !== null && v !== undefined && v !== '') q.set(k, String(v))
  const s = q.toString()
  return s === '' ? '' : `?${s}`
}
