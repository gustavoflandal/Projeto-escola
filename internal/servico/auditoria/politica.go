package auditoria

import (
	"sync/atomic"

	"alcance/internal/dominio"
)

// CelulaConfigurada é uma linha de auditoria_configuracao: a administração alterou o padrão.
type CelulaConfigurada struct {
	Tela   string
	Acao   dominio.AcaoAuditoria
	Ligado bool
}

type chaveCelula struct {
	tela string
	acao dominio.AcaoAuditoria
}

// Politica é a configuração da captura, mantida em memória (contrato 3.5): carregada na partida
// e trocada atomicamente depois do COMMIT do PUT. Nenhuma requisição consulta o banco.
type Politica struct {
	cat   *Catalogo
	atual atomic.Pointer[map[chaveCelula]bool]
}

// NovaPolitica cria a política com os padrões do catálogo e nenhuma alteração.
func NovaPolitica(cat *Catalogo) *Politica {
	p := &Politica{cat: cat}
	vazio := map[chaveCelula]bool{}
	p.atual.Store(&vazio)
	return p
}

// Substituir troca, de uma vez, o conjunto de células alteradas pela administração.
// Células obrigatórias ou inexistentes no catálogo são ignoradas.
func (p *Politica) Substituir(celulas []CelulaConfigurada) {
	m := make(map[chaveCelula]bool, len(celulas))
	for _, c := range celulas {
		cel, ok := p.cat.Celula(c.Tela, c.Acao)
		if !ok || cel.Obrigatoria {
			continue
		}
		m[chaveCelula{c.Tela, c.Acao}] = c.Ligado
	}
	p.atual.Store(&m)
}

// Ligada diz se a célula (tela, ação) deve gravar. Tela ou ação fora do catálogo (inclusive as
// telas reservadas) gravam: a política só silencia células configuráveis conhecidas.
func (p *Politica) Ligada(tela string, acao dominio.AcaoAuditoria) bool {
	cel, ok := p.cat.Celula(tela, acao)
	if !ok || cel.Obrigatoria {
		return true
	}
	if v, ok := (*p.atual.Load())[chaveCelula{tela, acao}]; ok {
		return v
	}
	return cel.PadraoLigado
}
