import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { queryString, request, requestPage } from '../../../shared/api/panel'
import { list } from '../../../shared/lib/decode'
import { decodeBatch, decodeCodes, decodeItem, decodeItemEvent, decodeListed, decodeOwnership, decodeSummary, type BatchResult, type IssuedCode, type ListedItem } from '../model/item'

export type ItemFilter = Readonly<{ q?: string; model?: string; collection?: string; status?: string }>
const ROOT = ['items'] as const
const SERVER_MAX = 500 // teto do servidor para página e para emissão de códigos

export function useItems(filter: ItemFilter, pageSize: number) {
  return useInfiniteQuery({
    queryKey: [...ROOT, 'list', filter, pageSize],
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => requestPage('GET', `/products${queryString({ ...filter, limit: pageSize, cursor: pageParam })}`, list(decodeListed), undefined, signal),
    getNextPageParam: (p) => p.nextCursor ?? undefined,
  })
}

export const useSummary = (filter: ItemFilter) =>
  useQuery({ queryKey: [...ROOT, 'summary', filter], queryFn: ({ signal }) => request('GET', `/products/summary${queryString({ ...filter })}`, decodeSummary, undefined, signal) })

export const useItem = (id: string) => useQuery({ queryKey: [...ROOT, 'one', id], queryFn: ({ signal }) => request('GET', `/products/${id}`, decodeItem, undefined, signal) })

export const useItemEvents = (id: string) =>
  useQuery({ queryKey: [...ROOT, 'events', id], queryFn: ({ signal }) => request('GET', `/products/${id}/events?limit=${SERVER_MAX}`, list(decodeItemEvent), undefined, signal) })

export const useItemOwnership = (id: string) =>
  useQuery({ queryKey: [...ROOT, 'ownership', id], queryFn: ({ signal }) => request('GET', `/products/${id}/ownership`, decodeOwnership, undefined, signal) })

/** Todos os itens do filtro, página a página, até `max`. */
export async function fetchAllItems(filter: ItemFilter, max: number): Promise<ReadonlyArray<ListedItem>> {
  const out: ListedItem[] = []
  let cursor: string | null = ''
  while (cursor !== null && out.length < max) {
    const page: Awaited<ReturnType<typeof requestPage<ReadonlyArray<ListedItem>>>> = await requestPage(
      'GET',
      `/products${queryString({ ...filter, limit: Math.min(SERVER_MAX, max - out.length), cursor })}`,
      list(decodeListed),
    )
    out.push(...page.value)
    cursor = page.nextCursor
  }
  return out
}

export type StageDraft = Readonly<{ status: string; location: string; description: string; recordedAt: string }>
export type StageTarget = Readonly<{ productId: string; clientEventId: string }>
export const MAX_STAGE_BATCH = 100

export const registerStage = async (draft: StageDraft, items: ReadonlyArray<StageTarget>): Promise<ReadonlyArray<BatchResult>> =>
  (await request('POST', '/events/batch', decodeBatch, { ...draft, items })).results

export function useInvalidateItems(): () => Promise<void> {
  const qc = useQueryClient()
  return () => qc.invalidateQueries({ queryKey: ROOT })
}

export const issueCodes = async (ids: ReadonlyArray<string>): Promise<ReadonlyArray<IssuedCode>> => (await request('POST', '/item-codes', decodeCodes, { productIds: ids })).codes
export const useIssueCodes = () => useMutation({ mutationFn: issueCodes })
