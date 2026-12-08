package notas_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
)

// Apuração e consumidores da avaliação por notas (M9a, T7; contrato do M9, seção 6 e 9.6): quadro, boletim, painel,
// grade de objetivos e análise leem a nota por objetivos, por notas e mista pela mesma apuração.

// objetivos cadastra n objetivos no período (índice) de Matemática, como Laura.
func (f *fixtura) objetivos(periodo, n int) []dominio.ObjetivoTurma {
	f.t.Helper()
	itens := make([]dominio.NovoObjetivoItem, n)
	for i := range itens {
		itens[i] = dominio.NovoObjetivoItem{Descricao: "Objetivo " + itoa(i+1)}
	}
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[periodo], DisciplinaID: f.mat, Objetivos: itens})
	f.ok(err)
	return objs
}

// avaliar grava o estado dos objetivos de um aluno: os primeiros nA como A e os demais como NA.
func (f *fixtura) avaliar(periodo int, objs []dominio.ObjetivoTurma, aluno dominio.Aluno, nA int) {
	f.t.Helper()
	var alt []dominio.AlteracaoAvaliacao
	for i, o := range objs {
		estado := dominio.EstadoNA
		if i < nA {
			estado = dominio.EstadoA
		}
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: aluno.ID, Estado: estado})
	}
	_, err := f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[periodo], Alteracoes: alt})
	f.ok(err)
}

func (f *fixtura) quadroDaTurma() quadro.QuadroTurma {
	f.t.Helper()
	q, err := quadro.Novo(aplicacao.ArmazemQuadro{Banco: f.banco}).MontarQuadro(ctx, f.turma, f.laura)
	f.ok(err)
	return q
}

func (f *fixtura) celulaDe(q quadro.QuadroTurma, aluno dominio.Aluno) quadro.CelulaQuadro {
	f.t.Helper()
	for _, c := range q.Celulas {
		if c.AlunoID == aluno.ID && c.DisciplinaID == f.mat {
			return c
		}
	}
	f.t.Fatalf("sem célula de Matemática para %s", aluno.Nome)
	return quadro.CelulaQuadro{}
}

func (f *fixtura) boletimDe(aluno dominio.Aluno) boletim.DadosBoletim {
	f.t.Helper()
	d, err := boletim.Novo(aplicacao.ArmazemBoletim{Banco: f.banco}).MontarBoletim(ctx, f.turma, aluno.ID, f.laura)
	f.ok(err)
	return d
}

func (f *fixtura) disciplinaDoBoletim(d boletim.DadosBoletim) boletim.DisciplinaBoletim {
	f.t.Helper()
	for _, x := range d.Disciplinas {
		if x.ID == f.mat {
			return x
		}
	}
	f.t.Fatal("sem Matemática no boletim")
	return boletim.DisciplinaBoletim{}
}

func textoDe(n *string) string { return txt(n) }

// montaCTM9_12 grava, pela API, o CT-M9-12 para o Davi: 1º objetivos 14 A em 19 (7,4); 2º notas 62% (6,2); 3º mista
// 0,5/0,5 com objetivos 10 em 12 e prova 15/40 (6,0); 4º notas 8/10 (8,0). Média final exata 62951/9120 → 6,9.
func (f *fixtura) montaCTM9_12() {
	d := f.alunos[0]
	// 1º: objetivos, 14 A em 19.
	f.avaliar(0, f.objetivos(0, 19), d, 14)
	// 2º: notas, P1 7/10 peso 2, P2 8/10 peso 1, P3 45/100 peso 2: (1,4 + 0,8 + 0,9) ÷ 5 = 62%.
	p1, p2, p3 := f.periodoPor(1)
	_, err := f.lancar(f.laura, 1, nota(p1, d, "7"), nota(p2, d, "8"), nota(p3, d, "45"))
	f.ok(err)
	// 3º: mista 0,5/0,5, objetivos 10 em 12 e prova 15/40: (5/6 + 3/8) ÷ 2 = 29/48.
	f.modalidade(2, "mista", "0.5", "0.5")
	f.avaliar(2, f.objetivos(2, 12), d, 10)
	m1 := f.instrumento(2, "P1", "1", "40", "fora")
	_, err = f.lancar(f.laura, 2, nota(m1, d, "15"))
	f.ok(err)
	// 4º: notas, uma prova 8/10.
	f.modalidade(3, "notas")
	q1 := f.instrumento(3, "P1", "1", "10", "fora")
	_, err = f.lancar(f.laura, 3, nota(q1, d, "8"))
	f.ok(err)
}

// periodoPor define o período como por notas e cadastra P1 (2, 10), P2 (1, 10) e P3 (2, 100).
func (f *fixtura) periodoPor(periodo int) (p1, p2, p3 uuid.UUID) {
	f.t.Helper()
	f.modalidade(periodo, "notas")
	return f.instrumento(periodo, "P1", "2", "10", "fora"), f.instrumento(periodo, "P2", "1", "10", "fora"), f.instrumento(periodo, "P3", "2", "100", "fora")
}

func notasDaCelula(c quadro.CelulaQuadro) []string {
	out := make([]string, len(c.Notas))
	for i, n := range c.Notas {
		if n == nil {
			out[i] = "—"
			continue
		}
		out[i] = n.String()
	}
	return out
}

func igualTextos(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CT-M9-48: o CT-M9-12 gravado pela API: quadro com 6,9 e as modalidades; boletim JSON com a memória por instrumento;
// HTML com o bloco; e o período fechado por notas sai com a nota certa, nunca "—" (a armadilha do CT-M9-16).
func TestQuadroEBoletimComNotas(t *testing.T) {
	f := novaFixtura(t)
	d, e := f.alunos[0], f.alunos[1]
	f.montaCTM9_12()

	t.Run("CT-M9-48 quadro com as quatro modalidades e a média 6,9", func(t *testing.T) {
		c := f.celulaDe(f.quadroDaTurma(), d)
		if got := notasDaCelula(c); !igualTextos(got, []string{"7.4", "6.2", "6", "8"}) {
			t.Fatalf("notas dos períodos: %v", got)
		}
		if c.MediaAnual == nil || c.MediaAnual.String() != "6.9" {
			t.Errorf("média final: %v", c.MediaAnual)
		}
		mods := []string{"objetivos", "notas", "mista", "notas"}
		for i, p := range c.Periodos {
			if string(p.Modalidade) != mods[i] {
				t.Errorf("modalidade do período %d: %q", i+1, p.Modalidade)
			}
		}
		// A cobertura nunca diz "0 de 0 objetivos" no período por notas: traz os instrumentos.
		if p := c.Periodos[1]; p.InstrumentosAvaliados != 3 || p.InstrumentosAplicados != 3 || p.Cadastrados != 0 || p.Reduzida {
			t.Errorf("cobertura por notas: %+v", p)
		}
		if p := c.Periodos[0]; p.Avaliados != 19 || p.Cadastrados != 19 || p.Atingidos != 14 || p.InstrumentosAplicados != 0 {
			t.Errorf("cobertura por objetivos: %+v", p)
		}
		if p := c.Periodos[2]; p.Avaliados != 12 || p.Cadastrados != 12 || p.InstrumentosAvaliados != 1 || p.InstrumentosAplicados != 1 || p.Reduzida {
			t.Errorf("cobertura da mista: %+v", p)
		}
		// Quem não tem nota: "—", nunca zero.
		if got := notasDaCelula(f.celulaDe(f.quadroDaTurma(), e)); !igualTextos(got, []string{"—", "—", "—", "—"}) {
			t.Errorf("Elisa sem nenhuma avaliação: %v", got)
		}
	})

	t.Run("CT-M9-48 boletim com a memória por instrumento", func(t *testing.T) {
		dados := f.boletimDe(d)
		disc := f.disciplinaDoBoletim(dados)
		if disc.MediaAnual == nil || disc.MediaAnual.String() != "6.9" {
			t.Fatalf("média anual do boletim: %v", disc.MediaAnual)
		}
		if len(disc.Modalidades) != 4 || disc.Modalidades[1] != "notas" || disc.Modalidades[2] != "mista" || disc.Modalidades[0] != "objetivos" {
			t.Errorf("modalidades: %v", disc.Modalidades)
		}
		if disc.MemoriaNotas[0] != nil {
			t.Errorf("o período por objetivos não tem memória de notas: %+v", disc.MemoriaNotas[0])
		}
		m := disc.MemoriaNotas[1]
		if m == nil || m.Modalidade != "notas" || len(m.Instrumentos) != 3 || m.PercentualNotas == nil || m.PercentualNotas.String() != "62" ||
			m.InstrumentosAvaliados != 3 || m.InstrumentosAplicados != 3 || m.Pesos != nil || m.ParcelaObjetivos != nil {
			t.Fatalf("memória do 2º período: %+v", m)
		}
		if i := m.Instrumentos[0]; i.Referencia != "P1" || i.Valor.String() != "7" || i.ValorMaximo.String() != "10" || i.Peso.String() != "2" ||
			i.Situacao != "nota" || i.Percentual.String() != "70" || !i.Entra {
			t.Errorf("instrumento P1: %+v", i)
		}
		mi := disc.MemoriaNotas[2]
		if mi == nil || mi.Modalidade != "mista" || mi.Pesos == nil || mi.Pesos.Objetivos.String() != "0.5" || mi.ParcelaObjetivos == nil ||
			mi.ParcelaObjetivos.String() != "8.3" || mi.PercentualNotas.String() != "37.5" || mi.ComposicaoReduzida {
			t.Errorf("memória da mista: %+v", mi)
		}
		// O aluno sem avaliação: instrumentos pendentes, sem percentual.
		sem := f.disciplinaDoBoletim(f.boletimDe(e)).MemoriaNotas[1]
		if sem == nil || sem.PercentualNotas != nil || sem.Instrumentos[0].Situacao != "pendente" || sem.Instrumentos[0].Entra {
			t.Errorf("memória do aluno sem nota: %+v", sem)
		}

		var html strings.Builder
		f.ok(boletim.GerarHTML(dados, &html))
		for _, quer := range []string{"Memória de cálculo das notas", "Matemática, 2º período, avaliação por notas:", "P1: 7 de 10 (peso 2)",
			"Percentual das notas: 62,0% (3 de 3 instrumentos avaliados).", "Matemática, 3º período, avaliação mista (objetivos e notas):",
			"Mista: objetivos com nota 8,3 (peso 0,5) e notas (peso 0,5)."} {
			if !strings.Contains(html.String(), quer) {
				t.Errorf("o HTML do boletim não tem %q", quer)
			}
		}
	})

	t.Run("CT-M9-48 período fechado por notas: a nota certa, lida só de nota_fechada", func(t *testing.T) {
		// Elisa e Fábio não fizeram as provas do 2º período: dispensados. Fecha o período.
		p1, p2, p3 := f.instrumentosDoPeriodo(1)
		var alt []notas.AlteracaoNota
		for _, a := range f.alunos[1:] {
			alt = append(alt, dispensa(p1, a), dispensa(p2, a), dispensa(p3, a))
		}
		_, err := f.lancar(f.laura, 1, alt...)
		f.ok(err)
		fech, err := f.fechar(1)
		f.ok(err)
		if l := f.notasFechadas(fech.ID)[d.ID]; sv(l.nota) != "6.20" {
			t.Fatalf("nota congelada: %+v", l)
		}
		c := f.celulaDe(f.quadroDaTurma(), d)
		if got := notasDaCelula(c); !igualTextos(got, []string{"7.4", "6.2", "6", "8"}) {
			t.Fatalf("o período fechado por notas não pode sair \"—\": %v", got)
		}
		if c.MediaAnual == nil || c.MediaAnual.String() != "6.9" || c.Periodos[1].Aberto || c.Periodos[1].Modalidade != "notas" ||
			c.Periodos[1].InstrumentosAvaliados != 3 || c.Periodos[1].InstrumentosAplicados != 3 {
			t.Errorf("célula do fechado: %+v média %v", c.Periodos[1], c.MediaAnual)
		}
		// A derrapagem do dado vivo não muda o período fechado: a nota e o percentual vêm do congelado.
		_, err = f.banco.Pool.Exec(ctx, `UPDATE nota_lancada SET valor = 1 WHERE aluno_id = $1`, d.ID)
		f.ok(err)
		c = f.celulaDe(f.quadroDaTurma(), d)
		if got := notasDaCelula(c); got[1] != "6.2" {
			t.Errorf("a nota do período fechado vem de nota_fechada: %v", got)
		}
		if m := f.disciplinaDoBoletim(f.boletimDe(d)).MemoriaNotas[1]; m.PercentualNotas == nil || m.PercentualNotas.String() != "62" || m.InstrumentosAvaliados != 3 {
			t.Errorf("o percentual da memória do fechado vem do congelado: %+v", m)
		}
	})
}

// instrumentosDoPeriodo devolve os três instrumentos de periodoPor, na ordem de cadastro.
func (f *fixtura) instrumentosDoPeriodo(periodo int) (p1, p2, p3 uuid.UUID) {
	f.t.Helper()
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[periodo])
	f.ok(err)
	return g.Instrumentos[0].ID, g.Instrumentos[1].ID, g.Instrumentos[2].ID
}

// O painel e a grade de objetivos leem a mesma apuração: a nota do período por notas aparece; na mista, a grade de
// objetivos traz a nota composta e a parcela dos objetivos.
func TestPainelEGradeDeObjetivosPorModalidade(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	f.montaCTM9_12()

	// Painel do 2º período (por notas): a média da disciplina é a do quadro.
	pn := painel.Novo(aplicacao.ArmazemPainel{Banco: f.banco}, quadro.Novo(aplicacao.ArmazemQuadro{Banco: f.banco}))
	r, err := pn.Resumo(ctx, f.turma, f.per[1], f.laura)
	f.ok(err)
	var media *string
	for _, dm := range r.Disciplinas {
		if dm.ID == f.mat && dm.Media != nil {
			s := dm.Media.String()
			media = &s
		}
	}
	if media == nil || *media != "6.2" {
		t.Errorf("média do painel no período por notas: %v", textoDe(media))
	}

	// Grade de objetivos da mista (3º período): nota composta 6,0 e parcela dos objetivos 8,3.
	g, err := f.ava.ListarAvaliacoes(ctx, f.laura, f.turma, f.mat, f.per[2])
	f.ok(err)
	if g.Modalidade != "mista" {
		t.Errorf("modalidade da grade: %q", g.Modalidade)
	}
	var davi *dominio.NotaAluno
	for i := range g.NotasPorAluno {
		if g.NotasPorAluno[i].AlunoID == d.ID {
			davi = &g.NotasPorAluno[i]
		}
	}
	if davi == nil || davi.Nota == nil || davi.Nota.String() != "6" || davi.ParcelaObjetivos == nil || davi.ParcelaObjetivos.String() != "8.3" {
		t.Fatalf("nota do Davi na grade da mista: %+v", davi)
	}
	// O PUT /avaliacoes da mista responde com a nota composta, e não só a dos objetivos.
	objs := g.Objetivos
	res, err := f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[2],
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[11].ID, AlunoID: d.ID, Estado: dominio.EstadoA}}})
	f.ok(err)
	if res.Modalidade != "mista" {
		t.Errorf("modalidade da resposta: %q", res.Modalidade)
	}
	// 11 em 12 objetivos (91,7%) com a prova 37,5%: (11/12 + 3/8) ÷ 2 = 31/48 = 64,6% → 6,5 (nota composta).
	for _, n := range res.NotasPorAluno {
		if n.AlunoID == d.ID && (n.Nota == nil || n.Nota.String() != "6.5" || n.ParcelaObjetivos == nil || n.ParcelaObjetivos.String() != "9.2") {
			t.Errorf("resposta do PUT para o Davi: %+v", n)
		}
	}
	// Grade do período por notas: só leitura, com a nota composta de notas.
	gn, err := f.ava.ListarAvaliacoes(ctx, f.laura, f.turma, f.mat, f.per[1])
	f.ok(err)
	if gn.Modalidade != "notas" {
		t.Errorf("modalidade da grade por notas: %q", gn.Modalidade)
	}
	for _, n := range gn.NotasPorAluno {
		if n.AlunoID == d.ID && (n.Nota == nil || n.Nota.String() != "6.2" || n.ParcelaObjetivos != nil) {
			t.Errorf("nota do Davi na grade por notas: %+v", n)
		}
	}
}

// CT-M9-50: a análise é só por objetivos. G3 e G6 de período por notas: "não se aplica"; os objetivos de período por
// notas ficam fora do alerta "objetivos críticos".
func TestAnaliseSoPorObjetivos(t *testing.T) {
	f := novaFixtura(t)
	// Nove alunos ativos: o alerta exige 8 alunos avaliados.
	for _, n := range []string{"Gabi", "Hugo", "Iris", "Jonas", "Lia", "Mauro"} {
		f.alunos = append(f.alunos, f.novoAluno(f.turma, n))
	}
	f.modalidade(1, "notas")
	f.modalidade(2, "mista", "0.5", "0.5")
	objsObjetivos := f.objetivos(0, 1)
	objsNotas := f.objetivos(1, 1)
	objsMista := f.objetivos(2, 1)

	// Objetivo crítico em cada período: 9 alunos avaliados, nenhum atingiu. No período por notas as avaliações vêm
	// direto do banco (o serviço as recusaria): o filtro é do alerta.
	for _, o := range append(append(objsObjetivos, objsNotas...), objsMista...) {
		for _, a := range f.alunos {
			_, err := f.banco.Pool.Exec(ctx, `INSERT INTO avaliacao (objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em)
				VALUES ($1, $2, 'NA', $3, now())`, o.ID, a.ID, f.laura.UsuarioID)
			f.ok(err)
		}
	}
	an := analise.Novo(aplicacao.ArmazemAnalise{Banco: f.banco})

	// G3.
	m, err := an.MatrizObjetivoAluno(ctx, f.turma, f.mat, f.per[1], f.laura)
	f.ok(err)
	if m.Modalidade != "notas" || len(m.Objetivos) != 0 || len(m.Celulas) != 0 {
		t.Errorf("CT-M9-50 G3 por notas: %+v", m)
	}
	for _, p := range []int{0, 2} {
		m, err = an.MatrizObjetivoAluno(ctx, f.turma, f.mat, f.per[p], f.laura)
		f.ok(err)
		if len(m.Objetivos) != 1 || len(m.Celulas) != 9 || m.Modalidade == "notas" {
			t.Errorf("G3 do período %d: %+v", p+1, m)
		}
	}

	// G6.
	cob, err := an.CoberturasPorDisciplina(ctx, f.turma, f.per[1], f.laura)
	f.ok(err)
	for _, c := range cob {
		if c.DisciplinaID == f.mat && (c.Modalidade != "notas" || c.Avaliados != 0 || c.Cadastrados != 0 || c.Cobertura != nil) {
			t.Errorf("CT-M9-50 G6 por notas: %+v", c)
		}
	}
	cob, err = an.CoberturasPorDisciplina(ctx, f.turma, f.per[2], f.laura)
	f.ok(err)
	for _, c := range cob {
		if c.DisciplinaID == f.mat && (c.Modalidade != "mista" || c.Cadastrados != 9 || c.Avaliados != 9) {
			t.Errorf("G6 da mista: %+v", c)
		}
	}
}

// A faixa da tabela de conversão vem do percentual composto do período (notas e mista), e não só dos objetivos.
func TestFaixaUsadaComNotasEMista(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET conversao = 'tabela',
		faixas_conversao = '[{"percentualDe":0,"nota":2},{"percentualDe":50,"nota":6},{"percentualDe":80,"nota":9}]' WHERE ano_letivo_id = $1`, f.ano.ID)
	f.ok(err)
	f.montaCTM9_12()
	disc := f.disciplinaDoBoletim(f.boletimDe(f.alunos[0]))
	if len(disc.FaixasUsadas) != 4 {
		t.Fatalf("faixas usadas: %v", disc.FaixasUsadas)
	}
	// 1º: 14/19 = 73,7% → faixa 1. 2º (notas): 62% → faixa 1. 3º (mista): 60,4% → faixa 1, e não a 2 dos objetivos
	// sozinhos (83,3%). 4º (notas): 80% → faixa 2, a borda de baixo.
	quer := []int{1, 1, 1, 2}
	for i, q := range quer {
		if disc.FaixasUsadas[i] == nil || *disc.FaixasUsadas[i] != q {
			t.Errorf("faixa do período %d: %v, esperava %d", i+1, disc.FaixasUsadas[i], q)
		}
	}
}

// CT-M9-48 (composição congelada no consumidor; revisão do bloco 3, Importante 2): o perfil tem a mista 0,5/0,5 como
// padrão e o vínculo não tem linha própria; o período fecha; a coordenação muda os pesos padrão para 0,3/0,7 (item de
// política, que o perfil travado aceita). A nota, a exata (que entra na média final), a memória e a modalidade do
// período continuam as congeladas. Trocar a composição congelada pela atual na apuração derruba este teste.
func TestApuracaoUsaAComposicaoCongelada(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	c := mustPerfil(t, f).Corpo
	c.Modalidades = &perfilavaliacao.ModalidadesDTO{Permitidas: []string{"objetivos", "notas", "mista"}, Padrao: "mista",
		PesosMista: perfilavaliacao.PesosMistaDTO{Objetivos: perfilavaliacao.NovoNumero(dec("0.5")), Notas: perfilavaliacao.NovoNumero(dec("0.5"))}}
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)
	if n := f.contar(`SELECT count(*) FROM modalidade_periodo`); n != 0 {
		t.Fatalf("o vínculo não tem linha própria: %d", n)
	}
	// Davi: 1 objetivo atingido (100%) e prova 7/10 (70%) → (1 + 0,7) ÷ 2 = 85% → 8,5. Os outros dois alunos: o mesmo.
	objs := f.objetivos(0, 1)
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	for _, a := range f.alunos {
		f.avaliar(0, objs, a, 1)
		_, err = f.lancar(f.laura, 0, nota(p1, a, "7"))
		f.ok(err)
	}
	fech, err := f.fechar(0)
	f.ok(err)
	if l := f.notasFechadas(fech.ID)[d.ID]; sv(l.nota) != "8.50" {
		t.Fatalf("nota congelada: %+v", l)
	}

	// A administração muda os pesos padrão para 0,3/0,7: a exata refeita com eles seria 0,3 + 0,49 = 79% → 7,9.
	c = mustPerfil(t, f).Corpo
	c.Modalidades.PesosMista.Objetivos = perfilavaliacao.NovoNumero(dec("0.3"))
	c.Modalidades.PesosMista.Notas = perfilavaliacao.NovoNumero(dec("0.7"))
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)

	cel := f.celulaDe(f.quadroDaTurma(), d)
	if got := notasDaCelula(cel); got[0] != "8.5" {
		t.Errorf("a nota exibida do período fechado: %v", got)
	}
	if cel.MediaAnual == nil || cel.MediaAnual.String() != "8.5" {
		t.Errorf("a média final parte da exata congelada (8,5), e não da refeita com 0,3/0,7 (7,9): %v", cel.MediaAnual)
	}
	disc := f.disciplinaDoBoletim(f.boletimDe(d))
	if disc.MediaAnual == nil || disc.MediaAnual.String() != "8.5" {
		t.Errorf("média anual do boletim: %v", disc.MediaAnual)
	}
	if disc.Modalidades[0] != "mista" {
		t.Errorf("modalidade do período fechado: %v", disc.Modalidades)
	}
	m := disc.MemoriaNotas[0]
	if m == nil || m.Pesos == nil || m.Pesos.Objetivos.String() != "0.5" || m.Pesos.Notas.String() != "0.5" {
		t.Errorf("a memória diz os pesos congelados 0,5/0,5: %+v", m)
	}

	// ComposicaoDoPeriodo, ramo fechado (revisão, Menor 1): a modalidade do período fechado é a congelada. Com o padrão do
	// perfil adulterado por baixo (só o banco consegue), a efetiva diria "objetivos"; a análise segue a congelada.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET modalidade_padrao = 'objetivos' WHERE ano_letivo_id = $1`, f.ano.ID)
	f.ok(err)
	an := analise.Novo(aplicacao.ArmazemAnalise{Banco: f.banco})
	cob, err := an.CoberturasPorDisciplina(ctx, f.turma, f.per[0], f.laura)
	f.ok(err)
	achou := false
	for _, x := range cob {
		if x.DisciplinaID == f.mat {
			achou = true
			if x.Modalidade != "mista" {
				t.Errorf("a modalidade do período fechado vem do congelado: %q", x.Modalidade)
			}
		}
	}
	if !achou {
		t.Error("sem Matemática na cobertura")
	}
}

// CT-M9-48 (revisão do bloco 3, Menor 4): o HTML do boletim de uma turma só por objetivos não ganha o bloco da memória
// das notas (a guarda do template não pode abrir o bloco vazio).
func TestBoletimHTMLSoPorObjetivosSemBlocoDeNotas(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	f.avaliar(0, f.objetivos(0, 4), d, 3)
	var html strings.Builder
	f.ok(boletim.GerarHTML(f.boletimDe(d), &html))
	for _, nao := range []string{"memoria-notas", "Memória de cálculo das notas"} {
		if strings.Contains(html.String(), nao) {
			t.Errorf("o boletim só por objetivos não pode ter %q", nao)
		}
	}
	if !strings.Contains(html.String(), "Frequência anual") {
		t.Error("o boletim não foi gerado")
	}
}
