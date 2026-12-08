package api

import (
	"context"
	"net/http"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
)

// entrarComo cria a conta (sem troca obrigatória) e devolve um cliente com sessão.
func entrarComo(t *testing.T, base *cliente, b *repositorio.Banco, email string, perfil dominio.Perfil) *cliente {
	t.Helper()
	hash, _ := autenticacao.GerarHashSenha(senha)
	if _, err := b.Repos().CriarUsuario(context.Background(),
		dominio.Usuario{Nome: email, Email: email, Perfil: perfil, Ativo: true}, hash); err != nil {
		t.Fatal(err)
	}
	c := &cliente{t: t, srv: base.srv}
	c.entrar(email)
	return c
}

func mapa(v any) map[string]any { m, _ := v.(map[string]any); return m }

func lista(t *testing.T, resp *http.Response, dados map[string]any) []any {
	t.Helper()
	l, ok := dados["_lista"].([]any)
	if !ok {
		t.Fatalf("esperava lista JSON: status %d %v", resp.StatusCode, dados)
	}
	return l
}

// Fluxo do M1 pela API: o administrador monta a escola e o regente cadastra a turma.
func TestFluxoEstruturaEscolar(t *testing.T) {
	base, b, _ := preparar(t, Config{})
	admin := entrarComo(t, base, b, "admin@escola.br", dominio.PerfilAdministrador)
	regente := entrarComo(t, base, b, "regente@escola.br", dominio.PerfilProfessor)
	estranho := entrarComo(t, base, b, "outro@escola.br", dominio.PerfilProfessor)

	// Ano letivo
	resp, ano := admin.fazer("POST", "/api/v1/anos-letivos", map[string]any{"ano": 2026, "periodos": []map[string]any{
		{"numero": 1, "inicio": "2026-02-09", "fim": "2026-04-24", "diasPrevistos": 49},
		{"numero": 2, "inicio": "2026-04-27", "fim": "2026-07-10", "diasPrevistos": 53},
		{"numero": 3, "inicio": "2026-07-27", "fim": "2026-10-02", "diasPrevistos": 48},
		{"numero": 4, "inicio": "2026-10-05", "fim": "2026-12-18", "diasPrevistos": 52},
	}}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("criar ano letivo: %d %v", resp.StatusCode, ano)
	}
	per1 := mapa(ano["periodos"].([]any)[0])
	if per1["inicio"] != "2026-02-09" || per1["diasPrevistos"] != float64(49) {
		t.Fatalf("datas devem sair como AAAA-MM-DD: %v", per1)
	}

	// Data malformada é 400, não 500
	resp, d := admin.fazer("POST", "/api/v1/anos-letivos", map[string]any{"ano": 2027, "periodos": []map[string]any{{"numero": 1, "inicio": "09/02/2027"}}}, true)
	if resp.StatusCode != 400 || codigoErro(d) != "CORPO_INVALIDO" {
		t.Fatalf("data em formato errado: %d %v", resp.StatusCode, d)
	}

	// Disciplinas e turma
	resp, discs := admin.fazer("GET", "/api/v1/disciplinas", nil, false)
	mat := mapa(lista(t, resp, discs)[4])
	if mat["nome"] != "Matemática" {
		t.Fatalf("ordem do boletim: %v", mat)
	}
	_, eu := regente.fazer("GET", "/api/v1/eu", nil, false)
	regenteID := mapa(eu["usuario"])["id"]
	resp, turma := admin.fazer("POST", "/api/v1/turmas", map[string]any{
		"anoLetivoId": ano["id"], "nome": "4ºB", "turno": "manha", "regenteId": regenteID}, true)
	if resp.StatusCode != 201 || turma["souRegente"] != false || mapa(turma["regente"])["id"] != regenteID {
		t.Fatalf("criar turma: %d %v", resp.StatusCode, turma)
	}
	turmaID := turma["id"].(string)
	resp, turma = admin.fazer("PUT", "/api/v1/turmas/"+turmaID+"/disciplinas", map[string]any{
		"vinculos": []map[string]any{{"disciplinaId": mat["id"], "professorId": regenteID}}}, true)
	if resp.StatusCode != 200 || len(turma["disciplinas"].([]any)) != 1 {
		t.Fatalf("vínculos: %d %v", resp.StatusCode, turma)
	}

	// GET /eu traz o resumo da turma para o seletor de contexto
	_, eu = regente.fazer("GET", "/api/v1/eu", nil, false)
	turmas := eu["turmas"].([]any)
	if len(turmas) != 1 {
		t.Fatalf("o regente deveria ver a turma no /eu: %v", eu["turmas"])
	}
	tr := mapa(turmas[0])
	if tr["regente"] != true || tr["anoLetivo"] != float64(2026) || mapa(tr["disciplinas"].([]any)[0])["nome"] != "Matemática" {
		t.Fatalf("formato do resumo: %v", tr)
	}

	// Aluno: criação, 409 com campo, formato
	resp, aluno := regente.fazer("POST", "/api/v1/turmas/"+turmaID+"/alunos", map[string]any{"nome": "Ana", "dataNascimento": "2016-03-01"}, true)
	if resp.StatusCode != 201 || aluno["numero"] != float64(1) || aluno["dataNascimento"] != "2016-03-01" || aluno["dataSaida"] != nil {
		t.Fatalf("criar aluno: %d %v", resp.StatusCode, aluno)
	}
	resp, d = regente.fazer("POST", "/api/v1/turmas/"+turmaID+"/alunos", map[string]any{"nome": "Beto", "dataNascimento": "2016-05-01", "numero": 1}, true)
	if resp.StatusCode != 409 || codigoErro(d) != "ALUNO_NUMERO_DUPLICADO" || mapa(mapa(d["erro"])["campos"])["numero"] == nil {
		t.Fatalf("CT-30 pela API: %d %v", resp.StatusCode, d)
	}

	// Responsável: contatos visíveis ao regente
	alunoID := aluno["id"].(string)
	resp, p := regente.fazer("POST", "/api/v1/alunos/"+alunoID+"/responsaveis", map[string]any{
		"nome": "Maria", "parentesco": "mãe", "telefone": "41 99999-0000", "email": "maria@familia.com", "principal": true}, true)
	if resp.StatusCode != 201 || p["email"] != "maria@familia.com" {
		t.Fatalf("responsável: %d %v", resp.StatusCode, p)
	}

	// Calendário em lote
	resp, r := regente.fazer("POST", "/api/v1/turmas/"+turmaID+"/dias-letivos", map[string]any{
		"intervalo": map[string]any{"inicio": "2026-02-09", "fim": "2026-02-13"}}, true)
	if resp.StatusCode != 200 || r["criados"] != float64(5) {
		t.Fatalf("lote: %d %v", resp.StatusCode, r)
	}
	resp, cal := regente.fazer("GET", "/api/v1/turmas/"+turmaID+"/dias-letivos?periodo=1", nil, false)
	if resp.StatusCode != 200 || len(cal["dias"].([]any)) != 5 || mapa(cal["totais"].([]any)[0])["previstos"] != float64(49) {
		t.Fatalf("calendário: %d %v", resp.StatusCode, cal)
	}

	// Sem vínculo: 404 em tudo da turma (ADR-0004, CT-20)
	for _, rota := range []string{"/api/v1/turmas/" + turmaID, "/api/v1/turmas/" + turmaID + "/alunos",
		"/api/v1/alunos/" + alunoID + "/responsaveis", "/api/v1/turmas/" + turmaID + "/dias-letivos", "/api/v1/turmas/nao-e-uuid"} {
		if resp, d := estranho.fazer("GET", rota, nil, false); resp.StatusCode != 404 {
			t.Errorf("%s sem vínculo: esperava 404, recebeu %d %v", rota, resp.StatusCode, d)
		}
	}
	// Rota de administrador: 403 SEM_PERMISSAO
	if resp, d := regente.fazer("POST", "/api/v1/usuarios", map[string]any{"nome": "X", "email": "x@y.z", "perfil": "professor"}, true); resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
		t.Errorf("regente criando usuário: %d %v", resp.StatusCode, d)
	}
	if resp, _ := regente.fazer("GET", "/api/v1/usuarios", nil, false); resp.StatusCode != 403 {
		t.Errorf("professor listando usuários: %d", resp.StatusCode)
	}

	// Listas paginadas (ADR-0013): envelope e parâmetros
	resp, pag := admin.fazer("GET", "/api/v1/usuarios?pagina=1&tamanhoPagina=2&busca=regente", nil, false)
	if resp.StatusCode != 200 || pag["total"] != float64(1) || pag["pagina"] != float64(1) || pag["tamanhoPagina"] != float64(2) ||
		len(pag["itens"].([]any)) != 1 || mapa(pag["itens"].([]any)[0])["email"] != "regente@escola.br" {
		t.Fatalf("usuários paginados: %d %v", resp.StatusCode, pag)
	}
	resp, pag = admin.fazer("GET", "/api/v1/turmas", nil, false)
	if resp.StatusCode != 200 || pag["total"] != float64(1) || pag["tamanhoPagina"] != float64(25) ||
		mapa(pag["itens"].([]any)[0])["organizacao"] != "unidocente" || mapa(pag["itens"].([]any)[0])["gerir"] != true {
		t.Fatalf("turmas paginadas: %d %v", resp.StatusCode, pag)
	}
	for _, q := range []string{"pagina=0", "pagina=abc", "tamanhoPagina=-1"} {
		if resp, d := admin.fazer("GET", "/api/v1/turmas?"+q, nil, false); resp.StatusCode != 400 || codigoErro(d) != "CORPO_INVALIDO" {
			t.Errorf("%s: esperava 400, recebeu %d %v", q, resp.StatusCode, d)
		}
	}
	if tr["organizacao"] != "unidocente" || tr["gerir"] != true {
		t.Errorf("/eu deveria trazer organização e gerir: %v", tr)
	}

	// Desativar aluno com data de saída
	if resp, _ := regente.fazer("DELETE", "/api/v1/alunos/"+alunoID+"?dataSaida=2026-05-10", nil, true); resp.StatusCode != 204 {
		t.Fatalf("desativar: %d", resp.StatusCode)
	}
	resp, alunos := regente.fazer("GET", "/api/v1/turmas/"+turmaID+"/alunos?incluirInativos=true", nil, false)
	if a := mapa(lista(t, resp, alunos)[0]); a["ativo"] != false || a["dataSaida"] != "2026-05-10" {
		t.Fatalf("aluno desativado: %v", a)
	}
}

// Usuário criado pelo administrador cai na troca obrigatória antes de qualquer rota de negócio.
func TestUsuarioCriadoExigeTroca(t *testing.T) {
	base, b, _ := preparar(t, Config{})
	admin := entrarComo(t, base, b, "admin@escola.br", dominio.PerfilAdministrador)
	resp, criado := admin.fazer("POST", "/api/v1/usuarios", map[string]any{"nome": "Prof", "email": "Prof@Escola.br", "perfil": "professor"}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("criar: %d %v", resp.StatusCode, criado)
	}
	temp := criado["senhaTemporaria"].(string)
	if mapa(criado["usuario"])["trocarSenha"] != true || len(temp) != 16 {
		t.Fatalf("resposta: %v", criado)
	}

	prof := &cliente{t: t, srv: base.srv}
	resp, d := prof.fazer("POST", "/api/v1/sessao", map[string]string{"email": "prof@escola.br", "senha": temp}, false)
	if resp.StatusCode != 200 {
		t.Fatalf("login com a temporária: %d %v", resp.StatusCode, d)
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == NomeCookieSessao {
			prof.cookie = ck
		}
	}
	prof.csrf, _ = d["csrf"].(string)
	if resp, d := prof.fazer("GET", "/api/v1/turmas", nil, false); resp.StatusCode != 403 || codigoErro(d) != "TROCA_SENHA_OBRIGATORIA" {
		t.Fatalf("antes da troca, rota de negócio deve dar 403 TROCA_SENHA_OBRIGATORIA: %d %v", resp.StatusCode, d)
	}
	if _, d := prof.fazer("GET", "/api/v1/eu", nil, false); len(d["turmas"].([]any)) != 0 {
		t.Fatal("/eu não lista turmas antes da troca")
	}
}

// TestEscolaSemParametros (contrato do M8, 10.4 e 13.3): GET e PUT /escola não têm mais os critérios de
// avaliação, que são do perfil do ano letivo. Um PUT com qualquer um deles é um campo desconhecido: 400.
func TestEscolaSemParametros(t *testing.T) {
	base, b, _ := preparar(t, Config{})
	admin := entrarComo(t, base, b, "admin@escola.br", dominio.PerfilAdministrador)

	removidos := map[string]any{
		"mediaMinima": 6.0, "frequenciaMinima": 75.0, "casasDecimaisNota": 1,
		"criterioDenominador": "cadastrados", "criterioMediaAnual": "nota_exata",
	}
	resp, e := admin.fazer("GET", "/api/v1/escola", nil, false)
	if resp.StatusCode != 200 || e["nome"] == nil {
		t.Fatalf("GET /escola: %d %v", resp.StatusCode, e)
	}
	for campo := range removidos {
		if _, existe := e[campo]; existe {
			t.Errorf("GET /escola ainda devolve %s", campo)
		}
	}
	for campo, valor := range removidos {
		resp, d := admin.fazer("PUT", "/api/v1/escola", map[string]any{"nome": "Escola Exemplo", campo: valor}, true)
		if resp.StatusCode != 400 || codigoErro(d) != "CORPO_INVALIDO" {
			t.Errorf("PUT /escola com %s: %d %v, esperava 400 CORPO_INVALIDO", campo, resp.StatusCode, d)
		}
	}
	// Sem eles, o PUT grava.
	resp, e = admin.fazer("PUT", "/api/v1/escola", map[string]any{"nome": "Escola Exemplo", "permitirAulaExtra": true}, true)
	if resp.StatusCode != 200 || e["nome"] != "Escola Exemplo" || e["permitirAulaExtra"] != true {
		t.Errorf("PUT /escola sem os parâmetros: %d %v", resp.StatusCode, e)
	}
}
