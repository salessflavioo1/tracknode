// Package httpx reúne utilitários HTTP genéricos (JSON, erros, middleware). Sem regra de negócio.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Middleware envolve um handler. Os módulos recebem as guardas prontas de cmd/api e
// não conhecem o módulo de autenticação.
type Middleware func(http.Handler) http.Handler

// Chain aplica os middlewares de fora para dentro: Chain(h, a, b) = a(b(h)).
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// TimeLayout é o formato de todo timestamp da API: UTC com microssegundos.
const TimeLayout = "2006-01-02T15:04:05.000000Z"

func FormatTime(t time.Time) string { return t.UTC().Format(TimeLayout) }

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error responde com o corpo padrão {"error":{"code","message"}}. A mensagem é para o
// cliente: nunca passe erro interno (SQL, driver) aqui.
func Error(w http.ResponseWriter, status int, code, message string) {
	var b errorBody
	b.Error.Code, b.Error.Message = code, message
	JSON(w, status, b)
}

func InternalError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, "internal_error", "Erro interno. Tente de novo em instantes.")
}

// LimitBody limita o corpo da requisição; ler além de max falha com *http.MaxBytesError.
// É o único ponto do projeto que aplica http.MaxBytesReader.
func LimitBody(w http.ResponseWriter, r *http.Request, max int64) {
	r.Body = http.MaxBytesReader(w, r.Body, max)
}

// IsBodyTooLarge informa se err veio de LimitBody.
func IsBodyTooLarge(err error) bool {
	var tooBig *http.MaxBytesError
	return errors.As(err, &tooBig)
}

// Decode lê um único objeto JSON do corpo, com limite de tamanho e sem campos desconhecidos.
func Decode(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	LimitBody(w, r, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if IsBodyTooLarge(err) {
			return fmt.Errorf("corpo maior que %d bytes", maxBytes)
		}
		return fmt.Errorf("JSON inválido: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("o corpo deve conter um único objeto JSON")
	}
	return nil
}

// BadRequest responde 400 para corpo ilegível.
func BadRequest(w http.ResponseWriter, err error) {
	Error(w, http.StatusBadRequest, "bad_request", err.Error())
}

// Ptr devolve nil para string vazia: no JSON, campo opcional ausente vira null.
func Ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
