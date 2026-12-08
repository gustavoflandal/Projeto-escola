# Prompt 04 — Implementar marco

Pré-requisito: contrato do marco aprovado e sem pergunta aberta.

```text
Implemente o marco <MCn> do Alcance Comunica conforme docs/arquitetura/marcos/<mcn-nome>.md.

1. Escreva o plano tarefa a tarefa em docs/engenharia/planos/AAAA-MM-DD-<mcn-nome>.md
   e me mostre antes de começar.
2. Para cada tarefa, use a skill implementar-requisito: testes primeiro, depois
   migração (dba-postgres), serviço e repositório (dev-backend-go), telas
   (dev-frontend-react). Um commit por tarefa, em Conventional Commits, em português.
3. Regras que não se negociam:
   - rota da família só sob /api/v1/familia, classificada no teste do roteador;
   - todo acesso a dado de aluno passa por servico/autorizacao; teste com usuário sem
     vínculo esperando 404 em toda rota nova;
   - migração só aditiva; a suíte do Alcance passa com o módulo desligado e ligado;
   - nada publicado é reescrito (RNC-02);
   - o que o professor envia não chega à família, por nenhum caminho, antes da liberação
     da coordenação (RNC-16); a janela de uso é conferida no serviço (RNC-05);
   - push, assunto de e-mail e log sem nome de aluno e sem texto (RNC-06);
   - nenhum valor de regra no código: tudo pelo catálogo de configuração (RNC-17), com
     teste nos extremos de cada opção;
   - criação com chave de idempotência; lote transacional (RNC-11);
   - textos só pelo dicionário, em pt-BR e es.
4. Ao fim: lint, testes com o banco real, capturas das telas, rastreabilidade,
   api.md e modelo-de-dados.md atualizados, e a seção "Situação" no contrato.

Se o contrato não responder a algo, pare e registre a pergunta C-nn. Não invente regra.
```
