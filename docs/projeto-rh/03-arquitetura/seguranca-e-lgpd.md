# Segurança e LGPD — Módulo de RH

> Derivado de: [segurança e LGPD do Alcance](../../arquitetura/seguranca-e-lgpd.md), [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md), [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md) e [ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md). Use a skill `checklist-autorizacao` em toda rota nova.

## 1. O que muda com este módulo

Até aqui, o banco do Alcance guardava dado pessoal de **menores** (alunos) e dado funcional mínimo de **adultos com login** (nome, e-mail, senha). O módulo de RH acrescenta uma categoria nova: **dado pessoal sensível de adulto**, no mesmo banco.

| O que entra | Grau |
| --- | --- |
| Documento de identificação do funcionário | Pessoal |
| Endereço e contato | Pessoal |
| Ausência por motivo de saúde (período e dias) | Pessoal, **com risco de virar sensível** se alguém escrever diagnóstico em texto livre |
| Atestado médico (arquivo) | **Sensível** — dado de saúde |
| Exame ocupacional | **Sensível** |
| Certidão de antecedentes criminais | **Sensível** |
| Avaliação de desempenho e observação de aula | Pessoal, de alto impacto na vida profissional |
| Remuneração de referência | Pessoal, de alto impacto |
| Dependentes | Pessoal, de terceiros |

A conclusão de projeto é direta: **o módulo guarda o mínimo, e o que é sensível se guarda por situação, não por teor.**

## 2. Minimização — as cinco regras duras

| Nº | Regra | Onde está |
| --- | --- | --- |
| 1 | **Nenhum diagnóstico, CID, nome de médico ou descrição clínica.** Não existe campo na API nem na tela; a API recusa campo não previsto | `RNP-11`, `CTP-19` |
| 2 | **Certidão de antecedentes e equivalentes guardam apresentação, validade e conferente — nunca o teor**, salvo configuração explícita por tipo de documento | `RNP-12`, [P-09](../04-projeto/decisoes-pendentes.md#p-09--guarda-de-certidão-de-antecedentes) |
| 3 | **Remuneração é opcional e desligada por padrão.** Se desligada, a coluna fica nula e o campo não é serializado para ninguém | `RNP-20`, [P-06](../04-projeto/decisoes-pendentes.md#p-06--valor-de-remuneração-no-cadastro) |
| 4 | **Nada de dado de pessoal em tela pedagógica**, e nada de dado de RH na área da família | `RNP-13` |
| 5 | **Dependentes só se a escola usar o desconto de filho de funcionário**, e apenas nome, parentesco e data de nascimento | `RFP-CAD-11` |

Texto livre é o furo clássico de minimização. Mitigação: campo de motivo com limite curto, aviso na tela ("não descreva doença, diagnóstico nem exame"), e o campo não aparece em nenhuma exportação além da ficha funcional.

## 3. Base legal e transparência

| Item | Tratamento |
| --- | --- |
| Base legal predominante | Cumprimento de obrigação legal e execução de contrato de trabalho — **não** consentimento, que no vínculo empregatício é frágil |
| Dado sensível de saúde | Tratado para cumprimento de obrigação legal (justificativa de ausência, saúde ocupacional) e sempre pelo mínimo |
| Aviso ao funcionário | A escola deve informar quais dados o sistema guarda, por quanto tempo e quem acessa. O módulo oferece um texto base e a tela "Meus dados" no autoatendimento, que **é** o atendimento ao direito de acesso |
| Direito de acesso | `GET /pessoal/meu/…` cobre os próprios dados; a exportação dos próprios dados entra no MP9 |
| Direito de correção | Solicitação pelo autoatendimento, com conferência do RH; nada é alterado sem registro |
| Direito de eliminação | Limitado pela obrigação legal de guarda de documento trabalhista. O módulo **anonimiza** ao fim da retenção (`RNFP-09`), em vez de apagar o indicador histórico |
| Encarregado (DPO) | Campo na configuração para o contato do encarregado, exibido no autoatendimento |

## 4. Retenção e anonimização

| Dado | Retenção **(provisório, confirmar** com a contabilidade, [Q-09](../04-projeto/questionario-escola-pessoal.md)**)** |
| --- | --- |
| Cadastro e histórico funcional de desligado | Pelo prazo legal de guarda de documento trabalhista; depois, anonimizado |
| Atestado (arquivo) | Prazo curto configurável depois do encerramento da ausência; o **registro** da ausência permanece sem o arquivo |
| Certidão de antecedentes | Só situação e validade; teor não guardado |
| Currículo de candidato não contratado | Prazo curto configurável a partir do encerramento da vaga (`candidato.retencao_ate`) |
| Observação de aula e devolutiva | Enquanto houver vínculo, mais o prazo configurado |
| Apuração fechada | Pelo prazo legal; é registro contábil-trabalhista |
| Auditoria | Cadeia `permanente` indefinida; cadeia `acesso` pelo prazo de `auditoria_parametros.retencao_acesso_meses` ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)) |

**Anonimização** substitui nome, documento, contato e data de nascimento por um identificador irreversível, preservando cargo, lotação, período de vínculo e os números que alimentam os indicadores. O procedimento é um comando administrativo auditado, nunca automático e silencioso.

## 5. Criptografia e armazenamento

| Item | Tratamento |
| --- | --- |
| `funcionario.documento_numero` | Cifrado em repouso, com chave fora do banco (variável `ALCANCE_*`), decifrado só no serviço e devolvido apenas a `pessoal_operador` e `pessoal_gestor`; nunca em lista, só na ficha |
| Anexos | Mesmo armazenamento do Alcance; nome no disco derivado de UUID, nunca do nome do arquivo; MIME por *magic bytes* |
| Acesso a anexo | Sempre por endpoint autenticado que confere papel; **nenhum caminho direto** (`RNFP-10`) |
| Backup | O backup do banco passa a conter dado sensível de adulto: a escola precisa saber onde ele fica e quem o acessa. Entra no documento de implantação |
| Banco de dados | As pendências de produção da [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) — papel de banco restrito, imagens por digest — tornam-se **pré-requisito para ligar o módulo** |

## 6. Autorização — ameaças próprias

| Ameaça | Defesa |
| --- | --- |
| Professor curioso abre a ficha de um colega | Sem papel do módulo, a rota responde 404 (`CTP-11`) |
| Coordenadora de uma unidade acessa outra | Papel limitado por lotação, filtrado no SQL e verificado no serviço (`CTP-13`) |
| Secretária vê salário | `pessoal_operador` não alcança remuneração; o campo não é serializado (`CTP-12`) |
| Substituto ganha acesso amplo à turma | `permissao_aula` concede **uma** aula, por data, com expiração (`RNP-09`, `CTP-08`) |
| Gestor altera apuração fechada para esconder erro | Imutabilidade por gatilho; correção só como ajuste no mês aberto, auditado (`CTP-09`) |
| Direção avalia professor pela nota do aluno | Proibição explícita, sem rotina que o faça (`RNP-14`) |
| Exportação em massa de dado de pessoal | Exige papel, marca de confidencialidade e registro em auditoria com a lista de funcionários; indicador de volume anômalo no painel de auditoria |
| Família tenta alcançar o módulo | Sessão de família recusada em toda rota do módulo |
| Elevação por papel acumulado | Concessão e revogação de papel sempre auditadas; tela mostra quem tem o que |

## 7. Catálogo de auditoria do módulo

Entram no **mínimo obrigatório**, que nenhuma configuração desliga (`RNP-19`):

| Tela / ação | Cadeia |
| --- | --- |
| `pessoal.funcionario` — cadastro, alteração, desligamento | permanente |
| `pessoal.papeis` — concessão e revogação | permanente |
| `pessoal.atribuicao` — publicação | permanente |
| `pessoal.ausencia` — registro, alteração, exclusão | permanente |
| `pessoal.substituicao` — decisão e concessão de `permissao_aula` | permanente |
| `pessoal.apuracao` — ajuste, aprovação, fechamento | permanente |
| `pessoal.apuracao` — exportação | permanente |
| `pessoal.documento` — leitura de documento sensível | acesso |
| `pessoal.remuneracao` — qualquer leitura | acesso |
| `pessoal.observacao` — publicação | permanente |
| `pessoal.ficha` — impressão e exportação | permanente |
| `pessoal.perfil` — alteração do perfil de pessoal | permanente |

Toda rota nova do módulo entra no catálogo tela/ação do motor de auditoria, como manda o `CLAUDE.md`.

## 8. Checklist antes de ligar o módulo numa escola

1. Papel de banco restrito e imagens por digest em produção (pendências da ADR-0010).
2. Segundo fator ativo para os papéis `pessoal_gestor` e `pessoal_operador`.
3. Perfil de pessoal preenchido e conferido pela direção.
4. Catálogo de tipos de documento revisado: o que é obrigatório, o que tem validade e **o que guarda teor**.
5. Decisão escrita sobre remuneração ([P-06](../04-projeto/decisoes-pendentes.md#p-06--valor-de-remuneração-no-cadastro)) e sobre certidão ([P-09](../04-projeto/decisoes-pendentes.md#p-09--guarda-de-certidão-de-antecedentes)).
6. Aviso de privacidade entregue aos funcionários, com o contato do encarregado.
7. Prazos de retenção configurados e conferidos com a contabilidade.
8. Backup com destino e acesso conhecidos e documentados.
9. Revisão do agente `seguranca-lgpd` concluída, com os achados resolvidos, registrada em `docs/qualidade/revisoes/`.
