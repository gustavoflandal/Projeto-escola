// Package dominio reúne entidades, enumerações e erros do Alcance.
// Não importa nenhum pacote de infraestrutura.
package dominio

import "errors"

// TipoErro classifica um erro de domínio. O transporte HTTP é o único lugar
// que traduz o tipo em código de status (docs/arquitetura/api.md).
type TipoErro int

const (
	TipoValidacao      TipoErro = iota + 1 // 400: corpo ou campo inválido
	TipoNaoAutenticado                     // 401: sessão ausente, expirada ou credencial inválida
	TipoProibido                           // 403: tem vínculo, mas não tem permissão
	TipoNaoEncontrado                      // 404: inexistente ou fora do alcance do usuário
	TipoConflito                           // 409: violação de unicidade
	TipoRegraViolada                       // 422: regra de negócio violada
)

// Erro é o erro de domínio com código estável e mensagem pronta para o usuário.
type Erro struct {
	Tipo     TipoErro
	Codigo   string
	Mensagem string
	Campos   map[string]string
}

func (e *Erro) Error() string { return e.Codigo + ": " + e.Mensagem }

// Is permite errors.Is(err, dominio.ErrNaoEncontrado): compara pelo tipo
// quando o alvo é um dos erros genéricos (sem código), e pelo código caso contrário.
func (e *Erro) Is(alvo error) bool {
	var outro *Erro
	if !errors.As(alvo, &outro) {
		return false
	}
	if outro.Codigo == "" {
		return e.Tipo == outro.Tipo
	}
	return e.Codigo == outro.Codigo
}

// NovoErro cria um erro de domínio.
func NovoErro(tipo TipoErro, codigo, mensagem string) *Erro {
	return &Erro{Tipo: tipo, Codigo: codigo, Mensagem: mensagem}
}

// ComCampo devolve uma cópia do erro com a mensagem de um campo acrescentada.
func (e *Erro) ComCampo(campo, mensagem string) *Erro {
	c := *e
	c.Campos = map[string]string{}
	for k, v := range e.Campos {
		c.Campos[k] = v
	}
	c.Campos[campo] = mensagem
	return &c
}

// Erros genéricos, para comparação com errors.Is.
var (
	ErrValidacao      = &Erro{Tipo: TipoValidacao}
	ErrNaoAutenticado = &Erro{Tipo: TipoNaoAutenticado}
	ErrProibido       = &Erro{Tipo: TipoProibido}
	ErrNaoEncontrado  = &Erro{Tipo: TipoNaoEncontrado}
	ErrConflito       = &Erro{Tipo: TipoConflito}
	ErrRegraViolada   = &Erro{Tipo: TipoRegraViolada}
)
