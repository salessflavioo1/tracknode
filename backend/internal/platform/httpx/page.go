package httpx

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// NextCursorHeader leva o cursor da próxima página nas listagens; ausente quando a página é a última.
// O corpo continua um array JSON, então clientes que não paginam seguem funcionando (recebem a 1ª página).
const NextCursorHeader = "X-Next-Cursor"

// PageQuery é o que a requisição pediu: ?limit=N&cursor=... (limit 0 = padrão do módulo).
type PageQuery struct {
	Limit    int
	AfterAt  time.Time
	AfterID  string
	HasAfter bool
}

var errBadPage = errors.New("limit ou cursor inválido")

// ParsePage lê limit e cursor. O cursor é opaco para o cliente: base64url de "instante|id".
func ParsePage(r *http.Request) (PageQuery, error) {
	var q PageQuery
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return PageQuery{}, errBadPage
		}
		q.Limit = n
	}
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		b, err := base64.RawURLEncoding.DecodeString(raw)
		if err != nil {
			return PageQuery{}, errBadPage
		}
		at, id, ok := strings.Cut(string(b), "|")
		t, err := time.Parse(time.RFC3339Nano, at)
		if !ok || err != nil || id == "" {
			return PageQuery{}, errBadPage
		}
		q.AfterAt, q.AfterID, q.HasAfter = t.UTC(), id, true
	}
	return q, nil
}

// SetNextCursor grava o cabeçalho da próxima página.
func SetNextCursor(w http.ResponseWriter, at time.Time, id string) {
	w.Header().Set(NextCursorHeader, base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano)+"|"+id)))
}
