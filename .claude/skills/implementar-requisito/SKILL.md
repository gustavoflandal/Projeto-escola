---
name: implementar-requisito
description: Fluxo completo para implementar um requisito (RF-xxx-nn) ou uma história (H-nnn) do Alcance, da leitura da especificação até a definição de pronto. Use sempre que for começar a codificar uma funcionalidade nova.
---

# Implementar um requisito

Siga as etapas em ordem. Não pule a 1 nem a 3.

## 1. Entender
1. Localize a história em `docs/produto/backlog-fase-1.md` e os requisitos que ela cita.
2. Leia o trecho da especificação de cada requisito (skill `consultar-especificacao`), inclusive as regras RN relacionadas e os casos CT.
3. Leia as ADRs aplicáveis (`docs/arquitetura/adr/`).
4. Confira `docs/produto/decisoes-pendentes.md`. Se um item 🔴 bloqueia a história, **pare e pergunte ao usuário**.
5. Confira a [definição de preparado](../../../docs/qualidade/definicao-de-pronto.md).

## 2. Desenhar (proporcional ao tamanho)
Para história com mais de uma camada, escreva um plano curto antes de codificar, ou peça ao agente `arquiteto`:
- tabelas e migrações (skill `nova-migracao-sql`);
- funções de serviço (assinatura, erros de domínio, transação, auditoria);
- consultas do repositório;
- rotas e formato JSON (siga `docs/arquitetura/api.md`);
- componentes de tela (skill `componente-grade` se for grade);
- lista de testes.

## 3. Testes primeiro
- Escreva os testes dos CTs da história e confirme que falham pelo motivo certo.
- Se tocar cálculo: carregue as skills `regras-de-calculo` e `perfil-regional`; a cobertura do pacote `calculo` precisa ser 100%, e o modelo Brasil não pode mudar nenhum valor esperado dos CTs.
- Se tocar escala, período, aprovação, modalidade, documento do aluno ou nome da série: skill `perfil-regional` (nada disso fica fixo no código).
- Se criar ou alterar texto visível (tela, erro, e-mail, boletim): skill `textos-e-idioma`; a chave entra nos dois dicionários no mesmo commit.
- Se criar ou alterar rota: carregue a skill `checklist-autorizacao` e escreva a matriz de papéis.

## 4. Implementar de baixo para cima
1. Migração → 2. Domínio → 3. Repositório → 4. Serviço (autorização + regra + transação + auditoria) → 5. Transporte → 6. Cliente da API no frontend → 7. Tela.

Regras que valem em toda etapa estão no `CLAUDE.md` (seção "Regras inegociáveis").

## 5. Verificar
Rode e leia a saída:
```
go test ./... -cover
go vet ./...
cd web && npm test && npx tsc --noEmit
```
(Use os alvos `make` quando existirem.) Não declare pronto com teste falhando ou sem ter rodado.

## 6. Revisar
- Skill `revisao-pr` sobre o diff.
- Mudança de cálculo → agente `guardiao-calculo`.
- Rota nova → agente `seguranca-lgpd`.
- Tela nova → agente `revisor-design-a11y`, com as capturas em `pt-BR` e em `es`.
- Regra que depende do país (escala, aprovação, exame) → agente `especialista-metodologia-regional`.
- Lote grande de textos ou termo escolar novo → agente `especialista-idioma`.

## 7. Fechar
- Atualize `docs/rastreabilidade.md` (situação ✅).
- Endpoint novo → `docs/arquitetura/api.md`. Decisão nova → ADR.
- Commit em Conventional Commits em português, com `Refs: RF-…, H-…` no rodapé.
