# 04 · Contrato de um marco do Ponto

```
Acione o agente `arquiteto` e escreva o contrato do marco <MTn> em
docs/arquitetura/marcos/<mtn>-<assunto>.md, antes de qualquer código.

Fontes, em ordem de autoridade: ADRs aceitas e decisões 🟢; a fronteira com o RH;
a especificação do módulo e a do APK; a arquitetura; o plano de projeto.

O contrato precisa ter:
1. Escopo: quais RFT-/RNT- entram, e quais explicitamente não entram.
2. Modelo de dados: a migração completa, com os gatilhos de somente inserção e de
   imutabilidade da competência fechada, restrições, índices, e um `down` que
   recusa apagar marcação, ajuste ou competência fechada.
3. Permissões: para cada rota, o papel mínimo, o alcance por lotação e o escopo do
   coletor.
4. API: rotas, corpos, erros, e quais avisos são 201-com-aviso em vez de 422
   (fora da cerca e deriva **nunca** recusam).
5. Telas: lista, com carregamento, vazio e erro; no coletor, o estado "guardado,
   não enviado".
6. Cálculos: onde cada um vive, com a garantia de um lugar só.
7. Casos de teste: os CTT- do marco, mais os que faltarem.
8. Auditoria: entradas novas no catálogo tela/ação e o que vai ao mínimo obrigatório.
9. Idioma: chaves novas em pt-BR e es, coletor incluído.
10. Conformidade: confirme que nada no marco usa os termos AFD, AEJ ou comprovante
    de registro de ponto, se o nível for 1.
11. Dúvida de produto: registre como T-nn, não decida.

Não escreva código nesta sessão.
```
