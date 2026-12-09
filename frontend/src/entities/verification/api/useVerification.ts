import { useQuery } from '@tanstack/react-query'
import type { ApiError } from '../../../shared/api/http'
import type { VerificationReport } from '../model/types'
import { fetchVerification, verificationKeys } from './fetchVerification'

/** Falhas transitórias (rede, 5xx) viram exceção para o TanStack Query tentar de novo uma vez. */
class TransientError extends Error {
  constructor(readonly apiError: ApiError) {
    super(apiError.kind)
  }
}

const isTransient = (e: ApiError): boolean => e.kind === 'network' || e.kind === 'server'

export type VerificationState =
  | Readonly<{ status: 'loading' }>
  | Readonly<{ status: 'ready'; report: VerificationReport; refreshing: boolean }>
  | Readonly<{ status: 'failed'; error: ApiError }>

export type UseVerification = Readonly<{ state: VerificationState; recheck: () => void }>

export function useVerification(productId: string): UseVerification {
  const query = useQuery({
    queryKey: verificationKeys.report(productId),
    queryFn: async ({ signal }) => {
      const res = await fetchVerification(productId, signal)
      if (!res.ok && isTransient(res.error)) throw new TransientError(res.error)
      return res
    },
    // 404 e 429 não melhoram tentando de novo; rede e 5xx merecem uma segunda chance.
    retry: (count, error) => error instanceof TransientError && count < 1,
    retryDelay: 800,
    staleTime: 10_000, // o back-end já guarda o relatório por 10 s
    refetchOnWindowFocus: false,
  })

  let state: VerificationState
  if (query.data?.ok === true) state = { status: 'ready', report: query.data.value, refreshing: query.isFetching }
  else if (query.data?.ok === false) state = { status: 'failed', error: query.data.error }
  else if (query.error instanceof TransientError) state = { status: 'failed', error: query.error.apiError }
  else if (query.isError) state = { status: 'failed', error: { kind: 'network' } }
  else state = { status: 'loading' }

  return { state, recheck: () => void query.refetch() }
}
