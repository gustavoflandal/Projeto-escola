package main

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// ResultadoConferencia resume a comparação entre planilha e sistema.
type ResultadoConferencia struct {
	Iguais       []ItemConferencia // CT-41: notas iguais até a 1ª casa decimal
	DashEsperado []ItemConferencia // CT-42: planilha=0, sistema="—"
	Divergencias []ItemConferencia // deve ser zero para aprovar a carga
}

// ItemConferencia é uma linha do relatório.
type ItemConferencia struct {
	AlunoNumero   int
	Disciplina    string
	Periodo       int
	NotaPlanilha  string  // valor lido da planilha (ex.: "5.4545" ou "0")
	NotaSistema   *string // arredondada a 1 casa; nil = "—"
	CausaProvavel string
}

// Conferir compara as notas calculadas pelo serviço `calculo` com os valores
// "% Atingido" de `carga.json` para o 1º e o 3º período (CT-41 e CT-42).
// Gera um relatório em Markdown com três seções.
func Conferir(ctx context.Context, carga CargaJSON, dsn string, w io.Writer) (ResultadoConferencia, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return ResultadoConferencia{}, fmt.Errorf("conectar: %w", err)
	}
	defer conn.Close(ctx)

	// Descobrir turma e alunos no banco.
	turmaID, err := buscarTurmaID(ctx, conn, carga.Turma.Nome, carga.Escola.AnoLetivo)
	if err != nil {
		return ResultadoConferencia{}, fmt.Errorf("turma: %w", err)
	}

	mapaAlunos, err := buscarAlunosDB(ctx, conn, turmaID)
	if err != nil {
		return ResultadoConferencia{}, fmt.Errorf("alunos: %w", err)
	}

	var res ResultadoConferencia

	// Conferir apenas períodos 1 e 3 (CT-41/CT-42).
	periodosConferir := map[int]bool{1: true, 3: true}

	for _, disc := range carga.Disciplinas {
		if !periodosConferir[disc.Periodo] {
			continue
		}

		// Buscar turma_disciplina e período no banco.
		tdID, periodoID, err := buscarTurmaDisciplinaEPeriodo(ctx, conn, turmaID, disc.Nome, disc.Periodo, carga.Escola.AnoLetivo)
		if err != nil {
			fmt.Fprintf(w, "aviso: %s B%d não encontrado no banco: %v\n", disc.Nome, disc.Periodo, err)
			continue
		}

		// Buscar objetivos do banco.
		objDB, err := buscarObjetivosDB(ctx, conn, tdID, periodoID)
		if err != nil {
			return res, fmt.Errorf("objetivos %s B%d: %w", disc.Nome, disc.Periodo, err)
		}

		// Para cada aluno, calcular a nota e comparar com a planilha.
		for _, aluno := range carga.Alunos {
			alunoID, ok := mapaAlunos[aluno.Numero]
			if !ok {
				continue
			}

			// Buscar avaliações do aluno nessa disciplina/periodo.
			estados, err := buscarAvaliacoesAluno(ctx, conn, alunoID, objDB)
			if err != nil {
				return res, fmt.Errorf("avaliações aluno %d: %w", aluno.Numero, err)
			}

			_, nota := calculo.NotaDoPeriodo(estados, perfilDaPlanilha())

			// Buscar nota da planilha para este aluno.
			notaPlanilha := buscarNotaPlanilha(disc.NotasPlanilha, aluno.Numero)

			// Comparar.
			item := ItemConferencia{
				AlunoNumero:  aluno.Numero,
				Disciplina:   disc.Nome,
				Periodo:      disc.Periodo,
				NotaPlanilha: notaPlanilha,
			}
			var exibida *decimal.Decimal
			if nota != nil {
				exibida = &nota.Exibida
				s := exibida.StringFixed(1)
				item.NotaSistema = &s
			}

			classificar(&res, item, exibida)
		}
	}

	GerarRelatorioConferencia(w, res, carga)
	return res, nil
}

// classificar adiciona o item à categoria correta.
func classificar(res *ResultadoConferencia, item ItemConferencia, notaSistema *decimal.Decimal) {
	planilhaZero := ehZeroOuVazio(item.NotaPlanilha)
	sistemaNull := notaSistema == nil

	switch {
	case sistemaNull && planilhaZero:
		// CT-42: planilha=0, sistema="—" (ausência total de marcação).
		item.CausaProvavel = "ausência total de marcação — planilha exibe 0, sistema exibe —"
		res.DashEsperado = append(res.DashEsperado, item)
	case sistemaNull && !planilhaZero:
		// Divergência: sistema diz "—" mas planilha tem nota positiva.
		item.CausaProvavel = "sistema calculou nota nula mas planilha tem nota > 0"
		res.Divergencias = append(res.Divergencias, item)
	case !sistemaNull && planilhaZero:
		// Divergência inesperada: sistema calculou nota mas planilha mostra 0.
		item.CausaProvavel = "planilha mostra 0 mas sistema calculou nota positiva"
		res.Divergencias = append(res.Divergencias, item)
	default:
		// Comparar notas arredondadas a 1 casa decimal.
		notaPlanArred := arredondarPlanilha(item.NotaPlanilha)
		sistemaStr := notaSistema.StringFixed(1)
		if notaPlanArred == sistemaStr {
			res.Iguais = append(res.Iguais, item)
		} else {
			item.CausaProvavel = fmt.Sprintf("planilha arredonda para %s, sistema calcula %s", notaPlanArred, sistemaStr)
			res.Divergencias = append(res.Divergencias, item)
		}
	}
}

// ehZeroOuVazio retorna true se a nota da planilha representa zero ou ausência.
func ehZeroOuVazio(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return false
	}
	return f == 0
}

// perfilDaPlanilha é o perfil de avaliação com que a planilha de 2026 foi feita: o modelo Brasil
// (escala de 0 a 10, uma casa, denominador cadastrados). A conferência compara o cálculo do sistema
// com ele.
func perfilDaPlanilha() calculo.PerfilEfetivo {
	return perfil.Efetivo(perfil.ModeloBrasil(), nil)
}

// arredondarPlanilha aplica o mesmo arredondamento (meia unidade para cima, 1 casa)
// ao valor da planilha para fins de comparação.
func arredondarPlanilha(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return ""
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return s
	}
	return calculo.Arredondar(d, 1).StringFixed(1)
}

// buscarNotaPlanilha encontra a nota da planilha para um aluno.
func buscarNotaPlanilha(notas []NotaPlanilhaJSON, alunoNum int) string {
	for _, n := range notas {
		if n.AlunoNumero == alunoNum {
			if n.Nota == nil {
				return "0"
			}
			return *n.Nota
		}
	}
	return "0" // sem nota na planilha = 0 (ausência)
}

// ─── Consultas ao banco ───────────────────────────────────────────────────────

func buscarTurmaID(ctx context.Context, conn *pgx.Conn, nomeTurma string, ano int) (fmt.Stringer, error) {
	type turmaIDResult struct{ v string }
	var id string
	err := conn.QueryRow(ctx, `
		SELECT t.id FROM turma t
		JOIN ano_letivo al ON al.id = t.ano_letivo_id
		WHERE lower(t.nome) = lower($1) AND al.ano = $2
	`, nomeTurma, ano).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("turma %q/%d: %w", nomeTurma, ano, err)
	}
	return turmaIDStr(id), nil
}

type turmaIDStr string

func (t turmaIDStr) String() string { return string(t) }

func buscarAlunosDB(ctx context.Context, conn *pgx.Conn, turmaID fmt.Stringer) (map[int]string, error) {
	rows, err := conn.Query(ctx,
		`SELECT numero, id FROM aluno WHERE turma_id = $1 AND ativo = true ORDER BY numero`,
		turmaID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	mapa := map[int]string{}
	for rows.Next() {
		var num int
		var id string
		if err := rows.Scan(&num, &id); err != nil {
			return nil, err
		}
		mapa[num] = id
	}
	return mapa, rows.Err()
}

type objDB struct {
	id    string
	ordem int
}

func buscarTurmaDisciplinaEPeriodo(ctx context.Context, conn *pgx.Conn, turmaID fmt.Stringer, nomeDisc string, periodo, ano int) (string, string, error) {
	var tdID, periodoID string
	err := conn.QueryRow(ctx, `
		SELECT td.id, b.id
		FROM turma_disciplina td
		JOIN disciplina d ON d.id = td.disciplina_id
		JOIN periodo b ON b.ano_letivo_id = td.turma_id
		WHERE td.turma_id = $1
		  AND lower(d.nome) = lower($2)
		  AND b.numero = $3
	`, turmaID.String(), nomeDisc, periodo).Scan(&tdID, &periodoID)
	if err != nil {
		// Tentar via join com ano_letivo.
		err = conn.QueryRow(ctx, `
			SELECT td.id, b.id
			FROM turma_disciplina td
			JOIN disciplina d ON d.id = td.disciplina_id
			JOIN turma t ON t.id = td.turma_id
			JOIN periodo b ON b.ano_letivo_id = t.ano_letivo_id AND b.numero = $3
			WHERE td.turma_id = $1
			  AND lower(d.nome) = lower($2)
		`, turmaID.String(), nomeDisc, periodo).Scan(&tdID, &periodoID)
		if err != nil {
			return "", "", err
		}
	}
	return tdID, periodoID, nil
}

func buscarObjetivosDB(ctx context.Context, conn *pgx.Conn, tdID, periodoID string) ([]objDB, error) {
	rows, err := conn.Query(ctx,
		`SELECT id, ordem FROM objetivo_turma WHERE turma_disciplina_id = $1 AND periodo_id = $2 AND ativo = true ORDER BY ordem`,
		tdID, periodoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var objs []objDB
	for rows.Next() {
		var o objDB
		if err := rows.Scan(&o.id, &o.ordem); err != nil {
			return nil, err
		}
		objs = append(objs, o)
	}
	return objs, rows.Err()
}

func buscarAvaliacoesAluno(ctx context.Context, conn *pgx.Conn, alunoID string, objs []objDB) ([]calculo.EstadoObjetivo, error) {
	// Construir mapa objID → estado.
	objIDs := make([]string, len(objs))
	for i, o := range objs {
		objIDs[i] = o.id
	}

	// Buscar avaliações existentes.
	mapaEstados := map[string]string{}
	if len(objIDs) > 0 {
		rows, err := conn.Query(ctx,
			`SELECT objetivo_turma_id, estado FROM avaliacao WHERE aluno_id = $1 AND objetivo_turma_id = ANY($2)`,
			alunoID, objIDs)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var oID, est string
			if err := rows.Scan(&oID, &est); err != nil {
				return nil, err
			}
			mapaEstados[oID] = est
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	// Montar slice de EstadoObjetivo.
	sort.Slice(objs, func(i, j int) bool { return objs[i].ordem < objs[j].ordem })
	estados := make([]calculo.EstadoObjetivo, len(objs))
	for i, o := range objs {
		est, ok := mapaEstados[o.id]
		if !ok {
			est = "NAV"
		}
		estados[i] = calculo.EstadoObjetivo{Estado: est, Ativo: true}
	}
	return estados, nil
}

// ─── Relatório ────────────────────────────────────────────────────────────────

// GerarRelatorioConferencia escreve o relatório em Markdown.
func GerarRelatorioConferencia(w io.Writer, res ResultadoConferencia, carga CargaJSON) {
	total := len(res.Iguais) + len(res.DashEsperado) + len(res.Divergencias)
	fmt.Fprintf(w, "# Relatório de Conferência — %s %d\n\n", carga.Turma.Nome, carga.Escola.AnoLetivo)
	fmt.Fprintf(w, "Gerado em: %s\n\n", time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(w, "Total de notas conferidas: %d (esperado: 144 = 12 alunos × 6 disciplinas × 2 bimestres)\n\n", total)

	// Seção 1: Iguais.
	fmt.Fprintf(w, "## 1. Iguais (%d/144 esperado: 119)\n\n", len(res.Iguais))
	if len(res.Iguais) > 0 {
		fmt.Fprintln(w, "| Aluno | Disciplina | Bimestre | Planilha | Sistema |")
		fmt.Fprintln(w, "|---|---|---|---|---|")
		for _, it := range res.Iguais {
			sis := "—"
			if it.NotaSistema != nil {
				sis = *it.NotaSistema
			}
			fmt.Fprintf(w, "| A%02d | %s | %dº | %s | %s |\n",
				it.AlunoNumero, it.Disciplina, it.Periodo, arredondarPlanilha(it.NotaPlanilha), sis)
		}
	} else {
		fmt.Fprintln(w, "_Nenhuma nota igual encontrada._")
	}
	fmt.Fprintln(w)

	// Seção 2: "—" esperado.
	fmt.Fprintf(w, "## 2. \"—\" conforme esperado (%d/144 esperado: 25)\n\n", len(res.DashEsperado))
	if len(res.DashEsperado) > 0 {
		fmt.Fprintln(w, "| Aluno | Disciplina | Bimestre | Planilha | Sistema | Causa |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|")
		for _, it := range res.DashEsperado {
			fmt.Fprintf(w, "| A%02d | %s | %dº | %s | — | %s |\n",
				it.AlunoNumero, it.Disciplina, it.Periodo, it.NotaPlanilha, it.CausaProvavel)
		}
	} else {
		fmt.Fprintln(w, `_Nenhuma nota "--" esperada encontrada._`)
	}
	fmt.Fprintln(w)

	// Seção 3: Divergências.
	fmt.Fprintf(w, "## 3. Divergências não previstas (%d — esperado: 0)\n\n", len(res.Divergencias))
	if len(res.Divergencias) == 0 {
		fmt.Fprintln(w, "**Nenhuma divergência. Carga aprovada para produção.**")
	} else {
		fmt.Fprintln(w, "> ⚠️ Divergências bloqueiam a carga em produção.")
		fmt.Fprintln(w, "| Aluno | Disciplina | Bimestre | Planilha | Sistema | Causa provável |")
		fmt.Fprintln(w, "|---|---|---|---|---|---|")
		for _, it := range res.Divergencias {
			sis := "—"
			if it.NotaSistema != nil {
				sis = *it.NotaSistema
			}
			fmt.Fprintf(w, "| A%02d | %s | %dº | %s | %s | %s |\n",
				it.AlunoNumero, it.Disciplina, it.Periodo, it.NotaPlanilha, sis, it.CausaProvavel)
		}
	}
}
