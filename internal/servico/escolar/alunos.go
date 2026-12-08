package escolar

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Alunos lista os alunos da turma (com vínculo).
func (s *Servico) Alunos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error) {
	d := s.armazem.Dados()
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return nil, err
	}
	as, err := d.Alunos(ctx, turmaID, incluirInativos)
	if as == nil {
		as = []dominio.Aluno{}
	}
	return as, err
}

// DadosAluno traz os campos de criação e alteração (PATCH: só os enviados).
type DadosAluno struct {
	Numero         *int          `json:"numero"`
	Nome           *string       `json:"nome"`
	DataNascimento *dominio.Data `json:"dataNascimento"`
	Observacoes    *string       `json:"observacoes"`
}

func (s *Servico) aplicarDados(a *dominio.Aluno, dados DadosAluno, criacao bool) error {
	var v validacao
	if dados.Nome != nil || criacao {
		a.Nome = v.texto("nome", deref(dados.Nome), true, 120)
	}
	if dados.DataNascimento != nil {
		dn := *dados.DataNascimento
		if dn.After(s.relogio()) || dn.Year() < 1990 {
			v.erro("dataNascimento", "Data de nascimento inválida.")
		}
		a.DataNascimento = dn
	} else if criacao {
		v.erro("dataNascimento", "Campo obrigatório.")
	}
	if dados.Numero != nil {
		if *dados.Numero < 1 || *dados.Numero > 999 {
			v.erro("numero", "Use um número de 1 a 999.")
		}
		a.Numero = *dados.Numero
	}
	if dados.Observacoes != nil {
		a.Observacoes = v.texto("observacoes", *dados.Observacoes, false, 2000)
	}
	return v.resultado()
}

// CriarAluno matricula o aluno na turma (RF-TUR-03). Sem número, recebe o próximo livre.
func (s *Servico) CriarAluno(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, dados DadosAluno) (dominio.Aluno, error) {
	a := dominio.Aluno{TurmaID: turmaID, Ativo: true}
	if err := s.aplicarDados(&a, dados, true); err != nil {
		return dominio.Aluno{}, err
	}
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAlunosDaTurma(ctx, turmaID); err != nil {
			return err
		}
		if dados.Numero == nil {
			if a.Numero, err = d.ProximoNumero(ctx, turmaID); err != nil {
				return err
			}
		}
		if a.ID, err = d.SalvarAluno(ctx, a); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "aluno", a.ID, dominio.AcaoCadastro, nil, a, a.ID)
	})
	return a, err
}

// AlterarAluno altera os dados do aluno (RF-TUR-04: ajuste manual do número).
func (s *Servico) AlterarAluno(ctx context.Context, ator dominio.Ator, alunoID uuid.UUID, dados DadosAluno) (dominio.Aluno, error) {
	var resultado dominio.Aluno
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAlunosDaTurma(ctx, acesso.TurmaID); err != nil {
			return err
		}
		antes, err := d.AlunoPorID(ctx, alunoID)
		if err != nil {
			return err
		}
		if !antes.Ativo {
			return regraViolada("ALUNO_INATIVO", "Este aluno está desativado e não pode ser alterado.")
		}
		a := antes
		if err := s.aplicarDados(&a, dados, false); err != nil {
			return err
		}
		if _, err := d.SalvarAluno(ctx, a); err != nil {
			return err
		}
		resultado = a
		return auditar(ctx, d, ator, "aluno", alunoID, dominio.AcaoAlteracao, antes, a, alunoID)
	})
	return resultado, err
}

// DesativarAluno registra a saída do aluno (RF-TUR-05). Nunca remove: o
// histórico fica preservado e o número é liberado (CT-08).
func (s *Servico) DesativarAluno(ctx context.Context, ator dominio.Ator, alunoID uuid.UUID, dataSaida *dominio.Data) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAlunosDaTurma(ctx, acesso.TurmaID); err != nil {
			return err
		}
		antes, err := d.AlunoPorID(ctx, alunoID)
		if err != nil {
			return err
		}
		if !antes.Ativo {
			return nil // idempotente
		}
		saida := s.hoje()
		if dataSaida != nil {
			saida = *dataSaida
		}
		if saida.Before(antes.DataNascimento.Time) || saida.After(s.hoje().AddDate(1, 0, 0)) {
			return (&validacao{campos: map[string]string{"dataSaida": "A data de saída precisa ser posterior ao nascimento e no máximo um ano à frente."}}).resultado()
		}
		a := antes
		a.Ativo, a.DataSaida = false, &saida
		if _, err := d.SalvarAluno(ctx, a); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "aluno", alunoID, dominio.AcaoExclusao, antes, a, alunoID)
	})
}

// ReativarAluno reintegra um aluno que saiu da turma (RF-TUR-05).
func (s *Servico) ReativarAluno(ctx context.Context, ator dominio.Ator, alunoID uuid.UUID) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		antes, err := d.AlunoPorID(ctx, alunoID)
		if err != nil {
			return err
		}
		if antes.Ativo {
			return nil // idempotente
		}
		a := antes
		a.Ativo, a.DataSaida = true, nil
		if _, err := d.SalvarAluno(ctx, a); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "aluno", alunoID, dominio.AcaoAlteracao, antes, a, alunoID)
	})
}

// colador ordena nomes em pt-BR ignorando acentos e maiúsculas.
var colador = collate.New(language.BrazilianPortuguese, collate.Loose)

// RenumerarAlunos renumera os alunos ativos de 1 a N em ordem alfabética
// (RF-TUR-04). Só muda o número: a identidade e o histórico ficam (CT-09).
func (s *Servico) RenumerarAlunos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID) ([]dominio.Aluno, error) {
	var resultado []dominio.Aluno
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAlunosDaTurma(ctx, turmaID); err != nil {
			return err
		}
		ativos, err := d.Alunos(ctx, turmaID, false)
		if err != nil {
			return err
		}
		antes := map[uuid.UUID]int{}
		for _, a := range ativos {
			antes[a.ID] = a.Numero
		}
		slices.SortStableFunc(ativos, func(a, b dominio.Aluno) int {
			return colador.CompareString(strings.TrimSpace(a.Nome), strings.TrimSpace(b.Nome))
		})
		// O índice único não é adiável: afasta todos os números antes de regravar.
		if err := d.AfastarNumeros(ctx, turmaID, 5000); err != nil {
			return err
		}
		depois := map[uuid.UUID]int{}
		afetados := make([]uuid.UUID, 0, len(ativos))
		for i, a := range ativos {
			if err := d.DefinirNumero(ctx, a.ID, i+1); err != nil {
				return err
			}
			depois[a.ID] = i + 1
			afetados = append(afetados, a.ID)
		}
		if resultado, err = d.Alunos(ctx, turmaID, false); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "turma", turmaID, dominio.AcaoAlteracao,
			map[string]any{"numeros": antes}, map[string]any{"numeros": depois, "motivo": "renumeracao_alfabetica"}, afetados...)
	})
	return resultado, err
}
