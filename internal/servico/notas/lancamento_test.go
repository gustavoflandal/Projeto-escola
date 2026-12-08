package notas_test

import (
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/notas"
)

// prepara o período 0 de Matemática no 7ºA como "notas" e cadastra P1 (peso 2, máximo 10), P2 (peso 1, máximo
// 10) e P3 (peso 2, máximo 100), as três com ausência fora.
func (f *fixtura) periodoPorNotas() (p1, p2, p3 uuid.UUID) {
	f.t.Helper()
	f.modalidade(0, "notas")
	return f.instrumento(0, "P1", "2", "10", "fora"), f.instrumento(0, "P2", "1", "10", "fora"), f.instrumento(0, "P3", "2", "100", "fora")
}

// CT-M9-43 (CT-35, CT-32): o lote é tudo ou nada e idempotente.
func TestLoteNotasTransacional(t *testing.T) {
	f := novaFixtura(t)
	p1, p2, _ := f.periodoPorNotas()
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]

	// Cinco itens com um 10,5 num instrumento de máximo 10: nada é gravado, nada é auditado, o perfil não trava.
	_, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"), nota(p1, g, "6"), nota(p2, d, "9"), nota(p2, e, "10.5"))
	erro := quer(t, "CT-M9-43 lote com 10,5", err, dominio.TipoRegraViolada, "NOTA_ACIMA_DO_MAXIMO")
	if erro != nil {
		if erro.Campos["alteracoes.4.valor"] != "O máximo deste instrumento é 10,0." {
			t.Errorf("a mensagem deve trazer o limite: %v", erro.Campos)
		}
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("CT-M9-43 nada gravado, e há %d linhas", n)
	}
	if n := f.auditorias("nota_lancada", dominio.AcaoCadastro); n != 0 {
		t.Errorf("CT-M9-43 nada auditado, e há %d registros", n)
	}
	if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`); n != 0 {
		t.Errorf("o lote recusado não trava o perfil")
	}

	// O lote correto grava os cinco e audita cada um, com o aluno.
	r, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"), nota(p1, g, "6"), nota(p2, d, "9"), nota(p2, e, "10"))
	f.ok(err)
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 5 {
		t.Fatalf("CT-M9-43 gravadas: %d", n)
	}
	if n := f.auditorias("nota_lancada", dominio.AcaoCadastro); n != 5 {
		t.Fatalf("CT-M9-43 auditorias de cadastro: %d", n)
	}
	if n := f.contar(`SELECT count(*) FROM auditoria WHERE entidade = 'nota_lancada' AND cardinality(alunos_ids) = 1`); n != 5 {
		t.Errorf("a auditoria da nota guarda o aluno (só por id): %d", n)
	}
	if len(r.MediasPorAluno) != 3 || len(r.MediaPorInstrumento) != 2 {
		t.Errorf("a resposta traz as médias dos afetados: %d alunos, %d instrumentos", len(r.MediasPorAluno), len(r.MediaPorInstrumento))
	}

	// Reenvio igual: nenhuma auditoria nova (CT-32).
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7.0"), nota(p1, e, "8"), nota(p2, e, "10"))
	f.ok(err)
	if n := f.auditorias("nota_lancada", dominio.AcaoCadastro) + f.auditorias("nota_lancada", dominio.AcaoAlteracao); n != 5 {
		t.Errorf("CT-M9-43 o reenvio igual não audita: %d", n)
	}

	// Alterar grava e audita o valor anterior e o novo.
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7.5"))
	f.ok(err)
	antes, depois := f.ultimaAuditoria("nota_lancada", dominio.AcaoAlteracao)
	if antes["valor"] != "7" || depois["valor"] != "7.5" || antes["ausente"] != false || depois["instrumentoId"] != p1.String() {
		t.Errorf("auditoria da alteração:\n antes  %v\n depois %v", antes, depois)
	}

	// Limpar apaga a linha e audita o valor anterior.
	_, err = f.lancar(f.laura, 0, limpar(p1, d))
	f.ok(err)
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 4 {
		t.Errorf("CT-M9-43 limpar apaga a linha: %d", n)
	}
	antes, depois = f.ultimaAuditoria("nota_lancada", dominio.AcaoExclusao)
	if antes["valor"] != "7.5" || depois != nil {
		t.Errorf("auditoria de limpar:\n antes  %v\n depois %v", antes, depois)
	}
	// Limpar célula que já está pendente: nada a fazer.
	_, err = f.lancar(f.laura, 0, limpar(p1, d))
	f.ok(err)
	if n := f.auditorias("nota_lancada", dominio.AcaoExclusao); n != 1 {
		t.Errorf("limpar o que já está vazio não audita: %d", n)
	}
}

// Formato do lote (400): lista vazia, situação dupla, valor que não é número, par repetido.
func TestLoteNotasFormato(t *testing.T) {
	f := novaFixtura(t)
	p1, _, _ := f.periodoPorNotas()
	d := f.alunos[0]

	_, err := f.lancar(f.laura, 0)
	if e := quer(t, "lista vazia", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["alteracoes"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	dupla := nota(p1, d, "7")
	dupla.Ausente = true
	_, err = f.lancar(f.laura, 0, dupla)
	if e := quer(t, "valor e ausente", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["alteracoes.0.valor"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	ambas := ausente(p1, d)
	ambas.Dispensado = true
	_, err = f.lancar(f.laura, 0, ambas)
	quer(t, "ausente e dispensado", err, dominio.TipoValidacao, "DADOS_INVALIDOS")

	invalida := notas.AlteracaoNota{InstrumentoID: p1, AlunoID: d.ID, Valor: &dominio.NotaTexto{Invalida: true}}
	_, err = f.lancar(f.laura, 0, invalida)
	quer(t, "valor que não é número", err, dominio.TipoValidacao, "DADOS_INVALIDOS")

	_, err = f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, d, "8"))
	if e := quer(t, "par repetido", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["alteracoes.1.alunoId"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}

	// Valor negativo e valor com mais de duas casas: 400 no campo (RF-NOT-06). 7,255 não pode virar 7,26.
	_, err = f.lancar(f.laura, 0, nota(p1, d, "-1"))
	if e := quer(t, "negativo", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["alteracoes.0.valor"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7.255"))
	if e := quer(t, "CT-M9-06 7,255 tem casas demais", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["alteracoes.0.valor"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 0 {
		t.Errorf("nada foi gravado: %d", n)
	}
	// 7,25 (duas casas) e o máximo exato valem.
	if _, err = f.lancar(f.laura, 0, nota(p1, d, "7.25"), nota(p1, f.alunos[1], "10")); err != nil {
		t.Errorf("7,25 e o máximo valem: %v", err)
	}
	if v := f.contar(`SELECT count(*) FROM nota_lancada WHERE valor = 7.25`); v != 1 {
		t.Errorf("o 7,25 foi gravado como 7,25: %d", v)
	}

	// Instrumento de outro vínculo ou desativado: 422.
	outro := f.instrumentoDeLP(0)
	_, err = f.lancar(f.laura, 0, nota(outro, d, "5"))
	quer(t, "instrumento de outra disciplina", err, dominio.TipoRegraViolada, "INSTRUMENTO_FORA_DO_CONTEXTO")
	_, err = f.svc.EditarInstrumento(ctx, f.laura, p1, notas.EditarInstrumentoReq{Ativo: ptr(false)})
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(p1, d, "5"))
	quer(t, "instrumento desativado", err, dominio.TipoRegraViolada, "INSTRUMENTO_FORA_DO_CONTEXTO")
}

func ptr[T any](v T) *T { return &v }

// instrumentoDeLP cadastra um instrumento de Língua Portuguesa (Otávio) no período, que também é por notas.
func (f *fixtura) instrumentoDeLP(periodo int) uuid.UUID {
	f.t.Helper()
	_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.lp, alteracaoModalidade(f.per[periodo], "notas"))
	f.ok(err)
	i, err := f.svc.CriarInstrumento(ctx, f.otavio, f.turma, novoInstrumento(f.lp, f.per[periodo], "L1", "1", "10", "fora", f.dataNoPeriodo(periodo)))
	f.ok(err)
	return i.ID
}

// CT-M9-44: qualquer lançamento trava o perfil do ano, com auditoria; depois a modalidade padrão não muda.
func TestPrimeiroLancamentoTravaPerfil(t *testing.T) {
	casos := []struct {
		nome       string
		politica   string
		lancamento func(i uuid.UUID, a dominio.Aluno) notas.AlteracaoNota
	}{
		{"CT-M9-44 (a) o primeiro valor", "fora", func(i uuid.UUID, a dominio.Aluno) notas.AlteracaoNota { return nota(i, a, "7") }},
		{"CT-M9-44 (b) a primeira ausência sozinha, política fora", "fora", ausente},
		{"CT-M9-44 (b) a primeira ausência sozinha, política zero", "zero", ausente},
		{"CT-M9-44 (c) a primeira dispensa sozinha", "fora", dispensa},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t)
			f.modalidade(0, "notas")
			i := f.instrumento(0, "P1", "1", "10", c.politica)
			if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`); n != 0 {
				t.Fatalf("antes do lançamento o perfil está destravado")
			}
			// Limpar uma célula vazia não é lançamento.
			_, err := f.lancar(f.laura, 0, limpar(i, f.alunos[0]))
			f.ok(err)
			if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`); n != 0 {
				t.Fatalf("limpar a célula vazia não trava o perfil")
			}
			_, err = f.lancar(f.laura, 0, c.lancamento(i, f.alunos[0]))
			f.ok(err)
			if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`); n != 1 {
				t.Fatalf("o lançamento deve travar o perfil")
			}
			_, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
			if depois["motivo"] != "primeiro_lancamento_de_nota" || depois["travadoEm"] == nil {
				t.Errorf("auditoria da trava: %v", depois)
			}

			// Mudar a modalidade padrão agora é recusado.
			p := mustPerfil(t, f)
			corpo := p.Corpo
			corpo.Modalidades.Padrao = "notas"
			_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, corpo)
			quer(t, "padrão depois da trava", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
		})
	}
}

// Os valores que o serviço devolve vêm do pacote calculo (CT-M9-01 e CT-M9-04): nota, percentual, memória.
func TestMediasDoLancamento(t *testing.T) {
	f := novaFixtura(t)
	p1, p2, p3 := f.periodoPorNotas()
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]

	// CT-M9-01: (7/10×2 + 8/10×1 + 45/100×2) ÷ 5 = 31/50 → 6,2.
	r, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p2, d, "8"), nota(p3, d, "45"))
	f.ok(err)
	m := mediaDe(t, r, d)
	if txt(m.Nota) != "6.2" || txt(m.Percentual) != "62.0" || m.InstrumentosAvaliados != 3 || m.InstrumentosPendentes != 0 || m.FaixaUsada != nil {
		t.Errorf("CT-M9-01 média do Davi: %+v", m)
	}
	if m.ParcelaObjetivos != nil || m.ParcelaNotas == nil || txt(m.ParcelaNotas.Nota) != "6.2" {
		t.Errorf("parcelas na modalidade notas: %+v %+v", m.ParcelaObjetivos, m.ParcelaNotas)
	}
	if len(m.Memoria) != 3 || m.Memoria[0].Situacao != "avaliado" || txt(m.Memoria[0].Percentual) != "70.0" || !m.Memoria[0].Entra {
		t.Errorf("memória de cálculo: %+v", m.Memoria)
	}

	// CT-M9-04: ausência fora, ausência zero, dispensa e pendente. P1 e P2 aplicados para todos.
	r, err = f.lancar(f.laura, 0, nota(p1, e, "7"), ausente(p2, e), dispensa(p3, e))
	f.ok(err)
	me := mediaDe(t, r, e)
	// só P1 entra (7/10): 7,0; a ausência com política fora e a dispensa ficam fora; P3 já é aplicado por Davi.
	if txt(me.Nota) != "7" || me.Ausencias != 1 || me.Dispensas != 1 || me.InstrumentosAvaliados != 1 {
		t.Errorf("CT-M9-04 Elisa: %+v", me)
	}
	sit := map[string]string{}
	for _, mem := range me.Memoria {
		sit[mem.InstrumentoID.String()] = mem.Situacao
	}
	if sit[p1.String()] != "avaliado" || sit[p2.String()] != "ausente_fora" || sit[p3.String()] != "dispensado" {
		t.Errorf("situações da memória: %v", sit)
	}
	// Fábio nada lançado: todos pendentes, nota nula (nunca zero).
	r, err = f.lancar(f.laura, 0, limpar(p1, g))
	f.ok(err)
	if len(r.MediasPorAluno) != 0 {
		t.Errorf("limpar célula vazia não afeta ninguém: %+v", r.MediasPorAluno)
	}
	grade, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	var mg notas.MediaAluno
	for _, x := range grade.MediasPorAluno {
		if x.AlunoID == g.ID {
			mg = x
		}
	}
	if mg.Nota != nil || mg.InstrumentosPendentes != 3 || mg.InstrumentosAvaliados != 0 {
		t.Errorf("Fábio sem nada lançado: %+v", mg)
	}
	// Média da turma por instrumento, na escala do instrumento.
	var mp1 notas.MediaInstrumento
	for _, x := range grade.MediaPorInstrumento {
		if x.InstrumentoID == p1 {
			mp1 = x
		}
	}
	if txt(mp1.Media) != "7.0" || mp1.Lancados != 2 || mp1.Pendentes != 1 || !mp1.Aplicado {
		t.Errorf("média do P1: %+v", mp1)
	}
	if len(grade.Lancamentos) != 6 || len(grade.Alunos) != 3 || len(grade.Instrumentos) != 3 || grade.Composicao.Modalidade != "notas" {
		t.Errorf("grade: %d lançamentos, %d alunos, %d instrumentos, %+v", len(grade.Lancamentos), len(grade.Alunos), len(grade.Instrumentos), grade.Composicao)
	}
}

// CT-M9-18 / CT-M9-04: ausência com política zero entra como 0 (de instrumento aplicado); instrumento sem nota
// nenhuma fica fora do cálculo de todos.
func TestAusenciaComPoliticaZero(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "zero")
	p2 := f.instrumento(0, "P2", "1", "10", "zero")
	d, e := f.alunos[0], f.alunos[1]

	// Só ausências: o instrumento não é aplicado e ninguém recebe zero.
	r, err := f.lancar(f.laura, 0, ausente(p1, d), ausente(p1, e))
	f.ok(err)
	if m := mediaDe(t, r, d); m.Nota != nil || m.InstrumentosAvaliados != 0 {
		t.Errorf("CT-M9-18 instrumento sem nota não vale zero: %+v", m)
	}
	// Com a nota de Davi no P1, Elisa ausente passa a valer 0.
	r, err = f.lancar(f.laura, 0, nota(p1, d, "8"), nota(p2, d, "6"))
	f.ok(err)
	if m := mediaDe(t, r, e); txt(m.Nota) != "0" || m.InstrumentosAvaliados != 1 {
		t.Errorf("CT-M9-05c ausência zero: %+v", m)
	}
	if m := mediaDe(t, r, d); txt(m.Nota) != "7" {
		t.Errorf("Davi (8 + 6) ÷ 2: %+v", m)
	}
}

// A mista aceita os dois lançamentos: o lançamento de notas passa, e a resposta traz as duas parcelas.
func TestLancamentoNaMista(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "mista", "0.5", "0.5")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}}})
	f.ok(err)
	d := f.alunos[0]
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0],
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: objs[0].ID, AlunoID: d.ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: objs[1].ID, AlunoID: d.ID, Estado: dominio.EstadoNA}}})
	f.ok(err)
	// objetivos 1/2 = 50% e notas 70%: (0,5 + 0,7) ÷ 2 = 60% → 6,0
	r, err := f.lancar(f.laura, 0, nota(i, d, "7"))
	f.ok(err)
	m := mediaDe(t, r, d)
	if txt(m.Nota) != "6" || txt(m.Percentual) != "60.0" || m.ParcelaObjetivos == nil || txt(m.ParcelaObjetivos.Nota) != "5" ||
		txt(m.ParcelaNotas.Nota) != "7" || m.ComposicaoReduzida {
		t.Errorf("CT-M9-07 mista: %+v %+v %+v", m, m.ParcelaObjetivos, m.ParcelaNotas)
	}
	// Elisa sem objetivo avaliado: a mista fica só com as notas, e a composição é reduzida (CT-M9-09).
	r, err = f.lancar(f.laura, 0, nota(i, f.alunos[1], "8"))
	f.ok(err)
	if m := mediaDe(t, r, f.alunos[1]); txt(m.Nota) != "8" || !m.ComposicaoReduzida {
		t.Errorf("CT-M9-09 composição reduzida: %+v", m)
	}
}

// CT-M9-42: o lançamento de notas num período por objetivos é recusado.
func TestLancamentoIncompativel(t *testing.T) {
	f := novaFixtura(t)
	// período 0 vale a padrão (objetivos); não há instrumento, mas a modalidade é conferida antes.
	_, err := f.lancar(f.laura, 0, nota(f.alunos[0].ID, f.alunos[0], "7"))
	quer(t, "CT-M9-42 notas em período por objetivos", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
	_, err = f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	quer(t, "grade de notas em período por objetivos", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P1", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer(t, "instrumento em período por objetivos", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
}
