# 07 · Telas e capturas do módulo de RH

```
Para as telas novas do marco <MPn>:

1. Siga docs/design/README.md e os tokens de docs/design/tokens.json. Nunca edite
   o CSS gerado; use `npm run tokens`.
2. A tela "Aulas sem professor (hoje)" precisa funcionar em celular: é usada no
   corredor, em pé, com pressa. Decisão em um toque por aula.
3. Cor nunca carrega sozinha o significado; alvo de toque de 44 × 44 px; estados de
   carregamento, vazio e erro em toda tela.
4. Nenhum dado real de funcionário: use F01…F12, e nenhum dado de aluno real.
5. Nenhuma tela do módulo mostra nota, média ou frequência de aluno identificado.
6. Acrescente as telas ao catálogo ferramentas/telas/telas.mjs e gere as capturas
   em docs/telas/<mpn>/:
   cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- <mpn>
7. Rode a skill `auditoria-a11y-ui` e corrija o que ela apontar.
8. Ao fim do marco, atualize as capturas de todos os módulos:
   npm run capturar -- --todos

O marco não está concluído sem as capturas atualizadas.
```
