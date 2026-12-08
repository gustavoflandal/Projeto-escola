package apuracao_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/quadro"
)

// Testes de integração da frequência por disciplina (M8b, T6): quadro e boletim sobre PostgreSQL real, com a
// chamada gravada direto nas tabelas (a rota da chamada por disciplina exige a grade horária, que não é o
// assunto aqui) e os fechamentos feitos pelo serviço.

func (f *fixtura) disciplina(nome string) uuid.UUID {
	f.t.Helper()
	discs, err := f.banco.Repos().Disciplinas(ctx, false)
	f.ok(err)
	for _, d := range discs {
		if d.Nome == nome {
			return d.ID
		}
	}
	f.t.Fatalf("disciplina %s fora do catálogo", nome)
	return uuid.Nil
}

// novaTurmaCom cria uma turma com os vínculos dados (todos do Prof) e devolve a turma, os vínculos na mesma ordem
// e os alunos.
func (f *fixtura) novaTurmaCom(nome string, org dominio.Organizacao, discs []uuid.UUID, alunos ...string) (uuid.UUID, []uuid.UUID, []dominio.Aluno) {
	f.t.Helper()
	nt := escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: nome, Turno: dominio.TurnoManha, Organizacao: org}
	if org != dominio.OrganizacaoPorDisciplina {
		nt.RegenteID = &f.prof.UsuarioID
	}
	tm, err := f.esc.CriarTurma(ctx, f.admin, nt)
	f.ok(err)
	var vs []escolar.VinculoNovo
	for _, d := range discs {
		vs = append(vs, escolar.VinculoNovo{DisciplinaID: d, ProfessorID: &f.prof.UsuarioID})
	}
	_, err = f.esc.DefinirVinculos(ctx, f.admin, tm.ID, vs)
	f.ok(err)
	nasc := dominio.NovaData(2013, 1, 1)
	var as []dominio.Aluno
	for _, n := range alunos {
		n := n
		a, err := f.esc.CriarAluno(ctx, f.admin, tm.ID, escolar.DadosAluno{Nome: &n, DataNascimento: &nasc})
		f.ok(err)
		as = append(as, a)
	}
	var tds []uuid.UUID
	for _, d := range discs {
		var td uuid.UUID
		f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM turma_disciplina WHERE turma_id = $1 AND disciplina_id = $2`, tm.ID, d).Scan(&td))
		tds = append(tds, td)
	}
	return tm.ID, tds, as
}

// diaLetivo cria um dia letivo da turma no primeiro período, a n dias de 2 de fevereiro de 2026.
func (f *fixtura) diaLetivo(turma uuid.UUID, n int) uuid.UUID {
	f.t.Helper()
	data := time.Date(2026, time.February, 2, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
	var id uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO dia_letivo (turma_id, data, periodo_id) VALUES ($1, $2, $3) RETURNING id`,
		turma, data, f.periodos[0]).Scan(&id))
	return id
}

// novaAula cria uma aula (td nil = aula da turma) e marca os alunos: marcas[i] é o estado do aluno i ("" = sem marca).
func (f *fixtura) novaAula(dia uuid.UUID, ordem int, td *uuid.UUID, alunos []dominio.Aluno, marcas ...string) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `INSERT INTO aula (dia_letivo_id, ordem, turma_disciplina_id) VALUES ($1, $2, $3) RETURNING id`,
		dia, ordem, td).Scan(&id))
	for i, m := range marcas {
		if m != "" {
			f.marcar(id, alunos[i].ID, m)
		}
	}
	return id
}

// marcar grava (ou corrige) a marcação de um aluno numa aula.
func (f *fixtura) marcar(aula, aluno uuid.UUID, estado string) {
	f.t.Helper()
	var just *string
	if estado == "FJ" {
		j := "Atestado"
		just = &j
	}
	f.sql(`INSERT INTO chamada (aula_id, aluno_id, estado, justificativa, lancado_por) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (aula_id, aluno_id) DO UPDATE SET estado = EXCLUDED.estado, justificativa = EXCLUDED.justificativa`,
		aula, aluno, estado, just, f.prof.UsuarioID)
}

// fecharTd fecha o primeiro período de uma disciplina da turma, pelo serviço, e devolve o id do fechamento.
func (f *fixtura) fecharTd(turma, disciplina uuid.UUID) uuid.UUID {
	f.t.Helper()
	fech, err := f.av.FecharPeriodo(ctx, f.prof, turma, disciplina, f.periodos[0])
	f.ok(err)
	return fech.ID
}

func (f *fixtura) celulaDe(q quadro.QuadroTurma, aluno, disciplina uuid.UUID) quadro.CelulaQuadro {
	f.t.Helper()
	for _, c := range q.Celulas {
		if c.AlunoID == aluno && c.DisciplinaID == disciplina {
			return c
		}
	}
	f.t.Fatalf("célula do aluno %s na disciplina %s fora do quadro", aluno, disciplina)
	return quadro.CelulaQuadro{}
}

func (f *fixtura) alunoDe(q quadro.QuadroTurma, aluno uuid.UUID) quadro.AlunoQuadro {
	f.t.Helper()
	for _, a := range q.Alunos {
		if a.ID == aluno {
			return a
		}
	}
	f.t.Fatalf("aluno %s fora do quadro", aluno)
	return quadro.AlunoQuadro{}
}

// CT-M8b-02i TestFrequenciaPorDisciplinaNoQuadro (D-72 B): o quadro e o boletim mostram, por disciplina, só as
// aulas dela; a total é a de todas, e o resultado sai da total.
func TestFrequenciaPorDisciplinaNoQuadro(t *testing.T) {
	f := novaFixtura(t, 4)
	lp, mat, ef, cie := f.disciplina("Língua Portuguesa"), f.disciplina("Matemática"), f.disciplina("Educação Física"), f.disciplina("Ciências")
	turma, tds, alunos := f.novaTurmaCom("7ºA", dominio.OrganizacaoPorDisciplina, []uuid.UUID{lp, mat, ef, cie}, "Davi")
	tdLP, tdMAT, tdEF, tdCIE := tds[0], tds[1], tds[2], tds[3]

	// Antes do dia: LP 18, MAT 18, EF 9 e CIE 20 aulas, todas com presença.
	n := 0
	for d := 0; d < 18; d++ {
		dia := f.diaLetivo(turma, n)
		n++
		f.novaAula(dia, 1, &tdLP, alunos, "P")
		f.novaAula(dia, 2, &tdMAT, alunos, "P")
		f.novaAula(dia, 3, &tdCIE, alunos, "P")
		if d < 9 {
			f.novaAula(dia, 4, &tdEF, alunos, "P")
		}
	}
	// No dia: 5 aulas (LP × 2, MAT × 2, EF × 1) e o aluno falta às 5; mais duas de Ciências, presentes.
	dia := f.diaLetivo(turma, n)
	n++
	f.novaAula(dia, 1, &tdLP, alunos, "F")
	f.novaAula(dia, 2, &tdLP, alunos, "F")
	f.novaAula(dia, 3, &tdMAT, alunos, "F")
	f.novaAula(dia, 4, &tdMAT, alunos, "F")
	f.novaAula(dia, 5, &tdEF, alunos, "F")
	f.novaAula(dia, 6, &tdCIE, alunos, "P")
	f.novaAula(f.diaLetivo(turma, n), 1, &tdCIE, alunos, "P")

	q := f.quadro(turma)
	davi := alunos[0].ID
	quer := []struct {
		nome   string
		disc   uuid.UUID
		freq   string
		faltas int
	}{
		{"LP: 20 aulas, 2 faltas", lp, "90", 2},
		{"MAT: 20 aulas, 2 faltas", mat, "90", 2},
		{"EF: 10 aulas, 1 falta", ef, "90", 1},
		{"CIE: 20 aulas, 0 falta", cie, "100", 0},
	}
	for _, k := range quer {
		c := f.celulaDe(q, davi, k.disc)
		if texto(c.FrequenciaAnual) != k.freq || c.FaltasAnuais != k.faltas {
			t.Errorf("CT-M8b-02i quadro %s: %s%% e %d faltas", k.nome, texto(c.FrequenciaAnual), c.FaltasAnuais)
		}
		// O resultado vem da total (92,9%): ninguém reprova por frequência.
		if c.Resultado.AbaixoFrequencia {
			t.Errorf("CT-M8b-02i %s: abaixo da frequência mínima, mas a total é 92,9%%", k.nome)
		}
	}
	a := f.alunoDe(q, davi)
	if texto(a.FrequenciaTotal) != "92.9" || a.FaltasTotais != 5 || a.FaltasJustificadasTotais != 0 {
		t.Errorf("CT-M8b-02i total: %s%%, %d faltas; esperava 92,9%% e 5", texto(a.FrequenciaTotal), a.FaltasTotais)
	}
	if got := a.Frequencia[0]; got.Dias != 70 || got.Faltas != 5 {
		t.Errorf("CT-M8b-02i total do período: %+v, esperava 70 aulas e 5 faltas", got)
	}

	b, err := f.bol.MontarBoletim(ctx, turma, davi, f.admin)
	f.ok(err)
	if !b.FrequenciaPorDisciplina {
		t.Error("CT-M8b-02i: a turma é por disciplina, e o boletim deveria mostrar a coluna de frequência")
	}
	if texto(b.FrequenciaAnual) != "92.9" || b.FaltasAnuais != 5 {
		t.Errorf("CT-M8b-02i boletim, total: %s%% e %d faltas", texto(b.FrequenciaAnual), b.FaltasAnuais)
	}
	porNome := map[string]struct {
		freq   string
		faltas int
	}{"Língua Portuguesa": {"90", 2}, "Matemática": {"90", 2}, "Educação Física": {"90", 1}, "Ciências": {"100", 0}}
	for _, d := range b.Disciplinas {
		w := porNome[d.Nome]
		if texto(d.FrequenciaAnual) != w.freq || d.FaltasAnuais != w.faltas || d.Faltas[0].Total != w.faltas {
			t.Errorf("CT-M8b-02i boletim %s: %s%% e %d faltas (período %d)", d.Nome, texto(d.FrequenciaAnual), d.FaltasAnuais, d.Faltas[0].Total)
		}
	}
}

// CT-M8b-06i TestDisciplinaSemAulaNoBoletim: a disciplina sem aula dada tem frequência nula ("—") e 0 falta, e o
// resultado dela sai da total do aluno.
func TestDisciplinaSemAulaNoBoletim(t *testing.T) {
	f := novaFixtura(t, 4)
	lp, mat := f.disciplina("Língua Portuguesa"), f.disciplina("Matemática")
	turma, tds, alunos := f.novaTurmaCom("7ºA", dominio.OrganizacaoPorDisciplina, []uuid.UUID{lp, mat}, "Davi")
	for d := 0; d < 30; d++ {
		estado := "P"
		if d < 3 {
			estado = "F"
		}
		f.novaAula(f.diaLetivo(turma, d), 1, &tds[1], alunos, estado)
	}
	b, err := f.bol.MontarBoletim(ctx, turma, alunos[0].ID, f.admin)
	f.ok(err)
	for _, d := range b.Disciplinas {
		switch d.Nome {
		case "Matemática":
			if texto(d.FrequenciaAnual) != "90" || d.FaltasAnuais != 3 {
				t.Errorf("MAT: %s%% e %d faltas, esperava 90%% e 3", texto(d.FrequenciaAnual), d.FaltasAnuais)
			}
		case "Língua Portuguesa":
			if d.FrequenciaAnual != nil || d.FaltasAnuais != 0 {
				t.Errorf("LP sem aula: %v e %d faltas; esperava nulo e 0 (nunca 0%%)", d.FrequenciaAnual, d.FaltasAnuais)
			}
		}
	}
	if texto(b.FrequenciaAnual) != "90" {
		t.Errorf("total = %s, esperava 90", texto(b.FrequenciaAnual))
	}
}

// CT-M8b-03 e 03b TestFrequenciaCongeladaNoFechamento / TestReaberturaVoltaAoVivo: MAT fecha com 2 faltas em
// 20 aulas; depois uma falta vira presença e uma aula de MAT entra; a frequência de MAT não muda, a de LP (aberta)
// muda, e a total soma as duas partes. Reabrir volta ao vivo; fechar de novo congela o novo valor.
func TestFrequenciaCongeladaNoFechamento(t *testing.T) {
	f := novaFixtura(t, 4)
	lp, mat := f.disciplina("Língua Portuguesa"), f.disciplina("Matemática")
	turma, tds, alunos := f.novaTurmaCom("7ºA", dominio.OrganizacaoPorDisciplina, []uuid.UUID{lp, mat}, "Davi")
	davi := alunos[0].ID
	var aulasMat, aulasLP []uuid.UUID
	for d := 0; d < 20; d++ {
		dia := f.diaLetivo(turma, d)
		estado := "P"
		if d < 2 {
			estado = "F"
		}
		aulasMat = append(aulasMat, f.novaAula(dia, 1, &tds[1], alunos, estado))
		aulasLP = append(aulasLP, f.novaAula(dia, 2, &tds[0], alunos, "P"))
	}
	fechMat := f.fecharTd(turma, mat)

	leitura := func() (matFreq, lpFreq, totalFreq string, matAulas, matFaltas int) {
		q := f.quadro(turma)
		cm, cl := f.celulaDe(q, davi, mat), f.celulaDe(q, davi, lp)
		return texto(cm.FrequenciaAnual), texto(cl.FrequenciaAnual), texto(f.alunoDe(q, davi).FrequenciaTotal),
			cm.Periodos[0].Dias, cm.FaltasAnuais
	}

	// Correções depois do fechamento de MAT.
	f.marcar(aulasMat[0], davi, "P")
	f.novaAula(f.diaLetivo(turma, 20), 1, &tds[1], alunos, "P")
	f.marcar(aulasLP[5], davi, "F")

	t.Run("CT-M8b-03 MAT congelada, LP ao vivo, total soma as partes", func(t *testing.T) {
		m, l, tot, aulas, faltas := leitura()
		if m != "90" || aulas != 20 || faltas != 2 {
			t.Errorf("MAT: %s%%, %d aulas e %d faltas; esperava 90%%, 20 e 2", m, aulas, faltas)
		}
		if l != "95" {
			t.Errorf("LP ao vivo: %s%%, esperava 95", l)
		}
		if tot != "92.5" {
			t.Errorf("total: %s%%, esperava 92,5 (3 faltas em 40 aulas)", tot)
		}
		b, err := f.bol.MontarBoletim(ctx, turma, davi, f.admin)
		f.ok(err)
		if texto(b.FrequenciaAnual) != "92.5" || b.FaltasAnuais != 3 {
			t.Errorf("boletim: total %s%% e %d faltas", texto(b.FrequenciaAnual), b.FaltasAnuais)
		}
	})

	t.Run("CT-M8b-03b reabrir volta ao vivo e fechar de novo congela o novo valor", func(t *testing.T) {
		f.ok(f.av.ReabrirPeriodo(ctx, f.coord, fechMat))
		m, _, _, aulas, faltas := leitura()
		if m != "95.2" || aulas != 21 || faltas != 1 {
			t.Errorf("MAT reaberta: %s%%, %d aulas e %d faltas; esperava 95,2, 21 e 1", m, aulas, faltas)
		}
		f.fecharTd(turma, mat)
		f.marcar(aulasMat[10], davi, "F") // depois do novo fechamento: não muda
		m, _, _, aulas, faltas = leitura()
		if m != "95.2" || aulas != 21 || faltas != 1 {
			t.Errorf("MAT fechada de novo: %s%%, %d aulas e %d faltas; esperava 95,2, 21 e 1", m, aulas, faltas)
		}
		var n int
		f.ok(f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM frequencia_fechada WHERE fechamento_id = $1`, fechMat).Scan(&n))
		if n == 0 {
			t.Error("as linhas do fechamento reaberto deveriam continuar no banco")
		}
	})
}

// CT-M8b-11 TestAlunoInativoCongelado: o aluno desativado depois do fechamento tem boletim com o valor congelado.
func TestAlunoInativoCongelado(t *testing.T) {
	f := novaFixtura(t, 4)
	mat := f.disciplina("Matemática")
	turma, tds, alunos := f.novaTurmaCom("7ºA", dominio.OrganizacaoPorDisciplina, []uuid.UUID{mat}, "Davi", "Elisa")
	davi := alunos[0].ID
	var aulas []uuid.UUID
	for d := 0; d < 10; d++ {
		estado := "P"
		if d < 2 {
			estado = "F"
		}
		aulas = append(aulas, f.novaAula(f.diaLetivo(turma, d), 1, &tds[0], alunos, estado, "P"))
	}
	f.fecharTd(turma, mat)
	f.sql(`UPDATE aluno SET ativo = false, data_saida = '2026-03-01' WHERE id = $1`, davi)
	f.marcar(aulas[0], davi, "P") // correção depois do fechamento: o congelado não muda

	var linhas int
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT count(*) FROM frequencia_fechada WHERE aluno_id = $1`, davi).Scan(&linhas))
	if linhas != 1 {
		t.Errorf("aluno desativado com %d linhas congeladas, esperava 1", linhas)
	}
	b, err := f.bol.MontarBoletim(ctx, turma, davi, f.admin)
	f.ok(err)
	if texto(b.FrequenciaAnual) != "80" || b.FaltasAnuais != 2 {
		t.Errorf("boletim do aluno desativado: %s%% e %d faltas; esperava o congelado, 80%% e 2", texto(b.FrequenciaAnual), b.FaltasAnuais)
	}
}

// CT-M8b-09 TestRegenciaCongelaComOUltimoFechamento (D-76 A, decisão do responsável de 2026-11-15): turma com regente, 49 aulas e 3 faltas.
// LP fecha; uma falta vira presença; MAT (a última) fecha; uma presença vira falta. Antes do último fechamento,
// tudo ao vivo (47/49 = 95,9%); depois, congela 95,9% e a correção posterior não muda nada.
func TestRegenciaCongelaComOUltimoFechamento(t *testing.T) {
	f := novaFixtura(t, 4)
	lp, mat := f.disciplina("Língua Portuguesa"), f.disciplina("Matemática")
	turma, _, alunos := f.novaTurmaCom("4ºC", dominio.OrganizacaoUnidocente, []uuid.UUID{lp, mat}, "Ana")
	ana := alunos[0].ID
	var aulas []uuid.UUID
	for d := 0; d < 49; d++ {
		estado := "P"
		if d < 3 {
			estado = "F"
		}
		aulas = append(aulas, f.novaAula(f.diaLetivo(turma, d), 1, nil, alunos, estado))
	}
	confere := func(momento, freq string, faltas int) {
		t.Helper()
		q := f.quadro(turma)
		for _, d := range []uuid.UUID{lp, mat} {
			c := f.celulaDe(q, ana, d)
			if texto(c.FrequenciaAnual) != freq || c.FaltasAnuais != faltas || c.Periodos[0].Dias != 49 {
				t.Errorf("CT-M8b-09 %s: linha %s%%, %d faltas, %d aulas; esperava %s%%, %d e 49", momento, texto(c.FrequenciaAnual), c.FaltasAnuais, c.Periodos[0].Dias, freq, faltas)
			}
		}
		a := f.alunoDe(q, ana)
		if texto(a.FrequenciaTotal) != freq || a.FaltasTotais != faltas || a.Frequencia[0].Dias != 49 {
			t.Errorf("CT-M8b-09 %s: total %s%%, %d faltas, %d aulas; esperava %s%%, %d e 49 (e não 98)", momento, texto(a.FrequenciaTotal), a.FaltasTotais, a.Frequencia[0].Dias, freq, faltas)
		}
		b, err := f.bol.MontarBoletim(ctx, turma, ana, f.admin)
		f.ok(err)
		if texto(b.FrequenciaAnual) != freq || b.FaltasAnuais != faltas || b.FrequenciaPorDisciplina {
			t.Errorf("CT-M8b-09 %s: boletim %s%%, %d faltas, coluna por disciplina %v", momento, texto(b.FrequenciaAnual), b.FaltasAnuais, b.FrequenciaPorDisciplina)
		}
	}
	confere("ao vivo", "93.9", 3)
	f.fecharTd(turma, lp)
	f.marcar(aulas[0], ana, "P") // a falta do dia 3 vira presença: vale para todas as disciplinas
	confere("depois de LP fechar, antes de MAT", "95.9", 2)
	f.fecharTd(turma, mat)
	f.marcar(aulas[30], ana, "F") // depois do último fechamento: não muda
	confere("depois de MAT fechar", "95.9", 2)

	// Reabrir uma disciplina devolve o período ao vivo, com a correção feita depois do fechamento.
	var fech uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT f.id FROM fechamento f JOIN turma_disciplina td ON td.id = f.turma_disciplina_id
		WHERE td.turma_id = $1 AND td.disciplina_id = $2 AND f.situacao = 'fechado'`, turma, mat).Scan(&fech))
	f.ok(f.av.ReabrirPeriodo(ctx, f.coord, fech))
	confere("MAT reaberta", "93.9", 3)
}

// aulasDe cria n aulas da disciplina (10 por dia, a partir do dia base), com as faltas primeiras faltadas e as demais
// presentes, e devolve o próximo dia livre.
func (f *fixtura) aulasDe(turma uuid.UUID, td uuid.UUID, alunos []dominio.Aluno, base, n, faltas int) int {
	f.t.Helper()
	dia := base
	var id uuid.UUID
	for k := 0; k < n; k++ {
		ordem := k%10 + 1
		if ordem == 1 {
			id = f.diaLetivo(turma, dia)
			dia++
		}
		estado := "P"
		if k < faltas {
			estado = "F"
		}
		f.novaAula(id, ordem, &td, alunos, estado)
	}
	return dia
}

// fecharAno dá nota (um objetivo A por período) e fecha os períodos de todas as disciplinas, para que o resultado
// deixe de ser "em curso" e a frequência passe a ser julgada.
func (f *fixtura) fecharAno(turma uuid.UUID, alunos []dominio.Aluno, discs ...uuid.UUID) {
	f.t.Helper()
	for _, d := range discs {
		for _, p := range f.periodos {
			objs, err := f.av.CriarObjetivos(ctx, f.prof, turma, dominio.CriarObjetivosReq{PeriodoID: p, DisciplinaID: d,
				Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Objetivo"}}})
			f.ok(err)
			var alt []dominio.AlteracaoAvaliacao
			for _, a := range alunos {
				alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
			}
			_, err = f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: turma, DisciplinaID: d, PeriodoID: p, Alteracoes: alt})
			f.ok(err)
			_, err = f.av.FecharPeriodo(ctx, f.prof, turma, d, p)
			f.ok(err)
		}
	}
}

// CT-M8b-01 e 01b TestQuadroResultadoPelaTotal (D-75 A), nos dois sentidos, no quadro e no boletim, com o ano
// fechado e com nota (sem isso o resultado sai "em curso" antes de olhar a frequência): a reprovação por frequência
// é do aluno, julgada pela frequência total, e nunca pela da própria disciplina.
func TestQuadroResultadoPelaTotal(t *testing.T) {
	casos := []struct {
		nome         string
		aulasLP      int
		faltasLP     int
		aulasEF      int
		faltasEF     int
		linhaLP      string
		linhaEF      string
		total        string
		situacaoLP   calculo.SituacaoResultado
		situacaoEF   calculo.SituacaoResultado
		situacaoGera calculo.SituacaoResultado
	}{
		// EF 7/10 = 70%, LP 70/70 = 100%; total 77/80 = 96,3%: ninguém reprova, nem EF.
		{"CT-M8b-01 linha baixa e total alta: aprovado", 70, 0, 10, 3, "100", "70", "96.3",
			calculo.SituacaoAprovado, calculo.SituacaoAprovado, calculo.SituacaoAprovado},
		// LP 10/10 = 100%, EF 30/70 = 42,9%; total 40/80 = 50%: reprova por frequência, inclusive LP.
		{"CT-M8b-01b linha alta e total baixa: reprovado por frequência", 10, 0, 70, 40, "100", "42.9", "50",
			calculo.SituacaoReprovadoFrequencia, calculo.SituacaoReprovadoFrequencia, calculo.SituacaoReprovadoFrequencia},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novaFixtura(t, 4)
			lp, ef := f.disciplina("Língua Portuguesa"), f.disciplina("Educação Física")
			turma, tds, alunos := f.novaTurmaCom("7ºB", dominio.OrganizacaoPorDisciplina, []uuid.UUID{lp, ef}, "Davi")
			dia := f.aulasDe(turma, tds[0], alunos, 0, c.aulasLP, c.faltasLP)
			f.aulasDe(turma, tds[1], alunos, dia, c.aulasEF, c.faltasEF)
			f.fecharAno(turma, alunos, lp, ef)

			davi := alunos[0].ID
			q := f.quadro(turma)
			cl, ce := f.celulaDe(q, davi, lp), f.celulaDe(q, davi, ef)
			if texto(cl.FrequenciaAnual) != c.linhaLP || texto(ce.FrequenciaAnual) != c.linhaEF {
				t.Fatalf("frequência das linhas: LP %s%% e EF %s%%, esperava %s%% e %s%%", texto(cl.FrequenciaAnual), texto(ce.FrequenciaAnual), c.linhaLP, c.linhaEF)
			}
			if got := texto(f.alunoDe(q, davi).FrequenciaTotal); got != c.total {
				t.Fatalf("frequência total = %s%%, esperava %s%%", got, c.total)
			}
			if cl.Resultado.Situacao != c.situacaoLP || ce.Resultado.Situacao != c.situacaoEF {
				t.Errorf("quadro: LP %s e EF %s, esperava %s e %s", cl.Resultado.Situacao, ce.Resultado.Situacao, c.situacaoLP, c.situacaoEF)
			}

			b, err := f.bol.MontarBoletim(ctx, turma, davi, f.admin)
			f.ok(err)
			if texto(b.FrequenciaAnual) != c.total {
				t.Errorf("boletim: total %s%%, esperava %s%%", texto(b.FrequenciaAnual), c.total)
			}
			if b.Resultado.Situacao != c.situacaoGera {
				t.Errorf("boletim: resultado geral %s, esperava %s", b.Resultado.Situacao, c.situacaoGera)
			}
		})
	}
}

// M-1 TestQuadroTotalUmaOrigem: a frequência total anual do aluno no quadro (perfil atual) é a mesma que decide a
// linha (Linha.FrequenciaTotal, perfil da linha), e o abaixoFrequencia combina com ela. Se uma passar a divergir (M11),
// a origem precisa ser unificada (contrato, 14.1).
func TestQuadroTotalUmaOrigem(t *testing.T) {
	f := novaFixtura(t, 4)
	lp, ef := f.disciplina("Língua Portuguesa"), f.disciplina("Educação Física")
	turma, tds, alunos := f.novaTurmaCom("7ºB", dominio.OrganizacaoPorDisciplina, []uuid.UUID{lp, ef}, "Davi")
	dia := f.aulasDe(turma, tds[0], alunos, 0, 10, 0)
	f.aulasDe(turma, tds[1], alunos, dia, 70, 40)
	f.fecharAno(turma, alunos, lp, ef)

	q := f.quadro(turma)
	davi := alunos[0].ID
	total := f.alunoDe(q, davi).FrequenciaTotal
	for _, d := range []uuid.UUID{lp, ef} {
		c := f.celulaDe(q, davi, d)
		if texto(total) != texto(c.Resultado.Frequencia) {
			t.Errorf("total do aluno %s%% e a frequência do resultado da linha %s%% divergem", texto(total), texto(c.Resultado.Frequencia))
		}
		abaixo := total != nil && total.LessThan(q.Perfil.FrequenciaMinima)
		if c.Resultado.Situacao == calculo.SituacaoReprovadoFrequencia != abaixo {
			t.Errorf("resultado %s não combina com a total %s%% e mínima %s", c.Resultado.Situacao, texto(total), q.Perfil.FrequenciaMinima)
		}
	}
}
