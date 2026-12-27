import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { request } from '../../../shared/api/panel'
import { bool, list, object, str, type Decoded } from '../../../shared/lib/decode'

const decodeMember = object({ id: str, email: str, role: str, active: bool })
export type Member = Decoded<typeof decodeMember>

const KEY = ['members'] as const
export const useMembers = () => useQuery({ queryKey: KEY, queryFn: ({ signal }) => request('GET', '/users', list(decodeMember), undefined, signal) })

export type MemberDraft = Readonly<{ id?: string; email?: string; role?: string; active?: boolean; password?: string }>
export function useSaveMember() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: MemberDraft) => request(id === undefined ? 'POST' : 'PATCH', id === undefined ? '/users' : `/users/${id}`, decodeMember, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
