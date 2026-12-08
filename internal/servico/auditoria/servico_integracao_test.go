package auditoria_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/testebanco"
)

// ambienteSvc é o Servico de auditoria sobre o banco real, no próprio pacote (RNF-13).
type ambienteSvc struct {
	banco  *repositorio.Banco
	svc    *auditoria.Servico
	motor  *auditoria.Motor
	sel    *auditoria.Selador
	pol    *auditoria.Politica
	agora  atomic.Int64
	admin  dominio.Ator
	coord  dominio.Ator
	prof   dominio.Ator
	instr  dominio.Ator
	adminN string
}

func (a *ambienteSvc) relogio() time.Time { return time.Now().Add(time.Duration(a.agora.Load())) }

func novoSvc(t *testing.T) *ambienteSvc {
	t.Helper()
	banco := testebanco.Novo(t)
	ctx := context.Background()
	repos := banco.Repos()
	cat := auditoria.CatalogoPadrao()
	a := &ambienteSvc{banco: banco, pol: auditoria.NovaPolitica(cat)}
	var err error
	if a.sel, err = auditoria.NovoSelador(segredo, repos, nil); err != nil {
		t.Fatal(err)
	}
	a.motor, err = auditoria.NovoMotor(segredo, cat, a.pol, repos, nil, auditoria.ConfigFila{Intervalo: 30 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		fim, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = a.motor.Encerrar(fim)
	})
	a.svc, err = auditoria.NovoServico(aplicacao.ArmazemAuditoria{Banco: banco}, a.motor, a.pol, cat, segredo, a.relogio)
	if err != nil {
		t.Fatal(err)
	}
	novo := func(nome string, p dominio.Perfil) dominio.Ator {
		id, err := repos.CriarUsuario(ctx, dominio.Usuario{Nome: nome, Email: strings.ToLower(nome) + "@escola.br", Perfil: p, Ativo: true}, "hash")
		if err != nil {
			t.Fatal(err)
		}
		return dominio.Ator{UsuarioID: id, Perfil: p, IP: "10.0.0.9", Navegador: "Mozilla/5.0 (X11; Linux x86_64) Firefox/132.0"}
	}
	a.admin, a.coord = novo("Admin", dominio.PerfilAdministrador), novo("Coord", dominio.PerfilCoordenacao)
	a.prof, a.instr = novo("Prof", dominio.PerfilProfessor), novo("Instr", dominio.PerfilInstrutor)
	return a
}

func (a *ambienteSvc) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.banco.Pool.QueryRow(context.Background(), `SELECT count(*) FROM auditoria WHERE `+sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// semear grava registros de alteração variados (caminho T simulado) e os sela.
func (a *ambienteSvc) semear(t *testing.T, aluno uuid.UUID, dispositivo uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	for i, tela := range []string{"chamada.dia", "alunos", "alunos", "objetivos"} {
		ent := map[string]string{"chamada.dia": "chamada", "alunos": "aluno", "objetivos": "objetivo_turma"}[tela]
		id := uuid.New()
		reg := a.admin.NovoRegistro(ent, id, dominio.AcaoAlteracao, map[string]any{"i": i}, map[string]any{"i": i + 1}, aluno)
		reg.Tela = tela
		reg.Dispositivo = &dispositivo
		p, ok, err := a.motor.PrepararComErro(reg)
		if err != nil || !ok {
			t.Fatalf("preparar: %v %v", ok, err)
		}
		if err := a.banco.Repos().RegistrarAuditoria(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.sel.Passada(ctx); err != nil {
		t.Fatal(err)
	}
}

func codigoDe(err error) string {
	var e *dominio.Erro
	if errors.As(err, &e) {
		return e.Codigo
	}
	return ""
}

func dataDe(s string) *dominio.Data {
	d, err := dominio.LerData(s)
	if err != nil {
		panic(err)
	}
	return &d
}

func TestServicoConsulta(t *testing.T) {
	a := novoSvc(t)
	ctx := context.Background()
	aluno, disp := uuid.New(), uuid.New()
	a.semear(t, aluno, disp)

	t.Run("CT-M7b listar devolve o que foi gravado, com os padrões de período e página", func(t *testing.T) {
		p, err := a.svc.Listar(ctx, a.admin, auditoria.Filtro{})
		if err != nil {
			t.Fatal(err)
		}
		if p.Pagina != 1 || p.TamanhoPagina != 25 || p.Total < 4 {
			t.Fatalf("página: %+v", p)
		}
		var viuAlunos bool
		for _, it := range p.Itens {
			if it.Tela.Rotulo == "" || it.Acao == "" || it.Selagem.Cadeia == "" {
				t.Errorf("item incompleto: %+v", it)
			}
			if it.Acao == "alteracao" && it.Tela.Codigo == "alunos" && it.QuantidadeAlunos == 1 && it.NavegadorResumo == "Firefox 132 · Linux" {
				viuAlunos = true
			}
		}
		if !viuAlunos {
			t.Error("faltou o registro de alteração de alunos, com o resumo do navegador")
		}
	})
	t.Run("CT-M7b filtros por tela, ação, entidade, aluno, dispositivo, usuário e página", func(t *testing.T) {
		casos := []struct {
			nome string
			f    auditoria.Filtro
			quer int
		}{
			{"tela", auditoria.Filtro{Tela: "alunos", Acao: "alteracao"}, 2},
			{"entidade", auditoria.Filtro{Entidade: "objetivo_turma"}, 1},
			{"aluno", auditoria.Filtro{AlunoID: &aluno, Acao: "alteracao"}, 4},
			{"aluno desconhecido", auditoria.Filtro{AlunoID: ptr(uuid.New())}, 0},
			{"dispositivo", auditoria.Filtro{Dispositivo: &disp, Acao: "alteracao"}, 4},
			{"usuário", auditoria.Filtro{UsuarioID: &a.admin.UsuarioID, Acao: "alteracao"}, 4},
			{"tela do sistema", auditoria.Filtro{Tela: "sistema"}, -1},
			{"tela legada", auditoria.Filtro{Tela: "legado"}, 0},
		}
		for _, c := range casos {
			p, err := a.svc.Listar(ctx, a.admin, c.f)
			if err != nil {
				t.Fatalf("%s: %v", c.nome, err)
			}
			if c.quer >= 0 && p.Total != c.quer {
				t.Errorf("%s: total %d, esperava %d", c.nome, p.Total, c.quer)
			}
		}
		p, err := a.svc.Listar(ctx, a.admin, auditoria.Filtro{Acao: "alteracao", Pagina: 2, TamanhoPagina: 3})
		if err != nil || len(p.Itens) != 1 || p.Total != 4 || p.Pagina != 2 {
			t.Errorf("paginação: %+v %v", p, err)
		}
	})
	t.Run("CT-M7b filtros inválidos", func(t *testing.T) {
		hoje := dominio.DataDe(a.relogio())
		casos := map[string]auditoria.Filtro{
			"INTERVALO_INVALIDO": {De: dataDe("2026-05-10"), Ate: dataDe("2026-05-01")},
			"FILTRO_INVALIDO":    {Tela: "nao.existe"},
		}
		for codigo, f := range casos {
			if _, err := a.svc.Listar(ctx, a.admin, f); codigoDe(err) != codigo {
				t.Errorf("%s: %v", codigo, err)
			}
		}
		longo := auditoria.Filtro{De: &dominio.Data{Time: hoje.AddDate(-2, 0, 0)}}
		if _, err := a.svc.Listar(ctx, a.admin, longo); codigoDe(err) != "INTERVALO_INVALIDO" {
			t.Errorf("mais de 366 dias: %v", err)
		}
		for _, f := range []auditoria.Filtro{{Acao: "voar"}, {Entidade: "Aluno"}, {Pagina: -1}, {TamanhoPagina: 101}, {TamanhoPagina: -3}} {
			if _, err := a.svc.Listar(ctx, a.admin, f); codigoDe(err) != "FILTRO_INVALIDO" {
				t.Errorf("%+v: %v", f, err)
			}
		}
	})
	t.Run("CT-M7b o acesso à consulta fica gravado na cadeia permanente, só com ids", func(t *testing.T) {
		if _, err := a.svc.Listar(ctx, a.coord, auditoria.Filtro{AlunoID: &aluno, Tela: "alunos"}); err != nil {
			t.Fatal(err)
		}
		if a.contar(t, `tela = 'auditoria.consulta' AND acao = 'acesso' AND cadeia = 'permanente' AND usuario_id = $1
			AND valor_novo -> 'filtros' ->> 'alunoId' = $2 AND valor_novo -> 'filtros' ->> 'tela' = 'alunos'`, a.coord.UsuarioID, aluno.String()) != 1 {
			t.Error("o acesso da coordenação não foi registrado com o filtro")
		}
	})
	t.Run("CT-M7b detalhe com selagem, alunos sem cadastro e 404", func(t *testing.T) {
		p, _ := a.svc.Listar(ctx, a.admin, auditoria.Filtro{Tela: "alunos", Acao: "alteracao"})
		det, err := a.svc.Detalhar(ctx, a.coord, p.Itens[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(det.Alunos) != 1 || det.Alunos[0].ID != aluno || det.Alunos[0].Nome != nil {
			t.Errorf("alunos: %+v", det.Alunos)
		}
		if !det.Selagem.Selado || det.Selagem.Chave == nil || det.Selagem.SeladaEm == nil || len(det.ValorNovo) == 0 || det.Navegador == "" {
			t.Errorf("detalhe incompleto: %+v", det)
		}
		if _, err := a.svc.Detalhar(ctx, a.admin, uuid.New()); codigoDe(err) != "NAO_ENCONTRADO" {
			t.Errorf("inexistente: %v", err)
		}
		for _, ator := range []dominio.Ator{a.prof, a.instr} {
			if _, err := a.svc.Detalhar(ctx, ator, p.Itens[0].ID); codigoDe(err) != "NAO_ENCONTRADO" {
				t.Errorf("%s: %v", ator.Perfil, err)
			}
			if _, err := a.svc.Listar(ctx, ator, auditoria.Filtro{}); codigoDe(err) != "NAO_ENCONTRADO" {
				t.Errorf("%s listar: %v", ator.Perfil, err)
			}
		}
	})
}

func TestServicoExportacao(t *testing.T) {
	a := novoSvc(t)
	ctx := context.Background()
	a.semear(t, uuid.New(), uuid.New())
	// Um navegador malicioso não pode virar fórmula na planilha.
	reg := a.admin.NovoRegistro("aluno", uuid.New(), dominio.AcaoAlteracao, nil, map[string]any{"x": 1})
	reg.Tela, reg.Navegador = "alunos", "=HYPERLINK(\"http://x\")"
	p, _, err := a.motor.PrepararComErro(reg)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.banco.Repos().RegistrarAuditoria(ctx, p); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	var nome string
	err = a.svc.Exportar(ctx, a.coord, auditoria.Filtro{Acao: "alteracao"}, func(n string) (io.Writer, error) {
		nome = n
		return &buf, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	saida := buf.String()
	if !strings.HasPrefix(nome, "auditoria-") || !strings.HasSuffix(nome, ".csv") || !strings.HasPrefix(saida, "\xEF\xBB\xBF") {
		t.Errorf("nome %q, BOM %v", nome, strings.HasPrefix(saida, "\xEF\xBB\xBF"))
	}
	if !strings.Contains(saida, "CONFIDENCIAL — contém referências a alunos menores (LGPD). Gerado por Coord em ") {
		t.Errorf("sem a marca: %s", saida)
	}
	if !strings.Contains(saida, "'=HYPERLINK") || strings.Contains(saida, ";=HYPERLINK") {
		t.Error("a fórmula do navegador não foi neutralizada")
	}
	if n := len(strings.Split(strings.TrimSpace(saida), "\n")); n != 2+5 {
		t.Errorf("linhas = %d, esperava a marca, o cabeçalho e 5 registros", n)
	}
	if a.contar(t, `tela = 'auditoria.consulta' AND acao = 'exportacao' AND cadeia = 'permanente' AND usuario_id = $1 AND (valor_novo ->> 'linhas')::int = 5`, a.coord.UsuarioID) != 1 {
		t.Error("a exportação deveria estar registrada com o total de linhas")
	}

	t.Run("CT-M7b perfil, filtro e destino com erro", func(t *testing.T) {
		falha := func(string) (io.Writer, error) { return nil, errors.New("sem destino") }
		if err := a.svc.Exportar(ctx, a.prof, auditoria.Filtro{}, falha); codigoDe(err) != "NAO_ENCONTRADO" {
			t.Errorf("professor: %v", err)
		}
		if err := a.svc.Exportar(ctx, a.admin, auditoria.Filtro{Acao: "x"}, falha); codigoDe(err) != "FILTRO_INVALIDO" {
			t.Errorf("filtro: %v", err)
		}
		if err := a.svc.Exportar(ctx, a.admin, auditoria.Filtro{}, falha); err == nil || err.Error() != "sem destino" {
			t.Errorf("destino: %v", err)
		}
	})
}

func TestServicoConfiguracao(t *testing.T) {
	a := novoSvc(t)
	ctx := context.Background()
	sim, nao := true, false
	cel := func(tela, acao string, ligado *bool) auditoria.CelulaReq {
		return auditoria.CelulaReq{Tela: tela, Acao: acao, Ligado: ligado}
	}

	cfg, err := a.svc.LerConfiguracao(ctx, a.coord)
	if err != nil || cfg.Versao != 1 || cfg.RetencaoAcessoMeses != 12 || cfg.AlteradoPor != nil || len(cfg.Grupos) != 9 {
		t.Fatalf("configuração inicial: %+v %v", cfg, err)
	}
	if cfg.Grupos[0].Rotulo != "Entrada" || cfg.Grupos[8].Rotulo != "Contraturno" {
		t.Errorf("ordem dos grupos: %s ... %s", cfg.Grupos[0].Rotulo, cfg.Grupos[8].Rotulo)
	}
	var telas int
	for _, g := range cfg.Grupos {
		for _, tl := range g.Telas {
			telas++
			if len(tl.Celulas) != 6 {
				t.Errorf("%s com %d células", tl.Codigo, len(tl.Celulas))
			}
			if tl.Codigo == "conteudo" && (tl.Nota == nil || !strings.Contains(*tl.Nota, "sempre registrados")) {
				t.Errorf("conteudo sem a nota: %+v", tl.Nota)
			}
		}
	}
	if telas != len(auditoria.CatalogoPadrao().Codigos()) {
		t.Errorf("a matriz tem %d telas, o catálogo %d", telas, len(auditoria.CatalogoPadrao().Codigos()))
	}

	t.Run("CT-M7b perfis", func(t *testing.T) {
		req := auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12}
		for _, ator := range []dominio.Ator{a.prof, a.instr} {
			if _, err := a.svc.GravarConfiguracao(ctx, ator, req); codigoDe(err) != "NAO_ENCONTRADO" {
				t.Errorf("%s: %v", ator.Perfil, err)
			}
		}
		if _, err := a.svc.GravarConfiguracao(ctx, a.coord, req); codigoDe(err) != "SEM_PERMISSAO" {
			t.Errorf("coordenação: %v", err)
		}
	})
	t.Run("CT-M7b validações do corpo", func(t *testing.T) {
		casos := []struct {
			nome   string
			req    auditoria.GravarConfiguracaoReq
			codigo string
		}{
			{"tela inexistente", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("x", "acesso", &sim)}}, "CELULA_INVALIDA"},
			{"ação indisponível", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("painel", "exportacao", &sim)}}, "CELULA_INVALIDA"},
			{"ação fora das seis", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("alunos", "genese", &sim)}}, "CELULA_INVALIDA"},
			{"ligado ausente", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("alunos", "acesso", nil)}}, "CELULA_INVALIDA"},
			{"repetida", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("alunos", "acesso", &sim), cel("alunos", "acesso", &nao)}}, "CELULA_INVALIDA"},
			{"mínimo", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12, Celulas: []auditoria.CelulaReq{cel("chamada.dia", "alteracao", &nao)}}, "MINIMO_OBRIGATORIO"},
			{"retenção 0", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 0}, "RETENCAO_INVALIDA"},
			{"retenção 61", auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 61}, "RETENCAO_INVALIDA"},
			{"versão antiga", auditoria.GravarConfiguracaoReq{Versao: 7, RetencaoAcessoMeses: 12}, "CONFIGURACAO_DESATUALIZADA"},
		}
		for _, c := range casos {
			if _, err := a.svc.GravarConfiguracao(ctx, a.admin, c.req); codigoDe(err) != c.codigo {
				t.Errorf("%s: %v", c.nome, err)
			}
		}
	})
	t.Run("CT-M7b mínimo ligado é aceito e ignorado; mudança troca a política e audita", func(t *testing.T) {
		if !a.pol.Ligada("alunos", dominio.AcaoAcesso) {
			t.Fatal("alunos x acesso nasce ligado")
		}
		novo, err := a.svc.GravarConfiguracao(ctx, a.admin, auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 24,
			Celulas: []auditoria.CelulaReq{cel("alunos", "acesso", &nao), cel("chamada.dia", "alteracao", &sim), cel("calendario", "acesso", &sim)}})
		if err != nil {
			t.Fatal(err)
		}
		if novo.Versao != 2 || novo.RetencaoAcessoMeses != 24 || novo.AlteradoPor == nil || novo.AlteradoPor.Nome != "Admin" || novo.AlteradoEm == nil {
			t.Errorf("resposta: %+v", novo)
		}
		if a.pol.Ligada("alunos", dominio.AcaoAcesso) || !a.pol.Ligada("calendario", dominio.AcaoAcesso) || !a.pol.Ligada("chamada.dia", dominio.AcaoAlteracao) {
			t.Error("a política em memória não refletiu o PUT")
		}
		antes := a.contar(t, `entidade = 'auditoria_configuracao' AND acao = 'alteracao' AND cadeia = 'permanente'
			AND valor_anterior @> '{"retencaoAcessoMeses": 12}' AND valor_novo @> '{"retencaoAcessoMeses": 24}'`)
		if antes != 1 {
			t.Errorf("alteração auditada = %d", antes)
		}
		var vn string
		if err := a.banco.Pool.QueryRow(ctx, `SELECT valor_novo::text FROM auditoria WHERE entidade = 'auditoria_configuracao' AND acao = 'alteracao'`).Scan(&vn); err != nil {
			t.Fatal(err)
		}
		var v struct {
			Celulas []map[string]any `json:"celulas"`
		}
		_ = json.Unmarshal([]byte(vn), &v)
		if len(v.Celulas) != 2 { // alunos desligado e calendario ligado (padrão desligado); o mínimo não entra
			t.Errorf("a auditoria deve conter só o que mudou: %s", vn)
		}
	})
	t.Run("CT-M7b CarregarPolitica traz a configuração do banco para a memória", func(t *testing.T) {
		b := novoSvc(t)
		sim := true
		if _, err := b.svc.GravarConfiguracao(ctx, b.admin, auditoria.GravarConfiguracaoReq{Versao: 1, RetencaoAcessoMeses: 12,
			Celulas: []auditoria.CelulaReq{{Tela: "calendario", Acao: "acesso", Ligado: &sim}}}); err != nil {
			t.Fatal(err)
		}
		b.pol.Substituir(nil) // simula a partida: política vazia
		if b.pol.Ligada("calendario", dominio.AcaoAcesso) {
			t.Fatal("padrão desligado")
		}
		if err := b.svc.CarregarPolitica(ctx); err != nil {
			t.Fatal(err)
		}
		if !b.pol.Ligada("calendario", dominio.AcaoAcesso) {
			t.Error("a política não foi carregada")
		}
		if m, err := b.svc.MesesRetencao(ctx); err != nil || m != 12 {
			t.Errorf("retenção: %d %v", m, err)
		}
	})
}

type conferidorFalso struct{ ok uuid.UUID }

func (c conferidorFalso) ConferirAtividade(_ context.Context, id uuid.UUID, _ dominio.Ator) error {
	if id != c.ok {
		return dominio.NovoErro(dominio.TipoNaoEncontrado, "ATIVIDADE_NAO_ENCONTRADA", "Atividade não encontrada.")
	}
	return nil
}

func TestServicoImpressao(t *testing.T) {
	a := novoSvc(t)
	ctx := context.Background()
	ativ := uuid.New()
	imprimir := func(ator dominio.Ator, r auditoria.ImpressaoReq) error { return a.svc.RegistrarImpressao(ctx, ator, r) }

	t.Run("CT-M7b objeto por tela", func(t *testing.T) {
		for tela, quer := range map[string]auditoria.TipoObjeto{
			"painel": auditoria.ObjetoNenhum, "admin.escola": auditoria.ObjetoNenhum, "auditoria.consulta": auditoria.ObjetoNenhum,
			"contraturno.matriculas": auditoria.ObjetoNenhum, "contraturno.presenca": auditoria.ObjetoAtividade,
			"boletim": auditoria.ObjetoTurma, "alunos": auditoria.ObjetoTurma, "tela.desconhecida": auditoria.ObjetoTurma,
		} {
			if got := auditoria.ObjetoDaTela(tela); got != quer {
				t.Errorf("%s: %v, esperava %v", tela, got, quer)
			}
		}
	})
	t.Run("CT-M7b tela inválida e perfis", func(t *testing.T) {
		if err := imprimir(a.admin, auditoria.ImpressaoReq{Tela: "nada"}); codigoDe(err) != "TELA_INVALIDA" {
			t.Errorf("tela: %v", err)
		}
		if err := imprimir(a.admin, auditoria.ImpressaoReq{Tela: "painel.performance", AlunoID: ptr(uuid.New())}); err != nil {
			t.Errorf("objeto que não se aplica à tela é ignorado: %v", err)
		}
		for _, tela := range []string{"admin.usuarios", "auditoria.verificacao"} {
			if err := imprimir(a.prof, auditoria.ImpressaoReq{Tela: tela}); codigoDe(err) != "NAO_ENCONTRADO" {
				t.Errorf("professor em %s: %v", tela, err)
			}
			if err := imprimir(a.coord, auditoria.ImpressaoReq{Tela: tela}); err != nil {
				t.Errorf("coordenação em %s: %v", tela, err)
			}
		}
	})
	t.Run("CT-M7b atividade sem conferidor falha fechada; com conferidor segue o vínculo", func(t *testing.T) {
		req := auditoria.ImpressaoReq{Tela: "contraturno.presenca", AtividadeID: &ativ}
		if err := imprimir(a.instr, req); codigoDe(err) != "NAO_ENCONTRADO" {
			t.Fatalf("sem conferidor: %v", err)
		}
		a.svc.DefinirConferidorAtividade(conferidorFalso{ok: ativ})
		if err := imprimir(a.instr, req); err != nil {
			t.Fatalf("com vínculo: %v", err)
		}
		if err := imprimir(a.instr, auditoria.ImpressaoReq{Tela: "contraturno.presenca", AtividadeID: ptr(uuid.New())}); codigoDe(err) != "ATIVIDADE_NAO_ENCONTRADA" {
			t.Errorf("atividade alheia: %v", err)
		}
		if err := imprimir(a.instr, auditoria.ImpressaoReq{Tela: "contraturno.presenca"}); err != nil {
			t.Errorf("sem objeto também grava: %v", err)
		}
		if a.contar(t, `acao = 'impressao' AND tela = 'contraturno.presenca' AND cadeia = 'permanente'`) != 2 {
			t.Error("esperava a impressão com atividade e a sem objeto")
		}
	})
	t.Run("CT-M7b turma inexistente ou aluno inexistente: 404 e nada gravado", func(t *testing.T) {
		time.Sleep(300 * time.Millisecond) // deixa a fila gravar as impressões configuráveis anteriores
		antes := a.contar(t, `acao = 'impressao'`)
		if err := imprimir(a.coord, auditoria.ImpressaoReq{Tela: "boletim", TurmaID: ptr(uuid.New())}); !errors.Is(err, dominio.ErrNaoEncontrado) {
			t.Errorf("turma: %v", err)
		}
		if err := imprimir(a.coord, auditoria.ImpressaoReq{Tela: "boletim", AlunoID: ptr(uuid.New())}); !errors.Is(err, dominio.ErrNaoEncontrado) {
			t.Errorf("aluno: %v", err)
		}
		if a.contar(t, `acao = 'impressao'`) != antes {
			t.Error("nada deveria ter sido gravado")
		}
	})
	t.Run("CT-M7b deduplicação de 10 s, e impressão configurável vai pela fila", func(t *testing.T) {
		req := auditoria.ImpressaoReq{Tela: "painel"}
		sql := `acao = 'impressao' AND tela = 'painel' AND usuario_id = $1`
		for i := 0; i < 3; i++ {
			if err := imprimir(a.prof, req); err != nil {
				t.Fatal(err)
			}
		}
		if n := a.contar(t, sql, a.prof.UsuarioID); n != 1 {
			t.Errorf("3 avisos em sequência gravaram %d", n)
		}
		a.agora.Store(int64(11 * time.Second))
		if err := imprimir(a.prof, req); err != nil {
			t.Fatal(err)
		}
		if n := a.contar(t, sql, a.prof.UsuarioID); n != 2 {
			t.Errorf("depois de 11 s gravaram %d", n)
		}
		// Calendário não tem dados de aluno: a impressão é configurável e passa pela fila.
		if err := imprimir(a.coord, auditoria.ImpressaoReq{Tela: "calendario"}); err != nil {
			t.Fatal(err)
		}
		limite := time.Now().Add(5 * time.Second)
		for a.contar(t, `acao = 'impressao' AND tela = 'calendario' AND cadeia = 'permanente'`) != 1 {
			if time.Now().After(limite) {
				t.Fatal("a impressão configurável não chegou ao banco")
			}
			time.Sleep(20 * time.Millisecond)
		}
	})
}

func TestServicoVerificacao(t *testing.T) {
	a := novoSvc(t)
	ctx := context.Background()
	a.semear(t, uuid.New(), uuid.New())

	v, err := a.svc.VerificarIntegridade(ctx, a.admin, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Cadeias) != 2 || v.Cadeias[0].Cadeia != "permanente" || v.SegredoDeDesenvolvimento {
		t.Fatalf("resultado: %+v", v)
	}
	if v.Quebrada() || v.Cadeias[0].Verificados < 5 || v.Cadeias[0].Cabeca == nil || v.Cadeias[0].Ocorrencias == nil || v.Cadeias[0].Cortes == nil {
		t.Errorf("permanente: %+v", v.Cadeias[0])
	}
	if a.contar(t, `tela = 'auditoria.verificacao' AND acao = 'acesso' AND cadeia = 'permanente' AND usuario_id = $1 AND valor_novo -> 'resultado' -> 'permanente' ->> 'situacao' = $2`,
		a.admin.UsuarioID, v.Cadeias[0].Situacao) != 1 {
		t.Error("o acesso à verificação deveria estar registrado com o resultado")
	}
	one, err := a.svc.VerificarIntegridade(ctx, a.coord, "acesso")
	if err != nil || len(one.Cadeias) != 1 || one.Cadeias[0].Cadeia != "acesso" {
		t.Errorf("só a cadeia de acesso: %+v %v", one, err)
	}
	if _, err := a.svc.VerificarIntegridade(ctx, a.prof, ""); codigoDe(err) != "NAO_ENCONTRADO" {
		t.Errorf("professor: %v", err)
	}
}

func TestNovaVerificacao(t *testing.T) {
	quando := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	id := uuid.New()
	res := []auditoria.ResultadoCadeia{
		{Cadeia: dominio.CadeiaPermanente, Situacao: auditoria.SituacaoQuebrada, Verificados: 10, PrimeiraSequencia: 1, UltimaSequencia: 10, IntegraAte: 4,
			Quebra:      &auditoria.Ocorrencia{Sequencia: 5, RegistroID: id, OcorridoEm: quando, Motivo: auditoria.MotivoConteudoAlterado},
			Ocorrencias: []auditoria.Ocorrencia{{Sequencia: 5, RegistroID: id, OcorridoEm: quando, Motivo: auditoria.MotivoConteudoAlterado}},
			Cabeca:      &auditoria.CabecaResumo{Sequencia: 10, ChaveResumo: "abcd"}},
		{Cadeia: dominio.CadeiaAcesso, Situacao: auditoria.SituacaoIntegra, Verificados: 3,
			Cortes: []auditoria.CorteAplicado{{Sequencia: 9, RegistroID: id, Faixas: []dominio.FaixaSequencia{{De: 1, Ate: 5, Quantidade: 5}, {De: 6, Ate: 8, Quantidade: 3}}}}},
	}
	v := auditoria.NovaVerificacao(res, true, quando, 1500*time.Millisecond, auditoria.FilaEstado{Pendentes: 2})
	if !v.Quebrada() || v.DuracaoMs != 1500 || v.Fila.Pendentes != 2 || !v.SegredoDeDesenvolvimento {
		t.Fatalf("verificação: %+v", v)
	}
	if q := v.Cadeias[0].Quebra; q == nil || q.Motivo != "CONTEUDO_ALTERADO" || q.Sequencia != 5 || len(v.Cadeias[0].Ocorrencias) != 1 {
		t.Errorf("quebra: %+v", v.Cadeias[0])
	}
	if v.Cadeias[1].Situacao != "atencao" {
		t.Errorf("íntegra com segredo de desenvolvimento vira atenção: %s", v.Cadeias[1].Situacao)
	}
	if c := v.Cadeias[1].Cortes; len(c) != 1 || c[0].Quantidade != 8 || len(c[0].Faixas) != 2 {
		t.Errorf("cortes: %+v", c)
	}
	if v2 := auditoria.NovaVerificacao(res[1:], false, quando, 0, auditoria.FilaEstado{}); v2.Quebrada() || v2.Cadeias[0].Situacao != "integra" {
		t.Errorf("sem segredo de desenvolvimento a íntegra continua íntegra: %+v", v2.Cadeias[0])
	}
}

func TestVerificarCadeiasOrdemEServicoInvalido(t *testing.T) {
	a := novoSvc(t)
	if err := a.sel.Passada(context.Background()); err != nil {
		t.Fatal(err)
	}
	res, err := auditoria.VerificarCadeias(context.Background(), segredo, a.banco.Repos(), time.Now(), dominio.CadeiaAcesso, dominio.CadeiaPermanente)
	if err != nil || len(res) != 2 || res[0].Cadeia != dominio.CadeiaPermanente {
		t.Fatalf("a permanente vem primeiro: %+v %v", res, err)
	}
	if _, err := auditoria.VerificarCadeias(context.Background(), []byte("curto"), a.banco.Repos(), time.Now(), dominio.CadeiaAcesso); err == nil {
		t.Error("segredo curto deve falhar")
	}
	cat := auditoria.CatalogoPadrao()
	if _, err := auditoria.NovoServico(nil, a.motor, a.pol, cat, segredo, nil); err == nil {
		t.Error("armazém nulo")
	}
	if _, err := auditoria.NovoServico(aplicacao.ArmazemAuditoria{Banco: a.banco}, a.motor, a.pol, cat, []byte("curto"), nil); err == nil {
		t.Error("segredo curto")
	}
	if s := a.svc.String() + a.svc.GoString(); strings.Contains(s, string(segredo)) || a.svc.Catalogo() == nil {
		t.Error("o serviço não pode revelar o segredo")
	}
}
