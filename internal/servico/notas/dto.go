package notas

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// Tipos de entrada e de resposta da avaliação por notas (contrato do M9, seção 9). Notas de aluno,
// valores lançados, pesos, máximos e médias vão como texto decimal ("8.5"); a entrada aceita texto ou
// número JSON, lido sem ponto flutuante (dominio.NotaTexto).

// --- Modalidade por período (9.1) ---

// PesosMistaDTO são os pesos da mista de um período, em texto.
type PesosMistaDTO struct {
	Objetivos string `json:"objetivos"`
	Notas     string `json:"notas"`
}

// PeriodoModalidade é a modalidade de um período e o que pode mudar nele.
type PeriodoModalidade struct {
	PeriodoID  uuid.UUID      `json:"periodoId"`
	Numero     int            `json:"numero"`
	Modalidade string         `json:"modalidade"`
	Pesos      *PesosMistaDTO `json:"pesos"`
	// Origem é "padrao" (sem linha: vale a padrão do perfil) ou "definida" (há linha).
	Origem                string `json:"origem"`
	Fechado               bool   `json:"fechado"`
	TemLancamento         bool   `json:"temLancamento"`
	PodeAlterarModalidade bool   `json:"podeAlterarModalidade"`
	PodeAlterarPesos      bool   `json:"podeAlterarPesos"`
}

// ModalidadesDaDisciplina é a resposta de GET /turmas/{id}/modalidades.
type ModalidadesDaDisciplina struct {
	Disciplina dominio.Referencia  `json:"disciplina"`
	Permitidas []string            `json:"permitidas"`
	Padrao     string              `json:"padrao"`
	Periodos   []PeriodoModalidade `json:"periodos"`
}

// PesosMistaEntrada são os pesos da mista no corpo do PUT: texto ou número JSON, lidos sem ponto flutuante.
type PesosMistaEntrada struct {
	Objetivos dominio.NotaTexto `json:"objetivos"`
	Notas     dominio.NotaTexto `json:"notas"`
}

// AlteracaoModalidade é um período do PUT das modalidades. Pesos só na mista.
type AlteracaoModalidade struct {
	PeriodoID  uuid.UUID          `json:"periodoId"`
	Modalidade string             `json:"modalidade"`
	Pesos      *PesosMistaEntrada `json:"pesos"`
}

// AlterarModalidadesReq é o corpo de PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades.
type AlterarModalidadesReq struct {
	Periodos []AlteracaoModalidade `json:"periodos"`
}

// --- Instrumentos (9.3) ---

// TotaisInstrumento são as contagens dos alunos ativos num instrumento.
type TotaisInstrumento struct {
	Lancados    int `json:"lancados"`
	Ausentes    int `json:"ausentes"`
	Dispensados int `json:"dispensados"`
	Pendentes   int `json:"pendentes"`
}

// InstrumentoDTO é o instrumento como a API o devolve.
type InstrumentoDTO struct {
	ID               uuid.UUID    `json:"id"`
	Tipo             string       `json:"tipo"`
	Referencia       string       `json:"referencia"`
	Descricao        string       `json:"descricao"`
	Data             dominio.Data `json:"data"`
	Peso             string       `json:"peso,omitempty"` // o exame não tem peso
	ValorMaximo      string       `json:"valorMaximo"`
	PoliticaAusencia string       `json:"politicaAusencia"`
	Ativo            bool         `json:"ativo"`
	// Oportunidade só existe no exame (M9b).
	Oportunidade *int               `json:"oportunidade,omitempty"`
	Totais       *TotaisInstrumento `json:"totais,omitempty"`
	// Aplicado: algum aluno tem nota neste instrumento. Falso: o instrumento fica fora do cálculo.
	Aplicado *bool `json:"aplicado,omitempty"`
}

// ListaInstrumentos é a resposta de GET /turmas/{id}/instrumentos.
type ListaInstrumentos struct {
	Modalidade string `json:"modalidade"`
	Fechado    bool   `json:"fechado"`
	// Fechamento é o fechamento do período (nulo no aberto), com a data para o aviso da tela.
	Fechamento *dominio.FechamentoInfo `json:"fechamento"`
	// Perfil traz a escala do perfil do período, para o valor máximo padrão do formulário do instrumento.
	Perfil       PerfilEscala     `json:"perfil"`
	Instrumentos []InstrumentoDTO `json:"instrumentos"`
}

// PerfilEscala é o recorte do perfil que a lista de instrumentos precisa: a escala (máximo e casas decimais).
type PerfilEscala struct {
	Escala dominio.EscalaResumo `json:"escala"`
}

// PerfilGrade é o bloco "perfil" da grade de notas: o do M8 mais a forma da conversão do percentual em nota
// (proporcional ou tabela), que a memória de cálculo diz ao professor.
type PerfilGrade struct {
	dominio.PerfilResumo
	Conversao string `json:"conversao"`
}

// NovoInstrumentoReq é o corpo de POST /turmas/{id}/instrumentos.
type NovoInstrumentoReq struct {
	DisciplinaID     uuid.UUID         `json:"disciplinaId"`
	PeriodoID        uuid.UUID         `json:"periodoId"`
	Tipo             string            `json:"tipo"`
	Referencia       string            `json:"referencia"`
	Descricao        string            `json:"descricao"`
	Peso             dominio.NotaTexto `json:"peso"`
	ValorMaximo      dominio.NotaTexto `json:"valorMaximo"`
	Data             dominio.Data      `json:"data"`
	PoliticaAusencia string            `json:"politicaAusencia"`
	// Oportunidade (1 a 3) é só do exame (M9b), que também não tem periodoId nem peso.
	Oportunidade *int `json:"oportunidade"`
}

// EditarInstrumentoReq é o corpo de PATCH /instrumentos/{id}: qualquer subconjunto dos campos editáveis.
type EditarInstrumentoReq struct {
	Tipo             *string            `json:"tipo"`
	Referencia       *string            `json:"referencia"`
	Descricao        *string            `json:"descricao"`
	Peso             *dominio.NotaTexto `json:"peso"`
	ValorMaximo      *dominio.NotaTexto `json:"valorMaximo"`
	Data             *dominio.Data      `json:"data"`
	PoliticaAusencia *string            `json:"politicaAusencia"`
	Ativo            *bool              `json:"ativo"`
}

// ResultadoEdicaoInstrumento é a resposta de PATCH /instrumentos/{id}. MediasAfetadas diz que peso,
// valor máximo ou política de ausência mudaram: a tela recarrega a grade.
type ResultadoEdicaoInstrumento struct {
	Instrumento    InstrumentoDTO `json:"instrumento"`
	MediasAfetadas bool           `json:"mediasAfetadas"`
}

// OrigemCopia identifica de onde os instrumentos são copiados.
type OrigemCopia struct {
	TurmaID      uuid.UUID `json:"turmaId"`
	DisciplinaID uuid.UUID `json:"disciplinaId"`
	PeriodoID    uuid.UUID `json:"periodoId"`
}

// DestinoCopia identifica para onde (a turma é a do caminho da rota).
type DestinoCopia struct {
	DisciplinaID uuid.UUID `json:"disciplinaId"`
	PeriodoID    uuid.UUID `json:"periodoId"`
}

// CopiarInstrumentosReq é o corpo de POST /turmas/{id}/instrumentos/copiar.
type CopiarInstrumentosReq struct {
	Origem  OrigemCopia  `json:"origem"`
	Destino DestinoCopia `json:"destino"`
}

// --- Lançamento (9.4) ---

// AlteracaoNota é um item do lote de PUT /notas: exatamente uma situação (nota, ausência ou dispensa),
// ou nenhuma, que limpa a célula (volta a pendente).
type AlteracaoNota struct {
	InstrumentoID uuid.UUID          `json:"instrumentoId"`
	AlunoID       uuid.UUID          `json:"alunoId"`
	Valor         *dominio.NotaTexto `json:"valor"`
	Ausente       bool               `json:"ausente"`
	Dispensado    bool               `json:"dispensado"`
}

// LancarNotasReq é o corpo de PUT /notas.
type LancarNotasReq struct {
	TurmaID      uuid.UUID       `json:"turmaId"`
	DisciplinaID uuid.UUID       `json:"disciplinaId"`
	PeriodoID    uuid.UUID       `json:"periodoId"`
	Alteracoes   []AlteracaoNota `json:"alteracoes"`
}

// LimiteAlteracoes é o tamanho máximo do lote (a grade inteira cabe).
const LimiteAlteracoes = 2000

// Lancamento é a situação gravada de um aluno num instrumento.
type Lancamento struct {
	InstrumentoID uuid.UUID `json:"instrumentoId"`
	AlunoID       uuid.UUID `json:"alunoId"`
	Valor         *string   `json:"valor"`
	Ausente       bool      `json:"ausente"`
	Dispensado    bool      `json:"dispensado"`
}

// ParcelaObjetivos é a parcela dos objetivos na mista.
type ParcelaObjetivos struct {
	Nota        *string `json:"nota"`
	Atingidos   int     `json:"atingidos"`
	Avaliados   int     `json:"avaliados"`
	Cadastrados int     `json:"cadastrados"`
}

// ParcelaNotas é a parcela das notas (modalidades notas e mista).
type ParcelaNotas struct {
	Nota       *string `json:"nota"`
	Percentual *string `json:"percentual"`
}

// MemoriaInstrumento é uma linha da memória de cálculo (RF-NOT-08): o que cada instrumento vale para
// o aluno. Situacao: avaliado, ausente_zero, ausente_fora, dispensado, pendente ou nao_aplicado.
type MemoriaInstrumento struct {
	InstrumentoID uuid.UUID `json:"instrumentoId"`
	Situacao      string    `json:"situacao"`
	Percentual    *string   `json:"percentual"`
	Peso          string    `json:"peso"`
	Entra         bool      `json:"entra"`
	// Papel é comum ou recuperacao (M9b); Melhor marca a melhor recuperação do aluno; Motivo diz por que a nota de
	// recuperação não mudou o período (desligada, sem_media, acima_da_aprovacao, nao_superou, teto_nao_superou). Situacao
	// ganha nao_fez: o aluno que não fez a recuperação nunca está pendente.
	Papel  string `json:"papel"`
	Melhor bool   `json:"melhor"`
	Motivo string `json:"motivo,omitempty"`
}

// MediaAluno é a média de um aluno no período, calculada pelo pacote calculo.
type MediaAluno struct {
	AlunoID               uuid.UUID         `json:"alunoId"`
	Nota                  *string           `json:"nota"`
	Percentual            *string           `json:"percentual"`
	Conceito              string            `json:"conceito"`
	ParcelaObjetivos      *ParcelaObjetivos `json:"parcelaObjetivos"`
	ParcelaNotas          *ParcelaNotas     `json:"parcelaNotas"`
	InstrumentosAvaliados int               `json:"instrumentosAvaliados"`
	// InstrumentosAplicados é o total do "3 de 4": os instrumentos ativos com nota de algum aluno.
	InstrumentosAplicados int                  `json:"instrumentosAplicados"`
	InstrumentosPendentes int                  `json:"instrumentosPendentes"`
	Ausencias             int                  `json:"ausencias"`
	Dispensas             int                  `json:"dispensas"`
	ComposicaoReduzida    bool                 `json:"composicaoReduzida"`
	Memoria               []MemoriaInstrumento `json:"memoria"`
	FaixaUsada            *int                 `json:"faixaUsada"`
	// Recuperacao é a etapa da recuperação do período (M9b): nulo com a forma nenhuma ou paralela (contrato do M9, 9.4).
	Recuperacao *RecuperacaoAluno `json:"recuperacao"`
}

// RecuperacaoAluno é a recuperação de um aluno no período, como o calculo a decidiu. NotaSemRecuperacao e Melhor (em
// pontos percentuais) vêm do calculo; a tela só mostra "4,8 → 7,5" e os avisos pelos campos.
type RecuperacaoAluno struct {
	Forma              string  `json:"forma"`
	NotaSemRecuperacao *string `json:"notaSemRecuperacao"`
	Melhor             *string `json:"melhor"`
	Elegivel           bool    `json:"elegivel"`
	Aplicada           bool    `json:"aplicada"`
	LimitadaAoTeto     bool    `json:"limitadaAoTeto"`
	// Conta são os números da conta da recuperação, para a memória ("média entre 48,0% e 75,0% = 61,5% → 6,2").
	Conta *ContaRecuperacao `json:"conta"`
}

// ContaRecuperacao são os percentuais, os pesos e a nota da conta da recuperação, como o calculo os decidiu.
type ContaRecuperacao struct {
	PercentualOriginal    *string `json:"percentualOriginal"`
	PercentualRecuperacao *string `json:"percentualRecuperacao"`
	PercentualCombinado   *string `json:"percentualCombinado"`
	NotaDaConta           *string `json:"notaDaConta"`
	Teto                  *string `json:"teto"`
	PesoPeriodo           int     `json:"pesoPeriodo"`
	PesoRecuperacao       int     `json:"pesoRecuperacao"`
}

// MediaInstrumento é a média da turma num instrumento, na escala do próprio instrumento.
type MediaInstrumento struct {
	InstrumentoID uuid.UUID `json:"instrumentoId"`
	Media         *string   `json:"media"`
	Lancados      int       `json:"lancados"`
	Ausentes      int       `json:"ausentes"`
	Dispensados   int       `json:"dispensados"`
	Pendentes     int       `json:"pendentes"`
	Aplicado      bool      `json:"aplicado"`
}

// ComposicaoDTO é a modalidade do período na grade, com os pesos da mista.
type ComposicaoDTO struct {
	Modalidade string         `json:"modalidade"`
	Pesos      *PesosMistaDTO `json:"pesos"`
}

// GradeNotas é a resposta de GET /turmas/{id}/notas.
type GradeNotas struct {
	Disciplina          dominio.Referencia      `json:"disciplina"`
	Periodo             dominio.PeriodoResumo   `json:"periodo"`
	Composicao          ComposicaoDTO           `json:"composicao"`
	Fechamento          *dominio.FechamentoInfo `json:"fechamento"`
	Perfil              PerfilGrade             `json:"perfil"`
	Instrumentos        []InstrumentoDTO        `json:"instrumentos"`
	Alunos              []dominio.AlunoGrade    `json:"alunos"`
	Lancamentos         []Lancamento            `json:"lancamentos"`
	MediasPorAluno      []MediaAluno            `json:"mediasPorAluno"`
	MediaPorInstrumento []MediaInstrumento      `json:"mediaPorInstrumento"`
}

// ResultadoLancamento é a resposta de PUT /notas: as médias dos alunos e dos instrumentos afetados.
type ResultadoLancamento struct {
	MediasPorAluno      []MediaAluno       `json:"mediasPorAluno"`
	MediaPorInstrumento []MediaInstrumento `json:"mediaPorInstrumento"`
}

func textoDecimal(d decimal.Decimal) string { return d.String() }

func textoOpcional(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}
