// Package notas implementa a avaliação por notas do marco M9a (ADR-0020; contrato
// docs/arquitetura/marcos/m9-avaliacao-por-prova.md): a modalidade de cada período, os instrumentos de
// avaliação (com cópia) e o lançamento das notas, com ausência e dispensa.
//
// O pacote só aplica regras de acesso e de lançamento, monta os dados e grava com auditoria. Nenhuma
// fórmula de nota fica aqui: tudo o que é número derivado (percentual, nota, média do instrumento) vem do
// pacote calculo (regra 2). A modalidade efetiva vem de servico/perfil.ModalidadeEfetiva.
package notas

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/perfilavaliacao"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	// RegistrarAuditoria e a trava do perfil (M8, 6.1): o primeiro lançamento do ano trava o perfil.
	perfilavaliacao.DadosTrava

	Alunos(ctx context.Context, turmaID uuid.UUID, incluirInativos bool) ([]dominio.Aluno, error)
	PeriodosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Periodo, error)
	BuscarTurmaDisciplina(ctx context.Context, turmaID, disciplinaID uuid.UUID) (uuid.UUID, error)
	BuscarDisciplinaDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Referencia, error)
	TurmaDoTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) (uuid.UUID, error)
	BuscarFechamento(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.FechamentoInfo, error)
	PerfilDaTurma(ctx context.Context, turmaID uuid.UUID) (dominio.PerfilDaTurma, error)
	InstantaneoDoFechamento(ctx context.Context, fechamentoID uuid.UUID) (*int, json.RawMessage, error)
	// ComposicaoFechada é a modalidade e os pesos congelados em nota_fechada (contrato do M9, 3.8).
	ComposicaoFechada(ctx context.Context, fechamentoID uuid.UUID) (dominio.ModalidadeAvaliacao, *dominio.PesosMista, error)
	// ListarEstadosPorAluno são os A/NA/NAV dos objetivos do período, para a parcela da mista.
	ListarEstadosPorAluno(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (map[uuid.UUID][]calculo.EstadoObjetivo, error)

	// Serialização com o fechamento e a troca de modalidade (contrato do M9, 6.3).
	TravarTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) error
	TravarVinculoParaLancar(ctx context.Context, turmaDisciplinaID uuid.UUID) error

	ModalidadesDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.ModalidadePeriodo, error)
	ModalidadeDoPeriodo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.ModalidadePeriodo, error)
	GravarModalidadePeriodo(ctx context.Context, m dominio.ModalidadePeriodo) (uuid.UUID, error)
	ExisteLancamentoNoPeriodo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (bool, error)

	InstrumentosDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID, incluirInativos bool) ([]dominio.Instrumento, error)
	// Exame final (M9b): os exames do vínculo (sem período) e o fim do último período, que a data do exame supera.
	ExamesDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID, incluirInativos bool) ([]dominio.Instrumento, error)
	FimDoUltimoPeriodo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Data, error)
	BuscarInstrumento(ctx context.Context, id uuid.UUID, travar bool) (*dominio.Instrumento, error)
	InstrumentosParaLancar(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID, ids []uuid.UUID) ([]dominio.Instrumento, error)
	InstrumentosDeExameParaLancar(ctx context.Context, turmaDisciplinaID uuid.UUID, ids []uuid.UUID) ([]dominio.Instrumento, error)
	CriarInstrumento(ctx context.Context, i dominio.Instrumento) error
	AtualizarInstrumento(ctx context.Context, i dominio.Instrumento, atualizadoPor uuid.UUID) error
	AlunosComNotaAcima(ctx context.Context, instrumentoID uuid.UUID, maximo decimal.Decimal) ([]uuid.UUID, error)
	ContarLancamentosDoInstrumento(ctx context.Context, instrumentoID uuid.UUID) (int, error)

	NotasDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.NotaLancada, error)
	NotasDosInstrumentos(ctx context.Context, ids []uuid.UUID) ([]dominio.NotaLancada, error)
	GravarNota(ctx context.Context, n dominio.NotaLancada) error
	ApagarNota(ctx context.Context, instrumentoID, alunoID uuid.UUID) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço da avaliação por notas.
type Servico struct {
	armazem Armazem
	relogio func() time.Time
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico { return &Servico{armazem: a, relogio: time.Now} }

// ComRelogio troca o relógio (carimbo da trava do perfil e "hoje"); só os testes usam.
func (s *Servico) ComRelogio(r func() time.Time) *Servico {
	s.relogio = r
	return s
}

// Motivo da trava do perfil registrado na auditoria: qualquer lançamento de nota (valor, ausência ou
// dispensa) trava o perfil do ano (contrato do M9, 3.3).
const motivoPrimeiroLancamento = "primeiro_lancamento_de_nota"

// --- Erros de domínio (contrato do M9, 9.9). Os textos ficam em mensagens.go, por chave. ---

func regra(codigo string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoRegraViolada, codigo, mensagem(codigo))
}

func naoEncontrado(codigo string) *dominio.Erro {
	return dominio.NovoErro(dominio.TipoNaoEncontrado, codigo, mensagem(codigo))
}

var (
	errPeriodoFechado        = regra("PERIODO_FECHADO")
	errModalidadeIncompat    = regra("MODALIDADE_INCOMPATIVEL")
	errModalidadeNaoPermit   = regra("MODALIDADE_NAO_PERMITIDA")
	errModalidadeComLanc     = regra("MODALIDADE_COM_LANCAMENTO")
	errNotaAcimaDoMaximo     = regra("NOTA_ACIMA_DO_MAXIMO")
	errAlunoForaDaTurma      = regra("ALUNO_FORA_DA_TURMA")
	errInstrumentoForaCtx    = regra("INSTRUMENTO_FORA_DO_CONTEXTO")
	errDataForaDoPeriodo     = regra("DATA_FORA_DO_PERIODO")
	errTipoComNotas          = regra("TIPO_COM_NOTAS")
	errInstrumentoNaoEncontr = naoEncontrado("INSTRUMENTO_NAO_ENCONTRADO")
	errDisciplinaNaoEncontr  = naoEncontrado("DISCIPLINA_NAO_ENCONTRADA")
	errPeriodoNaoEncontrado  = naoEncontrado("PERIODO_NAO_ENCONTRADO")

	// M9b (contrato do M9, 9.7 e 9.9).
	errRecuperacaoDesligada    = regra("RECUPERACAO_DESLIGADA")
	errRecuperacaoNaoAplicavel = regra("RECUPERACAO_NAO_APLICAVEL")
	errExameDesligado          = regra("EXAME_DESLIGADO")
	errPeriodosAbertos         = regra("PERIODOS_ABERTOS")
	errExameNaoAplicavel       = regra("EXAME_NAO_APLICAVEL")
	errOportunidadeInvalida    = regra("OPORTUNIDADE_INVALIDA")
)

// validacao acumula erros de campo e vira um único 400 (DADOS_INVALIDOS).
type validacao struct{ campos map[string]string }

func (v *validacao) erro(campo, chave string) {
	if v.campos == nil {
		v.campos = map[string]string{}
	}
	if _, ja := v.campos[campo]; !ja {
		v.campos[campo] = mensagem(chave)
	}
}

func (v *validacao) resultado() error {
	if len(v.campos) == 0 {
		return nil
	}
	e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", mensagem("DADOS_INVALIDOS"))
	for k, m := range v.campos {
		e = e.ComCampo(k, m)
	}
	return e
}

func itoa(n int) string { return strconv.Itoa(n) }

func tamanho(s string) int { return utf8.RuneCountInString(strings.TrimSpace(s)) }

// auditar registra a gravação na transação corrente (ADR-0005, ADR-0018).
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, antes, depois, alunos...))
}

// contexto reúne o que quase toda operação resolve de início: o vínculo, a disciplina e o acesso.
type contexto struct {
	acesso     autorizacao.Acesso
	td         uuid.UUID
	disciplina dominio.Referencia
}

// resolver confere o vínculo do ator com a turma (404 sem vínculo) e resolve a disciplina da turma
// (404 DISCIPLINA_NAO_ENCONTRADA se não é dela).
func resolver(ctx context.Context, d Dados, ator dominio.Ator, turmaID, disciplinaID uuid.UUID) (contexto, error) {
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return contexto{}, err
	}
	td, err := d.BuscarTurmaDisciplina(ctx, turmaID, disciplinaID)
	if errors.Is(err, dominio.ErrNaoEncontrado) {
		return contexto{}, errDisciplinaNaoEncontr
	}
	if err != nil {
		return contexto{}, err
	}
	ref, err := d.BuscarDisciplinaDoVinculo(ctx, td)
	if err != nil {
		return contexto{}, err
	}
	return contexto{acesso: acesso, td: td, disciplina: ref}, nil
}

// Vinculo é o vínculo do ator com a turma e a disciplina, já resolvido (o 404 de quem não tem alcance). O serviço do
// exame (pacote irmão) o usa para ter as mesmas regras de acesso do lançamento de notas.
type Vinculo struct {
	Acesso     autorizacao.Acesso
	TD         uuid.UUID
	Disciplina dominio.Referencia
}

// ResolverVinculo confere o vínculo do ator com a turma (404 sem vínculo) e resolve a disciplina da turma (404 se não
// é dela).
func ResolverVinculo(ctx context.Context, d Dados, ator dominio.Ator, turmaID, disciplinaID uuid.UUID) (Vinculo, error) {
	c, err := resolver(ctx, d, ator, turmaID, disciplinaID)
	return Vinculo{Acesso: c.acesso, TD: c.td, Disciplina: c.disciplina}, err
}

// ExigirLancar aplica "pode lançar avaliação na disciplina": o professor da disciplina e a administração; a
// coordenação e o professor da turma sem a disciplina recebem 403.
func (v Vinculo) ExigirLancar() error { return v.Acesso.ExigirLancar(&v.Disciplina.ID) }

// ErroDeRegra devolve o erro 422 de um código do contrato do M9 (9.9), com a mensagem do dicionário.
func ErroDeRegra(codigo string) *dominio.Erro { return regra(codigo) }

// Mensagem devolve o texto de um código de erro ou de motivo de campo.
func Mensagem(codigo string) string { return mensagem(codigo) }

// TravarPerfilNoLancamento trava o perfil do ano no primeiro lançamento (valor, ausência ou dispensa).
func TravarPerfilNoLancamento(ctx context.Context, d Dados, ator dominio.Ator, turmaID uuid.UUID, quando time.Time) error {
	return perfilavaliacao.TravarPerfil(ctx, d, ator, turmaID, motivoPrimeiroLancamento, quando)
}

// exigirLancar aplica "pode lançar avaliação na disciplina" (contrato do M9, 7): o professor da
// disciplina (ou o regente na turma unidocente) e a administração; a coordenação e o professor da turma
// sem a disciplina recebem 403. Turma desativada: só a administração (D-19).
func exigirLancar(c contexto) error {
	return c.acesso.ExigirLancar(&c.disciplina.ID)
}

// periodoDaTurma devolve o período se ele é do ano da turma (404 PERIODO_NAO_ENCONTRADO).
func periodoDaTurma(ctx context.Context, d Dados, turmaID, periodoID uuid.UUID) (dominio.Periodo, error) {
	periodos, err := d.PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return dominio.Periodo{}, err
	}
	for _, p := range periodos {
		if p.ID == periodoID {
			return p, nil
		}
	}
	return dominio.Periodo{}, errPeriodoNaoEncontrado
}

// modalidadeAberta é a modalidade efetiva do período aberto do vínculo (linha, ou padrão do perfil).
func modalidadeAberta(ctx context.Context, d Dados, c contexto, turmaID, periodoID uuid.UUID) (calculo.Composicao, error) {
	linha, err := d.ModalidadeDoPeriodo(ctx, c.td, periodoID)
	if err != nil {
		return calculo.Composicao{}, err
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.Composicao{}, err
	}
	return perfil.ModalidadeEfetiva(linha, pt.Perfil), nil
}

// PerfilDaLinha devolve o perfil que decide a linha anual da disciplina e quantos períodos dela estão abertos: com todos
// fechados, o instantâneo do fechamento mais recente; senão, o perfil atual da turma (calculo.PerfilDoResultadoAnual,
// o mesmo de AplicarExame; contrato do M9, 3.10). O exame, as oportunidades e os erros dele usam sempre este perfil.
func PerfilDaLinha(ctx context.Context, d Dados, turmaID, td uuid.UUID) (calculo.PerfilEfetivo, int, error) {
	periodos, err := d.PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.PerfilEfetivo{}, 0, err
	}
	linhas := make([]calculo.PeriodoDaLinha, len(periodos))
	abertos := 0
	for i, per := range periodos {
		linhas[i] = calculo.PeriodoDaLinha{Numero: per.Numero}
		fech, err := d.BuscarFechamento(ctx, td, per.ID)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		if fech == nil {
			abertos++
			continue
		}
		p, _, err := perfilDoPeriodo(ctx, d, turmaID, fech)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		linhas[i].Fechado = &calculo.NotaCongelada{Perfil: p, FechadoEm: fech.FechadoEm}
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.PerfilEfetivo{}, 0, err
	}
	return calculo.PerfilDoResultadoAnual(linhas, perfil.Efetivo(pt.Perfil, pt.Serie)), abertos, nil
}

// perfilDoPeriodo devolve o perfil efetivo que calcula as notas do período e a versão do perfil do ano:
// o do fechamento (instantâneo), se fechado; o atual da turma, se aberto (ADR-0009, item 5).
func perfilDoPeriodo(ctx context.Context, d Dados, turmaID uuid.UUID, fech *dominio.FechamentoInfo) (calculo.PerfilEfetivo, int, error) {
	if fech != nil {
		versao, raw, err := d.InstantaneoDoFechamento(ctx, fech.ID)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		if raw == nil {
			return calculo.PerfilEfetivo{}, 0, errors.New("fechamento " + fech.ID.String() + " sem instantâneo do perfil")
		}
		p, err := perfil.DecodificarInstantaneo(raw)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		v := 0
		if versao != nil {
			v = *versao
		}
		return p, v, nil
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.PerfilEfetivo{}, 0, err
	}
	return perfil.Efetivo(pt.Perfil, pt.Serie), pt.Perfil.Versao, nil
}
