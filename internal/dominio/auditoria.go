package dominio

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// AcaoAuditoria é o vocabulário de ações da auditoria (ADR-0018). No banco é text com CHECK.
type AcaoAuditoria string

const (
	AcaoAcesso     AcaoAuditoria = "acesso"
	AcaoCadastro   AcaoAuditoria = "cadastro"
	AcaoAlteracao  AcaoAuditoria = "alteracao"
	AcaoExclusao   AcaoAuditoria = "exclusao"
	AcaoImpressao  AcaoAuditoria = "impressao"
	AcaoExportacao AcaoAuditoria = "exportacao"
	AcaoGenese     AcaoAuditoria = "genese"
	AcaoCorte      AcaoAuditoria = "corte"
	AcaoDescarte   AcaoAuditoria = "descarte"
)

// ErrSegredoDiferente indica cabeça de cadeia gravada com outro segredo que o da selagem atual.
// É devolvido pelo repositório, sob a trava do selador (ADR-0018, contrato 7.3).
var ErrSegredoDiferente = errors.New("o segredo da auditoria não é o mesmo que selou a trilha")

// ErrCabecaAusente indica registros já selados sem a linha de auditoria_cadeia: a selagem falha
// fechada, em vez de recomeçar na sequência 1.
var ErrCabecaAusente = errors.New("cabeça da cadeia ausente, mas há registros selados")

// Cadeia identifica uma das duas cadeias de integridade da auditoria.
type Cadeia string

const (
	CadeiaPermanente Cadeia = "permanente"
	CadeiaAcesso     Cadeia = "acesso"
)

// RegistroAuditoria é uma linha da trilha de auditoria (ADR-0005, ADR-0018).
// ValorAnterior e ValorNovo são serializados em JSON; nunca incluem senha nem hash.
// Os campos ID, Cadeia, OcorridoEm, Dispositivo, Navegador, Tela, AlunosIDs e MACOrigem
// são preenchidos pelo motor; os serviços preenchem os demais.
type RegistroAuditoria struct {
	ID         uuid.UUID
	Cadeia     Cadeia
	OcorridoEm time.Time

	UsuarioID   *uuid.UUID
	Dispositivo *uuid.UUID
	IP          string
	Navegador   string
	Tela        string

	Acao       AcaoAuditoria
	Entidade   string
	EntidadeID *uuid.UUID
	AlunosIDs  []uuid.UUID

	ValorAnterior any
	ValorNovo     any

	MACOrigem []byte
}

// NovoRegistro monta um registro de auditoria com a origem do ator (usuário, IP, tela,
// dispositivo e navegador, ADR-0018) e os alunos afetados, só por id (LGPD). id nulo deixa
// entidade_id vazio. O motor completa o resto (id, cadeia, hora, assinatura) e decide se grava.
func (a Ator) NovoRegistro(entidade string, id uuid.UUID, acao AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) RegistroAuditoria {
	usuario := a.UsuarioID
	reg := RegistroAuditoria{
		UsuarioID: &usuario, Dispositivo: a.Dispositivo, IP: a.IP, Navegador: a.Navegador, Tela: a.Tela,
		Acao: acao, Entidade: entidade, ValorAnterior: antes, ValorNovo: depois,
	}
	if id != uuid.Nil {
		reg.EntidadeID = &id
	}
	if len(alunos) > 0 {
		reg.AlunosIDs = append([]uuid.UUID(nil), alunos...)
	}
	return reg
}
