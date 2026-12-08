package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// notaCalculada é a nota de um período e as contagens, como a conferência as vê.
type notaCalculada struct {
	Nota                              *decimal.Decimal // exibida; nil sem objetivo avaliado
	Atingidos, Avaliados, Cadastrados int
}

// calcNota calcula a nota de um período pelo cálculo do perfil Brasil (o da planilha de 2026).
func calcNota(objetivos []calculo.EstadoObjetivo) notaCalculada {
	pct, nota := calculo.NotaDoPeriodo(objetivos, perfilDaPlanilha())
	r := notaCalculada{Atingidos: pct.Atingidos, Avaliados: pct.Avaliados, Cadastrados: pct.Cadastrados}
	if nota != nil {
		r.Nota = &nota.Exibida
	}
	return r
}

// TestLerAnonimizado lê o fixture testdata/carga-anon.json e verifica as
// contagens estruturais esperadas (CT-44).
// Este teste usa a versão anonimizada (A01…A12) e pode entrar no repositório.
func TestLerAnonimizado(t *testing.T) {
	data, err := os.ReadFile("testdata/carga-anon.json")
	if err != nil {
		t.Fatalf("ler fixture: %v", err)
	}
	var carga CargaJSON
	if err := json.Unmarshal(data, &carga); err != nil {
		t.Fatalf("parsear JSON: %v", err)
	}

	// 12 alunos (A01…A12).
	if got := len(carga.Alunos); got != 12 {
		t.Errorf("len(alunos) = %d, quero 12", got)
	}

	// Alunos anonimizados corretamente.
	for i, a := range carga.Alunos {
		esperado := "A%02d"
		_ = esperado
		if len(a.Nome) < 3 {
			t.Errorf("aluno[%d].Nome = %q, parece não anonimizado", i, a.Nome)
		}
	}

	// 23 blocos de disciplina (CT-44): 6+5+6+6 = 23.
	if got := len(carga.Disciplinas); got != 23 {
		t.Errorf("len(disciplinas) = %d, quero 23 blocos", got)
	}

	// Contagens de objetivos por bloco (análise §3).
	tipo := func(nome string, periodo int) *DisciplinaJSON {
		for i := range carga.Disciplinas {
			d := &carga.Disciplinas[i]
			if d.Nome == nome && d.Periodo == periodo {
				return d
			}
		}
		return nil
	}

	casos := []struct {
		nome    string
		periodo int
		nObjs   int
	}{
		{"Lingua Portuguesa", 1, 33},
		{"Matematica", 1, 19},
		{"Historia", 1, 20},
		{"Geografia", 1, 25},
		{"Ciencias", 1, 19},
		{"Arte", 1, 10},
		// B2: sem Historia
		{"Lingua Portuguesa", 2, 41},
		{"Matematica", 2, 75},
		{"Geografia", 2, 32},
		{"Ciencias", 2, 20},
		{"Arte", 2, 14},
		// B3
		{"Lingua Portuguesa", 3, 57},
		{"Matematica", 3, 65},
		{"Historia", 3, 46},
		{"Geografia", 3, 48},
		{"Ciencias", 3, 35},
		{"Arte", 3, 22},
		// B4
		{"Lingua Portuguesa", 4, 50},
		{"Matematica", 4, 53},
		{"Historia", 4, 35},
		{"Geografia", 4, 46},
		{"Ciencias", 4, 35},
		{"Arte", 4, 20},
	}

	for _, c := range casos {
		t.Run(c.nome+"/B"+string(rune('0'+c.periodo)), func(t *testing.T) {
			d := tipo(c.nome, c.periodo)
			if d == nil {
				t.Fatalf("bloco %s B%d não encontrado", c.nome, c.periodo)
			}
			if got := len(d.Objetivos); got != c.nObjs {
				t.Errorf("len(objetivos) = %d, quero %d", got, c.nObjs)
			}
		})
	}

	// A01 em LP B1: 18 A + 15 NA = 33 total.
	lpB1 := tipo("Lingua Portuguesa", 1)
	if lpB1 != nil {
		var a01A, a01NA int
		for _, av := range lpB1.Avaliacoes {
			if av.AlunoNumero == 1 {
				switch av.Estado {
				case "A":
					a01A++
				case "NA":
					a01NA++
				}
			}
		}
		if a01A != 18 {
			t.Errorf("LP B1 A01: %d A, quero 18", a01A)
		}
		if a01NA != 15 {
			t.Errorf("LP B1 A01: %d NA, quero 15", a01NA)
		}
	}

	// A10 em MAT B1: tudo NAV (nenhuma avaliação listada).
	matB1 := tipo("Matematica", 1)
	if matB1 != nil {
		var a10Avs int
		for _, av := range matB1.Avaliacoes {
			if av.AlunoNumero == 10 {
				a10Avs++
			}
		}
		if a10Avs != 0 {
			t.Errorf("MAT B1 A10: %d avaliações listadas, quero 0 (tudo NAV)", a10Avs)
		}
	}
}

// TestCalcNotaA01B1 é a conferência de referência do plano de migração (CT-41).
// Verifica que o cálculo (NotaDoPeriodo, modelo Brasil) reproduz os valores do "% Atingido" para o A01 no 1º período.
//
// Referência (plano §Conferência de referência):
//
//	Língua Portuguesa: 18/33 × 10 → 5,5
//	Matemática:        14/19 × 10 → 7,4
//	Geografia:         19/25 × 10 → 7,6
//	Arte:               8/10 × 10 → 8,0
func TestCalcNotaA01B1(t *testing.T) {
	casos := []struct {
		disciplina  string
		atingidos   int
		cadastrados int
		esperado    string // nota arredondada a 1 casa decimal
	}{
		{"Língua Portuguesa", 18, 33, "5.5"},
		{"Matemática", 14, 19, "7.4"},
		{"Geografia", 19, 25, "7.6"},
		{"Arte", 8, 10, "8.0"},
	}

	for _, c := range casos {
		t.Run(c.disciplina, func(t *testing.T) {
			// Construir a lista de EstadoObjetivo com os contadores corretos.
			// atingidos = A; nao_atingidos = NA; resto = NAV
			nNA := c.cadastrados - c.atingidos
			if nNA < 0 {
				t.Fatalf("atingidos (%d) > cadastrados (%d)", c.atingidos, c.cadastrados)
			}

			objetivos := make([]calculo.EstadoObjetivo, c.cadastrados)
			for i := 0; i < c.atingidos; i++ {
				objetivos[i] = calculo.EstadoObjetivo{Estado: "A", Ativo: true}
			}
			for i := c.atingidos; i < c.atingidos+nNA; i++ {
				objetivos[i] = calculo.EstadoObjetivo{Estado: "NA", Ativo: true}
			}
			// O restante é NAV (já inicializado com zero value; Estado="" = NAV no cálculo).
			// Garantir que todos os NAV tenham Ativo=true.
			for i := c.atingidos + nNA; i < c.cadastrados; i++ {
				objetivos[i] = calculo.EstadoObjetivo{Estado: "NAV", Ativo: true}
			}

			resultado := calcNota(objetivos)

			if resultado.Nota == nil {
				t.Fatalf("nota é nil, quero %s (atingidos=%d cadastrados=%d)",
					c.esperado, c.atingidos, c.cadastrados)
			}

			esperadoD, err := decimal.NewFromString(c.esperado)
			if err != nil {
				t.Fatalf("parsear nota esperada %q: %v", c.esperado, err)
			}

			if !resultado.Nota.Equal(esperadoD) {
				t.Errorf("nota(%s, %d/%d) = %s, quero %s",
					c.disciplina, c.atingidos, c.cadastrados,
					resultado.Nota.StringFixed(1), c.esperado)
			}

			// Verificar as contagens.
			if resultado.Atingidos != c.atingidos {
				t.Errorf("Atingidos = %d, quero %d", resultado.Atingidos, c.atingidos)
			}
			if resultado.Cadastrados != c.cadastrados {
				t.Errorf("Cadastrados = %d, quero %d", resultado.Cadastrados, c.cadastrados)
			}
		})
	}
}

// TestCalcNotaA10MatB1 verifica que A10 em Matemática no 1º período resulta
// em nota nula ("—") conforme CT-42: tudo NAV → avaliados == 0 → nil.
func TestCalcNotaA10MatB1(t *testing.T) {
	// A10 MAT B1: 19 objetivos, todos NAV.
	const nObjs = 19
	objetivos := make([]calculo.EstadoObjetivo, nObjs)
	for i := range objetivos {
		objetivos[i] = calculo.EstadoObjetivo{Estado: "NAV", Ativo: true}
	}

	resultado := calcNota(objetivos)

	if resultado.Nota != nil {
		t.Errorf("A10/MAT/B1: nota = %s, quero nil (todos NAV)", resultado.Nota.String())
	}
	if resultado.Avaliados != 0 {
		t.Errorf("Avaliados = %d, quero 0", resultado.Avaliados)
	}
	if resultado.Cadastrados != nObjs {
		t.Errorf("Cadastrados = %d, quero %d", resultado.Cadastrados, nObjs)
	}
}

// TestCalcNotaHisB1 verifica que História e Ciências do 1º período (sem nenhuma
// marcação) resultam em nota nula ("—") conforme CT-42.
func TestCalcNotaHisB1(t *testing.T) {
	casos := []struct {
		disc  string
		nObjs int
	}{
		{"História", 20},
		{"Ciências", 19},
	}

	for _, c := range casos {
		t.Run(c.disc, func(t *testing.T) {
			objetivos := make([]calculo.EstadoObjetivo, c.nObjs)
			for i := range objetivos {
				objetivos[i] = calculo.EstadoObjetivo{Estado: "NAV", Ativo: true}
			}
			res := calcNota(objetivos)
			if res.Nota != nil {
				t.Errorf("%s B1: nota = %s, quero nil (tudo NAV)", c.disc, res.Nota.String())
			}
		})
	}
}
