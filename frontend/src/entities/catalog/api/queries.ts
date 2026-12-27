import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { queryString, request } from '../../../shared/api/panel'
import { list } from '../../../shared/lib/decode'
import { decodeCollection, decodeGenerated, decodeModel, type Attribute } from '../model/catalog'

const keys = { all: ['catalog'] as const, collections: ['catalog', 'collections'] as const, models: ['catalog', 'models'] as const }

export const useCollections = () => useQuery({ queryKey: keys.collections, queryFn: ({ signal }) => request('GET', '/collections', list(decodeCollection), undefined, signal) })
export const useCollection = (id: string) =>
  useQuery({ queryKey: [...keys.collections, id], queryFn: ({ signal }) => request('GET', `/collections/${id}`, decodeCollection, undefined, signal) })
export const useModels = (collection?: string) =>
  useQuery({ queryKey: [...keys.models, 'list', collection ?? ''], queryFn: ({ signal }) => request('GET', `/models${queryString({ collection })}`, list(decodeModel), undefined, signal) })
export const useModel = (id: string) => useQuery({ queryKey: [...keys.models, id], queryFn: ({ signal }) => request('GET', `/models/${id}`, decodeModel, undefined, signal) })

export type CollectionDraft = Readonly<{ id?: string; name: string; description: string; archived?: boolean }>
export function useSaveCollection() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: CollectionDraft) => request(id === undefined ? 'POST' : 'PATCH', id === undefined ? '/collections' : `/collections/${id}`, decodeCollection, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.all }),
  })
}

export type ModelDraft = Readonly<{ name: string; code: string; origin: string; description: string; editionSize: number; attributes: ReadonlyArray<Attribute> }>
export function useSaveModel() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (v: Readonly<{ target: { id: string } | { collectionId: string }; draft: ModelDraft }>) =>
      'id' in v.target ? request('PATCH', `/models/${v.target.id}`, decodeModel, v.draft) : request('POST', '/models', decodeModel, { ...v.draft, collectionId: v.target.collectionId }),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.all }),
  })
}

const usePhotoMutation = <V>(send: (v: V) => Promise<unknown>) => {
  const qc = useQueryClient()
  return useMutation({ mutationFn: send, onSuccess: () => qc.invalidateQueries({ queryKey: keys.models }) })
}
export const useSetPhoto = (modelId: string) => usePhotoMutation((photo: Blob) => request('PUT', `/models/${modelId}/photo`, decodeModel, photo))
export const useRemovePhoto = (modelId: string) => usePhotoMutation<void>(() => request('DELETE', `/models/${modelId}/photo`, decodeModel))

export type GenerateDraft = Readonly<{ modelId: string; quantity: number; attributes: ReadonlyArray<Attribute>; clientBatchId: string }>
export function useGenerate() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ modelId, ...body }: GenerateDraft) => request('POST', `/models/${modelId}/items`, decodeGenerated, body),
    // As listas de itens mudam junto; a chave é a de entities/item, que esta fatia não importa.
    onSuccess: () => Promise.all([qc.invalidateQueries({ queryKey: keys.all }), qc.invalidateQueries({ queryKey: ['items'] })]),
  })
}
