import { txExplorerUrl } from './explorer'

const tx = '0x' + 'ab'.repeat(32)

describe('txExplorerUrl', () => {
  it('leva à transação no Etherscan da rede', () => {
    expect(txExplorerUrl(11155111, tx)).toBe(`https://sepolia.etherscan.io/tx/${tx}`)
    expect(txExplorerUrl(1, tx)).toBe(`https://etherscan.io/tx/${tx}`)
  })

  it('sem link quando a rede é desconhecida ou não veio', () => {
    expect(txExplorerUrl(31337, tx)).toBeNull()
    expect(txExplorerUrl(null, tx)).toBeNull()
  })

  it('sem link quando o hash não tem formato de transação', () => {
    expect(txExplorerUrl(1, 'javascript:alert(1)')).toBeNull()
    expect(txExplorerUrl(1, tx + '/../x')).toBeNull()
  })
})
