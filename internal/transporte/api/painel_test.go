package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/quadro"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

// Formato do JSON de GET /painel/resumo (docs/arquitetura/marcos/m7a-painel-performance.md).
func TestPainelResumoFormatoDoJSON(t *testing.T) {
	ctx := context.Background()
	b := testebanco.Novo(t)
	hoje := time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)
	relogio := func() time.Time { return hoje }
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	qd := quadro.Novo(aplicacao.ArmazemQuadro{Banco: b})
	esc := escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio)
	dia := diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio)
	av := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b})
	svc := Servicos{
		Auth:      autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, &correioNulo{}, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar:   esc,
		Usuarios:  usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b}),
		Diario:    dia,
		Avaliacao: av,
		Quadro:    qd,
		Painel:    painel.Novo(aplicacao.ArmazemPainel{Banco: b}, qd),
	}
	srv := httptest.NewServer(NovoRoteador(svc, Config{}, log))
	t.Cleanup(srv.Close)

	hash, _ := autenticacao.GerarHashSenha(senha)
	mk := func(email string, perfil dominio.Perfil) dominio.Ator {
		id, err := b.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: email, Email: email, Perfil: perfil, Ativo: true}, hash)
		if err != nil {
			t.Fatal(err)
		}
		return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
	}
	admin := mk("admin@escola.br", dominio.PerfilAdministrador)
	prof := mk("prof@escola.br", dominio.PerfilProfessor)
	mk("estranho@escola.br", dominio.PerfilProfessor)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	d := func(m time.Month, n int) dominio.Data { return dominio.NovaData(2026, m, n) }

	ano, err := esc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	ok(err)
	turma, err := esc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &prof.UsuarioID})
	ok(err)
	discs, _ := b.Repos().Disciplinas(ctx, false)
	var mat dominio.Disciplina
	for _, x := range discs {
		if x.Nome == "Matemática" {
			mat = x
		}
	}
	_, err = esc.DefinirVinculos(ctx, admin, turma.ID, []escolar.VinculoNovo{{DisciplinaID: mat.ID, ProfessorID: &prof.UsuarioID}})
	ok(err)
	nasc := dominio.NovaData(2016, 1, 1)
	var alunos []dominio.Aluno
	for _, n := range []string{"Ana", "Bruno"} {
		nome := n
		a, err := esc.CriarAluno(ctx, prof, turma.ID, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
		ok(err)
		alunos = append(alunos, a)
	}
	_, err = esc.IncluirDias(ctx, prof, turma.ID, escolar.NovosDias{Datas: []dominio.Data{d(3, 2), d(3, 3)}})
	ok(err)
	just := "Atestado"
	_, err = dia.GravarChamada(ctx, prof, turma.ID, d(3, 2), 1, []diario.MarcacaoNova{
		{AlunoID: alunos[0].ID, Estado: "P"}, {AlunoID: alunos[1].ID, Estado: "FJ", Justificativa: &just}})
	ok(err)
	_, err = dia.GravarChamada(ctx, prof, turma.ID, d(3, 3), 1, []diario.MarcacaoNova{
		{AlunoID: alunos[0].ID, Estado: "P"}, {AlunoID: alunos[1].ID, Estado: "P"}})
	ok(err)
	objs, err := av.CriarObjetivos(ctx, prof, turma.ID, dominio.CriarObjetivosReq{
		PeriodoID: ano.Periodos[0].ID, DisciplinaID: mat.ID, Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Obj 1"}, {Descricao: "Obj 2"}}})
	ok(err)
	_, err = av.GravarAvaliacoes(ctx, prof, dominio.GravarAvaliacoesReq{TurmaID: turma.ID, DisciplinaID: mat.ID, PeriodoID: ano.Periodos[0].ID,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: alunos[0].ID, Estado: "A"}, {ObjetivoTurmaID: objs[1].ID, AlunoID: alunos[0].ID, Estado: "A"},
			{ObjetivoTurmaID: objs[0].ID, AlunoID: alunos[1].ID, Estado: "A"}, {ObjetivoTurmaID: objs[1].ID, AlunoID: alunos[1].ID, Estado: "NA"},
		}})
	ok(err)

	base := &cliente{t: t, srv: srv}
	url := "/api/v1/painel/resumo?turmaId=" + turma.ID.String() + "&periodoId=" + ano.Periodos[0].ID.String()

	t.Run("formato do JSON de /painel/resumo", func(t *testing.T) {
		c := &cliente{t: t, srv: base.srv}
		c.entrar("prof@escola.br")
		resp, r := c.fazer("GET", url, nil, false)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %v", resp.StatusCode, r)
		}
		corpo, _ := json.MarshalIndent(r, "", "  ")
		t.Logf("JSON de exemplo:\n%s", corpo)

		for _, k := range []string{"turma", "periodo", "escala", "situacao", "frequencia", "objetivos", "disciplinas", "evolucao", "alunos"} {
			if r[k] == nil {
				t.Errorf("chave %q ausente", k)
			}
		}
		for _, k := range []string{"recuperacao", "emRecuperacao"} {
			if _, ok := mapa(r["situacao"])[k]; ok {
				t.Errorf("situacao não deve ter %q (D-51)", k)
			}
		}
		if mapa(r["turma"])["nome"] != "4ºB" || mapa(r["periodo"])["numero"] != float64(1) || mapa(r["periodo"])["aberto"] != true {
			t.Errorf("turma/periodo: %v %v", r["turma"], r["periodo"])
		}
		if s := mapa(r["situacao"]); s["total"] != float64(2) || s["emCurso"] != float64(2) || s["aprovados"] != float64(0) ||
			s["reprovados"] != float64(0) || s["semDados"] != float64(0) {
			t.Errorf("situacao: %v", s)
		}
		// 4 registros de chamada, 1 falta justificada: 3/4 = 75%.
		if f := mapa(r["frequencia"]); f["percentual"] != "75" || f["presencas"] != float64(3) || f["dias"] != float64(4) ||
			f["faltas"] != float64(1) || f["justificadas"] != float64(1) {
			t.Errorf("frequencia: %v", f)
		}
		if o := mapa(r["objetivos"]); o["atingidos"] != float64(3) || o["naoAtingidos"] != float64(1) || o["naoAvaliados"] != float64(0) {
			t.Errorf("objetivos: %v", o)
		}
		if e := mapa(r["escala"]); e["minima"] != "0" || e["maxima"] != "10" || e["notaMinima"] != "6" {
			t.Errorf("escala: %v", e)
		}
		ds := r["disciplinas"].([]any)
		if len(ds) != 1 || mapa(ds[0])["media"] != "7.5" || mapa(ds[0])["parcial"] != true {
			t.Errorf("disciplinas: %v", ds)
		}
		ev := r["evolucao"].([]any)
		if len(ev) != 4 || mapa(ev[0])["periodoNumero"] != float64(1) || mapa(mapa(ev[1])["disciplinas"].([]any)[0])["media"] != nil {
			t.Errorf("evolucao: %v", ev)
		}
		al := mapa(r["alunos"].([]any)[1])
		cob := mapa(al["cobertura"])
		if al["nome"] != "Bruno" || al["numero"] != float64(2) || al["frequencia"] != "50" || cob["avaliados"] != float64(2) || cob["cadastrados"] != float64(2) ||
			al["disciplinasAbaixo"] != float64(1) || al["situacao"] != "em_curso" || al["reprovadoEm"] != float64(0) || al["totalDisciplinas"] != float64(1) {
			t.Errorf("aluno: %v", al)
		}
		if _, tem := al["media"]; tem {
			t.Error("a coluna Média saiu (D-49)")
		}
	})

	t.Run("sem vínculo: 404; parâmetros ausentes: 400", func(t *testing.T) {
		c := &cliente{t: t, srv: base.srv}
		c.entrar("estranho@escola.br")
		if resp, r := c.fazer("GET", url, nil, false); resp.StatusCode != 404 || codigoErro(r) != "TURMA_NAO_ENCONTRADA" {
			t.Errorf("sem vínculo: %d %v", resp.StatusCode, r)
		}
		if resp, _ := c.fazer("GET", "/api/v1/painel/periodos?turmaId="+turma.ID.String(), nil, false); resp.StatusCode != 404 {
			t.Errorf("períodos sem vínculo: %d", resp.StatusCode)
		}
		if resp, r := c.fazer("GET", "/api/v1/painel/resumo", nil, false); resp.StatusCode != 400 {
			t.Errorf("sem parâmetros: %d %v", resp.StatusCode, r)
		}
	})

	t.Run("rotas antigas removidas e períodos da turma", func(t *testing.T) {
		c := &cliente{t: t, srv: base.srv}
		c.entrar("prof@escola.br")
		for _, rota := range []string{"medias-disciplina", "evolucao-periodos", "situacao-alunos", "frequencia-cobertura", "frequencia-resumo", "objetivos-resumo", "alunos-resumo"} {
			if resp, _ := c.fazer("GET", "/api/v1/painel/"+rota, nil, false); resp.StatusCode != 404 {
				t.Errorf("%s ainda responde %d", rota, resp.StatusCode)
			}
		}
		resp, r := c.fazer("GET", "/api/v1/painel/periodos?turmaId="+turma.ID.String(), nil, false)
		if ps, _ := r["periodos"].([]any); resp.StatusCode != 200 || len(ps) != 4 {
			t.Errorf("períodos da turma: %d %v", resp.StatusCode, r)
		}
		resp, r = c.fazer("GET", "/api/v1/painel/periodos", nil, false)
		if ps, _ := r["periodos"].([]any); resp.StatusCode != 200 || len(ps) != 4 {
			t.Errorf("períodos sem turma: %d %v", resp.StatusCode, r)
		}
		resp, r = c.fazer("GET", "/api/v1/painel/turmas", nil, false)
		if ts, _ := r["turmas"].([]any); resp.StatusCode != 200 || len(ts) != 1 {
			t.Errorf("turmas: %d %v", resp.StatusCode, r)
		}
	})
}
