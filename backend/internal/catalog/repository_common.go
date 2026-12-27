package catalog

import (
	"fmt"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
)

// writeErr serve aos repositories dos dois dialetos: unicidade violada vira o erro de domínio conflict.
func writeErr(what string, conflict, err error) error {
	if db.IsUniqueViolation(err) {
		return conflict
	}
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
