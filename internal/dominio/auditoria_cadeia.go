package dominio

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Tipos de apoio ao motor de auditoria (ADR-0018): selagem, percurso da cadeia, listagem e corte.
// Ficam no domínio para que o serviço e o repositório os compartilhem sem depender um do outro.

// RegistroSelado é um registro da trilha já selado: o conteúdo mais sequência, chave e selagem.
// ValorAnterior e ValorNovo vêm do banco como json.RawMessage (nil quando o campo é SQL NULL).
type RegistroSelado struct {
	RegistroAuditoria
	Sequencia int64
	Chave     []byte
	SeladaEm  time.Time
}

// CabecaCadeia é o estado de uma cadeia (tabela auditoria_cadeia).
type CabecaCadeia struct {
	Cadeia          Cadeia
	UltimaSequencia int64
	UltimaChave     []byte
	IDSegredo       []byte
	AtualizadaEm    time.Time
}

// Selo é o resultado do cálculo de selagem de um registro. A sequência não faz parte dele: o
// repositório a impõe como UltimaSequencia + 1. MACOrigem só é usado quando o registro ainda
// não o tinha (gênese e legados); nos demais, deve vir nulo ou igual ao gravado.
type Selo struct {
	MACOrigem []byte
	Chave     []byte
}

// FaixaSequencia é um trecho contíguo de sequências removido por um corte de retenção.
type FaixaSequencia struct {
	De         int64
	Ate        int64
	Quantidade int64
	ChaveFinal []byte
}

// InfoCorte descreve o que a retenção vai remover da cadeia de acesso. O serviço usa essas
// informações para montar o registro de "corte" (que o repositório grava na mesma transação).
type InfoCorte struct {
	Particoes  []string
	Faixas     []FaixaSequencia
	Quantidade int64
	Limite     time.Time
}

// ResultadoCorte informa o desfecho de CortarParticoesAcesso.
type ResultadoCorte struct {
	// OcupadoOuAdiado é verdadeiro quando outro selador tem a trava ou há registros sem selo
	// nas partições vencidas; nada foi removido e a rotina tenta de novo no próximo ciclo.
	OcupadoOuAdiado bool
	Info            *InfoCorte // nil se não havia partição vencida
}

// FiltroAuditoria reúne os filtros da listagem (contrato M7b, seção 8.1). Campos nulos ou
// zerados não filtram. De é inclusivo e Ate é exclusivo (instantes; o serviço converte datas).
type FiltroAuditoria struct {
	De, Ate     time.Time
	UsuarioID   *uuid.UUID
	Tela        string
	Acao        AcaoAuditoria
	Entidade    string
	EntidadeID  *uuid.UUID
	AlunoID     *uuid.UUID
	Dispositivo *uuid.UUID
}

// LinhaAuditoria é um registro para consulta. Na listagem, os valores e AlunosIDs ficam vazios
// (só QuantidadeAlunos e TemEstados); no detalhe, vêm preenchidos.
type LinhaAuditoria struct {
	ID         uuid.UUID
	Cadeia     Cadeia
	OcorridoEm time.Time

	UsuarioID    *uuid.UUID
	UsuarioNome  string
	UsuarioAtivo bool

	Dispositivo *uuid.UUID
	IP          string
	Navegador   string
	Tela        string

	Acao       AcaoAuditoria
	Entidade   string
	EntidadeID *uuid.UUID

	QuantidadeAlunos int
	AlunosIDs        []uuid.UUID
	TemEstados       bool

	ValorAnterior json.RawMessage
	ValorNovo     json.RawMessage

	Sequencia *int64
	Chave     []byte
	SeladaEm  *time.Time
}

// LeitorCadeia é o que a verificação lê do repositório. Fica no domínio para que o repositório
// possa devolvê-lo (leitura em instantâneo) sem depender do serviço.
type LeitorCadeia interface {
	PercorrerCadeia(ctx context.Context, c Cadeia, fn func(RegistroSelado) error) error
	LerCabeca(ctx context.Context, c Cadeia) (*CabecaCadeia, error)
	LerGenese(ctx context.Context, c Cadeia) (*RegistroSelado, error)
	ResumoLegado(ctx context.Context) (int64, string, error)
	ListarCortes(ctx context.Context) ([]RegistroSelado, error)
	ContarPendentes(ctx context.Context, c Cadeia) (int64, *time.Time, error)
	ContarNaParticaoPadrao(ctx context.Context, c Cadeia) (int64, error)
}

// LeitorInstantaneo é implementado por quem sabe ler tudo num único instantâneo consistente
// (REPEATABLE READ, somente leitura). A verificação o usa quando disponível, para que um selador
// gravando em paralelo não produza quebras falsas.
type LeitorInstantaneo interface {
	EmInstantaneo(ctx context.Context, fn func(LeitorCadeia) error) error
}
