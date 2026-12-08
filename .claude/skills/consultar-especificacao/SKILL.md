---
name: consultar-especificacao
description: Como localizar e citar corretamente requisitos, regras e casos de teste nas especificações do Alcance e do Lastro. Use ao responder "o que a especificação diz sobre X", antes de implementar qualquer regra, ou ao suspeitar de divergência entre código e documento.
---

# Consultar a especificação

## Onde procurar

| Assunto | Arquivo | Seção |
| --- | --- | --- |
| Requisitos funcionais (RF-AUT…RF-ADM, RF-NOT, RF-ANA) | `docs/projeto-alcance/Especificacao-Sistema-Alcance.md` | "Requisitos funcionais", "Modalidades", "Módulo de análise" |
| Fórmulas e regras (RN-01…RN-14) | idem | "Regras de negócio e fórmulas", "Modalidades de avaliação" |
| Permissões | idem | "Atores e permissões" (matriz C/L/E/X) |
| Entidades e campos | idem | "Modelo de dados" + `docs/arquitetura/modelo-de-dados.md` |
| Rotas | idem | "API" + `docs/arquitetura/api.md` |
| Telas | idem | "Interface" (mapa de telas) |
| Anexos | idem | "Anexos" (tipos, limites, armazenamento) |
| RNF-01…RNF-15 | idem | "Requisitos não funcionais" |
| Casos CT-01…CT-44 | idem | "Plano de testes" |
| Cores, tipografia, estados visuais | `docs/projeto-alcance/projeto-visual/Alcance-Projeto-Visual.md` | — |
| Financeiro | `docs/projeto-financeiro/01-especificacao/especificacao-modulo-financeiro.md` (ADR-0027); adendo 01 para Mercosul e idioma. Cite com o prefixo `Fin:` | `Fin:RF-02`, `Fin:RF-CTR-01`, `Fin:CF-50` |

**Não use** `Sistema de Registro Pedagógico — Especificação Completa.md`: é a versão anterior, sem "Modalidades de avaliação".

## Busca rápida

```
Grep pattern="RF-CHA-0[1-6]" path="docs/projeto-alcance/Especificacao-Sistema-Alcance.md" output_mode="content"
Grep pattern="^### RN-07" -A 12 path="docs/projeto-alcance/Especificacao-Sistema-Alcance.md" output_mode="content"
Grep pattern="CT-3[0-5]" path="docs/projeto-alcance/Especificacao-Sistema-Alcance.md" output_mode="content"
```

O arquivo tem cerca de 1.300 linhas e imagens SVG em base64. Leia por seção (offset/limit), nunca o arquivo inteiro sem necessidade.

## Como citar
- Sempre pelo identificador: `RF-AVA-03`, `RN-04`, `RNF-11`, `CT-35`, `ADR-0004`, `D-06`.
- Do Lastro, prefixe: `Lastro:RF-02` (regra financeira), `Lastro:RF-CTR-01` (requisito), `CF-10` (caso de teste).
- Quando a frase exata importa (fórmula, limite, mensagem), transcreva entre aspas.

## Ordem de autoridade
ADR aceita > especificação canônica > projeto visual > documentos derivados em `docs/`.

## Quando a especificação não responde
1. Verifique `docs/produto/decisoes-pendentes.md`; talvez já esteja registrado.
2. Se não estiver, registre um novo item `D-nn` (pergunta, impacto, proposta, marco).
3. Pergunte ao usuário. **Nunca invente regra de negócio**, especialmente de cálculo ou de permissão.
