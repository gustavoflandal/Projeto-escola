package api

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

// TestAlertasJSONComAluno (D-79 C): o item frequencia_em_risco leva aluno {id, numero, nome} e frequencia como texto
// decimal; os outros tipos levam esses campos null; o topo leva frequenciaEmRiscoForaDaLista (inteiro, 0 sem corte).
func TestAlertasJSONComAluno(t *testing.T) {
	id := analise.AlunoAlerta{Numero: 3, Nome: "Carla"}
	freq := decimal.RequireFromString("59.5")
	m := descodificar(t, alertasParaJSON(analise.ResultadoAlertas{
		Alertas: []analise.Alerta{
			{Tipo: "conteudo_nao_aplicado", Severidade: "alta", Descricao: "x", LinkAcao: "/a"},
			{Tipo: "frequencia_em_risco", Severidade: "alta", Descricao: "Carla (nº 3): frequência acumulada de 59.5%", LinkAcao: "/b", Aluno: &id, Frequencia: &freq},
		},
		FrequenciaEmRiscoForaDaLista: 2,
	}))
	if m["frequenciaEmRiscoForaDaLista"] != float64(2) {
		t.Errorf("frequenciaEmRiscoForaDaLista = %v, esperava 2", m["frequenciaEmRiscoForaDaLista"])
	}
	itens := m["alertas"].([]any)
	outro, risco := itens[0].(map[string]any), itens[1].(map[string]any)
	if v, ok := outro["aluno"]; !ok || v != nil {
		t.Errorf("conteudo_nao_aplicado: aluno = %v (presente %v), esperava null", v, ok)
	}
	if v, ok := outro["frequencia"]; !ok || v != nil {
		t.Errorf("conteudo_nao_aplicado: frequencia = %v (presente %v), esperava null", v, ok)
	}
	a := risco["aluno"].(map[string]any)
	if a["nome"] != "Carla" || a["numero"] != float64(3) || a["id"] == nil {
		t.Errorf("aluno = %v", a)
	}
	if risco["frequencia"] != "59.5" {
		t.Errorf("frequencia = %v (%T), esperava o texto \"59.5\"", risco["frequencia"], risco["frequencia"])
	}

	// Sem alerta nenhum: a lista é [] e a contagem é 0 (nunca ausente).
	m = descodificar(t, alertasParaJSON(analise.ResultadoAlertas{}))
	if l, ok := m["alertas"].([]any); !ok || len(l) != 0 || m["frequenciaEmRiscoForaDaLista"] != float64(0) {
		t.Errorf("resposta vazia: %v", m)
	}
}

// TestAlertasPorHTTP (D-79 C, regra 5): o professor com vínculo recebe o nome do aluno e a contagem; quem não tem
// vínculo recebe 404.
func TestAlertasPorHTTP(t *testing.T) {
	ctx := context.Background()
	b := testebanco.Novo(t)
	hoje := time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)
	relogio := func() time.Time { return hoje }
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	esc := escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio)
	dia := diario.Novo(aplicacao.ArmazemDiario{Banco: b}, relogio)
	svc := Servicos{
		Auth:     autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, &correioNulo{}, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar:  esc,
		Usuarios: usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b}),
		Diario:   dia,
		Analise:  analise.Novo(aplicacao.ArmazemAnalise{Banco: b}),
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
	ok := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	admin := mk("admin@escola.br", dominio.PerfilAdministrador)
	prof := mk("prof@escola.br", dominio.PerfilProfessor)
	mk("estranho@escola.br", dominio.PerfilProfessor)
	d := func(m time.Month, n int) dominio.Data { return dominio.NovaData(2026, m, n) }
	ano, err := esc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	ok(err)
	turma, err := esc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &prof.UsuarioID})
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
	for _, dd := range []dominio.Data{d(3, 2), d(3, 3)} {
		_, err = dia.GravarChamada(ctx, prof, turma.ID, dd, 1, []diario.MarcacaoNova{
			{AlunoID: alunos[0].ID, Estado: "F"}, {AlunoID: alunos[1].ID, Estado: "P"}})
		ok(err)
	}
	url := "/api/v1/turmas/" + turma.ID.String() + "/alertas"

	t.Run("com vínculo: nome, número, frequência em texto e contagem", func(t *testing.T) {
		c := &cliente{t: t, srv: srv}
		c.entrar("prof@escola.br")
		resp, r := c.fazer("GET", url, nil, false)
		if resp.StatusCode != 200 {
			t.Fatalf("status %d: %v", resp.StatusCode, r)
		}
		if r["frequenciaEmRiscoForaDaLista"] != float64(0) {
			t.Errorf("frequenciaEmRiscoForaDaLista = %v, esperava 0", r["frequenciaEmRiscoForaDaLista"])
		}
		itens := r["alertas"].([]any)
		if len(itens) != 1 {
			t.Fatalf("alertas = %v, esperava 1", itens)
		}
		it := itens[0].(map[string]any)
		a := mapa(it["aluno"])
		if it["tipo"] != "frequencia_em_risco" || a["nome"] != "Ana" || a["numero"] != float64(1) || it["frequencia"] != "0.0" {
			t.Errorf("item = %v", it)
		}
		if it["descricao"] != "Ana (nº 1): frequência acumulada de 0.0%" {
			t.Errorf("descricao = %v", it["descricao"])
		}
	})

	t.Run("sem vínculo: 404", func(t *testing.T) {
		c := &cliente{t: t, srv: srv}
		c.entrar("estranho@escola.br")
		if resp, r := c.fazer("GET", url, nil, false); resp.StatusCode != 404 || codigoErro(r) != "TURMA_NAO_ENCONTRADA" {
			t.Errorf("sem vínculo: %d %v", resp.StatusCode, r)
		}
	})
}
