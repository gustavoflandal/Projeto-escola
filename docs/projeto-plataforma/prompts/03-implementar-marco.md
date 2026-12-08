# 03 · Implementar o marco

```text
Implemente o marco <MARCO> conforme o contrato em docs/arquitetura/marcos/, tarefa a tarefa.
- Branch feat/<marco>-<assunto> a partir do main.
- Use as skills implementar-requisito, checklist-autorizacao, nova-migracao-sql, textos-e-idioma e, se tocar frequência ou resultado, regras-de-calculo e perfil-regional.
- Testes primeiro nas regras de visibilidade (quem vê o quê, 404 fora do alcance), nas transações em lote e nas regras RNP- do contrato.
- Toda leitura de dado sensível (saúde, ocorrência) gera registro de acesso; nenhuma notificação com nome de aluno.
- Rode make test-go com ALCANCE_BANCO_TESTE_URL e confira 0 ignorados; rode make test-web e make lint.
- Despache as revisões previstas no contrato (seguranca-lgpd, revisor-design-a11y, guardiao-calculo quando couber) e aplique os achados.
- Registre o progresso, decisões técnicas (🔧) e desvios do contrato na seção "Situação" do contrato.
```
