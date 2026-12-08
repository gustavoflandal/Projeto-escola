# Arquitetura — visão geral

> Derivado de: Especificação do Alcance, seção "Arquitetura". As decisões estão em [adr/](adr/).

## Princípios

1. **Monólito simples.** A escola inteira cabe em um banco de poucas centenas de MB. A simplicidade de operação vale mais que escala horizontal ([ADR-0001](adr/0001-monolito-go-react-postgres.md)).
2. **Um único lugar para cada regra.** O cálculo de nota vive na camada de serviço e é consumido por tela, boletim, quadro de médias, análise e PDF ([ADR-0002](adr/0002-nota-derivada.md)).
3. **Integridade por construção.** Relacionamentos por UUID, restrições de unicidade no banco, desativação lógica ([ADR-0005](adr/0005-desativacao-logica-e-auditoria.md)).
4. **Autorização por vínculo no servidor.** Nunca só na interface ([ADR-0004](adr/0004-autorizacao-por-vinculo.md)).

## Camadas

```mermaid
flowchart TD
    subgraph Cliente["Cliente · React + TypeScript"]
        UI[Telas e grades]
        Fila[Fila de gravação otimista]
    end
    subgraph Servidor["Binário Go"]
        T["Transporte<br/>rotas chi, validação, sessão, CSRF, serialização"]
        S["Serviço<br/>RN-01..RN-14, cálculo, autorização por vínculo, auditoria, transações"]
        R["Repositório<br/>pgx, consultas parametrizadas, agregações"]
        D["Domínio<br/>entidades, enums, erros de domínio"]
        A["Armazenamento<br/>interface de arquivos"]
    end
    PG[(PostgreSQL 16)]
    FS[(Disco local / S3)]

    UI --> Fila -->|JSON /api/v1| T --> S --> R --> PG
    S --> A --> FS
    T -.-> D
    S -.-> D
    R -.-> D
```

| Camada | Pode | Não pode |
| --- | --- | --- |
| **Transporte** (`internal/transporte`) | Decodificar e validar o formato da entrada, ler a sessão, chamar o serviço, mapear erro de domínio para HTTP | Conter regra de negócio, acessar o repositório diretamente, calcular nota |
| **Serviço** (`internal/servico`) | Aplicar regras, verificar vínculo, abrir transação, registrar auditoria, calcular | Conhecer HTTP (`http.Request`, códigos de status), montar SQL |
| **Repositório** (`internal/repositorio`) | Executar SQL parametrizado, agregar no banco | Conter regra de negócio, decidir permissão |
| **Domínio** (`internal/dominio`) | Definir tipos, enumerações (`EstadoAvaliacao`, `EstadoChamada`, `Perfil`, `Modalidade`) e erros de domínio | Importar qualquer pacote de infraestrutura |
| **Armazenamento** (`internal/armazenamento`) | Gravar, ler e remover bytes por chave | Saber de turma ou de permissão; quem decide é o serviço |

Direção de dependência: transporte → serviço → repositório → domínio. O serviço depende de **interfaces** de repositório e de armazenamento, o que permite testá-lo com dublês e com banco real.

## Estrutura do repositório

```
/cmd/servidor              main: configuração, injeção de dependências, servidor HTTP
/internal/dominio
/internal/servico
    calculo/               nota por objetivos, média anual, frequência, resultado (puro, sem I/O)
    autorizacao/           resolução de vínculo e alcance do usuário
    auditoria/
    chamada/ objetivos/ avaliacao/ anexos/ boletim/ ...
/internal/repositorio
/internal/transporte
    http/                  rotas, handlers, middleware (sessão, CSRF, limite de taxa, log)
/internal/armazenamento
/internal/pdf              templates HTML do boletim e renderização
/migracoes                 NNNNNN_descricao.up.sql / .down.sql
/ferramentas/extrator      carga da planilha de 2026 (CLI)
/web
    src/paginas/           uma pasta por módulo: chamada/, avaliacao/, objetivos/, boletim/ ...
    src/componentes/       Grade, SeletorContexto, CelulaEstado, Galeria ...
    src/estilos/           tokens.css gerado de docs/design/tokens.json
    src/api/               cliente tipado da API
/docs
```

O pacote `servico/calculo` é **puro**: recebe estruturas em memória e devolve resultados. Ele não acessa banco nem relógio. É nele que os casos CT-01 a CT-15 rodam como testes de unidade com 100% de cobertura.

## Fluxo de uma marcação na grade de avaliação

```mermaid
sequenceDiagram
    participant P as Professora (tablet)
    participant UI as Grade (React)
    participant API as Transporte
    participant SV as Serviço
    participant DB as PostgreSQL

    P->>UI: toca a célula (NAV → A)
    UI->>UI: atualiza otimista + enfileira
    UI->>API: PUT /api/v1/avaliacoes {alteracoes:[...]}
    API->>SV: GravarAvaliacoes(usuario, alteracoes)
    SV->>DB: resolve turma de cada objetivo e confere o vínculo
    SV->>DB: BEGIN; upsert avaliacao; insert auditoria; COMMIT
    SV->>SV: recalcula percentuais (calculo)
    SV-->>API: percentuais por aluno e por objetivo
    API-->>UI: 200 + totais
    UI->>UI: confirma a célula, atualiza totais
```

Se algum item for inválido, nada é gravado (CT-35). A interface desfaz a marcação otimista e mostra o motivo.

## Cálculo e cache

- Nota é **derivada**; não existe coluna de nota corrente.
- Exceções: a nota **congelada** no fechamento do bimestre (RN-05) e o valor impresso no PDF.
- O quadro de médias é **uma** agregação SQL por turma (aluno × disciplina × bimestre), e o serviço `calculo` aplica as regras sobre os contadores agregados. Não existe laço de consultas por aluno.
- Bimestre fechado é imutável e pode ficar em cache até a reabertura. Bimestre aberto é recalculado a cada consulta, com teto de 2 s por gráfico.

## Implantação

```mermaid
flowchart LR
    U[Navegador / tablet] -->|TLS 1.3| P[Proxy reverso]
    P --> APP[alcance: binário Go + SPA estática]
    APP --> DB[(PostgreSQL 16)]
    APP --> VOL[(Volume de anexos)]
    DB -.pg_dump diário.-> BKP[(Backup 30 dias + semanal 1 ano)]
    VOL -.sync diário.-> BKP
```

- **A hospedagem é escolha de cada escola** (D-13). O produto é entregue como `docker compose` e roda igual numa VPS ou num computador da escola, sem depender de serviço de nuvem específico.
- Três contêineres: aplicação, PostgreSQL e proxy reverso com TLS.
- Volumes persistentes para banco e anexos, cifrados em repouso.
- Ambientes: desenvolvimento local, homologação (cópia anonimizada) e produção.
- O SPA é servido pelo próprio binário Go (arquivos embutidos), evitando um quarto contêiner.

## Observabilidade

Log estruturado em JSON (com usuário, rota, latência e código, **sem** nome de aluno) e métricas Prometheus em `/metricas`. Metas observáveis: RNF-01 (grade ≤ 1,5 s), RNF-02 (marcação ≤ 300 ms p95), RNF-03 (PDF ≤ 3 s).

## Lastro

O Lastro **não** faz parte deste binário nem deste banco ([ADR-0007](adr/0007-lastro-produto-separado.md)). O Alcance só expõe um contrato de leitura versionado e emite eventos, e nunca consulta o Lastro.
