const pad = (n: number, width = 2): string => String(n).padStart(width, '0')

/** "2026-12-05T11:20:00.123456Z" -> "05/12/2026 · 11:20 UTC". Devolve o texto original se não for uma data válida. */
export function formatDateTimeUtc(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return `${pad(d.getUTCDate())}/${pad(d.getUTCMonth() + 1)}/${d.getUTCFullYear()} · ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())} UTC`
}

/** "2026-12-05T11:20:00.123456Z" -> "05/12/2026". */
export const formatDateUtc = (iso: string): string => formatDateTimeUtc(iso).split(' · ')[0] ?? iso

/** Hash longo -> "9f3a1c…e07b52" (6 + 6 caracteres). Hash curto fica como está. */
export function shortHash(hash: string, edge = 6): string {
  return hash.length <= edge * 2 + 1 ? hash : `${hash.slice(0, edge)}…${hash.slice(-edge)}`
}

/** Cinco casas decimais, sem depender de Number#toFixed para negativos próximos de zero. */
export function fixed5(value: number): string {
  const scaled = Math.round(Math.abs(value) * 1e5)
  const sign = value < 0 && scaled > 0 ? '-' : ''
  return `${sign}${Math.floor(scaled / 1e5)}.${pad(scaled % 1e5, 5)}`
}

export function formatCoordinates(lat: number, lon: number): string {
  return `GPS ${fixed5(lat)}, ${fixed5(lon)}`
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
export const isUuid = (s: string): boolean => UUID.test(s)

export const pluralize = (n: number, one: string, many: string): string => `${n} ${n === 1 ? one : many}`
