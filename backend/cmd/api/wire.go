package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/product"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"github.com/salessflavioo1/tracknode/backend/internal/verification"
)

// app é a raiz de composição: aqui, e só aqui, os módulos se conhecem.
type app struct {
	users    *auth.Service
	products *product.Service
	events   *event.Service
	proofs   *proof.Service
	verify   *verification.Service
}

// authOpts reúne o que o módulo auth precisa e que vem da configuração.
type authOpts struct {
	Hasher     auth.PasswordHasher
	Tokens     auth.AccessTokens
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// newApp escolhe os repositories do dialeto ativo e liga os módulos pelas portas.
// chain == nil deixa toda prova pendente (blockchain desligada).
func newApp(d db.Dialect, m *db.Manager, chain proof.ChainRegistry, ao authOpts) (*app, error) {
	var (
		userRepo    auth.Repository
		sessionRepo auth.SessionRepository
		productRepo product.Repository
		eventRepo   event.Repository
		proofRepo   proof.Repository
	)
	switch d {
	case db.Postgres:
		ar := auth.NewPGRepository(m)
		userRepo, sessionRepo = ar, ar
		productRepo, eventRepo, proofRepo = product.NewPGRepository(m), event.NewPGRepository(m), proof.NewPGRepository(m)
	case db.MySQL:
		ar := auth.NewMySQLRepository(m)
		userRepo, sessionRepo = ar, ar
		productRepo, eventRepo, proofRepo = product.NewMySQLRepository(m), event.NewMySQLRepository(m), proof.NewMySQLRepository(m)
	default:
		return nil, fmt.Errorf("dialeto %q sem repositories", d)
	}
	return compose(m, userRepo, sessionRepo, productRepo, eventRepo, proofRepo, chain, ao)
}

func compose(m *db.Manager, users auth.Repository, sessions auth.SessionRepository, products product.Repository, events event.Repository,
	proofs proof.Repository, chain proof.ChainRegistry, ao authOpts) (*app, error) {
	userSvc, err := auth.NewService(auth.Deps{
		Users: users, Sessions: sessions, Hasher: ao.Hasher, Tokens: ao.Tokens, Tx: m, AccessTTL: ao.AccessTTL, RefreshTTL: ao.RefreshTTL,
	})
	if err != nil {
		return nil, err
	}
	productSvc := product.NewService(products)
	proofSvc := proof.NewService(proofs, chain)
	eventSvc := event.NewService(events, m, eventProducts{productSvc}, eventProofs{proofSvc})
	proofSvc.WithTimeline(eventSvc) // o reenvio confere o elo na linha do tempo antes de anotá-lo on-chain (decisão sucessora-no-proofregistry)
	return &app{
		users: userSvc, products: productSvc, proofs: proofSvc, events: eventSvc,
		verify: verification.NewService(verificationProducts{productSvc}, verificationEvents{eventSvc}, verificationVerifier{proofSvc}),
	}, nil
}

// bootstrapAdmin cria o primeiro ADMIN quando o banco ainda não tem usuários.
func (a *app) bootstrapAdmin(ctx context.Context, email, password string) (bool, error) {
	if email == "" {
		return false, nil
	}
	existing, err := a.users.List(ctx)
	if err != nil {
		return false, err
	}
	if len(existing) > 0 {
		return false, nil
	}
	if _, err := a.users.CreateUser(ctx, email, password, auth.RoleAdmin); err != nil {
		return false, fmt.Errorf("criar administrador inicial: %w", err)
	}
	return true, nil
}

// eventProducts adapta product.Service à porta event.Products.
type eventProducts struct{ svc *product.Service }

// ApplyStatus muda o status (o UPDATE trava a linha do produto até o fim da transação) e devolve o cadastro, que
// entra na prova. As duas chamadas rodam na transação do ctx.
func (p eventProducts) ApplyStatus(ctx context.Context, productID, status string) (event.ProductSnapshot, error) {
	err := p.svc.ApplyStatus(ctx, productID, product.Status(status))
	if errors.Is(err, product.ErrNotFound) {
		return event.ProductSnapshot{}, event.ErrProductNotFound
	}
	if err != nil {
		return event.ProductSnapshot{}, err
	}
	pr, err := p.svc.Get(ctx, productID)
	if err != nil {
		return event.ProductSnapshot{}, fmt.Errorf("ler cadastro do produto: %w", err)
	}
	return event.ProductSnapshot{Name: pr.Name, SKU: pr.SKU, Origin: pr.Origin, LotCode: pr.LotCode, Description: pr.Description}, nil
}

// proofFields é o que entra na prova, montado do mesmo jeito na criação e na verificação: os dois caminhos passam
// por proofData, então um campo novo não fica esquecido num deles.
type proofFields struct {
	EventID, ProductID, Status, Location, Description string
	OccurredAt                                        time.Time
	LatitudeE5, LongitudeE5                           *int64
	Name, SKU, Origin, LotCode, ProductDescription    string
	PrevHash                                          string
}

func proofData(f proofFields) proof.EventData {
	return proof.EventData{
		EventID: f.EventID, ProductID: f.ProductID, Status: f.Status, Location: f.Location, Description: f.Description,
		OccurredAt: f.OccurredAt, LatitudeE5: f.LatitudeE5, LongitudeE5: f.LongitudeE5,
		Product:  proof.ProductData{Name: f.Name, SKU: f.SKU, Origin: f.Origin, LotCode: f.LotCode, Description: f.ProductDescription},
		PrevHash: f.PrevHash,
	}
}

// eventProofs adapta proof.Service à porta event.Proofs.
type eventProofs struct{ svc *proof.Service }

func (p eventProofs) Record(ctx context.Context, in event.ProofInput) error {
	_, err := p.svc.Record(ctx, proofData(proofFields{
		EventID: in.EventID, ProductID: in.ProductID, Status: in.Status, Location: in.Location, Description: in.Description,
		OccurredAt: in.OccurredAt, LatitudeE5: in.LatitudeE5, LongitudeE5: in.LongitudeE5,
		Name: in.Product.Name, SKU: in.Product.SKU, Origin: in.Product.Origin, LotCode: in.Product.LotCode,
		ProductDescription: in.Product.Description, PrevHash: in.PrevHash,
	}))
	return err
}

func (p eventProofs) Lookup(ctx context.Context, ids []string) (map[string]event.ProofInfo, error) {
	found, err := p.svc.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]event.ProofInfo, len(found))
	for id, pr := range found {
		out[id] = event.ProofInfo{Hash: pr.Hash.Hex(), OnChainTxHash: pr.OnChainTxHash}
	}
	return out, nil
}

// verificationProducts adapta product.Service à porta verification.Products.
type verificationProducts struct{ svc *product.Service }

func (p verificationProducts) Get(ctx context.Context, id string) (verification.ProductInfo, error) {
	pr, err := p.svc.Get(ctx, id)
	if errors.Is(err, product.ErrNotFound) {
		return verification.ProductInfo{}, verification.ErrProductNotFound
	}
	if err != nil {
		return verification.ProductInfo{}, err
	}
	return verification.ProductInfo{
		ID: pr.ID, Name: pr.Name, SKU: pr.SKU, Origin: pr.Origin, LotCode: pr.LotCode, Description: pr.Description, Status: string(pr.CurrentStatus),
	}, nil
}

// verificationEvents adapta event.Service à porta verification.Events.
type verificationEvents struct{ svc *event.Service }

func (e verificationEvents) ListByProduct(ctx context.Context, productID string) ([]verification.EventInfo, error) {
	events, err := e.svc.ListByProduct(ctx, productID)
	if err != nil {
		return nil, err
	}
	out := make([]verification.EventInfo, len(events))
	for i, ev := range events {
		out[i] = verification.EventInfo{
			ID: ev.ID, ProductID: ev.ProductID, Status: string(ev.Status), Stage: string(ev.Stage), Location: ev.Location, Description: ev.Description,
			OccurredAt: ev.OccurredAt, LatitudeE5: ev.LatitudeE5, LongitudeE5: ev.LongitudeE5, AccuracyCm: ev.AccuracyCm,
		}
		if ev.Proof != nil {
			out[i].ProofHash, out[i].OnChainTxHash = ev.Proof.Hash, ev.Proof.OnChainTxHash
		}
	}
	return out, nil
}

// verificationVerifier adapta proof.Service à porta verification.Verifier.
type verificationVerifier struct{ svc *proof.Service }

func (v verificationVerifier) Verify(ctx context.Context, p verification.ProductInfo, e verification.EventInfo, prevProofHash string) (verification.Check, error) {
	res, err := v.svc.Verify(ctx, proofData(proofFields{
		EventID: e.ID, ProductID: e.ProductID, Status: e.Status, Location: e.Location, Description: e.Description,
		OccurredAt: e.OccurredAt, LatitudeE5: e.LatitudeE5, LongitudeE5: e.LongitudeE5,
		Name: p.Name, SKU: p.SKU, Origin: p.Origin, LotCode: p.LotCode, ProductDescription: p.Description, PrevHash: prevProofHash,
	}))
	if errors.Is(err, proof.ErrNotFound) {
		// Evento sem prova só existe se alguém o inseriu direto no banco: não é íntegro.
		return verification.Check{Seal: verification.SealTampered}, nil
	}
	if err != nil {
		return verification.Check{}, err
	}
	return verification.Check{
		Seal: verification.Seal(res.Seal), LocalMatches: res.LocalMatches, OnChainChecked: res.OnChainChecked, OnChainMatches: res.OnChainMatches,
	}, nil
}

func (v verificationVerifier) CheckSuccessor(ctx context.Context, e verification.EventInfo) (verification.SuccessorCheck, error) {
	res, err := v.svc.CheckSuccessor(ctx, e.ID)
	if err != nil {
		return verification.SuccessorCheck{}, err
	}
	out := verification.SuccessorCheck{Unavailable: res.Unavailable}
	for _, h := range res.Successors {
		out.Successors = append(out.Successors, h.Hex())
	}
	return out, nil
}
