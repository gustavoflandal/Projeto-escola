# Prompt 05 — Revisão de segurança e LGPD

```text
Use o agente seguranca-lgpd, em contexto novo, sem ler o plano de implementação.

Revise o marco <MCn> do Alcance Comunica contra
docs/projeto-comunicacao/03-arquitetura/seguranca-e-lgpd.md (ameaças S0 a S14
e o checklist) e contra o contrato do marco.

Para cada rota nova ou alterada, verifique no código e nos testes:
- a rota está na porta certa e nenhuma rota da família chama serviço pedagógico;
- o serviço chama o pacote autorizacao antes de ler dado de aluno;
- existe teste de usuário sem vínculo (404) e de vínculo desativado;
- a listagem filtra no SQL;
- o que vai para push, e-mail, log e SSE;
- CSRF, idempotência, limites e auditoria.

Tente quebrar: use a sessão da família em rotas da equipe, troque identificadores,
reutilize convite, envie arquivo disfarçado, peça anexo de outra conversa.

Entregue docs/qualidade/revisoes/AAAA-MM-DD-seguranca-<mcn>.md: achado, gravidade,
evidência (arquivo e linha), correção sugerida. Não corrija nesta sessão.
```
