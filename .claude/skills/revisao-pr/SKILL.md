---
name: revisao-pr
description: Checklist de revisão de código específico do Alcance (camadas, cálculo único, autorização por vínculo, auditoria, desativação lógica, SQL parametrizado, LGPD, design e acessibilidade, testes e rastreabilidade). Use ao revisar um diff, um PR ou o próprio trabalho antes de declarar uma tarefa pronta.
---

# Revisão de PR — Alcance

Revise o diff (`git diff main...HEAD` ou o PR) contra os itens abaixo. Relate **só problemas confirmados no código**, com arquivo:linha, cenário concreto de falha e correção sugerida. Ordene por gravidade.

## 1. Correção de regra (crítico)
- [ ] Nenhum cálculo de nota, média, frequência ou resultado fora de `internal/servico/calculo` (busque divisões e `* 10` em handlers, SQL, templates e componentes)
- [ ] `NAV` fora do denominador; nota nula vira "—", nunca 0
- [ ] Arredondamento de 1 casa, meia para cima, sem `float64` decidindo
- [ ] Objetivo inativo excluído das contagens
- [ ] Se tocou cálculo: CTs afetados atualizados e `guardiao-calculo` acionado
- [ ] Nada do perfil fixo no código (skill `perfil-regional`, tabela "Nunca fixo"): `* 10`, `6.0`, `75`, quatro bimestres, "bimestre" em texto, `if pais ==`
- [ ] Modelo Brasil: CT-01 a CT-15 sem nenhum valor esperado alterado
- [ ] Alteração de item estrutural do perfil depois de avaliação lançada → 422; fechamento grava a versão do perfil

## 2. Autorização e segurança (crítico)
- [ ] Toda rota nova confere o vínculo no **serviço**; recurso por id resolve a turma primeiro
- [ ] 404 sem vínculo, 403 sem permissão; teste de matriz de papéis presente
- [ ] SQL parametrizado; nada de `fmt.Sprintf` com SQL
- [ ] Escritas com CSRF; perfil lido da sessão
- [ ] Anexos servidos só pelo endpoint autenticado

## 3. Integridade
- [ ] Sem `DELETE` físico de aluno, turma, objetivo ou disciplina; "excluir" = desativar
- [ ] Auditoria na mesma transação para chamada, avaliação e objetivo
- [ ] Lote transacional (tudo ou nada); `PUT` idempotente
- [ ] Restrições da RN-10 no banco

## 4. Camadas
- [ ] Transporte sem regra; serviço sem `net/http` e sem SQL; domínio sem infraestrutura
- [ ] Erros de domínio mapeados para HTTP só no transporte, com o envelope padrão

## 5. Frontend
- [ ] Só tokens de design; estados com letra; alvo de 44 px; foco visível
- [ ] Sem recalcular nota no cliente
- [ ] Funciona em tablet (< 1024 px) e nos dois temas
- [ ] Nenhum texto solto em JSX; chaves nos dois dicionários; frases com espaço nomeado, sem concatenação (skill `textos-e-idioma`)
- [ ] Números, datas e notas pelos auxiliares de formato com o local do perfil (nada de "79.8%")
- [ ] Letra dos estados vinda do dicionário; código no banco inalterado
- [ ] Código de erro novo da API traduzido nos dois idiomas

## 6. LGPD e dados
- [ ] Nenhum dado real de aluno em código, teste, fixture, log ou mensagem de commit
- [ ] Logs sem nome de aluno; exportação com marca de confidencialidade e auditoria
- [ ] Nenhum `.xlsx`, `.env` ou `carga*.json` no diff

## 7. Testes e documentação
- [ ] Testes nomeados por CT; cobertura de `calculo` em 100%; serviço ≥ 80%
- [ ] Testes rodados (peça ou rode `go test ./...`, `npm test`) e a saída conferida
- [ ] `docs/rastreabilidade.md`, `docs/arquitetura/api.md` e ADRs atualizados quando aplicável
- [ ] Código, nomes e documentação em português do Brasil; interface pelo dicionário (`pt-BR` e `es`); commit em Conventional Commits com `Refs:`
- [ ] Tela alterada com capturas em `pt-BR` e em `es`

## Saída
Tabela: Gravidade · Arquivo:linha · Problema · Cenário de falha · Correção. Se nada for encontrado, liste o que foi verificado.
