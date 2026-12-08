# Entrevista: Alcance para o Brasil e o Mercosul

**Data:** 2026-11-13 · **Com:** Gustavo Landal (responsável pelo projeto) · **Assunto:** espanhol como idioma alternativo e regras escolares de cada país.

## Perguntas e respostas

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| (Demanda espontânea) | "O sistema tem que atender ao Brasil e ao Mercosul, portanto teremos de implementar o espanhol como alternativa." | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |
| Uma escola da Argentina, do Uruguai ou do Paraguai usa o Alcance com as regras escolares de lá, ou basta o idioma? Opções: (A) só idioma; (B) idioma e regras do país (escala de notas, períodos, documento do aluno, nomes das séries, lei de dados); (C) idioma agora e regras depois | "Com relação aos questionamentos do item B: o sistema deverá permitir que todos eles sejam itens de configuração. Isso garante a flexibilidade do sistema para atender a toda a região pretendida." | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |

| Quando a primeira escola de fora do Brasil precisa usar o Alcance? (A) início do ano letivo de 2027, junto com a brasileira; (B) depois da Fase 1; (C) sem escola definida | "Opção A. A implementação para avaliação por prova também deve entrar junto." | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-), [D-39](../decisoes-pendentes.md#d-39--modalidade-por-notas-antes-de-2027-) |

| Em que país fica a primeira escola fora do Brasil? (Argentina, Uruguai, Paraguai ou não definido) | "Paraguai e Argentina" | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |

| Quem escolhe o idioma da tela: (A) cada pessoa, com padrão da escola; (B) a escola, para todos | "B" | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |

| Há alguém nas escolas do Paraguai e da Argentina para confirmar as regras e revisar o espanhol? (A) sim, nas duas; (B) só em uma; (C) ainda não | "C. Porém volto a salientar que o sistema deve possuir um módulo de configuração que permita moldar a metodologia de acordo com cada país/escola." | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |

| Como fica o módulo de configuração? (A) perfil de avaliação com opções definidas e tabelas, a partir de modelos por país; (B) fórmulas livres; (C) código por país | "Sim, concordo com a opção A plenamente e é mais seguro." | [D-40](../decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) |

| A mesma escola pode avaliar séries diferentes com regras diferentes no mesmo ano? (ex.: 1º e 2º grado sem reprovação na Argentina) | "A mesma escola pode ter regras diferentes por série no mesmo ano? Devemos estar preparados para essa possibilidade." | [D-41](../decisoes-pendentes.md#d-41--série-estruturada-na-turma-e-regra-por-série-) |

| O professor pode ajustar a nota final calculada, como em Mendoza (Argentina), com justificativa e auditoria? | "D-43: uma regra que deve possibilitar configuração." | [D-43](../decisoes-pendentes.md#d-43--nota-final-por-julgamento-do-professor-) |

| Com nota mínima 7, um aluno com 6,95 (exibido 7,0) está aprovado? (A) vale a exibida; (B) vale a exata; (C) opção do perfil com padrão A | "Recomendo a C com padrão A. Siga assim." | [D-42](../decisoes-pendentes.md#d-42--aprovação-compara-a-nota-exibida-ou-a-exata-) |
| (Demanda espontânea) | "O motor de captura de log torna-se peça principal quando o sistema permite a flexibilização de regras sensíveis. Por isso deve ser eficiente e também configurável quanto à sua extensão de captura. Essa configuração é geral para o sistema e permite configurar por tela (acesso, alteração, cadastro, alteração (dois estados), exclusão, impressão, exportação) com informações de data/hora, usuário, id da máquina, ação e chave de integridade do log." | [D-46](../decisoes-pendentes.md#d-46--motor-de-auditoria-configurável-e-íntegro-) |

| Aprova o desenho do motor de auditoria (matriz tela × ação, identificador de dispositivo, cadeia de integridade, fila em lote, marco M7b) com um mínimo obrigatório que não pode ser desligado? | "Sim, concordo." | [D-46](../decisoes-pendentes.md#d-46--motor-de-auditoria-configurável-e-íntegro-), [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md) |

| Aluno promovido devendo disciplina (Argentina): (A) só registrar; (B) acompanhar no ano seguinte; (C) opção do perfil, padrão "não permitir" | "Sim C, configurável." | [D-44](../decisoes-pendentes.md#d-44--aluno-promovido-devendo-disciplina-) |

| Informe descritivo por aluno no boletim (Paraguai): (A) não; (B) só no fim do ano; (C) opção do perfil, padrão desligado | "Sim C." | [D-45](../decisoes-pendentes.md#d-45--informe-descritivo-por-aluno-) |

## O que saiu disso

- O Alcance deixa de ser só brasileiro: **idioma (pt-BR e espanhol) e regras escolares passam a ser configuração da escola**, e nada disso fica fixo no código. A decisão estende a [ADR-0009](../../arquitetura/adr/0009-criterios-de-calculo-configuraveis.md) (critérios de cálculo configuráveis) para todo o perfil regional.
- Isso **contraria a especificação**, que hoje diz "o sistema opera em português do Brasil, sem previsão de outro idioma", e também a RNF-14 e a regra inegociável 11 do CLAUDE.md. Vai virar ADR antes do código.

## Situação do código em 2026-11-13

| Item da opção B | Como está hoje |
| --- | --- |
| Idioma | Textos escritos direto em cerca de 70 telas, sem biblioteca de idiomas. Os erros da API já têm código (`ERRO_INTERNO`), além da mensagem |
| Escala de notas | Fixa de 0 a 10 no cálculo (`calculo.go`, constante `dez`) e nas restrições do banco (`media_minima BETWEEN 0 AND 10`) |
| Média e frequência mínimas | **Já configuráveis** por escola (`media_minima`, `frequencia_minima`) |
| Divisão do ano | "Bimestre" aparece em 67 arquivos (37 do backend e do banco, 30 do frontend), em tabelas, rotas, fechamento e média anual |
| Documento do aluno | Não existe: o Alcance não guarda CPF ([D-07](../decisoes-pendentes.md#d-07)) |
| Nomes das séries | Nome da turma em texto livre ("4ºB") |
| Lei de proteção de dados | Regras da LGPD aplicadas no código (anexo autenticado, marca de confidencialidade, auditoria) |
