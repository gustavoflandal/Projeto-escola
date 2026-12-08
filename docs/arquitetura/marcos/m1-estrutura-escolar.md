# Desenho do marco M1 — Estrutura escolar

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Contrato de implementação do M1 (H-101 a H-112). Derivado da especificação ("Atores e permissões", RF-ADM, RF-CAL, RF-TUR), de D-07, D-08, D-16 e D-18 e das ADRs 0004, 0005, 0008 e 0009. Backend e frontend são implementados em paralelo contra este documento; qualquer mudança no contrato é feita **aqui primeiro**.

## 1. Permissões do M1

"Vínculo" = o usuário é regente da turma (`turma.regente_id`) **ou** professor de alguma disciplina dela (`turma_disciplina.professor_id`, vínculo ativo).

| Recurso | Professor com vínculo | Regente da turma | Coordenação | Administrador | Sem vínculo |
| --- | --- | --- | --- | --- | --- |
| Escola (parâmetros) | L | L | L | L E | L |
| Disciplinas | L | L | L | C L E | L |
| Usuários | — | — | L | C L E | — |
| Anos letivos e bimestres | L | L | L | C L E | L |
| Turma | L | L E (nome, turno) | L | C L E (tudo) | **404** |
| Vínculos turma × disciplina | L | L | L | C L E | **404** |
| Aluno | L | C L E X | L | C L E X | **404** |
| Responsável: nome e parentesco | L | C L E X ¹ | L | C L E X | **404** |
| Responsável: telefone e e-mail | **omitidos** | L | L | L | **404** |
| Calendário (dias letivos) | L | C L E X | L | C L E X | **404** |

- ¹ Cadastro de responsável **compartilhado** com aluno de outra turma (irmãos): só altera nome e contatos quem gere todas as turmas envolvidas, ou o administrador (403 `RESPONSAVEL_COMPARTILHADO`). O reaproveitamento por e-mail segue a mesma regra (409 `EMAIL_RESPONSAVEL_EM_USO`) e nunca sobrescreve o cadastro existente.
- **Turma desativada** (D-19): somente leitura para quem não é administrador (403 `TURMA_INATIVA`).
- Sem vínculo com a turma: **404** em tudo dela (ADR-0004). Com vínculo, mas sem permissão para a ação: **403** `SEM_PERMISSAO`.
- Rotas só de administrador (`/usuarios` em escrita, `/escola` em escrita, etc.) respondem **403** `SEM_PERMISSAO` aos demais perfis.
- O "professor especialista" é um `professor` com vínculo só em sua disciplina (D-16).

## 2. Modelo (migração `000002_estrutura_escolar`)

| Tabela | Campos | Restrições |
| --- | --- | --- |
| `disciplina` | `id`, `nome` (60), `area_conhecimento` (80), `ordem`, `ativa` | único `lower(nome)`; semente com as 8 disciplinas do boletim |
| `ano_letivo` | `id`, `ano`, `criado_em` | único `ano` |
| `bimestre` | `id`, `ano_letivo_id`, `numero` (1–4), `inicio`, `fim`, `dias_previstos` | único `(ano_letivo_id, numero)`; `fim >= inicio`; sem sobreposição e em ordem (serviço) |
| `turma` | `id`, `ano_letivo_id`, `nome` (40), `turno` (`manha`, `tarde`, `integral`), `regente_id`, `ativa` | único `(ano_letivo_id, lower(nome))`; regente obrigatório e de perfil `professor` |
| `turma_disciplina` | `id`, `turma_id`, `disciplina_id`, `professor_id` (nulo = a definir), `carga_horaria`, `modalidade` (só `objetivos` na Fase 1, ADR-0006), `peso_objetivos`, `peso_notas`, `ativo` | único `(turma_id, disciplina_id)` |
| `aluno` | `id`, `turma_id`, `numero`, `nome` (120), `data_nascimento`, `ativo`, `data_saida`, `observacoes` | único `(turma_id, numero)` **entre ativos**; `numero` de 1 a 9999 |
| `responsavel` | `id`, `nome` (120), `parentesco` (40), `telefone` (20), `email`, `ativo` | único `lower(email)` entre ativos, quando informado |
| `aluno_responsavel` | `aluno_id`, `responsavel_id`, `principal` | PK composta; no máximo um `principal` por aluno |
| `dia_letivo` | `id`, `turma_id`, `data`, `bimestre_id`, `letivo`, `motivo_nao_letivo` (100), `sem_registro_historico` | único `(turma_id, data)`; `motivo` obrigatório quando não letivo |

Disciplinas semeadas, por área e ordem do boletim: Língua Portuguesa, Língua Inglesa, Educação Física e Arte (Linguagens); Matemática (Matemática); História e Geografia (Ciências Humanas); Ciências (Ciências da Natureza). O administrador pode renomear, reordenar e desativar.

Toda escrita do M1 é **auditada** na mesma transação (ADR-0005).

## 3. API (`/api/v1`, JSON, CSRF em escrita)

Datas no formato `AAAA-MM-DD`. Referências a usuário aparecem como `{id, nome}`.

### Escola — H-101 (RF-ADM-03, RF-ADM-04, ADR-0009)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /escola` | todos | `{id, nome, cnpj, endereco, permitirAulaExtra}`. **M8 (migração 000017):** saíram `mediaMinima`, `frequenciaMinima`, `casasDecimaisNota`, `criterioDenominador` e `criterioMediaAnual`, que passaram ao perfil de avaliação do ano ([contrato do M8, 10.4](m8-perfil-de-avaliacao.md#104-escola)) |
| `PUT /escola` | admin | mesmo objeto sem `id`. Erros: 400 por campo (`nome` obrigatório). **M8:** um corpo com `mediaMinima` ou qualquer outro campo removido é 400 `CORPO_INVALIDO` (campo desconhecido) |

`criterioDenominador`: `cadastrados` \| `avaliados`. `criterioMediaAnual`: `nota_exata` \| `nota_arredondada`.

### Disciplinas — H-102 (RF-ADM-02)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /disciplinas?incluirInativas=true` | todos | `[{id, nome, areaConhecimento, ordem, ativa}]` ordenado por `ordem` |
| `POST /disciplinas` | admin | `{nome, areaConhecimento, ordem}` → 201 disciplina. 409 `DISCIPLINA_DUPLICADA` |
| `PATCH /disciplinas/{id}` | admin | qualquer subconjunto de `{nome, areaConhecimento, ordem, ativa}` → disciplina |

### Usuários — H-103 (RF-ADM-01, RF-AUT-04)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /usuarios?incluirInativos=true` | admin, coordenação | `[{id, nome, email, perfil, ativo, trocarSenha, ultimoAcesso}]` |
| `POST /usuarios` | admin | `{nome, email, perfil}` → 201 `{usuario, senhaTemporaria}`. A senha temporária é mostrada **uma única vez**; a troca no primeiro acesso é obrigatória. 409 `EMAIL_EM_USO` |
| `PATCH /usuarios/{id}` | admin | subconjunto de `{nome, email, perfil, ativo}`. Desativar encerra as sessões. 422 `AUTO_DESATIVACAO` (admin não desativa a si mesmo) e `ULTIMO_ADMINISTRADOR` (não pode ficar sem administrador ativo) |
| `POST /usuarios/{id}/senha-temporaria` | admin | → `{senhaTemporaria}`; força a troca e encerra as sessões |

### Anos letivos — H-104 (RF-CAL-01)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /anos-letivos` | todos | `[{id, ano, bimestres: [{id, numero, inicio, fim, diasPrevistos}]}]`, do mais recente ao mais antigo |
| `POST /anos-letivos` | admin | `{ano, bimestres: [4 × {numero, inicio, fim, diasPrevistos?}]}` → 201. 409 `ANO_LETIVO_DUPLICADO`; 422 `BIMESTRES_INVALIDOS` (precisam ser 4, numerados de 1 a 4, em ordem, sem sobreposição e dentro do ano); `campos` usa chaves `bimestres.N.inicio`, `bimestres.N.fim` e `bimestres.N.diasPrevistos` |
| `PUT /anos-letivos/{id}` | admin | `{bimestres: [...]}` (mesmas regras). 422 `DIAS_FORA_DOS_BIMESTRES` se algum dia letivo já cadastrado ficaria sem bimestre |

### Turmas e vínculos — H-105, H-111 (RF-TUR-01, RF-TUR-02)

Representação da turma:

```json
{
  "id": "…", "nome": "4ºB", "turno": "manha", "ativa": true,
  "anoLetivo": {"id": "…", "ano": 2026},
  "regente": {"id": "…", "nome": "Danielle"},
  "souRegente": true,
  "disciplinas": [
    {"vinculoId": "…", "disciplinaId": "…", "nome": "Matemática", "ordem": 5,
     "professor": {"id": "…", "nome": "Danielle"}, "minha": true}
  ]
}
```

`minha` = o usuário é o professor do vínculo. `professor` pode ser `null` (a definir).

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /turmas?anoLetivoId=` | todos | turmas **visíveis** ao usuário: vínculo (professor), todas (coordenação e admin) |
| `GET /turmas/{id}` | com vínculo | turma, ou 404 |
| `POST /turmas` | admin | `{anoLetivoId, nome, turno, regenteId}` → 201 turma. 409 `TURMA_DUPLICADA`; 422 `REGENTE_INVALIDO` (precisa ser professor ativo) |
| `PATCH /turmas/{id}` | regente: `nome`, `turno`; admin: também `regenteId` e `ativa` | → turma |
| `PUT /turmas/{id}/disciplinas` | admin | `{vinculos: [{disciplinaId, professorId \| null, cargaHoraria?}]}` substitui o conjunto: vínculos ausentes ficam **inativos** (desativação lógica). 422 `PROFESSOR_INVALIDO` |

**`GET /eu`** passa a trazer as turmas no formato **resumo** usado pelo seletor de contexto:

```json
"turmas": [{"id": "…", "nome": "4ºB", "anoLetivo": 2026, "regente": true,
            "disciplinas": [{"id": "<disciplinaId>", "nome": "Matemática"}]}]
```

`disciplinas` lista as disciplinas em que o usuário **atua**: as suas, se professor; todas as da turma, se coordenação ou admin. Para turmas do ano letivo mais recente primeiro.

### Alunos — H-106 a H-108 (RF-TUR-03, RF-TUR-04, RF-TUR-05)

Representação: `{id, numero, nome, dataNascimento, ativo, dataSaida, observacoes}`.

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /turmas/{id}/alunos?incluirInativos=true` | com vínculo | alunos por `numero` (os inativos ao final) |
| `POST /turmas/{id}/alunos` | regente, admin | `{nome, dataNascimento, numero?, observacoes?}`. Sem `numero`, recebe o próximo livre. 409 `ALUNO_NUMERO_DUPLICADO` (CT-30) |
| `PATCH /alunos/{id}` | regente, admin | subconjunto de `{nome, dataNascimento, numero, observacoes}` |
| `POST /turmas/{id}/alunos/renumerar` | regente, admin | renumera os ativos de 1 a N em ordem alfabética (pt-BR, ignorando acentos) → lista atualizada |
| `DELETE /alunos/{id}?dataSaida=AAAA-MM-DD` | regente, admin | **desativa** (padrão: hoje), libera o número e preserva o histórico (CT-08) → 204 |

A interface orienta que `observacoes` é registro pedagógico, sem saúde nem comportamento (LGPD).

### Responsáveis — H-112 (D-07)

Representação: `{id, nome, parentesco, telefone, email, principal}`. Para o professor sem regência, `telefone` e `email` vêm `null`.

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /alunos/{id}/responsaveis` | com vínculo | lista |
| `POST /alunos/{id}/responsaveis` | regente, admin | `{nome, parentesco, telefone?, email?, principal}` → 201. Se o `email` já pertence a um responsável cadastrado, **reutiliza** esse cadastro (irmãos), sem alterar os dados dele, desde que o autor gere todas as turmas onde ele já está vinculado (senão 409 `EMAIL_RESPONSAVEL_EM_USO`). `principal: true` desmarca o anterior (corrida: 409 `PRINCIPAL_EM_ALTERACAO`) |
| `PATCH /alunos/{id}/responsaveis/{responsavelId}` | regente, admin | subconjunto de `{nome, parentesco, telefone, email, principal}` |
| `DELETE /alunos/{id}/responsaveis/{responsavelId}` | regente, admin | desfaz o vínculo; o responsável sem nenhum aluno fica inativo → 204 |

### Calendário — H-109, H-110 (RF-CAL-02, RF-CAL-03, RF-CAL-04, RF-CAL-05)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /turmas/{id}/dias-letivos?bimestre=1..4` | com vínculo | `{dias: [{id, data, bimestreNumero, bimestreCorrigido, letivo, motivoNaoLetivo}], totais: [{bimestreNumero, letivos, previstos}]}` |
| `POST /turmas/{id}/dias-letivos` | regente, admin | `{datas: ["2026-02-10", …]}` **ou** `{intervalo: {inicio, fim, diasSemana: [1..6]}}` (1 = segunda; padrão de segunda a sexta). O bimestre é derivado da data; datas já cadastradas são ignoradas (idempotente) → `{criados, ignorados}`. 422 `DATA_FORA_DOS_BIMESTRES` com a lista em `campos` |
| `PATCH /dias-letivos/{id}` | regente, admin | `{letivo?, motivoNaoLetivo?, bimestreNumero?}`: correção manual do bimestre (RF-CAL-03) e dia não letivo com motivo (RF-CAL-05). O bimestre corrigido precisa ser vizinho do derivado |
| `DELETE /dias-letivos/{id}` | regente, admin | remove a data → 204 (a partir do M2, só sem chamada lançada) |

`totais.letivos` conta só os dias com `letivo = true`; `previstos` vem de `bimestre.dias_previstos` (pode ser nulo).

## 4. Telas (frontend)

| Rota | Quem | Conteúdo |
| --- | --- | --- |
| `/admin` | admin; coordenação em leitura | Abas: **Escola** (dados e parâmetros, com explicação dos dois critérios em linguagem simples), **Disciplinas**, **Usuários** (criação mostra a senha temporária uma vez, com botão de copiar), **Anos letivos**, **Turmas** (criação e editor de vínculos) |
| `/alunos` | turma do contexto | Lista com número, nome e nascimento; incluir, editar, renumerar (com confirmação), desativar (com data de saída); painel de responsáveis por aluno |
| `/calendario` | turma do contexto | Dias por bimestre; inclusão em lote (intervalo e dias da semana) e avulsa; marcar não letivo com motivo; totais por bimestre comparados com o previsto |

O cabeçalho mostra só o que o perfil pode usar: Administração (admin e coordenação), Alunos e Calendário (quem tem turma). Ações sem permissão não aparecem; o servidor continua sendo a barreira.

## 5. Testes obrigatórios

- **Autorização** (skill `checklist-autorizacao`): para cada grupo de rotas, a matriz com admin, coordenação, regente, especialista de outra disciplina e professor sem vínculo (404). Casos CT-20 e CT-22.
- **Integridade:**
  - CT-30 (número duplicado → 409);
  - CT-08 (aluno desativado não muda os demais; o número é liberado);
  - CT-09 (renumerar não altera a identidade dos alunos);
  - renumeração concorrente segura;
  - dias letivos idempotentes;
  - bimestres sobrepostos recusados.
- **Auditoria:** toda escrita gera linha com valor anterior e novo.
- **Responsáveis:** o professor sem regência não recebe telefone nem e-mail; o reaproveitamento por e-mail entre irmãos.

## 6. Revisão 2 (2026-10-26): organização da turma e paginação

Mudanças pedidas pelo responsável pelo produto (D-22, D-23; [ADR-0013](../adr/0013-paginacao.md), [ADR-0014](../adr/0014-organizacao-da-turma.md)). **Prevalecem sobre as seções anteriores.**

### 6.1 Organização da turma

Migração própria, `000003_organizacao_turma`, porque a `000002` já estava na `main`.

- `turma.organizacao`: `unidocente` (com regente, padrão) | `por_disciplina` (um professor por disciplina, típico do 6º ao 9º ano).
- `turma.regente_id` passa a ser **nulo** nas turmas `por_disciplina`, e obrigatório nas `unidocente` (garantido no banco).
- **Gerir a turma** (alunos, responsáveis, calendário, nome e turno):
  - administração, sempre;
  - o regente, se `unidocente`;
  - a **coordenação**, se `por_disciplina`.

  Nas turmas `por_disciplina`, a linha "Regente da turma" da matriz da seção 1 passa a valer para a coordenação.
- Contatos de responsáveis: regente, coordenação e administração (sem mudança).
- Representação da turma: acrescenta `"organizacao"`; `"regente"` pode ser `null`; `"souRegente"` é falso nas turmas por disciplina; acrescenta `"gerir": bool` (o ator pode gerir a turma).
- `POST /turmas`: `{anoLetivoId, nome, turno, organizacao, regenteId?}`. Com `organizacao = unidocente`, `regenteId` é obrigatório; com `por_disciplina`, deve ser omitido ou nulo. Inconsistência dá 422 `REGENTE_INVALIDO`.
- `PATCH /turmas/{id}` (admin) aceita `organizacao`. Ao mudar para `unidocente`, `regenteId` é obrigatório na mesma requisição; ao mudar para `por_disciplina`, o regente é removido.
- `GET /eu` → cada turma do resumo ganha `"organizacao"` e `"gerir"`. A interface usa `gerir` (e não mais `regente || admin`) para mostrar as ações de escrita.

### 6.2 Paginação

- `GET /usuarios?pagina=1&tamanhoPagina=25&busca=&incluirInativos=` e `GET /turmas?pagina=1&tamanhoPagina=25&anoLetivoId=` respondem `{itens, total, pagina, tamanhoPagina}`. A página começa em 1, o tamanho padrão é 25 e o máximo 100. `busca` filtra por nome ou e-mail, sem distinguir maiúsculas nem acentos.
- Na tela, a lista de alunos e os dias de cada bimestre no calendário são paginados localmente acima de 25 itens.
- Componente único de paginação ("Página X de Y", Anterior e Próxima), com a página na URL.
- Grades de chamada e avaliação **nunca** são paginadas.
