package boletim

import (
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/calculo"
)

// Memória de cálculo por instrumento (M9a, RF-NOT-08; contrato do M9, 9.6). Só monta o que a apuração e o calculo
// devolvem: nenhum número é calculado aqui, só formatado.

// InstrumentoMemoria é um instrumento na memória de cálculo de um aluno, com o que ele valeu.
type InstrumentoMemoria struct {
	Referencia  string            `json:"referencia"`
	Descricao   string            `json:"descricao"`
	Tipo        string            `json:"tipo"`
	Data        string            `json:"data"`
	Peso        dominio.NotaTexto `json:"peso"`
	ValorMaximo dominio.NotaTexto `json:"valorMaximo"`
	// Valor é a nota lançada; nulo na ausência, na dispensa e sem lançamento.
	Valor *dominio.NotaTexto `json:"valor"`
	// Situacao: nota, ausente, dispensado, pendente ou nao_aplicado (o instrumento sem nota de nenhum aluno).
	Situacao string `json:"situacao"`
	// Percentual é v ÷ máx em pontos percentuais (uma casa), só do que entrou no cálculo; nulo fora dele. A
	// ausência com política zero entra com 0,0.
	Percentual *dominio.NotaTexto `json:"percentual"`
	// Entra diz se o instrumento entrou no cálculo do aluno.
	Entra bool `json:"entra"`
	// PoliticaAusencia é a do instrumento (zero ou fora), para o texto da ausência.
	PoliticaAusencia string `json:"politicaAusencia"`
	// Papel (M9b) é comum ou recuperacao; Melhor marca a melhor recuperação do aluno; Motivo diz por que a nota de
	// recuperação não mudou o período. Situacao ganha nao_fez (quem não fez a recuperação nunca está pendente).
	Papel  string `json:"papel"`
	Melhor bool   `json:"melhor"`
	Motivo string `json:"motivo,omitempty"`
}

// RecuperacaoMemoria é a etapa da recuperação do período na memória (M9b, formas substitutiva e media): os números da
// conta, como o calculo os decidiu. Os percentuais são pontos percentuais com uma casa.
type RecuperacaoMemoria struct {
	Forma              string             `json:"forma"`
	NotaSemRecuperacao *dominio.NotaTexto `json:"notaSemRecuperacao"`
	PercentualOriginal *dominio.NotaTexto `json:"percentualOriginal"`
	PercentualRec      *dominio.NotaTexto `json:"percentualRecuperacao"`
	PercentualConta    *dominio.NotaTexto `json:"percentualCombinado"`
	NotaDaConta        *dominio.NotaTexto `json:"notaDaConta"`
	Teto               *dominio.NotaTexto `json:"teto"`
	PesoPeriodo        int                `json:"pesoPeriodo"`
	PesoRecuperacao    int                `json:"pesoRecuperacao"`
	Elegivel           bool               `json:"elegivel"`
	Aplicada           bool               `json:"aplicada"`
	LimitadaAoTeto     bool               `json:"limitadaAoTeto"`
	SemMedia           bool               `json:"semMedia"`
}

// PesosMemoria são os pesos da mista congelados no fechamento (ou os efetivos, no período aberto).
type PesosMemoria struct {
	Objetivos dominio.NotaTexto `json:"objetivos"`
	Notas     dominio.NotaTexto `json:"notas"`
}

// MemoriaNotasPeriodo é a memória de cálculo de um período por notas ou mista de uma disciplina (RF-NOT-08).
type MemoriaNotasPeriodo struct {
	PeriodoNumero int    `json:"periodoNumero"`
	Modalidade    string `json:"modalidade"`
	// Instrumentos são os ativos do período, com a situação do aluno em cada um.
	Instrumentos []InstrumentoMemoria `json:"instrumentos"`
	// PercentualNotas é a parcela de notas em pontos percentuais (uma casa); nulo sem instrumento avaliado.
	PercentualNotas *dominio.NotaTexto `json:"percentualNotas"`
	// InstrumentosAvaliados e InstrumentosAplicados: "3 de 4 instrumentos avaliados".
	InstrumentosAvaliados int `json:"instrumentosAvaliados"`
	InstrumentosAplicados int `json:"instrumentosAplicados"`
	// ParcelaObjetivos é a nota da parcela de objetivos na escala do perfil, só na mista (nulo sem objetivo avaliado).
	ParcelaObjetivos *dominio.NotaTexto `json:"parcelaObjetivos"`
	// Pesos só na mista.
	Pesos              *PesosMemoria `json:"pesos"`
	ComposicaoReduzida bool          `json:"composicaoReduzida"`
	// NotaDoPeriodo é a nota do período (depois da recuperação); Recuperacao é a etapa da recuperação, só nas formas
	// substitutiva e media (na paralela, a recuperação é só um instrumento da lista).
	NotaDoPeriodo *dominio.NotaTexto  `json:"notaDoPeriodo"`
	Recuperacao   *RecuperacaoMemoria `json:"recuperacao,omitempty"`
}

// memoriaNotasDoPeriodo monta a memória do período de posição i para o aluno, ou nil se o período é por objetivos.
// A composição, as parcelas e o percentual vêm do período já calculado (rp: o congelado, se fechado); os
// instrumentos, da apuração.
func memoriaNotasDoPeriodo(t *apuracao.Turma, alunoID, tdID uuid.UUID, i int, rp calculo.ResultadoPeriodo, perfil calculo.PerfilEfetivo) *MemoriaNotasPeriodo {
	comp := rp.Composto.Composicao
	if !dominio.ModalidadeAvaliacao(comp.Modalidade).AceitaNotas() {
		return nil
	}
	m := &MemoriaNotasPeriodo{
		PeriodoNumero:         rp.Numero,
		Modalidade:            string(comp.Modalidade),
		Instrumentos:          []InstrumentoMemoria{},
		InstrumentosAvaliados: rp.Composto.Notas.Avaliados,
		InstrumentosAplicados: t.InstrumentosAplicados(tdID, i),
		ComposicaoReduzida:    rp.Composto.Reduzida,
	}
	instrumentos := t.InstrumentosDoAluno(alunoID, tdID, i)
	calcs := make([]calculo.Instrumento, len(instrumentos))
	for k, it := range instrumentos {
		calcs[k] = it.Calculo
	}
	// A memória do período vem do calculo: o papel, o motivo e a etapa da recuperação (M9b); nenhuma conta aqui.
	memoria := calculo.MemoriaDoPeriodo(calcs, rp.Composto, perfil)
	for k, it := range instrumentos {
		item := memoria.Itens[k]
		im := InstrumentoMemoria{
			Referencia: it.Instrumento.Referencia, Descricao: it.Instrumento.Descricao, Tipo: string(it.Instrumento.Tipo),
			Data: it.Instrumento.Data.String(), Peso: dominio.NotaTexto{Decimal: it.Instrumento.Peso},
			ValorMaximo: dominio.NotaTexto{Decimal: it.Instrumento.ValorMaximo}, Situacao: string(item.Situacao),
			Entra: item.Entra, PoliticaAusencia: string(it.Instrumento.Politica),
			Papel: string(item.Papel), Melhor: item.Melhor, Motivo: string(item.Motivo),
		}
		if it.Calculo.Lancamento.Valor != nil {
			im.Valor = dominio.NovaNotaTexto(*it.Calculo.Lancamento.Valor)
		}
		if item.Percentual != nil {
			im.Percentual = dominio.NovaNotaTexto(calculo.PercentualExibido(item.Percentual))
		}
		m.Instrumentos = append(m.Instrumentos, im)
	}
	if v := rp.Composto.Notas.Valor; v != nil {
		m.PercentualNotas = dominio.NovaNotaTexto(calculo.PercentualExibido(v))
	}
	if rp.Nota != nil {
		m.NotaDoPeriodo = dominio.NovaNotaTexto(rp.Nota.Exibida)
	}
	if r := memoria.Recuperacao; r != nil {
		m.Recuperacao = recuperacaoMemoria(r)
	}
	if comp.Modalidade == calculo.ModalidadeMista {
		m.Pesos = &PesosMemoria{Objetivos: dominio.NotaTexto{Decimal: comp.PesoObjetivos}, Notas: dominio.NotaTexto{Decimal: comp.PesoNotas}}
		if n := calculo.NotaDaParcela(rp.Composto.Objetivos.Valor, perfil); n != nil {
			m.ParcelaObjetivos = dominio.NovaNotaTexto(n.Exibida)
		}
	}
	return m
}

// recuperacaoMemoria traduz o resumo da etapa da recuperação.
func recuperacaoMemoria(r *calculo.ResumoRecuperacao) *RecuperacaoMemoria {
	pct := func(v *big.Rat) *dominio.NotaTexto {
		if v == nil {
			return nil
		}
		return dominio.NovaNotaTexto(calculo.PercentualExibido(v))
	}
	nota := func(n *calculo.Nota) *dominio.NotaTexto {
		if n == nil {
			return nil
		}
		return dominio.NovaNotaTexto(n.Exibida)
	}
	return &RecuperacaoMemoria{Forma: string(r.Forma), NotaSemRecuperacao: nota(r.Original), PercentualOriginal: pct(r.POriginal),
		PercentualRec: pct(r.PRec), PercentualConta: pct(r.Combinado), NotaDaConta: nota(r.NotaDaConta), Teto: numeroOuNilTexto(r.Teto),
		PesoPeriodo: r.PesoPeriodo, PesoRecuperacao: r.PesoRecuperacao, Elegivel: r.Elegivel, Aplicada: r.Aplicada,
		LimitadaAoTeto: r.LimitadaAoTeto, SemMedia: r.SemMedia}
}

func numeroOuNilTexto(d *decimal.Decimal) *dominio.NotaTexto {
	if d == nil {
		return nil
	}
	return dominio.NovaNotaTexto(*d)
}

// decimalTexto escreve um decimal com vírgula e sem zeros à direita (7,5; 10).
func decimalTexto(d decimal.Decimal) string { return strings.Replace(d.String(), ".", ",", 1) }

func percentualTexto(d decimal.Decimal) string {
	return strings.Replace(d.StringFixed(calculo.CasasPercentualExibido), ".", ",", 1)
}

// linhasMemoriaNotas são as linhas da memória de cálculo por instrumento no boletim impresso, do dicionário do
// servidor. Vazio quando nenhum período do aluno é por notas ou mista: o HTML fica igual ao de antes.
func linhasMemoriaNotas(disciplinas []DisciplinaBoletim) []string {
	var linhas []string
	for _, d := range disciplinas {
		if len(d.MemoriaNotas) == 0 { // sem período por notas ou mista (só por objetivos): o exame sai mesmo assim (D-83 A)
			if l := linhaDoExame(d); l != "" {
				linhas = append(linhas, l)
			}
			continue
		}
		for _, m := range d.MemoriaNotas {
			if m == nil {
				continue
			}
			linhas = append(linhas, texto("boletim.memoria.notas.periodo", d.Nome, m.PeriodoNumero, texto("boletim.memoria.modalidade."+m.Modalidade)))
			for _, i := range m.Instrumentos {
				linhas = append(linhas, "• "+linhaDoInstrumento(i))
			}
			if m.PercentualNotas != nil {
				linhas = append(linhas, texto("boletim.memoria.notas.percentual", percentualTexto(m.PercentualNotas.Decimal),
					m.InstrumentosAvaliados, m.InstrumentosAplicados))
			} else {
				linhas = append(linhas, texto("boletim.memoria.notas.sem_percentual"))
			}
			if m.Pesos != nil {
				// A parcela é nota na escala do perfil: sai com as casas do perfil (7,0), como toda nota do boletim.
				parcela := "—"
				if m.ParcelaObjetivos != nil {
					parcela = numeroTexto(m.ParcelaObjetivos.Decimal, d.Perfil.Casas)
				}
				linhas = append(linhas, texto("boletim.memoria.notas.mista", parcela, decimalTexto(m.Pesos.Objetivos.Decimal), decimalTexto(m.Pesos.Notas.Decimal)))
			}
			if m.ComposicaoReduzida {
				linhas = append(linhas, texto("boletim.memoria.notas.reduzida"))
			}
			if l := linhaDaRecuperacao(d, m); l != "" {
				linhas = append(linhas, l)
			}
		}
		if l := linhaDoExame(d); l != "" {
			linhas = append(linhas, l)
		}
	}
	return linhas
}

// linhaDaRecuperacao é a linha do boletim impresso para a recuperação aplicada: "4,8 → 7,5 (recuperação substitutiva)".
// Só nas formas com etapa própria e só quando ela mudou a nota; na paralela, a recuperação aparece só na lista de
// instrumentos (contrato do M9, 9.6).
func linhaDaRecuperacao(d DisciplinaBoletim, m *MemoriaNotasPeriodo) string {
	r := m.Recuperacao
	if r == nil || !r.Aplicada || r.NotaSemRecuperacao == nil || m.NotaDoPeriodo == nil {
		return ""
	}
	casas := d.Perfil.Casas
	antes, depois := numeroTexto(r.NotaSemRecuperacao.Decimal, casas), numeroTexto(m.NotaDoPeriodo.Decimal, casas)
	var como string
	switch {
	case r.Forma == string(calculo.RecuperacaoSubstitutiva) && r.LimitadaAoTeto:
		como = texto("boletim.memoria.recuperacao.substitutiva_teto", numeroTexto(r.Teto.Decimal, casas))
	case r.Forma == string(calculo.RecuperacaoSubstitutiva):
		como = texto("boletim.memoria.recuperacao.substitutiva")
	case r.PesoPeriodo != 1 || r.PesoRecuperacao != 1:
		como = texto("boletim.memoria.recuperacao.ponderada", r.PesoPeriodo, r.PesoRecuperacao)
	case r.Teto != nil:
		como = texto("boletim.memoria.recuperacao.media_teto", numeroTexto(r.Teto.Decimal, casas))
	default:
		como = texto("boletim.memoria.recuperacao.media")
	}
	return texto("boletim.memoria.recuperacao.linha", m.PeriodoNumero, antes, depois, como)
}

// linhaDoExame é a linha do boletim impresso para o exame final: as notas das oportunidades recebidas, a forma e o
// resultado ("Exame final: 6,5 (aprovado na 2ª oportunidade)"). O exame que deixou de contar depois de uma reabertura
// (não aplicável) não sai no impresso: fica na memória da tela (contrato do M9, 9.6).
func linhaDoExame(d DisciplinaBoletim) string {
	e := d.Exame
	if e == nil || !e.Aplicavel {
		return ""
	}
	casas := d.Perfil.Casas
	var notasDoExame []string
	var comExame, aprovada *calculo.OportunidadeExame
	for k := range e.Oportunidades {
		o := &e.Oportunidades[k]
		if o.Ignorada || o.Nota == nil {
			continue
		}
		notasDoExame = append(notasDoExame, numeroTexto(o.Nota.Exibida, casas))
		if o.Aprova {
			aprovada = o
		}
		if o.ComExame != nil {
			comExame = o
		}
	}
	if len(notasDoExame) == 0 {
		return ""
	}
	linha := texto("boletim.memoria.exame.notas", d.Nome, strings.Join(notasDoExame, "; "))
	switch e.Forma {
	case calculo.ExameMediaComExame:
		if comExame != nil {
			linha += texto("boletim.memoria.exame.com_exame", numeroTexto(comExame.ComExame.Exibida, casas))
		}
	case calculo.ExameLimitadaAAprovacao:
		if aprovada != nil && d.MediaAnual != nil {
			linha += texto("boletim.memoria.exame.limitada", numeroTexto(*d.MediaAnual, casas))
		}
	}
	if aprovada != nil {
		return linha + texto("boletim.memoria.exame.aprovado", aprovada.Oportunidade)
	}
	return linha + texto("boletim.memoria.exame.nao_aprovado")
}

// linhaDoInstrumento é uma linha da memória: a referência e o que o instrumento valeu para o aluno.
func linhaDoInstrumento(i InstrumentoMemoria) string {
	ref := i.Referencia
	if ref == "" {
		ref = i.Descricao
	}
	switch i.Situacao {
	case string(calculo.SituacaoNotaLancada):
		return texto("boletim.memoria.notas.item.nota", ref, decimalTexto(i.Valor.Decimal), decimalTexto(i.ValorMaximo.Decimal), decimalTexto(i.Peso.Decimal))
	case string(calculo.SituacaoNotaAusente):
		if i.Entra {
			return texto("boletim.memoria.notas.item.ausente_zero", ref, decimalTexto(i.Peso.Decimal))
		}
		return texto("boletim.memoria.notas.item.ausente_fora", ref)
	}
	return texto("boletim.memoria.notas.item."+i.Situacao, ref)
}
