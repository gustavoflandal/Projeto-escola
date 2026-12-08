// Package aplicacao liga os serviços às implementações concretas
// (repositório, correio). É usado pelo binário e pelos testes de integração.
package aplicacao

import (
	"context"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/anexos"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
	"alcance/internal/servico/usuarios"
)

// ArmazemEscolar adapta o Banco à interface do serviço da estrutura escolar.
type ArmazemEscolar struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// escolarDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type escolarDados struct {
	escolar.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d escolarDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemEscolar) Dados() escolar.Dados { return escolarDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemEscolar) EmTransacao(ctx context.Context, fn func(escolar.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(escolarDados{r, a.Auditoria}) })
}

// ArmazemUsuarios adapta o Banco à interface do serviço de usuários.
type ArmazemUsuarios struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// usuariosDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type usuariosDados struct {
	usuarios.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d usuariosDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemUsuarios) Dados() usuarios.Dados { return usuariosDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemUsuarios) EmTransacao(ctx context.Context, fn func(usuarios.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(usuariosDados{r, a.Auditoria}) })
}

// ArmazemAutenticacao adapta o Banco à interface do serviço de autenticação.
type ArmazemAutenticacao struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// autenticacaoDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type autenticacaoDados struct {
	autenticacao.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d autenticacaoDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemAutenticacao) Dados() autenticacao.Dados {
	return autenticacaoDados{a.Banco.Repos(), a.Auditoria}
}

// EmTransacao executa fn numa transação.
func (a ArmazemAutenticacao) EmTransacao(ctx context.Context, fn func(autenticacao.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(autenticacaoDados{r, a.Auditoria}) })
}

// ArmazemDiario adapta o Banco à interface do serviço do diário (M2).
type ArmazemDiario struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// diarioDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type diarioDados struct {
	diario.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d diarioDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemDiario) Dados() diario.Dados { return diarioDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemDiario) EmTransacao(ctx context.Context, fn func(diario.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(diarioDados{r, a.Auditoria}) })
}

// ArmazemAvaliacao adapta o Banco à interface do serviço de avaliação (M3).
type ArmazemAvaliacao struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// avaliacaoDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type avaliacaoDados struct {
	avaliacao.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d avaliacaoDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemAvaliacao) Dados() avaliacao.Dados {
	return avaliacaoDados{a.Banco.Repos(), a.Auditoria}
}

// EmTransacao executa fn numa transação.
func (a ArmazemAvaliacao) EmTransacao(ctx context.Context, fn func(avaliacao.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(avaliacaoDados{r, a.Auditoria}) })
}

// ArmazemAnexos adapta o Banco à interface do serviço de anexos (M4).
type ArmazemAnexos struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// anexosDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type anexosDados struct {
	anexos.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d anexosDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemAnexos) Dados() anexos.Dados { return anexosDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemAnexos) EmTransacao(ctx context.Context, fn func(anexos.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(anexosDados{r, a.Auditoria}) })
}

// ArmazemQuadro adapta o Banco à interface do serviço de quadro de médias (M5).
type ArmazemQuadro struct{ Banco *repositorio.Banco }

// Dados devolve os repositórios fora de transação.
func (a ArmazemQuadro) Dados() quadro.Dados { return a.Banco.Repos() }

// ArmazemBoletim adapta o Banco à interface do serviço de boletim (M5).
type ArmazemBoletim struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// boletimDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type boletimDados struct {
	boletim.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d boletimDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemBoletim) Dados() boletim.Dados { return boletimDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemBoletim) EmTransacao(ctx context.Context, fn func(boletim.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(boletimDados{r, a.Auditoria}) })
}

// ArmazemAnalise adapta o Banco à interface do serviço de análise (M5).
type ArmazemAnalise struct{ Banco *repositorio.Banco }

// Dados devolve os repositórios fora de transação.
func (a ArmazemAnalise) Dados() analise.Dados { return a.Banco.Repos() }

// ArmazemContraturno adapta o Banco à interface do serviço de contraturno (M3b).
type ArmazemContraturno struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// contraturnoDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type contraturnoDados struct {
	contraturno.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d contraturnoDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemContraturno) Dados() contraturno.Dados {
	return contraturnoDados{a.Banco.Repos(), a.Auditoria}
}

// EmTransacao executa fn numa transação.
func (a ArmazemContraturno) EmTransacao(ctx context.Context, fn func(contraturno.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(contraturnoDados{r, a.Auditoria}) })
}

// ArmazemPainel adapta o Banco à interface do serviço do painel de performance.
type ArmazemPainel struct{ Banco *repositorio.Banco }

// Dados devolve os repositórios fora de transação.
func (a ArmazemPainel) Dados() painel.Dados { return a.Banco.Repos() }

// ArmazemAuditoria adapta o Banco ao serviço de consulta e configuração da auditoria (M7b). O
// serviço grava as próprias alterações pelo motor, então aqui o repositório é entregue sem decorador.
type ArmazemAuditoria struct {
	Banco *repositorio.Banco
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemAuditoria) Dados() auditoria.Dados { return a.Banco.Repos() }

// EmTransacao executa fn numa transação.
func (a ArmazemAuditoria) EmTransacao(ctx context.Context, fn func(auditoria.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(r) })
}

// ArmazemPerfil adapta o Banco à interface do serviço do perfil de avaliação (M8).
type ArmazemPerfil struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// perfilDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type perfilDados struct {
	perfilavaliacao.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d perfilDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemPerfil) Dados() perfilavaliacao.Dados {
	return perfilDados{a.Banco.Repos(), a.Auditoria}
}

// EmTransacao executa fn numa transação.
func (a ArmazemPerfil) EmTransacao(ctx context.Context, fn func(perfilavaliacao.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(perfilDados{r, a.Auditoria}) })
}

// ArmazemAjusteNota adapta o Banco à interface do serviço do ajuste da nota final (M8).
type ArmazemAjusteNota struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// ajusteNotaDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type ajusteNotaDados struct {
	ajustenota.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d ajusteNotaDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemAjusteNota) Dados() ajustenota.Dados {
	return ajusteNotaDados{a.Banco.Repos(), a.Auditoria}
}

// EmTransacao executa fn numa transação.
func (a ArmazemAjusteNota) EmTransacao(ctx context.Context, fn func(ajustenota.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(ajusteNotaDados{r, a.Auditoria}) })
}

// ArmazemNotas adapta o Banco à interface do serviço da avaliação por notas (M9a).
type ArmazemNotas struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// notasDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type notasDados struct {
	notas.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d notasDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemNotas) Dados() notas.Dados { return notasDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemNotas) EmTransacao(ctx context.Context, fn func(notas.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(notasDados{r, a.Auditoria}) })
}

// ArmazemExames adapta o Banco à interface do serviço do exame final (M9b).
type ArmazemExames struct {
	Banco *repositorio.Banco
	// Auditoria é o motor de auditoria (ADR-0018). Nulo usa o motor padrão (testes e ferramentas).
	Auditoria Preparador
}

// exameDados decora RegistrarAuditoria com o motor (contrato M7b, seção 10).
type exameDados struct {
	exame.Dados
	p Preparador
}

// RegistrarAuditoria prepara o registro pelo motor e o insere pelo repositório.
func (d exameDados) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	return gravarAuditado(ctx, d.p, d.Dados, reg)
}

// Dados devolve os repositórios fora de transação.
func (a ArmazemExames) Dados() exame.Dados { return exameDados{a.Banco.Repos(), a.Auditoria} }

// EmTransacao executa fn numa transação.
func (a ArmazemExames) EmTransacao(ctx context.Context, fn func(exame.Dados) error) error {
	return a.Banco.EmTransacao(ctx, func(r *repositorio.Repos) error { return fn(exameDados{r, a.Auditoria}) })
}
