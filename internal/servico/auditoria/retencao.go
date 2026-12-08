package auditoria

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"alcance/internal/dominio"
)

// RepositorioRetencao é o que a retenção precisa do repositório.
type RepositorioRetencao interface {
	GarantirParticoes(ctx context.Context, meses []time.Time) error
	CortarParticoesAcesso(ctx context.Context, limite time.Time,
		montar func(dominio.InfoCorte) (dominio.RegistroAuditoria, error)) (dominio.ResultadoCorte, error)
	ContarNaParticaoPadrao(ctx context.Context, c dominio.Cadeia) (int64, error)
}

// Retencao mantém as partições (cria o mês corrente e os dois seguintes) e corta as partições
// vencidas da cadeia de acesso (contrato 7.5 e 7.6).
type Retencao struct {
	motor *Motor
	r     RepositorioRetencao
	log   *slog.Logger
	// MesesRetencao devolve auditoria_parametros.retencao_acesso_meses.
	meses func(ctx context.Context) (int, error)
}

// NovaRetencao liga a rotina ao motor (que assina o registro de corte) e ao repositório.
func NovaRetencao(motor *Motor, r RepositorioRetencao, meses func(ctx context.Context) (int, error), log *slog.Logger) *Retencao {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Retencao{motor: motor, r: r, meses: meses, log: log}
}

// String e GoString mantêm o segredo do motor fora de %v.
func (r *Retencao) String() string   { return "auditoria.Retencao{}" }
func (r *Retencao) GoString() string { return "auditoria.Retencao{}" }

func inicioDoMesUTC(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// Executar garante as partições e corta as vencidas. "Adiado" (trava ocupada, registro sem selo
// em partição vencida ou lock não obtido no prazo) não é erro: a rotina tenta de novo na
// próxima execução.
func (r *Retencao) Executar(ctx context.Context, agora time.Time) error {
	mes := inicioDoMesUTC(agora)
	if err := r.r.GarantirParticoes(ctx, []time.Time{mes, mes.AddDate(0, 1, 0), mes.AddDate(0, 2, 0)}); err != nil {
		return fmt.Errorf("garantir partições da auditoria: %w", err)
	}
	for _, c := range []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso} {
		n, err := r.r.ContarNaParticaoPadrao(ctx, c)
		if err != nil {
			return fmt.Errorf("conferir partição padrão: %w", err)
		}
		if n > 0 {
			r.log.Warn("auditoria: registros na partição padrão; a manutenção de partições falhou antes",
				"cadeia", string(c), "quantidade", n)
		}
	}

	m, err := r.meses(ctx)
	if err != nil {
		return fmt.Errorf("ler retenção da auditoria: %w", err)
	}
	if m < 1 {
		return fmt.Errorf("retenção da auditoria inválida: %d meses", m)
	}
	limite := mes.AddDate(0, -m, 0)

	res, err := r.r.CortarParticoesAcesso(ctx, limite, func(info dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		reg, ok, err := r.motor.PrepararComErro(dominio.RegistroAuditoria{
			Tela: TelaSistema, Acao: dominio.AcaoCorte,
			ValorNovo: map[string]any{
				"cadeia":        string(dominio.CadeiaAcesso),
				"particoes":     info.Particoes,
				"quantidade":    info.Quantidade,
				"faixas":        faixasParaJSON(info.Faixas),
				"limite":        info.Limite.UTC().Format("2006-01-02"),
				"retencaoMeses": m,
			},
		})
		if err != nil {
			return dominio.RegistroAuditoria{}, err
		}
		if !ok {
			return dominio.RegistroAuditoria{}, errors.New("registro de corte não assinado")
		}
		return reg, nil
	})
	if err != nil {
		return fmt.Errorf("cortar partições de acesso: %w", err)
	}
	switch {
	case res.OcupadoOuAdiado:
		r.log.Info("auditoria: corte por retenção adiado")
	case res.Info != nil:
		r.log.Info("auditoria: corte por retenção concluído",
			"particoes", len(res.Info.Particoes), "registros", res.Info.Quantidade)
	}
	return nil
}

// Rotina executa Executar na partida e uma vez por dia, até ctx terminar.
func (r *Retencao) Rotina(ctx context.Context) {
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := r.Executar(ctx, time.Now()); err != nil && ctx.Err() == nil {
				r.log.Error("auditoria: falha na rotina de retenção", "erro", err)
			}
			t.Reset(24 * time.Hour)
		}
	}
}
