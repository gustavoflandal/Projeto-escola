# Contrato do Marco M7a — Painel de performance sobre o cálculo oficial

> Escrito antes do código, em 2026-11-13.
> Derivado de: [diagnóstico do painel](../../qualidade/revisoes/2026-11-13-painel-performance-numeros.md), decisões [D-47 a D-51](../../produto/decisoes-pendentes.md#d-47-a-d-51--números-do-painel-de-performance-), regras inegociáveis 2 e 3, RN-04, RN-07 e RN-08.

## Objetivo

O painel de performance (`/painel-performance`) passa a **exibir só o que o cálculo oficial produz**. Hoje ele tem fórmulas próprias em seis lugares (SQL, Go e React), o que gera:
- frequência de 956%;
- indicadores do topo que não batem com a tabela;
- "Aprovado"/"Reprovado" com o ano em curso.

Depois desta entrega, o painel depende do serviço do quadro de médias (`quadro.MontarQuadro`) e de funções puras do pacote `calculo`. Ele não tem SQL de nota, média, frequência ou situação.

**Critério de pronto:**
- com os dados do banco de demonstração (4ºB, 1º período, 4º período aberto):
  - a frequência da turma é **86,1%**;
  - os 11 alunos aparecem como **"Em curso"**;
  - Língua Portuguesa aparece com média **6,0 parcial**;
  - o topo e a tabela contam a mesma coisa;
- os casos CT-01 a CT-15 continuam iguais;
- o pacote `calculo` mantém 100% de cobertura;
- o serviço do painel passa de 0% a pelo menos 80% de cobertura.

## Regras de exibição (D-47 a D-51)

| Item | Regra |
| --- | --- |
| Situação do aluno (D-47) | Vem das situações de cada disciplina no quadro. Se alguma disciplina está **em curso**, o aluno está "Em curso". Senão, se alguma reprova, "Reprovado", com o detalhe "em N de M disciplinas" e o motivo (nota ou frequência). Senão, "Aprovado". Sem dados em todas, "Sem dados" |
| Período aberto (D-48) | A média da disciplina no período é a **média das notas não nulas** dos alunos ativos: a congelada se o período está fechado, a ao vivo se está aberto. Com o período aberto, leva a marca **"parcial"**. Só aparece "—" quando nenhum aluno tem nota |
| Tabela de alunos (D-49) | Sai a coluna "Média". Ficam: frequência do aluno no período, cobertura ("avaliados de cadastrados", RN-04) e **disciplinas abaixo da nota mínima no período**, além da situação (D-47) |
| Frequência da turma (D-50) | Total de presenças sobre o total de **aulas dadas** (com chamada lançada), somando os alunos ativos no período: `CalcFrequencia(ΣF+ΣFJ, ΣD)`. *Mudou na D-71 (2026-11-15): antes ΣD eram os dias com chamada; na turma com regente (uma aula por dia) o valor é o mesmo.* Faltas = F + FJ, com as justificadas destacadas |
| "Em recuperação" (D-51) | O card sai. Volta no M8, se o perfil tiver recuperação |
| Escala | O eixo dos gráficos e as notas usam a escala que a API informa (hoje 0–10, vinda da escola). Nada fixo no React |
| Alunos inativos | Ficam fora de todos os números (RN-10) |

## Cálculo (pacote `calculo`, funções puras novas, com cobertura de 100%)

| Função | Assinatura ilustrativa | Regra |
| --- | --- | --- |
| Média de um conjunto de notas | `MediaDasNotas(notas []*decimal.Decimal) *decimal.Decimal` | Média das notas não nulas; nula se nenhuma; arredondamento só na saída (`Arredondar`) |
| Situação do aluno | `SituacaoDoAluno(situacoes []SituacaoResultado) ResumoSituacaoAluno` | Regra D-47. Devolve a situação, o total de disciplinas, as reprovadas e o motivo predominante |

A frequência agregada reaproveita `CalcFrequencia`. A "disciplina abaixo da nota mínima" compara a nota da disciplina no período com a nota de aprovação do perfil de avaliação (M8; era a `media_minima` da escola), pela base da aprovação (`calculo.AbaixoDaAprovacao`). O valor vem do perfil, nunca fixo.

## Quadro

O serviço do quadro passa a expor, por aluno × disciplina, as **faltas e as aulas dadas (antes, os dias com chamada; mudou na D-71) por período**, que ele já lê (`FaltasDaTurma`), além do anual. Isso não muda nada no `GET /turmas/{id}/medias` atual; o campo novo é aditivo.

## API

**Nova rota:** `GET /painel/resumo?turmaId=<uuid>&periodoId=<uuid>`. É uma requisição só, montada a partir de um único quadro. A autorização é a do quadro (vínculo com a turma; fora do alcance responde 404).

```jsonc
{
  "turma": { "id": "…", "nome": "4ºB" },
  "periodo": { "id": "…", "numero": 1, "aberto": false },
  "escala": { "minima": 0, "maxima": 10, "notaMinima": 6.0 },
  "situacao": { "total": 11, "emCurso": 11, "aprovados": 0, "reprovados": 0, "semDados": 0 },
  "frequencia": { "percentual": 86.1, "presencas": 488, "dias": 567, "faltas": 79, "justificadas": 2 },
  "objetivos": { "atingidos": 0, "naoAtingidos": 0, "naoAvaliados": 0 },
  "disciplinas": [ { "id": "…", "nome": "Língua Portuguesa", "media": 6.0, "parcial": true } ],
  "evolucao": [ { "periodoNumero": 1, "aberto": false, "disciplinas": [ { "id": "…", "media": 7.5, "parcial": false } ] } ],
  "alunos": [ {
      "id": "…", "numero": 1, "nome": "…",
      "frequencia": 96.2,
      "cobertura": { "avaliados": 30, "cadastrados": 33 },
      "disciplinasAbaixo": 2,
      "situacao": "em_curso", "reprovadoEm": 0, "totalDisciplinas": 8
  } ]
}
```

- Os números chegam **já arredondados** (`decimal`, com uma casa no modelo Brasil). O React não faz conta nenhuma.
- **Ficam:** `GET /painel/turmas` e `GET /painel/periodos`, usados pelos seletores. O `/painel/periodos` passa a devolver os períodos **do ano da turma escolhida**, e não os do ano mais recente.
- **Saem:**
  - as rotas `medias-disciplina`, `evolucao-periodos`, `situacao-alunos`, `frequencia-cobertura`, `frequencia-resumo`, `objetivos-resumo` e `alunos-resumo`;
  - as funções correspondentes do repositório (`painel.go`);
  - as constantes `notaMinima` e `freqMinima` de `servico.go`.

## Tela

`PaginaPerformance.tsx` consome só o `/painel/resumo`. As mudanças:
- o topo mostra Em curso, Aprovados, Reprovados e Sem dados;
- o card de recuperação sai;
- as médias parciais aparecem com a marca "parcial" (texto, não só cor; regra 10);
- a tabela segue a D-49;
- o eixo usa a `escala` da API;
- o estado vazio aparece quando a turma não tem dados no período.

O texto "bimestre" exibido continua até o M8/M10.

## Testes obrigatórios

- **Cálculo:** `MediaDasNotas` (vazia, todas nulas, mista, meia unidade) e `SituacaoDoAluno` (em curso vence; reprovação por nota e por frequência; todas aprovadas; sem dados).
- **Serviço do painel, com PostgreSQL real:**
  - **TP-01:** frequência de 86,1% no cenário do demo, montado no teste com dados equivalentes;
  - **TP-02:** os 11 alunos em curso com o período aberto;
  - **TP-03:** o topo igual à contagem da tabela;
  - **TP-04:** a disciplina aberta com média parcial e "parcial = true";
  - **TP-05:** aluno inativo fora;
  - **TP-06:** professor sem vínculo recebe 404;
  - **TP-07:** os períodos do ano da turma.
- **Transporte:** o formato do JSON de `/painel/resumo`.
- **Tela (Vitest):** a página renderiza a partir de uma resposta falsa, sem nenhuma aritmética própria, e mostra "parcial" e "Em curso".

## Documentos a atualizar na entrega

- `docs/arquitetura/api.md`: a seção do painel (`/painel/resumo`, `/painel/turmas`, `/painel/periodos`).
- `docs/rastreabilidade.md`.
- O diagnóstico, com a situação "corrigido".
- As capturas: `npm run capturar -- --todos`.

## Fora do escopo

- Perfil de avaliação (M8). A escala e a nota mínima continuam vindo da escola.
- O vocabulário "bimestre" exibido (M8/M10).
- O link do alerta com UUID (contrato do M7, defeitos anteriores), que entra junto se tocar o mesmo código. Senão, fica como está.

## Situação: implementado em 2026-11-13

**Testes:** Go, 367 aprovados em 25 pacotes, 0 SKIP (PostgreSQL real); Vitest, 294 em 30 arquivos. `go vet`, `tsc` e `eslint` sem problemas.

**Cobertura:** `calculo` 100,0%; `painel` 94,2% (era 0%); `quadro` 84,8%.

**Números conferidos nas capturas** ([admin, claro, 1024](../../telas/painel/01-painel-performance-admin--claro-1024.png) e [professor](../../telas/painel/02-painel-performance-professor--claro-1024.png)), turma 4ºB, 1º período, banco de demonstração:
- frequência da turma **86,1%** (488 presenças, 79 faltas, 2 justificadas);
- **11 alunos "Em curso"** no topo e na tabela (0 aprovados, 0 reprovados, 0 sem dados);
- Língua Portuguesa com média **6,0** e a marca **"parcial"**;
- nenhum card de recuperação e nenhuma coluna "Média";
- o professor (regente da 4ºB) vê os mesmos números, sem erro.
