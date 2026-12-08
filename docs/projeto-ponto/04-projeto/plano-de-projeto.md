# Plano de projeto — Módulo de Ponto

> Derivado de: [especificação do módulo](../02-especificacao/especificacao-modulo-ponto.md), [especificação do APK](../02-especificacao/especificacao-apk-coletor.md), [arquitetura](../03-arquitetura/arquitetura.md), [fronteira com o RH](../03-arquitetura/sincronismo-com-o-rh.md) e [ADR-0029 proposta](../03-arquitetura/adr-0029-ponto-modulo-do-alcance.md).

## 1. Condições para começar

| Nº | Condição | Situação |
| --- | --- | --- |
| C1 | Fase 1 do Alcance entregue | Pendente |
| C2 | Módulo de **RH** com `MP0` e `MP1` entregues (funcionário, vínculo, lotação, papéis, atribuição publicada) | Pendente |
| C3 | [ADR-0029](../03-arquitetura/adr-0029-ponto-modulo-do-alcance.md) aceita, com revisão do `arquiteto` e do `seguranca-lgpd` | Pendente |
| C4 | [Migração dos requisitos `RFP-PON-*`](../03-arquitetura/sincronismo-com-o-rh.md#5-o-que-muda-na-documentação-do-rh) aplicada na pasta do RH | Pendente |
| C5 | Decisões 🔴 respondidas: `T-01`, `T-02`, `T-03`, `T-05`, `T-07`, `T-08`, `T-10` | Pendente |
| C6 | [Questionário](questionario-escola-ponto.md) respondido pela escola, pela contabilidade e, na parte de biometria e conformidade, por advogado | Pendente |
| C7 | Contrato do `MT0` escrito em `docs/arquitetura/marcos/mt0-*.md` e aprovado | Pendente |

## 2. Fases

| Fase | Entrega | Marcos |
| --- | --- | --- |
| **Ponto 1 — Registrar** | A escola registra ponto com valor probatório e vê o dia | `MT0`, `MT1` |
| **Ponto 2 — Tratar** | Jornada apurada, ajustes, espelho e fechamento entregue ao RH | `MT2`, `MT5` |
| **Ponto 3 — No bolso** | Coletor no celular e no totem, com fila offline | `MT3`, `MT4` |
| **Ponto 4 — Completar** | Banco de horas, importação, indicadores | `MT6`, `MT7`, `MT9` |
| **Ponto 5 — Conformidade** | REP-P, só por decisão explícita | `MT8` |

A Fase Ponto 1 + Ponto 2 já substitui a folha de ponto de papel usando apenas o coletor web — valor isolado, sem código Android.

## 3. Marcos

Cada marco tem contrato em `docs/arquitetura/marcos/mtN-*.md`, escrito **antes** do código.

| Marco | Entrega | Requisitos | Depende de |
| --- | --- | --- | --- |
| **MT0 · Fundação e marcação** | Módulo ligável (exige RH ligado); perfil de jornada; aparelhos; **marcação imutável com NSR e cadeia de hash**; coletor web; recibo; verificação de integridade; exportação do nível 1 | `RFT-COL-01` a `03`, `06`, `08` a `10`; `RFT-ADM-01` a `06`, `08`; `RFT-FIS-01`, `03` | C1 a C7 |
| **MT1 · Escala e previsto** | Escala com turnos; **jornada prevista do docente a partir da grade**; calendário escolar; ausências e férias do RH; atividade externa; painel do dia | `RFT-ESC-01` a `04`, `06`; `RFT-DOC-01`, `02`, `05`, `08`; `RFT-IND-01`, `02` | MT0 |
| **MT2 · Tratamento e fechamento** | Turnos, tolerância, intervalo, atraso, extra; pendências; ajustes e abonos com aprovação; espelho e PDF; fechamento imutável; entrega das variáveis ao RH | `RFT-TRA-01` a `03`, `05`, `07`, `09` a `11`; `RFT-AJU-01` a `05`, `07`; `RFT-ESP-01` a `03`, `05`, `06`; `RFT-IND-05` | MT1 |
| **MT3 · Coletor no celular** | Aplicativo instalável, modo pessoal, fila offline, localização no instante, recibo, aviso de versão; APK por link | `RFT-COL-05`, `07`; `RFT-APK-01` a `12`, `20` a `22` | MT2, decisão `T-05` |
| **MT4 · Totem e biometria** | Casca nativa (se decidido), modo totem travado, identificação por código ou QR, face opcional no aparelho, detecção de local simulado | `RFT-COL-04`, `11`; `RFT-APK-15` a `19` | MT3, decisões `T-05`, `T-08` |
| **MT5 · Autoatendimento completo** | Pedidos de ajuste e abono pelo aplicativo, contestação do espelho, avisos | `RFT-AJU-06`, `08`; `RFT-ESP-04`, `07`; `RFT-APK-13`, `14` | MT2 |
| **MT6 · Banco de horas** | Saldo, compensação, prazos, alertas, entrega em horas ao RH | `RFT-BAN-01` a `05`; `RFT-TRA-04`, `06` | MT2 |
| **MT7 · Importação** | Leiautes configuráveis, inclusive AFD; conciliação antes de gravar; guarda do arquivo original | `RFT-IMP-01` a `06`; `RFT-FIS-02` | MT2 |
| **MT8 · Conformidade REP-P (nível 2)** | AFD e AEJ assinados, comprovante por marcação, espelho no formato, documentos do fornecedor | `RFT-FIS-04` a `08` | Decisão `T-01` **sim**, advogado, INPI, certificado |
| **MT9 · Indicadores e fecho com o RH** | Aderência, horas acumuladas, fora da cerca, exportações; regra S4 da fronteira | `RFT-IND-03`, `04`, `06`, `07`; `RFT-TRA-12`; `RFT-DOC-03`, `04`, `06` | MT2, MT6 |

### Marco mínimo defensável

**`MT0` + `MT1` + `MT2`**, com o coletor web. A escola já registra, trata, entrega o espelho e fecha o mês, sem nenhum código Android e sem nenhuma promessa de conformidade. O `MT3` entra logo depois porque é o que o funcionário pede.

## 4. Histórias

### MT0 — Fundação e marcação

| ID | História | Pronto quando |
| --- | --- | --- |
| `HT-001` | Ligar o módulo, exigindo o RH ligado | `CTT-25` e `CTT-26` verdes |
| `HT-002` | Configurar o perfil de jornada | Nenhum valor de regra no código |
| `HT-003` | Cadastrar e revogar aparelhos | Credencial mostrada uma única vez; revogação funciona (`CTT-40`) |
| `HT-004` | Gravar marcação com NSR e hash encadeado | `CTT-02` verde; serialização medida com 60 marcações em 60 s |
| `HT-005` | Impedir alteração e exclusão de marcação | `CTT-01` verde, inclusive por SQL direto da aplicação |
| `HT-006` | Idempotência do envio | `CTT-05` verde |
| `HT-007` | Hora do servidor e deriva do aparelho | `CTT-35` verde |
| `HT-008` | Recusar marcação duplicada no intervalo mínimo | Mensagem nomeia a marcação existente |
| `HT-009` | Recibo da marcação | Tipo, hora oficial, NSR, código de verificação |
| `HT-010` | Verificar a integridade de um período | `CTT-03` verde: aponta o NSR da quebra |
| `HT-011` | Exportar marcações no nível 1, com o aviso | `CTT-23` e `CTT-24` verdes |
| `HT-012` | Coletor web com autorização e escopo | `CTT-15`, `CTT-16`, `CTT-17`, `CTT-43` verdes |

### MT1 — Escala e previsto

| ID | História | Pronto quando |
| --- | --- | --- |
| `HT-101` | Escala semanal com dois turnos no mesmo dia | `CTT-07` verde |
| `HT-102` | Previsto do docente derivado da grade | `CTT-19` verde: mudar a grade muda o previsto do período aberto |
| `HT-103` | Hora-atividade conforme a decisão da escola | Os três tratamentos do perfil funcionam |
| `HT-104` | Calendário escolar no previsto | Recesso, feriado e dia não letivo sem expectativa de marcação |
| `HT-105` | Ausências e férias do RH removendo expectativa | `CTT-12` verde |
| `HT-106` | Atividade externa suspendendo a cerca | `CTT-13` e `CTT-14` verdes |
| `HT-107` | Painel do dia com as aulas da primeira hora sem professor | Abre em menos de 2 s; usável em celular |

### MT2 — Tratamento e fechamento

| ID | História | Pronto quando |
| --- | --- | --- |
| `HT-201` | Emparelhar turnos e apontar par incompleto | `CTT-08` verde |
| `HT-202` | Tolerância por marcação e por dia | `CTT-06` verde |
| `HT-203` | Intervalo intrajornada por faixa de jornada | Casos de intervalo não concedido e parcial verdes |
| `HT-204` | Ajuste como registro novo, com aprovação | `CTT-09` verde: a original permanece |
| `HT-205` | Abono por motivo do catálogo | Catálogo configurável, com alçada |
| `HT-206` | Espelho, PDF e registro de visualização | Espelho igual ao tratado, com previsto e realizado |
| `HT-207` | Fechamento bloqueado por pendência | `CTT-10` verde |
| `HT-208` | Competência fechada imutável | `CTT-11` verde |
| `HT-209` | Entregar as variáveis ao RH, em horas | Nenhum campo em dinheiro; teste varre o esquema |
| `HT-210` | Reprocessar período aberto sem tocar marcação | `CTT-12` verde |

### MT3 — Coletor no celular

| ID | História | Pronto quando |
| --- | --- | --- |
| `HT-301` | Parear o aparelho com um código de uso único | Um funcionário com dois aparelhos funciona |
| `HT-302` | Registrar em um toque, com o previsto na tela | Menos de 2 s em 4G |
| `HT-303` | Fila offline que não perde marcação | `CTT-31`, `CTT-32`, `CTT-33` verdes |
| `HT-304` | Localização no instante, e sem ela também | `CTT-34` verde; `CTT-29` verde |
| `HT-305` | Aviso de versão nova | `CTT-45` verde |
| `HT-306` | Espelho e histórico no aplicativo | Com NSR e código de verificação |
| `HT-307` | Gerar e assinar o APK de uma escola | `ferramentas/apk-ponto`; `CTT-44` verde |
| `HT-308` | Protótipo validado em aparelho real | Os oito itens da [seção 7 do APK](../02-especificacao/especificacao-apk-coletor.md#7-validação-obrigatória-antes-de-fechar-a-tecnologia) |

## 5. Esforço

Estimativa grosseira para calibrar expectativa, **não compromisso**, em semanas de um desenvolvedor solo com o Claude.

| Marco | Semanas | Observação |
| --- | --- | --- |
| MT0 | 3 a 4 | A cadeia de integridade e a imutabilidade são o miolo; errar aqui não se conserta |
| MT1 | 3 a 4 | O previsto docente derivado da grade é o trabalho real |
| MT2 | 4 a 5 | Turnos, tolerância e intervalo têm muitos casos de borda |
| MT3 | 3 a 4 | Fila offline confiável é mais difícil do que parece |
| MT4 | 4 a 6 | Primeiro código Android do projeto; face opcional |
| MT5 | 2 | Telas |
| MT6 | 2 a 3 | Regras de compensação |
| MT7 | 2 a 3 | Leiaute de AFD é chato e bem documentado |
| MT8 | 5 a 8 | **Mais INPI, certificado e advogado.** Prazo externo manda |
| MT9 | 2 | Consultas agregadas |
| **Total sem o MT8** | **25 a 35** | Fase Ponto 1 + Ponto 2: 10 a 13 semanas |

Somado ao RH (28 a 39 semanas), o portfólio de pessoal e jornada é **um ano de trabalho**, depois da Fase 1 do Alcance, do financeiro e do Comunica. A conversa sobre ordem e sobre o que **não** fazer é mais importante que a estimativa: [T-02](decisoes-pendentes.md#t-02--ordem-entre-o-rh-e-o-ponto).

## 6. Riscos

| Risco | Impacto | Mitigação |
| --- | --- | --- |
| **Prometer conformidade que o produto não tem** | Altíssimo: expõe a escola em fiscalização e o fornecedor em responsabilidade | `RNT-19` como regra de código e de revisão; `CTT-24`; o nível aparece nas telas; nenhuma palavra de conformidade antes do `MT8` |
| **Assumir o papel de fornecedor de REP-P sem avaliar** | Alto, pessoal para o responsável | `MT8` condicionado a `T-01`, advogado e escola pagando |
| **Erro de desenho na marcação imutável** | Alto: não se corrige com `UPDATE` | Contrato do `MT0` revisado pelo `arquiteto`; testes de cadeia antes de qualquer tela |
| Fila offline perdendo marcação | Alto: funcionário trabalha e não consta | `RNFT-04`; só remove da fila com confirmação; protótipo obrigatório |
| Biometria sem base legal adequada | Alto | Desligada por padrão; parecer exigido antes de ligar; alternativa sempre disponível |
| Localização virando vigilância | Alto, reputacional | `RNT-10`; coordenada fora do hash, com retenção curta; nenhuma consulta de trajeto |
| Código Android para manter | Médio-alto para um solo | `MT3` sem Android; casca nativa só no `MT4`, se o protótipo exigir |
| Sobreposição com o RH não resolvida | Médio-alto | C4: migração aplicada antes do `MT0` |
| Divergência entre espelho e apuração do RH | Médio-alto | Um dono por fato; a apuração lê `variavel_mes`, não recalcula |
| Escola sem internet no portão | Médio | Fila offline é requisito, não diferencial |
| Relógio do servidor errado | Médio | NTP no checklist de implantação; a hora oficial é do servidor |
| Resistência do professor a marcar ponto | Médio | `T-07`: a escola decide; a aula dada pode ser a evidência; o módulo não impõe |
| Totem compartilhado permitindo registro por outro | Médio | Face opcional; código pessoal; totem sob vista; risco residual registrado |

## 7. Equipe de agentes e skills

| Agente | Papel |
| --- | --- |
| `arquiteto` | Contrato de cada marco; **obrigatório** no `MT0` (imutabilidade e cadeia) |
| `seguranca-lgpd` | **Obrigatório** no `MT0`, `MT3` e `MT4`: escopo do coletor, localização, biometria, credencial de aparelho |
| `especialista-jornada` (**novo**, modelo opus) | Regras de jornada, turnos, tolerância, intervalo, banco de horas, conformidade. É quem recusa deriva para folha e quem guarda a `RNT-19` |
| `especialista-pessoal` (do RH) | A fronteira entre os dois módulos |
| `dev-frontend-react` + `engenheiro-interfaces` | Coletor e totem: tela usada em pé, no sol, com uma mão |
| `dev-backend-go`, `dba-postgres`, `qa-testes` | Implementação, gatilhos, testes |
| `especialista-idioma` | Dicionários `pt-BR` e `es`, inclusive no coletor |

Skills novas sugeridas: `ponto-regras-de-jornada` (turnos, tolerância, intervalo, extra, noturno, com os casos `CTT-06` e `CTT-07` como base) e `cadeia-de-integridade` (NSR, hash, verificação e como testar quebra).

## 8. Definição de pronto

Além da [definição de pronto do Alcance](../../qualidade/definicao-de-pronto.md) e da [do RH](../../projeto-rh/04-projeto/plano-de-projeto.md#8-definição-de-pronto):

1. Requisito citado pelo identificador no commit e em `docs/rastreabilidade.md`.
2. `CTT-` do marco verdes, com PostgreSQL real.
3. Cobertura: 100% em emparelhamento de turnos, tolerância, intervalo, cálculo de horas e cadeia de integridade; 80% na camada de serviço.
4. Teste que prova que **nenhuma coluna do módulo é monetária**.
5. Teste que prova que `marcacao` recusa `UPDATE` e `DELETE`.
6. Teste de arquitetura: nenhum pacote pedagógico importa `ponto`; `pessoal` não importa `ponto`.
7. Teste do roteador: toda rota classificada por papel, e o escopo do coletor fechado.
8. Capturas de tela em `docs/telas/<marco>/`, com `F01`…`F12`.
9. Dicionários `pt-BR` e `es` completos, coletor incluído.
10. Catálogo de auditoria atualizado, com o mínimo obrigatório.
11. Revisão do `seguranca-lgpd` registrada, nos marcos obrigatórios.
12. Medição de `RNFT-11`: nenhuma rota pedagógica ficou mais lenta.
13. Nos marcos de coletor: protótipo em aparelho real validado antes de fechar.
