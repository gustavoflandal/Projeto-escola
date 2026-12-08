# Arquitetura — Módulo de Ponto

> Derivado de: [visão geral do Alcance](../../arquitetura/visao-geral.md), [ADR-0001](../../arquitetura/adr/0001-monolito-go-react-postgres.md), [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md), [arquitetura do RH](../../projeto-rh/03-arquitetura/arquitetura.md), [fronteira com o RH](sincronismo-com-o-rh.md) e [ADR-0029 proposta](adr-0029-ponto-modulo-do-alcance.md).

## 1. Onde o módulo mora

Mesmo repositório, binário, banco e implantação. No código, o pacote é `ponto`.

```
/internal/dominio/ponto              entidades e enumerações (sem infraestrutura)
/internal/servico/ponto              regras RNT-01..RNT-21
/internal/servico/ponto/marcacao     criação, NSR, cadeia de integridade, idempotência
/internal/servico/ponto/previsto     escala + grade + calendário + ausências → jornada prevista
/internal/servico/ponto/tratamento   turnos, tolerância, intervalo, extra, noturno, banco de horas
/internal/servico/ponto/espelho      espelho, PDF, visualização, contestação
/internal/servico/ponto/fiscal       verificação de integridade, exportações, AFD/AEJ (nível 2)
/internal/repositorio/ponto          acesso ao PostgreSQL
/internal/transporte/api/ponto       rotas do módulo, do coletor e do autoatendimento
/migracoes                           SQL versionado, aditivo (0000NN_ponto_*)
/web/src/paginas/ponto               telas da equipe
/web/src/coletor                     cliente do coletor (entrada própria, fila offline, totem)
/ferramentas/apk-ponto               gera e assina o APK de uma escola
```

Dependências no sentido do Alcance: transporte → serviço → repositório → domínio.

## 2. Fronteiras de dependência

| Regra | Verificação |
| --- | --- |
| Nenhum pacote pedagógico importa `ponto` | Teste de arquitetura (`CTT-27`) |
| `ponto` depende de `pessoal` (RH); **`pessoal` não depende de `ponto`** — lê pela interface declarada em `ponto` | Teste de arquitetura e a [interface da fronteira](sincronismo-com-o-rh.md#4-interface-entre-os-dois-módulos) |
| `ponto` lê a grade, a aula, a chamada e o calendário pelos serviços do núcleo, nunca por SQL direto | Revisão de PR |
| `ponto` não escreve em nenhuma tabela pedagógica nem do RH | Teste e revisão |
| `ponto` não fala com folha, banco nem sistema externo de RH | Nenhuma rota de saída |

## 3. Decisões de arquitetura

| Nº | Decisão | Por quê | Alternativa recusada |
| --- | --- | --- | --- |
| A1 | **Marcação somente inserção, com gatilho no banco** | O valor do módulo é probatório; alterável, não serve | Marcação editável com log |
| A2 | **NSR por escola e hash SHA-256 encadeado**, desde o `MT0` | Detecta remoção, inserção e troca; permite subir ao nível 2 sem recriar o passado | Só auditoria da aplicação |
| A3 | **Hora oficial do servidor**; a do aparelho é dado, não verdade | Aparelho é manipulável | Confiar no aparelho |
| A4 | **Idempotência por identificador gerado no aparelho** | Reenvio de fila offline não pode duplicar | Deduplicar por hora e funcionário, que falha em marcação legítima repetida |
| A5 | **Previsto calculado, não digitado**, para o docente | A grade já existe; digitar escala de 30 professores é inviável e erra | Escala manual para todos |
| A6 | **Tratamento derivado e reprocessável**; só o fechamento congela | Mesma filosofia da nota derivada do Alcance ([ADR-0002](../../arquitetura/adr/0002-nota-derivada.md)) | Persistir o tratamento a cada marcação |
| A7 | **Ajuste é registro novo**, nunca alteração | Rastro completo e marcação intacta | Corrigir a marcação |
| A8 | **Coletor com entrada própria no cliente web** (`/web/src/coletor`) | O que o funcionário baixa não contém as telas do Alcance | Uma tela dentro do sistema |
| A9 | **Papel de aparelho (`ponto_totem`) com escopo mínimo** | Tablet na parede não pode ser porta para dado pessoal | Sessão de pessoa no totem |
| A10 | **Biometria comparada no aparelho**, nunca no servidor | Dado sensível não sai do coletor; servidor sem base biométrica | Modelos faciais no servidor |
| A11 | **Nível de conformidade como configuração**, com o nível 2 em marco próprio | Não prometer o que não cumpre; não bloquear a entrada | Nascer REP-P, ou nunca ser |
| A12 | **Localização só no instante do registro** | Vigilância é inaceitável e desnecessária | Localização em segundo plano |

## 4. Fluxo de uma marcação

```mermaid
sequenceDiagram
  participant A as Coletor (app/totem/web)
  participant S as Serviço de marcação
  participant DB as PostgreSQL
  A->>A: gera identificador local, grava na fila, mostra "guardado"
  A->>S: POST marcação (identificador, tipo, hora do aparelho, local, aparelho)
  S->>S: aparelho autorizado? funcionário ativo no RH? duplicada?
  S->>DB: BEGIN; SELECT estado da cadeia FOR UPDATE
  S->>S: NSR = último + 1; hash = SHA-256(conteúdo + hash anterior)
  S->>DB: INSERT marcacao (somente inserção); INSERT auditoria; COMMIT
  S-->>A: NSR, hora oficial, código de verificação
  A->>A: remove da fila só agora
  Note over S,DB: o tratamento do dia é derivado, calculado sob demanda e congelado só no fechamento
```

O ponto delicado é o serializador da cadeia: o NSR e o hash exigem ordem. A gravação toma o estado da cadeia com `FOR UPDATE`, como o motor de auditoria do Alcance já faz ([ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md)), o que serializa a escrita por escola. Com uma instância por escola e dezenas de funcionários, a contenção é irrelevante; a medição está em `RNFT-01`.

## 5. Cálculo em um lugar só

Mesma regra inegociável do Alcance, aplicada à jornada: tela, espelho, PDF, exportação, indicador e a entrega ao RH consomem **o mesmo** cálculo.

| Cálculo | Entra | Sai |
| --- | --- | --- |
| Jornada prevista | Escala, grade, hora-atividade, calendário, ausências, substituições | Turnos previstos do dia |
| Emparelhamento | Marcações do dia, limite de intervalo entre turnos | Turnos realizados e pendências |
| Apuração do dia | Previsto, realizado, tolerância, intervalo, perfil | Horas, atraso, saída antecipada, extra, noturno, falta |
| Banco de horas | Apurações do período, regras de compensação | Crédito, débito, saldo, validade |
| Variáveis do mês | Apurações fechadas, abonos, substituições | Rubricas em horas e dias, para o RH |

Nenhuma fórmula no frontend. Nenhuma no SQL de relatório. Nenhuma no aplicativo (`RNT-A1`).

## 6. Coletores

| Coletor | Como alcança o servidor | Autenticação |
| --- | --- | --- |
| **Web** (dentro do Alcance) | Mesma sessão do sistema | Sessão do usuário |
| **Aplicativo pessoal** | Instância da escola, por HTTPS | Sessão própria do coletor, de longa duração, por aparelho, revogável |
| **Totem** | Instância da escola | Credencial **do aparelho**, papel `ponto_totem`, revogável, com escopo de criar marcação |
| **Importação** | Arquivo enviado pelo RH | Sessão do operador |

O coletor é compilado à parte (`/web/src/coletor`), com os mesmos tokens e dicionários, e **não contém** as telas do Alcance (`RNT-A6`). A especificação do aplicativo está em [especificacao-apk-coletor.md](../02-especificacao/especificacao-apk-coletor.md).

## 7. Perfil de jornada

Mesmo mecanismo do perfil de avaliação ([ADR-0017](../../arquitetura/adr/0017-perfil-regional-de-avaliacao.md)) e do perfil de pessoal do RH: versionado, com **instantâneo congelado no fechamento**, para que mudar a regra hoje não reescreva o mês passado.

| Grupo | Itens |
| --- | --- |
| Tolerância | Minutos por marcação, total diário, arredondamento |
| Turnos | Intervalo mínimo que separa dois turnos; intervalo intrajornada mínimo por faixa de jornada |
| Horas a mais | Limite diário, destino padrão (banco ou pagamento), exige autorização prévia |
| Noturno | Faixa horária, hora reduzida, adicional em horas |
| Banco de horas | Habilitado, prazo de compensação, acordo que o autoriza, limite de saldo |
| Localização | Habilitada, ponto e raio da cerca, o que fazer fora dela (só sinalizar) |
| Coletor | Limite de diferença entre a hora do aparelho e a do servidor, intervalo mínimo entre marcações, prazo máximo de envio da fila |
| Docente | Tratamento da hora-atividade, se o docente marca ponto, aula dada como evidência |
| Conformidade | Nível 1 ou 2, textos de rodapé, leiautes |
| Catálogos | Motivos de ajuste, motivos de abono, alçadas |

## 8. Desempenho

| Risco | Tratamento |
| --- | --- |
| Serialização da cadeia na entrada em massa (7h, 30 pessoas) | Uma transação curta por marcação; medir com 60 marcações em 60 s |
| Tratamento do mês | Em lote por funcionário, derivado, com índice por funcionário e data |
| Previsto docente | Calculado por período e guardado em cache invalidado por mudança de grade, ausência ou perfil |
| Verificação de integridade de 12 meses | Varredura sequencial por NSR, em consulta única |
| Painel "quem está na escola agora" | Consulta sobre a última marcação por funcionário do dia, com índice parcial |

## 9. Implantação

| Item | Consequência |
| --- | --- |
| Endereço HTTPS alcançável pelo celular do funcionário | Se a escola só roda na rede interna (D-13), o modo pessoal funciona **só dentro da escola**; o totem funciona sempre. Decisão da escola, registrada em [T-10](../04-projeto/decisoes-pendentes.md#t-10--uso-de-celular-pessoal-e-exposição-à-internet) |
| Pasta de download do APK e `/.well-known/assetlinks.json` | Instalação por link, como no Comunica |
| Hora do servidor correta | Requisito operacional: NTP ativo. Hora errada no servidor corrompe o registro de todo mundo |
| Nível 2 | Certificado ICP-Brasil acessível ao servidor, com guarda da chave documentada ([T-04](../04-projeto/decisoes-pendentes.md#t-04--de-quem-é-o-certificado-digital)) |
| Backup | Passa a conter registro de jornada, que é documento com valor em processo trabalhista. Prazo de retenção definido com a contabilidade |

## 10. O Alcance sem o módulo

Desligado, as rotas respondem 404, o menu não aparece, o coletor não existe e nenhuma expectativa de marcação é criada. As tabelas ficam vazias; as migrações são aditivas. O RH continua apurando à mão, como previsto antes deste módulo.
