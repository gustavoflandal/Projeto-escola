# Matriz de rastreabilidade — Fase 1

Liga cada requisito **Obrigatório** da Fase 1 à história, tela, endpoint e testes que o comprovam. Atualize a coluna "Situação" ao concluir.

Situação: ⬜ não iniciado · 🟨 em andamento · ✅ pronto (DoD cumprida)

Também prontos no M0, sem requisito próprio na tabela: H-001 (esqueleto e CI), H-002 (Docker e migrações), H-004 (envelope de erro), H-009 (tokens e amostra de estados). H-010 (seletor de contexto) concluído no M1, com as turmas de `GET /eu`.

No M3 ficaram prontos todos os requisitos RF-OBJ-01..06, RF-AVA-01..05 e RN-05: criação/edição/desativação de objetivos, grade de avaliação com estados A/NA/NAV, cálculo de nota por `calculo.CalcNota` (dois critérios, ADR-0009), fechamento e reabertura de bimestre com auditoria. Migrações `000006` (objetivos e avaliação) e `000007` (fechamento). Telas pendentes no M4/M5 (frontend).

No M2 também ficaram prontos, além da tabela: RF-CHA-07 (dias sem chamada no painel), RF-CON-03 (disciplinas do conteúdo), H-210 (grade horária), H-211 (chamada por aula na turma por disciplina) e a aula extra configurável (D-25, `TestAulaExtra`). RNF-07 (chamada em até 30 s) e RNF-02 (300 ms) serão medidos no aceite com usuário real (M6). Telas em [docs/telas/m2/](telas/m2/README.md).

No M1 também ficaram prontos, além da tabela: H-111 (visibilidade por vínculo, `TestMatrizDeAutorizacao` e `TestVisibilidadeDeTurmas`) e RF-CAL-05 (dia não letivo com motivo, prioridade Importante). Telas em [docs/telas/m1/](telas/m1/README.md).

| Requisito | História | Tela | Endpoint | Testes | Situação |
| --- | --- | --- | --- | --- | --- |
| RF-AUT-01 | H-005 | `/entrar` | `POST /sessao` | `TestBloqueioProgressivo`, `TestBloqueioSobConcorrencia`, `TestLoginEEnvelope` | ✅ |
| RF-AUT-02 | H-006 | Painel (Sair) | `DELETE /sessao` | `TestExpiracaoDeSessao`, `TestSessaoECSRF`; CT-25 no frontend (401 → `/entrar`) | ✅ |
| RF-AUT-03 | H-007 | `/entrar` | `POST /senha/*` | expiração 30 min, uso único | ✅ |
| RF-AUT-04 | H-008 | `/entrar` | `POST /senha/redefinicao` | rotas bloqueadas antes da troca | ✅ |
| RF-CAL-01 | H-104 | `/admin` | `POST /anos-letivos` | bimestres sem sobreposição | ✅ |
| RF-CAL-02 | H-109 | `/calendario` | `POST /turmas/{id}/dias-letivos` | lote por intervalo | ✅ |
| RF-CAL-03 | H-109 | `/calendario` | idem | derivação do bimestre | ✅ |
| RF-CAL-04 | H-110 | `/calendario` | `GET /turmas/{id}/dias-letivos` | 49/53/48/52 | ✅ |
| RF-TUR-01 | H-105 | `/admin` | `POST /turmas` | 1 regente | ✅ |
| RF-TUR-02 | H-105 | `/admin` | `PATCH /turmas/{id}` | único turma+disciplina | ✅ |
| RF-TUR-03 | H-106 | `/alunos` | `POST /turmas/{id}/alunos` | CT-30 | ✅ |
| RF-TUR-04 | H-107 | `/alunos` | `PATCH /alunos/{id}` | CT-09 | ✅ |
| RF-TUR-05 | H-108 | `/alunos` | `DELETE /alunos/{id}` | CT-08 | ✅ |
| D-07 (responsáveis) | H-112 | `/alunos` | `/alunos/{id}/responsaveis` | especialista não vê contatos; auditoria | ✅ |
| RF-CHA-01 | H-201, H-211 | `/chamada` | `GET`/`PUT /turmas/{id}/chamada/{data}` | `TestChamadaDaTurmaComRegente`, `TestTurmaPorDisciplinaComGradeHoraria`, `TestFluxoChamadaEConteudo`; RNF-07 com usuário real no aceite | ✅ |
| RF-CHA-02 | H-201 | `/chamada` | idem | "Todos presentes" (frontend) | ✅ |
| RF-CHA-03 | H-202 | `/chamada` | `PUT …/chamada/{data}` | FJ exige justificativa (`TestChamadaDaTurmaComRegente`) | ✅ |
| RF-CHA-04 | H-203 | `/chamada` | `PUT …/chamada/{data}` | CT-31 (`TestChamadaDaTurmaComRegente`); RNF-02 a medir | ✅ |
| RF-CHA-05 | H-204 | `/chamada` | idem | CT-33, `DATA_FUTURA` (`TestRegrasDeDataEAluno`) | ✅ |
| RF-CHA-06 | H-205 | `/chamada/grade` | `GET /turmas/{id}/chamada?mes=` | totais (`TestGradeMensalEPendencias`) | ✅ |
| RF-CON-01 | H-207 | `/conteudo` | `PUT /turmas/{id}/conteudos/{data}` | única por aula (`TestConteudo`) | ✅ |
| RF-CON-02 | H-208 | `/conteudo` | `GET /turmas/{id}/conteudos` | busca sem acento (`TestConteudo`) | ✅ |
| RF-OBJ-01 | H-301 | `/objetivos` | `POST /turmas/{id}/objetivos` | `TestObjetivosCRUD` | ✅ |
| RF-OBJ-02 | H-303 | `/objetivos` | `GET /turmas/{id}/objetivos` | `TestObjetivosCRUD` (listar, ordem) | ✅ |
| RF-OBJ-03 | H-303 | `/objetivos` | `PATCH /objetivos/{id}` | `TestObjetivosCRUD` (editar) | 🟨 API pronta; falta a interface de reordenar ([lacunas](produto/lacunas-landing-page.md)) |
| RF-OBJ-04 | H-304 | `/objetivos` | `PATCH /objetivos/{id}` | `TestObjetivosCRUD` (bimestre fechado → 422) | ✅ |
| RF-OBJ-05 | H-305 | `/objetivos` | `DELETE /objetivos/{id}` | `TestObjetivosCRUD` (desativar, lógico) | ✅ |
| RF-OBJ-06 | H-302 | `/objetivos` | `POST /turmas/{id}/objetivos` | `TestObjetivosCRUD` (lote de 10) | 🟨 API pronta; "Colar vários" saiu da tela com a D-37 ([lacunas](produto/lacunas-landing-page.md)) |
| RF-AVA-01 | H-307 | `/avaliacao` | `PUT /avaliacoes` | `TestNotaCalculada` (CT-05), `TestUpsertIdempotente` (CT-32) | ✅ |
| RF-AVA-02 | H-307 | `/avaliacao` | `GET /turmas/{id}/avaliacoes` | `TestFechamento` (grade completa) | ✅ |
| RF-AVA-03 | H-308 | `/avaliacao` | `PUT /avaliacoes` | `TestPermissoesAvaliacao` (CT-32, CT-34, CT-35) | ✅ |
| RF-AVA-04 | H-309 | `/avaliacao` | `PUT /avaliacoes` | `TestPermissoesAvaliacao` (lote linha/coluna) | ✅ |
| RF-AVA-05 | H-310 | `/avaliacao` | resposta do `PUT` | `TestNotaCalculada`, `TestNotaNulaAposFechar` (CT-05a/b) | ✅ |
| RN-05 (M3) | H-503 | `/objetivos` | `GET`/`POST /turmas/{id}/fechamento`, `DELETE /turmas/{id}/fechamento/{id}` | `TestFechamento`, `TestNotaNulaAposFechar` (NAV_PENDENTE, BIMESTRE_FECHADO, reabertura coordenação, auditoria) | ✅ |
| CT-01..CT-11, CT-16 | H-306 | — | `internal/servico/calculo` | `TestCalcNota*` (100% cobertura, dois critérios, arredondamento) | ✅ |
| CT-21, CT-24 | H-311 | — | `PUT /avaliacoes` | `TestPermissoesObjetivos`, `TestPermissoesAvaliacao` (professor de Arte vs. Matemática; coordenação sem escrita) | ✅ |
| RF-ANX-01 | H-402 | `/objetivos` (galeria no rodapé) | `POST /objetivos/{id}/anexos`, `GET /objetivos/{id}/anexos` | tipo por magic bytes; miniatura 320 px; CT-23; [contrato M4](arquitetura/marcos/m4-anexos.md) | ✅ |
| RF-ANX-02 | H-403 | `/turma` (seção de anexos) | `POST /turmas/{id}/anexos`, `GET /turmas/{id}/anexos` | categorias `calendario`, `cronograma`, `geral`; [contrato M4](arquitetura/marcos/m4-anexos.md) | ✅ |
| RF-ANX-03 | H-404 | `/objetivos`, `/turma` | `GET /anexos/{id}/miniatura` | miniatura PNG 320 px lado maior; ícone por tipo; [contrato M4](arquitetura/marcos/m4-anexos.md) | ✅ |
| RF-ANX-04 | H-404 | `/objetivos`, `/turma` | `GET /anexos/{id}/conteudo` | lightbox `<dialog>`; navegação teclado; CT-23; [contrato M4](arquitetura/marcos/m4-anexos.md) | ✅ |
| RF-ANX-05 | H-405 | `/objetivos`, `/turma` | `DELETE /anexos/{id}` | remoção lógica 30 dias; só autor ou coordenação/admin; [contrato M4](arquitetura/marcos/m4-anexos.md) | ✅ |
| CT-23 | H-406 | — | `GET /anexos/{id}/conteudo` | professor sem vínculo na turma → 404; `TestCT23_professor_outra_turma_nao_pode_baixar` | ✅ |
| RF-BOL-01 | H-502 | `/quadro` | `GET /turmas/{id}/medias` | CT-36, CT-45, CT-51; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-BOL-02 | H-501 | `/quadro` | idem | CT-10, CT-12, CT-13, CT-37, CT-38, CT-39; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-BOL-03 | H-502 | `/quadro` | idem | CT-36; agregação única por turma | ✅ |
| RF-BOL-04 | H-504 | `/boletim/:alunoId` | `GET /turmas/{id}/alunos/{alunoId}/boletim(.html)` | CT-46, CT-52, CT-54; RNF-03; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-BOL-05 | H-504 | `/boletim/:alunoId` | idem | CT-37, CT-38, CT-46 | ✅ |
| RF-BOL-06 | H-501 | `/boletim/:alunoId` | idem | CT-14, CT-15, CT-38, CT-39 | ✅ |
| RN-05 | H-503 | `/medias` | `POST /turmas/{id}/fechamento` | congelamento, reabertura auditada | ✅ |
| RF-REL-01 | H-209 | `/` | `GET /painel/pendencias` | escopo por papel e D-18 (`TestGradeMensalEPendencias`) | ✅ |
| M7a (D-47..D-51, RN-07, RN-08) | M7a | `/painel-performance` | `GET /painel/resumo`, `/painel/turmas`, `/painel/periodos`; [seção da API](arquitetura/api.md#painel-de-performance-m7a) | TP-01..TP-07 (`internal/servico/painel/painel_test.go`), formato do JSON (`internal/transporte/api/painel_test.go`), `calculo/agregados_test.go` (`MediaDasNotas`, `SituacaoDoAluno`), `PaginaPerformance.test.tsx`; [contrato](arquitetura/marcos/m7a-painel-performance.md) | ✅ |
| RF-ANA-05 | H-505 | `/` | `GET /turmas/{id}/alertas` | CT-47, CT-48; gatilhos dos alertas; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-ANA-01 (G3) | H-506 | `/analise` | `GET /analise/matriz` | CT-49; 60 × 30 numa passagem; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-ANA-01 (G6) | H-507 | `/analise` | `GET /analise/cobertura` | CT-50; cobertura por disciplina; [contrato M5](arquitetura/marcos/m5-medias-boletim.md) | ✅ |
| RF-ANA-03 | H-101, H-501 | `/admin` | `GET/PUT /escola` + `GET /analise/*` | CT-53; alternância de critério | ✅ |
| RF-ANA-04 | H-506, H-507 | `/analise` | parâmetros `turmaId`, `disciplinaId`, `bimestreId` | CT-49 | ✅ |
| ADR-0009 | H-101, H-306, H-501 | `/admin` | `GET/PUT /escola` | CT-05a/b, CT-16, CT-17, CT-18, CT-19, CT-53 | ✅ |
| RF-ADM-01 | H-103 | `/admin` | `/usuarios` | desativado não autentica | ✅ |
| RF-ADM-02 | H-102 | `/admin` | `/disciplinas` | 8 disciplinas | ✅ |
| RF-ADM-03 | H-101 | `/admin` | `/escola` | padrões 6,0 / 75% | ✅ |
| RF-ADM-04 | H-101 | `/admin` | `/escola` | cabeçalho do boletim | ✅ |
| RF-ADM-04 (M8) | H-801, H-802 | `/admin?aba=perfil-avaliacao`, `/admin?aba=anos-letivos`, `/admin?aba=turmas` | `GET`/`PUT /anos-letivos/{id}/perfil-avaliacao`, `GET /modelos-perfil-avaliacao`, `POST /anos-letivos` (modelo e 2 a 6 períodos), `PATCH /turmas/{id}` (série); `PUT /escola` sem parâmetros | `TestAnoLetivoCriaPerfil`, `TestPerfilTravadoRecusaEstrutural`, `TestQuantidadeDePeriodos`, `TestSerieObrigatoriaETravada`, `TestEscolaSemParametros`, `TestPerfilPermissoes`; Vitest `AbaPerfilAvaliacao`, `PaginaAdminM8`; [contrato M8](arquitetura/marcos/m8-perfil-de-avaliacao.md) | ✅ |
| RN-02, RN-04 (M8) | H-803 | `/avaliacao`, `/medias`, `/boletim/:alunoId` | `GET /turmas/{id}/avaliacoes`, `/medias`, `/alunos/{id}/boletim(.html)` | CT-01 a CT-18 sem mudar nenhum valor, `TestEquivalenciaOraculoNota`, `TestEquivalenciaOraculoMedia`, CT-M8-01 a 04, 13, 14, 15; equivalência "Sem diferenças: 98 arquivos" | ✅ |
| RN-05 (M8) | H-804 | `/medias` | `POST /turmas/{id}/fechamento` | instantâneo do perfil no fechamento: `TestFechamentoModeloBrasilIgual`, `TestInstantaneoMigradoIgualAoDoGo`, CT-M8-16, `TestFechamentoComAjusteForaDaRegra` | ✅ |
| RN-07 (D-69 A, D-71 A) | H-803 | `/medias`, `/boletim/:alunoId`, `/painel`, `/analise` | idem; `GET /turmas/{id}/alertas` | CT-M8-17 (frequência por aula: `TestCTM8_17_CalcFrequenciaPorAula`, `TestCTM8_17_QuadroPorAula`, `TestCTM8_17_PainelPorAula`, `TestFrequenciaPorAula*`); CT-12 a CT-15 sem mudança. Lista da equivalência: contrato do M8, 15.3 | ✅ |
| RN-06, RN-07 (M8) | H-803 | `/medias`, `/boletim/:alunoId` | idem | CT-M8-05 (média ponderada), CT-M8-12 (falta justificada), D-63 (`TestD63_*`) | ✅ |
| RN-08 (M8) | H-803, H-805 | `/medias`, `/boletim/:alunoId` | idem; `PUT`/`DELETE …/ajuste-nota-final` ([api.md](arquitetura/api.md)) | CT-M8-07 (D-42), CT-M8-09 (ajuste muda o resultado), CT-M8-11 (sem reprovação), `TestAjustePorSerie`; Vitest `QuadroMediasM8`, `BoletimM8` | ✅ |
| D-43 (ajuste da nota final) | H-805 | `/medias` (diálogo) | rotas do ajuste (acima) | CT-M8-08, `TestAjusteNotaFinal`, `TestAjusteDepoisDoUltimoFechamento`, `TestAjusteProfessorSemVinculo404`, `TestAjusteAlunoDeOutraTurma404`, `TestAjusteDisciplinaDeOutro403`, `TestAjusteCoordenacaoEAdmin403`; Vitest `AjusteNota` | ✅ |
| ADR-0017, itens 1 a 7 (M8) | H-801 a H-806 | `docs/telas/m8/` | — | seção 13 do [contrato M8](arquitetura/marcos/m8-perfil-de-avaliacao.md); revisão final do cálculo (T17) pendente | 🟨 |
| RN-05, RN-07, RN-08 (M8b) | H-8b1 a H-8b5 | `/medias`, `/boletim/:alunoId`, `/painel-performance`, `/` | `GET /turmas/{id}/medias`, `/alunos/{id}/boletim(.html)`, `/alertas`, `/painel/resumo`; `POST /turmas/{id}/fechamento` ([api.md](arquitetura/api.md)) | [ADR-0019](arquitetura/adr/0019-frequencia-por-disciplina.md), D-72 a D-78; CT-M8b-01 a 14 (seção 12 do [contrato M8b](arquitetura/marcos/m8b-frequencia-por-disciplina.md)), `TestMigracao18*`, `TestQuadroTotalUmaOrigem`, `TestBoletimHTMLFrequenciaSoPorDisciplina`, `TestPeriodoAbertoIgnoraVinculoDesativado`; CT-12 a CT-15 sem mudar valor; equivalência com a linha de base `ferramentas/equivalencia/linha-de-base-m8b-final/` (T9 e T12 aprovadas) | ✅ |
| RF-ANA-05 (M8b) | H-8b4 | `/` | `GET /turmas/{id}/alertas` | CT-M8b-04, 04b, 14 (ordem de risco, total congelada, corte em 5); D-79 C: CT-M8b-04c a 04f (nome do aluno, aviso "e mais N", aluno inativo) | ✅ |
| RNF-15 | H-003 | — | — | mecanismo pronto (`RegistrarAuditoria` na transação; `TestAuditoriaImutavel`); cobertura de chamada/avaliação/objetivo nos marcos M2–M3; no M7b vira o motor da ADR-0018 (regras 7 e 12: mínimo obrigatório na transação, cadeia de integridade, exportação e impressão de dados de aluno registradas): `TestMinimoNaoDesligavel`, `TestServicosGravamAuditoriaComOrigemEAlunos`, `TestFalhaDaAuditoriaObrigatoriaDesfazAOperacao` | ✅ |
| RF-ADM-05 | — | `/admin?aba=auditoria`, `/auditoria` | `GET/PUT /auditoria/configuracao`, `GET /auditoria`, `GET /auditoria/{id}`, `GET /auditoria/exportacao`, `GET /auditoria/verificacao`, `POST /auditoria/impressao` | M7b ([ADR-0018](arquitetura/adr/0018-motor-de-auditoria.md), D-46, D-52 a D-58; `GET /auditoria` da especificação): `TestMinimoNaoDesligavel`, `TestMinimoListaFixa`, `TestTodaRotaTemTelaEAcao`, `TestAdulteracoesDetectadas`, `TestVetoresDoCanonico`, `TestFilaEsvaziadaNaParada`, `TestMigracao15Reversivel`, `TestServicosGravamAuditoriaComOrigemEAlunos`, `TestSobrecargaCapturaAcesso` (P6); telas: MatrizAuditoria, ConsultaAuditoria, DetalheAuditoria, IntegridadeAuditoria | ✅ |
| Migração | H-601..604 | — | CLI `extrator` | CT-40..44 | ✅ |
| Autorização | H-111, H-206, H-311, H-406 | — | todas | CT-20..25; M1: `TestMatrizDeAutorizacao` (12 operações × 5 papéis); M3: `TestPermissoesObjetivos`, `TestPermissoesAvaliacao` | 🟨 (M1+M3 prontos) |
| M7 (ADR-0017) | — | — | migração 000014 e API com periodoId | TestEsquemaSemBimestre, TestMigracao14Reversivel | ✅ |
| RF-NOT-01 (M9a) | H-901 | `/turmas/:turmaId/modalidade`, `/admin?aba=perfil-avaliacao` (seção Modalidades) | `GET /turmas/{id}/modalidades`, `PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades`; `GET`/`PUT …/perfil-avaliacao` com `modalidades`, `modalidadePadrao` e pesos da mista ([api.md](arquitetura/api.md)) | [ADR-0020](arquitetura/adr/0020-avaliacao-por-prova-na-fase-1.md), D-87; CT-M9-41 (`TestModalidadePorPeriodo`, `TestModalidadeComLancamento`, `TestModalidadeNaoPermitidaEPeriodoFechado`, `TestModalidadePadraoMistaUsaPesosDoPerfil`), `TestModalidadeProfessor403`, `TestModalidadeEfetiva`, `TestModalidadePadraoEEstrutural`, `TestPerfilModalidadeEmUso`, `TestRepositorioModalidadePorPeriodo`, `TestConcorrenciaTrocaDeModalidadeContraObjetivos`; Vitest `PaginaModalidade`, `SecaoModalidades` | ✅ |
| RF-NOT-02, RF-NOT-09 (M9a) | H-902 | `/instrumentos` | `GET`/`POST /turmas/{id}/instrumentos`, `POST /turmas/{id}/instrumentos/copiar`, `PATCH /instrumentos/{id}` | `TestInstrumentoValidacao`, `TestInstrumentoCriarListarEAuditar`, `TestInstrumentoPeriodoFechado`, `TestInstrumentoEditar`, CT-M9-49 (`TestCopiarInstrumentos`), `TestInstrumentoDeOutraTurma404`, CT-M9-45 (gatilho do máximo, `TestMigracao19Restricoes`); Vitest `PaginaInstrumentos` | ✅ |
| RF-NOT-03, RF-NOT-05, RF-NOT-06 (M9a) | H-903 | `/notas` (grade aluno × instrumento) | `GET /turmas/{id}/notas`, `PUT /notas` (lote transacional e idempotente) | CT-M9-06 (`TestCTM9_06_ValidarLancamento`), CT-M9-43 (`TestLoteNotasTransacional`), CT-M9-44 (`TestPrimeiroLancamentoTravaPerfil`), CT-M9-42 (`TestLancamentoIncompativel`), `TestMediasDoLancamento`, `TestLoteNotasFormato`, `TestNotasProfessorSemVinculo404`, `TestNotasProfessorDeOutraDisciplina403`, `TestNotasCoordenacao403`, `TestNotasAlunoDeOutraTurma422`, `TestConcorrenciaLancamentoNaMesmaCelula`, `TestConcorrenciaLancamentoContraFechamento`; Vitest `PaginaNotas` (sem aritmética de nota no React) | ✅ |
| RF-NOT-04 (M9a) | H-903 | `/notas` | idem | CT-M9-04 (`TestCTM9_04_Ausencia`), CT-M9-05, CT-M9-18 (instrumento sem nenhuma nota), `TestAusenciaComPoliticaZero`; ausência e dispensa de instrumento (provisório da D-88) | ✅ |
| RF-NOT-08 (M9a) | H-904 | `/boletim/:alunoId`, `/medias` | `GET /alunos/{id}/boletim` (`memoriaNotas`) e `.html` | `TestMemoriaDoInstrumento`, `TestBoletimMemoriaPorInstrumento`, `TestBoletimMemoriaSemInstrumentoAvaliado`, `TestMemoriaMistaParcelaComAsCasasDoPerfil`, `TestBoletimParaJSONLevaModalidadesEMemoriaNotas`, CT-M9-48 | ✅ |
| RF-NOT-11, RN-12 (M9a) | H-905 | `/notas`, `/medias`, `/boletim/:alunoId` | idem | CT-M9-07, 07b, 07c, 08, 09, 11, 11b (mista com tabela, D-89 A; valores do Paraguai "a confirmar"), `TestFechamentoMista`, `TestLancamentoNaMista`, `TestFechamentoDaMistaNoServicoDeAvaliacao` | ✅ |
| RN-11 (M9a) | H-903, H-905 | `/notas`, `/medias`, `/boletim/:alunoId` | idem | CT-M9-01 a 03, 10, 10b (tabela, "a confirmar"), 14, 15 (`TestCTM9_*` no `calculo`); P6: `TestNenhumConsumidorMontaNotaAMao` | ✅ |
| RN-14 (M9a) | H-905 | `/medias`, `/boletim/:alunoId`, `/painel`, `/analise` | `GET /turmas/{id}/medias`, `/analise/*`, `/alertas` | CT-M9-12, 12b, 13, 17 (`TestCompostaComObjetivosIgualAoM8`: períodos por objetivos sem mudança); CT-M9-50 (`TestPainelEGradeDeObjetivosPorModalidade`, `TestFaixaUsadaComNotasEMista`); `TestQuadroJSONCoberturaPorModalidade` | ✅ |
| RN-05 (M9a) | H-906 | `/medias` | `POST /turmas/{id}/fechamento`, reabertura | CT-M9-16 (`TestCTM9_16_FechadoRefeitoDasPartes`), CT-M9-46, 47, 51 (`TestFechamentoPorNotas`, `TestReaberturaPorNotas`, `TestFechamentoNotasNaTransacao`), `NOTA_PENDENTE`, `MODALIDADE_INCOMPATIVEL` (`TestAvaliacaoDeObjetivosEmPeriodoPorNotas`); migração `000019`: CT-M9-40 (`TestMigracao19Reversivel`, `TestMigracao19DownRecusaDadoQuePerderia`, `TestMigracao19Restricoes`, `TestMigracao19FracaoGrande`) | ✅ |
| RNF-15 (M9a) | H-901 a H-906 | — | rotas novas no catálogo tela/ação | mínimo obrigatório com `instrumento`, `nota_lancada` e `modalidade_periodo`: `TestTelasDoM9aNoCatalogo`, `TestTodaRotaTemTelaEAcao`, `TestCelulasObrigatoriasCobremEntidades`, `TestMinimoPorEntidade`, `TestNotasInstrumentoDeOutraTurma422`; revisão de autorização e LGPD (T10) aprovada com ressalvas, tratadas em `b580b43` | ✅ |
| M9a (ADR-0020, D-39) | H-901 a H-907 | `docs/telas/m9/` | — | seção 13.1 do [contrato do M9](arquitetura/marcos/m9-avaliacao-por-prova.md); equivalência vazia salvo o alerta dependente do relógio ([D-90](produto/decisoes-pendentes.md)); revisão final do cálculo (T13) e de autorização e LGPD (T10) aprovadas com ressalvas, tratadas | ✅ |
