package analise

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TestOrdenarPorRisco (D-74 A): frequência crescente; no empate, número de chamada crescente; depois, o id. A
// ordem é total: a mesma lista em qualquer arranjo inicial sai igual.
func TestOrdenarPorRisco(t *testing.T) {
	d := func(s string) decimal.Decimal { return decimal.RequireFromString(s) }
	idBaixo, idAlto := uuid.MustParse("00000000-0000-0000-0000-000000000001"), uuid.MustParse("00000000-0000-0000-0000-000000000009")
	quer := []alunoEmRisco{
		{id: idBaixo, numero: 3, frequencia: d("59.5")},
		{id: idBaixo, numero: 7, frequencia: d("59.5")},
		{id: idBaixo, numero: 9, frequencia: d("59.5")},
		{id: idAlto, numero: 9, frequencia: d("59.5")},
		{id: idBaixo, numero: 5, frequencia: d("60.7")},
		{id: idBaixo, numero: 1, frequencia: d("78.6")},
		{id: idBaixo, numero: 2, frequencia: d("79.8")},
		{id: idBaixo, numero: 8, frequencia: d("79.8")},
	}
	// Arranjos diferentes da mesma lista: rotações e a ordem inversa.
	for desloc := 0; desloc < len(quer); desloc++ {
		for _, inverter := range []bool{false, true} {
			lista := make([]alunoEmRisco, 0, len(quer))
			for i := range quer {
				lista = append(lista, quer[(i+desloc)%len(quer)])
			}
			if inverter {
				for i, j := 0, len(lista)-1; i < j; i, j = i+1, j-1 {
					lista[i], lista[j] = lista[j], lista[i]
				}
			}
			ordenarPorRisco(lista)
			for i := range quer {
				if lista[i].numero != quer[i].numero || lista[i].id != quer[i].id || !lista[i].frequencia.Equal(quer[i].frequencia) {
					t.Fatalf("CT-M8b-04 arranjo %d (inverso %v), posição %d: %v %s, esperava %v %s",
						desloc, inverter, i, lista[i].numero, lista[i].frequencia, quer[i].numero, quer[i].frequencia)
				}
			}
		}
	}
}
