package perfil

import (
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// CodigoModeloBrasil é o código do modelo Brasil em modelo_origem.
const CodigoModeloBrasil = "brasil"

// ModeloBrasil é o perfil-padrão de um ano letivo novo: o comportamento de hoje (ADR-0017,
// 1b; contrato do M8, 12.1). Escala 0 a 10 com uma casa, conversão proporcional,
// denominador "cadastrados", média anual pela nota exata, média final simples, aprovação
// em 6,0 pela nota exibida, reprovação permitida, frequência de 75% com a falta
// justificada contando, nota em número e sem ajuste da nota final.
//
// É um dado, devolvido por valor e sem fatias compartilhadas, para que nenhum chamador
// altere o modelo dos outros. Bate campo a campo com os padrões de perfil_avaliacao na
// migração 000016.
func ModeloBrasil() dominio.PerfilAvaliacao {
	return dominio.PerfilAvaliacao{
		ModeloOrigem:          CodigoModeloBrasil,
		Versao:                1,
		EscalaMinima:          decimal.NewFromInt(0),
		EscalaMaxima:          decimal.NewFromInt(10),
		Casas:                 1,
		Conversao:             dominio.ConversaoProporcional,
		Denominador:           dominio.DenominadorCadastrados,
		MediaAnual:            dominio.MediaNotaExata,
		MediaFinal:            dominio.MediaFinalSimples,
		NotaAprovacao:         decimal.NewFromInt(6),
		BaseAprovacao:         dominio.BaseAprovacaoExibida,
		PermiteReprovacao:     true,
		FrequenciaMinima:      decimal.NewFromInt(75),
		FaltaJustificadaConta: true,
		Expressao:             dominio.ExpressaoNumero,
		Ajuste:                dominio.AjusteDesligado,
		// M9a: as três modalidades permitidas, objetivos por padrão e a mista 0,5 / 0,5 (RN-12).
		Modalidades:        dominio.Modalidades(),
		ModalidadePadrao:   dominio.ModalidadeObjetivos,
		MistaPesoObjetivos: decimal.RequireFromString("0.5"),
		MistaPesoNotas:     decimal.RequireFromString("0.5"),
		// M9b: os padrões explícitos, sem recuperação nem exame (RN-13; bate com os padrões de
		// perfil_avaliacao na migração 000020). O instantâneo do Brasil continua no formato 1.
		Recuperacao: dominio.RecuperacaoPeriodo{Forma: dominio.RecuperacaoNenhuma, PesoPeriodo: 1, PesoRecuperacao: 1,
			Elegibilidade: dominio.RecuperacaoTodos},
		Exame: dominio.ExameFinal{Oportunidades: 0, NotaFinal: dominio.ExameNotaDoExame, PesoMedia: 1, PesoExame: 1},
	}
}

// ModeloPorCodigo devolve o modelo de perfil de um código. Vazio vale o Brasil (o padrão de
// POST /anos-letivos). O M11 acrescenta Paraguai e Argentina; até lá, qualquer outro código é
// desconhecido (422 MODELO_INVALIDO).
func ModeloPorCodigo(codigo string) (dominio.PerfilAvaliacao, bool) {
	if codigo == "" || codigo == CodigoModeloBrasil {
		return ModeloBrasil(), true
	}
	return dominio.PerfilAvaliacao{}, false
}
