package dominio

import (
	"time"

	"github.com/google/uuid"
)

// CelulaAuditoria é uma célula tela x ação da matriz de captura que a administração alterou
// (linha de auditoria_configuracao, contrato M7b 3.5).
type CelulaAuditoria struct {
	Tela        string
	Acao        AcaoAuditoria
	Ligado      bool
	AlteradoPor uuid.UUID
	AlteradoEm  time.Time
}

// ParametrosAuditoria são os parâmetros gerais do motor (linha única de auditoria_parametros).
type ParametrosAuditoria struct {
	RetencaoAcessoMeses int
	// Versao é a concorrência otimista do PUT da configuração.
	Versao          int
	AlteradoPor     *uuid.UUID
	AlteradoPorNome string
	AlteradoEm      *time.Time
}

// ErrConfiguracaoDesatualizada indica que a versão enviada não é mais a atual: outra pessoa salvou
// antes (409).
var ErrConfiguracaoDesatualizada = NovoErro(TipoConflito, "CONFIGURACAO_DESATUALIZADA",
	"Outra pessoa alterou a configuração enquanto você editava. Recarregue para ver a versão atual.")
