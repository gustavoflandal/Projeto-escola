# Módulo de Ponto do Alcance — documentação

> Origem: pedido do responsável pelo projeto em 2026-12-05: "crie uma outra pasta para 'projeto-ponto', que é o controle de ponto dos funcionários e professores da escola, este módulo tem de estar em sincronismo com o rh. Deverá incluir os módulos no sistema e também o apk específico para registro do ponto." Indicou a página de controle de ponto da VR como referência de ideias.
>
> Derivado de: [CLAUDE.md](../../CLAUDE.md), [módulo de RH](../projeto-rh/README.md), [ADR-0026](../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md), [ADR-0027](../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) e [ADR-0028 proposta](../projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md).

Esta pasta reúne tudo o que existe sobre o **módulo de Ponto** do Alcance: a captura da marcação (no celular do funcionário, no tablet da entrada ou importada de um relógio), o tratamento da jornada, o espelho de ponto, os ajustes e abonos, o banco de horas, os arquivos de fiscalização e o **aplicativo de registro (APK)**.

**Estágio:** documentação. **Nenhuma linha de código existe.** O módulo depende do [módulo de RH](../projeto-rh/README.md), que também é documentação, e começa depois dele ([T-02](04-projeto/decisoes-pendentes.md#t-02--ordem-entre-o-rh-e-o-ponto)).

## Em uma página

| Item | Resumo |
| --- | --- |
| O que é | O registro e o tratamento da jornada de quem trabalha na escola: quem entrou, quando, onde, quanto trabalhou, quanto deve, quanto a receber, e o espelho que o funcionário assina |
| Como se registra | Três coletores: **aplicativo no celular** do funcionário (modo pessoal), **tablet ou celular compartilhado** na entrada da escola (modo totem) e **importação** do arquivo de um relógio de ponto ou catraca que a escola já tenha |
| O que é o APK | Um aplicativo de registro **próprio do ponto**, separado do Alcance Comunica, porque precisa de câmera, localização confiável, fila offline e modo totem travado — coisas que uma casca web não entrega ([T-05](04-projeto/decisoes-pendentes.md#t-05--tecnologia-do-apk-coletor)) |
| Relação com o RH | **Sincronismo obrigatório.** O RH é dono de quem é o funcionário, do vínculo, da jornada contratada, das ausências e das férias. O Ponto é dono da escala, da marcação, do tratamento e do espelho. A [fronteira](03-arquitetura/sincronismo-com-o-rh.md) define cada lado, campo a campo |
| O diferencial escolar | O Alcance sabe quais aulas o professor tinha, quais foram dadas e quando houve substituição. A jornada docente **nasce da grade**, não de uma escala digitada; e a substituição registrada no RH cria a jornada esperada do substituto |
| Conformidade | Dois níveis. **Nível 1 (padrão):** ponto gerencial e Programa de Tratamento de Registro de Ponto sobre marcação própria ou importada. **Nível 2 (opcional):** REP-P conforme a Portaria MTP 671/2021, com AFD e AEJ assinados, comprovante por marcação e registro do programa no INPI. O nível 2 impõe obrigações ao **desenvolvedor**, e só existe por decisão explícita ([conformidade](01-estudo/conformidade-portaria-671.md), [T-01](04-projeto/decisoes-pendentes.md#t-01--nível-de-conformidade)) |
| Stack | A do Alcance ([ADR-0001](../arquitetura/adr/0001-monolito-go-react-postgres.md)): Go, PostgreSQL 16, React + TypeScript, Docker. No código, o pacote é `ponto` |
| Maior risco | Prometer conformidade legal que o produto não tem. Um ponto "quase conforme" é pior que nenhum: expõe a escola em fiscalização e expõe o fornecedor |

## Índice

| Documento | Para quê |
| --- | --- |
| [01-estudo/estudo-de-necessidades.md](01-estudo/estudo-de-necessidades.md) | O problema, as particularidades da jornada numa escola, personas, jornadas de uso e o que fica fora |
| [01-estudo/conformidade-portaria-671.md](01-estudo/conformidade-portaria-671.md) | **Leitura obrigatória antes de qualquer promessa ao cliente:** REP-C, REP-A e REP-P, AFD, AEJ, comprovante, espelho, PTRP, e os dois níveis de conformidade do módulo |
| [01-estudo/referencia-de-mercado.md](01-estudo/referencia-de-mercado.md) | O que a VR e os concorrentes oferecem, função a função, e onde o Alcance ganha e perde |
| [02-especificacao/especificacao-modulo-ponto.md](02-especificacao/especificacao-modulo-ponto.md) | **Especificação do módulo no sistema**: atores, requisitos (`RFT-`), regras (`RNT-`), não funcionais (`RNFT-`), telas e casos de teste (`CTT-`) |
| [02-especificacao/especificacao-apk-coletor.md](02-especificacao/especificacao-apk-coletor.md) | **Especificação do aplicativo de registro**: modos pessoal e totem, fila offline, localização, biometria opcional, integridade, atualização e distribuição |
| [03-arquitetura/arquitetura.md](03-arquitetura/arquitetura.md) | Como o módulo se encaixa no Alcance, camadas, pacote `ponto`, relógio, fila e coletores |
| [03-arquitetura/sincronismo-com-o-rh.md](03-arquitetura/sincronismo-com-o-rh.md) | **A fronteira com o RH**, campo a campo, e o que muda na documentação do RH |
| [03-arquitetura/modelo-de-dados.md](03-arquitetura/modelo-de-dados.md) | Tabelas novas, imutabilidade da marcação, NSR e cadeia de integridade |
| [03-arquitetura/api.md](03-arquitetura/api.md) | Rotas do módulo, do coletor e do autoatendimento |
| [03-arquitetura/seguranca-e-lgpd.md](03-arquitetura/seguranca-e-lgpd.md) | Biometria como dado sensível, localização do trabalhador, imutabilidade e auditoria |
| [03-arquitetura/adr-0029-ponto-modulo-do-alcance.md](03-arquitetura/adr-0029-ponto-modulo-do-alcance.md) | **ADR proposta:** o Ponto é módulo do Alcance, com dois níveis de conformidade e APK próprio |
| [04-projeto/plano-de-projeto.md](04-projeto/plano-de-projeto.md) | Fases, marcos (`MT0`…), histórias (`HT-`), esforço, riscos e definição de pronto |
| [04-projeto/decisoes-pendentes.md](04-projeto/decisoes-pendentes.md) | Decisões e perguntas ao responsável (`T-01`…) |
| [04-projeto/questionario-escola-ponto.md](04-projeto/questionario-escola-ponto.md) | Questionário à escola, à contabilidade e ao advogado |
| [prompts/](prompts/README.md) | Prompts prontos para conduzir o desenvolvimento com o Claude Code |

## Identificadores

Prefixos próprios, para não colidir com os do Alcance (`RF-`, `RN-`, `CT-`, `D-`, `H-`, `M`), do financeiro (`Fin:`), do Comunica (`RFC-`, `RNC-`, `C-`, `HC-`, `MC`) nem do RH (`RFP-`, `RNP-`, `CTP-`, `P-`, `HP-`, `MP`). O `T` é de **tempo**.

| Prefixo | O que é | Exemplo |
| --- | --- | --- |
| `RFT-<SUB>-nn` | Requisito funcional | `RFT-COL-03` |
| `RNT-nn` | Regra de negócio | `RNT-06` |
| `RNFT-nn` | Requisito não funcional | `RNFT-04` |
| `CTT-nn` | Caso de teste | `CTT-11` |
| `T-nn` | Decisão ou pergunta de produto | `T-05` |
| `HT-nnn` | História | `HT-103` |
| `MTn` | Marco | `MT3` |

O `Q-nn` do [questionário](04-projeto/questionario-escola-ponto.md) é local desta pasta, como o do RH é local da pasta dele: ao citar um deles fora da própria pasta, diga de qual questionário se trata.

Ao citar fora desta pasta, use o prefixo `Ponto:` (`Ponto:RFT-COL-03`), como o financeiro usa `Fin:` e o RH usa `RH:`.

### Subdomínios dos requisitos

| Sigla | Subdomínio |
| --- | --- |
| `COL` | Coletores e marcação |
| `ESC` | Escala e jornada prevista |
| `TRA` | Tratamento da jornada |
| `AJU` | Ajustes, abonos e aprovação |
| `BAN` | Banco de horas e compensação |
| `ESP` | Espelho de ponto e autoatendimento |
| `DOC` | Jornada docente (aula, hora-atividade, substituição, atividade externa) |
| `IMP` | Importação de relógio, catraca e AFD externo |
| `FIS` | Arquivos de fiscalização e conformidade |
| `IND` | Indicadores |
| `ADM` | Administração e configuração |
| `APK` | Aplicativo coletor |

## Regras desta pasta

1. Valem as [regras da documentação do Alcance](../README.md#regras-da-documentação) e as regras inegociáveis do [CLAUDE.md](../../CLAUDE.md).
2. **Nenhum dado real de funcionário**: use `F01`…`F12`, como no RH.
3. **Autoridade:** ADRs aceitas e decisões 🟢 → especificação → demais documentos. A [fronteira com o RH](03-arquitetura/sincronismo-com-o-rh.md) prevalece sobre qualquer requisito que a contradiga, nas duas pastas.
4. Valores marcados **(provisório)** são propostas à espera de resposta; não viram código.
5. **Toda citação legal é marcada (confirmar)** e exige confirmação de advogado trabalhista ou da contabilidade antes de virar código ou promessa comercial. A equipe não é fonte jurídica. O que esta pasta registra é o que foi **lido em fontes secundárias na web em 2026-12-05**, não um parecer.

## Integração pendente com o resto da documentação

Esta pasta foi criada sem alterar nenhum arquivo fora dela. Quando a [ADR-0029](03-arquitetura/adr-0029-ponto-modulo-do-alcance.md) for aceita, falta:

| Arquivo | O que fazer |
| --- | --- |
| [docs/projeto-rh/](../projeto-rh/README.md) | **Migrar os requisitos `RFP-PON-*` para este módulo**, conforme a [tabela de migração](03-arquitetura/sincronismo-com-o-rh.md#5-o-que-muda-na-documentação-do-rh). Enquanto não for feito, os dois documentos se sobrepõem |
| [docs/README.md](../README.md) | Linha do módulo de Ponto e o aviso do prefixo `Ponto:` |
| [docs/arquitetura/adr/](../arquitetura/adr/) | Mover a ADR-0029, conferindo antes se o número está livre |
| [docs/produto/decisoes-pendentes.md](../produto/decisoes-pendentes.md) | Item `D-nn` com o pedido do módulo, apontando para esta pasta |
| [docs/produto/roadmap.md](../produto/roadmap.md) | As fases do Ponto, depois das do RH |
| [CLAUDE.md](../../CLAUDE.md) | Parágrafo do módulo, a regra inegociável da marcação imutável e o agente `especialista-jornada` |

O prompt [00-sincronizar-com-o-rh.md](prompts/00-sincronizar-com-o-rh.md) executa a migração dos requisitos; o [01-preparar-o-repositorio.md](prompts/01-preparar-o-repositorio.md), o resto.
