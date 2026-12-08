# 0006 · A modalidade de avaliação é propriedade do vínculo turma × disciplina

- **Situação:** Aceita. **O item 4 foi substituído pela [ADR-0017](0017-perfil-regional-de-avaliacao.md)** (2026-11-13) **e pela [ADR-0020](0020-avaliacao-por-prova-na-fase-1.md)** (2026-11-15): as modalidades `notas` e `mista` entram na Fase 1 (D-39), com `instrumento` e `nota_lancada` no marco M9. **O item 1 foi refinado pela ADR-0020:** a modalidade e os pesos da mista passam do vínculo para o vínculo × período (`modalidade_periodo`, com a modalidade padrão no perfil do ano), e as colunas saem de `turma_disciplina`.
- **Data:** 2026-10-26
- **Origem:** Especificação, "Modalidades de avaliação"; RN-11 a RN-14; D-03

## Contexto

A avaliação por objetivos é o diferencial; a avaliação por notas é a condição de entrada no mercado. A mesma escola pode avaliar Matemática por provas e Arte por objetivos.

## Decisão

1. `turma_disciplina.modalidade` ∈ {`objetivos`, `notas`, `mista`}, com `peso_objetivos` e `peso_notas` (padrão 0,5 / 0,5 na mista).
2. O pacote `calculo` expõe uma interface única, "nota do bimestre para aluno × turma_disciplina × bimestre", com uma implementação por modalidade. Média anual (RN-06), frequência (RN-07) e resultado (RN-08) não dependem da modalidade.
3. O boletim não muda de forma. A memória de cálculo indica a modalidade.
4. **Fase 1:** a coluna existe, mas só `objetivos` é aceito (ver D-03). As tabelas `instrumento` e `nota_lancada` entram na Fase 2.
5. Trocar de modalidade é feito na configuração da disciplina, nunca na tela de lançamento.

## Consequências

- O cálculo nasce extensível sem custo na Fase 1.
- A análise (G3, G4, G8) só se aplica a `objetivos` e `mista`.
