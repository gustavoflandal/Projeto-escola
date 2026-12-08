package calculo

import "github.com/shopspring/decimal"

// ResumoSituacaoAluno é a situação do aluno no conjunto das disciplinas (D-47).
//
// A RN-08 dá o resultado por disciplina; este resumo diz como o aluno aparece
// no painel. Quando reprovado, Situacao é igual a Motivo (SituacaoReprovadoNota
// ou SituacaoReprovadoFrequencia): não existe valor "reprovado" genérico. Quem
// precisa saber se o aluno reprovou confere Reprovadas > 0.
type ResumoSituacaoAluno struct {
	Situacao         SituacaoResultado
	TotalDisciplinas int               // len(situacoes): o "M" de "em N de M disciplinas"
	Reprovadas       int               // o "N"; zero fora da situação reprovada
	Motivo           SituacaoResultado // motivo predominante; vazio fora da situação reprovada
}

// MediaDasNotas calcula a média aritmética de um conjunto de notas (D-48).
//
// Regras:
//   - nota nil é ausência de nota: fica fora do numerador e do divisor;
//   - nota 0,0 é nota e entra no divisor;
//   - lista vazia ou só com nil → nil (exibir "—", nunca zero; D-15);
//   - a soma é exata e o arredondamento, nas casas do perfil (Arredondar), acontece só na saída.
//
// O chamador decide quais notas passar (congeladas no período fechado, ao vivo
// no período aberto); o pacote não sabe de período nem de banco.
func MediaDasNotas(notas []*decimal.Decimal, casas int32) *decimal.Decimal {
	var soma decimal.Decimal
	quantidade := 0
	for _, n := range notas {
		if n == nil {
			continue
		}
		soma = soma.Add(*n)
		quantidade++
	}
	if quantidade == 0 {
		return nil
	}
	media := Arredondar(soma.Div(decimal.NewFromInt(int64(quantidade))), casas)
	return &media
}

// SituacaoDoAluno resume as situações de um aluno nas disciplinas (D-47).
//
// Regras, nesta ordem:
//  1. lista vazia → SituacaoSemDados;
//  2. alguma disciplina em curso → SituacaoEmCurso (o ano não acabou);
//  3. alguma reprovada → Situacao = Motivo, o motivo mais frequente entre as
//     reprovações (no empate, SituacaoReprovadoNota), e Reprovadas = quantidade;
//  4. alguma aprovada → SituacaoAprovado (disciplina sem dados não impede). A
//     promovida (série sem reprovação, D-60) conta junto com a aprovada (contrato do
//     M8, 4.6);
//  5. caso contrário (todas sem dados) → SituacaoSemDados.
//
// A regra 4 exige ao menos uma aprovação: um valor fora da enumeração nunca
// vira aprovação por exclusão.
func SituacaoDoAluno(situacoes []SituacaoResultado) ResumoSituacaoAluno {
	r := ResumoSituacaoAluno{TotalDisciplinas: len(situacoes)}

	var emCurso, porNota, porFrequencia, aprovadas int
	for _, s := range situacoes {
		switch s {
		case SituacaoEmCurso:
			emCurso++
		case SituacaoReprovadoNota:
			porNota++
		case SituacaoReprovadoFrequencia:
			porFrequencia++
		case SituacaoAprovado, SituacaoPromovido:
			aprovadas++
		}
	}

	switch {
	case emCurso > 0:
		r.Situacao = SituacaoEmCurso
	case porNota+porFrequencia > 0:
		r.Reprovadas = porNota + porFrequencia
		r.Motivo = SituacaoReprovadoNota
		if porFrequencia > porNota {
			r.Motivo = SituacaoReprovadoFrequencia
		}
		r.Situacao = r.Motivo
	case aprovadas > 0:
		r.Situacao = SituacaoAprovado
	default:
		r.Situacao = SituacaoSemDados
	}
	return r
}
