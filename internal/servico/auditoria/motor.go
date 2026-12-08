package auditoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// limiteNavegador acompanha varchar(300) da coluna (mesmo limite de sessao.user_agent).
const limiteNavegador = 300

// GravadorLote é o que o motor precisa do repositório: COPY em lote para a fila e inserção
// síncrona para os registros do próprio motor e para o obrigatório que chegar à fila por engano.
type GravadorLote interface {
	InserirAuditoriaLote(ctx context.Context, regs []dominio.RegistroAuditoria) error
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
}

// ConfigFila reúne os parâmetros da fila (contrato 5.5). Zeros viram os padrões do contrato.
type ConfigFila struct {
	Capacidade    int           // padrão 10.000
	TamanhoLote   int           // padrão 500
	Intervalo     time.Duration // padrão 2 s
	EsperaMinima  time.Duration // nova tentativa após falha do banco; padrão 1 s
	EsperaMaxima  time.Duration // padrão 30 s
	PrazoGravacao time.Duration // limite de cada tentativa no banco; padrão 15 s
	Relogio       func() time.Time
	// AoGravarLote é chamado depois de cada lote gravado (o selador acorda).
	AoGravarLote func()
	// AposEsvaziar é chamado por Encerrar depois de esvaziar a fila (última passada do selador).
	AposEsvaziar func(ctx context.Context)
}

func (c ConfigFila) comPadroes() ConfigFila {
	if c.Capacidade <= 0 {
		c.Capacidade = 10000
	}
	if c.TamanhoLote <= 0 {
		c.TamanhoLote = 500
	}
	if c.Intervalo <= 0 {
		c.Intervalo = 2 * time.Second
	}
	if c.EsperaMinima <= 0 {
		c.EsperaMinima = time.Second
	}
	if c.EsperaMaxima <= 0 {
		c.EsperaMaxima = 30 * time.Second
	}
	if c.PrazoGravacao <= 0 {
		c.PrazoGravacao = 15 * time.Second
	}
	if c.Relogio == nil {
		c.Relogio = time.Now
	}
	return c
}

// Motor decide, assina e grava (de forma assíncrona) os registros de auditoria.
// O segredo nunca sai desta estrutura: não há acessor, e String/GoString o omitem.
type Motor struct {
	segredo []byte
	cat     *Catalogo
	pol     *Politica
	grav    GravadorLote
	log     *slog.Logger
	cfg     ConfigFila

	canal      chan dominio.RegistroAuditoria
	parar      chan struct{} // fechado por Encerrar
	base       context.Context
	cancelBase context.CancelFunc
	emFila     atomic.Int64 // reservas: canal + lote em gravação
	mu         sync.RWMutex // protege fechado e o envio ao canal
	fechado    bool
	encCtx     context.Context
	feito      chan struct{}
	erroEnc    error

	descMu       sync.Mutex
	descN        int64
	descPrimeiro time.Time
	descUltimo   time.Time
	descTotal    atomic.Int64
}

// NovoMotor cria o motor e inicia o gravador em segundo plano. Recusa segredo com menos de 32
// bytes, em qualquer ambiente. O chamador deve chamar Encerrar na parada.
func NovoMotor(segredo []byte, cat *Catalogo, pol *Politica, g GravadorLote, log *slog.Logger, cfg ConfigFila) (*Motor, error) {
	if err := validarSegredo(segredo); err != nil {
		return nil, fmt.Errorf("novo motor de auditoria: %w", err)
	}
	if cat == nil || pol == nil || g == nil {
		return nil, errors.New("novo motor de auditoria: catálogo, política e gravador são obrigatórios")
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	cfg = cfg.comPadroes()
	m := &Motor{
		segredo: append([]byte(nil), segredo...),
		cat:     cat, pol: pol, grav: g, log: log, cfg: cfg,
		canal: make(chan dominio.RegistroAuditoria, cfg.Capacidade),
		parar: make(chan struct{}),
		feito: make(chan struct{}),
	}
	m.base, m.cancelBase = context.WithCancel(context.Background())
	go m.laco()
	return m, nil
}

// String e GoString impedem que o segredo apareça em %v, %+v ou %#v.
func (m *Motor) String() string   { return "auditoria.Motor{}" }
func (m *Motor) GoString() string { return "auditoria.Motor{}" }

// Obrigatorio informa se o registro pertence ao mínimo obrigatório (contrato 4.3).
func (m *Motor) Obrigatorio(reg dominio.RegistroAuditoria) bool {
	return obrigatorio(m.cat, reg)
}

// normalizarIP é o único ponto de normalização do IP (I-2b): inválido vira vazio, o IPv4 mapeado
// em IPv6 vira IPv4 e a zona é descartada. O valor assinado é exatamente o gravado.
func normalizarIP(s string) string {
	if s == "" {
		return ""
	}
	ip, err := netip.ParseAddr(s)
	if err != nil {
		return ""
	}
	return ip.Unmap().WithZone("").String()
}

func truncarRunas(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// PrepararComErro normaliza, decide pela política e pelo mínimo e assina o registro.
// TESTE O ERRO PRIMEIRO: com erro, ok é sempre false e o registro não é assinável (valor que
// não vira JSON); quem grava dentro de transação deve desfazê-la, porque o mínimo obrigatório
// não pode ser perdido em silêncio. Sem erro, ok=false significa que a política manda não gravar.
func (m *Motor) PrepararComErro(reg dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool, error) {
	if reg.Tela == "" {
		reg.Tela = TelaSistema
	}
	reg.IP = normalizarIP(reg.IP)
	reg.Navegador = truncarRunas(reg.Navegador, limiteNavegador)

	obrig := m.Obrigatorio(reg)
	if !obrig && !m.pol.Ligada(reg.Tela, reg.Acao) {
		return reg, false, nil
	}
	if reg.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return reg, false, fmt.Errorf("gerar id da auditoria: %w", err)
		}
		reg.ID = id
	}
	if reg.OcorridoEm.IsZero() {
		reg.OcorridoEm = m.cfg.Relogio()
	}
	reg.OcorridoEm = reg.OcorridoEm.UTC().Truncate(time.Microsecond)
	if reg.Acao == dominio.AcaoAcesso && !obrig {
		reg.Cadeia = dominio.CadeiaAcesso
	} else {
		reg.Cadeia = dominio.CadeiaPermanente
	}
	reg.MACOrigem = nil
	mac, err := MACOrigem(m.segredo, reg)
	if err != nil {
		return reg, false, fmt.Errorf("assinar registro de auditoria: %w", err)
	}
	reg.MACOrigem = mac
	return reg, true, nil
}

// Preparar é PrepararComErro para quem não pode propagar o erro: em caso de falha de assinatura,
// registra no log e devolve ok=false. Quem grava o mínimo obrigatório deve usar PrepararComErro.
func (m *Motor) Preparar(reg dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool) {
	out, ok, err := m.PrepararComErro(reg)
	if err != nil {
		m.log.Error("auditoria: falha ao assinar registro", "erro", err, "tela", reg.Tela, "acao", string(reg.Acao))
		return out, false
	}
	return out, ok
}

// GravarSincrono grava um registro de forma síncrona e fora de transação (impressão obrigatória,
// acesso às telas de auditoria): o chamador responde 500 se devolver erro. Prepara o registro se
// ele ainda não estiver assinado; se a política mandar não gravar, não faz nada.
func (m *Motor) GravarSincrono(ctx context.Context, reg dominio.RegistroAuditoria) error {
	if len(reg.MACOrigem) == 0 {
		p, ok, err := m.PrepararComErro(reg)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}
		reg = p
	}
	if err := m.grav.RegistrarAuditoria(ctx, reg); err != nil {
		return fmt.Errorf("gravar registro de auditoria: %w", err)
	}
	return nil
}

// Enfileirar entrega o registro ao gravador em segundo plano e nunca bloqueia. Um registro ainda
// não preparado é preparado aqui. O mínimo obrigatório não passa pela fila: um registro obrigatório
// é RECUSADO (erro de programação, registrado no log); use GravarSincrono ou a transação.
func (m *Motor) Enfileirar(reg dominio.RegistroAuditoria) {
	if len(reg.MACOrigem) == 0 {
		p, ok, err := m.PrepararComErro(reg)
		if err != nil {
			m.log.Error("auditoria: falha ao assinar registro", "erro", err, "tela", reg.Tela)
			return
		}
		if !ok {
			return
		}
		reg = p
	}
	if m.Obrigatorio(reg) {
		m.log.Error("auditoria: registro obrigatório recusado na fila (erro de programação); use GravarSincrono",
			"tela", reg.Tela, "acao", string(reg.Acao), "entidade", reg.Entidade)
		return
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.fechado {
		m.log.Warn("auditoria: registro configurável recusado depois do encerramento")
		return
	}
	if !m.reservar() {
		m.contarDescarte(reg.OcorridoEm)
		return
	}
	select {
	case m.canal <- reg:
	default: // inalcançável com a reserva, mas nunca bloqueia
		m.emFila.Add(-1)
		m.contarDescarte(reg.OcorridoEm)
	}
}

func (m *Motor) reservar() bool {
	for {
		n := m.emFila.Load()
		if n >= int64(m.cfg.Capacidade) {
			return false
		}
		if m.emFila.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

func (m *Motor) contarDescarte(quando time.Time) {
	m.descTotal.Add(1)
	m.descMu.Lock()
	defer m.descMu.Unlock()
	if m.descN == 0 {
		m.descPrimeiro = quando
	}
	m.descUltimo = quando
	m.descN++
}

// Estado informa o que a tela de integridade mostra da fila.
func (m *Motor) Estado() (pendentes int64, descartadosDesdePartida int64) {
	return m.emFila.Load(), m.descTotal.Load()
}

// laco é o único gravador em segundo plano.
func (m *Motor) laco() {
	defer close(m.feito)
	var (
		lote    []dominio.RegistroAuditoria
		proxima time.Time // não tentar antes disso, depois de uma falha
		espera  = m.cfg.EsperaMinima
		falhou  bool
	)
	tick := time.NewTicker(m.cfg.Intervalo)
	defer tick.Stop()

	tentar := func(ctx context.Context) error {
		for len(lote) > 0 {
			n := min(len(lote), m.cfg.TamanhoLote)
			ctxG, cancel := context.WithTimeout(ctx, m.cfg.PrazoGravacao)
			err := m.grav.InserirAuditoriaLote(ctxG, lote[:n])
			cancel()
			if err != nil {
				return err
			}
			lote = lote[n:]
			m.emFila.Add(int64(-n))
			if m.cfg.AoGravarLote != nil {
				m.cfg.AoGravarLote()
			}
		}
		lote = nil
		return nil
	}
	tentarComEspera := func() {
		if m.cfg.Relogio().Before(proxima) {
			return
		}
		if err := tentar(m.base); err != nil {
			falhou = true
			proxima = m.cfg.Relogio().Add(espera)
			m.log.Error("auditoria: falha ao gravar lote; nova tentativa", "erro", err,
				"pendentes", len(lote), "espera", espera.String())
			espera = min(espera*2, m.cfg.EsperaMaxima)
			return
		}
		falhou = false
		espera = m.cfg.EsperaMinima
		m.gravarDescarte(m.base, false)
	}

	for {
		entrada := m.canal
		if falhou && len(lote) >= m.cfg.TamanhoLote {
			entrada = nil // não cresce sem limite: o canal enche e a fila passa a descartar
		}
		select {
		case <-m.parar:
			m.esvaziar(&lote, tentar)
			return
		case reg := <-entrada:
			lote = append(lote, reg)
			if len(lote) >= m.cfg.TamanhoLote {
				tentarComEspera()
			}
		case <-tick.C:
			if len(lote) > 0 {
				tentarComEspera()
			} else {
				m.gravarDescarte(m.base, false)
			}
		}
	}
}

// esvaziar roda depois de Encerrar: drena o canal, zera a espera de nova tentativa e grava o
// que restou até o prazo de Encerrar. Em qualquer saída por falha ou prazo, registra as contagens
// no log e ainda tenta gravar o registro de descarte.
func (m *Motor) esvaziar(lote *[]dominio.RegistroAuditoria, tentar func(context.Context) error) {
	ctx := m.encCtx
	for drenado := false; !drenado; {
		select {
		case r := <-m.canal:
			*lote = append(*lote, r)
		default:
			drenado = true
		}
	}
	espera := time.Duration(0) // a primeira nova tentativa é imediata
	for len(*lote) > 0 {
		err := tentar(ctx)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			perdidos := len(*lote)
			m.descMu.Lock()
			pend := m.descN
			m.descMu.Unlock()
			m.erroEnc = fmt.Errorf("auditoria: %d registros configuráveis perdidos no encerramento: %w", perdidos, err)
			m.log.Error("auditoria: encerramento sem esvaziar a fila",
				"emFila", m.emFila.Load(), "lote", perdidos, "descartesPendentes", pend)
			for _, r := range *lote {
				m.contarDescarte(r.OcorridoEm)
			}
			*lote = nil
			break
		}
		m.log.Error("auditoria: falha ao gravar no encerramento; nova tentativa", "erro", err)
		select {
		case <-time.After(espera):
		case <-ctx.Done():
		}
		espera = min(max(espera*2, m.cfg.EsperaMinima), m.cfg.EsperaMaxima)
	}
	dctx, cancel := ctx, context.CancelFunc(func() {})
	if ctx.Err() != nil {
		dctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	}
	defer cancel()
	m.gravarDescarte(dctx, true)
	if m.cfg.AposEsvaziar != nil {
		m.cfg.AposEsvaziar(dctx)
	}
}

// gravarDescarte insere o registro "descarte" (síncrono, cadeia permanente) com a contagem
// acumulada, quando há contagem e a fila voltou a ter espaço (contrato 5.5).
func (m *Motor) gravarDescarte(ctx context.Context, forcar bool) {
	m.descMu.Lock()
	n, primeiro, ultimo := m.descN, m.descPrimeiro, m.descUltimo
	m.descMu.Unlock()
	if n == 0 || (!forcar && m.emFila.Load() >= int64(m.cfg.Capacidade)) {
		return
	}
	reg, ok, err := m.PrepararComErro(dominio.RegistroAuditoria{
		Tela: TelaSistema, Acao: dominio.AcaoDescarte,
		ValorNovo: map[string]any{
			"quantidade": n,
			"primeiroEm": primeiro.UTC().Format(time.RFC3339Nano),
			"ultimoEm":   ultimo.UTC().Format(time.RFC3339Nano),
		},
	})
	if err != nil || !ok {
		m.log.Error("auditoria: falha ao montar o registro de descarte", "erro", err)
		return
	}
	ctxG, cancel := context.WithTimeout(ctx, m.cfg.PrazoGravacao)
	defer cancel()
	if err := m.grav.RegistrarAuditoria(ctxG, reg); err != nil {
		m.log.Error("auditoria: falha ao gravar o registro de descarte; tenta de novo", "erro", err)
		return
	}
	m.log.Warn("auditoria: fila cheia; capturas configuráveis descartadas", "quantidade", n)
	m.descMu.Lock()
	m.descN -= n
	if m.descN == 0 {
		m.descPrimeiro, m.descUltimo = time.Time{}, time.Time{}
	}
	m.descMu.Unlock()
}

// Encerrar para a fila: o gravador drena o canal, grava tudo o que restou (a primeira nova
// tentativa é imediata), grava o descarte pendente e chama AposEsvaziar, tudo dentro do prazo de
// ctx. Devolve erro se registros configuráveis foram perdidos ou se o prazo acabou (o mínimo não
// é afetado: nunca passa pela fila). Não deixa goroutine viva depois de retornar.
func (m *Motor) Encerrar(ctx context.Context) error {
	m.mu.Lock()
	if !m.fechado {
		m.fechado = true
		m.encCtx = ctx
		close(m.parar)
		m.cancelBase()
	}
	m.mu.Unlock()
	select {
	case <-m.feito:
		return m.erroEnc
	case <-ctx.Done():
		select { // o gravador também observa ctx: termina logo
		case <-m.feito:
		case <-time.After(5 * time.Second):
		}
		select {
		case <-m.feito:
			if m.erroEnc != nil {
				return m.erroEnc
			}
		default:
		}
		return fmt.Errorf("encerrar auditoria: %w", ctx.Err())
	}
}
