package proof

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/ethereum/proofregistry"
)

// EthBackend é o que o adaptador exige do cliente Ethereum (ethclient.Client e o backend simulado satisfazem).
type EthBackend interface {
	bind.ContractBackend
	bind.DeployBackend
}

// EthRegistry implementa ChainRegistry sobre o contrato ProofRegistry.
// Este é o único arquivo do módulo que conhece go-ethereum.
type EthRegistry struct {
	backend  EthBackend
	address  common.Address
	contract *proofregistry.ProofRegistry
	auth     *bind.TransactOpts

	// inflight guarda a transação já enviada de cada hash que ainda não minerou. Se o prazo de quem chamou vence entre
	// enviar e minerar, a próxima tentativa espera a mesma transação em vez de enviar outra (que reverteria com
	// AlreadyRegistered e gastaria gás).
	mu       sync.Mutex
	inflight map[Hash]sentTx
}

type sentTx struct {
	tx     *types.Transaction
	sentAt time.Time
}

// inflightTTL: passado esse tempo sem recibo, a transação é dada como perdida (descartada do pool) e uma nova é enviada.
var inflightTTL = 5 * time.Minute

func NewEthRegistry(backend EthBackend, address common.Address, auth *bind.TransactOpts) (*EthRegistry, error) {
	c, err := proofregistry.NewProofRegistry(address, backend)
	if err != nil {
		return nil, fmt.Errorf("ligar ao contrato ProofRegistry: %w", err)
	}
	return &EthRegistry{backend: backend, address: address, contract: c, auth: auth, inflight: map[Hash]sentTx{}}, nil
}

// Register grava o hash e espera o bloco confirmar. É seguro repetir: se o hash já está
// no contrato (ex.: a transação minerou mas o back-end caiu antes de anotar), devolve a
// transação original em vez de enviar outra que reverteria.
func (r *EthRegistry) Register(ctx context.Context, h Hash) (string, error) {
	tx, found, err := r.findRegistration(ctx, h)
	if err != nil {
		return "", err
	}
	if found {
		return tx, nil
	}

	sent, ok := r.pending(h)
	if !ok {
		opts := *r.auth
		opts.Context = ctx
		tx, err := r.contract.Register(&opts, [32]byte(h))
		if err != nil {
			return "", fmt.Errorf("enviar transação de registro: %w", err)
		}
		sent = tx
		r.mu.Lock()
		r.inflight[h] = sentTx{tx: tx, sentAt: time.Now()}
		r.mu.Unlock()
	}
	receipt, err := bind.WaitMined(ctx, r.backend, sent)
	if err != nil {
		// Prazo vencido ou rede fora: a transação segue no pool e fica anotada para a próxima tentativa.
		return "", fmt.Errorf("aguardar confirmação da transação %s: %w", sent.Hash().Hex(), err)
	}
	r.mu.Lock()
	delete(r.inflight, h)
	r.mu.Unlock()
	if receipt.Status != types.ReceiptStatusSuccessful {
		return "", fmt.Errorf("transação %s revertida", sent.Hash().Hex())
	}
	return sent.Hash().Hex(), nil
}

// pending devolve a transação ainda não minerada deste hash, se foi enviada há menos de [inflightTTL].
func (r *EthRegistry) pending(h Hash) (*types.Transaction, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.inflight[h]
	if !ok {
		return nil, false
	}
	if time.Since(s.sentAt) > inflightTTL {
		delete(r.inflight, h)
		return nil, false
	}
	return s.tx, true
}

func (r *EthRegistry) Exists(ctx context.Context, h Hash) (bool, error) {
	ok, err := r.contract.Exists(&bind.CallOpts{Context: ctx}, [32]byte(h))
	if err != nil {
		return false, fmt.Errorf("consultar contrato: %w", err)
	}
	return ok, nil
}

func (r *EthRegistry) findRegistration(ctx context.Context, h Hash) (string, bool, error) {
	exists, err := r.Exists(ctx, h)
	if err != nil || !exists {
		return "", false, err
	}
	it, err := r.contract.FilterProofRegistered(&bind.FilterOpts{Context: ctx}, [][32]byte{h}, nil)
	if err != nil {
		return "", false, fmt.Errorf("buscar registro do hash: %w", err)
	}
	defer it.Close()
	if it.Next() {
		return it.Event.Raw.TxHash.Hex(), true, nil
	}
	if err := it.Error(); err != nil {
		return "", false, fmt.Errorf("ler registro do hash: %w", err)
	}
	return "", false, errors.New("hash existe no contrato mas o evento de registro não foi encontrado")
}

// Inspect consulta o bloco atual e confere se há código de contrato no endereço configurado
// (endereço errado ou rede trocada aparecem como contrato não verificado).
func (r *EthRegistry) Inspect(ctx context.Context) (ChainInfo, error) {
	header, err := r.backend.HeaderByNumber(ctx, nil)
	if err != nil {
		return ChainInfo{}, fmt.Errorf("ler o bloco atual: %w", err)
	}
	code, err := r.backend.CodeAt(ctx, r.address, nil)
	if err != nil {
		return ChainInfo{}, fmt.Errorf("ler o código do contrato: %w", err)
	}
	return ChainInfo{ContractVerified: len(code) > 0, CurrentBlock: header.Number.Uint64()}, nil
}
