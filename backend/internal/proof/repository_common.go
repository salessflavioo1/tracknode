package proof

import "database/sql"

// lookupChunk limita a lista do IN (...) das buscas em lote: bem abaixo do teto de parâmetros
// de qualquer um dos bancos. Fica aqui, fora dos arquivos derivados, para ser declarada uma vez.
const lookupChunk = 500

// prevHashColumn grava o hash da prova anterior; zero (primeiro evento da corrente) vira NULL.
func prevHashColumn(h Hash) sql.NullString {
	if h == (Hash{}) {
		return sql.NullString{}
	}
	return sql.NullString{String: h.Hex(), Valid: true}
}
