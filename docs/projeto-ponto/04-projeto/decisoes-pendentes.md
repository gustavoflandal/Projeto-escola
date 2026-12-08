# Decisões — Módulo de Ponto

Perguntas que a especificação não responde e que afetam a implementação. **Não implemente uma suposição sobre um item aberto sem registrá-la aqui.** Ao decidir: preencha "Decisão" com data e origem, mude para 🟢 e, se for arquitetural, registre em ADR.

| Situação | Significado |
| --- | --- |
| 🔴 Bloqueante | Impede um marco de começar |
| 🟡 Aberta | Precisa de resposta antes do marco indicado |
| 🟢 Decidida | Resolvida; mantida como histórico |
| 🔧 Técnica | Resolvida pela equipe e apenas comunicada |

## Resumo

| ID | Tema | Situação | Antes de |
| --- | --- | --- | --- |
| T-01 | Nível de conformidade | 🔴 | MT0 |
| T-02 | Ordem entre o RH e o Ponto | 🔴 | MT0 |
| T-03 | A escola é obrigada a registrar ponto? | 🔴 | MT0 |
| T-04 | De quem é o certificado digital | 🟡 | MT8 |
| T-05 | Tecnologia do APK coletor | 🔴 | MT3 |
| T-06 | Canais de registro | 🟡 | MT3 |
| T-07 | Hora-atividade fora da escola | 🔴 | MT1 |
| T-08 | Biometria facial | 🔴 | MT4 |
| T-09 | Banco de horas | 🟡 | MT6 |
| T-10 | Uso de celular pessoal e exposição à internet | 🔴 | MT3 |
| T-11 | Importação do equipamento atual | 🟡 | MT7 |
| T-12 | Países | 🟡 | MT0 |
| T-13 | Valores padrão do perfil de jornada | 🟡 | MT0 |
| T-14 | Quem aprova ajuste, e com que alçada | 🟡 | MT2 |
| T-15 | Assinatura do espelho pelo funcionário | 🟡 | MT2 |
| T-16 | Prestadores terceirizados no ponto | 🟡 | MT0 |
| T-17 | Cadeia de integridade por escola ou por aparelho | 🔧 | MT0 |
| T-18 | Nome do pacote e do menu | 🔧 | MT0 |

---

### T-01 · Nível de conformidade
**Pergunta.** O módulo deve, algum dia, ser um registrador eletrônico de ponto conforme a Portaria 671 (nível 2), ou fica como controle interno de jornada e programa de tratamento (nível 1)?

**Por que importa.** O nível 2 exige registro do programa no INPI, certificado digital ICP-Brasil, leiautes oficiais de AFD e AEJ, e **faz de você fornecedor de REP-P** perante cada escola, com atestado técnico e termo de responsabilidade em seu nome. É responsabilidade pessoal, não só esforço de desenvolvimento. Ver [conformidade](../01-estudo/conformidade-portaria-671.md).

**Opções.** (A) Só nível 1, sempre. (B) Nível 1 agora, nível 2 como marco `MT8` quando houver escola pagando e advogado. (C) Nível 2 desde o início.

**Recomendação.** (B). O nível 1 já resolve a escola que tem relógio (importando o AFD dele) e a escola pequena não obrigada. O desenho guarda NSR e hash desde o `MT0`, então o nível 2 é acréscimo, não reescrita. (C) atrasaria tudo e colocaria risco antes de receita.

**Decisão.** —

---

### T-02 · Ordem entre o RH e o Ponto
**Pergunta.** Depois da Fase 1 do Alcance, em que ordem entram financeiro, Comunica, RH e Ponto?

**Por que importa.** Há um desenvolvedor e cinco módulos documentados. Somando RH e Ponto, é cerca de um ano de trabalho.

**Opções.** (A) Financeiro → RH → Ponto → Comunica. (B) Financeiro → Comunica → RH → Ponto. (C) RH + Ponto antes do financeiro.

**Recomendação.** (A), com um corte: do RH, só `MP0` e `MP1`; do Ponto, só `MT0` a `MT2`. Esse conjunto entrega quadro, atribuição sem conflito e ponto com espelho — e é o que a direção sente no primeiro mês. O resto espera a próxima escola.

**Decisão.** —

---

### T-03 · A escola é obrigada a registrar ponto?
**Pergunta.** Quantos funcionários tem a escola-piloto no estabelecimento? Ela já é obrigada a manter registro de jornada?

**Exemplo.** Com 18 funcionários, a obrigatoriedade pode não se aplicar (CLT art. 74, § 2º, **confirmar**) e o nível 1 basta. Com 35, a escola é obrigada, e aí a pergunta é se ela tem relógio.

**Por que importa.** Define se o módulo pode ficar no nível 1 na escola-piloto, ou se o `MT7` (importar o AFD do relógio) passa a ser requisito de entrada.

**Decisão.** —

---

### T-04 · De quem é o certificado digital
**Pergunta.** No nível 2, a assinatura do AFD e dos comprovantes usa o certificado **da escola** (e-CNPJ) ou **do fornecedor**?

**Por que importa.** Muda quem compra, quem renova, onde a chave fica e quem responde. Se for da escola, cada instância precisa do certificado instalado e da chave acessível ao servidor — o que é um problema de segurança por si.

**Recomendação.** A decidir com advogado. Em qualquer caso, a chave nunca fica no repositório, e o procedimento de guarda é documentado.

**Decisão.** —

---

### T-05 · Tecnologia do APK coletor
**Pergunta.** O aplicativo de ponto segue a mesma receita do Alcance Comunica (casca web, sem código Android), ou é uma casca nativa com código Android?

**Por que importa.** A casca web **não** detecta localização simulada, **não** fixa a tela no modo totem e tem armazenamento que o sistema pode limpar — os três pontos que um coletor de ponto precisa. A casca nativa resolve, ao custo de um projeto Android para manter.

**Recomendação.** Duas etapas: `MT3` com coletor web instalável e casca web, que já substitui o papel; `MT4` com casca nativa, quando o totem e as defesas contra fraude entrarem. **Com protótipo em aparelho real antes de fechar** ([seção 7 do APK](../02-especificacao/especificacao-apk-coletor.md#7-validação-obrigatória-antes-de-fechar-a-tecnologia)). Se o protótipo falhar na fila offline ou na fixação de tela, a casca nativa passa a ser a etapa 1.

**Pergunta dentro da pergunta.** O funcionário vai ter **dois** aplicativos da escola (Comunica e Ponto), ou o Comunica é só das famílias? O desenho assume que o Comunica é das famílias e o Ponto é dos funcionários.

**Decisão.** —

---

### T-06 · Canais de registro
**Pergunta.** Quais canais a escola quer: aplicativo, totem, navegador, importação do relógio? Algum outro?

**Contexto.** A referência da VR oferece registro por mensageiro (WhatsApp). A equipe **recusa**: tira a hora e a integridade do controle do sistema, e depende de plataforma de terceiro. Se o responsável quiser, precisa ser decidido aqui, com a consequência registrada.

**Recomendação.** Aplicativo, totem, navegador e importação. Sem mensageiro.

**Decisão.** —

---

### T-07 · Hora-atividade fora da escola
**Pergunta.** O professor cumpre parte da jornada fora da escola (planejamento, correção)? Se cumpre, como a escola quer tratar isso no ponto?

**Exemplo.** A professora F01 tem 20 aulas e 10 horas de hora-atividade por semana. Das 10, 4 são na escola, em reunião, e 6 ela faz em casa. O ponto deve esperar marcação pelas 6?

**Opções.** (A) Hora-atividade só na escola, com marcação. (B) Na escola, sem marcação (previsto, sem expectativa de batida). (C) Fora da escola, sem marcação: a jornada é considerada cumprida pelo contrato. (D) Configurável por escola, com padrão (C).

**Por que importa.** Exigir marcação de hora-atividade feita em casa cria registro falso ou devedor permanente. Ignorar cria jornada incompleta no espelho. É a decisão que define se o professor confia no módulo.

**Recomendação.** (D), com padrão (C), e a aula dada como evidência da parte em sala. **Pergunta ligada:** o professor marca ponto, ou a aula dada basta? Era a `RH:P-05`, agora aqui.

**Decisão.** —

---

### T-08 · Biometria facial
**Pergunta.** A escola quer reconhecimento facial no totem?

**Por que importa.** Biometria é dado pessoal **sensível**. Resolve o registro de um por outro no aparelho compartilhado, e cria uma obrigação de proteção séria. O desenho mantém o modelo no aparelho, nunca no servidor, e sempre com método alternativo.

**Opções.** (A) Não. (B) Sim, opcional por funcionário, com consentimento e alternativa. (C) Sim, obrigatória.

**Recomendação.** (B), desligada por padrão, e **só ligada depois de parecer** sobre a base legal. (C) está descartada: ninguém pode ficar sem registrar por recusar biometria.

**Decisão.** —

---

### T-09 · Banco de horas
**Pergunta.** A escola usa banco de horas? Qual o prazo de compensação, e qual acordo o autoriza (individual escrito ou convenção coletiva)?

**Recomendação.** Implementar registro, saldo, extrato e compensação, com o prazo no perfil, exigindo o documento do acordo anexado na configuração. **Nunca** calcular o valor do saldo. Era a `RH:P-11`.

**Decisão.** —

---

### T-10 · Uso de celular pessoal e exposição à internet
**Pergunta.** A escola pode pedir que o funcionário use o **próprio celular** para registrar ponto? E o Alcance vai ficar acessível pela internet, ou só na rede da escola?

**Por que importa.** Duas coisas juntas: (1) exigir aparelho pessoal para trabalhar é assunto trabalhista, e a convenção coletiva pode tratar disso (**confirmar**); (2) se o Alcance só roda na rede interna (D-13 do Alcance), o modo pessoal só funciona dentro da escola — o que é aceitável para registrar entrada no portão, mas impede consultar espelho de casa.

**Recomendação.** Totem **sempre disponível**, para que ninguém dependa do aparelho pessoal. Modo pessoal como comodidade, nunca obrigação. Exposição à internet decidida pela escola, como no Comunica, com as pendências da ADR-0010 como pré-requisito.

**Decisão.** —

---

### T-11 · Importação do equipamento atual
**Pergunta.** A escola tem relógio de ponto ou catraca? Qual modelo, e qual arquivo ele gera?

**Por que importa.** Define o leiaute do `MT7`, e pode antecipar esse marco: se a escola já tem relógio homologado, importar o arquivo dele é o caminho de maior valor e menor risco.

**Decisão.** —

---

### T-12 · Países
**Pergunta.** O ponto precisa atender Paraguai e Argentina, como o Alcance e o RH?

**Recomendação.** Interface nos dois idiomas desde o `MT0`; regras de jornada por perfil; **conformidade formal só no Brasil** até haver cliente. Registro de jornada em outro país exige estudo próprio, no formato dos [questionários regionais](../../produto/questionario-regras-paraguai.md).

**Decisão.** —

---

### T-13 · Valores padrão do perfil de jornada
**Pergunta.** Confirmar, para a escola-piloto: tolerância por marcação e por dia, intervalo que separa dois turnos, intervalo intrajornada mínimo, faixa do adicional noturno, limite de horas a mais por dia, limite de deriva do relógio do aparelho, raio da cerca virtual.

**Valores provisórios da equipe (modelo Brasil).** Tolerância de 5 min por marcação e 10 min por dia (CLT art. 58, § 1º, **confirmar**); 60 min para separar dois turnos; intervalo intrajornada conforme CLT art. 71 (**confirmar**); noturno das 22h às 5h (**confirmar**); limite de 2 h a mais por dia; deriva máxima de 10 min; cerca de 150 m.

**Decisão.** — Ver [questionário](questionario-escola-ponto.md).

---

### T-14 · Quem aprova ajuste, e com que alçada
**Pergunta.** Quem aprova um pedido de ajuste: a chefia imediata, o RH, ou a direção? A partir de quantos minutos ou dias a aprovação sobe para a direção?

**Recomendação.** Chefia e RH aprovam até o limite configurado; acima dele, só `pessoal_gestor`. Ajuste de dia inteiro sempre sobe.

**Decisão.** —

---

### T-15 · Assinatura do espelho pelo funcionário
**Pergunta.** O espelho de ponto precisa ser assinado pelo funcionário? Em papel, ou vale a confirmação no aplicativo?

**Por que importa.** A confirmação registrada no sistema é mais rastreável que uma assinatura em papel, mas o valor probatório de cada forma é questão jurídica (**confirmar**).

**Recomendação.** Registrar visualização e manifestação (concordo ou contesto) no sistema, e permitir imprimir o PDF para assinatura em papel onde a escola quiser as duas coisas.

**Decisão.** —

---

### T-16 · Prestadores terceirizados no ponto
**Pergunta.** A limpeza e a segurança terceirizadas devem registrar presença no sistema?

**Recomendação.** Apenas presença, sem tratamento de jornada, sem espelho e sem variável para a folha — coerente com a `RH:P-15`. Serve para controle de acesso e para a escola saber quem estava no prédio.

**Decisão.** —

---

### T-17 · Cadeia de integridade por escola ou por aparelho 🔧
**Decisão da equipe (a confirmar no contrato do `MT0`).** Uma cadeia por instância (escola), com NSR sequencial único, porque é o que corresponde ao conceito de registrador e simplifica a verificação e o futuro AFD. O custo é serializar a gravação por escola, com transação curta. Se a medição de `RNFT-01` mostrar contenção com 60 marcações em 60 s, a alternativa é uma cadeia por aparelho com NSR composto — decisão do `arquiteto`, registrada em ADR.

---

### T-18 · Nome do pacote e do menu 🔧
**Decisão da equipe.** No código, o pacote é `ponto`. No menu, "Ponto" em `pt-BR` e "Fichaje" em `es` (a confirmar com o `especialista-idioma`). O aplicativo chama-se **Alcance Ponto**, como o Comunica chama-se Alcance Comunica — nome de referência do APK, não produto novo.
