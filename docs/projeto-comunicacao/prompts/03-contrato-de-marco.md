# Prompt 03 — Contrato de marco

```text
Use o agente arquiteto. Escreva o contrato do marco <MCn — nome> do Alcance Comunica em
docs/arquitetura/marcos/<mcn-nome>.md, no formato dos contratos existentes (m8, m9).
Não escreva código.

Leia, em docs/projeto-comunicacao/: a especificação (requisitos e regras do marco),
a arquitetura, o modelo de dados, a API e as histórias HC- do marco no plano.

O contrato tem, nesta ordem:
1. Escopo: requisitos RFC- e regras RNC- cobertos, e o que fica fora.
2. Regras em detalhe, cada uma com um exemplo numérico ou nominal (A01, R01).
3. Modelo de dados e migração (só aditiva): tabelas, restrições, índices, o que o down
   faz, e o que muda em tabela existente do Alcance, se algo mudar.
4. Permissões: tabela ação × perfil, com 404 e 403 explícitos, e a porta de cada rota
   (/api/v1/familia ou /api/v1/comunica).
5. API: rota, entrada, saída, erros.
6. Telas: estados (vazio, carregando, erro, sem rede) em 360 px e em computador.
6b. Opções de configuração do marco (RNC-17): chave, tipo, faixa, padrão, ajuste por turma.
7. Notificações geradas, com o texto exato do push (sem dado pessoal).
8. Auditoria: ações que entram no catálogo.
9. Casos de teste: os CTC- do marco e os novos, numerados CTC-<MCn>-nn.
10. Perguntas ao responsável, em linguagem de negócio, com opções e recomendação.

Depois peça o parecer do guardiao-familia e do seguranca-lgpd e incorpore-o numa
seção "Revisões". Pare e me mostre as perguntas antes de qualquer implementação.
```
