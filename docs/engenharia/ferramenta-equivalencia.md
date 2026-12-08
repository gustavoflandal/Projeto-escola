# Ferramenta de equivalência (`ferramentas/equivalencia`)

## Propósito

Provar que a refatoração do cálculo do M8 não mudou nenhuma nota do modelo Brasil (ADR-0017, item 7; contrato do M8, seção 12.3). A ferramenta fala **só com a API HTTP**: não acessa o banco nem importa `internal/servico`. Por isso a mesma ferramenta serve antes e depois da mudança, e a API é a superfície estável entre as duas versões.

Ela entra como administrador (login com cookie de sessão; só faz `GET`, então não precisa do token CSRF) e percorre todas as turmas.

## O que é capturado

Um arquivo por recurso, em JSON canônico (chaves ordenadas, recuo de dois espaços; a ordem das listas é preservada, porque é comportamento da API).

| Arquivo | Rota |
| --- | --- |
| `medias/<turma>.json` | `GET /turmas/{id}/medias` |
| `alertas/<turma>.json` | `GET /turmas/{id}/alertas` |
| `boletim/<turma>/<aluno>.json` | `GET /turmas/{id}/alunos/{alunoId}/boletim` |
| `boletim/<turma>/<aluno>.html` | `GET /turmas/{id}/alunos/{alunoId}/boletim.html`, normalizado |
| `painel-resumo/<turma>/periodo-<n>.json` | `GET /painel/resumo?turmaId=&periodoId=`, para cada período de `GET /painel/periodos?turmaId=` |

Os alunos vêm de `GET /turmas/{id}/alunos?incluirInativos=true`, então o aluno transferido também entra. Resposta diferente de 200 não aborta a captura: o status e o corpo viram o conteúdo do arquivo, e a mudança de status aparece como diferença.

Efeito colateral conhecido: `boletim.html` é uma exportação e registra um evento na auditoria (regra inegociável 12). Cada captura acrescenta esses registros ao banco de demonstração; eles não entram em nenhum arquivo capturado.

## Como usar

```
go build -o bin/equivalencia.exe ./ferramentas/equivalencia

# gravar uma linha de base (padrões: -email admin@demo.alcance, -senha Demonstracao-2026)
equivalencia gravar -url http://localhost:8091 -dir ferramentas/equivalencia/linha-de-base

# comparar a linha de base com outra gravação ou com a captura ao vivo
equivalencia comparar -base ferramentas/equivalencia/linha-de-base -nova <outro-diretorio>
equivalencia comparar -base ferramentas/equivalencia/linha-de-base -url http://localhost:8091
```

Código de saída: `0` sem diferença, `1` com diferença, `2` erro de uso ou de execução. `gravar` apaga e recria apenas as pastas `medias`, `alertas`, `boletim` e `painel-resumo` do diretório indicado.

### Regra da comparação

Cada campo da linha de base precisa ter o mesmo valor na captura nova.

- Campo que só existe na captura nova: **ignorado** (o M8 acrescenta campos).
- Campo ausente na nova, ou valor diferente: **diferença**. Números são comparados pelo texto exato (`"7.4"` difere de `"7.40"`), sem passar por ponto flutuante.
- Lista com tamanho diferente: **diferença** (um aluno, disciplina ou período a mais ou a menos é outro conjunto de dados; elementos de lista não são "campos"). Se o M8 precisar acrescentar elementos a alguma lista, esta regra deve ser reavaliada com o `guardiao-calculo`.
- Arquivo da linha de base que falta na captura nova: diferença. Arquivo só da captura nova: ignorado.
- `boletim.html` é comparado linha a linha, e a saída aponta a primeira linha que difere.

Cada diferença sai com o arquivo, o caminho (`$.alunos[3].disciplinas[0].notas[1]`) e os valores antigo e novo.

## Normalizações (lista completa)

Só entra o que muda entre duas execuções sobre o mesmo banco, sem mudança de dado. Dado pedagógico nunca é normalizado.

1. `boletim.html`: o carimbo "Exportação registrada em DD/MM/AAAA às HH:MM." (`GeradoEm`, gerado com a hora do pedido) vira `Exportação registrada em <CARIMBO>.`.
2. `boletim.html`: quebras de linha `CRLF` viram `LF` (higiene de arquivo).

O JSON da API não tem campo volátil: duas gravações seguidas sobre o mesmo banco deram 98 arquivos idênticos. A data de nascimento do aluno, no boletim, é dado e permanece. Qualquer normalização nova entra em `canonico.go` e nesta lista.

## Linha de base atual

**Atual: `ferramentas/equivalencia/linha-de-base-d79/`**, gravada em 2026-11-15 sobre o mesmo `alcance_equiv_demo`, com o código da [D-79 C](../produto/decisoes-pendentes.md#d-79--alerta-frequência-em-risco-nome-do-aluno-e-corte-em-5-alertas-) (commit `55eae50`). Antes da gravação, a comparação contra `linha-de-base-m8b-final/` deu **3 diferenças**, todas em `$.alertas[2..4].descricao` do 4ºB. Nelas, o texto "Aluno com frequência acumulada de X%" passa a ter o nome e o número do aluno.
- A ordem, os percentuais, o corte em 5 e os demais alertas não mudam.
- Os campos `aluno`, `frequencia` e `frequenciaEmRiscoForaDaLista` são acréscimos ao JSON. O 4ºB ficou com `frequenciaEmRiscoForaDaLista: 1`, a aluna empatada em 79,8% que o número de chamada tira da lista.
- O `guardiao-calculo` aprovou a lista. Depois da gravação, a comparação deu `Sem diferenças: 98 arquivos da linha de base conferidos.`

**Anterior: `ferramentas/equivalencia/linha-de-base-m8b-final/`**, gravada em 2026-11-15 sobre o mesmo `alcance_equiv_demo`, com o código final do M8b (commit `1d8cfef`). A comparação com ela, logo depois da gravação, deu `Sem diferenças: 98 arquivos da linha de base conferidos.`

A gravação seguiu a comparação contra `linha-de-base-m8b/`, que deu **exatamente 28 diferenças**, uma em cada boletim HTML do 7ºA. Em cada um, a única mudança é a linha `<div>—: sem aula registrada na disciplina.</div>` acrescentada depois da 301: é a legenda do "—", do bloco 3, e não traz dado. O `guardiao-calculo` aprovou essa diferença na revisão final (T12). A correção da T12 (`PeriodosAbertos` ignora o vínculo desativado) não mudou nenhum valor do demo.

**Anterior: `ferramentas/equivalencia/linha-de-base-m8b/`**, gravada em 2026-11-15 sobre o mesmo `alcance_equiv_demo`, com o código do M8b depois do bloco 2 (frequência por disciplina e total, [ADR-0019](../arquitetura/adr/0019-frequencia-por-disciplina.md), commit `aae90d5`). A comparação com ela, logo depois da gravação, deu `Sem diferenças: 98 arquivos da linha de base conferidos.`

### Passo do M8b (T9)

1. **Migração.** O servidor do M8b subiu sobre o `alcance_equiv_demo`, que estava na versão 17 com 25 fechamentos. A `000018` levou o banco à versão 18, sem marca de falha, e preencheu a `frequencia_fechada` com 260 linhas de escopo `turma` e 56 de escopo `disciplina`.
2. **Comparação com a `linha-de-base-d71/`.** Deu 1151 diferenças, todas declaradas na seção 11 do [contrato do M8b](../arquitetura/marcos/m8b-frequencia-por-disciplina.md):
   - **7ºA, 1148 diferenças.** No demo, só Matemática tem chamada por disciplina. As outras 7 disciplinas passam a mostrar frequência nula ("—") e 0 faltas: 196 `frequenciaAnual`, 196 `faltasAnuais` e 728 `faltas[].total`. Os 28 boletins em HTML ganham a coluna "Frequência" e a frase da D-75. A frequência de Matemática e a total não mudam.
   - **4ºB, 3 diferenças.** Só a ordem dos alertas, do mais em risco para o menos (D-74). Os 12 boletins, em JSON e em HTML, ficam idênticos.
   - Nenhuma nota, média, resultado ou tamanho de lista muda. O painel não tem diferença.
3. **Aprovação.** O `guardiao-calculo` recontou as 1151 diferenças e recalculou à mão, a partir da chamada, 1991 valores do quadro e do boletim e 156 do painel. Os 316 valores congelados conferem com os calculados ao vivo, linha a linha. O parecer aprovou a lista.
4. **Linha de base nova.** Gravada em `linha-de-base-m8b/`. A `linha-de-base-d71/` e a original ficam guardadas.

**Ressalva do parecer.** O passo 2 da seção 11 do contrato não foi feito: migrar com o código antigo e obter diferença vazia. Ele é compensado pela comparação dos valores congelados com os calculados ao vivo e pelo recálculo completo.

Os limites do que a T9 prova estão no CT-M8b-10, e os testes de banco os cobrem:
- os valores congelados são iguais aos calculados ao vivo, então a T9 não distingue leitura congelada de leitura ao vivo (CT-M8b-03, 03b, 09 e 14);
- não há fechamento reaberto no demo (CT-M8b-03b);
- com o ano aberto, todo resultado é "em curso" (CT-M8b-01, 01b e 06);
- o aluno inativo do 4ºB só tem chamada no 1º período, lido ao vivo (CT-M8b-11).

**Anterior: `ferramentas/equivalencia/linha-de-base-d71/`**, gravada em 2026-11-15 sobre o mesmo `alcance_equiv_demo`, com o código do M8 depois das D-64 a D-71 (commit `044c49f`). A comparação com ela, logo depois da gravação, deu `Sem diferenças: 98 arquivos da linha de base conferidos.`
- **Diferenças aprovadas:** em relação à linha de base original, há 399 diferenças, todas declaradas na seção 15.3 do [contrato do M8](../arquitetura/marcos/m8-perfil-de-avaliacao.md). O `guardiao-calculo` as recalculou à mão e aprovou.
  - **7ºA:** 396 diferenças, só de frequência e de aulas dadas (D-71: a frequência passa a ser calculada sobre as aulas dadas).
  - **4ºB:** 3 diferenças, só na ordem dos alertas.
- **A original fica guardada:** `linha-de-base/` não é apagada. Depois da D-79, compare contra `linha-de-base-d79/`.

**Original: `ferramentas/equivalencia/linha-de-base/`** (98 arquivos: 3 turmas, 40 boletins, 12 resumos do painel), gravada sobre o código do M7b, sem nenhuma mudança de comportamento. Os dados são fictícios.

Como foi gerada:

```
docker exec alcance-db-1 createdb -U alcance alcance_equiv_demo
ALCANCE_BANCO_URL='postgres://alcance:alcance@localhost:5450/alcance_equiv_demo?sslmode=disable' \
  ALCANCE_DIR_ANEXOS=./dados/anexos-equiv go run ./ferramentas/demo
ALCANCE_BANCO_URL='postgres://alcance:alcance@localhost:5450/alcance_equiv_demo?sslmode=disable' \
  ALCANCE_PORTA=8091 ALCANCE_DIR_ANEXOS=./dados/anexos-equiv go run ./cmd/servidor
go run ./ferramentas/equivalencia gravar -url http://localhost:8091 -dir ferramentas/equivalencia/linha-de-base
```

Estabilidade: uma segunda gravação sobre o mesmo banco, comparada com a primeira, deu `Sem diferenças: 98 arquivos da linha de base conferidos.` (saída 0).

### O banco `alcance_equiv_demo` não pode ser recriado

A linha de base só é comparável **sobre o mesmo banco**. Os identificadores (UUID) de turmas, alunos e disciplinas são sorteados a cada execução do `ferramentas/demo` e fazem parte dos nomes dos arquivos e do conteúdo. O demo usa uma data fixa (2026-10-27) para gerar chamada, avaliações e fechamentos, então as notas se repetem, mas os UUIDs não. Recriar o banco invalida a linha de base. As tarefas posteriores do M8 regravam e comparam sobre o mesmo banco, sem rodar o demo de novo. Nunca use `alcance_demo` nem `alcance_teste` para isso.

## Procedimento dos quatro passos (contrato 12.3)

1. Na base do M8 (o M7b, antes de qualquer tarefa), criar `alcance_equiv_demo`, rodar o `ferramentas/demo` e gravar a linha de base. **Feito** (acima).
2. Aplicar a correção da seção 15.3 do contrato e gravar a **segunda** linha de base. A diferença entre as duas só pode estar nas médias parciais listadas ali; o `guardiao-calculo` aprova essa lista. **Feito (2026-11-14):** a captura com a correção, comparada com a primeira linha de base, deu `Sem diferenças: 98 arquivos`. A segunda linha de base é, portanto, igual à primeira, e os arquivos de `linha-de-base/` não mudaram. A lista de células alteradas é vazia, e o `guardiao-calculo` a aprovou. No demo, todo período tem 4 ou 5 objetivos, então a razão de cada célula aberta (83 com nota) já é exata com uma casa. **A equivalência não exercita a T3**, que é provada pelos testes `TestM8T3_*` ([plano do M8](planos/2026-11-14-m8-perfil-de-avaliacao.md#t3-média-parcial-concluída-em-2026-11-14)). O mesmo vale para a [D-63](../produto/decisoes-pendentes.md#d-63--precisão-da-nota-exata-na-média-anual-) (média pela fração exata), feita em seguida: sem diferenças, provada pelos testes `TestD63_*`.
3. Subir o código do M8 **sobre o mesmo banco**, sem recriar os dados. Isso exercita as migrações com dados reais de demonstração: fechamentos, avaliações e períodos abertos. 🔧 O passo tem **duas etapas**, porque a migração foi fatiada (contrato 3, 2026-11-14):
   - **`000016` (T4, aditiva): feito em 2026-11-14.** Servidor atual compilado e iniciado sobre `alcance_equiv_demo` (porta 8091), que migrou para a versão 16: 1 perfil (o ano do demo), 1 travado, 25 fechamentos com instantâneo preenchido. A comparação deu `Sem diferenças: 98 arquivos da linha de base conferidos.` (`numeric(5,2)` lido como `7.4`, sem `7.40`).
   - **`000017` (T10): feito em 2026-11-14.** Servidor da T10 compilado e iniciado sobre `alcance_equiv_demo` (porta 8091), que migrou da versão 16 para a 17 (`escola` sem as cinco colunas, `fechamento.perfil_versao` e `perfil_efetivo` `NOT NULL`, 25 fechamentos com instantâneo, nenhum nulo). Quadro, boletim (JSON e HTML), painel e alertas já calculados pelo perfil e pelo instantâneo. A comparação deu `Sem diferenças: 98 arquivos da linha de base conferidos.` (saída 0), conferida depois de cada bloco: fechamento (sem efeito na leitura), quadro, boletim e painel, grade e alertas, `000017` e escola. A linha de base não foi regravada, e o banco não foi recriado.
4. Gravar de novo e comparar com a segunda linha de base. A diferença precisa ser vazia. **Feito (2026-11-14, T10):** `equivalencia comparar -base ferramentas/equivalencia/linha-de-base -url http://localhost:8091` sobre o banco na versão 17 → `Sem diferenças: 98 arquivos da linha de base conferidos.` (saída 0).

As capturas de tela do 4ºB conferem o mesmo visualmente.

## M9a (avaliação por prova), passo 1 (2026-11-19)

Passo que faltou na T9 e foi apontado como ressalva pela revisão final do cálculo (T13). Feito depois do passo 2.

- Binário da **T2** (commit `c789d08`: código anterior, migração `000019` e ajuste do extrator), compilado num `git worktree` temporário (removido ao fim), servidor em `:8091` sobre `alcance_equiv_demo`. O banco já estava na versão 19 (sem marca de falha), aplicada antes pelo passo 2; portanto o passo exercita o código anterior lendo o esquema já migrado, e não a execução da `000019` em si.
- Comparação contra `linha-de-base-d79/`: **1 diferença em 98 arquivos**, em `alertas/<turma 7ºA>.json`, `$.alertas[0].descricao`: "53 dias letivos sem chamada lançada" → "57 …".
- Causa: a mesma do passo 2, o alerta que conta os dias letivos passados (`dl.data < now()`), dívida [D-90](../produto/decisoes-pendentes.md). A contagem cresce com o calendário (54 em 2026-11-15, 57 em 2026-11-19). Nenhum quadro, boletim (JSON e HTML), painel ou outro alerta mudou, nem o tamanho de qualquer lista.
- Nenhuma linha de base nova foi gravada; `linha-de-base-d79/` segue como a atual. Com o passo 2, os dois passos da seção 11 do [contrato do M9a](../arquitetura/marcos/m9-avaliacao-por-prova.md#11-equivalência) estão feitos.

## M9a (avaliação por prova), passo 2 (2026-11-15)

- Binário do HEAD `97a837e` (T8 concluída), servidor em `:8091` sobre `alcance_equiv_demo` (versão 19, sem migração nova), comparado contra `linha-de-base-d79/`.
- Resultado: **1 diferença em 98 arquivos**, em `alertas/<turma 7ºA>.json`, `$.alertas[0].descricao`: "53 dias letivos sem chamada lançada" → "54 …".
- Causa: o alerta conta os dias com `dl.data < now()`, e a comparação rodou depois da virada do dia em UTC. **Não é regressão do M9a**: nenhum quadro, boletim, painel, grade ou análise mudou. Registrado como dívida técnica [D-90](../produto/decisoes-pendentes.md).
- **Atenção em comparações futuras:** esse alerta depende do relógio. Uma diferença só nesse número, compatível com os dias letivos passados desde a gravação da linha de base, é esperada.
- Nenhuma linha de base nova foi gravada: `linha-de-base-d79/` segue como a atual.
