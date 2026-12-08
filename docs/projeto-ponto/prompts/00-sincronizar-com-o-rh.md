# 00 · Sincronizar a documentação do RH com o módulo de Ponto

Use **antes de qualquer outra coisa**. Enquanto não rodar, as duas pastas se sobrepõem.

```
Leia docs/projeto-ponto/03-arquitetura/sincronismo-com-o-rh.md, em especial a
seção 5 ("O que muda na documentação do RH").

Aplique essa migração na pasta docs/projeto-rh/, sem escrever código:

1. Remova da especificação do RH os requisitos RFP-PON-01 a 07, 09 e 10 e o
   RFP-AUT-02, e substitua a seção 4.3 por um parágrafo curto que aponta para
   docs/projeto-ponto/, dizendo que jornada e ponto são do módulo de Ponto.
2. Mantenha no RH o RFP-PON-08 (aula não dada ligada à ausência), renumerado no
   subdomínio SUB, porque é substituição e não jornada.
3. Remova a sigla PON da tabela de subdomínios do RH.
4. No modelo de dados do RH, remova as tabelas escala, apontamento e banco_horas e
   a migração pessoal_ponto, com uma nota de que nascem no módulo de Ponto, com
   imutabilidade e cadeia de integridade.
5. No plano do RH: remova o marco MP2, religue MP3 ao MP1, religue MP6 ao MP3 e ao
   fechamento do ponto (regra S4 da fronteira), ajuste a tabela de esforço e o
   marco mínimo defensável.
6. Nas decisões do RH: marque P-05 e P-11 como revertidas ⚪, apontando para
   Ponto:T-07 e Ponto:T-09.
7. Acrescente ao README do RH uma linha na seção de integração pendente, apontando
   para o módulo de Ponto e para a fronteira.
8. Confira, com grep, que nenhum documento do RH ainda promete escala, apontamento,
   espelho de ponto ou banco de horas.

Não altere nada em docs/projeto-ponto/. Ao fim, rode a skill `documentar` e liste o
que mudou, arquivo por arquivo.
```
