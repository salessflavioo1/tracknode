import { getJson, type ApiError } from '../../../shared/api/http'
import { err, ok, type Result } from '../../../shared/lib/result'
import { parseReport } from '../model/parse'
import type { VerificationReport } from '../model/types'

export const verificationKeys = {
  report: (productId: string) => ['verification', productId] as const,
}

/** GET /public/verifications/{id}: rota pública, sem token. */
export async function fetchVerification(productId: string, signal?: AbortSignal): Promise<Result<VerificationReport, ApiError>> {
  const res = await getJson(`/public/verifications/${encodeURIComponent(productId)}`, signal)
  if (!res.ok) return res
  const parsed = parseReport(res.value)
  return parsed.ok ? ok(parsed.value) : err({ kind: 'invalid_response' })
}
