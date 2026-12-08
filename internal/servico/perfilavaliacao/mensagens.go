package perfilavaliacao

import (
	"fmt"
	"strings"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Mensagens dos motivos de validação (regra 11; skill textos-e-idioma). O pacote calculo devolve só
// o código do motivo; o texto sai daqui.
//
// 🔧 O servidor ainda não tem dicionário por idioma (o dicionário "es" chega com o M10): por ora só
// existe o pt-BR. Quando o dicionário existir, este mapa vira chaves de dicionário com o mesmo
// índice (o código do motivo), sem mudar os chamadores.
var mensagensDosMotivos = map[calculo.MotivoInvalido]string{
	calculo.MotivoValorDesconhecido: "Valor não reconhecido.",
	calculo.MotivoForaDoIntervalo:   "Valor fora do intervalo permitido.",
	calculo.MotivoForaDaEscala:      "O valor precisa estar dentro da escala.",
	calculo.MotivoCasasDemais:       "Há casas decimais demais para este campo.",
	calculo.MotivoQuantidade:        "Quantidade de itens fora do permitido.",
	calculo.MotivoInicioInvalido:    "O primeiro item precisa começar no início: 0% nas faixas e a nota mínima nos conceitos.",
	calculo.MotivoForaDeOrdem:       "Os valores precisam ser crescentes, sem repetição.",
	calculo.MotivoTamanho:           "Tamanho do texto fora do permitido.",
	calculo.MotivoRepetido:          "Valor repetido.",
	calculo.MotivoObrigatorio:       "Campo obrigatório.",
	calculo.MotivoNaoPermitido:      "Este campo não vale com a opção escolhida.",
}

// mensagem devolve o texto de um motivo.
func mensagem(m calculo.MotivoInvalido) string {
	if s, ok := mensagensDosMotivos[m]; ok {
		return s
	}
	return mensagensDosMotivos[calculo.MotivoValorDesconhecido]
}

const mensagemTravado = "Não pode mudar depois da primeira avaliação do ano."

// Erros de domínio do perfil (contrato do M8, 10.2).
var (
	errDesatualizado = dominio.NovoErro(dominio.TipoConflito, "PERFIL_DESATUALIZADO",
		"Outra pessoa alterou o perfil antes de você. Recarregue e confira as mudanças.")
	errPeriodos = dominio.NovoErro(dominio.TipoRegraViolada, "PERIODOS_INVALIDOS",
		"Os períodos informados precisam ser os mesmos do ano letivo.")
	errSobreposicao = dominio.NovoErro(dominio.TipoRegraViolada, "FAIXAS_DE_SERIE_SOBREPOSTAS",
		"Dois ajustes cobrem a mesma série.")
	errModalidadeEmUso = dominio.NovoErro(dominio.TipoRegraViolada, "MODALIDADE_EM_USO",
		"Há períodos deste ano com uma modalidade que você tirou das permitidas.")
)

func erroTravado(campos []string) error {
	e := dominio.NovoErro(dominio.TipoRegraViolada, "PERFIL_TRAVADO",
		"Há itens que não podem mudar depois da primeira avaliação do ano.")
	for _, c := range campos {
		e = e.ComCampo(c, mensagemTravado)
	}
	return e
}

func erroTurmasSemSerie(n int) error {
	return dominio.NovoErro(dominio.TipoRegraViolada, "TURMAS_SEM_SERIE",
		fmt.Sprintf("Há %d turma(s) ativa(s) deste ano sem série. Informe a série de todas antes de criar ajustes por série.", n)).
		ComCampo("ajustesSerie", "Informe a série das turmas do ano.")
}

// mensagemDoCampo é a mensagem do motivo; para o tamanho do texto, traz o limite do campo: o
// nome do ajuste por série tem até 60 caracteres e o rótulo do conceito, até 40.
func mensagemDoCampo(campo string, m calculo.MotivoInvalido) string {
	if m == calculo.MotivoTamanho {
		if strings.HasSuffix(campo, ".nome") {
			return fmt.Sprintf("Use de 1 a %d caracteres.", maxNomeAjuste)
		}
		return "Use de 1 a 40 caracteres."
	}
	return mensagem(m)
}
