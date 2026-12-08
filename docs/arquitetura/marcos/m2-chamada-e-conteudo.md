# Desenho do marco M2 — Chamada e conteúdo diário

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Contrato de implementação do M2 (H-201 a H-209 e a grade horária). Deriva da especificação (RF-CHA-01 a 07, RF-CON-01 a 03, RF-REL-01, RN-07, RNF-02, RNF-07, CT-20, CT-22, CT-31, CT-33 a CT-35), de D-05, D-18, D-19 e D-23 a D-25, e das ADRs 0004, 0005, 0013, 0014 e 0015. Backend e frontend são implementados em paralelo contra este documento. Qualquer mudança de contrato é feita **aqui primeiro**.

## 1. Conceitos

- **Aula** (ADR-0015) é a unidade da chamada e do conteúdo.
  - Na turma **com regente** há uma aula por dia letivo (`ordem = 1`, sem disciplina), e a interface não usa a palavra "aula": é "a chamada do dia".
  - Na turma **por disciplina**, as aulas de cada dia vêm da **grade horária** vigente na data (D-24). Cada aula tem uma `ordem` (1ª, 2ª…) e uma disciplina.
- **Aula prevista** é derivada da grade e ainda não tem registro. **Aula gravada** já tem chamada ou conteúdo e guarda a disciplina daquele dia, mesmo que a grade mude depois.
- **Aluno da chamada** em uma data: aluno da turma ativo, ou desativado com `data_saida` posterior à data. Os alunos aparecem em ordem de número.
- **Chamada completa:** todo aluno da chamada tem marcação. **Parcial:** alguns têm. **Pendente:** nenhum tem.

## 2. Permissões do M2

| Recurso | Professor com vínculo | Quem lança a aula ¹ | Coordenação | Administrador | Sem vínculo |
| --- | --- | --- | --- | --- | --- |
| Chamada e conteúdo (leitura, grade mensal) | L | L | L | L | **404** |
| Chamada e conteúdo (gravação) | — (403) | E | — (403) | E | **404** |
| Grade horária (turma por disciplina) | L | L | L E se gere (ADR-0014) | L E | **404** |
| Pendências (`/painel`) | as aulas que lança | as aulas que lança | todas as turmas ativas | todas as turmas ativas | — |

- ¹ **Quem lança a aula** é definido num único ponto do serviço (`autorizacao`):
  - turma com regente: o **regente**;
  - turma por disciplina: o **professor do vínculo** da disciplina daquela aula (para a aula gravada, o professor atual do vínculo).
  - A administração lança em qualquer aula.
- **Mudança de perfil:** só lança aula quem tem perfil `professor` (fora a administração). Uma regente promovida a coordenação deixa de lançar e de gerir a turma, mesmo continuando registrada nela (revisão de segurança do M2).
- **Motivo da falta justificada (LGPD):** só quem lança a aula, quem gere a turma, a coordenação e a administração recebem o texto; para os demais, `justificativa` vem `null` com o estado `FJ`. A auditoria guarda só se havia justificativa, nunca o texto. A tela orienta: não registrar informação de saúde.
- CT-22: professor especialista na turma com regente tenta lançar chamada → **403** `SEM_PERMISSAO`. Professor de Matemática tenta lançar a aula de Português do 7ºA → **403**.
- Turma desativada (D-19): somente leitura, exceto para a administração (403 `TURMA_INATIVA`).
- A grade horária só existe na turma por disciplina. Na turma com regente, a gravação responde 422 `TURMA_COM_REGENTE`.

## 3. Modelo (migração `000004_chamada_e_conteudo`)

| Tabela | Campos | Restrições |
| --- | --- | --- |
| `grade_horaria` | `id`, `turma_id`, `vigente_desde` (data), `criada_por`, `criada_em` | único `(turma_id, vigente_desde)` |
| `grade_horaria_item` | `grade_horaria_id`, `dia_semana` (1 = segunda … 6 = sábado), `ordem` (1–12), `turma_disciplina_id` | PK `(grade_horaria_id, dia_semana, ordem)` |
| `aula` | `id`, `dia_letivo_id`, `ordem` (1–12), `turma_disciplina_id` (nulo na turma com regente), `criada_em` | único `(dia_letivo_id, ordem)` |
| `chamada` | `id`, `aula_id`, `aluno_id`, `estado` (`P`, `F`, `FJ`), `justificativa` (300), `lancado_por`, `lancado_em` | único `(aula_id, aluno_id)`; `justificativa` obrigatória se `FJ` e nula nos demais |
| `conteudo_aula` | `id`, `aula_id`, `conteudo` (texto, até 5.000 caracteres), `registrado_por`, `registrado_em`, `atualizado_por`, `atualizado_em`, `aplicado` (boolean, padrão `false`; D-178) | único `aula_id` |
| `conteudo_disciplina` | `conteudo_aula_id`, `disciplina_id` | PK composta; só na turma com regente (RF-CON-03) |

- Índices: `chamada (aluno_id, estado)` (contagem de faltas, especificação) e `aula (dia_letivo_id)`.
- Nada é removido: a marcação muda de estado, não é apagada (ADR-0005). No M2 não há "desmarcar".
- **Auditoria** (regra 7, RNF-15), na mesma transação:
  - cada marcação **alterada** gera um registro `chamada` com `{estado, justificativa}` anterior e novo;
  - marcação reenviada sem mudança não gera registro;
  - conteúdo criado ou alterado gera registro `conteudo_aula`.

## 4. API (`/api/v1`, JSON, CSRF em escrita)

Datas `AAAA-MM-DD`; mês `AAAA-MM`. `ordem` da aula é `1` na turma com regente. "Hoje" é a data no fuso da escola (`America/Sao_Paulo`, `dominio.FusoEscola`), não a do servidor.

### Chamada do dia — H-201 a H-204, H-206 (RF-CHA-01 a 05)

`GET /turmas/{id}/chamada/{data}` → dia da turma:

```json
{
  "data": "2026-03-16",
  "bimestre": 1,
  "diaLetivo": { "cadastrado": true, "letivo": true, "motivoNaoLetivo": null },
  "alunos": [{ "id": "…", "numero": 1, "nome": "Alice Ferreira Prado" }],
  "aulas": [{
    "ordem": 1,
    "disciplina": null,
    "professor": { "id": "…", "nome": "Helena Duarte" },
    "lancar": true,
    "situacao": "parcial",
    "marcacoes": [{ "alunoId": "…", "estado": "F", "justificativa": null }],
    "totais": { "presentes": 10, "faltas": 1, "justificadas": 0, "semMarcacao": 1 },
    "conteudo": { "texto": "Frações: …", "disciplinas": [{ "id": "…", "nome": "Matemática" }], "registradoPor": { "id": "…", "nome": "…" }, "atualizadoEm": "…" }
  }]
}
```

- `aulas` vem vazio quando a data não é dia letivo (`diaLetivo.cadastrado = false` ou `letivo = false`) ou quando a turma por disciplina não tem grade vigente. `lancar` informa se o usuário pode gravar aquela aula. `professor` na turma com regente é o regente; na turma por disciplina, o professor do vínculo (ou `null`, "a definir").
- `situacao`: `pendente`, `parcial` ou `completa` (seção 1).

`PUT /turmas/{id}/chamada/{data}?aula=1` → grava marcações da aula; resposta = o objeto da aula (como em `aulas[i]`).

```json
{ "marcacoes": [{ "alunoId": "…", "estado": "P" }, { "alunoId": "…", "estado": "FJ", "justificativa": "Declaração apresentada pela família" }] }
```

- **Idempotente** (CT-31): reenviar o mesmo corpo não duplica nem gera auditoria. Alunos ausentes do corpo ficam como estão. Lote vazio → 400 `marcacoes`.
- **Transacional** (CT-35): um item inválido → nada é gravado.
- Erros:
  - 400 por campo `marcacoes.N.estado` ou `marcacoes.N.justificativa` (`FJ` exige justificativa de 1 a 300 caracteres; `P` e `F` descartam a justificativa enviada);
  - 422 `DIA_NAO_LETIVO` (CT-33): a data está no calendário como não letiva; 422 `DIA_NAO_CADASTRADO`: a data não está no calendário da turma (a tela oferece o calendário a quem gere a turma);
  - 422 `DATA_FUTURA`: só datas até hoje;
  - 422 `AULA_INEXISTENTE`: não há aula com essa ordem no dia;
  - 422 `ALUNO_FORA_DA_CHAMADA` (CT-34): o aluno não é da turma ou já tinha saído na data;
  - 403 `SEM_PERMISSAO` (CT-22), 403 `TURMA_INATIVA`, 404 (CT-20).
- A primeira gravação cria a linha de `aula` (ADR-0015, item 4).

### Grade mensal — H-205 (RF-CHA-06)

`GET /turmas/{id}/chamada?mes=2026-03&disciplinaId=` → grade aluno × aula do mês. `disciplinaId` é obrigatório na turma por disciplina e ignorado na turma com regente.

```json
{
  "mes": "2026-03",
  "aulas": [{ "data": "2026-03-02", "ordem": 1, "situacao": "completa" }],
  "alunos": [{ "id": "…", "numero": 1, "nome": "…", "ativo": true, "estados": ["P", "F", null], "totais": { "presentes": 18, "faltas": 1, "justificadas": 1 } }],
  "totaisPorAula": [{ "presentes": 11, "faltas": 1, "justificadas": 0 }]
}
```

- `estados[i]` corresponde a `aulas[i]`; `null` = sem marcação, ou aluno que ainda não era da chamada.
- Entram as aulas gravadas e as previstas em dias letivos até hoje.
- Os totais são **contagens**, não frequência: o percentual (RN-07, D-05) é calculado no M5, na camada de cálculo.

### Conteúdo — H-207, H-208 (RF-CON-01 a 03)

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /turmas/{id}/conteudos?bimestre=1&busca=&disciplinaId=` | vínculo | `[{data, ordem, disciplina, texto, disciplinas, registradoPor, atualizadoEm}]` em ordem cronológica. Sem `bimestre`, o ano todo. `busca` procura palavras no texto, sem distinguir maiúsculas nem acentos. `disciplinaId` filtra as aulas da disciplina (turma por disciplina) ou os registros marcados com ela (turma com regente) |
| `PUT /turmas/{id}/conteudos/{data}?aula=1` | quem lança a aula | `{texto, disciplinaIds?}` → o registro. Mesmos erros de data, aula e permissão da chamada. 400 `texto` (1 a 5.000 caracteres). `disciplinaIds` só na turma com regente: vínculos ativos da turma (422 `DISCIPLINA_FORA_DA_TURMA`) |

A lista do bimestre é limitada por natureza; a tela pagina acima de 25 itens (ADR-0013).

### Grade horária — D-24

| Rota | Quem | Corpo / resposta |
| --- | --- | --- |
| `GET /turmas/{id}/grade-horaria?data=` | vínculo | versão vigente na data (padrão: hoje): `{vigenteDesde, itens: [{diaSemana, ordem, disciplina: {id, nome}, professor}], versoes: [{vigenteDesde}]}`. Sem grade: `vigenteDesde = null` e `itens = []` |
| `PUT /turmas/{id}/grade-horaria` | quem gere a turma por disciplina | `{vigenteDesde, itens: [{diaSemana, ordem, disciplinaId}]}`: cria a versão, ou substitui a de mesma data. Erros: 422 `TURMA_COM_REGENTE`; 422 `DISCIPLINA_FORA_DA_TURMA`; 400 por campo (`itens.N.diaSemana` de 1 a 6, `itens.N.ordem` de 1 a 12, posição repetida, `vigenteDesde` fora do ano letivo da turma) |

Mudar a grade não altera aulas já gravadas.

### Pendências — H-209 (RF-CHA-07, RF-REL-01)

`GET /painel/pendencias?pagina=` → página (ADR-0013) de:

```json
{ "turma": { "id": "…", "nome": "4ºB" }, "data": "2026-03-13", "ordem": 1, "disciplina": null, "semChamada": true, "semConteudo": false }
```

- Aulas em dias letivos do ano letivo corrente, **até hoje**, **sem chamada lançada** (nenhuma marcação, RF-CHA-07) **ou** sem conteúdo. A chamada parcial não é pendência: o aluno não tem data de entrada na turma, e um aluno incluído no meio do ano deixaria parciais todos os dias anteriores. A situação `parcial` continua aparecendo na chamada do dia e na grade mensal.
- Ficam de fora: dias `sem_registro_historico` (D-18), turmas inativas e turmas sem alunos.
- Ordem: da mais recente para a mais antiga.
- Escopo: o professor vê as aulas que lança; coordenação e administração veem as de todas as turmas.

## 5. Telas (frontend)

| Rota | Tela | Comportamento |
| --- | --- | --- |
| `/chamada` | Chamada do dia (H-201 a H-204) | Ver abaixo |
| `/chamada/grade` | Grade mensal (H-205) | Seletor de mês; células com a letra (`P`, `F`, `FJ`, vazio); totais por linha e por coluna; primeira coluna fixa; turma por disciplina usa a disciplina do seletor de contexto. **Não paginada** (ADR-0013) |
| `/conteudo` | Conteúdo diário (H-207, H-208) | Lista do bimestre do contexto, com busca; registrar e editar o conteúdo de uma data e aula; disciplinas marcáveis na turma com regente |
| `/grade-horaria` | Grade horária (só turma por disciplina) | Tabela dia da semana × aula com a disciplina de cada posição; "vale a partir de"; edição para quem gere, leitura para os demais |
| `/` | Painel (H-209) | Lista de pendências com atalho para a chamada ou o conteúdo da data |

**Chamada do dia**
- Data: hoje por padrão, com seletor; datas futuras ficam bloqueadas.
- Turma com regente: cartões grandes com número e nome, em coluna única abaixo de 1024 px.
- Turma por disciplina: primeiro a escolha da aula do dia ("2ª aula · Matemática · Laura Mendes"), com a aula do próprio professor pré-selecionada.
- **Todos presentes**: marca `P` em quem está **sem marcação**. Não muda faltas já lançadas.
- **Toque no cartão (revisto em D-101):** sem marcação → `P`; `P` → `F`; `F` ou `FJ` → `P`. O primeiro toque sempre confirma presença, nunca falta direto.
- **Falta justificada:** toque longo, ou o botão "Justificar" do cartão, que é a alternativa acessível por teclado. Abre o campo de motivo, obrigatório.
- **Salvamento automático** (RF-CHA-04, RNF-02):
  - a tela envia só as marcações alteradas, agrupadas em até 400 ms;
  - o estado aparece por escrito: "Salvando…", "Salvo" ou "Não salvo — tentar de novo";
  - "Desfazer" reverte a última marcação.
  - Sem rede, as marcações ficam na tela, marcadas como não salvas, até a nova tentativa. A fila persistente offline (RNF-11) é da Fase 3.
- Rodapé fixo com presentes, faltas, sem marcação e total.
- **Dia não letivo** (H-204): explica o motivo e, para quem gere a turma, oferece o atalho para o calendário.
- **Sem permissão de lançar** (`lancar = false`): cartões em leitura, sem botões.
- Cada cartão traz a **letra** e o estado por extenso para o leitor de tela; alvos de 44 px; `F` usa o tom de alerta e nunca só a cor (regra 10).

## 6. Testes obrigatórios

- **Serviço:**
  - matriz de permissões da seção 2: regente, especialista (CT-22), professor da disciplina e de outra disciplina no 7ºA, coordenação, administração, sem vínculo (CT-20);
  - CT-31, CT-33, CT-34 e CT-35;
  - `FJ` sem justificativa; `DATA_FUTURA`; aluno que saiu antes da data;
  - auditoria só das alterações;
  - grade horária: versões por data, sem reescrever aulas gravadas;
  - pendências: escopo por papel e exclusão de `sem_registro_historico`;
  - totais da grade mensal;
  - busca de conteúdo sem acento.
- **API:** formatos JSON das seções acima, 400/403/404/422 com os códigos.
- **Frontend:**
  - ciclo de toque, Todos presentes e justificativa;
  - salvamento agrupado, erro e desfazer;
  - dia não letivo;
  - leitura sem `lancar`;
  - grade mensal com totais;
  - escolha da aula na turma por disciplina;
  - grade horária.
- **Capturas** (`docs/telas/m2/`): chamada do dia (4ºB, regente) nos temas claro e escuro e em tablet; justificativa aberta; dia não letivo; chamada do 7ºA (professora de Matemática); grade mensal; conteúdo; grade horária (coordenação); painel com pendências.

## 7. Fora do M2

- Alerta de frequência baixa (RF-CHA-08) e frequência percentual: M5, na camada de cálculo.
- Exportação da chamada e do conteúdo (RF-CHA-09, RF-CON-06), objetivos ligados ao conteúdo (RF-CON-04) e anexos do conteúdo (RF-CON-05): depois do M4.
- Fila offline persistente (RNF-11): Fase 3 da especificação.

## 8. Aula extra (D-25)

Complemento do M2, decidido depois da entrega: a escola escolhe se permite aula fora da grade horária (reposição, troca entre professores).

- **Parâmetro da escola** `permitirAulaExtra` (`GET`/`PUT /escola`, só a administração altera). Padrão: **desligado**.
- **Modelo** (migração `000005_aula_extra`): `escola.permitir_aula_extra` e `aula.extra` (booleano). A aula extra é sempre uma aula gravada, nunca prevista.
- `POST /turmas/{id}/chamada/{data}/aulas-extras` com `{disciplinaId}` → 201, a aula (formato de `aulas[i]`, com `"extra": true`).
  - Quem: o professor da disciplina na turma e a administração (a mesma regra de quem lança, seção 2).
  - Erros:
    - 422 `AULA_EXTRA_DESATIVADA` (parâmetro desligado);
    - 422 `TURMA_COM_REGENTE` (a turma com regente tem a chamada do dia);
    - 422 `DISCIPLINA_FORA_DA_TURMA`;
    - 422 `LIMITE_DE_AULAS` (o dia já tem 12 aulas);
    - os mesmos erros de data da chamada (`DATA_FUTURA`, `DIA_NAO_CADASTRADO`, `DIA_NAO_LETIVO`).
  - A aula recebe a **próxima ordem** do dia (depois das aulas da grade e das já gravadas). A criação é auditada (`aula`, `criar`).
- `DELETE /turmas/{id}/chamada/{data}/aulas/{ordem}` → 204. Só para aula **extra** sem chamada e sem conteúdo, por quem pode lançá-la. Erros:
  - 422 `AULA_DA_GRADE` (não é extra);
  - 422 `AULA_COM_REGISTRO` (tem chamada ou conteúdo).
- Todas as aulas do dia, inclusive na resposta de `GET /turmas/{id}/chamada/{data}`, trazem `extra` (`false` nas da grade).
- A aula extra sem chamada aparece como pendência, como qualquer aula.
- **Tela:** na turma por disciplina, com o parâmetro ligado e a data letiva até hoje, o botão "Aula extra" pede a disciplina (só as que o usuário lança) e cria a aula, que já fica selecionada. A aula extra mostra a marca "extra" e, enquanto vazia, o botão "Excluir aula extra". Na administração, aba Escola, a opção "Permitir aula extra fora da grade horária" explica os dois comportamentos.
