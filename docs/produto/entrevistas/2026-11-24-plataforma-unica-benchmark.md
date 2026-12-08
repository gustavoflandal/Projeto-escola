# Entrevista — plataforma única e benchmark com a ClipEscola

**Data:** 2026-11-24 · **Com:** Gustavo Landal (responsável pelo projeto) · **Assunto:** comparar o Alcance com a ClipEscola, medir o estágio do projeto e alinhar o roadmap.

> Origem: pedido direto do responsável, sem rodada de perguntas. As perguntas que o pedido deixou abertas estão em D-167 a D-173 ([estágio, seção 7](../estagio-esforco-e-roadmap-plataforma.md#7-entradas-para-decisoes-pendentesmd-d-165-a-d-174)).

## Pedido

"Faça uma análise do sistema clipescola no site https://clipescola.com/ e compare com o nosso projeto nessa pasta, verifique se atendemos todas as funcionalidades do sistema de referência. O nosso projeto é uma plataforma única que deverá oferecer todas as funcionalidades disponíveis em uma só contratação, diferentemente do concorrente que oferece por módulos. Implemente a documentação para que possamos dar continuidade ao projeto. Verifique também o estágio em que se encontra o projeto para que possamos mensurar o esforço e alinhar o roadmap."

## O que foi registrado

| Ponto do pedido | Leitura da equipe | Registro |
| --- | --- | --- |
| "análise do sistema clipescola" | Levantamento do site público: módulos, funcionalidades, modelo comercial | [Benchmark, seções 2 e 3](../benchmark-clipescola.md#2-como-a-clipescola-se-organiza) |
| "verifique se atendemos todas as funcionalidades" | Matriz de 75 funcionalidades contra o código (`main`), o Comunica e o Lastro | [Benchmark, seção 4](../benchmark-clipescola.md#4-matriz-de-cobertura-função-a-função); 20 lacunas novas, `BC-01` a `BC-20` |
| "plataforma única [...] em uma só contratação" | Decisão de produto, com efeito no roadmap e na forma de entregar o Lastro | **D-166** 🟢; pergunta **D-167** |
| "implemente a documentação para que possamos dar continuidade" | Benchmark, estágio e roadmap, entradas prontas para `decisoes-pendentes.md` e prompts de retomada | [Estágio, seções 7 e 8](../estagio-esforco-e-roadmap-plataforma.md#7-entradas-para-decisoes-pendentesmd-d-165-a-d-174) |
| "verifique o estágio [...] mensurar o esforço e alinhar o roadmap" | Estado de cada marco, saúde do repositório, métricas, esforço por onda e calendário | [Estágio, seções 2 a 5](../estagio-esforco-e-roadmap-plataforma.md) |

## Achados que o responsável precisa saber

1. **A pasta `D:\Projeto-Escolar-Alcance` está num branch antigo** (`feat/m9b-recuperacao`), com conflito de stash no `CLAUDE.md`. O trabalho mais recente (até o M13, versão 1.0 de 2026-11-22) está no remoto e no branch `feat/m13-email`. A análise usou o `feat/m13-email`.
2. **A documentação do Comunica colidia com o `main`:** ADR-0022 e D-99 já existiam lá com outros assuntos. Foram renumeradas para **ADR-0026** e **D-165** em 2026-11-24 (técnico, 🔧).
3. **O M13 (e-mail da coordenação) já é uma primeira fatia da comunicação com as famílias**; o Comunica deve aproveitá-lo (D-174).

## O que saiu disso

- [docs/produto/benchmark-clipescola.md](../benchmark-clipescola.md)
- [docs/produto/estagio-esforco-e-roadmap-plataforma.md](../estagio-esforco-e-roadmap-plataforma.md)
- Renumeração da ADR e da decisão do Comunica em `docs/projeto-comunicacao/`, na ADR e na entrevista de 2026-11-22.
- Nenhum código e nenhuma mudança de comportamento.
- Ficam para aplicar sobre o `main` atualizado: as decisões D-165 a D-174, os índices (`docs/README.md`, índice das ADRs) e a seção nova do `roadmap.md` (prompt 1 do estágio).

## Segunda parte da conversa: documentação das funcionalidades novas

**Pedido:** "ok, implemente a documentação para que possamos dar continuidade na complementação do projeto com as funcionalidades novas."

| Leitura da equipe | Registro |
| --- | --- |
| O "ok" aprova o benchmark e o roadmap por ondas como base de trabalho; as perguntas D-167 a D-173 continuam abertas | Estágio, seção 7 |
| As lacunas BC-01 a BC-20 precisam de especificação, arquitetura, plano e prompts, no padrão do Comunica | [docs/projeto-plataforma/](../../projeto-plataforma/README.md) |
| Os donos não mudam: Alcance, Comunica e, na fronteira, Lastro | [visão e escopo](../../projeto-plataforma/01-visao/visao-e-escopo.md), [requisitos para o Lastro](../../projeto-plataforma/06-fronteira-lastro/requisitos-para-o-lastro.md) |

Achado de desenho: no `main`, o `aluno` é o aluno **na turma do ano**, sem documento, endereço nem ligação entre anos. Histórico escolar, matrícula, saúde e cadastro pela família pedem um **estudante** estável (M15, ADR a escrever). Dezenove perguntas novas, `PU-01` a `PU-19`, nenhuma respondida. Nenhum código.
