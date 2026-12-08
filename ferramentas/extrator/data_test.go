package main

import (
	"testing"
	"time"
)

// TestSerialParaData verifica a conversão de seriais Excel para datas (CT-40).
// Casos canônicos do plano de migração:
//   - 46063 → 2026-02-10
//   - 46161 → 2026-05-19
//   - 46366 → 2026-12-10
func TestSerialParaData(t *testing.T) {
	casos := []struct {
		serial   int
		esperado string
	}{
		// Casos canônicos do plano de migração (CT-40).
		{46063, "2026-02-10"},
		{46161, "2026-05-19"},
		{46366, "2026-12-10"},
	}

	for _, c := range casos {
		t.Run(c.esperado, func(t *testing.T) {
			got := SerialParaData(c.serial)
			if FormatarData(got) != c.esperado {
				t.Errorf("SerialParaData(%d) = %s, quero %s", c.serial, FormatarData(got), c.esperado)
			}
		})
	}
}

// TestParseSerial verifica que ParseSerial aceita seriais válidos e rejeita
// valores fora do intervalo ou não numéricos.
func TestParseSerial(t *testing.T) {
	t.Run("serial válido 46063", func(t *testing.T) {
		got, ok := ParseSerial("46063")
		if !ok {
			t.Fatal("esperava ok=true")
		}
		if FormatarData(got) != "2026-02-10" {
			t.Errorf("got %s, quero 2026-02-10", FormatarData(got))
		}
	})

	t.Run("float 46063.0", func(t *testing.T) {
		got, ok := ParseSerial("46063.0")
		if !ok {
			t.Fatal("esperava ok=true para float")
		}
		if FormatarData(got) != "2026-02-10" {
			t.Errorf("got %s, quero 2026-02-10", FormatarData(got))
		}
	})

	t.Run("texto rejeita", func(t *testing.T) {
		_, ok := ParseSerial("PROF: Maria")
		if ok {
			t.Error("esperava ok=false para texto")
		}
	})

	t.Run("número fora do intervalo", func(t *testing.T) {
		_, ok := ParseSerial("100")
		if ok {
			t.Error("esperava ok=false para serial < 36526")
		}
	})

	t.Run("vazio rejeita", func(t *testing.T) {
		_, ok := ParseSerial("")
		if ok {
			t.Error("esperava ok=false para string vazia")
		}
	})
}

// TestDeriveFronteiras verifica que períodos são derivados corretamente a partir
// de datas com gaps naturais.
func TestDeriveFronteiras(t *testing.T) {
	// Criar 4 grupos de datas com gaps entre eles.
	var datas []time.Time
	// B1: jan-mar (50 dias)
	for i := 0; i < 50; i++ {
		datas = append(datas, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i))
	}
	// Gap de 2 semanas.
	// B2: mai-jun (40 dias)
	base2 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 40; i++ {
		datas = append(datas, base2.AddDate(0, 0, i))
	}
	// Gap de 1 mês (julho).
	// B3: ago-set (45 dias)
	base3 := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 45; i++ {
		datas = append(datas, base3.AddDate(0, 0, i))
	}
	// Gap de 2 semanas.
	// B4: out-dez (70 dias para chegar em dezembro)
	base4 := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 70; i++ {
		datas = append(datas, base4.AddDate(0, 0, i))
	}

	fronteiras, err := DeriveFronteiras(datas)
	if err != nil {
		t.Fatalf("DeriveFronteiras: %v", err)
	}

	// B1 deve começar em fev e terminar antes de maio.
	if fronteiras[0][0].Month() != 2 {
		t.Errorf("B1 início: mês %d, quero 2", fronteiras[0][0].Month())
	}
	// B4 deve terminar em dezembro.
	if fronteiras[3][1].Month() != 12 {
		t.Errorf("B4 fim: mês %d, quero 12", fronteiras[3][1].Month())
	}
}

// TestPeriodoPorData verifica a atribuição de período a uma data.
func TestPeriodoPorData(t *testing.T) {
	fronteiras := [4][2]time.Time{
		{time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC), time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)},
	}

	casos := []struct {
		data     string
		esperado int
	}{
		{"2026-02-10", 1},
		{"2026-04-30", 1},
		{"2026-05-19", 2},
		{"2026-08-03", 3},
		{"2026-12-10", 4},
		{"2026-01-01", 0}, // fora de todos
	}

	for _, c := range casos {
		t.Run(c.data, func(t *testing.T) {
			d, _ := time.Parse("2006-01-02", c.data)
			got := PeriodoPorData(d, fronteiras)
			if got != c.esperado {
				t.Errorf("PeriodoPorData(%s) = %d, quero %d", c.data, got, c.esperado)
			}
		})
	}
}
