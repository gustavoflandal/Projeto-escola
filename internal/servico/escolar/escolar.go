// Package escolar implementa a estrutura escolar do marco M1: escola e
// parâmetros, disciplinas, anos letivos, turmas e vínculos, alunos,
// responsáveis e calendário (docs/arquitetura/marcos/m1-estrutura-escolar.md).
// Toda operação confere o alcance do ator (pacote autorizacao) antes de ler
// dados, e toda escrita é auditada na mesma transação (ADR-0005).
package escolar

import (
	"context"
	"encoding/json"
	"reflect"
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
	UsuarioPorID(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error)

	Escola(ctx context.Context) (dominio.Escola, error)
	AtualizarEscola(ctx context.Context, e dominio.Escola) error
	Disciplinas(ctx context.Context, incluirInativas bool) ([]dominio.Disciplina, error)
	DisciplinaPorID(ctx context.Context, id uuid.UUID) (dominio.Disciplina, error)
	SalvarDisciplina(ctx context.Context, d dominio.Disciplina) (uuid.UUID, error)

	AnosLetivos(ctx context.Context) ([]dominio.AnoLetivo, error)
	AnoLetivoPorID(ctx context.Context, id uuid.UUID) (dominio.AnoLetivo, error)
	CriarAnoLetivo(ctx context.Context, a dominio.AnoLetivo) (uuid.UUID, error)
	AtualizarPeriodos(ctx context.Context, anoLetivoID uuid.UUID, bs []dominio.Periodo) error
	DiasForaDosPeriodos(ctx context.Context, anoLetivoID uuid.UUID) (int, error)
	RederivarPeriodos(ctx context.Context, anoLetivoID uuid.UUID) error
	TravarAnoDaTurma(ctx context.Context, turmaID uuid.UUID) error
	TravarAnoLetivo(ctx context.Context, id uuid.UUID) error
	InserirPeriodo(ctx context.Context, anoLetivoID uuid.UUID, b dominio.Periodo) error
	PeriodoEmUso(ctx context.Context, anoLetivoID uuid.UUID, numero int) (bool, error)
	RemoverPeriodo(ctx context.Context, anoLetivoID uuid.UUID, numero int) error

	// Perfil de avaliação (M8): criado com o ano, lido para a série da turma e para a quantidade de períodos.
	CriarPerfil(ctx context.Context, anoLetivoID uuid.UUID, p dominio.PerfilAvaliacao, criadoPor uuid.UUID) (uuid.UUID, error)
	PerfilDoAnoParaAtualizar(ctx context.Context, anoLetivoID uuid.UUID) (dominio.PerfilAvaliacao, error)
	SubirVersaoDoPerfil(ctx context.Context, perfilID, alteradoPor uuid.UUID) (int, error)
	DefinirSerieDaTurma(ctx context.Context, turmaID uuid.UUID, s *dominio.Serie) error

	Turmas(ctx context.Context, usuarioID uuid.UUID, todas bool, anoLetivoID *uuid.UUID, pag dominio.Paginacao) ([]dominio.Turma, int, error)
	TurmaPorID(ctx context.Context, usuarioID, turmaID uuid.UUID) (dominio.Turma, error)
	CriarTurma(ctx context.Context, anoLetivoID uuid.UUID, nome string, turno dominio.Turno, org dominio.Organizacao, regenteID *uuid.UUID) (uuid.UUID, error)
	AtualizarTurma(ctx context.Context, t dominio.Turma) error
	SalvarVinculo(ctx context.Context, turmaID, disciplinaID uuid.UUID, professorID *uuid.UUID, cargaHoraria *int) error
	DesativarVinculosExceto(ctx context.Context, turmaID uuid.UUID, manter []uuid.UUID) error

	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	AlunoPorID(ctx context.Context, id uuid.UUID) (dominio.Aluno, error)
	TravarAlunosDaTurma(ctx context.Context, turmaID uuid.UUID) error
	ProximoNumero(ctx context.Context, turmaID uuid.UUID) (int, error)
	SalvarAluno(ctx context.Context, a dominio.Aluno) (uuid.UUID, error)
	AfastarNumeros(ctx context.Context, turmaID uuid.UUID, deslocamento int) error
	DefinirNumero(ctx context.Context, alunoID uuid.UUID, numero int) error

	Responsaveis(ctx context.Context, alunoID uuid.UUID) ([]dominio.Responsavel, error)
	ResponsavelDoAluno(ctx context.Context, alunoID, responsavelID uuid.UUID) (dominio.Responsavel, error)
	ResponsavelPorEmail(ctx context.Context, email string) (dominio.Responsavel, bool, error)
	SalvarResponsavel(ctx context.Context, p dominio.Responsavel) (uuid.UUID, error)
	VincularResponsavel(ctx context.Context, alunoID, responsavelID uuid.UUID, principal bool) error
	DesvincularResponsavel(ctx context.Context, alunoID, responsavelID uuid.UUID) error
	TurmasDoResponsavel(ctx context.Context, responsavelID uuid.UUID) ([]uuid.UUID, error)

	DiasLetivos(ctx context.Context, turmaID uuid.UUID, periodo int) ([]dominio.DiaLetivo, error)
	TotaisDiasLetivos(ctx context.Context, turmaID uuid.UUID) ([]dominio.TotalPeriodo, error)
	PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error)
	CriarDiaLetivo(ctx context.Context, turmaID uuid.UUID, data dominio.Data, periodoID uuid.UUID) (bool, error)
	DiaLetivoPorID(ctx context.Context, id uuid.UUID) (dominio.DiaLetivo, error)
	AtualizarDiaLetivo(ctx context.Context, d dominio.DiaLetivo) error
	RemoverDiaLetivo(ctx context.Context, id uuid.UUID) error

	ConfiguracaoSMTP(ctx context.Context) (dominio.ConfiguracaoSMTP, error)
	AtualizarConfiguracaoSMTP(ctx context.Context, c dominio.ConfiguracaoSMTP) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço da estrutura escolar.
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

// hoje devolve a data corrente no fuso da escola.
func (s *Servico) hoje() dominio.Data {
	return dominio.DataDe(s.relogio())
}

// auditar registra a alteração na transação corrente (ADR-0005), com
// minimização (LGPD): em "alterar" ficam só os campos que mudaram, e telefone
// e e-mail são gravados mascarados.
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	a, n := comoMapa(antes), comoMapa(depois)
	if acao == dominio.AcaoAlteracao && a != nil && n != nil {
		for k, v := range a {
			if reflect.DeepEqual(v, n[k]) {
				delete(a, k)
				delete(n, k)
			}
		}
	}
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, mascarar(a, antes), mascarar(n, depois), alunos...))
}

// comoMapa converte structs em mapa pelo JSON; devolve nil para valores que não são objetos.
func comoMapa(v any) map[string]any {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

// mascarar oculta contatos (inclusive dentro de objetos aninhados); sem mapa, devolve o valor original.
func mascarar(m map[string]any, original any) any {
	if m == nil {
		return original
	}
	for k, v := range m {
		switch x := v.(type) {
		case string:
			if k == "telefone" {
				m[k] = mascararTelefone(x)
			} else if k == "email" {
				m[k] = mascararEmail(x)
			}
		case map[string]any:
			m[k] = mascarar(x, x)
		}
	}
	return m
}

func mascararTelefone(t string) string {
	if len(t) <= 4 {
		return "****"
	}
	return "****" + t[len(t)-4:]
}

func mascararEmail(e string) string {
	usuario, dominioEmail, ok := strings.Cut(e, "@")
	if !ok || usuario == "" {
		return "***"
	}
	return string([]rune(usuario)[:1]) + "***@" + dominioEmail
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

// texto confere obrigatoriedade e tamanho máximo (em caracteres) e devolve o valor aparado.
func (v *validacao) texto(campo, valor string, obrigatorio bool, max int) string {
	valor = strings.TrimSpace(valor)
	if obrigatorio && valor == "" {
		v.erro(campo, "Campo obrigatório.")
	}
	if utf8.RuneCountInString(valor) > max {
		v.erro(campo, "Use no máximo "+itoa(max)+" caracteres.")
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

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func regraViolada(codigo, msg string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoRegraViolada, codigo, msg)
}
