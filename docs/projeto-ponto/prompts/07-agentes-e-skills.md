# 07 · Agentes e skills do módulo de Ponto

```
Antes do MT0, prepare a equipe:

1. Crie o agente `.claude/agents/especialista-jornada.md`, modelo opus, no espírito
   do `especialista-financeiro`: regras de jornada (turnos, tolerância, intervalo,
   hora a mais, noturno, banco de horas), tratamento, espelho e conformidade de
   registro de ponto. É quem recusa qualquer deriva para cálculo em dinheiro, quem
   guarda a imutabilidade da marcação (RNT-03) e quem impede a palavra
   "conformidade" fora do nível 2 (RNT-19). Fontes: docs/projeto-ponto/.

2. Crie a skill `.claude/skills/ponto-regras-de-jornada/SKILL.md`: referência
   executável do emparelhamento de turnos, tolerância, intervalo intrajornada,
   hora a mais, adicional noturno e saldo de banco de horas, com CTT-06 e CTT-07
   como base, e a lista do que nunca fica fixo no código.

3. Crie a skill `.claude/skills/cadeia-de-integridade/SKILL.md`: como o NSR é
   atribuído, como o hash é encadeado, como verificar um período, como testar
   quebra, e por que a coordenada fica fora do hash.

4. Atualize a tabela de agentes e a lista de skills do CLAUDE.md.

Ao fim, rode a skill `documentar`.
```
