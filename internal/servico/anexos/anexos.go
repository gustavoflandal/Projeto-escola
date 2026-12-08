// Package anexos implementa o marco M4: upload, listagem, download e exclusão
// de arquivos anexados a objetivos de aprendizagem e turmas (RF-ANX-01..05,
// CT-23, ADR-0004, ADR-0005).
package anexos

import (
	"context"
	"io"

	"github.com/google/uuid"

	"alcance/internal/armazenamento"
	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error

	// Resolução de vínculo para autorização.
	TurmaDisciplinaDoObjetivo(ctx context.Context, objetivoID uuid.UUID) (uuid.UUID, error)
	TurmaDoTurmaDisciplina(ctx context.Context, turmaDisciplinaID uuid.UUID) (uuid.UUID, error)
	BuscarDisciplinaDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Referencia, error)

	// Operações sobre anexos.
	InserirAnexo(ctx context.Context, a dominio.Anexo) error
	BuscarAnexo(ctx context.Context, id uuid.UUID) (*dominio.Anexo, error)
	ListarAnexos(ctx context.Context, tipoVinculo string, vinculoID uuid.UUID) ([]dominio.AnexoListado, error)
	MarcarExcluido(ctx context.Context, id uuid.UUID, por uuid.UUID) error
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço de anexos do M4.
type Servico struct {
	armazem       Armazem
	armazenamento armazenamento.Armazenamento
}

// Novo cria o serviço.
func Novo(a Armazem, arm armazenamento.Armazenamento) *Servico {
	return &Servico{armazem: a, armazenamento: arm}
}

// --- Erros de domínio do M4 ---

var (
	errAnexoNaoEncontrado  = dominio.NovoErro(dominio.TipoNaoEncontrado, "ANEXO_NAO_ENCONTRADO", "Anexo não encontrado.")
	errTipoNaoPermitido    = dominio.NovoErro(dominio.TipoRegraViolada, "TIPO_NAO_PERMITIDO", "Tipo de arquivo não permitido.")
	errTamanhoExcedido     = dominio.NovoErro(dominio.TipoRegraViolada, "TAMANHO_EXCEDIDO", "O arquivo excede o tamanho máximo permitido.")
	errSemPermissaoExcluir = dominio.NovoErro(dominio.TipoProibido, "SEM_PERMISSAO_EXCLUIR", "Você não tem permissão para excluir este anexo.")
	errMiniaturaNaoDisp    = dominio.NovoErro(dominio.TipoNaoEncontrado, "MINIATURA_NAO_DISPONIVEL", "Miniatura não disponível para este anexo.")
	errCategoriaInvalida   = dominio.NovoErro(dominio.TipoValidacao, "CATEGORIA_INVALIDA", "Categoria não permitida para este tipo de vínculo.")
)

// Limites de tamanho por categoria de MIME.
const (
	limiteImagem    = 10 * 1024 * 1024 // 10 MB
	limiteDocumento = 20 * 1024 * 1024 // 20 MB
)

// auditar registra na transação corrente.
func auditar(ctx context.Context, d Dados, ator dominio.Ator, entidade string, id uuid.UUID, acao dominio.AcaoAuditoria, antes, depois any, alunos ...uuid.UUID) error {
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro(entidade, id, acao, antes, depois, alunos...))
}

// resolverTurmaDoVinculo resolve o turmaID a partir de um vinculo_id.
// Para objetivo_turma: objetivo → turma_disciplina → turma.
// Para turma: vinculo_id já é o turmaID.
// Para conteudo_aula: o vinculo_id é derivado deterministicamente e não pode ser
// revertido; o turmaID deve ser fornecido em turmaIDDireto (não-nil).
func resolverTurmaDoVinculo(ctx context.Context, d Dados, tipoVinculo dominio.TipoVinculo, vinculoID uuid.UUID, turmaIDDireto *uuid.UUID) (turmaID uuid.UUID, turmaDisciplinaID uuid.UUID, err error) {
	switch tipoVinculo {
	case dominio.VinculoAnexoTurma:
		return vinculoID, uuid.Nil, nil
	case dominio.VinculoConteudoAula:
		if turmaIDDireto == nil || *turmaIDDireto == uuid.Nil {
			return uuid.Nil, uuid.Nil, errAnexoNaoEncontrado
		}
		return *turmaIDDireto, uuid.Nil, nil
	default:
		// tipo_vinculo = 'objetivo_turma'
		tdID, err := d.TurmaDisciplinaDoObjetivo(ctx, vinculoID)
		if err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		if tdID == uuid.Nil {
			return uuid.Nil, uuid.Nil, errAnexoNaoEncontrado
		}
		tID, err := d.TurmaDoTurmaDisciplina(ctx, tdID)
		if err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		if tID == uuid.Nil {
			return uuid.Nil, uuid.Nil, errAnexoNaoEncontrado
		}
		return tID, tdID, nil
	}
}

// UploadReq reúne os parâmetros de um upload.
type UploadReq struct {
	TipoVinculo dominio.TipoVinculo
	VinculoID   uuid.UUID
	// TurmaIDDireto é obrigatório quando TipoVinculo = VinculoConteudoAula.
	// Para os demais tipos é ignorado; o turmaID é resolvido pelo vinculoID.
	TurmaIDDireto *uuid.UUID
	Categoria     dominio.CategoriaAnexo
	NomeOriginal  string
	Conteudo      io.Reader
	TamanhoBytes  int64
}
