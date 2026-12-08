// Package analise implementa os alertas pedagógicos, G3 e G6 do M5 (RF-ANA-01, RF-ANA-05).
package analise

import (
	"context"
	"fmt"
	"sort"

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
	// apuracao.Dados é a fonte única da frequência total do aluno (contrato do M8b, 7): a mesma do quadro e do
	// boletim, congelada onde houver fechamento. Nenhuma contagem de frequência fica em SQL do alerta.
	apuracao.Dados
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	ConteudosNaoAplicados(ctx context.Context, turmaID uuid.UUID) ([]repositorio.ConteudoNaoAplicado, error)
	DiasLetivosSemChamadaDaTurma(ctx context.Context, turmaID uuid.UUID) (int, error)
	MatrizObjetivoAluno(ctx context.Context, turmaID, disciplinaID, periodoID uuid.UUID) ([]repositorio.CelulaG3, error)
	CoberturasPorDisciplina(ctx context.Context, turmaID, periodoID uuid.UUID) ([]repositorio.CoberturaDisciplina, error)
	PeriodoNumero(ctx context.Context, periodoID uuid.UUID) (int, error)
	BuscarTurmaDisciplina(ctx context.Context, turmaID, disciplinaID uuid.UUID) (uuid.UUID, error)
}

// Armazem dá acesso aos dados.
type Armazem interface {
	Dados() Dados
}

// Servico é o serviço de análise.
type Servico struct {
	armazem Armazem
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico {
	return &Servico{armazem: a}
}

// limiarFrequenciaEmRisco é a frequência (em %) abaixo da qual o aluno aparece no alerta de frequência
// em risco: só abaixo de 80% (RF-ANA-05, D-64 B); com 80,0% exatos o aluno não entra. É a única fonte do
// limiar e o corte do serviço. Não é a frequência mínima do perfil: é um aviso antecipado.
// TestAlertaFrequenciaNaBorda fixa a borda.
const limiarFrequenciaEmRisco = 80

// maxAlertas é o corte da lista de alertas; vale depois da ordenação (contrato do M8b, 7, item 5).
const maxAlertas = 5

// Alerta representa um item do painel (RF-ANA-05).
type Alerta struct {
	Tipo       string // "conteudo_nao_aplicado", "frequencia_em_risco", "cobertura_baixa", "registro_em_atraso"
	Severidade string // "alta", "media"
	Descricao  string
	LinkAcao   string // rota relativa para a tela de ação

	// Aluno e Frequencia só existem no alerta "frequencia_em_risco" (D-79 C): quem é o aluno e a frequência total
	// que já saiu da apuração. Nos demais tipos ficam nulos.
	Aluno      *AlunoAlerta
	Frequencia *decimal.Decimal
}

// AlunoAlerta identifica o aluno de um alerta de frequência em risco (D-79 C).
type AlunoAlerta struct {
	ID     uuid.UUID
	Numero int
	Nome   string
}

// ResultadoAlertas é a lista de alertas já cortada em maxAlertas e, ao lado dela, quantos alunos com frequência
// em risco o corte deixou de fora (D-79 C). A contagem vale só para o tipo "frequencia_em_risco".
type ResultadoAlertas struct {
	Alertas                      []Alerta
	FrequenciaEmRiscoForaDaLista int
}

// ListarAlertas retorna os alertas ativos para a turma.
// Autorização: qualquer perfil com vínculo na turma.
func (s *Servico) ListarAlertas(ctx context.Context, turmaID uuid.UUID, ator dominio.Ator) (ResultadoAlertas, error) {
	d := s.armazem.Dados()

	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return ResultadoAlertas{}, err
	}

	var alertas []Alerta

	// A apuração da turma é carregada uma vez: a frequência total e a modalidade de cada período saem dela.
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return ResultadoAlertas{}, fmt.Errorf("carregar a apuração da turma: %w", err)
	}

	// 1. Conteúdos não aplicados: registrados mas ainda não confirmados pelo professor.
	naoAplicados, err := d.ConteudosNaoAplicados(ctx, turmaID)
	if err != nil {
		return ResultadoAlertas{}, fmt.Errorf("conteúdos não aplicados: %w", err)
	}
	for _, c := range naoAplicados {
		titulo := c.Titulo
		if r := []rune(titulo); len(r) > 60 {
			titulo = string(r[:57]) + "…"
		}
		alertas = append(alertas, Alerta{
			Tipo:       "conteudo_nao_aplicado",
			Severidade: "alta",
			Descricao:  fmt.Sprintf("Conteúdo '%s' não aplicado", titulo),
			LinkAcao:   fmt.Sprintf("/conteudo?turma=%s&data=%s", turmaID, c.Data.Format("2006-01-02")),
		})
	}

	// 2. Frequência em risco (D-74 A): a frequência TOTAL do aluno no ano (D-75 A), congelada onde houver
	// fechamento (D-73 B), abaixo de 80%. Quem tem total nula não entra. Do mais em risco para o menos.
	emRisco, err := s.alunosEmRisco(ctx, d, t, turmaID)
	if err != nil {
		return ResultadoAlertas{}, err
	}
	for _, r := range emRisco {
		freq := r.frequencia
		alertas = append(alertas, Alerta{
			Tipo:       "frequencia_em_risco",
			Severidade: "alta",
			Descricao: fmt.Sprintf("%s (nº %d): frequência acumulada de %s%%", r.nome, r.numero,
				freq.StringFixed(calculo.CasasFrequencia)),
			LinkAcao:   fmt.Sprintf("/chamada?turma=%s", turmaID),
			Aluno:      &AlunoAlerta{ID: r.id, Numero: r.numero, Nome: r.nome},
			Frequencia: &freq,
		})
	}

	// 3. Registro em atraso: 3 ou mais dias letivos sem chamada.
	diasAtraso, err := d.DiasLetivosSemChamadaDaTurma(ctx, turmaID)
	if err != nil {
		return ResultadoAlertas{}, fmt.Errorf("dias sem chamada: %w", err)
	}
	if diasAtraso >= 3 {
		alertas = append(alertas, Alerta{
			Tipo:       "registro_em_atraso",
			Severidade: "media",
			Descricao:  fmt.Sprintf("%d dias letivos sem chamada lançada", diasAtraso),
			LinkAcao:   fmt.Sprintf("/chamada?turma=%s", turmaID),
		})
	}

	// Limitar a 5 alertas (alta antes de média). O corte vem depois da ordenação por risco, então, entre os
	// alertas de frequência, ficam os mais em risco.
	// D-79 C: os alunos de frequência em risco que o corte deixou de fora entram na contagem do aviso "e mais N".
	fora := 0
	if len(alertas) > maxAlertas {
		for _, a := range alertas[maxAlertas:] {
			if a.Tipo == "frequencia_em_risco" {
				fora++
			}
		}
		alertas = alertas[:maxAlertas]
	}

	return ResultadoAlertas{Alertas: alertas, FrequenciaEmRiscoForaDaLista: fora}, nil
}

// alunoEmRisco é um aluno ativo com a frequência total abaixo do limiar.
type alunoEmRisco struct {
	id         uuid.UUID
	numero     int
	nome       string
	frequencia decimal.Decimal
}

// alunosEmRisco lista os alunos ativos com frequência total anual abaixo de 80%, do mais em risco para o menos
// (D-74 A). A ordem é total e estável: frequência exibida (uma casa) crescente; no empate, número de chamada
// crescente; depois, o id do aluno. A frequência sai de apuracao.Turma.FrequenciaTotalAnual (calculo), e nenhuma
// conta de frequência é feita aqui.
func (s *Servico) alunosEmRisco(ctx context.Context, d Dados, t *apuracao.Turma, turmaID uuid.UUID) ([]alunoEmRisco, error) {
	alunos, err := d.Alunos(ctx, turmaID, false)
	if err != nil {
		return nil, fmt.Errorf("listar alunos: %w", err)
	}
	var lista []alunoEmRisco
	limiar := decimal.NewFromInt(limiarFrequenciaEmRisco)
	for _, a := range alunos {
		freq := t.FrequenciaTotalAnual(a.ID)
		if freq == nil || freq.GreaterThanOrEqual(limiar) {
			continue
		}
		lista = append(lista, alunoEmRisco{id: a.ID, numero: a.Numero, nome: a.Nome, frequencia: *freq})
	}
	ordenarPorRisco(lista)
	return lista, nil
}

// CelulaG3 é uma célula da matriz objetivo × aluno.
type CelulaG3 struct {
	ObjetivoTurmaID uuid.UUID
	AlunoID         uuid.UUID
	Estado          string           // "A", "NA", "NAV"
	TaxaExito       *decimal.Decimal // proporção de alunos A / alunos avaliados neste objetivo
}

// ObjetivoG3 é um objetivo no cabeçalho do G3.
type ObjetivoG3 struct {
	ID         uuid.UUID
	Descricao  string
	Referencia string
	Ordem      int
}

// AlunoG3 é um aluno no cabeçalho do G3.
type AlunoG3 struct {
	ID     uuid.UUID
	Numero int
	Nome   string
}

// MatrizG3 é a resposta do endpoint G3.
type MatrizG3 struct {
	PeriodoNumero int
	// Modalidade é a do período da disciplina. Em "notas" a matriz vem vazia: o mapa de calor é por objetivo, e o
	// período é avaliado por notas ("não se aplica", contrato do M9, 6.4).
	Modalidade string
	Disciplina string
	Objetivos  []ObjetivoG3
	Alunos     []AlunoG3
	Celulas    []CelulaG3
}

var (
	errDisciplinaForaDaTurma = dominio.NovoErro(dominio.TipoRegraViolada, "ANALISE_DISCIPLINA_FORA_DA_TURMA", "A disciplina não pertence à turma indicada.")
	errPeriodoInvalido       = dominio.NovoErro(dominio.TipoRegraViolada, "ANALISE_PERIODO_INVALIDO", "Bimestre não pertence ao ano letivo da turma.")
)

// MatrizObjetivoAluno retorna os dados para G3 (RF-ANA-01, H-506).
func (s *Servico) MatrizObjetivoAluno(ctx context.Context, turmaID, disciplinaID, periodoID uuid.UUID, ator dominio.Ator) (MatrizG3, error) {
	d := s.armazem.Dados()

	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return MatrizG3{}, err
	}

	// Verificar que a disciplina pertence à turma.
	tdID, err := d.BuscarTurmaDisciplina(ctx, turmaID, disciplinaID)
	if err != nil {
		return MatrizG3{}, errDisciplinaForaDaTurma
	}

	// Buscar número do período.
	periodoNum, err := d.PeriodoNumero(ctx, periodoID)
	if err != nil {
		return MatrizG3{}, errPeriodoInvalido
	}

	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return MatrizG3{}, fmt.Errorf("carregar a apuração da turma: %w", err)
	}
	modalidade := t.ModalidadeNoPeriodo(tdID, periodoID)
	if !dominio.ModalidadeAvaliacao(modalidade).AceitaObjetivos() {
		return MatrizG3{PeriodoNumero: periodoNum, Modalidade: string(modalidade), Objetivos: []ObjetivoG3{}, Alunos: []AlunoG3{}, Celulas: []CelulaG3{}}, nil
	}

	celulasRaw, err := d.MatrizObjetivoAluno(ctx, turmaID, disciplinaID, periodoID)
	if err != nil {
		return MatrizG3{}, fmt.Errorf("buscar matriz G3: %w", err)
	}

	// Construir listas únicas de objetivos e alunos preservando ordem.
	objOrdem := []uuid.UUID{}
	objMap := map[uuid.UUID]ObjetivoG3{}
	alunoOrdem := []uuid.UUID{}
	alunoMap := map[uuid.UUID]AlunoG3{}
	var discNome string

	var celulas []CelulaG3
	for _, c := range celulasRaw {
		if _, ok := objMap[c.ObjetivoTurmaID]; !ok {
			objMap[c.ObjetivoTurmaID] = ObjetivoG3{
				ID:         c.ObjetivoTurmaID,
				Descricao:  c.ObjetivoDescricao,
				Referencia: c.ObjetivoReferencia,
				Ordem:      c.ObjetivoOrdem,
			}
			objOrdem = append(objOrdem, c.ObjetivoTurmaID)
		}
		if _, ok := alunoMap[c.AlunoID]; !ok {
			alunoMap[c.AlunoID] = AlunoG3{
				ID:     c.AlunoID,
				Numero: c.AlunoNumero,
				Nome:   c.AlunoNome,
			}
			alunoOrdem = append(alunoOrdem, c.AlunoID)
		}
		celulas = append(celulas, CelulaG3{
			ObjetivoTurmaID: c.ObjetivoTurmaID,
			AlunoID:         c.AlunoID,
			Estado:          c.Estado,
			TaxaExito:       c.TaxaExito,
		})
		_ = discNome
	}

	objetivos := make([]ObjetivoG3, 0, len(objOrdem))
	for _, id := range objOrdem {
		objetivos = append(objetivos, objMap[id])
	}
	alunos := make([]AlunoG3, 0, len(alunoOrdem))
	for _, id := range alunoOrdem {
		alunos = append(alunos, alunoMap[id])
	}

	return MatrizG3{
		PeriodoNumero: periodoNum,
		Modalidade:    string(modalidade),
		Objetivos:     objetivos,
		Alunos:        alunos,
		Celulas:       celulas,
	}, nil
}

// CoberturaG6 é a cobertura de uma disciplina em um período.
type CoberturaG6 struct {
	DisciplinaID uuid.UUID
	// Modalidade é a do período da disciplina; em "notas" a cobertura de objetivos não se aplica (zeros e sem taxa).
	Modalidade     string
	DisciplinaNome string
	PeriodoNumero  int
	Avaliados      int
	Cadastrados    int
	Cobertura      *decimal.Decimal // nil quando cadastrados == 0
}

// CoberturasPorDisciplina retorna os dados para G6 (RF-ANA-01, H-507).
func (s *Servico) CoberturasPorDisciplina(ctx context.Context, turmaID, periodoID uuid.UUID, ator dominio.Ator) ([]CoberturaG6, error) {
	d := s.armazem.Dados()

	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return nil, err
	}

	coberturas, err := d.CoberturasPorDisciplina(ctx, turmaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("buscar coberturas: %w", err)
	}

	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return nil, fmt.Errorf("carregar a apuração da turma: %w", err)
	}
	vinculos := make(map[uuid.UUID]uuid.UUID, len(t.Disciplinas))
	for _, td := range t.Disciplinas {
		vinculos[td.DisciplinaID] = td.ID
	}

	resultado := make([]CoberturaG6, 0, len(coberturas))
	for _, c := range coberturas {
		modalidade := t.ModalidadeNoPeriodo(vinculos[c.DisciplinaID], periodoID)
		cob := CoberturaG6{
			Modalidade:     string(modalidade),
			DisciplinaID:   c.DisciplinaID,
			DisciplinaNome: c.DisciplinaNome,
			PeriodoNumero:  c.PeriodoNumero,
			Avaliados:      c.Avaliados,
			Cadastrados:    c.Cadastrados,
		}
		if !dominio.ModalidadeAvaliacao(modalidade).AceitaObjetivos() {
			cob.Avaliados, cob.Cadastrados = 0, 0
			resultado = append(resultado, cob)
			continue
		}
		if c.Cadastrados > 0 {
			cobertura := decimal.NewFromInt(int64(c.Avaliados)).
				Div(decimal.NewFromInt(int64(c.Cadastrados)))
			cobertura = cobertura.Round(3)
			cob.Cobertura = &cobertura
		}
		resultado = append(resultado, cob)
	}
	return resultado, nil
}

// ordenarPorRisco ordena do mais em risco para o menos (D-74 A): frequência crescente; no empate, número de
// chamada crescente; depois, o id do aluno. É uma ordem total, estável entre execuções.
func ordenarPorRisco(lista []alunoEmRisco) {
	sort.Slice(lista, func(i, j int) bool {
		a, b := lista[i], lista[j]
		if c := a.frequencia.Cmp(b.frequencia); c != 0 {
			return c < 0
		}
		if a.numero != b.numero {
			return a.numero < b.numero
		}
		return a.id.String() < b.id.String()
	})
}
