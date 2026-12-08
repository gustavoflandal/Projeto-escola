package api

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
	"alcance/internal/testebanco"
)

// fixM8 é o cenário HTTP do M8: o ano de 2026 com ajuste "limitado" a 1,0, a turma 4ºB (unidocente, regente
// prof, Matemática) com Ana (5,0 de nota) e Bruno (sem avaliação), e a turma 7ºA (por disciplina:
// prof em Matemática, profB em Língua Portuguesa) com Carla.
type fixM8 struct {
	t                         *testing.T
	banco                     *repositorio.Banco
	srv                       *httptest.Server
	ano                       dominio.AnoLetivo
	turma, turma7             uuid.UUID
	mat, port                 uuid.UUID
	ana, bruno, carla         dominio.Aluno
	emailAdmin, emailCoord    string
	emailProf, emailProfB     string
	emailEstranho             string
	av                        *avaliacao.Servico
	prof                      dominio.Ator
	caminhoAna, caminhoBruno  string
	caminhoCarlaNaTurma4      string
	caminhoCarla, caminhoMat7 string
}

func novoFixM8(t *testing.T) *fixM8 {
	t.Helper()
	ctx := context.Background()
	b := testebanco.Novo(t)
	hoje := time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)
	relogio := func() time.Time { return hoje }
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	qd := quadro.Novo(aplicacao.ArmazemQuadro{Banco: b})
	esc := escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio)
	av := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b})
	svc := Servicos{
		Auth:       autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, &correioNulo{}, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar:    esc,
		Usuarios:   nil,
		Diario:     diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio),
		Avaliacao:  av,
		Quadro:     qd,
		Boletim:    boletim.Novo(aplicacao.ArmazemBoletim{Banco: b}),
		Painel:     painel.Novo(aplicacao.ArmazemPainel{Banco: b}, qd),
		Perfil:     perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: b}),
		AjusteNota: ajustenota.Novo(aplicacao.ArmazemAjusteNota{Banco: b}).ComRelogio(relogio),
	}
	srv := httptest.NewServer(NovoRoteador(svc, Config{}, log))
	t.Cleanup(srv.Close)
	f := &fixM8{t: t, banco: b, srv: srv, av: av,
		emailAdmin: "admin@escola.br", emailCoord: "coord@escola.br", emailProf: "prof@escola.br",
		emailProfB: "profb@escola.br", emailEstranho: "estranho@escola.br"}

	hash, _ := autenticacao.GerarHashSenha(senha)
	mk := func(email string, perfil dominio.Perfil) dominio.Ator {
		id, err := b.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: email, Email: email, Perfil: perfil, Ativo: true}, hash)
		if err != nil {
			t.Fatal(err)
		}
		return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
	}
	admin := mk(f.emailAdmin, dominio.PerfilAdministrador)
	mk(f.emailCoord, dominio.PerfilCoordenacao)
	prof := mk(f.emailProf, dominio.PerfilProfessor)
	profB := mk(f.emailProfB, dominio.PerfilProfessor)
	f.prof = prof
	mk(f.emailEstranho, dominio.PerfilProfessor)
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	discs, err := b.Repos().Disciplinas(ctx, false)
	ok(err)
	for _, d := range discs {
		switch d.Nome {
		case "Matemática":
			f.mat = d.ID
		case "Língua Portuguesa":
			f.port = d.ID
		}
	}
	d := func(m time.Month, n int) dominio.Data { return dominio.NovaData(2026, m, n) }
	f.ano, err = esc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	ok(err)
	_, err = b.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET ajuste_final = 'limitado', ajuste_final_limite = 1 WHERE ano_letivo_id = $1`, f.ano.ID)
	ok(err)

	t4, err := esc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &prof.UsuarioID})
	ok(err)
	f.turma = t4.ID
	_, err = esc.DefinirVinculos(ctx, admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &prof.UsuarioID}})
	ok(err)
	t7, err := esc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha, Organizacao: dominio.OrganizacaoPorDisciplina})
	ok(err)
	f.turma7 = t7.ID
	_, err = esc.DefinirVinculos(ctx, admin, f.turma7, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &prof.UsuarioID}, {DisciplinaID: f.port, ProfessorID: &profB.UsuarioID}})
	ok(err)
	nasc := dominio.NovaData(2016, 1, 1)
	aluno := func(turma uuid.UUID, nome string) dominio.Aluno {
		n := nome
		a, err := esc.CriarAluno(ctx, admin, turma, escolar.DadosAluno{Nome: &n, DataNascimento: &nasc})
		ok(err)
		return a
	}
	f.ana, f.bruno, f.carla = aluno(f.turma, "Ana"), aluno(f.turma, "Bruno"), aluno(f.turma7, "Carla")

	objs, err := av.CriarObjetivos(ctx, prof, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.ano.Periodos[0].ID, DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}}})
	ok(err)
	_, err = av.GravarAvaliacoes(ctx, prof, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.ano.Periodos[0].ID,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.ana.ID, Estado: "A"}, {ObjetivoTurmaID: objs[1].ID, AlunoID: f.ana.ID, Estado: "NA"}}})
	ok(err)

	f.caminhoAna = "/api/v1/turmas/" + f.turma.String() + "/alunos/" + f.ana.ID.String() + "/disciplinas/" + f.mat.String() + "/ajuste-nota-final"
	f.caminhoBruno = "/api/v1/turmas/" + f.turma.String() + "/alunos/" + f.bruno.ID.String() + "/disciplinas/" + f.mat.String() + "/ajuste-nota-final"
	f.caminhoCarlaNaTurma4 = "/api/v1/turmas/" + f.turma.String() + "/alunos/" + f.carla.ID.String() + "/disciplinas/" + f.mat.String() + "/ajuste-nota-final"
	f.caminhoCarla = "/api/v1/turmas/" + f.turma7.String() + "/alunos/" + f.carla.ID.String() + "/disciplinas/" + f.mat.String() + "/ajuste-nota-final"
	f.caminhoMat7 = "/api/v1/turmas/" + f.turma7.String() + "/alunos/" + f.carla.ID.String() + "/disciplinas/" + f.port.String() + "/ajuste-nota-final"
	return f
}

// como devolve um cliente HTTP já autenticado.
func (f *fixM8) como(email string) *cliente {
	f.t.Helper()
	c := &cliente{t: f.t, srv: f.srv}
	c.entrar(email)
	return c
}

func (f *fixM8) contar(sql string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.banco.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

var corpoAjuste = map[string]any{"nota": 6.0, "justificativa": "Trajetória de recuperação no 2º semestre."}

// TestAjusteProfessorSemVinculo404: o professor sem vínculo com a turma recebe 404 em tudo, e nada é gravado.
func TestAjusteProfessorSemVinculo404(t *testing.T) {
	f := novoFixM8(t)
	c := f.como(f.emailEstranho)
	for _, caso := range []struct{ nome, metodo string }{{"PUT", "PUT"}, {"DELETE", "DELETE"}} {
		t.Run("CT-M8 "+caso.nome+" sem vínculo", func(t *testing.T) {
			var corpo any
			if caso.metodo == "PUT" {
				corpo = corpoAjuste
			}
			resp, d := c.fazer(caso.metodo, f.caminhoAna, corpo, true)
			if resp.StatusCode != 404 || codigoErro(d) != "TURMA_NAO_ENCONTRADA" {
				t.Fatalf("esperava 404 TURMA_NAO_ENCONTRADA, veio %d %v", resp.StatusCode, d)
			}
		})
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
	t.Run("CT-M8 identificador malformado também é 404", func(t *testing.T) {
		resp, d := f.como(f.emailProf).fazer("PUT", "/api/v1/turmas/"+f.turma.String()+"/alunos/xxx/disciplinas/"+f.mat.String()+"/ajuste-nota-final", corpoAjuste, true)
		if resp.StatusCode != 404 {
			t.Fatalf("esperava 404, veio %d %v", resp.StatusCode, d)
		}
	})
}

// TestAjusteAlunoDeOutraTurma404: aluno de outra turma no caminho é 404, mesmo para quem pode ajustar.
func TestAjusteAlunoDeOutraTurma404(t *testing.T) {
	f := novoFixM8(t)
	c := f.como(f.emailProf)
	resp, d := c.fazer("PUT", f.caminhoCarlaNaTurma4, corpoAjuste, true)
	if resp.StatusCode != 404 || codigoErro(d) != "BOLETIM_ALUNO_NAO_ENCONTRADO" {
		t.Fatalf("PUT: esperava 404 BOLETIM_ALUNO_NAO_ENCONTRADO, veio %d %v", resp.StatusCode, d)
	}
	resp, d = c.fazer("DELETE", f.caminhoCarlaNaTurma4, nil, true)
	if resp.StatusCode != 404 {
		t.Fatalf("DELETE: esperava 404, veio %d %v", resp.StatusCode, d)
	}
	// Aluno inexistente: o mesmo 404.
	caminho := "/api/v1/turmas/" + f.turma.String() + "/alunos/" + uuid.NewString() + "/disciplinas/" + f.mat.String() + "/ajuste-nota-final"
	if resp, d = c.fazer("PUT", caminho, corpoAjuste, true); resp.StatusCode != 404 {
		t.Fatalf("aluno inexistente: esperava 404, veio %d %v", resp.StatusCode, d)
	}
	// Disciplina que não é da turma: 404.
	caminho = "/api/v1/turmas/" + f.turma.String() + "/alunos/" + f.ana.ID.String() + "/disciplinas/" + f.port.String() + "/ajuste-nota-final"
	resp, d = c.fazer("PUT", caminho, corpoAjuste, true)
	if resp.StatusCode != 404 || codigoErro(d) != "DISCIPLINA_NAO_ENCONTRADA" {
		t.Fatalf("disciplina fora da turma: esperava 404 DISCIPLINA_NAO_ENCONTRADA, veio %d %v", resp.StatusCode, d)
	}
}

// TestAjusteDisciplinaDeOutro403: o professor com vínculo na turma, mas sem a disciplina, recebe 403.
func TestAjusteDisciplinaDeOutro403(t *testing.T) {
	f := novoFixM8(t)
	c := f.como(f.emailProfB)
	resp, d := c.fazer("PUT", f.caminhoCarla, corpoAjuste, true) // Matemática do 7ºA é do prof
	if resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
		t.Fatalf("PUT: esperava 403 SEM_PERMISSAO, veio %d %v", resp.StatusCode, d)
	}
	if resp, d = c.fazer("DELETE", f.caminhoCarla, nil, true); resp.StatusCode != 403 {
		t.Fatalf("DELETE: esperava 403, veio %d %v", resp.StatusCode, d)
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
}

// TestAjusteCoordenacaoEAdmin403: quem vê a turma toda, mas não é o professor da disciplina, recebe 403.
func TestAjusteCoordenacaoEAdmin403(t *testing.T) {
	f := novoFixM8(t)
	for _, email := range []string{f.emailCoord, f.emailAdmin} {
		c := f.como(email)
		resp, d := c.fazer("PUT", f.caminhoAna, corpoAjuste, true)
		if resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
			t.Errorf("%s PUT: esperava 403 SEM_PERMISSAO, veio %d %v", email, resp.StatusCode, d)
		}
		if resp, d = c.fazer("DELETE", f.caminhoAna, nil, true); resp.StatusCode != 403 {
			t.Errorf("%s DELETE: esperava 403, veio %d %v", email, resp.StatusCode, d)
		}
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
}

// TestAjustePorHTTP: o caminho feliz, o CSRF, o corpo estrito, os códigos de erro e o que o quadro, o
// boletim e a auditoria mostram.
func TestAjustePorHTTP(t *testing.T) {
	f := novoFixM8(t)
	prof := f.como(f.emailProf)

	t.Run("CT-M8 escrita sem CSRF é recusada", func(t *testing.T) {
		resp, d := prof.fazer("PUT", f.caminhoAna, corpoAjuste, false)
		if resp.StatusCode != 403 || codigoErro(d) != "CSRF_INVALIDO" {
			t.Fatalf("PUT sem CSRF: %d %v", resp.StatusCode, d)
		}
		if resp, d = prof.fazer("DELETE", f.caminhoAna, nil, false); resp.StatusCode != 403 || codigoErro(d) != "CSRF_INVALIDO" {
			t.Fatalf("DELETE sem CSRF: %d %v", resp.StatusCode, d)
		}
	})

	t.Run("CT-M8 o perfil não vem do corpo", func(t *testing.T) {
		corpo := map[string]any{"nota": 6.0, "justificativa": "x", "perfil": "administrador"}
		resp, d := prof.fazer("PUT", f.caminhoAna, corpo, true)
		if resp.StatusCode != 400 || codigoErro(d) != "CORPO_INVALIDO" {
			t.Fatalf("campo desconhecido: %d %v", resp.StatusCode, d)
		}
	})

	casos := []struct {
		nome    string
		caminho string
		corpo   map[string]any
		status  int
		codigo  string
		campo   string
	}{
		{"justificativa vazia", f.caminhoAna, map[string]any{"nota": 6.0, "justificativa": " "}, 400, "DADOS_INVALIDOS", "justificativa"},
		{"nota ausente", f.caminhoAna, map[string]any{"justificativa": "ok"}, 400, "DADOS_INVALIDOS", "nota"},
		{"nota com casas demais", f.caminhoAna, map[string]any{"nota": 5.55, "justificativa": "ok"}, 400, "DADOS_INVALIDOS", "nota"},
		{"fora do limite", f.caminhoAna, map[string]any{"nota": 7.5, "justificativa": "ok"}, 422, "AJUSTE_FORA_DO_LIMITE", ""},
		{"sem nota calculada", f.caminhoBruno, map[string]any{"nota": 5.0, "justificativa": "ok"}, 422, "SEM_NOTA_CALCULADA", ""},
	}
	for _, c := range casos {
		t.Run("CT-M8 "+c.nome, func(t *testing.T) {
			resp, d := prof.fazer("PUT", c.caminho, c.corpo, true)
			if resp.StatusCode != c.status || codigoErro(d) != c.codigo {
				t.Fatalf("esperava %d %s, veio %d %v", c.status, c.codigo, resp.StatusCode, d)
			}
			if c.campo != "" {
				campos, _ := d["erro"].(map[string]any)["campos"].(map[string]any)
				if campos[c.campo] == nil {
					t.Errorf("faltou o campo %q: %v", c.campo, campos)
				}
			}
		})
	}

	t.Run("CT-M8 o professor ajusta e recebe a célula do quadro", func(t *testing.T) {
		resp, d := prof.fazer("PUT", f.caminhoAna, corpoAjuste, true)
		if resp.StatusCode != 200 {
			t.Fatalf("PUT: %d %v", resp.StatusCode, d)
		}
		if d["id"] != f.mat.String() || d["mediaAnual"] != "6" || d["mediaCalculada"] != "5" {
			t.Errorf("célula: id=%v mediaAnual=%v (texto, como antes) mediaCalculada=%v (texto)", d["id"], d["mediaAnual"], d["mediaCalculada"])
		}
		aj, _ := d["ajuste"].(map[string]any)
		por, _ := aj["ajustadoPor"].(map[string]any)
		if aj["nota"] != "6" || aj["notaCalculadaNoAjuste"] != "5" || aj["valido"] != true ||
			aj["justificativa"] != corpoAjuste["justificativa"] || por["nome"] != f.emailProf || por["id"] == nil || aj["ajustadoEm"] == nil {
			t.Errorf("ajuste: %v", aj)
		}
		pa, _ := d["podeAjustar"].(map[string]any)
		if pa["minimo"] != "4" || pa["maximo"] != "6" {
			t.Errorf("podeAjustar: %v", d["podeAjustar"])
		}
	})

	t.Run("CT-M8 a auditoria é do mínimo, com a tela do ajuste", func(t *testing.T) {
		var tela, entidade string
		var alunos []uuid.UUID
		err := f.banco.Pool.QueryRow(context.Background(),
			`SELECT tela, entidade, alunos_ids FROM auditoria WHERE entidade = 'nota_final_ajuste' AND acao = 'cadastro'`).Scan(&tela, &entidade, &alunos)
		if err != nil {
			t.Fatal(err)
		}
		if tela != "quadro_medias.ajuste" || len(alunos) != 1 || alunos[0] != f.ana.ID {
			t.Errorf("tela=%s alunos=%v", tela, alunos)
		}
	})

	t.Run("CT-M8 o quadro mostra o ajuste a quem vê (e o intervalo só a quem ajusta)", func(t *testing.T) {
		url := "/api/v1/turmas/" + f.turma.String() + "/medias"
		for _, email := range []string{f.emailProf, f.emailCoord, f.emailAdmin} {
			c := f.como(email)
			resp, d := c.fazer("GET", url, nil, false)
			if resp.StatusCode != 200 {
				t.Fatalf("%s: %d", email, resp.StatusCode)
			}
			perfil, _ := d["perfil"].(map[string]any)
			if perfil["ajusteNotaFinal"] != "limitado" || perfil["quantidadePeriodos"] != float64(4) || perfil["notaAprovacao"] != float64(6) {
				t.Errorf("%s: bloco perfil %v", email, perfil)
			}
			disc := celulaHTTP(t, d, f.ana.ID.String(), f.mat.String())
			aj, _ := disc["ajuste"].(map[string]any)
			if disc["mediaAnual"] != "6" || aj == nil || aj["valido"] != true {
				t.Errorf("%s: ajuste não aparece: %v", email, disc)
			}
			if email == f.emailProf && disc["podeAjustar"] == nil {
				t.Errorf("o professor vê o intervalo para ajustar")
			}
			if email != f.emailProf && disc["podeAjustar"] != nil {
				t.Errorf("%s não ajusta e não recebe o intervalo: %v", email, disc["podeAjustar"])
			}
		}
	})

	t.Run("CT-M8 o boletim JSON traz o ajuste e a memória de cálculo", func(t *testing.T) {
		c := f.como(f.emailCoord)
		resp, d := c.fazer("GET", "/api/v1/turmas/"+f.turma.String()+"/alunos/"+f.ana.ID.String()+"/boletim", nil, false)
		if resp.StatusCode != 200 {
			t.Fatalf("boletim: %d %v", resp.StatusCode, d)
		}
		mem, _ := d["memoriaCalculo"].(map[string]any)
		if mem["criterioDenominador"] != "cadastrados" || mem["baseAprovacao"] != "exibida" || mem["perfilVersao"] == nil {
			t.Errorf("memória de cálculo: %v", mem)
		}
		discs, _ := d["disciplinas"].([]any)
		var achou bool
		for _, x := range discs {
			disc := x.(map[string]any)
			if disc["id"] == f.mat.String() {
				aj, _ := disc["ajuste"].(map[string]any)
				achou = aj != nil && aj["justificativa"] == corpoAjuste["justificativa"] && disc["mediaCalculada"] == "5" && disc["mediaAnual"] == "6"
			}
		}
		if !achou {
			t.Errorf("a disciplina do boletim precisa trazer o ajuste: %v", discs)
		}
	})

	t.Run("CT-M8 retirar devolve 204 e depois 404 AJUSTE_NAO_ENCONTRADO", func(t *testing.T) {
		resp, _ := prof.fazer("DELETE", f.caminhoAna, nil, true)
		if resp.StatusCode != 204 {
			t.Fatalf("DELETE: %d", resp.StatusCode)
		}
		resp, d := prof.fazer("DELETE", f.caminhoAna, nil, true)
		if resp.StatusCode != 404 || codigoErro(d) != "AJUSTE_NAO_ENCONTRADO" {
			t.Fatalf("segundo DELETE: %d %v", resp.StatusCode, d)
		}
	})
}

// TestJustificativaDoAjusteNoQuadro (D-65 B): no quadro, o texto da justificativa só vai ao professor da
// disciplina e à coordenação e à administração; o professor de outra disciplina da mesma turma recebe
// `justificativa: null`, com a marca do ajuste e o resto intacto. O boletim JSON segue a mesma regra (D-68 B); o
// boletim impresso continua com o texto.
func TestJustificativaDoAjusteNoQuadro(t *testing.T) {
	f := novoFixM8(t)
	ctx := context.Background()
	objs, err := f.av.CriarObjetivos(ctx, f.prof, f.turma7, dominio.CriarObjetivosReq{PeriodoID: f.ano.Periodos[0].ID, DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: f.turma7, DisciplinaID: f.mat, PeriodoID: f.ano.Periodos[0].ID,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: f.carla.ID, Estado: "A"}, {ObjetivoTurmaID: objs[1].ID, AlunoID: f.carla.ID, Estado: "NA"}}})
	if err != nil {
		t.Fatal(err)
	}
	if resp, d := f.como(f.emailProf).fazer("PUT", f.caminhoCarla, corpoAjuste, true); resp.StatusCode != 200 {
		t.Fatalf("PUT: %d %v", resp.StatusCode, d)
	}
	url := "/api/v1/turmas/" + f.turma7.String() + "/medias"
	for _, c := range []struct {
		nome, email string
		ve          bool
	}{
		{"CT-M8 D-65 professor da disciplina vê o texto", f.emailProf, true},
		{"CT-M8 D-65 coordenação vê o texto", f.emailCoord, true},
		{"CT-M8 D-65 administração vê o texto", f.emailAdmin, true},
		{"CT-M8 D-65 professor de outra disciplina da turma recebe null", f.emailProfB, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			resp, d := f.como(c.email).fazer("GET", url, nil, false)
			if resp.StatusCode != 200 {
				t.Fatalf("quadro: %d %v", resp.StatusCode, d)
			}
			aj, _ := celulaHTTP(t, d, f.carla.ID.String(), f.mat.String())["ajuste"].(map[string]any)
			if aj == nil || aj["valido"] != true || aj["nota"] != "6" || aj["notaCalculadaNoAjuste"] != "5" || aj["ajustadoEm"] == nil {
				t.Fatalf("o resto do ajuste continua igual para todos: %v", aj)
			}
			if por, _ := aj["ajustadoPor"].(map[string]any); por["nome"] != f.emailProf {
				t.Errorf("ajustadoPor: %v", aj["ajustadoPor"])
			}
			chave, presente := aj["justificativa"]
			switch {
			case c.ve && chave != corpoAjuste["justificativa"]:
				t.Errorf("devia ver o texto: %v", chave)
			case !c.ve && (!presente || chave != nil):
				t.Errorf("devia vir null (campo presente): %v presente=%v", chave, presente)
			}
		})
	}
	// D-68 B: o boletim JSON segue a mesma regra do quadro; só o texto some, o resto do ajuste fica igual.
	boletim := "/api/v1/turmas/" + f.turma7.String() + "/alunos/" + f.carla.ID.String() + "/boletim"
	for _, c := range []struct {
		nome, email string
		ve          bool
	}{
		{"CT-M8 D-68 boletim: professor da disciplina vê o texto", f.emailProf, true},
		{"CT-M8 D-68 boletim: coordenação vê o texto", f.emailCoord, true},
		{"CT-M8 D-68 boletim: administração vê o texto", f.emailAdmin, true},
		{"CT-M8 D-68 boletim: professor de outra disciplina da turma recebe null", f.emailProfB, false},
	} {
		t.Run(c.nome, func(t *testing.T) {
			resp, d := f.como(c.email).fazer("GET", boletim, nil, false)
			if resp.StatusCode != 200 {
				t.Fatalf("boletim: %d %v", resp.StatusCode, d)
			}
			for _, x := range d["disciplinas"].([]any) {
				disc := x.(map[string]any)
				if disc["id"] != f.mat.String() {
					continue
				}
				aj, _ := disc["ajuste"].(map[string]any)
				if aj == nil || aj["valido"] != true || aj["nota"] != "6" || aj["notaCalculadaNoAjuste"] != "5" || aj["ajustadoEm"] == nil {
					t.Fatalf("o resto do ajuste continua igual para todos: %v", aj)
				}
				if por, _ := aj["ajustadoPor"].(map[string]any); por["nome"] != f.emailProf {
					t.Errorf("ajustadoPor: %v", aj["ajustadoPor"])
				}
				chave, presente := aj["justificativa"]
				switch {
				case c.ve && chave != corpoAjuste["justificativa"]:
					t.Errorf("devia ver o texto: %v", chave)
				case !c.ve && (!presente || chave != nil):
					t.Errorf("devia vir null (campo presente): %v presente=%v", chave, presente)
				}
				return
			}
			t.Errorf("Matemática não está no boletim")
		})
	}
	// O texto não pode aparecer em nenhum lugar do corpo bruto para quem não o vê, e não só no campo decodificado.
	t.Run("CT-M8 D-68 boletim: o corpo bruto da professora de Português não contém o texto", func(t *testing.T) {
		req, _ := http.NewRequest("GET", f.srv.URL+boletim, nil)
		req.AddCookie(f.como(f.emailProfB).cookie)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		corpo, _ := io.ReadAll(resp.Body)
		texto, _ := corpoAjuste["justificativa"].(string)
		if resp.StatusCode != 200 || texto == "" {
			t.Fatalf("boletim: %d, texto %q", resp.StatusCode, texto)
		}
		if strings.Contains(string(corpo), texto) {
			t.Errorf("o corpo bruto traz a justificativa: %s", corpo)
		}
	})
	// O boletim impresso é entregue à família: continua com o texto para quem pode imprimir, e a impressão
	// fica auditada (mínimo obrigatório).
	t.Run("CT-M8 D-68 boletim impresso continua com o texto e auditado", func(t *testing.T) {
		antes := f.contar(`SELECT count(*) FROM auditoria WHERE tela = 'boletim' AND acao = 'exportacao'`)
		cli := f.como(f.emailProfB)
		req, _ := http.NewRequest("GET", f.srv.URL+boletim+".html", nil)
		req.AddCookie(cli.cookie)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		corpo, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 || !strings.Contains(string(corpo), "justificativa: Trajetória") {
			t.Errorf("o HTML traz o texto: %d %s", resp.StatusCode, corpo)
		}
		if n := f.contar(`SELECT count(*) FROM auditoria WHERE tela = 'boletim' AND acao = 'exportacao'`); n != antes+1 {
			t.Errorf("a impressão fica registrada: antes %d, depois %d", antes, n)
		}
	})
}

// TestJustificativaDoAjusteRegenteEPeriodoFechado (D-65 B): na turma unidocente o regente recebe o texto
// pelo GET do quadro (e não só pela resposta do PUT); depois de fechado o último período, o professor da
// disciplina continua recebendo o texto (a regra de ver é diferente da de ajustar, que exige período
// aberto), e o professor sem vínculo com a turma continua com 404.
func TestJustificativaDoAjusteRegenteEPeriodoFechado(t *testing.T) {
	f := novoFixM8(t)
	ctx := context.Background()
	url := "/api/v1/turmas/" + f.turma.String() + "/medias"
	if resp, d := f.como(f.emailProf).fazer("PUT", f.caminhoAna, corpoAjuste, true); resp.StatusCode != 200 {
		t.Fatalf("PUT: %d %v", resp.StatusCode, d)
	}
	texto := func(email string) (any, int) {
		resp, d := f.como(email).fazer("GET", url, nil, false)
		if resp.StatusCode != 200 {
			return nil, resp.StatusCode
		}
		aj, _ := celulaHTTP(t, d, f.ana.ID.String(), f.mat.String())["ajuste"].(map[string]any)
		if aj == nil {
			t.Fatalf("%s: sem ajuste na célula", email)
		}
		return aj["justificativa"], 200
	}
	boletimAna := "/api/v1/turmas/" + f.turma.String() + "/alunos/" + f.ana.ID.String() + "/boletim"
	textoBoletim := func(email string) (any, int) {
		resp, d := f.como(email).fazer("GET", boletimAna, nil, false)
		if resp.StatusCode != 200 {
			return nil, resp.StatusCode
		}
		for _, x := range d["disciplinas"].([]any) {
			if disc := x.(map[string]any); disc["id"] == f.mat.String() {
				aj, _ := disc["ajuste"].(map[string]any)
				if aj == nil {
					t.Fatalf("%s: sem ajuste na disciplina do boletim", email)
				}
				return aj["justificativa"], 200
			}
		}
		t.Fatalf("%s: Matemática não está no boletim", email)
		return nil, 0
	}
	t.Run("CT-M8 D-65 o regente recebe o texto pelo GET do quadro", func(t *testing.T) {
		if got, st := texto(f.emailProf); st != 200 || got != corpoAjuste["justificativa"] {
			t.Errorf("regente: status %d texto %v", st, got)
		}
	})
	t.Run("CT-M8 D-68 o regente recebe o texto pelo GET do boletim", func(t *testing.T) {
		if got, st := textoBoletim(f.emailProf); st != 200 || got != corpoAjuste["justificativa"] {
			t.Errorf("regente: status %d texto %v", st, got)
		}
	})
	t.Run("CT-M8 D-65 o professor sem vínculo com a turma recebe 404", func(t *testing.T) {
		if _, st := texto(f.emailEstranho); st != 404 {
			t.Errorf("estranho: status %d", st)
		}
	})
	t.Run("CT-M8 D-65 com o último período fechado o professor da disciplina continua vendo o texto", func(t *testing.T) {
		// Bruno ainda não foi avaliado: NA nos dois objetivos libera o fechamento do 1º período.
		rows, err := f.banco.Pool.Query(ctx, `SELECT id FROM objetivo_turma ORDER BY ordem`)
		if err != nil {
			t.Fatal(err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			t.Fatal(err)
		}
		var alt []dominio.AlteracaoAvaliacao
		for _, id := range ids {
			alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: id, AlunoID: f.bruno.ID, Estado: "NA"})
		}
		if _, err := f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat,
			PeriodoID: f.ano.Periodos[0].ID, Alteracoes: alt}); err != nil {
			t.Fatal(err)
		}
		for _, p := range f.ano.Periodos {
			if _, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p.ID); err != nil {
				t.Fatalf("fechar o período %d: %v", p.Numero, err)
			}
		}
		if resp, d := f.como(f.emailProf).fazer("PUT", f.caminhoAna, corpoAjuste, true); resp.StatusCode != 422 {
			t.Fatalf("com o último período fechado o ajuste é recusado (422): %d %v", resp.StatusCode, d)
		}
		if got, st := texto(f.emailProf); st != 200 || got != corpoAjuste["justificativa"] {
			t.Errorf("professor com período fechado: status %d texto %v", st, got)
		}
		if got, st := texto(f.emailCoord); st != 200 || got != corpoAjuste["justificativa"] {
			t.Errorf("coordenação com período fechado: status %d texto %v", st, got)
		}
		// O boletim segue a mesma regra do quadro: o regente e o professor da disciplina (aqui, a mesma pessoa) e a
		// coordenação recebem o texto depois do fechamento do último período (D-68 B).
		for _, email := range []string{f.emailProf, f.emailCoord} {
			if got, st := textoBoletim(email); st != 200 || got != corpoAjuste["justificativa"] {
				t.Errorf("boletim de %s com período fechado: status %d texto %v", email, st, got)
			}
		}
	})
}

// celulaHTTP acha a disciplina de um aluno na resposta do quadro.
func celulaHTTP(t *testing.T, quadro map[string]any, alunoID, disciplinaID string) map[string]any {
	t.Helper()
	alunos, _ := quadro["alunos"].([]any)
	for _, a := range alunos {
		al := a.(map[string]any)
		if al["id"] != alunoID {
			continue
		}
		for _, d := range al["disciplinas"].([]any) {
			disc := d.(map[string]any)
			if disc["id"] == disciplinaID {
				return disc
			}
		}
	}
	t.Fatalf("célula %s/%s não encontrada", alunoID, disciplinaID)
	return nil
}

// TestPerfilPermissoes: professor no GET recebe 403; coordenação lê (200) e não grava (403); só a
// administração grava; ano inexistente é 404; versão velha é 409.
func TestPerfilPermissoes(t *testing.T) {
	f := novoFixM8(t)
	url := "/api/v1/anos-letivos/" + f.ano.ID.String() + "/perfil-avaliacao"

	t.Run("CT-M8 professor no GET recebe 403", func(t *testing.T) {
		resp, d := f.como(f.emailProf).fazer("GET", url, nil, false)
		if resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	var perfil map[string]any
	t.Run("CT-M8 coordenação lê o perfil", func(t *testing.T) {
		resp, d := f.como(f.emailCoord).fazer("GET", url, nil, false)
		if resp.StatusCode != 200 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		perfil = d
		if d["versao"] == nil || d["modeloOrigem"] != "brasil" || d["criterioDenominador"] != "cadastrados" || d["camposTravados"] == nil || d["alcance"] == nil {
			t.Errorf("formato do perfil: %v", d)
		}
		escala, _ := d["escala"].(map[string]any)
		if escala["maxima"] != float64(10) || escala["casasDecimais"] != float64(1) {
			t.Errorf("escala: %v", escala)
		}
	})
	t.Run("CT-M8 coordenação no PUT recebe 403", func(t *testing.T) {
		corpo := corpoDoPerfil(perfil)
		resp, d := f.como(f.emailCoord).fazer("PUT", url, corpo, true)
		if resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 professor no PUT recebe 403", func(t *testing.T) {
		resp, d := f.como(f.emailProf).fazer("PUT", url, corpoDoPerfil(perfil), true)
		if resp.StatusCode != 403 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	admin := f.como(f.emailAdmin)
	t.Run("CT-M8 PUT sem CSRF é recusado", func(t *testing.T) {
		resp, d := admin.fazer("PUT", url, corpoDoPerfil(perfil), false)
		if resp.StatusCode != 403 || codigoErro(d) != "CSRF_INVALIDO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 a administração grava e a versão sobe", func(t *testing.T) {
		corpo := corpoDoPerfil(perfil)
		corpo["aprovacao"].(map[string]any)["nota"] = 5.5
		resp, d := admin.fazer("PUT", url, corpo, true)
		if resp.StatusCode != 200 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		if d["versao"] != perfil["versao"].(float64)+1 || d["aprovacao"].(map[string]any)["nota"] != 5.5 {
			t.Errorf("perfil novo: %v", d)
		}
	})
	t.Run("CT-M8 versão velha é 409 PERFIL_DESATUALIZADO", func(t *testing.T) {
		resp, d := admin.fazer("PUT", url, corpoDoPerfil(perfil), true)
		if resp.StatusCode != 409 || codigoErro(d) != "PERFIL_DESATUALIZADO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 ano inexistente é 404", func(t *testing.T) {
		resp, d := admin.fazer("GET", "/api/v1/anos-letivos/"+uuid.NewString()+"/perfil-avaliacao", nil, false)
		if resp.StatusCode != 404 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 campo desconhecido no corpo é 400 (o perfil do ano não vem no PUT)", func(t *testing.T) {
		corpo := corpoDoPerfil(perfil)
		corpo["modeloOrigem"] = "brasil"
		resp, d := admin.fazer("PUT", url, corpo, true)
		if resp.StatusCode != 400 || codigoErro(d) != "CORPO_INVALIDO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 validação devolve 400 DADOS_INVALIDOS com o campo", func(t *testing.T) {
		_, atual := admin.fazer("GET", url, nil, false)
		corpo := corpoDoPerfil(atual)
		corpo["escala"].(map[string]any)["casasDecimais"] = 3
		resp, d := admin.fazer("PUT", url, corpo, true)
		if resp.StatusCode != 400 || codigoErro(d) != "DADOS_INVALIDOS" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		campos, _ := d["erro"].(map[string]any)["campos"].(map[string]any)
		if campos["escala.casasDecimais"] == nil {
			t.Errorf("campos: %v", campos)
		}
	})
	t.Run("CT-M8 ajustes com a mesma série são 422 FAIXAS_DE_SERIE_SOBREPOSTAS", func(t *testing.T) {
		_, atual := admin.fazer("GET", url, nil, false)
		corpo := corpoDoPerfil(atual)
		ajuste := func(nome string, de, ate int) map[string]any {
			return map[string]any{"nome": nome, "nivel": "fundamental", "anoDe": de, "anoAte": ate,
				"aprovacao":       map[string]any{"nota": 5.0, "base": nil, "permiteReprovacao": nil},
				"expressao":       map[string]any{"forma": nil, "conceitos": nil},
				"ajusteNotaFinal": map[string]any{"modo": nil, "limite": nil}}
		}
		corpo["ajustesSerie"] = []any{ajuste("Ciclo 1", 1, 5), ajuste("Ciclo 2", 5, 9)}
		resp, d := admin.fazer("PUT", url, corpo, true)
		if resp.StatusCode != 422 || codigoErro(d) != "FAIXAS_DE_SERIE_SOBREPOSTAS" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
	})
	t.Run("CT-M8 depois da primeira avaliação, item estrutural é 422 PERFIL_TRAVADO com os campos", func(t *testing.T) {
		_, atual := admin.fazer("GET", url, nil, false)
		if atual["travadoEm"] == nil {
			t.Fatalf("a avaliação do cenário deveria ter travado o perfil: %v", atual)
		}
		corpo := corpoDoPerfil(atual)
		corpo["mediaFinal"] = "ponderada"
		resp, d := admin.fazer("PUT", url, corpo, true)
		if resp.StatusCode != 422 || codigoErro(d) != "PERFIL_TRAVADO" {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		campos, _ := d["erro"].(map[string]any)["campos"].(map[string]any)
		if campos["mediaFinal"] == nil {
			t.Errorf("campos: %v", campos)
		}
	})
}

// corpoDoPerfil monta o corpo do PUT a partir da resposta do GET: sem os campos só de leitura (10.2).
func corpoDoPerfil(p map[string]any) map[string]any {
	b, _ := json.Marshal(p)
	var c map[string]any
	_ = json.Unmarshal(b, &c)
	for _, k := range []string{"anoLetivo", "modeloOrigem", "travadoEm", "camposTravados", "alcance"} {
		delete(c, k)
	}
	return c
}

// TestModelosEAnosLetivos: a lista de modelos é da administração; o GET /anos-letivos traz o peso de cada
// período como número.
func TestModelosEAnosLetivos(t *testing.T) {
	f := novoFixM8(t)
	t.Run("CT-M8 administração lista os modelos", func(t *testing.T) {
		resp, d := f.como(f.emailAdmin).fazer("GET", "/api/v1/modelos-perfil-avaliacao", nil, false)
		lista, _ := d["_lista"].([]any)
		if resp.StatusCode != 200 || len(lista) != 1 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		m := lista[0].(map[string]any)
		if m["codigo"] != "brasil" || m["nome"] != "Brasil" || m["aConfirmar"] != false {
			t.Errorf("modelo: %v", m)
		}
	})
	for _, email := range []string{f.emailCoord, f.emailProf} {
		t.Run("CT-M8 "+email+" recebe 403 na lista de modelos", func(t *testing.T) {
			resp, d := f.como(email).fazer("GET", "/api/v1/modelos-perfil-avaliacao", nil, false)
			if resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
				t.Fatalf("%d %v", resp.StatusCode, d)
			}
		})
	}
	t.Run("CT-M8 GET /anos-letivos traz o peso de cada período", func(t *testing.T) {
		resp, d := f.como(f.emailAdmin).fazer("GET", "/api/v1/anos-letivos", nil, false)
		lista, _ := d["_lista"].([]any)
		if resp.StatusCode != 200 || len(lista) == 0 {
			t.Fatalf("%d %v", resp.StatusCode, d)
		}
		for _, p := range lista[0].(map[string]any)["periodos"].([]any) {
			if peso := p.(map[string]any)["peso"]; peso != float64(1) {
				t.Errorf("peso do período: %v", peso)
			}
		}
	})
}

// TestErrosDoM8NoEnvelope: todo código novo do M8 sai com o status do seu tipo (regra violada 422, conflito
// 409, não encontrado 404, validação 400), no envelope da api.md.
func TestErrosDoM8NoEnvelope(t *testing.T) {
	casos := []struct {
		codigo string
		tipo   dominio.TipoErro
		status int
	}{
		{"PERFIL_NAO_ENCONTRADO", dominio.TipoNaoEncontrado, 404},
		{"AJUSTE_NAO_ENCONTRADO", dominio.TipoNaoEncontrado, 404},
		{"DISCIPLINA_NAO_ENCONTRADA", dominio.TipoNaoEncontrado, 404},
		{"PERFIL_DESATUALIZADO", dominio.TipoConflito, 409},
		{"PERFIL_INVALIDO", dominio.TipoRegraViolada, 422},
		{"PERFIL_TRAVADO", dominio.TipoRegraViolada, 422},
		{"FAIXAS_DE_SERIE_SOBREPOSTAS", dominio.TipoRegraViolada, 422},
		{"TURMAS_SEM_SERIE", dominio.TipoRegraViolada, 422},
		{"PERIODOS_INVALIDOS", dominio.TipoRegraViolada, 422},
		{"PERIODO_EM_USO", dominio.TipoRegraViolada, 422},
		{"MODELO_INVALIDO", dominio.TipoRegraViolada, 422},
		{"SERIE_OBRIGATORIA", dominio.TipoRegraViolada, 422},
		{"SERIE_TRAVADA", dominio.TipoRegraViolada, 422},
		{"AJUSTE_DESLIGADO", dominio.TipoRegraViolada, 422},
		{"SEM_NOTA_CALCULADA", dominio.TipoRegraViolada, 422},
		{"AJUSTE_FORA_DO_LIMITE", dominio.TipoRegraViolada, 422},
		{"PERIODO_FINAL_FECHADO", dominio.TipoRegraViolada, 422},
		{"AJUSTE_FORA_DA_REGRA", dominio.TipoRegraViolada, 422},
		{"ALUNO_INATIVO", dominio.TipoRegraViolada, 422},
	}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	for _, c := range casos {
		t.Run("CT-M8 "+c.codigo, func(t *testing.T) {
			rec := httptest.NewRecorder()
			err := dominio.NovoErro(c.tipo, c.codigo, "Mensagem.").ComCampo("campo", "Detalhe.")
			escreverErro(rec, httptest.NewRequest(http.MethodGet, "/x", nil), log, err)
			if rec.Code != c.status {
				t.Fatalf("status %d, esperava %d", rec.Code, c.status)
			}
			var env envelopeErro
			if e := json.Unmarshal(rec.Body.Bytes(), &env); e != nil || env.Erro.Codigo != c.codigo || env.Erro.Campos["campo"] == "" {
				t.Errorf("envelope: %s", strings.TrimSpace(rec.Body.String()))
			}
		})
	}
}

// TestBlocoPerfilNaGradeENoPainel: a grade de avaliação e o painel trazem o bloco "perfil" do perfil efetivo
// (contrato do M8, 10.7), e a grade traz o conceito vazio omitido.
func TestBlocoPerfilNaGradeENoPainel(t *testing.T) {
	f := novoFixM8(t)
	prof := f.como(f.emailProf)
	checar := func(nome string, perfil map[string]any) {
		t.Helper()
		escala, _ := perfil["escala"].(map[string]any)
		if perfil["versao"] == nil || perfil["notaAprovacao"] != float64(6) || perfil["baseAprovacao"] != "exibida" ||
			perfil["frequenciaMinima"] != float64(75) || perfil["expressao"] != "numero" || perfil["mediaFinal"] != "simples" ||
			perfil["ajusteNotaFinal"] != "limitado" || perfil["quantidadePeriodos"] != float64(4) ||
			escala["minima"] != float64(0) || escala["maxima"] != float64(10) || escala["casasDecimais"] != float64(1) {
			t.Errorf("%s: bloco perfil %v", nome, perfil)
		}
		if c, ok := perfil["conceitos"].([]any); !ok || len(c) != 0 {
			t.Errorf("%s: conceitos deveria ser lista vazia: %v", nome, perfil["conceitos"])
		}
	}
	resp, d := prof.fazer("GET", "/api/v1/turmas/"+f.turma.String()+"/avaliacoes?disciplinaId="+f.mat.String()+"&periodoId="+f.ano.Periodos[0].ID.String(), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("grade: %d %v", resp.StatusCode, d)
	}
	perfil, _ := d["perfil"].(map[string]any)
	checar("grade", perfil)

	resp, d = prof.fazer("GET", "/api/v1/painel/resumo?turmaId="+f.turma.String()+"&periodoId="+f.ano.Periodos[0].ID.String(), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("painel: %d %v", resp.StatusCode, d)
	}
	perfil, _ = d["perfil"].(map[string]any)
	checar("painel", perfil)
	// A escala do painel continua como texto, como antes.
	if esc, _ := d["escala"].(map[string]any); esc["maxima"] != "10" || esc["notaMinima"] != "6" {
		t.Errorf("a escala do painel não muda de forma: %v", esc)
	}
}

// TestConsumidoresDoAjusteForaDoAlcance: o quadro, o boletim JSON e o boletim impresso respondem 404 a quem não
// tem vínculo com a turma e a identificadores malformados; com vínculo, o boletim impresso traz a memória de
// cálculo do ajuste e registra a exportação.
func TestConsumidoresDoAjusteForaDoAlcance(t *testing.T) {
	f := novoFixM8(t)
	turma, aluno := f.turma.String(), f.ana.ID.String()
	estranho := f.como(f.emailEstranho)
	for _, caminho := range []string{
		"/api/v1/turmas/" + turma + "/medias",
		"/api/v1/turmas/" + turma + "/alunos/" + aluno + "/boletim",
		"/api/v1/turmas/" + turma + "/alunos/" + aluno + "/boletim.html",
		"/api/v1/turmas/xxx/medias",
		"/api/v1/turmas/" + turma + "/alunos/xxx/boletim",
		"/api/v1/turmas/" + turma + "/alunos/xxx/boletim.html",
	} {
		if resp, d := estranho.fazer("GET", caminho, nil, false); resp.StatusCode != 404 {
			t.Errorf("CT-M8 %s: esperava 404, veio %d %v", caminho, resp.StatusCode, d)
		}
	}
	prof := f.como(f.emailProf)
	if resp, d := prof.fazer("PUT", f.caminhoAna, corpoAjuste, true); resp.StatusCode != 200 {
		t.Fatalf("ajuste: %d %v", resp.StatusCode, d)
	}
	req, _ := http.NewRequest("GET", f.srv.URL+"/api/v1/turmas/"+turma+"/alunos/"+aluno+"/boletim.html", nil)
	req.AddCookie(prof.cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corpo, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(corpo), "nota calculada 5,0; ajustada pelo professor para 6,0; justificativa: Trajetória") {
		t.Errorf("boletim impresso: %d %s", resp.StatusCode, corpo)
	}
	if n := f.contar(`SELECT count(*) FROM auditoria WHERE tela = 'boletim' AND acao = 'exportacao'`); n != 1 {
		t.Errorf("a exportação do boletim com a justificativa fica registrada: %d", n)
	}
}

// TestNotaVaziaNaoViraZero: "" e "null" entre aspas são 400 no campo da nota (no ajuste e no perfil), nunca
// uma nota 0 gravada; o ajuste aceita a nota como texto decimal.
func TestNotaVaziaNaoViraZero(t *testing.T) {
	f := novoFixM8(t)
	if _, err := f.banco.Pool.Exec(context.Background(), `UPDATE perfil_avaliacao SET ajuste_final = 'livre', ajuste_final_limite = NULL WHERE ano_letivo_id = $1`, f.ano.ID); err != nil {
		t.Fatal(err)
	}
	prof := f.como(f.emailProf)
	for _, nota := range []any{"", "null", "  ", "abc", true} {
		resp, d := prof.fazer("PUT", f.caminhoAna, map[string]any{"nota": nota, "justificativa": "ok"}, true)
		campos, _ := d["erro"].(map[string]any)["campos"].(map[string]any)
		if resp.StatusCode != 400 || codigoErro(d) != "DADOS_INVALIDOS" || campos["nota"] == nil {
			t.Errorf("CT-M8 nota %#v: esperava 400 DADOS_INVALIDOS em campos.nota, veio %d %v", nota, resp.StatusCode, d)
		}
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
	if resp, d := prof.fazer("PUT", f.caminhoAna, map[string]any{"nota": "6.5", "justificativa": "ok"}, true); resp.StatusCode != 200 || d["mediaAnual"] != "6.5" {
		t.Errorf("nota em texto decimal: %d %v", resp.StatusCode, d)
	}

	admin := f.como(f.emailAdmin)
	url := "/api/v1/anos-letivos/" + f.ano.ID.String() + "/perfil-avaliacao"
	_, atual := admin.fazer("GET", url, nil, false)
	for _, vazio := range []string{"", "null"} {
		corpo := corpoDoPerfil(atual)
		corpo["escala"].(map[string]any)["minima"] = vazio
		if resp, d := admin.fazer("PUT", url, corpo, true); resp.StatusCode != 400 {
			t.Errorf("CT-M8 escala.minima %q no PUT do perfil: esperava 400, veio %d %v", vazio, resp.StatusCode, d)
		}
	}
}
