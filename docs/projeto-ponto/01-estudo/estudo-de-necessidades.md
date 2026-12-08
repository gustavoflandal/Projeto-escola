# Estudo de necessidades — controle de ponto numa escola

> Derivado de: pedido do responsável em 2026-12-05; [estudo de necessidades do RH](../../projeto-rh/01-estudo/estudo-de-necessidades.md); [conformidade](conformidade-portaria-671.md); [referência de mercado](referencia-de-mercado.md); [ADR-0015](../../arquitetura/adr/0015-aula-e-grade-horaria.md) e [ADR-0016](../../arquitetura/adr/0016-contraturno.md).

## 1. O problema

A escola controla jornada de três formas, geralmente ao mesmo tempo: um caderno na portaria, um relógio de ponto que ninguém consulta e a memória da secretária. O resultado é conhecido:

| Sintoma | Custo |
| --- | --- |
| A folha de ponto é assinada em bloco no fim do mês | O documento não prova nada: num processo, vale contra a escola |
| Atraso e saída antecipada não são medidos | A conversa vira impressão pessoal e conflito |
| Hora extra aparece como reclamação, não como dado | A escola paga o que não previu, ou não paga o que deve |
| O relógio de ponto gera um arquivo que ninguém trata | A escola tem o equipamento e não tem a informação |
| A jornada do professor não tem relação com a aula que ele deu | O único dado objetivo de trabalho docente — a aula dada — fica fora do controle de jornada |
| A escola não sabe se é obrigada a registrar ponto | Descobre na fiscalização |

O módulo de RH, documentado em [docs/projeto-rh](../../projeto-rh/README.md), já previa um subdomínio de ponto (`RFP-PON-*`). O pedido do responsável em 2026-12-05 o promoveu a módulo próprio, com aplicativo de registro. A [fronteira](../03-arquitetura/sincronismo-com-o-rh.md) resolve a sobreposição.

## 2. Por que ponto de escola não é ponto de empresa

Um sistema de ponto genérico pressupõe jornada fixa, um local de trabalho e uma unidade de medida: a hora. A escola rompe as três.

1. **A unidade de trabalho do professor é a aula.** Quem tem cinco aulas seguidas entra uma vez e sai uma vez; a jornada prevista dele não vem de uma escala digitada, vem da **grade horária** que o Alcance já tem. E a aula dada, registrada na chamada, é a evidência mais forte de que a jornada foi cumprida — mais forte que uma batida de ponto.
2. **Parte da jornada docente é, por contrato, fora de sala, e às vezes fora da escola.** Hora-atividade, planejamento e correção podem ser cumpridos em casa, dependendo da convenção coletiva e da escola. Exigir marcação para isso cria um registro falso; ignorar cria uma jornada incompleta. É a decisão mais delicada do módulo ([T-07](../04-projeto/decisoes-pendentes.md#t-07--hora-atividade-fora-da-escola)).
3. **Vários turnos no mesmo dia, com intervalo longo.** O professor dá aula das 7h às 11h30, vai embora e volta das 13h às 17h. Não é hora extra, não é intervalo intrajornada: são dois turnos. Um sistema que soma "primeira entrada até última saída" erra por horas.
4. **O calendário manda.** Recesso, dia não letivo, conselho de classe, reunião de pais no sábado, formação na semana pedagógica de janeiro. O previsto muda por evento escolar, não por turno de fábrica. O Alcance tem esse calendário.
5. **O quadro é heterogêneo na jornada.** Professor horista, coordenador mensalista, serviços gerais que entram às 6h, cozinha com intervalo no meio do almoço dos alunos, instrutor de contraturno que vem duas vezes por semana, estagiário com 6 horas, prestador terceirizado que só precisa de controle de acesso.
6. **O trabalho acontece fora da escola, legitimamente.** Passeio escolar, visita técnica, formação externa, acompanhamento de aluno em competição. Uma cerca virtual que bloqueia a marcação fora da escola transforma o professor em devedor justamente no dia em que ele trabalhou mais.
7. **A substituição é jornada não prevista.** O professor convocado às 7h10 para cobrir uma aula ganha jornada que nenhuma escala previa. O RH já registra essa substituição; o ponto precisa consumi-la.

## 3. As onze necessidades

### N1 · Registrar a marcação de forma confiável — `COL`
Três coletores, porque a escola tem três realidades: o **celular do funcionário** (professor, coordenação), o **tablet ou celular compartilhado na entrada** (serviços gerais, cozinha, portaria, quem não tem celular próprio ou não quer usá-lo) e a **importação** do relógio ou da catraca que a escola já tenha. A marcação, de qualquer origem, é imutável, numerada e com código de integridade.

### N2 · Saber o que era previsto — `ESC`, `DOC`
Escala semanal para quem tem horário fixo; e, para o docente, a **jornada prevista derivada da grade de aulas e da hora-atividade**, sem ninguém digitar nada. Previsto é o que torna o realizado interpretável.

### N3 · Tratar a jornada — `TRA`
Transformar marcação em informação: horas trabalhadas, atraso, saída antecipada, intervalo cumprido ou não, hora extra, adicional noturno, falta, turnos do mesmo dia. Com tolerância, arredondamento e regras vindas de configuração.

### N4 · Ajustar e abonar com rastro — `AJU`
A marcação nunca é alterada. O que existe é **ajuste**: um registro novo, que aponta para a marcação original, com motivo, autor e aprovação. Esquecimento de batida, atestado, abono, evento escolar — tudo entra como ajuste, e o espelho mostra o original e o tratado.

### N5 · Compensar horas — `BAN`
Banco de horas com saldo, prazo de compensação e extrato, quando a escola tiver acordo que o permita. O módulo registra e compensa; **nunca** calcula quanto o saldo vale em dinheiro.

### N6 · Dar o espelho ao funcionário — `ESP`
Espelho mensal, no aplicativo e em PDF, com previsto, realizado, tratamentos e saldo. O funcionário confere, concorda ou contesta — e a contestação fica registrada. É o que transforma o ponto de instrumento de controle em instrumento de acordo.

### N7 · Resolver a jornada do professor — `DOC`
Jornada prevista pela grade; aula dada como evidência; hora-atividade conforme a decisão da escola; turnos separados; substituição consumida do RH; atividade externa autorizada (passeio, formação) com regra própria de local.

### N8 · Aproveitar o relógio que a escola já tem — `IMP`
Importar o arquivo do relógio REP-C ou da catraca, conciliar com o previsto e tratar. A escola não troca equipamento; ganha cérebro. É o caminho de menor risco e maior valor imediato ([conformidade, nível 1](conformidade-portaria-671.md#nível-1--ponto-gerencial-e-programa-de-tratamento-padrão-de-entrada)).

### N9 · Produzir o que a fiscalização pede — `FIS`
No nível 1, exportações internas honestamente rotuladas. No nível 2, AFD, AEJ, comprovante por marcação e espelho conforme a Portaria, assinados. A diferença entre os dois é decisão do responsável, não detalhe técnico.

### N10 · Entregar as variáveis ao RH — fronteira
Fechado o mês, o ponto entrega ao RH as variáveis tratadas, e o RH as leva à apuração e à exportação para a folha. **O ponto não fala com a folha**: fala com o RH ([fronteira](../03-arquitetura/sincronismo-com-o-rh.md)).

### N11 · Mostrar o que está acontecendo — `IND`
Quem está na escola agora, quem faltou hoje, aderência à escala, atrasos recorrentes, horas extras acumuladas, aulas sem o professor previsto, saldo de banco de horas, marcações pendentes de tratamento.

## 4. Personas

| Persona | O que precisa | Dor de hoje |
| --- | --- | --- |
| **Secretária / RH** | Fechar o mês sem perseguir ninguém; espelho pronto; ajustes com rastro | Monta a folha de ponto à mão e junta assinaturas no fim do mês |
| **Direção** | Saber o custo da hora extra antes de pagá-la; prova em caso de processo | Descobre o passivo depois |
| **Coordenação** | Saber quem chegou, para resolver a aula das 7h | Olha pela janela e liga para o professor |
| **Professor** | Não perder tempo com burocracia; ver a própria jornada; não ser cobrado por hora-atividade feita em casa | Assina folha em branco e confia |
| **Serviços gerais, cozinha, portaria** | Registrar sem celular próprio e sem fila | Caderno na portaria |
| **Instrutor de contraturno** | Registrar os encontros que de fato deu | Fora de qualquer controle |
| **Contabilidade** | Variáveis fechadas e conferidas, no prazo | Planilha diferente a cada mês |
| **Auditor-fiscal do trabalho** | Arquivos no leiaute, prontamente | — |

## 5. Jornadas de uso

### J1 · "Cheguei" (7h02, portão)
O professor abre o aplicativo → o aplicativo mostra o turno previsto de hoje, vindo da grade → ele toca em **Registrar entrada** → o aplicativo captura hora do servidor, localização e identificação do aparelho → sem rede, grava na fila e mostra "guardado, será enviado" → o servidor atribui NSR, grava a marcação imutável com o hash e devolve o comprovante → a coordenação vê, no painel, que a aula das 7h está coberta.

### J2 · "Não tenho celular" (6h30, entrada de serviço)
A funcionária chega → o tablet fixo na parede, em modo totem, está na tela de registro → ela informa o código ou usa o reconhecimento facial, se a escola habilitou e ela consentiu → o tablet mostra o nome, a hora e o NSR por alguns segundos e volta à tela neutra, sem deixar o nome na tela → o comprovante vai para o espelho dela.

### J3 · "Esqueci de bater na saída" (dia seguinte)
O funcionário abre o espelho → vê o dia com pendência → solicita ajuste, informando a hora e o motivo → a chefia ou o RH aprova ou recusa → o espelho passa a mostrar a marcação original, o ajuste, quem aprovou e quando. **A marcação original continua lá.**

### J4 · "A professora foi no passeio" (dia de atividade externa)
A coordenação registra a atividade externa com os funcionários envolvidos → naquele dia, a cerca virtual não se aplica a eles, e o previsto é o do evento → a marcação sai no local do passeio, registrada como atividade externa autorizada.

### J5 · "Substituição às 7h10"
O RH registra a ausência e a substituição ([fronteira](../03-arquitetura/sincronismo-com-o-rh.md)) → o ponto cria a jornada esperada do substituto naquele horário → a marcação dele cai nessa expectativa, e a hora extra, se houver, aparece com o motivo "substituição", não como anomalia.

### J6 · "Fechamento do mês" (dia 25)
O RH fecha o ponto → o sistema lista pendências: dias sem par de marcações, ajustes sem aprovação, espelhos não vistos → resolvidas, o mês é fechado e **imutável** → as variáveis vão para a apuração do RH → o espelho fica disponível ao funcionário.

### J7 · "Veio fiscalização"
Nível 1: a escola apresenta o AFD do relógio REP-C dela, e o módulo entrega o tratamento, o espelho e o histórico de ajustes. Nível 2: o módulo gera AFD e AEJ assinados no leiaute, e o comprovante de qualquer marcação.

## 6. O que fica fora do escopo

| Fora | Por quê |
| --- | --- |
| **Cálculo de folha** (valor da hora extra, do adicional, do DSR em dinheiro) | É do RH não calcular, e do módulo de ponto menos ainda. Ver [fronteira RH × folha](../../projeto-rh/01-estudo/fronteira-rh-financeiro-folha.md) |
| **Fabricar ou vender relógio de ponto** | Não é o negócio |
| **Biometria digital (dedo)** | Exige leitor dedicado; a câmera já resolve o caso de uso compartilhado, e com menos dado sensível guardado |
| **Rastreamento contínuo de localização** | Localização **só no instante da marcação** ([segurança e LGPD](../03-arquitetura/seguranca-e-lgpd.md)). Acompanhar o funcionário durante o dia é vigilância, e o módulo não o faz, nem a pedido |
| **Controle de acesso e catraca** | O módulo **lê** o arquivo da catraca; não comanda fechadura nem portão |
| **Ponto de aluno** | Frequência de aluno é a chamada do Alcance, outro domínio inteiro |
| **Escala otimizada automaticamente** | A atribuição de aulas do RH já cobre o que a escola precisa |
| **Conformidade fora do Brasil** | Só quando houver cliente ([T-12](../04-projeto/decisoes-pendentes.md#t-12--países)) |

## 7. O que o módulo tem que ninguém tem

| Vantagem | Por que só o Alcance consegue |
| --- | --- |
| Jornada docente prevista **pela grade de aulas** | Exige conhecer turma, disciplina, grade e calendário escolar |
| Aula dada como **evidência de jornada** | Exige a chamada |
| Substituição virando jornada esperada | Exige o RH e o registro pedagógico no mesmo sistema |
| Hora-atividade tratada como categoria própria | Exige entender a jornada docente |
| Previsto que muda com o calendário escolar | Exige o calendário |
| Um só fornecedor para pedagógico, pessoal, ponto, comunicação e financeiro | É a decisão de plataforma única de 2026-11-24 |
