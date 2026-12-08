# Arquitetura — Alcance Comunica

> Derivado de: [especificação](../02-especificacao/especificacao-modulo-comunicacao.md) e [ADR-0026](../../arquitetura/adr/0026-alcance-comunica-modulo-do-alcance.md). Revisto em 2026-11-22, depois da decisão [C-02](../04-projeto/decisoes-pendentes.md#c-02--produto-separado-ou-parte-do-alcance): o Comunica é módulo do Alcance, não um produto separado. A versão anterior deste documento (produto acoplável, com fronteira por eventos) foi descartada.

## 1. Princípios

1. **É o Alcance.** Mesmo repositório, mesmo binário, mesmo banco, mesmas camadas (transporte → serviço → repositório → domínio), mesma [visão geral](../../arquitetura/visao-geral.md). O Comunica acrescenta pacotes e telas; não cria um segundo sistema.
2. **Nada é cadastrado duas vezes.** Aluno, turma, responsável, professor e vínculo docente já existem no Alcance e são usados como estão.
3. **A família entra por uma porta própria.** Conta, sessão e rotas da família são separadas das da equipe. Uma conta de família nunca alcança chamada, avaliação, nota ou administração.
4. **Autorização por vínculo em um único lugar.** O pacote `servico/autorizacao`, que hoje resolve professor × turma ([ADR-0004](../../arquitetura/adr/0004-autorizacao-por-vinculo.md)), passa a resolver também responsável × aluno. Toda leitura de dado de aluno pela família passa por ele.
5. **Gravar primeiro, notificar depois.** A mensagem é gravada na transação; a notificação sai de uma fila no banco. Falha de push nunca perde mensagem.
6. **Regra de escola é configuração.** Liberação, acompanhamento, janela de uso, prazos e limites vêm do catálogo de configuração (`RNC-17`); o serviço nunca traz esses valores no código. Garantias de segurança não são configuráveis.
7. **Desligado por padrão.** O módulo é ativado por escola. Com ele desligado, o Alcance se comporta exatamente como hoje e pode continuar só na rede da escola.

## 2. Visão de componentes

```mermaid
flowchart TD
    subgraph Familia["Celular da família"]
        APP["Alcance Comunica<br/>cliente web: cache, fila de envio, push"]
    end
    subgraph Escola["Computador ou tablet da escola"]
        WEB["Alcance (SPA atual)<br/>+ telas do Comunica no menu"]
    end
    subgraph Servidor["Binário do Alcance"]
        TF["Transporte /api/v1/familia<br/>sessão da família, CSRF, limites"]
        TE["Transporte /api/v1<br/>sessão da equipe (como hoje)"]
        S["Serviço<br/>autorizacao (+ responsável × aluno), comunica/*, auditoria"]
        R["Repositório (pgx)"]
        W["Trabalhadores<br/>fila de notificações, agendados"]
    end
    PG[(PostgreSQL do Alcance)]
    ARQ[(Anexos)]
    PUSH["Serviços de push"]
    SMTP["SMTP da escola"]

    APP -->|HTTPS| TF
    WEB -->|HTTPS| TE
    TF --> S
    TE --> S
    S --> R --> PG
    S --> ARQ
    W --> R
    W --> PUSH --> APP
    W --> SMTP
```

## 3. Decisões de desenho

A1 e A6 estão decididas pelo responsável (C-02, C-03). As demais são escolhas da equipe (🔧), aprovadas por ele em 2026-11-22 e ainda sujeitas à revisão do `arquiteto` e do `seguranca-lgpd` antes do contrato do MC0.

| # | Tema | Desenho | Por quê | Alternativa descartada |
| --- | --- | --- | --- | --- |
| A1 | Natureza | Módulo do Alcance: mesmo repositório, binário e banco | Decisão do responsável (C-02); sem integração a manter, sem cadastro duplicado | Produto separado no padrão do Lastro |
| A2 | Conta da família | O `responsavel` que o Alcance já cadastra ganha uma **conta de acesso** em tabela própria. Ele **não** vira uma linha de `usuario` | O enum `perfil_usuario` da equipe não muda; nenhuma verificação de permissão existente pode aceitar um pai por engano | Novo perfil `responsavel` em `usuario`: todo teste de autorização do Alcance teria de ser revisto |
| A3 | Sessão da família | Tabela e cookie próprios (`alcance_familia`), com duração própria ([C-08](../04-projeto/decisoes-pendentes.md#c-08--sessão-no-celular-da-família)) | A [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) usa cookie de sessão do navegador para proteger tablets compartilhados; o celular pessoal pede outra regra | Mesmo cookie com duração por perfil: mistura as duas políticas |
| A4 | Rotas | Família em `/api/v1/familia/…`, com middleware próprio. Equipe nas rotas atuais, mais `/api/v1/comunica/…` | Um teste automático percorre o roteador e garante que **toda** rota fora de `/familia` recusa a sessão da família | Rotas misturadas, diferenciadas só pelo serviço |
| A5 | Cliente da família | Segundo ponto de entrada no `/web` (`web/src/familia/`), compilado à parte, celular primeiro, com os mesmos tokens e componentes | O pacote que o pai baixa não contém as telas da escola; a equipe continua no SPA atual | Um SPA só para todos: mais código no celular e mais superfície exposta |
| A6 | Aplicativo no celular | Cliente web instalável; para Android, uma casca do tipo atividade web confiável, **um APK por escola**, gerado por script e baixado por link ([C-03](../04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo), [C-17](../04-projeto/decisoes-pendentes.md#c-17--distribuição-do-apk-e-iphone), [C-22](../04-projeto/decisoes-pendentes.md#c-22--um-apk-para-todas-as-escolas-ou-um-por-escola-)) | Nenhum código Android; push da web, sessão e CSP funcionam sem mudança | Aplicativo nativo; casca com navegador embutido (não entrega push da web) |
| A7 | Tempo real | Server-Sent Events (SSE) por sessão | Só o servidor empurra; passa por qualquer proxy; uma instância por escola dispensa barramento | WebSocket |
| A8 | Fila de notificações | Tabela `notificacao`, lida com `FOR UPDATE SKIP LOCKED` | Transacional com a mensagem; sem infraestrutura nova | Fila externa |
| A9 | Push | Web Push com chaves VAPID da instância | Padrão aberto; conteúdo sem dado sensível (`RNC-06`) | Serviço de push de terceiro |
| A10 | Anexos | O `anexo` e o `internal/armazenamento` do Alcance, com dois tipos de vínculo novos | Reuso do que o M4 já protege | Tabela e armazenamento à parte |
| A11 | Auditoria | O motor da [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md): as telas e ações do Comunica entram no catálogo, e as de `RNC-15` no mínimo obrigatório | Um só registro, uma só cadeia de integridade | Auditoria própria |
| A13 | Configuração das regras | Um catálogo tipado no domínio (chave, tipo, faixa, padrão) e a tabela `comunica_configuracao` com os valores alterados. Os pacotes puros (`janela`, `liberacao`, `destinatarios`) recebem a configuração já resolvida como parâmetro | Determinação do responsável (`RNC-17`); um teste procura valores padrão fora do catálogo (`CTC-49`) | Constantes no código; uma coluna por opção em `escola` |
| A12 | Chave do módulo | `ALCANCE_COMUNICA=ligado`; desligado, as rotas respondem 404 e o menu não aparece | Princípio 7 | Sempre ligado |

## 4. Onde o código entra

```
/internal/dominio                    + tipos e enumerações do Comunica
/internal/servico
    autorizacao/                     + alcance da família (responsável × aluno)
    comunica/
        destinatarios/               resolve o destino em aluno × responsável (puro)
        janela/                      janela de uso: enviar, visualizar, responder (puro: recebe o relógio)
        liberacao/                   fila e decisão da coordenação (RNC-16)
        regras/                      catálogo de opções, leitura com padrão e ajuste por turma (RNC-17)
        comunicado/ conversa/ notificacao/ convite/ contafamilia/
/internal/repositorio                + consultas do Comunica
/internal/transporte/api
    familia/                         rotas /api/v1/familia, middleware da sessão da família
    comunica/                        rotas da equipe, SSE
/internal/push                       Web Push
/migracoes                           numeração seguinte à do Alcance
/web/src/paginas/comunica/           telas da equipe (novo comunicado, painel, conversas, administração)
/web/src/familia/                    cliente da família (entrada própria, service worker, fila de envio)
/web/src/dicionarios                 chaves novas em pt-BR e es
/ferramentas/telas                   + catálogo das telas do Comunica (360 px)
/ferramentas/apk                     gera e assina o APK de uma escola (C-22)
```

Os pacotes `destinatarios`, `janela` e `liberacao` e a parte nova de `autorizacao` são **puros** e têm 100% de cobertura: neles rodam os casos `CTC-01` a `CTC-14`.

## 5. O que o Comunica usa do Alcance

| Do Alcance | Uso no Comunica | Observação |
| --- | --- | --- |
| `aluno`, `turma`, `ano_letivo` | Destino de comunicado, contexto de conversa | Somente leitura |
| `responsavel`, `aluno_responsavel` (D-07, H-112) | Destinatários; base da conta da família | Hoje o vínculo não tem data de fim; o MC1 define como registrar o desligamento (`RNC-12`) |
| `usuario`, `turma_disciplina.professor_id`, `turma.regente_id` | Quem publica e com quem a família conversa | Sem mudança |
| `autorizacao`, `auditoria`, `correio`, `armazenamento`, dicionários, tokens | Reuso direto | — |
| Cálculo de nota, boletim, frequência | **Não usado na Fase 1.** Na Fase 3 (janela pedagógica), a família vê só o que a coordenação publicar, sempre pelo cálculo único (regra inegociável 2) | Nenhuma fórmula nova |

**O que não cruza:** nenhum dado financeiro (regra 13), nenhuma observação interna de aluno, nenhuma justificativa de ajuste de nota fora do boletim publicado.

## 6. Aplicativo da família

| Aspecto | Desenho |
| --- | --- |
| Instalação | Um só aplicativo web ([C-03](../04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo), decidida). O nome exibido é "Alcance Comunica", com o nome da escola na tela inicial do aplicativo |
| Android | APK gerado do cliente web, **baixado por link** de uma pasta em servidor próprio, sem loja, como o APK do SyncroFin ([C-17](../04-projeto/decisoes-pendentes.md#c-17--distribuição-do-apk-e-iphone)). Assinado sempre com a mesma chave; página de download em HTTPS com versão e código de verificação; o aplicativo avisa quando há versão nova. Um APK por escola, preso ao endereço dela e gerado por `ferramentas/apk`; a instância publica `/.well-known/assetlinks.json` ([C-22](../04-projeto/decisoes-pendentes.md#c-22--um-apk-para-todas-as-escolas-ou-um-por-escola-)); a validar em protótipo no MC8 |
| iPhone | Sem APK. Instala-se pela tela inicial do Safari; o push exige esse passo (iOS 16.4 ou superior). Quem não instala recebe e-mail (`RFC-NOT-06`) |
| Sem rede | O service worker guarda a casca e as últimas leituras. Dado de aluno em cache é apagado ao sair e nunca inclui anexos |
| Fila de envio | Mensagens e respostas ficam no aparelho com a chave de idempotência e saem quando a rede volta (`RNC-11`) |
| CSP | Sem script nem estilo inline, como no Alcance |

## 7. Notificações

```mermaid
sequenceDiagram
    participant SV as Serviço
    participant DB as PostgreSQL
    participant W as Trabalhador
    participant P as Push
    participant M as SMTP

    Note over SV,DB: mensagem de professor: grava como aguardando liberação e notifica só a coordenação
    SV->>DB: (ao liberar, ou mensagem de responsável) BEGIN; grava; notificacao(pendente) por destinatário; auditoria; COMMIT
    SV-->>SV: publica no SSE das sessões conectadas
    W->>DB: lê pendentes (SKIP LOCKED), respeita horário e preferências
    W->>P: push "Nova mensagem de <escola>"
    P-->>W: 201 ou 410 (assinatura expirada)
    W->>DB: marca enviada, ou agenda nova tentativa, ou remove a assinatura
    W->>M: e-mail, se a regra de reforço pedir (RFC-NOT-06)
```

- **Janela de uso:** a notificação nasce com `nao_antes_de` igual à abertura da próxima janela de visualização de quem a recebe (`RNC-05`). A coordenação é notificada sem espera.
- **Liberação:** a família só entra na fila de notificações quando a coordenação libera (`RNC-16`).
- **Agrupamento:** várias mensagens da mesma conversa em 2 minutos geram um push só.
- **Tentativas:** recuo exponencial, até 24 h; depois, falha visível à administração (`RFC-NOT-08`).
- O professor também pode receber push no próprio celular, abrindo o Alcance; isso é opcional e respeita a janela.

## 8. Implantação

Os contêineres do Alcance não mudam. Com o Comunica **ligado**, a instância passa a exigir:

| Exigência | Motivo |
| --- | --- |
| Endereço HTTPS público | O celular da família precisa alcançar a escola; o push exige HTTPS |
| Saída para os serviços de push | Entrega das notificações |
| SMTP com STARTTLS | Convites e reforço por e-mail (já usado na recuperação de senha) |
| Chaves VAPID em `ALCANCE_COMUNICA_*` | Nunca no repositório |
| Pasta de download com o APK da escola e `/.well-known/assetlinks.json` | Instalação por link e abertura em tela cheia (C-17, C-22) |
| Proxy expondo à internet **só** o cliente da família, `/api/v1/familia` e os arquivos estáticos dele (recomendado) | As telas e as rotas da equipe podem continuar restritas à rede da escola ou a uma VPN |

A última linha preserva, para quem quiser, a escolha de manter o registro pedagógico fora da internet (D-13).

## 9. Observabilidade

Log estruturado sem nome de aluno, sem texto e sem e-mail (`RNFC-12`). Métricas novas em `/metricas`: mensagens por minuto, tamanho da fila de notificações, taxa de entrega de push, conexões SSE, latência de publicação (`RNFC-03`).

## 10. Lastro

Nada muda na fronteira ([ADR-0007](../../arquitetura/adr/0007-lastro-produto-separado.md)). Na Fase 3, o Lastro poderá pedir ao Alcance o envio de um aviso na categoria "Financeiro", visível só ao responsável financeiro; o Comunica não conhece valores nem aplica bloqueio (`RNC-09`). Isso exigirá ADR própria.
