# 06 · Agentes e skills do módulo de RH

```
Antes do MP0, prepare a equipe do módulo:

1. Crie o agente `.claude/agents/especialista-pessoal.md`, modelo opus, com o
   mesmo espírito do `especialista-financeiro`: desenho da gestão de pessoal
   escolar (carga horária, hora-aula, hora-atividade, habilitação, substituição,
   férias no calendário escolar, apuração do mês) e a guarda da fronteira entre o
   pedagógico e o pessoal. Ele é acionado em todo código que toque carga, conflito,
   substituição, férias ou apuração, e é quem recusa qualquer deriva para folha de
   pagamento. Fontes: docs/projeto-rh/.

2. Crie a skill `.claude/skills/pessoal-regras-de-carga/SKILL.md`: referência
   executável da conversão hora-aula ↔ hora-relógio, do cálculo de hora-atividade,
   da verificação de conflito e do saldo de férias, com os casos CTP-01 a CTP-03 e
   CTP-16 como base, e a lista do que nunca pode ficar fixo no código.

3. Crie a skill `.claude/skills/checklist-dado-sensivel/SKILL.md`: o que o módulo
   nunca guarda (diagnóstico, CID, teor de certidão), o que guarda por situação, e
   como provar em revisão de PR que nenhuma camada aceita esses campos.

4. Atualize a tabela de agentes e a lista de skills do CLAUDE.md.

Use o formato dos agentes e das skills que já existem no repositório. Ao fim, rode
a skill `documentar`.
```
