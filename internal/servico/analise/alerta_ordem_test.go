package analise_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/analise"
)

// aulasDoAno grava, direto nas tabelas, as 84 aulas do ano de uma turma com regente (7 dias × 12 aulas, sem
// disciplina): faltas[i] é o número de faltas (F) do aluno de posição i, nas primeiras aulas. Devolve as aulas.
func (f *fixtura) aulasDoAno(faltas map[int]int) []uuid.UUID {
	f.t.Helper()
	var aulas []uuid.UUID
	for d := 0; d < 7; d++ {
		var dia uuid.UUID
		f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3) RETURNING id`,
			f.turma, hoje.AddDate(0, 0, -30+d), f.per1).Scan(&dia))
		for o := 1; o <= 12; o++ {
			var aula uuid.UUID
			f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem) VALUES ($1, $2) RETURNING id`, dia, o).Scan(&aula))
			aulas = append(aulas, aula)
		}
	}
	for i, al := range f.alunos {
		for n, aula := range aulas {
			estado := "P"
			if n < faltas[i] {
				estado = "F"
			}
			f.marcar(aula, al.ID, estado)
		}
	}
	return aulas
}

func (f *fixtura) marcar(aula, aluno uuid.UUID, estado string) {
	f.t.Helper()
	_, err := f.banco.Pool.Exec(ctx, `INSERT INTO chamada (aula_id, aluno_id, estado, lancado_por) VALUES ($1, $2, $3, $4)
		ON CONFLICT (aula_id, aluno_id) DO UPDATE SET estado = EXCLUDED.estado`, aula, aluno, estado, f.prof.UsuarioID)
	f.ok(err)
}

// alertasEmOrdem devolve os alertas como a lista os entrega: "tipo:texto".
func (f *fixtura) alertasEmOrdem() []string {
	f.t.Helper()
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	alertas := res.Alertas
	var out []string
	for _, a := range alertas {
		out = append(out, a.Tipo+":"+freqDoTexto(a.Descricao))
	}
	return out
}

// faltasDoCT04 são as faltas em 84 aulas do CT-M8b-04, por posição do aluno (nº 1 = posição 0).
var faltasDoCT04 = map[int]int{2: 34, 6: 34, 4: 33, 0: 18, 1: 17, 8: 17, 3: 16}

// CT-M8b-04 TestAlertaOrdenadoPorRisco (D-74 A): os alertas de frequência saem do mais em risco para o menos, e o
// corte em 5 vem depois da ordenação. O nº 9 (79,8%) fica fora pelo limite; o nº 4 (81,0%) não entra.
func TestAlertaOrdenadoPorRisco(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(faltasDoCT04)
	got := f.alertasEmOrdem()
	quer := []string{
		"frequencia_em_risco:59.5", "frequencia_em_risco:59.5", "frequencia_em_risco:60.7",
		"frequencia_em_risco:78.6", "frequencia_em_risco:79.8",
	}
	if strings.Join(got, ",") != strings.Join(quer, ",") {
		t.Errorf("CT-M8b-04 alertas = %v, esperava %v", got, quer)
	}
	// M-4: a ordem identifica o aluno pelo número de chamada. No empate de 59,5% o nº 3 vem antes do nº 7, e o corte
	// em 5 deixa o nº 9 (79,8%) fora, ficando o nº 2.
	nums, err := f.svc.NumerosEmRisco(ctx, f.turma)
	f.ok(err)
	if fmt.Sprint(nums) != "[3 7 5 1 2 9]" {
		t.Errorf("CT-M8b-04 números em risco = %v, esperava [3 7 5 1 2 9]", nums)
	}
}

// CT-M8b-04b TestAlertaOrdenadoPorRiscoComConteudo: o conteúdo não aplicado vem primeiro (D-178); depois, os alunos
// mais em risco, e o corte em 5 deixa de fora o quinto.
func TestAlertaOrdenadoPorRiscoComConteudo(t *testing.T) {
	f := novaFixtura(t)
	aulas := f.aulasDoAno(faltasDoCT04)
	_, err := f.banco.Pool.Exec(ctx,
		`INSERT INTO conteudo_aula (aula_id, titulo, conteudo, aplicado, registrado_por, atualizado_por)
		 VALUES ($1, 'Classificação proparoxítona', 'Texto', false, $2, $2)`,
		aulas[0], f.prof.UsuarioID)
	f.ok(err)

	got := f.alertasEmOrdem()
	if len(got) != 5 || !strings.HasPrefix(got[0], "conteudo_nao_aplicado:") {
		t.Fatalf("CT-M8b-04b alertas = %v, esperava conteúdo não aplicado e quatro de frequência", got)
	}
	quer := "frequencia_em_risco:59.5,frequencia_em_risco:59.5,frequencia_em_risco:60.7,frequencia_em_risco:78.6"
	if strings.Join(got[1:], ",") != quer {
		t.Errorf("CT-M8b-04b frequências = %v, esperava %s", got[1:], quer)
	}
}

// CT-M8b-14 TestAlertaUsaTotalCongelada: a total ao vivo daria 77,4%, mas o período fechado congelou 81,0%; sem
// alerta. Reaberto o período, a total ao vivo volta a valer e o alerta aparece.
func TestAlertaUsaTotalCongelada(t *testing.T) {
	f := novaFixtura(t)
	aulas := f.aulasDoAno(map[int]int{0: 16}) // 16 faltas em 84 aulas: 81,0%
	if got := f.alertasEmOrdem(); len(got) != 0 {
		t.Fatalf("antes do fechamento, 81,0%% não entra no alerta, veio %v", got)
	}
	fech, err := f.svcAv.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.per1)
	f.ok(err)
	// Depois do fechamento, três faltas a mais: ao vivo seriam 19 em 84 (77,4%).
	for _, a := range aulas[16:19] {
		f.marcar(a, f.alunos[0].ID, "F")
	}
	if got := f.alertasEmOrdem(); len(got) != 0 {
		t.Errorf("CT-M8b-14 a total congelada (81,0%%) não gera alerta, veio %v", got)
	}
	f.ok(f.svcAv.ReabrirPeriodo(ctx, f.admin, fech.ID))
	if got := f.alertasEmOrdem(); len(got) != 1 || got[0] != "frequencia_em_risco:77.4" {
		t.Errorf("CT-M8b-14 reaberto, a total ao vivo (77,4%%) gera o alerta; veio %v", got)
	}
}

// TestAlertaIgnoraAlunoInativo: o aluno desativado, mesmo com frequência baixa, não entra no alerta.
func TestAlertaIgnoraAlunoInativo(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(map[int]int{0: 40})
	if got := f.alertasEmOrdem(); len(got) != 1 {
		t.Fatalf("antes de desativar, esperava 1 alerta, veio %v", got)
	}
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, f.alunos[0].ID); err != nil {
		t.Fatal(err)
	}
	if got := f.alertasEmOrdem(); len(got) != 0 {
		t.Errorf("aluno desativado não gera alerta, veio %v", got)
	}
}

// freqDoTexto extrai a frequência ("59.5") do fim da descrição do alerta, depois de "frequência acumulada de "
// (D-79 C: o texto agora começa pelo nome do aluno).
func freqDoTexto(descricao string) string {
	const marca = "frequência acumulada de "
	i := strings.Index(descricao, marca)
	if i < 0 {
		return descricao
	}
	return strings.TrimSuffix(descricao[i+len(marca):], "%")
}

// nomesEmRisco devolve "número:nome:frequência" de cada alerta de frequência, na ordem da lista.
func nomesEmRisco(t *testing.T, alertas []analise.Alerta) []string {
	t.Helper()
	var out []string
	for _, a := range alertas {
		if a.Tipo != "frequencia_em_risco" {
			continue
		}
		if a.Aluno == nil || a.Frequencia == nil {
			t.Fatalf("alerta de frequência sem aluno ou frequência: %+v", a)
		}
		out = append(out, fmt.Sprintf("%d:%s:%s", a.Aluno.Numero, a.Aluno.Nome, a.Frequencia.StringFixed(1)))
	}
	return out
}

// CT-M8b-04c TestAlertaFrequenciaTrazOAluno (D-79 C): cada alerta de frequência diz quem é o aluno (id, número e nome),
// o texto leva o nome, a ordem não muda e o aluno que o corte em 5 escondeu entra na contagem de fora da lista.
func TestAlertaFrequenciaTrazOAluno(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(faltasDoCT04)
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	quer := "3:Carla:59.5,7:Gabi:59.5,5:Elisa:60.7,1:Ana:78.6,2:Bruno:79.8"
	if got := strings.Join(nomesEmRisco(t, res.Alertas), ","); got != quer {
		t.Errorf("CT-M8b-04c alertas = %s, esperava %s", got, quer)
	}
	if res.FrequenciaEmRiscoForaDaLista != 1 {
		t.Errorf("CT-M8b-04c fora da lista = %d, esperava 1 (o nº 9, Iris)", res.FrequenciaEmRiscoForaDaLista)
	}
	if a := res.Alertas[0]; a.Descricao != "Carla (nº 3): frequência acumulada de 59.5%" || a.Aluno.ID != f.alunos[2].ID {
		t.Errorf("CT-M8b-04c primeiro alerta: %q, aluno %v", a.Descricao, a.Aluno)
	}
}

// CT-M8b-04d TestAlertaForaDaListaComObjetivoCritico: o objetivo crítico ocupa uma vaga, e os dois últimos de
// frequência (nº 2 e nº 9) ficam fora; só o tipo frequencia_em_risco entra na contagem.
func TestAlertaForaDaListaComObjetivoCritico(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(faltasDoCT04)
	objs, err := f.svcAv.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.per1, DisciplinaID: f.mat, Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Classificação proparoxítona"}}})
	f.ok(err)
	var alts []dominio.AlteracaoAvaliacao
	for i, al := range f.alunos {
		estado := dominio.EstadoNA
		if i < 2 {
			estado = dominio.EstadoA
		}
		alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: al.ID, Estado: estado})
	}
	_, err = f.svcAv.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alts})
	f.ok(err)
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	if len(res.Alertas) != 5 || res.Alertas[0].Aluno != nil || res.Alertas[0].Frequencia != nil {
		t.Fatalf("CT-M8b-04d esperava o objetivo crítico (sem aluno) e quatro alertas, veio %+v", res.Alertas)
	}
	if got := strings.Join(nomesEmRisco(t, res.Alertas), ","); got != "3:Carla:59.5,7:Gabi:59.5,5:Elisa:60.7,1:Ana:78.6" {
		t.Errorf("CT-M8b-04d alertas = %s", got)
	}
	if res.FrequenciaEmRiscoForaDaLista != 2 {
		t.Errorf("CT-M8b-04d fora da lista = %d, esperava 2", res.FrequenciaEmRiscoForaDaLista)
	}
}

// CT-M8b-04e TestAlertaSemCorteNaoTemForaDaLista: com os alertas cabendo na lista, a contagem é 0.
func TestAlertaSemCorteNaoTemForaDaLista(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(map[int]int{0: 40, 1: 45})
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	if len(res.Alertas) != 2 || res.FrequenciaEmRiscoForaDaLista != 0 {
		t.Errorf("CT-M8b-04e alertas = %d, fora = %d; esperava 2 e 0", len(res.Alertas), res.FrequenciaEmRiscoForaDaLista)
	}
	if got := strings.Join(nomesEmRisco(t, res.Alertas), ","); got != "2:Bruno:46.4,1:Ana:52.4" {
		t.Errorf("CT-M8b-04e alertas = %s", got)
	}
}

// CT-M8b-04f TestAlertaInativoFicaForaDaListaEDaContagem (D-79 C): o aluno desativado não aparece na lista nem na
// contagem de fora da lista.
func TestAlertaInativoFicaForaDaListaEDaContagem(t *testing.T) {
	f := novaFixtura(t)
	f.aulasDoAno(faltasDoCT04)
	// Desativa o nº 9 (Iris), o que o corte deixaria de fora: a contagem cai de 1 para 0.
	_, err := f.banco.Pool.Exec(ctx, `UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, f.alunos[8].ID)
	f.ok(err)
	res, err := f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	if res.FrequenciaEmRiscoForaDaLista != 0 || len(res.Alertas) != 5 {
		t.Errorf("CT-M8b-04f alertas = %d, fora = %d; esperava 5 e 0", len(res.Alertas), res.FrequenciaEmRiscoForaDaLista)
	}
	// Desativa também o nº 3 (Carla, da lista): entra o nº 9? Não, ele já está inativo; a lista fica com 4.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, f.alunos[2].ID)
	f.ok(err)
	res, err = f.svc.ListarAlertas(ctx, f.turma, f.admin)
	f.ok(err)
	if got := strings.Join(nomesEmRisco(t, res.Alertas), ","); got != "7:Gabi:59.5,5:Elisa:60.7,1:Ana:78.6,2:Bruno:79.8" || res.FrequenciaEmRiscoForaDaLista != 0 {
		t.Errorf("CT-M8b-04f alertas = %s, fora = %d", got, res.FrequenciaEmRiscoForaDaLista)
	}
}
