package dominio

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Enumerações do perfil de avaliação (ADR-0017; contrato do M8, seção 3). Os códigos
// são os do banco. O domínio não importa o pacote de cálculo: o serviço de perfil faz a
// conversão para os tipos de lá.

// FormaConversao é a etapa 2 do cálculo: como o percentual de êxito vira nota.
type FormaConversao string

const (
	ConversaoProporcional FormaConversao = "proporcional"
	ConversaoTabela       FormaConversao = "tabela"
)

// FormaMediaFinal é a forma da média final dos períodos.
type FormaMediaFinal string

const (
	MediaFinalSimples   FormaMediaFinal = "simples"
	MediaFinalPonderada FormaMediaFinal = "ponderada"
)

// BaseAprovacao diz qual valor da média final é comparado com a nota de aprovação (D-42).
type BaseAprovacao string

const (
	BaseAprovacaoExibida BaseAprovacao = "exibida"
	BaseAprovacaoExata   BaseAprovacao = "exata"
)

// ExpressaoNota é a forma de exibir a nota: número, conceito ou os dois.
type ExpressaoNota string

const (
	ExpressaoNumero          ExpressaoNota = "numero"
	ExpressaoConceito        ExpressaoNota = "conceito"
	ExpressaoNumeroEConceito ExpressaoNota = "numero_e_conceito"
)

// ModoAjusteNotaFinal é o modo do ajuste da nota final pelo professor (D-43).
type ModoAjusteNotaFinal string

const (
	AjusteDesligado ModoAjusteNotaFinal = "desligado"
	AjusteLimitado  ModoAjusteNotaFinal = "limitado"
	AjusteLivre     ModoAjusteNotaFinal = "livre"
)

// NivelEnsino é o nível da série de uma turma. Os códigos cobrem Brasil, Paraguai e
// Argentina sem migração (contrato do M8, 3.4).
type NivelEnsino string

const (
	NivelFundamental NivelEnsino = "fundamental"
	NivelMedio       NivelEnsino = "medio"
)

// Limites do ano da série (contrato do M8, 3.4): 1 a 9 em qualquer nível.
const (
	AnoSerieMinimo = 1
	AnoSerieMaximo = 9
)

// NiveisEnsino lista os níveis válidos, na ordem de apresentação.
func NiveisEnsino() []NivelEnsino { return []NivelEnsino{NivelFundamental, NivelMedio} }

// Serie é a série estruturada de uma turma (nível de ensino e ano).
type Serie struct {
	Nivel NivelEnsino `json:"nivel"`
	Ano   int         `json:"ano"`
}

// FaixaConversao é uma faixa da tabela de conversão: a partir de PercentualDe (em
// pontos percentuais, de 0 a 100, como no banco), a nota é Nota.
type FaixaConversao struct {
	PercentualDe decimal.Decimal
	Nota         decimal.Decimal
}

// ConceitoNota é o rótulo exibido a partir de uma nota exibida. O rótulo é texto
// digitado pela escola e não passa pelo dicionário.
type ConceitoNota struct {
	NotaDe decimal.Decimal
	Rotulo string
}

// PerfilAvaliacao é o perfil de avaliação de um ano letivo (tabela perfil_avaliacao,
// com os ajustes por série). Versao e TravadoEm são campos de controle do contrato.
type PerfilAvaliacao struct {
	ID                    uuid.UUID
	AnoLetivoID           uuid.UUID
	ModeloOrigem          string
	Versao                int
	TravadoEm             *time.Time
	EscalaMinima          decimal.Decimal
	EscalaMaxima          decimal.Decimal
	Casas                 int32
	Conversao             FormaConversao
	Faixas                []FaixaConversao
	Denominador           CriterioDenominador
	MediaAnual            CriterioMediaAnual
	MediaFinal            FormaMediaFinal
	NotaAprovacao         decimal.Decimal
	BaseAprovacao         BaseAprovacao
	PermiteReprovacao     bool
	FrequenciaMinima      decimal.Decimal // em pontos percentuais
	FaltaJustificadaConta bool
	Expressao             ExpressaoNota
	Conceitos             []ConceitoNota
	Ajuste                ModoAjusteNotaFinal
	LimiteAjuste          *decimal.Decimal
	// Modalidades são as permitidas (ao menos uma); ModalidadePadrao vale nos períodos sem linha em
	// modalidade_periodo; os pesos padrão da mista (somam 1) valem nos períodos abertos sem linha
	// própria com a padrão mista (M9a, ADR-0020).
	Modalidades        []ModalidadeAvaliacao
	ModalidadePadrao   ModalidadeAvaliacao
	MistaPesoObjetivos decimal.Decimal
	MistaPesoNotas     decimal.Decimal
	// Recuperacao e Exame são os blocos de política do M9b (contrato do M9, 3.9, 3.10 e 4.2).
	Recuperacao  RecuperacaoPeriodo
	Exame        ExameFinal
	AjustesSerie []AjusteSerie
}

// FormaRecuperacao é a forma da recuperação do período (M9b; D-82 B, D-98 a).
type FormaRecuperacao string

const (
	RecuperacaoNenhuma      FormaRecuperacao = "nenhuma"
	RecuperacaoSubstitutiva FormaRecuperacao = "substitutiva"
	RecuperacaoParalela     FormaRecuperacao = "paralela"
	RecuperacaoMedia        FormaRecuperacao = "media"
)

// ElegibilidadeRecuperacao diz quem pode fazer a recuperação do período (D-95).
type ElegibilidadeRecuperacao string

const (
	RecuperacaoTodos             ElegibilidadeRecuperacao = "todos"
	RecuperacaoAbaixoDaAprovacao ElegibilidadeRecuperacao = "abaixo_da_aprovacao"
)

// FormaNotaExame é a nota final depois do exame (D-84 A, com C e D por opção do perfil).
type FormaNotaExame string

const (
	ExameNotaDoExame        FormaNotaExame = "nota_do_exame"
	ExameMediaComExame      FormaNotaExame = "media_com_exame"
	ExameLimitadaAAprovacao FormaNotaExame = "limitada_a_aprovacao"
)

// RecuperacaoPeriodo é o bloco da recuperação do perfil (colunas recuperacao_* de
// perfil_avaliacao). No ajuste por série, o bloco sobrepõe inteiro (contrato do M9, 4.2):
// Teto nil num bloco presente é "sem teto", e não "herda o teto".
type RecuperacaoPeriodo struct {
	Forma           FormaRecuperacao
	Teto            *decimal.Decimal // nota na escala do perfil; nil = sem teto
	PesoPeriodo     int              // 1 a 10
	PesoRecuperacao int              // 1 a 10
	Elegibilidade   ElegibilidadeRecuperacao
}

// ExameFinal é o bloco do exame final do perfil (colunas exame_* de perfil_avaliacao). No
// ajuste por série, o bloco sobrepõe inteiro: NotaAprovacao nil num bloco presente é "a
// aprovação do ano", e não "herda a nota própria".
type ExameFinal struct {
	Oportunidades int // 0 (sem exame) a 3
	NotaFinal     FormaNotaExame
	NotaAprovacao *decimal.Decimal // nota própria de aprovação no exame; nil = a do ano
	PesoMedia     int              // 1 a 10
	PesoExame     int              // 1 a 10
}

// AjusteSerie é o ajuste do perfil para uma faixa de séries de um nível (tabela
// perfil_avaliacao_serie). Item nulo (ponteiro nil, lista nil) herda o do ano; item
// presente o substitui. Conceitos presentes substituem a lista inteira do ano.
type AjusteSerie struct {
	ID                uuid.UUID
	Nome              string
	Nivel             NivelEnsino
	AnoDe, AnoAte     int
	NotaAprovacao     *decimal.Decimal
	BaseAprovacao     *BaseAprovacao
	PermiteReprovacao *bool
	Expressao         *ExpressaoNota
	Conceitos         []ConceitoNota
	Ajuste            *ModoAjusteNotaFinal
	LimiteAjuste      *decimal.Decimal
	// Recuperacao e Exame (M9b): nil herda o bloco do ano; presente, substitui o bloco
	// inteiro, nunca campo a campo (contrato do M9, 4.2 e 5.3).
	Recuperacao *RecuperacaoPeriodo
	Exame       *ExameFinal
}

// Cobre diz se a série está na faixa do ajuste.
func (a AjusteSerie) Cobre(s Serie) bool {
	return a.Nivel == s.Nivel && s.Ano >= a.AnoDe && s.Ano <= a.AnoAte
}

// PerfilDaTurma é o perfil do ano da turma e a sua série, numa leitura só (contrato do M8,
// 5.2). O perfil efetivo sai de servico/perfil.Efetivo(Perfil, Serie).
type PerfilDaTurma struct {
	Perfil PerfilAvaliacao
	Serie  *Serie
}

// AlcancePerfil é o alcance de uma mudança de política do perfil (contrato do M8, 6.3 e
// 10.2): quantas disciplinas com período aberto e quantos alunos ativos ela atinge, e
// quantas turmas ativas do ano ainda não têm série.
type AlcancePerfil struct {
	DisciplinasComPeriodoAberto int `json:"disciplinasComPeriodoAberto"`
	AlunosAtivos                int `json:"alunosAtivos"`
	TurmasSemSerie              int `json:"turmasSemSerie"`
}

// Numero é um decimal que vai e volta no JSON como número (contrato do M8, 10.2: 6.0, e não "6.0"
// entre aspas) e nunca passa por ponto flutuante. É o formato dos campos novos do M8; os campos
// de nota que já existiam continuam como texto, para a equivalência com a base do M7b.
type Numero struct{ decimal.Decimal }

// NovoNumero embrulha um decimal.
func NovoNumero(d decimal.Decimal) *Numero { return &Numero{d} }

// MarshalJSON escreve o decimal como número JSON, sem expoente.
func (n Numero) MarshalJSON() ([]byte, error) { return []byte(n.Decimal.String()), nil }

// UnmarshalJSON lê um número JSON (ou o mesmo número entre aspas, por tolerância).
func (n *Numero) UnmarshalJSON(b []byte) error {
	bruto := strings.TrimSpace(string(b))
	if bruto == "null" {
		return nil
	}
	s := strings.Trim(bruto, `"`)
	// "" e "null" entre aspas não são número: não viram zero (revisão de segurança da T11).
	if strings.TrimSpace(s) == "" || s == "null" {
		return fmt.Errorf("número inválido %q", bruto)
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return fmt.Errorf("número inválido %q: %w", s, err)
	}
	n.Decimal = d
	return nil
}

// ConceitoResumo é um conceito do bloco "perfil" das respostas.
type ConceitoResumo struct {
	NotaDe Numero `json:"notaDe"`
	Rotulo string `json:"rotulo"`
}

// EscalaResumo é a escala do bloco "perfil".
type EscalaResumo struct {
	Minima        Numero `json:"minima"`
	Maxima        Numero `json:"maxima"`
	CasasDecimais int32  `json:"casasDecimais"`
}

// PerfilResumo é o bloco "perfil" que o quadro, o boletim, a grade e o painel trazem (contrato do
// M8, 10.7): o que o professor e a tela precisam do perfil efetivo, sem acesso à rota do perfil.
type PerfilResumo struct {
	Versao             int              `json:"versao"`
	Escala             EscalaResumo     `json:"escala"`
	NotaAprovacao      Numero           `json:"notaAprovacao"`
	BaseAprovacao      string           `json:"baseAprovacao"`
	FrequenciaMinima   Numero           `json:"frequenciaMinima"`
	Expressao          string           `json:"expressao"`
	Conceitos          []ConceitoResumo `json:"conceitos"`
	MediaFinal         string           `json:"mediaFinal"`
	AjusteNotaFinal    string           `json:"ajusteNotaFinal"`
	QuantidadePeriodos int              `json:"quantidadePeriodos"`
}

// AjusteNotaFinal é o ajuste da nota final de um aluno numa disciplina (tabela nota_final_ajuste;
// D-43; contrato do M8, seção 7). NotaCalculada é a nota calculada exibida no momento em que o
// professor ajustou: nada a atualiza depois.
type AjusteNotaFinal struct {
	ID                uuid.UUID
	TurmaDisciplinaID uuid.UUID
	AlunoID           uuid.UUID
	Nota              decimal.Decimal
	NotaCalculada     decimal.Decimal
	Justificativa     string
	AjustadoPor       uuid.UUID
	AjustadoPorNome   string
	AjustadoEm        time.Time
}

// NotaTexto é a nota de um aluno nos campos novos do M8: sai como texto decimal, como os campos de nota que
// já existiam (a tela só formata, nunca calcula; regra 4). Na entrada aceita texto ou número JSON. O que não é
// número ("", "null", "abc", booleano) não dá erro de JSON: fica marcado Invalida, e o serviço responde 400
// no campo certo. Nunca vira zero.
//
// ATENÇÃO: com Invalida, o decimal embutido vale 0. Quem recebe uma NotaTexto de entrada NÃO pode ler o decimal
// direto: use Valor, que só devolve a nota quando ela é válida. Ler o campo embutido sem conferir Invalida grava 0.
type NotaTexto struct {
	decimal.Decimal
	Invalida bool
}

// Valor devolve a nota e se ela é válida. É o único acesso seguro a uma NotaTexto vinda da entrada.
func (n NotaTexto) Valor() (decimal.Decimal, bool) { return n.Decimal, !n.Invalida }

// NovaNotaTexto embrulha um decimal.
func NovaNotaTexto(d decimal.Decimal) *NotaTexto { return &NotaTexto{Decimal: d} }

// MarshalJSON escreve o decimal como texto, sem zeros à direita.
func (n NotaTexto) MarshalJSON() ([]byte, error) { return json.Marshal(n.Decimal.String()) }

// UnmarshalJSON lê texto decimal ou número JSON.
func (n *NotaTexto) UnmarshalJSON(b []byte) error {
	bruto := strings.TrimSpace(string(b))
	if bruto == "null" {
		return nil
	}
	d, err := decimal.NewFromString(strings.Trim(bruto, `"`))
	if err != nil || strings.TrimSpace(strings.Trim(bruto, `"`)) == "" {
		n.Decimal, n.Invalida = decimal.Zero, true
		return nil
	}
	n.Decimal, n.Invalida = d, false
	return nil
}
