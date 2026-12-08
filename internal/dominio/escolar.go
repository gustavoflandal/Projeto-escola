package dominio

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Ator é quem executa uma operação: vem sempre da sessão, nunca do cliente (ADR-0004).
type Ator struct {
	UsuarioID uuid.UUID
	Perfil    Perfil
	IP        string
	// Origem para a auditoria (ADR-0018). Vazia fora de HTTP (tela "sistema").
	Tela        string
	Dispositivo *uuid.UUID
	Navegador   string
}

// EhAdmin informa se o ator é administrador.
func (a Ator) EhAdmin() bool { return a.Perfil == PerfilAdministrador }

// VeEscolaToda informa se o ator lê todas as turmas (coordenação e administração).
func (a Ator) VeEscolaToda() bool {
	return a.Perfil == PerfilAdministrador || a.Perfil == PerfilCoordenacao
}

// CriterioDenominador e CriterioMediaAnual são critérios do perfil de avaliação do ano letivo (ADR-0009, ADR-0017).
type (
	CriterioDenominador string
	CriterioMediaAnual  string
)

const (
	DenominadorCadastrados CriterioDenominador = "cadastrados"
	DenominadorAvaliados   CriterioDenominador = "avaliados"
	MediaNotaExata         CriterioMediaAnual  = "nota_exata"
	MediaNotaArredondada   CriterioMediaAnual  = "nota_arredondada"
)

// Escola reúne os dados institucionais e a permissão de aula extra (registro único, ADR-0008). Os critérios
// de cálculo moram no perfil de avaliação do ano.
type Escola struct {
	ID       uuid.UUID `json:"id"`
	Nome     string    `json:"nome"`
	CNPJ     string    `json:"cnpj"`
	Endereco string    `json:"endereco"`
	// PermitirAulaExtra: aula fora da grade horária, criada pelo professor (D-25).
	PermitirAulaExtra bool `json:"permitirAulaExtra"`
}

// Disciplina do catálogo da escola.
type Disciplina struct {
	ID               uuid.UUID `json:"id"`
	Nome             string    `json:"nome"`
	AreaConhecimento string    `json:"areaConhecimento"`
	Ordem            int       `json:"ordem"`
	Ativa            bool      `json:"ativa"`
}

// Data é uma data de calendário sem fuso, serializada como AAAA-MM-DD.
type Data struct{ time.Time }

const formatoData = "2006-01-02"

// FusoEscola é o fuso em que "hoje" é calculado: a data letiva é a do relógio
// da escola, não a do servidor (que costuma rodar em UTC). O binário embute a
// base de fusos (time/tzdata), então o carregamento não depende do sistema.
var FusoEscola = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.UTC
}()

// DataDe devolve a data de um instante no fuso da escola.
func DataDe(t time.Time) Data {
	t = t.In(FusoEscola)
	return NovaData(t.Year(), t.Month(), t.Day())
}

// NovaData cria uma Data a partir de ano, mês e dia.
func NovaData(ano int, mes time.Month, dia int) Data {
	return Data{time.Date(ano, mes, dia, 0, 0, 0, 0, time.UTC)}
}

// LerData interpreta AAAA-MM-DD.
func LerData(s string) (Data, error) {
	t, err := time.Parse(formatoData, s)
	return Data{t}, err
}

func (d Data) String() string { return d.Format(formatoData) }

// MarshalJSON serializa como "AAAA-MM-DD".
func (d Data) MarshalJSON() ([]byte, error) { return []byte(`"` + d.String() + `"`), nil }

// UnmarshalJSON lê "AAAA-MM-DD".
func (d *Data) UnmarshalJSON(b []byte) error {
	s := string(b)
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return errDataInvalida
	}
	t, err := time.Parse(formatoData, s[1:len(s)-1])
	if err != nil {
		return errDataInvalida
	}
	d.Time = t
	return nil
}

var errDataInvalida = NovoErro(TipoValidacao, "DATA_INVALIDA", "Data inválida; use o formato AAAA-MM-DD.")

// AnoLetivo com seus quatro períodos.
type AnoLetivo struct {
	ID       uuid.UUID `json:"id"`
	Ano      int       `json:"ano"`
	Periodos []Periodo `json:"periodos"`
	// Modelo é o código do modelo de perfil de avaliação copiado ao criar o ano (M8, 10.3).
	// Só vale na criação; vazio é o modelo Brasil.
	Modelo string `json:"modelo,omitempty"`
}

// Período do ano letivo.
type Periodo struct {
	ID            uuid.UUID `json:"id"`
	Numero        int       `json:"numero"`
	Inicio        Data      `json:"inicio"`
	Fim           Data      `json:"fim"`
	DiasPrevistos *int      `json:"diasPrevistos"`
	// Peso do período na média final ponderada (M8, 3.3). Zero na entrada vale 1. Só sai no JSON (10.3):
	// a entrada o ignora, e o peso se edita no perfil de avaliação.
	Peso decimal.Decimal `json:"-"`
}

// MarshalJSON acrescenta o peso (número) aos campos do período (contrato do M8, 10.3).
func (b Periodo) MarshalJSON() ([]byte, error) {
	type semMetodo Periodo
	peso := b.Peso
	if peso.IsZero() {
		peso = decimal.NewFromInt(1)
	}
	return json.Marshal(struct {
		semMetodo
		Peso Numero `json:"peso"`
	}{semMetodo(b), Numero{peso}})
}

// Contem informa se a data cai dentro do período.
func (b Periodo) Contem(d Data) bool {
	return !d.Before(b.Inicio.Time) && !d.After(b.Fim.Time)
}

// Turno da turma.
type Turno string

const (
	TurnoManha    Turno = "manha"
	TurnoTarde    Turno = "tarde"
	TurnoIntegral Turno = "integral"
)

// Valido informa se o turno pertence à enumeração.
func (t Turno) Valido() bool { return t == TurnoManha || t == TurnoTarde || t == TurnoIntegral }

// Organizacao da turma (ADR-0014).
type Organizacao string

const (
	OrganizacaoUnidocente    Organizacao = "unidocente"     // com regente (1º ao 5º ano)
	OrganizacaoPorDisciplina Organizacao = "por_disciplina" // um professor por disciplina (6º ao 9º ano)
)

// Valida informa se a organização pertence à enumeração.
func (o Organizacao) Valida() bool {
	return o == OrganizacaoUnidocente || o == OrganizacaoPorDisciplina
}

// PodeGerirTurma é a regra única de quem gerencia alunos, responsáveis,
// calendário e dados de uma turma (ADR-0014, D-179): administração e
// coordenação. O professor, mesmo regente, apenas visualiza.
func PodeGerirTurma(ator Ator, org Organizacao, ehRegente bool) bool {
	return ator.EhAdmin() || ator.Perfil == PerfilCoordenacao
}

// Pagina é uma página de resultados (ADR-0013).
type Pagina[T any] struct {
	Itens         []T `json:"itens"`
	Total         int `json:"total"`
	Pagina        int `json:"pagina"`
	TamanhoPagina int `json:"tamanhoPagina"`
}

// Paginacao são os parâmetros pedidos; Normalizar aplica padrão 25 e máximo 100.
type Paginacao struct{ Pagina, TamanhoPagina int }

// Normalizar devolve parâmetros válidos.
func (p Paginacao) Normalizar() Paginacao {
	if p.Pagina < 1 {
		p.Pagina = 1
	}
	if p.TamanhoPagina < 1 {
		p.TamanhoPagina = 25
	}
	if p.TamanhoPagina > 100 {
		p.TamanhoPagina = 100
	}
	return p
}

// Deslocamento é o OFFSET da página.
func (p Paginacao) Deslocamento() int { return (p.Pagina - 1) * p.TamanhoPagina }

// Referencia aponta para outra entidade pelo id e nome.
type Referencia struct {
	ID   uuid.UUID `json:"id"`
	Nome string    `json:"nome"`
}

// Turma de um ano letivo.
type Turma struct {
	ID          uuid.UUID       `json:"id"`
	Nome        string          `json:"nome"`
	Turno       Turno           `json:"turno"`
	Organizacao Organizacao     `json:"organizacao"`
	Ativa       bool            `json:"ativa"`
	AnoLetivo   AnoLetivoResumo `json:"anoLetivo"`
	Regente     *Referencia     `json:"regente"`
	// Serie é a série estruturada da turma (M8, 3.4); nula quando não informada.
	Serie       *Serie         `json:"serie"`
	SouRegente  bool           `json:"souRegente"`
	Gerir       bool           `json:"gerir"`
	Disciplinas []VinculoTurma `json:"disciplinas"`
}

// AnoLetivoResumo identifica o ano letivo da turma.
type AnoLetivoResumo struct {
	ID  uuid.UUID `json:"id"`
	Ano int       `json:"ano"`
}

// VinculoTurma é o vínculo turma × disciplina × professor (RF-TUR-02).
type VinculoTurma struct {
	VinculoID    uuid.UUID   `json:"vinculoId"`
	DisciplinaID uuid.UUID   `json:"disciplinaId"`
	Nome         string      `json:"nome"`
	Ordem        int         `json:"ordem"`
	Professor    *Referencia `json:"professor"`
	Minha        bool        `json:"minha"`
}

// Aluno matriculado numa turma.
type Aluno struct {
	ID             uuid.UUID `json:"id"`
	TurmaID        uuid.UUID `json:"-"`
	Numero         int       `json:"numero"`
	Nome           string    `json:"nome"`
	DataNascimento Data      `json:"dataNascimento"`
	Ativo          bool      `json:"ativo"`
	DataSaida      *Data     `json:"dataSaida"`
	Observacoes    string    `json:"observacoes"`
}

// Responsavel pelo aluno (D-07). Telefone e e-mail podem ser omitidos conforme o perfil.
type Responsavel struct {
	ID         uuid.UUID `json:"id"`
	Nome       string    `json:"nome"`
	Parentesco string    `json:"parentesco"`
	Telefone   *string   `json:"telefone"`
	Email      *string   `json:"email"`
	Principal  bool      `json:"principal"`
}

// DiaLetivo do calendário da turma.
type DiaLetivo struct {
	ID              uuid.UUID `json:"id"`
	TurmaID         uuid.UUID `json:"-"`
	Data            Data      `json:"data"`
	PeriodoID       uuid.UUID `json:"-"`
	PeriodoNumero   int       `json:"periodoNumero"`
	Letivo          bool      `json:"letivo"`
	MotivoNaoLetivo *string   `json:"motivoNaoLetivo"`
	// PeriodoCorrigido: o período foi ajustado à mão (RF-CAL-03).
	PeriodoCorrigido bool `json:"periodoCorrigido"`
}

// TotalPeriodo é a contagem de dias letivos de um período contra o previsto (RF-CAL-04).
type TotalPeriodo struct {
	PeriodoNumero int  `json:"periodoNumero"`
	Letivos       int  `json:"letivos"`
	Previstos     *int `json:"previstos"`
}

// Vinculo descreve a relação de um usuário com uma turma, base de toda autorização.
type Vinculo struct {
	Existe      bool
	TurmaAtiva  bool
	Organizacao Organizacao
	Regente     bool
	Disciplinas []uuid.UUID // disciplinas em que o usuário é professor (vínculos ativos)
}

// ConfiguracaoSMTP reúne os parâmetros de envio de e-mail persistidos no banco.
// A senha é retornada vazia na leitura para não expor o valor ao cliente.
type ConfiguracaoSMTP struct {
	Habilitado     bool   `json:"habilitado"`
	Host           string `json:"host"`
	Porta          int    `json:"porta"`
	Usuario        string `json:"usuario"`
	Senha          string `json:"senha"`
	NomeRemetente  string `json:"nomeRemetente"`
	EmailRemetente string `json:"emailRemetente"`
}

// Limites da quantidade de períodos de um ano letivo (ADR-0017, item 14; contrato do M8, 10.3).
const (
	MinPeriodos = 2
	MaxPeriodos = 6
)
