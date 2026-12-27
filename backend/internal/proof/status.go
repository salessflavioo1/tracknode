package proof

import (
	"context"
	"fmt"
	"time"
)

// inspectTimeout limita a consulta à blockchain: uma rede lenta não pode travar a tela que mostra o status.
var inspectTimeout = 3 * time.Second

// Status é o retrato da integração com a blockchain para a tela de operação.
type Status struct {
	// Enabled: há uma blockchain configurada. Desligada, toda prova fica pendente por definição.
	Enabled bool
	// Reachable: a rede respondeu agora. Falso não é erro: é exatamente o cenário "blockchain fora do ar".
	Reachable        bool
	ContractVerified bool
	// CurrentBlock só existe quando a rede respondeu.
	CurrentBlock *uint64
	TotalProofs  int64
	// RegisteredProofs já têm o recibo on-chain; PendingProofs ainda aguardam o reenvio.
	RegisteredProofs     int64
	PendingProofs        int64
	RegistrationFailures int64
}

// Status junta o que o banco sabe das provas da empresa (sempre disponível) com o que a rede diz agora (pode faltar).
func (s *Service) Status(ctx context.Context, companyID string) (Status, error) {
	total, onChain, err := s.repo.Count(ctx, companyID)
	if err != nil {
		return Status{}, fmt.Errorf("contar provas: %w", err)
	}
	st := Status{
		Enabled: s.chain != nil, TotalProofs: total, RegisteredProofs: onChain,
		PendingProofs: total - onChain, RegistrationFailures: s.failures.Load(),
	}
	if s.chain == nil {
		return st, nil
	}
	cctx, cancel := context.WithTimeout(ctx, inspectTimeout)
	defer cancel()
	info, err := s.chain.Inspect(cctx)
	if err != nil {
		return st, nil // rede fora do ar: o status ainda é útil, só sem os dados da rede
	}
	st.Reachable, st.ContractVerified = true, info.ContractVerified
	block := info.CurrentBlock
	st.CurrentBlock = &block
	return st, nil
}
