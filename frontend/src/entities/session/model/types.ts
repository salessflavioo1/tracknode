import { bool, nullable, object, str, type Decoded, type Decoder } from '../../../shared/lib/decode'

export type Role = 'ADMIN' | 'OPERATOR' | 'AUDITOR' | 'PLATFORM'
const ROLES: ReadonlyArray<string> = ['ADMIN', 'OPERATOR', 'AUDITOR', 'PLATFORM']
const role: Decoder<Role> = (v) => (typeof v === 'string' && ROLES.includes(v) ? (v as Role) : undefined)

export const decodeUser = object({ id: str, email: str, role, active: bool, companyId: nullable(str) })
export type User = Decoded<typeof decodeUser>

export const decodeSession = object({ accessToken: str, user: decodeUser })

export const canWrite = (r: Role): boolean => r === 'ADMIN' || r === 'OPERATOR'
export const ROLE_LABEL: Readonly<Record<Role, string>> = { ADMIN: 'Administrador', OPERATOR: 'Operador', AUDITOR: 'Auditor', PLATFORM: 'Plataforma' }
