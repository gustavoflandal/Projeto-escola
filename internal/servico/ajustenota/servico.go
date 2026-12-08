// Package ajustenota é o serviço do ajuste da nota final pelo professor (D-43; ADR-0017, item 5b;
// contrato do M8, seções 7, 8 e 10.6).
//
// O ajuste é só da nota final do ano de um aluno numa disciplina, nunca de um período. Quem decide
// se um valor cabe na regra é o pacote calculo (ValidarAjuste, IntervaloDoAjuste, ComporNotaFinal): este
// serviço confere o vínculo, lê a turma pela mesma apuração do quadro, chama o cálculo, grava e audita.
package ajustenota

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/quadro"
)

// MaxJustificativa é o tamanho máximo da justificativa (contrato do M8, seção 7).
const MaxJustificativa = 500

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	apuracao.Dados
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	BuscarTurmaDisciplina(ctx context.Context, turmaID, disciplinaID uuid.UUID) (uuid.UUID, error)
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	TravarTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) error
	AjusteDoAluno(ctx context.Context, turmaDisciplinaID, alunoID uuid.UUID) (*dominio.AjusteNotaFinal, error)
	GravarAjuste(ctx context.Context, a dominio.AjusteNotaFinal) (uuid.UUID, error)
	RemoverAjuste(ctx context.Context, turmaDisciplinaID, alunoID uuid.UUID) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço do ajuste da nota final.
type Servico struct {
	armazem Armazem
	relogio func() time.Time
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico { return &Servico{armazem: a, relogio: time.Now} }

// ComRelogio troca o relógio que carimba o ajuste (testes).
func (s *Servico) ComRelogio(r func() time.Time) *Servico { s.relogio = r; return s }

// Corpo é o corpo do PUT (contrato 10.6). A nota é ponteiro para distinguir "ausente" de zero.
type Corpo struct {
	Nota          *dominio.NotaTexto `json:"nota"`
	Justificativa string             `json:"justificativa"`
}

func regra(codigo string, args ...any) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoRegraViolada, codigo, msg(codigo, args...))
}

func naoEncontrado(codigo string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoNaoEncontrado, codigo, msg(codigo))
}

// Ajustar lança ou altera o ajuste da nota final do aluno na disciplina e devolve a célula do quadro
// (contrato 10.6). É idempotente: o mesmo ajuste do mesmo autor, de novo, não grava nem audita. Ordem real: o
// transporte decodifica o corpo e os identificadores do caminho (400 CORPO_INVALIDO e 404 de id malformado);
// aqui vêm o vínculo com a turma (404), o poder de ajustar (403), a disciplina e o aluno (404), a presença e o
// tamanho dos campos (400), o último período (422), o aluno ativo (422) e o cálculo (422; só as casas a mais da
// nota saem como 400 DADOS_INVALIDOS, no meio das regras, porque dependem do perfil).
func (s *Servico) Ajustar(ctx context.Context, ator dominio.Ator, turmaID, alunoID, disciplinaID uuid.UUID, c Corpo) (quadro.CelulaQuadro, error) {
	var cel quadro.CelulaQuadro
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, td, aluno, err := s.resolver(ctx, d, ator, turmaID, alunoID, disciplinaID)
		if err != nil {
			return err
		}
		// O formato do corpo vem depois do vínculo: quem não tem acesso recebe 404 e não uma pista sobre o corpo.
		if err := validarFormato(c); err != nil {
			return err
		}
		if err := d.TravarTurmaDisciplina(ctx, td); err != nil {
			return err
		}
		t, err := apuracao.Carregar(ctx, d, turmaID)
		if err != nil {
			return err
		}
		if err := ultimoPeriodoAberto(t, td); err != nil {
			return err
		}
		if !aluno.Ativo {
			return regra("ALUNO_INATIVO")
		}

		nota, _ := c.Nota.Valor() // validarFormato já recusou a nota inválida
		linha := t.Celula(alunoID, td, apuracao.OpcoesCelula{}).Linha
		calculada, perfil := linha.NotaFinal.Calculada, linha.Perfil
		if err := calculo.ValidarAjuste(calculada, nota, perfil); err != nil {
			return erroDoCalculo(err, calculada, perfil)
		}

		novo := dominio.AjusteNotaFinal{
			TurmaDisciplinaID: td, AlunoID: alunoID, Nota: nota, NotaCalculada: calculada.Exibida,
			Justificativa: strings.TrimSpace(c.Justificativa), AjustadoPor: ator.UsuarioID, AjustadoEm: s.relogio(),
		}
		anterior, err := d.AjusteDoAluno(ctx, td, alunoID)
		if err != nil {
			return err
		}
		if anterior == nil || !igual(*anterior, novo) {
			id, err := d.GravarAjuste(ctx, novo)
			if err != nil {
				return err
			}
			novo.ID = id
			if err := auditar(ctx, d, ator, alunoID, anterior, &novo); err != nil {
				return err
			}
		}

		// A célula devolvida sai da apuração depois da gravação, como o quadro a mostraria.
		t, err = apuracao.Carregar(ctx, d, turmaID)
		if err != nil {
			return err
		}
		cel = quadro.MontarCelula(t, aluno, tdInfo(t, td), acesso)
		return nil
	})
	return cel, err
}

// Retirar retira o ajuste: a nota final volta a ser a calculada (contrato 10.6). 404
// AJUSTE_NAO_ENCONTRADO se não há ajuste gravado.
func (s *Servico) Retirar(ctx context.Context, ator dominio.Ator, turmaID, alunoID, disciplinaID uuid.UUID) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		_, td, _, err := s.resolver(ctx, d, ator, turmaID, alunoID, disciplinaID)
		if err != nil {
			return err
		}
		if err := d.TravarTurmaDisciplina(ctx, td); err != nil {
			return err
		}
		t, err := apuracao.Carregar(ctx, d, turmaID)
		if err != nil {
			return err
		}
		if err := ultimoPeriodoAberto(t, td); err != nil {
			return err
		}
		anterior, err := d.AjusteDoAluno(ctx, td, alunoID)
		if err != nil {
			return err
		}
		if anterior == nil {
			return naoEncontrado("AJUSTE_NAO_ENCONTRADO")
		}
		if err := d.RemoverAjuste(ctx, td, alunoID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, alunoID, anterior, nil)
	})
}

// resolver confere quem pode agir e devolve o acesso, o vínculo turma x disciplina e o aluno. A
// autorização vem primeiro (regra 5): sem vínculo com a turma, 404; com vínculo e sem poder de ajustar
// (coordenação, administração, professor de outra disciplina), 403; só então a disciplina e o aluno.
func (s *Servico) resolver(ctx context.Context, d Dados, ator dominio.Ator, turmaID, alunoID, disciplinaID uuid.UUID) (autorizacao.Acesso, uuid.UUID, dominio.Aluno, error) {
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return acesso, uuid.Nil, dominio.Aluno{}, err
	}
	if err := acesso.ExigirAjustarNotaFinal(disciplinaID); err != nil {
		return acesso, uuid.Nil, dominio.Aluno{}, err
	}
	td, err := d.BuscarTurmaDisciplina(ctx, turmaID, disciplinaID)
	if errors.Is(err, repositorio.ErrTurmaNaoEncontrada) {
		return acesso, uuid.Nil, dominio.Aluno{}, naoEncontrado("DISCIPLINA_NAO_ENCONTRADA")
	}
	if err != nil {
		return acesso, uuid.Nil, dominio.Aluno{}, err
	}
	alunos, err := d.Alunos(ctx, turmaID, true)
	if err != nil {
		return acesso, uuid.Nil, dominio.Aluno{}, fmt.Errorf("listar alunos: %w", err)
	}
	for _, a := range alunos {
		if a.ID == alunoID {
			return acesso, td, a, nil
		}
	}
	return acesso, uuid.Nil, dominio.Aluno{}, dominio.NovoErro(dominio.TipoNaoEncontrado, "BOLETIM_ALUNO_NAO_ENCONTRADO", msg("ALUNO_NAO_ENCONTRADO"))
}

func notaValida(n *dominio.NotaTexto) bool { _, ok := n.Valor(); return ok }

// validarFormato confere o corpo: nota presente e justificativa de 1 a 500 caracteres, sem só espaços.
func validarFormato(c Corpo) error {
	e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", msg("DADOS_INVALIDOS"))
	invalido := false
	switch {
	case c.Nota == nil:
		e, invalido = e.ComCampo("nota", msg("campo.obrigatorio")), true
	case !notaValida(c.Nota):
		e, invalido = e.ComCampo("nota", msg("campo.nota_invalida")), true
	}
	j := strings.TrimSpace(c.Justificativa)
	if j == "" || utf8.RuneCountInString(j) > MaxJustificativa {
		e, invalido = e.ComCampo("justificativa", msg("campo.justificativa", MaxJustificativa)), true
	}
	if !invalido {
		return nil
	}
	return e
}

// ultimoPeriodoAberto recusa a operação com o último período da disciplina fechado (D-43, seção 7).
func ultimoPeriodoAberto(t *apuracao.Turma, tdID uuid.UUID) error {
	if len(t.Periodos) > 0 && !t.Aberto(tdID, len(t.Periodos)-1) {
		return regra("PERIODO_FINAL_FECHADO")
	}
	return nil
}

// erroDoCalculo traduz os erros de calculo.ValidarAjuste em erros de domínio. Fora da escala e fora do
// limite são o mesmo erro para a tela: o intervalo da mensagem já vem cortado na escala.
func erroDoCalculo(err error, calculada *calculo.MediaFinal, p calculo.PerfilEfetivo) error {
	switch {
	case errors.Is(err, calculo.ErrAjusteDesligado):
		return regra("AJUSTE_DESLIGADO")
	case errors.Is(err, calculo.ErrSemNotaCalculada):
		return regra("SEM_NOTA_CALCULADA")
	case errors.Is(err, calculo.ErrAjusteCasas):
		return dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", msg("DADOS_INVALIDOS")).
			ComCampo("nota", msg("campo.casas", p.Casas))
	case errors.Is(err, calculo.ErrAjusteForaDaEscala), errors.Is(err, calculo.ErrAjusteForaDoLimite):
		min, max, _ := calculo.IntervaloDoAjuste(calculada, p)
		return regra("AJUSTE_FORA_DO_LIMITE", numeroTexto(min, p.Casas), numeroTexto(max, p.Casas))
	}
	return fmt.Errorf("validar ajuste: %w", err)
}

// igual diz se o novo ajuste repete o gravado (mesma nota, mesma nota calculada, mesma justificativa e o mesmo
// autor: outro professor que reenvia os mesmos valores passa a ser o autor, com auditoria).
func igual(a, b dominio.AjusteNotaFinal) bool {
	return a.Nota.Equal(b.Nota) && a.NotaCalculada.Equal(b.NotaCalculada) && a.Justificativa == b.Justificativa &&
		a.AjustadoPor == b.AjustadoPor
}

// tdInfo devolve o vínculo da turma carregada pelo id de turma_disciplina.
func tdInfo(t *apuracao.Turma, tdID uuid.UUID) repositorio.TurmaDisciplinaInfo {
	for _, td := range t.Disciplinas {
		if td.ID == tdID {
			return td
		}
	}
	return repositorio.TurmaDisciplinaInfo{ID: tdID}
}

// valorAuditado é o que a auditoria guarda do ajuste (contrato 9.1): a nota, a calculada e a justificativa.
type valorAuditado struct {
	Nota          decimal.Decimal `json:"nota"`
	NotaCalculada decimal.Decimal `json:"notaCalculada"`
	Justificativa string          `json:"justificativa"`
	AjustadoPor   uuid.UUID       `json:"ajustadoPor"`
}

// auditar grava, na transação, o cadastro (sem anterior), a alteração ou a exclusão (sem novo), com o
// aluno em alunos_ids. A tela de origem vem do ator, preenchida pelo transporte pelo catálogo.
func auditar(ctx context.Context, d Dados, ator dominio.Ator, alunoID uuid.UUID, antes, depois *dominio.AjusteNotaFinal) error {
	var va, vn any
	acao, id := dominio.AcaoCadastro, uuid.Nil
	if depois != nil {
		id = depois.ID
	}
	if antes != nil {
		va = valorAuditado{Nota: antes.Nota, NotaCalculada: antes.NotaCalculada, Justificativa: antes.Justificativa, AjustadoPor: antes.AjustadoPor}
		acao, id = dominio.AcaoAlteracao, antes.ID
	}
	if depois != nil {
		vn = valorAuditado{Nota: depois.Nota, NotaCalculada: depois.NotaCalculada, Justificativa: depois.Justificativa, AjustadoPor: depois.AjustadoPor}
	} else {
		acao = dominio.AcaoExclusao
	}
	if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro("nota_final_ajuste", id, acao, va, vn, alunoID)); err != nil {
		return fmt.Errorf("auditar o ajuste da nota final: %w", err)
	}
	return nil
}
