package proof

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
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
	// legacy são contratos anteriores, só para leitura: provas registradas neles continuam verificáveis depois
	// de uma troca de carteira/contrato (ADR 0004). A chave é o endereço em minúsculas.
	legacy map[string]*proofregistry.ProofRegistry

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

func NewEthRegistry(backend EthBackend, address common.Address, auth *bind.TransactOpts, legacy ...common.Address) (*EthRegistry, error) {
	c, err := proofregistry.NewProofRegistry(address, backend)
	if err != nil {
		return nil, fmt.Errorf("ligar ao contrato ProofRegistry: %w", err)
	}
	r := &EthRegistry{backend: backend, address: address, contract: c, auth: auth, inflight: map[Hash]sentTx{}, legacy: map[string]*proofregistry.ProofRegistry{}}
	for _, a := range legacy {
		if a == address {
			continue
		}
		lc, err := proofregistry.NewProofRegistry(a, backend)
		if err != nil {
			return nil, fmt.Errorf("ligar ao contrato legado %s: %w", a.Hex(), err)
		}
		r.legacy[contractID(a)] = lc
	}
	return r, nil
}

func contractID(a common.Address) string { return strings.ToLower(a.Hex()) }

// Contract é o endereço (em minúsculas) do contrato em que Register grava.
func (r *EthRegistry) Contract() string { return contractID(r.address) }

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

// Exists consulta o hash no contrato da prova. Vazio (prova anterior à gravação do contrato) procura no atual e
// depois nos legados; endereço que não é o atual nem um legado configurado devolve ErrUnknownContract.
func (r *EthRegistry) Exists(ctx context.Context, contract string, h Hash) (bool, error) {
	switch c, isLegacy := r.legacy[strings.ToLower(contract)]; {
	case contract == "":
		ok, err := existsOn(ctx, r.contract, h)
		if err != nil || ok {
			return ok, err
		}
		for _, lc := range r.legacy {
			if ok, err := existsOn(ctx, lc, h); err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	case strings.EqualFold(contract, r.Contract()):
		return existsOn(ctx, r.contract, h)
	case isLegacy:
		return existsOn(ctx, c, h)
	default:
		return false, ErrUnknownContract
	}
}

func existsOn(ctx context.Context, c *proofregistry.ProofRegistry, h Hash) (bool, error) {
	ok, err := c.Exists(&bind.CallOpts{Context: ctx}, [32]byte(h))
	if err != nil {
		return false, fmt.Errorf("consultar contrato: %w", err)
	}
	return ok, nil
}

// errRegistrationLogNotFound: o hash está no contrato, mas o evento ProofRegistered não foi achado no bloco do
// registro (ex.: RPC com histórico podado). O reenviador adia essa prova em vez de travar a fila.
var errRegistrationLogNotFound = errors.New("hash existe no contrato mas o evento de registro não foi encontrado")

// findRegistration acha a transação original de um hash já registrado. Não varre a cadeia desde o bloco 0 (RPCs
// públicos recusam intervalos grandes): lê o timestamp do registro no contrato e localiza o bloco por busca binária.
func (r *EthRegistry) findRegistration(ctx context.Context, h Hash) (string, bool, error) {
	ts, err := r.contract.RegisteredAt(&bind.CallOpts{Context: ctx}, [32]byte(h))
	if err != nil {
		return "", false, fmt.Errorf("consultar contrato: %w", err)
	}
	if ts.Sign() == 0 {
		return "", false, nil
	}
	from, to, err := r.blocksAt(ctx, ts.Uint64())
	if err != nil {
		return "", false, err
	}
	it, err := r.contract.FilterProofRegistered(&bind.FilterOpts{Context: ctx, Start: from, End: &to}, [][32]byte{h}, nil)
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
	return "", false, errRegistrationLogNotFound
}

// sameTimestampScan limita quantos blocos seguidos com o mesmo timestamp entram no filtro. Na rede real cada bloco
// tem timestamp próprio; anvil e o EVM simulado podem repetir.
const sameTimestampScan = 32

// blocksAt devolve o intervalo de blocos com timestamp == ts: busca binária pelo primeiro bloco com Time >= ts
// (~25 consultas na mainnet) e avança enquanto o timestamp se repete.
func (r *EthRegistry) blocksAt(ctx context.Context, ts uint64) (uint64, uint64, error) {
	head, err := r.backend.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("ler o bloco atual: %w", err)
	}
	last := head.Number.Uint64()
	lo, hi := uint64(0), last
	for lo < hi {
		mid := lo + (hi-lo)/2
		t, err := r.blockTime(ctx, mid)
		if err != nil {
			return 0, 0, err
		}
		if t < ts {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	to := lo
	for to < last && to-lo < sameTimestampScan {
		t, err := r.blockTime(ctx, to+1)
		if err != nil {
			return 0, 0, err
		}
		if t != ts {
			break
		}
		to++
	}
	return lo, to, nil
}

func (r *EthRegistry) blockTime(ctx context.Context, n uint64) (uint64, error) {
	hdr, err := r.backend.HeaderByNumber(ctx, new(big.Int).SetUint64(n))
	if err != nil {
		return 0, fmt.Errorf("ler o bloco %d: %w", n, err)
	}
	return hdr.Time, nil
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
