package ownership

import (
	"database/sql"
	"errors"
	"fmt"
)

// readErr e writeErr são comuns aos dois dialetos.
func readErr(what string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return writeErr(what, err)
}

func writeErr(what string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
