import { expect, it, vi } from 'vitest'
import type { StageTarget } from '../../../entities/item'
import { runBatches } from './run'

const targets = Array.from({ length: 5 }, (_, i) => ({ productId: `p${i}`, clientEventId: `k${i}` }))
const accept = (part: ReadonlyArray<StageTarget>) => Promise.resolve(part.map((t) => ({ productId: t.productId, event: { id: 'e' }, error: null })))

it('divide em partes e soma os resultados', async () => {
  const send = vi.fn(accept)
  const out = await runBatches(targets, 2, send)
  expect(send.mock.calls.map(([p]) => p.length)).toEqual([2, 2, 1])
  expect(out.results.map((r) => r.productId)).toEqual(targets.map((t) => t.productId))
  expect(out.left).toEqual([])
})
it('falha no meio: o que falta volta com as mesmas chaves', async () => {
  const send = vi.fn(accept).mockImplementationOnce(accept).mockRejectedValueOnce(new Error('rede'))
  const out = await runBatches(targets, 2, send)
  expect(out.results).toHaveLength(2)
  expect(out.left).toEqual(targets.slice(2))
  expect(out.failure).toEqual(new Error('rede'))
})
it('defeito passageiro do servidor num item não é recusa: o item volta com a mesma chave', async () => {
  const send = vi.fn((part: ReadonlyArray<StageTarget>) =>
    Promise.resolve(part.map((t, i) => (i === 0 ? { productId: t.productId, event: { id: 'e' }, error: null } : { productId: t.productId, event: null, error: { code: 'internal', message: 'erro interno' } }))),
  )
  const out = await runBatches(targets, 2, send)
  expect(out.results.map((r) => r.productId)).toEqual(['p0'])
  expect(out.left).toEqual(targets.slice(1))
  expect(out.failure).not.toBeNull()
})
