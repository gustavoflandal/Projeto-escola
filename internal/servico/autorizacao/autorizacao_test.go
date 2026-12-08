package autorizacao_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// dadosFalsos devolve sempre o mesmo vínculo.
type dadosFalsos struct{ v dominio.Vinculo }

func (d dadosFalsos) Vinculo(context.Context, uuid.UUID, uuid.UUID) (dominio.Vinculo, bool, error) {
	return d.v, true, nil
}
func (dadosFalsos) TurmaDoAluno(context.Context, uuid.UUID) (uuid.UUID, error) { return uuid.Nil, nil }
func (dadosFalsos) TurmaDoDiaLetivo(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}

// TestVeJustificativaDoAjuste (D-65 B): quem recebe o texto da justificativa no quadro. A coluna
// "ajusta" compara com PodeAjustarNotaFinal: as duas regras diferem (turma inativa, coordenação e
// administração), e o teste falha se alguém trocar uma pela outra.
func TestVeJustificativaDoAjuste(t *testing.T) {
	mat, cien, hist := uuid.New(), uuid.New(), uuid.New()
	casos := []struct {
		nome   string
		perfil dominio.Perfil
		v      dominio.Vinculo
		disc   uuid.UUID
		ve     bool
		ajusta bool
	}{
		{"D-65 regente da turma unidocente vê", dominio.PerfilProfessor,
			dominio.Vinculo{Existe: true, TurmaAtiva: true, Organizacao: dominio.OrganizacaoUnidocente, Regente: true}, hist, true, true},
		{"D-65 professor com Matemática e Ciências vê Matemática", dominio.PerfilProfessor,
			dominio.Vinculo{Existe: true, TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina, Disciplinas: []uuid.UUID{mat, cien}}, mat, true, true},
		{"D-65 professor com Matemática e Ciências não vê História", dominio.PerfilProfessor,
			dominio.Vinculo{Existe: true, TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina, Disciplinas: []uuid.UUID{mat, cien}}, hist, false, false},
		{"D-65 vínculo inativo (disciplina fora da lista) não vê", dominio.PerfilProfessor,
			dominio.Vinculo{Existe: true, TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina, Disciplinas: nil}, mat, false, false},
		{"D-65 turma inativa: o professor da disciplina continua vendo, mas não ajusta", dominio.PerfilProfessor,
			dominio.Vinculo{Existe: true, TurmaAtiva: false, Organizacao: dominio.OrganizacaoPorDisciplina, Disciplinas: []uuid.UUID{mat}}, mat, true, false},
		{"D-65 coordenação com vínculo de professor vê, mas não ajusta", dominio.PerfilCoordenacao,
			dominio.Vinculo{Existe: true, TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina, Disciplinas: []uuid.UUID{mat}}, mat, true, false},
		{"D-65 coordenação sem vínculo vê", dominio.PerfilCoordenacao,
			dominio.Vinculo{TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina}, hist, true, false},
		{"D-65 administração vê, mas não ajusta", dominio.PerfilAdministrador,
			dominio.Vinculo{TurmaAtiva: true, Organizacao: dominio.OrganizacaoPorDisciplina}, hist, true, false},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			ator := dominio.Ator{UsuarioID: uuid.New(), Perfil: k.perfil}
			ac, err := autorizacao.Turma(context.Background(), dadosFalsos{k.v}, ator, uuid.New())
			if err != nil {
				t.Fatal(err)
			}
			if got := ac.VeJustificativaDoAjuste(k.disc); got != k.ve {
				t.Errorf("VeJustificativaDoAjuste = %v, esperava %v", got, k.ve)
			}
			if got := ac.PodeAjustarNotaFinal(k.disc); got != k.ajusta {
				t.Errorf("PodeAjustarNotaFinal = %v, esperava %v", got, k.ajusta)
			}
		})
	}
}
