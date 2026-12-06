package verification

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Products, Events e Verifier são as portas deste módulo; cmd/api as liga aos demais.
type Products interface {
	// Get devolve ErrProductNotFound se o produto não existe.
	Get(ctx context.Context, id string) (ProductInfo, error)
}

type Events interface {
	ListByProduct(ctx context.Context, productID string) ([]EventInfo, error)
}

// Verifier confere os dados atuais de um evento contra a prova gravada e o registro on-chain.
type Verifier interface {
	Verify(ctx context.Context, e EventInfo) (Check, error)
}

const (
	defaultCacheTTL = 10 * time.Second
	maxCacheEntries = 2048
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
	rep := Report{Product: p, CheckedAt: s.now(), Events: make([]EventReport, 0, len(events))}
	checks := make([]Check, 0, len(events))
	for _, e := range events {
		c, err := s.verifier.Verify(ctx, e)
		if err != nil {
			return Report{}, fmt.Errorf("verificar evento %s: %w", e.ID, err)
		}
		rep.Events = append(rep.Events, EventReport{Event: e, Check: c})
		checks = append(checks, c)
	}
	rep.Seal = overall(checks)
	s.store(productID, rep)
	return rep, nil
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
