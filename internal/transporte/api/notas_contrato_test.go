package api

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Contrato do JSON de cada rota nova do M9a (seção 9 do contrato do M9, com as resoluções da T8): os campos exatos e os
// códigos de erro da 9.9. Os valores de nota saem como texto decimal; ausente e dispensado saem com valor null.

func TestNotasContratoDoJSON(t *testing.T) {
	a := novoAmbienteNotas(t)
	coord := a.como(t, nCoord)
	laura := a.como(t, nLaura)
	davi, elisa, fabio := a.alunos[0].ID.String(), a.alunos[1].ID.String(), a.alunos[2].ID.String()

	// 9.1: GET /modalidades.
	resp, r := laura.fazer("GET", a.rota("/modalidades?disciplinaId="+a.mat.String()), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /modalidades: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "GET /modalidades", r, "disciplina", "padrao", "periodos", "permitidas")
	exigirChaves(t, "GET /modalidades disciplina", objeto(t, r, "disciplina"), "id", "nome")
	per := itemDe(t, listaDe(t, r, "periodos"), 0)
	exigirChaves(t, "GET /modalidades periodos[0]", per, "fechado", "modalidade", "numero", "origem", "periodoId", "pesos",
		"podeAlterarModalidade", "podeAlterarPesos", "temLancamento")
	if per["modalidade"] != "objetivos" || per["origem"] != "padrao" || per["pesos"] != nil || per["podeAlterarModalidade"] != false {
		t.Errorf("o professor vê o padrão sem poder alterar: %v", per)
	}
	if r["padrao"] != "objetivos" || len(listaDe(t, r, "permitidas")) != 3 {
		t.Errorf("padrão e permitidas: %v %v", r["padrao"], r["permitidas"])
	}
	// GET sem disciplinaId: 400 com o campo.
	resp, r = laura.fazer("GET", a.rota("/modalidades"), nil, false)
	if campos := exigirErro(t, "GET /modalidades sem disciplinaId", resp, r, 400, "CORPO_INVALIDO"); campos["disciplinaId"] == "" {
		t.Errorf("campos: %v", campos)
	}

	// 9.1: PUT /modalidades (pesos em texto ou número JSON), com a resposta do GET.
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{"periodos": []any{
		map[string]any{"periodoId": a.per[0], "modalidade": "notas"},
		map[string]any{"periodoId": a.per[1], "modalidade": "notas"},
		map[string]any{"periodoId": a.per[2], "modalidade": "mista", "pesos": map[string]any{"objetivos": "0.3", "notas": 0.7}},
	}}, true)
	if resp.StatusCode != 200 {
		t.Fatalf("PUT /modalidades: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "PUT /modalidades", r, "disciplina", "padrao", "periodos", "permitidas")
	mista := itemDe(t, listaDe(t, r, "periodos"), 2)
	exigirChaves(t, "pesos da mista", objeto(t, mista, "pesos"), "notas", "objetivos")
	if p := objeto(t, mista, "pesos"); mista["modalidade"] != "mista" || mista["origem"] != "definida" || p["objetivos"] != "0.3" || p["notas"] != "0.7" {
		t.Errorf("mista definida: %v", mista)
	}
	// Erros do 9.1.
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{"periodos": []any{
		map[string]any{"periodoId": a.per[3], "modalidade": "mista", "pesos": map[string]any{"objetivos": "0.3", "notas": "0.8"}}}}, true)
	if campos := exigirErro(t, "pesos que não somam 1", resp, r, 400, "DADOS_INVALIDOS"); campos["periodos.0.pesos"] == "" {
		t.Errorf("campos: %v", campos)
	}
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+uuid.NewString()+"/modalidades"), map[string]any{"periodos": []any{
		map[string]any{"periodoId": a.per[3], "modalidade": "notas"}}}, true)
	exigirErro(t, "disciplina fora da turma", resp, r, 404, "DISCIPLINA_NAO_ENCONTRADA")
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{"periodos": []any{
		map[string]any{"periodoId": uuid.New(), "modalidade": "notas"}}}, true)
	exigirErro(t, "período de outro ano", resp, r, 404, "PERIODO_NAO_ENCONTRADO")
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{"periodos": []any{}, "extra": 1}, true)
	exigirErro(t, "campo desconhecido", resp, r, 400, "CORPO_INVALIDO")

	// 9.3: POST /instrumentos → 201 com o instrumento.
	campoInstrumento := []string{"ativo", "data", "descricao", "id", "peso", "politicaAusencia", "referencia", "tipo", "valorMaximo"}
	resp, r = laura.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "prova",
		"referencia": "P1", "descricao": "Frações e decimais", "peso": 2, "valorMaximo": "10", "data": "2026-03-10", "politicaAusencia": "fora"}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("POST /instrumentos: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "POST /instrumentos", r, campoInstrumento...)
	if r["peso"] != "2" || r["valorMaximo"] != "10" || r["data"] != "2026-03-10" || r["ativo"] != true {
		t.Errorf("instrumento criado (peso e máximo em texto decimal): %v", r)
	}
	p1 := r["id"].(string)
	p2 := a.instrumento(t, laura, 0, "P2", "1", "10", "2026-03-20")
	// Erros do 9.3.
	resp, r = laura.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "prova",
		"referencia": "P3", "descricao": "x", "peso": "1", "valorMaximo": "10", "data": "2026-12-01", "politicaAusencia": "fora"}, true)
	exigirErro(t, "data fora do período", resp, r, 422, "DATA_FORA_DO_PERIODO")
	resp, r = laura.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0], "tipo": "prova",
		"referencia": "P3", "descricao": "x", "peso": "", "valorMaximo": "10", "data": "2026-03-10", "politicaAusencia": "fora"}, true)
	if campos := exigirErro(t, "peso vazio", resp, r, 400, "DADOS_INVALIDOS"); campos["peso"] == "" {
		t.Errorf("campos: %v", campos)
	}
	resp, r = laura.fazer("POST", a.rota("/instrumentos"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[3], "tipo": "prova",
		"referencia": "P3", "descricao": "x", "peso": "1", "valorMaximo": "10", "data": "2026-10-10", "politicaAusencia": "fora"}, true)
	exigirErro(t, "período por objetivos", resp, r, 422, "MODALIDADE_INCOMPATIVEL")

	// 9.4: PUT /notas: valor, ausência e dispensa; a resposta traz as médias dos afetados.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0,
		map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "7.5"},
		map[string]any{"instrumentoId": p1, "alunoId": elisa, "ausente": true},
		map[string]any{"instrumentoId": p1, "alunoId": fabio, "dispensado": true},
		map[string]any{"instrumentoId": p2, "alunoId": davi, "valor": 8},
	), true)
	if resp.StatusCode != 200 {
		t.Fatalf("PUT /notas: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "PUT /notas", r, "mediaPorInstrumento", "mediasPorAluno")
	campoMedia := []string{"alunoId", "ausencias", "composicaoReduzida", "conceito", "dispensas", "faixaUsada", "instrumentosAplicados",
		"instrumentosAvaliados", "instrumentosPendentes", "memoria", "nota", "parcelaNotas", "parcelaObjetivos", "percentual", "recuperacao"}
	m0 := itemDe(t, listaDe(t, r, "mediasPorAluno"), 0)
	exigirChaves(t, "mediasPorAluno[0]", m0, campoMedia...)
	exigirChaves(t, "memoria[0]", itemDe(t, listaDe(t, m0, "memoria"), 0), "entra", "instrumentoId", "melhor", "papel", "percentual", "peso", "situacao")
	exigirChaves(t, "parcelaNotas", objeto(t, m0, "parcelaNotas"), "nota", "percentual")
	if m0["parcelaObjetivos"] != nil {
		t.Errorf("parcelaObjetivos só existe na mista: %v", m0["parcelaObjetivos"])
	}
	exigirChaves(t, "mediaPorInstrumento[0]", itemDe(t, listaDe(t, r, "mediaPorInstrumento"), 0), "ausentes", "aplicado", "dispensados",
		"instrumentoId", "lancados", "media", "pendentes")
	if m0["alunoId"] != davi || m0["nota"] != "7.7" || m0["percentual"] != "76.7" || m0["instrumentosAplicados"] != float64(2) || m0["instrumentosAvaliados"] != float64(2) {
		t.Errorf("a média do Davi vem do servidor como texto (7,5 e 8 com pesos 2 e 1 = 76,7%%): %v", m0)
	}

	// 9.4: GET /notas.
	resp, r = laura.fazer("GET", a.rota("/notas"+a.consulta(a.mat, a.per[0])), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /notas: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "GET /notas", r, "alunos", "composicao", "disciplina", "fechamento", "instrumentos", "lancamentos", "mediaPorInstrumento",
		"mediasPorAluno", "perfil", "periodo")
	exigirChaves(t, "composicao", objeto(t, r, "composicao"), "modalidade", "pesos")
	exigirChaves(t, "periodo", objeto(t, r, "periodo"), "id", "numero")
	perfil := objeto(t, r, "perfil")
	for _, k := range []string{"conversao", "escala", "versao", "notaAprovacao", "expressao"} {
		if _, ok := perfil[k]; !ok {
			t.Errorf("perfil sem %s: %v", k, chaves(perfil))
		}
	}
	if perfil["conversao"] != "proporcional" {
		t.Errorf("forma da conversão: %v", perfil["conversao"])
	}
	exigirChaves(t, "instrumentos[0]", itemDe(t, listaDe(t, r, "instrumentos"), 0), "data", "descricao", "id", "peso", "politicaAusencia", "referencia", "tipo", "valorMaximo", "ativo")
	exigirChaves(t, "alunos[0]", itemDe(t, listaDe(t, r, "alunos"), 0), "ativo", "id", "nome", "numero")
	if r["fechamento"] != nil {
		t.Errorf("período aberto sem fechamento: %v", r["fechamento"])
	}
	// Lançamentos: valor em texto; ausente e dispensado com valor null e o booleano verdadeiro (resolução 5).
	porAluno := map[string]map[string]any{}
	for _, l := range listaDe(t, r, "lancamentos") {
		lm := l.(map[string]any)
		exigirChaves(t, "lancamentos[]", lm, "alunoId", "ausente", "dispensado", "instrumentoId", "valor")
		if lm["instrumentoId"] == p1 {
			porAluno[lm["alunoId"].(string)] = lm
		}
	}
	if l := porAluno[davi]; l["valor"] != "7.5" || l["ausente"] != false || l["dispensado"] != false {
		t.Errorf("nota do Davi: %v", l)
	}
	if l := porAluno[elisa]; l["valor"] != nil || l["ausente"] != true || l["dispensado"] != false {
		t.Errorf("ausente: valor null e ausente true: %v", l)
	}
	if l := porAluno[fabio]; l["valor"] != nil || l["ausente"] != false || l["dispensado"] != true {
		t.Errorf("dispensado: valor null e dispensado true: %v", l)
	}
	// Período por objetivos: 422 MODALIDADE_INCOMPATIVEL na grade de notas e, ao contrário, no PUT /avaliacoes do período por notas.
	resp, r = laura.fazer("GET", a.rota("/notas"+a.consulta(a.mat, a.per[3])), nil, false)
	exigirErro(t, "GET /notas por objetivos", resp, r, 422, "MODALIDADE_INCOMPATIVEL")
	resp, r = laura.fazer("PUT", "/api/v1/avaliacoes", map[string]any{"turmaId": a.turma, "disciplinaId": a.mat, "periodoId": a.per[0],
		"alteracoes": []any{map[string]any{"objetivoTurmaId": uuid.New(), "alunoId": davi, "estado": "A"}}}, true)
	exigirErro(t, "PUT /avaliacoes por notas", resp, r, 422, "MODALIDADE_INCOMPATIVEL")

	// 9.4: limpar a célula (valor null com os dois booleanos falsos) volta a pendente.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": nil}), true)
	if resp.StatusCode != 200 {
		t.Fatalf("limpar: %d %v", resp.StatusCode, r)
	}
	if n := a.contar(t, `SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1 AND aluno_id = $2`, p1, fabio); n != 0 {
		t.Errorf("limpar apaga a linha: %d", n)
	}
	// Erros do 9.4, cada um sem gravar nada (CT-35).
	antes := a.contar(t, `SELECT count(*) FROM nota_lancada`)
	casos := []struct {
		nome   string
		corpo  map[string]any
		status int
		codigo string
		campo  string
	}{
		{"nota acima do máximo", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "5"}, map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "10.5"}), 422, "NOTA_ACIMA_DO_MAXIMO", "alteracoes.1.valor"},
		{"valor vazio", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": ""}), 400, "DADOS_INVALIDOS", "alteracoes.0.valor"},
		{"valor negativo", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "-1"}), 400, "DADOS_INVALIDOS", "alteracoes.0.valor"},
		{"três casas decimais", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "7.255"}), 400, "DADOS_INVALIDOS", "alteracoes.0.valor"},
		{"duas situações no item", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "5", "ausente": true}), 400, "DADOS_INVALIDOS", ""},
		{"par repetido", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "5"}, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "6"}), 400, "DADOS_INVALIDOS", ""},
		{"lista vazia", a.lote(0), 400, "DADOS_INVALIDOS", ""},
		{"aluno de outra turma (CT-34)", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": a.alunoB.ID, "valor": "5"}), 422, "ALUNO_FORA_DA_TURMA", "alteracoes.0.alunoId"},
		{"instrumento de outro período", a.lote(1, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "5"}), 422, "INSTRUMENTO_FORA_DO_CONTEXTO", ""},
	}
	for _, c := range casos {
		resp, r := laura.fazer("PUT", "/api/v1/notas", c.corpo, true)
		campos := exigirErro(t, c.nome, resp, r, c.status, c.codigo)
		if c.campo != "" && campos[c.campo] == nil {
			t.Errorf("%s: campos %v, esperava %s", c.nome, campos, c.campo)
		}
	}
	if depois := a.contar(t, `SELECT count(*) FROM nota_lancada`); depois != antes {
		t.Errorf("CT-35 os lotes recusados não gravam: %d -> %d", antes, depois)
	}
	// A mensagem do máximo traz o limite.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "valor": "10.5"}), true)
	e, _ := r["erro"].(map[string]any)
	campoMax, _ := e["campos"].(map[string]any)["alteracoes.0.valor"].(string)
	if resp.StatusCode != 422 || !strings.Contains(campoMax, "10,0") {
		t.Errorf("o campo de NOTA_ACIMA_DO_MAXIMO traz o limite (\"O máximo deste instrumento é 10,0\"): %v", r)
	}

	// 9.3: GET /instrumentos, com o perfil (escala) e o fechamento (resolução 2).
	resp, r = laura.fazer("GET", a.rota("/instrumentos"+a.consulta(a.mat, a.per[0])), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /instrumentos: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "GET /instrumentos", r, "fechado", "fechamento", "instrumentos", "modalidade", "perfil")
	exigirChaves(t, "perfil.escala", objeto(t, objeto(t, r, "perfil"), "escala"), "casasDecimais", "maxima", "minima")
	if e := objeto(t, objeto(t, r, "perfil"), "escala"); e["maxima"] != float64(10) && e["maxima"] != "10" {
		t.Errorf("máximo da escala: %v", e["maxima"])
	}
	if r["fechado"] != false || r["fechamento"] != nil || r["modalidade"] != "notas" {
		t.Errorf("período aberto: %v %v %v", r["fechado"], r["fechamento"], r["modalidade"])
	}
	i0 := itemDe(t, listaDe(t, r, "instrumentos"), 0)
	exigirChaves(t, "instrumentos[0]", i0, append([]string{"aplicado", "totais"}, campoInstrumento...)...)
	exigirChaves(t, "totais", objeto(t, i0, "totais"), "ausentes", "dispensados", "lancados", "pendentes")

	// 9.3: PATCH /instrumentos/{id}: o instrumento e mediasAfetadas no mesmo objeto.
	resp, r = laura.fazer("PATCH", "/api/v1/instrumentos/"+p2, map[string]any{"peso": "3"}, true)
	if resp.StatusCode != 200 {
		t.Fatalf("PATCH: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "PATCH /instrumentos", r, append([]string{"mediasAfetadas"}, campoInstrumento...)...)
	if r["mediasAfetadas"] != true || r["peso"] != "3" {
		t.Errorf("PATCH do peso: %v", r)
	}
	resp, r = laura.fazer("PATCH", "/api/v1/instrumentos/"+p2, map[string]any{"descricao": "Nova"}, true)
	if r["mediasAfetadas"] != false {
		t.Errorf("descrição não afeta médias: %v", r)
	}
	resp, r = laura.fazer("PATCH", "/api/v1/instrumentos/"+p1, map[string]any{"tipo": "trabalho"}, true)
	exigirErro(t, "troca de tipo com nota", resp, r, 422, "TIPO_COM_NOTAS")
	resp, r = laura.fazer("PATCH", "/api/v1/instrumentos/"+p1, map[string]any{"valorMaximo": "5"}, true)
	campos := exigirErro(t, "máximo abaixo de uma nota", resp, r, 422, "NOTA_ACIMA_DO_MAXIMO")
	if campos["alunos."+davi] == nil {
		t.Errorf("campos do máximo reduzido: %v", campos)
	}
	resp, r = coord.fazer("PATCH", "/api/v1/instrumentos/"+p1, map[string]any{"peso": "2"}, true)
	exigirErro(t, "coordenação edita", resp, r, 403, "SEM_PERMISSAO")
	resp, r = laura.fazer("PATCH", "/api/v1/instrumentos/não-é-uuid", map[string]any{"peso": "2"}, true)
	exigirErro(t, "id malformado", resp, r, 404, "NAO_ENCONTRADO")

	// 9.3: POST /instrumentos/copiar → 201 { instrumentos }, na ordem da origem.
	resp, r = laura.fazer("POST", a.rota("/instrumentos/copiar"), map[string]any{
		"origem":  map[string]any{"turmaId": a.turma, "disciplinaId": a.mat, "periodoId": a.per[0]},
		"destino": map[string]any{"disciplinaId": a.mat, "periodoId": a.per[1]}}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("copiar: %d %v", resp.StatusCode, r)
	}
	exigirChaves(t, "POST /instrumentos/copiar", r, "instrumentos")
	copiados := listaDe(t, r, "instrumentos")
	if len(copiados) != 2 {
		t.Fatalf("copiou %d instrumentos", len(copiados))
	}
	exigirChaves(t, "instrumentos copiados[0]", itemDe(t, copiados, 0), campoInstrumento...)
	if itemDe(t, copiados, 0)["referencia"] != "P1" || itemDe(t, copiados, 1)["referencia"] != "P2" {
		t.Errorf("ordem da origem: %v", copiados)
	}

	// 9.1: com lançamento no período, a modalidade não muda (e a mista não ganha nota nova por objetivos).
	resp, r = coord.fazer("PUT", a.rota("/disciplinas/"+a.mat.String()+"/modalidades"), map[string]any{"periodos": []any{
		map[string]any{"periodoId": a.per[0], "modalidade": "objetivos"}}}, true)
	campos = exigirErro(t, "modalidade com lançamento", resp, r, 422, "MODALIDADE_COM_LANCAMENTO")
	if campos["periodos.0.modalidade"] == nil {
		t.Errorf("campos: %v", campos)
	}

	// 9.5: fechamento por notas. GET traz modalidade, pendenciasNotas, instrumentosSemNota e totais.notasPendentes.
	resp, r = laura.fazer("GET", a.rota("/fechamento"+a.consulta(a.mat, a.per[0])), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /fechamento: %d %v", resp.StatusCode, r)
	}
	for _, k := range []string{"modalidade", "pendenciasNotas", "instrumentosSemNota", "pendenciasNAV", "totais"} {
		if _, ok := r[k]; !ok {
			t.Errorf("GET /fechamento sem %s: %v", k, chaves(r))
		}
	}
	if r["modalidade"] != "notas" || objeto(t, r, "totais")["notasPendentes"] != float64(3) {
		t.Errorf("pendências: Fábio na P1, Elisa e Fábio na P2: %v", r)
	}
	pend := itemDe(t, listaDe(t, r, "pendenciasNotas"), 0)
	exigirChaves(t, "pendenciasNotas[0]", pend, "alunos", "descricao", "instrumentoId", "politicaAusencia", "referencia")
	resp, r = laura.fazer("POST", a.rota("/fechamento"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0]}, true)
	exigirErro(t, "fechar com nota pendente", resp, r, 422, "NOTA_PENDENTE")
	// Resolve a pendência (dispensa) e fecha: notasFechadas[] traz modalidade, percentual e instrumentosAvaliados.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": fabio, "dispensado": true},
		map[string]any{"instrumentoId": p2, "alunoId": elisa, "dispensado": true}, map[string]any{"instrumentoId": p2, "alunoId": fabio, "dispensado": true}), true)
	if resp.StatusCode != 200 {
		t.Fatalf("dispensa: %d %v", resp.StatusCode, r)
	}
	resp, r = laura.fazer("POST", a.rota("/fechamento"), map[string]any{"disciplinaId": a.mat, "periodoId": a.per[0]}, true)
	if resp.StatusCode != 201 {
		t.Fatalf("fechar: %d %v", resp.StatusCode, r)
	}
	nf := itemDe(t, listaDe(t, r, "notasFechadas"), 0)
	for _, k := range []string{"modalidade", "percentual", "instrumentosAvaliados"} {
		if _, ok := nf[k]; !ok {
			t.Errorf("notasFechadas[] sem %s: %v", k, chaves(nf))
		}
	}
	// Fechado: PERIODO_FECHADO nas escritas, e a lista de instrumentos traz o fechamento.
	resp, r = laura.fazer("PUT", "/api/v1/notas", a.lote(0, map[string]any{"instrumentoId": p1, "alunoId": davi, "valor": "9"}), true)
	exigirErro(t, "lançar em período fechado", resp, r, 422, "PERIODO_FECHADO")
	resp, r = laura.fazer("GET", a.rota("/instrumentos"+a.consulta(a.mat, a.per[0])), nil, false)
	if f := objeto(t, r, "fechamento"); r["fechado"] != true || f["fechadoEm"] == nil {
		t.Errorf("fechado com a data: %v", r)
	}

	// 9.6: as leituras do quadro, do boletim e da grade de avaliações.
	resp, r = laura.fazer("GET", a.rota("/medias"), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /medias: %d %v", resp.StatusCode, r)
	}
	var celula map[string]any
	for _, al := range listaDe(t, r, "alunos") {
		if al.(map[string]any)["id"] != davi {
			continue
		}
		for _, d := range listaDe(t, al.(map[string]any), "disciplinas") {
			if d.(map[string]any)["id"] == a.mat.String() {
				celula = d.(map[string]any)
			}
		}
	}
	for _, k := range []string{"modalidades", "composicaoReduzida", "cobertura"} {
		if _, ok := celula[k]; !ok {
			t.Errorf("GET /medias sem %s: %v", k, chaves(celula))
		}
	}
	cob := itemDe(t, listaDe(t, celula, "cobertura"), 0)
	exigirChaves(t, "cobertura[0]", cob, "instrumentos", "objetivos")
	if cob["objetivos"] != nil {
		t.Errorf("no período por notas a cobertura de objetivos é null: %v", cob)
	}
	exigirChaves(t, "cobertura[0].instrumentos", objeto(t, cob, "instrumentos"), "aplicados", "avaliados")
	if mods := listaDe(t, celula, "modalidades"); mods[0] != "notas" || mods[3] != "objetivos" {
		t.Errorf("modalidades do quadro: %v", mods)
	}

	resp, r = laura.fazer("GET", a.rota("/alunos/"+davi+"/boletim"), nil, false)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /boletim: %d %v", resp.StatusCode, r)
	}
	var disc map[string]any
	for _, d := range listaDe(t, r, "disciplinas") {
		if d.(map[string]any)["id"] == a.mat.String() {
			disc = d.(map[string]any)
		}
	}
	if mods := listaDe(t, disc, "modalidades"); mods[0] != "notas" || mods[1] != "notas" || mods[3] != "objetivos" {
		t.Errorf("modalidades do boletim: %v", mods)
	}
	mem := listaDe(t, disc, "memoriaNotas")
	if mem[0] == nil || mem[3] != nil {
		t.Fatalf("memoriaNotas alinhada a notas[]: %v", mem)
	}
	exigirChaves(t, "memoriaNotas[0]", itemDe(t, mem, 0), "composicaoReduzida", "instrumentos", "instrumentosAplicados", "instrumentosAvaliados",
		"modalidade", "parcelaObjetivos", "notaDoPeriodo", "percentualNotas", "periodoNumero", "pesos")
	exigirChaves(t, "memoriaNotas[0].instrumentos[0]", itemDe(t, listaDe(t, itemDe(t, mem, 0), "instrumentos"), 0), "data", "descricao", "entra", "melhor", "papel",
		"percentual", "peso", "politicaAusencia", "referencia", "situacao", "tipo", "valor", "valorMaximo")

	resp, r = laura.fazer("GET", a.rota("/avaliacoes"+a.consulta(a.mat, a.per[0])), nil, false)
	if resp.StatusCode != 200 || r["modalidade"] != "notas" {
		t.Errorf("GET /avaliacoes traz a modalidade: %d %v", resp.StatusCode, r["modalidade"])
	}
}
