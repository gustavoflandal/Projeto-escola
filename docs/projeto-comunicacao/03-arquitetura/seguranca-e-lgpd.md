# Segurança e LGPD — Alcance Comunica

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-comunicacao.md) e [segurança e LGPD do Alcance](../../arquitetura/seguranca-e-lgpd.md). Este documento trata do que é **novo** aqui; o restante vale como lá. Revisto em 2026-11-22, depois da C-02 ([ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md)).

## O que o Comunica muda no Alcance

O Comunica é parte do Alcance. Ligá-lo muda o perfil de risco do sistema inteiro, e não só o do módulo:

| Alcance sem o Comunica | Alcance com o Comunica ligado |
| --- | --- |
| Só funcionários da escola têm conta | A maioria das contas passa a ser de **famílias**, de fora da escola |
| Tablets e computadores da escola | **Celulares pessoais**, emprestados, perdidos, compartilhados |
| Pode rodar só na rede da escola | **Exposto à internet**, ao menos a área da família |
| Um banco só com dados pedagógicos | O **mesmo banco** guarda notas e contas de família |
| Texto livre é raro | Texto livre e fotos são o produto |

## A defesa central: a área da família é isolada

1. **Conta à parte.** O responsável não é um `usuario`. Nenhuma verificação de perfil da equipe pode aceitá-lo.
2. **Sessão à parte.** Cookie e tabela próprios.
3. **Rotas à parte.** Só `/api/v1/familia`. Um teste percorre o roteador e falha se alguma rota fora desse prefixo aceitar a sessão da família, ou se uma rota nova entrar sem classificação.
4. **Serviços à parte.** As rotas da família chamam só os serviços do Comunica. Nenhuma chama cálculo, quadro, boletim, chamada, avaliação ou administração.
5. **Exposição mínima.** O proxy pode publicar na internet só a área da família, deixando a da equipe na rede da escola.
6. **Desligado por padrão.** Escola que não usa o módulo não ganha nenhuma dessas superfícies.

## Ameaças e respostas

| # | Ameaça | Resposta | Verificação |
| --- | --- | --- | --- |
| S0 | Conta de família alcança nota, chamada ou administração | Isolamento da área da família (seção anterior) | Teste do roteador; `CTC-29`, `CTC-30` |
| S1 | Responsável vê dado de outro aluno trocando o identificador na URL | Autorização por vínculo no serviço; 404; listagens filtradas no SQL (`RNC-01`) | `CTC-01` a `CTC-03`; teste de autorização em toda rota |
| S2 | Ex-responsável (separação, perda de guarda) continua com acesso | Fim de vínculo corta na hora; participantes não são gravados (`RNC-12`) | `CTC-12` |
| S3 | Convite encaminhado ou interceptado | Uso único, 7 dias, só o hash no banco; o aceite exige confirmar o e-mail; a administração vê convites abertos | `CTC-24` |
| S4 | Conta de responsável criada para a pessoa errada (e-mail digitado errado) | Convite mostra o nome do aluno **só depois** do aceite; a coordenação confere vínculos novos em uma lista "ativados nesta semana" | Revisão manual no piloto |
| S5 | Celular perdido com sessão aberta | Lista de aparelhos e encerramento remoto; a administração encerra as sessões de um usuário; cache local sem anexos | `RFC-ACE-05` |
| S6 | Conteúdo sensível na tela bloqueada ou na caixa de e-mail | Notificação sem nome nem texto (`RNC-06`) | `CTC-15` |
| S7 | Anexo acessado por link repassado | Rota autenticada, conferência de vínculo a cada download (`RNC-07`) | `CTC-19` |
| S8 | Arquivo malicioso enviado por uma família | Tipo pelo conteúdo, lista de permitidos, limite de tamanho, nome derivado do UUID, download com `Content-Disposition: attachment` e `nosniff` | `CTC-20` |
| S9 | Localização da criança no EXIF de uma foto | Metadados removidos no envio | `CTC-21` |
| S10 | Script em texto de mensagem ou comunicado | O texto é guardado como marcação restrita e renderizado por componente que só conhece negrito, lista e link; CSP sem inline | Teste com cargas conhecidas |
| S11 | Envio em massa por conta comprometida de professor | Limite de comunicados por hora; aprovação opcional (`RFC-COM-11`); alerta à coordenação | Teste de limite |
| S12 | Abuso ou assédio por mensagem | Limite por hora (`RNC-13`), denúncia (`RFC-CNV-10`), coordenação em toda conversa (`RNC-10`), liberação do que o professor envia (`RNC-16`), desativação de conta |
| S16 | Mensagem não liberada vaza para a família (contagem, notificação, busca, anexo, tempo real) | A situação é filtrada no SQL de toda leitura da família; nenhum evento de SSE ou push nasce antes da liberação | `CTC-34`, `CTC-38`, `CTC-39` |
| S17 | Leitura fora da janela de visualização por chamada direta à API | A janela é conferida no serviço, não só na tela | `CTC-14` | `CTC-27` |
| S13 | Força bruta e enumeração de contas | Regras da [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md), agora essenciais por causa da exposição à internet | Testes herdados |
| S14 | Vazamento pelo fluxo de tempo real | O SSE leva só identificadores; o conteúdo vem pela API com nova conferência | Teste de fluxo |

## LGPD

| Tema | Tratamento |
| --- | --- |
| Papéis | A escola é a **controladora**; o fornecedor do sistema, **operador**. Com hospedagem pela própria escola, o fornecedor pode nem tocar os dados |
| Base legal | Execução do contrato educacional e cumprimento do dever da escola de informar a família; **não** depende de consentimento para o núcleo. Uso de imagem de aluno, sim (`RFC-ANX-05`) |
| Crianças e adolescentes | Tratamento no melhor interesse do aluno; quem acessa é o responsável, não a criança |
| Minimização | Do aluno, só nome e turma. Do responsável, nome, parentesco, e-mail e telefone. Sem CPF, endereço, data de nascimento ou foto de perfil |
| Transparência | Aviso de privacidade versionado, aceito no primeiro acesso; informa a supervisão da coordenação e os prazos de guarda |
| Direitos do titular | Exportação dos dados de um responsável; correção pelo cadastro; desativação de conta. Mensagens enviadas permanecem como registro da escola, com a identidade preservada para a escola |
| Retenção | Proposta: conversas e comunicados por 2 anos após o fim do ano letivo; auditoria por 5 anos ([C-13](../04-projeto/decisoes-pendentes.md#c-13--retenção)) |
| Operadores externos | Serviços de push dos navegadores (recebem só o aviso cifrado, sem dado pessoal no texto) e o provedor de SMTP da escola |
| Transferência internacional | O push passa por infraestrutura dos fabricantes de navegador; por isso o conteúdo é vazio de dado pessoal (`RNC-06`) |
| Incidente | Procedimento e contatos documentados antes da produção |

Para a Argentina (Lei 25.326) e o Paraguai (legislação de proteção de dados pessoais vigente, a confirmar), levantar as diferenças com o agente de metodologia regional antes do primeiro cliente de cada país.

## Checklist de revisão (toda rota nova)

- [ ] A rota está sob o prefixo certo (`/familia` ou `/comunica`) e classificada no teste do roteador.
- [ ] O serviço chama `autorizacao` antes de qualquer leitura de dado de aluno.
- [ ] Existe teste com usuário **sem** vínculo esperando 404.
- [ ] A listagem filtra no SQL, não em memória.
- [ ] Nada de nome de aluno, texto ou e-mail em log, push ou assunto de e-mail.
- [ ] Escrita com CSRF; criação com chave de idempotência.
- [ ] Ação entra no catálogo da auditoria.
- [ ] Texto novo passa pelo dicionário, em `pt-BR` e `es`.

## Pendências antes da produção

- Teste de invasão externo, por ser sistema exposto à internet com dados de menores, cobrindo também a tentativa de passar da área da família para a pedagógica.
- As pendências de produção do Alcance ([lista](../../arquitetura/seguranca-e-lgpd.md#pendências-antes-da-produção)) passam a ser pré-requisito para ligar o módulo.
- Segundo fator para administrador e coordenação (`RFC-ACE-10`).
- Revisão jurídica do aviso de privacidade e do termo de uso de imagem.
- Plano de resposta a incidente.
