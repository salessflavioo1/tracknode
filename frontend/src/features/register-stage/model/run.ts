import type { BatchResult, StageTarget } from '../../../entities/item'
import { PanelFailure } from '../../../shared/api/panel'

export type Outcome = Readonly<{ results: ReadonlyArray<BatchResult>; left: ReadonlyArray<StageTarget>; failure: unknown }>

/**
 * Envia em partes, uma por vez. Se uma falha, para e devolve o que falta: repetir com os mesmos clientEventId
 * continua de onde parou, sem duplicar o que já tinha sido gravado.
 */
export async function runBatches(
  targets: ReadonlyArray<StageTarget>,
  size: number,
  send: (part: ReadonlyArray<StageTarget>) => Promise<ReadonlyArray<BatchResult>>,
  onProgress: (done: number) => void = () => {},
): Promise<Outcome> {
  const results: BatchResult[] = []
  for (let i = 0; i < targets.length; i += size) {
    try {
      const part = targets.slice(i, i + size)
      const got = await send(part)
      // "internal" é defeito passageiro do servidor, não recusa: o item continua na vez, com a mesma chave.
      const broken = new Set(got.filter((r) => r.error?.code === 'internal').map((r) => r.productId))
      results.push(...got.filter((r) => !broken.has(r.productId)))
      if (broken.size > 0) {
        return { results, left: [...part.filter((t) => broken.has(t.productId)), ...targets.slice(i + size)], failure: new PanelFailure({ kind: 'server' }) }
      }
    } catch (failure) {
      return { results, left: targets.slice(i), failure }
    }
    onProgress(results.length)
  }
  return { results, left: [], failure: null }
}
