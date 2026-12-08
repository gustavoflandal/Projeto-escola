package avaliacao_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/avaliacao"
)

// armazemFalso troca a leitura do instantâneo do fechamento, para exercitar os caminhos de erro de
// perfilDoPeriodo que o banco real não produz (a coluna é NOT NULL desde a 000017).
type armazemFalso struct {
	aplicacao.ArmazemAvaliacao
	instantaneo func() (*int, json.RawMessage, error)
}

type dadosFalsos struct {
	avaliacao.Dados
	instantaneo func() (*int, json.RawMessage, error)
}

func (d dadosFalsos) InstantaneoDoFechamento(context.Context, uuid.UUID) (*int, json.RawMessage, error) {
	return d.instantaneo()
}

func (a armazemFalso) Dados() avaliacao.Dados {
	return dadosFalsos{a.ArmazemAvaliacao.Dados(), a.instantaneo}
}

func (a armazemFalso) EmTransacao(ctx context.Context, fn func(avaliacao.Dados) error) error {
	return a.ArmazemAvaliacao.EmTransacao(ctx, func(d avaliacao.Dados) error {
		return fn(dadosFalsos{d, a.instantaneo})
	})
}

// fecharPeriodo1 avalia todos com A e fecha o período 1.
func (f *fixtura) fecharPeriodo1() {
	f.t.Helper()
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")
	var alt []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt})
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
}

// TestGradeDoFechadoComLeituraDoInstantaneoFalha: o erro da leitura do instantâneo e o instantâneo nulo
// sobem, e a grade não cai no perfil atual.
func TestGradeDoFechadoComLeituraDoInstantaneoFalha(t *testing.T) {
	f := novaFixtura(t)
	f.fecharPeriodo1()
	casos := []struct {
		nome    string
		leitura func() (*int, json.RawMessage, error)
		erro    error
	}{
		{"erro de leitura", func() (*int, json.RawMessage, error) { return nil, nil, errors.New("banco fora") }, nil},
		{"instantâneo nulo", func() (*int, json.RawMessage, error) { return nil, nil, nil }, nil},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			svc := avaliacao.Novo(armazemFalso{aplicacao.ArmazemAvaliacao{Banco: f.banco}, k.leitura})
			if _, err := svc.ListarAvaliacoes(ctx, f.regente, f.turma, f.mat, f.per1); err == nil {
				t.Error("a grade de um período fechado sem instantâneo legível deveria ser erro")
			}
		})
	}
}

// TestFechamentoRecusaPerfilInvalido: o perfil efetivo é validado antes do INSERT. Uma aprovação com
// duas casas numa escala de uma casa é recusada com erro de regra (422), e nenhum fechamento nasce.
func TestFechamentoRecusaPerfilInvalido(t *testing.T) {
	f := novaFixtura(t)
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")
	var alt []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt})
	f.ok(err)
	_, err = f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET nota_aprovacao = 6.25`)
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	esperar(t, "perfil inválido", err, codigo("PERFIL_INVALIDO"))
	var e *dominio.Erro
	if errors.As(err, &e) && e.Tipo != dominio.TipoRegraViolada {
		t.Errorf("deveria ser erro de regra, e não %v", e.Tipo)
	}
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM fechamento`).Scan(&n))
	if n != 0 {
		t.Errorf("fechamentos gravados com perfil inválido: %d", n)
	}
}

// TestFechamentoTravaOPerfilNaVersaoDoInstantaneo: a trava e o instantâneo são da mesma versão do perfil.
func TestFechamentoTravaOPerfilNaVersaoDoInstantaneo(t *testing.T) {
	f := novaFixtura(t)
	f.fecharPeriodo1()
	var versao, instantaneo int
	var travado bool
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT p.versao, p.travado_em IS NOT NULL, f.perfil_versao
		FROM perfil_avaliacao p, fechamento f`).Scan(&versao, &travado, &instantaneo))
	if !travado || versao != instantaneo {
		t.Errorf("trava %v, versão do perfil %d, versão do instantâneo %d", travado, versao, instantaneo)
	}
}

// Caminhos de ReabrirPeriodo e ConsultarPendenciasFechamento.
func TestReabrirEConsultarPendencias(t *testing.T) {
	f := novaFixtura(t)
	// Período aberto, com objetivo sem avaliação: a consulta lista a pendência.
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1", "Obj 2")
	p, err := f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if p.Situacao != "aberto" || len(p.PendenciasNAV) != 2 || p.Totais.Cadastrados != 2 || p.FechadoEm != nil {
		t.Errorf("pendências do período aberto: %+v", p)
	}
	if _, err := f.svc.ConsultarPendenciasFechamento(ctx, f.semVinculo, f.turma, f.mat, f.per1); !errors.Is(err, dominio.ErrNaoEncontrado) {
		t.Errorf("sem vínculo: %v", err)
	}

	var alt []dominio.AlteracaoAvaliacao
	for _, o := range objs {
		for _, a := range f.alunos {
			alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: a.ID, Estado: dominio.EstadoA})
		}
	}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt})
	f.ok(err)
	fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	p, err = f.svc.ConsultarPendenciasFechamento(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if p.Situacao != "fechado" || p.FechadoEm == nil || p.FechadoPor == nil {
		t.Errorf("pendências do período fechado: %+v", p)
	}

	// Reabrir: fechamento inexistente; depois o certo; depois de novo (já reaberto).
	if err := f.svc.ReabrirPeriodo(ctx, f.coord, uuid.New()); err == nil {
		t.Error("fechamento inexistente deveria ser recusado")
	}
	f.ok(f.svc.ReabrirPeriodo(ctx, f.coord, fech.ID))
	if err := f.svc.ReabrirPeriodo(ctx, f.coord, fech.ID); err == nil {
		t.Error("fechamento já reaberto deveria ser recusado")
	}
}

// TestEditarObjetivoValidacaoEPeriodoFechado: validação de formato, edição com auditoria e recusa
// no período fechado.
func TestEditarObjetivoValidacaoEPeriodoFechado(t *testing.T) {
	f := novaFixtura(t)
	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")
	vazio, longo, ordem := "  ", strings.Repeat("x", 600), 0
	if _, err := f.svc.EditarObjetivo(ctx, f.regente, objs[0].ID, dominio.EditarObjetivoReq{Descricao: &vazio, Referencia: &longo, Ordem: &ordem}); err == nil {
		t.Error("campos inválidos deveriam ser recusados")
	}
	nova, ref := "Frações equivalentes", "EF04MA09"
	ed, err := f.svc.EditarObjetivo(ctx, f.regente, objs[0].ID, dominio.EditarObjetivoReq{Descricao: &nova, Referencia: &ref})
	f.ok(err)
	if ed.Descricao != nova {
		t.Errorf("descrição = %q", ed.Descricao)
	}
	if _, err := f.svc.EditarObjetivo(ctx, f.regente, uuid.New(), dominio.EditarObjetivoReq{Descricao: &nova}); err == nil {
		t.Error("objetivo inexistente deveria ser recusado")
	}
	// Fechado: não edita.
	var alt []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alt})
	f.ok(err)
	_, err = f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)
	if _, err := f.svc.EditarObjetivo(ctx, f.regente, objs[0].ID, dominio.EditarObjetivoReq{Descricao: &vazio}); err == nil {
		t.Error("descrição vazia")
	}
	_, err = f.svc.EditarObjetivo(ctx, f.regente, objs[0].ID, dominio.EditarObjetivoReq{Descricao: &nova})
	esperar(t, "editar em período fechado", err, codigo("PERIODO_FECHADO"))
	if _, err := f.svc.DesativarObjetivo(ctx, f.regente, objs[0].ID); err == nil {
		t.Error("desativar em período fechado deveria ser recusado")
	}
}

// TestBuscarCatalogo: o catálogo de objetivos já usados é pesquisável e paginado.
func TestBuscarCatalogo(t *testing.T) {
	f := novaFixtura(t)
	f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Resolver frações", "Medir ângulos")
	p, err := f.svc.BuscarCatalogo(ctx, f.regente, "frações", nil, dominio.Paginacao{Pagina: 1, TamanhoPagina: 10})
	f.ok(err)
	if p.Itens == nil || p.Pagina != 1 || p.TamanhoPagina != 10 {
		t.Errorf("catálogo: %+v", p)
	}
	vazio, err := f.svc.BuscarCatalogo(ctx, f.regente, "inexistente-xyz", &f.mat, dominio.Paginacao{})
	f.ok(err)
	if vazio.Itens == nil || len(vazio.Itens) != 0 {
		t.Errorf("sem resultado deve ser lista vazia, e não nula: %+v", vazio.Itens)
	}
}

func TestComRelogio(t *testing.T) {
	s := avaliacao.Novo(aplicacao.ArmazemAvaliacao{}).ComRelogio(func() time.Time { return hoje })
	if s == nil {
		t.Fatal("ComRelogio devolve o próprio serviço")
	}
}
