# Lacunas entre a landing page e o sistema

> Levantamento de 2026-11-13, a pedido do responsável: a [landing page](../../landing-page/index.html) ([D-38](decisoes-pendentes.md#d-38--landing-page-do-alcance-)) promete funcionalidades que o sistema ainda não entrega. Este documento lista cada lacuna, com evidência no código, e propõe um plano para fechá-las.

## Método

Cada promessa da landing (hero, cartões "O que o sistema faz", legendas das 20 telas, blocos "Decisões que não são negociáveis" e "LGPD") foi conferida contra as rotas do frontend (`web/src/App.tsx`), as rotas da API (`internal/transporte/api/`), as migrações e a [rastreabilidade](../rastreabilidade.md).

**As 20 capturas da galeria são telas reais.** Todas têm rota no sistema e foram geradas pela ferramenta de telas com o banco de demonstração. As lacunas estão no **texto** da landing, que anuncia recursos que a tela não oferece.

## Lacunas encontradas

| # | Promessa na landing | Situação real | Requisito | Gravidade |
| --- | --- | --- | --- | --- |
| L1 | "Prova, objetivo ou os dois": "A escola que avalia por nota de prova usa instrumentos [...] combina as modalidades" e "A nota vem da contagem de objetivos **ou dos instrumentos**" (hero: "Avaliação: objetivos ou provas") | **Não existe.** `turma_disciplina.modalidade` tem `CHECK (modalidade = 'objetivos')` ([000002](../../migracoes/000002_estrutura_escolar.up.sql)). Não há tabela `instrumento` nem `nota_lancada`, nem tela ou cálculo RN-11/RN-12 | RF-NOT-*, RN-11, RN-12, RN-13 (recuperação) · [ADR-0006](../arquitetura/adr/0006-modalidade-por-turma-disciplina.md) | **Alta**: é a maior promessa sem lastro e contraria a [D-03](decisoes-pendentes.md#d-03--modalidade-por-notas-e-mista-) (Fase 2) |
| L2 | "Objetivos e avaliação: cadastro individual **ou em lote**" | A API aceita lote (`POST /turmas/{id}/objetivos`, testado com 10), mas o atalho "Colar vários" **saiu da tela** com a D-37. Hoje só se cadastra um objetivo por vez | RF-OBJ-06 · H-302 · [D-37](decisoes-pendentes.md#d-37--todo-objetivo-nasce-de-um-conteúdo-) (a) | Média |
| L3 | "**reordenação** e desativação" | A desativação existe. A reordenação não tem interface: a lista só **exibe** o número da ordem ([ListaObjetivos.tsx:203](../../web/src/paginas/objetivos/ListaObjetivos.tsx#L203)). A API aceita `ordem` no `PATCH /objetivos/{id}` | RF-OBJ-03 · H-303 | Média |
| L4 | "com auditoria de toda alteração e **cópia de segurança**" | Não há cópia de segurança: nenhuma rota, script ou contêiner de `pg_dump`. A especificação prevê disparo e download pelo admin e cópia diária com retenção de 30 dias | RF-ADM-06 (Importante) · seção "Cópia de segurança" da especificação | Média: risco real para a escola, não só para a landing |
| L5 | "Carga da planilha atual: um extrator [...] carrega turma, alunos, chamada e avaliações, **conferindo as notas já apuradas uma a uma**" | O extrator existe como CLI (H-601). A carga em homologação, a conferência das 144 notas e o bimestre em paralelo (H-602/603/604) **não foram feitos** | H-602, H-603, H-604 · CT-40..44 | Média: já está no roadmap (M6) |
| L6 | "trilha de quem mudou o quê", "Toda alteração fica registrada" | A auditoria **é gravada**, mas ninguém consegue consultá-la: não existe `GET /auditoria` nem tela | `GET /auditoria` (API da especificação) | Baixa: a promessa da landing é atendida, só falta a consulta |

### Defeitos vistos nas próprias capturas

| # | Tela | Defeito | Onde |
| --- | --- | --- | --- |
| B1 | Alertas do painel | Frequência com ponto decimal ("79.8%"), o que fere a RNF-14 (pt-BR) | [analise.go:89](../../internal/servico/analise/analise.go#L89) |
| B2 | Alertas do painel | O alerta de frequência não diz **qual** aluno ("Aluno com frequência acumulada de…") | [analise.go:89](../../internal/servico/analise/analise.go#L89) |
| B3 | Alertas do painel | A descrição do objetivo é cortada antes da taxa de êxito, justamente o número que importa | `PainelAlertas.tsx` + [analise.go:75](../../internal/servico/analise/analise.go#L75) |

### Itens de menu que parecem não existir

Apontado pelo responsável em 2026-11-13: na captura da landing, o menu tem **Grade horária**, **Contraturno** e **Administração**, que não apareciam no sistema em uso. Os três existem, mas o menu ([Cabecalho.tsx:128-149](../../web/src/componentes/layout/Cabecalho.tsx#L128-L149)) só os mostra em certas condições, e as capturas foram tiradas logado como administrador, com o 7ºA selecionado:

| Item | Aparece quando | Por quê |
| --- | --- | --- |
| Grade horária | A turma selecionada é **por disciplina** (no demo, só o 7ºA; 4ºB e 5ºA têm regente) | Na turma com regente a chamada é diária e não existe grade horária ([ADR-0014](../arquitetura/adr/0014-organizacao-da-turma.md)) |
| Contraturno | Perfil administração, coordenação ou instrutor | O professor regular não acessa o contraturno (M3b) |
| Administração | Perfil administração (escreve) ou coordenação (só lê) | Contrato M1, seção 1 |

Não é defeito de permissão, e sim de **descoberta**: quem entra como professora do 4ºB, como a Helena, nunca vê esses itens, e a landing não avisa que eles dependem do perfil e do tipo de turma. Propostas na etapa 6 do plano.

### Promessas conferidas e atendidas

Chamada com "todos presentes" e justificativa; dia não letivo explicado; conteúdo com busca sem acento (RF-CON-02); anexos ligados ao objetivo e à turma (`tipo_vinculo`); boletim em tela e em HTML imprimível com marca de confidencialidade e auditoria da exportação; especialista sem contatos dos responsáveis (`VeContatos`); grade horária versionada (`vigente_desde`); quadro de médias com "—"; contraturno com atividades, matrículas e presença; painel de performance.

## Plano

As etapas estão em ordem de valor sobre esforço. As etapas 1 a 4 cabem na Fase 1 sem mudar nenhuma decisão. A etapa 5 depende do responsável ([D-39](decisoes-pendentes.md#d-39--modalidade-por-notas-antes-de-2027-)).

### Etapa 1 · Correções nos alertas (B1–B3) 🔧

- **Backend:** `analise.go` passa a formatar a frequência com vírgula, usando o mesmo formatador do boletim, e a incluir o nome do aluno. O alerta ganha campos estruturados (`alunoNome`, `objetivoDescricao`, `valor`) para a tela não depender de um texto pronto.
- **Frontend:** `PainelAlertas.tsx` mostra o valor em destaque e a descrição em duas linhas, sem cortar o número.
- **Testes:** CT-47/CT-48 conferem o texto em pt-BR e o nome do aluno.
- **Agentes:** `dev-backend-go`, `engenheiro-interfaces`. Capturas em `docs/telas/m5/`.

### Etapa 2 · Objetivos em lote e reordenação (L2, L3)

- **Colar vários (RF-OBJ-06, H-302):** no cadastro aberto por "Incluir objetivo" na linha do conteúdo, um alternador "um objetivo / vários objetivos" troca o campo por uma área de texto com um objetivo por linha. A gravação usa o `POST` em lote que já existe e vincula todos ao mesmo conteúdo, de forma atômica (CT-35). Isso fecha o item (a) da D-37 conforme a proposta registrada lá.
- **Reordenar (RF-OBJ-03, H-303):** botões "subir" e "descer" com alvo de 44 px, acessíveis por teclado, e um campo de ordem no editor. Arrastar fica opcional. Para não deixar buracos nem repetições, criar `PUT /turmas/{id}/objetivos/ordem`, que recebe a lista de UUIDs da disciplina e do bimestre e regrava a ordem numa transação, com auditoria. Bimestre fechado responde 422.
- **Contrato:** atualizar [m3-objetivos-e-avaliacao.md](../arquitetura/marcos/m3-objetivos-e-avaliacao.md) antes do código.
- **Agentes:** `dev-backend-go` (rota de ordem), `dev-frontend-react`, `qa-testes`. Capturas em `docs/telas/m3/`.

### Etapa 3 · Cópia de segurança (L4, RF-ADM-06)

- **Cópia agendada:** um contêiner `backup` no compose de produção roda `pg_dump -Fc` diariamente e copia o volume de anexos, com retenção de 30 dias, conforme a seção "Cópia de segurança" da especificação.
- **Cópia sob demanda:** na aba Escola do admin, o botão "Gerar cópia agora" chama `POST /admin/copias` (assíncrono), e a lista `GET /admin/copias` mostra as cópias com download autenticado. Só o perfil admin tem acesso; demais perfis recebem 404. Cada download fica na auditoria, e o arquivo leva a marca de confidencialidade no nome e no manifesto (regra 12).
- **Restauração:** documentar o roteiro em `docs/engenharia/` e testar a volta de uma cópia num banco limpo.
- **Antes:** ADR sobre onde a cópia fica (volume local ou S3), alinhada à interface de `internal/armazenamento`.
- **Agentes:** `arquiteto` (ADR), `dev-backend-go`, `seguranca-lgpd` (revisão).

### Etapa 4 · Homologação da carga da planilha (L5, M6)

Já prevista no [contrato do M6](../arquitetura/marcos/m6-migracao-aceite.md): H-602 (relatório de inconsistências revisado pela professora), H-603 (carga em homologação e conferência das 144 notas e das faltas, CT-40..44) e H-604 (um bimestre em paralelo). Nenhuma mudança de escopo, só execução. **Agente:** `migracao-planilha`.

### Etapa 5 · Modalidade por notas e mista (L1): **aprovada, vira o M9**

> **Atualização de 2026-11-13:** a D-39 foi decidida (entra na Fase 1), e o desenho final está na [ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md). A prova entra no mesmo cálculo em duas etapas do perfil regional, como **M9**, depois do M7 (períodos) e do M8 (perfil). O escopo abaixo continua valendo como lista do que entra.

Escopo:

- **ADR nova**, que substitui o item 4 da ADR-0006 e reverte a D-03.
- **Migração:** libera `notas` e `mista` no `CHECK`, adiciona `peso_objetivos`/`peso_notas` e cria as tabelas `instrumento` (tipo, peso 0,1–10,0, data, valor máximo, bimestre) e `nota_lancada` (valor ou ausência, distinta de zero), com auditoria.
- **Cálculo:** RN-11 (média ponderada normalizada por valor máximo), RN-12 (mista com pesos) e RN-13 (recuperação substitutiva ou paralela, por escola), no pacote `calculo`, com 100% de cobertura e casos CT novos. O quadro, o boletim e o fechamento consomem o mesmo cálculo (regra 2).
- **Telas:** cadastro de instrumentos do bimestre, grade instrumento × aluno com lançamento de nota, ausência marcada como tal e contagem de instrumentos que faltam. A configuração da modalidade fica por turma × disciplina, na aba Turmas.
- **Análise:** G3 e alertas só para `objetivos` e `mista` (ADR-0006).
- **Tamanho:** um marco inteiro (M7), comparável ao M3. O contrato `m7-notas-e-instrumentos.md` vem antes do código.

**Alternativa sem código:** ajustar a landing para dizer "Avaliação por objetivos. Por prova: em seguida" e manter a D-03.

### Etapa 6 · Menu condicional explicado (itens que "somem")

- **Landing:** as legendas passam a dizer para quem cada tela existe. Grade horária: "nas turmas por disciplina (6º ao 9º ano)". Contraturno e Parâmetros: "para a coordenação e a direção". As capturas de grade horária, contraturno e parâmetros ganham um selo com o perfil.
- **Sistema:** mantém os itens escondidos, porque mostrar um link que leva a uma página proibida piora a tela. A ajuda contextual (`?`) do painel ganha uma explicação: "Algumas telas aparecem só para certos perfis ou tipos de turma". Grade horária: "aparece quando você escolhe uma turma por disciplina".
- **Ferramenta de telas:** cada captura informa no `README.md` gerado com qual perfil e qual turma foi tirada.

## Ordem sugerida e marcos

| Ordem | Etapa | Marco | Depende de |
| --- | --- | --- | --- |
| 1 | Correções nos alertas | ajuste M5 | — |
| 2 | Objetivos em lote e reordenação | ajuste M3 | — |
| 3 | Cópia de segurança | ajuste M1/M6 (admin e implantação) | ADR de armazenamento da cópia |
| 4 | Homologação da carga | M6 | planilha real e disponibilidade da professora |
| 5 | Notas e instrumentos | M9 (ADR-0017) | M7, M8 |
| 6 | Menu condicional explicado | landing + ajuda contextual | — |

Enquanto a etapa 5 não for decidida, a landing deve evitar prometer avaliação por prova como recurso pronto.

## Correções na documentação feitas junto com este levantamento

- [rastreabilidade.md](../rastreabilidade.md): RF-OBJ-03 e RF-OBJ-06 voltam para 🟨, porque a API está pronta e a interface não.
- [decisoes-pendentes.md](decisoes-pendentes.md): nova pergunta D-39.
