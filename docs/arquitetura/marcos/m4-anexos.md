# Desenho do marco M4 — Anexos

> **Nota (2026-11-13, M7):** "bimestre" neste contrato corresponde a **período** no código, no banco e na API ([ADR-0017](../adr/0017-perfil-regional-de-avaliacao.md)).

> Contrato de implementação do M4 (H-401 a H-406). Deriva da especificação (RF-ANX-01 a RF-ANX-05, CT-23), das ADRs 0001, 0004, 0005 e 0008, e da seção "Anexos" da especificação canônica. Backend e frontend são implementados em paralelo contra este documento. Qualquer mudança de contrato é feita **aqui primeiro**.

## 1. Objetivo do marco

O M4 entrega a camada de evidência pedagógica do sistema: o professor anexa imagens e documentos a um objetivo de aprendizagem (RF-ANX-01) e o regente anexa o calendário e o cronograma à turma (RF-ANX-02). Qualquer usuário com vínculo pode visualizar os arquivos; a descarga é sempre mediada por endpoint autenticado que confere o vínculo com a turma antes de responder (regra 12 do CLAUDE.md; ADR-0004).

O marco também entrega a infraestrutura de armazenamento (`internal/armazenamento`), que isola a implementação em disco local da interface usada pelo serviço. Essa interface viabiliza a troca para S3 em fase futura sem alterar o serviço.

O M4 não entrega: galeria consolidada do bimestre (RF-ANX-07, Fase 2), captura de câmera (RF-ANX-08, Fase 2), anexo por aluno dentro de objetivo (RF-ANX-06, Fase 3), armazenamento em S3/MinIO (Fase 2), busca textual em documentos (Fase 2) e cota por escola (Fase 2).

## 2. Modelo de dados (migração `000008_anexos`)

### Tabela `anexo`

| Coluna | Tipo | Restrições | Observação |
| --- | --- | --- | --- |
| `id` | `uuid` | `primary key default gen_random_uuid()` | — |
| `tipo_vinculo` | `text` | `not null check (tipo_vinculo in ('objetivo_turma','turma'))` | Escopo do vínculo; extensível em migrações futuras |
| `vinculo_id` | `uuid` | `not null` | ID do `objetivo_turma` ou da `turma`; sem FK declarada¹ |
| `categoria` | `text` | `not null check (categoria in ('evidencia','calendario','cronograma','geral'))` | — |
| `nome_original` | `varchar(255)` | `not null` | Nome como enviado pelo usuário; somente para exibição e `Content-Disposition` |
| `nome_armazenado` | `varchar(255)` | `not null unique` | Derivado do UUID (`<id>` sem extensão); nunca usa o nome original — evita path traversal (H-401) |
| `mime_type` | `varchar(100)` | `not null` | Detectado pelo conteúdo (magic bytes), nunca pela extensão |
| `tamanho_bytes` | `bigint` | `not null check (tamanho_bytes > 0)` | — |
| `largura_miniatura` | `integer` | `null` | Nulo para não-imagem; lado maior ≤ 320 px |
| `altura_miniatura` | `integer` | `null` | Nulo para não-imagem |
| `excluido_em` | `timestamptz` | `null` | Remoção lógica (ADR-0005); arquivo some da lista e do servidor; purge físico fora do escopo do M4 |
| `criado_por` | `uuid` | `not null references usuario(id)` | Autor do upload |
| `criado_em` | `timestamptz` | `not null default now()` | — |

¹ A FK polimórfica não é expressa no banco porque `vinculo_id` aponta para tabelas diferentes conforme `tipo_vinculo`. A integridade é garantida pelo serviço: antes de aceitar o upload, o serviço resolve a turma a partir do vínculo e verifica o acesso (ADR-0004).

### Índices

| Nome | Definição | Finalidade |
| --- | --- | --- |
| `ix_anexo_vinculo` | `(tipo_vinculo, vinculo_id)` | Galeria por objetivo ou turma |
| `ix_anexo_criado_por` | `(criado_por)` | "Meus anexos" e permissão de exclusão |
| `ix_anexo_ativo` | `(tipo_vinculo, vinculo_id) where excluido_em is null` | Galeria filtrando excluídos (índice parcial) |

### Resumo do modelo M4

```
objetivo_turma  ──< anexo (tipo_vinculo='objetivo_turma')
turma           ──< anexo (tipo_vinculo='turma')
usuario         ──< anexo (criado_por)
```

## 3. Interface de armazenamento (`internal/armazenamento`)

O pacote `internal/armazenamento` define a interface que o serviço usa. Qualquer mudança de backend (disco → S3) exige apenas uma nova implementação dessa interface, sem tocar no serviço.

```go
// internal/armazenamento/armazenamento.go

package armazenamento

import (
    "context"
    "io"

    "github.com/google/uuid"
)

// Armazenamento isola a camada de serviço do backend de arquivos.
// Implementações: Local (disco), S3 (Fase 2).
type Armazenamento interface {
    // Salvar persiste o conteúdo de r com o identificador id.
    // mime é armazenado para eventual Content-Type no Abrir.
    Salvar(ctx context.Context, id uuid.UUID, r io.Reader, mime string) error

    // Abrir retorna um ReadCloser para o arquivo id.
    // Retorna ErrNaoEncontrado se o arquivo não existe.
    Abrir(ctx context.Context, id uuid.UUID) (io.ReadCloser, error)

    // Excluir remove fisicamente o arquivo id.
    // Chamado somente no purge (fora do M4); a remoção lógica fica na tabela.
    Excluir(ctx context.Context, id uuid.UUID) error
}
```

A implementação `Local` (`internal/armazenamento/local.go`) usa `ALCANCE_DIR_ANEXOS` (configurável em `internal/config`). Organização interna:

```
<ALCANCE_DIR_ANEXOS>/<2 primeiros chars do UUID>/<UUID completo sem extensão>
```

Exemplo: UUID `a3f8c2d1-...` → `<dir>/a3/a3f8c2d1-...`.

Os dois primeiros caracteres distribuem os arquivos em 256 subdiretórios, evitando diretórios com milhares de entradas. A ausência de extensão reforça que o tipo é determinado pelo banco (`mime_type`), nunca pelo nome de arquivo.

Miniaturas são armazenadas com sufixo `_thumb`: `<dir>/a3/a3f8c2d1-..._thumb`.

## 4. Permissões

A regra geral é ADR-0004: fora do alcance → **404**, sem permissão → **403**. O perfil vem da sessão, nunca do cliente.

| Operação | Professor com vínculo na disciplina do objetivo | Regente da turma | Coordenação | Administrador | Sem vínculo |
| --- | --- | --- | --- | --- | --- |
| Upload em objetivo (`tipo_vinculo='objetivo_turma'`) | C (sua disciplina) | C (todas as disciplinas) | — (403) | C | **404** |
| Upload na turma (`tipo_vinculo='turma'`) | — (403) | C | — (403) | C | **404** |
| Download / miniatura | L (sua disciplina) | L (todas) | L | L | **404** (CT-23) |
| Listar anexos de objetivo | L (sua disciplina) | L (todas) | L | L | **404** |
| Listar anexos de turma | L | L | L | L | **404** |
| Excluir | X se `criado_por = sessao.usuarioId` | X se `criado_por = sessao.usuarioId` ou regente da turma | X (qualquer) | X (qualquer) | **404** |

Regras derivadas:

- O serviço resolve a turma a partir do `vinculo_id` **antes** de qualquer leitura ou escrita (ADR-0004).
- CT-23: professor de outra turma tenta baixar via `GET /anexos/{id}/conteudo` → **404** `ANEXO_NAO_ENCONTRADO`.
- Exclusão por outro professor sem ser o autor → **403** `SEM_PERMISSAO_EXCLUIR`.
- Anexo com `excluido_em IS NOT NULL` responde **404** em qualquer operação, mesmo para o autor.
- Arquivos nunca são servidos por caminho direto; o endpoint autenticado é o único ponto de entrega (regra 12 do CLAUDE.md).
- Upload e exclusão geram registro na tabela `auditoria` (ADR-0005; RNF-15).

## 5. API REST

Todos os endpoints ficam em `/api/v1`. Escrita exige token CSRF. Erros seguem o envelope de `docs/arquitetura/api.md`.

### Upload

#### `POST /objetivos/{id}/anexos` — RF-ANX-01

Recebe `multipart/form-data` com os campos:

| Campo | Obrigatório | Observação |
| --- | --- | --- |
| `arquivo` | sim | O binário do arquivo |
| `categoria` | não | Padrão `evidencia`; aceita `evidencia` ou `geral` para este escopo |

Fluxo do serviço:

1. Resolve a turma do `objetivo_turma_id`; verifica vínculo do usuário (ADR-0004).
2. Detecta o MIME pelos magic bytes (primeiros 512 bytes); rejeita se não permitido → **415** `TIPO_NAO_PERMITIDO`.
3. Verifica o tamanho (imagem ≤ 10 MB, documento ≤ 20 MB) → **413** `TAMANHO_EXCEDIDO`.
4. Gera `nome_armazenado` a partir do UUID.
5. Salva o original via `armazenamento.Salvar`.
6. Se imagem, gera miniatura PNG de 320 px (lado maior; mantém proporção); salva com sufixo `_thumb`.
7. Insere em `anexo`.
8. Registra auditoria.

Resposta **201**:

```json
{
  "id": "a3f8c2d1-...",
  "nomeOriginal": "foto-aula.jpg",
  "mimeType": "image/jpeg",
  "tamanhoBytes": 204800,
  "categoria": "evidencia",
  "temMiniatura": true,
  "criadoPor": { "id": "...", "nome": "Helena Duarte" },
  "criadoEm": "2026-10-27T14:30:00-03:00"
}
```

#### `POST /turmas/{id}/anexos` — RF-ANX-02

Idêntico ao anterior, mas com `tipo_vinculo = 'turma'`. Categorias aceitas: `calendario`, `cronograma`, `geral`. Somente o regente e o administrador podem fazer upload (ver seção 4).

### Listagem

#### `GET /objetivos/{id}/anexos` — RF-ANX-01, RF-ANX-03

#### `GET /turmas/{id}/anexos` — RF-ANX-02

Ambos retornam:

```json
{
  "anexos": [
    {
      "id": "...",
      "nomeOriginal": "foto-aula.jpg",
      "mimeType": "image/jpeg",
      "tamanhoBytes": 204800,
      "categoria": "evidencia",
      "temMiniatura": true,
      "criadoPor": { "id": "...", "nome": "Helena Duarte" },
      "criadoEm": "2026-10-27T14:30:00-03:00"
    }
  ]
}
```

Apenas anexos com `excluido_em IS NULL` aparecem. Lista não paginada (ADR-0013; máximo esperado por objetivo: 20).

### Conteúdo e miniatura

#### `GET /anexos/{id}/conteudo` — RF-ANX-04

Serve o arquivo original. Cabeçalhos obrigatórios:

```
Content-Type: <mime_type do banco>
Content-Disposition: inline; filename="<nome_original>"
```

O serviço confere o vínculo do usuário com a turma do anexo antes de abrir o arquivo. CT-23: professor de outra turma → **404**.

#### `GET /anexos/{id}/miniatura` — RF-ANX-03

Serve o PNG de 320 px. Se o anexo não é imagem (não tem miniatura) → **404** `MINIATURA_NAO_DISPONIVEL`.

### Exclusão

#### `DELETE /anexos/{id}` — RF-ANX-05

Remoção lógica: preenche `excluido_em = now()`. Resposta **204**.

O arquivo físico permanece por 30 dias para recuperação operacional; purge físico é trabalho de rotina fora do escopo do M4.

Erros: **403** `SEM_PERMISSAO_EXCLUIR` (usuário não é o autor nem coordenação/administrador); **404** `ANEXO_NAO_ENCONTRADO`.

### Catálogo de erros novos do M4

Acrescente ao catálogo em `docs/arquitetura/api.md`:

| Código | Status HTTP | Quando |
| --- | --- | --- |
| `TIPO_NAO_PERMITIDO` | 415 | MIME detectado não está na lista de tipos aceitos |
| `TAMANHO_EXCEDIDO` | 413 | Arquivo acima do limite da categoria |
| `ANEXO_NAO_ENCONTRADO` | 404 | Anexo inexistente, excluído ou fora do alcance |
| `SEM_PERMISSAO_EXCLUIR` | 403 | Usuário não é o autor nem tem perfil que permite exclusão de qualquer anexo |
| `MINIATURA_NAO_DISPONIVEL` | 404 | Anexo não é imagem ou miniatura ainda não gerada |

### Tipos aceitos e limites

| Categoria de arquivo | MIME aceitos | Limite |
| --- | --- | --- |
| Imagem | `image/jpeg`, `image/png`, `image/webp`, `image/gif` | 10 MB |
| Documento | `application/pdf`, `application/vnd.openxmlformats-officedocument.wordprocessingml.document` (DOCX) | 20 MB |

A validação é feita pelos primeiros 512 bytes do arquivo (magic bytes), nunca pela extensão. Extensão e MIME declarado pelo cliente são ignorados para fins de validação; o MIME detectado é o que vai para o banco.

## 6. Camada de serviço

O serviço de anexo (`internal/servico/anexo.go`) centraliza as regras. Assinaturas centrais:

```go
// internal/servico/anexo.go

func (s *Servico) UploadAnexo(
    ctx context.Context,
    sess dominio.Sessao,
    tipoVinculo string,      // "objetivo_turma" | "turma"
    vinculoID uuid.UUID,
    categoria string,
    nomeOriginal string,
    conteudo io.Reader,
    tamanhoBytes int64,
) (*dominio.Anexo, error)

func (s *Servico) ListarAnexos(
    ctx context.Context,
    sess dominio.Sessao,
    tipoVinculo string,
    vinculoID uuid.UUID,
) ([]dominio.Anexo, error)

func (s *Servico) AbrirAnexo(
    ctx context.Context,
    sess dominio.Sessao,
    id uuid.UUID,
) (dominio.Anexo, io.ReadCloser, error)

func (s *Servico) AbrirMiniatura(
    ctx context.Context,
    sess dominio.Sessao,
    id uuid.UUID,
) (io.ReadCloser, error)

func (s *Servico) ExcluirAnexo(
    ctx context.Context,
    sess dominio.Sessao,
    id uuid.UUID,
) error
```

O pacote `internal/servico/anexo_mime.go` concentra a detecção de MIME e a geração de miniatura (sem efeitos colaterais externos, testável em unidade):

```go
// DetectarMIME lê os primeiros 512 bytes de r e retorna o MIME detectado.
// r é um io.Reader; os bytes lidos são recolocados via io.MultiReader.
func DetectarMIME(r io.Reader) (string, io.Reader, error)

// GerarMiniatura lê uma imagem de src e escreve um PNG de 320 px em dst.
// Mantém a proporção; lado maior fica em 320 px.
func GerarMiniatura(src io.Reader, mime string, dst io.Writer) error
```

## 7. Telas previstas

| Rota | Tela | Quem acessa | Comportamento |
| --- | --- | --- | --- |
| `/objetivos` (rodapé) | Galeria de anexos do objetivo | Professor, regente, coordenação (leitura) | Ver abaixo |
| `/turma` (seção) | Anexos da turma | Regente, coordenação (leitura), administrador | Ver abaixo |

### Galeria de anexos no rodapé da tela de objetivos

- Ao expandir um objetivo na tela `/objetivos`, o rodapé exibe a galeria de anexos daquele objetivo (RF-ANX-01, RF-ANX-03).
- Miniaturas para imagens (320 px); ícones por tipo (`pdf`, `docx`, `arquivo`) para documentos.
- Botão "Adicionar anexo" (upload) visível apenas para o professor com vínculo na disciplina e para o regente.
- Botão "Excluir" aparece somente no próprio anexo do usuário (ou para administrador/coordenação). Pede confirmação antes de enviar `DELETE`.
- Indicador de progresso por arquivo durante o upload (barra de progresso individual; RF-ANX-05 da especificação menciona "barra de progresso individual e repetição do que falhar").
- Ícone de clipe com contagem no cabeçalho da linha do objetivo na grade (mencionado na especificação: "ícone de clipe na linha do objetivo abre os anexos").

### Visualizador ampliado (lightbox)

Implementado com `<dialog>` nativo do HTML (RF-ANX-04). Comportamento:

- Clicar em uma miniatura ou ícone abre o visualizador.
- Imagens: exibidas em tela cheia dentro do `<dialog>`.
- Documentos: link "Abrir em nova aba" aponta para `GET /anexos/{id}/conteudo`.
- Navegação entre imagens do mesmo objetivo com botões anterior/próximo e teclas `←`/`→`. Toque em fora do conteúdo fecha.
- Rodapé: nome original, autor, data.

### Seção de anexos na tela da turma

- Lista de anexos da turma (RF-ANX-02), agrupados por categoria (`Calendário`, `Cronograma`, `Geral`).
- Upload disponível para o regente e o administrador.
- Mesmo visualizador ampliado.

### Acessibilidade

- Todo alvo de toque ≥ 44 × 44 px (regra 10 do CLAUDE.md).
- Ícones têm `aria-label` descritivo.
- O `<dialog>` gerencia foco e `aria-modal`.
- Progresso anunciado via `aria-live`.

## 8. Testes obrigatórios

### Integração — serviço

| Cenário | Resultado esperado |
| --- | --- |
| Upload de JPEG (< 10 MB) em objetivo com vínculo correto | 201; registro em `anexo`; `temMiniatura = true`; miniatura em disco |
| Upload de PDF (< 20 MB) em objetivo com vínculo correto | 201; registro em `anexo`; `temMiniatura = false` |
| CT-23: professor sem vínculo na turma tenta `GET /anexos/{id}/conteudo` | 404 `ANEXO_NAO_ENCONTRADO` |
| Upload com MIME não permitido (ex.: `text/plain` disfarçado de `.jpg`) | 415 `TIPO_NAO_PERMITIDO` |
| Upload de imagem acima de 10 MB | 413 `TAMANHO_EXCEDIDO` |
| Upload de documento acima de 20 MB | 413 `TAMANHO_EXCEDIDO` |
| Excluir anexo como autor | 204; `excluido_em` preenchido; `GET` do arquivo → 404 |
| Tentar excluir como outro professor (não é o autor) | 403 `SEM_PERMISSAO_EXCLUIR` |
| Servir arquivo com `excluido_em IS NOT NULL` | 404 `ANEXO_NAO_ENCONTRADO` |
| Upload na turma por professor sem regência | 403 |
| Listar anexos de objetivo sem vínculo | 404 |
| Auditoria: upload gera registro; exclusão gera registro | Linha em `auditoria` para cada ação |
| Upload de JPEG com extensão `.txt` | MIME detectado como `image/jpeg`; aceito |

### Unidade — detecção de MIME e miniatura

- `DetectarMIME` identifica JPEG, PNG, WebP, PDF, DOCX pelos magic bytes.
- `DetectarMIME` rejeita tipo desconhecido.
- `GerarMiniatura` reduz imagem 1920 × 1080 para 320 × 180 (mantém proporção, lado maior = 320).
- `GerarMiniatura` reduz imagem 800 × 1200 para 213 × 320 (lado maior é o vertical).

### API (transporte)

- Formatos multipart/form-data aceitos; campos `arquivo` obrigatório.
- CSRF obrigatório em `POST` e `DELETE`.
- Cabeçalhos `Content-Type` e `Content-Disposition` corretos no download.

### Frontend

- Galeria exibe miniaturas para imagens e ícones para documentos.
- Barra de progresso aparece durante o upload; desaparece ao concluir.
- Botão "Excluir" só aparece para o autor ou coordenação/administrador.
- Lightbox abre ao clicar; navega entre imagens; fecha com tecla `Escape` e clique fora.
- Alvo de toque ≥ 44 × 44 px em todos os controles da galeria.

### Capturas (`docs/telas/m4/`)

- Galeria no rodapé do objetivo: com miniaturas e ícones de documento.
- Visualizador ampliado (lightbox) aberto em imagem.
- Seção de anexos da turma: calendário e cronograma.
- Estado de upload em progresso.
- Mensagem de erro (tipo não permitido).

## 9. Fora do M4

| Funcionalidade | Referência | Marco previsto |
| --- | --- | --- |
| Armazenamento em S3/MinIO | H-401 | Fase 2 |
| Galeria consolidada do bimestre (filtro por disciplina e objetivo) | RF-ANX-07 | Fase 2 |
| Cota de armazenamento por escola | — | Fase 2 |
| Busca textual em documentos | — | Fase 2 |
| Anexo por aluno específico dentro de objetivo | RF-ANX-06 | Fase 3 |
| Captura de câmera diretamente no tablet | RF-ANX-08 | Fase 2 |
| Conversão de HEIC para JPEG | Especificação, seção "Anexos" | Fase 2 |
| Redimensionamento do original acima de 2000 px | Especificação, seção "Anexos" | Fase 2 |
| Múltiplos arquivos em um único envio (seleção em lote) | Especificação, seção "Anexos" | Fase 2 |

## 10. Definição de pronto do M4

- [ ] Migração `000008_anexos` aplicável do zero e revertível.
- [ ] Interface `Armazenamento` implementada em `local.go`; caminho derivado do UUID, nunca do nome original (H-401); testes de unidade da implementação local passando.
- [ ] `DetectarMIME` e `GerarMiniatura` com testes de unidade cobrindo os tipos permitidos e os casos de rejeição.
- [ ] Todos os endpoints da seção 5 funcionando com os códigos de erro corretos (`TIPO_NAO_PERMITIDO`, `TAMANHO_EXCEDIDO`, `ANEXO_NAO_ENCONTRADO`, `SEM_PERMISSAO_EXCLUIR`, `MINIATURA_NAO_DISPONIVEL`).
- [ ] CT-23 coberto por teste de integração: professor sem vínculo na turma recebe **404**.
- [ ] Exclusão lógica funciona: `excluido_em` preenchido; arquivo excluído não aparece na listagem nem no download.
- [ ] Upload e exclusão geram registro na tabela `auditoria`.
- [ ] Nenhum arquivo servido por URL direta; todos passam pelo endpoint autenticado (regra 12 do CLAUDE.md).
- [ ] Galeria exibe miniaturas para imagens e ícones por tipo para documentos; lightbox funciona com navegação por teclado (RF-ANX-04).
- [ ] Tela de objetivos: botão de upload e galeria integrados; ícone de clipe com contagem.
- [ ] Seção de anexos na tela da turma com categorias `Calendário`, `Cronograma` e `Geral`.
- [ ] Alvo de toque ≥ 44 × 44 px em todos os controles da galeria (regra 10 do CLAUDE.md).
- [ ] Capturas de tela em `docs/telas/m4/` (seção 8).
- [ ] `docs/rastreabilidade.md` atualizado com RF-ANX-01..05 e CT-23.
- [ ] `docs/arquitetura/api.md` atualizado com os novos códigos de erro do M4.
- [ ] `docs/arquitetura/modelo-de-dados.md` atualizado com a tabela `anexo` (migração `000008`).
