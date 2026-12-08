# Prompt 02 — Revisar a ADR-0026

A ADR-0026 foi aceita no desenho em 2026-11-22. Antes do contrato do MC0, ela passa pela revisão dos dois agentes de maior custo de erro.

```text
Use o agente arquiteto e, em contexto separado, o seguranca-lgpd.

Revisem docs/arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md contra as
ADRs 0004, 0008, 0010 e 0018, a regra inegociável 12 e
docs/projeto-comunicacao/03-arquitetura/ (arquitetura e segurança).

Respondam, com evidência no código atual:
1. A conta da família fora de `usuario` é viável sem tocar nos testes de autorização
   existentes? Onde o código supõe que toda sessão é de `usuario`?
2. Como escrever o teste que percorre o roteador chi e garante que nenhuma rota fora
   de /api/v1/familia aceita a sessão da família?
3. O que precisa mudar em aluno_responsavel para registrar o fim de vínculo?
4. O motor de auditoria aceita um autor que não é `usuario`? O que muda no catálogo
   e na cadeia de integridade?
5. O proxy consegue publicar só a área da família? Que cabeçalhos e CSP mudam?
6. Quais pendências de produção do Alcance viram pré-requisito para ligar o módulo?

Entreguem um parecer em docs/qualidade/revisoes/AAAA-MM-DD-adr-0026.md e proponham
as emendas à ADR. Dúvida de produto vira C-nn, em linguagem de negócio. Não implementem.
```
