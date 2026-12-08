package dominio

import (
	"time"

	"github.com/google/uuid"
)

// EstadoPresencaContraturno: P ou F — sem FJ (D-32d).
type EstadoPresencaContraturno string

const (
	PresencaContraturnoP EstadoPresencaContraturno = "P"
	PresencaContraturnoF EstadoPresencaContraturno = "F"
)

// Valido informa se o estado pertence à enumeração.
func (e EstadoPresencaContraturno) Valido() bool {
	return e == PresencaContraturnoP || e == PresencaContraturnoF
}

// Atividade é uma atividade extracurricular do contraturno.
type Atividade struct {
	ID            uuid.UUID `json:"id"`
	Nome          string    `json:"nome"`
	Descricao     string    `json:"descricao"`
	ResponsavelID uuid.UUID `json:"responsavelId"`
	DiasSemanaN   []int     `json:"diasSemana"` // 0=dom … 6=sab
	HoraInicio    string    `json:"horaInicio"` // "HH:MM"
	HoraFim       string    `json:"horaFim"`
	Ativa         bool      `json:"ativa"`
	CriadoEm      time.Time `json:"criadoEm"`
}

// MatriculaContraturno é a matrícula de um aluno no programa de contraturno.
type MatriculaContraturno struct {
	ID       uuid.UUID  `json:"id"`
	AlunoID  uuid.UUID  `json:"alunoId"`
	Inicio   time.Time  `json:"inicio"`
	Fim      *time.Time `json:"fim"`
	CriadoEm time.Time  `json:"criadoEm"`
}

// InscricaoContraturno é a inscrição de um aluno matriculado em uma atividade.
type InscricaoContraturno struct {
	ID          uuid.UUID  `json:"id"`
	MatriculaID uuid.UUID  `json:"matriculaId"`
	AtividadeID uuid.UUID  `json:"atividadeId"`
	Inicio      time.Time  `json:"inicio"`
	Fim         *time.Time `json:"fim"`
	CriadoEm    time.Time  `json:"criadoEm"`
}

// Encontro é a ocorrência de uma atividade num dia letivo.
type Encontro struct {
	ID          uuid.UUID `json:"id"`
	AtividadeID uuid.UUID `json:"atividadeId"`
	Data        time.Time `json:"data"`
}

// PresencaContraturno é o registro de presença de um aluno num encontro.
type PresencaContraturno struct {
	ID          uuid.UUID                 `json:"id"`
	EncontroID  uuid.UUID                 `json:"encontroId"`
	AlunoID     uuid.UUID                 `json:"alunoId"`
	AlunoNome   string                    `json:"alunoNome"`
	AlunoNumero int                       `json:"alunoNumero"`
	Estado      EstadoPresencaContraturno `json:"estado"`
	Observacao  string                    `json:"observacao"`
	LancadoPor  uuid.UUID                 `json:"lancadoPor"`
	LancadoEm   time.Time                 `json:"lancadoEm"`
}

// GradePresencaReq é o payload do PUT batch de presença.
type GradePresencaReq struct {
	Presencas []ItemPresencaReq `json:"presencas"`
}

type ItemPresencaReq struct {
	AlunoID    uuid.UUID                 `json:"alunoId"`
	Estado     EstadoPresencaContraturno `json:"estado"`
	Observacao string                    `json:"observacao"`
}

// CriarAtividadeReq é o payload de criação de atividade.
type CriarAtividadeReq struct {
	Nome          string    `json:"nome"`
	Descricao     string    `json:"descricao"`
	ResponsavelID uuid.UUID `json:"responsavelId"`
	DiasSemanaN   []int     `json:"diasSemana"`
	HoraInicio    string    `json:"horaInicio"`
	HoraFim       string    `json:"horaFim"`
}

// CriarMatriculaReq é o payload de matrícula de aluno.
type CriarMatriculaReq struct {
	AlunoID uuid.UUID `json:"alunoId"`
	Inicio  string    `json:"inicio"` // "YYYY-MM-DD"
}

// CriarInscricaoReq é o payload de inscrição em atividade.
type CriarInscricaoReq struct {
	MatriculaID uuid.UUID `json:"matriculaId"`
	AtividadeID uuid.UUID `json:"atividadeId"`
	Inicio      string    `json:"inicio"`
}

// MaxNomeAtividade é o limite de caracteres do nome da atividade.
const MaxNomeAtividade = 120
