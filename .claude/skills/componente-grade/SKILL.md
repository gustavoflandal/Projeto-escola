---
name: componente-grade
description: Padrão de implementação das grades densas do Alcance (grade de avaliação objetivo × aluno, chamada do dia, grade mensal de chamada, grade de notas): estados com letra, ciclo de toque, salvamento otimista em lote, cabeçalhos fixos, teclado, tablet e rolagem virtual. Use ao criar ou alterar qualquer grade no frontend.
---

# Componente de grade

Referências: especificação, "Interface" (Grade de avaliação, Chamada do dia) e RNF-01/02/11; `docs/design/README.md`; ADR-0002.

## Estrutura

```
web/src/componentes/grade/
  Grade.tsx              contêiner: cabeçalho fixo, primeira coluna fixa, rolagem virtual
  CelulaEstado.tsx       célula única para A/NA/NAV/P/F/FJ (nunca recrie)
  useFilaGravacao.ts     fila otimista + envio em lote + reenvio
  useNavegacaoTeclado.ts setas, espaço, Enter
```

## CelulaEstado
- Recebe `estado` e `aoAlternar`. Renderiza a **letra** do dicionário para o código (`A`, `NA`, `NAV`, `P`, `F`, `FJ`; em espanhol L/NL/NE e P/A/AJ, skill `textos-e-idioma`) com o fundo do token a 14% e o texto na cor plena.
- `role="gridcell"` (ou botão dentro da célula), `aria-label="Arthur, objetivo 3: Atingido"`, sempre por extenso.
- Área de toque ≥ 44 × 44 px, mesmo que o desenho seja menor (pseudo-elemento ou padding).
- Ciclo da avaliação: `NAV → A → NA → NAV`. Chamada: toque alterna `P ↔ F`; toque longo abre `FJ` com campo de justificativa.

## Salvamento otimista (sem botão)
1. O toque atualiza o estado local imediatamente e enfileira `{objetivoTurmaId, alunoId, estado}`.
2. A fila agrupa as alterações em uma janela curta (≈ 300 ms) e envia **um** `PUT /api/v1/avaliacoes`.
3. Sucesso: substitui os totais pelos devolvidos pela API (percentual por aluno e por objetivo, cobertura). **Não recalcule no cliente.**
4. Erro 422/403/404: desfaz as células do lote e mostra a `mensagem` do envelope.
5. Erro de rede ou 5xx: mantém a marcação local como "não sincronizada" e tenta de novo com recuo. O offline completo (persistir em IndexedDB, RNF-11) é da Fase 3, mas a fila já nasce preparada.
6. 401 (sessão expirada): **não perca a marcação** (CT-25). Guarde a fila, peça login e reenvie.
7. Indicador discreto de estado: salvo / salvando / não sincronizado. Desfazer com um toque desfaz a última alteração.

Chamada do dia: `PUT /turmas/{id}/chamada/{data}` com a lista **completa** (idempotente). "Todos presentes" é um único envio.

## Marcação em massa
O cabeçalho da linha (objetivo) e o da coluna (aluno) aceitam "marcar todos como A/NA". É **um** comando e um lote; a confirmação mostra quantas células mudam.

## Layout
- Primeira coluna (descrição do objetivo) e primeira linha (nomes) fixas; nomes em vertical quando o espaço aperta.
- Coluna final com o % do objetivo na turma; linha final com a nota parcial e a cobertura de cada aluno ("6,7 · 3 de 46"). Nota nula aparece como "—".
- Ícone de clipe na linha do objetivo, com a contagem de anexos.
- < 1024 px: rolagem horizontal com a coluna fixa.
- **Rolagem virtual** a partir de algumas dezenas de linhas. Meta RNF-01: 60 × 30 em ≤ 1,5 s; 57 × 12 sem travamento.

## Teclado
Setas movem o foco entre células; espaço alterna o estado; `Home`/`End` vão ao início e ao fim da linha; foco sempre visível (token `foco`). Grade de notas: `Enter` avança para o próximo aluno; teclado numérico no tablet (`inputmode="decimal"`).

## Grade numérica (M9a, `PaginaNotas`)
- Aluno × instrumento: a célula é um campo de texto decimal (`inputmode="decimal"`), com **"Aus."**, **"Disp."** e "pendente" em texto e nome acessível (a cor nunca carrega sozinha o significado), alvo de 44 × 44 px.
- O valor acima do máximo do instrumento é recusado **no cliente** por comparação em centésimos inteiros, sem chamar a API; a aritmética de nota (média parcial, memória) é sempre a do servidor.
- `Enter` desce, `Tab` avança; lote com debounce; "Não salvo — tentar de novo" em falha de rede e volta ao valor anterior em 422; "Marcar ausente" pede confirmação quando a política do instrumento é `zero`.

## Testes mínimos
- Ciclo de estados e `aria-label` (Vitest).
- Fila: agrupa, reverte em 422, mantém em falha de rede, não perde em 401.
- Totais exibidos são os da resposta, não recalculados.
- Playwright em 1024 × 768 e 768 × 1024, com axe-core nos dois temas.
