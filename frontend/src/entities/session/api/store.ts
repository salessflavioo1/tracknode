import { useSyncExternalStore } from 'react'
import { oneAtATime, renewSession, sessionCall, setAccessToken, setRenewedHandler, setSignedOutHandler, type PanelError } from '../../../shared/api/panel'
import { err, ok, type Result } from '../../../shared/lib/result'
import { decodeSession, type User } from '../model/types'

export type SessionState =
  | Readonly<{ status: 'checking' }>
  | Readonly<{ status: 'offline'; error: PanelError }>
  | Readonly<{ status: 'signed_out'; expired: boolean }>
  | Readonly<{ status: 'signed_in'; user: User }>

let state: SessionState = { status: 'checking' }
const listeners = new Set<() => void>()

function set(next: SessionState): void {
  state = next
  for (const l of listeners) l()
}

setSignedOutHandler(() => set({ status: 'signed_out', expired: true }))

function accept(raw: unknown): Result<User, PanelError> {
  const s = decodeSession(raw)
  if (s === undefined) return err({ kind: 'invalid_response' })
  setAccessToken(s.accessToken, s.user.id)
  set({ status: 'signed_in', user: s.user })
  return ok(s.user)
}

setRenewedHandler(accept)

/** Ao abrir a página, o cookie (se houver) devolve a sessão. */
export async function restoreSession(): Promise<void> {
  set({ status: 'checking' })
  const res = await renewSession()
  if (res.ok) {
    if (decodeSession(res.value) === undefined) set({ status: 'offline', error: { kind: 'invalid_response' } })
  } else if (res.error.kind === 'rejected') set({ status: 'signed_out', expired: false })
  else set({ status: 'offline', error: res.error })
}

export async function signIn(email: string, password: string): Promise<Result<User, PanelError>> {
  return oneAtATime(async () => {
    const res = await sessionCall('login', { email, password })
    return res.ok ? accept(res.value) : res
  })
}

/** Só sai da tela se o servidor encerrou a sessão: senão o cookie continuaria valendo neste computador. */
export async function signOut(): Promise<Result<null, PanelError>> {
  return oneAtATime(async () => {
    const res = await sessionCall('logout')
    if (!res.ok) return res
    setAccessToken(null)
    set({ status: 'signed_out', expired: false })
    return ok(null)
  })
}

export const useSession = (): SessionState =>
  useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => state,
  )
