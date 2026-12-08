package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

// Transporte da avaliação por notas (M9a, T8; contrato do M9, seções 7, 8, 9 e 12.3 a 12.4). Os testes sobem o roteador
// com os serviços reais e um motor de auditoria com TODAS as células desligadas: o que o mínimo obrigatório grava,
// grava mesmo assim.

const (
	nAdmin   = "admin@escola.br"
	nCoord   = "coord@escola.br"
	nLaura   = "laura@escola.br"  // Matemática do 7ºA
	nOtavio  = "otavio@escola.br" // Língua Portuguesa do 7ºA
	nOutra   = "outra@escola.br"  // só a 8ºB
	nSem     = "sem@escola.br"    // nenhum vínculo
	nInstrut = "instrutor@escola.br"
)

type ambienteNotas struct {
	ano           uuid.UUID
	srv           *httptest.Server
	b             *repositorio.Banco
	turma, turmaB uuid.UUID
	mat, lp       uuid.UUID
	per           []uuid.UUID
	alunos        []dominio.Aluno
	alunoB        dominio.Aluno
}

func novoAmbienteNotas(t *testing.T) *ambienteNotas {
	t.Helper()
	ctx := context.Background()
	b := testebanco.Novo(t)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	segredo := []byte(auditoria.SegredoDesenvolvimento)
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	var todas []auditoria.CelulaConfigurada
	for _, c := range cat.Codigos() {
		for _, a := range []dominio.AcaoAuditoria{dominio.AcaoAcesso, dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao, dominio.AcaoImpressao, dominio.AcaoExportacao} {
			todas = append(todas, auditoria.CelulaConfigurada{Tela: c, Acao: a, Ligado: false})
		}
	}
	pol.Substituir(todas)
	motor, err := auditoria.NovoMotor(segredo, cat, pol, b.Repos(), log, auditoria.ConfigFila{Intervalo: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		fim, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = motor.Encerrar(fim)
	})
	var prep aplicacao.Preparador = motor
	svc := Servicos{
		Auth:      autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b, Auditoria: prep}, &correioNulo{}, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b, Auditoria: prep}, nil),
		Usuarios:  usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b, Auditoria: prep}),
		Avaliacao: avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: prep}),
		Notas:     notas.Novo(aplicacao.ArmazemNotas{Banco: b, Auditoria: prep}),
		Exames:    exame.Novo(aplicacao.ArmazemExames{Banco: b, Auditoria: prep}),
		Perfil:    perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: b, Auditoria: prep}),
		Quadro:    quadro.Novo(aplicacao.ArmazemQuadro{Banco: b}),
		Boletim:   boletim.Novo(aplicacao.ArmazemBoletim{Banco: b, Auditoria: prep}),
	}
	a := &ambienteNotas{b: b}
	a.srv = httptest.NewServer(NovoRoteador(svc, Config{}, log))
	t.Cleanup(a.srv.Close)

	hash, _ := autenticacao.GerarHashSenha(senha)
	ids := map[string]uuid.UUID{}
	mk := func(email string, p dominio.Perfil) {
		id, err := b.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: email, Email: email, Perfil: p, Ativo: true}, hash)
		if err != nil {
			t.Fatal(err)
		}
		ids[email] = id
	}
	mk(nAdmin, dominio.PerfilAdministrador)
	mk(nCoord, dominio.PerfilCoordenacao)
	mk(nLaura, dominio.PerfilProfessor)
	mk(nOtavio, dominio.PerfilProfessor)
	mk(nOutra, dominio.PerfilProfessor)
	mk(nSem, dominio.PerfilProfessor)
	mk(nInstrut, dominio.PerfilInstrutor)
	admin := dominio.Ator{UsuarioID: ids[nAdmin], Perfil: dominio.PerfilAdministrador, IP: "127.0.0.1"}

	discs, _ := b.Repos().Disciplinas(ctx, false)
	for _, d := range discs {
		switch d.Nome {
		case "Matemática":
			a.mat = d.ID
		case "Língua Portuguesa":
			a.lp = d.ID
		}
	}
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := svc.Escolar.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)}}})
	if err != nil {
		t.Fatal(err)
	}
	a.ano = ano.ID
	for _, p := range ano.Periodos {
		a.per = append(a.per, p.ID)
	}
	turma := func(nome string, vinculos ...escolar.VinculoNovo) uuid.UUID {
		tm, err := svc.Escolar.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: nome, Turno: dominio.TurnoManha, Organizacao: dominio.OrganizacaoPorDisciplina})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Escolar.DefinirVinculos(ctx, admin, tm.ID, vinculos); err != nil {
			t.Fatal(err)
		}
		return tm.ID
	}
	laura, otavio, outra := ids[nLaura], ids[nOtavio], ids[nOutra]
	a.turma = turma("7ºA", escolar.VinculoNovo{DisciplinaID: a.mat, ProfessorID: &laura}, escolar.VinculoNovo{DisciplinaID: a.lp, ProfessorID: &otavio})
	a.turmaB = turma("8ºB", escolar.VinculoNovo{DisciplinaID: a.mat, ProfessorID: &outra})
	nasc := dominio.NovaData(2013, 1, 1)
	aluno := func(tm uuid.UUID, nome string) dominio.Aluno {
		al, err := svc.Escolar.CriarAluno(ctx, admin, tm, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
		if err != nil {
			t.Fatal(err)
		}
		return al
	}
	for _, n := range []string{"Davi", "Elisa", "Fábio"} {
		a.alunos = append(a.alunos, aluno(a.turma, n))
	}
	a.alunoB = aluno(a.turmaB, "Gabi")
	return a
}

// como entra como o e-mail e devolve o cliente com sessão e CSRF.
func (a *ambienteNotas) como(t *testing.T, email string) *cliente {
	t.Helper()
	c := &cliente{t: t, srv: a.srv}
	c.entrar(email)
	return c
}

func (a *ambienteNotas) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.b.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (a *ambienteNotas) rota(sufixo string) string {
	return "/api/v1/turmas/" + a.turma.String() + sufixo
}

func (a *ambienteNotas) consulta(disc, per uuid.UUID) string {
	return "?disciplinaId=" + disc.String() + "&periodoId=" + per.String()
}

// modalidade define a modalidade de um período de Matemática como administração, pela API.
func (a *ambienteNotas) modalidade(t *testing.T, c *cliente, periodo int, modalidade string) {
	t.Helper()
	resp, r := c.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{
		"periodos": []any{map[string]any{"periodoId": a.per[periodo], "modalidade": modalidade}}}, true)
	if resp.StatusCode != 200 {
		t.Fatalf("modalidade do período %d: status %d %v", periodo+1, resp.StatusCode, r)
	}
}

// instrumento cadastra um instrumento de Matemática como o cliente e devolve o id.
func (a *ambienteNotas) instrumento(t *testing.T, c *cliente, periodo int, ref, peso, maximo, data string) string {
	t.Helper()
	resp, r := c.fazer("POST", a.rota("/instrumentos"), map[string]any{
		"disciplinaId": a.mat, "periodoId": a.per[periodo], "tipo": "prova", "referencia": ref, "descricao": "Prova " + ref,
		"peso": peso, "valorMaximo": maximo, "data": data, "politicaAusencia": "fora"}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("instrumento %s: status %d %v", ref, resp.StatusCode, r)
	}
	return r["id"].(string)
}

func (a *ambienteNotas) lote(periodo int, alteracoes ...any) map[string]any {
	return map[string]any{"turmaId": a.turma, "disciplinaId": a.mat, "periodoId": a.per[periodo], "alteracoes": alteracoes}
}

func chaves(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// exigirChaves confere o conjunto exato de campos do objeto: o contrato do JSON para a conciliação com o frontend.
func exigirChaves(t *testing.T, rotulo string, m map[string]any, quer ...string) {
	t.Helper()
	if m == nil {
		t.Fatalf("%s: objeto ausente", rotulo)
	}
	sort.Strings(quer)
	if got := chaves(m); !reflect.DeepEqual(got, quer) {
		t.Errorf("%s: campos\n tem  %v\n quer %v", rotulo, got, quer)
	}
}

func objeto(t *testing.T, m map[string]any, campo string) map[string]any {
	t.Helper()
	o, _ := m[campo].(map[string]any)
	if o == nil {
		t.Fatalf("%s não é um objeto: %v", campo, m[campo])
	}
	return o
}

func listaDe(t *testing.T, m map[string]any, campo string) []any {
	t.Helper()
	l, ok := m[campo].([]any)
	if !ok {
		t.Fatalf("%s não é uma lista: %v (%T)", campo, m[campo], m[campo])
	}
	return l
}

func itemDe(t *testing.T, l []any, i int) map[string]any {
	t.Helper()
	if i >= len(l) {
		t.Fatalf("a lista tem %d itens, esperava o %d", len(l), i)
	}
	o, _ := l[i].(map[string]any)
	return o
}

// exigirErro confere o status HTTP e o código do envelope; devolve os campos.
func exigirErro(t *testing.T, rotulo string, resp *http.Response, r map[string]any, status int, codigo string) map[string]any {
	t.Helper()
	if resp.StatusCode != status || codigoErro(r) != codigo {
		t.Errorf("%s: esperava %d %s, veio %d %s (%v)", rotulo, status, codigo, resp.StatusCode, codigoErro(r), r)
	}
	e, _ := r["erro"].(map[string]any)
	campos, _ := e["campos"].(map[string]any)
	return campos
}

type rotaNotas struct {
	nome, metodo, caminho string
	corpo                 any
}

// CT-20, CT-21, CT-24, D-87 e a 12.3 do contrato, pela API: os 404 primeiro (quem não tem vínculo com a turma não
// descobre nada, qualquer que seja a rota), depois os 403 de quem tem vínculo e não pode.
func TestNotasAutorizacaoHTTP(t *testing.T) {
	a := novoAmbienteNotas(t)
	admin := a.como(t, nAdmin)
	laura := a.como(t, nLaura)
	a.modalidade(t, admin, 0, "notas")
	i1 := a.instrumento(t, laura, 0, "P1", "1", "10", "2026-03-10")

	rotas := []rotaNotas{
		{"GET /modalidades", "GET", a.rota("/modalidades?disciplinaId=" + a.mat.String()), nil},
		{"PUT /modalidades", "PUT", a.rota("/disciplinas/" + a.mat.String() + "/modalidades"),
			map[string]any{"periodos": []any{map[string]any{"periodoId": a.per[1], "modalidade": "notas"}}}},
		{"GET /instrumentos", "GET", a.rota("/instrumentos" + a.consulta(a.mat, a.per[0])), nil},
		{"POST /instrumentos", "POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "prova",
			"referencia": "P9", "descricao": "x", "peso": "1", "valorMaximo": "10", "data": "2026-03-11", "politicaAusencia": "fora"}},
		{"POST /instrumentos/copiar", "POST", a.rota("/instrumentos/copiar"), map[string]any{
			"origem":  map[string]any{"turmaId": a.turma, "disciplinaId": a.mat, "periodoId": a.per[0]},
			"destino": map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0]}}},
		{"PATCH /instrumentos/{id}", "PATCH", "/api/v1/instrumentos/" + i1, map[string]any{"peso": "2"}},
		{"GET /notas", "GET", a.rota("/notas" + a.consulta(a.mat, a.per[0])), nil},
		{"PUT /notas", "PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": i1, "alunoId": a.alunos[0].ID, "valor": "7"})},
	}
	pedido := func(c *cliente, rt rotaNotas) (*http.Response, map[string]any) {
		return c.fazer(rt.metodo, rt.caminho, rt.corpo, rt.metodo != "GET")
	}
	porNome := func(nome string) rotaNotas {
		for _, rt := range rotas {
			if rt.nome == nome {
				return rt
			}
		}
		t.Fatalf("rota %s", nome)
		return rotaNotas{}
	}

	// 404 primeiro: o professor sem nenhum vínculo, o da outra turma e o instrutor.
	for _, email := range []string{nSem, nOutra, nInstrut} {
		c := a.como(t, email)
		for _, rt := range rotas {
			resp, r := pedido(c, rt)
			// O PATCH de um instrumento fora do alcance dá o mesmo 404 de um id que não existe.
			codigo := "TURMA_NAO_ENCONTRADA"
			if rt.nome == "PATCH /instrumentos/{id}" {
				codigo = "INSTRUMENTO_NAO_ENCONTRADO"
			}
			exigirErro(t, "CT-20 "+email+" "+rt.nome, resp, r, 404, codigo)
		}
	}
	// A origem da cópia fora do alcance também é 404 (o professor copia só do que lança).
	resp, r := laura.fazer("POST", a.rota("/instrumentos/copiar"), map[string]any{
		"origem":  map[string]any{"turmaId": a.turmaB, "disciplinaId": a.mat, "periodoId": a.per[0]},
		"destino": map[string]any{"disciplinaId": a.mat, "periodoId": a.per[1]}}, true)
	exigirErro(t, "origem da cópia sem vínculo", resp, r, 404, "TURMA_NAO_ENCONTRADA")
	if n := a.contar(t, `SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada foi gravado pelos recusados: %d", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = 'nota_lancada'`); n != 0 {
		t.Errorf("nada foi auditado pelos recusados: %d", n)
	}

	// 403: vínculo com a turma sem a disciplina (CT-21) e coordenação (CT-24, D-87).
	for _, email := range []string{nOtavio, nCoord} {
		c := a.como(t, email)
		for _, nome := range []string{"POST /instrumentos", "POST /instrumentos/copiar", "PATCH /instrumentos/{id}", "PUT /notas"} {
			resp, r := pedido(c, porNome(nome))
			exigirErro(t, "CT-21/24 "+email+" "+nome, resp, r, 403, "SEM_PERMISSAO")
		}
		// Lê tudo (como os objetivos).
		for _, rt := range rotas {
			if rt.metodo != "GET" {
				continue
			}
			if resp, r := pedido(c, rt); resp.StatusCode != 200 {
				t.Errorf("%s lê %s: %d %v", email, rt.nome, resp.StatusCode, r)
			}
		}
	}
	// D-87: o professor, com ou sem a disciplina, só vê a modalidade.
	for _, email := range []string{nLaura, nOtavio} {
		resp, r := pedido(a.como(t, email), porNome("PUT /modalidades"))
		exigirErro(t, "D-87 "+email+" altera a modalidade", resp, r, 403, "SEM_PERMISSAO")
	}
	for _, email := range []string{nCoord, nAdmin} {
		if resp, r := pedido(a.como(t, email), porNome("PUT /modalidades")); resp.StatusCode != 200 {
			t.Errorf("%s escolhe a modalidade: %d %v", email, resp.StatusCode, r)
		}
	}
	// A administração lança como o professor.
	if resp, r := pedido(admin, porNome("PUT /notas")); resp.StatusCode != 200 {
		t.Errorf("a administração lança: %d %v", resp.StatusCode, r)
	}
	// Sem sessão: 401; sem CSRF numa escrita: 403 CSRF_INVALIDO.
	anonimo := &cliente{t: t, srv: a.srv}
	for _, rt := range rotas {
		resp, r := anonimo.fazer(rt.metodo, rt.caminho, rt.corpo, false)
		exigirErro(t, "sem sessão "+rt.nome, resp, r, 401, "NAO_AUTENTICADO")
	}
	for _, rt := range rotas {
		if rt.metodo == "GET" {
			continue
		}
		resp, r := laura.fazer(rt.metodo, rt.caminho, rt.corpo, false)
		exigirErro(t, "sem CSRF "+rt.nome, resp, r, 403, "CSRF_INVALIDO")
	}
}

// 12.4 do contrato, pela API: com todas as células da matriz desligadas, a modalidade, o instrumento (cadastro, alteração) e a
// nota lançada (cadastro, alteração e exclusão) são gravados mesmo assim, na tela da rota (mínimo obrigatório, ADR-0018).
func TestNotasMinimoComCelulasDesligadas(t *testing.T) {
	a := novoAmbienteNotas(t)
	admin := a.como(t, nAdmin)
	laura := a.como(t, nLaura)
	davi := a.alunos[0].ID.String()
	a.modalidade(t, admin, 0, "notas")
	p1 := a.instrumento(t, laura, 0, "P1", "1", "10", "2026-03-10")
	for _, c := range []struct {
		corpo any
		rotu  string
	}{
		{a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "7"}), "cadastro"},
		{a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "8"}), "alteração"},
		{a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": nil}), "exclusão"},
	} {
		if resp, r := laura.fazer("PUT", "/api/v1/notas", c.corpo, true); resp.StatusCode != 200 {
			t.Fatalf("lançar (%s): %d %v", c.rotu, resp.StatusCode, r)
		}
	}
	if resp, r := laura.fazer("PATCH", "/api/v1/instrumentos/"+p1, map[string]any{"peso": "2"}, true); resp.StatusCode != 200 {
		t.Fatalf("PATCH: %d %v", resp.StatusCode, r)
	}
	casos := []struct {
		entidade, tela string
		acao           dominio.AcaoAuditoria
		quer           int
	}{
		{"modalidade_periodo", "turmas.modalidade", dominio.AcaoCadastro, 1},
		{"instrumento", "instrumentos", dominio.AcaoCadastro, 1},
		{"instrumento", "instrumentos", dominio.AcaoAlteracao, 1},
		{"nota_lancada", "notas.grade", dominio.AcaoCadastro, 1},
		{"nota_lancada", "notas.grade", dominio.AcaoAlteracao, 1},
		{"nota_lancada", "notas.grade", dominio.AcaoExclusao, 1},
	}
	for _, c := range casos {
		n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = $1 AND tela = $2 AND acao = $3`, c.entidade, c.tela, string(c.acao))
		if n != c.quer {
			t.Errorf("CT-M9 mínimo: %s em %s (%s): %d registros, esperava %d", c.entidade, c.tela, c.acao, n, c.quer)
		}
	}
	// Os registros de nota levam o aluno (alunos_ids) e nenhum nome.
	if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = 'nota_lancada' AND alunos_ids = ARRAY[$1::uuid]`, davi); n != 3 {
		t.Errorf("alunos_ids da nota lançada: %d", n)
	}
}
