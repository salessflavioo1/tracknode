package product

import (
	"strings"
	"time"
)

// firstPage é o cursor da primeira página da busca: depois de qualquer data real, e aceito nos quatro bancos.
var firstPage = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// likePattern procura text em qualquer posição, sem deixar % e _ digitados virarem curinga.
func likePattern(text string) string { return "%" + likeEscaper.Replace(strings.ToLower(text)) + "%" }
