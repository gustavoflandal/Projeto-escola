package aplicacao

import (
	"errors"
	"log/slog"

	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
)

// ErrMotorNaoConfigurado é devolvido quando o servidor fora do desenvolvimento não recebeu o
// motor de auditoria real.
var ErrMotorNaoConfigurado = errors.New("motor de auditoria não configurado")

// ExigirMotor é a garantia de que o motor de auditoria existe: sem motor injetado, o servidor fora do
// desenvolvimento não sobe, e o motor padrão (segredo público) nunca assina registros de produção.
// Em desenvolvimento, apenas avisa. cmd/servidor cria o motor real e o injeta em todos os armazéns.
func ExigirMotor(ambiente string, motor Preparador, log *slog.Logger) error {
	if motor != nil {
		return nil
	}
	if ambiente != "desenvolvimento" {
		return ErrMotorNaoConfigurado
	}
	if log != nil {
		log.Warn("auditoria: motor real não configurado; usando o segredo público de desenvolvimento (sem valor de prova)")
	}
	return nil
}

// MotorReal reúne o que o servidor e as ferramentas de carga precisam do motor de auditoria.
type MotorReal struct {
	Motor    *auditoria.Motor
	Selador  *auditoria.Selador
	Politica *auditoria.Politica
	Catalogo *auditoria.Catalogo
}

// NovoMotorReal cria o motor de auditoria real (ADR-0018): fila, política em memória e o selador
// que o acompanha, sobre o banco dado. O segredo nunca é registrado. Quem chama deve chamar
// Motor.Encerrar na parada. É a única fábrica do motor fora de testes: o servidor e o extrator a usam.
func NovoMotorReal(segredo []byte, banco *repositorio.Banco, log *slog.Logger) (*MotorReal, error) {
	repos := banco.Repos()
	selador, err := auditoria.NovoSelador(segredo, repos, log)
	if err != nil {
		return nil, err
	}
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	motor, err := auditoria.NovoMotor(segredo, cat, pol, repos, log, auditoria.ConfigFila{AoGravarLote: selador.Acordar})
	if err != nil {
		return nil, err
	}
	return &MotorReal{Motor: motor, Selador: selador, Politica: pol, Catalogo: cat}, nil
}
