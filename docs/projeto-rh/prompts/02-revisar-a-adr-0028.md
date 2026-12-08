# 02 · Revisar a ADR-0028 antes de qualquer código

```
Acione o agente `arquiteto` e, em seguida, o `seguranca-lgpd`.

Objeto: docs/projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md, com
docs/projeto-rh/03-arquitetura/arquitetura.md, modelo-de-dados.md, api.md e
seguranca-e-lgpd.md como apoio.

Quero, de cada agente, uma revisão escrita que responda:

1. A separação `funcionario` × `usuario` sustenta o módulo sem tocar em
   turma_disciplina.professor_id? Encontre algum caso em que ela quebra.
2. A publicação da atribuição é a única escrita do módulo em tabela pedagógica?
   Há caminho em que a substituição acabe escrevendo chamada ou conteúdo?
3. `permissao_aula` (acesso do substituto a uma aula) abre brecha na autorização
   por vínculo? Proponha o teste que prova que não.
4. O terceiro eixo de autorização (papel × lotação × funcionário-alvo) tem como
   falhar aberto em alguma rota? Como garantir que falhe fechado?
5. Os itens "em aberto" da ADR estão completos? O que falta decidir antes do MP0?
6. A minimização de dado sensível (RNP-11, RNP-12, RNP-20) é suficiente? Onde está
   o furo mais provável na prática?

Registre o resultado em docs/qualidade/revisoes/<AAAA-MM-DD>-rh-adr-0028.md, com
cada achado numerado e a resolução proposta. Não escreva código.
```
