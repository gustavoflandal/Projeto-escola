package notas

import (
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Montador monta, para cada aluno, a lista de instrumentos no formato do pacote calculo: o instrumento ativo,
// o lançamento do aluno (a célula sem linha é pendente) e a marca de aplicado. É só montagem de dados:
// nenhuma conta é feita aqui (regra 2). O serviço de notas, o fechamento e a apuração usam o mesmo.
type Montador struct {
	ativos    []dominio.Instrumento
	notas     map[chaveNota]*dominio.NotaLancada
	aplicados map[uuid.UUID]bool
}

// NovoMontador recebe os instrumentos do vínculo no período e os lançamentos dos instrumentos ativos. Os
// instrumentos desativados saem (o desativado sai do cálculo, e as notas ficam). Aplicado é o fato "algum
// aluno tem nota (valor) neste instrumento", inclusive aluno inativo (contrato do M9, 3.3).
func NovoMontador(instrumentos []dominio.Instrumento, lancadas []dominio.NotaLancada) *Montador {
	m := &Montador{notas: make(map[chaveNota]*dominio.NotaLancada, len(lancadas)), aplicados: map[uuid.UUID]bool{}}
	for _, i := range instrumentos {
		if i.Ativo {
			m.ativos = append(m.ativos, i)
		}
	}
	for i := range lancadas {
		n := &lancadas[i]
		m.notas[chaveNota{n.InstrumentoID, n.AlunoID}] = n
		if n.Valor != nil {
			m.aplicados[n.InstrumentoID] = true
		}
	}
	return m
}

// Ativos são os instrumentos ativos, na ordem recebida (por data e criação).
func (m *Montador) Ativos() []dominio.Instrumento { return m.ativos }

// Nota é o lançamento do aluno no instrumento, ou nil se está pendente.
func (m *Montador) Nota(instrumento, aluno uuid.UUID) *dominio.NotaLancada {
	return m.notas[chaveNota{instrumento, aluno}]
}

// Aplicado diz se algum aluno tem nota no instrumento.
func (m *Montador) Aplicado(instrumento uuid.UUID) bool { return m.aplicados[instrumento] }

// DoAluno é a lista de instrumentos ativos com o lançamento do aluno, na mesma ordem de Ativos.
func (m *Montador) DoAluno(alunoID uuid.UUID) []calculo.Instrumento {
	out := make([]calculo.Instrumento, 0, len(m.ativos))
	for _, i := range m.ativos {
		out = append(out, calculo.Instrumento{
			Peso: i.Peso, ValorMaximo: i.ValorMaximo, Ausencia: calculo.PoliticaAusencia(i.Politica),
			Aplicado: m.aplicados[i.ID], Recuperacao: i.Tipo == dominio.TipoRecuperacao,
			Lancamento: lancamentoParaCalculo(m.notas[chaveNota{i.ID, alunoID}]),
		})
	}
	return out
}

// ExamesDoAluno são os exames ativos do vínculo com o lançamento do aluno (a célula sem linha é pendente), no formato do
// pacote calculo. Vale para o Montador feito com os exames do vínculo (sem período).
func (m *Montador) ExamesDoAluno(alunoID uuid.UUID) []calculo.Exame {
	out := make([]calculo.Exame, 0, len(m.ativos))
	for _, i := range m.ativos {
		out = append(out, calculo.Exame{Oportunidade: i.Oportunidade, ValorMaximo: i.ValorMaximo,
			Lancamento: lancamentoParaCalculo(m.notas[chaveNota{i.ID, alunoID}])})
	}
	return out
}

// TemLancamentoDoAluno diz se o aluno tem alguma linha (nota, ausência ou dispensa) nos instrumentos ativos.
func (m *Montador) TemLancamentoDoAluno(alunoID uuid.UUID) bool {
	for _, i := range m.ativos {
		if m.notas[chaveNota{i.ID, alunoID}] != nil {
			return true
		}
	}
	return false
}

// QuantidadeAplicados é quantos instrumentos ativos têm nota de algum aluno (a cobertura "3 de 4 instrumentos").
func (m *Montador) QuantidadeAplicados() int {
	n := 0
	for _, i := range m.ativos {
		// A recuperação não conta no "3 de 4": só alguns alunos a fazem (contrato do M9, 5.3).
		if m.aplicados[i.ID] && i.Tipo != dominio.TipoRecuperacao {
			n++
		}
	}
	return n
}
