# Desenho do marco M5 — Médias, boletim e análise mínima

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Contrato de implementação do M5 (H-501, H-502, H-504 a H-507). Deriva da especificação (RF-BOL-01 a 06, RF-ANA-01 parcial, RF-ANA-03 a 05, RN-06, RN-07, RN-08, RN-14, CT-10 a CT-15, CT-17, CT-18), das ADRs 0002, 0004, 0005, 0009 e da decisão D-04 e D-05. Backend e frontend são implementados em paralelo contra este documento. Qualquer mudança de contrato é feita **aqui primeiro**.

## 1. Objetivo do marco

O M5 entrega o produto completo do ciclo de avaliação: médias bimestrais, média anual, frequência, resultado final, boletim em tela e PDF, alertas no painel, mapa de calor objetivo × aluno (G3) e cobertura do bimestre por disciplina (G6).

A nota continuará sendo **derivada, nunca digitada nem persistida** (ADR-0002, regra inegociável 1). Para bimestres fechados, o valor vem de `nota_fechada.nota` ou `nota_fechada.nota_exata` (conforme o critério ADR-0009). Para bimestres abertos, o valor é calculado ao vivo por `calculo.CalcNota`. A média anual, a frequência e o resultado são sempre calculados em Go, nunca em SQL de relatório (regra inegociável 2).

O M5 **estende** o pacote `internal/servico/calculo` existente. Não cria um segundo lugar de cálculo.

O marco não entrega: boletins em lote RF-BOL-07 (Fase 2), memória de cálculo instrumento a instrumento RF-BOL-08 (Fase 2), G1, G2, G4, G5, G7, G8 (Fase 2, D-04), dados financeiros em qualquer tela (regra inegociável 13).

---

## 2. Extensão do pacote de cálculo (`internal/servico/calculo`)

O pacote atual exporta `CalcNota` e `Arredondar`. O M5 adiciona quatro funções puras, sem I/O, banco ou dependência de infraestrutura.

### 2.1 Novos tipos

```go
// CriterioMedia define como a média anual é calculada (ADR-0009, RN-06).
type CriterioMedia string

const (
    // CriterioMediaExata usa a nota exata de cada bimestre (atingidos/denominador * 10)
    // e arredonda apenas ao final. É o padrão da escola.
    CriterioMediaExata CriterioMedia = "nota_exata"

    // CriterioMediaArredondada usa a nota já arredondada a 1 casa de cada bimestre.
    CriterioMediaArredondada CriterioMedia = "nota_arredondada"
)

// ResultadoFaltas contém as contagens de falta de um aluno em um período.
type ResultadoFaltas struct {
    Total          int // F + FJ
    Justificadas   int // somente FJ
    Injustificadas int // somente F
}

// SituacaoResultado é a situação final do aluno no ano (RN-08).
type SituacaoResultado string

const (
    SituacaoAprovado            SituacaoResultado = "aprovado"
    SituacaoReprovadoNota       SituacaoResultado = "reprovado_nota"
    SituacaoReprovadoFrequencia SituacaoResultado = "reprovado_frequencia"
    SituacaoEmCurso             SituacaoResultado = "em_curso"
    SituacaoSemDados            SituacaoResultado = "sem_dados"
)

// ResultadoFinal é o resultado anual do aluno em uma disciplina (RN-08).
type ResultadoFinal struct {
    Situacao   SituacaoResultado
    Nota       *decimal.Decimal // nil quando não há dados suficientes
    Frequencia *decimal.Decimal // nil quando não há dias letivos com chamada
}

// ConfigResultado contém os parâmetros de aprovação da escola (RN-08).
type ConfigResultado struct {
    NotaMinima decimal.Decimal // padrão 6,0
    FreqMinima decimal.Decimal // padrão 75,0 (percentual)
}
```

### 2.2 Novas funções

```go
// CalcMedia calcula a média anual do aluno em uma disciplina (RN-06, ADR-0009).
//
// Regras:
//   - notas é um array com a nota de cada bimestre, na ordem 1–4.
//   - Entrada nil em uma posição significa que o bimestre não tem nota apurada:
//     ele não entra no numerador nem no divisor.
//   - Se todas as quatro posições forem nil, retorna nil (sem dados).
//   - O chamador é responsável por passar nota_exata ou nota (arredondada)
//     de acordo com o criterio — o pacote não acessa o banco.
//   - Quando criterio == CriterioMediaExata, a soma das exatas é dividida e
//     arredondada por Arredondar() apenas ao final (CT-17).
//   - Quando criterio == CriterioMediaArredondada, os valores já chegam
//     arredondados e o resultado é arredondado pelo mesmo Arredondar() (CT-18).
//   - Em ambos os casos a aritmética usa decimal.Decimal, nunca float64.
func CalcMedia(notas [4]*decimal.Decimal, criterio CriterioMedia) *decimal.Decimal

// CalcFaltas conta faltas por tipo em um conjunto de estados de chamada (RN-07, D-05).
//
// estados é um slice de strings "P", "F" ou "FJ" (um por dia letivo com chamada lançada).
// Dias sem chamada lançada não aparecem no slice — o chamador os omite (RN-07).
//
// Exemplos: []string{"P","F","FJ","F"} → {Total:3, Justificadas:1, Injustificadas:2}
func CalcFaltas(estados []string) ResultadoFaltas

// CalcFrequencia calcula a frequência percentual do aluno em um período (RN-07).
//
// Regras:
//   - frequencia = (totalDias - faltas) / totalDias * 100, 1 casa decimal.
//   - faltas deve ser ResultadoFaltas.Total (F + FJ somam para frequência, D-05).
//   - Retorna nil quando totalDias == 0 (período sem chamada lançada).
//   - Retorna nil quando totalDias < 0 (erro de chamada; contrato do chamador).
//
// Exemplo: 46 presenças em 49 dias → frequencia = (49-3)/49*100 = 93,9% (CT-12).
func CalcFrequencia(faltas, totalDias int) *decimal.Decimal

// CalcResultado determina a situação final do aluno no ano (RN-08).
//
// Regras (aplicadas nesta ordem):
//  1. bimestresAbertos > 0  → SituacaoEmCurso  (ano não concluído)
//  2. mediaAnual == nil     → SituacaoSemDados (nenhum bimestre com dados)
//  3. mediaAnual < NotaMinima → SituacaoReprovadoNota (CT-15)
//  4. frequencia != nil && frequencia < FreqMinima → SituacaoReprovadoFrequencia (CT-14)
//  5. caso contrário        → SituacaoAprovado
//
// frequencia nil (sem chamadas) não gera reprovação por frequência — a situação
// fica Aprovado ou EmCurso dependendo dos outros fatores. O painel de alertas
// sinaliza a ausência de chamadas separadamente (RF-ANA-05).
func CalcResultado(
    mediaAnual      *decimal.Decimal,
    frequencia      *decimal.Decimal,
    bimestresAbertos int,
    config          ConfigResultado,
) ResultadoFinal
```

### 2.3 Casos de teste do pacote `calculo` (cobertura 100%)

Os CTs a seguir são unidade pura (sem banco, sem I/O). O agente `guardiao-calculo` os implementa em `internal/servico/calculo/calculo_test.go`.

| CT | Função | Entrada | Resultado esperado |
| --- | --- | --- | --- |
| CT-10 | `CalcMedia` | `[7,4; nil; 6,5; 9,0]`, exata | Arredondar((7,4+6,5+9,0)/3) = Arredondar(7,6333) = **7,6** — bimestre nulo não entra no divisor |
| CT-12 | `CalcFrequencia` | faltas=3, totalDias=49 | (49−3)/49×100 = **93,9 %** |
| CT-13 | `CalcFaltas` | `["F","FJ","FJ","P","F"]` | Total=4, Justificadas=2, Injustificadas=2 — FJ conta como ausência |
| CT-14 | `CalcResultado` | media=6,2, freq=70 %, abertos=0, min={6,0; 75 %} | SituacaoReprovadoFrequencia |
| CT-15 | `CalcResultado` | media=5,9, freq=95 %, abertos=0, min={6,0; 75 %} | SituacaoReprovadoNota |
| CT-17 | `CalcMedia` | `[5,4545; 6,6666; 7,3684; 8,1818]`, exata | soma=27,6713, /4=6,9178, Arredondar → **6,9** |
| CT-18 | `CalcMedia` | `[5,5; 6,7; 7,4; 8,2]`, arredondada | soma=27,8, /4=6,95, Arredondar → **7,0** — resultado difere de CT-17 |
| — | `CalcMedia` | `[nil; nil; nil; nil]` | nil (sem dados) |
| — | `CalcFrequencia` | faltas=0, totalDias=0 | nil |
| — | `CalcResultado` | mediaAnual=nil, freq=80 %, abertos=0 | SituacaoSemDados |
| — | `CalcResultado` | media=7,0, freq=80 %, abertos=2 | SituacaoEmCurso |

---

## 3. Modelo de dados

### 3.1 Estratégia: sem nova tabela persistida

O M5 **não cria nenhuma tabela nova**, por três razões:

1. **ADR-0002** proíbe persistir nota calculada exceto o fechamento (já entregue em `nota_fechada`).
2. **RNF-05** confirma volume pequeno (≤ 12 alunos × 8 disciplinas × 4 bimestres = 384 células por turma). Uma query única por turma é suficiente para montar o quadro completo em menos de 100 ms.
3. **Consistência**: persistir o resultado final criaria uma segunda fonte de verdade que poderia dessincronizar de `nota_fechada` ou `chamada` se um bimestre fosse reaberto.

### 3.2 Fontes dos dados por operação

| Dado | Fonte | Observação |
| --- | --- | --- |
| Nota de bimestre **fechado** | `nota_fechada.nota` (criterio `arredondada`) ou `nota_fechada.nota_exata` (criterio `exata`) | Colunas já existem na migração 000007 |
| Nota de bimestre **aberto** | `CalcNota` aplicado sobre `avaliacao` + `objetivo_turma` via query SQL agregada por `(aluno_id, turma_disciplina_id)` | Uma única query por turma; Go aplica `CalcNota` em cada linha |
| Faltas | `chamada` (estado `F` e `FJ`) por `(aluno_id, bimestre_id)` | Query agregada: `COUNT(*) FILTER (WHERE estado = 'F')` e idem para `FJ` |
| Total de dias letivos | `dia_letivo` com `letivo = true` e chamada lançada para o aluno, por bimestre | Exclui dias sem chamada (RN-07) |
| Média anual | `CalcMedia` em Go a partir das notas bimestrais | Nunca em SQL |
| Frequência | `CalcFrequencia` em Go | Nunca em SQL |
| Resultado final | `CalcResultado` em Go | Nunca em SQL |

### 3.3 Query de suporte: agregação única por turma

O repositório expõe uma função que retorna, em uma única query, todas as células abertas do quadro de médias para uma turma:

```sql
-- Células abertas (bimestres sem fechamento ativo)
SELECT
    a.aluno_id,
    ot.turma_disciplina_id,
    ot.bimestre_id,
    COUNT(*) FILTER (WHERE ot.ativo)                         AS cadastrados,
    COUNT(*) FILTER (WHERE ot.ativo AND a.estado IN ('A','NA')) AS avaliados,
    COUNT(*) FILTER (WHERE ot.ativo AND a.estado = 'A')      AS atingidos
FROM avaliacao a
JOIN objetivo_turma ot ON a.objetivo_turma_id = ot.id
JOIN turma_disciplina td ON ot.turma_disciplina_id = td.id
WHERE td.turma_id = $1
  AND NOT EXISTS (
      SELECT 1 FROM fechamento f
      WHERE f.turma_disciplina_id = ot.turma_disciplina_id
        AND f.bimestre_id = ot.bimestre_id
        AND f.situacao = 'fechado'
  )
GROUP BY a.aluno_id, ot.turma_disciplina_id, ot.bimestre_id
```

O serviço combina esses resultados com os valores de `nota_fechada` para os bimestres fechados e passa tudo para as funções do pacote `calculo`. Não há laço por aluno: a lógica de Go processa a projeção plana da query.

---

## 4. Serviços

### 4.1 `internal/servico/boletim`

Responsabilidade: montar `DadosBoletim` e gerar o PDF.

```go
package boletim

import (
    "context"
    "io"
    "github.com/google/uuid"
)

// DadosBoletim é o DTO completo que alimenta a tela e o PDF (RF-BOL-04).
// Nenhum campo financeiro (regra inegociável 13).
type DadosBoletim struct {
    Escola           DadosEscola
    AnoLetivo        string
    Turma            string
    Aluno            DadosAluno
    Responsavel      string // nome do responsável principal (D-07)
    Disciplinas      []DisciplinaBoletim
    FaltasAnuais     int    // F + FJ no ano inteiro
    FrequenciaAnual  *decimal.Decimal // nil = sem chamadas
    Resultado        calculo.ResultadoFinal
    CriterioUsado    string // "cadastrados" ou "avaliados" (memória parcial RF-BOL-08)
}

type DisciplinaBoletim struct {
    Nome        string
    Notas       [4]*decimal.Decimal // nil = "—"
    MediaAnual  *decimal.Decimal    // nil = "—"
    Faltas      [4]calculo.ResultadoFaltas
    Resultado   calculo.ResultadoFinal
}

type DadosAluno struct {
    ID             uuid.UUID
    Nome           string
    Numero         int
    DataNascimento string
}

type DadosEscola struct {
    Nome     string
    Endereco string
    // LogoAnexoID omitido aqui; o serviço resolve o arquivo antes de passar ao template
}

// Servico é o serviço de boletim.
type Servico struct { /* deps: repositorio, calculo config */ }

// MontarBoletim monta DadosBoletim para o aluno indicado.
// Aplica ADR-0004: retorna ErrNaoEncontrado se o aluno não pertence
// a turma acessível ao usuário da sessão.
func (s *Servico) MontarBoletim(ctx context.Context, alunoID uuid.UUID, sessaoUsuarioID uuid.UUID) (DadosBoletim, error)

// GerarPDF renderiza o template HTML no servidor e escreve o PDF em w.
// Usa html/template da stdlib; nenhuma biblioteca externa de PDF (regra stack).
// A saída é HTML para impressão via print CSS (media="print"), que o navegador
// converte em PDF com Ctrl+P ou via cabeçalho Content-Disposition: attachment.
// Tempo alvo: ≤ 3 s (RNF-03).
func (s *Servico) GerarPDF(ctx context.Context, dados DadosBoletim, w io.Writer) error
```

**Nota sobre PDF:** o endpoint `GET /alunos/{id}/boletim.pdf` responde com `Content-Type: text/html; charset=utf-8` e `Content-Disposition: attachment; filename="boletim-<nome>-<ano>.html"`. O arquivo é um HTML com CSS de impressão (`@media print`) que os navegadores e ferramentas de leitura convertem em PDF. Isso evita dependência de biblioteca externa, cumpre a restrição da stack e entrega o layout da planilha (estrutura tabular).

### 4.2 `internal/servico/analise`

Responsabilidade: alertas, G3 e G6. Todos os dados vêm de queries únicas por turma.

```go
package analise

import (
    "context"
    "github.com/google/uuid"
)

// Alerta representa um item do painel (RF-ANA-05).
type Alerta struct {
    Tipo        string // "objetivo_critico", "frequencia_em_risco", "cobertura_baixa", "registro_em_atraso"
    Severidade  string // "alta", "media"
    Descricao   string
    LinkAcao    string // rota relativa para a tela de ação
}

// CelulaG3 é uma célula da matriz objetivo × aluno.
type CelulaG3 struct {
    ObjetivoTurmaID uuid.UUID
    AlunoID         uuid.UUID
    Estado          string          // "A", "NA", "NAV"
    TaxaExito       *decimal.Decimal // proporção de alunos A / alunos avaliados neste objetivo
}

// CoberturaG6 é a cobertura de uma disciplina em um bimestre.
type CoberturaG6 struct {
    DisciplinaID   uuid.UUID
    DisciplinaNome string
    BimestreNumero int
    Avaliados      int
    Cadastrados    int
    Cobertura      *decimal.Decimal // nil quando cadastrados == 0
}

// Servico é o serviço de análise.
type Servico struct { /* deps: repositorio */ }

// ListarAlertas retorna os alertas ativos para o usuário da sessão (RF-ANA-05).
// Filtros ativos na Fase 1: objetivo_critico, frequencia_em_risco,
// cobertura_baixa, registro_em_atraso. Sem dado financeiro.
func (s *Servico) ListarAlertas(ctx context.Context, turmaID uuid.UUID, sessaoUsuarioID uuid.UUID) ([]Alerta, error)

// MatrizObjetivoAluno retorna os dados para G3 (RF-ANA-01, D-04).
// Uma única query: sem laço por objetivo no serviço.
func (s *Servico) MatrizObjetivoAluno(ctx context.Context, turmaID, disciplinaID, bimestreID uuid.UUID, sessaoUsuarioID uuid.UUID) ([]CelulaG3, error)

// CoberturasPorDisciplina retorna os dados para G6 (RF-ANA-01, D-04).
// Uma query por turma + bimestre.
func (s *Servico) CoberturasPorDisciplina(ctx context.Context, turmaID, bimestreID uuid.UUID, sessaoUsuarioID uuid.UUID) ([]CoberturaG6, error)
```

### 4.3 `internal/servico/quadro`

Responsabilidade: montar o quadro de médias por turma.

```go
package quadro

// CelulaQuadro representa uma nota bimestral no quadro.
type CelulaQuadro struct {
    AlunoID          uuid.UUID
    AlunoNome        string
    AlunoNumero      int
    DisciplinaID     uuid.UUID
    DisciplinaNome   string
    Notas            [4]*decimal.Decimal // nil = "—"
    MediaAnual       *decimal.Decimal    // nil = "—"
    FaltasAnuais     int
    FrequenciaAnual  *decimal.Decimal
    Resultado        calculo.ResultadoFinal
}

// Servico é o serviço de quadro de médias.
type Servico struct { /* deps: repositorio */ }

// MontarQuadro retorna o quadro completo da turma (RF-BOL-03).
// Uma única agregação por turma (H-502): o repositório executa uma query plana
// e o serviço aplica CalcNota, CalcMedia, CalcFaltas, CalcFrequencia,
// CalcResultado para cada célula.
func (s *Servico) MontarQuadro(ctx context.Context, turmaID uuid.UUID, sessaoUsuarioID uuid.UUID) ([]CelulaQuadro, error)
```

---

## 5. API — novos endpoints

Todos seguem a base `/api/v1`. A autorização segue ADR-0004: sem vínculo → 404, com vínculo sem permissão → 403. A coordenação e o administrador têm acesso de leitura a todas as turmas.

### 5.1 `GET /turmas/{id}/medias`

Quadro aluno × disciplina × bimestre (RF-BOL-03, H-502).

**Auth:** qualquer perfil com vínculo na turma.

**Resposta 200:**

```json
{
  "turmaId": "uuid",
  "anoLetivo": "2026",
  "criterioUsado": "cadastrados",
  "alunos": [
    {
      "id": "uuid",
      "numero": 1,
      "nome": "Ana",
      "disciplinas": [
        {
          "id": "uuid",
          "nome": "Matemática",
          "notas": [7.4, 8.2, null, null],
          "mediaAnual": 7.8,
          "faltasAnuais": 3,
          "frequenciaAnual": 93.9,
          "resultado": "em_curso"
        }
      ]
    }
  ]
}
```

- `notas`: array de 4 posições (bimestres 1–4); `null` exibe "—" na tela.
- `resultado`: valores de `SituacaoResultado` em `snake_case`.

### 5.2 `GET /turmas/{id}/alunos/{alunoId}/boletim`

Boletim individual em JSON (RF-BOL-04, H-504).

**Auth:** professor com vínculo em qualquer disciplina da turma (vê somente) + regente + coordenação + admin.

**Resposta 200:**

```json
{
  "escola": { "nome": "Escola Municipal ...", "endereco": "..." },
  "anoLetivo": "2026",
  "turma": "4º B",
  "aluno": {
    "id": "uuid",
    "numero": 7,
    "nome": "Maria",
    "dataNascimento": "2016-03-12"
  },
  "responsavelPrincipal": "João Silva",
  "disciplinas": [
    {
      "id": "uuid",
      "nome": "Matemática",
      "area": "Ciências Exatas",
      "ordem": 1,
      "notas": [7.4, 8.2, null, null],
      "mediaAnual": 7.8,
      "faltas": [
        { "total": 2, "justificadas": 0 },
        { "total": 1, "justificadas": 1 },
        { "total": 0, "justificadas": 0 },
        { "total": 0, "justificadas": 0 }
      ],
      "resultado": "em_curso"
    }
  ],
  "faltasAnuais": 3,
  "faltasJustificadasAnuais": 1,
  "frequenciaAnual": 93.9,
  "resultado": "em_curso",
  "criterioUsado": "cadastrados"
}
```

### 5.3 `GET /turmas/{id}/alunos/{alunoId}/boletim.html`

Boletim individual para impressão/PDF (RF-BOL-04, RF-BOL-05, RF-BOL-06).

**Auth:** mesma regra do endpoint anterior.

**Resposta 200:** `Content-Type: text/html; charset=utf-8`, `Content-Disposition: attachment; filename="boletim-<nome-aluno>-<ano>.html"`.

Corpo: HTML com CSS de impressão (`@media print`) renderizado por `html/template`. Inclui marca de confidencialidade (regra inegociável 12). O download é registrado em `auditoria` com `acao = "exportar"`.

### 5.4 `GET /turmas/{id}/alertas`

Alertas ativos para o painel (RF-ANA-05, H-505).

**Auth:** qualquer perfil com vínculo na turma.

**Parâmetros de query:** nenhum obrigatório (retorna todos os alertas da turma).

**Resposta 200:**

```json
{
  "alertas": [
    {
      "tipo": "objetivo_critico",
      "severidade": "alta",
      "descricao": "Objetivo 'Classificação proparoxítona' com êxito de 25% (3/12 alunos)",
      "linkAcao": "/turmas/uuid/avaliacao?disciplina=uuid&bimestre=uuid"
    },
    {
      "tipo": "frequencia_em_risco",
      "severidade": "alta",
      "descricao": "Maria (nº 3): frequência acumulada de 72.0%",
      "linkAcao": "/turmas/uuid/chamada",
      "aluno": { "id": "uuid", "numero": 3, "nome": "Maria" },
      "frequencia": "72.0"
    },
    {
      "tipo": "cobertura_baixa",
      "severidade": "media",
      "descricao": "Matemática com 45% de objetivos avaliados a 14 dias do fim do bimestre",
      "linkAcao": "/turmas/uuid/avaliacao?disciplina=uuid"
    },
    {
      "tipo": "registro_em_atraso",
      "severidade": "media",
      "descricao": "3 dias letivos sem chamada lançada",
      "linkAcao": "/turmas/uuid/chamada"
    }
  ],
  "frequenciaEmRiscoForaDaLista": 0
}
```

Desde a D-79 C (2026-11-15), `aluno` e `frequencia` (texto decimal) só vêm no tipo `frequencia_em_risco` e valem `null` nos demais; `frequenciaEmRiscoForaDaLista` é um inteiro (0 quando o corte em 5 não esconde nenhum aluno com frequência em risco).

**Gatilhos dos alertas (RF-ANA-05, especificação "Alertas"):**

| Tipo | Gatilho |
| --- | --- |
| `objetivo_critico` | Taxa de êxito < 50 % com ao menos 8 alunos avaliados |
| `frequencia_em_risco` | Frequência acumulada < 80 % |
| `cobertura_baixa` | Cobertura < 60 % com bimestre a ≤ 15 dias do fim |
| `registro_em_atraso` | 3 ou mais dias letivos sem chamada |

Limite de exibição no painel: os 5 alertas de maior severidade (alta antes de média, mais recente antes do mais antigo dentro da mesma severidade).

### 5.5 `GET /analise/matriz`

Mapa de calor objetivo × aluno — G3 (RF-ANA-01 parcial, H-506).

**Auth:** professor com vínculo na disciplina indicada + coordenação + admin.

**Parâmetros obrigatórios:** `turmaId`, `disciplinaId`, `bimestreId`.

**Resposta 200:**

```json
{
  "bimestreNumero": 2,
  "disciplina": "Matemática",
  "objetivos": [
    { "id": "uuid", "descricao": "Classificação proparoxítona", "referencia": "LP-07", "ordem": 1 }
  ],
  "alunos": [
    { "id": "uuid", "numero": 1, "nome": "Ana" }
  ],
  "celulas": [
    {
      "objetivoTurmaId": "uuid",
      "alunoId": "uuid",
      "estado": "A",
      "taxaExito": 0.917
    }
  ]
}
```

- `taxaExito` é a proporção de alunos com estado `A` sobre os que têm estado `A` ou `NA` naquele objetivo. Usado para colorir a célula de calor.

### 5.6 `GET /analise/cobertura`

Cobertura do bimestre por disciplina — G6 (RF-ANA-01 parcial, H-507).

**Auth:** qualquer perfil com vínculo na turma.

**Parâmetros obrigatórios:** `turmaId`, `bimestreId`.

**Resposta 200:**

```json
{
  "bimestreNumero": 2,
  "coberturas": [
    {
      "disciplinaId": "uuid",
      "disciplinaNome": "Matemática",
      "avaliados": 22,
      "cadastrados": 46,
      "cobertura": 0.478
    }
  ]
}
```

---

## 6. Telas (frontend)

### 6.1 Quadro de médias — `/turmas/:id/quadro`

Rota nova no cliente React. Consome `GET /turmas/{id}/medias`.

**Estrutura:** tabela responsiva com linhas de aluno e colunas de disciplina. Cada célula exibe:
- Nota por bimestre (4 sub-colunas) ou "—" quando `null`.
- Média anual ou "—".
- Situação: ícone colorido (`aprovado` = verde, `reprovado_*` = vermelho, `em_curso` = cinza, `sem_dados` = cinza).

**Comportamento:**
- Clique no nome do aluno navega para `/turmas/:id/alunos/:alunoId/boletim`.
- A cor **nunca** carrega sozinha o significado: célula reprovada traz a letra abreviada da situação (regra inegociável 10).
- Célula `null` exibe "—", nunca "0".

### 6.2 Boletim individual — `/turmas/:id/alunos/:alunoId/boletim`

Consome `GET /turmas/{id}/alunos/{alunoId}/boletim`.

**Estrutura:** layout idêntico ao da planilha — disciplinas agrupadas por área, quatro colunas de bimestre, coluna de média anual, coluna de faltas (formato "7 (2 just.)"), frequência, resultado. Rodapé com responsável principal, frequência anual e resultado final.

**Botão "Baixar boletim":** faz `GET .../boletim.html` e dispara o download.

**Nota nula:** exibe "—" (texto, não zero).
**Faltas:** formato "7 (2 just.)" quando há justificadas; "7" quando não há.

### 6.3 Painel de alertas

Integrado ao painel existente (`/`). Consome `GET /turmas/{id}/alertas` com a turma do seletor de contexto.

**Componente `AlertasPanel`:**
- Exibe até 5 alertas com ícone de severidade (alta = triângulo vermelho, média = triângulo âmbar).
- Cada alerta é um link clicável que navega para `linkAcao`.
- Quando não há alertas: mensagem neutra "Nenhum alerta para esta turma".
- Sem dado financeiro em nenhum alerta (regra inegociável 13).

### 6.4 G3 — Mapa de calor

Integrado à tela de avaliação existente (`/turmas/:id/avaliacao`), como aba ou seção colapsável "Mapa de calor". Consome `GET /analise/matriz`.

**Componente `MatrizCalor`:**
- Mesma grade da avaliação (objetivo × aluno), mas as células exibem cor de calor proporcional a `taxaExito`:
  - 0 % = âmbar escuro, 100 % = verde, gradiente entre os dois.
- A letra do estado (`A`, `NA`, `NAV`) continua presente em cada célula — a cor é complementar, nunca única portadora do significado (regra inegociável 10).
- Alvo de toque mínimo de 44 × 44 px (regra inegociável 10).
- Filtros: disciplina e bimestre do seletor de contexto.

### 6.5 G6 — Cobertura por disciplina

Integrado ao painel (`/`) ou à tela de objetivos. Consome `GET /analise/cobertura`.

**Componente `CoberturaProgress`:**
- Uma barra de progresso por disciplina com o valor percentual numérico ao lado.
- Rótulo: "22 de 46 objetivos avaliados (47,8%)".
- Sem dado financeiro.

---

## 7. Template HTML do boletim

O template em `internal/servico/boletim/template_boletim.html` (renderizado por `html/template`) deve conter os seguintes campos e seções.

### 7.1 Cabeçalho

- Logotipo da escola (resolvido antes da renderização: caminho absoluto do arquivo).
- Nome da escola, endereço.
- Título: "BOLETIM ESCOLAR — ANO LETIVO {AnoLetivo}".
- Turma, nome do aluno, número de chamada, data de nascimento.
- Nome do responsável principal.

### 7.2 Corpo — tabela de notas

| Área / Disciplina | 1º Bim | 2º Bim | 3º Bim | 4º Bim | Média Anual | Faltas | Resultado |
| --- | --- | --- | --- | --- | --- | --- | --- |

- Nota nula exibe "—" (nunca "0").
- Faltas no formato "7 (2 just.)" ou "7" (D-05).
- Resultado por disciplina: "Aprovado", "Reprovado — nota", "Reprovado — frequência", "Em curso", "Sem dados".

### 7.3 Rodapé

- Frequência anual: "{FrequenciaAnual}% (Faltas: {FaltasAnuais}, sendo {FaltasJustificadas} justificadas)".
- Resultado final do aluno: texto legível.
- Linha para assinatura do responsável.
- **Marca de confidencialidade** (regra inegociável 12): "DOCUMENTO CONFIDENCIAL — USO RESTRITO À FAMÍLIA E À ESCOLA — Exportação registrada em {DataExportacao}".

### 7.4 CSS de impressão

- `@media print { body { ... } }` com margens, fonte sem serifa, cabeçalho em cada página.
- `page-break-after: always` após o rodapé (para boletins múltiplos futuros, RF-BOL-07).
- Contrastes conformes WCAG 2.1 AA (regra inegociável 10).

---

## 8. Novos códigos de erro

Seguem o catálogo de `docs/arquitetura/api.md`.

| Código | Status | Quando |
| --- | --- | --- |
| `BOLETIM_ALUNO_NAO_ENCONTRADO` | 404 | Aluno inexistente ou fora do alcance do usuário (ADR-0004) |
| `QUADRO_TURMA_NAO_ENCONTRADA` | 404 | Turma inexistente ou fora do alcance |
| `ALERTA_TURMA_NAO_ENCONTRADA` | 404 | Turma inexistente ou fora do alcance ao buscar alertas |
| `ANALISE_DISCIPLINA_FORA_DA_TURMA` | 422 | `disciplinaId` passado não pertence à turma indicada em G3 |
| `ANALISE_BIMESTRE_INVALIDO` | 422 | `bimestreId` não pertence ao ano letivo da turma |
| `BOLETIM_PDF_FALHOU` | 500 | Erro na renderização do template (detalhe só no log) |

---

## 9. Casos de teste de integração

Os CTs a seguir exigem `ALCANCE_BANCO_TESTE_URL` e são ignorados sem ela. Numerados a partir de CT-36 (CT-26 a CT-29 e CT-36 a CT-39 estão livres; usamos CT-36 em diante para o M5).

| CT | Cenário | Resultado esperado |
| --- | --- | --- |
| CT-36 | Quadro de médias com 2 bimestres fechados e 2 abertos | Notas fechadas vêm de `nota_fechada`; notas abertas calculadas ao vivo; resultado "em_curso" |
| CT-37 | Frequência com dias sem chamada lançada | Dias sem chamada não entram em `totalDias` (RN-07); frequência calculada apenas sobre dias com chamada |
| CT-38 | Aluno com 40 faltas em 202 dias, média 7,0 | Frequência = (202−40)/202×100 = 80,2 % → aprovado (> 75 %) |
| CT-39 | Aluno com 55 faltas em 202 dias, média 7,0 | Frequência = (202−55)/202×100 = 72,8 % → reprovado por frequência (CT-14 em integração) |
| CT-45 | Nota nula exibida como "—" no quadro e no boletim JSON | Campos `nota` e `mediaAnual` são `null` no JSON; tela não exibe "0" |
| CT-46 | Boletim com 7 faltas totais e 2 justificadas | Campo `faltas` do JSON: `{ "total": 7, "justificadas": 2 }`; template HTML renderiza "7 (2 just.)" |
| CT-47 | Alerta de frequência em risco disparado | Aluno com frequência acumulada < 80 %: `GET /turmas/{id}/alertas` retorna item com `tipo: "frequencia_em_risco"` |
| CT-48 | Alerta de objetivo crítico disparado | Objetivo com êxito < 50 % e ≥ 8 alunos avaliados: retorna `tipo: "objetivo_critico"` |
| CT-49 | G3 retorna todos os estados de uma turma de 12 alunos × 57 objetivos | Uma única consulta HTTP; `celulas` contém 684 células (ou menos, se nem todas avaliadas) |
| CT-50 | G6 retorna cobertura zero quando nenhum objetivo foi avaliado | `cobertura: null` na disciplina sem avaliações (não zero) |
| CT-51 | Professor sem vínculo acessa `GET /turmas/{id}/medias` | 404 (ADR-0004) |
| CT-52 | Boletim HTML não contém nenhuma referência a valor financeiro | Nenhum campo de mensalidade, parcela ou saldo no template ou no JSON (regra 13) |
| CT-53 | Mudança de `criterio_media_anual` não afeta bimestres fechados | `nota_fechada` mantém valor original; somente bimestres abertos recomputam (ADR-0009 item 5) |
| CT-54 | Boletim HTML gerado em ≤ 3 s em banco com 12 alunos × 8 disciplinas × 4 bimestres | Tempo de resposta do `GET .../boletim.html` ≤ 3 000 ms (RNF-03) |

---

## 10. Permissões

Segue a matriz de permissões da especificação. A regra geral é ADR-0004.

| Recurso | Professor (disciplina) | Professor regente | Coordenação | Administrador | Sem vínculo |
| --- | --- | --- | --- | --- | --- |
| `GET /turmas/{id}/medias` | L | L | L | L | 404 |
| `GET .../boletim` | L (vê) | L (vê) | L | L | 404 |
| `GET .../boletim.html` | L | L | L | L | 404 |
| `GET /turmas/{id}/alertas` | L | L | L | L | 404 |
| `GET /analise/matriz` | L (sua disciplina) | L | L | L | 404 |
| `GET /analise/cobertura` | L | L | L | L | 404 |

---

## 11. Rastreabilidade

| Requisito | História | Endpoint | Testes |
| --- | --- | --- | --- |
| RF-BOL-01 | H-502 | `GET /turmas/{id}/medias` | CT-36, CT-45, CT-51 |
| RF-BOL-02 | H-501 | idem | CT-10, CT-12, CT-13, CT-37, CT-38, CT-39 |
| RF-BOL-03 | H-502 | idem | CT-36 |
| RF-BOL-04 | H-504 | `GET .../boletim`, `GET .../boletim.html` | CT-46, CT-52, CT-54 |
| RF-BOL-05 | H-504 | idem | CT-37, CT-38, CT-46 |
| RF-BOL-06 | H-501, H-504 | idem | CT-14, CT-15, CT-38, CT-39 |
| RF-ANA-01 (G3) | H-506 | `GET /analise/matriz` | CT-49 |
| RF-ANA-01 (G6) | H-507 | `GET /analise/cobertura` | CT-50 |
| RF-ANA-03 | H-101 | `GET/PUT /escola` | CT-53 |
| RF-ANA-04 | H-506, H-507 | parâmetros de query | CT-49 |
| RF-ANA-05 | H-505 | `GET /turmas/{id}/alertas` | CT-47, CT-48 |
| RN-06 | H-501 | `calculo.CalcMedia` | CT-10, CT-17, CT-18 |
| RN-07 | H-501 | `calculo.CalcFaltas`, `calculo.CalcFrequencia` | CT-12, CT-13, CT-37 |
| RN-08, RN-14 | H-501 | `calculo.CalcResultado` | CT-14, CT-15, CT-38, CT-39 |
| ADR-0009 (criterio_media_anual) | H-101, H-501 | `calculo.CalcMedia` | CT-17, CT-18, CT-53 |

---

## 12. Definição de pronto do M5

O marco está pronto quando todos os critérios abaixo forem cumpridos:

1. **Cálculo puro:** `CalcMedia`, `CalcFaltas`, `CalcFrequencia`, `CalcResultado` com 100 % de cobertura de linha; CT-10, CT-12 a CT-15, CT-17 e CT-18 verdes.
2. **Quadro de médias:** exibe "—" para bimestres sem dados; zero nunca aparece onde a nota é nula.
3. **Boletim JSON e HTML:** formato correto das faltas ("7 (2 just.)"), nota nula "—", responsável principal, resultado final textual, marca de confidencialidade.
4. **Boletim HTML gerado em ≤ 3 s** sobre banco com 12 alunos × 8 disciplinas × 4 bimestres (CT-54, RNF-03).
5. **Alertas:** aparecem no painel com ícone de severidade e link para a tela de ação; os quatro tipos cobertos (CT-47, CT-48).
6. **G3 e G6:** renderizados no frontend; G3 em uma passagem para 60 × 30 (H-506).
7. **Sem dado financeiro** em nenhuma tela, resposta JSON ou template HTML (CT-52, regra inegociável 13).
8. **Autorização:** professor sem vínculo recebe 404 (CT-51, ADR-0004).
9. **Download auditado:** `GET .../boletim.html` gera linha em `auditoria` com `acao = "exportar"` (regra inegociável 12, RNF-15).
10. **Capturas de tela** do quadro de médias, do boletim em tela e dos alertas salvas em `docs/telas/m5/` (skill `ferramentas/telas`).
11. **Documentação atualizada:** `modelo-de-dados.md`, `api.md`, `rastreabilidade.md` e `backlog-fase-1.md` refletem este contrato.
