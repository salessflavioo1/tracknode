import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { eventJson, itemJson, reportJson } from '../../../entities/verification/model/fixtures'
import { App } from '../../../app/App'

const ID = '11111111-1111-4111-a111-111111111111'

const json = (status: number, body: unknown, headers: Record<string, string> = {}) => new Response(JSON.stringify(body), { status, headers })

function renderApp(path = `/v/${ID}`) {
  const client = new QueryClient({ defaultOptions: { queries: { gcTime: 0 } } })
  return render(
    <QueryClientProvider client={client}>
      <App pathname={path} />
    </QueryClientProvider>,
  )
}

const stubFetch = (...responses: Array<Response | Error>) => {
  const f = vi.fn()
  for (const r of responses) {
    if (r instanceof Error) f.mockRejectedValueOnce(r)
    else f.mockResolvedValueOnce(r)
  }
  vi.stubGlobal('fetch', f)
  return f
}

afterEach(() => vi.unstubAllGlobals())

describe('página de verificação', () => {
  it('mostra "Verificando…" enquanto carrega', () => {
    vi.stubGlobal('fetch', vi.fn(() => new Promise(() => {})))
    renderApp()
    expect(screen.getByRole('heading', { name: 'Verificando…' })).toBeInTheDocument()
  })

  it('estado Íntegro: produto, selo com palavra, e linha do tempo', async () => {
    const f = stubFetch(json(200, reportJson({ events: [eventJson({ id: 'e1', status: 'STORED', location: 'CD São Luís' }), eventJson({ id: 'e2', status: 'ARRIVED_AT_HUB', stage: 'RECEIPT', latitude: -2.5307, longitude: -44.3068, description: 'Conferido por amostragem' })] })))
    renderApp()

    expect(await screen.findByRole('heading', { level: 1, name: 'Café especial torrado 250 g' })).toBeInTheDocument()
    const seal = screen.getByRole('status', { name: 'Selo de integridade' })
    expect(within(seal).getByRole('heading', { name: 'Íntegro' })).toBeInTheDocument()
    expect(within(seal).getByText('Conferido agora · 05/12/2026 · 14:32 UTC')).toBeInTheDocument()
    expect(screen.getByText('2 eventos')).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Recebimento · Armazenado' })).toBeInTheDocument()
    expect(screen.getByText('GPS -2.53070, -44.30680', { exact: false })).toBeInTheDocument()
    expect(screen.getAllByText('Íntegro · prova e registro conferem')).toHaveLength(2)
    expect(f).toHaveBeenCalledWith(`/api/v1/public/verifications/${ID}`, expect.anything())
  })

  it('item numerado: empresa, coleção, número, características e foto', async () => {
    stubFetch(json(200, reportJson({ product: itemJson() })))
    renderApp()
    expect(await screen.findByRole('heading', { level: 1, name: 'Jaqueta X' })).toBeInTheDocument()
    expect(screen.getByText('Ateliê Norte · Coleção Inverno')).toBeInTheDocument()
    expect(screen.getByText('de 50')).toBeInTheDocument()
    expect(screen.getByText('Sarja 100% algodão')).toBeInTheDocument()
    expect(screen.getByText('Foto ilustrativa do modelo.')).toBeInTheDocument()
    fireEvent.error(screen.getByRole('img', { name: 'Foto do modelo Jaqueta X' }))
    expect(screen.queryByText('Foto ilustrativa do modelo.')).not.toBeInTheDocument()
  })

  it('a transação abre no Etherscan da rede, em outra aba', async () => {
    const tx = '0x' + 'c'.repeat(64)
    stubFetch(json(200, reportJson({ chainId: 11155111, events: [eventJson({ onChainTxHash: tx })] })))
    renderApp()
    const link = await screen.findByRole('link', { name: 'Ver a transação no Etherscan' })
    expect(link).toHaveAttribute('href', `https://sepolia.etherscan.io/tx/${tx}`)
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
  })

  it('sem rede conhecida, a transação aparece sem link', async () => {
    stubFetch(json(200, reportJson({ chainId: null })))
    renderApp()
    await screen.findByRole('status', { name: 'Selo de integridade' })
    expect(screen.queryByRole('link', { name: 'Ver a transação no Etherscan' })).not.toBeInTheDocument()
  })

  it('estado Prova pendente: evento sem recibo diz que aguarda a rede', async () => {
    stubFetch(json(200, reportJson({ seal: 'PENDING', events: [eventJson({ seal: 'PENDING', onChainTxHash: null, onChainChecked: false, onChainMatches: false })] })))
    renderApp()
    const seal = await screen.findByRole('status', { name: 'Selo de integridade' })
    expect(within(seal).getByRole('heading', { name: 'Prova pendente' })).toBeInTheDocument()
    expect(screen.getByText('aguardando a rede')).toBeInTheDocument()
    expect(screen.getByText('1 evento · 1 pendente')).toBeInTheDocument()
    expect(screen.getByText('Prova pendente · aguardando a Ethereum')).toBeInTheDocument()
  })

  it('estado Adulterado: selo e evento afetado dizem "Adulterado"', async () => {
    stubFetch(json(200, reportJson({ seal: 'TAMPERED', events: [eventJson({ id: 'e1' }), eventJson({ id: 'e2', seal: 'TAMPERED', localMatches: false, description: 'Conferido (editado direto no banco)' })] })))
    renderApp()
    const seal = await screen.findByRole('status', { name: 'Selo de integridade' })
    expect(within(seal).getByRole('heading', { name: 'Adulterado' })).toBeInTheDocument()
    expect(within(seal).getByText(/Não aceite nem revenda/)).toBeInTheDocument()
    expect(screen.getByText('Adulterado · os dados não conferem com a prova')).toBeInTheDocument()
    expect(screen.getByText('2 eventos · 1 adulterado')).toBeInTheDocument()
  })

  it('produto sem eventos: selo neutro, sem falso "Íntegro"', async () => {
    stubFetch(json(200, reportJson({ seal: 'NONE', events: [] })))
    renderApp()
    const seal = await screen.findByRole('status', { name: 'Selo de integridade' })
    expect(within(seal).getByRole('heading', { name: 'Sem eventos' })).toBeInTheDocument()
    expect(screen.getByText('Nenhum evento registrado.')).toBeInTheDocument()
  })

  it('404: "Sem registro" com orientação, sem chamar de falso nem de autêntico', async () => {
    stubFetch(json(404, { error: { code: 'not_found', message: 'produto não encontrado' } }))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Sem registro' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'O que você pode fazer' })).toBeInTheDocument()
    expect(screen.queryByRole('heading', { name: 'Íntegro' })).not.toBeInTheDocument()
  })

  it('id do QR que não é UUID nem chega a consultar o servidor', () => {
    const f = vi.fn()
    vi.stubGlobal('fetch', f)
    renderApp("/v/'%20OR%201=1--")
    expect(screen.getByRole('heading', { name: 'Sem registro' })).toBeInTheDocument()
    expect(f).not.toHaveBeenCalled()
  })

  it('429: pede pausa com o tempo informado e não tenta de novo sozinho', async () => {
    const f = stubFetch(json(429, { error: { code: 'rate_limited' } }, { 'Retry-After': '12' }))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Muitas consultas' })).toBeInTheDocument()
    expect(screen.getByText(/em 12 segundos/)).toBeInTheDocument()
    expect(f).toHaveBeenCalledTimes(1)
  })

  it('erro de servidor: tenta mais uma vez e depois explica sem acusar o produto', async () => {
    const f = stubFetch(json(500, {}), json(500, {}))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Não foi possível verificar agora' }, { timeout: 4000 })).toBeInTheDocument()
    expect(screen.getByText(/não indica que o produto seja falso/)).toBeInTheDocument()
    expect(f).toHaveBeenCalledTimes(2)
  })

  it('sem rede: mostra "Sem conexão" e dá para tentar de novo', async () => {
    const f = stubFetch(new TypeError('Failed to fetch'), new TypeError('Failed to fetch'), json(200, reportJson()))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Sem conexão' }, { timeout: 4000 })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Tentar novamente/ }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Café especial torrado 250 g' })).toBeInTheDocument()
    expect(f).toHaveBeenCalledTimes(3)
  })

  it('resposta fora do contrato vira falha, não tela quebrada', async () => {
    const f = stubFetch(json(200, { seal: 'INTACT' }))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'Não foi possível verificar agora' })).toBeInTheDocument()
    expect(f).toHaveBeenCalledTimes(1) // resposta inválida não é transitória
  })

  it('"Verificar novamente" consulta de novo e mostra o novo veredito', async () => {
    const f = stubFetch(json(200, reportJson({ seal: 'PENDING', events: [eventJson({ seal: 'PENDING', onChainTxHash: null })] })), json(200, reportJson({ seal: 'INTACT' })))
    renderApp()
    const seal = await screen.findByRole('status', { name: 'Selo de integridade' })
    expect(within(seal).getByRole('heading', { name: 'Prova pendente' })).toBeInTheDocument()

    await userEvent.click(screen.getByRole('button', { name: 'Verificar novamente' }))
    await waitFor(() => expect(within(screen.getByRole('status', { name: 'Selo de integridade' })).getByRole('heading', { name: 'Íntegro' })).toBeInTheDocument())
    expect(f).toHaveBeenCalledTimes(2)
  })

  it('eventos antigos íntegros ficam recolhidos e se expandem sob demanda', async () => {
    const events = Array.from({ length: 5 }, (_, i) => eventJson({ id: `e${i}`, location: `Local ${i}` }))
    stubFetch(json(200, reportJson({ events })))
    renderApp()
    await screen.findByRole('heading', { level: 1, name: 'Café especial torrado 250 g' })
    expect(screen.getAllByRole('listitem')).toHaveLength(3)
    await userEvent.click(screen.getByRole('button', { name: 'Ver os 2 eventos anteriores' }))
    expect(screen.getAllByRole('listitem')).toHaveLength(5)
    expect(screen.queryByRole('button', { name: /anteriores/ })).not.toBeInTheDocument()
  })

  it('evento antigo adulterado não fica escondido atrás do botão', async () => {
    const events = [...Array.from({ length: 4 }, (_, i) => eventJson({ id: `e${i}` })), eventJson({ id: 'old', seal: 'TAMPERED', localMatches: false })]
    stubFetch(json(200, reportJson({ seal: 'TAMPERED', events })))
    renderApp()
    await screen.findByRole('heading', { level: 1, name: 'Café especial torrado 250 g' })
    expect(screen.getAllByRole('listitem')).toHaveLength(5)
    expect(screen.queryByRole('button', { name: /anteriores/ })).not.toBeInTheDocument()
    expect(screen.getByText('Adulterado · os dados não conferem com a prova')).toBeInTheDocument()
  })

  it('item com dono: diz que tem dono e como comprar com segurança', async () => {
    stubFetch(json(200, reportJson({ product: itemJson({ ownership: { hasOwner: true, notice: null, noticeAt: null } }), events: [eventJson({ stage: 'OWNERSHIP', status: 'CLAIMED', location: null })] })))
    renderApp()
    expect(await screen.findByText('Tem dono')).toBeInTheDocument()
    expect(screen.getByText(/Peça ao dono para transferi-lo pelo app/)).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Posse · Registrado por um dono' })).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('aviso de roubo aparece sem mudar o selo', async () => {
    stubFetch(json(200, reportJson({ product: itemJson({ ownership: { hasOwner: true, notice: 'STOLEN', noticeAt: '2026-12-27T21:40:00.000000Z' } }) })))
    renderApp()
    const alert = await screen.findByRole('alert')
    expect(within(alert).getByRole('heading', { name: 'O dono avisou que este item foi roubado' })).toBeInTheDocument()
    expect(alert).toHaveTextContent('Desde 27/12/2026. Não compre.')
    expect(screen.getByRole('heading', { name: 'Íntegro' })).toBeInTheDocument()
    expect(screen.getByText(/continuam sem alteração/)).toBeInTheDocument()
  })

  it('aviso em item adulterado não diz que os registros estão sem alteração', async () => {
    stubFetch(json(200, reportJson({ seal: 'TAMPERED', product: itemJson({ ownership: { hasOwner: true, notice: 'LOST', noticeAt: null } }) })))
    renderApp()
    expect(await screen.findByRole('heading', { name: 'O dono avisou que este item foi perdido' })).toBeInTheDocument()
    expect(screen.queryByText(/continuam sem alteração/)).not.toBeInTheDocument()
  })

  it('posse não consultada (null) não vira "sem dono"', async () => {
    stubFetch(json(200, reportJson({ product: itemJson({ ownership: null }) })))
    renderApp()
    await screen.findByRole('heading', { level: 1, name: 'Jaqueta X' })
    expect(screen.queryByText('Posse')).not.toBeInTheDocument()
  })

  it('home: orienta a ler o QR e não consulta o servidor', () => {
    const f = vi.fn()
    vi.stubGlobal('fetch', f)
    renderApp('/')
    expect(screen.getByRole('heading', { name: 'Verifique a autenticidade' })).toBeInTheDocument()
    expect(f).not.toHaveBeenCalled()
  })
})
