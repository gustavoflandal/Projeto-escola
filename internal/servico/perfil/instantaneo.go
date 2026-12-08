package perfil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/shopspring/decimal"

	"alcance/internal/servico/calculo"
)

// Formatos do instantâneo (contrato do M8, 3.5; contrato do M9, 4.2). O formato 1 é o do M8 e do
// M9a; o formato 2 acrescenta os dez itens do M9b (recuperação e exame). Um perfil com os dez
// itens no padrão continua no formato 1, byte a byte o de antes do M9b: os instantâneos
// gravados e o do modelo Brasil não mudam.
const (
	formatoInstantaneo  = 1
	formatoInstantaneo2 = 2
)

// marshal é substituível só nos testes, para exercitar o erro de codificação.
var marshal = json.Marshal

// instantaneo é o formato 1: uma chave por campo de calculo.PerfilEfetivo. A ordem dos
// campos fixa a ordem das chaves na saída. Decimais vão como string canônica (sem zeros
// à direita), e os percentuais das faixas em pontos percentuais, como no banco.
type instantaneo struct {
	Formato               int                   `json:"formato"`
	EscalaMinima          string                `json:"escalaMinima"`
	EscalaMaxima          string                `json:"escalaMaxima"`
	Casas                 int32                 `json:"casas"`
	Conversao             string                `json:"conversao"`
	Faixas                []faixaInstantanea    `json:"faixas"`
	Denominador           string                `json:"denominador"`
	MediaAnual            string                `json:"mediaAnual"`
	MediaFinal            string                `json:"mediaFinal"`
	NotaAprovacao         string                `json:"notaAprovacao"`
	BaseAprovacao         string                `json:"baseAprovacao"`
	PermiteReprovacao     bool                  `json:"permiteReprovacao"`
	FrequenciaMinima      string                `json:"frequenciaMinima"`
	FaltaJustificadaConta bool                  `json:"faltaJustificadaConta"`
	Expressao             string                `json:"expressao"`
	Conceitos             []conceitoInstantaneo `json:"conceitos"`
	Ajuste                string                `json:"ajuste"`
	LimiteAjuste          *string               `json:"limiteAjuste"`
}

// instantaneo2 é o formato 2: o formato 1 com "formato":2 e os dez campos do M9b no fim, na
// ordem do contrato (4.2). Teto e nota própria nulos vão como null.
type instantaneo2 struct {
	instantaneo
	RecuperacaoPeriodo         string  `json:"recuperacaoPeriodo"`
	RecuperacaoTeto            *string `json:"recuperacaoTeto"`
	RecuperacaoPesoPeriodo     int     `json:"recuperacaoPesoPeriodo"`
	RecuperacaoPesoRecuperacao int     `json:"recuperacaoPesoRecuperacao"`
	RecuperacaoElegibilidade   string  `json:"recuperacaoElegibilidade"`
	ExameOportunidades         int     `json:"exameOportunidades"`
	ExameNotaFinal             string  `json:"exameNotaFinal"`
	ExameNotaAprovacao         *string `json:"exameNotaAprovacao"`
	ExamePesoMedia             int     `json:"examePesoMedia"`
	ExamePesoExame             int     `json:"examePesoExame"`
}

type faixaInstantanea struct {
	PercentualDe string `json:"percentualDe"`
	Nota         string `json:"nota"`
}

type conceitoInstantaneo struct {
	NotaDe string `json:"notaDe"`
	Rotulo string `json:"rotulo"`
}

// foraDoPadraoM9b diz se algum dos dez itens do M9b sai do padrão (nenhuma, todos, pesos 1 e 1,
// sem exame, nota_do_exame, sem teto nem nota própria). "" e peso 0 contam como o padrão
// (calculo.PesoEfetivo); é o que decide o formato do instantâneo.
func foraDoPadraoM9b(e calculo.PerfilEfetivo) bool {
	return (e.Recuperacao != "" && e.Recuperacao != calculo.RecuperacaoNenhuma) ||
		e.TetoRecuperacao != nil ||
		calculo.PesoEfetivo(e.PesoPeriodoRecuperacao) != 1 || calculo.PesoEfetivo(e.PesoRecuperacao) != 1 ||
		(e.ElegibilidadeRecuperacao != "" && e.ElegibilidadeRecuperacao != calculo.RecuperacaoTodos) ||
		e.ExameOportunidades != 0 ||
		(e.ExameNotaFinal != "" && e.ExameNotaFinal != calculo.ExameNotaDoExame) ||
		e.ExameNotaAprovacao != nil ||
		calculo.PesoEfetivo(e.ExamePesoMedia) != 1 || calculo.PesoEfetivo(e.ExamePesoExame) != 1
}

// textoOpcional é a string canônica de um decimal opcional; nil vira nil (null no JSON).
func textoOpcional(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}

// ouPadrao devolve s, ou o padrão se s é vazio ("" vale o padrão nos códigos do M9b).
func ouPadrao(s, padrao string) string {
	if s == "" {
		return padrao
	}
	return s
}

// CodificarInstantaneo grava o perfil efetivo: no formato 1, se os dez itens do M9b estão no
// padrão, e no formato 2 (com os dez itens, o peso 0 gravado como 1) se algum sai dele. A saída
// é determinística: mesmas chaves, na mesma ordem, e decimais na forma canônica
// (decimal.String).
func CodificarInstantaneo(e calculo.PerfilEfetivo) ([]byte, error) {
	i := instantaneo{
		Formato:               formatoInstantaneo,
		EscalaMinima:          e.EscalaMinima.String(),
		EscalaMaxima:          e.EscalaMaxima.String(),
		Casas:                 e.Casas,
		Conversao:             string(e.Conversao),
		Faixas:                make([]faixaInstantanea, len(e.Faixas)),
		Denominador:           string(e.Denominador),
		MediaAnual:            string(e.MediaAnual),
		MediaFinal:            string(e.MediaFinal),
		NotaAprovacao:         e.NotaAprovacao.String(),
		BaseAprovacao:         string(e.BaseAprovacao),
		PermiteReprovacao:     e.PermiteReprovacao,
		FrequenciaMinima:      e.FrequenciaMinima.String(),
		FaltaJustificadaConta: e.FaltaJustificadaConta,
		Expressao:             string(e.Expressao),
		Conceitos:             make([]conceitoInstantaneo, len(e.Conceitos)),
		Ajuste:                string(e.Ajuste),
	}
	for k, f := range e.Faixas {
		// fração (0 a 1) do cálculo para pontos percentuais do formato
		i.Faixas[k] = faixaInstantanea{PercentualDe: f.PercentualDe.Shift(2).String(), Nota: f.Nota.String()}
	}
	for k, c := range e.Conceitos {
		i.Conceitos[k] = conceitoInstantaneo{NotaDe: c.NotaDe.String(), Rotulo: c.Rotulo}
	}
	if e.LimiteAjuste != nil {
		l := e.LimiteAjuste.String()
		i.LimiteAjuste = &l
	}
	var destino any = i
	if foraDoPadraoM9b(e) {
		i.Formato = formatoInstantaneo2
		destino = instantaneo2{
			instantaneo:                i,
			RecuperacaoPeriodo:         ouPadrao(string(e.Recuperacao), string(calculo.RecuperacaoNenhuma)),
			RecuperacaoTeto:            textoOpcional(e.TetoRecuperacao),
			RecuperacaoPesoPeriodo:     calculo.PesoEfetivo(e.PesoPeriodoRecuperacao),
			RecuperacaoPesoRecuperacao: calculo.PesoEfetivo(e.PesoRecuperacao),
			RecuperacaoElegibilidade:   ouPadrao(string(e.ElegibilidadeRecuperacao), string(calculo.RecuperacaoTodos)),
			ExameOportunidades:         e.ExameOportunidades,
			ExameNotaFinal:             ouPadrao(string(e.ExameNotaFinal), string(calculo.ExameNotaDoExame)),
			ExameNotaAprovacao:         textoOpcional(e.ExameNotaAprovacao),
			ExamePesoMedia:             calculo.PesoEfetivo(e.ExamePesoMedia),
			ExamePesoExame:             calculo.PesoEfetivo(e.ExamePesoExame),
		}
	}
	raw, err := marshal(destino)
	if err != nil {
		return nil, fmt.Errorf("codificar instantâneo do perfil: %w", err)
	}
	return raw, nil
}

// DecodificarInstantaneo lê os formatos 1 e 2 de volta no perfil efetivo, sem perda; o formato 1
// vale com os dez itens do M9b no padrão (RN-05: os fechamentos de antes do M9b). Recusa
// formato desconhecido, chave desconhecida e decimal malformado.
func DecodificarInstantaneo(raw []byte) (calculo.PerfilEfetivo, error) {
	var i instantaneo2
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&i); err != nil {
		return calculo.PerfilEfetivo{}, fmt.Errorf("ler instantâneo do perfil: %w", err)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return calculo.PerfilEfetivo{}, errors.New("ler instantâneo do perfil: conteúdo depois do objeto")
	}
	if err := exigirChaves(raw, i.Formato); err != nil {
		return calculo.PerfilEfetivo{}, fmt.Errorf("ler instantâneo do perfil: %w", err)
	}
	if i.Formato != formatoInstantaneo && i.Formato != formatoInstantaneo2 {
		return calculo.PerfilEfetivo{}, fmt.Errorf("ler instantâneo do perfil: formato %d desconhecido", i.Formato)
	}

	l := leitor{}
	e := calculo.PerfilEfetivo{
		EscalaMinima:          l.decimal("escalaMinima", i.EscalaMinima),
		EscalaMaxima:          l.decimal("escalaMaxima", i.EscalaMaxima),
		Casas:                 i.Casas,
		Conversao:             calculo.FormaConversao(i.Conversao),
		Denominador:           calculo.CriterioDenominador(i.Denominador),
		MediaAnual:            calculo.CriterioMedia(i.MediaAnual),
		MediaFinal:            calculo.FormaMediaFinal(i.MediaFinal),
		NotaAprovacao:         l.decimal("notaAprovacao", i.NotaAprovacao),
		BaseAprovacao:         calculo.BaseAprovacao(i.BaseAprovacao),
		PermiteReprovacao:     i.PermiteReprovacao,
		FrequenciaMinima:      l.decimal("frequenciaMinima", i.FrequenciaMinima),
		FaltaJustificadaConta: i.FaltaJustificadaConta,
		Expressao:             calculo.Expressao(i.Expressao),
		Ajuste:                calculo.ModoAjuste(i.Ajuste),
	}
	if len(i.Faixas) > 0 {
		e.Faixas = make([]calculo.FaixaConversao, len(i.Faixas))
	}
	for k, f := range i.Faixas {
		e.Faixas[k] = calculo.FaixaConversao{
			PercentualDe: l.decimal("faixas.percentualDe", f.PercentualDe).Shift(-2),
			Nota:         l.decimal("faixas.nota", f.Nota),
		}
	}
	if len(i.Conceitos) > 0 {
		e.Conceitos = make([]calculo.Conceito, len(i.Conceitos))
	}
	for k, c := range i.Conceitos {
		e.Conceitos[k] = calculo.Conceito{NotaDe: l.decimal("conceitos.notaDe", c.NotaDe), Rotulo: c.Rotulo}
	}
	if i.LimiteAjuste != nil {
		v := l.decimal("limiteAjuste", *i.LimiteAjuste)
		e.LimiteAjuste = &v
	}
	l.m9b(&e, i)
	if l.err != nil {
		return calculo.PerfilEfetivo{}, fmt.Errorf("ler instantâneo do perfil: %w", l.err)
	}
	// O instantâneo congela um período fechado (RN-05): um valor fora das enumerações ou
	// das invariantes do perfil é erro, e não um valor-padrão silencioso.
	if erros := e.Validar(); len(erros) > 0 {
		return calculo.PerfilEfetivo{}, fmt.Errorf("ler instantâneo do perfil: perfil inválido: %w", erros[0])
	}
	return e, nil
}

var (
	chavesInstantaneo = []string{"formato", "escalaMinima", "escalaMaxima", "casas", "conversao", "faixas",
		"denominador", "mediaAnual", "mediaFinal", "notaAprovacao", "baseAprovacao", "permiteReprovacao",
		"frequenciaMinima", "faltaJustificadaConta", "expressao", "conceitos", "ajuste", "limiteAjuste"}
	// chavesM9b são as dez chaves que o formato 2 acrescenta; o formato 1 não pode tê-las.
	chavesM9b = []string{"recuperacaoPeriodo", "recuperacaoTeto", "recuperacaoPesoPeriodo", "recuperacaoPesoRecuperacao",
		"recuperacaoElegibilidade", "exameOportunidades", "exameNotaFinal", "exameNotaAprovacao", "examePesoMedia", "examePesoExame"}
	chavesFaixa    = []string{"percentualDe", "nota"}
	chavesConceito = []string{"notaDe", "rotulo"}
)

// exigirChaves confere que todas as chaves do formato existem (as do formato 1 e, no 2, as dez
// do M9b, que o 1 não pode ter), inclusive dentro de
// faixas e conceitos. O encoding/json deixaria as ausentes com o valor zero, e um
// instantâneo sem "permiteReprovacao" passaria a "não reprova".
//
// O JSON já foi lido na struct tipada, então os erros de tipo aqui não acontecem; um
// resultado vazio (objeto ou lista nulos) cai nas conferências de chave e de lista.
func exigirChaves(raw []byte, formato int) error {
	var topo map[string]json.RawMessage
	_ = json.Unmarshal(raw, &topo)
	if err := temChaves("", topo, chavesInstantaneo); err != nil {
		return err
	}
	if err := chavesDoM9b(topo, formato); err != nil {
		return err
	}
	for lista, chaves := range map[string][]string{"faixas": chavesFaixa, "conceitos": chavesConceito} {
		var itens []map[string]json.RawMessage
		_ = json.Unmarshal(topo[lista], &itens)
		if itens == nil {
			return fmt.Errorf("%s: deve ser uma lista", lista)
		}
		for k, item := range itens {
			if err := temChaves(fmt.Sprintf("%s.%d.", lista, k), item, chaves); err != nil {
				return err
			}
		}
	}
	return nil
}

func temChaves(prefixo string, objeto map[string]json.RawMessage, chaves []string) error {
	for _, c := range chaves {
		if _, ok := objeto[c]; !ok {
			return fmt.Errorf("chave %s%s ausente", prefixo, c)
		}
	}
	return nil
}

// leitor lê decimais em texto e guarda o primeiro erro.
type leitor struct{ err error }

func (l *leitor) decimal(campo, s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil && l.err == nil {
		l.err = fmt.Errorf("%s: %w", campo, err)
	}
	return d
}

// m9b preenche os dez itens do M9b: os valores do formato 2 ou, no formato 1, o padrão
// explícito (nenhuma, todos, sem exame, pesos 1 e 1), como o modelo Brasil os traz.
func (l *leitor) m9b(e *calculo.PerfilEfetivo, i instantaneo2) {
	if i.Formato == formatoInstantaneo {
		e.Recuperacao, e.ElegibilidadeRecuperacao = calculo.RecuperacaoNenhuma, calculo.RecuperacaoTodos
		e.PesoPeriodoRecuperacao, e.PesoRecuperacao = 1, 1
		e.ExameNotaFinal = calculo.ExameNotaDoExame
		e.ExamePesoMedia, e.ExamePesoExame = 1, 1
		return
	}
	e.Recuperacao = calculo.FormaRecuperacao(i.RecuperacaoPeriodo)
	e.PesoPeriodoRecuperacao, e.PesoRecuperacao = i.RecuperacaoPesoPeriodo, i.RecuperacaoPesoRecuperacao
	e.ElegibilidadeRecuperacao = calculo.ElegibilidadeRecuperacao(i.RecuperacaoElegibilidade)
	e.ExameOportunidades = i.ExameOportunidades
	e.ExameNotaFinal = calculo.FormaNotaExame(i.ExameNotaFinal)
	e.ExamePesoMedia, e.ExamePesoExame = i.ExamePesoMedia, i.ExamePesoExame
	if i.RecuperacaoTeto != nil {
		v := l.decimal("recuperacaoTeto", *i.RecuperacaoTeto)
		e.TetoRecuperacao = &v
	}
	if i.ExameNotaAprovacao != nil {
		v := l.decimal("exameNotaAprovacao", *i.ExameNotaAprovacao)
		e.ExameNotaAprovacao = &v
	}
}

// chavesDoM9b exige as dez chaves do M9b no formato 2 e recusa qualquer uma delas no formato 1.
func chavesDoM9b(topo map[string]json.RawMessage, formato int) error {
	switch formato {
	case formatoInstantaneo2:
		return temChaves("", topo, chavesM9b)
	case formatoInstantaneo:
		for _, c := range chavesM9b {
			if _, ok := topo[c]; ok {
				return fmt.Errorf("chave %s não existe no formato 1", c)
			}
		}
	}
	return nil
}
