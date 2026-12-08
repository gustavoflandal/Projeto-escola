// Package armazenamento define a interface de persistência de arquivos binários.
// A implementação concreta (Local, S3) é injetada pelo módulo aplicacao;
// o serviço de anexos nunca importa este pacote diretamente — apenas via interface.
package armazenamento

import (
	"context"
	"io"

	"github.com/google/uuid"
)

// Armazenamento isola a camada de serviço do backend de arquivos.
// Implementações atuais: Local (disco). S3/MinIO previsto para Fase 2.
type Armazenamento interface {
	// Salvar persiste o conteúdo de r com o identificador id.
	// mime é informativo; a implementação local não o usa no nome do arquivo.
	Salvar(ctx context.Context, id uuid.UUID, r io.Reader, mime string) error

	// Abrir devolve um ReadCloser para o arquivo id.
	// Devolve ErrArquivoNaoEncontrado se o arquivo não existir.
	Abrir(ctx context.Context, id uuid.UUID) (io.ReadCloser, error)

	// SalvarMiniatura persiste o PNG de miniatura gerado para imagens.
	SalvarMiniatura(ctx context.Context, id uuid.UUID, r io.Reader) error

	// AbrirMiniatura devolve um ReadCloser para a miniatura do arquivo id.
	// Devolve ErrArquivoNaoEncontrado se a miniatura não existir.
	AbrirMiniatura(ctx context.Context, id uuid.UUID) (io.ReadCloser, error)

	// Excluir remove fisicamente o arquivo id e sua miniatura, se existir.
	// Chamado somente no purge periódico (fora do escopo do M4);
	// a remoção lógica fica na tabela anexo.
	Excluir(ctx context.Context, id uuid.UUID) error
}

// ErrArquivoNaoEncontrado é devolvido por Abrir/AbrirMiniatura quando o arquivo não existe.
var ErrArquivoNaoEncontrado = &errArquivoNaoEncontrado{}

type errArquivoNaoEncontrado struct{}

func (e *errArquivoNaoEncontrado) Error() string { return "arquivo não encontrado" }
