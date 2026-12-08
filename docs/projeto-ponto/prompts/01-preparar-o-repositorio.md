# 01 · Preparar o repositório para o módulo de Ponto

Use **depois** de o RH `MP1` estar entregue e a ADR-0029 aceita.

```
A ADR-0029 (o Ponto é módulo do Alcance) foi aceita. Integre a documentação ao
resto do repositório, sem escrever código:

1. Confira se o número 0029 está livre em docs/arquitetura/adr/ (os números 0022 a
   0025 não existem na pasta nem no índice, e o 0028 é do RH). Se estiver tomado,
   use o próximo livre e atualize as referências nas duas pastas.
2. Mova docs/projeto-ponto/03-arquitetura/adr-0029-ponto-modulo-do-alcance.md para
   docs/arquitetura/adr/, mude a situação para "Aceita" com a data e inclua no
   índice.
3. Acrescente a linha do módulo de Ponto em docs/README.md, com o aviso do prefixo
   `Ponto:`.
4. Registre em docs/produto/decisoes-pendentes.md um item D-nn com o pedido do
   módulo, apontando para docs/projeto-ponto/.
5. Atualize docs/produto/roadmap.md com as fases Ponto 1 a Ponto 5.
6. Atualize o CLAUDE.md: parágrafo do módulo e a regra inegociável —
   "a marcação de ponto é imutável; correção existe como ajuste rastreável; o
   módulo apura tempo, nunca dinheiro; e nenhuma tela, arquivo ou material usa os
   termos AFD, AEJ ou comprovante de registro de ponto fora do nível 2".
   Acrescente o agente `especialista-jornada`.
7. Atualize docs/arquitetura/visao-geral.md, modelo-de-dados.md, api.md e
   seguranca-e-lgpd.md com as seções do módulo, apontando para esta pasta.

Não altere nenhuma regra do núcleo pedagógico nem do RH. Ao fim, rode a skill
`documentar`.
```
