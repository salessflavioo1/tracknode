package proof

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	Save(ctx context.Context, p Proof) error
	FindByEventID(ctx context.Context, eventID string) (Proof, error)
	// FindByEventIDs devolve só as provas que existem, numa consulta (em lotes) em vez de uma por evento.
	FindByEventIDs(ctx context.Context, eventIDs []string) (map[string]Proof, error)
	// ListPendingOnChain devolve as provas sem recibo cujo adiamento já venceu em [now].
	ListPendingOnChain(ctx context.Context, now time.Time, limit int) ([]Proof, error)
	MarkOnChain(ctx context.Context, eventID, txHash, contract string, at time.Time) error
	// DeferRetry soma uma tentativa e só deixa a prova voltar à fila em [next].
	DeferRetry(ctx context.Context, eventID string, next time.Time) error
	// Count devolve o total de provas e quantas já têm o recibo on-chain.
	// Count conta só as provas dos itens da empresa.
	Count(ctx context.Context, companyID string) (total, onChain int64, err error)
}

// ChainRegistry é a porta para o contrato ProofRegistry. O adaptador
// go-ethereum implementa isto; o service nunca conhece Ethereum.
type ChainRegistry interface {
	// Register grava h e, se prev não é zero e o contrato tem o registro encadeado, marca prev como tendo
	// sucessora (decisão sucessora-no-proofregistry). Num contrato sem ele, só grava h.
	Register(ctx context.Context, h Hash, prev Hash) (txHash string, err error)
	// SuccessorsOf devolve as sucessoras anotadas para h (a primeira prova registrada que apontou para h como a
	// anterior), uma por contrato com registro encadeado que tiver alguma; vazio = nenhuma. Sem contrato com
	// registro encadeado configurado, devolve ErrLinksUnsupported.
	SuccessorsOf(ctx context.Context, h Hash) ([]Hash, error)
	// Exists consulta o hash no contrato informado (vazio = prova antiga: atual e legados).
	// Contrato desconhecido devolve ErrUnknownContract.
	Exists(ctx context.Context, contract string, h Hash) (bool, error)
	// Contract identifica o contrato em que Register grava (opaco para o service).
	Contract() string
	// Inspect diz se a rede responde, se o contrato está lá e em que bloco ela está.
	Inspect(ctx context.Context) (ChainInfo, error)
}

// ChainInfo é o retrato da blockchain naquele instante.
type ChainInfo struct {
	ContractVerified bool
	CurrentBlock     uint64
}

// Timeline diz, pela linha do tempo atual do banco, o hash da prova do evento anterior ao informado (vazio se ele é
// o primeiro ou se o anterior não tem prova legível). O reenvio só anota on-chain o elo que ela confirma (decisão sucessora-no-proofregistry):
// um prev_hash trocado no banco marcaria para sempre a prova de outro evento, talvez de outro produto.
type Timeline interface {
	PrevProofHash(ctx context.Context, eventID string) (string, error)
}

type Service struct {
	repo     Repository
	timeline Timeline      // nil = nenhum elo é anotado on-chain (registra como antes)
	chain    ChainRegistry // nil = integração desligada: toda prova fica pendente
	now      func() time.Time
	// failures conta as tentativas de registro que falharam desde que o processo subiu (não é persistido).
	failures atomic.Int64
	// reads é o disjuntor das consultas de Verify (ver breaker.go).
	reads readBreaker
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

// WithTimeline liga a linha do tempo que confirma o elo antes do registro encadeado. Chame antes do reenvio começar.
func (s *Service) WithTimeline(t Timeline) *Service {
	s.timeline = t
	return s
}

// linkFor devolve o anterior a anotar on-chain para a prova: o PrevHash gravado, só se a linha do tempo de agora
// confirmar que é a prova do evento imediatamente anterior. Senão, zero (registra sem elo).
func (s *Service) linkFor(ctx context.Context, p Proof) (Hash, error) {
	if p.PrevHash == (Hash{}) || s.timeline == nil {
		return Hash{}, nil
	}
	want, err := s.timeline.PrevProofHash(ctx, p.EventID)
	if err != nil {
		return Hash{}, fmt.Errorf("conferir elo da prova %s: %w", p.EventID, err)
	}
	if !strings.EqualFold(want, p.PrevHash.Hex()) {
		return Hash{}, nil
	}
	return p.PrevHash, nil
}

// Record calcula e grava a prova local. Nunca fala com a blockchain:
// o evento não pode falhar porque a rede Ethereum está fora.
func (s *Service) Record(ctx context.Context, e EventData) (Proof, error) {
	h, err := ComputeHash(currentCanonical, e)
	if err != nil {
		return Proof{}, err
	}
	p := Proof{EventID: e.EventID, Hash: h, CanonicalVersion: currentCanonical, CreatedAt: s.now()}
	if e.PrevHash != "" {
		// A canonização já validou o formato; guardado para o registro on-chain marcar a anterior (decisão sucessora-no-proofregistry).
		if p.PrevHash, err = ParseHash(e.PrevHash); err != nil {
			return Proof{}, fmt.Errorf("%w: hash do evento anterior: %v", ErrInvalidEvent, err)
		}
	}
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
	// Prova com hash ilegível conta como ausente para quem lê (linha do tempo, elo da corrente): não há hash para
	// mostrar nem para encadear. A verificação do evento dela dá Adulterado (Verify).
	for id, p := range out {
		if p.HashUnreadable {
			delete(out, id)
		}
	}
	return out, nil
}

// RetryPending registra on-chain as provas pendentes e devolve quantas conseguiu registrar.
//
// Quando um registro falha, a rede é sondada (Inspect): rede fora encerra o lote sem culpar ninguém (as demais
// falhariam igual e voltam na próxima rodada); rede no ar significa que o problema é DESTA prova (revert, log de
// registro inacessível...), que é adiada com espera crescente para não travar a fila inteira.
func (s *Service) RetryPending(ctx context.Context, limit int) (int, error) {
	if s.chain == nil {
		return 0, nil
	}
	pending, err := s.repo.ListPendingOnChain(ctx, s.now(), limit)
	if err != nil {
		return 0, fmt.Errorf("listar provas pendentes: %w", err)
	}
	done := 0
	var deferred error
	for _, p := range pending {
		if p.HashUnreadable {
			// Não há o que registrar (e registrar um hash zerado seria mentir on-chain). Sai da frente da fila.
			if err := s.repo.DeferRetry(ctx, p.EventID, s.now().Add(retryBackoff(p.OnChainAttempts))); err != nil {
				return done, fmt.Errorf("adiar prova ilegível %s: %w", p.EventID, err)
			}
			continue
		}
		prev, err := s.linkFor(ctx, p)
		if err != nil {
			return done, err
		}
		rctx, cancel := context.WithTimeout(ctx, registerTimeout)
		tx, err := s.chain.Register(rctx, p.Hash, prev)
		cancel()
		if err != nil {
			regErr := fmt.Errorf("registrar prova %s on-chain: %w", p.EventID, err)
			if ctx.Err() != nil { // desligando: não é falha da rede nem da prova
				return done, regErr
			}
			s.failures.Add(1)
			if !s.chainReachable(ctx) {
				return done, regErr
			}
			if err := s.repo.DeferRetry(ctx, p.EventID, s.now().Add(retryBackoff(p.OnChainAttempts))); err != nil {
				return done, fmt.Errorf("adiar prova %s: %w", p.EventID, err)
			}
			deferred = regErr
			continue
		}
		if err := s.repo.MarkOnChain(ctx, p.EventID, tx, s.chain.Contract(), s.now()); err != nil {
			return done, fmt.Errorf("marcar prova %s como registrada: %w", p.EventID, err)
		}
		done++
	}
	return done, deferred
}

// Espera entre tentativas de uma prova que falhou com a rede no ar: 1 min, 2, 4... até 30 min.
var (
	retryBackoffBase = time.Minute
	retryBackoffMax  = 30 * time.Minute
)

func retryBackoff(attempts int) time.Duration {
	d := retryBackoffBase
	for i := 0; i < attempts && d < retryBackoffMax; i++ {
		d *= 2
	}
	return min(d, retryBackoffMax)
}

// CheckSuccessor consulta na blockchain qual prova registrada aponta para a prova deste evento como a anterior
// (decisão sucessora-no-proofregistry). Quem verifica compara com o evento seguinte da linha do tempo (nenhum, no mais recente). Sem blockchain, sem prova legível ou sem contrato com registro encadeado, não há o que dizer: SuccessorCheck vazio.
// Rede fora ou lenta: Unavailable, nunca um veredito.
func (s *Service) CheckSuccessor(ctx context.Context, eventID string) (SuccessorCheck, error) {
	if s.chain == nil {
		return SuccessorCheck{}, nil
	}
	p, err := s.repo.FindByEventID(ctx, eventID)
	if errors.Is(err, ErrNotFound) {
		return SuccessorCheck{}, nil
	}
	if err != nil {
		return SuccessorCheck{}, fmt.Errorf("buscar prova do evento %s: %w", eventID, err)
	}
	if p.HashUnreadable {
		return SuccessorCheck{}, nil
	}
	ticket, ok := s.reads.acquire(s.now(), time.Now())
	if !ok {
		return SuccessorCheck{Unavailable: true}, nil
	}
	cctx, cancel := context.WithTimeout(ctx, existsTimeout)
	next, err := s.chain.SuccessorsOf(cctx, p.Hash)
	cancel()
	outcome := readOK
	switch {
	case errors.Is(err, ErrLinksUnsupported): // a rede respondeu
	case err != nil && ctx.Err() != nil:
		outcome = readAbandoned
	case err != nil:
		outcome = readFailed
	}
	s.reads.release(ticket, outcome, s.now(), time.Now())
	switch {
	case errors.Is(err, ErrLinksUnsupported):
		return SuccessorCheck{}, nil
	case err != nil && ctx.Err() != nil:
		return SuccessorCheck{}, fmt.Errorf("consultar sucessora on-chain: %w", ctx.Err())
	case err != nil:
		return SuccessorCheck{Unavailable: true}, nil
	}
	return SuccessorCheck{Successors: next}, nil
}

// chainReachable diz se a rede responde agora (mesmo limite da tela de status).
func (s *Service) chainReachable(ctx context.Context) bool {
	cctx, cancel := context.WithTimeout(ctx, inspectTimeout)
	defer cancel()
	_, err := s.chain.Inspect(cctx)
	return err == nil
}

// Verify confere os dados atuais do evento contra a prova gravada e o registro on-chain. A prova é recalculada na
// versão com que foi gravada; na v2, com os dados atuais do produto e o hash do evento que hoje vem antes dele
// (current.PrevHash), de modo que produto alterado ou evento apagado do meio da corrente viram TAMPERED.
func (s *Service) Verify(ctx context.Context, current EventData) (Verification, error) {
	p, err := s.repo.FindByEventID(ctx, current.EventID)
	if err != nil {
		return Verification{}, fmt.Errorf("buscar prova do evento %s: %w", current.EventID, err)
	}
	v := Verification{EventID: current.EventID}
	if p.HashUnreadable {
		// O hash gravado nem é um SHA-256: só existe assim se alguém mexeu no banco.
		v.Seal = SealTampered
		return v, nil
	}
	h, err := ComputeHash(p.CanonicalVersion, current)
	if errors.Is(err, ErrInvalidEvent) {
		// Os dados gravados nem formam uma prova válida (versão desconhecida, produto sem nome...): só existe
		// assim se alguém mexeu no banco.
		v.Seal = SealTampered
		return v, nil
	}
	if err != nil {
		return Verification{}, err
	}
	if h != p.Hash {
		v.Seal = SealTampered
		return v, nil
	}
	v.LocalMatches = true

	if p.OnChainTxHash == "" || s.chain == nil {
		v.Seal = SealPending
		return v, nil
	}
	// Blockchain inalcançável (ou lenta demais) não prova adulteração: prova pendente de confirmação. O disjuntor faz
	// uma rede travada ou lenta custar o limite uma vez, não uma vez por evento nem por requisição da rajada.
	ticket, ok := s.reads.acquire(s.now(), time.Now())
	if !ok {
		v.Seal = SealPending
		return v, nil
	}
	cctx, cancel := context.WithTimeout(ctx, existsTimeout)
	exists, err := s.chain.Exists(cctx, p.OnChainContract, p.Hash)
	cancel()
	outcome := readOK
	switch {
	case errors.Is(err, ErrUnknownContract): // a rede respondeu
	case err != nil && ctx.Err() != nil:
		outcome = readAbandoned
	case err != nil:
		outcome = readFailed
	}
	s.reads.release(ticket, outcome, s.now(), time.Now())
	if errors.Is(err, ErrUnknownContract) {
		// Registrada num contrato que não está configurado (ex.: trocado sem listar o antigo em ETH_LEGACY_CONTRACTS).
		// Não dá para conferir, o que não é o mesmo que adulterado.
		v.Seal = SealPending
		return v, nil
	}
	if err != nil {
		// Quem pediu desistiu (cliente fechou a conexão, servidor desligando): a rede não tem culpa. Nada de abrir o
		// disjuntor nem de devolver um veredito degradado, que o cache da verificação guardaria para os outros.
		if ctx.Err() != nil {
			return Verification{}, fmt.Errorf("verificar prova on-chain: %w", ctx.Err())
		}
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
