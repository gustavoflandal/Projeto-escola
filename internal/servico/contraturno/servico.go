// Package contraturno implementa o marco M3b: atividades extracurriculares,
// matrículas, inscrições e registro de presença (ADR-0016, D-32).
// Sem nota, sem impacto na frequência escolar (RN-07).
package contraturno

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// Dados são as operações de banco que o serviço precisa.
type Dados interface {
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error

	// Atividades
	CriarAtividade(ctx context.Context, a dominio.Atividade, criadoPor uuid.UUID) (dominio.Atividade, error)
	BuscarAtividade(ctx context.Context, id uuid.UUID) (dominio.Atividade, error)
	ListarAtividades(ctx context.Context, responsavelID *uuid.UUID) ([]dominio.Atividade, error)
	AtualizarAtividadeAtiva(ctx context.Context, id uuid.UUID, ativa bool, ator uuid.UUID) error
	ExcluirAtividade(ctx context.Context, id uuid.UUID, ator uuid.UUID) error

	// Matrículas
	CriarMatricula(ctx context.Context, m dominio.MatriculaContraturno, criadoPor uuid.UUID) (dominio.MatriculaContraturno, error)
	BuscarMatricula(ctx context.Context, id uuid.UUID) (dominio.MatriculaContraturno, error)
	ListarMatriculas(ctx context.Context) ([]dominio.MatriculaContraturno, error)
	EncerrarMatricula(ctx context.Context, id uuid.UUID, ator uuid.UUID) error

	// Inscrições
	CriarInscricao(ctx context.Context, i dominio.InscricaoContraturno, criadoPor uuid.UUID) (dominio.InscricaoContraturno, error)
	BuscarInscricao(ctx context.Context, id uuid.UUID) (dominio.InscricaoContraturno, error)
	EncerrarInscricao(ctx context.Context, id uuid.UUID, ator uuid.UUID) error
	ParticipantesAtividade(ctx context.Context, atividadeID uuid.UUID) ([]dominio.Aluno, error)

	// Encontros e presença
	BuscarOuCriarEncontro(ctx context.Context, atividadeID uuid.UUID, data string) (dominio.Encontro, error)
	ListarEncontros(ctx context.Context, atividadeID uuid.UUID) ([]dominio.Encontro, error)
	ListarPresencas(ctx context.Context, encontroID uuid.UUID) ([]dominio.PresencaContraturno, error)
	UpsertPresenca(ctx context.Context, p dominio.PresencaContraturno) error
}

// Armazem dá acesso aos dados, dentro ou fora de transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico implementa as regras de negócio do contraturno.
type Servico struct {
	arm Armazem
}

// Novo cria o serviço.
func Novo(arm Armazem) *Servico { return &Servico{arm: arm} }

// erros de negócio
var (
	errAtividadeNaoEncontrada = dominio.NovoErro(dominio.TipoNaoEncontrado, "ATIVIDADE_NAO_ENCONTRADA", "Atividade não encontrada.")
	errSemPermissao           = dominio.NovoErro(dominio.TipoProibido, "SEM_PERMISSAO", "Você não tem permissão para esta ação.")
	errNomeObrigatorio        = dominio.NovoErro(dominio.TipoValidacao, "NOME_OBRIGATORIO", "O nome da atividade é obrigatório.")
	errNomeLongo              = dominio.NovoErro(dominio.TipoValidacao, "NOME_LONGO", fmt.Sprintf("O nome não pode ultrapassar %d caracteres.", dominio.MaxNomeAtividade))
	errResponsavelObrigatorio = dominio.NovoErro(dominio.TipoValidacao, "RESPONSAVEL_OBRIGATORIO", "O responsável pela atividade é obrigatório.")
	errEstadoPresencaInvalido = dominio.NovoErro(dominio.TipoValidacao, "ESTADO_PRESENCA_INVALIDO", "Estado de presença inválido. Use P ou F.")
	errMatriculaNaoEncontrada = dominio.NovoErro(dominio.TipoNaoEncontrado, "MATRICULA_NAO_ENCONTRADA", "Matrícula não encontrada.")
)

// podeGerir: quem pode criar/editar atividades e gerenciar matrículas.
func podeGerir(ator dominio.Ator) bool {
	return ator.EhAdmin() || ator.Perfil == dominio.PerfilCoordenacao
}

// podeVerAtividade: instrutor só vê as atividades em que é responsável.
func podeVerAtividade(ator dominio.Ator, atividadeResponsavelID uuid.UUID) bool {
	if podeGerir(ator) {
		return true
	}
	if ator.Perfil == dominio.PerfilInstrutor {
		return ator.UsuarioID == atividadeResponsavelID
	}
	return false
}

// --- Atividades ---

// CriarAtividade cadastra uma nova atividade. Somente coordenação/admin.
func (s *Servico) CriarAtividade(ctx context.Context, req dominio.CriarAtividadeReq, ator dominio.Ator) (dominio.Atividade, error) {
	if !podeGerir(ator) {
		return dominio.Atividade{}, errSemPermissao
	}
	if err := validarNomeAtividade(req.Nome); err != nil {
		return dominio.Atividade{}, err
	}
	if req.ResponsavelID == uuid.Nil {
		return dominio.Atividade{}, errResponsavelObrigatorio
	}

	a := dominio.Atividade{
		Nome:          req.Nome,
		Descricao:     req.Descricao,
		ResponsavelID: req.ResponsavelID,
		DiasSemanaN:   req.DiasSemanaN,
		HoraInicio:    req.HoraInicio,
		HoraFim:       req.HoraFim,
		Ativa:         true,
	}

	// A mudança e o registro de auditoria saem na mesma transação; sem o registro, não há mudança
	// (regra 7, ADR-0018).
	var criada dominio.Atividade
	err := s.arm.EmTransacao(ctx, func(d Dados) error {
		var err error
		if criada, err = d.CriarAtividade(ctx, a, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_atividade", criada.ID, dominio.AcaoCadastro, nil, criada)
	})
	if err != nil {
		return dominio.Atividade{}, err
	}
	return criada, nil
}

// ListarAtividades retorna as atividades visíveis para o ator.
// Instrutor vê só as suas; coordenação/admin vê todas.
func (s *Servico) ListarAtividades(ctx context.Context, ator dominio.Ator) ([]dominio.Atividade, error) {
	var responsavelID *uuid.UUID
	if ator.Perfil == dominio.PerfilInstrutor {
		responsavelID = &ator.UsuarioID
	} else if !podeGerir(ator) {
		return nil, errSemPermissao
	}
	return s.arm.Dados().ListarAtividades(ctx, responsavelID)
}

// BuscarAtividade retorna uma atividade; 404 se o ator não tem acesso.
func (s *Servico) BuscarAtividade(ctx context.Context, id uuid.UUID, ator dominio.Ator) (dominio.Atividade, error) {
	a, err := s.arm.Dados().BuscarAtividade(ctx, id)
	if err != nil {
		return dominio.Atividade{}, err
	}
	if !podeVerAtividade(ator, a.ResponsavelID) {
		return dominio.Atividade{}, errAtividadeNaoEncontrada
	}
	return a, nil
}

// DesativarAtividade desativa uma atividade (exclusão lógica via ativa=false).
func (s *Servico) DesativarAtividade(ctx context.Context, id uuid.UUID, ator dominio.Ator) error {
	if !podeGerir(ator) {
		return errSemPermissao
	}
	return s.arm.EmTransacao(ctx, func(d Dados) error {
		if err := d.AtualizarAtividadeAtiva(ctx, id, false, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_atividade", id, dominio.AcaoExclusao,
			map[string]any{"ativa": true}, map[string]any{"ativa": false})
	})
}

// ReativarAtividade reactiva uma atividade desativada.
func (s *Servico) ReativarAtividade(ctx context.Context, id uuid.UUID, ator dominio.Ator) error {
	if !podeGerir(ator) {
		return errSemPermissao
	}
	return s.arm.EmTransacao(ctx, func(d Dados) error {
		if err := d.AtualizarAtividadeAtiva(ctx, id, true, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_atividade", id, dominio.AcaoAlteracao,
			map[string]any{"ativa": false}, map[string]any{"ativa": true})
	})
}

// ExcluirAtividade remove permanentemente uma atividade inativa.
// Retorna erro de validação se a atividade estiver ativa.
func (s *Servico) ExcluirAtividade(ctx context.Context, id uuid.UUID, ator dominio.Ator) error {
	if !podeGerir(ator) {
		return errSemPermissao
	}
	a, err := s.arm.Dados().BuscarAtividade(ctx, id)
	if err != nil {
		return errAtividadeNaoEncontrada
	}
	if a.Ativa {
		return dominio.NovoErro(dominio.TipoValidacao, "ATIVIDADE_ATIVA", "Desative a atividade antes de excluí-la.")
	}
	return s.arm.EmTransacao(ctx, func(d Dados) error {
		if err := d.ExcluirAtividade(ctx, id, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_atividade", id, dominio.AcaoExclusao, a, nil)
	})
}

// --- Matrículas ---

// CriarMatricula matricula um aluno no contraturno. Somente coordenação/admin.
func (s *Servico) CriarMatricula(ctx context.Context, req dominio.CriarMatriculaReq, ator dominio.Ator) (dominio.MatriculaContraturno, error) {
	if !podeGerir(ator) {
		return dominio.MatriculaContraturno{}, errSemPermissao
	}
	m := dominio.MatriculaContraturno{AlunoID: req.AlunoID}
	var criada dominio.MatriculaContraturno
	err := s.arm.EmTransacao(ctx, func(d Dados) error {
		var err error
		if criada, err = d.CriarMatricula(ctx, m, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_matricula", criada.ID, dominio.AcaoCadastro, nil, criada, criada.AlunoID)
	})
	if err != nil {
		return dominio.MatriculaContraturno{}, err
	}
	return criada, nil
}

// ListarMatriculas lista todas as matrículas. Somente coordenação/admin.
func (s *Servico) ListarMatriculas(ctx context.Context, ator dominio.Ator) ([]dominio.MatriculaContraturno, error) {
	if !podeGerir(ator) {
		return nil, errSemPermissao
	}
	return s.arm.Dados().ListarMatriculas(ctx)
}

// EncerrarMatricula encerra logicamente a matrícula.
func (s *Servico) EncerrarMatricula(ctx context.Context, id uuid.UUID, ator dominio.Ator) error {
	if !podeGerir(ator) {
		return errSemPermissao
	}
	m, err := s.arm.Dados().BuscarMatricula(ctx, id)
	if err != nil {
		return errMatriculaNaoEncontrada
	}
	return s.arm.EmTransacao(ctx, func(d Dados) error {
		if err := d.EncerrarMatricula(ctx, id, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_matricula", m.ID, dominio.AcaoExclusao, m, nil, m.AlunoID)
	})
}

// --- Inscrições ---

// CriarInscricao inscreve um aluno matriculado em uma atividade.
func (s *Servico) CriarInscricao(ctx context.Context, req dominio.CriarInscricaoReq, ator dominio.Ator) (dominio.InscricaoContraturno, error) {
	if !podeGerir(ator) {
		return dominio.InscricaoContraturno{}, errSemPermissao
	}
	i := dominio.InscricaoContraturno{MatriculaID: req.MatriculaID, AtividadeID: req.AtividadeID}
	var criada dominio.InscricaoContraturno
	err := s.arm.EmTransacao(ctx, func(d Dados) error {
		var err error
		if criada, err = d.CriarInscricao(ctx, i, ator.UsuarioID); err != nil {
			return err
		}
		alunos, err := alunosDaMatricula(ctx, d, criada.MatriculaID)
		if err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_inscricao", criada.ID, dominio.AcaoCadastro, nil, criada, alunos...)
	})
	if err != nil {
		return dominio.InscricaoContraturno{}, err
	}
	return criada, nil
}

// EncerrarInscricao encerra uma inscrição.
func (s *Servico) EncerrarInscricao(ctx context.Context, id uuid.UUID, ator dominio.Ator) error {
	if !podeGerir(ator) {
		return errSemPermissao
	}
	insc, err := s.arm.Dados().BuscarInscricao(ctx, id)
	if err != nil {
		return dominio.NovoErro(dominio.TipoNaoEncontrado, "INSCRICAO_NAO_ENCONTRADA", "Inscrição não encontrada.")
	}
	return s.arm.EmTransacao(ctx, func(d Dados) error {
		if err := d.EncerrarInscricao(ctx, id, ator.UsuarioID); err != nil {
			return err
		}
		alunos, err := alunosDaMatricula(ctx, d, insc.MatriculaID)
		if err != nil {
			return err
		}
		return auditar(ctx, d, ator, "contraturno_inscricao", insc.ID, dominio.AcaoExclusao, insc, nil, alunos...)
	})
}

// ParticipantesAtividade lista os alunos inscritos. Instrutor vê só o nome (D-30).
func (s *Servico) ParticipantesAtividade(ctx context.Context, atividadeID uuid.UUID, ator dominio.Ator) ([]dominio.Aluno, error) {
	a, err := s.arm.Dados().BuscarAtividade(ctx, atividadeID)
	if err != nil {
		return nil, errAtividadeNaoEncontrada
	}
	if !podeVerAtividade(ator, a.ResponsavelID) {
		return nil, errAtividadeNaoEncontrada
	}
	return s.arm.Dados().ParticipantesAtividade(ctx, atividadeID)
}

// --- Encontros e presença ---

// ListarEncontros retorna os encontros de uma atividade.
func (s *Servico) ListarEncontros(ctx context.Context, atividadeID uuid.UUID, ator dominio.Ator) ([]dominio.Encontro, error) {
	a, err := s.arm.Dados().BuscarAtividade(ctx, atividadeID)
	if err != nil {
		return nil, errAtividadeNaoEncontrada
	}
	if !podeVerAtividade(ator, a.ResponsavelID) {
		return nil, errAtividadeNaoEncontrada
	}
	return s.arm.Dados().ListarEncontros(ctx, atividadeID)
}

// ListarPresencas retorna a grade de presença de um encontro.
func (s *Servico) ListarPresencas(ctx context.Context, atividadeID, encontroID uuid.UUID, ator dominio.Ator) ([]dominio.PresencaContraturno, error) {
	a, err := s.arm.Dados().BuscarAtividade(ctx, atividadeID)
	if err != nil {
		return nil, errAtividadeNaoEncontrada
	}
	if !podeVerAtividade(ator, a.ResponsavelID) {
		return nil, errAtividadeNaoEncontrada
	}
	return s.arm.Dados().ListarPresencas(ctx, encontroID)
}

// GravarPresencas grava (upsert) toda a grade de presença de um encontro.
// Idempotente: enviar o mesmo lote duas vezes produz o mesmo resultado.
func (s *Servico) GravarPresencas(ctx context.Context, atividadeID uuid.UUID, data string, req dominio.GradePresencaReq, ator dominio.Ator) error {
	a, err := s.arm.Dados().BuscarAtividade(ctx, atividadeID)
	if err != nil {
		return errAtividadeNaoEncontrada
	}
	if !podeVerAtividade(ator, a.ResponsavelID) {
		return errAtividadeNaoEncontrada
	}

	for _, item := range req.Presencas {
		if !item.Estado.Valido() {
			return errEstadoPresencaInvalido
		}
	}

	return s.arm.EmTransacao(ctx, func(d Dados) error {
		enc, err := d.BuscarOuCriarEncontro(ctx, atividadeID, data)
		if err != nil {
			return err
		}
		for _, item := range req.Presencas {
			p := dominio.PresencaContraturno{
				EncontroID: enc.ID,
				AlunoID:    item.AlunoID,
				Estado:     item.Estado,
				Observacao: item.Observacao,
				LancadoPor: ator.UsuarioID,
			}
			if err := d.UpsertPresenca(ctx, p); err != nil {
				return err
			}
		}
		alunos := make([]uuid.UUID, 0, len(req.Presencas))
		for _, item := range req.Presencas {
			alunos = append(alunos, item.AlunoID)
		}
		return auditar(ctx, d, ator, "contraturno_encontro", enc.ID, dominio.AcaoAlteracao, nil,
			map[string]any{"lancamentos": len(req.Presencas)}, alunos...)
	})
}

// --- helpers ---

// auditar registra a mudança na transação corrente (regra 7, ADR-0018): o erro sobe e desfaz a
// transação. A origem (tela, dispositivo, navegador, IP) vem do ator; os alunos, só por id.
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, antes, depois, alunos...)); err != nil {
		return fmt.Errorf("auditar %s: %w", entidade, err)
	}
	return nil
}

// alunosDaMatricula devolve o aluno da matrícula, para o registro de inscrição.
func alunosDaMatricula(ctx context.Context, d Dados, matriculaID uuid.UUID) ([]uuid.UUID, error) {
	m, err := d.BuscarMatricula(ctx, matriculaID)
	if err != nil {
		return nil, fmt.Errorf("buscar matrícula da inscrição: %w", err)
	}
	return []uuid.UUID{m.AlunoID}, nil
}

func validarNomeAtividade(nome string) error {
	if nome == "" {
		return errNomeObrigatorio
	}
	if utf8.RuneCountInString(nome) > dominio.MaxNomeAtividade {
		return errNomeLongo
	}
	return nil
}

// ConferirAtividade confere o vínculo do ator com a atividade: coordenação e administração, ou o
// instrutor responsável. Atividade inexistente ou fora do alcance responde 404. Serve à impressão
// registrada pela auditoria (ADR-0018).
func (s *Servico) ConferirAtividade(ctx context.Context, atividadeID uuid.UUID, ator dominio.Ator) error {
	a, err := s.arm.Dados().BuscarAtividade(ctx, atividadeID)
	if err != nil || !podeVerAtividade(ator, a.ResponsavelID) {
		return errAtividadeNaoEncontrada
	}
	return nil
}
