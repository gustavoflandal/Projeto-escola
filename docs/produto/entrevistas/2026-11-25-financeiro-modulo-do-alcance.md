# Entrevista — o financeiro passa a ser módulo do Alcance

> **Data:** 2026-11-25 · **Com:** Gustavo (responsável pelo projeto) · **Registro:** [D-99](../decisoes-pendentes.md#d-99--o-financeiro-passa-a-ser-módulo-do-alcance-), [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md)

## Como a conversa começou

O responsável pediu que fosse criada, dentro da pasta do projeto, **toda a especificação para o módulo financeiro da escola**, verificando antes se já não existia documentação nesse sentido.

A verificação encontrou um impedimento: a especificação **já existia**, completa, e a [ADR-0021](../../arquitetura/adr/0021-lastro-em-repositorio-proprio.md) proibia guardá-la neste repositório. Criar a documentação aqui duplicaria um documento existente e contrariaria uma decisão arquitetural de seis dias antes. A questão foi levada ao responsável antes de qualquer arquivo ser escrito.

## Perguntas e respostas

| Pergunta | Resposta | Registro |
| --- | --- | --- |
| A especificação do financeiro já existe em `D:\Projeto-Escolar-Lastro`, e a ADR-0021 proíbe guardar documentos do financeiro neste repositório. Como seguir? | *"Trazer Lastro para o Alcance. Agora não é mais Lastro e sim um módulo financeiro do Alcance, compartilhando tudo do projeto principal. Pode criar uma pasta só com o nome `projeto-financeiro`, depois disso exclua a pasta do projeto Lastro."* | [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md), [D-99](../decisoes-pendentes.md) |
| Como alinhar o escopo funcional do módulo? | *"Qualquer dúvida acessar o site www.clipescola.com para alinhar as funcionalidades que precisamos ter no módulo financeiro."* | [Estudo de paridade](../../projeto-financeiro/02-estudos/estudo-paridade-clipescola.md) |
| A documentação migrada precisa ser reescrita? | *"Se for necessário refaça a documentação para que fique alinhado."* | Especificação realinhada; ver abaixo |

## O que a decisão muda

| Antes (ADR-0007 e ADR-0021) | Depois (ADR-0027) |
| --- | --- |
| Produto separado chamado **Lastro**, com banco, binário e implantação próprios | **Módulo do Alcance**: mesmo repositório, banco, binário e implantação |
| Repositório próprio (`Projeto-Escola-Lastro`, `D:\Projeto-Escolar-Lastro`) | Documentação em `docs/projeto-financeiro/`, neste repositório |
| Acoplamento por API de leitura versionada e quatro eventos | Leitura direta das tabelas do Alcance, por chave estrangeira |
| Cópia local de aluno, responsável e turma (`origem`, `id_externo`) | Nenhuma cópia de cadastro |
| Identidade compartilhada por OIDC, Alcance como provedor (L-03) | A sessão que o usuário já tem |
| Duas marcas, dois nomes, venda separada | Uma marca, uma contratação (decisão de 2026-11-24) |

**O que não mudou:** as proibições que separam pedagógico de financeiro. Elas continuam valendo integralmente — e com mais rigor, porque deixaram de ser consequência de haver dois bancos e passaram a depender de teste e de revisão.

## Contexto que pesou na decisão

- A [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md), de 2026-11-22, já havia recusado o padrão de produto separado para o módulo de comunicação, provando que a separação pode ser garantida dentro do mesmo processo.
- Em 2026-11-24 o responsável definiu o produto como **plataforma única, numa só contratação**, ao contrário do concorrente, que vende por módulos.
- A D-167 já previa o financeiro entregue junto, na mesma instalação.

## O que foi feito

1. **ADR-0027** escrita, substituindo a ADR-0007 e a ADR-0021 (ambas marcadas como substituídas, sem serem apagadas).
2. **Documentação migrada** para `docs/projeto-financeiro/`, recuperada do histórico git deste repositório (os arquivos tinham saído no commit `6e24bea7`). Os seis documentos Markdown foram conferidos por md5 contra a origem: idênticos. A identidade visual veio junto, como histórico.
3. **Especificação realinhada**, atendendo ao pedido de refazer o que fosse necessário. Reescritos: cabeçalho e visão geral, nome e identidade, "Integração com o núcleo" (antes "Independência e acoplamento"), modelo de dados, "Arquitetura interna" (antes "Arquitetura do acoplamento"), plano de testes (`CF-40` a `CF-46`) e roadmap. As seções de negócio — modelo escolar, requisitos, fórmulas `RF-01` a `RF-10`, ciclo da parcela, integrações, conformidade e ética — foram preservadas como escritas.
4. **Estudo de paridade com a ClipEscola** criado, função por função, com as lacunas apontadas por fase.
5. **Documentos derivados atualizados:** `CLAUDE.md`, `docs/README.md`, índice de ADRs, e o agente `especialista-lastro` renomeado para `especialista-financeiro`, com o desenho do módulo de volta ao escopo.

## Pendência

A exclusão da pasta `D:\Projeto-Escolar-Lastro`, pedida pelo responsável, **não foi executada**: a sessão não tem acesso a essa pasta e o pedido de acesso foi recusado pelo modo automático. A exclusão ficou para o responsável, depois de conferir a migração.

## Sobre a fonte usada para o alinhamento funcional

O site público da ClipEscola nomeia os módulos, mas **não detalha o financeiro**: do ClipPag, diz apenas que cobra mensalidades. O alinhamento foi feito sobre o [`benchmark-clipescola.md`](../benchmark-clipescola.md) do próprio projeto, que é mais detalhado, e as lacunas que nem ele resolve ficaram marcadas como "a confirmar" no estudo de paridade, com a observação de que isso exige demonstração comercial, não a página inicial.
