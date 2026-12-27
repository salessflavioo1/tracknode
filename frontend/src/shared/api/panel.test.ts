import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { object, str } from '../lib/decode'
import { call, queryString, setAccessToken, setRenewedHandler, setSignedOutHandler } from './panel'

const json = (status: number, body: unknown): Response => new Response(JSON.stringify(body), { status })
const unauthorized = (): Response => json(401, { error: { code: 'unauthorized', message: 'x' } })
const thing = object({ name: str })
const signedOut = vi.fn()

function server(handler: (path: string, auth: string | undefined) => Response) {
  const f = vi.fn((url: string, init: RequestInit) => Promise.resolve(handler(url.replace('/api/v1', ''), (init.headers as Record<string, string>)['Authorization'])))
  vi.stubGlobal('fetch', f)
  return f
}

beforeEach(() => {
  setAccessToken('velho')
  setSignedOutHandler(signedOut)
  setRenewedHandler(() => {})
})
afterEach(() => {
  vi.unstubAllGlobals()
  signedOut.mockReset()
})

describe('call', () => {
  it('token vencido: renova uma vez só, mesmo com pedidos ao mesmo tempo, e repete cada um', async () => {
    const f = server((path, auth) => (path === '/auth/panel/refresh' ? json(200, { accessToken: 'novo' }) : auth === 'Bearer novo' ? json(200, { name: path }) : unauthorized()))
    const [a, b] = await Promise.all([call('GET', '/a', thing), call('GET', '/b', thing)])
    expect([a, b]).toEqual([
      { ok: true, value: { value: { name: '/a' }, nextCursor: null } },
      { ok: true, value: { value: { name: '/b' }, nextCursor: null } },
    ])
    expect(f.mock.calls.filter(([u]) => u.endsWith('/refresh'))).toHaveLength(1)
  })
  it('outra conta entrou em outra aba: não repete a gravação com ela', async () => {
    setAccessToken('velho', 'ana')
    const f = server((path) => (path === '/auth/panel/refresh' ? json(200, { accessToken: 'novo', user: { id: 'bia' } }) : unauthorized()))
    expect(await call('PATCH', '/company', thing, { itemLabel: 'Peça' })).toEqual({ ok: false, error: { kind: 'account_changed' } })
    expect(f.mock.calls.filter(([u]) => u.endsWith('/company'))).toHaveLength(1)
  })
  it('a mesma conta renovada repete a gravação', async () => {
    setAccessToken('velho', 'ana')
    server((path, auth) => (path === '/auth/panel/refresh' ? json(200, { accessToken: 'novo', user: { id: 'ana' } }) : auth === 'Bearer novo' ? json(200, { name: 'x' }) : unauthorized()))
    expect((await call('PATCH', '/company', thing, {})).ok).toBe(true)
  })
  it('sessão encerrada no servidor leva à entrada', async () => {
    server(() => unauthorized())
    expect(await call('GET', '/a', thing)).toEqual({ ok: false, error: { kind: 'signed_out' } })
    expect(signedOut).toHaveBeenCalledOnce()
  })
  it('rede fora na renovação não encerra a sessão', async () => {
    vi.stubGlobal('fetch', vi.fn((url: string) => (url.endsWith('/refresh') ? Promise.reject(new TypeError('x')) : Promise.resolve(unauthorized()))))
    expect(await call('GET', '/a', thing)).toEqual({ ok: false, error: { kind: 'network' } })
    expect(signedOut).not.toHaveBeenCalled()
  })
  it.each([
    [json(409, { error: { code: 'locked', message: 'cadastro travado' } }), { kind: 'rejected', status: 409, code: 'locked', message: 'cadastro travado' }],
    [json(500, {}), { kind: 'server' }],
    [json(200, { nome: 'campo errado' }), { kind: 'invalid_response' }],
  ])('traduz a falha %#', async (res, error) => {
    server(() => res)
    expect(await call('GET', '/a', thing)).toEqual({ ok: false, error })
  })
})

it('queryString leva só o que foi preenchido, escapado', () => {
  expect(queryString({ q: 'a&b', status: '', model: undefined, limit: 50 })).toBe('?q=a%26b&limit=50')
  expect(queryString({ q: '' })).toBe('')
})
