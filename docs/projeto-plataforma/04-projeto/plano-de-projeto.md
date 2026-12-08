# Plano de projeto — funcionalidades complementares

> Derivado de: [especificação](../02-especificacao/especificacao-funcionalidades-complementares.md), [arquitetura](../03-arquitetura/arquitetura-e-dados.md), [estágio e roadmap](../../produto/estagio-esforco-e-roadmap-plataforma.md), [plano do Comunica](../../projeto-comunicacao/04-projeto/plano-de-projeto.md).

## 1. Condições para começar

| # | Condição | Situação |
| --- | --- | --- |
| 1 | Árvore de trabalho no `main` atualizado; decisões D-165 a D-174 aplicadas (prompt [00](../prompts/00-conciliar-com-o-main.md)) | ⏳ |
| 2 | Onda 0 fechada: revisões do M12 e do M13, PR do M11 | ⏳ |
| 3 | D-166 🟢; D-168 respondida (ordem do portfólio) | 🟢 / ⏳ |
| 4 | Comunica MC0 e MC1 entregues, para os marcos `MC10` em diante | ⏳ |
| 5 | Respostas `PU-` do marco (cada marco lista as suas) | ⏳ |

A homologação do M6 corre em paralelo e não bloqueia nada daqui.

## 2. Marcos

| Marco | Tema | Entrega | Depende de | Perguntas | Dias de trabalho | Onda |
| --- | --- | --- | --- | --- | ---: | --- |
| **M14** | Ocorrências | RFP-OCO-01 a 09; categorias configuráveis; ficha; painel; comunicar à família quando o Comunica existir (senão, fica desligado) | Onda 0 | PU-01, PU-02 | 1 a 1,5 | 1 |
| **M15** | Estudante e ficha cadastral | Entidade `estudante` (ADR), ligação dos alunos existentes, ficha, documentos por país, papéis do responsável, perfil **secretaria**, contrato de leitura v2 para o Lastro | Onda 0 | PU-03, PU-19 | 1,5 a 2,5 | 1 |
| **MC10** | Atualização cadastral pela família | RFP-CAD-01 a 05; campanha de confirmação | M15, MC1 | PU-06 | 0,5 a 1 | 1 |
| **M16** | Captação e pré-matrícula | Formulário público, interessados, visitas, vagas, lista de espera, conversão, retenção | M15 | PU-08 | 1,5 a 2 | 2 |
| **M17** | Matrícula e rematrícula (lado pedagógico) | Pré-matrícula com documentos, campanha de rematrícula pelo app, efetivação, eventos para o Lastro | M16, MC2, Lastro F1 (LP-01 a 05) | PU-07 | 2 a 3 | 2 |
| **M18** | Saúde do aluno | Ficha de saúde, envio pela família, atestados, ícone de restrição, visibilidade configurável | M15, MC1, **D-172**, parecer LGPD | PU-11 | 1 a 2 | 3 |
| **M19** | Educação infantil (equipe) | Nível infantil, rotina configurável, lançamento por turma, adaptação, relatório pelo informe do M9c, frequência do perfil | M15 | PU-10 | 1,5 a 2 | 3 |
| **MC11** | Educação infantil (família) | Rotina do dia no app, observação com liberação | M19, MC2 | PU-09 | 0,5 a 1 | 3 |
| **MC12** | Rotina com a família | Recorrência, vídeo, cardápio | MC2, MC6 | PU-12, PU-14 | 1,5 a 2,5 | 3 |
| **MC13** | Atendimento e chegada | Horários e reservas, link remoto, "estou chegando", portaria, entrega, saída antecipada e sozinho, perfil **portaria** | MC5, fase 2 do Comunica (C-20, C-21) | PU-13, PU-16 | 1,5 a 2,5 | 3 |
| **M20** | Comunicação interna | Avisos com ciência, conversas da equipe, retenção | M15 (perfis) | PU-15 | 1 a 2 | 3 |
| **M21** | Documentos oficiais e secretaria | Histórico escolar, estudos anteriores, diário oficial, declarações, verificação, transferências | M15, M19 (infantil no histórico) | PU-04, PU-05 | 3 a 5 | 4 |
| **M22** | Importação, exportação e API | Importação com prévia, exportações por país, API de leitura com chaves | M15 | PU-17 | 2 a 3 | 4 |
| **MC14** | Lista de materiais | Lista por série, checklist da família, cópia do ano anterior | MC2 | PU-18 | 1 a 2 | 5 |
| | **Total** | | | | **20 a 32** | |

```mermaid
flowchart LR
    M15 --> MC10
    M15 --> M16 --> M17
    M15 --> M18
    M15 --> M19 --> MC11
    M15 --> M20
    M15 --> M21
    M15 --> M22
    M19 --> M21
    M14
    MC2[MC2 Comunica] --> MC12
    MC2 --> MC14
    MC5[MC5 Comunica] --> MC13
    LAS[Lastro F1] --> M17
```

O **M14** não depende de nada e é o primeiro a fazer: pequeno, pedido pelo pacote de entrada da referência e sem dado sensível novo além do comportamento. O **M15** é a fundação de quase todo o resto.

## 3. Histórias

| ID | História | Requisitos | Marco |
| --- | --- | --- | --- |
| HP-141 | Como professora, quero registrar uma ocorrência de um ou mais alunos em poucos toques | RFP-OCO-01 | M14 |
| HP-142 | Como coordenação, quero ver as ocorrências graves numa fila até tratá-las | RFP-OCO-05 | M14 |
| HP-143 | Como coordenação, quero a ficha de ocorrências do aluno em ordem e em PDF | RFP-OCO-03, 08 | M14 |
| HP-144 | Como escola, quero que ocorrência nunca mude nota nem frequência | RFP-OCO-09 | M14 |
| HP-151 | Como secretaria, quero que o aluno deste ano seja a mesma pessoa do ano passado | RFP-EST-01, 02 | M15 |
| HP-152 | Como secretaria, quero a ficha completa do estudante, com documentos do país | RFP-EST-03 a 05 | M15 |
| HP-153 | Como secretaria, quero dizer quem é o responsável legal, o financeiro e quem pode buscar | RFP-EST-06 | M15 |
| HP-1001 | Como responsável, quero corrigir meu telefone e endereço pelo aplicativo | RFP-CAD-01 | MC10 |
| HP-1002 | Como secretaria, quero aprovar ou recusar cada mudança | RFP-CAD-02 | MC10 |
| HP-161 | Como família interessada, quero deixar meus dados para a escola me procurar | RFP-CAP-01 | M16 |
| HP-162 | Como secretaria, quero acompanhar cada interessado até a matrícula | RFP-CAP-02 a 05 | M16 |
| HP-171 | Como secretaria, quero abrir a rematrícula e saber quem vai continuar | RFP-MAT-02, 05 | M17 |
| HP-172 | Como responsável, quero confirmar a rematrícula e enviar documentos pelo celular | RFP-MAT-01, 02 | M17 |
| HP-173 | Como secretaria, quero efetivar a matrícula na turma certa | RFP-MAT-03, 04 | M17 |
| HP-181 | Como responsável, quero informar a alergia do meu filho uma vez | RFP-SAU-01, 02 | M18 |
| HP-182 | Como professora, quero saber, sem expor ninguém, que um aluno tem restrição | RFP-SAU-04 | M18 |
| HP-191 | Como professora do maternal, quero lançar o almoço da turma toda e corrigir só duas crianças | RFP-INF-02, 03 | M19 |
| HP-192 | Como coordenação, quero o relatório descritivo do período da infantil | RFP-INF-07 | M19 |
| HP-1101 | Como responsável, quero ver como foi o dia do meu bebê | RFP-INF-05 | MC11 |
| HP-1201 | Como coordenação, quero repetir o aviso de toda sexta sem escrever de novo | RFP-REC-01 | MC12 |
| HP-1202 | Como professora, quero mandar um vídeo curto da apresentação | RFP-MID-01 a 03 | MC12 |
| HP-1203 | Como responsável, quero ver o cardápio da semana | RFP-CAR-01, 02 | MC12 |
| HP-1301 | Como responsável, quero marcar conversa com a professora num horário livre | RFP-ATD-01 a 04 | MC13 |
| HP-1302 | Como responsável, quero avisar que estou chegando | RFP-CHG-01 | MC13 |
| HP-1303 | Como portaria, quero entregar cada criança só a quem pode buscá-la | RFP-CHG-02, 03 | MC13 |
| HP-201 | Como coordenação, quero avisar os professores e saber quem leu | RFP-INT-01 | M20 |
| HP-211 | Como secretaria, quero emitir o histórico escolar e as declarações em segundos | RFP-HIS-01, 03, 04 | M21 |
| HP-212 | Como secretaria, quero transferir um aluno sem perder o histórico | RFP-HIS-06 | M21 |
| HP-221 | Como secretaria, quero importar os alunos da planilha antiga com uma prévia | RFP-IMP-01 a 03 | M22 |
| HP-222 | Como administração, quero dar a outro sistema acesso só de leitura e poder revogá-lo | RFP-IMP-05, 06 | M22 |
| HP-1401 | Como responsável, quero a lista de materiais como checklist | RFP-LMT-01, 02 | MC14 |

## 4. Como cada marco anda

Igual aos marcos do Alcance:

1. Respostas das `PU-` do marco registradas em [decisões](decisoes-pendentes.md) e na entrevista do dia.
2. **Contrato** em `docs/arquitetura/marcos/mNN-*.md` (ou `mcNN-*.md`): modelo, permissões, API, telas, auditoria, casos de teste; ADR quando houver decisão estrutural (lista na [arquitetura, seção 7](../03-arquitetura/arquitetura-e-dados.md#7-decisões-estruturais-a-registrar)).
3. Revisão do contrato pelo `arquiteto` e, nos blocos sensíveis (OCO, EST, SAU, INF, CHG, IMP), pelo `seguranca-lgpd` **antes** do código.
4. Testes primeiro nas regras de visibilidade e nas transações.
5. Backend e frontend em paralelo contra o contrato; dicionários pt-BR e es completos.
6. Revisões: `seguranca-lgpd`, `revisor-design-a11y`; `guardiao-calculo` sempre que tocar frequência ou resultado (M19, M21).
7. Documentos: rastreabilidade (linhas `RFP-`), API, modelo de dados, manual (ajuda contextual), backlog.
8. Capturas em `docs/telas/<marco>/` quando o projeto de layout (D-153) estiver resolvido.

## 5. Definição de pronto (acréscimos)

Além da [definição de pronto](../../qualidade/definicao-de-pronto.md) do Alcance:

- nenhuma rota sem classe no teste do roteador (equipe, família, pública, externa);
- toda leitura de dado sensível (saúde, ocorrência) gera registro de acesso;
- nenhuma notificação com nome de aluno ou conteúdo;
- nenhuma tela pedagógica com dado financeiro;
- configuração nova no catálogo, com padrão e ajuda.

## 6. Riscos

| Risco | Mitigação |
| --- | --- |
| A ligação estudante ↔ aluno erra em homônimos | Nunca fundir sem confirmação; lista de conferência; desfazer auditado |
| Saúde vira prontuário | Lista fechada de itens; sem diagnóstico; parecer LGPD |
| Vídeo enche o disco da escola | Cota por escola, limite por arquivo, painel de uso, armazenamento S3 opcional (interface do M4) |
| Documento oficial fora do formato exigido | Modelos configuráveis por país e rede; validar com a primeira escola de cada país |
| Formulário público vira porta de abuso | Limite, desafio, resposta mínima, nada de anexo |
| Matrícula acoplada ao financeiro por engano | `RNP-08` em teste: efetivação com contrato em aberto passa |
