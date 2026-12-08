package dominio

import (
	"time"

	"github.com/google/uuid"
)

// TipoVinculo discrimina o escopo do anexo (coluna tipo_vinculo na tabela anexo).
type TipoVinculo string

const (
	// VinculoObjetivoTurma indica que o anexo pertence a um objetivo de turma.
	VinculoObjetivoTurma TipoVinculo = "objetivo_turma"
	// VinculoAnexoTurma indica que o anexo pertence à turma (calendário, cronograma).
	VinculoAnexoTurma TipoVinculo = "turma"
	// VinculoConteudoAula indica que o anexo pertence a um registro de conteúdo diário.
	// O vinculo_id é um UUID derivado deterministicamente de (turmaID, data, ordem).
	VinculoConteudoAula TipoVinculo = "conteudo_aula"
)

// CategoriaAnexo classifica o documento.
type CategoriaAnexo string

const (
	CategoriaEvidencia  CategoriaAnexo = "evidencia"
	CategoriaCalendario CategoriaAnexo = "calendario"
	CategoriaCronograma CategoriaAnexo = "cronograma"
	CategoriaGeral      CategoriaAnexo = "geral"
)

// Valida informa se a categoria pertence à enumeração.
func (c CategoriaAnexo) Valida() bool {
	switch c {
	case CategoriaEvidencia, CategoriaCalendario, CategoriaCronograma, CategoriaGeral:
		return true
	}
	return false
}

// CategoriasPermitidas lista as categorias aceitas por tipo de vínculo.
func CategoriasPermitidas(tv TipoVinculo) []CategoriaAnexo {
	switch tv {
	case VinculoAnexoTurma:
		return []CategoriaAnexo{CategoriaCalendario, CategoriaCronograma, CategoriaGeral}
	case VinculoConteudoAula:
		// conteudo_aula: evidência de atividade realizada e documentos gerais.
		return []CategoriaAnexo{CategoriaEvidencia, CategoriaGeral}
	default:
		// objetivo_turma: evidência e geral.
		return []CategoriaAnexo{CategoriaEvidencia, CategoriaGeral}
	}
}

// Anexo é o registro completo de um arquivo anexado.
type Anexo struct {
	ID          uuid.UUID
	TipoVinculo TipoVinculo
	VinculoID   uuid.UUID
	// VinculoTurmaID é preenchido apenas para tipo_vinculo = 'conteudo_aula' e guarda o
	// turmaID da turma dona do conteúdo. Usado para autorização sem FK reversa.
	VinculoTurmaID   *uuid.UUID
	Categoria        CategoriaAnexo
	NomeOriginal     string
	NomeArmazenado   string
	MimeType         string
	TamanhoBytes     int64
	LarguraMiniatura *int
	AlturaMiniatura  *int
	ExcluidoEm       *time.Time
	CriadoPor        uuid.UUID
	CriadoEm         time.Time
}

// AnexoListado é o DTO de listagem.
type AnexoListado struct {
	ID           uuid.UUID      `json:"id"`
	NomeOriginal string         `json:"nomeOriginal"`
	MimeType     string         `json:"mimeType"`
	TamanhoBytes int64          `json:"tamanhoBytes"`
	Categoria    CategoriaAnexo `json:"categoria"`
	TemMiniatura bool           `json:"temMiniatura"`
	CriadoPor    Referencia     `json:"criadoPor"`
	CriadoEm     time.Time      `json:"criadoEm"`
}
