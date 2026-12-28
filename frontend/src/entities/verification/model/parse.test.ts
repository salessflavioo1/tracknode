import { describe, expect, it } from 'vitest'
import { eventJson, itemJson, reportJson } from './fixtures'
import { parseReport } from './parse'

describe('parseReport', () => {
  it('aceita o JSON completo da API', () => {
    const res = parseReport(reportJson({ events: [eventJson({ latitude: -2.5307, longitude: -44.3068, description: 'Conferido' })] }))
    expect(res.ok).toBe(true)
    if (!res.ok) return
    expect(res.value.product.name).toBe('Café especial torrado 250 g')
    expect(res.value.events[0]?.coordinates).toEqual({ latitude: -2.5307, longitude: -44.3068 })
    expect(res.value.events[0]?.onChainTxHash).toMatch(/^0x/)
  })
  it('campos opcionais ausentes viram null', () => {
    const res = parseReport(reportJson({ events: [eventJson({ onChainTxHash: null, location: null })] }))
    expect(res.ok && res.value.events[0]?.onChainTxHash).toBeNull()
  })
  it('chainId vem da API; ausente ou null (blockchain desligada) vira null', () => {
    const com = parseReport(reportJson())
    expect(com.ok && com.value.chainId).toBe(11155111)
    for (const chainId of [null, undefined]) {
      const sem = parseReport(reportJson({ chainId }))
      expect(sem.ok && sem.value.chainId).toBeNull()
    }
  })
  it('aceita produto sem eventos e selo NONE', () => {
    const res = parseReport(reportJson({ seal: 'NONE', events: [] }))
    expect(res.ok && res.value.seal).toBe('NONE')
  })
  it.each([
    ['null', null],
    ['lista', []],
    ['texto', 'ok'],
    ['foto de outro endereço', reportJson({ product: itemJson({ photoUrl: 'https://outro.example/x.jpg' }) })],
    ['característica sem valor', reportJson({ product: itemJson({ attributes: [{ name: 'Cor' }] }) })],
    ['aviso desconhecido', reportJson({ product: itemJson({ ownership: { hasOwner: true, notice: 'BURNED', noticeAt: null } }) })],
    ['sem produto', reportJson({ product: undefined })],
    ['selo desconhecido', reportJson({ seal: 'VERDE' })],
    ['selo de evento NONE', reportJson({ events: [eventJson({ seal: 'NONE' })] })],
    ['selo de evento ausente', reportJson({ events: [eventJson({ seal: undefined })] })],
    ['events não é lista', reportJson({ events: {} })],
    ['evento sem hash da prova', reportJson({ events: [eventJson({ proofHash: undefined })] })],
    ['latitude sem longitude', reportJson({ events: [eventJson({ latitude: 1, longitude: null })] })],
    ['coordenada não numérica', reportJson({ events: [eventJson({ latitude: '1', longitude: '2' })] })],
    ['booleano em texto', reportJson({ events: [eventJson({ localMatches: 'true' })] })],
  ])('recusa: %s', (_name, raw) => {
    expect(parseReport(raw)).toEqual({ ok: false, error: 'invalid' })
  })
})
