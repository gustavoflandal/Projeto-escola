# 0013 · Paginação de listas longas

- **Situação:** Aceita
- **Data:** 2026-10-26
- **Origem:** orientação do responsável pelo produto ("páginas com listas muito longas devem ser paginadas"), D-22

## Contexto

Algumas listas crescem sem limite com o uso da escola (usuários, turmas, e no futuro auditoria e catálogo de objetivos); outras têm tamanho limitado (alunos de uma turma, dias letivos de um bimestre), mas passam de uma tela no tablet. As grades de chamada e de avaliação, por sua vez, precisam mostrar a turma inteira de uma vez (especificação, "Interface › Grade de avaliação").

## Decisão

1. **Tamanho padrão: 25 itens por página**; o máximo aceito pelo servidor é 100.
2. **Paginação no servidor** para listas que crescem sem limite. A requisição usa `?pagina=1&tamanhoPagina=25` (página começa em 1), e a resposta tem o envelope abaixo. No M1: `GET /usuarios` (com `?busca=` por nome ou e-mail) e `GET /turmas`. Novas listas do mesmo tipo seguem o padrão.

   ```json
   { "itens": [ ... ], "total": 137, "pagina": 2, "tamanhoPagina": 25 }
   ```

3. **Paginação na tela** para listas limitadas que já chegam inteiras, quando passam de 25 itens: alunos da turma e dias letivos do bimestre. Os totais (como os dias por bimestre) continuam calculados sobre a lista inteira.
4. **Nunca paginar** as grades de chamada e de avaliação nem o quadro de médias. Elas usam rolagem virtual e cabeçalhos fixos (RNF-01).
5. **Componente único** de paginação na interface: "Página X de Y", com Anterior e Próxima e alvos de 44 px, dentro de uma região `nav` rotulada e com anúncio da página atual. A página corrente fica na URL (`?pagina=`), para o "voltar" do navegador funcionar.

## Consequências

- `GET /usuarios` e `GET /turmas` deixam de devolver uma lista simples e passam ao envelope. O seletor de contexto não é afetado, porque usa `GET /eu`.
- As consultas paginadas no servidor usam `LIMIT/OFFSET` com ordenação estável e `count(*)` na mesma consulta (o volume é pequeno, ADR-0001).
