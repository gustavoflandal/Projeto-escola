package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

// boletimComAuditoriaQueFalha liga o serviço de boletim a um armazém cuja gravação de auditoria
// pode ser derrubada, para provar a falha fechada da exportação (contrato M7b, seção 15).
type boletimComAuditoriaQueFalha struct {
	aplicacao.ArmazemBoletim
	falha *atomic.Bool
}

func (a boletimComAuditoriaQueFalha) Dados() boletim.Dados {
	return dadosQueFalham{Dados: a.ArmazemBoletim.Dados(), falha: a.falha}
}

type dadosQueFalham struct {
	boletim.Dados
	falha *atomic.Bool
}

func (d dadosQueFalham) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	if d.falha.Load() {
		return errors.New("auditoria fora do ar (teste)")
	}
	return d.Dados.RegistrarAuditoria(ctx, reg)
}

// TestExportacaoFalhaFechada: se a auditoria da exportação do boletim falha, a resposta é 500 e
// o arquivo não é entregue (regra 12; caminho S).
func TestExportacaoFalhaFechada(t *testing.T) {
	b := testebanco.Novo(t)
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	var falha atomic.Bool
	svc := Servicos{
		Auth:    autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b}, &correioNulo{}, autenticacao.Config{URLPublica: "http://x"}, log),
		Escolar: escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, nil),
		Boletim: boletim.Novo(boletimComAuditoriaQueFalha{ArmazemBoletim: aplicacao.ArmazemBoletim{Banco: b}, falha: &falha}),
	}
	srv := httptest.NewServer(NovoRoteador(svc, Config{}, log))
	t.Cleanup(srv.Close)
	c := &cliente{t: t, srv: srv}

	hash, _ := autenticacao.GerarHashSenha(senha)
	adminID, err := b.Repos().CriarUsuario(context.Background(),
		dominio.Usuario{Nome: "Admin", Email: "admin@escola.br", Perfil: dominio.PerfilAdministrador, Ativo: true}, hash)
	if err != nil {
		t.Fatal(err)
	}
	admin := dominio.Ator{UsuarioID: adminID, Perfil: dominio.PerfilAdministrador}
	ctx := context.Background()
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := svc.Escolar.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)}, {Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)}, {Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)}}})
	if err != nil {
		t.Fatal(err)
	}
	regenteID, err := b.Repos().CriarUsuario(ctx,
		dominio.Usuario{Nome: "Regente", Email: "regente@escola.br", Perfil: dominio.PerfilProfessor, Ativo: true}, hash)
	if err != nil {
		t.Fatal(err)
	}
	turma, err := svc.Escolar.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &regenteID})
	if err != nil {
		t.Fatal(err)
	}
	nome, nasc := "Ana", dominio.NovaData(2016, 1, 1)
	aluno, err := svc.Escolar.CriarAluno(ctx, admin, turma.ID, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
	if err != nil {
		t.Fatal(err)
	}
	c.entrar("admin@escola.br")
	caminho := "/api/v1/turmas/" + turma.ID.String() + "/alunos/" + aluno.ID.String() + "/boletim.html"
	exportacoes := func() int {
		var n int
		if err := b.Pool.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE entidade = 'boletim' AND acao = 'exportacao' AND $1::uuid = ANY(alunos_ids)`, aluno.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	pedir := func() (*http.Response, string) {
		req, _ := http.NewRequest("GET", c.srv.URL+caminho, nil)
		req.AddCookie(c.cookie)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		corpo, _ := io.ReadAll(resp.Body)
		return resp, string(corpo)
	}

	t.Run("com a auditoria funcionando, entrega o arquivo e registra a exportação", func(t *testing.T) {
		resp, corpo := pedir()
		if resp.StatusCode != 200 || resp.Header.Get("Content-Disposition") == "" || len(corpo) == 0 {
			t.Fatalf("status %d, cabeçalho %q, %d bytes", resp.StatusCode, resp.Header.Get("Content-Disposition"), len(corpo))
		}
		if n := exportacoes(); n != 1 {
			t.Errorf("registros de exportação = %d", n)
		}
	})
	t.Run("CT-AUD falha na auditoria: 500 e nenhum byte do arquivo", func(t *testing.T) {
		falha.Store(true)
		defer falha.Store(false)
		antes := exportacoes()
		resp, corpo := pedir()
		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("status = %d, esperava 500", resp.StatusCode)
		}
		if resp.Header.Get("Content-Disposition") != "" || resp.Header.Get("Content-Type") == "text/html; charset=utf-8" {
			t.Errorf("o arquivo não pode ser entregue: %v", resp.Header)
		}
		if strings.Contains(corpo, "Ana") || strings.Contains(corpo, "<html") {
			t.Errorf("o corpo vazou dados do boletim: %q", corpo)
		}
		if n := exportacoes(); n != antes {
			t.Errorf("registros de exportação mudaram de %d para %d", antes, n)
		}
	})
}
