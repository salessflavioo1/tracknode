package main

import (
	"context"
	"fmt"
	"math/big"
	"strings"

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
	reg, err := proof.NewEthRegistry(client, common.HexToAddress(c.ContractAddress), auth)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return reg, client.Close, nil
}
