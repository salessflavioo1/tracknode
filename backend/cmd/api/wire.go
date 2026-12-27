package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/catalog"
	"github.com/salessflavioo1/tracknode/backend/internal/company"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/ownership"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/files"
	"github.com/salessflavioo1/tracknode/backend/internal/product"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"github.com/salessflavioo1/tracknode/backend/internal/verification"
)

// app é a raiz de composição: aqui, e só aqui, os módulos se conhecem.
type app struct {
	users     *auth.Service
	companies *company.Service
	catalog   *catalog.Service
	products  *product.Service
	events    *event.Service
	proofs    *proof.Service
	verify    *verification.Service
	ownership *ownership.Service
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
	r, err := newRepos(d, m)
	if err != nil {
		return nil, err
	}
	return compose(m, r, chain, ao)
}

// repos são os repositories do dialeto ativo.
type repos struct {
	users     auth.Repository
	sessions  auth.SessionRepository
	companies company.Repository
	catalog   catalog.Repository
	products  product.Repository
	events    event.Repository
	proofs    proof.Repository
	ownership ownership.Repository
}

func newRepos(d db.Dialect, m *db.Manager) (repos, error) {
	switch d {
	case db.Postgres:
		ar := auth.NewPGRepository(m)
		return repos{
			users: ar, sessions: ar, companies: company.NewPGRepository(m), catalog: catalog.NewPGRepository(m),
			products: product.NewPGRepository(m), events: event.NewPGRepository(m), proofs: proof.NewPGRepository(m),
			ownership: ownership.NewPGRepository(m),
		}, nil
	case db.MySQL:
		ar := auth.NewMySQLRepository(m)
		return repos{
			users: ar, sessions: ar, companies: company.NewMySQLRepository(m), catalog: catalog.NewMySQLRepository(m),
			products: product.NewMySQLRepository(m), events: event.NewMySQLRepository(m), proofs: proof.NewMySQLRepository(m),
			ownership: ownership.NewMySQLRepository(m),
		}, nil
	}
	return repos{}, fmt.Errorf("dialeto %q sem repositories", d)
}

func compose(m *db.Manager, r repos, chain proof.ChainRegistry, ao authOpts) (*app, error) {
	userSvc, err := auth.NewService(auth.Deps{
		Users: r.users, Companies: authCompanies{r.companies}, Sessions: r.sessions, Hasher: ao.Hasher, Tokens: ao.Tokens, Tx: m, AccessTTL: ao.AccessTTL, RefreshTTL: ao.RefreshTTL,
	})
	if err != nil {
		return nil, err
	}
	productSvc := product.NewService(r.products)
	proofSvc := proof.NewService(r.proofs, chain)
	eventSvc := event.NewService(r.events, m, eventProducts{productSvc}, eventProofs{proofSvc})
	proofSvc.WithTimeline(eventSvc) // o reenvio confere o elo na linha do tempo antes de anotá-lo on-chain (decisão sucessora-no-proofregistry)
	productSvc.WithTimeline(productTimeline{eventSvc})
	ownershipSvc := ownership.NewService(r.ownership, m, ownershipItems{productSvc})
	companySvc := company.NewService(r.companies, m, companyAdmins{userSvc}, event.ValidStatus)
	catalogSvc := catalog.NewService(r.catalog, m, catalogItems{productSvc, eventSvc, ownershipSvc})
	return &app{
		ownership: ownershipSvc,
		users:     userSvc, products: productSvc, proofs: proofSvc, events: eventSvc,
		companies: companySvc,
		catalog:   catalogSvc,
		verify:    verification.NewService(verificationProducts{productSvc, companySvc, catalogSvc}, verificationEvents{eventSvc}, verificationVerifier{proofSvc}),
	}, nil
}

// bootstrapAdmin cria o primeiro ADMIN da empresa inicial quando ela ainda não tem usuários.
func (a *app) bootstrapAdmin(ctx context.Context, email, password string) (bool, error) {
	if email == "" {
		return false, nil
	}
	existing, err := a.users.List(ctx, company.InitialID)
	if err != nil {
		return false, err
	}
	if len(existing) > 0 {
		return false, nil
	}
	if _, err := a.users.CreateUser(ctx, company.InitialID, email, password, auth.RoleAdmin); err != nil {
		return false, fmt.Errorf("criar administrador inicial: %w", err)
	}
	return true, nil
}

// bootstrapPlatform cria a conta da plataforma, que cadastra as empresas. Sem e-mail configurado, não faz nada.
func (a *app) bootstrapPlatform(ctx context.Context, email, password string) (bool, error) {
	if email == "" {
		return false, nil
	}
	created, err := a.users.EnsurePlatformUser(ctx, email, password)
	if err != nil {
		return false, fmt.Errorf("criar conta da plataforma: %w", err)
	}
	return created, nil
}

// companyOf dá a empresa de quem fez o pedido, para os handlers que não conhecem o módulo auth.
func companyOf(ctx context.Context) string {
	c, _ := auth.ClaimsFrom(ctx)
	return c.CompanyID
}

// authCompanies adapta company.Repository à porta auth.Companies. Usa o repository, e não o service, porque o
// service de empresas depende do de contas para criar o primeiro administrador.
type authCompanies struct{ repo company.Repository }

func (c authCompanies) Active(ctx context.Context, id string) (bool, error) {
	co, err := c.repo.FindByID(ctx, id)
	if errors.Is(err, company.ErrNotFound) {
		return false, nil
	}
	return co.Active, err
}

// companyAdmins adapta auth.Service à porta company.Admins.
type companyAdmins struct{ svc *auth.Service }

func (a companyAdmins) CreateFirstAdmin(ctx context.Context, companyID, email, password string) error {
	_, err := a.svc.CreateUser(ctx, companyID, email, password, auth.RoleAdmin)
	switch {
	case errors.Is(err, auth.ErrInvalid):
		return fmt.Errorf("%w: %v", company.ErrInvalid, err)
	case errors.Is(err, auth.ErrEmailConflict):
		return company.ErrAdminEmailConflict
	}
	return err
}

// catalogItems adapta product, event e ownership à porta catalog.Items: cada item nasce com o evento Criado, que
// grava a prova local, e com o código secreto. Tudo na transação do ctx, aberta pelo catálogo.
type catalogItems struct {
	products *product.Service
	events   *event.Service
	codes    *ownership.Service
}

func (c catalogItems) Create(ctx context.Context, items []catalog.NewItem) ([]catalog.Item, error) {
	in := make([]product.ItemInput, len(items))
	for i, it := range items {
		in[i] = product.ItemInput{
			CompanyID: it.CompanyID, Name: it.Name, SKU: it.SKU, Origin: it.Origin, Description: it.Description,
			Numbered: product.Numbered{ModelID: it.ModelID, Collection: it.Collection, ModelCode: it.ModelCode, Serial: it.Serial, EditionSize: it.EditionSize, Attributes: it.Attributes},
		}
	}
	created, err := c.products.CreateItems(ctx, in)
	if errors.Is(err, product.ErrSKUConflict) {
		return nil, catalog.ErrItemCodeConflict
	}
	if err != nil {
		return nil, err
	}
	for _, p := range created {
		if _, err := c.events.Create(ctx, event.CreateInput{
			CompanyID: p.CompanyID, ProductID: p.ID, Status: "CREATED", ClientEventID: uuid.NewString(), RecordedAt: p.CreatedAt,
		}); err != nil {
			return nil, fmt.Errorf("registrar criação do item %s: %w", p.SKU, err)
		}
	}
	owned := make([]ownership.Item, len(created))
	for i, p := range created {
		owned[i] = ownership.Item{ID: p.ID, SKU: p.SKU}
	}
	issued, err := c.codes.Issue(ctx, owned)
	if err != nil {
		return nil, err
	}
	out := toCatalogItems(created)
	for i := range out {
		out[i].SecretCode = issued[i].Code
	}
	return out, nil
}

func (c catalogItems) BySerial(ctx context.Context, companyID, modelID string, first, last int) ([]catalog.Item, error) {
	ps, err := c.products.ItemsBySerial(ctx, companyID, modelID, first, last)
	if err != nil {
		return nil, err
	}
	return toCatalogItems(ps), nil
}

func toCatalogItems(ps []product.Product) []catalog.Item {
	out := make([]catalog.Item, len(ps))
	for i, p := range ps {
		out[i] = catalog.Item{ID: p.ID, SKU: p.SKU, Serial: p.Serial}
	}
	return out
}

// productTimeline adapta event.Service à porta product.Timeline.
type productTimeline struct{ svc *event.Service }

func (t productTimeline) LastByProducts(ctx context.Context, ids []string) (map[string]product.LastEvent, error) {
	es, err := t.svc.LatestByProducts(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]product.LastEvent, len(es))
	for id, e := range es {
		last := product.LastEvent{Status: string(e.Status), Location: e.Location, At: e.OccurredAt}
		if e.Proof != nil {
			last.OnChainTxHash = e.Proof.OnChainTxHash
		}
		out[id] = last
	}
	return out, nil
}

// ownershipItems adapta product.Service à porta ownership.Items.
type ownershipItems struct{ svc *product.Service }

func (o ownershipItems) Find(ctx context.Context, companyID, id string) (ownership.Item, error) {
	p, err := o.svc.Get(ctx, companyID, id)
	if errors.Is(err, product.ErrNotFound) {
		return ownership.Item{}, ownership.ErrItemNotFound
	}
	if err != nil {
		return ownership.Item{}, err
	}
	return ownership.Item{ID: p.ID, SKU: p.SKU, Cancelled: p.CurrentStatus == product.StatusCancelled}, nil
}

// eventProducts adapta product.Service à porta event.Products.
type eventProducts struct{ svc *product.Service }

func (p eventProducts) CheckOwned(ctx context.Context, companyID, productID string) error {
	_, err := p.svc.Get(ctx, companyID, productID)
	if errors.Is(err, product.ErrNotFound) {
		return event.ErrProductNotFound
	}
	return err
}

// ApplyStatus muda o status (o UPDATE trava a linha do produto até o fim da transação) e devolve o cadastro, que
// entra na prova. As duas chamadas rodam na transação do ctx.
func (p eventProducts) ApplyStatus(ctx context.Context, companyID, productID, status string) (event.ProductSnapshot, error) {
	err := p.svc.ApplyStatus(ctx, companyID, productID, product.Status(status))
	if errors.Is(err, product.ErrNotFound) {
		return event.ProductSnapshot{}, event.ErrProductNotFound
	}
	if err != nil {
		return event.ProductSnapshot{}, err
	}
	pr, err := p.svc.Get(ctx, companyID, productID)
	if err != nil {
		return event.ProductSnapshot{}, fmt.Errorf("ler cadastro do produto: %w", err)
	}
	return event.ProductSnapshot{
		Name: pr.Name, SKU: pr.SKU, Origin: pr.Origin, LotCode: pr.LotCode, Description: pr.Description, CompanyID: pr.CompanyID,
		Collection: pr.Collection, ModelCode: pr.ModelCode, Serial: pr.Serial, EditionSize: pr.EditionSize, Attributes: pr.Attributes,
	}, nil
}

// proofFields é o que entra na prova, montado do mesmo jeito na criação e na verificação: os dois caminhos passam
// por proofData, então um campo novo não fica esquecido num deles.
type proofFields struct {
	EventID, ProductID, Status, Location, Description string
	OccurredAt                                        time.Time
	LatitudeE5, LongitudeE5                           *int64
	Product                                           proof.ProductData
	PrevHash                                          string
}

func proofData(f proofFields) proof.EventData {
	return proof.EventData{
		EventID: f.EventID, ProductID: f.ProductID, Status: f.Status, Location: f.Location, Description: f.Description,
		OccurredAt: f.OccurredAt, LatitudeE5: f.LatitudeE5, LongitudeE5: f.LongitudeE5,
		Product: f.Product, PrevHash: f.PrevHash,
	}
}

// eventProofs adapta proof.Service à porta event.Proofs.
type eventProofs struct{ svc *proof.Service }

func (p eventProofs) Record(ctx context.Context, in event.ProofInput) error {
	_, err := p.svc.Record(ctx, proofData(proofFields{
		EventID: in.EventID, ProductID: in.ProductID, Status: in.Status, Location: in.Location, Description: in.Description,
		OccurredAt: in.OccurredAt, LatitudeE5: in.LatitudeE5, LongitudeE5: in.LongitudeE5,
		Product: proof.ProductData{
			Name: in.Product.Name, SKU: in.Product.SKU, Origin: in.Product.Origin, LotCode: in.Product.LotCode, Description: in.Product.Description,
			CompanyID: in.Product.CompanyID, Collection: in.Product.Collection, ModelCode: in.Product.ModelCode,
			Serial: in.Product.Serial, EditionSize: in.Product.EditionSize, Attributes: in.Product.Attributes,
		}, PrevHash: in.PrevHash,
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

// catalogPhotos adapta files.Disk à porta catalog.Photos.
type catalogPhotos struct{ *files.Disk }

func (p catalogPhotos) Open(ctx context.Context, id string) (io.ReadSeekCloser, error) {
	f, err := p.Disk.Open(ctx, id)
	if errors.Is(err, files.ErrNotFound) {
		return nil, catalog.ErrPhotoNotFound
	}
	return f, err
}

// verificationProducts adapta product, company e catalog à porta verification.Products.
type verificationProducts struct {
	svc       *product.Service
	companies *company.Service
	catalog   *catalog.Service
}

func (p verificationProducts) Get(ctx context.Context, id string) (verification.ProductInfo, error) {
	pr, err := p.svc.GetPublic(ctx, id)
	if errors.Is(err, product.ErrNotFound) {
		return verification.ProductInfo{}, verification.ErrProductNotFound
	}
	if err != nil {
		return verification.ProductInfo{}, err
	}
	// Nome e foto não entram na prova: qualquer falha ao buscá-los deixa a página sem eles, nunca sem o selo.
	co, err := p.companies.Get(ctx, pr.CompanyID)
	if err != nil {
		slog.WarnContext(ctx, "verificação sem o nome da empresa", "produto", id, "erro", err)
	}
	var photo string
	if pr.ModelID != "" {
		m, err := p.catalog.Model(ctx, pr.CompanyID, pr.ModelID)
		if err != nil {
			slog.WarnContext(ctx, "verificação sem a foto do modelo", "produto", id, "erro", err)
		}
		photo = catalog.PhotoPath(m.PhotoID)
	}
	return verification.ProductInfo{
		CompanyName: co.Name, PhotoURL: photo,
		ID: pr.ID, Name: pr.Name, SKU: pr.SKU, Origin: pr.Origin, LotCode: pr.LotCode, Description: pr.Description, Status: string(pr.CurrentStatus),
		CompanyID: pr.CompanyID, Collection: pr.Collection, ModelCode: pr.ModelCode, Attributes: pr.Attributes, Serial: pr.Serial, EditionSize: pr.EditionSize,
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
		Product: proof.ProductData{
			Name: p.Name, SKU: p.SKU, Origin: p.Origin, LotCode: p.LotCode, Description: p.Description,
			CompanyID: p.CompanyID, Collection: p.Collection, ModelCode: p.ModelCode, Serial: p.Serial, EditionSize: p.EditionSize, Attributes: p.Attributes,
		}, PrevHash: prevProofHash,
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
