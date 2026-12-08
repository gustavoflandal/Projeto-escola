package apuracao_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/quadro"
	"alcance/internal/testebanco"
)

// Testes de integração dos consumidores do cálculo pelo perfil (M8, T10): quadro, boletim e painel
// sobre PostgreSQL real, com o perfil migrado, com séries, com 3 e 6 períodos e com instantâneos.

var ctx = context.Background()

// hoje nos testes: segunda-feira, 9 de março de 2026 (as chamadas de 2 a 9 de março já cabem).
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

func data(m time.Month, d int) dominio.Data { return dominio.NovaData(2026, m, d) }

type fixtura struct {
	t        *testing.T
	banco    *repositorio.Banco
	esc      *escolar.Servico
	dia      *diario.Servico
	av       *avaliacao.Servico
	qd       *quadro.Servico
	bol      *boletim.Servico
	pai      *painel.Servico
	admin    dominio.Ator
	coord    dominio.Ator
	prof     dominio.Ator
	mat      uuid.UUID
	ano      dominio.AnoLetivo
	turma    uuid.UUID
	alunos   []dominio.Aluno
	periodos []uuid.UUID
}

func (f *fixtura) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixtura) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	f.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-123")
	id, err := f.banco.Repos().CriarUsuario(ctx,
		dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	f.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
}

// periodosDe devolve n períodos de mesma duração, sem sobreposição, de 1º de fevereiro a dezembro de 2026.
func periodosDe(n int) []dominio.Periodo {
	ini := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	passo := 320 / n
	var ps []dominio.Periodo
	for i := 1; i <= n; i++ {
		de := ini.AddDate(0, 0, (i-1)*passo)
		ps = append(ps, dominio.Periodo{Numero: i, Inicio: dominio.Data{Time: de}, Fim: dominio.Data{Time: de.AddDate(0, 0, passo-6)}})
	}
	return ps
}

// novaFixtura monta um ano de 2026 com n períodos, a turma 4ºB (Matemática, regente Prof) e os alunos.
func novaFixtura(t *testing.T, n int, alunos ...string) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		dia:   diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio),
		av:    avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		qd:    quadro.Novo(aplicacao.ArmazemQuadro{Banco: b}),
		bol:   boletim.Novo(aplicacao.ArmazemBoletim{Banco: b}),
	}
	f.pai = painel.Novo(aplicacao.ArmazemPainel{Banco: b}, f.qd)
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coord", dominio.PerfilCoordenacao)
	f.prof = f.usuario("Prof", dominio.PerfilProfessor)
	discs, err := b.Repos().Disciplinas(ctx, false)
	f.ok(err)
	for _, d := range discs {
		if d.Nome == "Matemática" {
			f.mat = d.ID
		}
	}
	f.ano, err = f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: periodosDe(n)})
	f.ok(err)
	for _, p := range f.ano.Periodos {
		f.periodos = append(f.periodos, p.ID)
	}
	f.turma, f.alunos = f.novaTurma("4ºB", alunos...)
	return f
}

// novaTurma cria uma turma do ano com a Matemática do Prof e os alunos.
func (f *fixtura) novaTurma(nome string, alunos ...string) (uuid.UUID, []dominio.Aluno) {
	f.t.Helper()
	tm, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: nome, Turno: dominio.TurnoManha, RegenteID: &f.prof.UsuarioID})
	f.ok(err)
	_, err = f.esc.DefinirVinculos(ctx, f.admin, tm.ID, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID}})
	f.ok(err)
	nasc := dominio.NovaData(2016, 1, 1)
	var as []dominio.Aluno
	for _, n := range alunos {
		n := n
		a, err := f.esc.CriarAluno(ctx, f.prof, tm.ID, escolar.DadosAluno{Nome: &n, DataNascimento: &nasc})
		f.ok(err)
		as = append(as, a)
	}
	return tm.ID, as
}

// sql executa um comando direto no banco de teste (configuração do perfil, que o serviço também faria).
func (f *fixtura) sql(comando string, args ...any) {
	f.t.Helper()
	_, err := f.banco.Pool.Exec(ctx, comando, args...)
	f.ok(err)
}

// lancar cria objetivos no período e grava as avaliações: estados[a][o] é o estado do aluno a no objetivo o.
func (f *fixtura) lancar(turma uuid.UUID, alunos []dominio.Aluno, periodo uuid.UUID, estados [][]dominio.EstadoAvaliacao) {
	f.t.Helper()
	itens := make([]dominio.NovoObjetivoItem, len(estados[0]))
	for o := range itens {
		itens[o] = dominio.NovoObjetivoItem{Descricao: "Objetivo " + strconv.Itoa(o+1)}
	}
	objs, err := f.av.CriarObjetivos(ctx, f.prof, turma, dominio.CriarObjetivosReq{PeriodoID: periodo, DisciplinaID: f.mat, Objetivos: itens})
	f.ok(err)
	var alt []dominio.AlteracaoAvaliacao
	for a, al := range alunos {
		for o, e := range estados[a] {
			alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[o].ID, AlunoID: al.ID, Estado: e})
		}
	}
	_, err = f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: turma, DisciplinaID: f.mat, PeriodoID: periodo, Alteracoes: alt})
	f.ok(err)
}

func (f *fixtura) fechar(turma, periodo uuid.UUID) {
	f.t.Helper()
	_, err := f.av.FecharPeriodo(ctx, f.prof, turma, f.mat, periodo)
	f.ok(err)
}

// chamadas lança 6 dias de aula (2 a 6 e 9 de março) e as faltas: faltas[a][d] é o estado do aluno a no dia d.
func (f *fixtura) chamadas(turma uuid.UUID, alunos []dominio.Aluno, estados [][]dominio.EstadoChamada) {
	f.t.Helper()
	dias := []dominio.Data{data(3, 2), data(3, 3), data(3, 4), data(3, 5), data(3, 6), data(3, 9)}
	_, err := f.esc.IncluirDias(ctx, f.prof, turma, escolar.NovosDias{Datas: dias})
	f.ok(err)
	for i, d := range dias {
		var ms []diario.MarcacaoNova
		for a := range alunos {
			m := diario.MarcacaoNova{AlunoID: alunos[a].ID, Estado: estados[a][i]}
			if m.Estado == dominio.FaltaJustificada {
				j := "Atestado"
				m.Justificativa = &j
			}
			ms = append(ms, m)
		}
		_, err := f.dia.GravarChamada(ctx, f.prof, turma, d, 1, ms)
		f.ok(err)
	}
}

func (f *fixtura) quadro(turma uuid.UUID) quadro.QuadroTurma {
	f.t.Helper()
	q, err := f.qd.MontarQuadro(ctx, turma, f.admin)
	f.ok(err)
	return q
}

// celula devolve a célula do aluno (a única disciplina).
func celula(t *testing.T, q quadro.QuadroTurma, aluno dominio.Aluno) quadro.CelulaQuadro {
	t.Helper()
	for _, c := range q.Celulas {
		if c.AlunoID == aluno.ID {
			return c
		}
	}
	t.Fatalf("aluno %s fora do quadro", aluno.Nome)
	return quadro.CelulaQuadro{}
}

func texto(d *decimal.Decimal) string {
	if d == nil {
		return "—"
	}
	return d.String()
}

// estados19 devolve a linha de estados de um aluno com 19 objetivos, a primeiros atingidos: 14 A e 5 NA.
func estados19(atingidos int) []dominio.EstadoAvaliacao {
	e := make([]dominio.EstadoAvaliacao, 19)
	for i := range e {
		e[i] = dominio.EstadoNA
		if i < atingidos {
			e[i] = dominio.EstadoA
		}
	}
	return e
}

// TestQuadroExibeNotaDoPeriodoFechado (correção final do M8): o quadro exibe sempre a nota nas casas
// do perfil (14 ÷ 19 = 7,4), com o período aberto ou fechado e com qualquer critério da média anual.
// A tela é a do M7; a média sai da fração (D-63) e não muda.
func TestQuadroExibeNotaDoPeriodoFechado(t *testing.T) {
	casos := []struct {
		nome, criterio, fechada, aberta, media string
	}{
		{"nota_exata", "nota_exata", "7.4", "7.4", "7.4"},
		{"nota_arredondada", "nota_arredondada", "7.4", "7.4", "7.4"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t, 4, "Ana")
			f.sql(`UPDATE perfil_avaliacao SET criterio_media_anual = $1`, k.criterio)
			f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{estados19(14)})
			f.fechar(f.turma, f.periodos[0])
			f.lancar(f.turma, f.alunos, f.periodos[1], [][]dominio.EstadoAvaliacao{estados19(14)})

			c := celula(t, f.quadro(f.turma), f.alunos[0])
			if got := texto(c.Notas[0]); got != k.fechada {
				t.Errorf("nota do período fechado = %s, esperada %s", got, k.fechada)
			}
			if got := texto(c.Notas[1]); got != k.aberta {
				t.Errorf("nota do período aberto = %s, esperada %s", got, k.aberta)
			}
			if got := texto(c.MediaAnual); got != k.media {
				t.Errorf("média = %s, esperada %s", got, k.media)
			}
			if c.Periodos[0].Aberto || !c.Periodos[1].Aberto || c.Periodos[0].Atingidos != 14 || c.Periodos[0].Avaliados != 19 || c.Periodos[0].Cadastrados != 19 {
				t.Errorf("períodos da célula: %+v", c.Periodos[:2])
			}
		})
	}
}

// TestPainelEBoletimDoPeriodoFechadoComNotaExata (correção final do M8): com o período fechado e a
// média pela nota exata, o quadro e o boletim trazem a nota com 1 casa, e a média do painel parte da
// nota exibida (D-67 B). Ana e Bruno atingem 1 de 19 objetivos (0,5263 → 0,5) e Carla, 4 (2,1053 →
// 2,1): a média das exibidas é 1,0333 → 1,0 (a das exatas seria 1,0526 → 1,1). O painel tem de ficar
// em 1,0, igual à conta feita a partir do quadro.
func TestPainelEBoletimDoPeriodoFechadoComNotaExata(t *testing.T) {
	f := novaFixtura(t, 4, "Ana", "Bruno", "Carla")
	f.sql(`UPDATE perfil_avaliacao SET criterio_media_anual = 'nota_exata'`)
	f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{estados19(1), estados19(1), estados19(4)})
	f.fechar(f.turma, f.periodos[0])

	q := f.quadro(f.turma)
	for i, esperada := range []string{"0.5", "0.5", "2.1"} {
		c := celula(t, q, f.alunos[i])
		if got := texto(c.Notas[0]); got != esperada {
			t.Errorf("quadro, aluno %d: nota do período fechado = %s, esperada %s", i, got, esperada)
		}
		b, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[i].ID, f.admin)
		f.ok(err)
		if got := texto(b.Disciplinas[0].Notas[0]); got != esperada {
			t.Errorf("boletim, aluno %d: nota do período fechado = %s, esperada %s", i, got, esperada)
		}
	}
	r, err := f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
	f.ok(err)
	if got := texto(r.Disciplinas[0].Media); got != "1" {
		t.Errorf("D-67 média do painel = %s, esperada 1 (1,0, sobre a nota exibida)", got)
	}
	if got := texto(r.Evolucao[0].Disciplinas[0].Media); got != "1" {
		t.Errorf("D-67 média da evolução do painel = %s, esperada 1 (1,0)", got)
	}
}

// TestPainelComPeriodoAbertoParteDaNotaExibida (D-67 B): com o período aberto, as notas exibidas 0,5, 0,5
// e 2,1 dão média 1,0 no painel e na evolução, igual ao período fechado.
func TestPainelComPeriodoAbertoParteDaNotaExibida(t *testing.T) {
	f := novaFixtura(t, 4, "Ana", "Bruno", "Carla")
	f.sql(`UPDATE perfil_avaliacao SET criterio_media_anual = 'nota_exata'`)
	f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{estados19(1), estados19(1), estados19(4)})

	q := f.quadro(f.turma)
	for i, esperada := range []string{"0.5", "0.5", "2.1"} {
		if got := texto(celula(t, q, f.alunos[i]).Notas[0]); got != esperada {
			t.Errorf("quadro, aluno %d: nota do período aberto = %s, esperada %s", i, got, esperada)
		}
	}
	r, err := f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
	f.ok(err)
	if got := texto(r.Disciplinas[0].Media); got != "1" {
		t.Errorf("D-67 período aberto: média do painel = %s, esperada 1", got)
	}
	if got := texto(r.Evolucao[0].Disciplinas[0].Media); got != "1" {
		t.Errorf("D-67 período aberto: média da evolução = %s, esperada 1", got)
	}
}

// TestPerfilDaDisciplinaNoPeriodo (revisão final do M8, M2): o período fechado usa o perfil do
// fechamento, e o aberto, o perfil atual da turma. O boletim escolhe faixa e conceito por ele.
func TestPerfilDaDisciplinaNoPeriodo(t *testing.T) {
	f := novaFixtura(t, 4, "Ana")
	f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{estados19(14)})
	f.fechar(f.turma, f.periodos[0])
	f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 7`)

	turma, err := apuracao.Carregar(ctx, aplicacao.ArmazemBoletim{Banco: f.banco}.Dados(), f.turma)
	f.ok(err)
	td := turma.Disciplinas[0].ID
	if got := turma.PerfilDaDisciplinaNoPeriodo(td, 0).NotaAprovacao.String(); got != "6" {
		t.Errorf("período fechado: nota de aprovação %s, esperava 6 (a do fechamento)", got)
	}
	if got := turma.PerfilDaDisciplinaNoPeriodo(td, 1).NotaAprovacao.String(); got != "7" {
		t.Errorf("período aberto: nota de aprovação %s, esperava 7 (a atual)", got)
	}
}

// TestPeriodosPorPerfil (fim do [4]): o quadro e o boletim trabalham com 3 e com 6 períodos, e a
// quantidade de colunas segue o ano letivo; com 4, é a de sempre.
func TestPeriodosPorPerfil(t *testing.T) {
	for _, n := range []int{3, 4, 6} {
		t.Run(strconv.Itoa(n)+" períodos", func(t *testing.T) {
			f := novaFixtura(t, n, "Ana")
			f.lancar(f.turma, f.alunos, f.periodos[n-1], [][]dominio.EstadoAvaliacao{{dominio.EstadoA, dominio.EstadoNA}})
			q := f.quadro(f.turma)
			c := celula(t, q, f.alunos[0])
			if len(c.Notas) != n || len(c.Periodos) != n || len(q.Periodos) != n || len(q.Disciplinas[0].Aberto) != n || len(q.Alunos[0].Frequencia) != n {
				t.Fatalf("tamanhos: notas %d, períodos %d, q.períodos %d, aberto %d, frequência %d, esperava %d",
					len(c.Notas), len(c.Periodos), len(q.Periodos), len(q.Disciplinas[0].Aberto), len(q.Alunos[0].Frequencia), n)
			}
			if texto(c.Notas[n-1]) != "5" || texto(c.MediaAnual) != "5" {
				t.Errorf("nota do último período %s e média %s, esperava 5 e 5", texto(c.Notas[n-1]), texto(c.MediaAnual))
			}
			for i := 0; i < n-1; i++ {
				if c.Notas[i] != nil {
					t.Errorf("período %d sem avaliação deveria estar em branco: %s", i+1, c.Notas[i])
				}
			}
			b, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[0].ID, f.admin)
			f.ok(err)
			if len(b.NumerosPeriodos) != n || len(b.Disciplinas[0].Notas) != n || len(b.Disciplinas[0].Faltas) != n {
				t.Errorf("boletim: %d números, %d notas, %d faltas; esperava %d", len(b.NumerosPeriodos), len(b.Disciplinas[0].Notas), len(b.Disciplinas[0].Faltas), n)
			}
			r, err := f.pai.Resumo(ctx, f.turma, f.periodos[n-1], f.admin)
			f.ok(err)
			if len(r.Evolucao) != n || r.Periodo.Numero != n {
				t.Errorf("painel: %d períodos na evolução, período %d; esperava %d", len(r.Evolucao), r.Periodo.Numero, n)
			}
		})
	}
}

// TestBoletimResultadoDaDisciplinaIgnoraAFrequencia (ponto 1 da T10): o resultado de cada disciplina
// do boletim ignora a frequência, como no M7; o geral e o quadro a consideram. Bruno tem nota 10 e
// 66,7% de frequência, abaixo dos 75%.
func TestBoletimResultadoDaDisciplinaIgnoraAFrequencia(t *testing.T) {
	f := novaFixtura(t, 4, "Ana", "Bruno")
	f.chamadas(f.turma, f.alunos, [][]dominio.EstadoChamada{
		{"P", "P", "P", "P", "P", "P"},
		{"P", "P", "P", "P", "F", "F"},
	})
	todosA := [][]dominio.EstadoAvaliacao{{dominio.EstadoA, dominio.EstadoA}, {dominio.EstadoA, dominio.EstadoA}}
	for i, p := range f.periodos {
		f.lancar(f.turma, f.alunos, p, todosA)
		f.fechar(f.turma, p)
		_ = i
	}

	b, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[1].ID, f.admin)
	f.ok(err)
	if got := b.Disciplinas[0].Resultado.Situacao; got != calculo.SituacaoAprovado {
		t.Errorf("resultado da disciplina no boletim = %s, esperava aprovado (a frequência não entra)", got)
	}
	if got := b.Resultado.Situacao; got != calculo.SituacaoReprovadoFrequencia {
		t.Errorf("resultado geral = %s, esperava reprovado_frequencia", got)
	}
	if b.FrequenciaAnual == nil || b.FrequenciaAnual.String() != "66.7" || b.FaltasAnuais != 2 {
		t.Errorf("frequência %s e faltas %d, esperava 66,7 e 2", texto(b.FrequenciaAnual), b.FaltasAnuais)
	}
	// O quadro, ao contrário, leva a frequência no resultado da célula (como no M7).
	if got := celula(t, f.quadro(f.turma), f.alunos[1]).Resultado.Situacao; got != calculo.SituacaoReprovadoFrequencia {
		t.Errorf("resultado da célula do quadro = %s, esperava reprovado_frequencia", got)
	}
	// Ana, com 100% de frequência, está aprovada nos dois.
	ba, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[0].ID, f.admin)
	f.ok(err)
	if ba.Resultado.Situacao != calculo.SituacaoAprovado || ba.Disciplinas[0].Resultado.Situacao != calculo.SituacaoAprovado {
		t.Errorf("Ana: geral %s, disciplina %s; esperava aprovado nos dois", ba.Resultado.Situacao, ba.Disciplinas[0].Resultado.Situacao)
	}
}

// TestFrequenciaPeloPerfil: com a opção "falta justificada conta" desligada, a frequência (quadro,
// boletim e painel) só desconta a falta injustificada. Bruno tem 1 FJ e 1 F em 6 dias.
func TestFrequenciaPeloPerfil(t *testing.T) {
	casos := []struct {
		nome       string
		conta      bool
		frequencia string
		presencas  int
	}{
		{"falta justificada conta (modelo Brasil)", true, "66.7", 4},
		{"falta justificada não conta", false, "83.3", 5},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t, 4, "Bruno")
			f.chamadas(f.turma, f.alunos, [][]dominio.EstadoChamada{{"P", "P", "P", "P", "FJ", "F"}})
			f.sql(`UPDATE perfil_avaliacao SET falta_justificada_conta = $1`, k.conta)

			q := f.quadro(f.turma)
			c := celula(t, q, f.alunos[0])
			if c.FrequenciaAnual == nil || c.FrequenciaAnual.String() != k.frequencia || c.FaltasAnuais != 2 {
				t.Errorf("quadro: frequência %s, faltas %d; esperava %s e 2", texto(c.FrequenciaAnual), c.FaltasAnuais, k.frequencia)
			}
			b, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[0].ID, f.admin)
			f.ok(err)
			if texto(b.FrequenciaAnual) != k.frequencia || b.FaltasAnuais != 2 || b.FaltasJustificadasAnuais != 1 {
				t.Errorf("boletim: frequência %s, faltas %d (%d justificadas)", texto(b.FrequenciaAnual), b.FaltasAnuais, b.FaltasJustificadasAnuais)
			}
			r, err := f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
			f.ok(err)
			if texto(r.Alunos[0].Frequencia) != k.frequencia || texto(r.Frequencia.Percentual) != k.frequencia {
				t.Errorf("painel: aluno %s, turma %s; esperava %s", texto(r.Alunos[0].Frequencia), texto(r.Frequencia.Percentual), k.frequencia)
			}
			// As presenças seguem a mesma conta da frequência: 4 de 6 com a FJ contando, 5 de 6 sem ela.
			if r.Frequencia.Presencas != k.presencas {
				t.Errorf("painel: presenças = %d, esperava %d", r.Frequencia.Presencas, k.presencas)
			}
		})
	}
}

// TestEscalaDoPainelVemDoPerfil: a escala e a nota de aprovação do painel são as do perfil efetivo,
// e "disciplinas abaixo" compara pela base da aprovação (D-42).
func TestEscalaDoPainelVemDoPerfil(t *testing.T) {
	f := novaFixtura(t, 4, "Ana")
	// 5,95 de fração exata (119 de 200): exibida 6,0 com uma casa e 5,95 com duas.
	e := make([]dominio.EstadoAvaliacao, 200)
	for i := range e {
		e[i] = dominio.EstadoNA
		if i < 119 {
			e[i] = dominio.EstadoA
		}
	}
	f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{e})

	r, err := f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
	f.ok(err)
	if r.Escala.Minima.String() != "0" || r.Escala.Maxima.String() != "10" || r.Escala.CasasDecimais != 1 || r.Escala.NotaMinima.String() != "6" {
		t.Errorf("escala do modelo Brasil: %+v", r.Escala)
	}
	if r.Alunos[0].DisciplinasAbaixo != 0 {
		t.Errorf("exibida 6,0 não está abaixo de 6,0 (base exibida): %d", r.Alunos[0].DisciplinasAbaixo)
	}

	// Base exata: 5,95 está abaixo de 6,0. Escala 0 a 20 com duas casas e aprovação 12.
	f.sql(`UPDATE perfil_avaliacao SET base_aprovacao = 'exata'`)
	r, err = f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
	f.ok(err)
	if r.Alunos[0].DisciplinasAbaixo != 1 {
		t.Errorf("com a base exata, 5,95 está abaixo de 6,0: %d", r.Alunos[0].DisciplinasAbaixo)
	}
	f.sql(`UPDATE perfil_avaliacao SET escala_maxima = 20, casas_decimais = 2, nota_aprovacao = 12, base_aprovacao = 'exibida'`)
	r, err = f.pai.Resumo(ctx, f.turma, f.periodos[0], f.admin)
	f.ok(err)
	if r.Escala.Maxima.String() != "20" || r.Escala.CasasDecimais != 2 || r.Escala.NotaMinima.String() != "12" {
		t.Errorf("escala 0 a 20: %+v", r.Escala)
	}
	// 119/200 de 20 = 11,9: abaixo de 12. A média da disciplina (D-48) usa as casas do perfil.
	if r.Alunos[0].DisciplinasAbaixo != 1 {
		t.Errorf("11,90 está abaixo de 12: %d", r.Alunos[0].DisciplinasAbaixo)
	}
	if got := texto(r.Disciplinas[0].Media); got != "11.9" {
		t.Errorf("média da disciplina = %s, esperava 11,9 (duas casas)", got)
	}
}

// TestPoliticaValeParaPeriodosAbertos (13.3): mudar a nota de aprovação muda o resultado só com
// período aberto; com o ano todo fechado, vale o instantâneo (ADR-0017, item 6).
func TestPoliticaValeParaPeriodosAbertos(t *testing.T) {
	// Ana tem 5,0 em todos os períodos (um A e um NA).
	cinco := [][]dominio.EstadoAvaliacao{{dominio.EstadoA, dominio.EstadoNA}}

	t.Run("o período aberto segue o perfil atual e o fechado, o instantâneo", func(t *testing.T) {
		f := novaFixtura(t, 4, "Ana")
		f.lancar(f.turma, f.alunos, f.periodos[0], cinco)
		f.fechar(f.turma, f.periodos[0]) // instantâneo com aprovação 6,0
		f.lancar(f.turma, f.alunos, f.periodos[1], cinco)

		c := celula(t, f.quadro(f.turma), f.alunos[0])
		if !c.Periodos[0].AbaixoDaAprovacao || !c.Periodos[1].AbaixoDaAprovacao {
			t.Fatalf("5,0 está abaixo de 6,0 nos dois períodos: %+v", c.Periodos[:2])
		}
		// Política muda no perfil: aprovação 4,0, que vale para o período aberto e não para o fechado.
		f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 4, versao = versao + 1`)
		q := f.quadro(f.turma)
		c = celula(t, q, f.alunos[0])
		if !c.Periodos[0].AbaixoDaAprovacao {
			t.Error("o período fechado deveria manter a aprovação do instantâneo (6,0)")
		}
		if c.Periodos[1].AbaixoDaAprovacao {
			t.Error("o período aberto deveria seguir a aprovação atual (4,0)")
		}
		if q.Perfil.NotaAprovacao.String() != "4" || q.PerfilVersao != 2 {
			t.Errorf("perfil do quadro: aprovação %s, versão %d", q.Perfil.NotaAprovacao, q.PerfilVersao)
		}
		// O painel usa a mesma fonte na linha de referência e na contagem: no período fechado, a aprovação
		// do instantâneo (6,0); no aberto, a atual (4,0). Regra 🔧 do contrato 5.2.
		for i, quer := range []string{"6", "4"} {
			r, err := f.pai.Resumo(ctx, f.turma, f.periodos[i], f.admin)
			f.ok(err)
			if r.Escala.NotaMinima.String() != quer {
				t.Errorf("painel do período %d: nota mínima %s, esperava %s", i+1, r.Escala.NotaMinima, quer)
			}
			if abaixo := r.Alunos[0].DisciplinasAbaixo; (quer == "6") != (abaixo == 1) {
				t.Errorf("painel do período %d: disciplinas abaixo %d com a linha em %s", i+1, abaixo, quer)
			}
		}
	})

	t.Run("o ano todo fechado vale o instantâneo, até a coordenação reabrir", func(t *testing.T) {
		f := novaFixtura(t, 4, "Ana")
		var fechamentos []uuid.UUID
		for _, p := range f.periodos {
			f.lancar(f.turma, f.alunos, p, cinco)
			fech, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p)
			f.ok(err)
			fechamentos = append(fechamentos, fech.ID)
		}
		c := celula(t, f.quadro(f.turma), f.alunos[0])
		if c.Resultado.Situacao != calculo.SituacaoReprovadoNota {
			t.Fatalf("5,0 com aprovação 6,0: %s", c.Resultado.Situacao)
		}
		f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 4, versao = versao + 1`)
		c = celula(t, f.quadro(f.turma), f.alunos[0])
		if c.Resultado.Situacao != calculo.SituacaoReprovadoNota {
			t.Errorf("com o ano fechado, mudar a aprovação não muda o resultado: %s", c.Resultado.Situacao)
		}
		// Para aplicar a nova regra, a coordenação reabre o último período e ele fecha de novo.
		f.ok(f.av.ReabrirPeriodo(ctx, f.coord, fechamentos[3]))
		if got := celula(t, f.quadro(f.turma), f.alunos[0]).Resultado.Situacao; got != calculo.SituacaoEmCurso {
			t.Errorf("com um período reaberto: %s, esperava em_curso", got)
		}
		f.fechar(f.turma, f.periodos[3])
		if got := celula(t, f.quadro(f.turma), f.alunos[0]).Resultado.Situacao; got != calculo.SituacaoAprovado {
			t.Errorf("depois de fechar de novo, o instantâneo mais recente (aprovação 4,0) vale: %s", got)
		}
	})
}

// TestAjustePorSerie (13.3): a turma do 1º ano, com "permite reprovação" desligado no ajuste do 1º
// ciclo, fica promovida com as marcas; a do 4º ano, reprovada. O instantâneo guarda o efetivo.
func TestAjustePorSerie(t *testing.T) {
	f := novaFixtura(t, 4, "Ana")
	turma1, alunos1 := f.novaTurma("1ºA", "Davi")
	f.ok(f.banco.Repos().DefinirSerieDaTurma(ctx, turma1, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 1}))
	f.ok(f.banco.Repos().DefinirSerieDaTurma(ctx, f.turma, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4}))
	var perfilID uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM perfil_avaliacao`).Scan(&perfilID))
	f.sql(`INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate, permite_reprovacao)
		VALUES ($1, '1º ciclo', 'fundamental', 1, 3, false)`, perfilID)

	cinco := [][]dominio.EstadoAvaliacao{{dominio.EstadoA, dominio.EstadoNA}}
	for _, p := range f.periodos {
		f.lancar(f.turma, f.alunos, p, cinco)
		f.fechar(f.turma, p)
		f.lancar(turma1, alunos1, p, cinco)
		f.fechar(turma1, p)
	}

	c4 := celula(t, f.quadro(f.turma), f.alunos[0])
	if c4.Resultado.Situacao != calculo.SituacaoReprovadoNota {
		t.Errorf("4º ano: %s, esperava reprovado_nota", c4.Resultado.Situacao)
	}
	c1 := celula(t, f.quadro(turma1), alunos1[0])
	if c1.Resultado.Situacao != calculo.SituacaoPromovido || !c1.Resultado.AbaixoNota || c1.Resultado.AbaixoFrequencia {
		t.Errorf("1º ano: %+v, esperava promovido com a marca de nota abaixo", c1.Resultado)
	}
	// O boletim: o geral também é promovido, e o painel conta o aluno como aprovado (D-47).
	b, err := f.bol.MontarBoletim(ctx, turma1, alunos1[0].ID, f.admin)
	f.ok(err)
	if b.Resultado.Situacao != calculo.SituacaoPromovido || !b.Resultado.AbaixoNota {
		t.Errorf("boletim do 1º ano: %+v", b.Resultado)
	}
	r, err := f.pai.Resumo(ctx, turma1, f.periodos[0], f.admin)
	f.ok(err)
	if r.Situacao.Aprovados != 1 || r.Situacao.Reprovados != 0 {
		t.Errorf("painel do 1º ano: %+v", r.Situacao)
	}
}

// TestFechamentoSemInstantaneoEErro: um fechamento sem instantâneo (ou com um inválido) é erro, e
// não um perfil de reserva silencioso (ponto 5 da T10: nenhum caminho calcula com perfil não validado).
func TestFechamentoSemInstantaneoEErro(t *testing.T) {
	f := novaFixtura(t, 4, "Ana")
	f.lancar(f.turma, f.alunos, f.periodos[0], [][]dominio.EstadoAvaliacao{{dominio.EstadoA, dominio.EstadoNA}})
	f.fechar(f.turma, f.periodos[0])

	f.sql(`UPDATE fechamento SET perfil_efetivo = '{"formato": 9}'::jsonb`)
	if _, err := f.qd.MontarQuadro(ctx, f.turma, f.admin); err == nil {
		t.Error("instantâneo de formato desconhecido deveria ser erro")
	}
	if _, err := f.bol.MontarBoletim(ctx, f.turma, f.alunos[0].ID, f.admin); err == nil {
		t.Error("boletim com instantâneo inválido deveria ser erro")
	}
}
