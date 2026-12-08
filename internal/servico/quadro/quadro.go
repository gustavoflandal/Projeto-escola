// Package quadro implementa o quadro de médias do M5 (RF-BOL-01 a 03).
// A nota é sempre derivada, nunca persistida (regra inegociável 1). A montagem da linha de cada
// aluno em cada disciplina é do pacote apuracao, e a conta, do pacote calculo.
package quadro

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
)

// Dados são as operações de banco que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	apuracao.Dados
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	TurmaAnoLetivo(ctx context.Context, turmaID uuid.UUID) (int, error)
}

// Armazem dá acesso aos dados.
type Armazem interface {
	Dados() Dados
}

// Servico é o serviço de quadro de médias.
type Servico struct {
	armazem Armazem
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico {
	return &Servico{armazem: a}
}

// FrequenciaPeriodo são as contagens de chamada de um aluno em um período (RN-07). Na célula de uma
// disciplina é a chamada da linha (as aulas da disciplina mais as da turma, D-72 B); em AlunoQuadro, a total
// do aluno (D-75 A).
// Faltas = F + FJ; Justificadas é o subconjunto de FJ; Dias são as aulas dadas, com chamada lançada (D-71; na turma com regente, os dias com chamada).
type FrequenciaPeriodo struct {
	Dias         int
	Faltas       int
	Justificadas int
}

// DadosPeriodo reúne, para um aluno × disciplina × período, a cobertura dos
// objetivos (os mesmos números que geram a nota) e a frequência do aluno.
type DadosPeriodo struct {
	// Aberto: a disciplina não tem fechamento no período (a nota é ao vivo).
	Aberto      bool
	Atingidos   int
	Avaliados   int
	Cadastrados int
	// Modalidade, Reduzida e os instrumentos são a cobertura do período por notas ou mista (M9a, contrato do M9, 9.6):
	// a modalidade do período (a congelada, se fechado), a mista com uma parcela só e os instrumentos avaliados do
	// aluno e aplicados no período. Vêm da apuração, sem conta aqui.
	Modalidade            calculo.Modalidade
	Reduzida              bool
	InstrumentosAvaliados int
	InstrumentosAplicados int
	// Recuperacao e TetoRecuperacao são a etapa da recuperação do período (M9b): nil com a forma nenhuma ou paralela.
	Recuperacao     *calculo.ResultadoRecuperacao
	TetoRecuperacao *decimal.Decimal
	FrequenciaPeriodo
	// AbaixoDaAprovacao: a nota do período fica abaixo da nota de aprovação do perfil do período,
	// pela base da aprovação (D-42). Falso sem nota.
	AbaixoDaAprovacao bool
}

// PeriodoQuadro identifica um período do ano letivo da turma.
type PeriodoQuadro struct {
	ID     uuid.UUID
	Numero int
}

// DisciplinaQuadro é uma disciplina ativa da turma, com o estado de cada período.
type DisciplinaQuadro struct {
	ID     uuid.UUID
	Nome   string
	Aberto []bool // uma posição por período; true quando a disciplina não fechou o período
}

// AlunoQuadro é um aluno ativo da turma, com a frequência de cada período.
type AlunoQuadro struct {
	ID         uuid.UUID
	Numero     int
	Nome       string
	Frequencia []FrequenciaPeriodo // a chamada TOTAL do aluno, uma posição por período (D-75 A)
	// FrequenciaTotal é a frequência total anual do aluno, a que decide a reprovação por frequência (D-75 A,
	// contrato do M8b, 9.1); nil sem aula dada. FaltasTotais e FaltasJustificadasTotais são as faltas de todas as aulas.
	FrequenciaTotal          *decimal.Decimal
	FaltasTotais             int
	FaltasJustificadasTotais int
}

// CelulaQuadro representa a nota de um aluno em uma disciplina com todos os períodos.
type CelulaQuadro struct {
	AlunoID        uuid.UUID
	AlunoNome      string
	AlunoNumero    int
	DisciplinaID   uuid.UUID
	DisciplinaNome string
	Notas          []*decimal.Decimal // uma posição por período; nil = "—"; sempre nas casas do perfil
	MediaAnual     *decimal.Decimal   // a nota final; nil = "—"
	// FaltasAnuais, FaltasJustificadasAnuais e FrequenciaAnual são os da DISCIPLINA (D-72 B, informativos): as
	// aulas da disciplina mais as da turma. O resultado sai da frequência total do aluno (D-75 A).
	FaltasAnuais             int
	FaltasJustificadasAnuais int
	FrequenciaAnual          *decimal.Decimal
	Resultado                calculo.ResultadoFinal
	Periodos                 []DadosPeriodo // aditivo (M7a): cobertura e frequência por período

	// Campos aditivos do M8 (contrato 10.7).
	// Conceitos tem uma posição por período, só quando a expressão da nota não é só número.
	Conceitos []string
	// MediaCalculada é a média final dos períodos, antes de qualquer ajuste; nil = "—". Sem ajuste, é
	// igual a MediaAnual.
	MediaCalculada *decimal.Decimal
	ConceitoFinal  string
	// Ajuste é o ajuste da nota final gravado, mesmo o que não vale mais (Valido = false); nil sem ajuste.
	Ajuste *AjusteCelula
	// Exame é o resultado do exame final do aluno, só quando ele tem nota ou ausência de exame lançada (M9b); a nota final
	// (MediaAnual) já é a depois do exame, e MediaCalculada continua a média.
	Exame *calculo.ResultadoExame
	// PodeAjustar é o intervalo em que o ator pode ajustar a nota final agora; nil para quem não pode.
	// O intervalo sai do cálculo: a tela nunca o calcula.
	PodeAjustar *IntervaloAjuste
}

// AjusteCelula é o ajuste da nota final de uma célula (contrato 10.7). A Justificativa é nil para quem não
// é o professor da disciplina nem a coordenação ou a administração (D-65 B): a decisão é do servidor.
type AjusteCelula struct {
	Nota                  decimal.Decimal
	NotaCalculadaNoAjuste decimal.Decimal
	Justificativa         *string
	AjustadoPorID         uuid.UUID
	AjustadoPorNome       string
	AjustadoEm            time.Time
	Valido                bool
}

// ajusteDaCelula converte o ajuste da apuração, tirando o texto de quem não o vê (D-65 B).
func ajusteDaCelula(a *apuracao.AjusteExibido, veTexto bool) *AjusteCelula {
	if a == nil {
		return nil
	}
	c := &AjusteCelula{Nota: a.Nota, NotaCalculadaNoAjuste: a.NotaCalculadaNoAjuste, AjustadoPorID: a.AjustadoPorID,
		AjustadoPorNome: a.AjustadoPorNome, AjustadoEm: a.AjustadoEm, Valido: a.Valido}
	if veTexto {
		j := a.Justificativa
		c.Justificativa = &j
	}
	return c
}

// IntervaloAjuste é o intervalo fechado em que o professor pode ajustar a nota final.
type IntervaloAjuste struct {
	Minimo, Maximo decimal.Decimal
}

// MontarCelula monta a célula do quadro de um aluno numa disciplina da turma carregada. O acesso
// diz se o ator pode ajustar a nota final (autorizacao.Acesso.PodeAjustarNotaFinal). Quem chama
// confere o vínculo antes.
func MontarCelula(t *apuracao.Turma, al dominio.Aluno, td repositorio.TurmaDisciplinaInfo, acesso autorizacao.Acesso) CelulaQuadro {
	c := t.Celula(al.ID, td.ID, apuracao.OpcoesCelula{TotalNoResultado: true})
	cel := CelulaQuadro{
		AlunoID:        al.ID,
		AlunoNome:      al.Nome,
		AlunoNumero:    al.Numero,
		DisciplinaID:   td.DisciplinaID,
		DisciplinaNome: td.DisciplinaNome,
		Notas:          c.Notas,
		MediaAnual:     c.Linha.NotaFinal.Final,
		// A frequência da disciplina é informativa; quem decide o resultado é a total (Linha.FrequenciaTotal).
		FrequenciaAnual: c.Linha.Frequencia,
		Resultado:       c.Linha.Resultado,
		Periodos:        make([]DadosPeriodo, len(c.Periodos)),
		ConceitoFinal:   c.Linha.Conceito,
	}
	anual := t.ChamadaDaLinhaAnual(al.ID, td.ID)
	cel.FaltasAnuais, cel.FaltasJustificadasAnuais = anual.Faltas.Total, anual.Faltas.Justificadas
	for i, dp := range c.Periodos {
		linha := t.ChamadaDaLinha(al.ID, td.ID, i)
		cel.Periodos[i] = DadosPeriodo{
			Aberto: dp.Aberto, Atingidos: dp.Atingidos, Avaliados: dp.Avaliados, Cadastrados: dp.Cadastrados,
			Modalidade: dp.Modalidade, Reduzida: dp.Reduzida, InstrumentosAvaliados: dp.InstrumentosAvaliados, InstrumentosAplicados: dp.InstrumentosAplicados,
			Recuperacao: dp.Recuperacao, TetoRecuperacao: dp.TetoRecuperacao,
			FrequenciaPeriodo: FrequenciaPeriodo{Dias: linha.Aulas, Faltas: linha.Faltas.Total, Justificadas: linha.Faltas.Justificadas},
			AbaixoDaAprovacao: c.Abaixo[i],
		}
	}
	if c.ExameLancado {
		cel.Exame = c.Linha.NotaFinal.Exame
	}
	if t.Perfil.Expressao != calculo.ExpressaoNumero {
		cel.Conceitos = make([]string, len(c.Linha.Periodos))
		for i, rp := range c.Linha.Periodos {
			cel.Conceitos[i] = rp.Conceito
		}
	}
	if calc := c.Linha.NotaFinal.Calculada; calc != nil {
		m := calc.Exibida
		cel.MediaCalculada = &m
	}
	cel.Ajuste = ajusteDaCelula(c.AjusteExibido(), acesso.VeJustificativaDoAjuste(td.DisciplinaID))
	// O ator ajusta se é o professor da disciplina, o aluno está ativo e o último período ainda não
	// fechou; o intervalo é o do cálculo (IntervaloDoAjuste), pelo perfil das regras anuais da linha.
	if acesso.PodeAjustarNotaFinal(td.DisciplinaID) && al.Ativo && len(t.Periodos) > 0 && t.Aberto(td.ID, len(t.Periodos)-1) {
		if min, max, ok := calculo.IntervaloDoAjuste(c.Linha.NotaFinal.Calculada, c.Linha.Perfil); ok {
			cel.PodeAjustar = &IntervaloAjuste{Minimo: min, Maximo: max}
		}
	}
	return cel
}

// QuadroTurma é a resposta completa de GET /turmas/{id}/medias.
type QuadroTurma struct {
	TurmaID       uuid.UUID
	AnoLetivo     int
	CriterioUsado string
	Celulas       []CelulaQuadro
	// Perfil é o perfil efetivo atual da turma (nota de aprovação, escala, frequência mínima) e
	// PerfilVersao, a versão do perfil do ano (M8). Campos aditivos do M7a, usados pelo painel.
	Perfil       calculo.PerfilEfetivo
	PerfilVersao int
	// PerfilPorPeriodo é o perfil que vale para cada período como um todo (apuracao.PerfilDoPeriodo): a
	// linha de referência do painel.
	PerfilPorPeriodo []calculo.PerfilEfetivo
	Periodos         []PeriodoQuadro
	Disciplinas      []DisciplinaQuadro
	Alunos           []AlunoQuadro
}

// MontarQuadro retorna o quadro completo da turma (RF-BOL-03).
// Autorização: qualquer usuário com vínculo na turma (CT-51).
func (s *Servico) MontarQuadro(ctx context.Context, turmaID uuid.UUID, ator dominio.Ator) (QuadroTurma, error) {
	d := s.armazem.Dados()

	// 1. Verificar autorização (ADR-0004).
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return QuadroTurma{}, err
	}

	// 2. Ler a estrutura e o perfil: alunos, e a turma carregada (perfil efetivo, períodos,
	// disciplinas, fechamentos, notas e faltas).
	alunos, err := d.Alunos(ctx, turmaID, false)
	if err != nil {
		return QuadroTurma{}, fmt.Errorf("listar alunos: %w", err)
	}
	anoLetivo, err := d.TurmaAnoLetivo(ctx, turmaID)
	if err != nil {
		return QuadroTurma{}, fmt.Errorf("ler ano letivo: %w", err)
	}
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return QuadroTurma{}, err
	}

	// 3. Montar as células: a linha anual de cada aluno em cada disciplina, com a frequência.
	var celulas []CelulaQuadro
	for _, al := range alunos {
		for _, td := range t.Disciplinas {
			cel := MontarCelula(t, al, td, acesso)
			celulas = append(celulas, cel)
		}
	}

	// 4. Estrutura para o painel: períodos, disciplinas e alunos ativos.
	pq := make([]PeriodoQuadro, 0, len(t.Periodos))
	for _, b := range t.Periodos {
		pq = append(pq, PeriodoQuadro{ID: b.ID, Numero: b.Numero})
	}
	dq := make([]DisciplinaQuadro, 0, len(t.Disciplinas))
	for _, td := range t.Disciplinas {
		disc := DisciplinaQuadro{ID: td.DisciplinaID, Nome: td.DisciplinaNome, Aberto: make([]bool, len(t.Periodos))}
		for i := range t.Periodos {
			disc.Aberto[i] = t.Aberto(td.ID, i)
		}
		dq = append(dq, disc)
	}
	aq := make([]AlunoQuadro, 0, len(alunos))
	for _, al := range alunos {
		a := AlunoQuadro{ID: al.ID, Numero: al.Numero, Nome: al.Nome, Frequencia: make([]FrequenciaPeriodo, len(t.Periodos))}
		for i := range t.Periodos {
			total := t.ChamadaTotal(al.ID, i)
			a.Frequencia[i] = FrequenciaPeriodo{Dias: total.Aulas, Faltas: total.Faltas.Total, Justificadas: total.Faltas.Justificadas}
		}
		anual := t.ChamadaTotalAnual(al.ID)
		a.FrequenciaTotal = t.FrequenciaTotalAnual(al.ID)
		a.FaltasTotais, a.FaltasJustificadasTotais = anual.Faltas.Total, anual.Faltas.Justificadas
		aq = append(aq, a)
	}

	porPeriodo := make([]calculo.PerfilEfetivo, len(t.Periodos))
	for i := range t.Periodos {
		porPeriodo[i] = t.PerfilDoPeriodo(i)
	}
	return QuadroTurma{
		PerfilPorPeriodo: porPeriodo,
		TurmaID:          turmaID,
		AnoLetivo:        anoLetivo,
		CriterioUsado:    string(t.Perfil.Denominador),
		Celulas:          celulas,
		Perfil:           t.Perfil,
		PerfilVersao:     t.Versao,
		Periodos:         pq,
		Disciplinas:      dq,
		Alunos:           aq,
	}, nil
}
