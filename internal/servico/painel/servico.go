// Package painel monta o painel de performance a partir do quadro de médias
// (M7a, D-47 a D-51). Não há fórmula aqui: nota, média, frequência e situação
// vêm do pacote calculo, por meio de um único quadro.
package painel

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/quadro"
)

// Dados são as operações de banco que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	Turmas(ctx context.Context, usuarioID uuid.UUID, todas bool, anoLetivoID *uuid.UUID, pag dominio.Paginacao) ([]dominio.Turma, int, error)
	TurmaNome(ctx context.Context, turmaID uuid.UUID) (string, error)
	PeriodosResumo(ctx context.Context, turmaID uuid.UUID) ([]repositorio.PeriodoInfo, error)
	AnosLetivos(ctx context.Context) ([]dominio.AnoLetivo, error)
}

// Armazem dá acesso aos dados.
type Armazem interface {
	Dados() Dados
}

// Quadro é o que o painel usa do serviço do quadro de médias.
type Quadro interface {
	MontarQuadro(ctx context.Context, turmaID uuid.UUID, ator dominio.Ator) (quadro.QuadroTurma, error)
}

// Servico é o serviço do painel de performance.
type Servico struct {
	armazem Armazem
	quadro  Quadro
}

// Novo cria o serviço.
func Novo(a Armazem, q Quadro) *Servico {
	return &Servico{armazem: a, quadro: q}
}

// ErrPeriodoNaoEncontrado: o período não pertence ao ano letivo da turma.
var ErrPeriodoNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "PERIODO_NAO_ENCONTRADO", "Período não encontrado.")

// TurmaResumida é uma turma disponível para o ator.
type TurmaResumida struct {
	ID   uuid.UUID
	Nome string
}

// PeriodoResumido é um período do ano letivo.
type PeriodoResumido struct {
	ID     uuid.UUID
	Numero int
}

// Escala é a escala de notas do perfil efetivo da turma e a nota mínima de aprovação (o nome
// NotaMinima fica por compatibilidade: é a nota de aprovação do perfil).
type Escala struct {
	Minima        decimal.Decimal
	Maxima        decimal.Decimal
	CasasDecimais int32
	NotaMinima    decimal.Decimal
}

// PeriodoResumo é o período selecionado.
type PeriodoResumo struct {
	ID     uuid.UUID
	Numero int
	Aberto bool
}

// Situacoes é a contagem de alunos por situação (D-47); soma sempre Total.
type Situacoes struct {
	Total      int
	EmCurso    int
	Aprovados  int
	Reprovados int
	SemDados   int
}

// FrequenciaTurma é a frequência da turma no período (D-50).
type FrequenciaTurma struct {
	Percentual   *decimal.Decimal // nil sem aulas dadas (D-71)
	Presencas    int
	Dias         int
	Faltas       int
	Justificadas int
}

// Objetivos é a contagem de objetivos do período, por estado.
type Objetivos struct {
	Atingidos    int
	NaoAtingidos int
	NaoAvaliados int
}

// DisciplinaMedia é a média da turma em uma disciplina no período (D-48).
type DisciplinaMedia struct {
	ID      uuid.UUID
	Nome    string
	Media   *decimal.Decimal // nil: nenhum aluno tem nota ("—")
	Parcial bool             // período aberto para a disciplina
}

// EvolucaoDisciplina é a média de uma disciplina em um período da evolução.
type EvolucaoDisciplina struct {
	ID      uuid.UUID
	Media   *decimal.Decimal
	Parcial bool
}

// EvolucaoPeriodo é um período da evolução.
type EvolucaoPeriodo struct {
	PeriodoNumero int
	Aberto        bool
	Disciplinas   []EvolucaoDisciplina
}

// Cobertura é "avaliados de cadastrados" (RN-04).
type Cobertura struct {
	Avaliados   int
	Cadastrados int
}

// AlunoResumo é a linha da tabela de alunos (D-49).
type AlunoResumo struct {
	ID                uuid.UUID
	Numero            int
	Nome              string
	Frequencia        *decimal.Decimal
	Cobertura         Cobertura
	DisciplinasAbaixo int
	Situacao          calculo.SituacaoResultado
	ReprovadoEm       int
	TotalDisciplinas  int
}

// Resumo é a resposta de GET /painel/resumo.
type Resumo struct {
	Turma       TurmaResumida
	Periodo     PeriodoResumo
	Escala      Escala
	Situacao    Situacoes
	Frequencia  FrequenciaTurma
	Objetivos   Objetivos
	Disciplinas []DisciplinaMedia
	Evolucao    []EvolucaoPeriodo
	Alunos      []AlunoResumo
	// Perfil é o bloco "perfil" da resposta (contrato do M8, 10.7): o perfil efetivo atual da turma.
	Perfil dominio.PerfilResumo
}

// TurmasDisponiveis lista turmas acessíveis ao ator.
// Admin e coord veem todas as turmas; professor vê só as suas.
func (s *Servico) TurmasDisponiveis(ctx context.Context, ator dominio.Ator) ([]TurmaResumida, error) {
	d := s.armazem.Dados()
	turmas, _, err := d.Turmas(ctx, ator.UsuarioID, ator.VeEscolaToda(), nil, dominio.Paginacao{Pagina: 1, TamanhoPagina: 100})
	if err != nil {
		return nil, fmt.Errorf("listar turmas: %w", err)
	}
	resultado := make([]TurmaResumida, 0, len(turmas))
	for _, t := range turmas {
		resultado = append(resultado, TurmaResumida{ID: t.ID, Nome: t.Nome})
	}
	return resultado, nil
}

// PeriodosDisponiveis lista os períodos do ano letivo da turma. Sem turma
// (turmaID nil), mantém o comportamento antigo: períodos do ano mais recente.
func (s *Servico) PeriodosDisponiveis(ctx context.Context, ator dominio.Ator, turmaID *uuid.UUID) ([]PeriodoResumido, error) {
	d := s.armazem.Dados()
	if turmaID != nil {
		if _, err := autorizacao.Turma(ctx, d, ator, *turmaID); err != nil {
			return nil, err
		}
		ps, err := d.PeriodosResumo(ctx, *turmaID)
		if err != nil {
			return nil, fmt.Errorf("listar períodos da turma: %w", err)
		}
		resultado := make([]PeriodoResumido, 0, len(ps))
		for _, p := range ps {
			resultado = append(resultado, PeriodoResumido{ID: p.ID, Numero: p.Numero})
		}
		return resultado, nil
	}
	anos, err := d.AnosLetivos(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar anos letivos: %w", err)
	}
	if len(anos) == 0 {
		return nil, nil
	}
	resultado := make([]PeriodoResumido, 0, len(anos[0].Periodos))
	for _, b := range anos[0].Periodos {
		resultado = append(resultado, PeriodoResumido{ID: b.ID, Numero: b.Numero})
	}
	return resultado, nil
}

// Resumo monta o painel da turma no período a partir de um único quadro.
// A autorização é a do quadro: sem vínculo, 404.
func (s *Servico) Resumo(ctx context.Context, turmaID, periodoID uuid.UUID, ator dominio.Ator) (Resumo, error) {
	q, err := s.quadro.MontarQuadro(ctx, turmaID, ator)
	if err != nil {
		return Resumo{}, err
	}
	nome, err := s.armazem.Dados().TurmaNome(ctx, turmaID)
	if err != nil {
		return Resumo{}, fmt.Errorf("ler turma: %w", err)
	}

	idx, numero, ok := indicePeriodo(q, periodoID)
	if !ok {
		return Resumo{}, ErrPeriodoNaoEncontrado
	}

	r := Resumo{
		Turma:  TurmaResumida{ID: turmaID, Nome: nome},
		Perfil: perfil.Resumo(q.Perfil, q.PerfilVersao, len(q.Periodos)),
		Escala: Escala{Minima: q.Perfil.EscalaMinima, Maxima: q.Perfil.EscalaMaxima, CasasDecimais: q.Perfil.Casas, NotaMinima: q.PerfilPorPeriodo[idx].NotaAprovacao},
	}
	r.Periodo = PeriodoResumo{ID: periodoID, Numero: numero, Aberto: periodoAberto(q, idx)}

	celulasDoAluno := make(map[uuid.UUID][]quadro.CelulaQuadro, len(q.Alunos))
	notasPorDisciplina := make(map[uuid.UUID][][]*decimal.Decimal, len(q.Disciplinas))
	for _, c := range q.Celulas {
		celulasDoAluno[c.AlunoID] = append(celulasDoAluno[c.AlunoID], c)
		n := notasPorDisciplina[c.DisciplinaID]
		if n == nil {
			n = make([][]*decimal.Decimal, len(q.Periodos))
		}
		for i := range n {
			n[i] = append(n[i], c.Notas[i])
		}
		notasPorDisciplina[c.DisciplinaID] = n

		p := c.Periodos[idx]
		r.Objetivos.Atingidos += p.Atingidos
		r.Objetivos.NaoAtingidos += p.Avaliados - p.Atingidos
		r.Objetivos.NaoAvaliados += p.Cadastrados - p.Avaliados
	}

	// Alunos e situação (D-47, D-49).
	var somaDias, somaFaltas, somaJust int
	r.Alunos = make([]AlunoResumo, 0, len(q.Alunos))
	for _, a := range q.Alunos {
		f := a.Frequencia[idx]
		somaDias += f.Dias
		somaFaltas += f.Faltas
		somaJust += f.Justificadas

		linha := AlunoResumo{
			ID: a.ID, Numero: a.Numero, Nome: a.Nome,
			Frequencia: frequenciaDoPeriodo(q.Perfil, f.Faltas, f.Justificadas, f.Dias),
		}
		cels := celulasDoAluno[a.ID]
		situacoes := make([]calculo.SituacaoResultado, 0, len(cels))
		for _, c := range cels {
			situacoes = append(situacoes, c.Resultado.Situacao)
			linha.Cobertura.Avaliados += c.Periodos[idx].Avaliados
			linha.Cobertura.Cadastrados += c.Periodos[idx].Cadastrados
			// Abaixo da nota de aprovação do perfil, pela base da aprovação (D-42).
			if c.Periodos[idx].AbaixoDaAprovacao {
				linha.DisciplinasAbaixo++
			}
		}
		resumo := calculo.SituacaoDoAluno(situacoes)
		linha.Situacao = resumo.Situacao
		linha.ReprovadoEm = resumo.Reprovadas
		linha.TotalDisciplinas = resumo.TotalDisciplinas
		r.Alunos = append(r.Alunos, linha)

		r.Situacao.Total++
		switch {
		case resumo.Reprovadas > 0:
			r.Situacao.Reprovados++
		case resumo.Situacao == calculo.SituacaoEmCurso:
			r.Situacao.EmCurso++
		case resumo.Situacao == calculo.SituacaoAprovado:
			r.Situacao.Aprovados++
		default:
			r.Situacao.SemDados++
		}
	}

	// Frequência da turma (D-50): CalcFrequencia(ΣF+ΣFJ, ΣD), com ΣD as aulas dadas (D-71; o
	// campo se chama Dias por compatibilidade).
	r.Frequencia = FrequenciaTurma{
		Percentual:   frequenciaDoPeriodo(q.Perfil, somaFaltas, somaJust, somaDias),
		Presencas:    somaDias - faltasDaFrequencia(q.Perfil, somaFaltas, somaJust),
		Dias:         somaDias,
		Faltas:       somaFaltas,
		Justificadas: somaJust,
	}

	// Médias por disciplina no período e evolução (D-48).
	r.Disciplinas = make([]DisciplinaMedia, 0, len(q.Disciplinas))
	for _, d := range q.Disciplinas {
		r.Disciplinas = append(r.Disciplinas, DisciplinaMedia{
			ID: d.ID, Nome: d.Nome,
			Media:   calculo.MediaDasNotas(notasDoPeriodo(notasPorDisciplina, d.ID, idx), q.Perfil.Casas),
			Parcial: d.Aberto[idx],
		})
	}
	r.Evolucao = make([]EvolucaoPeriodo, 0, len(q.Periodos))
	for i, p := range q.Periodos {
		ev := EvolucaoPeriodo{PeriodoNumero: p.Numero, Aberto: periodoAberto(q, i)}
		ev.Disciplinas = make([]EvolucaoDisciplina, 0, len(q.Disciplinas))
		for _, d := range q.Disciplinas {
			ev.Disciplinas = append(ev.Disciplinas, EvolucaoDisciplina{
				ID: d.ID, Media: calculo.MediaDasNotas(notasDoPeriodo(notasPorDisciplina, d.ID, i), q.Perfil.Casas), Parcial: d.Aberto[i],
			})
		}
		r.Evolucao = append(r.Evolucao, ev)
	}
	return r, nil
}

// indicePeriodo localiza o período no quadro (posição na lista de períodos e número).
func indicePeriodo(q quadro.QuadroTurma, periodoID uuid.UUID) (idx, numero int, ok bool) {
	for i, p := range q.Periodos {
		if p.ID == periodoID {
			return i, p.Numero, true
		}
	}
	return 0, 0, false
}

// notasDoPeriodo são as notas da disciplina no período de posição i; vazio se a disciplina não
// tem aluno ativo.
func notasDoPeriodo(notas map[uuid.UUID][][]*decimal.Decimal, disciplina uuid.UUID, i int) []*decimal.Decimal {
	porPeriodo := notas[disciplina]
	if i >= len(porPeriodo) {
		return nil
	}
	return porPeriodo[i]
}

// faltasDaFrequencia são as faltas que reduzem a frequência pelo perfil (F + FJ, ou só F).
func faltasDaFrequencia(p calculo.PerfilEfetivo, faltas, justificadas int) int {
	return calculo.FaltasParaFrequencia(calculo.ResultadoFaltas{Total: faltas, Justificadas: justificadas, Injustificadas: faltas - justificadas}, p)
}

// frequenciaDoPeriodo é a frequência de um conjunto de aulas dadas (D-71), pelo perfil: com a falta
// justificada contando (o modelo Brasil), F + FJ; sem ela, só F.
func frequenciaDoPeriodo(p calculo.PerfilEfetivo, faltas, justificadas, dias int) *decimal.Decimal {
	f := calculo.ResultadoFaltas{Total: faltas, Justificadas: justificadas, Injustificadas: faltas - justificadas}
	return calculo.CalcFrequencia(calculo.FaltasParaFrequencia(f, p), dias)
}

// periodoAberto: o período está aberto se alguma disciplina não o fechou
// (ou se a turma não tem disciplina, caso em que nada foi fechado).
func periodoAberto(q quadro.QuadroTurma, idx int) bool {
	if len(q.Disciplinas) == 0 {
		return true
	}
	for _, d := range q.Disciplinas {
		if d.Aberto[idx] {
			return true
		}
	}
	return false
}
