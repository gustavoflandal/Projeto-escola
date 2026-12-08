package calculo

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

// FormaConversao é a etapa 2 do cálculo: como o percentual de êxito vira nota na
// escala do perfil (ADR-0017; contrato do M8, 4.3).
type FormaConversao string

const (
	// ConversaoProporcional: nota = mínima + percentual × (máxima − mínima).
	ConversaoProporcional FormaConversao = "proporcional"
	// ConversaoTabela: nota da faixa de percentual que contém o percentual.
	ConversaoTabela FormaConversao = "tabela"
)

// FormaMediaFinal é a forma da média final dos períodos (D-59: sem "ultimo_periodo").
type FormaMediaFinal string

const (
	MediaFinalSimples   FormaMediaFinal = "simples"
	MediaFinalPonderada FormaMediaFinal = "ponderada"
)

// BaseAprovacao diz qual valor da média final é comparado com a nota de aprovação (D-42).
type BaseAprovacao string

const (
	BaseAprovacaoExibida BaseAprovacao = "exibida"
	BaseAprovacaoExata   BaseAprovacao = "exata"
)

// Expressao é a forma de exibir a nota: número, conceito ou os dois.
type Expressao string

const (
	ExpressaoNumero          Expressao = "numero"
	ExpressaoConceito        Expressao = "conceito"
	ExpressaoNumeroEConceito Expressao = "numero_e_conceito"
)

// ModoAjuste é o modo do ajuste da nota final pelo professor (D-43).
type ModoAjuste string

const (
	AjusteDesligado ModoAjuste = "desligado"
	AjusteLimitado  ModoAjuste = "limitado"
	AjusteLivre     ModoAjuste = "livre"
)

// FaixaConversao é uma faixa da tabela de conversão: a partir de PercentualDe
// (inclusivo), a nota é Nota. A faixa vai até o PercentualDe da seguinte (exclusivo);
// a última inclui 100%.
type FaixaConversao struct {
	PercentualDe decimal.Decimal // fração de 0 a 1, limite inferior inclusivo
	Nota         decimal.Decimal
}

// Conceito é o rótulo exibido a partir de uma nota exibida.
type Conceito struct {
	NotaDe decimal.Decimal // limite inferior inclusivo, sobre a nota exibida
	Rotulo string
}

// PerfilEfetivo é o perfil do ano já combinado com o ajuste da série da turma. O
// pacote recebe o perfil como valor e não sabe de onde ele veio (ADR-0017, 1b): o
// modelo Brasil é um dado do serviço de perfil, nunca uma constante daqui.
type PerfilEfetivo struct {
	EscalaMinima, EscalaMaxima decimal.Decimal
	Casas                      int32
	Conversao                  FormaConversao
	Faixas                     []FaixaConversao // ordenadas; vazias na proporcional
	Denominador                CriterioDenominador
	MediaAnual                 CriterioMedia
	MediaFinal                 FormaMediaFinal
	NotaAprovacao              decimal.Decimal
	BaseAprovacao              BaseAprovacao
	PermiteReprovacao          bool
	FrequenciaMinima           decimal.Decimal // em pontos percentuais (75,0)
	FaltaJustificadaConta      bool
	Expressao                  Expressao
	Conceitos                  []Conceito
	Ajuste                     ModoAjuste
	LimiteAjuste               *decimal.Decimal

	// Recuperação do período (M9b; contrato do M9, 3.9 e 5.3). "" e 0 valem o padrão
	// (nenhuma, todos, pesos 1 e 1): os perfis montados à mão antes do M9b continuam válidos.
	Recuperacao              FormaRecuperacao
	TetoRecuperacao          *decimal.Decimal // opcional; só com substitutiva e media
	PesoPeriodoRecuperacao   int              // 1 a 10; 0 vale 1 (PesoEfetivo)
	PesoRecuperacao          int              // 1 a 10; 0 vale 1 (PesoEfetivo)
	ElegibilidadeRecuperacao ElegibilidadeRecuperacao

	// Exame final (M9b; contrato do M9, 3.10 e 5.4). "" e 0 valem o padrão (sem exame,
	// nota_do_exame, pesos 1 e 1).
	ExameOportunidades int              // 0 (sem exame) a 3
	ExameNotaFinal     FormaNotaExame   // "" vale nota_do_exame
	ExameNotaAprovacao *decimal.Decimal // opcional; nota_do_exame e media_com_exame; nil = NotaAprovacao
	ExamePesoMedia     int              // 1 a 10; 0 vale 1 (PesoEfetivo)
	ExamePesoExame     int              // 1 a 10; 0 vale 1 (PesoEfetivo)
}

// MotivoInvalido é o código estável de uma invariante quebrada do perfil. O serviço
// o traduz em mensagem pelo dicionário do idioma da escola; o pacote não tem texto.
type MotivoInvalido string

const (
	MotivoValorDesconhecido MotivoInvalido = "valor_desconhecido" // fora da enumeração
	MotivoForaDoIntervalo   MotivoInvalido = "fora_do_intervalo"  // fora dos limites fixos do contrato
	MotivoForaDaEscala      MotivoInvalido = "fora_da_escala"     // fora de [mínima, máxima]
	MotivoCasasDemais       MotivoInvalido = "casas_demais"       // mais casas que o permitido
	MotivoQuantidade        MotivoInvalido = "quantidade_invalida"
	MotivoInicioInvalido    MotivoInvalido = "inicio_invalido" // primeira faixa sem 0%, primeiro conceito sem a mínima
	MotivoForaDeOrdem       MotivoInvalido = "fora_de_ordem"   // não estritamente crescente
	MotivoTamanho           MotivoInvalido = "tamanho_invalido"
	MotivoRepetido          MotivoInvalido = "repetido"
	MotivoObrigatorio       MotivoInvalido = "obrigatorio"
	MotivoNaoPermitido      MotivoInvalido = "nao_permitido"
	// MotivoForaDaTabela: na conversão por tabela, o teto da recuperação não é a nota de
	// nenhuma faixa (M9b; contrato do M9, 3.9, item 3).
	MotivoForaDaTabela MotivoInvalido = "fora_da_tabela"
)

// ErroCampo é uma invariante quebrada num campo do perfil. Campo usa o caminho do
// corpo da API, com índices a partir de zero: "conversao.faixas.2.nota" (contrato do
// M8, 10.2).
type ErroCampo struct {
	Campo  string
	Motivo MotivoInvalido
}

func (e ErroCampo) Error() string { return e.Campo + ": " + string(e.Motivo) }

// Limites fixos da validação do perfil (contrato do M8, 10.2). Não são critérios de
// cálculo: são os limites do que um perfil pode configurar.
const (
	maxCasasDecimais     = 2
	minFaixas, maxFaixas = 2, 20
	// casasPercentualDe: até 2 casas em pontos percentuais = 4 casas na fração 0–1.
	casasPercentualDe          = 4
	minConceitos, maxConceitos = 2, 10
	maxRotulo                  = 40
)

var (
	zero = decimal.Zero
	um   = decimal.NewFromInt(1)
	cem  = decimal.NewFromInt(100)
)

// Validar confere as invariantes do perfil efetivo (contrato do M8, 10.2) e devolve
// um erro por campo, no máximo. O serviço chama antes de gravar; o cálculo assume um
// perfil válido. Os itens que só existem no corpo da API (períodos e ajustes por
// série) são validados pelo serviço.
//
// Com a escala inválida, as conferências relativas a ela (dentro da escala, primeiro
// conceito na mínima, limite do ajuste até a amplitude) não são feitas; com as casas
// inválidas, a conferência de casas dos valores também não. Assim o erro aparece uma
// vez, no campo que o causou.
func (p PerfilEfetivo) Validar() []ErroCampo {
	v := &validacao{}

	casasValidas := p.Casas >= 0 && p.Casas <= maxCasasDecimais
	if !casasValidas {
		v.erro("escala.casasDecimais", MotivoForaDoIntervalo)
	}
	if p.EscalaMinima.LessThan(zero) {
		v.erro("escala.minima", MotivoForaDoIntervalo)
	}
	if p.EscalaMaxima.GreaterThan(cem) || !p.EscalaMinima.LessThan(p.EscalaMaxima) {
		v.erro("escala.maxima", MotivoForaDoIntervalo)
	}
	escalaValida := !v.tem("escala.minima") && !v.tem("escala.maxima")

	// casas confere as casas de um valor da escala, se as casas do perfil são válidas.
	casas := func(campo string, d decimal.Decimal) {
		if casasValidas && temMaisCasas(d, p.Casas) {
			v.erro(campo, MotivoCasasDemais)
		}
	}
	// naEscala confere se um valor está em [mínima, máxima], se a escala é válida.
	naEscala := func(campo string, d decimal.Decimal) {
		if escalaValida && (d.LessThan(p.EscalaMinima) || d.GreaterThan(p.EscalaMaxima)) {
			v.erro(campo, MotivoForaDaEscala)
		}
	}
	casas("escala.minima", p.EscalaMinima)
	casas("escala.maxima", p.EscalaMaxima)

	switch p.Conversao {
	case ConversaoProporcional:
		if len(p.Faixas) > 0 {
			v.erro("conversao.faixas", MotivoNaoPermitido)
		}
	case ConversaoTabela:
		p.validarFaixas(v, casas, naEscala)
	default:
		v.erro("conversao.forma", MotivoValorDesconhecido)
	}

	if p.Denominador != CriterioCadastrados && p.Denominador != CriterioAvaliados {
		v.erro("criterioDenominador", MotivoValorDesconhecido)
	}
	if p.MediaAnual != CriterioMediaExata && p.MediaAnual != CriterioMediaArredondada {
		v.erro("criterioMediaAnual", MotivoValorDesconhecido)
	}
	if p.MediaFinal != MediaFinalSimples && p.MediaFinal != MediaFinalPonderada {
		v.erro("mediaFinal", MotivoValorDesconhecido)
	}

	naEscala("aprovacao.nota", p.NotaAprovacao)
	casas("aprovacao.nota", p.NotaAprovacao)
	if p.BaseAprovacao != BaseAprovacaoExibida && p.BaseAprovacao != BaseAprovacaoExata {
		v.erro("aprovacao.base", MotivoValorDesconhecido)
	}

	if p.FrequenciaMinima.LessThan(zero) || p.FrequenciaMinima.GreaterThan(cem) {
		v.erro("frequencia.minima", MotivoForaDoIntervalo)
	}
	if temMaisCasas(p.FrequenciaMinima, CasasFrequencia) {
		v.erro("frequencia.minima", MotivoCasasDemais)
	}

	switch p.Expressao {
	case ExpressaoNumero:
	case ExpressaoConceito, ExpressaoNumeroEConceito:
		p.validarConceitos(v, escalaValida, casas, naEscala)
	default:
		v.erro("expressao.forma", MotivoValorDesconhecido)
	}

	p.validarAjuste(v, escalaValida, casas)
	p.validarRecuperacao(v, casas, naEscala)
	p.validarExame(v, casas, naEscala)
	return v.erros
}

// validarFaixas confere a tabela: de 2 a 20 faixas; a primeira em 0%; percentuais
// estritamente crescentes, até 100% e com até 2 casas em pontos percentuais; notas
// dentro da escala, nas casas do perfil e estritamente crescentes.
func (p PerfilEfetivo) validarFaixas(v *validacao, casas, naEscala func(string, decimal.Decimal)) {
	if len(p.Faixas) < minFaixas || len(p.Faixas) > maxFaixas {
		v.erro("conversao.faixas", MotivoQuantidade)
	}
	for i, f := range p.Faixas {
		campoPct := campoIndexado("conversao.faixas", i, "percentualDe")
		switch {
		case i == 0 && !f.PercentualDe.IsZero():
			v.erro(campoPct, MotivoInicioInvalido)
		case i > 0 && !f.PercentualDe.GreaterThan(p.Faixas[i-1].PercentualDe):
			v.erro(campoPct, MotivoForaDeOrdem)
		}
		if f.PercentualDe.GreaterThan(um) {
			v.erro(campoPct, MotivoForaDoIntervalo)
		}
		if temMaisCasas(f.PercentualDe, casasPercentualDe) {
			v.erro(campoPct, MotivoCasasDemais)
		}

		campoNota := campoIndexado("conversao.faixas", i, "nota")
		naEscala(campoNota, f.Nota)
		casas(campoNota, f.Nota)
		if i > 0 && !f.Nota.GreaterThan(p.Faixas[i-1].Nota) {
			v.erro(campoNota, MotivoForaDeOrdem)
		}
	}
}

// validarConceitos confere os conceitos de uma expressão com conceito: de 2 a 10; o
// primeiro na mínima da escala; notas estritamente crescentes, dentro da escala e nas
// casas do perfil; rótulos de 1 a 40 caracteres, sem repetição.
func (p PerfilEfetivo) validarConceitos(v *validacao, escalaValida bool, casas, naEscala func(string, decimal.Decimal)) {
	if len(p.Conceitos) < minConceitos || len(p.Conceitos) > maxConceitos {
		v.erro("expressao.conceitos", MotivoQuantidade)
	}
	rotulos := map[string]bool{}
	for i, c := range p.Conceitos {
		campoNota := campoIndexado("expressao.conceitos", i, "notaDe")
		switch {
		case i == 0 && escalaValida && !c.NotaDe.Equal(p.EscalaMinima):
			v.erro(campoNota, MotivoInicioInvalido)
		case i > 0 && !c.NotaDe.GreaterThan(p.Conceitos[i-1].NotaDe):
			v.erro(campoNota, MotivoForaDeOrdem)
		}
		naEscala(campoNota, c.NotaDe)
		casas(campoNota, c.NotaDe)

		campoRotulo := campoIndexado("expressao.conceitos", i, "rotulo")
		rotulo := strings.TrimSpace(c.Rotulo)
		if n := utf8.RuneCountInString(rotulo); n < 1 || n > maxRotulo {
			v.erro(campoRotulo, MotivoTamanho)
		}
		if rotulos[rotulo] {
			v.erro(campoRotulo, MotivoRepetido)
		}
		rotulos[rotulo] = true
	}
}

// validarAjuste confere o ajuste da nota final: limitado exige limite > 0, até a
// amplitude da escala e nas casas do perfil; os outros modos não têm limite.
func (p PerfilEfetivo) validarAjuste(v *validacao, escalaValida bool, casas func(string, decimal.Decimal)) {
	switch p.Ajuste {
	case AjusteLimitado:
		if p.LimiteAjuste == nil {
			v.erro("ajusteNotaFinal.limite", MotivoObrigatorio)
			return
		}
		l := *p.LimiteAjuste
		if !l.GreaterThan(zero) || (escalaValida && l.GreaterThan(p.EscalaMaxima.Sub(p.EscalaMinima))) {
			v.erro("ajusteNotaFinal.limite", MotivoForaDoIntervalo)
		}
		casas("ajusteNotaFinal.limite", l)
	case AjusteDesligado, AjusteLivre:
		if p.LimiteAjuste != nil {
			v.erro("ajusteNotaFinal.limite", MotivoNaoPermitido)
		}
	default:
		v.erro("ajusteNotaFinal.modo", MotivoValorDesconhecido)
	}
}

// validacao acumula os erros, no máximo um por campo (o primeiro encontrado).
type validacao struct {
	erros []ErroCampo
}

func (v *validacao) tem(campo string) bool {
	for _, e := range v.erros {
		if e.Campo == campo {
			return true
		}
	}
	return false
}

func (v *validacao) erro(campo string, motivo MotivoInvalido) {
	if !v.tem(campo) {
		v.erros = append(v.erros, ErroCampo{Campo: campo, Motivo: motivo})
	}
}

// campoIndexado monta o caminho de um item de lista: "conversao.faixas.2.nota".
func campoIndexado(lista string, i int, campo string) string {
	return lista + "." + strconv.Itoa(i) + "." + campo
}

// temMaisCasas diz se d tem casas decimais significativas além de casas (6,0 tem 0).
func temMaisCasas(d decimal.Decimal, casas int32) bool {
	return !d.Equal(d.Truncate(casas))
}

// Limites fixos dos blocos do M9b (contrato do M9, 5.3).
const (
	pesoMinimo, pesoMaximo = 1, 10
	maxExameOportunidades  = 3
)

// validarRecuperacao confere o bloco da recuperação (contrato do M9, 5.3), um erro por campo,
// com "" e 0 valendo o padrão. O teto vale com substitutiva e media: dentro da escala, nas casas
// do perfil e, na tabela, igual à nota de uma faixa; os pesos diferentes de 1 e 1 só na media;
// abaixo_da_aprovacao só com uma forma diferente de nenhuma.
func (p PerfilEfetivo) validarRecuperacao(v *validacao, casas, naEscala func(string, decimal.Decimal)) {
	forma := formaDaRecuperacao(p)
	switch forma {
	case RecuperacaoNenhuma, RecuperacaoSubstitutiva, RecuperacaoParalela, RecuperacaoMedia:
	default:
		v.erro("recuperacao.periodo", MotivoValorDesconhecido)
	}

	if t := p.TetoRecuperacao; t != nil {
		if !temEtapaPropria(p) {
			v.erro("recuperacao.teto", MotivoNaoPermitido)
		}
		naEscala("recuperacao.teto", *t)
		casas("recuperacao.teto", *t)
		if p.Conversao == ConversaoTabela && !p.temNotaDeFaixa(*t) {
			v.erro("recuperacao.teto", MotivoForaDaTabela)
		}
	}

	v.peso("recuperacao.pesos.periodo", p.PesoPeriodoRecuperacao, forma == RecuperacaoMedia)
	v.peso("recuperacao.pesos.recuperacao", p.PesoRecuperacao, forma == RecuperacaoMedia)

	switch p.ElegibilidadeRecuperacao {
	case "", RecuperacaoTodos:
	case RecuperacaoAbaixoDaAprovacao:
		if forma == RecuperacaoNenhuma {
			v.erro("recuperacao.elegibilidade", MotivoNaoPermitido)
		}
	default:
		v.erro("recuperacao.elegibilidade", MotivoValorDesconhecido)
	}
}

// validarExame confere o bloco do exame final (contrato do M9, 5.3): de 0 a 3 oportunidades; a
// forma da nota final; a nota própria (nota_do_exame e media_com_exame) dentro da escala e nas
// casas do perfil; os pesos diferentes de 1 e 1 só na media_com_exame.
func (p PerfilEfetivo) validarExame(v *validacao, casas, naEscala func(string, decimal.Decimal)) {
	if p.ExameOportunidades < 0 || p.ExameOportunidades > maxExameOportunidades {
		v.erro("exame.oportunidades", MotivoForaDoIntervalo)
	}
	forma := formaDoExame(p)
	switch forma {
	case ExameNotaDoExame, ExameMediaComExame, ExameLimitadaAAprovacao:
	default:
		v.erro("exame.notaFinal", MotivoValorDesconhecido)
	}
	if n := p.ExameNotaAprovacao; n != nil {
		if forma == ExameLimitadaAAprovacao {
			v.erro("exame.notaAprovacao", MotivoNaoPermitido)
		}
		naEscala("exame.notaAprovacao", *n)
		casas("exame.notaAprovacao", *n)
	}
	v.peso("exame.pesos.media", p.ExamePesoMedia, forma == ExameMediaComExame)
	v.peso("exame.pesos.exame", p.ExamePesoExame, forma == ExameMediaComExame)
}

// temNotaDeFaixa diz se algum valor é a nota de uma faixa da tabela de conversão.
func (p PerfilEfetivo) temNotaDeFaixa(nota decimal.Decimal) bool {
	for _, f := range p.Faixas {
		if f.Nota.Equal(nota) {
			return true
		}
	}
	return false
}

// peso confere um peso do M9b: 0 vale 1 (PesoEfetivo); de 1 a 10; e diferente de 1 só onde
// permitido (a media da recuperação, a media_com_exame do exame).
func (v *validacao) peso(campo string, peso int, diferentePermitido bool) {
	efetivo := PesoEfetivo(peso)
	switch {
	case efetivo < pesoMinimo || efetivo > pesoMaximo:
		v.erro(campo, MotivoForaDoIntervalo)
	case efetivo != 1 && !diferentePermitido:
		v.erro(campo, MotivoNaoPermitido)
	}
}
