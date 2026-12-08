package dominio

import (
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EstadoAvaliacao é a avaliação de um objetivo para um aluno (RN-01).
type EstadoAvaliacao string

const (
	EstadoA   EstadoAvaliacao = "A"   // Atingido
	EstadoNA  EstadoAvaliacao = "NA"  // Não atingido
	EstadoNAV EstadoAvaliacao = "NAV" // Não avaliado (estado inicial)
)

// Valido informa se o estado pertence à enumeração.
func (e EstadoAvaliacao) Valido() bool {
	return e == EstadoA || e == EstadoNA || e == EstadoNAV
}

// Limites do M3.
const (
	MaxDescricaoObjetivo  = 500
	MaxReferenciaObjetivo = 20
)

// PeriodoResumo identifica o período na resposta da grade.
type PeriodoResumo struct {
	ID     uuid.UUID `json:"id"`
	Numero int       `json:"numero"`
}

// FechamentoInfo descreve o estado do fechamento de período.
type FechamentoInfo struct {
	ID         uuid.UUID  `json:"id"`
	Situacao   string     `json:"situacao"`
	FechadoPor Referencia `json:"fechadoPor"`
	FechadoEm  time.Time  `json:"fechadoEm"`
}

// TotaisObjetivo contém as contagens de estados para um objetivo.
type TotaisObjetivo struct {
	Atingidos    int `json:"atingidos"`
	NaoAtingidos int `json:"naoAtingidos"`
	NaoAvaliados int `json:"naoAvaliados"`
}

// ObjetivoTurma é o objetivo de aprendizagem de uma disciplina × turma × período.
type ObjetivoTurma struct {
	ID                uuid.UUID      `json:"id"`
	TurmaDisciplinaID uuid.UUID      `json:"-"`
	PeriodoID         uuid.UUID      `json:"-"`
	CatalogoID        *uuid.UUID     `json:"-"`
	Descricao         string         `json:"descricao"`
	Referencia        string         `json:"referencia,omitempty"`
	Ordem             int            `json:"ordem"`
	Ativo             bool           `json:"ativo"`
	TotalAvaliacoes   TotaisObjetivo `json:"totalAvaliacoes"`
	TaxaExito         *float64       `json:"taxaExito"`
	CriadoPor         Referencia     `json:"criadoPor"`
	CriadoEm          time.Time      `json:"criadoEm"`
}

// TotaisGradeObj resume os objetivos da grade.
type TotaisGradeObj struct {
	Ativos      int `json:"ativos"`
	Cadastrados int `json:"cadastrados"`
}

// GradeObjetivos é a resposta de GET /turmas/{id}/objetivos.
type GradeObjetivos struct {
	Disciplina Referencia      `json:"disciplina"`
	Periodo    PeriodoResumo   `json:"periodo"`
	Fechamento *FechamentoInfo `json:"fechamento"`
	Objetivos  []ObjetivoTurma `json:"objetivos"`
	Totais     TotaisGradeObj  `json:"totais"`
}

// ObjetivoGrade é a versão resumida do objetivo na grade de avaliação.
type ObjetivoGrade struct {
	ID         uuid.UUID `json:"id"`
	Descricao  string    `json:"descricao"`
	Referencia string    `json:"referencia,omitempty"`
	Ordem      int       `json:"ordem"`
	Ativo      bool      `json:"ativo"`
}

// AlunoGrade é o aluno na grade de avaliação.
type AlunoGrade struct {
	ID     uuid.UUID `json:"id"`
	Numero int       `json:"numero"`
	Nome   string    `json:"nome"`
	Ativo  bool      `json:"ativo"`
}

// AvaliacaoGravada é um estado armazenado para par (objetivo, aluno).
type AvaliacaoGravada struct {
	ObjetivoTurmaID uuid.UUID       `json:"objetivoTurmaId"`
	AlunoID         uuid.UUID       `json:"alunoId"`
	Estado          EstadoAvaliacao `json:"estado"`
}

// NotaAluno é a nota calculada de um aluno num período/disciplina.
type NotaAluno struct {
	AlunoID uuid.UUID        `json:"alunoId"`
	Nota    *decimal.Decimal `json:"nota"`
	// Conceito é o rótulo da nota pelo perfil ("" com a expressão numérica ou sem nota).
	Conceito    string `json:"conceito,omitempty"`
	Atingidos   int    `json:"atingidos"`
	Avaliados   int    `json:"avaliados"`
	Cadastrados int    `json:"cadastrados"`
	// ParcelaObjetivos é a nota só dos objetivos, na escala do perfil, na mista (M9a, contrato do M9, 6.4): Nota é a do
	// período composto. Ausente fora da mista e sem objetivo avaliado.
	ParcelaObjetivos *decimal.Decimal `json:"parcelaObjetivos,omitempty"`
}

// TaxaObjetivo é a taxa de êxito de um objetivo na turma.
type TaxaObjetivo struct {
	ObjetivoTurmaID uuid.UUID `json:"objetivoTurmaId"`
	Atingidos       int       `json:"atingidos"`
	Avaliados       int       `json:"avaliados"`
	Cadastrados     int       `json:"cadastrados"`
}

// GradeAvaliacao é a resposta de GET /turmas/{id}/avaliacoes.
type GradeAvaliacao struct {
	// Modalidade é a do período (a congelada, se fechado): em "notas" a grade vem só para leitura (M9a, 9.5).
	Modalidade      string             `json:"modalidade"`
	Disciplina      Referencia         `json:"disciplina"`
	Periodo         PeriodoResumo      `json:"periodo"`
	Fechamento      *FechamentoInfo    `json:"fechamento"`
	Criterio        string             `json:"criterio"`
	Objetivos       []ObjetivoGrade    `json:"objetivos"`
	Alunos          []AlunoGrade       `json:"alunos"`
	Avaliacoes      []AvaliacaoGravada `json:"avaliacoes"`
	NotasPorAluno   []NotaAluno        `json:"notasPorAluno"`
	TaxaPorObjetivo []TaxaObjetivo     `json:"taxaPorObjetivo"`
	// Perfil é o bloco "perfil" (contrato do M8, 10.7): o perfil efetivo que calcula as notas do período.
	Perfil PerfilResumo `json:"perfil"`
}

// ResultadoAvaliacao é a resposta de PUT /avaliacoes.
type ResultadoAvaliacao struct {
	Modalidade      string         `json:"modalidade"`
	NotasPorAluno   []NotaAluno    `json:"notasPorAluno"`
	TaxaPorObjetivo []TaxaObjetivo `json:"taxaPorObjetivo"`
}

// NotaFechada é o snapshot calculado no momento do fechamento (somente inserção).
type NotaFechada struct {
	AlunoID             uuid.UUID        `json:"alunoId"`
	Nota                *decimal.Decimal `json:"nota"`
	NotaExata           *decimal.Decimal `json:"-"`
	Atingidos           int              `json:"atingidos"`
	Avaliados           int              `json:"avaliados"`
	Cadastrados         int              `json:"cadastrados"`
	CriterioDenominador string           `json:"criterio"`
	// Composição do período congelada com a nota (M9a, contrato do M9, 3.8). Modalidade vazia vale "objetivos".
	// Os pesos só existem na mista. A fração exata das notas é numerador e denominador inteiros, nulos quando
	// nenhum instrumento foi avaliado (InstrumentosAvaliados zero). Percentual é o do período, em pontos, para a
	// resposta da API; não é gravado.
	Modalidade       string           `json:"modalidade"`
	PesoObjetivos    *decimal.Decimal `json:"-"`
	PesoNotas        *decimal.Decimal `json:"-"`
	NotasNumerador   *big.Int         `json:"-"`
	NotasDenominador *big.Int         `json:"-"`
	// RecuperacaoNumerador e RecuperacaoDenominador são a fração exata de P_rec, a melhor recuperação do aluno
	// (M9b, contrato do M9, 4.2): só nas formas substitutiva e media, nula sem nota de recuperação, com o aluno
	// fora da elegibilidade e no período por objetivos.
	RecuperacaoNumerador   *big.Int `json:"-"`
	RecuperacaoDenominador *big.Int `json:"-"`
	InstrumentosAvaliados  int      `json:"instrumentosAvaliados"`
	Percentual             *string  `json:"percentual"`
}

// EscopoFrequencia diz a quais aulas se refere uma contagem congelada (ADR-0019, item 4).
type EscopoFrequencia string

const (
	// EscopoDisciplina são as aulas com a disciplina do fechamento.
	EscopoDisciplina EscopoFrequencia = "disciplina"
	// EscopoTurma são as aulas sem disciplina (turma com regente), que valem para todas as disciplinas.
	EscopoTurma EscopoFrequencia = "turma"
)

// FrequenciaFechada são as contagens da chamada de um aluno congeladas no fechamento (D-73 B, somente
// inserção). O percentual nunca é gravado: o pacote calculo o refaz.
type FrequenciaFechada struct {
	AlunoID              uuid.UUID
	Escopo               EscopoFrequencia
	Aulas                int // aulas dadas: com chamada lançada para o aluno, em dia letivo (D-71 A)
	FaltasInjustificadas int // estado F
	FaltasJustificadas   int // estado FJ
}

// Fechamento reúne os dados do fechamento com as notas congeladas.
type Fechamento struct {
	ID            uuid.UUID     `json:"id"`
	Situacao      string        `json:"situacao"`
	FechadoPor    Referencia    `json:"fechadoPor"`
	FechadoEm     time.Time     `json:"fechadoEm"`
	NotasFechadas []NotaFechada `json:"notasFechadas"`
}

// PendenciaObjetivo lista os alunos com NAV para um objetivo.
type PendenciaObjetivo struct {
	ObjetivoID uuid.UUID    `json:"objetivoId"`
	Descricao  string       `json:"descricao"`
	AlunosNAV  []AlunoGrade `json:"alunosNAV"`
}

// TotaisPendencias resume os objetivos com pendência de avaliação.
type TotaisPendencias struct {
	Cadastrados    int `json:"cadastrados"`
	Avaliados      int `json:"avaliados"`
	ComNAV         int `json:"comNAV"`
	NotasPendentes int `json:"notasPendentes"`
}

// PendenciaNotaFechamento é um instrumento aplicado com os alunos ativos sem nota, ausência nem dispensa. A
// política de ausência serve ao aviso do atalho "Marcar ausente" (contrato do M9, 3.8).
type PendenciaNotaFechamento struct {
	InstrumentoID    uuid.UUID    `json:"instrumentoId"`
	Referencia       string       `json:"referencia"`
	Descricao        string       `json:"descricao"`
	PoliticaAusencia string       `json:"politicaAusencia"`
	Alunos           []AlunoGrade `json:"alunos"`
}

// InstrumentoSemNota é um instrumento sem nenhuma nota de aluno algum: fica fora do cálculo e não é pendência.
type InstrumentoSemNota struct {
	InstrumentoID uuid.UUID `json:"instrumentoId"`
	Referencia    string    `json:"referencia"`
}

// PendenciasFechamento é a resposta de GET /turmas/{id}/fechamento.
type PendenciasFechamento struct {
	Situacao   string      `json:"situacao"`
	FechadoEm  *time.Time  `json:"fechadoEm,omitempty"`
	FechadoPor *Referencia `json:"fechadoPor,omitempty"`
	// Modalidade do período: a efetiva, se aberto; a congelada, se fechado (M9a).
	Modalidade          string                    `json:"modalidade"`
	PendenciasNAV       []PendenciaObjetivo       `json:"pendenciasNAV"`
	PendenciasNotas     []PendenciaNotaFechamento `json:"pendenciasNotas"`
	InstrumentosSemNota []InstrumentoSemNota      `json:"instrumentosSemNota"`
	Totais              TotaisPendencias          `json:"totais"`
}

// --- Requests do M3 ---

// NovoObjetivoItem é um objetivo a criar.
type NovoObjetivoItem struct {
	Descricao  string `json:"descricao"`
	Referencia string `json:"referencia"`
}

// ConteudoRef identifica o conteúdo diário (data + aula) ao qual os objetivos
// criados ficam vinculados.
type ConteudoRef struct {
	Data  Data `json:"data"`
	Ordem int  `json:"ordem"`
}

// CriarObjetivosReq é o corpo de POST /turmas/{id}/objetivos. Com Conteudo,
// os objetivos nascem vinculados a ele, na mesma transação.
type CriarObjetivosReq struct {
	PeriodoID    uuid.UUID          `json:"periodoId"`
	DisciplinaID uuid.UUID          `json:"disciplinaId"`
	Conteudo     *ConteudoRef       `json:"conteudo"`
	Objetivos    []NovoObjetivoItem `json:"objetivos"`
}

// EditarObjetivoReq é o corpo de PATCH /objetivos/{id}.
type EditarObjetivoReq struct {
	Descricao  *string `json:"descricao"`
	Referencia *string `json:"referencia"`
	Ordem      *int    `json:"ordem"`
}

// AlteracaoAvaliacao é um item do lote de PUT /avaliacoes.
type AlteracaoAvaliacao struct {
	ObjetivoTurmaID uuid.UUID       `json:"objetivoTurmaId"`
	AlunoID         uuid.UUID       `json:"alunoId"`
	Estado          EstadoAvaliacao `json:"estado"`
}

// GravarAvaliacoesReq é o corpo de PUT /avaliacoes.
type GravarAvaliacoesReq struct {
	TurmaID      uuid.UUID            `json:"turmaId"`
	DisciplinaID uuid.UUID            `json:"disciplinaId"`
	PeriodoID    uuid.UUID            `json:"periodoId"`
	Alteracoes   []AlteracaoAvaliacao `json:"alteracoes"`
}

// FecharPeriodoReq é o corpo de POST /turmas/{id}/fechamento.
type FecharPeriodoReq struct {
	PeriodoID    uuid.UUID `json:"periodoId"`
	DisciplinaID uuid.UUID `json:"disciplinaId"`
}

// ObjetivoCatalogo é um item do catálogo reutilizável da escola (RF-OBJ-08).
type ObjetivoCatalogo struct {
	ID         uuid.UUID   `json:"id"`
	Descricao  string      `json:"descricao"`
	Referencia string      `json:"referencia,omitempty"`
	Disciplina *Referencia `json:"disciplina"`
}
