# Decisões — funcionalidades complementares

Perguntas que a especificação desta pasta deixa abertas. Cada uma traz um exemplo, as opções e a recomendação da equipe. **Nenhum valor provisório vira código antes da resposta.** As decisões de portfólio (D-167 a D-173) ficam no [estágio, seção 7](../../produto/estagio-esforco-e-roadmap-plataforma.md#7-entradas-para-decisoes-pendentesmd-d-165-a-d-174) e, depois da conciliação, em `docs/produto/decisoes-pendentes.md`.

| Situação | Significado |
| --- | --- |
| 🟡 Aberta | Precisa de resposta antes do marco indicado |
| 🟢 Decidida | Resolvida; mantida como histórico |
| 🔧 Técnica | Resolvida pela equipe e só comunicada |

## Resumo

| ID | Tema | Marco | Situação |
| --- | --- | --- | --- |
| PU-01 | Categorias e gravidades de ocorrência | M14 | 🟡 |
| PU-02 | Quem registra e quem lê ocorrências | M14 | 🟡 |
| PU-03 | Documentos de identificação do aluno por país | M15 | 🟡 |
| PU-04 | Estudos feitos em outra escola no histórico | M21 | 🟡 |
| PU-05 | O que a verificação pública de documento mostra | M21 | 🟡 |
| PU-06 | O que a família pode corrigir no cadastro | MC10 | 🟡 |
| PU-07 | Validade do aceite da rematrícula e do contrato | M17 | 🟡 |
| PU-08 | Visitas e lista de espera na captação | M16 | 🟡 |
| PU-09 | Rotina infantil passa pela liberação da coordenação? | MC11 | 🟡 |
| PU-10 | Educação infantil sem nota | M19 | 🟡 |
| PU-11 | Quem vê a ficha de saúde | M18 | 🟡 |
| PU-12 | Limite de vídeo | MC12 | 🟡 |
| PU-13 | Quem abre horários de atendimento | MC13 | 🟡 |
| PU-14 | Cardápio por turno ou por turma | MC12 | 🟡 |
| PU-15 | Conversa entre colegas na comunicação interna | M20 | 🟡 |
| PU-16 | Tela e perfil de portaria | MC13 | 🟡 |
| PU-17 | Primeiras exportações para o governo | M22 | 🟡 |
| PU-18 | Link de compra na lista de materiais | MC14 | 🟡 |
| PU-19 | Perfil novo de secretaria | M15 | 🟡 |

---

### PU-01 · Categorias e gravidades de ocorrência 🟡
**Exemplo:** A03 empurrou um colega no recreio; A08 ajudou um colega com dificuldade. As duas viram ocorrência?
- **A:** categorias fixas do sistema.
- **B:** categorias configuráveis, com um padrão: Comportamento, Pedagógica, Saúde e bem-estar, **Elogio**; gravidades Leve, Média, Grave.

**Recomendação: B**, com "Elogio" incluído, para a ficha não ser só de problemas.

### PU-02 · Quem registra e quem lê ocorrências 🟡
**Exemplo:** a professora de Inglês registra uma ocorrência de A03. A professora regente do 4ºB vê? E a de Educação Física?
- **A:** quem registrou e a coordenação.
- **B:** todos os professores com vínculo com o aluno, além da coordenação.
- **C:** como B, mas as de gravidade "Grave" só para a coordenação e o autor.

**Recomendação: C.** O instrutor do contraturno registra e lê as do contraturno.

### PU-03 · Documentos de identificação por país 🟡
**Exemplo:** uma escola de Encarnación cadastra o aluno com a cédula paraguaia; uma de Curitiba, com CPF.
- **A:** só um campo de texto livre.
- **B:** tipos de documento por país, com validação do dígito verificador quando o documento tiver (CPF no Brasil; DNI e cédula conforme a regra de cada país), opcionais, mas exigidos para emitir documento oficial.

**Recomendação: B.**

### PU-04 · Estudos em outra escola no histórico 🟡
**Exemplo:** A12 chega ao 6º ano vindo de outra escola, com o histórico em papel do 1º ao 5º.
- **A:** o histórico do Alcance mostra só os anos cursados na escola.
- **B:** a secretaria digita os anos anteriores (série, escola, resultado e notas), com a fonte anexada; o histórico mostra tudo, indicando o que veio de fora.

**Recomendação: B.** O histórico escolar oficial precisa da vida escolar inteira.

### PU-05 · Verificação pública de documento 🟡
**Exemplo:** uma empresa recebe uma declaração de matrícula e quer confirmar se é verdadeira.
- **A:** sem verificação pública.
- **B:** página com o código impresso que mostra tipo, data, situação (válido ou substituído) e iniciais do aluno.
- **C:** como B, com o nome completo.

**Recomendação: B.** Prova a autenticidade sem expor dado de menor.

### PU-06 · O que a família pode corrigir 🟡
**Exemplo:** R04 mudou de endereço e de telefone, e quer corrigir também o nome do filho, que estava errado.
- **A:** só contatos.
- **B:** contatos, endereço, autorizados a buscar e contatos de emergência; nome e nascimento só com documento anexado e aprovação.

**Recomendação: B.**

### PU-07 · Validade do aceite 🟡
**Exemplo:** R05 confirma pelo celular a rematrícula de A05 e aceita o contrato. Isso vale como assinatura?
- **A:** aceite eletrônico próprio, com conta autenticada, código enviado por e-mail no momento do aceite, data, aparelho, versão e hash do texto, e PDF com essa trilha.
- **B:** integração com uma plataforma de assinatura eletrônica externa.
- **C:** só certificado digital.

**Recomendação: A** para a intenção de rematrícula e o regulamento; para o **contrato**, A com **parecer jurídico** antes de vender, e B como opção paga depois. No Paraguai e na Argentina, pesquisar a regra antes de vender lá.

### PU-08 · Visitas e lista de espera 🟡
**Exemplo:** o 1º ano da manhã está cheio; mais três famílias querem vaga.
- **A:** só a lista de interessados.
- **B:** vagas por série e turno, lista de espera por ordem de chegada e agendamento de visita.

**Recomendação: B.**

### PU-09 · Rotina infantil e liberação 🟡
**Exemplo:** a professora do berçário lança "dormiu 1h, comeu bem" para 12 bebês às 16h. A coordenação precisa liberar cada uma antes de a família ver?
- **A:** tudo passa pela liberação (`RNC-16`).
- **B:** itens estruturados vão direto; a observação em texto livre passa pela liberação.
- **C:** nada passa pela liberação.

**Recomendação: B**, configurável. Os itens estruturados não têm texto do professor; a observação tem.

### PU-10 · Educação infantil sem nota 🟡
**Exemplo:** o Pré II não tem nota. Como fica o "boletim"?
- **A:** turma infantil sem perfil de nota; relatório descritivo por período, usando o informe descritivo do M9c; frequência mínima pelo perfil (60% na pré-escola no Brasil).
- **B:** usar a avaliação por objetivos (A/NA/NAV) também na infantil.

**Recomendação: A**, com B como opção da escola. A BNCC da infantil trabalha por campos de experiência, sem nota.

### PU-11 · Quem vê a ficha de saúde 🟡
**Exemplo:** A07 é alérgico a amendoim. Quem precisa saber?
- **A:** só secretaria e coordenação.
- **B:** secretaria e coordenação veem tudo; regente, professores e instrutores com vínculo veem só **alergias e restrições ativas**; medicamentos só quem a escola designar.
- **C:** todos os professores veem tudo.

**Recomendação: B.** É o mínimo para cuidar do aluno.

### PU-12 · Limite de vídeo 🟡
**Exemplo:** a apresentação de fim de ano tem 8 minutos em alta resolução (cerca de 400 MB).
- **A:** 100 MB por arquivo e cota por escola configurável.
- **B:** sem vídeo; só link para onde a escola hospedar.

**Recomendação: A**, com link aceito para vídeos maiores.

### PU-13 · Quem abre horários de atendimento 🟡
- **A:** só a coordenação.
- **B:** cada professor, a coordenação e a secretaria publicam os seus; a coordenação pode desligar a opção para professores.

**Recomendação: B.**

### PU-14 · Cardápio 🟡
- **A:** um cardápio por escola.
- **B:** por escola e turno.
- **C:** por turma (berçário diferente do fundamental).

**Recomendação: B**, com C como opção quando houver infantil.

### PU-15 · Conversa entre colegas 🟡
- **A:** só avisos da coordenação e da secretaria, com ciência.
- **B:** avisos e conversas individuais e em grupo entre a equipe.

**Recomendação: B**, com a mesma retenção do Comunica.

### PU-16 · Portaria 🟡
**Exemplo:** às 17h15, cinco responsáveis avisam que estão chegando. Quem vê a fila?
- **A:** a própria sala de aula, no tablet da professora.
- **B:** um perfil **portaria** com uma tela própria (fila, fotos, entrega) e a sala recebe o aviso.

**Recomendação: B.**

### PU-17 · Exportações para o governo 🟡
- **A:** começar pelos arquivos do Brasil (dados de matrícula e de rendimento para o Censo Escolar) e deixar Paraguai e Argentina para quando houver escola.
- **B:** só CSV genérico.

**Recomendação: A**, confirmando o formato vigente na época do marco.

### PU-18 · Link de compra na lista de materiais 🟡
- **A:** só checklist.
- **B:** checklist com link para loja parceira (exige parceria e cuidado com publicidade para menores).

**Recomendação: A** agora.

### PU-19 · Perfil de secretaria 🟡
**Exemplo:** a secretária precisa cadastrar alunos, emitir declarações e cuidar da matrícula, mas não deve lançar nota.
- **A:** usar o perfil de administração.
- **B:** criar o perfil **secretaria**, com o alcance da [matriz](../02-especificacao/especificacao-funcionalidades-complementares.md#22-matriz-resumo).

**Recomendação: B.** Administração é técnica; secretaria é operação.
