package auditoria

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"alcance/internal/dominio"
)

// ErrSegredoDiferente indica cabeça gravada com outro segredo.
var ErrSegredoDiferente = dominio.ErrSegredoDiferente

// ErrCabecaAusente indica registros já selados sem a linha de auditoria_cadeia: o selador falha
// fechado, em vez de recomeçar na sequência 1.
var ErrCabecaAusente = dominio.ErrCabecaAusente

// ErrLegadoDivergente indica que o resumo dos registros legados não confere com o da gênese
// (contrato 3.4): o selador não sela a cadeia permanente até a divergência ser tratada.
var ErrLegadoDivergente = errors.New("LEGADO_DIVERGENTE: o resumo dos registros anteriores ao M7b não confere com a gênese")

const (
	limitePassada  = 1000
	periodoPassada = time.Second
	periodoAncora  = time.Hour
)

// RepositorioCadeia é o que o selador precisa do repositório.
type RepositorioCadeia interface {
	SelarPendentes(ctx context.Context, c dominio.Cadeia, limite int, idSegredo []byte, agora time.Time,
		selar func(cabeca dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error)) (int, bool, error)
	LerCabeca(ctx context.Context, c dominio.Cadeia) (*dominio.CabecaCadeia, error)
	LerGenese(ctx context.Context, c dominio.Cadeia) (*dominio.RegistroSelado, error)
	ResumoLegado(ctx context.Context) (int64, string, error)
}

// Selador sela os registros pendentes, uma cadeia por vez, sob a trava consultiva do banco
// (que garante um único selador mesmo com dois processos).
type Selador struct {
	segredo   []byte
	idSegredo []byte
	r         RepositorioCadeia
	log       *slog.Logger
	relogio   func() time.Time
	acordar   chan struct{}

	mu        sync.Mutex
	ultimoErr string
	ultimoLog time.Time
}

// NovoSelador recusa segredo com menos de 32 bytes.
func NovoSelador(segredo []byte, r RepositorioCadeia, log *slog.Logger) (*Selador, error) {
	if err := validarSegredo(segredo); err != nil {
		return nil, fmt.Errorf("novo selador de auditoria: %w", err)
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &Selador{
		segredo: append([]byte(nil), segredo...), r: r, log: log, relogio: time.Now,
		acordar: make(chan struct{}, 1),
	}
	s.idSegredo = IDSegredo(s.segredo)
	return s, nil
}

// String e GoString impedem que o segredo apareça em %v, %+v ou %#v.
func (s *Selador) String() string   { return "auditoria.Selador{}" }
func (s *Selador) GoString() string { return "auditoria.Selador{}" }

// Acordar pede uma passada imediata (o motor chama depois de gravar um lote). Não bloqueia.
func (s *Selador) Acordar() {
	select {
	case s.acordar <- struct{}{}:
	default:
	}
}

// Executar é o laço: uma passada por segundo (ou ao ser acordado), âncora no log a cada hora
// e na parada. Devolve quando ctx termina.
func (s *Selador) Executar(ctx context.Context) {
	tick := time.NewTicker(periodoPassada)
	defer tick.Stop()
	ancora := time.NewTicker(periodoAncora)
	defer ancora.Stop()
	s.Ancorar(ctx)
	for {
		select {
		case <-ctx.Done():
			fim, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			_ = s.UltimaPassada(fim)
			s.Ancorar(fim)
			cancel()
			return
		case <-tick.C:
		case <-s.acordar:
		case <-ancora.C:
			s.Ancorar(ctx)
			continue
		}
		if err := s.Passada(ctx); err != nil && ctx.Err() == nil {
			s.registrarErro(err)
		}
	}
}

func (s *Selador) registrarErro(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	msg := err.Error()
	agora := s.relogio()
	if msg == s.ultimoErr && agora.Sub(s.ultimoLog) < time.Minute {
		return
	}
	s.ultimoErr, s.ultimoLog = msg, agora
	s.log.Error("auditoria: falha na passada do selador", "erro", err)
}

// Passada sela, nas duas cadeias (permanente primeiro), tudo o que está pendente, em blocos de
// 1.000. Se outro selador tem a trava, a passada daquela cadeia é pulada (sem erro).
func (s *Selador) Passada(ctx context.Context) error {
	_, err := s.passada(ctx, cadeiasDoSelador)
	return err
}

var cadeiasDoSelador = []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso}

// passada percorre as cadeias dadas e devolve as que foram puladas por falta da trava, além do
// primeiro erro. Um erro numa cadeia não impede a passada das seguintes.
func (s *Selador) passada(ctx context.Context, cadeias []dominio.Cadeia) (puladas []dominio.Cadeia, primeiro error) {
	for _, c := range cadeias {
		for {
			n, obteve, err := s.passadaCadeia(ctx, c)
			if err != nil {
				if primeiro == nil {
					primeiro = fmt.Errorf("selar cadeia %s: %w", c, err)
				}
				break
			}
			if !obteve {
				puladas = append(puladas, c)
				break
			}
			if n < limitePassada {
				break
			}
		}
	}
	return puladas, primeiro
}

// UltimaPassada é a passada da parada: repete, até obter a trava (ou até o prazo de ctx), as
// cadeias que foram puladas, em vez de pular em silêncio. Uma cadeia que deu erro não é
// repetida, mas o erro dela não impede a repetição da outra: a cadeia de acesso pulada por falta
// de trava é selada mesmo que a permanente tenha falhado. Devolve o primeiro erro.
func (s *Selador) UltimaPassada(ctx context.Context) error {
	pendentes := cadeiasDoSelador
	var primeiro error
	for {
		puladas, err := s.passada(ctx, pendentes)
		if err != nil {
			s.log.Error("auditoria: falha na última passada do selador", "erro", err)
			if primeiro == nil {
				primeiro = err
			}
		}
		if len(puladas) == 0 {
			return primeiro
		}
		pendentes = puladas
		select {
		case <-ctx.Done():
			s.log.Error("auditoria: última passada do selador não obteve a trava no prazo")
			return errors.Join(primeiro, fmt.Errorf("última passada do selador: %w", ctx.Err()))
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// limiteOrigem devolve a maior sequência em que o selador pode calcular o mac_origem de um
// registro que não o tem: 1 (a gênese) e, na cadeia permanente, os N legados logo depois dela
// (contrato 3.4). Antes disso, confere o resumo do legado com o da gênese. Fora dessa faixa o
// selador nunca calcula mac_origem: o registro é selado sem ele, e a verificação o aponta.
func (s *Selador) limiteOrigem(ctx context.Context, c dominio.Cadeia) (int64, error) {
	if c != dominio.CadeiaPermanente {
		return 1, nil
	}
	g, err := s.r.LerGenese(ctx, c)
	if err != nil {
		return 0, err
	}
	if g == nil {
		return 1, nil
	}
	qtd, resumo, tem, err := legadoDaGenese(g)
	if err != nil {
		return 0, err
	}
	if !tem {
		return 1, nil
	}
	limite := 1 + qtd
	cab, err := s.r.LerCabeca(ctx, c)
	if err != nil {
		return 0, err
	}
	if cab != nil && cab.UltimaSequencia >= limite {
		return limite, nil // fase do legado concluída; nada a conferir
	}
	n, rec, err := s.r.ResumoLegado(ctx)
	if err != nil {
		return 0, err
	}
	if n != qtd || rec != resumo {
		return 0, ErrLegadoDivergente
	}
	return limite, nil
}

func (s *Selador) passadaCadeia(ctx context.Context, c dominio.Cadeia) (int, bool, error) {
	limite, err := s.limiteOrigem(ctx, c)
	if err != nil {
		return 0, true, err
	}
	// A cabeça ausente com registros selados (ErrCabecaAusente) e o segredo diferente
	// (ErrSegredoDiferente) são conferidos pelo repositório dentro de SelarPendentes, sob a trava.
	return s.r.SelarPendentes(ctx, c, limitePassada, s.idSegredo, s.relogio(),
		func(cab dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error) {
			seq := cab.UltimaSequencia + 1
			mac := reg.MACOrigem
			var novo []byte
			if len(mac) == 0 {
				genese := reg.Acao == dominio.AcaoGenese && seq == 1
				legado := reg.Tela == TelaLegado && seq > 1 && seq <= limite
				if genese || legado {
					m, err := MACOrigem(s.segredo, reg)
					if err != nil {
						return dominio.Selo{}, err
					}
					mac, novo = m, m
				}
			}
			chave, err := ChaveEncadeada(s.segredo, c, seq, mac, cab.UltimaChave)
			if err != nil {
				return dominio.Selo{}, err
			}
			return dominio.Selo{MACOrigem: novo, Chave: chave}, nil
		})
}

// Ancorar grava no log, que fica fora do banco, a cabeça de cada cadeia: cadeia, sequência e os
// 16 primeiros caracteres hexadecimais da chave (contrato 7.2). Permite perceber a remoção da
// cauda feita por quem também altera auditoria_cadeia.
func (s *Selador) Ancorar(ctx context.Context) {
	for _, c := range []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso} {
		cab, err := s.r.LerCabeca(ctx, c)
		if err != nil {
			s.log.Error("auditoria: falha ao ler a cabeça para a âncora", "cadeia", string(c), "erro", err)
			continue
		}
		if cab == nil {
			continue
		}
		s.log.Info("auditoria: âncora da cadeia", "cadeia", string(c),
			"sequencia", cab.UltimaSequencia, "chave", resumoChave(cab.UltimaChave))
	}
}

func resumoChave(k []byte) string {
	h := hex.EncodeToString(k)
	if len(h) > 16 {
		h = h[:16]
	}
	return h
}

// legadoDaGenese lê, do valor_novo da gênese, a quantidade e o resumo dos registros legados.
func legadoDaGenese(g *dominio.RegistroSelado) (quantidade int64, resumo string, tem bool, err error) {
	var v struct {
		Legado *struct {
			Quantidade int64  `json:"quantidade"`
			Resumo     string `json:"resumo"`
		} `json:"legado"`
	}
	if raw, ok := g.ValorNovo.(json.RawMessage); ok && len(raw) > 0 {
		if err := json.Unmarshal(raw, &v); err != nil {
			return 0, "", false, fmt.Errorf("ler resumo do legado na gênese: %w", err)
		}
	}
	if v.Legado == nil {
		return 0, "", false, nil
	}
	return v.Legado.Quantidade, v.Legado.Resumo, true, nil
}
