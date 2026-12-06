package proof

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	Save(ctx context.Context, p Proof) error
	FindByEventID(ctx context.Context, eventID string) (Proof, error)
	// FindByEventIDs devolve só as provas que existem, numa consulta (em lotes) em vez de uma por evento.
	FindByEventIDs(ctx context.Context, eventIDs []string) (map[string]Proof, error)
	ListPendingOnChain(ctx context.Context, limit int) ([]Proof, error)
	MarkOnChain(ctx context.Context, eventID, txHash string, at time.Time) error
	// Count devolve o total de provas e quantas já têm o recibo on-chain.
	Count(ctx context.Context) (total, onChain int64, err error)
}

// ChainRegistry é a porta para o contrato ProofRegistry. O adaptador
// go-ethereum implementa isto; o service nunca conhece Ethereum.
type ChainRegistry interface {
	Register(ctx context.Context, h Hash) (txHash string, err error)
	Exists(ctx context.Context, h Hash) (bool, error)
	// Inspect diz se a rede responde, se o contrato está lá e em que bloco ela está.
	Inspect(ctx context.Context) (ChainInfo, error)
}

// ChainInfo é o retrato da blockchain naquele instante.
type ChainInfo struct {
	ContractVerified bool
	CurrentBlock     uint64
}

type Service struct {
	repo  Repository
	chain ChainRegistry // nil = integração desligada: toda prova fica pendente
	now   func() time.Time
	// failures conta as tentativas de registro que falharam desde que o processo subiu (não é persistido).
	failures atomic.Int64
	// readDownUntil (UnixNano) é o disjuntor das consultas: depois de uma falha, as próximas pulam a rede por um instante.
	readDownUntil atomic.Int64
}

// Limites de tempo das chamadas à blockchain: uma rede que aceita a conexão e não responde não pode prender quem pede.
var (
	existsTimeout   = 3 * time.Second
	registerTimeout = 30 * time.Second // inclui esperar a transação ser minerada
	readCooldown    = 10 * time.Second
)

func NewService(repo Repository, chain ChainRegistry) *Service {
	return &Service{repo: repo, chain: chain, now: func() time.Time { return time.Now().UTC() }}
}

// Record calcula e grava a prova local. Nunca fala com a blockchain:
// o evento não pode falhar porque a rede Ethereum está fora.
func (s *Service) Record(ctx context.Context, e EventData) (Proof, error) {
	h, err := ComputeHash(e)
	if err != nil {
		return Proof{}, err
	}
	p := Proof{EventID: e.EventID, Hash: h, CreatedAt: s.now()}
	if err := s.repo.Save(ctx, p); err != nil {
		return Proof{}, fmt.Errorf("gravar prova do evento %s: %w", e.EventID, err)
	}
	return p, nil
}

// Lookup devolve as provas dos eventos informados; eventos sem prova ficam fora do mapa.
func (s *Service) Lookup(ctx context.Context, eventIDs []string) (map[string]Proof, error) {
	if len(eventIDs) == 0 {
		return map[string]Proof{}, nil
	}
	out, err := s.repo.FindByEventIDs(ctx, eventIDs)
	if err != nil {
		return nil, fmt.Errorf("buscar provas: %w", err)
	}
	return out, nil
}

// RetryPending registra on-chain as provas pendentes. Para na primeira falha
// da blockchain (as demais falhariam igual) e devolve quantas conseguiu registrar.
func (s *Service) RetryPending(ctx context.Context, limit int) (int, error) {
	if s.chain == nil {
		return 0, nil
	}
	pending, err := s.repo.ListPendingOnChain(ctx, limit)
	if err != nil {
		return 0, fmt.Errorf("listar provas pendentes: %w", err)
	}
	done := 0
	for _, p := range pending {
		rctx, cancel := context.WithTimeout(ctx, registerTimeout)
		tx, err := s.chain.Register(rctx, p.Hash)
		cancel()
		if err != nil {
			if ctx.Err() != nil { // desligando: não é falha da rede
				return done, fmt.Errorf("registrar prova %s on-chain: %w", p.EventID, err)
			}
			s.failures.Add(1)
			return done, fmt.Errorf("registrar prova %s on-chain: %w", p.EventID, err)
		}
		if err := s.repo.MarkOnChain(ctx, p.EventID, tx, s.now()); err != nil {
			return done, fmt.Errorf("marcar prova %s como registrada: %w", p.EventID, err)
		}
		done++
	}
	return done, nil
}

// Verify confere os dados atuais do evento contra a prova gravada e o registro on-chain.
func (s *Service) Verify(ctx context.Context, current EventData) (Verification, error) {
	p, err := s.repo.FindByEventID(ctx, current.EventID)
	if err != nil {
		return Verification{}, fmt.Errorf("buscar prova do evento %s: %w", current.EventID, err)
	}
	h, err := ComputeHash(current)
	if err != nil {
		return Verification{}, err
	}
	v := Verification{EventID: current.EventID}
	if h != p.Hash {
		v.Seal = SealTampered
		return v, nil
	}
	v.LocalMatches = true

	if p.OnChainTxHash == "" || s.chain == nil {
		v.Seal = SealPending
		return v, nil
	}
	// Blockchain inalcançável (ou lenta demais) não prova adulteração: prova pendente de confirmação. Depois de uma falha
	// a rede é pulada por [readCooldown]: uma rede travada custa o limite uma vez, não uma vez por evento.
	if s.now().UnixNano() < s.readDownUntil.Load() {
		v.Seal = SealPending
		return v, nil
	}
	cctx, cancel := context.WithTimeout(ctx, existsTimeout)
	exists, err := s.chain.Exists(cctx, p.Hash)
	cancel()
	if err != nil {
		// Quem pediu desistiu (cliente fechou a conexão, servidor desligando): a rede não tem culpa. Nada de abrir o
		// disjuntor nem de devolver um veredito degradado, que o cache da verificação guardaria para os outros.
		if ctx.Err() != nil {
			return Verification{}, fmt.Errorf("verificar prova on-chain: %w", ctx.Err())
		}
		s.readDownUntil.Store(s.now().Add(readCooldown).UnixNano())
		v.Seal = SealPending
		return v, nil
	}
	v.OnChainChecked = true
	v.OnChainMatches = exists
	if exists {
		v.Seal = SealIntact
	} else {
		v.Seal = SealTampered
	}
	return v, nil
}
