const MONTHS = ['jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'] as const
const pad = (n: number): string => String(n).padStart(2, '0')

/** "18 dez 2026", no fuso de quem olha. */
export function formatDay(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : `${d.getDate()} ${MONTHS[d.getMonth()] ?? ''} ${d.getFullYear()}`
}

/** "Hoje, 14:32", "26 dez, 09:10" ou, em outro ano, "26 dez 2025, 09:10". No fuso de quem olha: é a rotina da equipe. */
export function formatWhen(iso: string, now: Date = new Date()): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const time = `${pad(d.getHours())}:${pad(d.getMinutes())}`
  if (d.toDateString() === now.toDateString()) return `Hoje, ${time}`
  const day = `${d.getDate()} ${MONTHS[d.getMonth()] ?? ''}`
  return d.getFullYear() === now.getFullYear() ? `${day}, ${time}` : `${day} ${d.getFullYear()}, ${time}`
}
