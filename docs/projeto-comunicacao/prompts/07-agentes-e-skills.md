# Prompt 07 — Agentes e skills

```text
Acrescente à pasta .claude/ deste repositório o que o Alcance Comunica precisa.
Não altere o papel dos agentes existentes além do indicado.

Agentes novos (seção 5 de docs/projeto-comunicacao/04-projeto/plano-de-projeto.md):
- guardiao-familia (model: opus): dono das RNC-01, 03, 05, 10, 12 e 16 (inclusive a
  liberação pela coordenação e a janela de uso), do alcance
  responsável × aluno em servico/autorizacao, do pacote comunica/destinatarios e do
  isolamento das rotas (RFC-ACE-11). Parecer obrigatório em todo código que decide o
  que a família vê. Só leitura e parecer; não edita.
- especialista-notificacoes (model: sonnet): push, service worker, fila de notificações,
  janela de uso (RNC-05), conteúdo seguro (RNC-06), empacotamento do aplicativo.

Ajustes nos existentes: uma linha em seguranca-lgpd, dev-backend-go, dev-frontend-react
e qa-testes apontando para a especificação e para a segurança do Comunica.

Skills:
- checklist-autorizacao: amplie com o vínculo da família (responsável × aluno, fim de
  vínculo, 404) e com o teste do roteador;
- regras-de-destinatarios (nova): RNC-03, RNC-08 e a contagem do painel, com exemplos
  usando A01… e R01…;
- notificacao-segura (nova): o que pode e o que não pode sair em push, e-mail, SSE e log.

Atualize as tabelas de agentes e skills do CLAUDE.md, mantendo o critério do modelo,
e liste os arquivos criados.
```
