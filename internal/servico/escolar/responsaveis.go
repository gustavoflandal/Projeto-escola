package escolar

import (
	"context"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Responsaveis lista os responsáveis do aluno. Sem regência (nem coordenação ou
// administração), telefone e e-mail são omitidos (D-07).
func (s *Servico) Responsaveis(ctx context.Context, ator dominio.Ator, alunoID uuid.UUID) ([]dominio.Responsavel, error) {
	d := s.armazem.Dados()
	acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
	if err != nil {
		return nil, err
	}
	ps, err := d.Responsaveis(ctx, alunoID)
	if err != nil {
		return nil, err
	}
	if ps == nil {
		ps = []dominio.Responsavel{}
	}
	if !acesso.VeContatos() {
		for i := range ps {
			ps[i].Telefone, ps[i].Email = nil, nil
		}
	}
	return ps, nil
}

// DadosResponsavel traz os campos de criação e alteração (PATCH: só os enviados).
type DadosResponsavel struct {
	Nome       *string `json:"nome"`
	Parentesco *string `json:"parentesco"`
	Telefone   *string `json:"telefone"`
	Email      *string `json:"email"`
	Principal  *bool   `json:"principal"`
}

// alteraCadastro informa se a requisição muda dados do cadastro (e não só a marca de principal).
func (d DadosResponsavel) alteraCadastro() bool {
	return d.Nome != nil || d.Parentesco != nil || d.Telefone != nil || d.Email != nil
}

func aplicarResponsavel(p *dominio.Responsavel, dados DadosResponsavel, criacao bool) error {
	var v validacao
	if dados.Nome != nil || criacao {
		p.Nome = v.texto("nome", deref(dados.Nome), true, 120)
	}
	if dados.Parentesco != nil {
		p.Parentesco = v.texto("parentesco", *dados.Parentesco, false, 40)
	}
	if dados.Telefone != nil {
		t := v.texto("telefone", *dados.Telefone, false, 20)
		p.Telefone = vazioParaNulo(t)
	}
	if dados.Email != nil {
		e := strings.ToLower(v.texto("email", *dados.Email, false, 254))
		if e != "" {
			if a, err := mail.ParseAddress(e); err != nil || a.Address != e {
				v.erro("email", "E-mail inválido.")
			}
		}
		p.Email = vazioParaNulo(e)
	}
	return v.resultado()
}

func vazioParaNulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var errEmailDeOutraTurma = dominio.NovoErro(dominio.TipoConflito, "EMAIL_RESPONSAVEL_EM_USO",
	"Este e-mail já pertence ao responsável de um aluno de outra turma. Peça à secretaria para fazer o vínculo.").
	ComCampo("email", "E-mail já cadastrado em outra turma.")

var errCadastroCompartilhado = dominio.NovoErro(dominio.TipoProibido, "RESPONSAVEL_COMPARTILHADO",
	"Este responsável também está ligado a aluno de outra turma; só a secretaria pode alterar o cadastro.")

// geriTodas informa se o ator pode gerir todas as turmas da lista (administração,
// ou regência de cada uma). É o que autoriza mexer num cadastro compartilhado.
func geriTodas(ctx context.Context, d Dados, ator dominio.Ator, turmas []uuid.UUID) (bool, error) {
	if ator.EhAdmin() {
		return true, nil
	}
	for _, t := range turmas {
		v, _, err := d.Vinculo(ctx, ator.UsuarioID, t)
		if err != nil {
			return false, err
		}
		if !v.Regente {
			return false, nil
		}
	}
	return true, nil
}

// AdicionarResponsavel cadastra o responsável do aluno (D-07). Se o e-mail já
// pertence a um responsável, só reaproveita o cadastro (irmãos) quando o ator
// gere todas as turmas a que ele já está ligado; o cadastro existente nunca é
// sobrescrito por esta operação (revisão de segurança do M1).
func (s *Servico) AdicionarResponsavel(ctx context.Context, ator dominio.Ator, alunoID uuid.UUID, dados DadosResponsavel) (dominio.Responsavel, error) {
	var p dominio.Responsavel
	if err := aplicarResponsavel(&p, dados, true); err != nil {
		return p, err
	}
	principal := deref(dados.Principal)
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if _, err := d.AlunoPorID(ctx, alunoID); err != nil { // trava o aluno: principal sem corrida
			return err
		}
		acao := dominio.AcaoCadastro
		if p.Email != nil {
			existente, achou, err := d.ResponsavelPorEmail(ctx, *p.Email)
			if err != nil {
				return err
			}
			if achou {
				turmas, err := d.TurmasDoResponsavel(ctx, existente.ID)
				if err != nil {
					return err
				}
				pode, err := geriTodas(ctx, d, ator, turmas)
				if err != nil {
					return err
				}
				if !pode {
					return errEmailDeOutraTurma
				}
				p, acao = existente, dominio.AcaoAlteracao
			}
		}
		if p.ID == uuid.Nil {
			if p.ID, err = d.SalvarResponsavel(ctx, p); err != nil {
				return err
			}
		}
		if err := d.VincularResponsavel(ctx, alunoID, p.ID, principal); err != nil {
			return err
		}
		p.Principal = principal
		return auditar(ctx, d, ator, "responsavel", p.ID, acao, nil, map[string]any{"responsavel": p, "alunoId": alunoID, "vinculo": "criado"}, alunoID)
	})
	return p, err
}

// AlterarResponsavel altera o cadastro e a marca de principal. Mudar nome,
// parentesco ou contatos de um cadastro compartilhado com turma fora do alcance
// do ator é recusado (403).
func (s *Servico) AlterarResponsavel(ctx context.Context, ator dominio.Ator, alunoID, responsavelID uuid.UUID, dados DadosResponsavel) (dominio.Responsavel, error) {
	var resultado dominio.Responsavel
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if _, err := d.AlunoPorID(ctx, alunoID); err != nil {
			return err
		}
		antes, err := d.ResponsavelDoAluno(ctx, alunoID, responsavelID)
		if err != nil {
			return err
		}
		p := antes
		if dados.alteraCadastro() {
			turmas, err := d.TurmasDoResponsavel(ctx, responsavelID)
			if err != nil {
				return err
			}
			pode, err := geriTodas(ctx, d, ator, turmas)
			if err != nil {
				return err
			}
			if !pode {
				return errCadastroCompartilhado
			}
			if err := aplicarResponsavel(&p, dados, false); err != nil {
				return err
			}
			if _, err := d.SalvarResponsavel(ctx, p); err != nil {
				return err
			}
		}
		if dados.Principal != nil {
			p.Principal = *dados.Principal
		}
		if err := d.VincularResponsavel(ctx, alunoID, responsavelID, p.Principal); err != nil {
			return err
		}
		resultado = p
		return auditar(ctx, d, ator, "responsavel", responsavelID, dominio.AcaoAlteracao, antes, p, alunoID)
	})
	return resultado, err
}

// RemoverResponsavel desfaz o vínculo; o responsável sem alunos fica inativo.
func (s *Servico) RemoverResponsavel(ctx context.Context, ator dominio.Ator, alunoID, responsavelID uuid.UUID) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Aluno(ctx, d, ator, alunoID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		antes, err := d.ResponsavelDoAluno(ctx, alunoID, responsavelID)
		if err != nil {
			return err
		}
		if err := d.DesvincularResponsavel(ctx, alunoID, responsavelID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "responsavel", responsavelID, dominio.AcaoExclusao,
			map[string]any{"responsavel": antes, "alunoId": alunoID}, nil, alunoID)
	})
}
