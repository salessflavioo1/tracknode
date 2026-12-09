import type { VerifiedEvent } from '../../../entities/verification'

export const COLLAPSED_COUNT = 3

export type EventWindow = Readonly<{
  visible: ReadonlyArray<VerifiedEvent>
  hiddenCount: number
  /** Há eventos antigos íntegros que podem ficar recolhidos. */
  canExpand: boolean
}>

/**
 * Mostra os mais recentes e recolhe os antigos, MAS nunca esconde um evento pendente ou
 * adulterado: um problema antigo atrás de "ver anteriores" daria falsa tranquilidade.
 */
export function eventWindow(events: ReadonlyArray<VerifiedEvent>, expanded: boolean): EventWindow {
  const older = events.slice(COLLAPSED_COUNT)
  const hasProblemInOlder = older.some((e) => e.seal !== 'INTACT')
  if (expanded || older.length === 0 || hasProblemInOlder) {
    return { visible: events, hiddenCount: 0, canExpand: false }
  }
  return { visible: events.slice(0, COLLAPSED_COUNT), hiddenCount: older.length, canExpand: true }
}
