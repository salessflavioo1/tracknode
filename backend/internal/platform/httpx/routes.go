package httpx

import "net/http"

// RouteErrorsAsJSON responde no envelope de erro padrão os 404 (rota inexistente) e 405 (método
// errado) que o próprio http.ServeMux geraria em texto puro. Requisição que casa com uma rota segue
// direto para o mux, sem custo além da busca do padrão.
func RouteErrorsAsJSON(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		// Sem padrão: o mux devolveu o handler de 404 ou o de 405 (que define Allow). Roda-o num
		// gravador só para saber qual foi, e responde no formato da API.
		rec := &statusRecorder{header: http.Header{}}
		h.ServeHTTP(rec, r)
		if rec.status == http.StatusMethodNotAllowed {
			if allow := rec.header.Get("Allow"); allow != "" {
				w.Header().Set("Allow", allow)
			}
			Error(w, http.StatusMethodNotAllowed, "method_not_allowed", "método não permitido nesta rota")
			return
		}
		Error(w, http.StatusNotFound, "not_found", "rota não encontrada")
	})
}

// statusRecorder guarda o status e os cabeçalhos e descarta o corpo em texto.
type statusRecorder struct {
	header http.Header
	status int
}

func (s *statusRecorder) Header() http.Header { return s.header }

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return len(b), nil
}
