package calculo

import "github.com/shopspring/decimal"

// FaltasParaFrequencia devolve as faltas que reduzem a frequência pelo perfil: F + FJ
// com a falta justificada contando (D-05, o modelo Brasil), e só F sem ela (contrato do
// M8, 4.6). O boletim continua mostrando as duas contagens; só a frequência muda.
func FaltasParaFrequencia(f ResultadoFaltas, p PerfilEfetivo) int {
	if p.FaltaJustificadaConta {
		return f.Total
	}
	return f.Injustificadas
}

// ConceitoDe devolve o rótulo do conceito de uma nota exibida: o da maior faixa cujo
// NotaDe não passa da nota 🔧 (contrato do M8, 4.6). O cálculo continua numérico; só a
// exibição muda. Devolve "" com a expressão numero (ou outra fora da enumeração), sem
// nota (nil, exibida "—") ou com a nota abaixo do primeiro conceito (que o perfil
// válido não tem, porque o primeiro conceito começa na mínima da escala).
func ConceitoDe(notaExibida *decimal.Decimal, p PerfilEfetivo) string {
	if notaExibida == nil || (p.Expressao != ExpressaoConceito && p.Expressao != ExpressaoNumeroEConceito) {
		return ""
	}
	rotulo := ""
	for _, c := range p.Conceitos {
		if c.NotaDe.GreaterThan(*notaExibida) {
			break
		}
		rotulo = c.Rotulo
	}
	return rotulo
}

// AbaixoDaAprovacao diz se a nota de um período fica abaixo da nota de aprovação do perfil,
// pela base da aprovação (D-42): a nota exibida, ou a fração exata com a base exata. É o
// critério do "disciplinas abaixo" do painel. Uma Nota sem Exata (montada à mão) compara a
// exibida.
func AbaixoDaAprovacao(n Nota, p PerfilEfetivo) bool {
	comparada := n.Exibida.Rat()
	if p.BaseAprovacao == BaseAprovacaoExata && n.Exata != nil {
		comparada = n.Exata
	}
	return comparada.Cmp(p.NotaAprovacao.Rat()) < 0
}

// CalcResultado determina a situação final do aluno no ano numa disciplina (RN-08;
// contrato do M8, 4.6), nesta ordem:
//  1. periodosAbertos > 0 → SituacaoEmCurso;
//  2. n.Comparada == nil (nenhum período com nota) → SituacaoSemDados;
//  3. p.PermiteReprovacao == false → SituacaoPromovido (D-60), com AbaixoNota
//     (Comparada < NotaAprovacao) e AbaixoFrequencia (frequência < mínima);
//  4. Comparada < NotaAprovacao → SituacaoReprovadoNota (CT-15);
//  5. frequência < FrequenciaMinima → SituacaoReprovadoFrequencia (CT-14);
//  6. senão → SituacaoAprovado.
//
// A comparação com a nota de aprovação é exata, entre frações (D-42). A frequência nil
// (sem chamada lançada) não reprova nem marca: o alerta de chamada pendente é outro
// (RF-ANA-05). Nota é a nota final exibida (n.Final).
//
// frequencia é a frequência TOTAL do aluno: todas as aulas de todas as disciplinas (D-75 A, LDB art. 24,
// VI). A frequência de uma disciplina é informativa e nunca entra aqui.
func CalcResultado(n NotaFinal, frequencia *decimal.Decimal, periodosAbertos int, p PerfilEfetivo) ResultadoFinal {
	r := ResultadoFinal{Nota: n.Final, Frequencia: frequencia}
	if periodosAbertos > 0 {
		r.Situacao = SituacaoEmCurso
		return r
	}
	if n.Comparada == nil {
		r.Situacao = SituacaoSemDados
		return r
	}
	// Aprovado no exame (M9b): a nota própria do exame pode ser menor que a do ano, e a nota
	// final pode ficar a média (D-93 A); o resultado respeita a marca, e não só a comparação.
	abaixoNota := !n.AprovadaNoExame() && n.Comparada.Cmp(p.NotaAprovacao.Rat()) < 0
	abaixoFrequencia := frequencia != nil && frequencia.LessThan(p.FrequenciaMinima)
	switch {
	case !p.PermiteReprovacao:
		r.Situacao = SituacaoPromovido
		r.AbaixoNota, r.AbaixoFrequencia = abaixoNota, abaixoFrequencia
	case abaixoNota:
		r.Situacao = SituacaoReprovadoNota
	case abaixoFrequencia:
		r.Situacao = SituacaoReprovadoFrequencia
	default:
		r.Situacao = SituacaoAprovado
	}
	return r
}

// ResultadoGeralBoletim é o resultado geral do boletim do aluno, a partir das linhas
// anuais das disciplinas (CalcLinhaAnual) e da frequência anual TOTAL do aluno
// (LinhaAnual.FrequenciaTotal, D-75 A). Cada
// disciplina é julgada pela regra do perfil que decidiu a sua linha (LinhaAnual.Perfil),
// e não pelo perfil atual: mudar a aprovação depois do ano encerrado não muda resultado
// nenhum (contrato do M8, 4.7). Regra (decisão do coordenador 🔧, 2026-11-14, opção A),
// na ordem da 4.6:
//  1. periodosAbertos > 0, ou alguma linha em curso → SituacaoEmCurso;
//  2. nenhuma linha com nota final → SituacaoSemDados (as linhas sem nota ficam de fora);
//  3. alguma disciplina reprovada por nota pela sua regra (Comparada < a aprovação do
//     seu perfil, com reprovação permitida) → SituacaoReprovadoNota;
//  4. a frequência anual abaixo da mínima do perfil de alguma disciplina que reprova →
//     SituacaoReprovadoFrequencia;
//  5. alguma disciplina promovida (perfil sem reprovação, D-60) → SituacaoPromovido,
//     com AbaixoNota e AbaixoFrequencia de alguma das promovidas;
//  6. senão → SituacaoAprovado.
//
// Com um perfil só, é a regra do M7 (servico/boletim): a menor média decide, com a
// frequência anual. Nota é a nota final da disciplina de menor Comparada (no empate, a
// primeira), como a menor média do M7; Frequencia é a frequência anual.
func ResultadoGeralBoletim(linhas []LinhaAnual, frequencia *decimal.Decimal, periodosAbertos int) ResultadoFinal {
	r := ResultadoFinal{Frequencia: frequencia}
	var menor *NotaFinal
	var porNota, porFrequencia, promovidas bool
	emCurso := periodosAbertos > 0
	for i := range linhas {
		l := &linhas[i]
		emCurso = emCurso || l.Resultado.Situacao == SituacaoEmCurso
		if l.NotaFinal.Comparada == nil {
			continue
		}
		if menor == nil || l.NotaFinal.Comparada.Cmp(menor.Comparada) < 0 {
			menor = &l.NotaFinal
		}
		// A disciplina pela sua regra, com a frequência anual e o ano encerrado.
		d := CalcResultado(l.NotaFinal, frequencia, 0, l.Perfil)
		switch d.Situacao {
		case SituacaoReprovadoNota:
			porNota = true
		case SituacaoReprovadoFrequencia:
			porFrequencia = true
		case SituacaoPromovido:
			promovidas = true
			r.AbaixoNota = r.AbaixoNota || d.AbaixoNota
			r.AbaixoFrequencia = r.AbaixoFrequencia || d.AbaixoFrequencia
		}
	}
	if menor != nil {
		r.Nota = menor.Final
	}
	switch {
	case emCurso:
		r.Situacao = SituacaoEmCurso
	case menor == nil:
		r.Situacao = SituacaoSemDados
	case porNota:
		r.Situacao = SituacaoReprovadoNota
	case porFrequencia:
		r.Situacao = SituacaoReprovadoFrequencia
	case promovidas:
		r.Situacao = SituacaoPromovido
		return r
	default:
		r.Situacao = SituacaoAprovado
	}
	// As marcas só existem na situação promovido.
	r.AbaixoNota, r.AbaixoFrequencia = false, false
	return r
}
