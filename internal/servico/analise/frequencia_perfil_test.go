package analise_test

import (
	"sort"
	"strings"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
)

// chamadas lança tantos dias de aula quantos a linha do primeiro aluno (dias úteis a partir de 2 de março
// de 2026): estados[a] é a linha do aluno a. O relógio do diário fica no dia seguinte ao último dia lançado.
func (f *fixtura) chamadas(estados ...[]dominio.EstadoChamada) {
	f.t.Helper()
	var todos []dominio.Data
	for d := time.Date(2026, 3, 2, 12, 0, 0, 0, time.Local); len(todos) < len(estados[0]); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			todos = append(todos, dominio.NovaData(d.Year(), d.Month(), d.Day()))
		}
	}
	ultimo := todos[len(todos)-1]
	agora := time.Date(ultimo.Year(), ultimo.Month(), ultimo.Day(), 12, 0, 0, 0, time.Local).AddDate(0, 0, 1)
	if agora.Before(hoje) {
		agora = hoje
	}
	dia := diario.Novo(aplicacao.ArmazemDiario{Banco: f.banco}, func() time.Time { return agora })
	dias := todos[:len(estados[0])]
	_, err := f.esc.IncluirDias(ctx, f.prof, f.turma, escolar.NovosDias{Datas: dias})
	f.ok(err)
	for i, d := range dias {
		var ms []diario.MarcacaoNova
		for a, linha := range f.alunos {
			estado := dominio.EstadoChamada("P")
			if a < len(estados) {
				estado = estados[a][i]
			}
			m := diario.MarcacaoNova{AlunoID: linha.ID, Estado: estado}
			if estado == dominio.FaltaJustificada {
				j := "Atestado"
				m.Justificativa = &j
			}
			ms = append(ms, m)
		}
		_, err := dia.GravarChamada(ctx, f.prof, f.turma, d, 1, ms)
		f.ok(err)
	}
}

// frequenciasEmRisco devolve, em ordem, as frequências dos alertas de frequência em risco.
func (f *fixtura) frequenciasEmRisco() []string {
	f.t.Helper()
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	alertas := res.Alertas
	var fs []string
	for _, a := range alertas {
		if a.Tipo == "frequencia_em_risco" {
			fs = append(fs, freqDoTexto(a.Descricao))
		}
	}
	sort.Strings(fs)
	return fs
}

// TestAlertaFrequenciaPeloPerfil (T10, ponto 11): a frequência do alerta "frequência em risco" sai de
// CalcFrequencia com a opção "falta justificada conta" do perfil, e não de uma conta em SQL. Ana tem
// 1 F e 1 FJ em 6 dias; Davi, 2 F e 1 FJ; Carla, só 1 FJ (nunca chega ao limiar de 20% de faltas).
func TestAlertaFrequenciaPeloPerfil(t *testing.T) {
	casos := []struct {
		nome     string
		conta    bool
		esperado []string
	}{
		{"falta justificada conta (modelo Brasil)", true, []string{"50.0", "66.7"}},
		{"falta justificada não conta", false, []string{"66.7"}},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			f.chamadas(
				[]dominio.EstadoChamada{"F", "FJ", "P", "P", "P", "P"}, // Ana
				[]dominio.EstadoChamada{"P", "P", "P", "P", "P", "P"},  // Bruno
				[]dominio.EstadoChamada{"FJ", "P", "P", "P", "P", "P"}, // Carla
				[]dominio.EstadoChamada{"F", "F", "FJ", "P", "P", "P"}, // Davi
			)
			if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET falta_justificada_conta = $1`, k.conta); err != nil {
				t.Fatal(err)
			}
			got := f.frequenciasEmRisco()
			if strings.Join(got, ",") != strings.Join(k.esperado, ",") {
				t.Errorf("frequências em risco = %v, esperava %v", got, k.esperado)
			}
		})
	}
}

// TestAlertaFrequenciaNaBorda: o alerta é só para frequência abaixo de 80% (RF-ANA-05, D-64 B). Com 5 dias
// e 1 falta a frequência é 80,0% e o aluno não entra; com 9 dias e 2 faltas (77,8%) e 14 dias e 3 faltas
// (78,6%), entra; com 6 dias e 1 falta (83,3%), não.
func TestAlertaFrequenciaNaBorda(t *testing.T) {
	casos := []struct {
		nome     string
		linha    []dominio.EstadoChamada
		esperado []string
	}{
		{"D-64 5 dias, 1 falta: 80,0% não entra", []dominio.EstadoChamada{"F", "P", "P", "P", "P"}, nil},
		{"D-64 14 dias, 3 faltas: 78,6% entra", []dominio.EstadoChamada{"F", "F", "F", "P", "P", "P", "P", "P", "P", "P", "P", "P", "P", "P"}, []string{"78.6"}},
		{"D-64 9 dias, 2 faltas: 77,8% entra", []dominio.EstadoChamada{"F", "F", "P", "P", "P", "P", "P", "P", "P"}, []string{"77.8"}},
		{"D-64 24 dias, 5 faltas: 79,2% entra (falha se o limiar virar 79)", append([]dominio.EstadoChamada{"F", "F", "F", "F", "F"}, repetir("P", 19)...), []string{"79.2"}},
		{"6 dias, 1 falta: 83,3% não entra", []dominio.EstadoChamada{"F", "P", "P", "P", "P", "P"}, nil},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			f.chamadas(k.linha)
			got := f.frequenciasEmRisco()
			if strings.Join(got, ",") != strings.Join(k.esperado, ",") {
				t.Errorf("frequências em risco = %v, esperava %v", got, k.esperado)
			}
		})
	}
}

// repetir devolve n estados iguais.
func repetir(e dominio.EstadoChamada, n int) []dominio.EstadoChamada {
	r := make([]dominio.EstadoChamada, n)
	for i := range r {
		r[i] = e
	}
	return r
}

// TestAlertaFrequenciaFaltaJustificadaNaBorda (D-64 B): 5 dias com 1 F e 1 FJ dão 80,0% com "falta
// justificada não conta" e o aluno não entra; com a opção ligada, são 60,0% e ele entra.
func TestAlertaFrequenciaFaltaJustificadaNaBorda(t *testing.T) {
	f := novaFixtura(t)
	f.chamadas([]dominio.EstadoChamada{"F", "FJ", "P", "P", "P"})
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET falta_justificada_conta = false`); err != nil {
		t.Fatal(err)
	}
	if got := f.frequenciasEmRisco(); len(got) != 0 {
		t.Errorf("80,0%% não entra no alerta, entrou %v", got)
	}
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET falta_justificada_conta = true`); err != nil {
		t.Fatal(err)
	}
	if got := f.frequenciasEmRisco(); strings.Join(got, ",") != "60.0" {
		t.Errorf("com a falta justificada contando, 60,0%% entra no alerta; veio %v", got)
	}
}
