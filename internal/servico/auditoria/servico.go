package auditoria

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Telas do próprio motor (contrato M7b, 4.1): o acesso a elas é mínimo obrigatório.
const (
	TelaAdminAuditoria = "admin.auditoria"
	TelaConsulta       = "auditoria.consulta"
	TelaVerificacao    = "auditoria.verificacao"
)

// Dados é o que o serviço de consulta e configuração precisa do repositório.
type Dados interface {
	autorizacao.Dados
	dominio.LeitorCadeia
	dominio.LeitorInstantaneo
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	ListarAuditoria(ctx context.Context, f dominio.FiltroAuditoria, pagina, tamanho int) ([]dominio.LinhaAuditoria, int, error)
	ObterAuditoria(ctx context.Context, id uuid.UUID) (dominio.LinhaAuditoria, error)
	ExportarAuditoria(ctx context.Context, f dominio.FiltroAuditoria, fn func(dominio.LinhaAuditoria) error) error
	LerCelulasAuditoria(ctx context.Context) ([]dominio.CelulaAuditoria, error)
	SubstituirCelulasAuditoria(ctx context.Context, celulas []dominio.CelulaAuditoria) error
	LerParametrosAuditoria(ctx context.Context) (dominio.ParametrosAuditoria, error)
	AtualizarParametrosAuditoria(ctx context.Context, meses, versaoEsperada int, usuario uuid.UUID, agora time.Time) (int, error)
	NomesDeAlunos(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
	UsuarioPorID(ctx context.Context, id uuid.UUID) (dominio.Usuario, string, error)
}

// Armazem abre o acesso aos dados, com ou sem transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

var (
	errNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "NAO_ENCONTRADO", "Registro não encontrado.")
	errFiltro        = dominio.NovoErro(dominio.TipoValidacao, "FILTRO_INVALIDO", "Algum filtro é inválido.")
	errIntervalo     = dominio.NovoErro(dominio.TipoValidacao, "INTERVALO_INVALIDO",
		"O período deve ter no máximo 366 dias, e a data final não pode ser anterior à inicial.")
	errEmAndamento = dominio.NovoErro(dominio.TipoConflito, "VERIFICACAO_EM_ANDAMENTO",
		"Uma verificação já está em andamento. Aguarde e tente de novo.")
	errExportacaoGrande = dominio.NovoErro(dominio.TipoRegraViolada, "EXPORTACAO_GRANDE",
		"A exportação passaria de 50.000 linhas. Reduza o período ou acrescente filtros.")
	errTelaInvalida = dominio.NovoErro(dominio.TipoValidacao, "TELA_INVALIDA", "Tela inválida para impressão.")
	errCelula       = dominio.NovoErro(dominio.TipoValidacao, "CELULA_INVALIDA", "Célula de configuração inválida.")
	errRetencao     = dominio.NovoErro(dominio.TipoValidacao, "RETENCAO_INVALIDA",
		"A retenção dos acessos deve ficar entre 1 e 60 meses.")
	errMinimo = dominio.NovoErro(dominio.TipoRegraViolada, "MINIMO_OBRIGATORIO",
		"Este registro faz parte do mínimo obrigatório e não pode ser desligado.")
)

const (
	limiteExportacao    = 50000
	maximoDiasPeriodo   = 366
	janelaImpressao     = 10 * time.Second
	limiteEntradasDedup = 2000
)

// Servico é o serviço de consulta, verificação, exportação e configuração da auditoria. O perfil
// é conferido aqui, e não no repositório (ADR-0004): administração e coordenação; os demais
// recebem 404.
type Servico struct {
	arm     Armazem
	motor   *Motor
	pol     *Politica
	cat     *Catalogo
	segredo []byte
	relogio func() time.Time

	verificando atomic.Bool

	atividades ConferidorAtividade

	dedupMu sync.Mutex
	dedup   map[string]time.Time
}

// NovoServico recusa segredo com menos de 32 bytes. relogio nulo usa time.Now.
func NovoServico(arm Armazem, motor *Motor, pol *Politica, cat *Catalogo, segredo []byte, relogio func() time.Time) (*Servico, error) {
	if err := validarSegredo(segredo); err != nil {
		return nil, fmt.Errorf("novo serviço de auditoria: %w", err)
	}
	if arm == nil || motor == nil || pol == nil || cat == nil {
		return nil, errors.New("novo serviço de auditoria: armazém, motor, política e catálogo são obrigatórios")
	}
	if relogio == nil {
		relogio = time.Now
	}
	return &Servico{arm: arm, motor: motor, pol: pol, cat: cat, segredo: append([]byte(nil), segredo...),
		relogio: relogio, dedup: map[string]time.Time{}}, nil
}

// String e GoString mantêm o segredo fora de %v.
func (s *Servico) String() string   { return "auditoria.Servico{}" }
func (s *Servico) GoString() string { return "auditoria.Servico{}" }

// Catalogo devolve o catálogo de telas em uso.
func (s *Servico) Catalogo() *Catalogo { return s.cat }

// CarregarPolitica lê a configuração do banco para a memória (partida do servidor).
func (s *Servico) CarregarPolitica(ctx context.Context) error {
	cels, err := s.arm.Dados().LerCelulasAuditoria(ctx)
	if err != nil {
		return fmt.Errorf("carregar política de auditoria: %w", err)
	}
	s.pol.Substituir(paraPolitica(cels))
	return nil
}

// MesesRetencao devolve a retenção dos acessos, em meses (rotina de retenção).
func (s *Servico) MesesRetencao(ctx context.Context) (int, error) {
	p, err := s.arm.Dados().LerParametrosAuditoria(ctx)
	if err != nil {
		return 0, err
	}
	return p.RetencaoAcessoMeses, nil
}

// RegistrarAcesso entrega à fila um acesso configurável (middleware de captura). Nunca bloqueia
// e não devolve erro: a captura de leitura não pode derrubar a requisição.
func (s *Servico) RegistrarAcesso(reg dominio.RegistroAuditoria) { s.motor.Enfileirar(reg) }

func paraPolitica(cels []dominio.CelulaAuditoria) []CelulaConfigurada {
	out := make([]CelulaConfigurada, len(cels))
	for i, c := range cels {
		out[i] = CelulaConfigurada{Tela: c.Tela, Acao: c.Acao, Ligado: c.Ligado}
	}
	return out
}

func exigirLeitura(ator dominio.Ator) error {
	if !ator.VeEscolaToda() {
		return errNaoEncontrado
	}
	return nil
}

func exigirAlteracao(ator dominio.Ator) error {
	if err := exigirLeitura(ator); err != nil {
		return err
	}
	return autorizacao.ExigirAdmin(ator)
}

// acessar grava o acesso obrigatório (caminho S): se falhar, o chamador responde 500 sem dados.
func (s *Servico) acessar(ctx context.Context, ator dominio.Ator, tela, entidade string, id uuid.UUID, valor any) error {
	reg := ator.NovoRegistro(entidade, id, dominio.AcaoAcesso, nil, valor)
	reg.Tela = tela
	if err := s.motor.GravarSincrono(ctx, reg); err != nil {
		return fmt.Errorf("registrar acesso à auditoria: %w", err)
	}
	return nil
}

// ---- Consulta -------------------------------------------------------------------------------

// Filtro reúne os parâmetros de GET /auditoria (contrato 8.1). Datas são civis, no fuso da escola.
type Filtro struct {
	De, Ate     *dominio.Data
	UsuarioID   *uuid.UUID
	Tela        string
	Acao        string
	Entidade    string
	EntidadeID  *uuid.UUID
	AlunoID     *uuid.UUID
	Dispositivo *uuid.UUID

	Pagina        int
	TamanhoPagina int
}

type filtroResolvido struct {
	f       dominio.FiltroAuditoria
	de, ate dominio.Data
	pagina  int
	tamanho int
	paraLog map[string]any
}

// reEntidade é o formato dos nomes de entidade gravados (letras minúsculas e sublinhado).
var reEntidade = regexp.MustCompile(`^[a-z_]{1,60}$`)

var acoesValidas = []dominio.AcaoAuditoria{
	dominio.AcaoAcesso, dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao, dominio.AcaoImpressao,
	dominio.AcaoExportacao, dominio.AcaoGenese, dominio.AcaoCorte, dominio.AcaoDescarte,
}

func (s *Servico) resolver(f Filtro) (filtroResolvido, error) {
	var r filtroResolvido
	hoje := dominio.DataDe(s.relogio())
	r.ate = hoje
	if f.Ate != nil {
		r.ate = *f.Ate
	}
	r.de = dominio.Data{Time: r.ate.AddDate(0, 0, -6)}
	if f.De != nil {
		r.de = *f.De
	}
	if r.ate.Before(r.de.Time) || int(r.ate.Sub(r.de.Time).Hours()/24) > maximoDiasPeriodo {
		return r, errIntervalo
	}
	if f.Tela != "" {
		if _, ok := s.cat.Tela(f.Tela); !ok && f.Tela != TelaSistema && f.Tela != TelaLegado {
			return r, errFiltro.ComCampo("tela", "Tela desconhecida.")
		}
	}
	if f.Acao != "" && !slices.Contains(acoesValidas, dominio.AcaoAuditoria(f.Acao)) {
		return r, errFiltro.ComCampo("acao", "Ação desconhecida.")
	}
	if f.Entidade != "" && !reEntidade.MatchString(f.Entidade) {
		return r, errFiltro.ComCampo("entidade", "Use só letras minúsculas e sublinhado, até 60 caracteres.")
	}
	r.pagina, r.tamanho = f.Pagina, f.TamanhoPagina
	if r.pagina == 0 {
		r.pagina = 1
	}
	if r.tamanho == 0 {
		r.tamanho = 25
	}
	if r.pagina < 1 {
		return r, errFiltro.ComCampo("pagina", "A página começa em 1.")
	}
	if r.tamanho < 1 || r.tamanho > 100 {
		return r, errFiltro.ComCampo("tamanhoPagina", "Use de 1 a 100 itens por página.")
	}
	r.f = dominio.FiltroAuditoria{
		De:        time.Date(r.de.Year(), r.de.Month(), r.de.Day(), 0, 0, 0, 0, dominio.FusoEscola),
		Ate:       time.Date(r.ate.Year(), r.ate.Month(), r.ate.Day()+1, 0, 0, 0, 0, dominio.FusoEscola),
		UsuarioID: f.UsuarioID, Tela: f.Tela, Acao: dominio.AcaoAuditoria(f.Acao), Entidade: f.Entidade,
		EntidadeID: f.EntidadeID, AlunoID: f.AlunoID, Dispositivo: f.Dispositivo,
	}
	// Só ids, datas e códigos do catálogo entram no registro de acesso (minimização).
	r.paraLog = map[string]any{"de": r.de.String(), "ate": r.ate.String()}
	for k, v := range map[string]*uuid.UUID{"usuarioId": f.UsuarioID, "entidadeId": f.EntidadeID, "alunoId": f.AlunoID, "dispositivo": f.Dispositivo} {
		if v != nil {
			r.paraLog[k] = v.String()
		}
	}
	for k, v := range map[string]string{"tela": f.Tela, "acao": f.Acao, "entidade": f.Entidade} {
		if v != "" {
			r.paraLog[k] = v
		}
	}
	return r, nil
}

// UsuarioRef identifica quem agiu. Usuário desativado aparece com ativo=false.
type UsuarioRef struct {
	ID    uuid.UUID `json:"id"`
	Nome  string    `json:"nome"`
	Ativo bool      `json:"ativo"`
}

// TelaRef é o código estável e o rótulo da tela.
type TelaRef struct {
	Codigo string `json:"codigo"`
	Rotulo string `json:"rotulo"`
}

// Selagem mostra a posição do registro na cadeia. Chave e SeladaEm só vêm no detalhe.
type Selagem struct {
	Selado    bool       `json:"selado"`
	Cadeia    string     `json:"cadeia"`
	Sequencia *int64     `json:"sequencia"`
	Chave     *string    `json:"chave,omitempty"`
	SeladaEm  *time.Time `json:"seladaEm,omitempty"`
}

// Item é uma linha da listagem.
type Item struct {
	ID               uuid.UUID   `json:"id"`
	OcorridoEm       time.Time   `json:"ocorridoEm"`
	Usuario          *UsuarioRef `json:"usuario"`
	Tela             TelaRef     `json:"tela"`
	Acao             string      `json:"acao"`
	Entidade         *string     `json:"entidade"`
	EntidadeID       *uuid.UUID  `json:"entidadeId"`
	QuantidadeAlunos int         `json:"quantidadeAlunos"`
	Dispositivo      *uuid.UUID  `json:"dispositivo"`
	IP               string      `json:"ip"`
	NavegadorResumo  string      `json:"navegadorResumo"`
	TemEstados       bool        `json:"temEstados"`
	Selagem          Selagem     `json:"selagem"`
}

// Pagina é a resposta paginada (ADR-0013).
type Pagina struct {
	Itens         []Item `json:"itens"`
	Total         int    `json:"total"`
	Pagina        int    `json:"pagina"`
	TamanhoPagina int    `json:"tamanhoPagina"`
}

// AlunoRef resolve o nome na leitura; nulo se o aluno não existe mais.
type AlunoRef struct {
	ID   uuid.UUID `json:"id"`
	Nome *string   `json:"nome"`
}

// Detalhe é o registro completo, com os dois estados.
type Detalhe struct {
	Item
	Navegador     string          `json:"navegador"`
	Alunos        []AlunoRef      `json:"alunos"`
	ValorAnterior json.RawMessage `json:"valorAnterior"`
	ValorNovo     json.RawMessage `json:"valorNovo"`
}

func (s *Servico) rotuloDaTela(codigo string) string {
	switch codigo {
	case TelaSistema:
		return "Sistema"
	case TelaLegado:
		return "Registros anteriores ao motor de auditoria"
	}
	if t, ok := s.cat.Tela(codigo); ok {
		return t.Rotulo
	}
	return codigo
}

func (s *Servico) paraItem(l dominio.LinhaAuditoria) Item {
	it := Item{
		ID: l.ID, OcorridoEm: l.OcorridoEm.UTC(), Tela: TelaRef{Codigo: l.Tela, Rotulo: s.rotuloDaTela(l.Tela)},
		Acao: string(l.Acao), EntidadeID: l.EntidadeID, QuantidadeAlunos: l.QuantidadeAlunos,
		Dispositivo: l.Dispositivo, IP: l.IP, NavegadorResumo: ResumirNavegador(l.Navegador),
		TemEstados: l.TemEstados,
		Selagem:    Selagem{Selado: l.Sequencia != nil, Cadeia: string(l.Cadeia), Sequencia: l.Sequencia},
	}
	if l.UsuarioID != nil {
		it.Usuario = &UsuarioRef{ID: *l.UsuarioID, Nome: l.UsuarioNome, Ativo: l.UsuarioAtivo}
	}
	if l.Entidade != "" {
		e := l.Entidade
		it.Entidade = &e
	}
	return it
}

// Listar devolve uma página de registros e grava o acesso obrigatório (contrato 8.1).
func (s *Servico) Listar(ctx context.Context, ator dominio.Ator, f Filtro) (Pagina, error) {
	if err := exigirLeitura(ator); err != nil {
		return Pagina{}, err
	}
	r, err := s.resolver(f)
	if err != nil {
		return Pagina{}, err
	}
	if err := s.acessar(ctx, ator, TelaConsulta, "auditoria", uuid.Nil, map[string]any{"filtros": r.paraLog}); err != nil {
		return Pagina{}, err
	}
	linhas, total, err := s.arm.Dados().ListarAuditoria(ctx, r.f, r.pagina, r.tamanho)
	if err != nil {
		return Pagina{}, fmt.Errorf("listar auditoria: %w", err)
	}
	out := Pagina{Itens: make([]Item, 0, len(linhas)), Total: total, Pagina: r.pagina, TamanhoPagina: r.tamanho}
	for _, l := range linhas {
		out.Itens = append(out.Itens, s.paraItem(l))
	}
	return out, nil
}

// Detalhar devolve um registro com os dois estados e grava o acesso obrigatório (contrato 8.2).
func (s *Servico) Detalhar(ctx context.Context, ator dominio.Ator, id uuid.UUID) (Detalhe, error) {
	if err := exigirLeitura(ator); err != nil {
		return Detalhe{}, err
	}
	if err := s.acessar(ctx, ator, TelaConsulta, "auditoria", id, nil); err != nil {
		return Detalhe{}, err
	}
	d := s.arm.Dados()
	l, err := d.ObterAuditoria(ctx, id)
	if errors.Is(err, dominio.ErrNaoEncontrado) {
		return Detalhe{}, errNaoEncontrado
	}
	if err != nil {
		return Detalhe{}, fmt.Errorf("detalhar auditoria: %w", err)
	}
	nomes, err := d.NomesDeAlunos(ctx, l.AlunosIDs)
	if err != nil {
		return Detalhe{}, err
	}
	it := s.paraItem(l)
	it.QuantidadeAlunos = len(l.AlunosIDs)
	if l.Chave != nil {
		h := hex.EncodeToString(l.Chave)
		it.Selagem.Chave = &h
	}
	it.Selagem.SeladaEm = l.SeladaEm
	det := Detalhe{Item: it, Navegador: l.Navegador, Alunos: make([]AlunoRef, 0, len(l.AlunosIDs)),
		ValorAnterior: l.ValorAnterior, ValorNovo: l.ValorNovo}
	for _, a := range l.AlunosIDs {
		ref := AlunoRef{ID: a}
		if n, ok := nomes[a]; ok {
			ref.Nome = &n
		}
		det.Alunos = append(det.Alunos, ref)
	}
	return det, nil
}

// ---- Impressão ------------------------------------------------------------------------------

// ImpressaoReq é o aviso de impressão do navegador (contrato 8.6). O objeto que vale depende da
// tela (tipoObjeto): o que não se aplica à tela é ignorado, e não verificado nem gravado.
type ImpressaoReq struct {
	Tela        string     `json:"tela"`
	TurmaID     *uuid.UUID `json:"turmaId"`
	AlunoID     *uuid.UUID `json:"alunoId"`
	AtividadeID *uuid.UUID `json:"atividadeId"`
}

// TipoObjeto diz que objeto uma tela imprime (contrato 8.6).
type TipoObjeto int

const (
	// ObjetoNenhum: a tela não tem objeto (painéis, administração, auditoria, listas gerais).
	ObjetoNenhum TipoObjeto = iota
	// ObjetoTurma: turma e, opcionalmente, aluno; conferidos pelo vínculo da turma.
	ObjetoTurma
	// ObjetoAtividade: atividade do contraturno, conferida pelo serviço do contraturno.
	ObjetoAtividade
)

// objetoPorTela define, por tela, o objeto da impressão. Toda tela que não está aqui usa a turma.
var objetoPorTela = map[string]TipoObjeto{
	"sessao": ObjetoNenhum, "painel": ObjetoNenhum, "painel.performance": ObjetoNenhum,
	"admin.escola": ObjetoNenhum, "admin.disciplinas": ObjetoNenhum, "admin.usuarios": ObjetoNenhum,
	"admin.anos_letivos": ObjetoNenhum, "admin.perfil_avaliacao": ObjetoNenhum, "admin.turmas": ObjetoNenhum, "admin.email": ObjetoNenhum,
	"admin.auditoria": ObjetoNenhum, "auditoria.consulta": ObjetoNenhum, "auditoria.verificacao": ObjetoNenhum,
	"contraturno.atividades": ObjetoNenhum, "contraturno.matriculas": ObjetoNenhum,
	"contraturno.presenca": ObjetoAtividade,
}

// ObjetoDaTela devolve o tipo de objeto da impressão da tela.
func ObjetoDaTela(tela string) TipoObjeto {
	if t, ok := objetoPorTela[tela]; ok {
		return t
	}
	return ObjetoTurma
}

// ConferidorAtividade confere o vínculo do ator com uma atividade do contraturno (o instrutor
// responsável, ou a coordenação e a administração). É implementado pelo serviço do contraturno.
type ConferidorAtividade interface {
	ConferirAtividade(ctx context.Context, atividadeID uuid.UUID, ator dominio.Ator) error
}

// DefinirConferidorAtividade liga o serviço do contraturno. Sem ele, um aviso com atividade é
// respondido com 404 (falha fechada).
func (s *Servico) DefinirConferidorAtividade(c ConferidorAtividade) { s.atividades = c }

// RegistrarImpressao confere o alcance do ator sobre o objeto da tela e grava a impressão:
// obrigatória (tela com dados de aluno) pelo caminho síncrono, e configurável pela fila. Uma
// impressão obrigatória nunca é recusada por falta de objeto: sem objeto, grava com a entidade
// vazia. Avisos repetidos do mesmo usuário, tela e objeto em menos de 10 s viram um só.
func (s *Servico) RegistrarImpressao(ctx context.Context, ator dominio.Ator, req ImpressaoReq) error {
	if _, ok := s.cat.Celula(req.Tela, dominio.AcaoImpressao); !ok {
		return errTelaInvalida
	}
	// Telas de administração e de auditoria só para quem as lê (administração e coordenação).
	if strings.HasPrefix(req.Tela, "admin.") || strings.HasPrefix(req.Tela, "auditoria.") {
		if err := exigirLeitura(ator); err != nil {
			return err
		}
	}
	d := s.arm.Dados()
	var reg dominio.RegistroAuditoria
	var objeto string
	switch ObjetoDaTela(req.Tela) {
	case ObjetoTurma:
		turmaID := req.TurmaID
		if req.AlunoID != nil {
			acesso, err := autorizacao.Aluno(ctx, d, ator, *req.AlunoID)
			if err != nil {
				return err
			}
			if turmaID != nil && *turmaID != acesso.TurmaID {
				return errNaoEncontrado
			}
			t := acesso.TurmaID
			turmaID = &t
		} else if turmaID != nil {
			if _, err := autorizacao.Turma(ctx, d, ator, *turmaID); err != nil {
				return err
			}
		}
		switch {
		case req.AlunoID != nil:
			reg = ator.NovoRegistro("aluno", *req.AlunoID, dominio.AcaoImpressao, nil, nil, *req.AlunoID)
		case turmaID != nil:
			reg = ator.NovoRegistro("turma", *turmaID, dominio.AcaoImpressao, nil, nil)
		default:
			reg = ator.NovoRegistro("", uuid.Nil, dominio.AcaoImpressao, nil, nil)
		}
		objeto = ponteiro(turmaID) + "|" + ponteiro(req.AlunoID)
	case ObjetoAtividade:
		if req.AtividadeID != nil {
			if s.atividades == nil {
				return errNaoEncontrado
			}
			if err := s.atividades.ConferirAtividade(ctx, *req.AtividadeID, ator); err != nil {
				return err
			}
			reg = ator.NovoRegistro("contraturno_atividade", *req.AtividadeID, dominio.AcaoImpressao, nil, nil)
			objeto = req.AtividadeID.String()
		} else {
			reg = ator.NovoRegistro("", uuid.Nil, dominio.AcaoImpressao, nil, nil)
		}
	default:
		reg = ator.NovoRegistro("", uuid.Nil, dominio.AcaoImpressao, nil, nil)
	}
	reg.Tela = req.Tela

	chave := ator.UsuarioID.String() + "|" + req.Tela + "|" + objeto
	if s.repetido(chave) {
		return nil
	}
	if s.motor.Obrigatorio(reg) {
		if err := s.motor.GravarSincrono(ctx, reg); err != nil {
			return fmt.Errorf("registrar impressão: %w", err)
		}
	} else {
		s.motor.Enfileirar(reg)
	}
	s.marcar(chave)
	return nil
}

func ponteiro(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}

// isNaoEncontrado reconhece qualquer erro de domínio do tipo "não encontrado" (inclusive o do
// repositório para aluno inexistente).
func isNaoEncontrado(err error) bool {
	var e *dominio.Erro
	return errors.As(err, &e) && e.Tipo == dominio.TipoNaoEncontrado
}

func (s *Servico) repetido(chave string) bool {
	s.dedupMu.Lock()
	defer s.dedupMu.Unlock()
	t, ok := s.dedup[chave]
	return ok && s.relogio().Sub(t) < janelaImpressao
}

func (s *Servico) marcar(chave string) {
	s.dedupMu.Lock()
	defer s.dedupMu.Unlock()
	agora := s.relogio()
	if len(s.dedup) >= limiteEntradasDedup {
		for k, t := range s.dedup {
			if agora.Sub(t) >= janelaImpressao {
				delete(s.dedup, k)
			}
		}
	}
	s.dedup[chave] = agora
}
