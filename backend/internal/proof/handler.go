package proof

import (
	"context"
	"net/http"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

type api interface {
	Status(ctx context.Context) (Status, error)
}

type Handler struct {
	svc     api
	chainID *int64
}

// NewHandler recebe a rede das provas (ETH_CHAIN_ID); 0, com a blockchain desligada, sai como null.
func NewHandler(svc api, chainID int64) *Handler {
	h := &Handler{svc: svc}
	if chainID != 0 {
		h.chainID = &chainID
	}
	return h
}

// Register recebe a guarda de leitura (qualquer perfil logado) montada em cmd/api.
func (h *Handler) Register(mux *http.ServeMux, read httpx.Middleware) {
	mux.Handle("GET /api/v1/blockchain/status", read(http.HandlerFunc(h.status)))
}

type statusJSON struct {
	Enabled              bool    `json:"enabled"`
	Reachable            bool    `json:"reachable"`
	ContractVerified     bool    `json:"contractVerified"`
	CurrentBlock         *uint64 `json:"currentBlock"`
	TotalProofs          int64   `json:"totalProofs"`
	RegisteredProofs     int64   `json:"registeredProofs"`
	PendingProofs        int64   `json:"pendingProofs"`
	RegistrationFailures int64   `json:"registrationFailures"`
	ChainID              *int64  `json:"chainId"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Status(r.Context())
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, statusJSON{
		Enabled: st.Enabled, Reachable: st.Reachable, ContractVerified: st.ContractVerified, CurrentBlock: st.CurrentBlock,
		TotalProofs: st.TotalProofs, RegisteredProofs: st.RegisteredProofs, PendingProofs: st.PendingProofs, RegistrationFailures: st.RegistrationFailures,
		ChainID: h.chainID,
	})
}
