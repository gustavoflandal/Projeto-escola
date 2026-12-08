# 0018 · A auditoria é um motor configurável por tela e ação, com cadeia de integridade e um mínimo obrigatório

- **Situação:** Aceita (desenho). O detalhamento (modelo, API e telas) fica no contrato do marco **M7b**, escrito antes do código.
- **Data:** 2026-11-13
- **Origem:** [D-46](../../produto/decisoes-pendentes.md#d-46--motor-de-auditoria-configurável-e-íntegro-), pedido do responsável na [entrevista de 2026-11-13](../../produto/entrevistas/2026-11-13-mercosul-espanhol.md). O desenho foi aprovado por ele na mesma data ("sim, concordo").
- **Estende:** a [ADR-0005](0005-desativacao-logica-e-auditoria.md) (itens 4 a 6) e a regra inegociável 7. A especificação já previa `GET /auditoria` (trilha por entidade e período), que este motor implementa.

## Contexto

A [ADR-0017](0017-perfil-regional-de-avaliacao.md) flexibiliza regras sensíveis. A metodologia passa a ser configurável, e o professor pode ajustar a nota final quando a escola permite (D-43). Nas palavras do responsável, "o motor de captura de log torna-se peça principal quando o sistema permite a flexibilização de regras sensíveis".

**O que existe hoje.** A tabela `auditoria` grava, só por inserção:
- usuário, entidade, id e ação;
- valor anterior e novo;
- momento e IP.

O registro sai na mesma transação da alteração. A cobertura é fixa no código: chamada, avaliação, objetivo, fechamento e exportações.

**O que falta:**
- registro de acesso e de impressão;
- identificador da máquina;
- chave de integridade;
- configuração da extensão da captura;
- consulta pela interface;
- um caminho eficiente para o volume que os acessos geram.

## Decisão

1. **Catálogo de telas e ações.**
   - Cada tela tem um **código estável** (ex.: `avaliacao.grade`, `boletim`, `admin.escola`).
   - Cada rota da API é associada, no servidor, a uma tela e a uma ação: `acesso`, `cadastro`, `alteracao` (com os dois estados), `exclusao`, `impressao` ou `exportacao`.
   - O registro nasce no servidor, que é a fonte confiável. A impressão, que acontece no navegador, é avisada por uma chamada própria, autenticada.
2. **Configuração geral da instância.**
   - Na Administração, uma **matriz tela × ação** com liga e desliga, e o prazo de **retenção dos acessos** em meses.
   - Toda mudança nessa configuração é auditada.
   - A configuração é lida da memória e atualizada quando muda, sem consulta ao banco a cada requisição.
3. **Mínimo obrigatório.** Estes registros ficam **sempre ligados**. Aparecem travados na matriz, com a explicação, e não há como desligá-los:
   - cadastro, alteração e exclusão de chamada, avaliação, objetivo e fechamento ou reabertura;
   - alteração do perfil de avaliação e dos seus ajustes por série (ADR-0017);
   - ajuste da nota final (D-43);
   - exportação e impressão de dados de aluno (LGPD, regra 12);
   - a própria configuração da auditoria e o acesso à tela de auditoria.

   A configuração só **amplia** a captura além desse mínimo.
4. **Conteúdo do registro.** Data e hora do servidor, usuário, **identificador da máquina**, IP, navegador, tela, ação, objeto afetado (entidade e id), estado anterior e novo quando houver, e a **chave de integridade**. Sem senha, token ou conteúdo de anexo. Os dados de aluno aparecem só como referência (id), conforme a LGPD.
5. **Identificador da máquina** 🔧. Um sistema web não consegue ler a identificação física do computador. O sistema gera um **identificador de dispositivo** no primeiro acesso e o guarda num cookie próprio de longa duração (`HttpOnly`, `Secure`, `SameSite=Strict`). O registro guarda esse identificador junto com o IP e o navegador. Se os cookies forem apagados, a máquina aparece como dispositivo novo. Essa limitação fica documentada na tela.
6. **Chave de integridade (cadeia)** 🔧.
   - Cada registro recebe, por ordem de gravação, `chave = HMAC-SHA256(segredo, conteúdo canônico ‖ chave do registro anterior)`. O segredo vem de configuração do servidor e nunca do banco.
   - Alterar, apagar ou inserir um registro fora da ordem, mesmo direto no banco, quebra a cadeia daquele ponto em diante.
   - A **verificação** percorre a cadeia e informa até onde ela está íntegra. Fica disponível na tela de auditoria e na linha de comando.
   - O papel de banco da aplicação continua sem `UPDATE` e sem `DELETE` na tabela, salvo a remoção por retenção. A remoção por retenção apaga **partições inteiras** de acesso vencidas e deixa um registro de "corte" que encadeia o que veio depois.
7. **Eficiência.**
   - Alterações do mínimo obrigatório continuam gravadas **na mesma transação** da mudança (regra 7).
   - Acessos, impressões e as demais capturas configuráveis vão para uma **fila em memória**, gravada em lote a cada poucos segundos ou a cada N registros. Na parada do servidor, a fila é esvaziada antes de encerrar.
   - A **selagem** (cálculo da chave) é feita por um único processo em segundo plano, na ordem dos registros. Isso evita disputa na cadeia sem serializar as requisições.
   - A tabela é **particionada por mês**, com índices por usuário, objeto e data.
   - **Meta:** a captura acrescenta no máximo 2 ms por requisição comum, a medir no M7b.
8. **Consulta.**
   - A tela **Auditoria** e a rota `GET /auditoria` oferecem filtros por período, usuário, tela, ação, objeto e aluno, paginação (ADR-0013), exportação (também auditada) e verificação de integridade.
   - Acesso: administração e coordenação. O professor não acessa.
9. **Ordem.** Marco **M7b**, antes do M8. O perfil de avaliação (M8) e o ajuste da nota final (M9) precisam nascer auditados.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Auditoria toda configurável, sem mínimo | Seria possível desligá-la, ajustar uma nota e religá-la sem rastro, o que anula o propósito do motor. Rejeitada pelo responsável |
| Registro de acesso pelo navegador | O navegador pode ser manipulado. A rota do servidor é a fonte confiável. Só a impressão, que não passa pelo servidor, é avisada pelo navegador |
| Gatilho no banco gravando a auditoria | Não conhece o usuário da sessão, a máquina nem a tela (ADR-0005, item 5) |
| Todos os registros na mesma transação | Encarece cada leitura com uma escrita síncrona. Para acesso e impressão, a fila em lote basta |
| Hash simples (SHA-256) sem segredo | Quem tem acesso ao banco recalcularia a cadeia inteira depois de adulterar. O HMAC exige o segredo do servidor |
| Serviço externo de log (ELK, nuvem) | Fere a instância por escola (ADR-0008) e a LGPD com dados de menores. Fica como integração opcional futura |

## Consequências

- **Positivas:**
  - toda flexibilização sensível deixa rastro verificável;
  - a escola amplia a captura conforme a sua política;
  - a adulteração do registro é detectável;
  - a consulta deixa de exigir acesso ao banco.
- **Negativas e custos:**
  - um marco novo (M7b) no caminho da Fase 1;
  - o volume de dados cresce com a captura de acessos (mitigado pela retenção e pelas partições);
  - o segredo do HMAC precisa de cópia de segurança junto com o banco, ou a verificação de registros antigos deixa de ser possível;
  - o identificador de máquina não identifica o hardware.
- **O que muda no código ou nos documentos:**
  - **Código:** migração (colunas novas, partições, tabela de configuração), o pacote de auditoria com a fila e o selador, o mapeamento rota → tela/ação no transporte, o cookie do dispositivo, a tela de configuração e a de consulta.
  - **CLAUDE.md:** a regra 7.
  - **Documentos:** [modelo de dados](../modelo-de-dados.md), [API](../api.md), [segurança e LGPD](../seguranca-e-lgpd.md), o roadmap e o backlog. A variável nova (`ALCANCE_AUDITORIA_SEGREDO`) vai para o [ambiente de desenvolvimento](../../engenharia/ambiente-de-desenvolvimento.md).

## Nota de detalhamento (entrega do M7b, 2026-11-14)

O [contrato do M7b](../marcos/m7b-motor-de-auditoria.md) refinou dois pontos desta decisão. Nenhum contradiz a ADR; ambos a tornam mais estrita.

- **Alteração configurável na transação, não na fila.** O item 7 manda "as demais capturas configuráveis" para a fila. No contrato, **cadastro, alteração e exclusão configuráveis continuam gravados na transação da mudança**, como já eram: o serviço conhece o valor anterior, mover para a fila seria um retrocesso de atomicidade, e o custo é desprezível porque escritas são raras. A fila ficou com o que a decisão quis aliviar: o volume das leituras (acessos) e as impressões sem dados de aluno. O mínimo obrigatório **nunca** passa pela fila.
- **Ordem de selagem.** O selador sela cada cadeia na ordem do tempo (`ocorrido_em`, `id`), **com a gênese primeiro**, e a cadeia `permanente` antes da `acesso`. A gênese leva a contagem e o resumo do legado copiado pela migração `000015`, e é por isso que a integridade dos registros anteriores ao M7b é limitada a essa contagem.
- **Duas cadeias e `mac_origem`.** Os acessos ficam numa cadeia própria, para que a retenção apague blocos mensais sem quebrar a cadeia das alterações. Cada registro carrega `mac_origem`, que prova que ele nasceu na aplicação antes de a cadeia o selar.
