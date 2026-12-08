package calculo

import (
	"cmp"
	"math/big"
	"slices"

	"github.com/shopspring/decimal"
)

// Exame final (M9b; contrato do M9, 3.10 e 5.4; D-84 A, com C e D por opção do perfil;
// D-93 A, D-97, D-98 b e c).

// FormaNotaExame é a nota final depois do exame. "" vale nota_do_exame.
type FormaNotaExame string

const (
	ExameNotaDoExame        FormaNotaExame = "nota_do_exame"        // D-84 A, padrão
	ExameMediaComExame      FormaNotaExame = "media_com_exame"      // D-84 C
	ExameLimitadaAAprovacao FormaNotaExame = "limitada_a_aprovacao" // D-84 D
)

// Exame é uma oportunidade do exame final de uma disciplina com o lançamento de UM aluno.
type Exame struct {
	Oportunidade int
	ValorMaximo  decimal.Decimal
	// Lancamento: ausência, dispensa (dado incoerente, vale ausência) ou pendente = não aprovado.
	Lancamento Lancamento
}

// MotivoExame diz por que o exame não se aplica à linha ("" = aplicável).
type MotivoExame string

const (
	ExameDesligado       MotivoExame = "desligado"         // ExameOportunidades = 0
	ExamePeriodosAbertos MotivoExame = "periodos_abertos"  // algum período da própria linha aberto
	ExameSemMedia        MotivoExame = "sem_media"         // Calculada nil ("—")
	ExameSemReprovacao   MotivoExame = "sem_reprovacao"    // PermiteReprovacao = false (D-60)
	ExameAprovadoNaMedia MotivoExame = "aprovado_na_media" // Comparada >= NotaAprovacao
)

// OportunidadeExame é uma oportunidade recebida, com a conta dela.
type OportunidadeExame struct {
	Oportunidade int
	Nota         *Nota // N(valor ÷ máximo); nil sem nota (ausente, dispensado ou pendente)
	ComExame     *Nota // só media_com_exame, com média: a conta com os pesos, exata e arredondada uma vez
	Aprova       bool  // sempre false quando o exame não se aplica
	Ignorada     bool  // depois da oportunidade que aprovou, acima de ExameOportunidades ou repetida
}

// ResultadoExame é o exame final de uma linha anual.
type ResultadoExame struct {
	Aplicavel     bool
	Motivo        MotivoExame
	Forma         FormaNotaExame
	Limiar        decimal.Decimal     // a nota que aprova: a própria (D-98 c) ou NotaAprovacao
	Oportunidades []OportunidadeExame // em ordem de oportunidade, só as recebidas; preenchida mesmo sem aplicar
	AprovadoEm    int                 // oportunidade que aprovou; 0 = nenhuma, e sempre 0 sem aplicar
}

// formaDoExame é a forma do perfil, com "" valendo nota_do_exame.
func formaDoExame(p PerfilEfetivo) FormaNotaExame {
	if p.ExameNotaFinal == "" {
		return ExameNotaDoExame
	}
	return p.ExameNotaFinal
}

// limiarDoExame é a nota que aprova no exame: a própria (D-98 c), se o perfil a traz, senão a
// aprovação do ano. Na limitada_a_aprovacao é sempre a do ano.
func limiarDoExame(p PerfilEfetivo) decimal.Decimal {
	if p.ExameNotaAprovacao != nil && formaDoExame(p) != ExameLimitadaAAprovacao {
		return *p.ExameNotaAprovacao
	}
	return p.NotaAprovacao
}

// motivoDoExame é a razão de o exame não se aplicar, na precedência do contrato (5.4); "" se
// aplica.
func motivoDoExame(n NotaFinal, abertos int, p PerfilEfetivo) MotivoExame {
	switch {
	case p.ExameOportunidades == 0:
		return ExameDesligado
	case abertos > 0:
		return ExamePeriodosAbertos
	case n.Calculada == nil || n.Comparada == nil:
		return ExameSemMedia
	case !p.PermiteReprovacao:
		return ExameSemReprovacao
	case n.Comparada.Cmp(p.NotaAprovacao.Rat()) >= 0:
		return ExameAprovadoNaMedia
	}
	return ""
}

// valorDoCriterio é o valor de uma nota pelo critério da média anual do perfil (D-97): a fração
// exata com nota_exata, a exibida com nota_arredondada. Sem Exata (montada à mão), a exibida.
func valorDoCriterio(exata *big.Rat, exibida decimal.Decimal, p PerfilEfetivo) *big.Rat {
	if p.MediaAnual == CriterioMediaArredondada || exata == nil {
		return exibida.Rat()
	}
	return exata
}

// valorDaBase é o valor de uma nota comparado com a aprovação, pela base da D-42: a fração exata
// com a base exata, a exibida com a exibida.
func valorDaBase(n Nota, p PerfilEfetivo) *big.Rat {
	if p.BaseAprovacao == BaseAprovacaoExata && n.Exata != nil {
		return n.Exata
	}
	return n.Exibida.Rat()
}

// baseDoExame é a nota final antes do exame, na forma de Nota: o ajuste válido, se houver (D-43);
// senão, a média calculada.
func baseDoExame(n NotaFinal) Nota {
	if n.Ajuste != nil {
		return Nota{Exata: n.Ajuste.Rat(), Exibida: *n.Ajuste}
	}
	return Nota{Exata: n.Calculada.Exata, Exibida: n.Calculada.Exibida}
}

// AplicarExame aplica o exame final à nota final da linha (3.10; contrato do M9, 5.4, com as
// regras (a) a (f) e as três formas). Devolve só a NotaFinal, com o resultado em
// NotaFinal.Exame. abertos é a quantidade de períodos abertos da PRÓPRIA linha. Calculada e
// Ajuste nunca mudam.
func AplicarExame(n NotaFinal, exames []Exame, abertos int, p PerfilEfetivo) NotaFinal {
	if p.ExameOportunidades == 0 && len(exames) == 0 {
		return n // regra (a): a NotaFinal do M8, sem o resultado do exame
	}
	// "A primeira oportunidade que aprova decide" e Oportunidades sai em ordem de oportunidade,
	// qualquer que seja a ordem recebida. A ordenação estável mantém, na repetida, a primeira
	// recebida (revisão da T17).
	exames = slices.Clone(exames)
	slices.SortStableFunc(exames, func(a, b Exame) int { return cmp.Compare(a.Oportunidade, b.Oportunidade) })
	forma := formaDoExame(p)
	r := ResultadoExame{Forma: forma, Limiar: limiarDoExame(p), Motivo: motivoDoExame(n, abertos, p)}
	r.Aplicavel = r.Motivo == ""
	r.Oportunidades = make([]OportunidadeExame, len(exames))

	var base Nota
	if r.Aplicavel {
		base = baseDoExame(n)
	}
	vistas := map[int]bool{}
	for k, e := range exames {
		o := OportunidadeExame{Oportunidade: e.Oportunidade, Nota: notaDoExame(e, p)}
		o.Ignorada = vistas[e.Oportunidade] || e.Oportunidade < 1 || e.Oportunidade > p.ExameOportunidades || r.AprovadoEm > 0
		vistas[e.Oportunidade] = true
		r.Oportunidades[k] = o
		if !r.Aplicavel || o.Nota == nil {
			continue
		}
		comMedia := forma == ExameMediaComExame
		// A nota que aprova e a que vira a nota final: a do exame, a da conta com a média ou a
		// aprovação do ano.
		confere := *o.Nota
		if comMedia {
			pm, pe := big.NewRat(int64(PesoEfetivo(p.ExamePesoMedia)), 1), big.NewRat(int64(PesoEfetivo(p.ExamePesoExame)), 1)
			conta := new(big.Rat).Mul(pm, valorDoCriterio(base.Exata, base.Exibida, p))
			conta.Add(conta, new(big.Rat).Mul(pe, valorDoCriterio(o.Nota.Exata, o.Nota.Exibida, p)))
			conta.Quo(conta, new(big.Rat).Add(pm, pe))
			confere = Nota{Exata: conta, Exibida: ArredondarRacional(conta, p.Casas)}
			com := confere
			r.Oportunidades[k].ComExame = &com
		}
		if o.Ignorada || valorDaBase(confere, p).Cmp(r.Limiar.Rat()) < 0 {
			continue
		}
		r.Oportunidades[k].Aprova = true
		r.AprovadoEm = e.Oportunidade
		n = notaFinalDepoisDoExame(n, confere, base, forma, p)
	}
	n.Exame = &r
	return n
}

// notaDoExame é N(valor ÷ máximo): o percentual do exame convertido pela etapa 2. nil sem nota
// (ausente, dispensado, pendente) ou com o máximo não positivo (dado incoerente).
func notaDoExame(e Exame, p PerfilEfetivo) *Nota {
	if e.Lancamento.Valor == nil || !e.ValorMaximo.IsPositive() {
		return nil
	}
	return NotaDaParcela(new(big.Rat).Quo(e.Lancamento.Valor.Rat(), e.ValorMaximo.Rat()), p)
}

// notaFinalDepoisDoExame aplica a nota da oportunidade que aprovou (5.4): a nota do exame, a da
// conta com a média ou a aprovação do ano, e nunca abaixo da média (D-93 A), comparada pelo
// critério da média anual (D-97): se a nova nota ficaria abaixo da base, o aluno aprova e Final e
// Comparada continuam os da média.
func notaFinalDepoisDoExame(n NotaFinal, nova, base Nota, forma FormaNotaExame, p PerfilEfetivo) NotaFinal {
	if forma == ExameLimitadaAAprovacao {
		final := p.NotaAprovacao
		n.Final, n.Comparada = &final, p.NotaAprovacao.Rat()
		return n
	}
	// Na media_com_exame, a conta já parte das parcelas pelo critério da média anual; compara-se a
	// fração exata dela, e não a exibida (contrato, 5.4: "salvo se ComExame.Exata < base").
	novo := valorDoCriterio(nova.Exata, nova.Exibida, p)
	if forma == ExameMediaComExame {
		novo = nova.Exata
	}
	if novo.Cmp(valorDoCriterio(base.Exata, base.Exibida, p)) < 0 {
		return n
	}
	final := nova.Exibida
	n.Final, n.Comparada = &final, new(big.Rat).Set(valorDaBase(nova, p))
	return n
}

// OportunidadesElegiveis devolve as oportunidades em que o aluno ainda pode receber nota:
// nenhuma se o exame não se aplica; senão, de 1 até a primeira que aprovou (inclusive, para
// correção) ou até ExameOportunidades. O serviço usa para EXAME_NAO_APLICAVEL, com o MESMO
// perfil de AplicarExame: PerfilDoResultadoAnual da linha.
func OportunidadesElegiveis(r ResultadoExame, p PerfilEfetivo) []int {
	if !r.Aplicavel {
		return nil
	}
	ate := p.ExameOportunidades
	if r.AprovadoEm > 0 {
		ate = r.AprovadoEm
	}
	out := make([]int, 0, ate)
	for k := 1; k <= ate; k++ {
		out = append(out, k)
	}
	return out
}
