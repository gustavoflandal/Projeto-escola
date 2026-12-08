package notas_test

import (
	"testing"
	"time"

	"alcance/internal/dominio"
	"alcance/internal/servico/notas"
)

// Instrumento: formato dos campos (contrato do M9, 3.2). O servidor confere as casas do peso e do valor máximo
// antes de gravar: o banco arredondaria 7,255 para 7,26 sem recusar.
func TestInstrumentoValidacao(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	base := func() notas.NovoInstrumentoReq {
		return novoInstrumento(f.mat, f.per[0], "P1", "2", "10", "fora", f.dataNoPeriodo(0))
	}
	longo := func(n int) string {
		s := ""
		for i := 0; i < n; i++ {
			s += "a"
		}
		return s
	}
	casos := []struct {
		nome  string
		muda  func(r *notas.NovoInstrumentoReq)
		campo string
	}{
		{"tipo desconhecido", func(r *notas.NovoInstrumentoReq) { r.Tipo = "quiz" }, "tipo"},
		{"referência com 21 caracteres", func(r *notas.NovoInstrumentoReq) { r.Referencia = longo(21) }, "referencia"},
		{"descrição vazia", func(r *notas.NovoInstrumentoReq) { r.Descricao = "   " }, "descricao"},
		{"descrição com 501 caracteres", func(r *notas.NovoInstrumentoReq) { r.Descricao = longo(501) }, "descricao"},
		{"peso 0", func(r *notas.NovoInstrumentoReq) { r.Peso = *texto("0") }, "peso"},
		{"peso 10,1", func(r *notas.NovoInstrumentoReq) { r.Peso = *texto("10.1") }, "peso"},
		{"CT-M9-06 peso com duas casas", func(r *notas.NovoInstrumentoReq) { r.Peso = *texto("1.25") }, "peso"},
		{"peso que não é número", func(r *notas.NovoInstrumentoReq) { r.Peso = dominio.NotaTexto{Invalida: true} }, "peso"},
		{"máximo 0", func(r *notas.NovoInstrumentoReq) { r.ValorMaximo = *texto("0") }, "valorMaximo"},
		{"máximo 1000,01", func(r *notas.NovoInstrumentoReq) { r.ValorMaximo = *texto("1000.01") }, "valorMaximo"},
		{"CT-M9-06 máximo com três casas", func(r *notas.NovoInstrumentoReq) { r.ValorMaximo = *texto("10.255") }, "valorMaximo"},
		{"política desconhecida", func(r *notas.NovoInstrumentoReq) { r.PoliticaAusencia = "meia" }, "politicaAusencia"},
		{"sem data", func(r *notas.NovoInstrumentoReq) { r.Data = dominio.Data{} }, "data"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			r := base()
			c.muda(&r)
			_, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, r)
			if e := quer(t, c.nome, err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos[c.campo] == "" {
				t.Errorf("o campo %q devia constar: %v", c.campo, e.Campos)
			}
		})
	}
	if n := f.contar(`SELECT count(*) FROM instrumento`); n != 0 {
		t.Errorf("nenhum instrumento inválido pode ser gravado: %d", n)
	}

	// Os limites exatos valem.
	for _, c := range []struct{ peso, maximo string }{{"0.1", "0.01"}, {"10", "1000"}, {"1.5", "99.99"}} {
		r := base()
		r.Peso, r.ValorMaximo = *texto(c.peso), *texto(c.maximo)
		if _, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, r); err != nil {
			t.Errorf("peso %s e máximo %s valem: %v", c.peso, c.maximo, err)
		}
	}
}

func TestInstrumentoCriarListarEAuditar(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	r := novoInstrumento(f.mat, f.per[0], " P1 ", "2", "10", "zero", f.dataNoPeriodo(0))
	r.Descricao = "  Frações e decimais "
	i, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, r)
	f.ok(err)
	if i.Referencia != "P1" || i.Descricao != "Frações e decimais" || i.Peso != "2" || i.ValorMaximo != "10" || i.PoliticaAusencia != "zero" || !i.Ativo {
		t.Errorf("instrumento criado: %+v", i)
	}
	if n := f.auditorias("instrumento", dominio.AcaoCadastro); n != 1 {
		t.Fatalf("auditoria do cadastro: %d", n)
	}
	antes, depois := f.ultimaAuditoria("instrumento", dominio.AcaoCadastro)
	if antes != nil || depois["tipo"] != "prova" || depois["peso"] != "2" || depois["politicaAusencia"] != "zero" {
		t.Errorf("auditoria:\n antes  %v\n depois %v", antes, depois)
	}

	// Lista (qualquer ator com vínculo lê, até o professor de outra disciplina) com as contagens.
	_, err = f.lancar(f.laura, 0, nota(i.ID, f.alunos[0], "7"), ausente(i.ID, f.alunos[1]))
	f.ok(err)
	for _, ator := range []dominio.Ator{f.laura, f.otavio, f.coord, f.admin} {
		l, err := f.svc.ListarInstrumentos(ctx, ator, f.turma, f.mat, f.per[0], false)
		f.ok(err)
		if l.Modalidade != "notas" || l.Fechado || len(l.Instrumentos) != 1 {
			t.Fatalf("lista: %+v", l)
		}
		tot := l.Instrumentos[0].Totais
		if tot == nil || tot.Lancados != 1 || tot.Ausentes != 1 || tot.Pendentes != 1 || tot.Dispensados != 0 ||
			l.Instrumentos[0].Aplicado == nil || !*l.Instrumentos[0].Aplicado {
			t.Errorf("totais: %+v", tot)
		}
	}

	// Data fora do período, e período por objetivos.
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P2", "1", "10", "fora", dominio.NovaData(2026, time.May, 5)))
	quer(t, "data fora do período", err, dominio.TipoRegraViolada, "DATA_FORA_DO_PERIODO")
	// As pontas do período valem.
	for _, d := range []dominio.Data{f.ano.Periodos[0].Inicio, f.ano.Periodos[0].Fim} {
		if _, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "PX", "1", "10", "fora", d)); err != nil {
			t.Errorf("a data %s está no período: %v", d, err)
		}
	}
	// Período inexistente.
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.alunos[0].ID, "P2", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer(t, "período desconhecido", err, dominio.TipoNaoEncontrado, "PERIODO_NAO_ENCONTRADO")
	// Disciplina que não é da turma.
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.alunos[0].ID, f.per[0], "P2", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer(t, "disciplina desconhecida", err, dominio.TipoNaoEncontrado, "DISCIPLINA_NAO_ENCONTRADA")
}

func TestInstrumentoPeriodoFechado(t *testing.T) {
	f := novaFixtura(t)
	// Período 0 por objetivos, sem nada: fecha. Nele, criar instrumento é recusado pelo fechamento.
	_, err := f.ava.FecharPeriodo(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P1", "1", "10", "fora", f.dataNoPeriodo(0)))
	quer(t, "criar em período fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
	_, err = f.lancar(f.laura, 0, nota(f.mat, f.alunos[0], "7"))
	quer(t, "lançar em período fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
	_, err = f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, notas.CopiarInstrumentosReq{
		Origem:  notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[1]},
		Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[0]}})
	quer(t, "copiar para período fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
}

func TestInstrumentoEditar(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "2", "10", "fora")

	// Sem nada para mudar: nada é gravado nem auditado.
	r, err := f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Descricao: ptr("Prova P1"), Peso: texto("2.0")})
	f.ok(err)
	if r.MediasAfetadas || f.auditorias("instrumento", dominio.AcaoAlteracao) != 0 {
		t.Errorf("sem mudança não audita: %+v", r)
	}

	// Mudar o peso muda as médias, e só o campo mudado vai para a auditoria.
	r, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Peso: texto("3"), Descricao: ptr("Frações")})
	f.ok(err)
	if !r.MediasAfetadas || r.Instrumento.Peso != "3" || r.Instrumento.Descricao != "Frações" {
		t.Errorf("edição: %+v", r)
	}
	antes, depois := f.ultimaAuditoria("instrumento", dominio.AcaoAlteracao)
	if antes["peso"] != "2" || depois["peso"] != "3" || depois["descricao"] != "Frações" || len(depois) != 2 {
		t.Errorf("auditoria:\n antes  %v\n depois %v", antes, depois)
	}
	// Só a descrição: as médias não mudam.
	r, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Descricao: ptr("Frações e decimais")})
	f.ok(err)
	if r.MediasAfetadas {
		t.Errorf("a descrição não muda média: %+v", r)
	}

	// Formato.
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Peso: texto("1.25")})
	quer(t, "peso com duas casas", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{ValorMaximo: texto("10.255")})
	quer(t, "máximo com três casas", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Data: &dominio.Data{}})
	quer(t, "data vazia", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	d := dominio.NovaData(2026, time.June, 1)
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Data: &d})
	quer(t, "data fora do período", err, dominio.TipoRegraViolada, "DATA_FORA_DO_PERIODO")

	// Tipo: troca livre sem nota, e recusada com nota (a troca mudaria a recuperação e o exame, no M9b).
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Tipo: ptr("trabalho")})
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(i, f.alunos[0], "7"))
	f.ok(err)
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Tipo: ptr("prova")})
	quer(t, "tipo com notas", err, dominio.TipoRegraViolada, "TIPO_COM_NOTAS")
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Tipo: ptr("quiz")})
	quer(t, "tipo desconhecido", err, dominio.TipoValidacao, "DADOS_INVALIDOS")

	// Desativação lógica: audita como exclusão, sai do cálculo, as notas ficam; reativar volta.
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Ativo: ptr(false)})
	f.ok(err)
	if n := f.auditorias("instrumento", dominio.AcaoExclusao); n != 1 {
		t.Errorf("auditoria da desativação: %d", n)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != 1 {
		t.Errorf("a desativação não apaga a nota: %d", n)
	}
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if len(g.Instrumentos) != 0 || len(g.MediasPorAluno) != 3 || g.MediasPorAluno[0].Nota != nil {
		t.Errorf("o instrumento desativado sai do cálculo: %d instrumentos, %+v", len(g.Instrumentos), g.MediasPorAluno[0])
	}
	l, err := f.svc.ListarInstrumentos(ctx, f.laura, f.turma, f.mat, f.per[0], true)
	f.ok(err)
	if len(l.Instrumentos) != 1 || l.Instrumentos[0].Ativo {
		t.Errorf("a lista com inativos traz o desativado: %+v", l.Instrumentos)
	}
	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{Ativo: ptr(true)})
	f.ok(err)
	g, err = f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if len(g.Instrumentos) != 1 || txt(g.MediasPorAluno[0].Nota) != "7" {
		t.Errorf("reativado volta ao cálculo: %+v", g.MediasPorAluno[0])
	}
}

// CT-M9-45: o valor máximo não desce abaixo de uma nota lançada; o gatilho do banco é a segunda defesa.
func TestMaximoReduzidoComNotaAcima(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	i := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(i, f.alunos[0], "9"), nota(i, f.alunos[1], "5"))
	f.ok(err)

	_, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{ValorMaximo: texto("8")})
	e := quer(t, "CT-M9-45 máximo de 10 para 8 com nota 9", err, dominio.TipoRegraViolada, "NOTA_ACIMA_DO_MAXIMO")
	if e != nil {
		if len(e.Campos) != 1 || e.Campos["alunos."+f.alunos[0].ID.String()] == "" {
			t.Errorf("a lista traz o aluno por id, sem nome: %v", e.Campos)
		}
	}
	if n := f.contar(`SELECT count(*) FROM instrumento WHERE valor_maximo = 10`); n != 1 {
		t.Errorf("a recusa não muda o máximo")
	}
	if _, err = f.svc.EditarInstrumento(ctx, f.laura, i, notas.EditarInstrumentoReq{ValorMaximo: texto("9")}); err != nil {
		t.Errorf("reduzir até a maior nota vale: %v", err)
	}

	// Gatilhos: nem o SQL direto passa.
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE instrumento SET valor_maximo = 5`); err == nil {
		t.Error("CT-M9-45 o gatilho deveria recusar o UPDATE do máximo abaixo da nota")
	}
	if _, err := f.banco.Pool.Exec(ctx, `UPDATE nota_lancada SET valor = 99`); err == nil {
		t.Error("CT-M9-45 o gatilho deveria recusar o UPDATE da nota acima do máximo")
	}
}

// CT-M9-49: copiar instrumentos (RF-NOT-09).
func TestCopiarInstrumentos(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	f.modalidade(2, "notas")
	// O 3º período (27/7 a 2/10) é mais curto que o 1º (9/2 a 24/4).
	o1, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P1", "2", "10", "zero", dominio.NovaData(2026, time.March, 10)))
	f.ok(err)
	_, err = f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P2", "1", "100", "fora", dominio.NovaData(2026, time.April, 24)))
	f.ok(err)
	desativado, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[0], "P3", "1", "10", "fora", dominio.NovaData(2026, time.March, 11)))
	f.ok(err)
	_, err = f.svc.EditarInstrumento(ctx, f.laura, desativado.ID, notas.EditarInstrumentoReq{Ativo: ptr(false)})
	f.ok(err)
	_, err = f.lancar(f.laura, 0, nota(o1.ID, f.alunos[0], "7"))
	f.ok(err)
	notasAntes := f.contar(`SELECT count(*) FROM nota_lancada`)
	cadastrosAntes := f.auditorias("instrumento", dominio.AcaoCadastro)

	req := notas.CopiarInstrumentosReq{
		Origem:  notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0]},
		Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[2]},
	}
	copias, err := f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, req)
	f.ok(err)
	if len(copias) != 2 {
		t.Fatalf("copia só os ativos: %d", len(copias))
	}
	c1, c2 := copias[0], copias[1]
	if c1.ID == o1.ID || c1.Tipo != "prova" || c1.Referencia != "P1" || c1.Descricao != o1.Descricao || c1.Peso != "2" ||
		c1.ValorMaximo != "10" || c1.PoliticaAusencia != "zero" || !c1.Ativo {
		t.Errorf("cópia do P1: %+v", c1)
	}
	if c2.Referencia != "P2" || c2.ValorMaximo != "100" || c2.PoliticaAusencia != "fora" {
		t.Errorf("cópia do P2: %+v", c2)
	}
	// 10/3 está a 29 dias do início do 1º período: 27/7 + 29 = 25/8. 24/4 está a 74 dias: 27/7 + 74 passa do fim
	// do 3º período (2/10) e é limitada a ele.
	if c1.Data.String() != "2026-08-25" || c2.Data.String() != "2026-10-02" {
		t.Errorf("datas copiadas: %s e %s", c1.Data, c2.Data)
	}
	if n := f.contar(`SELECT count(*) FROM nota_lancada`); n != notasAntes {
		t.Errorf("CT-M9-49 não copia notas: %d → %d", notasAntes, n)
	}
	if n := f.auditorias("instrumento", dominio.AcaoCadastro); n != cadastrosAntes+2 {
		t.Errorf("um cadastro por instrumento copiado: %d → %d", cadastrosAntes, n)
	}
	_, depois := f.ultimaAuditoria("instrumento", dominio.AcaoCadastro)
	if depois["copiadoDe"] == nil {
		t.Errorf("a auditoria guarda a origem: %v", depois)
	}
	// O destino mostra os dois, na ordem das datas.
	l, err := f.svc.ListarInstrumentos(ctx, f.laura, f.turma, f.mat, f.per[2], false)
	f.ok(err)
	if len(l.Instrumentos) != 2 || l.Instrumentos[0].Referencia != "P1" {
		t.Errorf("destino: %+v", l.Instrumentos)
	}

	// Destino por objetivos: recusado. Coordenação: 403.
	req.Destino.PeriodoID = f.per[1]
	_, err = f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, req)
	quer(t, "destino por objetivos", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
	req.Destino.PeriodoID = f.per[2]
	_, err = f.svc.CopiarInstrumentos(ctx, f.coord, f.turma, req)
	quer403(t, "coordenação copia", err)
}

// CT-M9-49 e 12.3: a origem fora do alcance é 404; a administração copia de qualquer turma.
func TestCopiaDeOrigemForaDoAlcance404(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	// A turma 8ºB é da professora "outra"; o administrador define o período 0 como notas.
	_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turmaB, f.mat, alteracaoModalidade(f.per[0], "notas"))
	f.ok(err)
	ib, err := f.svc.CriarInstrumento(ctx, f.outra, f.turmaB, novoInstrumento(f.mat, f.per[0], "B1", "1", "10", "fora", f.dataNoPeriodo(0)))
	f.ok(err)

	// Laura, que lança no 7ºA, copia do 8ºB (sem vínculo): 404.
	req := notas.CopiarInstrumentosReq{
		Origem:  notas.OrigemCopia{TurmaID: f.turmaB, DisciplinaID: f.mat, PeriodoID: f.per[0]},
		Destino: notas.DestinoCopia{DisciplinaID: f.mat, PeriodoID: f.per[0]},
	}
	_, err = f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, req)
	quer404(t, "CT-M9-49 origem em turma sem vínculo", err)
	// Origem em disciplina da mesma turma em que ela não lança (Língua Portuguesa do Otávio): 404.
	req.Origem = notas.OrigemCopia{TurmaID: f.turma, DisciplinaID: f.lp, PeriodoID: f.per[0]}
	_, err = f.svc.CopiarInstrumentos(ctx, f.laura, f.turma, req)
	quer404(t, "origem em disciplina em que não lança", err)
	// A administração copia de qualquer turma.
	req.Origem = notas.OrigemCopia{TurmaID: f.turmaB, DisciplinaID: f.mat, PeriodoID: f.per[0]}
	copias, err := f.svc.CopiarInstrumentos(ctx, f.admin, f.turma, req)
	f.ok(err)
	if len(copias) != 1 || copias[0].ID == ib.ID || copias[0].Referencia != "B1" {
		t.Errorf("a administração copia: %+v", copias)
	}
}
