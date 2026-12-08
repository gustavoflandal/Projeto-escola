# 03 · Contrato de um marco do RH

```
Acione o agente `arquiteto` e escreva o contrato do marco <MPn> em
docs/arquitetura/marcos/<mpn>-<assunto>.md, antes de qualquer código.

Fontes, nesta ordem de autoridade: as ADRs aceitas e as decisões 🟢 de
docs/projeto-rh/04-projeto/decisoes-pendentes.md; depois
docs/projeto-rh/02-especificacao/especificacao-modulo-rh.md; depois os documentos
de docs/projeto-rh/03-arquitetura/ e o plano em 04-projeto/plano-de-projeto.md.

O contrato precisa ter:
1. Escopo: quais RFP-/RNP- entram, e quais explicitamente não entram.
2. Modelo de dados: a migração completa, com nomes em português, restrições,
   índices e um `down` reversível que recusa apagar dado com histórico.
3. Permissões: para cada rota nova, o papel mínimo e se é limitada por lotação.
4. API: rotas, corpos, erros e os códigos de aviso (que são 200 com avisos, não 422).
5. Telas: lista, com os estados de carregamento, vazio e erro.
6. Cálculos: onde cada um vive, com a garantia de um lugar só.
7. Casos de teste: os CTP- do marco, mais os que faltarem, numerados em sequência.
8. Auditoria: as entradas novas no catálogo tela/ação, e o que vai para o mínimo
   obrigatório da RNP-19.
9. Idioma: as chaves de dicionário novas, em pt-BR e es.
10. Dúvida de produto que aparecer: registre como P-nn, não decida.

Não escreva código nesta sessão. Ao fim, rode a skill `documentar`.
```
