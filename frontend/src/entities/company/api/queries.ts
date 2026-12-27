import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { request } from '../../../shared/api/panel'
import { list } from '../../../shared/lib/decode'
import { decodeCompany, type Company, type Step } from '../model/company'

const keys = { own: ['company'] as const, all: ['companies'] as const }

export const useCompany = (enabled = true) =>
  useQuery({ queryKey: keys.own, enabled, staleTime: 60_000, queryFn: ({ signal }) => request('GET', '/company', decodeCompany, undefined, signal) })

export type CompanySettings = Readonly<Pick<Company, 'collectionLabel' | 'itemLabel' | 'collectionLabelPlural' | 'itemLabelPlural'> & { steps: ReadonlyArray<Step> }>

export function useSaveSettings() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (s: CompanySettings) => request('PATCH', '/company', decodeCompany, s),
    onSuccess: (c) => qc.setQueryData(keys.own, c),
  })
}

export const useCompanies = () => useQuery({ queryKey: keys.all, queryFn: ({ signal }) => request('GET', '/companies', list(decodeCompany), undefined, signal) })

export type NewCompany = Readonly<{ name: string; adminEmail: string; adminPassword: string }>

export function useSaveCompany() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (c: NewCompany | Readonly<{ id: string; name: string; active: boolean }>) =>
      'id' in c ? request('PATCH', `/companies/${c.id}`, decodeCompany, { name: c.name, active: c.active }) : request('POST', '/companies', decodeCompany, c),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.all }),
  })
}
