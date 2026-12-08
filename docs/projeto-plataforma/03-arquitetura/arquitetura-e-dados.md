# Arquitetura e dados — funcionalidades complementares

> Derivado de: [especificação](../02-especificacao/especificacao-funcionalidades-complementares.md); ADR-0001, 0004, 0007, 0008, 0017, 0018, 0024, 0025 e 0026; migrações `000001` a `000025` do `main` (commit `10a4dfc`).

## 1. Onde cada bloco mora

Nada muda na forma do sistema: **um monólito Go + PostgreSQL + React por escola** (ADR-0001, ADR-0008). Os blocos novos são pacotes do mesmo programa, seguindo transporte → serviço → repositório → domínio.

| Bloco | Serviço (`internal/servico/…`) | Rotas da equipe | Rotas da família | Módulo |
| --- | --- | --- | --- | --- |
| OCO | `ocorrencia` | `/api/v1/ocorrencias`, `/api/v1/alunos/{id}/ocorrencias` | — | núcleo |
| EST | `estudante` | `/api/v1/estudantes` | `/api/v1/familia/estudantes/{id}` (só leitura dos próprios) | núcleo |
| CAD | `estudante` (aprovação) | `/api/v1/atualizacoes-cadastrais` | `/api/v1/familia/atualizacoes-cadastrais` | comunica |
| CAP | `captacao` | `/api/v1/interessados`, `/api/v1/vagas` | — (formulário público em `/api/v1/publico/interesse`) | núcleo |
| MAT | `matricula` | `/api/v1/campanhas-rematricula`, `/api/v1/pre-matriculas` | `/api/v1/familia/rematricula` | núcleo + comunica |
| SAU | `saude` | `/api/v1/estudantes/{id}/saude` | `/api/v1/familia/estudantes/{id}/saude` | núcleo + comunica |
| INF | `rotina` | `/api/v1/turmas/{id}/rotina/{data}` | `/api/v1/familia/rotina` | núcleo + comunica |
| REC, MID, CAR | `comunica/…` | `/api/v1/comunica/…` | `/api/v1/familia/…` | comunica |
| ATD | `comunica/atendimento` | `/api/v1/comunica/atendimentos` | `/api/v1/familia/atendimentos` | comunica |
| CHG | `comunica/saida` | `/api/v1/portaria` | `/api/v1/familia/chegada` | comunica |
| INT | `interno` | `/api/v1/interno` | **nunca** | núcleo |
| HIS | `documento` | `/api/v1/documentos` | `/api/v1/familia/documentos` | núcleo |
| IMP | `importacao`, `apiexterna` | `/api/v1/importacoes`, `/api/v1/chaves-api` | — (API em `/api/externa/v1`, chave própria) | núcleo |
| LMT | `comunica/materiais` | `/api/v1/comunica/listas-materiais` | `/api/v1/familia/listas-materiais` | comunica |

Três superfícies públicas novas, todas com limite de uso e sem sessão:

| Superfície | Por que existe | Proteção |
| --- | --- | --- |
| `/api/v1/publico/interesse` | Formulário de captação (CAP) | Limite por IP, desafio anti-robô sem terceiros (prova de trabalho ou pergunta), consentimento obrigatório, nada devolvido além de "recebido" |
| `/api/v1/publico/verificar/{codigo}` | Verificação de documento (HIS) | Código longo e aleatório; resposta mínima (PU-05) |
| `/api/externa/v1` | API de leitura (IMP) | Chave por sistema, escopo, limite, auditoria; desligada por padrão |

O teste do roteador que já classifica cada rota (equipe, família) ganha as classes **pública** e **externa**: rota sem classe faz o teste falhar.

## 2. A peça central: o estudante

Hoje `aluno` é **o aluno numa turma** (`aluno.turma_id NOT NULL`), sem documento nem endereço, e não há nada que ligue o A01 de 2026 ao de 2027. Histórico escolar, matrícula, saúde e cadastro pela família precisam de uma **pessoa estável**.

```mermaid
erDiagram
    estudante ||--o{ aluno : "um por ano e turma"
    estudante ||--o{ estudante_documento : tem
    estudante ||--o| ficha_saude : tem
    estudante ||--o{ estudante_responsavel : "papéis"
    responsavel ||--o{ estudante_responsavel : ""
    turma ||--o{ aluno : ""
    aluno ||--o{ ocorrencia_aluno : ""
    ocorrencia ||--o{ ocorrencia_aluno : ""
```

Decisões de desenho (🔧, a registrar em ADR no contrato do M15):

1. **`estudante` é tabela nova; `aluno` ganha `estudante_id`** (anulável na migração, obrigatório depois da conferência). Nenhuma consulta do cálculo muda: elas continuam por `aluno`.
2. `aluno_responsavel` continua valendo para o pedagógico do ano; `estudante_responsavel` guarda os **papéis** (legal, financeiro, pedagógico, autorizado a buscar). A migração cria os papéis a partir do responsável principal de hoje (D-07). O Lastro passa a ler o responsável financeiro por aqui (contrato de leitura da ADR-0007, versão 2).
3. O documento de identificação fica em `estudante_documento (tipo, numero, pais, validado)`, com os tipos vindos de configuração por país.

## 3. Tabelas novas (proposta)

| Tabela | Bloco | Colunas principais | Observações |
| --- | --- | --- | --- |
| `estudante` | EST | `id`, `nome_civil`, `nome_social`, `data_nascimento`, `naturalidade`, `nacionalidade`, `endereco jsonb`, `foto_anexo_id`, `necessidades text`, `ativo` | Desativação lógica |
| `estudante_documento` | EST | `estudante_id`, `tipo`, `numero`, `pais`, `anexo_id`, `validado_em` | `UNIQUE (tipo, pais, numero)` entre ativos |
| `estudante_responsavel` | EST | `estudante_id`, `responsavel_id`, `papel` (`legal`, `financeiro`, `pedagogico`, `buscar`), `inicio`, `fim` | Vigência em vez de remoção |
| `ligacao_pendente` | EST | `aluno_id`, `estudante_candidato_id`, `motivo` | Conferência da secretaria (RFP-EST-02) |
| `atualizacao_cadastral` | CAD | `id`, `estudante_id`, `proposto_por` (conta da família), `campos jsonb` (antes e depois), `situacao`, `decidido_por`, `motivo` | Só inserção e decisão |
| `ocorrencia` | OCO | `id`, `data_hora`, `categoria_id`, `gravidade_id`, `descricao`, `providencia`, `registrado_por`, `origem_aula_id`, `anulada_em`, `anulada_motivo` | Sem `UPDATE` de texto |
| `ocorrencia_aluno` | OCO | `ocorrencia_id`, `aluno_id` | Vários alunos por ocorrência |
| `ocorrencia_complemento` | OCO | `ocorrencia_id`, `texto`, `registrado_por`, `em` | Acréscimo datado |
| `ocorrencia_categoria`, `ocorrencia_gravidade` | OCO | `nome` (chave de dicionário ou texto da escola), `letra`, `icone`, `ordem`, `ativo` | Configuração |
| `interessado` | CAP | contato, criança, série pretendida, `etapa`, `origem`, `consentimento_em`, `eliminar_em` | Retenção automática |
| `vaga` | CAP | `ano_letivo_id`, `nivel`, `ano_serie`, `turno`, `quantidade` | Configuração |
| `pre_matricula` | MAT | `estudante_id`, `ano_letivo_id`, `situacao`, `checklist jsonb` | Documentos por série e país |
| `campanha_rematricula`, `intencao_rematricula` | MAT | campanha: ano, prazo; intenção: `estudante_id`, `resposta`, `respondido_por`, `em`, versão do texto, hash | Aceite registrado (RNP-07) |
| `ficha_saude` + `saude_item` | SAU | itens tipados (`alergia`, `restricao`, `medicamento`, `contato_emergencia`, `observacao`), `gravidade`, `conferido_por` | Acesso auditado; criptografia de coluna **opcional** (🔧, avaliar no contrato) |
| `atestado` | SAU | `estudante_id`, `anexo_id`, `de`, `ate`, `situacao` | Sugere `FJ`, não grava chamada |
| `rotina_item_config` | INF | `turma_id` ou padrão da escola, `item`, `tipo_resposta`, `opcoes jsonb`, `ordem` | Configuração |
| `rotina_registro` | INF | `aluno_id`, `data`, `item`, `valor`, `observacao`, `liberado_em` | `UNIQUE (aluno_id, data, item)`; `PUT` idempotente como a chamada |
| `comunicado_recorrencia` | REC | regra (`semanal`, `quinzenal`, `mensal`), `ate`, comunicado-modelo | Gera comunicados próprios |
| `cardapio`, `cardapio_refeicao` | CAR | semana, turno, refeições e itens, alergênicos em texto | — |
| `horario_atendimento`, `atendimento` | ATD | dono, início, duração, modalidade, `link`; reserva: `aluno_id`, responsável, assunto, situação, `registro` (só equipe) | `UNIQUE (horario_id)` entre reservas ativas |
| `aviso_chegada`, `entrega_aluno` | CHG | aviso: responsável, aluno, `em`; entrega: `entregue_a`, `conferido_por`, `em`, `recusa_motivo` | Só inserção |
| `aviso_interno`, `aviso_interno_leitura`, `conversa_interna`, `mensagem_interna` | INT | — | Isoladas da família |
| `documento_emitido` | HIS | `tipo`, `numero`, `ano`, `estudante_id`, `versao`, `substitui_id`, `codigo_verificacao`, `hash`, `anexo_pdf_id`, `emitido_por` | Imutável |
| `estudo_anterior` | HIS | `estudante_id`, `ano`, `serie`, `escola`, `resultado`, `notas jsonb`, `fonte` | Digitado pela secretaria |
| `modelo_documento` | HIS | `tipo`, `pais`, `idioma`, `corpo` (modelo com campos) | Configuração por país |
| `importacao`, `importacao_linha` | IMP | arquivo, chave, prévia, situação | Gravação em uma transação |
| `chave_api` | IMP | `nome`, `hash_da_chave`, `escopos`, `criada_por`, `revogada_em`, `ultimo_uso` | Guardar só o hash |
| `lista_materiais`, `lista_item`, `lista_marcacao` | LMT | — | — |

Convenções de sempre: nomes em português, `uuid`, desativação lógica, sem `DELETE` em tabela com histórico, auditoria pelo motor da ADR-0018, papéis de banco da ADR-0024 (o papel de execução não apaga auditoria nem documento emitido).

## 4. Eventos

O Alcance já prevê eventos para o Lastro (ADR-0007). Acrescentam-se, para a oferta única:

| Evento | Quando | Quem assina |
| --- | --- | --- |
| `prematricula.aprovada` | A secretaria aprova a pré-matrícula | Lastro, que prepara o contrato (LP-01) |
| `rematricula.intencao_registrada` | A família confirma a intenção | Lastro (LP-04) |
| `estudante.responsavel_financeiro_alterado` | Muda o papel financeiro | Lastro |
| `matricula.efetivada` (já previsto) | Efetivação | Lastro |

Nenhum evento leva dado de saúde, ocorrência ou conversa.

## 5. LGPD por bloco

| Bloco | Dado | Base legal provável (a validar) | Medidas |
| --- | --- | --- | --- |
| OCO | Comportamento de menor | Execução da atividade educacional; interesse do aluno | Vínculo, leitura auditada, retenção configurável, exportação marcada |
| EST | Identificação, endereço, documentos | Obrigação legal (registro escolar) e contrato | Documento só por rota autenticada; mascarar número na listagem |
| CAD | Mudanças propostas pela família | Contrato | Aprovação humana; histórico |
| CAP | Contato de quem ainda não é cliente | **Consentimento** | Eliminação automática; finalidade única |
| SAU | **Dado sensível de saúde de menor** | Tutela da saúde e proteção da vida (LGPD, art. 11, II, "e" e "f"), consentimento do responsável legal para o restante | Acesso mínimo, leitura auditada, fora de notificação e API, retenção, parecer do `seguranca-lgpd` antes do contrato |
| INF | Rotina de bebês (alimentação, sono, evacuação) | Execução da atividade educacional | Mesmas medidas de saúde para observações livres |
| CHG | Quem busca, quando | Proteção do aluno | Foto do autorizado só para a portaria |
| HIS | Vida escolar | Obrigação legal | Documento imutável; verificação pública mínima |
| IMP | Cadastros em lote; acesso de máquina | Contrato | Prévia, auditoria, chave revogável, sem dado sensível |

## 6. Configuração

Cada bloco acrescenta suas opções ao **catálogo de configuração** proposto no MC0 do Comunica (`RNC-17`), com padrão, ajuda em linguagem simples e "restaurar padrão". O que é **garantia** e não configuração: vínculo e 404, isolamento da família e da área interna, imutabilidade do oficial, saúde fora de notificação, auditoria do mínimo obrigatório, separação financeira.

## 7. Decisões estruturais a registrar

| Assunto | Quando | ADR (número a confirmar no `main`) |
| --- | --- | --- |
| Estudante como pessoa estável, ligado ao aluno do ano | Contrato do M15 | ADR-0027 (proposta) |
| Perfis novos: secretaria e portaria | Contrato do M15 | Na mesma ADR ou numa própria |
| Superfícies públicas e API externa | Contrato do M16 (pública) e do M22 (externa) | ADR própria |
| Dados de saúde: modelo de acesso e cifragem | Contrato do M18 | ADR própria |
| Documentos oficiais imutáveis e verificação | Contrato do M21 | ADR própria |
