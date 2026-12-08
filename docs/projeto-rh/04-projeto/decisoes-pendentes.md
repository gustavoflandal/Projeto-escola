# Decisões — Módulo de RH

Perguntas que a especificação não responde e que afetam a implementação. **Não implemente uma suposição sobre um item aberto sem registrá-la aqui.** Ao decidir: preencha "Decisão" com data e origem, mude a situação para 🟢 e, se for arquitetural, registre em ADR.

| Situação | Significado |
| --- | --- |
| 🔴 Bloqueante | Impede um marco de começar |
| 🟡 Aberta | Precisa de resposta antes do marco indicado |
| 🟢 Decidida | Resolvida; mantida como histórico |
| 🔧 Técnica | Resolvida pela equipe (agente `arquiteto`) e apenas comunicada |

As perguntas estão em linguagem de negócio, com exemplo concreto, como manda o `CLAUDE.md`.

## Resumo

| ID | Tema | Situação | Antes de |
| --- | --- | --- | --- |
| P-01 | Natureza do módulo | 🔴 | MP0 |
| P-02 | Ordem no portfólio | 🔴 | MP0 |
| P-03 | Países na primeira entrega | 🔴 | MP0 |
| P-04 | Quem administra o módulo na escola | 🟡 | MP0 |
| P-05 | Apontamento de ponto do docente | 🔴 | MP2 |
| P-06 | Valor de remuneração no cadastro | 🔴 | MP0 |
| P-07 | Integração com o sistema de folha | 🟡 | MP6 |
| P-08 | Dado pedagógico na avaliação do professor | 🟡 | MP7 |
| P-09 | Guarda de certidão de antecedentes | 🔴 | MP4 |
| P-10 | Registro disciplinar do funcionário | 🟡 | MP4 |
| P-11 | Banco de horas | 🟡 | MP6 |
| P-12 | Valores padrão do perfil de pessoal | 🟡 | MP0 |
| P-13 | Atividade dirigida conta como aula dada | 🟡 | MP3 |
| P-14 | Quem decide a substituição | 🟡 | MP3 |
| P-15 | Terceirizados e prestadores | 🟡 | MP0 |
| P-16 | Escola-piloto do módulo | 🟡 | MP0 |
| P-17 | Nome do pacote e do menu | 🔧 | MP0 |
| P-18 | Materialização da grade do docente | 🔧 | MP1 |

---

### P-01 · Natureza do módulo
**Pergunta.** O RH é parte do Alcance, numa contratação só, como ficou decidido para o financeiro e para o Comunica — ou é produto separado, vendido à parte?

**Por que importa.** Decide repositório, banco, implantação e preço. Refazer depois custa meses.

**Recomendação da equipe.** Parte do Alcance ([ADR-0028](../03-arquitetura/adr-0028-rh-modulo-do-alcance.md)), porque o valor do módulo vem de cruzar ausência de professor com a aula que só o Alcance conhece. Coerente com a decisão de 2026-11-24 (plataforma única).

**Decisão.** —

---

### P-02 · Ordem no portfólio
**Pergunta.** O RH entra depois da Fase 1 do Alcance e **antes** ou **depois** do módulo financeiro e do Alcance Comunica?

**Por que importa.** Há um desenvolvedor. A ordem define o que a escola-piloto recebe em 2027.

**Opções.** (A) Financeiro → Comunica → RH. (B) Financeiro → RH → Comunica. (C) RH logo depois da Fase 1.

**Recomendação.** (B). O RH tem comprador interno (direção e coordenação, que já usam o sistema) e não exige expor o Alcance à internet, diferente do Comunica. O financeiro continua primeiro, porque é o que a escola paga para resolver.

**Decisão.** —

---

### P-03 · Países na primeira entrega
**Pergunta.** A primeira entrega do RH atende só o Brasil, com Paraguai e Argentina depois, ou os três de uma vez?

**Por que importa.** A regra trabalhista varia muito mais entre países do que a regra de avaliação. Jornada, férias, documentos e tipos de vínculo mudam inteiros.

**Recomendação.** Só o Brasil, com tudo configurável e nada fixo no código (`RNP-23`), e os outros países como modelos de perfil no MP11, depois de um questionário por país. A interface fica nos dois idiomas desde o MP0.

**Decisão.** —

---

### P-04 · Quem administra o módulo na escola
**Pergunta.** Numa escola pequena, quem recebe o papel `pessoal_gestor`: a direção, a mantenedora, ou a mesma pessoa que já é administrador do Alcance?

**Exemplo.** Na escola-piloto, a diretora é também a administradora do sistema. Ela deve ver remuneração e desempenho?

**Recomendação.** O papel é concedido explicitamente, nunca herdado do perfil `administrador`. Administrador do Alcance ≠ gestor de pessoal: são dados diferentes.

**Decisão.** —

---

### P-05 · Apontamento de ponto do docente
**Pergunta.** O professor registra ponto, ou a presença dele é deduzida das aulas que ele deu?

**Exemplo.** O professor tem 4 aulas na terça. Se as 4 aulas foram dadas, a terça está cumprida — ou ele precisa marcar entrada e saída?

**Por que importa.** Muda o MP2 inteiro, e muda o que a escola precisa comprar (relógio de ponto) ou não.

**Opções.** (A) Jornada do docente derivada das aulas, sem ponto. (B) Ponto para todos. (C) Configurável por cargo ou vínculo.

**Recomendação.** (C), com o padrão (A) para docente e (B) para administrativo. É o que a escola faz na prática.

**Decisão.** —

---

### P-06 · Valor de remuneração no cadastro
**Pergunta.** O sistema guarda o salário ou o valor da hora-aula do funcionário?

**Por que importa.** É o dado mais sensível do módulo, e o módulo **não calcula folha**. Guardá-lo serve para a direção planejar custo; não guardá-lo reduz o risco a quase zero.

**Opções.** (A) Não guardar. (B) Guardar, visível apenas a `pessoal_gestor`, desligado por padrão. (C) Guardar apenas uma faixa, sem valor exato.

**Recomendação.** (B), desligado por padrão, em centavos inteiros, com toda leitura auditada na cadeia `acesso`. A escola liga se quiser.

**Decisão.** —

---

### P-07 · Integração com o sistema de folha
**Pergunta.** A exportação é arquivo (CSV e `.xlsx`) com leiaute configurável, ou vale buscar integração direta com algum sistema de folha?

**Recomendação.** Arquivo na primeira entrega. Integração só quando houver uma escola-piloto cuja contabilidade ofereça API documentada, e aí com ADR própria.

**Decisão.** —

---

### P-08 · Dado pedagógico na avaliação do professor
**Pergunta.** A observação de aula pode mostrar, ao lado, indicadores agregados da turma do professor (média, frequência, cobertura de objetivos)?

**Por que importa.** É a decisão mais delicada do módulo. Professor avaliado pela nota do aluno passa a lançar nota com um segundo objetivo, e a integridade do registro pedagógico — o ativo do Alcance — se degrada.

**Posição firme da equipe.** Nenhum cálculo, índice, pontuação ou ranking de professor a partir de dado de aluno, em nenhuma hipótese (`RNP-14`). A pergunta ao responsável é apenas se o **agregado da turma** pode aparecer como contexto para a conversa, com aviso em tela e sem entrar em conta nenhuma.

**Opções.** (A) Não mostrar nada. (B) Mostrar agregado como contexto, se a direção habilitar, com aviso. (C) Mostrar sempre.

**Recomendação.** (B), desligado por padrão. (C) está descartada.

**Decisão.** —

---

### P-09 · Guarda de certidão de antecedentes
**Pergunta.** A escola precisa guardar o **arquivo** da certidão de antecedentes criminais, ou basta registrar que foi apresentada e até quando vale?

**Exemplo.** A mantenedora exige a certidão na contratação. Guardar o arquivo no sistema significa guardar dado sensível de adulto por anos.

**Recomendação.** Guardar só situação e validade (`RNP-12`). Se a mantenedora exigir o arquivo, isso é configuração explícita por tipo de documento, com acesso restrito, retenção curta e leitura auditada.

**Decisão.** —

---

### P-10 · Registro disciplinar do funcionário
**Pergunta.** O sistema guarda advertência, suspensão e ocorrência disciplinar de funcionário?

**Por que importa.** É dado de alto impacto, com regra própria de acesso, retenção e eventual uso em processo trabalhista. Hoje está **fora do escopo**.

**Recomendação.** Manter fora da primeira entrega. Se entrar, exige ADR própria, acesso restrito a `pessoal_gestor`, retenção definida e nenhuma exibição em lista.

**Decisão.** —

---

### P-11 · Banco de horas
**Pergunta.** A escola usa banco de horas? Se usa, qual o período de compensação e o que acontece com o saldo não compensado?

**Por que importa.** Depende de acordo individual ou de convenção coletiva **(confirmar)**, e muda o cálculo da apuração.

**Recomendação.** Implementar o registro e o extrato (`RFP-PON-07`), com a regra de compensação vinda do perfil de pessoal, e **nunca** calcular o que o saldo vale em dinheiro.

**Decisão.** —

---

### P-12 · Valores padrão do perfil de pessoal
**Pergunta.** Confirmar, para a escola-piloto: minutos da hora-aula, mínimo de hora-atividade, jornada máxima semanal, dias de férias, antecedência dos alertas.

**Valores provisórios da equipe (modelo Brasil).** Hora-aula de 50 min; hora-atividade mínima de um terço (Lei 11.738/2008, **confirmar**); jornada máxima de 44 h semanais (**confirmar** contra a convenção coletiva); férias de 30 dias; alerta de documento com 60 dias; alerta de férias com 90 dias.

**Decisão.** — Ver [questionário](questionario-escola-pessoal.md).

---

### P-13 · Atividade dirigida conta como aula dada
**Pergunta.** Quando ninguém da disciplina pode cobrir e a turma fica com uma atividade dirigida aplicada por outro funcionário, essa aula conta como dada?

**Por que importa.** Muda o indicador de aula não dada e a conversa com a família. Não muda a frequência do aluno, que vem da chamada.

**Recomendação.** Configurável, com padrão **sim** (conta como dada, com conteúdo não avançado), porque houve aula e houve registro. O indicador separa as três situações de qualquer jeito.

**Decisão.** —

---

### P-14 · Quem decide a substituição
**Pergunta.** Quem escolhe o substituto: a coordenação, a secretaria, ou quem estiver na escola às 7h?

**Recomendação.** Coordenação e operador, ambos. A tela é usada no corredor, e travar numa pessoa só faz a escola voltar para o WhatsApp.

**Decisão.** —

---

### P-15 · Terceirizados e prestadores
**Pergunta.** Limpeza e segurança terceirizadas entram no sistema?

**Recomendação.** Entram como **prestador**, com tipo de vínculo próprio, apenas para controle de acesso, documento e presença na escola. Nunca como empregado, nunca na apuração para a folha.

**Decisão.** —

---

### P-16 · Escola-piloto do módulo
**Pergunta.** Qual escola valida o módulo, e quantos funcionários ela tem?

**Por que importa.** Define o volume dos testes, a lista de cargos e documentos e a conversa com a contabilidade.

**Decisão.** —

---

### P-17 · Nome do pacote e do menu 🔧
**Decisão da equipe.** No código, o pacote é `pessoal` (código em português, como `financeiro` e `comunica`). No menu, "Pessoal" em `pt-BR` e "Personal" em `es`; "RH" fica apenas como nome informal nas conversas e no nome desta pasta, pedida pelo responsável. Comunicado, sem necessidade de resposta.

---

### P-18 · Materialização da grade do docente 🔧
**Decisão da equipe (a confirmar no contrato do MP0).** A verificação de conflito é feita em memória, sobre a grade do ano carregada uma vez; o banco guarda uma materialização mínima por docente, dia e horário, só para a restrição de unicidade. A escolha entre tabela materializada e visão fica para o agente `arquiteto` no contrato do MP1, com a medição de `RNFP-02` como critério.
