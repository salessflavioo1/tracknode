import type { ListedItem } from '../../../entities/item'

export type Picked = ReadonlyMap<string, string> // id -> código

/** Teto de uma seleção: acima disso o registro levaria minutos com a aba aberta. */
export const MAX_PICKED = 2000

export function toggle(p: Picked, i: Pick<ListedItem, 'id' | 'sku'>): Picked {
  const next = new Map(p)
  if (!next.delete(i.id)) next.set(i.id, i.sku)
  return next
}

/** A caixa do cabeçalho vale pelo filtro inteiro, não só pelo que já carregou na tela. */
export const allPicked = (p: Picked, shown: ReadonlyArray<Pick<ListedItem, 'id'>>, total: number): boolean =>
  shown.length > 0 && p.size >= Math.min(total, MAX_PICKED) && shown.slice(0, MAX_PICKED).every((i) => p.has(i.id))
