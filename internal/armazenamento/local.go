package armazenamento

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// Local implementa Armazenamento em disco (ALCANCE_DIR_ANEXOS).
// Organização:  <Dir>/<2 primeiros chars do UUID>/<UUID completo>
// Miniatura:    <Dir>/<2 chars>/<UUID completo>_thumb
type Local struct {
	Dir string
}

// subdir devolve o subdiretório de 2 chars e cria-o se necessário.
func (l *Local) subdir(id uuid.UUID) (string, error) {
	s := id.String()
	dir := filepath.Join(l.Dir, s[:2])
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("criar subdiretório de anexo: %w", err)
	}
	return dir, nil
}

// caminho devolve o caminho completo do arquivo principal.
func (l *Local) caminho(id uuid.UUID) string {
	s := id.String()
	return filepath.Join(l.Dir, s[:2], s)
}

// caminhoMiniatura devolve o caminho da miniatura.
func (l *Local) caminhoMiniatura(id uuid.UUID) string {
	s := id.String()
	return filepath.Join(l.Dir, s[:2], s+"_thumb")
}

// Salvar grava o conteúdo de r no caminho derivado do id.
func (l *Local) Salvar(_ context.Context, id uuid.UUID, r io.Reader, _ string) error {
	if _, err := l.subdir(id); err != nil {
		return err
	}
	f, err := os.Create(l.caminho(id))
	if err != nil {
		return fmt.Errorf("criar arquivo de anexo: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("gravar arquivo de anexo: %w", err)
	}
	return nil
}

// Abrir devolve um ReadCloser para o arquivo id.
func (l *Local) Abrir(_ context.Context, id uuid.UUID) (io.ReadCloser, error) {
	f, err := os.Open(l.caminho(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrArquivoNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("abrir arquivo de anexo: %w", err)
	}
	return f, nil
}

// SalvarMiniatura grava o PNG de miniatura.
func (l *Local) SalvarMiniatura(_ context.Context, id uuid.UUID, r io.Reader) error {
	if _, err := l.subdir(id); err != nil {
		return err
	}
	f, err := os.Create(l.caminhoMiniatura(id))
	if err != nil {
		return fmt.Errorf("criar arquivo de miniatura: %w", err)
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return fmt.Errorf("gravar miniatura: %w", err)
	}
	return nil
}

// AbrirMiniatura devolve um ReadCloser para a miniatura.
func (l *Local) AbrirMiniatura(_ context.Context, id uuid.UUID) (io.ReadCloser, error) {
	f, err := os.Open(l.caminhoMiniatura(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrArquivoNaoEncontrado
	}
	if err != nil {
		return nil, fmt.Errorf("abrir miniatura: %w", err)
	}
	return f, nil
}

// Excluir remove o arquivo principal e a miniatura (se existir).
func (l *Local) Excluir(_ context.Context, id uuid.UUID) error {
	p := l.caminho(id)
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("excluir arquivo de anexo: %w", err)
	}
	pm := l.caminhoMiniatura(id)
	if err := os.Remove(pm); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("excluir miniatura: %w", err)
	}
	return nil
}
