package notas_test

import (
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/perfilavaliacao"
)

// Ressalvas da revisão do bloco 2 (M9a, bloco 3): D-88, composição congelada, aluno inativo e temLancamento.

// CT-M9-46 (D-88): uma prova sem nenhuma linha em nota_lancada não bloqueia o fechamento (vai para
// instrumentosSemNota), enquanto outra prova com uma pendência real bloqueia. Mata a cláusula EXISTS removida.
func TestFechamentoProvaSemNenhumaNotaNaoBloqueia(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora") // ninguém fez
	p2 := f.instrumento(0, "P2", "1", "10", "fora") // Davi e Elisa fizeram; o Fábio ficou sem nota
	_, err := f.lancar(f.laura, 0, nota(p2, d, "7"), nota(p2, e, "8"))
	f.ok(err)

	if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, p1); n != 0 {
		t.Fatalf("a prova P1 não tem nenhuma linha: %d", n)
	}
	pend := f.pendencias(0)
	if pend.Totais.NotasPendentes != 1 || len(pend.PendenciasNotas) != 1 || pend.PendenciasNotas[0].InstrumentoID != p2 ||
		pend.PendenciasNotas[0].Alunos[0].ID != g.ID {
		t.Fatalf("só a P2 tem pendência (o Fábio): %+v", pend)
	}
	if len(pend.InstrumentosSemNota) != 1 || pend.InstrumentosSemNota[0].InstrumentoID != p1 {
		t.Errorf("a P1 vai para instrumentosSemNota: %+v", pend.InstrumentosSemNota)
	}
	_, err = f.fechar(0)
	quer(t, "a pendência real da P2 bloqueia", err, dominio.TipoRegraViolada, "NOTA_PENDENTE")

	_, err = f.lancar(f.laura, 0, dispensa(p2, g))
	f.ok(err)
	if _, err = f.fechar(0); err != nil {
		t.Errorf("sem a pendência real, a P1 sem nota não bloqueia: %v", err)
	}
}

// CT-M9-46: o aluno inativo, sem nota, não é pendência (o aluno transferido antes da prova não bloqueia).
func TestFechamentoIgnoraAlunoInativoNaPendencia(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"))
	f.ok(err)
	f.ok(f.esc.DesativarAluno(ctx, f.admin, g.ID, nil))

	pend := f.pendencias(0)
	if pend.Totais.NotasPendentes != 0 || len(pend.PendenciasNotas) != 0 {
		t.Fatalf("o aluno inativo não é pendência: %+v", pend)
	}
	fech, err := f.fechar(0)
	f.ok(err)
	if linhas := f.notasFechadas(fech.ID); len(linhas) != 2 {
		t.Errorf("só os alunos ativos têm linha: %d", len(linhas))
	}
}

// CT-M9-48 (base): a composição congelada no fechamento vale, e não a atual. A mista fechada com 0,5/0,5 continua
// 0,5/0,5 e com a mesma nota depois que os pesos padrão do perfil passam para 0,3/0,7; e a modalidade congelada
// vale para as pendências mesmo que a linha do vínculo mude por baixo (mata G1 e G2).
func TestComposicaoCongeladaSobreviveAMudancaDePolitica(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.modalidade(0, "mista", "0.5", "0.5")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
	f.ok(err)
	var alteracoes []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alteracoes = append(alteracoes, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0], Alteracoes: alteracoes})
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"), nota(p1, g, "9"))
	f.ok(err)
	// Davi: objetivos 100%, notas 70% → 85% → 8,5.
	fech, err := f.fechar(0)
	f.ok(err)
	if l := f.notasFechadas(fech.ID)[d.ID]; sv(l.nota) != "8.50" {
		t.Fatalf("nota congelada: %+v", l)
	}

	// A política muda: pesos padrão 0,3/0,7 (não são itens estruturais, o perfil travado aceita).
	c := mustPerfil(t, f).Corpo
	c.Modalidades.PesosMista.Objetivos = perfilavaliacao.NovoNumero(dec("0.3"))
	c.Modalidades.PesosMista.Notas = perfilavaliacao.NovoNumero(dec("0.7"))
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)

	// A linha do vínculo também muda de pesos por baixo (deriva): o período fechado só vale pelo que foi congelado.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE modalidade_periodo SET peso_objetivos = 0.3, peso_notas = 0.7`)
	f.ok(err)

	g1, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if g1.Composicao.Modalidade != "mista" || g1.Composicao.Pesos == nil || g1.Composicao.Pesos.Objetivos != "0.5" || g1.Composicao.Pesos.Notas != "0.5" {
		t.Errorf("a grade do fechado mantém 0,5/0,5: %+v", g1.Composicao)
	}
	if txt(g1.MediasPorAluno[0].Nota) != "8.5" {
		t.Errorf("a nota do fechado não muda com os pesos novos: %s", txt(g1.MediasPorAluno[0].Nota))
	}
	m, err := f.svc.ConsultarModalidades(ctx, f.laura, f.turma, f.mat)
	f.ok(err)
	if p := m.Periodos[0]; p.Modalidade != "mista" || p.Pesos == nil || p.Pesos.Objetivos != "0.5" {
		t.Errorf("a consulta de modalidades vale a congelada: %+v", p)
	}

	// A linha do vínculo muda por baixo (deriva): as pendências do fechado seguem a modalidade congelada.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE modalidade_periodo SET modalidade = 'notas', peso_objetivos = NULL, peso_notas = NULL`)
	f.ok(err)
	if pend := f.pendencias(0); pend.Situacao != "fechado" || pend.Modalidade != "mista" {
		t.Errorf("as pendências do fechado vêm da modalidade congelada: %+v", pend)
	}
}

// temLancamento no período fechado reflete os lançamentos que existem (contrato do M9, 9.1).
func TestTemLancamentoNoPeriodoFechado(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	for _, a := range f.alunos {
		_, err := f.lancar(f.laura, 0, nota(p1, a, "7"))
		f.ok(err)
	}
	f.modalidade(1, "notas")
	_, err := f.fechar(0)
	f.ok(err)
	_, err = f.fechar(1)
	f.ok(err)
	m, err := f.svc.ConsultarModalidades(ctx, f.admin, f.turma, f.mat)
	f.ok(err)
	if p := m.Periodos[0]; !p.Fechado || !p.TemLancamento || p.PodeAlterarModalidade {
		t.Errorf("fechado com notas: %+v", p)
	}
	if p := m.Periodos[1]; !p.Fechado || p.TemLancamento {
		t.Errorf("fechado sem lançamento: %+v", p)
	}
}
