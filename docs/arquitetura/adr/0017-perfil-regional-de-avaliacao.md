# 0017 · A metodologia de avaliação e o idioma vêm de um perfil regional configurável

- **Situação:** Aceita (desenho). O detalhamento (modelo, API e telas) fica nos contratos dos marcos M7 a M11, escritos antes do código.
- **Data:** 2026-11-13
- **Origem:** [D-40](../../produto/decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-) (Brasil e Mercosul) e [D-39](../../produto/decisoes-pendentes.md#d-39--modalidade-por-notas-antes-de-2027-) (avaliação por prova na Fase 1), em [entrevista de 2026-11-13](../../produto/entrevistas/2026-11-13-mercosul-espanhol.md). Desenho aprovado pelo responsável em três partes, na mesma data.
- **Diverge da especificação:** a especificação diz que "o sistema opera em português do Brasil, sem previsão de outro idioma" e exige português em toda a interface (RNF-14). Ela fixa a nota em 0 a 10 (RN-02) e o ano em quatro bimestres (RN-05, RN-06). Esta ADR prevalece sobre esses pontos.
- **Substitui em parte:** o item 4 da [ADR-0006](0006-modalidade-por-turma-disciplina.md) (só `objetivos` na Fase 1) e o local dos parâmetros da [ADR-0009](0009-criterios-de-calculo-configuraveis.md) (tabela `escola`).

## Contexto

O Alcance passa a atender escolas do Brasil, do **Paraguai** e da **Argentina** já no início do ano letivo de 2027 (D-40). Esses países diferem em:
- idioma;
- escala de notas: 0–10 no Brasil, 1–5 com tabela de conversão no Paraguai, 1–10 na Argentina;
- divisão do ano: bimestres, trimestres ou etapas;
- nota de aprovação, recuperação e exames;
- documento do aluno e nome das séries.

Dentro de um mesmo país, as escolas também variam.

O responsável determinou que **todos esses itens sejam configuráveis**, por meio de um módulo que molde a metodologia de cada país e de cada escola, e escolheu opções definidas em vez de fórmulas livres, por ser "mais seguro". A avaliação por prova (RN-11, RN-12, RN-13) entra junto (D-39).

Ainda não há contato nas escolas de fora (D-40): as regras desses países precisam ser confirmadas antes do uso.

No código atual:
- "bimestre" aparece em 67 arquivos;
- a constante `dez` fixa a escala no pacote `calculo`;
- a tabela `bimestre` limita `numero` a 1–4;
- os textos estão escritos direto em cerca de 70 telas.

## Decisão

### Parte 1 · Perfil de avaliação e cálculo

1. **Perfil de avaliação por ano letivo.** Cada ano letivo tem um perfil com:
   - escala: mínima, máxima, casas decimais e nota de aprovação;
   - forma de conversão;
   - média final;
   - recuperação;
   - frequência mínima e se a falta justificada conta;
   - modalidades permitidas e tipos de instrumento;
   - quantidade e nome dos períodos;
   - tipo de documento do aluno e nome da série;
   - idioma.

   Os parâmetros que hoje ficam em `escola` passam para o perfil: `media_minima`, `frequencia_minima` e os critérios da ADR-0009.
1b. **Ajustes por série** (acrescentado em 2026-11-13 pela [D-41](../../produto/decisoes-pendentes.md#d-41--série-estruturada-na-turma-e-regra-por-série-)). A mesma escola pode ter regras diferentes por série no mesmo ano. Exemplos: na Argentina, o 1º e o 2º grado não reprovam; em Buenos Aires (cidade), o 1º ciclo recebe só conceito.
   - **Turma:** passa a ter **série estruturada** (nível de ensino e ano), além do nome livre.
   - **Perfil:** ganha **ajustes por faixa de séries**, que sobrepõem itens do perfil do ano. Entre eles: promoção sem reprovação, forma de expressar o resultado (número, conceito ou os dois, com a tabela de conceitos), nota de aprovação e recuperação.
   - **Iguais para a escola inteira:** a quantidade de períodos, o nome e as datas.
   - **Cálculo:** o pacote `calculo` recebe o **perfil efetivo** da turma (perfil do ano mais o ajuste da faixa que contém a série) e continua sem saber de onde ele veio.
   - **Fechamento:** guarda a versão do perfil efetivo usado.
2. **Modelos prontos** no sistema: **Brasil**, **Paraguai** e **Argentina**. Ao criar o ano letivo, o administrador escolhe um modelo, que é copiado para o perfil, e ajusta pela tela. Os modelos do Paraguai e da Argentina saem marcados **"a confirmar"**. A confirmação das regras com a escola é condição para ela começar a usar o sistema.
3. **Cálculo em duas etapas**, no pacote `calculo`, único lugar do cálculo (regra 2):
   1. **Percentual de êxito**, exato e entre 0 e 1:
      - objetivos: atingidos ÷ denominador (ADR-0009);
      - prova: média ponderada de nota ÷ valor máximo (RN-11);
      - mista: os dois percentuais, com os pesos do vínculo (RN-12).
   2. **Nota na escala**:
      - *proporcional*, `mín + % × (máx − mín)`;
      - ou *tabela de faixas*, de percentual em nota.

   O arredondamento segue as casas decimais do perfil, sempre com meia unidade para cima e decimal exato (regra 4). Nenhum objetivo ou instrumento avaliado continua resultando em nota nula, exibida como "—".
4. **Média final** por opção do perfil: média simples dos períodos com nota ou média com pesos por período. Período sem nota fica de fora, nunca entra como zero.
   - *Revisado em 2026-11-14 ([D-59](../../produto/decisoes-pendentes.md#d-59-a-d-62--perguntas-do-contrato-do-m8-perfil-de-avaliação-)):* a opção "último período" saiu. O aluno precisa atingir a **média final** dos períodos, e não a nota de um período isolado, tanto nas escolas que avaliam por nota quanto nas que avaliam por objetivos.
5. **Recuperação** por opção do perfil: nenhuma, substitutiva, paralela (RN-13) ou **exame final** depois do último período, com o número de oportunidades. O exame não é um período: aparece no boletim depois da média final e só vale para quem não atingiu a aprovação.
5b. **Ajuste da nota final pelo professor** (acrescentado em 2026-11-13 pela [D-43](../../produto/decisoes-pendentes.md#d-43--nota-final-por-julgamento-do-professor-)). É uma opção do perfil, **desligada por padrão** e desligada no modelo Brasil. Quando ligada:
   - o professor da disciplina ajusta só a nota final do ano, antes do fechamento do último período;
   - a justificativa é obrigatória, e o ajuste vai para a auditoria (regra 7);
   - o perfil pode limitar a diferença em relação à nota calculada (ex.: ±1) ou deixá-la livre, e o limite pode variar por série (item 1b);
   - a nota calculada nunca é apagada: o boletim mostra a final, e a memória de cálculo mostra a calculada, o ajuste e a justificativa.

   É a única exceção, além da nota congelada no fechamento, à regra inegociável 1 ("a nota nunca é digitada"). O ajuste é **registrado** como um fato, ao lado do cálculo, que continua num só lugar.
6. **Quando o perfil muda:**

   | Itens | Regra |
   | --- | --- |
   | **Estruturais:** escala, conversão, períodos, modalidades, média final | Livres até a primeira avaliação lançada no ano. Depois, travados até o fim do ano |
   | **De política:** nota de aprovação, frequência mínima, critérios da ADR-0009, recuperação | Editáveis, valem para os períodos abertos e ficam na auditoria, como no item 6 da ADR-0009 |

   O fechamento do período (RN-05) guarda a versão do perfil usada.
7. **Garantia:** o modelo Brasil reproduz exatamente o comportamento atual. Os casos CT-01 a CT-15 e a conferência das 144 notas da planilha passam sem nenhuma alteração. Cada modelo de país tem casos de teste próprios.

### Parte 2 · Idioma

8. **O idioma é da escola** e vale para todos os usuários, para as telas, os e-mails e os documentos. Não há preferência de idioma por usuário. Idiomas: `pt-BR` e `es`, este último com uma única tradução, neutra e formal ("usted").
9. **Dicionário próprio, sem biblioteca de tradução**, no frontend e no servidor (boletim e e-mails):
   - o arquivo `es` é tipado contra o `pt-BR`, e uma chave faltando impede a compilação;
   - datas, números e plurais usam os recursos de formato da plataforma (`Intl` no navegador), com o local derivado do perfil (`pt-BR`, `es-PY`, `es-AR`);
   - uma regra de lint impede texto solto em JSX.
10. **A API devolve códigos de erro**; a tela traduz pelo código.
11. **Os dados não mudam com o idioma.** Os códigos internos (`A`, `NA`, `NAV`, `P`, `F`, `FJ`) continuam no banco, e só a letra exibida muda. Em espanhol, a confirmar: `L`/`NL`/`NE` e `P`/`A`/`AJ`. O texto digitado pelos usuários não é traduzido.
12. **Vocabulário do perfil.** O nome do período e o da série vêm do perfil, e o dicionário só tem o espaço para encaixá-los.
13. **Regra inegociável 11 revisada:** "código, banco e documentação em português; interface, mensagens e documentos no idioma da escola". A RNF-14 passa a valer para o idioma configurado.

### Parte 3 · Períodos

14. **"Bimestre" passa a "período"** no banco, no código e na API (`bimestreId` passa a `periodoId`). Cada período tem número, datas, dias previstos e **peso**. A quantidade, de 2 a 6, e o nome exibido vêm do perfil.
15. A troca de nomes é **um marco isolado e mecânico, sem mudança de comportamento**, com os mesmos testes passando, e vem **antes** das demais. Ela é segura agora porque nenhuma escola usa o sistema: não há dados reais nem integrações para manter compatíveis.

### Ordem de entrega

| Marco | Conteúdo | Depende de |
| --- | --- | --- |
| **M7** | Bimestre passa a período (só troca de nomes) | — |
| **M8** | Perfil de avaliação, cálculo em duas etapas, tela de configuração e modelo Brasil | M7 |
| **M9** | Avaliação por prova: instrumentos, lançamento, mista e recuperação | M8 |
| **M10** | Idioma: dicionários, extração dos textos, espanhol, boletim e e-mails | M7. Pode correr em paralelo com M8 e M9 |
| **M11** | Modelos Paraguai e Argentina, glossário, questionário e capturas em espanhol | M8, M10 |

A homologação com a planilha (M6, H-602 a H-604) continua no caminho crítico da escola brasileira. O H-602 pode começar já. O H-603 vem depois do M8, para conferir as notas sobre o cálculo novo.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Fórmulas livres digitadas pelo administrador | Uma fórmula errada gera nota errada sem ninguém perceber, o cálculo deixa de estar num lugar só e testado (regra 2), e o boletim fica difícil de explicar. Rejeitada pelo responsável |
| Um módulo de código por país | Toda variação de escola exigiria nova versão do sistema. O responsável pediu configuração, não código |
| Idioma por usuário | Rejeitado pelo responsável (D-40): o idioma é da escola |
| Biblioteca de tradução (i18next, FormatJS) | Com dois idiomas e o idioma fixo por escola, um dicionário tipado dá conferência em tempo de compilação sem dependência pesada (ADR-0001: sem framework pesado) |
| Duas traduções (`es-PY` e `es-AR`) | Duplica a manutenção. As diferenças de vocabulário escolar ficam no perfil |
| Manter o nome "bimestre" no código | Confunde todo trabalho futuro numa escola que tem trimestres |
| Mudar o perfil a qualquer momento | Mudar a escala no meio do ano reescreveria notas já entregues às famílias |

## Consequências

- **Positivas:**
  - o Alcance atende os três países com um só código;
  - novas escolas e variações entram por configuração;
  - a avaliação por prova se encaixa no mesmo cálculo das outras modalidades, sem fórmula paralela;
  - o modelo Brasil protege o comportamento atual.
- **Negativas e custos:**
  - cinco marcos novos na Fase 1, com o mesmo prazo (início de 2027);
  - a troca de nomes mexe em cerca de 67 arquivos, e a extração de textos em cerca de 70 telas;
  - as regras do Paraguai e da Argentina ficam "a confirmar" até haver contato nas escolas;
  - uma regra nova de país que não caiba nas opções exige uma opção nova no código, que passa a servir a todas as escolas.
- **O que muda no código ou nos documentos:**
  - **Código:** migrações (perfil, faixas, `periodo`, instrumentos), o pacote `calculo` (escala e média final parametrizadas), as telas de configuração e as de avaliação por prova, e os dicionários `pt-BR` e `es`.
  - **CLAUDE.md:** a regra 11 e as regras 3 e 4, que falam em critérios e escala.
  - **Documentos:** [modelo de dados](../modelo-de-dados.md), [API](../api.md), [roadmap](../../produto/roadmap.md), [backlog](../../produto/backlog-fase-1.md), [rastreabilidade](../../rastreabilidade.md), [estratégia de testes](../../qualidade/estrategia-de-testes.md) e o [plano de lacunas da landing](../../produto/lacunas-landing-page.md), cuja etapa 5 vira o M9.
  - A landing passa a anunciar português e espanhol.

## Notas de detalhamento do M8 (2026-11-14)

O [contrato do M8](../marcos/m8-perfil-de-avaliacao.md) detalha esta ADR sem a redecidir. Pontos que ele fixa:

- o **ajuste da nota final pelo professor** (item 5b, D-43) entrou no M8, e não no M9: `nota_final_ajuste`, serviço, auditoria, quadro, boletim e fechamento (D-61: o ajuste fora da regra fica registrado, mas não vale, e o último período só fecha depois de refeito ou retirado);
- a **quantidade de períodos** é o número de linhas de `periodo` (de 2 a 6, com peso), e não um campo do perfil. A opção "último período" saiu da média final (D-59);
- o **esquema só tem o que cada marco usa**: o M8 não cria recuperação, modalidades, idioma, nome do período ou da série, nem documento do aluno; esses itens entram nos marcos M9 a M11, com migração própria;
- o **modelo Brasil** reproduz o comportamento anterior campo a campo, provado pelo oráculo congelado do M7 e pela equivalência sobre o banco de demonstração;
- a escola passa a ter os parâmetros de cálculo **no perfil do ano**, e `PUT /escola` os recusa.

## Nota do M8b (2026-11-15)

O [M8b](../marcos/m8b-frequencia-por-disciplina.md) ([ADR-0019](0019-frequencia-por-disciplina.md)) não acrescenta coluna ao perfil. A **unidade da falta é a aula, para todos os perfis**, até o M11. A contagem por dia e o limite por número de faltas (Argentina, lacuna L8 de [modelos-regionais.md](../../produto/modelos-regionais.md)) ficam para o contrato do M11. As contagens da chamada de um período fechado congelam com o fechamento (o percentual continua derivado).

## Nota do M9 (2026-11-15)

A [ADR-0020](0020-avaliacao-por-prova-na-fase-1.md) e o [contrato do M9](../marcos/m9-avaliacao-por-prova.md) refinam três pontos desta ADR, sem mudar o cálculo em duas etapas:
- **item 1 e item 6 (modalidades):** o perfil guarda as modalidades permitidas e a **modalidade padrão**; a padrão é estrutural, e retirar uma permitida só é aceito sem uso. A modalidade de cada disciplina fica por período (`modalidade_periodo`);
- **item 1 (tipos de instrumento):** os tipos são a lista fixa da especificação, com o rótulo pelo dicionário; o perfil não guarda tipos até o M11;
- **item 5 (recuperação):** a recuperação do período (nenhuma, substitutiva ou paralela) e o exame final (0 a 3 oportunidades) são **dois itens independentes**, ambos de política, para permitir a combinação comum no Brasil.

**Contrato do M9b (2026-11-19 e 2026-11-20, T15):** o item 5 ganha a forma "média" (a "média aritmética" e a "média com teto" da D-82 B, com o teto opcional também na substitutiva e pesos, D-98), quem pode fazer a recuperação (D-95) e a forma da nota final depois do exame, com "nota do exame" como padrão e "média com o exame" e "limitada à aprovação" como opções (D-84), a nota própria opcional (D-98 c) e a média do ano pelo critério da média anual (D-97). Todas são de política, pelo item 6. O teto, dado em nota, limita a nota convertida, o que equivale a limitá-lo em percentual, e a conversão continua uma só (item 3, D-89 A). Detalhes na [nota do M9b da ADR-0020](0020-avaliacao-por-prova-na-fase-1.md#nota-do-m9b-2026-11-19-t15).

**Resultado do M9a (2026-11-19):** implementado o que cabe aos itens 1, 1b, 3 e 6: modalidades permitidas e padrão no perfil (`000019`), pesos padrão da mista, a prova como outra fonte do percentual de êxito no mesmo cálculo em duas etapas e a mista com tabela de faixas combinando os percentuais (D-89 A). O item 5 (recuperação e exame) fica para o M9b.
