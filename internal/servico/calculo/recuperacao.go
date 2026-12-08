package calculo

import "math/big"

// Recuperação do período (M9b; contrato do M9, 3.9 e 5.3; RN-13; D-82 B, D-83 A, D-93 A,
// D-94 A, D-95, D-98 a e b).

// FormaRecuperacao é a forma da recuperação do período. "" vale nenhuma (compatível com o
// M8 e o M9a).
type FormaRecuperacao string

const (
	RecuperacaoNenhuma      FormaRecuperacao = "nenhuma"
	RecuperacaoSubstitutiva FormaRecuperacao = "substitutiva"
	RecuperacaoParalela     FormaRecuperacao = "paralela"
	// RecuperacaoMedia é a "média aritmética" da D-82 (pesos 1 e 1, sem teto) e a "média com
	// teto" (pesos 1 e 1, com teto).
	RecuperacaoMedia FormaRecuperacao = "media"
)

// ElegibilidadeRecuperacao diz quem pode fazer a recuperação (D-95). "" vale todos.
type ElegibilidadeRecuperacao string

const (
	RecuperacaoTodos             ElegibilidadeRecuperacao = "todos"
	RecuperacaoAbaixoDaAprovacao ElegibilidadeRecuperacao = "abaixo_da_aprovacao"
)

// PesoEfetivo é o ÚNICO lugar em que o peso 0 vale 1 (rodada 3, item 4): 0 → 1; qualquer
// outro valor volta igual (o Validar já recusou o negativo e o acima de 10). Usado por
// AplicarRecuperacao e AplicarExame (nunca dividem por zero), pela decisão do formato do
// instantâneo e pela gravação do formato 2 (escreve 1, e nunca 0).
func PesoEfetivo(peso int) int {
	if peso == 0 {
		return 1
	}
	return peso
}

// ResultadoRecuperacao é a etapa da recuperação de um aluno num período (3.9).
type ResultadoRecuperacao struct {
	Forma          FormaRecuperacao
	Original       *Nota    // a nota do período sem a recuperação, N(P_orig); nil = "—"
	Melhor         *big.Rat // P_rec: o melhor valor ÷ máximo das recuperações com nota; nil sem nota
	Elegivel       bool     // D-95: todos, ou Original abaixo da aprovação (AbaixoDaAprovacao)
	Combinado      *big.Rat // substitutiva: max; media: (w_p × P_orig + w_r × P_rec) ÷ (w_p + w_r); nil sem efeito
	LimitadaAoTeto bool     // N(Combinado).Exata passou do teto
	Aplicada       bool     // a nota exata final ficou maior que Original.Exata
}

// MelhorRecuperacao devolve P_rec: o maior valor ÷ máximo entre os instrumentos ativos com
// Recuperacao = true em que o aluno tem nota. Ausência, dispensa, falta de lançamento e
// instrumento inválido (máximo não positivo) ficam fora. nil sem nenhuma nota (D-82,
// sub-pergunta 2 A).
func MelhorRecuperacao(is []Instrumento) *big.Rat {
	var melhor *big.Rat
	for _, i := range is {
		if !i.Recuperacao || i.Lancamento.Valor == nil || !i.ValorMaximo.IsPositive() {
			continue
		}
		v := new(big.Rat).Quo(i.Lancamento.Valor.Rat(), i.ValorMaximo.Rat())
		if melhor == nil || v.Cmp(melhor) > 0 {
			melhor = v
		}
	}
	return melhor
}

// ElegivelARecuperacao é a regra da D-95: true com todos; com abaixo_da_aprovacao, true só se
// original não é nil e AbaixoDaAprovacao(*original, p) (a base da D-42). O serviço usa a mesma
// função para RECUPERACAO_NAO_APLICAVEL, com o perfil do período.
func ElegivelARecuperacao(original *Nota, p PerfilEfetivo) bool {
	if p.ElegibilidadeRecuperacao != RecuperacaoAbaixoDaAprovacao {
		return true
	}
	return original != nil && AbaixoDaAprovacao(*original, p)
}

// formaDaRecuperacao é a forma do perfil, com "" valendo nenhuma.
func formaDaRecuperacao(p PerfilEfetivo) FormaRecuperacao {
	if p.Recuperacao == "" {
		return RecuperacaoNenhuma
	}
	return p.Recuperacao
}

// temEtapaPropria diz se a recuperação do perfil é uma etapa depois da etapa 1 (substitutiva e
// media). A paralela entra dentro de P_notas, e a nenhuma não existe.
func temEtapaPropria(p PerfilEfetivo) bool {
	f := formaDaRecuperacao(p)
	return f == RecuperacaoSubstitutiva || f == RecuperacaoMedia
}

// AplicarRecuperacao é a etapa entre a etapa 1 (P_orig) e a nota do período, nas formas
// substitutiva e media (3.9):
//   - original nil → Original nil, nota nil (D-82, sub-pergunta 1 A);
//   - não elegível (D-95) ou melhor nil → a nota original, não aplicada;
//   - substitutiva → C = max(original, melhor); media → C = (w_p × original + w_r × melhor) ÷
//     (w_p + w_r), com w_p = PesoEfetivo(PesoPeriodoRecuperacao) e w_r = PesoEfetivo(PesoRecuperacao);
//   - a nota da conta é N(C), convertida uma vez (D-89 A); com teto, Exata = min(teto,
//     N(C).Exata), Exibida arredondada nas casas do perfil, e LimitadaAoTeto se N(C).Exata > teto;
//   - se a nota da conta é menor ou igual à original, vale a original, com Aplicada = false
//     (D-93 A).
//
// Com nenhuma ou paralela, devolve a nota original e Forma, sem efeito (o chamador não usa).
func AplicarRecuperacao(original *big.Rat, melhor *big.Rat, p PerfilEfetivo) (ResultadoRecuperacao, *Nota) {
	r := ResultadoRecuperacao{Forma: formaDaRecuperacao(p), Melhor: melhor}
	if original == nil {
		r.Elegivel = ElegivelARecuperacao(nil, p)
		return r, nil
	}
	orig := NotaNaEscala(original, p)
	r.Original = &orig
	r.Elegivel = ElegivelARecuperacao(r.Original, p)
	// A nota devolvida é sempre uma cópia: o chamador pode trocar a Exibida (período fechado)
	// sem mexer em Original.
	vale := orig
	if !temEtapaPropria(p) || !r.Elegivel || melhor == nil {
		return r, &vale
	}

	if r.Forma == RecuperacaoSubstitutiva {
		r.Combinado = new(big.Rat).Set(original)
		if melhor.Cmp(original) > 0 {
			r.Combinado.Set(melhor)
		}
	} else {
		wp := big.NewRat(int64(PesoEfetivo(p.PesoPeriodoRecuperacao)), 1)
		wr := big.NewRat(int64(PesoEfetivo(p.PesoRecuperacao)), 1)
		soma := new(big.Rat).Mul(wp, original)
		soma.Add(soma, new(big.Rat).Mul(wr, melhor))
		r.Combinado = soma.Quo(soma, new(big.Rat).Add(wp, wr))
	}
	exata := NotaNaEscala(r.Combinado, p).Exata
	if p.TetoRecuperacao != nil {
		if teto := p.TetoRecuperacao.Rat(); exata.Cmp(teto) > 0 {
			r.LimitadaAoTeto = true
			exata = teto
		}
	}
	if exata.Cmp(orig.Exata) <= 0 {
		return r, &vale
	}
	r.Aplicada = true
	return r, &Nota{Exata: exata, Exibida: ArredondarRacional(exata, p.Casas)}
}
