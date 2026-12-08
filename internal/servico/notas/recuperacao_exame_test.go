package notas_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfilavaliacao"
)

// Recuperação do período e exame final (M9b, T18; contrato do M9, 3.9, 3.10 e 9.7). Os testes ficam neste pacote porque
// usam a fixtura da avaliação por notas.

func (f *fixtura) exames() *exame.Servico {
	return exame.Novo(aplicacao.ArmazemExames{Banco: f.banco})
}

// perfilM9b grava a política da recuperação e do exame no perfil do ano, como administrador.
func (f *fixtura) perfilM9b(rec *perfilavaliacao.RecuperacaoDTO, ex *perfilavaliacao.ExameDTO) {
	f.t.Helper()
	p, err := f.perf.Obter(ctx, f.admin, f.ano.ID)
	f.ok(err)
	c := p.Corpo
	if rec != nil {
		c.Recuperacao = rec
	}
	if ex != nil {
		c.Exame = ex
	}
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	f.ok(err)
}

func recDTO(forma, elegib string) *perfilavaliacao.RecuperacaoDTO {
	return &perfilavaliacao.RecuperacaoDTO{Periodo: ptr(forma), Elegibilidade: ptr(elegib),
		Pesos: &perfilavaliacao.PesosRecuperacaoDTO{Periodo: ptr(1), Recuperacao: ptr(1)}}
}

func exDTO(oport int, forma string, nota *string) *perfilavaliacao.ExameDTO {
	x := &perfilavaliacao.ExameDTO{Oportunidades: ptr(oport), NotaFinal: ptr(forma),
		Pesos: &perfilavaliacao.PesosExameDTO{Media: ptr(1), Exame: ptr(1)}}
	if nota != nil {
		x.NotaAprovacao = perfilavaliacao.NovoNumero(dec(*nota))
	}
	return x
}

// recuperacao cadastra uma recuperação de Matemática no 7ºA, como Laura, no período indicado.
func (f *fixtura) recuperacao(periodo int, ref, peso, maximo string) (uuid.UUID, error) {
	f.t.Helper()
	req := novoInstrumento(f.mat, f.per[periodo], ref, peso, maximo, "fora", f.dataNoPeriodo(periodo))
	req.Tipo = "recuperacao"
	i, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
	if err != nil {
		return uuid.Nil, err
	}
	return i.ID, nil
}

// exameInstr cadastra o exame de Matemática na oportunidade, em fevereiro do ano seguinte.
func (f *fixtura) exameInstr(oport int) (uuid.UUID, error) {
	f.t.Helper()
	req := notas.NovoInstrumentoReq{DisciplinaID: f.mat, Tipo: "exame", Descricao: "Exame final", ValorMaximo: *texto("10"),
		Data: dominio.NovaData(2027, 2, 10), PoliticaAusencia: "fora", Oportunidade: ptr(oport)}
	i, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
	if err != nil {
		return uuid.Nil, err
	}
	return i.ID, nil
}

func (f *fixtura) lancarExame(ator dominio.Ator, alteracoes ...notas.AlteracaoNota) (*exame.ResultadoLancamento, error) {
	return f.exames().Lancar(ctx, ator, exame.LancarExamesReq{TurmaID: f.turma, DisciplinaID: f.mat, Alteracoes: alteracoes})
}

func (f *fixtura) consultarExames() *exame.Exames {
	f.t.Helper()
	r, err := f.exames().Consultar(ctx, f.laura, f.turma, f.mat)
	f.ok(err)
	return r
}

// fecharTudo fecha os quatro períodos de Matemática (os três últimos, por objetivos e sem nenhum objetivo).
func (f *fixtura) fecharTudo() {
	f.t.Helper()
	for p := 0; p < 4; p++ {
		_, err := f.fechar(p)
		f.ok(err)
	}
}

// anoPorNotas prepara o 1º período por notas com a prova P1 (peso 1, máximo 10): Davi 4,0, Elisa 6,5 e Fábio 9,0.
func (f *fixtura) anoPorNotas() uuid.UUID {
	f.t.Helper()
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(p1, f.alunos[0], "4"), nota(p1, f.alunos[1], "6.5"), nota(p1, f.alunos[2], "9"))
	f.ok(err)
	return p1
}

func mediaNaGrade(f *fixtura, periodo int, aluno dominio.Aluno) notas.MediaAluno {
	f.t.Helper()
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[periodo])
	f.ok(err)
	for _, m := range g.MediasPorAluno {
		if m.AlunoID == aluno.ID {
			return m
		}
	}
	f.t.Fatalf("sem média de %s", aluno.Nome)
	return notas.MediaAluno{}
}

// CT-M9-63: o lançamento da recuperação.
func TestRecuperacaoLancamento(t *testing.T) {
	f := novaFixtura(t)
	d, e := f.alunos[0], f.alunos[1]
	p1 := f.anoPorNotas()

	t.Run("CT-M9-63 forma nenhuma: RECUPERACAO_DESLIGADA", func(t *testing.T) {
		_, err := f.recuperacao(0, "R1", "1", "10")
		quer(t, "forma nenhuma", err, dominio.TipoRegraViolada, "RECUPERACAO_DESLIGADA")
	})

	f.perfilM9b(recDTO("substitutiva", "todos"), nil)

	t.Run("CT-M9-63 período por objetivos: MODALIDADE_INCOMPATIVEL (D-94 A)", func(t *testing.T) {
		req := novoInstrumento(f.mat, f.per[1], "R1", "1", "10", "fora", f.dataNoPeriodo(1))
		req.Tipo = "recuperacao"
		_, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		quer(t, "objetivos", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
	})

	t.Run("CT-M9-63 política zero, exame com peso e data antes do período", func(t *testing.T) {
		req := novoInstrumento(f.mat, f.per[0], "R1", "1", "10", "zero", f.dataNoPeriodo(0))
		req.Tipo = "recuperacao"
		_, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		if e := quer(t, "política zero", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["politicaAusencia"] == "" {
			t.Errorf("campos: %v", e.Campos)
		}
		req = novoInstrumento(f.mat, f.per[0], "R1", "1", "10", "fora", dominio.NovaData(2026, 1, 5))
		req.Tipo = "recuperacao"
		_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		quer(t, "data antes do início", err, dominio.TipoRegraViolada, "DATA_FORA_DO_PERIODO")
	})

	// Data depois do fim do período: aceita (a recuperação costuma vir depois).
	req := novoInstrumento(f.mat, f.per[0], "R1", "1", "10", "fora", dominio.NovaData(2026, 5, 20))
	req.Tipo = "recuperacao"
	ri, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
	f.ok(err)
	r1 := ri.ID

	t.Run("CT-M9-63 dispensa: DADOS_INVALIDOS; ausência aceita e fora do cálculo", func(t *testing.T) {
		_, err := f.lancar(f.laura, 0, dispensa(r1, d))
		quer(t, "dispensa", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
		res, err := f.lancar(f.laura, 0, ausente(r1, d))
		f.ok(err)
		if m := mediaDe(t, res, d); txt(m.Nota) != "4" && txt(m.Nota) != "4.0" {
			t.Errorf("a ausência na recuperação não muda a nota: %s", txt(m.Nota))
		}
	})

	t.Run("recuperação substitutiva: 4,0 → 7,5 e a original fica", func(t *testing.T) {
		res, err := f.lancar(f.laura, 0, nota(r1, d, "7.5"))
		f.ok(err)
		m := mediaDe(t, res, d)
		if txt(m.Nota) != "7.5" || m.Recuperacao == nil || txt(m.Recuperacao.NotaSemRecuperacao) != "4" || !m.Recuperacao.Aplicada || m.Recuperacao.Forma != "substitutiva" {
			t.Errorf("nota %s, recuperação %+v", txt(m.Nota), m.Recuperacao)
		}
		if m.InstrumentosAplicados != 1 {
			t.Errorf("a recuperação não conta no \"N de M\": %d", m.InstrumentosAplicados)
		}
	})

	t.Run("a recuperação não gera NOTA_PENDENTE nem entra em instrumentosSemNota", func(t *testing.T) {
		pend := f.pendencias(0)
		if len(pend.PendenciasNotas) != 0 || len(pend.InstrumentosSemNota) != 0 {
			t.Errorf("pendências: %+v sem nota %+v", pend.PendenciasNotas, pend.InstrumentosSemNota)
		}
	})

	t.Run("CT-M9-63 elegibilidade (D-95): abaixo da aprovação", func(t *testing.T) {
		f.perfilM9b(recDTO("substitutiva", "abaixo_da_aprovacao"), nil)
		antes := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, r1)
		// Elisa tem 6,5 (aprovação 6,0): a recuperação dela é recusada, e nada do lote é gravado.
		_, err := f.lancar(f.laura, 0, nota(r1, d, "8"), nota(r1, e, "8"))
		erro := quer(t, "aluno acima da aprovação", err, dominio.TipoRegraViolada, "RECUPERACAO_NAO_APLICAVEL")
		if erro != nil && erro.Campos["alteracoes.1.alunoId"] == "" {
			t.Errorf("o campo é o do item: %v", erro.Campos)
		}
		if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, r1); n != antes {
			t.Errorf("nada do lote gravado: %d linhas, havia %d", n, antes)
		}
		// Quem tem 4,0 faz a recuperação. Um lote que baixa a P1 da Elisa de 6,5 para 5,0 e lança a recuperação dela
		// na mesma ida é aceito (a conferência usa a nota recalculada no lote).
		_, err = f.lancar(f.laura, 0, nota(p1, e, "5"), nota(r1, e, "8"))
		f.ok(err)
		// A Elisa volta a 6,5 e fica acima da aprovação: o cálculo ignora a recuperação dela, e limpar é aceito.
		res, err := f.lancar(f.laura, 0, nota(p1, e, "6.5"))
		f.ok(err)
		if m := mediaDe(t, res, e); m.Recuperacao == nil || m.Recuperacao.Elegivel || txt(m.Nota) != "6.5" {
			t.Errorf("acima da aprovação a recuperação não vale: %s %+v", txt(m.Nota), m.Recuperacao)
		}
		_, err = f.lancar(f.laura, 0, limpar(r1, e))
		f.ok(err)
	})

	t.Run("CT-M9-63 cópia com a forma nenhuma no destino: nada copiado", func(t *testing.T) {
		f.perfilM9b(recDTO("nenhuma", "todos"), nil)
		f.modalidade(1, "notas")
		_, err := f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, notas.CopiarInstrumentosReq{
			Origem:  notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0]},
			Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[1]}})
		quer(t, "cópia com recuperação desligada", err, dominio.TipoRegraViolada, "RECUPERACAO_DESLIGADA")
		if n := f.contar(`SELECT count(*) FROM instrumento WHERE periodo_id = $1`, f.per[1]); n != 0 {
			t.Errorf("nada copiado: %d", n)
		}
	})
}

// CT-M9-61: o fechamento congela a fração da melhor recuperação e a política do período.
func TestRecuperacaoCongelada(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	f.anoPorNotas()
	f.perfilM9b(recDTO("substitutiva", "todos"), nil)
	r1, err := f.recuperacao(0, "R1", "1", "10")
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(r1, d, "7.5"))
	f.ok(err)

	fech, err := f.fechar(0)
	f.ok(err)
	var recNum, recDen, notaNum, notaDen *string
	var notaGravada *string
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT recuperacao_numerador::text, recuperacao_denominador::text, notas_numerador::text,
		notas_denominador::text, nota::text FROM nota_fechada WHERE fechamento_id = $1 AND aluno_id = $2`, fech.ID, d.ID).
		Scan(&recNum, &recDen, &notaNum, &notaDen, &notaGravada))
	if sv(recNum) != "3" || sv(recDen) != "4" || sv(notaNum) != "2" || sv(notaDen) != "5" || sv(notaGravada) != "7.50" {
		t.Errorf("congelado: recuperação %s/%s, notas %s/%s, nota %s (esperava 3/4, 2/5, 7,5)", sv(recNum), sv(recDen), sv(notaNum), sv(notaDen), sv(notaGravada))
	}
	_, depois := f.ultimaAuditoria("fechamento", dominio.AcaoCadastro)
	rec, _ := depois["recuperacao"].(map[string]any)
	aplicadas, _ := rec["aplicadas"].([]any)
	if rec["forma"] != "substitutiva" || len(aplicadas) != 1 {
		t.Fatalf("a auditoria do fechamento traz a forma e os dois valores: %v", depois)
	}
	if a := aplicadas[0].(map[string]any); a["notaSemRecuperacao"] != "4" || a["nota"] != "7.5" || a["alunoId"] != d.ID.String() {
		t.Errorf("aplicada: %v", a)
	}

	// Mudar a política não muda o período fechado: o quadro continua com 7,5.
	f.perfilM9b(recDTO("media", "todos"), nil)
	c := f.celulaDe(f.quadroDaTurma(), d)
	if c.Notas[0] == nil || c.Notas[0].String() != "7.5" {
		t.Errorf("o período fechado não muda com a política: %v", c.Notas[0])
	}
	if c.Periodos[0].Recuperacao == nil || c.Periodos[0].Recuperacao.Forma != "substitutiva" || !c.Periodos[0].Recuperacao.Aplicada {
		t.Errorf("a etapa da recuperação vem do instantâneo: %+v", c.Periodos[0].Recuperacao)
	}

	// A paralela não congela fração de recuperação (a recuperação está dentro das notas).
	f2 := novaFixtura(t)
	f2.anoPorNotas()
	f2.perfilM9b(recDTO("paralela", "todos"), nil)
	rp, err := f2.recuperacao(0, "R1", "2", "10")
	f2.ok(err)
	_, err = f2.lancar(f2.laura, 0, nota(rp, f2.alunos[0], "7.5"))
	f2.ok(err)
	fech2, err := f2.fechar(0)
	f2.ok(err)
	f2.ok(f2.banco.Pool.QueryRow(ctx, `SELECT recuperacao_numerador::text FROM nota_fechada WHERE fechamento_id = $1 AND aluno_id = $2`,
		fech2.ID, f2.alunos[0].ID).Scan(&recNum))
	if recNum != nil {
		t.Errorf("a paralela não congela fração de recuperação: %s", sv(recNum))
	}
}

// CT-M9-60: o fluxo do exame.
func TestExameFluxo(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.anoPorNotas()

	t.Run("exame desligado no perfil: EXAME_DESLIGADO ao cadastrar", func(t *testing.T) {
		_, err := f.exameInstr(1)
		quer(t, "desligado", err, dominio.TipoRegraViolada, "EXAME_DESLIGADO")
	})
	f.perfilM9b(nil, exDTO(2, "nota_do_exame", nil))
	x1, err := f.exameInstr(1)
	f.ok(err)

	t.Run("cadastro: oportunidade acima do máximo, repetida, data no ano e peso", func(t *testing.T) {
		_, err := f.exameInstr(3)
		quer(t, "oportunidade 3", err, dominio.TipoRegraViolada, "OPORTUNIDADE_INVALIDA")
		_, err = f.exameInstr(1)
		quer(t, "repetida", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
		req := notas.NovoInstrumentoReq{DisciplinaID: f.mat, Tipo: "exame", Descricao: "x", ValorMaximo: *texto("10"),
			Data: dominio.NovaData(2026, 12, 1), Oportunidade: ptr(2)}
		_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		quer(t, "data dentro do ano", err, dominio.TipoRegraViolada, "DATA_FORA_DO_PERIODO")
		req.Data, req.Peso = dominio.NovaData(2027, 2, 1), *texto("1")
		_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		quer(t, "exame com peso", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
		req.Peso, req.PoliticaAusencia = *texto("0"), "zero"
		_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, req)
		quer(t, "exame com política zero", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	})

	t.Run("CT-M9-60 PERIODOS_ABERTOS", func(t *testing.T) {
		_, err := f.lancarExame(f.laura, nota(x1, d, "6.5"))
		quer(t, "períodos abertos", err, dominio.TipoRegraViolada, "PERIODOS_ABERTOS")
	})
	f.fecharTudo()

	t.Run("CT-M9-60 EXAME_NAO_APLICAVEL: aprovado na média e sem média", func(t *testing.T) {
		_, err := f.lancarExame(f.laura, nota(x1, e, "7"))
		quer(t, "Elisa aprovada na média (6,5)", err, dominio.TipoRegraViolada, "EXAME_NAO_APLICAVEL")
		_, err = f.lancarExame(f.laura, nota(x1, g, "7"))
		quer(t, "Fábio aprovado na média (9,0)", err, dominio.TipoRegraViolada, "EXAME_NAO_APLICAVEL")
		if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, x1); n != 0 {
			t.Errorf("nada gravado: %d", n)
		}
	})

	t.Run("CT-M9-60 dispensa é DADOS_INVALIDOS; o aluno reprovado aparece com a oportunidade 1 e 2", func(t *testing.T) {
		_, err := f.lancarExame(f.laura, dispensa(x1, d))
		quer(t, "dispensa", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
		lista := f.consultarExames()
		if len(lista.Alunos) != 1 || lista.Alunos[0].ID != d.ID || !lista.Alunos[0].Aplicavel ||
			len(lista.Alunos[0].ElegivelEm) != 2 || txt(lista.Alunos[0].MediaFinal) != "4" {
			t.Fatalf("só o Davi faz o exame, nas oportunidades 1 e 2: %+v", lista.Alunos)
		}
		if lista.Oportunidades != 2 || lista.PeriodosAbertos != 0 || lista.Regra.NotaFinal != "nota_do_exame" || len(lista.Instrumentos) != 1 {
			t.Errorf("regra e instrumentos: %+v", lista)
		}
	})

	t.Run("exame reprovado e depois aprovado na 2ª oportunidade", func(t *testing.T) {
		x2, err := f.exameInstr(2)
		f.ok(err)
		r, err := f.lancarExame(f.laura, nota(x1, d, "5"))
		f.ok(err)
		a := r.Alunos[0]
		if a.AprovadoEm != 0 || txt(a.NotaFinal) != "4" || len(a.ElegivelEm) != 2 {
			t.Errorf("sem aprovação a nota final continua a média: %+v", a)
		}
		r, err = f.lancarExame(f.laura, nota(x2, d, "6.5"))
		f.ok(err)
		a = r.Alunos[0]
		if a.AprovadoEm != 2 || txt(a.NotaFinal) != "6.5" {
			t.Errorf("aprovado na 2ª com 6,5: %+v", a)
		}
		// Quadro e boletim: nota final 6,5, média calculada 4,0 e o exame ao lado.
		c := f.celulaDe(f.quadroDaTurma(), d)
		if c.MediaAnual == nil || c.MediaAnual.String() != "6.5" || c.MediaCalculada == nil || c.MediaCalculada.String() != "4" ||
			c.Exame == nil || c.Exame.AprovadoEm != 2 {
			t.Errorf("quadro: anual %v calculada %v exame %+v resultado %s", c.MediaAnual, c.MediaCalculada, c.Exame, c.Resultado.Situacao)
		}
		bd := f.disciplinaDoBoletim(f.boletimDe(d))
		if bd.Exame == nil || bd.MediaAntesDoExame == nil || bd.MediaAntesDoExame.String() != "4" || bd.MediaAnual.String() != "6.5" {
			t.Errorf("boletim: %+v", bd)
		}
		var html strings.Builder
		f.ok(boletim.GerarHTML(f.boletimDe(d), &html))
		if !strings.Contains(html.String(), "Matemática, exame final: 5,0; 6,5 (aprovado na 2ª oportunidade)") {
			t.Errorf("o impresso traz o exame: %s", html.String())
		}
		// Corrigir a nota da 1ª depois da aprovação na 2ª, ou lançar na 2ª para quem já passou na 1ª: o aprovado na 1ª
		// não faz a 2ª.
		_, err = f.lancarExame(f.laura, nota(x1, d, "7"))
		f.ok(err) // a 1ª passa a aprovar: correção aceita
		_, err = f.lancarExame(f.laura, nota(x2, d, "8"))
		quer(t, "2ª para quem já aprovou na 1ª", err, dominio.TipoRegraViolada, "EXAME_NAO_APLICAVEL")
		// Limpar é sempre aceito, e é auditado com a oportunidade.
		_, err = f.lancarExame(f.laura, limpar(x2, d))
		f.ok(err)
		antes, _ := f.ultimaAuditoria("nota_lancada", dominio.AcaoExclusao)
		if antes["oportunidade"] != float64(2) || antes["valor"] != "6.5" {
			t.Errorf("auditoria de limpar o exame: %v", antes)
		}
	})
}

// CT-M9-64: a reabertura não apaga o exame.
func TestReaberturaDepoisDoExame(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	p1 := f.anoPorNotas()
	f.perfilM9b(nil, exDTO(1, "nota_do_exame", nil))
	x1, err := f.exameInstr(1)
	f.ok(err)
	f.fecharTudo()
	_, err = f.lancarExame(f.laura, nota(x1, d, "6.5"))
	f.ok(err)

	// (a) Reabrir o 1º período não apaga a nota do exame; com o período aberto, PUT /exames dá PERIODOS_ABERTOS.
	fech, err := f.ava.ConsultarPendenciasFechamento(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	_ = fech
	var fechID uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM fechamento WHERE periodo_id = $1 AND situacao = 'fechado'`, f.per[0]).Scan(&fechID))
	f.ok(f.ava.ReabrirPeriodo(ctx, f.coord, fechID))
	if n := f.contar(`SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, x1); n != 1 {
		t.Errorf("a reabertura não apaga a nota do exame: %d", n)
	}
	_, err = f.lancarExame(f.laura, nota(x1, d, "7"))
	quer(t, "período reaberto", err, dominio.TipoRegraViolada, "PERIODOS_ABERTOS")
	c := f.celulaDe(f.quadroDaTurma(), d)
	if c.MediaAnual == nil || c.MediaAnual.String() != "4" || c.Exame == nil || c.Exame.Aplicavel || string(c.Resultado.Situacao) != "em_curso" {
		t.Errorf("com o período aberto o exame não muda a nota final: %v %+v %s", c.MediaAnual, c.Exame, c.Resultado.Situacao)
	}

	// (b) Refechado com a mesma média: o exame volta a valer.
	_, err = f.fechar(0)
	f.ok(err)
	c = f.celulaDe(f.quadroDaTurma(), d)
	if c.MediaAnual == nil || c.MediaAnual.String() != "6.5" || c.Exame == nil || c.Exame.AprovadoEm != 1 {
		t.Errorf("refechado o exame volta a valer: %v %+v", c.MediaAnual, c.Exame)
	}

	// (c) Reaberto, a prova sobe para 7,0 e refechado: a média já aprova e o exame deixa de contar (fica só na memória).
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM fechamento WHERE periodo_id = $1 AND situacao = 'fechado'`, f.per[0]).Scan(&fechID))
	f.ok(f.ava.ReabrirPeriodo(ctx, f.coord, fechID))
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7"))
	f.ok(err)
	_, err = f.fechar(0)
	f.ok(err)
	c = f.celulaDe(f.quadroDaTurma(), d)
	if c.MediaAnual == nil || c.MediaAnual.String() != "7" || c.Exame == nil || c.Exame.Aplicavel || c.Exame.Motivo != "aprovado_na_media" {
		t.Errorf("a média nova aprova: o exame deixa de contar: %v %+v", c.MediaAnual, c.Exame)
	}
}

// CT-M9-66: cada linha segue as regras do exame do seu último fechamento.
func TestRegrasDoExamePorLinha(t *testing.T) {
	f := novaFixtura(t)
	// Língua Portuguesa também é por notas no 1º período, com a prova de 4,0 do Davi.
	f.anoPorNotas()
	f.perfilM9b(nil, exDTO(1, "nota_do_exame", nil))
	x1, err := f.exameInstr(1)
	f.ok(err)
	f.fecharTudo() // Matemática fecha o último período com a regra A, de 1 oportunidade

	// A administração muda o perfil: média com o exame (nota própria 5,0), 2 oportunidades.
	f.perfilM9b(nil, exDTO(2, "media_com_exame", ptr("5")))
	d := f.alunos[0]
	_, err = f.lancarExame(f.laura, nota(x1, d, "7"))
	f.ok(err)
	a := f.consultarExames().Alunos[0]
	if txt(a.NotaFinal) != "7" {
		t.Errorf("Matemática decide pelo instantâneo dela (nota do exame): %s", txt(a.NotaFinal))
	}
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, notas.NovoInstrumentoReq{DisciplinaID: f.mat, Tipo: "exame", Descricao: "2ª",
		ValorMaximo: *texto("10"), Data: dominio.NovaData(2027, 3, 1), Oportunidade: ptr(2)})
	quer(t, "2ª oportunidade de Matemática", err, dominio.TipoRegraViolada, "OPORTUNIDADE_INVALIDA")
	if got := f.consultarExames().Regra; got.NotaFinal != "nota_do_exame" {
		t.Errorf("a regra da Matemática é a do instantâneo: %+v", got)
	}
	// Língua Portuguesa fecha depois da mudança: a linha dela decide pela regra nova (média com o exame, 2 oportunidades).
	_, err = f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.lp, alteracaoModalidade(f.per[0], "notas"))
	f.ok(err)
	li, err := f.svc.CriarInstrumento(ctx, f.otavio, f.turma, novoInstrumento(f.lp, f.per[0], "P1", "1", "10", "fora", f.dataNoPeriodo(0)))
	f.ok(err)
	_, err = f.svc.LancarNotas(ctx, f.otavio, notas.LancarNotasReq{TurmaID: f.turma, DisciplinaID: f.lp, PeriodoID: f.per[0],
		Alteracoes: []notas.AlteracaoNota{nota(li.ID, d, "5.2"), nota(li.ID, f.alunos[1], "7"), nota(li.ID, f.alunos[2], "8")}})
	f.ok(err)
	for p := 0; p < 4; p++ {
		_, err = f.ava.FecharPeriodo(ctx, f.otavio, f.turma, f.lp, f.per[p])
		f.ok(err)
	}
	var xs [2]uuid.UUID
	for o := 1; o <= 2; o++ {
		xi, err := f.svc.CriarInstrumento(ctx, f.otavio, f.turma, notas.NovoInstrumentoReq{DisciplinaID: f.lp, Tipo: "exame", Descricao: "Exame",
			ValorMaximo: *texto("10"), Data: dominio.NovaData(2027, 2, 10+o), Oportunidade: ptr(o)})
		f.ok(err)
		xs[o-1] = xi.ID
	}
	r, err := f.exames().Lancar(ctx, f.otavio, exame.LancarExamesReq{TurmaID: f.turma, DisciplinaID: f.lp,
		Alteracoes: []notas.AlteracaoNota{nota(xs[0], d, "6.5")}})
	f.ok(err)
	if got := r.Alunos[0]; got.AprovadoEm != 1 || txt(got.NotaFinal) != "5.9" || got.Oportunidades[0].ComExame == nil || *got.Oportunidades[0].ComExame != "5.9" {
		t.Errorf("Língua Portuguesa decide pelo instantâneo dela (média com o exame, 5,2 e 6,5 = 5,9): %+v", got)
	}
}

// A memória de cálculo da recuperação (parecer do guardiao-calculo): papel, "nao_fez" (nunca pendente), a melhor, o motivo, a
// conta e o impresso "4,0 → 7,5 (recuperação substitutiva)".
func TestRecuperacaoMemoriaEBoletim(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.anoPorNotas()
	f.perfilM9b(recDTO("substitutiva", "todos"), nil)
	r1, err := f.recuperacao(0, "R1", "1", "10")
	f.ok(err)
	r2, err := f.recuperacao(0, "R2", "1", "10")
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(r1, d, "6"), nota(r2, d, "7.5"), nota(r1, e, "5"), ausente(r2, e))
	f.ok(err)

	m := mediaNaGrade(f, 0, d)
	if m.Recuperacao == nil || m.Recuperacao.Conta == nil || txt(m.Recuperacao.Conta.PercentualOriginal) != "40.0" ||
		txt(m.Recuperacao.Conta.PercentualRecuperacao) != "75.0" || txt(m.Recuperacao.Conta.NotaDaConta) != "7.5" {
		t.Fatalf("a conta da recuperação: %+v", m.Recuperacao)
	}
	papel := func(m notas.MediaAluno, k int) notas.MemoriaInstrumento { return m.Memoria[k] }
	if p := papel(m, 1); p.Papel != "recuperacao" || p.Entra || p.Melhor || p.Situacao != "avaliado" || p.Motivo != "" {
		t.Errorf("R1 do Davi (6 de 10, a outra é a melhor): %+v", p)
	}
	if p := papel(m, 2); !p.Melhor || txt(p.Percentual) != "75.0" || p.Entra {
		t.Errorf("R2 do Davi é a melhor e não entra nas notas: %+v", p)
	}
	if p := papel(mediaNaGrade(f, 0, g), 1); p.Situacao != "nao_fez" {
		t.Errorf("quem não fez nunca fica pendente: %+v", p)
	}
	em := mediaNaGrade(f, 0, e)
	if p := papel(em, 1); p.Motivo != "acima_da_aprovacao" && p.Motivo != "nao_superou" || p.Situacao != "avaliado" {
		t.Errorf("a recuperação 5 da Elisa (6,5) não superou: %+v", p)
	}
	if p := papel(em, 2); p.Situacao != "ausente_fora" || p.Entra {
		t.Errorf("a ausência na recuperação: %+v", p)
	}
	grade, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	for _, mi := range grade.MediaPorInstrumento {
		if mi.InstrumentoID == r1 && mi.Pendentes != 0 {
			t.Errorf("a média da turma na recuperação não mostra pendentes: %+v", mi)
		}
	}

	// O impresso: "1º período: 4,0 → 7,5 (recuperação substitutiva)".
	f.fecharTudo()
	var html strings.Builder
	f.ok(boletim.GerarHTML(f.boletimDe(d), &html))
	if !strings.Contains(html.String(), "1º período: 4,0 → 7,5 (recuperação substitutiva)") {
		t.Errorf("o boletim impresso sem a linha da recuperação")
	}
	mem := f.disciplinaDoBoletim(f.boletimDe(d)).MemoriaNotas[0]
	if mem == nil || mem.Recuperacao == nil || !mem.Recuperacao.Aplicada || mem.NotaDoPeriodo == nil || mem.NotaDoPeriodo.String() != "7.5" {
		t.Errorf("a memória do boletim: %+v", mem)
	}
	// Sem recuperação aplicada (Fábio), o impresso dele não leva a linha.
	html.Reset()
	f.ok(boletim.GerarHTML(f.boletimDe(g), &html))
	if strings.Contains(html.String(), "recuperação") {
		t.Errorf("sem recuperação aplicada, nada no impresso")
	}
}
