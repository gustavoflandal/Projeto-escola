package analise_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/escolar"
)

// diasLetivos são os dias letivos da turma, em ordem de data.
func (f *fixtura) diasLetivos() []uuid.UUID {
	f.t.Helper()
	rows, err := f.banco.Pool.Query(ctx, `SELECT id FROM dia_letivo WHERE turma_id = $1 ORDER BY data`, f.turma)
	f.ok(err)
	defer rows.Close()
	var dias []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		f.ok(rows.Scan(&id))
		dias = append(dias, id)
	}
	f.ok(rows.Err())
	return dias
}

// lancarAula grava a aula de ordem dada no dia, com a chamada de cada aluno: estados[a][i] é o estado do aluno a
// no dia de posição i. td é a turma_disciplina da aula (nil na turma com regente).
func (f *fixtura) lancarAula(dia uuid.UUID, i, ordem int, td *uuid.UUID, estados [][]dominio.EstadoChamada) {
	f.t.Helper()
	var aula uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx,
		`INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id) VALUES ($1, $2, $3) RETURNING id`, dia, ordem, td).Scan(&aula))
	for a, linha := range estados {
		var just *string
		if linha[i] == dominio.FaltaJustificada {
			j := "Atestado"
			just = &j
		}
		_, err := f.banco.Pool.Exec(ctx,
			`INSERT INTO chamada (aula_id, aluno_id, estado, justificativa, lancado_por) VALUES ($1, $2, $3, $4, $5)`,
			aula, f.alunos[a].ID, string(linha[i]), just, f.prof.UsuarioID)
		f.ok(err)
	}
}

// segundaAula lança uma segunda aula (ordem 2) em cada dia letivo da turma com regente, depois de chamadas:
// estados[a][i] é o estado do aluno a no dia i. A turma com regente tem uma aula por dia; a segunda existe só
// para somar aulas ao dia (D-69, D-71). A turma por disciplina da ADR-0015 está em lancarPorDisciplina.
func (f *fixtura) segundaAula(estados ...[]dominio.EstadoChamada) {
	f.t.Helper()
	for i, dia := range f.diasLetivos() {
		f.lancarAula(dia, i, 2, nil, estados)
	}
}

// lancarPorDisciplina é a fixtura fiel à ADR-0015: na turma por disciplina (sem regente), cada dia letivo tem
// duas aulas de Matemática, de ordem 1 e 2, ligadas ao vínculo (turma_disciplina). aula1[a] e aula2[a] são as
// linhas do aluno a nas duas aulas, uma por dia, a partir de 2 de março de 2026 (dias úteis).
func (f *fixtura) lancarPorDisciplina(aula1, aula2 [][]dominio.EstadoChamada) {
	f.t.Helper()
	var datas []dominio.Data
	for d := time.Date(2026, 3, 2, 12, 0, 0, 0, time.Local); len(datas) < len(aula1[0]); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			datas = append(datas, dominio.NovaData(d.Year(), d.Month(), d.Day()))
		}
	}
	_, err := f.esc.IncluirDias(ctx, f.admin, f.turma, escolar.NovosDias{Datas: datas})
	f.ok(err)
	var td uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM turma_disciplina WHERE turma_id = $1 AND disciplina_id = $2`, f.turma, f.mat).Scan(&td))
	for i, dia := range f.diasLetivos() {
		f.lancarAula(dia, i, 1, &td, aula1)
		f.lancarAula(dia, i, 2, &td, aula2)
	}
}

// frequenciaAnual é a frequência do boletim (apuracao.Turma.FrequenciaTotalAnual): o quadro usa Linha.Frequencia, testada em
// apuracao (TestCTM8_17_QuadroPorAula).
func (f *fixtura) frequenciaAnual(aluno int) string {
	f.t.Helper()
	t, err := apuracao.Carregar(ctx, aplicacao.ArmazemBoletim{Banco: f.banco}.Dados(), f.turma)
	f.ok(err)
	fr := t.FrequenciaTotalAnual(f.alunos[aluno].ID)
	if fr == nil {
		return "nil"
	}
	return fr.StringFixed(1)
}

func linhaDe(faltas ...int) []dominio.EstadoChamada {
	l := repetir("P", 10)
	for _, i := range faltas {
		l[i] = "F"
	}
	return l
}

// TestFrequenciaPorAula cobre D-69 A e D-71 A: 10 dias com 2 aulas, a falta conta por aula e o
// denominador são as aulas dadas, na frequência anual do boletim (apuracao.FrequenciaTotalAnual) e no alerta. O
// caminho do quadro está em apuracao (TestCTM8_17_QuadroPorAula).
func TestFrequenciaPorAula(t *testing.T) {
	casos := []struct {
		nome     string
		aula1    []dominio.EstadoChamada
		aula2    []dominio.EstadoChamada
		freq     string
		noAlerta []string
	}{
		{"D-71 12 faltas em 20 aulas dão 40,0% e entra no alerta",
			append(repetir("F", 6), repetir("P", 4)...), append(repetir("F", 6), repetir("P", 4)...), "40.0", []string{"40.0"}},
		{"D-69 3 faltas em 20 aulas dão 85,0% e não entra no alerta",
			linhaDe(0, 1), linhaDe(0), "85.0", nil},
		{"D-71 todas as aulas faltadas dão 0,0%, nunca negativa",
			repetir("F", 10), repetir("F", 10), "0.0", []string{"0.0"}},
		// Separa dias de aulas: 4 faltas em 20 aulas. Por dias (10) daria 60,0% e o aluno entraria no alerta;
		// por aulas dá 80,0%, que não é abaixo de 80 (D-64). Falha se a consulta voltar a contar dias.
		{"D-71 uma falta de uma aula em 4 dias distintos dá 80,0% por aulas (não 60,0% por dias) e não entra no alerta",
			linhaDe(0, 1, 2, 3), linhaDe(), "80.0", nil},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			f.chamadas(k.aula1)
			f.segundaAula(k.aula2)
			if got := f.frequenciaAnual(0); got != k.freq {
				t.Errorf("frequência do quadro e do boletim = %s, esperava %s", got, k.freq)
			}
			got := f.frequenciasEmRisco()
			if strings.Join(got, ",") != strings.Join(k.noAlerta, ",") {
				t.Errorf("frequências em risco = %v, esperava %v", got, k.noAlerta)
			}
		})
	}
}

// TestFrequenciaPorAulaFaltaJustificada: a falta justificada por aula segue a opção do perfil.
func TestFrequenciaPorAulaFaltaJustificada(t *testing.T) {
	for _, k := range []struct {
		nome  string
		conta bool
		freq  string
	}{
		{"D-69 falta justificada conta: 4 em 20 aulas dão 80,0%", true, "80.0"},
		{"D-69 falta justificada não conta: 2 em 20 aulas dão 90,0%", false, "90.0"},
	} {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			l1 := repetir("P", 10)
			l1[0], l1[1] = "F", "FJ"
			l2 := repetir("P", 10)
			l2[0], l2[1] = "FJ", "F"
			f.chamadas(l1)
			f.segundaAula(l2)
			if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET falta_justificada_conta = $1`, k.conta); err != nil {
				t.Fatal(err)
			}
			if got := f.frequenciaAnual(0); got != k.freq {
				t.Errorf("frequência = %s, esperava %s", got, k.freq)
			}
		})
	}
}

// TestFrequenciaPorAulaFaltaJustificadaNoAlerta: o alerta segue a opção "falta justificada conta" por aula.
// Há 4 faltas (F) e 2 justificadas (FJ) em 20 aulas: contando, 6 faltas dão 70,0% e entra; sem contar,
// 4 faltas dão 80,0% e não entra.
func TestFrequenciaPorAulaFaltaJustificadaNoAlerta(t *testing.T) {
	for _, k := range []struct {
		nome     string
		conta    bool
		freq     string
		noAlerta []string
	}{
		{"D-69 falta justificada conta: 6 em 20 aulas dão 70,0% e entra no alerta", true, "70.0", []string{"70.0"}},
		{"D-69 falta justificada não conta: 4 em 20 aulas dão 80,0% e não entra no alerta", false, "80.0", nil},
	} {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			l1 := linhaDe(0, 2)
			l1[1] = "FJ"
			l2 := linhaDe(1, 2)
			l2[0] = "FJ"
			f.chamadas(l1)
			f.segundaAula(l2)
			if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET falta_justificada_conta = $1`, k.conta); err != nil {
				t.Fatal(err)
			}
			if got := f.frequenciaAnual(0); got != k.freq {
				t.Errorf("frequência do quadro e do boletim = %s, esperava %s", got, k.freq)
			}
			got := f.frequenciasEmRisco()
			if strings.Join(got, ",") != strings.Join(k.noAlerta, ",") {
				t.Errorf("frequências em risco = %v, esperava %v", got, k.noAlerta)
			}
		})
	}
}

// TestFrequenciaPorAulaTurmaPorDisciplina repete os casos em turma por disciplina da ADR-0015 (sem regente, duas
// aulas de Matemática por dia, ligadas ao vínculo), a organização para a qual a D-69 foi decidida.
func TestFrequenciaPorAulaTurmaPorDisciplina(t *testing.T) {
	casos := []struct {
		nome     string
		aula1    []dominio.EstadoChamada
		aula2    []dominio.EstadoChamada
		freq     string
		noAlerta []string
	}{
		{"D-71 por disciplina: 12 faltas em 20 aulas dão 40,0% e entra no alerta",
			append(repetir("F", 6), repetir("P", 4)...), append(repetir("F", 6), repetir("P", 4)...), "40.0", []string{"40.0"}},
		{"D-71 por disciplina: 4 faltas em 4 dias distintos dão 80,0% por aulas e não entram no alerta",
			linhaDe(0, 1, 2, 3), linhaDe(), "80.0", nil},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixturaOrg(t, dominio.OrganizacaoPorDisciplina)
			f.lancarPorDisciplina([][]dominio.EstadoChamada{k.aula1}, [][]dominio.EstadoChamada{k.aula2})
			if got := f.frequenciaAnual(0); got != k.freq {
				t.Errorf("frequência do quadro e do boletim = %s, esperava %s", got, k.freq)
			}
			got := f.frequenciasEmRisco()
			if strings.Join(got, ",") != strings.Join(k.noAlerta, ",") {
				t.Errorf("frequências em risco = %v, esperava %v", got, k.noAlerta)
			}
		})
	}
}
