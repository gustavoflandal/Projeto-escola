package notas_test

import (
	"strconv"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/notas"
)

// Fechamento e reabertura por notas e mista (M9a, T6; contrato do M9, 3.8 e 6.3). Os testes ficam neste pacote
// porque usam a fixtura da avaliação por notas, mas exercitam o serviço de avaliação (M3).

// fechadaRow é uma linha de nota_fechada, como o banco a guarda.
type fechadaRow struct {
	aluno                         uuid.UUID
	modalidade                    string
	nota                          *string
	pesoObjetivos, pesoNotas      *string
	numerador, denominador        *string
	instrumentos                  int
	atingidos, avaliados, cadastr int
}

func (f *fixtura) notasFechadas(fechamento uuid.UUID) map[uuid.UUID]fechadaRow {
	f.t.Helper()
	rows, err := f.banco.Pool.Query(ctx, `SELECT aluno_id, modalidade::text, nota::text, peso_objetivos::text, peso_notas::text,
		notas_numerador::text, notas_denominador::text, instrumentos_avaliados, atingidos, avaliados, cadastrados
		FROM nota_fechada WHERE fechamento_id = $1`, fechamento)
	f.ok(err)
	defer rows.Close()
	out := map[uuid.UUID]fechadaRow{}
	for rows.Next() {
		var r fechadaRow
		f.ok(rows.Scan(&r.aluno, &r.modalidade, &r.nota, &r.pesoObjetivos, &r.pesoNotas, &r.numerador, &r.denominador,
			&r.instrumentos, &r.atingidos, &r.avaliados, &r.cadastr))
		out[r.aluno] = r
	}
	f.ok(rows.Err())
	return out
}

func (f *fixtura) fechar(periodo int) (*dominio.Fechamento, error) {
	return f.ava.FecharPeriodo(ctx, f.laura, f.turma, f.mat, f.per[periodo])
}

func (f *fixtura) pendencias(periodo int) *dominio.PendenciasFechamento {
	f.t.Helper()
	p, err := f.ava.ConsultarPendenciasFechamento(ctx, f.laura, f.turma, f.mat, f.per[periodo])
	f.ok(err)
	return p
}

func sv(s *string) string {
	if s == nil {
		return "NULL"
	}
	return *s
}

// CT-M9-46: o fechamento por notas exige nota, ausência ou dispensa em todo instrumento aplicado.
func TestFechamentoPorNotas(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]

	t.Run("CT-M9-46 NOTA_PENDENTE, ausente e a nota congelada em fração exata", func(t *testing.T) {
		p1, p2, p3 := f.periodoPorNotas()
		_, err := f.lancar(f.laura, 0,
			nota(p1, d, "7"), nota(p2, d, "8"), nota(p3, d, "45"),
			nota(p1, e, "6"), nota(p2, e, "9"), nota(p3, e, "80"),
			nota(p1, g, "5"), nota(p2, g, "6"))
		f.ok(err)

		// O professor vê a pendência do Fábio no P3, com o aluno por id, número e nome.
		pend := f.pendencias(0)
		if pend.Modalidade != "notas" || pend.Totais.NotasPendentes != 1 || len(pend.PendenciasNotas) != 1 || len(pend.PendenciasNAV) != 0 {
			t.Fatalf("pendências: %+v", pend)
		}
		pn := pend.PendenciasNotas[0]
		if pn.InstrumentoID != p3 || pn.Referencia != "P3" || pn.PoliticaAusencia != "fora" || len(pn.Alunos) != 1 || pn.Alunos[0].ID != g.ID {
			t.Errorf("pendência de nota: %+v", pn)
		}
		_, err = f.fechar(0)
		quer(t, "CT-M9-46 NOTA_PENDENTE", err, dominio.TipoRegraViolada, "NOTA_PENDENTE")
		if n := f.contar(`SELECT count(*) FROM fechamento`); n != 0 {
			t.Fatalf("nada foi fechado: %d", n)
		}

		// O atalho "Marcar ausente" do fechamento é um PUT /notas.
		_, err = f.lancar(f.laura, 0, ausente(p3, g))
		f.ok(err)
		fech, err := f.fechar(0)
		f.ok(err)
		linhas := f.notasFechadas(fech.ID)
		if len(linhas) != 3 {
			t.Fatalf("todo aluno ativo tem linha: %d", len(linhas))
		}
		ld := linhas[d.ID]
		if ld.modalidade != "notas" || sv(ld.numerador) != "31" || sv(ld.denominador) != "50" || ld.instrumentos != 3 || sv(ld.nota) != "6.20" ||
			ld.atingidos != 0 || ld.avaliados != 0 || ld.cadastr != 0 || ld.pesoObjetivos != nil {
			t.Errorf("CT-M9-46 Davi: %+v", ld)
		}
		// Fábio: P1 5 e P2 6; a ausência no P3 (fora) não entra: (0,5 × 2 + 0,6) ÷ 3 = 8/15 → 5,3.
		lg := linhas[g.ID]
		if sv(lg.numerador) != "8" || sv(lg.denominador) != "15" || lg.instrumentos != 2 || sv(lg.nota) != "5.30" {
			t.Errorf("Fábio: %+v", lg)
		}
		if le := linhas[e.ID]; sv(le.nota) != "7.40" || sv(le.numerador) != "37" || sv(le.denominador) != "50" {
			t.Errorf("Elisa: %+v", le)
		}

		// Depois de fechado: o lançamento e o instrumento recusam.
		_, err = f.lancar(f.laura, 0, nota(p1, d, "9"))
		quer(t, "PUT /notas fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
		_, err = f.svc.EditarInstrumento(ctx, f.laura, p1, notas.EditarInstrumentoReq{Peso: texto("3")})
		quer(t, "PATCH /instrumentos fechado", err, dominio.TipoRegraViolada, "PERIODO_FECHADO")
		// A grade do período fechado vale a composição e as notas congeladas.
		grade, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
		f.ok(err)
		if grade.Fechamento == nil || grade.Composicao.Modalidade != "notas" || txt(grade.MediasPorAluno[0].Nota) != "6.2" {
			t.Errorf("grade fechada: %+v %+v", grade.Fechamento, grade.MediasPorAluno[0])
		}
		if pend := f.pendencias(0); pend.Situacao != "fechado" || pend.Modalidade != "notas" {
			t.Errorf("pendências do fechado: %+v", pend)
		}
	})

	t.Run("CT-M9-46 dispensado: o aluno que chegou depois da prova fecha sem ela", func(t *testing.T) {
		f.modalidade(1, "notas")
		p1 := f.instrumento(1, "P1", "1", "10", "zero")
		_, err := f.lancar(f.laura, 1, nota(p1, d, "7"), nota(p1, e, "8"))
		f.ok(err)
		_, err = f.fechar(1)
		quer(t, "Fábio sem nota", err, dominio.TipoRegraViolada, "NOTA_PENDENTE")
		_, err = f.lancar(f.laura, 1, dispensa(p1, g))
		f.ok(err)
		fech, err := f.fechar(1)
		f.ok(err)
		lg := f.notasFechadas(fech.ID)[g.ID]
		// A média dele não tem a prova: nada avaliado, nota nula (nunca zero), sem fração.
		if lg.nota != nil || lg.numerador != nil || lg.denominador != nil || lg.instrumentos != 0 || lg.modalidade != "notas" {
			t.Errorf("dispensado: %+v", lg)
		}
	})

	t.Run("CT-M9-46 instrumento sem nenhuma nota (só ausências) não bloqueia e vai para instrumentosSemNota", func(t *testing.T) {
		f.modalidade(2, "notas")
		p1 := f.instrumento(2, "P1", "1", "10", "zero")
		_, err := f.lancar(f.laura, 2, ausente(p1, d), ausente(p1, e), ausente(p1, g))
		f.ok(err)
		pend := f.pendencias(2)
		if pend.Totais.NotasPendentes != 0 || len(pend.PendenciasNotas) != 0 || len(pend.InstrumentosSemNota) != 1 || pend.InstrumentosSemNota[0].Referencia != "P1" {
			t.Errorf("pendências: %+v", pend)
		}
		fech, err := f.fechar(2)
		f.ok(err)
		for aluno, l := range f.notasFechadas(fech.ID) {
			if l.nota != nil || l.numerador != nil || l.instrumentos != 0 {
				t.Errorf("com a turma toda ausente ninguém recebe zero: %s %+v", aluno, l)
			}
		}
	})
}

// A mista fecha com as duas pendências (NAV e nota) e congela a modalidade, os pesos, a fração e as contagens.
func TestFechamentoMista(t *testing.T) {
	f := novaFixtura(t)
	d, e, g := f.alunos[0], f.alunos[1], f.alunos[2]
	f.modalidade(0, "mista", "0.5", "0.5")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}}})
	f.ok(err)
	avaliar := func(aluno dominio.Aluno, e1, e2 dominio.EstadoAvaliacao) {
		_, err := f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0],
			Alteracoes: []dominio.AlteracaoAvaliacao{
				{ObjetivoTurmaID: objs[0].ID, AlunoID: aluno.ID, Estado: e1}, {ObjetivoTurmaID: objs[1].ID, AlunoID: aluno.ID, Estado: e2}}})
		f.ok(err)
	}
	avaliar(d, dominio.EstadoA, dominio.EstadoNA)
	avaliar(e, dominio.EstadoA, dominio.EstadoA)
	_, err = f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p1, e, "8"))
	f.ok(err)

	// Fábio com NAV nos objetivos e sem nota: a pendência dos objetivos vem primeiro.
	pend := f.pendencias(0)
	if pend.Modalidade != "mista" || len(pend.PendenciasNAV) != 2 || pend.Totais.NotasPendentes != 1 {
		t.Fatalf("pendências da mista: %+v", pend)
	}
	_, err = f.fechar(0)
	quer(t, "mista com NAV", err, dominio.TipoRegraViolada, "NAV_PENDENTE")
	avaliar(g, dominio.EstadoNA, dominio.EstadoNA)
	_, err = f.fechar(0)
	quer(t, "mista com nota pendente", err, dominio.TipoRegraViolada, "NOTA_PENDENTE")
	_, err = f.lancar(f.laura, 0, dispensa(p1, g))
	f.ok(err)

	fech, err := f.fechar(0)
	f.ok(err)
	linhas := f.notasFechadas(fech.ID)
	// Davi: objetivos 1/2 = 50%, notas 70% → (0,5 + 0,7) ÷ 2 = 60% → 6,0.
	ld := linhas[d.ID]
	if ld.modalidade != "mista" || sv(ld.pesoObjetivos) != "0.50" || sv(ld.pesoNotas) != "0.50" || sv(ld.numerador) != "7" || sv(ld.denominador) != "10" ||
		ld.instrumentos != 1 || sv(ld.nota) != "6.00" || ld.atingidos != 1 || ld.avaliados != 2 || ld.cadastr != 2 {
		t.Errorf("Davi: %+v", ld)
	}
	// Fábio: sem nota (dispensado), só os objetivos (0/2): composição reduzida, fração nula e zero instrumentos.
	lg := linhas[g.ID]
	if lg.modalidade != "mista" || sv(lg.nota) != "0.00" || lg.numerador != nil || lg.instrumentos != 0 || sv(lg.pesoObjetivos) != "0.50" {
		t.Errorf("Fábio (composição reduzida): %+v", lg)
	}
	// A auditoria do fechamento traz a modalidade e os pesos.
	_, depois := f.ultimaAuditoria("fechamento", dominio.AcaoCadastro)
	pesos, _ := depois["pesos"].(map[string]any)
	if depois["modalidade"] != "mista" || pesos["objetivos"] != "0.5" || pesos["notas"] != "0.5" {
		t.Errorf("auditoria do fechamento: %v", depois)
	}
}

// CT-M9-42: o lançamento de A/NA/NAV num período por notas é recusado; a mista aceita os dois.
func TestAvaliacaoDeObjetivosEmPeriodoPorNotas(t *testing.T) {
	f := novaFixtura(t)
	objs, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[0], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
	f.ok(err)
	f.modalidade(0, "notas")
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[0],
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}}})
	quer(t, "CT-M9-42 PUT /avaliacoes em período por notas", err, dominio.TipoRegraViolada, "MODALIDADE_INCOMPATIVEL")
	if n := f.contar(`SELECT count(*) FROM avaliacao`); n != 0 {
		t.Errorf("nada gravado: %d", n)
	}
	// Na mista, vale.
	f.modalidade(1, "mista", "0.5", "0.5")
	objs2, err := f.ava.CriarObjetivos(ctx, f.laura, f.turma, dominio.CriarObjetivosReq{PeriodoID: f.per[1], DisciplinaID: f.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Geometria"}}})
	f.ok(err)
	_, err = f.ava.GravarAvaliacoes(ctx, f.laura, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[1],
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: objs2[0].ID, AlunoID: f.alunos[0].ID, Estado: dominio.EstadoA}}})
	if err != nil {
		t.Errorf("CT-M9-42 a mista aceita os dois: %v", err)
	}
}

// CT-M9-47: a reabertura volta a ler o período ao vivo, na mesma modalidade; o novo fechamento congela o valor novo
// e as linhas antigas ficam.
func TestReaberturaPorNotas(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "2", "10", "fora")
	p2 := f.instrumento(0, "P2", "1", "10", "fora")
	for _, a := range f.alunos {
		_, err := f.lancar(f.laura, 0, nota(p1, a, "7"), nota(p2, a, "8"))
		f.ok(err)
	}
	fech, err := f.fechar(0)
	f.ok(err)
	if l := f.notasFechadas(fech.ID)[d.ID]; sv(l.numerador) != "11" || sv(l.denominador) != "15" || sv(l.nota) != "7.30" {
		t.Fatalf("primeiro fechamento: %+v", l)
	}

	// Só a coordenação e a administração reabrem (RN-05).
	quer403(t, "professor reabre", f.ava.ReabrirPeriodo(ctx, f.laura, fech.ID))
	f.ok(f.ava.ReabrirPeriodo(ctx, f.coord, fech.ID))

	// Reaberto: lido ao vivo, na mesma modalidade, e a modalidade não muda (há lançamento).
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	if g.Fechamento != nil || g.Composicao.Modalidade != "notas" || txt(g.MediasPorAluno[0].Nota) != "7.3" {
		t.Errorf("reaberto: %+v %+v %+v", g.Fechamento, g.Composicao, g.MediasPorAluno[0])
	}
	_, err = f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[0], "objetivos"))
	quer(t, "a modalidade não muda depois do lançamento", err, dominio.TipoRegraViolada, "MODALIDADE_COM_LANCAMENTO")

	// A nota muda e o novo fechamento congela o valor novo: (0,9 × 2 + 0,8) ÷ 3 = 13/15 → 8,7.
	_, err = f.lancar(f.laura, 0, nota(p1, d, "9"))
	f.ok(err)
	novo, err := f.fechar(0)
	f.ok(err)
	if novo.ID == fech.ID {
		t.Fatal("o fechamento novo é outro")
	}
	if l := f.notasFechadas(novo.ID)[d.ID]; sv(l.numerador) != "13" || sv(l.denominador) != "15" || sv(l.nota) != "8.70" {
		t.Errorf("segundo fechamento: %+v", l)
	}
	// As linhas antigas ficam.
	if l := f.notasFechadas(fech.ID)[d.ID]; sv(l.numerador) != "11" || sv(l.nota) != "7.30" {
		t.Errorf("a linha antiga mudou: %+v", l)
	}
	if n := f.contar(`SELECT count(*) FROM nota_fechada`); n != 6 {
		t.Errorf("seis linhas (três de cada fechamento): %d", n)
	}
}

// CT-M9-51: falha na gravação da nota congelada desfaz o fechamento inteiro (regra 9).
func TestFechamentoNotasNaTransacao(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	_, err := f.lancar(f.laura, 0, nota(p1, f.alunos[0], "7"), nota(p1, f.alunos[1], "8"), nota(p1, f.alunos[2], "9"))
	f.ok(err)
	// Falha forçada ao gravar a nota congelada do último aluno (por número).
	_, err = f.banco.Pool.Exec(ctx, `
		CREATE FUNCTION falha_nota_fechada() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.nota >= 9 THEN RAISE EXCEPTION 'falha forçada na nota fechada'; END IF;
			RETURN NEW;
		END $$;
		CREATE TRIGGER tg_falha_nota_fechada BEFORE INSERT ON nota_fechada FOR EACH ROW EXECUTE FUNCTION falha_nota_fechada();`)
	f.ok(err)
	travadoAntes := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`)

	_, err = f.fechar(0)
	if err == nil {
		t.Fatal("o fechamento devia falhar")
	}
	if n := f.contar(`SELECT count(*) FROM fechamento`); n != 0 {
		t.Errorf("CT-M9-51 fechamento: %d", n)
	}
	if n := f.contar(`SELECT count(*) FROM nota_fechada`); n != 0 {
		t.Errorf("CT-M9-51 nota_fechada: %d", n)
	}
	if n := f.auditorias("fechamento", dominio.AcaoCadastro); n != 0 {
		t.Errorf("nada auditado: %d", n)
	}
	if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE travado_em IS NOT NULL`); n != travadoAntes {
		t.Errorf("a trava do perfil também foi desfeita: %d", n)
	}
	// Sem a falha, o mesmo período fecha.
	_, err = f.banco.Pool.Exec(ctx, `DROP TRIGGER tg_falha_nota_fechada ON nota_fechada`)
	f.ok(err)
	if _, err = f.fechar(0); err != nil {
		t.Errorf("sem a falha, fecha: %v", err)
	}
}

// String mostra os campos nulos como NULL nas mensagens dos testes.
func (r fechadaRow) String() string {
	return "{" + r.modalidade + " nota=" + sv(r.nota) + " pesos=" + sv(r.pesoObjetivos) + "/" + sv(r.pesoNotas) + " fração=" + sv(r.numerador) + "/" +
		sv(r.denominador) + " instrumentos=" + itoa(r.instrumentos) + " obj=" + itoa(r.atingidos) + "/" + itoa(r.avaliados) + "/" + itoa(r.cadastr) + "}"
}

func itoa(n int) string { return strconv.Itoa(n) }
