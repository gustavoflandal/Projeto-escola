package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/notas"
)

// Avaliação por notas na demonstração (M9a, contrato 10.7). A semeadura só roda em alcance_demo: em outro
// banco *_demo (por exemplo alcance_equiv_demo, usado pela equivalência) ela é pulada, para não mudar os
// valores que aquele banco precisa manter.
//
// Tudo passa pelos serviços: a nota nunca é gravada aqui, só os lançamentos (valor, ausência, dispensa) e a
// modalidade de cada período. O perfil do ano não muda: o modelo Brasil já permite as três modalidades, e a
// modalidade por período não é item estrutural (o perfil trava no primeiro lançamento, mas isso não impede
// a escolha da modalidade de um período ainda sem lançamento). A ordem importa em cada período: modalidade,
// instrumentos, lançamentos, fechamento.

// bancoDasNotas é o único banco em que a semeadura de prova roda.
const bancoDasNotas = "alcance_demo"

// semearNotasNoBanco diz se a semeadura de prova roda no banco conectado (nome exato, e não o sufixo).
func semearNotasNoBanco(atual string) bool { return atual == bancoDasNotas }

// Nomes inventados (nenhum aluno real).
var alunos8A = []string{
	"Amanda Rezende Prado", "Bruno Salles Cardim", "Cíntia Aguiar Leme", "Diego Fontoura Reis", "Eloá Mattos Barroso",
	"Flávio Ornelas Pinto", "Giovana Tavares Lage", "Hugo Meireles Dória", "Iara Camargo Silveira", "Josué Prado Linhares",
}

// instrumentoDemo descreve um instrumento a criar.
type instrumentoDemo struct {
	tipo      dominio.TipoInstrumento
	ref, desc string
	peso, max string
	politica  dominio.PoliticaAusencia
	data      dominio.Data
}

// padraoNotas são as notas, em décimos, que giram pelos alunos e instrumentos.
var padraoNotas = []int64{95, 82, 71, 64, 88, 55, 77, 91, 68, 84}

// notaDemo devolve a nota do aluno ai no instrumento ii, na escala do instrumento (10 ou 100).
func notaDemo(ai, ii, semente int, maximo string) decimal.Decimal {
	v := padraoNotas[(ai+ii*3+semente*7)%len(padraoNotas)]
	if maximo == "100" {
		return decimal.NewFromInt(v)
	}
	return decimal.New(v, -1)
}

func textoNota(s string) dominio.NotaTexto {
	return *dominio.NovaNotaTexto(decimal.RequireFromString(s))
}

// situacaoDemo é a exceção de um aluno num instrumento: ausente, dispensado ou pendente (sem lançamento).
type situacaoDemo int

const (
	semExcecao situacaoDemo = iota
	ausente
	dispensado
	pendente
)

// excecaoDemo é a situação especial do aluno ai (índice na turma) no instrumento ii do período.
type excecaoDemo struct{ aluno, instrumento int }

// semearNotas cria o 8ºA (2026) e lança as notas pelos serviços.
func semearNotas(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico, admin, coordenacao dominio.Ator,
	docentes map[string]dominio.Ator, anoID uuid.UUID, porNome map[string]uuid.UUID) error {
	initDiscIDParaNome(porNome)
	svcNotas := notas.Novo(aplicacao.ArmazemNotas{Banco: b, Auditoria: motorDemo})
	svcAv := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})
	r := b.Repos()

	turma, err := esc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: anoID, Nome: "8ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina})
	if err != nil {
		return fmt.Errorf("turma 8ºA: %w", err)
	}
	var vinculos []escolar.VinculoNovo
	for _, nome := range []string{"Matemática", "Ciências", "Língua Portuguesa", "História", "Geografia", "Arte", "Educação Física", "Língua Inglesa"} {
		id := docentes[nome].UsuarioID
		vinculos = append(vinculos, escolar.VinculoNovo{DisciplinaID: porNome[nome], ProfessorID: &id})
	}
	if _, err := esc.DefinirVinculos(ctx, admin, turma.ID, vinculos); err != nil {
		return fmt.Errorf("vínculos do 8ºA: %w", err)
	}
	for i, n := range alunos8A {
		nome := n
		nasc := dominio.NovaData(2012, time.Month(1+i%12), 3+i*2)
		if _, err := esc.CriarAluno(ctx, coordenacao, turma.ID, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc}); err != nil {
			return fmt.Errorf("aluno %s: %w", nome, err)
		}
	}
	alunos, err := esc.Alunos(ctx, coordenacao, turma.ID, false)
	if err != nil {
		return err
	}
	per := map[int]uuid.UUID{}
	for n := 1; n <= 4; n++ {
		if per[n], err = periodoNumID(ctx, r, turma.ID, n); err != nil {
			return err
		}
	}

	d := func(m, dia int) dominio.Data { return dominio.NovaData(2026, time.Month(m), dia) }
	mat, cie, lp := docentes["Matemática"], docentes["Ciências"], docentes["Língua Portuguesa"]

	// 1. Modalidades, antes de qualquer lançamento (a administração escolhe; o professor só vê, D-87).
	if err := definirModalidades(ctx, svcNotas, admin, turma.ID, porNome["Matemática"], per, map[int]string{1: "notas", 2: "notas", 3: "notas", 4: "notas"}, nil); err != nil {
		return err
	}
	if err := definirModalidades(ctx, svcNotas, admin, turma.ID, porNome["Língua Portuguesa"], per, map[int]string{2: "notas", 3: "notas", 4: "notas"}, nil); err != nil {
		return err
	}
	if err := definirModalidades(ctx, svcNotas, admin, turma.ID, porNome["Ciências"], per, map[int]string{3: "mista", 4: "mista"},
		&notas.PesosMistaEntrada{Objetivos: textoNota("0.4"), Notas: textoNota("0.6")}); err != nil {
		return err
	}

	// 2. Matemática por notas nos quatro bimestres. Três instrumentos por bimestre (pesos de 1 a 3, um de
	// valor máximo 100); o 4º, aberto, ganha um quarto instrumento ainda sem nota.
	matInstr := map[int][]instrumentoDemo{
		1: {
			{dominio.TipoProva, "P1", "Prova de números racionais", "2", "10", dominio.AusenciaFora, d(3, 10)},
			{dominio.TipoTrabalho, "T1", "Trabalho em grupo: frações no cotidiano", "1", "10", dominio.AusenciaFora, d(3, 31)},
			{dominio.TipoProva, "P2", "Prova bimestral", "3", "10", dominio.AusenciaZero, d(4, 17)},
		},
		2: {
			{dominio.TipoProva, "P3", "Prova de equações", "2", "10", dominio.AusenciaFora, d(5, 12)},
			{dominio.TipoSeminario, "S1", "Seminário de geometria", "1", "10", dominio.AusenciaFora, d(6, 9)},
			{dominio.TipoProva, "P4", "Prova bimestral (vale 100)", "3", "100", dominio.AusenciaZero, d(7, 3)},
		},
		3: {
			{dominio.TipoProva, "P5", "Prova de proporcionalidade", "2", "10", dominio.AusenciaFora, d(8, 18)},
			{dominio.TipoProjeto, "J1", "Projeto de estatística", "1", "10", dominio.AusenciaFora, d(9, 8)},
			{dominio.TipoProva, "P6", "Prova bimestral", "3", "10", dominio.AusenciaZero, d(9, 29)},
		},
		4: {
			{dominio.TipoProva, "P7", "Prova de potências", "2", "10", dominio.AusenciaFora, d(10, 8)},
			{dominio.TipoTrabalho, "T2", "Lista de problemas", "1", "10", dominio.AusenciaFora, d(10, 15)},
			{dominio.TipoProva, "P8", "Prova bimestral", "3", "10", dominio.AusenciaZero, d(10, 23)},
			{dominio.TipoTrabalho, "T3", "Trabalho final (ainda não aplicado)", "1", "10", dominio.AusenciaFora, d(10, 27)},
		},
	}
	matExcecoes := map[int]map[excecaoDemo]situacaoDemo{
		1: {{2, 2}: ausente, {4, 0}: ausente, {9, 1}: dispensado},                   // P2 (zero) e P1 (fora) com ausência; T1 com dispensa
		2: {{1, 1}: ausente, {6, 2}: ausente},                                       // S1 (fora) e P4 (zero)
		4: {{1, 0}: ausente, {5, 2}: ausente, {7, 2}: pendente, {8, 1}: dispensado}, // P7 (fora) e P8 (zero) com ausência; P8 com um pendente (o T3 não tem nenhuma nota)
	}
	for n := 1; n <= 4; n++ {
		ids, err := criarInstrumentos(ctx, svcNotas, mat, turma.ID, porNome["Matemática"], per[n], matInstr[n])
		if err != nil {
			return fmt.Errorf("Matemática %dº: %w", n, err)
		}
		// O quarto instrumento do 4º bimestre não recebe nenhuma nota.
		aplicados := len(ids)
		if n == 4 {
			aplicados = 3
		}
		if err := lancarInstrumentos(ctx, svcNotas, mat, turma.ID, porNome["Matemática"], per[n], alunos, ids[:aplicados], matInstr[n][:aplicados], n, matExcecoes[n]); err != nil {
			return fmt.Errorf("Matemática %dº: %w", n, err)
		}
		if n < 4 {
			if _, err := svcAv.FecharPeriodo(ctx, mat, turma.ID, porNome["Matemática"], per[n]); err != nil {
				return fmt.Errorf("fechar Matemática %dº: %w", n, err)
			}
		}
	}

	// 3. Língua Portuguesa: objetivos no 1º; notas do 2º em diante (RN-14), dois instrumentos por bimestre.
	if err := fecharDisciplina(ctx, svcAv, lp, turma.ID, porNome["Língua Portuguesa"], []uuid.UUID{per[1]}, alunos, 40, []int{25}); err != nil {
		return fmt.Errorf("Língua Portuguesa 1º: %w", err)
	}
	lpInstr := map[int][]instrumentoDemo{
		2: {
			{dominio.TipoProva, "R1", "Interpretação de texto", "2", "10", dominio.AusenciaFora, d(5, 19)},
			{dominio.TipoTrabalho, "R2", "Produção de resenha", "1", "10", dominio.AusenciaFora, d(6, 23)},
		},
		3: {
			{dominio.TipoProva, "R3", "Gramática e ortografia", "2", "10", dominio.AusenciaZero, d(8, 25)},
			{dominio.TipoProjeto, "R4", "Jornal da turma", "2", "10", dominio.AusenciaFora, d(9, 22)},
		},
		4: {
			{dominio.TipoProva, "R5", "Leitura e interpretação", "2", "10", dominio.AusenciaFora, d(10, 13)},
			{dominio.TipoSeminario, "R6", "Seminário literário", "1", "10", dominio.AusenciaFora, d(10, 22)},
		},
	}
	lpExcecoes := map[int]map[excecaoDemo]situacaoDemo{3: {{5, 0}: ausente}}
	for n := 2; n <= 4; n++ {
		ids, err := criarInstrumentos(ctx, svcNotas, lp, turma.ID, porNome["Língua Portuguesa"], per[n], lpInstr[n])
		if err != nil {
			return fmt.Errorf("Língua Portuguesa %dº: %w", n, err)
		}
		if err := lancarInstrumentos(ctx, svcNotas, lp, turma.ID, porNome["Língua Portuguesa"], per[n], alunos, ids, lpInstr[n], n+3, lpExcecoes[n]); err != nil {
			return fmt.Errorf("Língua Portuguesa %dº: %w", n, err)
		}
		if n < 4 {
			if _, err := svcAv.FecharPeriodo(ctx, lp, turma.ID, porNome["Língua Portuguesa"], per[n]); err != nil {
				return fmt.Errorf("fechar Língua Portuguesa %dº: %w", n, err)
			}
		}
	}

	// 4. Ciências: objetivos nos dois primeiros bimestres; mista (0,4 objetivos / 0,6 notas) no 3º (fechado)
	// e no 4º (aberto), com um aluno sem objetivo avaliado (composição reduzida: só notas).
	if err := fecharDisciplina(ctx, svcAv, cie, turma.ID, porNome["Ciências"], []uuid.UUID{per[1], per[2]}, alunos, 41, []int{22, 18}); err != nil {
		return fmt.Errorf("Ciências 1º e 2º: %w", err)
	}
	cieInstr := map[int][]instrumentoDemo{
		3: {
			{dominio.TipoProva, "C1", "Prova de ecologia", "2", "10", dominio.AusenciaFora, d(9, 1)},
			{dominio.TipoTrabalho, "C2", "Relatório do experimento", "1", "10", dominio.AusenciaFora, d(9, 24)},
		},
		4: {
			{dominio.TipoProva, "C3", "Prova de corpo humano", "2", "10", dominio.AusenciaFora, d(10, 14)},
			{dominio.TipoTrabalho, "C4", "Maquete do sistema digestório", "1", "10", dominio.AusenciaFora, d(10, 22)},
		},
	}
	for n := 3; n <= 4; n++ {
		if err := avaliarObjetivosMista(ctx, svcAv, cie, turma.ID, porNome["Ciências"], per[n], alunos, n == 4); err != nil {
			return fmt.Errorf("Ciências %dº objetivos: %w", n, err)
		}
		ids, err := criarInstrumentos(ctx, svcNotas, cie, turma.ID, porNome["Ciências"], per[n], cieInstr[n])
		if err != nil {
			return fmt.Errorf("Ciências %dº: %w", n, err)
		}
		if err := lancarInstrumentos(ctx, svcNotas, cie, turma.ID, porNome["Ciências"], per[n], alunos, ids, cieInstr[n], n+5, nil); err != nil {
			return fmt.Errorf("Ciências %dº: %w", n, err)
		}
		if n == 3 {
			if _, err := svcAv.FecharPeriodo(ctx, cie, turma.ID, porNome["Ciências"], per[n]); err != nil {
				return fmt.Errorf("fechar Ciências 3º: %w", err)
			}
		}
	}

	// 5. As demais disciplinas, por objetivos: 1º ao 3º fechados e o 4º em andamento.
	for i, nome := range []string{"História", "Geografia"} {
		ator := docentes[nome]
		if err := fecharDisciplina(ctx, svcAv, ator, turma.ID, porNome[nome], []uuid.UUID{per[1], per[2], per[3]}, alunos, 42+i, []int{26, 22, 18}); err != nil {
			return fmt.Errorf("%s: %w", nome, err)
		}
		if err := avaliarParcial(ctx, svcAv, ator, turma.ID, porNome[nome], per[4], alunos, 44+i, 20); err != nil {
			return fmt.Errorf("%s 4º: %w", nome, err)
		}
	}
	return nil
}

// semearNotas2027 põe o 3º período de Língua Portuguesa do 6ºC (2027, perfil 1–10 com tabela) por notas,
// para a captura da faixa usada. Roda depois dos ajustes de Matemática do M8, que ficam como estavam.
func semearNotas2027(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico, admin, regente dominio.Ator,
	turmaID uuid.UUID, porNome map[string]uuid.UUID) error {
	svcNotas := notas.Novo(aplicacao.ArmazemNotas{Banco: b, Auditoria: motorDemo})
	lpID := porNome["Língua Portuguesa"]
	p3, err := periodoNumID(ctx, b.Repos(), turmaID, 3)
	if err != nil {
		return err
	}
	if err := definirModalidades(ctx, svcNotas, admin, turmaID, lpID, map[int]uuid.UUID{3: p3}, map[int]string{3: "notas"}, nil); err != nil {
		return fmt.Errorf("modalidade de 2027: %w", err)
	}
	d := func(m, dia int) dominio.Data { return dominio.NovaData(2027, time.Month(m), dia) }
	instr := []instrumentoDemo{
		{dominio.TipoProva, "L1", "Prova de interpretação", "2", "10", dominio.AusenciaFora, d(5, 25)},
		{dominio.TipoTrabalho, "L2", "Produção de texto", "1", "10", dominio.AusenciaFora, d(6, 10)},
		{dominio.TipoProva, "L3", "Prova bimestral", "3", "10", dominio.AusenciaZero, d(6, 24)},
	}
	ids, err := criarInstrumentos(ctx, svcNotas, regente, turmaID, lpID, p3, instr)
	if err != nil {
		return fmt.Errorf("instrumentos de 2027: %w", err)
	}
	alunos, err := esc.Alunos(ctx, regente, turmaID, false)
	if err != nil {
		return err
	}
	if err := lancarInstrumentos(ctx, svcNotas, regente, turmaID, lpID, p3, alunos, ids, instr, 1,
		map[excecaoDemo]situacaoDemo{{2, 2}: ausente}); err != nil {
		return fmt.Errorf("notas de 2027: %w", err)
	}
	return nil
}

// definirModalidades grava a modalidade dos períodos pedidos (PUT 9.1). pesos vale para as mistas.
func definirModalidades(ctx context.Context, svc *notas.Servico, ator dominio.Ator, turmaID, discID uuid.UUID,
	per map[int]uuid.UUID, modalidades map[int]string, pesos *notas.PesosMistaEntrada) error {
	var req notas.AlterarModalidadesReq
	for n := 1; n <= 6; n++ {
		m, ok := modalidades[n]
		if !ok {
			continue
		}
		alt := notas.AlteracaoModalidade{PeriodoID: per[n], Modalidade: m}
		if m == "mista" {
			alt.Pesos = pesos
		}
		req.Periodos = append(req.Periodos, alt)
	}
	if _, err := svc.AlterarModalidades(ctx, ator, turmaID, discID, req); err != nil {
		return fmt.Errorf("modalidades: %w", err)
	}
	return nil
}

func criarInstrumentos(ctx context.Context, svc *notas.Servico, ator dominio.Ator, turmaID, discID, periodoID uuid.UUID,
	lista []instrumentoDemo) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	for _, i := range lista {
		dto, err := svc.CriarInstrumento(ctx, ator, turmaID, notas.NovoInstrumentoReq{
			DisciplinaID: discID, PeriodoID: periodoID, Tipo: string(i.tipo), Referencia: i.ref, Descricao: i.desc,
			Peso: textoNota(i.peso), ValorMaximo: textoNota(i.max), Data: i.data, PoliticaAusencia: string(i.politica),
		})
		if err != nil {
			return nil, fmt.Errorf("instrumento %s: %w", i.ref, err)
		}
		ids = append(ids, dto.ID)
	}
	return ids, nil
}

// lancarInstrumentos lança, num lote, a nota de cada aluno ativo em cada instrumento, com as exceções
// (ausência, dispensa, pendente) indexadas por (posição do aluno, posição do instrumento).
func lancarInstrumentos(ctx context.Context, svc *notas.Servico, ator dominio.Ator, turmaID, discID, periodoID uuid.UUID,
	alunos []dominio.Aluno, ids []uuid.UUID, instr []instrumentoDemo, semente int, excecoes map[excecaoDemo]situacaoDemo) error {
	var alts []notas.AlteracaoNota
	for ai, al := range alunos {
		if !al.Ativo {
			continue
		}
		for ii, id := range ids {
			alt := notas.AlteracaoNota{InstrumentoID: id, AlunoID: al.ID}
			switch excecoes[excecaoDemo{ai, ii}] {
			case pendente:
				continue
			case ausente:
				alt.Ausente = true
			case dispensado:
				alt.Dispensado = true
			default:
				alt.Valor = dominio.NovaNotaTexto(notaDemo(ai, ii, semente, instr[ii].max))
			}
			alts = append(alts, alt)
		}
	}
	_, err := svc.LancarNotas(ctx, ator, notas.LancarNotasReq{TurmaID: turmaID, DisciplinaID: discID, PeriodoID: periodoID, Alteracoes: alts})
	return err
}

// avaliarObjetivosMista cria os objetivos do período misto e avalia todos os alunos. Com semUm, o último aluno
// fica com NAV em todos (nenhum objetivo avaliado): a composição dele é reduzida, só notas. Só no período
// aberto: o fechamento exige zero NAV.
func avaliarObjetivosMista(ctx context.Context, svc *svcavaliacao.Servico, ator dominio.Ator, turmaID, discID, periodoID uuid.UUID,
	alunos []dominio.Aluno, semUm bool) error {
	objs := objetivosPorDisc[discIDParaNome[discID]]
	criados, err := svc.CriarObjetivos(ctx, ator, turmaID, dominio.CriarObjetivosReq{PeriodoID: periodoID, DisciplinaID: discID, Objetivos: objs})
	if err != nil {
		return err
	}
	var alts []dominio.AlteracaoAvaliacao
	for ai, al := range alunos {
		if !al.Ativo {
			continue
		}
		for oi, obj := range criados {
			estado := estadoLimpo(46, ai, oi, 22)
			if semUm && ai == len(alunos)-1 {
				estado = dominio.EstadoNAV
			}
			alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: obj.ID, AlunoID: al.ID, Estado: estado})
		}
	}
	_, err = svc.GravarAvaliacoes(ctx, ator, dominio.GravarAvaliacoesReq{TurmaID: turmaID, DisciplinaID: discID, PeriodoID: periodoID, Alteracoes: alts})
	return err
}

// turmaPorNome acha uma turma pelo nome (os nomes da demonstração não se repetem).
func turmaPorNome(ctx context.Context, esc *escolar.Servico, admin dominio.Ator, nome string) (uuid.UUID, error) {
	pag, err := esc.Turmas(ctx, admin, nil, dominio.Paginacao{Pagina: 1, TamanhoPagina: 100})
	if err != nil {
		return uuid.Nil, err
	}
	for _, t := range pag.Itens {
		if t.Nome == nome {
			return t.ID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("turma %s não encontrada", nome)
}
