package api

import (
	"testing"

	"alcance/internal/dominio"
)

const uuidNulo = "00000000-0000-0000-0000-000000000000"

// Fluxo do M2 pela API: formatos JSON e códigos (docs/arquitetura/marcos/m2-chamada-e-conteudo.md).
func TestFluxoChamadaEConteudo(t *testing.T) {
	base, b, _ := preparar(t, Config{})
	admin := entrarComo(t, base, b, "admin@escola.br", dominio.PerfilAdministrador)
	regente := entrarComo(t, base, b, "regente@escola.br", dominio.PerfilProfessor)
	_, eu := regente.fazer("GET", "/api/v1/eu", nil, false)
	regenteID := mapa(eu["usuario"])["id"]

	_, ano := admin.fazer("POST", "/api/v1/anos-letivos", map[string]any{"ano": 2026, "periodos": []map[string]any{
		{"numero": 1, "inicio": "2026-02-09", "fim": "2026-04-24"}, {"numero": 2, "inicio": "2026-04-27", "fim": "2026-07-10"},
		{"numero": 3, "inicio": "2026-07-27", "fim": "2026-10-02"}, {"numero": 4, "inicio": "2026-10-05", "fim": "2026-12-18"},
	}}, true)
	_, turma := admin.fazer("POST", "/api/v1/turmas", map[string]any{"anoLetivoId": ano["id"], "nome": "4ºB", "turno": "manha", "regenteId": regenteID}, true)
	tid := turma["id"].(string)
	if resp, d := regente.fazer("POST", "/api/v1/turmas/"+tid+"/dias-letivos", map[string]any{"datas": []string{"2026-03-02", "2026-03-03"}}, true); resp.StatusCode != 200 {
		t.Fatalf("dias: %d %v", resp.StatusCode, d)
	}
	_, aluno := regente.fazer("POST", "/api/v1/turmas/"+tid+"/alunos", map[string]any{"nome": "Ana", "dataNascimento": "2016-03-01"}, true)

	// GET do dia
	resp, dia := regente.fazer("GET", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", nil, false)
	aulas, _ := dia["aulas"].([]any)
	if resp.StatusCode != 200 || len(aulas) != 1 || dia["periodo"] != float64(1) || mapa(dia["diaLetivo"])["cadastrado"] != true {
		t.Fatalf("GET chamada: %d %v", resp.StatusCode, dia)
	}
	a0 := mapa(aulas[0])
	if a0["lancar"] != true || a0["situacao"] != "pendente" || a0["disciplina"] != nil || mapa(a0["totais"])["semMarcacao"] != float64(1) || a0["conteudo"] != nil {
		t.Fatalf("aula: %v", a0)
	}

	// PUT
	corpo := map[string]any{"marcacoes": []map[string]any{{"alunoId": aluno["id"], "estado": "FJ", "justificativa": "Declaração da família"}}}
	resp, a := regente.fazer("PUT", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", corpo, true)
	if resp.StatusCode != 200 || a["situacao"] != "completa" || mapa(a["marcacoes"].([]any)[0])["justificativa"] != "Declaração da família" || mapa(a["totais"])["justificadas"] != float64(1) {
		t.Fatalf("PUT chamada: %d %v", resp.StatusCode, a)
	}
	casos := []struct {
		rota, codigo string
		status       int
	}{
		{"/chamada/2026-03-04", "DIA_NAO_CADASTRADO", 422},
		{"/chamada/2099-03-02", "DATA_FUTURA", 422},
		{"/chamada/2026-03-02?aula=2", "AULA_INEXISTENTE", 422},
		{"/chamada/02-03-2026", "CORPO_INVALIDO", 400},
		{"/chamada/2026-03-02?aula=0", "CORPO_INVALIDO", 400},
	}
	for _, c := range casos {
		if resp, d := regente.fazer("PUT", "/api/v1/turmas/"+tid+c.rota, corpo, true); resp.StatusCode != c.status || codigoErro(d) != c.codigo {
			t.Errorf("%s: esperava %d %s, veio %d %v", c.rota, c.status, c.codigo, resp.StatusCode, d)
		}
	}
	if resp, d := regente.fazer("PUT", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", map[string]any{"marcacoes": []map[string]any{{"alunoId": aluno["id"], "estado": "FJ"}}}, true); resp.StatusCode != 400 ||
		mapa(mapa(d["erro"])["campos"])["marcacoes.0.justificativa"] == nil {
		t.Errorf("FJ sem justificativa: %d %v", resp.StatusCode, d)
	}

	// Conteúdo
	resp, c := regente.fazer("PUT", "/api/v1/turmas/"+tid+"/conteudos/2026-03-02", map[string]any{"texto": "Frações"}, true)
	if resp.StatusCode != 200 || c["texto"] != "Frações" || mapa(c["registradoPor"])["id"] != regenteID {
		t.Fatalf("PUT conteúdo: %d %v", resp.StatusCode, c)
	}
	resp, l := regente.fazer("GET", "/api/v1/turmas/"+tid+"/conteudos?periodo=1&busca=fracoes", nil, false)
	if itens := lista(t, resp, l); len(itens) != 1 || mapa(itens[0])["data"] != "2026-03-02" || mapa(itens[0])["ordem"] != float64(1) {
		t.Fatalf("lista de conteúdo: %v", itens)
	}

	// Grade mensal
	resp, g := regente.fazer("GET", "/api/v1/turmas/"+tid+"/chamada?mes=2026-03", nil, false)
	if resp.StatusCode != 200 || len(g["aulas"].([]any)) != 2 || mapa(g["alunos"].([]any)[0])["estados"].([]any)[0] != "FJ" ||
		mapa(g["totaisPorAula"].([]any)[0])["justificadas"] != float64(1) {
		t.Fatalf("grade mensal: %d %v", resp.StatusCode, g)
	}

	// Sem vínculo: 404; com vínculo de leitura (coordenação): 403.
	estranho := entrarComo(t, base, b, "outro@escola.br", dominio.PerfilProfessor)
	coord := entrarComo(t, base, b, "coord@escola.br", dominio.PerfilCoordenacao)
	if resp, _ := estranho.fazer("GET", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", nil, false); resp.StatusCode != 404 {
		t.Errorf("sem vínculo lendo: %d", resp.StatusCode)
	}
	if resp, _ := estranho.fazer("PUT", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", corpo, true); resp.StatusCode != 404 {
		t.Errorf("sem vínculo gravando: %d", resp.StatusCode)
	}
	if resp, d := coord.fazer("PUT", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", corpo, true); resp.StatusCode != 403 || codigoErro(d) != "SEM_PERMISSAO" {
		t.Errorf("coordenação gravando: %d %v", resp.StatusCode, d)
	}
	if resp, d := regente.fazer("PUT", "/api/v1/turmas/"+tid+"/chamada/2026-03-02", map[string]any{"marcacoes": []any{}}, true); resp.StatusCode != 400 {
		t.Errorf("lote vazio: %d %v", resp.StatusCode, d)
	}

	// Aula extra (D-25): desligada por padrão; aula da grade não se exclui.
	if resp, d := regente.fazer("POST", "/api/v1/turmas/"+tid+"/chamada/2026-03-02/aulas-extras", map[string]any{"disciplinaId": uuidNulo}, true); resp.StatusCode != 422 || codigoErro(d) != "AULA_EXTRA_DESATIVADA" {
		t.Errorf("aula extra desligada: %d %v", resp.StatusCode, d)
	}
	if resp, d := regente.fazer("DELETE", "/api/v1/turmas/"+tid+"/chamada/2026-03-02/aulas/1", nil, true); resp.StatusCode != 422 || codigoErro(d) != "AULA_DA_GRADE" {
		t.Errorf("excluir a aula do dia: %d %v", resp.StatusCode, d)
	}
	if resp, _ := regente.fazer("GET", "/api/v1/escola", nil, false); resp.StatusCode != 200 {
		t.Errorf("GET escola: %d", resp.StatusCode)
	}
	if _, e := regente.fazer("GET", "/api/v1/escola", nil, false); e["permitirAulaExtra"] != false {
		t.Errorf("parâmetro na escola: %v", e)
	}

	// Grade horária na turma com regente
	if resp, d := admin.fazer("PUT", "/api/v1/turmas/"+tid+"/grade-horaria", map[string]any{"vigenteDesde": "2026-03-02", "itens": []any{}}, true); resp.StatusCode != 422 || codigoErro(d) != "TURMA_COM_REGENTE" {
		t.Errorf("grade horária na turma com regente: %d %v", resp.StatusCode, d)
	}
	if resp, gh := regente.fazer("GET", "/api/v1/turmas/"+tid+"/grade-horaria", nil, false); resp.StatusCode != 200 || gh["vigenteDesde"] != nil || len(gh["itens"].([]any)) != 0 {
		t.Errorf("GET grade horária: %d %v", resp.StatusCode, gh)
	}

	// Pendências: o dia 3 não tem chamada nem conteúdo.
	resp, p := regente.fazer("GET", "/api/v1/painel/pendencias", nil, false)
	if resp.StatusCode != 200 || p["total"] != float64(1) || mapa(p["itens"].([]any)[0])["data"] != "2026-03-03" ||
		mapa(p["itens"].([]any)[0])["semChamada"] != true || mapa(mapa(p["itens"].([]any)[0])["turma"])["nome"] != "4ºB" {
		t.Fatalf("pendências: %d %v", resp.StatusCode, p)
	}
}
