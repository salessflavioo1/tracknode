/** Nome padrão das etapas do back-end (event.transitions). A página pública mostra sempre este. */
export const EVENT_STATUS_LABEL: Readonly<Record<string, string>> = {
  CREATED: 'Criado',
  MANUFACTURED: 'Fabricado',
  PICKED_UP: 'Coletado',
  IN_TRANSIT: 'Em trânsito',
  ARRIVED_AT_HUB: 'Chegou ao centro',
  STORED: 'Armazenado',
  OUT_FOR_DELIVERY: 'Saiu para entrega',
  DELIVERED: 'Entregue',
  SOLD: 'Vendido',
  RETURNED: 'Devolvido',
  CANCELLED: 'Cancelado',
  CLAIMED: 'Registrado por um dono',
  TRANSFERRED: 'Transferido para outro dono',
}

/** Valor desconhecido aparece como veio, nunca como "undefined". */
export const labelOf = (table: Readonly<Record<string, string>>, key: string): string => table[key] ?? key
