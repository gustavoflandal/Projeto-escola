package api

import (
	"net/http"
	"testing"

	"alcance/internal/dominio"
)

// Transporte do exame e da recuperação (M9b, T18; contrato do M9, 7, 8.1, 9.7 e 12.3 a 12.4): os testes sobem o roteador
// com a matriz de auditoria toda desligada, e o mínimo obrigatório grava mesmo assim.

// configurarPerfilM9b muda, como administrador e pela API, a recuperação e o exame do perfil do ano.
func (a *ambienteNotas) configurarPerfilM9b(t *testing.T, admin *cliente, recuperacao, exame map[string]any) {
	t.Helper()
	resp, p := admin.fazer("GET", "/api/v1/anos-letivos/"+a.ano.String()+"/perfil-avaliacao", nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET perfil: %d %v", resp.StatusCode, p)
	}
	for _, k := range []string{"anoLetivo", "modeloOrigem", "travadoEm", "camposTravados", "alcance"} {
		delete(p, k)
	}
	if recuperacao != nil {
		p["recuperacao"] = recuperacao
	}
	if exame != nil {
		p["exame"] = exame
	}
	if resp, r := admin.fazer("PUT", "/api/v1/anos-letivos/"+a.ano.String()+"/perfil-avaliacao", p, true); resp.StatusCode != 200 {
		t.Fatalf("PUT perfil: %d %v", resp.StatusCode, r)
	}
}

func (a *ambienteNotas) fechar(t *testing.T, c *cliente, periodo int) {
	t.Helper()
	resp, r := c.fazer("POST", a.rota("/fechamento"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[periodo]}, true)
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		t.Fatalf("fechar o período %d: %d %v", periodo+1, resp.StatusCode, r)
	}
}

func (a *ambienteNotas) novoExame(t *testing.T, c *cliente, oportunidade int, data string) (string, int) {
	t.Helper()
	resp, r := c.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "tipo": "exame", "descricao": "Exame final",
		"valorMaximo": "10", "data": data, "politicaAusencia": "fora", "oportunidade": oportunidade}, true)
	if resp.StatusCode != 201 {
		return "", resp.StatusCode
	}
	return r["id"].(string), resp.StatusCode
}

func (a *ambienteNotas) loteExame(alteracoes ...any) map[string]any {
	return map[string]any{"turmaId": a.turma, "disciplinaId": a.mat, "alteracoes": alteracoes}
}

// CT-M9-60 (rotas), 12.3: os 404 primeiro, depois os 403, e o lote com instrumento de exame ou de recuperação de outra
// turma. O perfil sai da sessão: ninguém escolhe o papel pelo corpo.
func TestExameAutorizacaoHTTP(t *testing.T) {
	a := novoAmbienteNotas(t)
	admin := a.como(t, nAdmin)
	laura := a.como(t, nLaura)
	a.configurarPerfilM9b(t, admin,
		map[string]any{"periodo": "substitutiva", "teto": nil, "pesos": map[string]any{"periodo": 1, "recuperacao": 1}, "elegibilidade": "todos"},
		map[string]any{"oportunidades": 1, "notaFinal": "nota_do_exame", "notaAprovacao": nil, "pesos": map[string]any{"media": 1, "exame": 1}})
	davi := a.alunos[0].ID.String()
	a.modalidade(t, admin, 0, "notas")
	p1 := a.instrumento(t, laura, 0, "P1", "1", "10", "2026-03-10")
	a.lancarTodos(t, laura, p1)
	for p := 0; p < 4; p++ {
		a.fechar(t, laura, p)
	}
	x1, st := a.novoExame(t, laura, 1, "2027-02-10")
	if st != 201 {
		t.Fatalf("cadastrar o exame: %d", st)
	}
	corpoExame := a.loteExame(map[string]any{"instrumentoId": x1, "alunoId": davi, "valor": "7"})
	rotas := []rotaNotas{
		{"GET /exames", "GET", a.rota("/exames?disciplinaId=" + a.mat.String()), nil},
		{"PUT /exames", "PUT", "/api/v1/exames", corpoExame},
		{"POST /instrumentos (exame)", "POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "tipo": "exame", "descricao": "x",
			"valorMaximo": "10", "data": "2027-02-11", "politicaAusencia": "fora", "oportunidade": 1}},
	}
	// 404 primeiro, qualquer que seja a rota: o professor sem vínculo, o da outra turma e o instrutor.
	for _, email := range []string{nSem, nOutra, nInstrut} {
		c := a.como(t, email)
		for _, rt := range rotas {
			resp, r := c.fazer(rt.metodo, rt.caminho, rt.corpo, rt.metodo != "GET")
			exigirErro(t, "CT-M9-60 404 "+email+" "+rt.nome, resp, r, 404, "TURMA_NAO_ENCONTRADA")
		}
	}
	if n := a.contar(t, `SELECT count(*) FROM nota_lancada`); n != 3 {
		t.Errorf("nada foi gravado pelos recusados: %d linhas (as três do período)", n)
	}
	// 403: o professor da turma sem a disciplina e a coordenação leem e não lançam nem cadastram.
	for _, email := range []string{nOtavio, nCoord} {
		c := a.como(t, email)
		if resp, r := c.fazer("GET", rotas[0].caminho, nil, false); resp.StatusCode != 200 {
			t.Errorf("%s lê o exame: %d %v", email, resp.StatusCode, r)
		}
		for _, rt := range rotas[1:] {
			resp, r := c.fazer(rt.metodo, rt.caminho, rt.corpo, true)
			exigirErro(t, "CT-21/24 403 "+email+" "+rt.nome, resp, r, 403, "SEM_PERMISSAO")
		}
	}
	// O professor da disciplina e a administração lançam o exame.
	if resp, r := laura.fazer("PUT", "/api/v1/exames", corpoExame, true); resp.StatusCode != 200 {
		t.Fatalf("a professora lança o exame: %d %v", resp.StatusCode, r)
	}
	_, alunos := laura.fazer("GET", rotas[0].caminho, nil, false)
	lista := listaDe(t, alunos, "alunos")
	if len(lista) != 1 || itemDe(t, lista, 0)["notaFinal"] != "7" || itemDe(t, lista, 0)["aprovadoEm"] != float64(1) {
		t.Errorf("o exame aprovado: %v", alunos)
	}
	// Um instrumento de exame (ou de recuperação) de OUTRA turma no lote: 422, e nada é gravado.
	exigirChaves(t, "GET /exames", alunos, "alunos", "instrumentos", "lancamentos", "oportunidades", "periodosAbertos", "regra")
	exigirChaves(t, "regra", objeto(t, alunos, "regra"), "aprovacaoDoAno", "criterioMediaAnual", "notaAprovacao", "notaFinal", "pesos")
	exigirChaves(t, "alunos[0]", itemDe(t, lista, 0), "aplicavel", "aprovadoEm", "elegivelEm", "id", "mediaCalculada", "mediaFinal", "motivo",
		"nome", "notaFinal", "numero", "oportunidades", "reprovadoPorFrequencia")
	lA := a.como(t, nOutra)
	_ = lA
	// A turma B: a professora da B cadastra o exame dela (a 8ºB só tem Matemática, sem períodos fechados: a regra de
	// períodos abertos vale), e o instrumento de recuperação não existe lá. Usa-se um id inexistente de outra turma.
	outro := "00000000-0000-0000-0000-0000000000aa"
	resp, r := laura.fazer("PUT", "/api/v1/exames", a.loteExame(map[string]any{"instrumentoId": outro, "alunoId": davi, "valor": "5"}), true)
	exigirErro(t, "exame de outra turma no lote", resp, r, 422, "INSTRUMENTO_FORA_DO_CONTEXTO")
	// O instrumento comum do período no lote do exame, e o de exame no lote de notas, também são fora do contexto.
	resp, r = laura.fazer("PUT", "/api/v1/exames", a.loteExame(map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "5"}), true)
	exigirErro(t, "instrumento de prova no lote do exame", resp, r, 422, "INSTRUMENTO_FORA_DO_CONTEXTO")
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": x1, "alunoId": davi, "valor": "5"}), true)
	exigirErro(t, "exame no lote de notas (período fechado)", resp, r, 422, "PERIODO_FECHADO")
}

// CT-M9-63 (instrumento de recuperação de outra turma no lote) e a matriz de papéis da recuperação.
func TestRecuperacaoAutorizacaoHTTP(t *testing.T) {
	a := novoAmbienteNotas(t)
	admin := a.como(t, nAdmin)
	laura := a.como(t, nLaura)
	outra := a.como(t, nOutra)
	a.configurarPerfilM9b(t, admin,
		map[string]any{"periodo": "substitutiva", "teto": nil, "pesos": map[string]any{"periodo": 1, "recuperacao": 1}, "elegibilidade": "todos"}, nil)
	a.modalidade(t, admin, 0, "notas")
	nova := func(c *cliente, turma, disciplina, periodo any) (*http.Response, map[string]any) {
		return c.fazer("POST", "/api/v1/turmas/"+turma.(interface{ String() string }).String()+"/instrumentos", map[string]any{
			"disciplinaId": disciplina, "periodoId": periodo, "tipo": "recuperacao", "referencia": "R1", "descricao": "Recuperação", "peso": "1",
			"valorMaximo": "10", "data": "2026-05-20", "politicaAusencia": "fora"}, true)
	}
	// 403: Otávio (turma sem a disciplina) e coordenação; 404: quem não tem vínculo; 201: a professora e a administração.
	for _, email := range []string{nOtavio, nCoord} {
		resp, r := nova(a.como(t, email), a.turma, a.mat, a.per[0])
		exigirErro(t, "403 "+email+" cadastra recuperação", resp, r, 403, "SEM_PERMISSAO")
	}
	for _, email := range []string{nSem, nInstrut} {
		resp, r := nova(a.como(t, email), a.turma, a.mat, a.per[0])
		exigirErro(t, "404 "+email+" cadastra recuperação", resp, r, 404, "TURMA_NAO_ENCONTRADA")
	}
	resp, r := nova(laura, a.turma, a.mat, a.per[0])
	if resp.StatusCode != 201 {
		t.Fatalf("a professora cadastra a recuperação: %d %v", resp.StatusCode, r)
	}
	rec := r["id"].(string)
	if resp, r := nova(admin, a.turma, a.mat, a.per[0]); resp.StatusCode != 201 {
		t.Errorf("a administração cadastra a recuperação: %d %v", resp.StatusCode, r)
	}
	// A recuperação da 8ºB (cadastrada pela professora dela) no lote da 7ºA: instrumento de outra turma, 422.
	if resp, r := admin.fazer("PUT", "/api/v1/turmas/"+a.turmaB.String()+"/disciplinas/"+a.mat.String()+"/modalidades", map[string]any{
		"periodos": []any{map[string]any{"periodoId": a.per[0], "modalidade": "notas"}}}, true); resp.StatusCode != 200 {
		t.Fatalf("modalidade da 8ºB: %d %v", resp.StatusCode, r)
	}
	resp, r = outra.fazer("POST", "/api/v1/turmas/"+a.turmaB.String()+"/instrumentos", map[string]any{
		"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "recuperacao", "referencia": "R1", "descricao": "Recuperação", "peso": "1",
		"valorMaximo": "10", "data": "2026-05-20", "politicaAusencia": "fora"}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("a recuperação da 8ºB: %d %v", resp.StatusCode, r)
	}
	deB := r["id"].(string)
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": deB, "alunoId": a.alunos[0].ID, "valor": "7"}), true)
	exigirErro(t, "recuperação de outra turma no lote", resp, r, 422, "INSTRUMENTO_FORA_DO_CONTEXTO")
	// Aluno de outra turma na recuperação da própria turma: 422 ALUNO_FORA_DA_TURMA.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": rec, "alunoId": a.alunoB.ID, "valor": "7"}), true)
	exigirErro(t, "aluno de outra turma na recuperação", resp, r, 422, "ALUNO_FORA_DA_TURMA")
	if n := a.contar(t, `SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
}

// CT-M9-65: com a matriz toda desligada, a nota de recuperação e a de exame (nova, alterada, limpa) e a política do perfil
// são auditadas, nas telas certas, com o aluno e sem nome.
func TestMinimoNotaDeRecuperacaoEExame(t *testing.T) {
	a := novoAmbienteNotas(t)
	admin := a.como(t, nAdmin)
	laura := a.como(t, nLaura)
	davi := a.alunos[0].ID.String()
	a.configurarPerfilM9b(t, admin,
		map[string]any{"periodo": "substitutiva", "teto": 8, "pesos": map[string]any{"periodo": 1, "recuperacao": 1}, "elegibilidade": "todos"},
		map[string]any{"oportunidades": 1, "notaFinal": "media_com_exame", "notaAprovacao": 5, "pesos": map[string]any{"media": 2, "exame": 1}})
	a.modalidade(t, admin, 0, "notas")
	p1 := a.instrumento(t, laura, 0, "P1", "1", "10", "2026-03-10")
	resp, r := laura.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "recuperacao",
		"referencia": "R1", "descricao": "Recuperação", "peso": "1", "valorMaximo": "10", "data": "2026-05-20", "politicaAusencia": "fora"}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("recuperação: %d %v", resp.StatusCode, r)
	}
	r1 := r["id"].(string)
	lancar := func(periodo int, instrumento string, valor any) {
		t.Helper()
		if resp, r := laura.fazer("PUT", "/api/v1/notas", a.lote(periodo, map[string]any{"instrumentoId": instrumento, "alunoId": davi, "valor": valor}), true); resp.StatusCode != 200 {
			t.Fatalf("lançar %v: %d %v", valor, resp.StatusCode, r)
		}
	}
	a.lancarTodos(t, laura, p1)
	lancar(0, r1, "7") // cadastro
	lancar(0, r1, "8") // alteração
	lancar(0, r1, nil) // exclusão
	lancar(0, r1, "5") // cadastro de novo
	for p := 0; p < 4; p++ {
		a.fechar(t, laura, p)
	}
	x1, st := a.novoExame(t, laura, 1, "2027-02-10")
	if st != 201 {
		t.Fatalf("exame: %d", st)
	}
	exame := func(valor any) {
		t.Helper()
		if resp, r := laura.fazer("PUT", "/api/v1/exames", a.loteExame(map[string]any{"instrumentoId": x1, "alunoId": davi, "valor": valor}), true); resp.StatusCode != 200 {
			t.Fatalf("exame %v: %d %v", valor, resp.StatusCode, r)
		}
	}
	exame("5") // cadastro
	exame("6") // alteração
	exame(nil) // exclusão
	casos := []struct {
		entidade, tela string
		acao           dominio.AcaoAuditoria
		quer           int
	}{
		{"nota_lancada", "notas.grade", dominio.AcaoCadastro, 5}, // P1 dos três alunos, R1 e R1 de novo
		{"nota_lancada", "notas.grade", dominio.AcaoAlteracao, 1},
		{"nota_lancada", "notas.grade", dominio.AcaoExclusao, 1},
		{"nota_lancada", "notas.exame", dominio.AcaoCadastro, 1},
		{"nota_lancada", "notas.exame", dominio.AcaoAlteracao, 1},
		{"nota_lancada", "notas.exame", dominio.AcaoExclusao, 1},
		{"instrumento", "instrumentos", dominio.AcaoCadastro, 3}, // P1, R1 e o exame
		{"perfil_avaliacao", "admin.perfil_avaliacao", dominio.AcaoAlteracao, 1},
	}
	for _, c := range casos {
		if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = $1 AND tela = $2 AND acao = $3`, c.entidade, c.tela, string(c.acao)); n != c.quer {
			t.Errorf("CT-M9-65 %s em %s (%s): %d registros, esperava %d", c.entidade, c.tela, c.acao, n, c.quer)
		}
	}
	// Valor anterior e novo, aluno e oportunidade; a mudança do perfil traz os campos do M9b.
	if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = 'nota_lancada' AND tela = 'notas.exame' AND acao = 'alteracao'
		AND valor_anterior->>'valor' = '5' AND valor_novo->>'valor' = '6' AND (valor_novo->>'oportunidade')::int = 1 AND alunos_ids = ARRAY[$1::uuid]`, davi); n != 1 {
		t.Errorf("a alteração do exame leva o valor anterior, o novo, a oportunidade e o aluno: %d", n)
	}
	if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = 'perfil_avaliacao' AND tela = 'admin.perfil_avaliacao' AND acao = 'alteracao' AND valor_novo ? 'recuperacao.periodo'
		AND valor_novo ? 'exame.notaFinal' AND valor_novo ? 'exame.notaAprovacao'`); n != 1 {
		t.Errorf("a mudança do perfil registra a recuperação e o exame: %d", n)
	}
	// A cadeia HMAC e o dispositivo: todos os registros têm a chave de integridade e o dispositivo.
	if n := a.contar(t, `SELECT count(*) FROM auditoria WHERE entidade = 'nota_lancada' AND (dispositivo IS NULL OR mac_origem IS NULL)`); n != 0 {
		t.Errorf("registro sem dispositivo ou sem chave de integridade: %d", n)
	}
}

// lancarTodos lança a prova p1 (período 1) para os três alunos da 7ºA: Davi 4,0, Elisa 6,5 e Fábio 9,0.
func (a *ambienteNotas) lancarTodos(t *testing.T, c *cliente, p1 string) {
	t.Helper()
	resp, r := c.fazer("PUT", "/api/v1/notas", a.lote(0,
		map[string]any{"instrumentoId": p1, "alunoId": a.alunos[0].ID, "valor": "4"},
		map[string]any{"instrumentoId": p1, "alunoId": a.alunos[1].ID, "valor": "6.5"},
		map[string]any{"instrumentoId": p1, "alunoId": a.alunos[2].ID, "valor": "9"}), true)
	if resp.StatusCode != 200 {
		t.Fatalf("lançar a prova: %d %v", resp.StatusCode, r)
	}
}
