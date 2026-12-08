package perfilavaliacao

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Numero é um decimal que vai e volta no JSON como número (contrato do M8, 10.2); vive no domínio.
type Numero = dominio.Numero

// NovoNumero embrulha um decimal.
func NovoNumero(d decimal.Decimal) *Numero { return dominio.NovoNumero(d) }

// Escala é a escala de notas do perfil (10.2).
type Escala struct {
	Minima        *Numero `json:"minima"`
	Maxima        *Numero `json:"maxima"`
	CasasDecimais *int    `json:"casasDecimais"`
}

// FaixaDTO é uma faixa da tabela de conversão: percentual em pontos percentuais.
type FaixaDTO struct {
	PercentualDe Numero `json:"percentualDe"`
	Nota         Numero `json:"nota"`
}

// Conversao é a forma de converter o percentual de êxito em nota.
type Conversao struct {
	Forma  string     `json:"forma"`
	Faixas []FaixaDTO `json:"faixas"`
}

// PeriodoPeso é o peso de um período na média final ponderada.
type PeriodoPeso struct {
	Numero int    `json:"numero"`
	Peso   Numero `json:"peso"`
}

// Aprovacao agrupa os itens de aprovação. No ajuste por série, item nulo herda do ano.
type Aprovacao struct {
	Nota              *Numero `json:"nota"`
	Base              *string `json:"base"`
	PermiteReprovacao *bool   `json:"permiteReprovacao"`
}

// Frequencia agrupa os itens de frequência (do ano inteiro; ajuste por série não os muda).
type Frequencia struct {
	Minima                *Numero `json:"minima"`
	FaltaJustificadaConta *bool   `json:"faltaJustificadaConta"`
}

// ConceitoDTO é um conceito: a partir de qual nota exibida vale o rótulo.
type ConceitoDTO struct {
	NotaDe Numero `json:"notaDe"`
	Rotulo string `json:"rotulo"`
}

// Expressao é a forma de exibir a nota. No ajuste por série, Forma nula herda e Conceitos nulo
// herda; Conceitos vazio ("[]") substitui a lista do ano por uma lista vazia.
type Expressao struct {
	Forma     *string       `json:"forma"`
	Conceitos []ConceitoDTO `json:"conceitos"`
}

// AjusteNotaFinal é o modo do ajuste da nota final pelo professor (D-43) e o seu limite.
type AjusteNotaFinal struct {
	Modo   *string `json:"modo"`
	Limite *Numero `json:"limite"`
}

// PesosMistaDTO são os pesos padrão da mista (0,01 a 0,99, duas casas, somam 1), em número como a
// configuração do perfil (contrato do M9, 9.2).
type PesosMistaDTO struct {
	Objetivos *Numero `json:"objetivos"`
	Notas     *Numero `json:"notas"`
}

// ModalidadesDTO são as modalidades do perfil (M9a): as permitidas, a padrão e os pesos padrão da
// mista. Ausente no corpo do PUT, mantém o que está gravado.
type ModalidadesDTO struct {
	Permitidas []string      `json:"permitidas"`
	Padrao     string        `json:"padrao"`
	PesosMista PesosMistaDTO `json:"pesosMista"`
}

// PesosRecuperacaoDTO são os pesos da recuperação do tipo "média" (inteiros de 1 a 10, D-98 b). Ponteiro: o 0 explícito
// no corpo é recusado (400 fora_do_intervalo), e o ausente vale 1.
type PesosRecuperacaoDTO struct {
	Periodo     *int `json:"periodo"`
	Recuperacao *int `json:"recuperacao"`
}

// RecuperacaoDTO é o bloco da recuperação do período (M9b, contrato do M9, 9.2). Ausente no corpo do PUT, mantém o que
// está gravado; no ajuste por série, nulo herda o bloco do ano, e presente o substitui inteiro. Teto nulo num bloco
// presente é "sem teto".
type RecuperacaoDTO struct {
	Periodo       *string              `json:"periodo"`
	Teto          *Numero              `json:"teto"`
	Pesos         *PesosRecuperacaoDTO `json:"pesos"`
	Elegibilidade *string              `json:"elegibilidade"`
}

// PesosExameDTO são os pesos da média com o exame (inteiros de 1 a 10, D-98 b).
type PesosExameDTO struct {
	Media *int `json:"media"`
	Exame *int `json:"exame"`
}

// ExameDTO é o bloco do exame final (M9b, contrato do M9, 9.2). Mesma regra de ausência e de herança da recuperação;
// notaAprovacao nula num bloco presente é "a aprovação do ano".
type ExameDTO struct {
	Oportunidades *int           `json:"oportunidades"`
	NotaFinal     *string        `json:"notaFinal"`
	NotaAprovacao *Numero        `json:"notaAprovacao"`
	Pesos         *PesosExameDTO `json:"pesos"`
}

// AjusteSerieDTO é o ajuste do perfil para uma faixa de séries. Sem id, é novo.
type AjusteSerieDTO struct {
	ID              *uuid.UUID      `json:"id"`
	Nome            string          `json:"nome"`
	Nivel           string          `json:"nivel"`
	AnoDe           int             `json:"anoDe"`
	AnoAte          int             `json:"anoAte"`
	Aprovacao       Aprovacao       `json:"aprovacao"`
	Expressao       Expressao       `json:"expressao"`
	AjusteNotaFinal AjusteNotaFinal `json:"ajusteNotaFinal"`
	Recuperacao     *RecuperacaoDTO `json:"recuperacao"`
	Exame           *ExameDTO       `json:"exame"`
}

// Corpo é o corpo do PUT /anos-letivos/{id}/perfil-avaliacao (10.2), com a versão obrigatória.
// Os mesmos campos formam a parte editável da resposta do GET.
type Corpo struct {
	Versao              int              `json:"versao"`
	Escala              Escala           `json:"escala"`
	Conversao           Conversao        `json:"conversao"`
	CriterioDenominador string           `json:"criterioDenominador"`
	CriterioMediaAnual  string           `json:"criterioMediaAnual"`
	MediaFinal          string           `json:"mediaFinal"`
	Periodos            []PeriodoPeso    `json:"periodos"`
	Aprovacao           Aprovacao        `json:"aprovacao"`
	Frequencia          Frequencia       `json:"frequencia"`
	Expressao           Expressao        `json:"expressao"`
	AjusteNotaFinal     AjusteNotaFinal  `json:"ajusteNotaFinal"`
	Modalidades         *ModalidadesDTO  `json:"modalidades"`
	Recuperacao         *RecuperacaoDTO  `json:"recuperacao"`
	Exame               *ExameDTO        `json:"exame"`
	AjustesSerie        []AjusteSerieDTO `json:"ajustesSerie"`
}

// Perfil é a resposta do GET e do PUT (10.2).
type Perfil struct {
	AnoLetivo    dominio.AnoLetivoResumo `json:"anoLetivo"`
	ModeloOrigem string                  `json:"modeloOrigem"`
	TravadoEm    *time.Time              `json:"travadoEm"`
	Corpo
	// CamposTravados são os itens estruturais (6.2), com o perfil travado; vazio se destravado.
	CamposTravados []string              `json:"camposTravados"`
	Alcance        dominio.AlcancePerfil `json:"alcance"`
}

// paraDTO monta a parte editável da resposta a partir do domínio e dos pesos dos períodos.
func paraDTO(p dominio.PerfilAvaliacao, periodos []dominio.Periodo) Corpo {
	casas := int(p.Casas)
	base, forma, modo := string(p.BaseAprovacao), string(p.Expressao), string(p.Ajuste)
	c := Corpo{
		Versao:              p.Versao,
		Escala:              Escala{Minima: NovoNumero(p.EscalaMinima), Maxima: NovoNumero(p.EscalaMaxima), CasasDecimais: &casas},
		Conversao:           Conversao{Forma: string(p.Conversao), Faixas: faixasParaDTO(p.Faixas)},
		CriterioDenominador: string(p.Denominador),
		CriterioMediaAnual:  string(p.MediaAnual),
		MediaFinal:          string(p.MediaFinal),
		Periodos:            make([]PeriodoPeso, len(periodos)),
		Aprovacao:           Aprovacao{Nota: NovoNumero(p.NotaAprovacao), Base: &base, PermiteReprovacao: &p.PermiteReprovacao},
		Frequencia:          Frequencia{Minima: NovoNumero(p.FrequenciaMinima), FaltaJustificadaConta: &p.FaltaJustificadaConta},
		Expressao:           Expressao{Forma: &forma, Conceitos: conceitosParaDTO(p.Conceitos, true)},
		AjusteNotaFinal:     AjusteNotaFinal{Modo: &modo, Limite: limiteParaDTO(p.LimiteAjuste)},
		Modalidades:         modalidadesParaDTO(p),
		Recuperacao:         recuperacaoParaDTO(p.Recuperacao),
		Exame:               exameParaDTO(p.Exame),
		AjustesSerie:        make([]AjusteSerieDTO, len(p.AjustesSerie)),
	}
	for i, per := range periodos {
		peso := per.Peso
		if peso.IsZero() {
			peso = decimal.NewFromInt(1)
		}
		c.Periodos[i] = PeriodoPeso{Numero: per.Numero, Peso: Numero{Decimal: peso}}
	}
	for i, a := range p.AjustesSerie {
		id := a.ID
		d := AjusteSerieDTO{ID: &id, Nome: a.Nome, Nivel: string(a.Nivel), AnoDe: a.AnoDe, AnoAte: a.AnoAte,
			Aprovacao:       Aprovacao{PermiteReprovacao: a.PermiteReprovacao},
			Expressao:       Expressao{Conceitos: conceitosParaDTO(a.Conceitos, false)},
			AjusteNotaFinal: AjusteNotaFinal{Limite: limiteParaDTO(a.LimiteAjuste)}}
		if a.NotaAprovacao != nil {
			d.Aprovacao.Nota = NovoNumero(*a.NotaAprovacao)
		}
		if a.BaseAprovacao != nil {
			b := string(*a.BaseAprovacao)
			d.Aprovacao.Base = &b
		}
		if a.Expressao != nil {
			e := string(*a.Expressao)
			d.Expressao.Forma = &e
		}
		if a.Ajuste != nil {
			m := string(*a.Ajuste)
			d.AjusteNotaFinal.Modo = &m
		}
		if a.Recuperacao != nil {
			d.Recuperacao = recuperacaoParaDTO(*a.Recuperacao)
		}
		if a.Exame != nil {
			d.Exame = exameParaDTO(*a.Exame)
		}
		c.AjustesSerie[i] = d
	}
	return c
}

// recuperacaoParaDTO é o bloco inteiro, como o GET o devolve: a forma "" vale nenhuma, e os pesos 0 valem 1.
func recuperacaoParaDTO(r dominio.RecuperacaoPeriodo) *RecuperacaoDTO {
	forma, elegib := string(r.Forma), string(r.Elegibilidade)
	if forma == "" {
		forma = string(dominio.RecuperacaoNenhuma)
	}
	if elegib == "" {
		elegib = string(dominio.RecuperacaoTodos)
	}
	pp, pr := calculo.PesoEfetivo(r.PesoPeriodo), calculo.PesoEfetivo(r.PesoRecuperacao)
	return &RecuperacaoDTO{Periodo: &forma, Teto: limiteParaDTO(r.Teto), Pesos: &PesosRecuperacaoDTO{Periodo: &pp, Recuperacao: &pr},
		Elegibilidade: &elegib}
}

// exameParaDTO é o bloco inteiro do exame, como o GET o devolve.
func exameParaDTO(x dominio.ExameFinal) *ExameDTO {
	forma := string(x.NotaFinal)
	if forma == "" {
		forma = string(dominio.ExameNotaDoExame)
	}
	oport := x.Oportunidades
	pm, pe := calculo.PesoEfetivo(x.PesoMedia), calculo.PesoEfetivo(x.PesoExame)
	return &ExameDTO{Oportunidades: &oport, NotaFinal: &forma, NotaAprovacao: limiteParaDTO(x.NotaAprovacao),
		Pesos: &PesosExameDTO{Media: &pm, Exame: &pe}}
}

func modalidadesParaDTO(p dominio.PerfilAvaliacao) *ModalidadesDTO {
	permitidas := make([]string, len(p.Modalidades))
	for i, m := range p.Modalidades {
		permitidas[i] = string(m)
	}
	return &ModalidadesDTO{
		Permitidas: permitidas,
		Padrao:     string(p.ModalidadePadrao),
		PesosMista: PesosMistaDTO{Objetivos: NovoNumero(p.MistaPesoObjetivos), Notas: NovoNumero(p.MistaPesoNotas)},
	}
}

func faixasParaDTO(fs []dominio.FaixaConversao) []FaixaDTO {
	out := make([]FaixaDTO, len(fs))
	for i, f := range fs {
		out[i] = FaixaDTO{PercentualDe: Numero{Decimal: f.PercentualDe}, Nota: Numero{Decimal: f.Nota}}
	}
	return out
}

// conceitosParaDTO converte a lista. Com naoNula (perfil do ano), a lista vazia sai "[]";
// no ajuste por série, a lista nula (herda) sai null e a vazia sai "[]".
func conceitosParaDTO(cs []dominio.ConceitoNota, naoNula bool) []ConceitoDTO {
	if cs == nil && !naoNula {
		return nil
	}
	out := make([]ConceitoDTO, len(cs))
	for i, c := range cs {
		out[i] = ConceitoDTO{NotaDe: Numero{Decimal: c.NotaDe}, Rotulo: c.Rotulo}
	}
	return out
}

func limiteParaDTO(l *decimal.Decimal) *Numero {
	if l == nil {
		return nil
	}
	return NovoNumero(*l)
}
