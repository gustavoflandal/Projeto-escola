package dominio

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Avaliação por notas (M9a, ADR-0020; contrato do M9). Os códigos são os do banco. O domínio não
// importa o pacote de cálculo: o serviço faz a conversão para os tipos de lá.

// ModalidadeAvaliacao é a forma de avaliar um período de uma disciplina da turma.
type ModalidadeAvaliacao string

const (
	ModalidadeObjetivos ModalidadeAvaliacao = "objetivos"
	ModalidadeNotas     ModalidadeAvaliacao = "notas"
	ModalidadeMista     ModalidadeAvaliacao = "mista"
)

// Modalidades lista as modalidades válidas, na ordem de apresentação.
func Modalidades() []ModalidadeAvaliacao {
	return []ModalidadeAvaliacao{ModalidadeObjetivos, ModalidadeNotas, ModalidadeMista}
}

// Valida informa se a modalidade pertence à enumeração.
func (m ModalidadeAvaliacao) Valida() bool {
	return m == ModalidadeObjetivos || m == ModalidadeNotas || m == ModalidadeMista
}

// AceitaObjetivos diz se o período lança A/NA/NAV nessa modalidade (objetivos e mista).
func (m ModalidadeAvaliacao) AceitaObjetivos() bool {
	return m == ModalidadeObjetivos || m == ModalidadeMista
}

// AceitaNotas diz se o período lança notas de instrumentos nessa modalidade (notas e mista).
func (m ModalidadeAvaliacao) AceitaNotas() bool {
	return m == ModalidadeNotas || m == ModalidadeMista
}

// PesosMista são os pesos das duas parcelas da modalidade mista; somam 1 (RN-12).
type PesosMista struct {
	Objetivos decimal.Decimal
	Notas     decimal.Decimal
}

// ModalidadePeriodo é a linha de modalidade_periodo: a modalidade de uma disciplina da turma em um
// período. Sem linha, vale a modalidade padrão do perfil do ano. Pesos só na mista.
type ModalidadePeriodo struct {
	ID                uuid.UUID
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	Modalidade        ModalidadeAvaliacao
	Pesos             *PesosMista
	AlteradoPor       uuid.UUID
	AlteradoEm        time.Time
}

// TipoInstrumento é o tipo de um instrumento de avaliação (RF-NOT-02). O M9b acrescenta
// recuperação e exame.
type TipoInstrumento string

const (
	TipoProva        TipoInstrumento = "prova"
	TipoTrabalho     TipoInstrumento = "trabalho"
	TipoSeminario    TipoInstrumento = "seminario"
	TipoParticipacao TipoInstrumento = "participacao"
	TipoProjeto      TipoInstrumento = "projeto"
	TipoOutro        TipoInstrumento = "outro"
	// M9b: a recuperação do período (com período e peso) e o exame final (sem período nem peso, com oportunidade).
	TipoRecuperacao TipoInstrumento = "recuperacao"
	TipoExame       TipoInstrumento = "exame"
)

// TiposInstrumento lista os tipos aceitos, na ordem de apresentação (M9a e M9b).
func TiposInstrumento() []TipoInstrumento {
	return []TipoInstrumento{TipoProva, TipoTrabalho, TipoSeminario, TipoParticipacao, TipoProjeto, TipoOutro,
		TipoRecuperacao, TipoExame}
}

// Valido informa se o tipo pertence à enumeração.
func (t TipoInstrumento) Valido() bool {
	for _, v := range TiposInstrumento() {
		if t == v {
			return true
		}
	}
	return false
}

// Comum diz se o tipo é um instrumento comum do período (nem recuperação nem exame).
func (t TipoInstrumento) Comum() bool { return t.Valido() && t != TipoRecuperacao && t != TipoExame }

// PoliticaAusencia diz o que a ausência de um aluno num instrumento vale (RN-11): zero ou fora.
type PoliticaAusencia string

const (
	AusenciaZero PoliticaAusencia = "zero"
	AusenciaFora PoliticaAusencia = "fora"
)

// Valida informa se a política pertence à enumeração.
func (p PoliticaAusencia) Valida() bool { return p == AusenciaZero || p == AusenciaFora }

// Limites do instrumento (contrato do M9, 3.2).
const (
	MaxReferenciaInstrumento = 20
	MaxDescricaoInstrumento  = 500
	// CasasPesoInstrumento e CasasValorMaximo são as casas aceitas; o banco tem numeric(3,1) e (6,2).
	CasasPesoInstrumento = 1
	CasasValorMaximo     = 2
)

// Instrumento é um instrumento de avaliação de uma disciplina da turma num período. O exame (M9b) não tem
// período nem peso: PeriodoID fica uuid.Nil, Peso fica zero e Oportunidade (1 a 3) o identifica; nos demais tipos
// Oportunidade é zero.
type Instrumento struct {
	ID                uuid.UUID
	TurmaDisciplinaID uuid.UUID
	PeriodoID         uuid.UUID
	Oportunidade      int
	Tipo              TipoInstrumento
	Referencia        string
	Descricao         string
	Peso              decimal.Decimal
	ValorMaximo       decimal.Decimal
	Data              Data
	Politica          PoliticaAusencia
	Ativo             bool
	CriadoPor         uuid.UUID
	CriadoEm          time.Time
	AtualizadoPor     *uuid.UUID
	AtualizadoEm      *time.Time
}

// NotaLancada é a situação de um aluno num instrumento: exatamente uma entre nota, ausência e
// dispensa. Sem linha, o aluno está pendente. Limpar a célula apaga a linha.
type NotaLancada struct {
	ID            uuid.UUID
	InstrumentoID uuid.UUID
	AlunoID       uuid.UUID
	Valor         *decimal.Decimal
	Ausente       bool
	Dispensado    bool
	LancadoPor    uuid.UUID
	LancadoEm     time.Time
}

// PendenciaNota é um instrumento aplicado com os alunos ativos sem nota, ausência nem dispensa.
type PendenciaNota struct {
	Instrumento Instrumento
	Alunos      []AlunoGrade
}
