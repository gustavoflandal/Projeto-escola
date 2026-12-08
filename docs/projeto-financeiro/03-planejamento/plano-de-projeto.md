# Módulo Financeiro do Alcance — Plano de projeto

> Derivado de: [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) (prevalece sobre este plano); [especificação do módulo](../01-especificacao/especificacao-modulo-financeiro.md), realinhada em 2026-11-25; [adendo 01](../01-especificacao/adendo-01-internacionalizacao-e-configuracao.md); os estudos em `../02-estudos/`; as decisões do Alcance ADR-0001, ADR-0004, ADR-0008, ADR-0017, ADR-0018, ADR-0026, D-07, D-13, D-40, [D-99](../../produto/decisoes-pendentes.md#d-99--o-financeiro-passa-a-ser-módulo-do-alcance-) e [L-01 a L-09](../../produto/decisoes-pendentes.md#do-módulo-financeiro-registradas-pela-especificação-financeira); a [entrevista de 2026-11-29](../../produto/entrevistas/2026-11-29-financeiro-comunica-prioridade.md).

29 nov 2026 · Versão 3. Reescreve a versão 2 (13 nov 2026), que tratava o financeiro como **produto separado** chamado Lastro, com banco, binário, `go.mod`, portas e identidade (OIDC) próprios. Esse desenho caiu com a D-99 e a ADR-0027 (2026-11-25). As seções de negócio (objetivos, escopo funcional, fases P e A, qualidade) foram mantidas; as de topologia, decisões, arquitetura e marcos foram reescritas.

Marcação: **🔧** indica proposta técnica da equipe, ainda não decidida, para a revisão do `arquiteto` e do `seguranca-lgpd` que a ADR-0027 exige antes do contrato do primeiro marco.

## 1. Identificação

| Item | Definição |
| --- | --- |
| Produto | O **Alcance**. O financeiro é a área "Financeiro" do Alcance; no código, o pacote `financeiro`. Sem nome, marca, logotipo ou matiz próprios (ADR-0027, item 2). O nome "Lastro" está descontinuado |
| Natureza | **Módulo do Alcance**: mesmo repositório, banco, binário e implantação, ligado por escola e **desligado por padrão** (ADR-0027) |
| Mercado | Brasil, Paraguai e Argentina; português e espanhol |
| Problema | A escola fatura, cobra e concilia o ano letivo em planilha e no site do banco |
| Resultado esperado | Uma escola real fatura, cobra e concilia sem planilha paralela, dentro da lei do seu país, sem que nenhum dado financeiro chegue ao pedagógico |
| Usuários | Operador e gestor financeiro, secretaria, direção, contador e responsável financeiro (portal) |
| Estágio | Especificação realinhada, adendo 01 e estudos prontos; **nenhuma linha de código** |

### Posição no roadmap

- O módulo começa **depois da Fase 1 do Alcance** (decisão de 2026-10-26, mantida pela ADR-0027), que tem prazo no início do ano letivo de 2027. O `CLAUDE.md` proíbe código do financeiro sem pedido explícito do responsável.
- Em **2026-11-29** o responsável cortou a **Onda 5** (comércio e expansão) do planejamento ativo e fixou a ordem: **Comunica primeiro, financeiro em seguida**, ambos antes de qualquer item da antiga Onda 5. A decisão é a **D-176**, registrada em `docs/produto/decisoes-pendentes.md` **na linha `feat/m13-email`**, ainda não reconciliada com a `main`. Ver a [entrevista de 2026-11-29](../../produto/entrevistas/2026-11-29-financeiro-comunica-prioridade.md).
- A ordem tem uma consequência técnica: o portal do responsável usa a conta da família do Comunica (L-08), que já existirá quando o financeiro precisar dela.
- A D-176 permite que o **credenciamento bancário** (4 a 8 semanas) comece em paralelo, antes do código. Hoje isso esbarra na L-05 (sem provedor) e na L-10 (sem escola piloto).

## 2. Objetivos e como serão medidos

| # | Objetivo | Medida | Fase |
| --- | --- | --- | --- |
| 1 | Gerar e cobrar o ano letivo sem planilha | Zero parcelas criadas à mão numa escola em regime | 1 |
| 2 | Conciliar sem conferência manual | Mais de 95% de baixas automáticas num mês real | 1 mede, 3 atinge |
| 3 | Antecipar a inadimplência | Risco sinalizado antes do vencimento | 3 |
| 4 | Ficar invisível quando desligado | Com o módulo desligado, o Alcance é idêntico: rotas em 404, nenhum menu, coluna ou relatório (Fin:CF-40, CF-41) | 0 em diante |
| 5 | Separar dinheiro de pedagogia no mesmo processo | Professor sem rota financeira (CF-50); boletim sem consulta ao financeiro (CF-51); tela pedagógica idêntica para inadimplente (CF-52); nenhum pacote pedagógico importa pacote financeiro (CF-46) | 0 em diante |
| 6 | Manter a escola dentro da lei | CF-50 a CF-56 passando, conferidos por alguém de fora | 0 em diante |
| 7 | Atender três países com um só código | Modelo Brasil passa CF-01 a CF-56 sem alteração; modelo fictício passa a suíte de cálculo (CF-75) | 0 |
| 8 | Operar em português e espanhol | Nenhuma chave faltando em `es`; nenhum texto solto em tela | 0 em diante |

O objetivo 4 era "acoplar sem tocar no núcleo", da Fase 2. Sem dois produtos não há o que acoplar: o que se mede é a **invisibilidade do módulo desligado**, desde a primeira migração.

O objetivo 5 é o mais exposto da ADR-0027. Antes, a separação vinha da topologia (dois bancos, dois binários); agora ela depende de estrutura e de teste.

## 3. Stack e ambiente

A do Alcance (ADR-0001), sem desvio, **porque é o Alcance**: não há stack, binário nem módulo Go próprios.

| Camada | Escolha |
| --- | --- |
| Banco | O PostgreSQL 16 do Alcance, nas mesmas migrações (`/migracoes`, `golang-migrate`, embutidas no binário) |
| Backend | O binário do Alcance (`cmd/servidor`), Go 1.25 fixado no `go.mod` da raiz, `GOTOOLCHAIN=local`, `chi`, `pgx` |
| Frontend | O cliente React do Alcance (`web/`), com TypeScript, Vite e Vitest; o portal do responsável vai no cliente da família do Comunica (ADR-0026, item 8; L-08) |
| Sessão | A da equipe, do Alcance (ADR-0010); a da família, do Comunica (ADR-0026, itens 3 e 4). Sem OIDC, sem conta própria (L-03 sem objeto; L-08) |
| Autorização | Na camada de serviço, no padrão da ADR-0004. Papel pedagógico não concede nada no financeiro |
| Auditoria | O motor do Alcance (ADR-0018), com as ações financeiras no catálogo tela × ação e no mínimo obrigatório |
| Documentos | Template HTML renderizado no servidor, como o boletim |
| Design | Os tokens de `docs/design/tokens.json`; uma marca só, a do Alcance |
| Idioma | Os dicionários do Alcance, `pt-BR` e `es` (ADR-0017), com as chaves do módulo num espaço próprio 🔧 |
| Implantação | A mesma imagem e o mesmo compose; uma instância por escola (ADR-0008); hospedagem a critério da escola (D-13) |
| Código | Identificadores, banco e documentação em português do Brasil |

Diferença em relação ao resto do Alcance: lá a nota usa decimal exato; aqui o dinheiro é `bigint` na menor unidade da moeda (centavos no Brasil, regra inegociável 13). Decimal só aparece em percentual (`numeric(5,2)`).

### Banco no Docker local

Não há banco novo. O módulo usa o contêiner, os bancos e as portas que o Alcance já usa ([ambiente de desenvolvimento](../../engenharia/ambiente-de-desenvolvimento.md)):

| Item | Como fica |
| --- | --- |
| Servidor | Contêiner `db` do `docker-compose.yml`, `postgres:16-alpine`, só em `127.0.0.1`, porta **5450** |
| Bancos | Os do Alcance: `alcance_demo` (trabalho e demonstração), `alcance_teste` (um esquema novo por teste) e `alcance_equiv_demo` (equivalência, sem dado financeiro). Nenhum `lastro*` |
| Migrações | A mesma linha de `/migracoes`. As tabelas financeiras existem em toda instalação, vazias com o módulo desligado (especificação, "Como o módulo é ligado") |
| Tabelas | Prefixo `financeiro_` 🔧 (`financeiro_contrato`, `financeiro_parcela`…). Ver a justificativa abaixo |
| Papel de banco | Ver "Papel de banco" abaixo 🔧 |
| API | A do Alcance, porta **8090**, grupo de rotas `/api/v1/financeiro/…` |
| Vite | O do Alcance, porta **5180** |
| E-mail | O correio do Alcance; no desenvolvimento, o Mailpit (SMTP 1030, interface 8030) |
| Variáveis | `ALCANCE_*`. Só as credenciais de provedor (banco, PIX, emissor fiscal) são novas, como `ALCANCE_FINANCEIRO_*` 🔧, com variante `_FILE` para segredo |

As portas 8091 e 5181 da versão 2 deixam de existir. A 8091, aliás, já é usada pela ferramenta de capturas de tela (`ferramentas/telas`).

**Prefixo `financeiro_` 🔧.** A especificação usa nomes lógicos (`plano`, `contrato`, `parcela`, `credito`, `feriado`…). No mesmo banco, alguns deles colidem com tabelas do núcleo, ou podem colidir no futuro (`responsavel`, `auditoria`, `escola`). O prefixo resolve a colisão e torna mecânicos dois testes de separação: a varredura que procura tabela financeira em consulta pedagógica e a lista de privilégios. Um esquema PostgreSQL próprio (`financeiro.parcela`) foi considerado e descartado: o `internal/testebanco` cria um esquema por teste, e dois esquemas por teste complicariam a esteira sem ganho sobre o prefixo.

### Papel de banco

**Na `main`, hoje**, a aplicação conecta com um papel só, e o privilégio mínimo é pendência anterior à produção ([segurança e LGPD](../../arquitetura/seguranca-e-lgpd.md#pendências-antes-da-produção)). A **ADR-0024**, que resolve essa pendência, está na linha `feat/m13-email` (M12), ainda não reconciliada com a `main`. Ela fixa três papéis de nomes fixos: `alcance` (superusuário de inicialização, só local), `alcance_migracao` (dono, aplica migrações) e `alcance_app` (execução, sem posse nem atributo especial). Os privilégios saem de um reconciliador único (`migracoes/privilegios/privilegios.sql`), e a partida confere o que o papel de execução consegue fazer de fato.

A ADR-0027 garante a separação por estrutura e por teste, e não menciona papel de banco próprio. **Proposta 🔧, a decidir na revisão de entrada:** um quarto papel, **`alcance_financeiro`**, no mesmo padrão da ADR-0024:

| Papel | Nas tabelas do núcleo | Nas tabelas `financeiro_*` |
| --- | --- | --- |
| `alcance_app` (pedagógico e administração) | Como na ADR-0024 | **Nenhum privilégio** |
| `alcance_financeiro` (só o serviço financeiro) | `SELECT` apenas nas tabelas de identificação que o módulo lê: aluno, turma, série, ano letivo, matrícula, responsável e vínculo, contraturno. **Nada** em nota, chamada, avaliação, objetivo, anexo, observação ou auditoria | Conforme o reconciliador: sem `DELETE` nas tabelas só de inserção (`financeiro_lancamento`, `financeiro_pagamento`), nunca `TRUNCATE` |

Com isso, três proibições deixam de depender só de teste e passam a ser recusadas pelo banco:

- "o módulo não escreve no núcleo" (proibição 1 da especificação);
- "nenhuma consulta pedagógica lê tabela financeira" (ADR-0027, item 7);
- "o financeiro vê do aluno apenas identificação" (especificação, "Separação", item 2).

Custos: um segundo *pool* de conexões no mesmo binário, uma terceira URL (`ALCANCE_BANCO_URL_FINANCEIRO`), a conferência de partida estendida ao papel novo e os testes de integração rodando com os dois papéis. A auditoria continua gravada pelo motor, com o papel dele.

A alternativa é um papel só, com a separação garantida apenas pelos testes, que é o que a ADR-0027 diz hoje. **Recomendação: o papel próprio.** A ADR-0027 chama a perda da separação física de "risco principal". Se aprovado, entra como nota na ADR-0024 ou em ADR própria, antes do contrato do MF0.

### Onde o código vive

No repositório e no módulo Go do Alcance, **sem `go.mod` próprio e sem raiz `/lastro`**. O módulo ocupa subpacotes das mesmas camadas (seção 6).

A garantia de que o pedagógico não depende do financeiro deixa de ser "outro módulo Go, que não compila junto" e passa a vir de quatro mecanismos:

1. **Teste do grafo de pacotes (Fin:CF-46).** Nenhum pacote fora do conjunto financeiro importa um pacote financeiro, salvo a montagem:
   - `cmd/servidor` e `internal/aplicacao`, que ligam serviço a repositório;
   - `internal/transporte/api`, que pode montar o sub-roteador financeiro e nada mais.

   Para o grafo enxergar a fronteira, o financeiro precisa de **subpacotes próprios**. Hoje `internal/dominio` e `internal/repositorio` são pacotes únicos, e um arquivo pedagógico chamaria uma consulta financeira sem import novo 🔧.
2. **Teste do roteador (Fin:CF-40, CF-50).** Percorre todas as rotas e falha se alguma não estiver classificada, no molde do item 5 da ADR-0026. Toda rota financeira fica fora do perfil de professor, e com o módulo desligado responde 404.
3. **Papel de banco**, se a proposta acima for aprovada.
4. **Varredura das telas e relatórios pedagógicos** procurando dado financeiro (especificação, "Estratégia", item 4).

## 4. Escopo

### 4.1 Dentro, por fase

A numeração das fases 1 a 5 é a da [especificação](../01-especificacao/especificacao-modulo-financeiro.md#fases). A fase 0 e as fases P e A são deste plano.

| Fase | Entra |
| --- | --- |
| 0 · Fundação | Revisão de entrada e ADRs; chave de liga e desliga do módulo; testes de separação; migrações do modelo de dados (`financeiro_*`, com chave estrangeira para o núcleo); pacote de cálculo; perfil financeiro com modelo Brasil e modelo fictício de teste; chaves `pt-BR` e `es`; papéis financeiros, alçadas e catálogo de auditoria |
| 1 · Cobrar um ano letivo (Brasil) | Cadastro do responsável financeiro (CPF e endereço) ligado ao `responsavel` do Alcance; planos, contratos e concessões; parcelas; boleto e PIX; baixa por retorno, webhook e manual; acordo simples; portal do responsável; informe de IR e declaração de quitação; relatórios básicos; exportação contábil em CSV; tela do perfil financeiro. Aluno, turma e responsável **já vêm do Alcance**: não há importação por planilha nem cadastro paralelo |
| 2 · Matrícula e contrato digital | Contrato do ano a partir da pré-matrícula aprovada (LP-01); taxa de matrícula e primeira parcela no aceite (LP-02); aceite pelo responsável financeiro no portal, com trilha e PDF assinado (LP-03); rematrícula (LP-04); situação do contrato para a secretaria (LP-05); calendário de rematrícula com o prazo de 45 dias; desconto de irmão pelo vínculo de responsável do núcleo. Cobre a lacuna BC-14 |
| 3 · Cobrar bem | Régua configurável, acordos com simulação, cartão, Pix Automático, NFS-e (pelo Fiscal Hub, L-13), importação de extrato, painéis de inadimplência, fechamento mensal, link de pagamento por e-mail (LP-06), avisos pela categoria "Financeiro" do Comunica (LP-10) |
| P · Paraguai | Modelo confirmado, instrumentos de cobrança, fatura eletrônica SIFEN, modelos de contrato e mensagem em espanhol, piloto |
| A · Argentina | Modelo confirmado, tabela de preço com vigência e ato de autorização, instrumentos de cobrança, fatura eletrônica ARCA, piloto |
| 4 · Loja e materiais | **Fora do planejamento ativo** desde 2026-11-29: BC-16 e BC-17 eram da Onda 5, cortada pela D-176. Volta só com demanda real de uma escola cliente |
| 5 · Escalar | Exportação contábil parametrizável, previsão de recebimento, prestação de contas de filantropia, negativação com travas. Multiunidade (BC-19) saiu com a D-176 e segue a ADR-0008 |
| Sob demanda | Contas a pagar enxuto |

**O que saiu.** A antiga "Fase 2 · Acoplar" deixou de existir. Ela previa contrato de leitura, eventos do Alcance (inclusive os de contraturno), reconciliação de cadastro e OIDC. O que ela entregaria já vem de nascença:

- o módulo lê aluno, turma, ano letivo, matrícula, responsável e contraturno **direto das tabelas do Alcance, por chave estrangeira**, desde a fase 0;
- não há cópia, evento, contrato versionado nem identidade federada (ADR-0027, item 3).

A reserva de vaga, que também estava ali, é do núcleo (pré-matrícula), não do financeiro.

**Fases P e A.** Não têm posição fixa: cada uma começa quando houver escola piloto e especialistas locais, e depende só das fases 0 e 1. Recomendação de ordem (L-12): Paraguai primeiro, porque tem moeda estável, preço livre e lei de inadimplência igual à brasileira; Argentina depois, entrando por escolas sem aporte estatal.

### 4.2 Fora

- Contabilidade completa, folha, compras e estoque.
- PDV e cantina, cobrança judicial, antecipação de recebíveis e emissão de certificado digital.
- CRM de captação.
- Fórmula livre digitada pela escola, e código específico por país fora do perfil.
- Loja, materiais e multiunidade, fora do planejamento ativo (D-176).
- **Qualquer cruzamento entre inadimplência e desempenho, presença ou comportamento**, e qualquer "visão completa do aluno" que junte as duas coisas. Não é fase futura: não existe no produto (Fin:CF-55).

### 4.3 Invariantes

As doze invariantes globais estão na seção 3 do adendo 01, atualizada para o módulo em 2026-11-29. Somam-se a elas as seis proibições da especificação ("O que o módulo nunca faz"). Valem em toda fase, não são configuráveis e têm teste automatizado desde a fase 0.

## 5. Decisões

### 5.1 Tomadas

| Decisão | Registro |
| --- | --- |
| O financeiro é **módulo do Alcance**: mesmo repositório, banco, binário e implantação, ligado por escola e desligado por padrão; nome "Lastro" descontinuado | D-99, [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) (2026-11-25), que substituiu a ADR-0007 e a ADR-0021 |
| As proibições da ADR-0007 continuam valendo integralmente, agora como separação interna | ADR-0027, item 5 |
| Cadastro lido por chave estrangeira; o responsável financeiro, com CPF, em tabela do módulo | ADR-0027, itens 3 e 8; D-07 |
| Comunica primeiro, financeiro em seguida; Onda 5 fora do planejamento ativo | D-176 (2026-11-29, linha `feat/m13-email`) |
| L-04 · Recusa de rematrícula é sempre decisão humana, com motivo registrado | 🟢 2026-11-29, por delegação, a revisar pelo responsável |
| L-07 · Ligar o módulo expõe o **portal do responsável** à internet; a secretaria pode ficar só na rede local | 🟢 2026-11-29 |
| L-08 · O portal do responsável usa a **conta da família do Comunica** | 🟢 2026-11-29 |
| L-13 · O emissor fiscal no Brasil será o **Fiscal Hub**, ferramenta própria do responsável | 🟢 Intenção registrada em 2026-11-29; desenho na Fase 3 (seção 7) |
| L-15 · As regras seguem `RF-01`…`RF-10` dentro da pasta; fora dela, `Fin:RF-nn` | ADR-0027 e [README da pasta](../README.md#convenções); o prefixo `Lastro:` está descontinuado |
| O financeiro acompanha o Alcance em Brasil, Paraguai e Argentina, com português e espanhol | Responsável, 2026-11-13 |
| Módulo de configuração com as regras de cada país (perfil financeiro) | Responsável, 2026-11-13 |
| Uma instância por escola | ADR-0008, por adoção |
| Idioma da escola, espanhol único | ADR-0017 e D-40, por adoção |

As duas decisões de 2026-11-13 ainda **não estão** em `docs/produto/decisoes-pendentes.md` nem em entrevista: o adendo 01 e o estudo de internacionalização as citam, sem o registro. Pela regra do repositório ("se não está em `docs/`, não foi decidido"), registrá-las é o primeiro passo da fase 0. As outras duas daquela data ("stack igual à do Alcance" e "banco no Docker local") foram absorvidas pela ADR-0027: o financeiro é o Alcance.

**Sem objeto desde a ADR-0027:** L-01 (nome "Lastro"), L-02 (matiz próprio por produto), L-03 (provedor de identidade OIDC) e L-06 (financeiro isolado como prioridade de mercado).

### 5.2 Pendentes

| # | Decisão | Situação e recomendação | Bloqueia |
| --- | --- | --- | --- |
| L-05 | Primeiro banco ou provedor de cobrança | 🟡 Aberta. Sem escola piloto real, não há provedor. O adaptador `EmissorCobranca` nasce trocável, sem travar num provedor. Quando houver piloto: um com API de boleto e PIX; CNAB depois | **Fase 1** (bloco 1C) |
| L-09 | Retenção do CPF e dos dados de cobrança depois do fim do contrato; o que entra nas exportações | 🟡 Aberta. Matéria de LGPD, para o `seguranca-lgpd`, no mesmo caminho do parecer prévio do M18 | **Fase 0** (modelo de dados e exportações) |
| L-10 | Escola piloto brasileira | 🟡 150 a 400 alunos, um mês em paralelo. Destrava a L-05 e o credenciamento bancário | **Fase 1** |
| L-11 | Idioma do portal do responsável | 🟡 O da escola, como no Alcance e no Comunica (D-40), porque o portal vive na conta da família (L-08). Reavaliar se uma escola de fronteira pedir | Fase 1 |
| L-12 | Ordem dos países | 🟡 Paraguai antes da Argentina | Fase P |
| L-14 | Canal de mensagem da régua | 🟡 Sem mensageria própria: e-mail pelo correio do Alcance e aviso pela categoria "Financeiro" do Comunica (LP-10), só ao responsável financeiro. WhatsApp e SMS dependem da D-173 | Fase 3 |

L-10 a L-15 nasceram neste plano (versão 2) e foram levadas para `decisoes-pendentes.md` em 2026-11-29.

**Números antigos.** Na versão 2, L-07 a L-09 tinham outro assunto. O registro oficial reaproveitou esses números para as perguntas da ADR-0027:

| Número | Na versão 2 deste plano | Desfecho | No registro oficial, hoje |
| --- | --- | --- | --- |
| L-07 | Quando o financeiro começa | Resolvida: depois da Fase 1 e do Comunica (D-176) | Exposição à internet |
| L-08 | Onde o código vive (`/lastro` com `go.mod` próprio) | Resolvida pela ADR-0027: no Alcance, sem módulo Go próprio | Conta do portal |
| L-09 | Banco de desenvolvimento (papel e bancos próprios) | Resolvida pela ADR-0027: o banco do Alcance | Retenção do CPF |

**Pendências técnicas 🔧**, para a revisão de entrada do `arquiteto` e do `seguranca-lgpd` (ADR-0027, "Situação"). Não são perguntas ao responsável:

1. Papel de banco `alcance_financeiro` e prefixo `financeiro_` (seção 3).
2. Como o financeiro percebe os fatos do núcleo (seção 6).
3. **Rotas do portal na sessão da família.** A L-08 põe o portal na conta da família do Comunica, mas o item 6 da ADR-0026 diz que as rotas da família só chamam serviços do Comunica. A emenda (rotas financeiras da família, só para quem é responsável financeiro, sem nenhum serviço pedagógico) precisa de ADR antes do bloco 1F.
4. Papéis financeiros atribuídos à parte, em tabela própria, **sem novo valor em `perfil_usuario`**, pelo mesmo raciocínio da ADR-0026 (alternativa "novo perfil em `usuario`"). Junto disso:
   - o que o administrador do Alcance pode fazer no módulo (ligar e atribuir papéis, sem ler dado financeiro por isso);
   - como o contador externo entra.
5. Reconciliar as duas linhas, `main` e `feat/m13-email`, antes do MF0. Na outra linha há uma ADR-0027 diferente, com papel `alcance_lastro` e uma fachada de leitura do núcleo (`servico/leituranucleo`), e estão lá a ADR-0024, a D-176 e a pré-matrícula e a matrícula do núcleo (M16, M17), de que a Fase 2 depende.

## 6. Arquitetura de referência

Um banco, um binário, um sistema de design. O módulo é um conjunto de subpacotes nas camadas do Alcance, no mesmo sentido de dependência: transporte → serviço → repositório → domínio. Esta árvore detalha a tabela "Onde o módulo mora" da especificação; os subpacotes são proposta 🔧, a confirmar no contrato do MF0.

```
/cmd/servidor                       o binário do Alcance; liga o módulo por configuração
/internal/dominio/financeiro        entidades e enumerações financeiras, sem infraestrutura
/internal/servico/financeiro        regras, alçadas, autorização, máquina de estados da parcela
/internal/servico/financeiro/calculo  funções puras sobre inteiros: Fin:RF-01 a RF-10
/internal/servico/financeiro/perfil   perfil financeiro, modelos de país, travas e vigência
/internal/repositorio/financeiro    consultas parametrizadas às tabelas financeiro_* e leitura do núcleo
/internal/transporte/api/financeiro sub-roteador /api/v1/financeiro/… e as rotas do portal
/internal/financeiro/integracao     portas EmissorCobranca, Recebedor, EmissorFiscal, Mensageria
                                    e seus adaptadores (banco/PIX, Fiscal Hub, correio e Comunica)
/internal/aplicacao                 adaptadores que ligam o serviço financeiro ao repositório
/migracoes                          a mesma linha de migrações; tabelas financeiro_*
/web/src/paginas/financeiro         telas da equipe financeira
/web/src/familia/financeiro         portal do responsável, no cliente da família (ADR-0026, item 8)
```

**O que não existe mais:**

- `/lastro` e o `go.mod` próprio;
- `/internal/acoplamento`, que era o cliente da API do Alcance e o assinante de eventos;
- `/internal/testebanco` e `/internal/dicionario` próprios: o módulo usa os do Alcance.

A única camada de integração é com **sistemas externos reais**: banco e PIX, cartão, emissor fiscal (Fiscal Hub) e mensageria. A mensageria fica atrás de uma porta, implementada pelo correio do Alcance e pelo Comunica.

**Regras:**

- `calculo` não depende de ninguém e recebe o perfil já resolvido.
- Nenhum pacote de negócio testa o país (CF-73).
- Nenhum pacote de domínio importa um adaptador concreto.
- Nenhum pacote pedagógico importa pacote financeiro (CF-46).
- O repositório financeiro **lê** o núcleo e **nunca escreve** nele.
- Nenhum serviço do núcleo chama serviço financeiro.

**Como o financeiro percebe os fatos do núcleo 🔧.** A especificação troca os quatro eventos antigos pelos "mesmos fatos, observados no mesmo banco". Os fatos são matrícula efetivada ou encerrada, turma alterada, ano letivo aberto e, na Fase 2, pré-matrícula aprovada e intenção de rematrícula. O contrato do MF0 precisa fixar o mecanismo. A restrição vem da proibição 2: o financeiro **nunca** entra na transação nem no caminho de resposta de um serviço do núcleo. Um defeito do financeiro não pode impedir uma matrícula, uma transferência ou um boletim. Candidatos:

- o financeiro lê o estado da matrícula quando age (gerar parcelas, faturar o mês), com uma rotina periódica de conferência, idempotente (CF-43, CF-44);
- ou uma tabela de fatos do núcleo, escrita sem saber quem a consome e lida pelo financeiro depois da gravação.

Fica descartado um gancho chamado pelo núcleo dentro da própria transação, que é o "serviço pedagógico chama serviço financeiro" com outro nome.

| Módulo de negócio | Requisitos |
| --- | --- |
| Perfil e configuração | Fin:RF-CFG, RF-LOC, RF-ADM |
| Responsável financeiro | Especificação, "O que o módulo lê do núcleo" e "Modelo de dados" |
| Contratos | Fin:RF-CTR |
| Faturamento | Fin:RF-FAT |
| Cobrança | Fin:RF-COB |
| Recebimento | Fin:RF-REC |
| Inadimplência | Fin:RF-INA |
| Fiscal e relatórios | Fin:RF-REL |
| Portal | Fin:RF-POR |

## 7. Fases, entregas e critérios de saída

As durações são **estimativas de ordem de grandeza** para um desenvolvedor com o Claude, e supõem dedicação ao financeiro, que pela D-176 vem depois do Comunica. Recalibre ao fim da fase 0. A fase 0 encolheu em relação à versão 2: não há estrutura, banco, sessão nem esteira próprios a montar.

### Fase 0 · Fundação (3 a 5 semanas)

| Entrega | Detalhe |
| --- | --- |
| Registro e revisão de entrada | Decisões de 2026-11-13 em `decisoes-pendentes.md`; revisão do `arquiteto` e do `seguranca-lgpd` (ADR-0027) sobre as pendências 🔧 da seção 5.2 e a L-09 |
| ADR do financeiro multipaís | Adendo 01 convertido em ADR (perfil financeiro, dinheiro na menor unidade da moeda) |
| Contrato do MF0 | Em `docs/arquitetura/marcos/`, antes do código; LP-01 a LP-10 reescritos com a numeração do projeto (ADR-0027, item 10) |
| Chave do módulo | No mesmo molde do Comunica (ADR-0026, item 2), reaproveitando o mecanismo do MC0. Desligado: rotas em 404, nenhum menu, nenhuma coluna (CF-40, CF-41) |
| Testes de separação | Roteador classificado (CF-40, CF-50); grafo de pacotes (CF-46); papel de banco, se aprovado; varredura das telas pedagógicas |
| Modelo de dados v1 | Tabelas `financeiro_*` com chave estrangeira para aluno, turma, ano letivo, matrícula e responsável do Alcance; nenhuma cópia; `financeiro_responsavel` com documento cifrado; restrições e chaves únicas no banco |
| Pacote `calculo` | Fin:RF-01 a RF-10, com CF-01 a CF-32, CF-60, CF-61 e testes de propriedade (a soma das parcelas é **exatamente** a anuidade) |
| Perfil financeiro | Modelo Brasil, modelo fictício de teste, travas, vigência e travamento estrutural (CF-62 a CF-68, CF-75) |
| Dicionário | Chaves do módulo em `pt-BR` e `es`, a compilação falha com chave ausente (CF-70) |
| Perfis e auditoria | Papéis financeiros, matriz de permissões e alçadas na camada de serviço (ADR-0004); ações no catálogo do motor (ADR-0018) e no mínimo obrigatório |

**Saída:**

- a suíte de cálculo passa nas três moedas, e o modelo Brasil reproduz a especificação;
- o CF-73 impede teste de país fora do perfil;
- CF-40, CF-41, CF-46 e CF-50 passam com o módulo vazio;
- com o módulo desligado, o Alcance passa na própria suíte sem nenhuma alteração.

### Fase 1 · Cobrar um ano letivo, Brasil (11 a 17 semanas)

| Bloco | Entrega | Requisitos |
| --- | --- | --- |
| 1A · Responsável e contrato | Cadastro do responsável financeiro (CPF, endereço) ligado ao `responsavel` do Alcance; planos, contratos, concessões, PDF do contrato; atividade de contraturno como item cobrável (ADR-0016) | Fin:RF-CTR-01 a 07; LP-08 |
| 1B · Faturamento | Geração do ano com prévia, avulsas, recálculo, proporcional, cancelamento; encerramento de matrícula percebido pelo mecanismo da seção 6 | Fin:RF-FAT-01 a 06, 08; CF-42 a CF-45 |
| 1C · Cobrança | Primeiro adaptador de boleto e PIX, emissão em lote em três passos, reemissão, envio pelo correio do Alcance | Fin:RF-COB-01 a 05 |
| 1D · Recebimento | Retorno e webhook idempotentes, baixa manual, pagamento a menor, a maior e duplicado, estorno, divergências, caixa do dia | Fin:RF-REC-01 a 06, 08 |
| 1E · Inadimplência básica | Encargos, lista por faixa, acordo simples, desconto em encargos com alçada | Fin:RF-INA-01 a 04 |
| 1F · Portal | Na conta da família do Comunica (L-08), exposto à internet (L-07), só para o responsável financeiro: faturas, segunda via, PIX copia e cola, comprovantes, informe de IR, declaração de quitação. Área separada da janela pedagógica do Comunica, nunca na mesma tela | Fin:RF-POR-01 a 05 |
| 1G · Gestão | Ficha financeira, painel do dia, receita em três números, relatórios, exportação CSV, tela do perfil | Fin:RF-REL-01 a 05, RF-ADM-01 a 05, RF-CFG-02 a 06 |
| 1H · Piloto | Carga dos contratos e saldos em aberto da escola, operação em paralelo por um ciclo mensal completo, corte | Critérios de aceite |

**Saída:** uma escola real fatura, cobra e concilia um mês inteiro sem planilha paralela; 300 cobranças são emitidas em lote com prévia conferida; o responsável paga pelo celular em menos de um minuto.

**Dependências:**

- O bloco 1C depende da L-05 e do credenciamento no ambiente de homologação do provedor, que tem prazo próprio (4 a 8 semanas). Peça o acesso assim que houver provedor; a D-176 permite começar em paralelo.
- O bloco 1F depende do Comunica com a conta da família em produção e da ADR que emenda o item 6 da ADR-0026 (seção 5.2).

### Fase 2 · Matrícula e contrato digital (4 a 6 semanas)

**Depende de:** pré-matrícula e matrícula do núcleo (M16 e M17, na linha `feat/m13-email`) e da Fase 1.

**Entrega:**

- o contrato do ano preparado a partir da pré-matrícula aprovada (LP-01);
- taxa de matrícula e primeira parcela cobradas no aceite (LP-02);
- aceite pelo responsável financeiro no portal, com a trilha (conta autenticada, código por e-mail, data, aparelho, versão, hash) e PDF assinado (LP-03);
- rematrícula (LP-04), com o calendário e o prazo legal de 45 dias;
- a tela "situação do contrato" para a secretaria (LP-05);
- desconto de irmão lido do vínculo de responsável do núcleo.

**Duas regras desta fase:**

- A situação financeira aparece **só em tela do financeiro**. O serviço de rematrícula do núcleo não consulta o módulo, e a recusa de rematrícula é sempre decisão humana, com motivo (L-04, CF-56).
- Todo fato do núcleo chega ao financeiro pelo mecanismo da seção 6, sem evento entre produtos e sem OIDC.

**Saída:** uma família matricula e aceita o contrato pelo portal, sem papel. CF-43, CF-44 e CF-56 passam.

### Fase 3 · Cobrar bem (10 a 14 semanas)

**Entrega:**

- régua com janela de horário e teto de frequência, só ao responsável financeiro (CF-53, CF-54);
- acordos com simulação;
- cartão e Pix Automático;
- NFS-e e importação de extrato;
- painéis e gráficos F1 a F8;
- fechamento mensal;
- pedido de negociação pelo portal;
- link de pagamento por e-mail (LP-06) e avisos pela categoria "Financeiro" do Comunica (LP-10).

**Saída:** acima de 95% de baixas automáticas e queda medida na inadimplência da piloto.

#### NFS-e pelo Fiscal Hub (intenção registrada, não desenho)

Em 2026-11-29 o responsável pediu que a emissão de NFS-e use o **Fiscal Hub** (`D:\Projeto-Fiscal-Hub`), ferramenta própria dele, como implementação da porta `EmissorFiscal`. Fica no lugar da chamada direta à API nacional da NFS-e ou de um intermediador genérico ([entrevista](../../produto/entrevistas/2026-11-29-financeiro-comunica-prioridade.md#nota-sobre-o-fiscal-hub); L-13).

**Ninguém leu o código do Fiscal Hub ainda.** A API, o formato de troca, a autenticação, a hospedagem frente a uma instância por escola, a cobertura de SIFEN e ARCA e o tratamento de cancelamento e nota de crédito ficam para quando a Fase 3 for desenhada.

O que já vale:

- O Fiscal Hub entra **atrás da porta `EmissorFiscal`**, como qualquer adaptador. O domínio não o conhece, e trocá-lo não muda o módulo.
- A NFS-e continua emitida **na confirmação do pagamento**, com o responsável financeiro como tomador. O Fiscal Hub recebe só dado fiscal (tomador, valor, serviço), **nunca** dado pedagógico.
- O envio do CPF a um sistema externo entra na revisão da L-09.

Até a Fase 3, a Fase 1 emite nota por fora (estudo de necessidades, inconsistência 1).

### Fase P · Paraguai, e fase A · Argentina (6 a 10 semanas cada, depois da confirmação)

| Etapa | Paraguai | Argentina |
| --- | --- | --- |
| Confirmar o modelo | Advogado e contador locais respondem os itens `?` do adendo | Idem, por província e por regime (com ou sem aporte) |
| Cobrança | Adaptador de transferência instantânea com QR; débito automático | Adaptador de transferência com QR interoperável; DEBIN |
| Fiscal | SIFEN: documento assinado, cancelamento em 48 horas, nota de crédito. Pelo Fiscal Hub, se ele cobrir o país (a confirmar) | ARCA: comprovante por pagamento, CAE, condição do receptor. Idem |
| Preço | Anuidade fixa, a confirmar | Tabela com vigência e ato de autorização |
| Textos | Contrato, régua e recibos em espanhol, com revisão local | Idem |
| Piloto | Um ciclo mensal em paralelo | Idem |

**Saída de cada uma:** modelo confirmado e registrado; a escola piloto fatura, cobra, concilia e emite o documento fiscal por um mês.

## 8. Marcos

O prefixo **MF** (marco do financeiro) segue o MC do Comunica 🔧. Ele substitui o "L-M" da versão 2, e não se confunde com os itens `L-nn` do registro de decisões.

| Marco | Evidência |
| --- | --- |
| MF0 · Revisão de entrada e decisões | Revisão do `arquiteto` e do `seguranca-lgpd` concluída; decisões de 2026-11-13 registradas; ADR multipaís e contrato do MF0 publicados |
| MF1 · Módulo invisível e cálculo confiável | CF-40, CF-41, CF-46 e CF-50 verdes com o módulo vazio; suíte de cálculo e de propriedade verde em três moedas |
| MF2 · Perfil financeiro | Modelo Brasil e modelo fictício passando; travas e vigência testadas |
| MF3 · Primeira cobrança em homologação | Boleto e PIX emitidos e baixados no ambiente de testes do provedor |
| MF4 · Ano letivo gerado | Parcelas da piloto conferidas com a planilha dela |
| MF5 · Mês em paralelo fechado | Totais batendo com o sistema atual da escola |
| MF6 · Corte no Brasil | A escola opera sem planilha paralela, só no Alcance com o módulo ligado |
| MF7 · Matrícula digital | Pré-matrícula aprovada vira contrato, e o responsável aceita pelo portal |
| MF8 · Primeiro país de língua espanhola | Piloto fecha um mês com documento fiscal local |

Como em todo o Alcance, cada marco tem um contrato escrito antes do código, em `docs/arquitetura/marcos/`, com o nome `mfN-*.md`.

## 9. Qualidade

| Camada | Estratégia |
| --- | --- |
| Cálculo | 100% de cobertura; CF-01 a CF-32 em três moedas; testes de propriedade (soma das parcelas igual à anuidade, em centavos) |
| Perfil | Toda opção e toda trava testada; modelo fictício como prova de que nada depende de ser Brasil |
| Máquina de estados | Toda transição válida e inválida; nenhuma apaga histórico |
| Serviço | 80% de cobertura, com PostgreSQL real, um esquema por teste (`internal/testebanco` do Alcance), com o papel de execução de cada lado |
| Separação | Roteador classificado; grafo de pacotes; privilégio do papel de banco, se adotado; varredura de telas e relatórios pedagógicos; suíte do Alcance verde com o módulo desligado |
| Integrações | Adaptador simulado e homologação do provedor, nunca produção |
| Idempotência | Webhook duplicado, retorno reprocessado e fato do núcleo lido duas vezes (CF-43) como testes permanentes |
| Conformidade | CF-50 a CF-56 automatizados e revistos por alguém de fora |
| Idioma | Compilação falha com chave ausente; lint contra texto solto; glossário revisto por nativo |
| Aceite | Paralelo de um ciclo mensal completo antes de qualquer corte, em cada país |

## 10. Riscos

| Risco | Prob. | Impacto | Resposta |
| --- | --- | --- | --- |
| **Vazamento entre pedagógico e financeiro no mesmo processo** (risco principal da ADR-0027) | Média | Grave: sanção velada ao aluno, quebra da lei | Os quatro mecanismos da seção 3 desde a fase 0; revisão do `especialista-financeiro` e do `seguranca-lgpd` em todo marco; recusa de qualquer "visão completa do aluno" |
| Defeito do financeiro derrubar o registro pedagógico (mesmo processo) | Média | A chamada para | Financeiro fora do caminho de resposta do núcleo (seção 6); rotinas com isolamento de falha; módulo desligado por padrão |
| CPF no banco que guarda notas de menores | Certa | Matéria de LGPD | L-09 e revisão do `seguranca-lgpd` antes do MF0; documento cifrado; acesso individual auditado |
| O financeiro disputar o desenvolvedor com a Fase 1 e o Comunica | Alta | Os três atrasam | Ordem fixada pela D-176: Fase 1 → Comunica → financeiro; só o credenciamento bancário corre em paralelo |
| Portal dependente do Comunica (L-08) | Média | Bloco 1F escorrega | Comunica vem antes (D-176); a ADR do portal na sessão da família sai na fase 0 |
| Duas linhas divergentes (`main` e `feat/m13-email`), com duas ADR-0027 | Alta | Contrato do MF0 escrito sobre a base errada | Reconciliar antes do MF0 (seção 5.2, pendência 5) |
| Escopo triplicar antes da primeira escola | Alta | Nada fica pronto | Base multipaís na fase 0; país só com piloto e especialistas locais; loja e multiunidade fora (D-176) |
| Integração bancária subestimada | Alta | Fase 1 escorrega | Credenciamento assim que houver provedor; provedor com API; CNAB depois |
| Fiscal Hub ainda desconhecido | Média | Fase 3 escorrega ou exige ajuste no Fiscal Hub | Ler o código antes de desenhar a Fase 3; ele entra atrás da porta `EmissorFiscal`; a API nacional da NFS-e fica como plano B |
| Regra de país assumida sem especialista | Alta | Regra errada vira código | Modelo "a confirmar" bloqueado em produção (CF-74) |
| Erro de cálculo em produção | Média | Cobrança indevida | Inteiros, cobertura total, mês em paralelo |
| Mudança tributária em curso no Brasil | Alta | Retrabalho no fiscal | Fiscal atrás de porta própria; classificação por item desde o modelo |
| Configuração flexível demais para testar | Média | Combinação não testada em produção | Opções em lista fechada; cada combinação suportada tem teste |
| Inflação argentina distorcer a receita prevista | Alta | Direção decide sobre número falso | Tela declara projeção com a tabela vigente |
| Espanhol de má qualidade | Média | Secretaria desconfia do produto | Glossário controlado, revisão por nativo, junto com o M11 do Alcance |
| Pressão por trava de inadimplente | Média | Conformidade em risco | Invariante 4; posição em contrato e material de venda |
| Sem escola piloto | Alta | Fase 1 sem validação; L-05 parada | Buscar a piloto (L-10) já durante o Comunica |
| Dependência de um desenvolvedor | Alta | Projeto para | ADRs, documentação como pilar, testes como especificação executável |
| Vazamento da lista de inadimplentes | Baixa | Dano grave à escola | Documento cifrado, acesso individual auditado, exportações no mínimo obrigatório da auditoria |

## 11. Documentação

A pasta segue as regras de [`docs/README.md`](../../README.md#regras-da-documentação).

```
docs/projeto-financeiro/
├── README.md               índice e estado de cada documento frente à ADR-0027
├── 01-especificacao/       especificação (realinhada em 2026-11-25) e adendo 01
├── 02-estudos/             análises que alimentam decisões (necessidades, Mercosul, paridade)
├── 03-planejamento/        este plano
├── 04-prompts/             prompt de início, superado na premissa; reescrever com o contrato do MF0
└── 05-identidade-visual/   marca do Lastro, só histórico, sem uso previsto
```

O que **não** fica aqui, porque o repositório já tem lugar:

- decisões, em `docs/produto/decisoes-pendentes.md` (itens `L-nn`);
- entrevistas, em `docs/produto/entrevistas/`;
- ADRs, em `docs/arquitetura/adr/`;
- contratos de marco, em `docs/arquitetura/marcos/` (`mfN-*.md`).

O modelo de dados, a API e a segurança do módulo entram nos documentos do Alcance (`modelo-de-dados.md`, `api.md`, `seguranca-e-lgpd.md`) à medida que os marcos forem contratados.

## 12. Próximos passos

Nenhum destes passos é código. O código só começa com pedido explícito do responsável, depois da Fase 1 e do Comunica.

1. Reconciliar as linhas `main` e `feat/m13-email`, inclusive as duas ADR-0027, antes de qualquer contrato do financeiro.
2. Fazer a revisão de entrada do `arquiteto` e do `seguranca-lgpd` sobre as pendências técnicas da seção 5.2 e a L-09.
3. Registrar as decisões de 2026-11-13 (Mercosul e perfil financeiro) em `decisoes-pendentes.md`.
4. Sondar escolas candidatas a piloto (L-10) e descobrir com que banco trabalham. Isso destrava a L-05 e o credenciamento.
5. Levar os pontos "validar" do estudo de necessidades a um advogado e a um contador brasileiros.
6. Aproveitar o questionário em espanhol do Alcance (M11) para incluir as perguntas financeiras dos itens `?` do adendo.
7. Ler o código do Fiscal Hub quando a Fase 3 for desenhada. Não antes.
8. Reescrever o prompt de início (`04-prompts/`) junto com o contrato do MF0.
