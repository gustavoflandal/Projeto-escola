# 04 · Implementar um marco do RH

```
Implemente o marco <MPn> do módulo de RH, conforme o contrato em
docs/arquitetura/marcos/<mpn>-<assunto>.md. Use a skill `implementar-requisito`.

Regras que valem em cada passo:
- Testes primeiro nas rotinas de carga, conflito, hora-atividade, saldo de férias e
  apuração. Meta: 100% nelas, 80% na camada de serviço do módulo.
- Camadas: transporte → serviço → repositório → domínio. O pacote é `pessoal`.
- Nenhum pacote pedagógico importa `pessoal`. Escreva o teste de arquitetura que
  prova isso (CTP-24) antes de criar o segundo pacote do módulo.
- Toda rota nova entra no teste do roteador que exige classificação por papel, e no
  catálogo tela/ação da auditoria.
- 404, nunca 403, para recurso fora do alcance do usuário.
- Nenhum valor de regra trabalhista no código: tudo vem do perfil de pessoal.
- Nenhum campo de diagnóstico, CID ou descrição clínica, em nenhuma camada.
- Nenhum cálculo de salário, encargo ou imposto. Se parecer necessário, pare e me
  avise: é violação da ADR-0028.
- Dinheiro, se houver, em centavos inteiros (bigint).
- Consultas parametrizadas; gravação em lote transacional.
- Todo texto visível pelo dicionário, com a chave em pt-BR e es.
- Commits em Conventional Commits, em português, citando o identificador:
  `feat(pessoal): recusa atribuição com conflito de horário (RH:RFP-ATR-03)`.

Ao fim: atualize docs/rastreabilidade.md, gere as capturas de tela do marco, e rode
a skill `documentar`. Não declare o marco pronto sem a definição de pronto da
seção 8 de docs/projeto-rh/04-projeto/plano-de-projeto.md inteira cumprida.
```
