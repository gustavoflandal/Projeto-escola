# 0027 · O financeiro é um módulo do Alcance, no mesmo repositório, banco e binário

- **Situação:** Aceita (decidido pelo responsável em 2026-11-25); a revisão do `arquiteto` e do `seguranca-lgpd` precede o contrato do primeiro marco
- **Data:** 2026-11-25
- **Substitui:** [ADR-0007](0007-lastro-produto-separado.md) e [ADR-0021](0021-lastro-em-repositorio-proprio.md)
- **Origem:** decisão do responsável em 2026-11-25 ([entrevista](../../produto/entrevistas/2026-11-25-financeiro-modulo-do-alcance.md)); [D-92](../../produto/decisoes-pendentes.md#d-92--lastro-em-repositório-próprio-) (revertida); plataforma única numa só contratação (2026-11-24); requisitos [LP-01 a LP-10](../../projeto-plataforma/06-fronteira-lastro/requisitos-para-o-lastro.md)

## Contexto

A [ADR-0007](0007-lastro-produto-separado.md) (2026-10-26) fez do financeiro um **produto separado**, chamado **Lastro**: banco, binário e implantação próprios, acoplável ao Alcance por uma API de leitura versionada e por quatro eventos (`matricula.efetivada`, `matricula.encerrada`, `turma.alterada`, `ano_letivo.aberto`), com cópia local de aluno, responsável e turma (`origem`, `id_externo`) e identidade compartilhada por OIDC. A [ADR-0021](0021-lastro-em-repositorio-proprio.md) (2026-11-19) levou a documentação para um repositório próprio, `D:\Projeto-Escolar-Lastro`.

Três forças apareceram depois e empurraram para o lado contrário:

- a [ADR-0026](0026-alcance-comunica-modulo-do-alcance.md) (2026-11-22) recusou o padrão do Lastro para o Comunica, que passou a ser **módulo** do Alcance: mesmo repositório, binário, banco e implantação, com a área da família isolada por rotas e sessão próprias. O precedente mostrou que a separação pode ser garantida **dentro** do mesmo processo;
- a D-167 já previa o financeiro **entregue junto**: mesma instalação, entrada pela conta da família, mesma marca guarda-chuva;
- em 2026-11-24 o responsável definiu o produto como **plataforma única, oferecida numa só contratação**, ao contrário do concorrente, que vende por módulos. Dois produtos com marcas próprias passaram a contrariar a forma de vender.

Em 2026-11-25 o responsável decidiu: *"trazer o Lastro para o Alcance. Agora não é mais Lastro e sim um módulo financeiro do Alcance, compartilhando tudo do projeto principal."*

## Decisão

1. **O financeiro é um módulo do Alcance.** Mesmo repositório, mesmo binário, mesmo banco e mesma implantação. No código, o nome é `financeiro`. Não há venda isolada.
2. **O nome "Lastro" é descontinuado**, como produto e como marca. Uma só marca: Alcance. A identidade visual do Lastro fica como histórico em [05-identidade-visual](../../projeto-financeiro/05-identidade-visual/logos-lastro/LEIAME.md), sem uso previsto.
3. **Não existe mais fronteira entre produtos.** Caem a API de leitura versionada, os quatro eventos, o versionamento de contrato e a identidade por OIDC entre os dois. O módulo lê as tabelas do Alcance por **chave estrangeira**; as cópias locais de aluno, responsável e turma, com `origem` e `id_externo`, deixam de existir.
4. **O módulo é ligado por escola e vem desligado**, como o Comunica (ADR-0026, item 2). Desligado, suas rotas respondem 404, o menu não aparece e o Alcance se comporta como antes desta ADR.
5. **As proibições da ADR-0007 continuam valendo, integralmente.** Elas deixam de ser consequência da topologia e passam a ser a razão de ser da separação **interna**:
   - o financeiro não bloqueia nenhum ato pedagógico;
   - nenhum dado financeiro aparece em tela pedagógica, nem para o professor;
   - o aluno não é marcado como inadimplente em lugar algum do pedagógico;
   - nenhum documento escolar é retido por dívida;
   - nenhuma sanção pedagógica por inadimplência pode existir.

   Continuam verificadas por teste (CF-41, CF-50 a CF-56, no plano de testes da especificação).
6. **Dinheiro só em centavos inteiros** (`bigint`), nunca ponto flutuante — regra inegociável 13 do `CLAUDE.md`, que passa a valer desde já, sem a condicional "quando existir".
7. **A separação é garantida por estrutura, não por disciplina:** o financeiro tem rotas próprias (`/api/v1/financeiro/…`) e perfis próprios; nenhum serviço pedagógico chama serviço financeiro, e nenhuma consulta pedagógica lê tabela financeira. Um teste percorre o roteador e falha se uma rota não estiver classificada, no mesmo molde do item 5 da ADR-0026.
8. **O responsável financeiro, com CPF, é cadastrado no módulo financeiro**, em tabela própria ligada ao `responsavel` do Alcance (D-07) por chave estrangeira. O `responsavel` pedagógico continua sem CPF e sem endereço.
9. **A documentação fica em [docs/projeto-financeiro/](../../projeto-financeiro/README.md)**, neste repositório. A especificação foi migrada **intacta** do histórico, como fonte; o que esta ADR muda nela está no [adendo 02](../../projeto-financeiro/01-especificacao/adendo-02-modulo-interno-do-alcance.md).
10. **Os requisitos LP-01 a LP-10 deixam de ser "pedidos a outro produto"** e passam a ser requisitos do Alcance, a reescrever com a numeração do projeto no primeiro marco do módulo.
11. **O repositório `Projeto-Escola-Lastro` e a pasta `D:\Projeto-Escolar-Lastro` são descontinuados.** Nada neles é fonte da verdade a partir desta data.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter produto separado (ADR-0007 e ADR-0021) | Descartada pelo responsável. Contraria a plataforma única numa só contratação (2026-11-24) e cobra o preço do acoplamento — cadastro copiado, quatro eventos, contrato versionado, segunda implantação e segundo banco — sem o ganho que justificava: vender o financeiro sozinho |
| Monorrepositório com raiz `/financeiro`, mantendo banco e binário próprios | Acopla as versões e a integração contínua e mantém o custo de dois bancos e duas implantações, sem nenhuma vantagem de produto separado. Já havia sido descartada na ADR-0021 |
| Trazer o código para dentro, mas manter a marca "Lastro" no módulo | Duas marcas para um produto só confundem a venda única e a identidade visual, que a ADR-0007 já queria unificada nos tokens |
| Trazer para dentro sem módulo ligável, sempre ativo | Obrigaria toda escola a ver o financeiro, inclusive as que só querem o registro pedagógico, e contraria o padrão do Comunica |
| Reescrever a especificação do zero dentro do Alcance | Jogaria fora 75 KB de especificação revisada, com os requisitos CTR/FAT/COB/REC/INA/POR/REL/ADM, as fórmulas RF-01 a RF-10 e o plano de testes. O conteúdo financeiro não mudou: mudou a topologia |

## Consequências

- **Positivas:**
  - um cadastro só de aluno, turma e responsável, sem cópia nem sincronização, e sem a classe de defeito que vem dela;
  - a equipe usa o login que já tem; nada de OIDC entre produtos;
  - o módulo herda o motor de auditoria (ADR-0018), os anexos, os idiomas e o perfil regional (ADR-0017), os tokens de design e a esteira de testes;
  - o financeiro pode ler matrícula, turma e ano letivo direto, o que simplifica LP-01, LP-04, LP-05 e LP-08;
  - uma instalação, uma implantação e uma contratação, como a venda exige.
- **Negativas e custos:**
  - o banco que guarda notas de menores passa a guardar dado financeiro e **CPF** do responsável financeiro. Isso é matéria de LGPD e exige revisão do `seguranca-lgpd` antes do primeiro marco;
  - a separação pedagógico × financeiro deixa de ser garantida pela topologia e passa a depender de teste e revisão. **Este é o risco principal desta ADR**, e é o que o item 7 e as proibições do item 5 existem para conter;
  - um defeito do financeiro pode derrubar o registro pedagógico, por ser o mesmo processo — o mesmo custo que a ADR-0026 aceitou para o Comunica;
  - o módulo disputa o tempo da Fase 1; ele continua previsto para **depois** dela;
  - quem estudar o histórico do financeiro precisa saber que a especificação foi escrita para um produto separado, e ler o adendo 02 junto.
- **O que muda nos documentos:**
  - `CLAUDE.md`: descrição do projeto, fontes da verdade, regra inegociável 13 e a linha do agente;
  - `docs/README.md` e o índice `docs/arquitetura/adr/README.md`;
  - ADR-0007 e ADR-0021 marcadas como substituídas por esta;
  - `docs/produto/decisoes-pendentes.md`: a D-92 passa a ⚪ revertida, e as decisões L-01 a L-06 são reavaliadas (a L-01, do nome, e a L-02, do matiz de marca, perdem sentido; a L-03, do provedor OIDC, cai);
  - `docs/projeto-plataforma/06-fronteira-lastro/`: deixa de ser fronteira e passa a apontar para a pasta nova;
  - o agente `especialista-lastro` vira `especialista-financeiro`, com o desenho do módulo de volta ao escopo.
- **Nenhum código muda:** não existe código do financeiro, e o Alcance nunca teve dependência de código com ele.
- **Em aberto, para a revisão e para o contrato do primeiro marco:**
  - se ligar o módulo exige expor o sistema à internet, ou se ele serve só à secretaria na rede da escola;
  - como o CPF e os dados de cobrança se encaixam na política de retenção e nas exportações;
  - se o portal do responsável financeiro usa a conta da família do Comunica (ADR-0026, item 3) ou conta própria.
