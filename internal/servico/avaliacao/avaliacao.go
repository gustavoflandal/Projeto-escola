// Package avaliacao implementa o marco M3: objetivos de aprendizagem, grade de
// avaliação por estados A/NA/NAV e fechamento de período (RN-01 a RN-05,
// ADR-0009). O cálculo de nota é delegado a internal/servico/calculo (regra §2).
package avaliacao

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	// A apuração e a trava da disciplina servem à conferência dos ajustes da nota final no último fechamento (D-61).
	apuracao.Dados
	TravarTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) error
	// FOR SHARE no vínculo: o lote de avaliações espera a troca de modalidade e o fechamento (contrato do M9, 6.3).
	TravarVinculoParaLancar(ctx context.Context, turmaDisciplinaID uuid.UUID) error
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error)
	// Trava do perfil de avaliação na primeira avaliação e no primeiro fechamento (M8, 6.1).
	PerfilTravadoDaTurma(ctx context.Context, turmaID uuid.UUID) (bool, error)
	TravarPerfilDaTurma(ctx context.Context, turmaID uuid.UUID, quando time.Time) (uuid.UUID, bool, error)
	// Perfil efetivo da turma e instantâneo do fechamento (M8, 3.5 e 5.2).
	PerfilDaTurma(ctx context.Context, turmaID uuid.UUID) (dominio.PerfilDaTurma, error)
	InstantaneoDoFechamento(ctx context.Context, fechamentoID uuid.UUID) (*int, json.RawMessage, error)

	BuscarTurmaDisciplina(ctx context.Context, turmaID, disciplinaID uuid.UUID) (uuid.UUID, error)
	BuscarDisciplinaDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Referencia, error)
	BuscarPeriodo(ctx context.Context, periodoID uuid.UUID) (dominio.PeriodoResumo, error)

	ListarObjetivosTurma(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.ObjetivoTurma, error)
	BuscarObjetivo(ctx context.Context, id uuid.UUID) (*dominio.ObjetivoTurma, error)
	ProximaOrdemObjetivo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (int, error)
	CriarObjetivos(ctx context.Context, objetivos []dominio.ObjetivoTurma) error
	ConteudoDoPeriodo(ctx context.Context, turmaID, periodoID uuid.UUID, data dominio.Data, ordem int) (bool, error)
	VincularObjetivosAoConteudo(ctx context.Context, vinculoID uuid.UUID, objetivoIDs []uuid.UUID) error
	AtualizarObjetivo(ctx context.Context, id uuid.UUID, req dominio.EditarObjetivoReq, atualizadoPor uuid.UUID) error
	DesativarObjetivo(ctx context.Context, id uuid.UUID, atualizadoPor uuid.UUID) (int, error)

	ListarAvaliacoes(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.AvaliacaoGravada, error)
	// FOR NO KEY UPDATE nos objetivos do lote: dois lotes na mesma célula se serializam e a auditoria guarda o anterior real.
	TravarObjetivosParaAvaliar(ctx context.Context, objetivoIDs []uuid.UUID) error
	GravarAvaliacaoComAuditoria(ctx context.Context, alt dominio.AlteracaoAvaliacao, avaliador uuid.UUID) (changed bool, anterior string, err error)
	ListarEstadosPorAluno(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (map[uuid.UUID][]calculo.EstadoObjetivo, error)
	ListarTaxasPorObjetivo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.TaxaObjetivo, error)
	TurmaDisciplinaDoObjetivo(ctx context.Context, objetivoID uuid.UUID) (uuid.UUID, error)
	TurmaDoTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) (uuid.UUID, error)

	BuscarFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.FechamentoInfo, error)
	BuscarFechamentoPorID(ctx context.Context, fechamentoID uuid.UUID) (*dominio.FechamentoInfo, error)
	ListarPendenciasNAV(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.PendenciaObjetivo, error)
	ContarObjetivosETotais(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (cadastrados, avaliados int, err error)
	CriarFechamento(ctx context.Context, turmaDisciplinaID, periodoID, autorID uuid.UUID, perfilVersao int, perfilEfetivo json.RawMessage, notas []dominio.NotaFechada, frequencias []dominio.FrequenciaFechada) (*dominio.Fechamento, error)
	// ContagensParaFechamento são as contagens da chamada que o fechamento congela (D-73 B, ADR-0019).
	ContagensParaFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.FrequenciaFechada, error)
	ReabrirFechamento(ctx context.Context, fechamentoID, autorID uuid.UUID) error
	// AlunosDoFechamento devolve os alunos com nota congelada no fechamento (para a auditoria).
	AlunosDoFechamento(ctx context.Context, fechamentoID uuid.UUID) ([]uuid.UUID, error)

	BuscarCatalogoObjetivos(ctx context.Context, busca string, disciplinaID *uuid.UUID, pag dominio.Paginacao) ([]dominio.ObjetivoCatalogo, int, error)

	// Avaliação por notas (M9a): a modalidade do período, os instrumentos e as notas lançadas, para o fechamento
	// por notas e mista e para recusar o lançamento de objetivos num período por notas.
	ModalidadeDoPeriodo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.ModalidadePeriodo, error)
	ComposicaoFechada(ctx context.Context, fechamentoID uuid.UUID) (dominio.ModalidadeAvaliacao, *dominio.PesosMista, error)
	PendenciasNotas(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.PendenciaNota, error)
	InstrumentosSemNota(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.Instrumento, error)
	InstrumentosDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID, incluirInativos bool) ([]dominio.Instrumento, error)
	NotasDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.NotaLancada, error)
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço de objetivos e avaliação do M3.
type Servico struct {
	armazem Armazem
	relogio func() time.Time
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico {
	return &Servico{armazem: a, relogio: time.Now}
}

// ComRelogio troca o relógio usado para carimbar a trava do perfil (testes).
func (s *Servico) ComRelogio(r func() time.Time) *Servico {
	s.relogio = r
	return s
}

// --- Erros de domínio do M3 ---

var (
	errObjetivoNaoEncontrado   = regra2(dominio.TipoNaoEncontrado, "OBJETIVO_NAO_ENCONTRADO", "Objetivo não encontrado.")
	errConteudoNaoEncontrado   = regra2(dominio.TipoNaoEncontrado, "CONTEUDO_NAO_ENCONTRADO", "Conteúdo não encontrado neste bimestre.")
	errObjetivoForaDaTurma     = regra("OBJETIVO_FORA_DA_TURMA", "O objetivo não pertence à turma informada.")
	errAlunoForaDaTurma        = regra("ALUNO_FORA_DA_TURMA", "O aluno não é da turma do objetivo.")
	errPeriodoFechado          = regra("PERIODO_FECHADO", "O bimestre está fechado. Reabertura exige perfil de coordenação.")
	errPeriodoJaFechado        = regra("PERIODO_JA_FECHADO", "Este bimestre já está fechado.")
	errPerfilInvalido          = regra("PERFIL_INVALIDO", "O perfil de avaliação da turma está inválido; corrija-o antes de fechar o período.")
	errNAVPendente             = regra("NAV_PENDENTE", "Há objetivos com alunos não avaliados. Trate as pendências antes de fechar.")
	errNotaPendente            = regra("NOTA_PENDENTE", "Há instrumentos com alunos sem nota, ausência nem dispensa. Trate as pendências antes de fechar.")
	errModalidadeIncompativel  = regra("MODALIDADE_INCOMPATIVEL", "Este período é avaliado por notas. Lance as notas dos instrumentos.")
	errFechamentoNaoEncontrado = regra2(dominio.TipoNaoEncontrado, "FECHAMENTO_NAO_ENCONTRADO", "Fechamento não encontrado.")
	errTurmaInativa            = dominio.NovoErro(dominio.TipoProibido, "TURMA_INATIVA", "Esta turma está desativada e pode apenas ser consultada.")
)

func regra(codigo, msg string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoRegraViolada, codigo, msg)
}

func regra2(tipo dominio.TipoErro, codigo, msg string) *dominio.Erro {
	return dominio.NovoErro(tipo, codigo, msg)
}

// auditar registra a gravação na transação corrente (ADR-0005).
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, antes, depois, alunos...))
}

// validacao acumula erros de campo e vira um único 400.
type validacao struct{ campos map[string]string }

func (v *validacao) erro(campo, msg string) {
	if v.campos == nil {
		v.campos = map[string]string{}
	}
	if _, ja := v.campos[campo]; !ja {
		v.campos[campo] = msg
	}
}

func (v *validacao) texto(campo, valor string, max int) string {
	valor = strings.TrimSpace(valor)
	if valor == "" {
		v.erro(campo, "Campo obrigatório.")
	}
	if utf8.RuneCountInString(valor) > max {
		v.erro(campo, "Use no máximo "+strconv.Itoa(max)+" caracteres.")
	}
	return valor
}

func (v *validacao) textoOpcional(campo, valor string, max int) string {
	valor = strings.TrimSpace(valor)
	if utf8.RuneCountInString(valor) > max {
		v.erro(campo, "Use no máximo "+strconv.Itoa(max)+" caracteres.")
	}
	return valor
}

func (v *validacao) resultado() error {
	if len(v.campos) == 0 {
		return nil
	}
	e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.")
	for k, m := range v.campos {
		e = e.ComCampo(k, m)
	}
	return e
}

// resolverTurmaDisciplina verifica o vínculo do ator com a turma e resolve o
// turma_disciplina_id da disciplina. Devolve (acesso, turmaDisciplinaID, disciplinaRef, err).
func (s *Servico) resolverTurmaDisciplina(ctx context.Context, d Dados, ator dominio.Ator, turmaID, disciplinaID uuid.UUID) (autorizacao.Acesso, uuid.UUID, dominio.Referencia, error) {
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return acesso, uuid.Nil, dominio.Referencia{}, err
	}
	tdID, err := d.BuscarTurmaDisciplina(ctx, turmaID, disciplinaID)
	if err != nil {
		return acesso, uuid.Nil, dominio.Referencia{}, err
	}
	discRef, err := d.BuscarDisciplinaDoVinculo(ctx, tdID)
	if err != nil {
		return acesso, uuid.Nil, dominio.Referencia{}, err
	}
	return acesso, tdID, discRef, nil
}

// verificarPodeLancar aplica a regra de "pode lançar avaliação" da seção 3 do contrato.
// Professor da disciplina: sim; coordenação: não (CT-24); admin: sim; regente: sim.
func verificarPodeLancar(acesso autorizacao.Acesso, disciplinaID uuid.UUID) error {
	if acesso.Vinculo.Organizacao == dominio.OrganizacaoPorDisciplina {
		// Turma por disciplina: apenas o professor da disciplina ou admin.
		if !acesso.LecionaDisciplina(disciplinaID) {
			return autorizacao.ErrSemPermissao
		}
	} else {
		// Turma unidocente: regente (professor) ou admin.
		if !acesso.PodeLancar(nil) {
			return autorizacao.ErrSemPermissao
		}
	}
	return nil
}
