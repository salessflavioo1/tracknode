package company

import (
	"encoding/json"
	"fmt"
)

// encodeSteps serve aos repositories dos dois dialetos.
func encodeSteps(steps []Step) (string, error) {
	if steps == nil {
		steps = []Step{}
	}
	b, err := json.Marshal(steps)
	if err != nil {
		return "", fmt.Errorf("serializar etapas: %w", err)
	}
	return string(b), nil
}
