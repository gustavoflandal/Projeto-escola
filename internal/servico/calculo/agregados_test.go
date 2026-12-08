package calculo_test

import (
	"testing"

	"alcance/internal/servico/calculo"

	"github.com/shopspring/decimal"
)

// --- Testes de MediaDasNotas (D-48) ---

// verificarMedia compara o resultado de MediaDasNotas com o esperado ("" = nil).
func verificarMedia(t *testing.T, got *decimal.Decimal, esperado string) {
	t.Helper()
	if esperado == "" {
		if got != nil {
			t.Fatalf("esperado nil, obteve %s", got.String())
		}
		return
	}
	if got == nil {
		t.Fatalf("esperado %s, obteve nil", esperado)
	}
	if !got.Equal(*ptr(esperado)) {
		t.Errorf("esperado %s, obteve %s", esperado, got.String())
	}
}

// TestMediaDasNotasVazia — lista vazia (ou nil) → nil, nunca zero (D-15).
func TestMediaDasNotasVazia(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas(nil, 1), "")
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{}, 1), "")
}

// TestMediaDasNotasTodasNulas — nenhum aluno com nota → nil ("—"), nunca zero.
func TestMediaDasNotasTodasNulas(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{nil, nil, nil}, 1), "")
}

// TestMediaDasNotasIgnoraNulas — [7,5; nil; 6,0] → 6,75 → 6,8 (nula fora do numerador e do divisor).
func TestMediaDasNotasIgnoraNulas(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("7.5"), nil, ptr("6.0")}, 1), "6.8")
}

// TestMediaDasNotasMeiaUnidade — média exatamente na meia unidade sobe.
func TestMediaDasNotasMeiaUnidade(t *testing.T) {
	casos := []struct {
		nome     string
		notas    []*decimal.Decimal
		esperado string
	}{
		{"5,0 e 5,1 → 5,05 → 5,1", []*decimal.Decimal{ptr("5.0"), ptr("5.1")}, "5.1"},
		{"0,0 e 0,1 → 0,05 → 0,1", []*decimal.Decimal{ptr("0.0"), ptr("0.1")}, "0.1"},
		{"9,9 e 10,0 → 9,95 → 10,0", []*decimal.Decimal{ptr("9.9"), ptr("10.0")}, "10.0"},
		{"6,7; 6,7; 6,8 → 6,733… → 6,7", []*decimal.Decimal{ptr("6.7"), ptr("6.7"), ptr("6.8")}, "6.7"},
		{"6,8; 6,8; 6,7 → 6,766… → 6,8", []*decimal.Decimal{ptr("6.8"), ptr("6.8"), ptr("6.7")}, "6.8"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			verificarMedia(t, calculo.MediaDasNotas(c.notas, 1), c.esperado)
		})
	}
}

// TestMediaDasNotasArredondaSoNaSaida — notas exatas somadas antes de arredondar.
// 7,3684… e 7,3684… → 7,3684… → 7,4 (CT-11). Se cada uma fosse arredondada antes,
// o resultado seria o mesmo aqui; o caso abaixo distingue: 6,25 + 6,25 + 6,24
// dá 6,2466… → 6,2, ao passo que arredondar antes daria 6,3 + 6,3 + 6,2 → 6,266… → 6,3.
func TestMediaDasNotasArredondaSoNaSaida(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("7.3684"), ptr("7.3684")}, 1), "7.4")
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("6.25"), ptr("6.25"), ptr("6.24")}, 1), "6.2")
}

// TestMediaDasNotasUmaSo — uma só nota → ela própria, arredondada.
func TestMediaDasNotasUmaSo(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("8.0")}, 1), "8.0")
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{nil, ptr("5.45")}, 1), "5.5")
}

// TestMediaDasNotasZeroConta — nota 0,0 é nota, não ausência: entra no divisor.
func TestMediaDasNotasZeroConta(t *testing.T) {
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("0.0"), ptr("10.0")}, 1), "5.0")
	verificarMedia(t, calculo.MediaDasNotas([]*decimal.Decimal{ptr("0.0")}, 1), "0.0")
}

// --- Testes de SituacaoDoAluno (D-47) ---

const (
	apr = calculo.SituacaoAprovado
	rn  = calculo.SituacaoReprovadoNota
	rf  = calculo.SituacaoReprovadoFrequencia
	ec  = calculo.SituacaoEmCurso
	sd  = calculo.SituacaoSemDados
)

func verificarResumo(t *testing.T, got, esperado calculo.ResumoSituacaoAluno) {
	t.Helper()
	if got != esperado {
		t.Errorf("esperado %+v, obteve %+v", esperado, got)
	}
}

// TestSituacaoDoAlunoVazia — sem disciplinas → sem dados.
func TestSituacaoDoAlunoVazia(t *testing.T) {
	verificarResumo(t, calculo.SituacaoDoAluno(nil),
		calculo.ResumoSituacaoAluno{Situacao: sd})
}

// TestSituacaoDoAlunoEmCursoVenceReprovacao — o ano não acabou: em curso, mesmo com reprovação.
func TestSituacaoDoAlunoEmCursoVenceReprovacao(t *testing.T) {
	verificarResumo(t, calculo.SituacaoDoAluno([]calculo.SituacaoResultado{rn, ec, rf, apr}),
		calculo.ResumoSituacaoAluno{Situacao: ec, TotalDisciplinas: 4})
}

// TestSituacaoDoAlunoUmaReprovadaPorNota — a Alice da D-47: 6 aprovadas e Geografia reprovada.
func TestSituacaoDoAlunoUmaReprovadaPorNota(t *testing.T) {
	s := []calculo.SituacaoResultado{apr, apr, apr, rn, apr, apr, apr}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: rn, TotalDisciplinas: 7, Reprovadas: 1, Motivo: rn})
}

// TestSituacaoDoAlunoMotivoFrequencia — duas por frequência e uma por nota → motivo frequência.
func TestSituacaoDoAlunoMotivoFrequencia(t *testing.T) {
	s := []calculo.SituacaoResultado{rf, apr, rn, rf, sd}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: rf, TotalDisciplinas: 5, Reprovadas: 3, Motivo: rf})
}

// TestSituacaoDoAlunoEmpateNota — empate entre nota e frequência → motivo nota.
func TestSituacaoDoAlunoEmpateNota(t *testing.T) {
	s := []calculo.SituacaoResultado{rf, rn, apr}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: rn, TotalDisciplinas: 3, Reprovadas: 2, Motivo: rn})
}

// TestSituacaoDoAlunoSoFrequencia — uma reprovação, por frequência.
func TestSituacaoDoAlunoSoFrequencia(t *testing.T) {
	s := []calculo.SituacaoResultado{apr, rf}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: rf, TotalDisciplinas: 2, Reprovadas: 1, Motivo: rf})
}

// TestSituacaoDoAlunoTodasAprovadas — todas aprovadas → aprovado.
func TestSituacaoDoAlunoTodasAprovadas(t *testing.T) {
	s := []calculo.SituacaoResultado{apr, apr, apr}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: apr, TotalDisciplinas: 3})
}

// TestSituacaoDoAlunoAprovadoComSemDados — disciplina sem dados não impede a aprovação.
func TestSituacaoDoAlunoAprovadoComSemDados(t *testing.T) {
	s := []calculo.SituacaoResultado{sd, apr, sd}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: apr, TotalDisciplinas: 3})
}

// TestSituacaoDoAlunoTodasSemDados — todas sem dados → sem dados.
func TestSituacaoDoAlunoTodasSemDados(t *testing.T) {
	s := []calculo.SituacaoResultado{sd, sd}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: sd, TotalDisciplinas: 2})
}

// TestSituacaoDoAlunoValorDesconhecidoNaoAprova — um valor fora da enumeração
// nunca vira aprovação por exclusão: sem nenhuma disciplina aprovada, é sem dados.
func TestSituacaoDoAlunoValorDesconhecidoNaoAprova(t *testing.T) {
	s := []calculo.SituacaoResultado{"", sd}
	verificarResumo(t, calculo.SituacaoDoAluno(s),
		calculo.ResumoSituacaoAluno{Situacao: sd, TotalDisciplinas: 2})
}

// TestMediaDasNotasCasasDoPerfil — a média arredonda nas casas do perfil, e não numa casa fixa.
func TestMediaDasNotasCasasDoPerfil(t *testing.T) {
	notas := []*decimal.Decimal{ptr("7.3684"), ptr("6.25")}
	verificarMedia(t, calculo.MediaDasNotas(notas, 0), "7")
	verificarMedia(t, calculo.MediaDasNotas(notas, 1), "6.8")
	verificarMedia(t, calculo.MediaDasNotas(notas, 2), "6.81")
}
