package verification

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// Products, Events e Verifier são as portas deste módulo; cmd/api as liga aos demais.
type Products interface {
	// Get devolve ErrProductNotFound se o produto não existe.
	Get(ctx context.Context, id string) (ProductInfo, error)
}

type Events interface {
	ListByProduct(ctx context.Context, productID string) ([]EventInfo, error)
}

// Verifier confere os dados atuais de um evento contra a prova gravada e o registro on-chain. Recebe o produto
// como está hoje e o hash da prova do evento que hoje vem antes dele (vazio se é o primeiro): as provas v2 cobrem
// os dois, então produto alterado ou evento apagado do meio da linha do tempo não conferem (decisão prova-v2-encadeada).
type Verifier interface {
	Verify(ctx context.Context, p ProductInfo, e EventInfo, prevProofHash string) (Check, error)
	// CheckSuccessor diz qual prova a blockchain registra como a seguinte à do evento (decisão sucessora-no-proofregistry): é o que pega o
	// último evento de um produto apagado do banco, que nenhum evento restante aponta.
	CheckSuccessor(ctx context.Context, e EventInfo) (SuccessorCheck, error)
}

const (
	defaultCacheTTL = 10 * time.Second
	maxCacheEntries = 2048
	// verifyParallelism limita as verificações simultâneas de um mesmo relatório (cada uma pode consultar a blockchain).
	verifyParallelism = 8
)

type Service struct {
	products Products
	events   Events
	verifier Verifier
	now      func() time.Time
	ttl      time.Duration

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	report  Report
	expires time.Time
}

// NewService cria o service. A rota é pública e cada verificação pode consultar a blockchain
// uma vez por evento, então o relatório de um produto fica em cache por poucos segundos.
func NewService(p Products, e Events, v Verifier) *Service {
	return &Service{products: p, events: e, verifier: v, ttl: defaultCacheTTL,
		now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }, cache: map[string]cached{}}
}

// WithCacheTTL ajusta o tempo de cache do relatório (0 desliga). Chame antes de servir requisições.
func (s *Service) WithCacheTTL(d time.Duration) *Service {
	s.ttl = d
	return s
}

func (s *Service) Verify(ctx context.Context, productID string) (Report, error) {
	if r, ok := s.fromCache(productID); ok {
		return r, nil
	}
	p, err := s.products.Get(ctx, productID)
	if err != nil {
		return Report{}, fmt.Errorf("buscar produto: %w", err)
	}
	events, err := s.events.ListByProduct(ctx, productID)
	if err != nil {
		return Report{}, fmt.Errorf("listar eventos: %w", err)
	}
	// Os eventos são conferidos em paralelo (com limite): com a rede lenta, o tempo é o de poucas consultas, não o
	// de uma por evento. A ordem do relatório segue a da linha do tempo.
	checks := make([]Check, len(events))
	headBranched := false
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(verifyParallelism)
	for i, e := range events {
		prev, next := "", "" // events vem do mais recente para o mais antigo: o anterior de i é i+1, o seguinte i-1
		if i+1 < len(events) {
			prev = events[i+1].ProofHash
		}
		if i > 0 {
			next = events[i-1].ProofHash
		}
		g.Go(func() error {
			c, err := s.verifier.Verify(gctx, p, e, prev)
			if err != nil {
				return fmt.Errorf("verificar evento %s: %w", e.ID, err)
			}
			branched, err := s.checkSuccessor(gctx, e, next, &c)
			if err != nil {
				return err
			}
			if branched && i == 0 {
				headBranched = true // decidido depois de reler a linha do tempo
			} else if branched {
				c.Seal = SealTampered
			}
			checks[i] = c
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return Report{}, err
	}
	if headBranched {
		// Antes de acusar o topo, relê a linha do tempo: um evento criado e registrado entre a leitura e a consulta
		// é a sucessora legítima, não um evento apagado.
		again, err := s.events.ListByProduct(ctx, productID)
		if err != nil {
			return Report{}, fmt.Errorf("reler eventos: %w", err)
		}
		if len(again) == 0 || again[0].ID == events[0].ID {
			checks[0].Seal = SealTampered
		}
	}
	rep := Report{Product: p, CheckedAt: s.now(), Events: make([]EventReport, len(events))}
	for i, e := range events {
		rep.Events[i] = EventReport{Event: e, Check: checks[i]}
	}
	rep.Seal = overall(checks)
	s.store(productID, rep)
	return rep, nil
}

// checkSuccessor confere na blockchain a sucessora anotada para a prova do evento (decisão sucessora-no-proofregistry) contra [next], o hash
// da prova do evento seguinte na linha do tempo (vazio no mais recente). Outra sucessora registrada quer dizer que
// um evento depois deste foi apagado, ou que um galho foi criado no lugar dele: devolve true (quem chama decide; no
// topo, só depois de reler a linha do tempo). Sem sucessora registrada não há o que dizer: o evento seguinte pode
// estar pendente. Rede fora: um selo íntegro cai para pendente, nunca para adulterado. Consulta sempre que a prova
// local confere, mesmo com o registro do próprio evento pendente: a sucessora registrada basta como prova.
func (s *Service) checkSuccessor(ctx context.Context, e EventInfo, next string, c *Check) (bool, error) {
	if c.Seal == SealTampered || !c.LocalMatches {
		return false, nil
	}
	sc, err := s.verifier.CheckSuccessor(ctx, e)
	if err != nil {
		return false, fmt.Errorf("conferir a sucessora do evento %s: %w", e.ID, err)
	}
	if sc.Unavailable {
		if c.Seal == SealIntact {
			c.Seal = SealPending
		}
		return false, nil
	}
	for _, s := range sc.Successors {
		if !strings.EqualFold(s, next) {
			return true, nil // qualquer contrato com outra sucessora basta
		}
	}
	return false, nil
}

// overall devolve o pior veredito: um evento adulterado basta para o produto todo ser Adulterado.
func overall(checks []Check) Seal {
	if len(checks) == 0 {
		return SealNone
	}
	result := SealIntact
	for _, c := range checks {
		switch c.Seal {
		case SealTampered:
			return SealTampered
		case SealPending:
			result = SealPending
		}
	}
	return result
}

func (s *Service) fromCache(id string) (Report, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cache[id]
	if !ok || !s.now().Before(c.expires) {
		return Report{}, false
	}
	return c.report, true
}

func (s *Service) store(id string, r Report) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cache) >= maxCacheEntries {
		now := s.now()
		for k, c := range s.cache {
			if !now.Before(c.expires) {
				delete(s.cache, k)
			}
		}
		if len(s.cache) >= maxCacheEntries { // ainda cheio: descarta tudo em vez de crescer sem limite
			s.cache = map[string]cached{}
		}
	}
	s.cache[id] = cached{report: r, expires: s.now().Add(s.ttl)}
}
