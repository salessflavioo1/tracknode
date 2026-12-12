package main

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/salessflavioo1/tracknode/backend/internal/proof"
)

// newChain liga o adaptador Ethereum. Dial em RPC HTTP não conecta de imediato, então um nó
// fora do ar na partida não impede o back-end de subir: as provas ficam pendentes e são reenviadas.
func newChain(ctx context.Context, c ChainConfig) (proof.ChainRegistry, func(), error) {
	if !common.IsHexAddress(c.ContractAddress) {
		return nil, nil, fmt.Errorf("ETH_CONTRACT_ADDRESS inválido")
	}
	legacy := make([]common.Address, 0, len(c.LegacyContracts))
	for _, a := range c.LegacyContracts {
		if !common.IsHexAddress(a) {
			return nil, nil, fmt.Errorf("ETH_LEGACY_CONTRACTS: %q não é um endereço", a)
		}
		legacy = append(legacy, common.HexToAddress(a))
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(c.PrivateKeyHex, "0x"))
	if err != nil {
		return nil, nil, fmt.Errorf("ETH_PRIVATE_KEY inválida") // sem %w: o erro pode citar parte do segredo
	}
	auth, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(c.ChainID))
	if err != nil {
		return nil, nil, fmt.Errorf("preparar assinador: %w", err)
	}
	client, err := ethclient.DialContext(ctx, c.RPCURL)
	if err != nil {
		return nil, nil, fmt.Errorf("RPC Ethereum inválido: %w", err)
	}
	if err := checkChainID(ctx, client, c.ChainID); err != nil {
		client.Close()
		return nil, nil, err
	}
	reg, err := proof.NewEthRegistry(client, common.HexToAddress(c.ContractAddress), auth, legacy...)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return reg, client.Close, nil
}

type chainIDReader interface {
	ChainID(ctx context.Context) (*big.Int, error)
}

// chainIDTimeout limita a consulta na partida: RPC que aceita a conexão e não responde não prende o boot.
const chainIDTimeout = 5 * time.Second

// checkChainID recusa a partida quando o RPC responde com outra rede que não ETH_CHAIN_ID (ex.: RPC da
// mainnet com a configuração de hml). RPC fora do ar não impede a subida: as provas ficam pendentes.
func checkChainID(ctx context.Context, r chainIDReader, want int64) error {
	ctx, cancel := context.WithTimeout(ctx, chainIDTimeout)
	defer cancel()
	got, err := r.ChainID(ctx)
	if err != nil {
		return nil // nó inalcançável agora: não é configuração errada; o reenviador tenta depois
	}
	if !got.IsInt64() || got.Int64() != want {
		return fmt.Errorf("ETH_RPC_URL é da rede %s, mas ETH_CHAIN_ID=%d", got, want)
	}
	return nil
}
