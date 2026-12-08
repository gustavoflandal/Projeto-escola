# 05 · Implementar um marco do Ponto

```
Implemente o marco <MTn> conforme o contrato em
docs/arquitetura/marcos/<mtn>-<assunto>.md. Use a skill `implementar-requisito`.

Regras que valem em cada passo:
- **A marcação é imutável.** Escreva primeiro o gatilho do banco e o teste que
  prova que UPDATE e DELETE falham (CTT-01), antes de qualquer tela.
- NSR sem lacuna e hash encadeado: teste com 500 marcações e com remoção forçada
  (CTT-02, CTT-03).
- Idempotência por identificador do aparelho (CTT-05).
- Hora oficial do servidor; a do aparelho é dado.
- **Nenhuma coluna monetária** em nenhuma tabela. Escreva o teste que varre o
  esquema procurando por valor, salario, preco, centavos.
- Fora da cerca e deriva de relógio **aceitam** a marcação e sinalizam; nunca 422.
- Ajuste é registro novo; não existe rota que altere marcação.
- Camadas: transporte → serviço → repositório → domínio. O pacote é `ponto`.
- `ponto` depende de `pessoal` pela interface declarada; `pessoal` não depende de
  `ponto`; nenhum pacote pedagógico importa `ponto` (CTT-27).
- Escopo do coletor fechado: a sessão do coletor e a credencial do totem só
  alcançam /api/v1/coletor/… (CTT-39, CTT-43).
- Nenhum valor de regra de jornada no código: tudo no perfil de jornada.
- No nível 1, nenhuma ocorrência de AFD, AEJ ou "comprovante de registro de ponto"
  em tela, arquivo ou texto (CTT-24).
- Consultas parametrizadas; gravação em lote transacional.
- Todo texto visível pelo dicionário, com a chave em pt-BR e es.
- Commits citando o identificador:
  `feat(ponto): grava marcação com NSR e cadeia de hash (Ponto:RFT-COL-02)`.

Ao fim: atualize docs/rastreabilidade.md, gere as capturas do marco e rode a skill
`documentar`. Não declare pronto sem a definição de pronto da seção 8 do plano.
```
