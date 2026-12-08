// Package autorizacao decide o alcance de um usuário a partir do vínculo com a
// turma (ADR-0004). Sem vínculo, a resposta é 404, que não revela a existência
// do recurso. Com vínculo e sem permissão para a ação, é 403.
package autorizacao

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// Dados de que a autorização precisa.
type Dados interface {
	Vinculo(ctx context.Context, usuarioID, turmaID uuid.UUID) (dominio.Vinculo, bool, error)
	TurmaDoAluno(ctx context.Context, alunoID uuid.UUID) (uuid.UUID, error)
	TurmaDoDiaLetivo(ctx context.Context, diaID uuid.UUID) (uuid.UUID, error)
}

var (
	// ErrNaoEncontrada é devolvida para turma inexistente ou fora do alcance.
	ErrNaoEncontrada = dominio.NovoErro(dominio.TipoNaoEncontrado, "TURMA_NAO_ENCONTRADA", "Turma não encontrada.")
	// ErrSemPermissao é devolvida quando há vínculo, mas a ação não é permitida.
	ErrSemPermissao = dominio.NovoErro(dominio.TipoProibido, "SEM_PERMISSAO", "Você não tem permissão para esta ação.")
	// ErrTurmaInativa: turma desativada é somente leitura para quem não é administrador (D-19).
	ErrTurmaInativa = dominio.NovoErro(dominio.TipoProibido, "TURMA_INATIVA", "Esta turma está desativada e pode apenas ser consultada.")
)

// Acesso descreve o que o ator pode fazer numa turma.
type Acesso struct {
	TurmaID uuid.UUID
	Vinculo dominio.Vinculo
	ator    dominio.Ator
}

// PodeGerir: quem gerencia alunos, calendário, responsáveis e dados da turma
// (ADR-0014, D-179): administração e coordenação.
func (a Acesso) PodeGerir() bool {
	return dominio.PodeGerirTurma(a.ator, a.Vinculo.Organizacao, a.Vinculo.Regente)
}

// VeContatos: telefone e e-mail de responsáveis (D-07).
func (a Acesso) VeContatos() bool { return a.ator.VeEscolaToda() || a.Vinculo.Regente }

// LecionaDisciplina: o ator é professor da disciplina na turma.
func (a Acesso) LecionaDisciplina(disciplinaID uuid.UUID) bool {
	return slices.Contains(a.Vinculo.Disciplinas, disciplinaID)
}

// ExigirGerir devolve 403 se o ator não pode gerir a turma, ou se a turma está
// desativada e o ator não é administrador.
func (a Acesso) ExigirGerir() error {
	if !a.PodeGerir() {
		return ErrSemPermissao
	}
	if !a.Vinculo.TurmaAtiva && !a.ator.EhAdmin() {
		return ErrTurmaInativa
	}
	return nil
}

// PodeLancar: quem grava chamada e conteúdo de uma aula (ADR-0015):
// administração; o regente na turma com regente; na turma por disciplina, o
// professor do vínculo da disciplina da aula. A coordenação só lê, mesmo que
// tenha ficado registrada como regente ou professora depois de mudar de perfil.
func (a Acesso) PodeLancar(disciplinaID *uuid.UUID) bool {
	switch {
	case a.ator.EhAdmin():
		return true
	case a.ator.Perfil != dominio.PerfilProfessor:
		return false
	case a.Vinculo.Organizacao == dominio.OrganizacaoPorDisciplina:
		return disciplinaID != nil && a.LecionaDisciplina(*disciplinaID)
	default:
		return a.Vinculo.Regente
	}
}

// ExigirLancar devolve 403 se o ator não lança a aula, ou se a turma está
// desativada e o ator não é administrador (D-19).
func (a Acesso) ExigirLancar(disciplinaID *uuid.UUID) error {
	if !a.PodeLancar(disciplinaID) {
		return ErrSemPermissao
	}
	if !a.Vinculo.TurmaAtiva && !a.ator.EhAdmin() {
		return ErrTurmaInativa
	}
	return nil
}

// PodeAjustarNotaFinal: quem ajusta a nota final do ano numa disciplina (D-43; contrato do M8,
// seção 8): só o professor que pode lançar avaliação naquela disciplina e turma, pela regra de
// PodeLancar. Administração e coordenação veem o ajuste, mas não o fazem: a ADR-0017 diz "o
// professor da disciplina".
func (a Acesso) PodeAjustarNotaFinal(disciplinaID uuid.UUID) bool {
	return a.ExigirAjustarNotaFinal(disciplinaID) == nil
}

// VeJustificativaDoAjuste: quem recebe o texto da justificativa do ajuste da nota final no quadro de
// médias (D-65 B, minimização da LGPD): o professor da disciplina, pelo mesmo vínculo de
// PodeAjustarNotaFinal mas sem exigir turma ativa, ajuste ligado ou período aberto (ele continua vendo
// depois do fechamento), e a coordenação e a administração. Os demais veem só a marca do ajuste. Vale no
// quadro e na tela do boletim (D-68 B); o boletim impresso, entregue à família, traz o texto.
func (a Acesso) VeJustificativaDoAjuste(disciplinaID uuid.UUID) bool {
	if a.ator.VeEscolaToda() {
		return true
	}
	return a.ator.Perfil == dominio.PerfilProfessor && a.PodeLancar(&disciplinaID)
}

// ExigirAjustarNotaFinal devolve 403 se o ator não ajusta a nota final da disciplina, ou se a
// turma está desativada (D-19).
func (a Acesso) ExigirAjustarNotaFinal(disciplinaID uuid.UUID) error {
	if a.ator.Perfil != dominio.PerfilProfessor || !a.PodeLancar(&disciplinaID) {
		return ErrSemPermissao
	}
	if !a.Vinculo.TurmaAtiva {
		return ErrTurmaInativa
	}
	return nil
}

// Turma confere se o ator enxerga a turma e devolve o acesso.
func Turma(ctx context.Context, d Dados, ator dominio.Ator, turmaID uuid.UUID) (Acesso, error) {
	v, existe, err := d.Vinculo(ctx, ator.UsuarioID, turmaID)
	if err != nil {
		return Acesso{}, err
	}
	if !existe || (!v.Existe && !ator.VeEscolaToda()) {
		return Acesso{}, ErrNaoEncontrada
	}
	return Acesso{TurmaID: turmaID, Vinculo: v, ator: ator}, nil
}

// Aluno resolve a turma de origem do aluno e aplica a mesma conferência.
func Aluno(ctx context.Context, d Dados, ator dominio.Ator, alunoID uuid.UUID) (Acesso, error) {
	turmaID, err := d.TurmaDoAluno(ctx, alunoID)
	if err != nil {
		return Acesso{}, err
	}
	return Turma(ctx, d, ator, turmaID)
}

// DiaLetivo resolve a turma de origem do dia e aplica a mesma conferência.
func DiaLetivo(ctx context.Context, d Dados, ator dominio.Ator, diaID uuid.UUID) (Acesso, error) {
	turmaID, err := d.TurmaDoDiaLetivo(ctx, diaID)
	if err != nil {
		return Acesso{}, err
	}
	return Turma(ctx, d, ator, turmaID)
}

// ExigirAdmin devolve 403 para quem não é administrador.
func ExigirAdmin(ator dominio.Ator) error {
	if !ator.EhAdmin() {
		return ErrSemPermissao
	}
	return nil
}

// ExigirLeituraDaEscola devolve 403 para quem não é coordenação nem administração.
func ExigirLeituraDaEscola(ator dominio.Ator) error {
	if !ator.VeEscolaToda() {
		return ErrSemPermissao
	}
	return nil
}
