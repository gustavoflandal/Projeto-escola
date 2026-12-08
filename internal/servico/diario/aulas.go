package diario

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// turmaCarregada reúne o que todas as operações precisam saber da turma.
type turmaCarregada struct {
	acesso autorizacao.Acesso
	turma  dominio.Turma
	grades []dominio.GradeHoraria // só na turma por disciplina
	alunos []dominio.Aluno        // inclui os que saíram
}

func carregar(ctx context.Context, d Dados, ator dominio.Ator, turmaID uuid.UUID) (*turmaCarregada, error) {
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return nil, err
	}
	t, err := d.TurmaPorID(ctx, ator.UsuarioID, turmaID)
	if err != nil {
		return nil, err
	}
	c := &turmaCarregada{acesso: acesso, turma: t}
	if c.porDisciplina() {
		if c.grades, err = d.GradesHorarias(ctx, turmaID); err != nil {
			return nil, err
		}
	}
	if c.alunos, err = d.Alunos(ctx, turmaID, true); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *turmaCarregada) porDisciplina() bool {
	return c.turma.Organizacao == dominio.OrganizacaoPorDisciplina
}

// gradeVigente devolve a versão da grade válida na data (ADR-0015, item 3).
func (c *turmaCarregada) gradeVigente(data dominio.Data) *dominio.GradeHoraria {
	var g *dominio.GradeHoraria
	for i := range c.grades {
		if !c.grades[i].VigenteDesde.After(data.Time) {
			g = &c.grades[i]
		}
	}
	return g
}

// alunosDaChamada: ativos, ou que saíram depois da data, em ordem de número.
func (c *turmaCarregada) alunosDaChamada(data dominio.Data) []dominio.Aluno {
	var r []dominio.Aluno
	for _, a := range c.alunos {
		if a.Ativo || (a.DataSaida != nil && a.DataSaida.After(data.Time)) {
			r = append(r, a)
		}
	}
	slices.SortFunc(r, func(x, y dominio.Aluno) int { return x.Numero - y.Numero })
	return r
}

// aula é uma aula do dia, prevista (pela grade) ou gravada.
type aula struct {
	dia               dominio.DiaDoIntervalo
	ordem             int
	turmaDisciplinaID *uuid.UUID
	disciplina        *dominio.Referencia
	professor         *dominio.Referencia
	gravada           *dominio.AulaGravada
}

func (a aula) disciplinaID() *uuid.UUID {
	if a.disciplina == nil {
		return nil
	}
	return &a.disciplina.ID
}

// aulasDoDia monta as aulas de um dia (ADR-0015): uma por dia na turma com
// regente; as da grade vigente na turma por disciplina, com as gravadas
// prevalecendo sobre a grade na mesma ordem.
func (c *turmaCarregada) aulasDoDia(dia dominio.DiaDoIntervalo, gravadas []dominio.AulaGravada) []aula {
	if !dia.Letivo {
		return nil
	}
	porOrdem := map[int]aula{}
	if c.porDisciplina() {
		if g := c.gradeVigente(dia.Data); g != nil {
			for _, it := range g.Itens {
				if it.DiaSemana == dia.Data.DiaDaSemana() {
					td, disc := it.TurmaDisciplinaID, it.Disciplina
					porOrdem[it.Ordem] = aula{dia: dia, ordem: it.Ordem, turmaDisciplinaID: &td, disciplina: &disc, professor: it.Professor}
				}
			}
		}
	} else {
		porOrdem[1] = aula{dia: dia, ordem: 1, professor: c.turma.Regente}
	}
	for i := range gravadas {
		g := &gravadas[i]
		a := aula{dia: dia, ordem: g.Ordem, turmaDisciplinaID: g.TurmaDisciplinaID, disciplina: g.Disciplina, professor: g.Professor, gravada: g}
		if !c.porDisciplina() {
			a.professor = c.turma.Regente
		}
		porOrdem[g.Ordem] = a
	}
	r := make([]aula, 0, len(porOrdem))
	for _, a := range porOrdem {
		r = append(r, a)
	}
	slices.SortFunc(r, func(x, y aula) int { return x.ordem - y.ordem })
	return r
}

// intervalo carrega os dias e as aulas gravadas da turma entre duas datas.
type intervalo struct {
	dias     []dominio.DiaDoIntervalo
	gravadas map[uuid.UUID][]dominio.AulaGravada // por dia letivo
}

func carregarIntervalo(ctx context.Context, d Dados, turmaID uuid.UUID, de, ate dominio.Data) (intervalo, error) {
	var p intervalo
	var err error
	if p.dias, err = d.DiasDoIntervalo(ctx, turmaID, de, ate); err != nil {
		return p, err
	}
	gs, err := d.AulasDoIntervalo(ctx, turmaID, de, ate)
	if err != nil {
		return p, err
	}
	p.gravadas = map[uuid.UUID][]dominio.AulaGravada{}
	for _, g := range gs {
		p.gravadas[g.DiaLetivoID] = append(p.gravadas[g.DiaLetivoID], g)
	}
	return p, nil
}

// aulas devolve todas as aulas dos dias letivos do intervalo, em ordem.
func (c *turmaCarregada) aulas(p intervalo) []aula {
	var r []aula
	for _, dia := range p.dias {
		r = append(r, c.aulasDoDia(dia, p.gravadas[dia.ID])...)
	}
	return r
}

// idsGravadas lista os ids das aulas que já têm linha no banco.
func idsGravadas(as []aula) []uuid.UUID {
	var ids []uuid.UUID
	for _, a := range as {
		if a.gravada != nil {
			ids = append(ids, a.gravada.ID)
		}
	}
	return ids
}
