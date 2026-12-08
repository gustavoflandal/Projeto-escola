package notas_test

import (
	"reflect"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfilavaliacao"
)

// CT-M9-41: a modalidade por período (contrato do M9, 3.1 e 9.1).
func TestModalidadePorPeriodo(t *testing.T) {
	f := novaFixtura(t)

	t.Run("CT-M9-41 sem linha vale o padrão do perfil", func(t *testing.T) {
		m, err := f.svc.ConsultarModalidades(ctx, f.laura, f.turma, f.mat)
		f.ok(err)
		if len(m.Periodos) != 4 || m.Padrao != "objetivos" || !reflect.DeepEqual(m.Permitidas, []string{"objetivos", "notas", "mista"}) {
			t.Fatalf("modalidades: %+v", m)
		}
		for _, p := range m.Periodos {
			if p.Modalidade != "objetivos" || p.Origem != "padrao" || p.Pesos != nil || p.Fechado || p.TemLancamento {
				t.Errorf("período %d: %+v", p.Numero, p)
			}
			if p.PodeAlterarModalidade || p.PodeAlterarPesos {
				t.Errorf("o professor só vê (provisório da D-87): %+v", p)
			}
		}
		adm, err := f.svc.ConsultarModalidades(ctx, f.admin, f.turma, f.mat)
		f.ok(err)
		if !adm.Periodos[0].PodeAlterarModalidade {
			t.Errorf("a administração pode alterar: %+v", adm.Periodos[0])
		}
	})

	t.Run("CT-M9-41 troca com o período vazio é aceita e auditada", func(t *testing.T) {
		antes := f.auditorias("modalidade_periodo", dominio.AcaoCadastro)
		m, err := f.svc.AlterarModalidades(ctx, f.coord, f.turma, f.mat, alteracaoModalidade(f.per[1], "notas"))
		f.ok(err)
		if m.Periodos[1].Modalidade != "notas" || m.Periodos[1].Origem != "definida" || m.Periodos[0].Modalidade != "objetivos" {
			t.Fatalf("depois da troca: %+v", m.Periodos)
		}
		if n := f.auditorias("modalidade_periodo", dominio.AcaoCadastro); n != antes+1 {
			t.Fatalf("auditoria de cadastro: %d (antes %d)", n, antes)
		}
		a, d := f.ultimaAuditoria("modalidade_periodo", dominio.AcaoCadastro)
		if a["modalidade"] != "objetivos" || d["modalidade"] != "notas" || d["pesoObjetivos"] != nil {
			t.Errorf("auditoria:\n antes  %v\n depois %v", a, d)
		}
		// o mesmo valor não grava nem audita (idempotente)
		_, err = f.svc.AlterarModalidades(ctx, f.coord, f.turma, f.mat, alteracaoModalidade(f.per[1], "notas"))
		f.ok(err)
		if n := f.auditorias("modalidade_periodo", dominio.AcaoCadastro) + f.auditorias("modalidade_periodo", dominio.AcaoAlteracao); n != antes+1 {
			t.Errorf("o mesmo valor auditou de novo: %d", n)
		}
	})

	t.Run("CT-M9-41 mista com pesos; os pesos mudam enquanto o período está aberto", func(t *testing.T) {
		m, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[2], "mista", "0.3", "0.7"))
		f.ok(err)
		if p := m.Periodos[2]; p.Modalidade != "mista" || p.Pesos == nil || p.Pesos.Objetivos != "0.3" || p.Pesos.Notas != "0.7" || !p.PodeAlterarPesos {
			t.Fatalf("mista: %+v", p)
		}
		// com lançamento, a modalidade trava, mas os pesos continuam livres
		i := f.instrumento(2, "P1", "1", "10", "fora")
		_, err = f.svc.LancarNotas(ctx, f.laura, notas.LancarNotasReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[2],
			Alteracoes: []notas.AlteracaoNota{nota(i, f.alunos[0], "7")}})
		f.ok(err)
		m, err = f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[2], "mista", "0.4", "0.6"))
		f.ok(err)
		if p := m.Periodos[2]; p.Pesos.Objetivos != "0.4" || !p.TemLancamento || p.PodeAlterarModalidade || !p.PodeAlterarPesos {
			t.Errorf("pesos com lançamento: %+v", p)
		}
		a, d := f.ultimaAuditoria("modalidade_periodo", dominio.AcaoAlteracao)
		if a["pesoObjetivos"] != "0.3" || d["pesoObjetivos"] != "0.4" || d["modalidade"] != "mista" {
			t.Errorf("auditoria dos pesos:\n antes  %v\n depois %v", a, d)
		}
	})

	t.Run("CT-M9-41 formato dos pesos (400)", func(t *testing.T) {
		casos := []struct {
			nome  string
			req   notas.AlterarModalidadesReq
			campo string
		}{
			{"mista sem pesos", alteracaoModalidade(f.per[0], "mista"), "periodos.0.pesos"},
			{"notas com pesos", alteracaoModalidade(f.per[0], "notas", "0.5", "0.5"), "periodos.0.pesos"},
			{"pesos que não somam 1", alteracaoModalidade(f.per[0], "mista", "0.5", "0.6"), "periodos.0.pesos"},
			{"peso zero", alteracaoModalidade(f.per[0], "mista", "0", "1"), "periodos.0.pesos"},
			{"peso com três casas", alteracaoModalidade(f.per[0], "mista", "0.333", "0.667"), "periodos.0.pesos"},
			{"modalidade desconhecida", alteracaoModalidade(f.per[0], "prova"), "periodos.0.modalidade"},
			{"lista vazia", notas.AlterarModalidadesReq{}, "periodos"},
		}
		for _, c := range casos {
			_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, c.req)
			if e := quer(t, c.nome, err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos[c.campo] == "" {
				t.Errorf("%s: o campo %q devia constar: %v", c.nome, c.campo, e.Campos)
			}
		}
	})

	t.Run("CT-M9-41 período inexistente ou de outro ano é 404", func(t *testing.T) {
		_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.alunos[0].ID, "notas"))
		quer(t, "período desconhecido", err, dominio.TipoNaoEncontrado, "PERIODO_NAO_ENCONTRADO")
	})
}

// CT-M9-41: o lançamento de qualquer tipo trava a troca da modalidade do período.
func TestModalidadeComLancamento(t *testing.T) {
	f := novaFixtura(t)
	trocar := func(periodo int) error {
		_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[periodo], "mista", "0.5", "0.5"))
		return err
	}

	// Período 1: um A nos objetivos.
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
	f.ok(err)
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0],
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}}})
	f.ok(err)
	e := quer(t, "com A", trocar(0), dominio.TipoRegraViolada, "MODALIDADE_COM_LANCAMENTO")
	if e != nil && e.Campos["periodos.0.modalidade"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}

	// Um NAV não é lançamento: o professor só criou o objetivo e deixou NAV.
	objs2, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[1], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Geometria"}}})
	f.ok(err)
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[1],
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoNAV}}})
	f.ok(err)
	if err := trocar(1); err != nil {
		t.Errorf("CT-M9-41 NAV não é lançamento: %v", err)
	}

	// Períodos 3 e 4: por notas, com só uma ausência e só uma dispensa.
	f.modalidade(2, "notas")
	i3 := f.instrumento(2, "P1", "1", "10", "fora")
	_, err = f.lancar(f.laura, 2, ausente(i3, f.alunos[0]))
	f.ok(err)
	quer(t, "só ausência", trocar(2), dominio.TipoRegraViolada, "MODALIDADE_COM_LANCAMENTO")

	f.modalidade(3, "notas")
	i4 := f.instrumento(3, "P1", "1", "10", "zero")
	_, err = f.lancar(f.laura, 3, dispensa(i4, f.alunos[0]))
	f.ok(err)
	quer(t, "só dispensa", trocar(3), dominio.TipoRegraViolada, "MODALIDADE_COM_LANCAMENTO")
}

func TestModalidadeNaoPermitidaEPeriodoFechado(t *testing.T) {
	f := novaFixtura(t)

	// CT-M9-41: fora das permitidas pelo perfil.
	c := mustPerfil(t, f).Corpo
	c.Modalidades = &perfilavaliacao.ModalidadesDTO{Permitidas: []string{"objetivos"}, Padrao: "objetivos",
		PesosMista: perfilavaliacao.PesosMistaDTO{Objetivos: perfilavaliacao.NovoNumero(dec("0.5")), Notas: perfilavaliacao.NovoNumero(dec("0.5"))}}
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)
	_, err = f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[0], "notas"))
	e := quer(t, "fora das permitidas", err, dominio.TipoRegraViolada, "MODALIDADE_NAO_PERMITIDA")
	if e != nil && e.Campos["periodos.0.modalidade"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}

	// CT-M9-41: período fechado. Sem objetivos nem alunos com pendência, o fechamento por objetivos passa.
	_, err = f.ava.FecharPeriodo(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	_, err = f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[0], "objetivos"))
	quer(t, "período fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
	m, err := f.svc.ConsultarModalidades(ctx, f.admin, f.turma, f.mat)
	f.ok(err)
	if p := m.Periodos[0]; !p.Fechado || p.PodeAlterarModalidade || p.PodeAlterarPesos {
		t.Errorf("período fechado não muda: %+v", p)
	}
}

func mustPerfil(t *testing.T, f *fixtura) perfilavaliacao.Perfil {
	t.Helper()
	p, err := f.perf.Obter(ctx, f.admin, f.ano.ID)
	f.ok(err)
	return p
}

// A modalidade padrão do perfil com pesos padrão: o período sem linha vale a padrão e, na mista, os pesos do perfil.
func TestModalidadePadraoMistaUsaPesosDoPerfil(t *testing.T) {
	f := novaFixtura(t)
	c := mustPerfil(t, f).Corpo
	c.Modalidades = &perfilavaliacao.ModalidadesDTO{Permitidas: []string{"objetivos", "notas", "mista"}, Padrao: "mista",
		PesosMista: perfilavaliacao.PesosMistaDTO{Objetivos: perfilavaliacao.NovoNumero(dec("0.3")), Notas: perfilavaliacao.NovoNumero(dec("0.7"))}}
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)
	m, err := f.svc.ConsultarModalidades(ctx, f.laura, f.turma, f.mat)
	f.ok(err)
	for _, p := range m.Periodos {
		if p.Modalidade != "mista" || p.Origem != "padrao" || p.Pesos == nil || p.Pesos.Objetivos != "0.3" || p.Pesos.Notas != "0.7" {
			t.Errorf("CT-M9-41 período %d: %+v", p.Numero, p)
		}
	}
	// e a grade de notas do período vale a mista com esses pesos
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if g.Composicao.Modalidade != "mista" || g.Composicao.Pesos.Notas != "0.7" {
		t.Errorf("composição da grade: %+v", g.Composicao)
	}
}
