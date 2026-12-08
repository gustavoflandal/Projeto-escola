package painel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/quadro"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje fixo: as chamadas de 02 a 09/03/2026 já podem ser lançadas.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

func data(m time.Month, d int) dominio.Data { return dominio.NovaData(2026, m, d) }

type fixtura struct {
	t         *testing.T
	banco     *repositorio.Banco
	esc       *escolar.Servico
	dia       *diario.Servico
	av        *avaliacao.Servico
	svc       *painel.Servico
	admin     dominio.Ator
	prof      dominio.Ator
	outroProf dominio.Ator
	turma     uuid.UUID
	mat       uuid.UUID
	periodos  []uuid.UUID
	alunos    []dominio.Aluno // Ana, Bruno, Carla, Dani (esta será desativada)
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

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	qd := quadro.Novo(aplicacao.ArmazemQuadro{Banco: b})
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		dia:   diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio),
		av:    avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		svc:   painel.Novo(aplicacao.ArmazemPainel{Banco: b}, qd),
	}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.prof = f.usuario("Prof", dominio.PerfilProfessor)
	f.outroProf = f.usuario("OutroProf", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	for _, d := range discs {
		if d.Nome == "Matemática" {
			f.mat = d.ID
		}
	}
	ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: data(2, 9), Fim: data(4, 24)},
		{Numero: 2, Inicio: data(4, 27), Fim: data(7, 10)},
		{Numero: 3, Inicio: data(7, 27), Fim: data(10, 2)},
		{Numero: 4, Inicio: data(10, 5), Fim: data(12, 18)},
	}})
	f.ok(err)
	for _, p := range ano.Periodos {
		f.periodos = append(f.periodos, p.ID)
	}
	turma, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &f.prof.UsuarioID,
	})
	f.ok(err)
	f.turma = turma.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID}})
	f.ok(err)

	nasc := dominio.NovaData(2016, 1, 1)
	for _, nome := range []string{"Ana", "Bruno", "Carla", "Dani"} {
		n := nome
		a, err := f.esc.CriarAluno(ctx, f.prof, f.turma, escolar.DadosAluno{Nome: &n, DataNascimento: &nasc})
		f.ok(err)
		f.alunos = append(f.alunos, a)
	}
	return f
}

// chamadas lança 6 dias de aula (02 a 06/03 e 09/03), com 4 alunos por dia:
//
//	Ana:   P P P P P F          (1 falta)
//	Bruno: P P P P FJ F         (1 falta justificada + 1 falta)
//	Carla: P P P P P P
//	Dani:  F F F F F F          (depois desativada: não conta em nada)
//
// Alunos ativos: 18 registros (dias), 3 faltas (1 justificada), 15 presenças = 83,3%.
func (f *fixtura) chamadas() {
	f.t.Helper()
	dias := []dominio.Data{data(3, 2), data(3, 3), data(3, 4), data(3, 5), data(3, 6), data(3, 9)}
	_, err := f.esc.IncluirDias(ctx, f.prof, f.turma, escolar.NovosDias{Datas: dias})
	f.ok(err)
	estados := [][]dominio.EstadoChamada{
		{"P", "P", "P", "P", "P", "F"},
		{"P", "P", "P", "P", "FJ", "F"},
		{"P", "P", "P", "P", "P", "P"},
		{"F", "F", "F", "F", "F", "F"},
	}
	for i, d := range dias {
		var ms []diario.MarcacaoNova
		for a := range estados {
			m := diario.MarcacaoNova{AlunoID: f.alunos[a].ID, Estado: estados[a][i]}
			if m.Estado == dominio.FaltaJustificada {
				j := "Atestado"
				m.Justificativa = &j
			}
			ms = append(ms, m)
		}
		_, err := f.dia.GravarChamada(ctx, f.prof, f.turma, d, 1, ms)
		f.ok(err)
	}
	f.ok(f.esc.DesativarAluno(ctx, f.prof, f.alunos[3].ID, nil))
}

// avaliacoes cria 2 objetivos no 1º período: Ana A/A (10,0), Bruno A/NA (5,0), Carla A/A (10,0).
func (f *fixtura) avaliacoes() {
	f.t.Helper()
	objs, err := f.av.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.periodos[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Obj 1"}, {Descricao: "Obj 2"}},
	})
	f.ok(err)
	par := [][2]dominio.EstadoAvaliacao{{"A", "A"}, {"A", "NA"}, {"A", "A"}, {"NA", "NA"}}
	var alt []dominio.AlteracaoAvaliacao
	for i, al := range f.alunos {
		alt = append(alt,
			dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: al.ID, Estado: par[i][0]},
			dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[1].ID, AlunoID: al.ID, Estado: par[i][1]})
	}
	_, err = f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.periodos[0], Alteracoes: alt,
	})
	f.ok(err)
}

func (f *fixtura) fecharTodos() {
	f.t.Helper()
	for _, p := range f.periodos {
		_, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p)
		f.ok(err)
	}
}

func (f *fixtura) resumo(periodo int) painel.Resumo {
	f.t.Helper()
	r, err := f.svc.Resumo(ctx, f.turma, f.periodos[periodo], f.admin)
	f.ok(err)
	return r
}

func TestTP01_FrequenciaDaTurmaSomaAlunosAtivos(t *testing.T) {
	casos := []struct {
		nome                                  string
		percentual                            string
		dias, faltas, justificadas, presencas int
	}{
		{"TP-01 frequência da turma é ΣP/ΣD dos alunos ativos (83,3%), nunca acima de 100%", "83.3", 18, 3, 1, 15},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			f.chamadas()
			fr := f.resumo(0).Frequencia
			if fr.Percentual == nil || fr.Percentual.String() != c.percentual {
				t.Fatalf("percentual = %v, esperava %s", fr.Percentual, c.percentual)
			}
			if fr.Dias != c.dias || fr.Faltas != c.faltas || fr.Justificadas != c.justificadas || fr.Presencas != c.presencas {
				t.Errorf("contagens = %+v", fr)
			}
		})
	}
}

// segundaAula lança uma segunda aula (ordem 2) em cada um dos 6 dias de chamadas(), só para os três alunos
// ativos: Ana falta na 1ª e Bruno tem uma falta justificada na 2ª; Carla está presente (D-71).
func (f *fixtura) segundaAula() {
	f.t.Helper()
	estados := [][]dominio.EstadoChamada{
		{"F", "P", "P", "P", "P", "P"},
		{"P", "FJ", "P", "P", "P", "P"},
		{"P", "P", "P", "P", "P", "P"},
	}
	rows, err := f.banco.Pool.Query(ctx, `SELECT id FROM dia_letivo WHERE turma_id = $1 ORDER BY data`, f.turma)
	f.ok(err)
	var dias []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		f.ok(rows.Scan(&id))
		dias = append(dias, id)
	}
	rows.Close()
	for i, dia := range dias {
		var aula uuid.UUID
		f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem) VALUES ($1, 2) RETURNING id`, dia).Scan(&aula))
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
}

// TestCTM8_17_PainelPorAula (CT-M8-17, D-71 A): a frequência da turma no painel é sobre as aulas dadas, e não sobre
// os dias. Com 2 aulas por dia em 6 dias e 3 alunos ativos, são 36 aulas (e não 18 dias): 5 faltas (1 justificada
// conta), 31 presenças e 86,1%. Dani, desativada, fica fora.
func TestCTM8_17_PainelPorAula(t *testing.T) {
	f := novaFixtura(t)
	f.chamadas()
	f.segundaAula()
	fr := f.resumo(0).Frequencia
	if fr.Percentual == nil || fr.Percentual.String() != "86.1" {
		t.Fatalf("percentual = %v, esperava 86.1", fr.Percentual)
	}
	if fr.Dias != 36 || fr.Faltas != 5 || fr.Justificadas != 2 || fr.Presencas != 31 {
		t.Errorf("CT-M8-17 contagens = %+v, esperava 36 aulas, 5 faltas, 2 justificadas e 31 presenças", fr)
	}
}

func TestTP02_PeriodoAbertoTodosEmCurso(t *testing.T) {
	f := novaFixtura(t)
	f.chamadas()
	f.avaliacoes()
	r := f.resumo(0)
	if !r.Periodo.Aberto {
		t.Error("TP-02: 1º período sem fechamento deveria estar aberto")
	}
	if r.Situacao.EmCurso != 3 || r.Situacao.Total != 3 || r.Situacao.Aprovados+r.Situacao.Reprovados+r.Situacao.SemDados != 0 {
		t.Errorf("TP-02: situação = %+v", r.Situacao)
	}
	for _, a := range r.Alunos {
		if a.Situacao != calculo.SituacaoEmCurso {
			t.Errorf("TP-02: %s está %s", a.Nome, a.Situacao)
		}
	}
}

func contar(r painel.Resumo) painel.Situacoes {
	var s painel.Situacoes
	for _, a := range r.Alunos {
		s.Total++
		switch {
		case a.ReprovadoEm > 0:
			s.Reprovados++
		case a.Situacao == calculo.SituacaoEmCurso:
			s.EmCurso++
		case a.Situacao == calculo.SituacaoAprovado:
			s.Aprovados++
		default:
			s.SemDados++
		}
	}
	return s
}

func TestTP03_TopoIgualAContagemDaTabela(t *testing.T) {
	t.Run("TP-03 período aberto", func(t *testing.T) {
		f := novaFixtura(t)
		f.chamadas()
		f.avaliacoes()
		if r := f.resumo(0); r.Situacao != contar(r) {
			t.Errorf("topo %+v != tabela %+v", r.Situacao, contar(r))
		}
	})
	t.Run("TP-03 ano fechado: aprovados e reprovado por nota", func(t *testing.T) {
		f := novaFixtura(t)
		f.chamadas()
		f.avaliacoes()
		f.fecharTodos()
		r := f.resumo(0)
		if r.Situacao != contar(r) {
			t.Fatalf("topo %+v != tabela %+v", r.Situacao, contar(r))
		}
		// Ana (83,3%) e Carla (100%) com nota 10,0: aprovadas. Bruno (nota 5,0 e 66,7%): reprovado, e a nota é o motivo (CT-15 antes de CT-14).
		if r.Situacao.Aprovados != 2 || r.Situacao.Reprovados != 1 || r.Situacao.EmCurso != 0 {
			t.Errorf("situação = %+v", r.Situacao)
		}
		for _, a := range r.Alunos {
			if a.Nome == "Bruno" && (a.Situacao != calculo.SituacaoReprovadoNota || a.ReprovadoEm != 1 || a.TotalDisciplinas != 1) {
				t.Errorf("Bruno = %+v", a)
			}
		}
	})
}

func TestTP04_DisciplinaAbertaMediaParcial(t *testing.T) {
	f := novaFixtura(t)
	f.chamadas()
	f.avaliacoes()

	t.Run("TP-04 aberta: média parcial, parcial=true, nunca nula", func(t *testing.T) {
		r := f.resumo(0)
		var m *painel.DisciplinaMedia
		for i := range r.Disciplinas {
			if r.Disciplinas[i].ID == f.mat {
				m = &r.Disciplinas[i]
			}
		}
		if m == nil || m.Media == nil || m.Media.String() != "8.3" || !m.Parcial {
			t.Fatalf("média = %+v", m)
		}
		if r.Evolucao[0].Disciplinas[0].Media == nil || !r.Evolucao[0].Disciplinas[0].Parcial {
			t.Errorf("evolução do 1º período deveria usar a mesma regra: %+v", r.Evolucao[0])
		}
		// Períodos sem nota: média nula (—).
		if r.Evolucao[1].Disciplinas[0].Media != nil {
			t.Errorf("2º período sem avaliações deveria ter média nula")
		}
		// Bruno (5,0) está abaixo da mínima (6,0); os demais não.
		abaixo := map[string]int{}
		for _, a := range r.Alunos {
			abaixo[a.Nome] = a.DisciplinasAbaixo
		}
		if abaixo["Bruno"] != 1 || abaixo["Ana"] != 0 || abaixo["Carla"] != 0 {
			t.Errorf("disciplinasAbaixo = %v", abaixo)
		}
		// Objetivos e cobertura saem do mesmo cálculo da nota (3 alunos ativos × 2 objetivos).
		if r.Objetivos.Atingidos != 5 || r.Objetivos.NaoAtingidos != 1 || r.Objetivos.NaoAvaliados != 0 {
			t.Errorf("objetivos = %+v", r.Objetivos)
		}
		if r.Alunos[1].Cobertura.Avaliados != 2 || r.Alunos[1].Cobertura.Cadastrados != 2 {
			t.Errorf("cobertura = %+v", r.Alunos[1].Cobertura)
		}
		if r.Escala.Maxima.String() != "10" || r.Escala.NotaMinima.String() != "6" {
			t.Errorf("escala = %+v", r.Escala)
		}
	})
	t.Run("TP-04 fechada: mesma média, sem marca parcial", func(t *testing.T) {
		_, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.periodos[0])
		f.ok(err)
		r := f.resumo(0)
		m := r.Disciplinas[0]
		if m.Media == nil || m.Media.String() != "8.3" || m.Parcial {
			t.Errorf("média = %+v", m)
		}
		if r.Periodo.Aberto {
			t.Error("período fechado em todas as disciplinas não deveria estar aberto")
		}
		if r.Alunos[1].Cobertura.Avaliados != 2 {
			t.Errorf("cobertura do período fechado deve vir do congelamento: %+v", r.Alunos[1].Cobertura)
		}
	})
}

func TestTP05_AlunoInativoForaDeTodosOsNumeros(t *testing.T) {
	f := novaFixtura(t)
	f.chamadas()
	f.avaliacoes()
	r := f.resumo(0)
	if len(r.Alunos) != 3 || r.Situacao.Total != 3 {
		t.Fatalf("TP-05: alunos = %d, total = %d", len(r.Alunos), r.Situacao.Total)
	}
	for _, a := range r.Alunos {
		if a.ID == f.alunos[3].ID {
			t.Error("TP-05: aluno inativo na tabela")
		}
	}
	// Dani (inativa) tinha 6 faltas e 2 NA: nada disso entra.
	if r.Frequencia.Faltas != 3 || r.Objetivos.NaoAtingidos != 1 {
		t.Errorf("TP-05: inativo vazou nos totais: %+v %+v", r.Frequencia, r.Objetivos)
	}
}

func TestTP06_SemVinculoRecebeNaoEncontrado(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.svc.Resumo(ctx, f.turma, f.periodos[0], f.outroProf)
	var e *dominio.Erro
	if !errors.As(err, &e) || e.Tipo != dominio.TipoNaoEncontrado {
		t.Errorf("TP-06 resumo: esperava não encontrado, veio %v", err)
	}
	_, err = f.svc.PeriodosDisponiveis(ctx, f.outroProf, &f.turma)
	if !errors.As(err, &e) || e.Tipo != dominio.TipoNaoEncontrado {
		t.Errorf("TP-06 períodos: esperava não encontrado, veio %v", err)
	}
	if ts, err := f.svc.TurmasDisponiveis(ctx, f.outroProf); err != nil || len(ts) != 0 {
		t.Errorf("TP-06 turmas do sem vínculo: %v %v", ts, err)
	}
	if ts, err := f.svc.TurmasDisponiveis(ctx, f.prof); err != nil || len(ts) != 1 {
		t.Errorf("TP-06 turmas do professor: %v %v", ts, err)
	}
	if ts, err := f.svc.TurmasDisponiveis(ctx, f.admin); err != nil || len(ts) != 1 || ts[0].Nome != "4ºB" {
		t.Errorf("TP-06 turmas do admin: %v %v", ts, err)
	}
}

func TestTP07_PeriodosDoAnoDaTurma(t *testing.T) {
	f := novaFixtura(t)
	d27 := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2027, m, dia) }
	ano27, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2027, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d27(2, 8), Fim: d27(4, 23)},
		{Numero: 2, Inicio: d27(4, 26), Fim: d27(7, 9)},
		{Numero: 3, Inicio: d27(7, 26), Fim: d27(10, 1)},
		{Numero: 4, Inicio: d27(10, 4), Fim: d27(12, 17)},
	}})
	f.ok(err)

	ps, err := f.svc.PeriodosDisponiveis(ctx, f.admin, &f.turma)
	f.ok(err)
	if len(ps) != 4 {
		t.Fatalf("TP-07: %d períodos", len(ps))
	}
	for i, p := range ps {
		if p.ID != f.periodos[i] || p.Numero != i+1 {
			t.Errorf("TP-07: período %d = %+v, não é do ano da turma", i, p)
		}
	}
	// Sem turma: comportamento antigo (ano mais recente, 2027).
	todos, err := f.svc.PeriodosDisponiveis(ctx, f.admin, nil)
	f.ok(err)
	if len(todos) != 4 || todos[0].ID != ano27.Periodos[0].ID {
		t.Errorf("TP-07 sem turma: esperava o ano mais recente, veio %+v", todos)
	}
	// Período de outro ano não pertence à turma.
	if _, err := f.svc.Resumo(ctx, f.turma, ano27.Periodos[0].ID, f.admin); !errors.Is(err, painel.ErrPeriodoNaoEncontrado) {
		t.Errorf("TP-07: período de outro ano deveria ser não encontrado: %v", err)
	}
}

func TestPainelSemDadosNemDisciplinas(t *testing.T) {
	t.Run("turma sem chamada nem avaliação: média e frequência nulas", func(t *testing.T) {
		f := novaFixtura(t)
		r := f.resumo(0)
		if r.Frequencia.Percentual != nil || r.Frequencia.Dias != 0 {
			t.Errorf("frequência sem chamada deveria ser nula: %+v", r.Frequencia)
		}
		if r.Disciplinas[0].Media != nil {
			t.Errorf("média sem notas deveria ser nula (—), nunca zero")
		}
		if r.Situacao.EmCurso != 4 {
			t.Errorf("situação = %+v", r.Situacao)
		}
	})
	t.Run("turma sem disciplinas", func(t *testing.T) {
		f := novaFixtura(t)
		_, err := f.esc.DefinirVinculos(ctx, f.admin, f.turma, nil)
		f.ok(err)
		r := f.resumo(0)
		if !r.Periodo.Aberto || r.Situacao.SemDados != 4 {
			t.Errorf("resumo = %+v %+v", r.Periodo, r.Situacao)
		}
	})
}
