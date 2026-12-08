# 0021 · O Lastro fica num repositório próprio; o Alcance guarda só a fronteira

- **Situação:** Substituída por [0027](0027-financeiro-modulo-do-alcance.md) — a documentação voltou para este repositório, em `docs/projeto-financeiro/`, em 2026-11-25
- **Data:** 2026-11-19
- **Origem:** [ADR-0007](0007-lastro-produto-separado.md), consequência 3 ("o repositório do Lastro pode ser outro, ou outra raiz neste repositório; decidir ao iniciar o produto"); [D-92](../../produto/decisoes-pendentes.md#d-92--lastro-em-repositório-próprio-)

## Contexto

A ADR-0007 fez do Lastro um produto separado, com banco, binário e implantação próprios, acoplável ao Alcance por uma API de leitura e por eventos. Ela deixou aberta uma questão: o repositório do Lastro seria outro, ou uma raiz dentro deste?

Até 2026-11-19, a documentação do Lastro ficava em `docs/projeto-lastro/`, no repositório do Alcance. Isso a misturava ao índice, às fontes da verdade e às buscas do Alcance, embora nenhum código do Alcance dependesse dela. Em 2026-11-19, o responsável decidiu separar os dois: "embora seja acoplado ao projeto Alcance, é um outro projeto".

## Decisão

1. **O Lastro tem repositório próprio:**
   - endereço: `http://localhost:3000/Gustavo/Projeto-Escola-Lastro.git`;
   - pasta local: `D:\Projeto-Escolar-Lastro`;
   - conteúdo: especificação, adendos, estudos, plano de projeto, identidade visual, o `CLAUDE.md` e o agente `especialista-lastro`.

   O histórico dos documentos foi levado com `git subtree split`.
2. **O repositório do Alcance não guarda mais nenhum documento do Lastro.** A pasta `docs/projeto-lastro/` sai.
3. **O Alcance guarda o lado dele da fronteira:**
   - a ADR-0007, com a API de leitura, os eventos e as proibições;
   - esta ADR;
   - a regra inegociável 13 do `CLAUDE.md`;
   - a entidade `responsavel` (D-07);
   - as decisões L-01 em diante, tomadas antes da separação, que continuam em `docs/produto/decisoes-pendentes.md`.

   As decisões novas do Lastro ficam no repositório dele.
4. **Mudanças na fronteira se registram nos dois repositórios:** API de leitura, eventos, identidade compartilhada e proibições. No Alcance, isso entra por ADR.
5. **Citação:** fora do repositório do Lastro, os requisitos dele continuam citados com o prefixo `Lastro:` (`Lastro:RF-02`, `Lastro:CF-60`). O caminho do documento é o do repositório do Lastro.
6. **O agente `especialista-lastro` do Alcance passa a cuidar só da fronteira:** a revisão da separação pedagógico × financeiro, do contrato de leitura e dos eventos. O desenho do Lastro fica com o agente do mesmo nome no repositório do Lastro.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter `docs/projeto-lastro/` no Alcance até o Lastro começar | Mistura dois produtos no índice e nas fontes da verdade do Alcance e adia uma decisão que a ADR-0007 já previa |
| Raiz `/lastro` neste repositório (monorrepositório) | Os produtos têm banco, binário, implantação e ritmo próprios (ADR-0007). Um repositório só acoplaria as versões e a integração contínua sem ganho, com um desenvolvedor solo |
| Copiar a pasta sem o histórico | Perde a autoria e a evolução dos documentos. O `git subtree split` preserva os dois commits que existiam |

## Consequências

- **Positivas:** as fontes da verdade e o índice do Alcance tratam só do Alcance. O Lastro pode começar com a própria estrutura de `docs/`, os próprios agentes e o próprio `CLAUDE.md`. A separação da ADR-0007 vale também para o repositório.
- **Negativas e custos:**
  - as decisões L-01 em diante ficam, por ora, no repositório do Alcance, e o Lastro aponta para elas;
  - quem estudar a fronteira precisa abrir os dois repositórios.
- **O que muda nos documentos do Alcance:**
  - `CLAUDE.md`: a especificação do Lastro sai das fontes da verdade e vira referência ao outro repositório;
  - `README.md` e `docs/README.md`;
  - os agentes `especialista-lastro` e `analista-requisitos` e a skill `consultar-especificacao`;
  - a ADR-0007, que ganha uma nota de que a consequência 3 foi decidida aqui.

  Registros históricos, como entrevistas, revisões e planos antigos, ficam como foram escritos. Nenhum código muda: o Alcance não tinha dependência de código com o Lastro.
