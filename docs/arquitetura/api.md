# API

> Derivado de: Especificação do Alcance, seções "API" e "Módulo de análise pedagógica › Endpoints". Em caso de dúvida, a especificação prevalece.

## Convenções

| Aspecto | Regra |
| --- | --- |
| Base | `/api/v1` |
| Formato | JSON nos dois sentidos, UTF-8 |
| Nomes de campo | `camelCase` em português: `objetivoTurmaId`, `dataNascimento` |
| Caminhos | `kebab-case` em português, no plural: `/dias-letivos`, `/catalogo-objetivos` |
| Identificadores | UUID; nunca sequencial exposto |
| Datas | ISO 8601: `2026-02-10` (data), `2026-02-10T08:15:00-03:00` (momento) |
| Decimais de nota | Número com 1 casa no JSON (`7.4`); nota nula é `null`, nunca `0` |
| Sessão | Cookie `HttpOnly`, `Secure`, `SameSite=Strict` |
| CSRF | Cabeçalho `X-CSRF-Token` obrigatório em `POST`/`PUT`/`PATCH`/`DELETE` |
| Idempotência | `PUT` sempre idempotente (chamada do dia, conteúdo do dia, lote de avaliações) |

## Códigos de status

| Código | Uso |
| --- | --- |
| 200 | Sucesso com corpo |
| 201 | Criado, com cabeçalho `Location` |
| 204 | Sucesso sem corpo |
| 400 | Corpo inválido, com `campos` |
| 401 | Sessão ausente ou expirada; credenciais inválidas |
| 403 | Usuário **tem** vínculo com a turma, mas não tem permissão para a ação (ex.: especialista lançando chamada) |
| 404 | Recurso inexistente **ou fora do alcance do usuário** (não revela a existência) |
| 409 | Violação de unicidade |
| 422 | Regra de negócio violada |
| 429 | Limite de requisições por IP excedido |

A diferença entre 403 e 404 é deliberada. Sem nenhum vínculo com a turma, a resposta é **404** (CT-20, CT-23). Com vínculo mas sem permissão, é **403** (CT-21, CT-22, CT-24).

## Envelope de erro

```json
{
  "erro": {
    "codigo": "ALUNO_NUMERO_DUPLICADO",
    "mensagem": "Já existe aluno com o número 7 nesta turma.",
    "campos": { "numero": "Número já utilizado" }
  }
}
```

- `codigo` em `MAIUSCULAS_COM_SUBLINHADO`, estável e documentado; o frontend decide a partir dele.
- `mensagem` em português, pronta para exibir ao usuário.
- `campos` só nos casos 400 e 409.

## Catálogo de códigos de erro

| Código | Status | Quando |
| --- | --- | --- |
| `CORPO_INVALIDO` | 400 | JSON malformado, campo desconhecido, mais de um objeto, corpo > 1 MiB ou sem `Content-Type: application/json` |
| `NAO_AUTENTICADO` | 401 | Sem sessão, sessão expirada ou encerrada |
| `CREDENCIAIS_INVALIDAS` | 401 | E-mail inexistente, conta desativada, **conta bloqueada** ou senha errada, indistinguíveis de propósito (ADR-0010); o titular é avisado do bloqueio por e-mail |
| `CSRF_INVALIDO` | 403 | Escrita sem `X-CSRF-Token` válido |
| `TROCA_SENHA_OBRIGATORIA` | 403 | Rota de negócio acessada antes da troca da senha temporária |
| `ROTA_INEXISTENTE` | 404 | Caminho inexistente em `/api/` |
| `EMAIL_EM_USO` | 409 | E-mail já cadastrado (sem distinguir maiúsculas) |
| `SENHA_FRACA` | 422 | Senha fora da política; o motivo vem em `campos.novaSenha` |
| `SENHA_ATUAL_INCORRETA` | 422 | Troca de senha com a senha atual errada |
| `TOKEN_INVALIDO` | 422 | Link de redefinição inexistente, usado ou expirado |
| `DADOS_INVALIDOS` | 400 | Validação de campos (detalhes em `campos`) |
| `SEM_PERMISSAO` | 403 | Tem vínculo com a turma (ou é rota de escola), mas a ação não é permitida ao perfil |
| `TURMA_NAO_ENCONTRADA`, `NAO_ENCONTRADO`, `DISCIPLINA_NAO_ENCONTRADA`, `ANO_LETIVO_NAO_ENCONTRADO`, `RESPONSAVEL_NAO_ENCONTRADO` | 404 | Inexistente ou fora do alcance |
| `DISCIPLINA_DUPLICADA`, `ANO_LETIVO_DUPLICADO`, `TURMA_DUPLICADA`, `ALUNO_NUMERO_DUPLICADO`, `EMAIL_RESPONSAVEL_EM_USO` | 409 | Unicidade (RN-10) |
| `PERIODOS_INVALIDOS`, `DIAS_FORA_DOS_PERIODOS`, `REGENTE_INVALIDO`, `PROFESSOR_INVALIDO`, `DISCIPLINA_REPETIDA`, `DISCIPLINA_INATIVA`, `CARGA_HORARIA_INVALIDA`, `ALUNO_INATIVO`, `DATA_FORA_DOS_PERIODOS`, `AUTO_DESATIVACAO`, `ULTIMO_ADMINISTRADOR`, `USUARIO_INATIVO` | 422 | Regras do M1 ([contrato](marcos/m1-estrutura-escolar.md)) |
| `DIA_NAO_CADASTRADO`, `DIA_NAO_LETIVO`, `DATA_FUTURA`, `AULA_INEXISTENTE`, `ALUNO_FORA_DA_CHAMADA`, `DISCIPLINA_FORA_DA_TURMA`, `TURMA_COM_REGENTE`, `AULA_EXTRA_DESATIVADA`, `LIMITE_DE_AULAS`, `AULA_DA_GRADE`, `AULA_COM_REGISTRO` | 422 | Regras do M2 ([contrato](marcos/m2-chamada-e-conteudo.md)) |
| `OBJETIVO_NAO_ENCONTRADO`, `FECHAMENTO_NAO_ENCONTRADO` | 404 | Objetivo ou fechamento inexistente ou fora do alcance (M3) |
| `OBJETIVO_FORA_DA_TURMA`, `ALUNO_FORA_DA_TURMA`, `PERIODO_FECHADO`, `PERIODO_JA_FECHADO`, `NAV_PENDENTE` | 422 | Regras do M3 ([contrato](marcos/m3-objetivos-e-avaliacao.md)) |
| `ANEXO_NAO_ENCONTRADO`, `MINIATURA_NAO_DISPONIVEL` | 404 | Anexo inexistente, excluído ou fora do alcance; miniatura não gerada (M4) |
| `SEM_PERMISSAO_EXCLUIR` | 403 | Usuário não é o autor nem tem perfil que permite exclusão de qualquer anexo (M4) |
| `TIPO_NAO_PERMITIDO` | 415 | MIME detectado (magic bytes) não está na lista de tipos aceitos (M4) |
| `TAMANHO_EXCEDIDO` | 413 | Arquivo acima do limite da categoria (imagem ≤ 10 MB, documento ≤ 20 MB) (M4) |
| `CATEGORIA_INVALIDA` | 400 | Categoria não permitida para o tipo de vínculo do upload (M4) |
| `MUITAS_REQUISICOES` | 429 | Limite por IP nas rotas sem sessão |
| `BOLETIM_ALUNO_NAO_ENCONTRADO` | 404 | Aluno inexistente ou fora do alcance ao buscar boletim (M5) |
| `QUADRO_TURMA_NAO_ENCONTRADA` | 404 | Turma inexistente ou fora do alcance ao buscar quadro de médias (M5) |
| `ALERTA_TURMA_NAO_ENCONTRADA` | 404 | Turma inexistente ou fora do alcance ao buscar alertas (M5) |
| `ANALISE_DISCIPLINA_FORA_DA_TURMA` | 422 | `disciplinaId` não pertence à turma indicada em G3 (M5) |
| `PERFIL_NAO_ENCONTRADO` | 404 | O ano letivo da turma não tem perfil de avaliação (M8) |
| `AJUSTE_NAO_ENCONTRADO` | 404 | `DELETE` do ajuste da nota final sem ajuste gravado (M8) |
| `PERFIL_DESATUALIZADO` | 409 | `PUT` do perfil com `versao` diferente da gravada: outra pessoa alterou antes (M8) |
| `PERFIL_INVALIDO` | 422 | O perfil efetivo da turma não passa na validação; o fechamento do período é recusado antes de gravar (M8) |
| `PERFIL_TRAVADO` | 422 | Mudança de item estrutural depois da primeira avaliação do ano; `campos` traz cada item recusado (M8) |
| `FAIXAS_DE_SERIE_SOBREPOSTAS` | 422 | Dois ajustes por série cobrem a mesma série (M8) |
| `TURMAS_SEM_SERIE` | 422 | Há turma ativa do ano sem série e o perfil tem ajuste por série (M8) |
| `MODELO_INVALIDO` | 422 | Código de modelo de perfil desconhecido em `POST /anos-letivos` (M8) |
| `PERIODO_EM_USO` | 422 | Período com objetivo, dia letivo ou fechamento não pode ser removido (M8) |
| `SERIE_OBRIGATORIA`, `SERIE_TRAVADA` | 422 | Série da turma: obrigatória com ajuste por série; não troca de faixa com o perfil travado (M8) |
| `AJUSTE_DESLIGADO` | 422 | O perfil efetivo da turma não permite ajuste da nota final (M8) |
| `SEM_NOTA_CALCULADA` | 422 | A nota calculada é nula ("—"): não há o que ajustar (M8, D-62) |
| `AJUSTE_FORA_DO_LIMITE` | 422 | A nota ajustada fica fora do intervalo do perfil (ou da escala); a mensagem traz o intervalo (M8) |
| `PERIODO_FINAL_FECHADO` | 422 | O último período da disciplina está fechado: o ajuste não se altera (M8) |
| `AJUSTE_FORA_DA_REGRA` | 422 | Fechamento do último período com ajuste da nota final fora da regra atual; `campos` traz `alunos.<id>` (M8, D-61) |
| `ANALISE_PERIODO_INVALIDO` | 422 | `periodoId` não pertence ao ano letivo da turma (M5) |
| `INSTRUMENTO_NAO_ENCONTRADO` | 404 | Instrumento inexistente ou fora do alcance: o mesmo 404 nos dois casos (M9a) |
| `MODALIDADE_NAO_PERMITIDA`, `MODALIDADE_COM_LANCAMENTO`, `MODALIDADE_INCOMPATIVEL`, `MODALIDADE_EM_USO` | 422 | Modalidade fora das permitidas do perfil; período que já tem lançamento (`campos: periodos.N.modalidade`); rota de outra modalidade (grade de notas em período por objetivos e `PUT /avaliacoes` em período por notas); retirar do perfil uma modalidade em uso (`campos: modalidades.permitidas`) (M9a) |
| `NOTA_ACIMA_DO_MAXIMO`, `INSTRUMENTO_FORA_DO_CONTEXTO`, `DATA_FORA_DO_PERIODO`, `TIPO_COM_NOTAS`, `NOTA_PENDENTE` | 422 | Nota acima do máximo do instrumento (o limite vem no texto do campo: "O máximo deste instrumento é 10,0"; `campos: alteracoes.N.valor`, ou `alunos.<id>` ao reduzir o máximo); instrumento de outro vínculo, de outro período ou desativado; data fora do período; troca de tipo com nota lançada; fechamento com aluno sem nota, ausência nem dispensa (M9a) |
| `RECUPERACAO_DESLIGADA`, `RECUPERACAO_NAO_APLICAVEL`, `EXAME_DESLIGADO`, `PERIODOS_ABERTOS`, `EXAME_NAO_APLICAVEL`, `OPORTUNIDADE_INVALIDA` | 422 | Recuperação: forma `nenhuma` no perfil; aluno acima da aprovação com a elegibilidade `abaixo_da_aprovacao` (D-95, `campos: alteracoes.N.alunoId`). Exame: 0 oportunidades no perfil que decide a linha; período da disciplina aberto; aluno fora de `elegivelEm`; oportunidade acima do máximo (M9b) |
| `TURMA_INATIVA` | 403 | Escrita em turma desativada por quem não é da administração (M9a) |
| `BOLETIM_PDF_FALHOU` | 500 | Erro na renderização do template HTML do boletim; detalhe só no log (M5) |
| `ERRO_INTERNO` | 500 | Falha inesperada; o detalhe só vai para o log |

Ao criar um código novo, acrescente-o aqui.

## Listas paginadas (ADR-0013)

Listas que crescem sem limite respondem em páginas, com o envelope:

```json
{ "itens": [ ... ], "total": 28, "pagina": 2, "tamanhoPagina": 25 }
```

- Parâmetros: `?pagina=` (a partir de 1) e `?tamanhoPagina=` (padrão 25, máximo 100; acima disso vale 100). Valor não numérico ou menor que 1 → 400 `CORPO_INVALIDO` com o campo.
- Página além do fim → `itens: []`, com o `total` real.
- Paginadas no servidor: `GET /usuarios` (com `?busca=`, que procura no nome sem distinguir maiúsculas nem acentos e no e-mail) e `GET /turmas`.
- Alunos da turma e dias letivos do período chegam inteiros (são limitados por natureza) e a interface pagina a lista. As grades (chamada, avaliação) nunca são paginadas.

## Endpoints da Fase 1

✅ = implementado. O contrato detalhado do M1 (corpos, respostas, permissões e códigos de erro) está em [marcos/m1-estrutura-escolar.md](marcos/m1-estrutura-escolar.md).

| Método e caminho | Função | Requisitos |
| --- | --- | --- |
| `POST /sessao` ✅ | Autentica e cria a sessão. Corpo `{email, senha}` → `{usuario, csrf}` + cookie | RF-AUT-01 |
| `DELETE /sessao` ✅ | Encerra a sessão (CSRF) → 204 | RF-AUT-02 |
| `POST /senha/recuperacao` ✅ | Envia o link de recuperação. Corpo `{email}` → sempre 202 | RF-AUT-03 |
| `POST /senha/redefinicao` ✅ | Redefine a senha com o token. Corpo `{token, novaSenha}` → 204 | RF-AUT-03 |
| `POST /senha/troca` ✅ | Troca a própria senha (CSRF). Corpo `{senhaAtual, novaSenha}` → 204 | RF-AUT-04 |
| `GET /eu` ✅ | `{usuario, csrf, turmas}`; turmas no formato resumo `{id, nome, anoLetivo, organizacao, regente, gerir, disciplinas: [{id, nome}]}` (M1; `gerir` diz se o usuário cadastra alunos, responsáveis e calendário da turma, ADR-0014); vazias enquanto a troca de senha for obrigatória | — |
| `GET /saude` ✅ (fora de `/api/v1`) | Verificação de saúde (consulta o banco) | RNF-04 |
| `GET /turmas` ✅ | Turmas visíveis ao usuário, paginadas; `?anoLetivoId=`. Cada turma traz `organizacao` (`unidocente` ou `por_disciplina`), `regente` (nulo na turma por disciplina) e `gerir` | Regras de acesso 1, ADR-0013, ADR-0014 |
| `GET /turmas/{id}` ✅ | Turma com disciplinas e professores | RF-TUR-01, 02 |
| `GET /turmas/{id}/alunos` ✅ | Alunos ativos; `?incluirInativos=true` | RF-TUR-03 |
| `POST /turmas/{id}/alunos` ✅ | Cadastra aluno | RF-TUR-03 |
| `PATCH /alunos/{id}` ✅ | Altera aluno | RF-TUR-04 |
| `DELETE /alunos/{id}` ✅ | **Desativa** aluno | RF-TUR-05 |
| `GET /alunos/{id}/responsaveis` ✅ | Responsáveis do aluno (contatos só para regente, coordenação e admin) | D-07 |
| `POST /alunos/{id}/responsaveis` ✅ | Cadastra um responsável ou vincula um existente | D-07 |
| `PATCH /alunos/{id}/responsaveis/{responsavelId}` ✅ | Altera dados do responsável | D-07 |
| `DELETE /alunos/{id}/responsaveis/{responsavelId}` ✅ | Desfaz o vínculo (o responsável é desativado se ficar sem alunos) | D-07 |
| `GET /turmas/{id}/dias-letivos` ✅ | Calendário; `?periodo=` | RF-CAL-04 |
| `POST /turmas/{id}/dias-letivos` ✅ | Cadastra datas, individual ou em lote | RF-CAL-02, 03 |
| `GET /turmas/{id}/chamada/{data}` ✅ | Chamada de uma data: alunos e aulas do dia, com marcações, totais e conteúdo | RF-CHA-01, ADR-0015 |
| `PUT /turmas/{id}/chamada/{data}?aula=N` ✅ | Grava marcações da aula (idempotente, transacional; `aula` padrão 1) | RF-CHA-01..05, CT-31, CT-33..35 |
| `POST /turmas/{id}/chamada/{data}/aulas-extras` ✅ | Cria aula extra fora da grade, se a escola permite | D-25 |
| `DELETE /turmas/{id}/chamada/{data}/aulas/{ordem}` ✅ | Exclui a aula extra ainda vazia | D-25 |
| `GET /turmas/{id}/chamada?mes=AAAA-MM&disciplinaId=` ✅ | Grade mensal aluno × aula com totais | RF-CHA-06 |
| `GET /turmas/{id}/conteudos?periodo=&busca=&disciplinaId=` ✅ | Conteúdo do período (bimestre no modelo Brasil), com busca | RF-CON-02, 03 |
| `PUT /turmas/{id}/conteudos/{data}?aula=N` ✅ | Grava o conteúdo da aula (recusa se `aplicado = true`) | RF-CON-01, 03, D-178 |
| `PATCH /turmas/{id}/conteudos/{data}/{ordem}/aplicar` ✅ | Marca conteúdo como aplicado (idempotente, 204) | D-178 |
| `GET/PUT /turmas/{id}/grade-horaria` ✅ | Grade horária semanal da turma por disciplina | D-24, ADR-0015 |
| `GET /turmas/{id}/objetivos` | Objetivos por `?disciplina=` e `?periodo=` | RF-OBJ-02 |
| `POST /turmas/{id}/objetivos` | Cria um ou vários objetivos | RF-OBJ-01, 06 |
| `PATCH /objetivos/{id}` | Altera descrição, referência ou ordem | RF-OBJ-03, 04 |
| `DELETE /objetivos/{id}` | **Desativa** objetivo | RF-OBJ-05 |
| `GET /turmas/{id}/avaliacoes` | Grade do período e da disciplina | RF-AVA-02 |
| `PUT /avaliacoes` | Grava avaliações em lote (transacional) | RF-AVA-01, 03, 04 |
| `GET /turmas/{id}/modalidades?disciplinaId=` | Modalidade de cada período da disciplina (`objetivos`, `notas` ou `mista`), com pesos, origem e o que pode mudar. Ver [M9a](#avaliação-por-notas-m9a) | RF-NOT-01 |
| `PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades` | Define a modalidade e os pesos da mista por período (idempotente). Só coordenação e administração | RF-NOT-01 |
| `GET /turmas/{id}/instrumentos?disciplinaId=&periodoId=&incluirInativos=` | Instrumentos do período, com totais, escala do perfil e fechamento | RF-NOT-02 |
| `POST /turmas/{id}/instrumentos` | Cadastra instrumento (201) | RF-NOT-02 |
| `PATCH /instrumentos/{id}` | Altera, desativa ou reativa o instrumento | RF-NOT-02 |
| `POST /turmas/{id}/instrumentos/copiar` | Copia os instrumentos ativos de outro período ou turma (201) | RF-NOT-02 |
| `GET /turmas/{id}/notas?disciplinaId=&periodoId=` | Grade aluno × instrumento, com a memória de cálculo | RF-NOT-03, 05, 08 |
| `PUT /notas` | Lança notas, ausências e dispensas em lote (transacional e idempotente) | RF-NOT-03, 04, 06 |
| `GET /turmas/{id}/exames?disciplinaId=` | Exames da disciplina e os alunos que os fazem (M9b) | RF-NOT-12 |
| `PUT /exames` | Lança notas e ausências do exame final em lote (transacional e idempotente, M9b) | RF-NOT-12 |
| `POST /turmas/{id}/fechamento` | Fecha a disciplina no período | RN-05 |
| `GET /turmas/{id}/medias` | Quadro aluno × disciplina × período com média anual e resultado. Ver [contrato M5](marcos/m5-medias-boletim.md#51-get-turmasidmedias) | RF-BOL-03 |
| `GET /turmas/{id}/alunos/{alunoId}/boletim` | Boletim individual em JSON | RF-BOL-04 |
| `GET /turmas/{id}/alunos/{alunoId}/boletim.html` | Boletim para impressão/PDF (`Content-Disposition: attachment`). Download registrado em auditoria | RF-BOL-04 |
| `GET /turmas/{id}/alertas` | Alertas ativos (conteúdo não aplicado, freq. em risco, cobertura baixa, registro em atraso). Ver [contrato M5](marcos/m5-medias-boletim.md#54-get-turmasidalerias). **D-178:** `conteudo_nao_aplicado` substitui `objetivo_critico`. **D-79 C:** o item `frequencia_em_risco` leva `aluno` (`{id, numero, nome}`) e `frequencia` (texto decimal, `"59.5"`), e o topo leva `frequenciaEmRiscoForaDaLista` (inteiro: alunos com frequência em risco que o corte em 5 deixou de fora; 0 sem corte). Nos outros tipos, `aluno` e `frequencia` vão `null`. Sem vínculo na turma, 404 | RF-ANA-05, D-178 |
| `GET /analise/matriz` | Matriz objetivo × aluno com taxa de êxito — G3. Params: `turmaId`, `disciplinaId`, `periodoId` | RF-ANA-01 |
| `GET /analise/cobertura` | Cobertura do período por disciplina — G6. Params: `turmaId`, `periodoId` | RF-ANA-01 |
| `POST /anexos` | Envia arquivo (`multipart/form-data`) | RF-ANX-01, 02 |
| `GET /anexos` | Lista por `?escopo=&referenciaId=` | RF-ANX-03 |
| `GET /anexos/{id}/conteudo` | Baixa o arquivo (`Content-Disposition: attachment`) | RF-ANX-04 |
| `GET /anexos/{id}/miniatura` | Miniatura de 320 px | RF-ANX-03 |
| `DELETE /anexos/{id}` | Exclui o anexo (lógico, 30 dias) | RF-ANX-05 |
| `GET /painel/pendencias` ✅ | Aulas sem chamada ou sem conteúdo, paginadas | RF-REL-01, RF-CHA-07 |
| `GET/POST/PATCH /usuarios` ✅ | Administração de contas; `GET` paginado com `?busca=` e `?incluirInativos=true` | RF-ADM-01, ADR-0013 |
| `GET/POST/PATCH /disciplinas` ✅ | Catálogo de disciplinas | RF-ADM-02 |
| `GET/PUT /escola` ✅ | Dados institucionais da escola (nome, CNPJ, endereço, aula extra). Os critérios de avaliação saíram no M8 (migração 000017) e são do perfil do ano; um `PUT` com `mediaMinima` ou outro campo removido é 400 | RF-ADM-03 |
| `GET/POST /anos-letivos` ✅ | Ano letivo e períodos (2 a 6; bimestres no modelo Brasil). Cada período traz `peso` (número). O `POST` aceita `modelo` e cria o perfil de avaliação na mesma transação | RF-CAL-01, M8 |
| `GET /modelos-perfil-avaliacao` ✅ | `[{codigo, nome, aConfirmar}]`. Só administração | M8 (10.1) |
| `GET /anos-letivos/{id}/perfil-avaliacao` ✅ | Perfil de avaliação do ano, com ajustes por série, `camposTravados` e `alcance`. Administração e coordenação; professor 403 | M8 (10.2) |
| `PUT /anos-letivos/{id}/perfil-avaliacao` ✅ | Grava o perfil e os ajustes por série (uma transação, uma `versao`). Só administração. `versao` obrigatória | M8 (10.2) |
| `PUT /turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final` ✅ | Lança ou altera o ajuste da nota final (CSRF). Corpo `{nota, justificativa}` → 200 com a célula da disciplina (formato do quadro). Só o professor da disciplina | M8 (10.6), D-43 |
| `DELETE /turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final` ✅ | Retira o ajuste (CSRF) → 204 | M8 (10.6), D-43 |
| `POST /turmas`, `PATCH /turmas/{id}` ✅ | Turma e vínculos. Corpo com `organizacao` (padrão `unidocente`) e `regenteId` (obrigatório com regente, proibido por disciplina → 422 `REGENTE_INVALIDO`) | RF-TUR-01, 02, ADR-0014 |

## Perfil de avaliação e ajuste da nota final (M8)

Contrato: [m8-perfil-de-avaliacao.md](marcos/m8-perfil-de-avaliacao.md) (seções 7, 8 e 10). Ordem real das conferências no ajuste: o transporte decodifica o corpo e os ids do caminho (400 `CORPO_INVALIDO`; id malformado, 404); no serviço, vínculo com a turma (**404**), poder de ajustar (403 `SEM_PERMISSAO`), disciplina e aluno (404), campos (400 `DADOS_INVALIDOS`), último período (422), aluno ativo (422) e o cálculo (422; só as casas a mais da nota saem como 400, no meio das regras). O perfil do usuário vem sempre da sessão.

**Quem pode:**

| Rota | Administração | Coordenação | Professor |
| --- | --- | --- | --- |
| `GET /modelos-perfil-avaliacao` | sim | 403 | 403 |
| `GET …/perfil-avaliacao` | sim | sim | 403 |
| `PUT …/perfil-avaliacao` | sim | 403 | 403 |
| `PUT`/`DELETE …/ajuste-nota-final` | 403 | 403 | só o professor da disciplina; sem vínculo com a turma, **404**; com vínculo e sem a disciplina, 403 |

**Quem vê a justificativa no quadro (D-65 B, 2026-11-15).** Em `GET /turmas/{id}/medias` e na resposta do `PUT`, `ajuste.justificativa` só traz o texto para o professor da disciplina (o mesmo vínculo do ajuste, mesmo depois do fechamento do período), a coordenação e a administração. Para os demais (por exemplo, a professora de Português vendo a Matemática da mesma turma), o campo **continua presente e vem `null`**; a marca "ajustada", `nota`, `notaCalculadaNoAjuste`, `valido`, `ajustadoPor` e `ajustadoEm` não mudam. A regra segue o **vínculo atual**, não a autoria: o professor substituído deixa de ver o texto que escreveu, e o substituto vê o do antecessor. **Boletim (D-68 B, 2026-11-15):** `GET …/boletim` (JSON, que alimenta a tela e a memória de cálculo) segue a mesma regra por disciplina: `disciplinas[].ajuste.justificativa` vem `null` (campo presente) para quem não vê o texto no quadro, com o resto do ajuste igual. `GET …/boletim.html`, entregue à família, **não** segue a regra: traz o texto a quem pode imprimir, e a impressão fica na auditoria (`boletim`, `exportacao`).

**Corpo do ajuste:** `{ "nota": "7.0", "justificativa": "…" }`. `nota` obrigatória, texto decimal (número JSON também vale), com no máximo as casas do perfil; `""`, `"null"` e texto que não é número dão 400 `DADOS_INVALIDOS` em `campos.nota`; `justificativa` de 1 a 500 caracteres, sem só espaços. Campo desconhecido → 400 `CORPO_INVALIDO`. O `PUT` repetido com o mesmo conteúdo é idempotente: não grava nem audita. A resposta é a célula da disciplina no formato do quadro (`id` é o da disciplina):

```json
{
  "id": "…", "nome": "Matemática", "notas": ["5", null, null, null], "mediaAnual": "6", "faltasAnuais": 0,
  "frequenciaAnual": null, "resultado": "em_curso",
  "mediaCalculada": "5", "conceitoFinal": "", "abaixoNota": false, "abaixoFrequencia": false,
  "ajuste": { "nota": "6", "notaCalculadaNoAjuste": "5", "justificativa": "…",
              "ajustadoPor": {"id": "…", "nome": "Prof"}, "ajustadoEm": "2026-03-09T10:00:00-03:00", "valido": true },
  "podeAjustar": { "minimo": "4", "maximo": "6" }
}
```

**Campos aditivos (10.7).** Os campos que já existiam não mudaram de valor nem de forma (a equivalência com a base do M7b o confere). Os campos novos de **nota de aluno** saem como **texto decimal**, como os vizinhos (`mediaCalculada`, `ajuste.nota`, `ajuste.notaCalculadaNoAjuste`, `podeAjustar`, os valores de `memoriaCalculo`). O bloco `perfil` e a rota do perfil são configuração e usam **número** JSON.

| Resposta | Campos novos |
| --- | --- |
| `GET /turmas/{id}/medias` | `perfil` (bloco do perfil efetivo) e, em cada disciplina da célula: `conceitos` (por período; só com expressão que não é só número), `mediaCalculada`, `conceitoFinal`, `abaixoNota`, `abaixoFrequencia` (só no resultado `promovido`), `ajuste` e `podeAjustar` (nulo para quem não ajusta, com o ajuste desligado, com o aluno inativo ou com o último período fechado). `resultado` continua sendo o texto da situação (`promovido` é um valor novo) |
| `GET /turmas/{id}/alunos/{alunoId}/boletim` | `perfil`, `memoriaCalculo` (do perfil que decidiu a linha: versão, escala, conversão com as faixas, critérios, forma da média final, base e nota de aprovação) e, por disciplina, os mesmos campos da célula do quadro (`ajuste` sem `podeAjustar`, com `justificativa` `null` para quem não a vê no quadro, D-68 B), `faixasUsadas` (por período, o índice da faixa da conversão por tabela) e `memoriaCalculo` quando o perfil da disciplina difere do do topo |
| `GET /turmas/{id}/alunos/{alunoId}/boletim.html` | Com ajuste do professor na turma do aluno, o bloco "Memória de cálculo" lista o perfil, os critérios e, para cada ajuste, "nota calculada 5,0; ajustada pelo professor para 6,0; justificativa: …". Sem ajuste, o HTML é igual ao de antes do M8 |
| `GET /turmas/{id}/avaliacoes` | `perfil` (o perfil do período: o instantâneo do fechamento, se fechado; o atual, se aberto) |
| `GET /painel/resumo` | `perfil` |
| `GET /anos-letivos` | `peso` em cada período |

**Frequência por disciplina e total (M8b, [contrato](marcos/m8b-frequencia-por-disciplina.md#9-api)).** Frequência e faltas de aluno seguem como **texto decimal** (`"87.5"`) ou `null` sem aula dada, nunca `0`. O resultado e `abaixoFrequencia` saem da **frequência total** do aluno (todas as aulas de todas as disciplinas, D-75 A); a da disciplina é informativa (D-72 B). Ambas congelam no fechamento (D-73 B).

| Resposta | Campo | Situação | Sentido |
| --- | --- | --- | --- |
| `GET /turmas/{id}/medias` | `alunos[].disciplinas[].frequenciaAnual` | Sentido muda | Frequência do aluno **na disciplina** (aulas da disciplina mais as da turma); `null` sem aula dada. Turma com regente: o valor de antes |
| | `alunos[].disciplinas[].faltasAnuais` | Sentido muda | Faltas (`F` + `FJ`) na disciplina |
| | `alunos[].disciplinas[].faltasJustificadasAnuais` | Novo | `FJ` na disciplina |
| | `alunos[].disciplinas[].resultado`, `abaixoFrequencia` | Sentido explicitado | Decididos pela total; o valor não muda |
| | `alunos[].frequenciaTotal` | Novo | Frequência total anual do aluno (`null` sem aula) |
| | `alunos[].faltasTotais`, `alunos[].faltasJustificadasTotais` | Novos | Faltas de todas as aulas da turma no ano |
| `GET /turmas/{id}/alunos/{alunoId}/boletim` | `disciplinas[].faltas[]` | Sentido muda | Faltas da disciplina por período |
| | `disciplinas[].frequenciaAnual`, `faltasAnuais`, `faltasJustificadasAnuais` | Novos | Da disciplina; a soma é do servidor, e a tela só exibe |
| | `frequenciaAnual`, `faltasAnuais`, `faltasJustificadasAnuais` (topo) | Sentido explicitado | **Total** do aluno, congelada onde houver fechamento |
| | `frequenciaPorDisciplina` | Novo | `true` na turma por disciplina: a tela mostra a coluna "Frequência" (D-78, provisório) |
| `GET /turmas/{id}/alertas` | ordem dos `frequencia_em_risco` | Muda a ordem | Do mais em risco para o menos (D-74 A); fonte: a frequência total. Mesma forma |
| `GET /painel/resumo` | `frequencia` | Sentido explicitado | Total do período, congelada onde houver fechamento |

O bloco `perfil` tem: `versao`, `escala` (`minima`, `maxima`, `casasDecimais`), `notaAprovacao`, `baseAprovacao`, `frequenciaMinima`, `expressao`, `conceitos` (`notaDe`, `rotulo`), `mediaFinal`, `ajusteNotaFinal` e `quantidadePeriodos`. A tela só o exibe: nenhuma conta de nota sai dele.

**Auditoria.** `PUT`/`DELETE …/ajuste-nota-final` → tela `quadro_medias.ajuste`, entidade `nota_final_ajuste`, no mínimo obrigatório (cadastro, alteração e exclusão, com `{nota, notaCalculada, justificativa, ajustadoPor}` e o aluno em `alunos_ids`). `GET`/`PUT …/perfil-avaliacao` → tela `admin.perfil_avaliacao` (o `PUT` no mínimo). Ver o [catálogo do M7b](marcos/m7b-motor-de-auditoria.md).

Endpoints de fases posteriores: `/catalogo-objetivos`, `/turmas/{id}/objetivos/copiar`, `/turmas/{id}/boletins.pdf`, `/relatorios/*`, `/analise/*`. O catálogo completo está na especificação.

## Avaliação por notas (M9a)

Contrato: [m9-avaliacao-por-prova.md](marcos/m9-avaliacao-por-prova.md) (seções 7 a 9) e a ADR-0020. Notas de aluno, valores lançados, pesos, máximos e médias saem como **texto decimal** (`"8.5"`), nunca `0` no lugar de `null`; a entrada aceita texto decimal ou número JSON lido sem ponto flutuante, e `""` dá 400. O perfil vem da sessão. Toda escrita exige CSRF. Recurso fora do alcance dá **404** (antes de qualquer outra conferência); com vínculo e sem permissão, **403**.

| Rota | Tela de auditoria (ação) | Administração | Coordenação | Professor da disciplina | Professor da turma sem a disciplina | Sem vínculo, instrutor |
| --- | --- | --- | --- | --- | --- | --- |
| `GET /turmas/{id}/modalidades` | `turmas.modalidade` (acesso) | sim | sim | sim | sim | 404 |
| `PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades` | `turmas.modalidade` (cadastro, alteração; mínimo) | sim | sim | 403 (D-87, provisório) | 403 | 404 |
| `GET /turmas/{id}/instrumentos` | `instrumentos` (acesso) | sim | sim | sim | sim | 404 |
| `POST /turmas/{id}/instrumentos` | `instrumentos` (cadastro; mínimo) | sim | 403 | sim | 403 | 404 |
| `PATCH /instrumentos/{id}` | `instrumentos` (alteração, exclusão; mínimo) | sim | 403 | sim | 403 | 404 |
| `POST /turmas/{id}/instrumentos/copiar` | `instrumentos` (cadastro; mínimo) | sim | 403 | sim, só de origem em que lança | 403 | 404 |
| `GET /turmas/{id}/notas` | `notas.grade` (acesso) | sim | sim | sim | sim | 404 |
| `PUT /notas` | `notas.grade` (cadastro, alteração, exclusão; mínimo) | sim | 403 | sim | 403 | 404 |

A matriz de `notas.grade` é `LOOOO-` (e não a `L-O-O-` da 8.2 do contrato, que a T14 corrige): a nota nova é cadastro, a alterada é alteração e a limpa é exclusão, e as três são do mínimo obrigatório (ADR-0018, item 3). `turmas.modalidade` é `DOO-L-`; `instrumentos`, `DOOOL-`. Os registros de nota levam o aluno em `alunos_ids`.

**`GET /turmas/{id}/modalidades?disciplinaId=`** (obrigatório) → `{ disciplina: {id, nome}, permitidas: [...], padrao, periodos: [{ periodoId, numero, modalidade, pesos, origem, fechado, temLancamento, podeAlterarModalidade, podeAlterarPesos }] }`. `pesos` é `null` fora da mista, ou `{objetivos, notas}` em texto. `origem` é `padrao` (sem linha: vale o padrão do perfil) ou `definida`. `temLancamento` reflete os lançamentos também no período fechado.

**`PUT …/modalidades`**, corpo `{ periodos: [{ periodoId, modalidade, pesos? }] }` (`pesos` obrigatório na mista, proibido fora dela; 0,01 a 0,99, duas casas, soma 1). Só os períodos listados mudam, numa transação; o mesmo valor não grava nem audita. → 200 com o corpo do `GET`. Erros: 400 `DADOS_INVALIDOS` (`campos: periodos.N.pesos`); 403 `SEM_PERMISSAO`; 404 `TURMA_NAO_ENCONTRADA`, `DISCIPLINA_NAO_ENCONTRADA`, `PERIODO_NAO_ENCONTRADO`; 422 `MODALIDADE_NAO_PERMITIDA`, `MODALIDADE_COM_LANCAMENTO` (`campos: periodos.N.modalidade`), `PERIODO_FECHADO`.

**`GET /turmas/{id}/instrumentos?disciplinaId=&periodoId=&incluirInativos=`** → `{ modalidade, fechado, fechamento, perfil, instrumentos }`:
- `fechamento` é `null` no período aberto, ou o do fechamento (`id`, `situacao`, `fechadoPor`, `fechadoEm`); `fechado` continua ao lado;
- `perfil` é `{ escala: { minima, maxima, casasDecimais } }`, a escala do perfil do período (o máximo padrão do formulário);
- cada instrumento: `id`, `tipo`, `referencia`, `descricao`, `data` (`AAAA-MM-DD`), `peso`, `valorMaximo`, `politicaAusencia` (`zero` ou `fora`), `ativo`, `totais` (`lancados`, `ausentes`, `dispensados`, `pendentes`) e `aplicado` (algum aluno tem nota nele; senão o instrumento fica fora do cálculo).

**`POST /turmas/{id}/instrumentos`**, corpo `{ disciplinaId, periodoId, tipo, referencia, descricao, peso, valorMaximo, data, politicaAusencia }` → 201 com o instrumento (sem `totais` nem `aplicado`).

**`PATCH /instrumentos/{id}`**: qualquer subconjunto de `tipo`, `referencia`, `descricao`, `peso`, `valorMaximo`, `data`, `politicaAusencia` e `ativo` → 200 com o instrumento e `mediasAfetadas` **no mesmo objeto** (`true` se peso, máximo ou política mudaram: a tela recarrega a grade).

**`POST /turmas/{id}/instrumentos/copiar`**, corpo `{ origem: {turmaId, disciplinaId, periodoId}, destino: {disciplinaId, periodoId} }` (a turma de destino é a do caminho) → 201 `{ instrumentos: [...] }`, na ordem da origem; copia só os ativos.

Erros dos instrumentos: 400 `DADOS_INVALIDOS`; 403 `SEM_PERMISSAO`, `TURMA_INATIVA`; 404 `INSTRUMENTO_NAO_ENCONTRADO`, `TURMA_NAO_ENCONTRADA`, `DISCIPLINA_NAO_ENCONTRADA`, `PERIODO_NAO_ENCONTRADO`; 422 `DATA_FORA_DO_PERIODO`, `PERIODO_FECHADO`, `MODALIDADE_INCOMPATIVEL`, `NOTA_ACIMA_DO_MAXIMO` (`campos: alunos.<id>`, sem nome), `TIPO_COM_NOTAS`.

**`GET /turmas/{id}/notas?disciplinaId=&periodoId=`** (nunca paginada) → `{ disciplina, periodo: {id, numero}, composicao: {modalidade, pesos}, fechamento, perfil, instrumentos, alunos, lancamentos, mediasPorAluno, mediaPorInstrumento }`:
- `perfil` é o bloco do M8 (instantâneo do fechamento, se fechado) **mais `conversao`** (`proporcional` ou `tabela`: a forma da conversão do percentual em nota);
- `instrumentos[]`: os campos acima, sem `ativo`, `totais` e `aplicado`; `alunos[]`: `id`, `numero`, `nome`, `ativo`;
- `lancamentos[]`: só os pares com nota, ausência ou dispensa (o par que falta é pendente), `{ instrumentoId, alunoId, valor, ausente, dispensado }`. **Ausente e dispensado vêm com `valor: null` e o booleano verdadeiro.**
- `mediasPorAluno[]` (só alunos ativos): `alunoId`, `nota` e `percentual` (do período composto; `null` = "—"), `conceito`, `parcelaObjetivos` (só na mista: `nota`, `atingidos`, `avaliados`, `cadastrados`; senão `null`), `parcelaNotas` (`nota`, `percentual`; `null` por objetivos), `instrumentosAvaliados`, **`instrumentosAplicados`** (o total do "3 de 4"), `instrumentosPendentes`, `ausencias`, `dispensas`, `composicaoReduzida`, `faixaUsada`, `memoria[]` (`instrumentoId`, `situacao` = `avaliado`, `ausente_zero`, `ausente_fora`, `dispensado`, `pendente` ou `nao_aplicado`; `percentual`, `peso`, `entra`);
- `mediaPorInstrumento[]`: `instrumentoId`, `media`, `lancados`, `ausentes`, `dispensados`, `pendentes`, `aplicado`.

Tudo o que é número derivado vem do pacote `calculo`; a tela só mostra. Período por `objetivos`: 422 `MODALIDADE_INCOMPATIVEL`.

**`PUT /notas`**, corpo `{ turmaId, disciplinaId, periodoId, alteracoes: [{ instrumentoId, alunoId, valor? | ausente? | dispensado? }] }`:
- cada item tem **no máximo uma** situação: `valor` (texto ou número), `ausente: true` ou `dispensado: true`;
- `"valor": null` (ou nenhuma situação) **limpa** a célula (volta a pendente), com os dois booleanos falsos;
- até 2.000 itens; o mesmo par duas vezes no lote é 400;
- **transacional** (um item inválido: nada é gravado nem auditado) e **idempotente** (o mesmo valor não grava nem audita);
- trava o perfil no primeiro lançamento do ano.

→ 200 `{ mediasPorAluno, mediaPorInstrumento }`, dos afetados (a turma toda quando um instrumento passa a ter, ou deixa de ter, nota de algum aluno: a ausência com política `zero` dos outros muda). Erros: 400 `DADOS_INVALIDOS` (`campos: alteracoes.N.valor`; lista vazia ou acima do limite; mais de uma situação; valor negativo, com mais de duas casas, vazio ou que não é número; par repetido); 403 `SEM_PERMISSAO`, `TURMA_INATIVA`; 404; 422 `NOTA_ACIMA_DO_MAXIMO` (`campos: alteracoes.N.valor`, com o texto do limite), `ALUNO_FORA_DA_TURMA` (`campos: alteracoes.N.alunoId`), `INSTRUMENTO_FORA_DO_CONTEXTO`, `PERIODO_FECHADO`, `MODALIDADE_INCOMPATIVEL`.

**Rotas existentes (acréscimos aditivos; sem período por notas, nenhum valor existente muda):**

| Rota | Campo | Sentido |
| --- | --- | --- |
| `GET /turmas/{id}/fechamento` | `modalidade`, `pendenciasNotas[]` (`instrumentoId`, `referencia`, `descricao`, `politicaAusencia`, `alunos[]`), `instrumentosSemNota[]` (`instrumentoId`, `referencia`), `totais.notasPendentes` | Na modalidade `notas`, `pendenciasNAV` vem vazia |
| `POST /turmas/{id}/fechamento` | 422 `NOTA_PENDENTE`; `notasFechadas[]` ganha `modalidade`, `percentual`, `instrumentosAvaliados` | |
| `PUT /avaliacoes` | 422 `MODALIDADE_INCOMPATIVEL` no período por notas; `modalidade` e `notasPorAluno[].parcelaObjetivos` (só na mista) na resposta | Na mista, `nota` é a do período composto |
| `GET /turmas/{id}/avaliacoes` | `modalidade`; `notasPorAluno[].nota` composta; `parcelaObjetivos` só na mista | Em `notas`, `atingidos`, `avaliados` e `cadastrados` contam só objetivos e não compõem a nota |
| `GET /turmas/{id}/medias` | `alunos[].disciplinas[].modalidades[]`, `composicaoReduzida[]`, `cobertura[]` | Vetores alinhados a `notas[]`. `cobertura[]` = `{ objetivos: {avaliados, cadastrados} ou null, instrumentos: {avaliados, aplicados} ou null }`: a parte que não se aplica vem `null`, e o período por notas nunca mostra "0 de 0 objetivos" |
| `GET …/boletim` | `disciplinas[].modalidades[]` e `disciplinas[].memoriaNotas[]` | Vetores alinhados a `notas[]`; `memoriaNotas[i]` é `null` nos períodos por objetivos, e o campo some quando nenhum período é por notas ou mista. Cada posição: `periodoNumero`, `modalidade`, `instrumentos[]` (`referencia`, `descricao`, `tipo`, `data`, `peso`, `valorMaximo`, `valor`, `situacao`, `percentual`, `entra`, `politicaAusencia`), `percentualNotas`, `instrumentosAvaliados`, `instrumentosAplicados`, `parcelaObjetivos`, `pesos`, `composicaoReduzida` |
| `GET …/boletim.html` | Bloco "Memória de cálculo das notas" | Só quando algum período do aluno é por notas ou mista; sem período por notas, o HTML não muda |
| `GET /analise/matriz`, `GET /analise/cobertura` | `modalidade` | Em `notas`, a matriz vem vazia e a cobertura traz zeros e `cobertura: null` |

No período fechado, os números derivados (nota, percentual, pesos, instrumentos avaliados) vêm de `nota_fechada`; a lista de instrumentos, as notas individuais e `instrumentosAplicados` são lidos ao vivo, e a imutabilidade deles é garantida por `PERIODO_FECHADO`.

## Recuperação do período e exame final (M9b)

Contrato: [m9-avaliacao-por-prova.md](marcos/m9-avaliacao-por-prova.md) (seções 3.9, 3.10, 7, 8, 9.2, 9.4, 9.6 e 9.7). Mesmas convenções do M9a (texto decimal nas notas, envelope pelo código).

| Rota | Tela de auditoria (ação) | Administração | Coordenação | Professor da disciplina | Professor da turma sem a disciplina | Sem vínculo, instrutor |
| --- | --- | --- | --- | --- | --- | --- |
| `GET /turmas/{id}/exames?disciplinaId=` | `notas.exame` (acesso) | sim | sim | sim | sim | 404 |
| `PUT /exames` | `notas.exame` (cadastro, alteração, exclusão; mínimo) | sim | 403 | sim | 403 | 404 |
| `POST /turmas/{id}/instrumentos` com `tipo: "recuperacao"` ou `"exame"` | `instrumentos` (cadastro; mínimo) | sim | 403 | sim | 403 | 404 |
| `PATCH /instrumentos/{id}` de recuperação ou de exame | `instrumentos` (alteração, exclusão; mínimo) | sim | 403 | sim | 403 | 404 |
| `PUT /notas` com instrumento de recuperação | `notas.grade` (mínimo) | sim | 403 | sim | 403 | 404 |
| `PUT /anos-letivos/{id}/perfil-avaliacao` | `admin.perfil_avaliacao` | sim | 403 | 403 | 403 | 404 |

A tela `notas.exame` é `LOOO--` (sem impressão nem exportação: o exame sai no boletim). A nota de recuperação e a de exame entram no mínimo obrigatório (ADR-0018, item 3): nenhuma configuração da matriz as desliga (`TestMinimoNotaDeRecuperacaoEExame`).

**Perfil (`GET` e `PUT /anos-letivos/{id}/perfil-avaliacao`).** Os blocos `recuperacao` (`periodo`, `teto`, `pesos: {periodo, recuperacao}`, `elegibilidade`) e `exame` (`oportunidades`, `notaFinal`, `notaAprovacao`, `pesos: {media, exame}`), no ano e em cada `ajustesSerie[]` (`null` herda o bloco inteiro; bloco presente sobrepõe inteiro). Sem o bloco no corpo do `PUT`, valem os gravados. `pesos` ausente vale 1 e 1; **`0` explícito dá 400** (`campos: recuperacao.pesos.periodo`, motivo `fora_do_intervalo`). Os erros do `Validar` saem com o campo do contrato (`recuperacao.teto`, `exame.pesos.media`…) e, no ajuste por série, com o prefixo `ajustesSerie.N.`. O teto precisa ser **maior que a nota mínima** da escala. São itens de política: valem com o perfil travado, e a auditoria traz os dez campos nos "campos que mudaram".

**Instrumento de recuperação:** `POST /turmas/{id}/instrumentos` com `tipo: "recuperacao"`, `periodoId`, `peso` e `politicaAusencia: "fora"` (ausente vale `fora`; `zero` dá 400). A data vale a partir do início do período, sem limite no fim. Erros: 422 `RECUPERACAO_DESLIGADA` (forma `nenhuma`), `MODALIDADE_INCOMPATIVEL` (período por `objetivos`, D-94 A), `PERIODO_FECHADO`. A recuperação não gera `NOTA_PENDENTE`, não entra em `instrumentosSemNota` nem no "N de M instrumentos". A cópia com a forma `nenhuma` no destino recusa tudo (`RECUPERACAO_DESLIGADA`).

**Instrumento de exame:** `tipo: "exame"`, `oportunidade` (1 a 3), **sem** `periodoId` nem `peso`, `politicaAusencia: "fora"`, `data` depois do fim do último período (sem limite no fim). Erros: 400 (peso, período, política `zero`, oportunidade repetida entre os ativos), 422 `EXAME_DESLIGADO`, `OPORTUNIDADE_INVALIDA` (acima do máximo do perfil que decide a linha), `DATA_FORA_DO_PERIODO`. O tipo não troca de ou para `exame`.

**`PUT /notas` com recuperação:** `dispensado: true` dá 400; `ausente: true` é aceito e fica fora do cálculo; limpar é sempre aceito. Com a elegibilidade `abaixo_da_aprovacao`, a nota ou a ausência de quem não pode fazê-la dá **422 `RECUPERACAO_NAO_APLICAVEL`** (`campos: alteracoes.N.alunoId`), e nada do lote é gravado.

**`GET /turmas/{id}/exames?disciplinaId=`** → `{ oportunidades, periodosAbertos, regra: { notaFinal, notaAprovacao, aprovacaoDoAno, pesos: {media, exame}, criterioMediaAnual }, instrumentos: [{ id, oportunidade, descricao, data, valorMaximo }], alunos: [...], lancamentos: [{ instrumentoId, alunoId, valor, ausente }] }`. Cada aluno: `id`, `numero`, `nome`, `mediaFinal` (a média ou o ajuste de antes do exame), `mediaCalculada`, `elegivelEm[]`, `aplicavel`, `motivo`, `reprovadoPorFrequencia`, `oportunidades[]` (`oportunidade`, `nota`, `comExame`, `aprova`, `ignorada`), `aprovadoEm`, `notaFinal`. Aparece quem faz o exame e quem tem nota lançada (`aplicavel: false` com o `motivo`, por exemplo `aprovado_na_media` depois de uma reabertura). `regra` é a do perfil que decide a linha (o instantâneo do último fechamento, com o ano fechado).

**`PUT /exames`**, corpo `{ turmaId, disciplinaId, alteracoes: [{ instrumentoId, alunoId, valor? | ausente? }] }`: as regras do `PUT /notas` (transacional, idempotente, auditado, até 2.000 itens), sem `periodoId`. → 200 `{ alunos, lancamentos }`, dos alunos afetados, no formato do `GET`. Erros: 400 `DADOS_INVALIDOS` (como no `PUT /notas`; `dispensado: true`); 422 `INSTRUMENTO_FORA_DO_CONTEXTO` (exame de outro vínculo, ou instrumento que não é de exame), `ALUNO_FORA_DA_TURMA`, `NOTA_ACIMA_DO_MAXIMO`, `EXAME_DESLIGADO`, `PERIODOS_ABERTOS` (algum período da disciplina aberto, inclusive por reabertura), `OPORTUNIDADE_INVALIDA`, `EXAME_NAO_APLICAVEL` (`campos: alteracoes.N.alunoId`: aprovado na média, sem média, reprovado só por frequência, promovido sem reprovação ou já aprovado numa oportunidade anterior). Limpar uma nota é sempre aceito. O exame não tem fechamento: toda correção fica na auditoria, com `oportunidade` no `valor_novo` e no `valor_anterior`.

**Rotas existentes (acréscimos aditivos; os campos somem quando não se aplicam):**

| Rota | Campo | Sentido |
| --- | --- | --- |
| `GET /turmas/{id}/notas`, `PUT /notas` | `mediasPorAluno[].recuperacao` | `{ forma, notaSemRecuperacao, melhor, elegivel, aplicada, limitadaAoTeto, conta }` ou `null` (forma `nenhuma` ou `paralela`). `conta`: `percentualOriginal`, `percentualRecuperacao`, `percentualCombinado`, `notaDaConta` (antes do teto), `teto`, `pesoPeriodo`, `pesoRecuperacao`. `nota` e `percentual` são os do período **depois** da recuperação |
| idem | `mediasPorAluno[].memoria[]` | `papel` (`comum` ou `recuperacao`), `melhor` (a melhor recuperação do aluno), `motivo` (`desligada`, `sem_media`, `acima_da_aprovacao`, `nao_superou`, `teto_nao_superou`; só na recuperação com nota) e `situacao` ganha **`nao_fez`**: quem não fez a recuperação nunca está `pendente`. A recuperação nunca tem `entra: true` nas formas com etapa própria; na `paralela` (`papel: "comum"`) só com nota, elegível e com alguma parcela comum |
| idem | `mediaPorInstrumento[]` | A recuperação não mostra `pendentes` |
| `GET /turmas/{id}/fechamento`, `POST` | — | A recuperação não entra em `pendenciasNotas` nem em `instrumentosSemNota`; o fechamento congela a fração da melhor recuperação (formas `substitutiva` e `media`) e audita a forma, o teto, os pesos, a elegibilidade e, por aluno com a recuperação aplicada, `notaSemRecuperacao` e `nota` |
| `GET /turmas/{id}/medias`, `GET …/boletim` | `disciplinas[].recuperacoes[]`, `notasSemRecuperacao[]`, `exame` | `recuperacoes[i]` = `{ forma, teto, notaSemRecuperacao, aplicada, limitadaAoTeto, elegivel }` ou `null`; `notasSemRecuperacao[i]` é a nota de antes, se aplicada. `exame` = `{ forma, aplicavel, motivo, oportunidades[], aprovadoEm }`, só com nota ou ausência de exame lançada. `mediaAnual` é a nota final depois do exame, e `mediaCalculada` continua a média. No boletim, `mediaAntesDoExame` |
| `GET …/boletim` | `memoriaNotas[i].instrumentos[]`, `memoriaNotas[i].recuperacao` | `papel`, `melhor`, `motivo`; `recuperacao` = `{ forma, notaSemRecuperacao, percentualOriginal, percentualRecuperacao, percentualCombinado, notaDaConta, teto, pesoPeriodo, pesoRecuperacao, elegivel, aplicada, limitadaAoTeto, semMedia }` (formas `substitutiva` e `media`) |
| `GET …/boletim.html` | Linhas da recuperação e do exame no bloco "Memória de cálculo das notas" | "1º período: 4,8 → 7,5 (recuperação substitutiva)"; "Matemática, exame final: 6,5 (aprovado na 2ª oportunidade)". O exame que deixou de contar não sai no impresso |

## Auditoria (M7b, ADR-0018)

Contrato completo em [m7b-motor-de-auditoria.md](marcos/m7b-motor-de-auditoria.md#8-api). Administração e coordenação; professor e instrutor recebem **404**; sem sessão, 401. Toda rota nova de `/api/v1` precisa de entrada no catálogo `internal/transporte/api/catalogo_auditoria.go` (o teste `TestTodaRotaTemTelaEAcao` falha sem ela).

| Rota | Efeito | Erros |
| --- | --- | --- |
| `GET /auditoria` | Lista paginada (`de`, `ate`, `usuarioId`, `tela`, `acao`, `entidade`, `entidadeId`, `alunoId`, `dispositivo`, `pagina`, `tamanhoPagina` até 100) | 400 `FILTRO_INVALIDO`, `INTERVALO_INVALIDO` |
| `GET /auditoria/{id}` | Detalhe com os dois estados e a selagem | 404 |
| `GET /auditoria/exportacao` | CSV (`;`, BOM, marca de confidencialidade), até 50.000 linhas; registrada antes do primeiro byte | 400, 422 `EXPORTACAO_GRANDE`, 500 |
| `GET /auditoria/verificacao[?cadeia=]` | Verificação das cadeias `permanente` e `acesso` | 400, 409 `VERIFICACAO_EM_ANDAMENTO` |
| `GET /auditoria/configuracao` | Matriz tela × ação, retenção e `versao` (coordenação vê) | — |
| `PUT /auditoria/configuracao` | Substitui a matriz e a retenção (só administração; coordenação 403 `SEM_PERMISSAO`) | 400 `CELULA_INVALIDA`, `RETENCAO_INVALIDA`; 422 `MINIMO_OBRIGATORIO`; 409 `CONFIGURACAO_DESATUALIZADA` |
| `POST /auditoria/impressao` | Aviso de impressão do navegador (204); objeto por tela (`turmaId`, `alunoId` ou `atividadeId`); nunca recusada por falta de objeto; repetição em 10 s vira um registro | 400 `TELA_INVALIDA`; 404 fora do alcance; 429 limite de 30 por minuto por usuário; 500 |

Todas as respostas de `/api/v1` carregam o cookie `alcance_dispositivo` (assinado, 400 dias, `HttpOnly`, `SameSite=Strict`, `Path=/api`). A variável `ALCANCE_AUDITORIA_SEGREDO` é obrigatória fora do desenvolvimento ([ambiente de desenvolvimento](../engenharia/ambiente-de-desenvolvimento.md)).

## Painel de performance (M7a)

Contrato: [m7a-painel-performance.md](marcos/m7a-painel-performance.md). O painel só exibe o que o cálculo oficial produz (quadro de médias, regras 2 e 3): nenhuma rota tem SQL de nota, média, frequência ou situação.

| Rota | Descrição |
| --- | --- |
| `GET /painel/turmas` | Turmas ao alcance do usuário, para o seletor |
| `GET /painel/periodos[?turmaId=]` | Períodos do **ano letivo da turma** informada (sem `turmaId`, os do ano mais recente) |
| `GET /painel/resumo?turmaId=&periodoId=` | Resumo completo da turma no período, montado de um único quadro |

**Autorização:** a do quadro, por vínculo professor × turma. Turma fora do alcance responde **404**; período de outro ano ou inexistente responde 404 `PERIODO_NAO_ENCONTRADO`.

**Frequência (D-69 A, D-71 A):** o campo `dias` existe só no JSON do painel (`frequencia.dias`, `internal/transporte/api/painel.go`) e é a soma de **aulas dadas**, isto é, aulas com chamada lançada para o aluno; o nome `dias` ficou por compatibilidade. As faltas e a frequência do quadro, do boletim e do alerta são contadas na mesma unidade (aulas), sem o campo `dias`. Na turma com regente há uma aula por dia, e o valor é o de antes. A frequência fica entre 0 e 100.

**Decimais:** saem como **string** JSON, sem zeros à direita (`"75"`, `"7.5"`), como no resto da API; nulos são `null` (a tela exibe "—"). O cliente só formata, nunca calcula.

```json
{
  "turma": {"id": "…", "nome": "4ºB"},
  "periodo": {"id": "…", "numero": 1, "aberto": true},
  "escala": {"minima": "0", "maxima": "10", "casasDecimais": 1, "notaMinima": "6"},
  "situacao": {"total": 2, "emCurso": 2, "aprovados": 0, "reprovados": 0, "semDados": 0},
  "frequencia": {"percentual": "75", "presencas": 3, "dias": 4, "faltas": 1, "justificadas": 1},
  "objetivos": {"atingidos": 3, "naoAtingidos": 1, "naoAvaliados": 0},
  "disciplinas": [{"id": "…", "nome": "Matemática", "media": "7.5", "parcial": true}],
  "evolucao": [
    {"periodoNumero": 1, "aberto": true, "disciplinas": [{"id": "…", "media": "7.5", "parcial": true}]},
    {"periodoNumero": 2, "aberto": true, "disciplinas": [{"id": "…", "media": null, "parcial": true}]}
  ],
  "alunos": [
    {"id": "…", "numero": 1, "nome": "Ana", "frequencia": "100",
     "cobertura": {"avaliados": 2, "cadastrados": 2},
     "disciplinasAbaixo": 0, "situacao": "em_curso", "reprovadoEm": 0, "totalDisciplinas": 1}
  ]
}
```

- `alunos[].situacao`: `em_curso`, `aprovado`, `reprovado_nota`, `reprovado_frequencia` ou `sem_dados` (D-47). Em reprovação, `reprovadoEm` > 0.
- `periodo.aberto` e `evolucao[].aberto`: alguma disciplina não fechou o período (ou a turma não tem disciplinas). `parcial`: a disciplina não fechou aquele período (D-48).
- `frequencia`, `media` e `percentual` são `null` sem dados.
- Alunos inativos ficam fora de todos os números (RN-10).

**Removidas no M7a:** `GET /painel/medias-disciplina`, `/painel/evolucao-periodos`, `/painel/situacao-alunos`, `/painel/frequencia-cobertura`, `/painel/frequencia-resumo`, `/painel/objetivos-resumo` e `/painel/alunos-resumo` (respondem 404).

## Gravação em lote de avaliações

Requisição: só o que mudou.

```json
{
  "alteracoes": [
    { "objetivoTurmaId": "…", "alunoId": "…", "estado": "A" },
    { "objetivoTurmaId": "…", "alunoId": "…", "estado": "NA" }
  ]
}
```

Resposta: os totais recalculados, para a tela se atualizar sem nova consulta.

```json
{
  "porAluno":   [ { "alunoId": "…", "atingidos": 2, "avaliados": 3, "cadastrados": 46, "nota": 6.7 } ],
  "porObjetivo":[ { "objetivoTurmaId": "…", "atingidos": 11, "avaliados": 12, "taxaExito": 0.917 } ]
}
```

Tudo ou nada: um item inválido faz a requisição inteira falhar com 422, e nada é gravado (CT-35).

## Metadados de leitura (análise)

Toda resposta de `/analise/*` carrega, além dos dados, o período, os filtros aplicados, o critério de denominador (`avaliados` | `cadastrados`) e a quantidade de registros que sustentam cada número.

## Contrato com o Lastro

Quando acoplados (Fase 2 do Lastro), o Alcance expõe **somente leitura** sobre aluno, turma e ano letivo, responsável e situação de matrícula, sob versão própria (ex.: `/api/integracao/v1`), mantida por pelo menos um ano letivo após uma nova versão. Ver [ADR-0007](adr/0007-lastro-produto-separado.md).
