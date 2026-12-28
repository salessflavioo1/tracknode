package event

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	// Insert devolve ErrDuplicateClientEvent se o clientEventId já existe.
	Insert(ctx context.Context, e Event) error
	// FindByClientEventID devolve ErrNotFound se não existir.
	FindByClientEventID(ctx context.Context, clientEventID string) (Event, error)
	FindByID(ctx context.Context, id string) (Event, error)
	// ListByProduct devolve do mais recente para o mais antigo.
	ListByProduct(ctx context.Context, productID string) ([]Event, error)
	// ListByProductPage devolve uma página, do mais recente para o mais antigo.
	ListByProductPage(ctx context.Context, productID string, p Page) ([]Event, error)
	// LatestByProducts devolve o evento mais recente de cada produto (os sem evento ficam fora).
	LatestByProducts(ctx context.Context, productIDs []string) ([]Event, error)
	// LatestByProductForUpdate devolve o evento mais recente do produto com leitura travada (o último confirmado)
	// ou ErrNotFound. Só faz sentido dentro de WithinTx.
	LatestByProductForUpdate(ctx context.Context, productID string) (Event, error)
}

// TxRunner roda fn numa transação que os repositories dos três módulos compartilham pelo ctx.
type TxRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Products é a porta para o módulo de produtos. A implementação devolve ErrProductNotFound
// quando o produto não existe e deve rodar na transação do ctx. ApplyStatus trava a linha do produto até o fim
// da transação (UPDATE), o que põe em fila as criações de evento do mesmo produto, e devolve o cadastro.
type Products interface {
	// CheckOwned devolve ErrProductNotFound se o produto não existe ou é de outra empresa.
	CheckOwned(ctx context.Context, companyID, productID string) error
	ApplyStatus(ctx context.Context, companyID, productID, productStatus string) (ProductSnapshot, error)
	// Lock trava a linha do produto e devolve o cadastro, sem mudar a situação e sem conferir a empresa.
	Lock(ctx context.Context, productID string) (ProductSnapshot, error)
}

// Proofs é a porta para o módulo de prova. Record grava a prova local na transação do ctx
// e nunca fala com a blockchain. Lookup devolve só as provas que existem.
type Proofs interface {
	Record(ctx context.Context, in ProofInput) error
	Lookup(ctx context.Context, eventIDs []string) (map[string]ProofInfo, error)
}

type Service struct {
	repo     Repository
	tx       TxRunner
	products Products
	proofs   Proofs
	now      func() time.Time
}

func NewService(repo Repository, tx TxRunner, products Products, proofs Proofs) *Service {
	return &Service{
		repo: repo, tx: tx, products: products, proofs: proofs,
		now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) },
	}
}

// Create registra o evento, move o produto de status e grava a prova local, tudo na mesma
// transação. É idempotente por ClientEventID: repetir no mesmo produto devolve o evento já criado;
// a mesma chave em outro produto devolve ErrClientEventConflict e não grava nada. Produto de outra empresa é
// ErrProductNotFound antes de qualquer outra conferência, para a resposta não revelar que ele existe.
func (s *Service) Create(ctx context.Context, in CreateInput) (Event, error) {
	tr, err := validate(&in)
	if err != nil {
		return Event{}, err
	}

	if err := s.products.CheckOwned(ctx, in.CompanyID, in.ProductID); err != nil {
		return Event{}, fmt.Errorf("conferir produto: %w", err)
	}

	var created Event
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		existing, err := s.repo.FindByClientEventID(ctx, in.ClientEventID)
		if err == nil {
			if existing.ProductID != in.ProductID {
				return ErrClientEventConflict
			}
			created = existing
			return nil
		}
		if !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("conferir clientEventId: %w", err)
		}

		snap, err := s.products.ApplyStatus(ctx, in.CompanyID, in.ProductID, tr.ProductStatus)
		if err != nil {
			return fmt.Errorf("atualizar produto: %w", err)
		}
		e := Event{
			ID: uuid.NewString(), ProductID: in.ProductID, Status: in.Status, Stage: tr.Stage,
			Location: in.Location, Description: in.Description, RecordedAt: in.RecordedAt.UTC().Truncate(time.Microsecond),
			LatitudeE5: in.LatitudeE5, LongitudeE5: in.LongitudeE5, AccuracyCm: in.AccuracyCm, ClientEventID: in.ClientEventID,
		}
		created, err = s.append(ctx, e, snap)
		return err
	})
	if errors.Is(err, ErrDuplicateClientEvent) {
		// Duas requisições com o mesmo clientEventId correram juntas: a outra venceu.
		existing, findErr := s.repo.FindByClientEventID(ctx, in.ClientEventID)
		if findErr != nil {
			return Event{}, fmt.Errorf("reler evento duplicado: %w", findErr)
		}
		if existing.ProductID != in.ProductID {
			return Event{}, ErrClientEventConflict
		}
		s.attachProof(ctx, &existing)
		return existing, nil
	}
	if err != nil {
		return Event{}, err
	}
	s.attachProof(ctx, &created)
	return created, nil
}

// append põe o evento no fim da linha do tempo e grava a prova. Roda na transação do ctx, com a linha do produto já
// travada por quem chama; preenche o instante, que é o do servidor.
func (s *Service) append(ctx context.Context, e Event, snap ProductSnapshot) (Event, error) {
	// Corrente de provas (decisão prova-v2-encadeada): com a linha do produto já travada, o último evento é estável até o commit.
	now := s.now()
	prevHash := ""
	prev, err := s.repo.LatestByProductForUpdate(ctx, e.ProductID)
	switch {
	case err == nil:
		if err := s.checkOrder(ctx, prev, e); err != nil {
			return Event{}, err
		}
		found, err := s.proofs.Lookup(ctx, []string{prev.ID})
		if err != nil {
			return Event{}, fmt.Errorf("buscar prova do evento anterior: %w", err)
		}
		p, ok := found[prev.ID]
		if !ok {
			// O evento anterior existe sem prova legível (apagada ou estragada no banco): recomeçar a corrente
			// com prevHash vazio deixaria apagar o histórico anterior sem rastro. Melhor não gravar.
			return Event{}, fmt.Errorf("%w: evento anterior %s sem prova legível", ErrBrokenChain, prev.ID)
		}
		prevHash = p.Hash
		// A linha do tempo é ordenada por OccurredAt: ele nunca volta atrás no mesmo produto, mesmo que o
		// relógio do servidor volte, senão a ordem da corrente e a da verificação divergiriam.
		if !now.After(prev.OccurredAt) {
			now = prev.OccurredAt.Add(time.Microsecond)
		}
	case errors.Is(err, ErrNotFound):
	default:
		return Event{}, fmt.Errorf("buscar evento anterior: %w", err)
	}
	e.OccurredAt, e.CreatedAt = now, now
	if err := s.repo.Insert(ctx, e); err != nil {
		return Event{}, fmt.Errorf("gravar evento: %w", err)
	}
	if err := s.proofs.Record(ctx, ProofInput{
		EventID: e.ID, ProductID: e.ProductID, Status: string(e.Status), Location: e.Location, Description: e.Description,
		OccurredAt: e.OccurredAt, LatitudeE5: e.LatitudeE5, LongitudeE5: e.LongitudeE5,
		Product: snap, PrevHash: prevHash,
	}); err != nil {
		return Event{}, fmt.Errorf("gravar prova: %w", err)
	}
	return e, nil
}

// checkOrder confere a ordem das etapas (decisão ordem-das-etapas). Mudança de dono não é etapa: não é barrada por ela, e
// a etapa nova se compara com a última da equipe, mesmo que o item tenha mudado de dono depois.
func (s *Service) checkOrder(ctx context.Context, prev, next Event) error {
	if next.Stage == StageOwnership {
		return nil
	}
	if prev.Stage == StageOwnership {
		all, err := s.repo.ListByProduct(ctx, next.ProductID)
		if err != nil {
			return fmt.Errorf("buscar a última etapa: %w", err)
		}
		i := slices.IndexFunc(all, func(e Event) bool { return e.Stage != StageOwnership })
		if i < 0 {
			return nil
		}
		prev = all[i]
	}
	if !allowedAfter(prev.Status, next.Status) {
		return fmt.Errorf("%w: %s não pode vir depois de %s", ErrOutOfOrder, next.Status, prev.Status)
	}
	return nil
}

// RecordOwnership registra na linha do tempo que o item mudou de dono, sem dizer de quem nem para quem. Roda na
// transação do ctx, aberta pelo módulo de posse.
func (s *Service) RecordOwnership(ctx context.Context, productID string, status Status) error {
	if status != StatusClaimed && status != StatusTransferred {
		return fmt.Errorf("%w: status de posse %q desconhecido", ErrInvalid, status)
	}
	snap, err := s.products.Lock(ctx, productID)
	if err != nil {
		return fmt.Errorf("travar produto: %w", err)
	}
	_, err = s.append(ctx, Event{
		ID: uuid.NewString(), ProductID: productID, Status: status, Stage: StageOwnership, RecordedAt: s.now(), ClientEventID: uuid.NewString(),
	}, snap)
	return err
}

// attachProof preenche a prova do evento para a resposta. Falha aqui não falha o Create: o evento
// já está gravado e o cliente, ao repetir o clientEventId, receberia o mesmo evento de qualquer forma.
func (s *Service) attachProof(ctx context.Context, e *Event) {
	if e.Proof != nil {
		return
	}
	found, err := s.proofs.Lookup(ctx, []string{e.ID})
	if err != nil {
		return
	}
	if p, ok := found[e.ID]; ok {
		e.Proof = &p
	}
}

// ListByProduct devolve a linha do tempo do produto, mais recente primeiro, com a prova de cada evento.
func (s *Service) ListByProduct(ctx context.Context, productID string) ([]Event, error) {
	events, err := s.repo.ListByProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}
	return s.withProofs(ctx, events)
}

// PrevProofHash devolve, pela linha do tempo de agora, o hash da prova do evento imediatamente anterior ao [eventID]
// no mesmo produto: vazio se ele é o primeiro ou se o anterior está sem prova legível (decisão sucessora-no-proofregistry, conferência do elo
// antes do registro on-chain). Evento inexistente (prova órfã, só com o banco mexido): vazio, para a prova ser
// registrada sem elo em vez de travar o reenvio das demais.
func (s *Service) PrevProofHash(ctx context.Context, eventID string) (string, error) {
	e, err := s.repo.FindByID(ctx, eventID)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("buscar evento: %w", err)
	}
	list, err := s.ListByProduct(ctx, e.ProductID)
	if err != nil {
		return "", err
	}
	for i := range list {
		if list[i].ID != eventID {
			continue
		}
		if i+1 < len(list) && list[i+1].Proof != nil {
			return list[i+1].Proof.Hash, nil
		}
		return "", nil
	}
	return "", nil
}

// Limites de página da listagem HTTP. A verificação pública usa ListByProduct, que precisa da corrente inteira.
const (
	DefaultPageLimit = 100
	MaxPageLimit     = 500
)

// ListByProductPage devolve uma página da linha do tempo (mais recente primeiro) com a prova de cada evento, e o
// cursor da próxima página (nil se esta foi a última). Produto inexistente ou de outra empresa: ErrProductNotFound.
func (s *Service) ListByProductPage(ctx context.Context, companyID, productID string, p Page) ([]Event, *Cursor, error) {
	if err := s.products.CheckOwned(ctx, companyID, productID); err != nil {
		return nil, nil, fmt.Errorf("conferir produto: %w", err)
	}
	if p.Limit <= 0 {
		p.Limit = DefaultPageLimit
	}
	p.Limit = min(p.Limit, MaxPageLimit)
	want := p.Limit
	p.Limit++ // um a mais diz se há próxima página
	events, err := s.repo.ListByProductPage(ctx, productID, p)
	if err != nil {
		return nil, nil, fmt.Errorf("listar eventos: %w", err)
	}
	var next *Cursor
	if len(events) > want {
		events = events[:want]
		last := events[want-1]
		next = &Cursor{At: last.OccurredAt, ID: last.ID}
	}
	events, err = s.withProofs(ctx, events)
	if err != nil {
		return nil, nil, err
	}
	return events, next, nil
}

func (s *Service) withProofs(ctx context.Context, events []Event) ([]Event, error) {
	ids := make([]string, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}
	proofs, err := s.proofs.Lookup(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("buscar provas: %w", err)
	}
	for i := range events {
		if p, ok := proofs[events[i].ID]; ok {
			events[i].Proof = &p
		}
	}
	return events, nil
}

func validate(in *CreateInput) (transition, error) {
	tr, ok := transitions[in.Status]
	if !ok {
		return transition{}, fmt.Errorf("%w: status %q desconhecido", ErrInvalid, in.Status)
	}
	if strings.TrimSpace(in.ProductID) == "" {
		return transition{}, fmt.Errorf("%w: produto é obrigatório", ErrInvalid)
	}
	// UUIDs na forma canônica (minúsculas): o MySQL/MariaDB compara ids sem diferenciar maiúsculas e o
	// PostgreSQL diferencia. Sem isto, o mesmo clientEventId em maiúsculas duplicaria o evento só no PG,
	// e o productId entraria na prova com a grafia que o cliente mandou.
	cid, err := uuid.Parse(in.ClientEventID)
	if err != nil {
		return transition{}, fmt.Errorf("%w: clientEventId deve ser um UUID", ErrInvalid)
	}
	in.ClientEventID = cid.String()
	if pid, err := uuid.Parse(in.ProductID); err == nil {
		in.ProductID = pid.String()
	}
	if in.RecordedAt.IsZero() {
		return transition{}, fmt.Errorf("%w: recordedAt é obrigatório", ErrInvalid)
	}
	in.Location = strings.TrimSpace(in.Location)
	in.Description = strings.TrimSpace(in.Description)
	if len(in.Location) > 200 || len(in.Description) > 2000 {
		return transition{}, fmt.Errorf("%w: local (máx. 200) ou descrição (máx. 2000) longo demais", ErrInvalid)
	}
	if (in.LatitudeE5 == nil) != (in.LongitudeE5 == nil) {
		return transition{}, fmt.Errorf("%w: latitude e longitude vêm juntas", ErrInvalid)
	}
	if in.LatitudeE5 != nil && (abs(*in.LatitudeE5) > 90_00000 || abs(*in.LongitudeE5) > 180_00000) {
		return transition{}, fmt.Errorf("%w: coordenadas fora do intervalo", ErrInvalid)
	}
	if in.AccuracyCm != nil && *in.AccuracyCm < 0 {
		return transition{}, fmt.Errorf("%w: precisão negativa", ErrInvalid)
	}
	return tr, nil
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// LatestByProducts devolve o evento mais recente de cada produto, com a prova. Quem chama já conferiu a empresa.
func (s *Service) LatestByProducts(ctx context.Context, productIDs []string) (map[string]Event, error) {
	es, err := s.repo.LatestByProducts(ctx, productIDs)
	if err != nil {
		return nil, fmt.Errorf("listar últimos eventos: %w", err)
	}
	ids := make([]string, len(es))
	for i, e := range es {
		ids[i] = e.ID
	}
	proofs, err := s.proofs.Lookup(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("buscar provas dos últimos eventos: %w", err)
	}
	out := make(map[string]Event, len(es))
	for _, e := range es {
		if p, ok := proofs[e.ID]; ok {
			e.Proof = &p
		}
		out[e.ProductID] = e
	}
	return out, nil
}

// MaxBatch é quantos itens cabem num registro em lote. O cliente divide seleções maiores, e cada pedido fica curto.
const MaxBatch = 100

// CreateMany registra a mesma etapa em vários produtos. Cada um tem a própria transação: o recusado não desfaz os
// outros, e o erro dele vem na mesma posição do resultado. Repetir o pedido com os mesmos clientEventId não duplica.
func (s *Service) CreateMany(ctx context.Context, in []CreateInput) ([]BatchResult, error) {
	if len(in) == 0 || len(in) > MaxBatch {
		return nil, fmt.Errorf("%w: informe de 1 a %d itens", ErrInvalid, MaxBatch)
	}
	seen := make(map[string]bool, len(in))
	for i := range in {
		if _, err := validate(&in[i]); err != nil {
			return nil, err // dado comum a todos ou UUID malformado: nada é gravado
		}
		if seen[in[i].ProductID] {
			return nil, fmt.Errorf("%w: item repetido no pedido", ErrInvalid)
		}
		seen[in[i].ProductID] = true
	}
	out := make([]BatchResult, len(in))
	for i, one := range in {
		e, err := s.Create(ctx, one)
		out[i] = BatchResult{ProductID: one.ProductID, Event: e, Err: err}
	}
	return out, nil
}
