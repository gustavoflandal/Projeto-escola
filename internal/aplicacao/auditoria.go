package aplicacao

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

// Preparador é o que a aplicação exige do motor de auditoria (ADR-0018): decidir pela política e
// pelo mínimo obrigatório, completar a origem e assinar o registro. *auditoria.Motor o satisfaz.
type Preparador interface {
	PrepararComErro(reg dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool, error)
}

// registrador é a parte do repositório que insere o registro já preparado.
type registrador interface {
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
}

// gravarAuditado é o decorador de RegistrarAuditoria (contrato M7b, seção 10): o motor prepara o
// registro e o repositório o insere na MESMA transação da mudança (caminho T). Se a preparação
// falhar, o erro sobe e a transação é desfeita: o mínimo obrigatório nunca se perde em silêncio
// (regra 7). Se a política mandar não gravar (célula configurável desligada), não grava.
func gravarAuditado(ctx context.Context, p Preparador, d registrador, reg dominio.RegistroAuditoria) error {
	if p == nil {
		// Falha fechada: fora de binário de teste, um armazém sem motor nunca assina com o segredo
		// público de desenvolvimento.
		if !emBinarioDeTeste() {
			return ErrMotorNaoConfigurado
		}
		p = preparadorPadrao()
	}
	preparado, ok, err := p.PrepararComErro(reg)
	if err != nil {
		return fmt.Errorf("preparar registro de auditoria: %w", err)
	}
	if !ok {
		return nil
	}
	return d.RegistrarAuditoria(ctx, preparado)
}

// padrao é o motor usado SÓ por testes e ferramentas, quando o armazém não recebe um: catálogo e
// política padrão, o segredo público de desenvolvimento e nenhuma fila (só PrepararComErro é usado
// aqui, e ele não grava nada). Fora de testes, o binário do servidor injeta o motor real, com o
// segredo real, em TODOS os armazéns que gravam auditoria (cmd/servidor, motorDeAuditoria).
// emBinarioDeTeste diz se o código roda dentro de um binário de teste (testing.Testing). É uma
// variável para o teste da falha fechada poder simular o binário de produção.
var emBinarioDeTeste = testing.Testing

var (
	padraoOnce sync.Once
	padraoMot  *auditoria.Motor
	padraoErr  error
)

func preparadorPadrao() Preparador {
	padraoOnce.Do(func() {
		cat := auditoria.CatalogoPadrao()
		padraoMot, padraoErr = auditoria.NovoMotor([]byte(auditoria.SegredoDesenvolvimento), cat,
			auditoria.NovaPolitica(cat), gravadorNulo{}, nil, auditoria.ConfigFila{})
	})
	if padraoErr != nil {
		panic(fmt.Sprintf("motor de auditoria padrão: %v", padraoErr))
	}
	return padraoMot
}

// gravadorNulo satisfaz GravadorLote para o motor padrão, que nunca enfileira nem grava.
type gravadorNulo struct{}

func (gravadorNulo) InserirAuditoriaLote(context.Context, []dominio.RegistroAuditoria) error {
	return fmt.Errorf("motor de auditoria padrão não tem fila")
}

func (gravadorNulo) RegistrarAuditoria(context.Context, dominio.RegistroAuditoria) error {
	return fmt.Errorf("motor de auditoria padrão não grava")
}
