package dominio

import (
	"strconv"
	"time"

	"github.com/google/uuid"
)

// EstadoChamada é a marcação de um aluno numa aula (RF-CHA-03).
type EstadoChamada string

const (
	Presente         EstadoChamada = "P"
	Falta            EstadoChamada = "F"
	FaltaJustificada EstadoChamada = "FJ"
)

// Limites do M2 (docs/arquitetura/marcos/m2-chamada-e-conteudo.md).
const (
	MaxJustificativa = 300
	MaxTitulo        = 120
	MaxConteudo      = 5000
	MaxAulasPorDia   = 12
	MaxDiaSemana     = 6 // 1 = segunda … 6 = sábado
)

// Valido diz se o estado pertence à enumeração.
func (e EstadoChamada) Valido() bool {
	return e == Presente || e == Falta || e == FaltaJustificada
}

// SituacaoChamada resume a aula: nenhuma, algumas ou todas as marcações.
type SituacaoChamada string

const (
	ChamadaPendente SituacaoChamada = "pendente"
	ChamadaParcial  SituacaoChamada = "parcial"
	ChamadaCompleta SituacaoChamada = "completa"
)

// Situacao classifica a chamada pela quantidade de alunos marcados.
func Situacao(marcados, alunos int) SituacaoChamada {
	switch {
	case marcados == 0:
		return ChamadaPendente
	case marcados >= alunos:
		return ChamadaCompleta
	default:
		return ChamadaParcial
	}
}

// DiaDaSemana devolve 1 (segunda) a 7 (domingo).
func (d Data) DiaDaSemana() int {
	w := int(d.Weekday())
	if w == 0 {
		return 7
	}
	return w
}

// Mes no formato AAAA-MM: primeiro e último dia.
func LerMes(s string) (Data, Data, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Data{}, Data{}, err
	}
	ini := NovaData(t.Year(), t.Month(), 1)
	return ini, Data{ini.AddDate(0, 1, -1)}, nil
}

// ItemGrade é uma posição da grade horária semanal (ADR-0015).
type ItemGrade struct {
	DiaSemana         int         `json:"diaSemana"`
	Ordem             int         `json:"ordem"`
	TurmaDisciplinaID uuid.UUID   `json:"-"`
	Disciplina        Referencia  `json:"disciplina"`
	Professor         *Referencia `json:"professor"`
}

// GradeHoraria é uma versão da grade, válida a partir de VigenteDesde.
type GradeHoraria struct {
	ID           uuid.UUID
	VigenteDesde Data
	Itens        []ItemGrade
}

// AulaGravada é a aula que já tem chamada ou conteúdo.
type AulaGravada struct {
	ID                uuid.UUID
	DiaLetivoID       uuid.UUID
	Data              Data
	Ordem             int
	TurmaDisciplinaID *uuid.UUID
	Disciplina        *Referencia
	Professor         *Referencia
	Marcadas             int // alunos com marcação
	TemConteudo          bool
	TemConteudoAplicado  bool
	Extra                bool // fora da grade horária (D-25)
}

// DiaDoIntervalo é um dia letivo com o que importa para a chamada.
type DiaDoIntervalo struct {
	ID                   uuid.UUID
	Data                 Data
	PeriodoNumero        int
	Letivo               bool
	MotivoNaoLetivo      *string
	SemRegistroHistorico bool
}

// Marcacao é a chamada de um aluno numa aula.
type Marcacao struct {
	AulaID        uuid.UUID     `json:"-"`
	AlunoID       uuid.UUID     `json:"alunoId"`
	Estado        EstadoChamada `json:"estado"`
	Justificativa *string       `json:"justificativa"`
}

// ConteudoListado é uma linha da lista de conteúdo do período (RF-CON-02).
type ConteudoListado struct {
	Data       Data        `json:"data"`
	Ordem      int         `json:"ordem"`
	Disciplina *Referencia `json:"disciplina"`
	Conteudo
}

// Conteudo é o registro do que foi trabalhado na aula (RF-CON-01).
type Conteudo struct {
	AulaID        uuid.UUID    `json:"-"`
	ID            uuid.UUID    `json:"-"`
	Titulo        string       `json:"titulo"`
	Texto         string       `json:"texto"`
	Disciplinas   []Referencia `json:"disciplinas"`
	ObjetivoIDs   []uuid.UUID  `json:"objetivoIds"`
	RegistradoPor Referencia   `json:"registradoPor"`
	AtualizadoEm  time.Time    `json:"atualizadoEm"`
	Aplicado      bool         `json:"aplicado"`
}

// VinculoConteudoID calcula o UUID determinístico que identifica o conjunto de
// objetivos e anexos de um registro de conteúdo diário (turma + data + ordem).
// A mesma chave é usada pela tabela conteudo_objetivo e pelo upload de anexos.
func VinculoConteudoID(turmaID uuid.UUID, data string, ordem int) uuid.UUID {
	chave := turmaID.String() + ":" + data + ":" + strconv.Itoa(ordem)
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(chave))
}
