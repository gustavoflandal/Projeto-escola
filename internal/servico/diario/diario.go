// Package diario implementa o marco M2: chamada, conteúdo diário, grade
// horária e pendências (docs/arquitetura/marcos/m2-chamada-e-conteudo.md).
// A aula é a unidade de registro (ADR-0015). Toda operação confere o alcance
// do ator (pacote autorizacao), e toda gravação é auditada na mesma transação
// (ADR-0005, regra 7).
package diario

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	TurmaPorID(ctx context.Context, usuarioID, turmaID uuid.UUID) (dominio.Turma, error)
	Turmas(ctx context.Context, usuarioID uuid.UUID, todas bool, anoLetivoID *uuid.UUID, pag dominio.Paginacao) ([]dominio.Turma, int, error)
	PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error)
	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)

	DiasDoIntervalo(ctx context.Context, turmaID uuid.UUID, de, ate dominio.Data) ([]dominio.DiaDoIntervalo, error)
	GradesHorarias(ctx context.Context, turmaID uuid.UUID) ([]dominio.GradeHoraria, error)
	SalvarGradeHoraria(ctx context.Context, turmaID uuid.UUID, vigenteDesde dominio.Data, usuarioID uuid.UUID, itens []dominio.ItemGrade) (uuid.UUID, error)
	AulasDoIntervalo(ctx context.Context, turmaID uuid.UUID, de, ate dominio.Data) ([]dominio.AulaGravada, error)
	GarantirAula(ctx context.Context, diaLetivoID uuid.UUID, ordem int, turmaDisciplinaID *uuid.UUID) (uuid.UUID, error)
	Escola(ctx context.Context) (dominio.Escola, error)
	TravarDiaLetivo(ctx context.Context, diaLetivoID uuid.UUID) error
	CriarAulaExtra(ctx context.Context, diaLetivoID uuid.UUID, ordem int, turmaDisciplinaID uuid.UUID) (uuid.UUID, error)
	RemoverAula(ctx context.Context, aulaID uuid.UUID) error
	Marcacoes(ctx context.Context, aulaIDs []uuid.UUID) ([]dominio.Marcacao, error)
	GravarMarcacao(ctx context.Context, m dominio.Marcacao, usuarioID uuid.UUID) (uuid.UUID, error)
	Conteudos(ctx context.Context, aulaIDs []uuid.UUID) ([]dominio.Conteudo, error)
	ListarConteudos(ctx context.Context, turmaID uuid.UUID, periodo int, busca string, disciplinaID *uuid.UUID) ([]dominio.ConteudoListado, error)
	GravarConteudo(ctx context.Context, aulaID uuid.UUID, titulo, texto string, disciplinas []uuid.UUID, usuarioID uuid.UUID) (*dominio.Conteudo, uuid.UUID, error)
	MarcarConteudoAplicado(ctx context.Context, aulaID uuid.UUID) error
	InserirConteudoObjetivos(ctx context.Context, vinculoID uuid.UUID, objetivoIDs []uuid.UUID) error
	ListarObjetivosParaConteudos(ctx context.Context, vinculoIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error)
	ValidarObjetivosDaTurma(ctx context.Context, turmaID uuid.UUID, ids []uuid.UUID) error
	ProximaOrdemObjetivo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (int, error)
	CriarObjetivos(ctx context.Context, objetivos []dominio.ObjetivoTurma) error
	BuscarFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.FechamentoInfo, error)
	VincularObjetivosAoConteudo(ctx context.Context, vinculoID uuid.UUID, objetivoIDs []uuid.UUID) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço do diário de classe.
type Servico struct {
	armazem Armazem
	relogio func() time.Time
}

// Novo cria o serviço.
func Novo(a Armazem, relogio func() time.Time) *Servico {
	if relogio == nil {
		relogio = time.Now
	}
	return &Servico{armazem: a, relogio: relogio}
}

func (s *Servico) hoje() dominio.Data {
	return dominio.DataDe(s.relogio())
}

var (
	errDiaNaoCadastrado = regra("DIA_NAO_CADASTRADO", "Esta data não está no calendário da turma.")
	errDiaNaoLetivo     = regra("DIA_NAO_LETIVO", "Esta data não é dia letivo da turma.")
	errDataFutura       = regra("DATA_FUTURA", "Só é possível lançar até a data de hoje.")
	errAulaInexistente  = regra("AULA_INEXISTENTE", "Não há esta aula na data informada.")
	errConteudoAplicado = regra("CONTEUDO_APLICADO", "Conteúdo já aplicado: não pode mais ser editado.")
	errAlunoFora        = regra("ALUNO_FORA_DA_CHAMADA", "Há aluno que não pertence à chamada desta data; nada foi gravado.")
	errDisciplinaFora   = regra("DISCIPLINA_FORA_DA_TURMA", "A disciplina não está vinculada a esta turma.")
	errTurmaComRegente  = regra("TURMA_COM_REGENTE", "Turma com regente não usa grade horária: a chamada é do dia.")
	errExtraDesativada  = regra("AULA_EXTRA_DESATIVADA", "A escola não permite aula fora da grade horária.")
	errLimiteDeAulas    = regra("LIMITE_DE_AULAS", "Este dia já tem o número máximo de aulas.")
	errAulaDaGrade      = regra("AULA_DA_GRADE", "Só a aula extra pode ser excluída; as aulas da grade mudam pela grade horária.")
	errAulaComRegistro  = regra("AULA_COM_REGISTRO", "A aula já tem chamada ou conteúdo e não pode ser excluída.")
)

func regra(codigo, msg string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoRegraViolada, codigo, msg)
}

// auditar registra a gravação na transação corrente (ADR-0005).
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, antes, depois, alunos...))
}

// validacao acumula erros de campo e vira um único 400 DADOS_INVALIDOS.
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
