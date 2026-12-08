package anexos

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// UploadAnexo valida, armazena e registra um novo anexo (RF-ANX-01, RF-ANX-02).
// Fluxo:
//  1. Detectar MIME.
//  2. Verificar tamanho.
//  3. Validar categoria para o tipo de vínculo.
//  4. Verificar autorização por vínculo.
//  5. Gerar ID.
//  6. Salvar arquivo original.
//  7. Gerar e salvar miniatura (se imagem).
//  8. Inserir na tabela anexo + auditar (mesma transação).
func (s *Servico) UploadAnexo(ctx context.Context, ator dominio.Ator, req UploadReq) (*dominio.AnexoListado, error) {
	// 1. Detectar MIME pelos primeiros 512 bytes (magic bytes, nunca extensão).
	mime, reader, err := DetectarMIME(req.Conteudo)
	if err != nil {
		return nil, err
	}

	// 2. Verificar tamanho declarado para rejeição antecipada (antes de ler tudo).
	limite := LimiteParaMIME(mime)
	if req.TamanhoBytes > 0 && req.TamanhoBytes > limite {
		return nil, errTamanhoExcedido
	}

	// 3. Validar categoria para o tipo de vínculo.
	permitidas := dominio.CategoriasPermitidas(req.TipoVinculo)
	if !slices.Contains(permitidas, req.Categoria) {
		return nil, errCategoriaInvalida
	}

	d := s.armazem.Dados()

	// 4a. Resolver turma a partir do vínculo.
	turmaID, turmaDisciplinaID, err := resolverTurmaDoVinculo(ctx, d, req.TipoVinculo, req.VinculoID, req.TurmaIDDireto)
	if err != nil {
		return nil, err
	}
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return nil, err
	}

	// 4b. Verificar permissão de upload conforme tipo de vínculo (seção 4 do contrato).
	switch req.TipoVinculo {
	case dominio.VinculoAnexoTurma:
		// Somente regente e administrador.
		if !acesso.Vinculo.Regente && !ator.EhAdmin() {
			return nil, autorizacao.ErrSemPermissao
		}
	case dominio.VinculoConteudoAula:
		// Qualquer professor vinculado à turma, regente ou admin pode anexar ao conteúdo.
		if !ator.EhAdmin() && !acesso.Vinculo.Regente && len(acesso.Vinculo.Disciplinas) == 0 {
			return nil, autorizacao.ErrSemPermissao
		}
	default:
		// objetivo_turma: professor da disciplina, regente ou admin.
		if !ator.EhAdmin() && !acesso.Vinculo.Regente {
			if turmaDisciplinaID == uuid.Nil {
				return nil, autorizacao.ErrSemPermissao
			}
			disc, err := d.BuscarDisciplinaDoVinculo(ctx, turmaDisciplinaID)
			if err != nil {
				return nil, err
			}
			if !acesso.LecionaDisciplina(disc.ID) {
				return nil, autorizacao.ErrSemPermissao
			}
		}
	}

	// 5. Gerar ID; nome_armazenado é derivado do UUID (sem extensão, evita path traversal).
	id := uuid.New()
	nomeArmazenado := id.String()

	// Ler todo o conteúdo com limite de segurança (maior limite + 1 byte para detectar excesso).
	limited := io.LimitReader(reader, limite+1)
	conteudo, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("ler conteúdo do upload: %w", err)
	}
	// Verificação final com tamanho real.
	if int64(len(conteudo)) > limite {
		return nil, errTamanhoExcedido
	}

	// 6. Salvar arquivo original.
	if err := s.armazenamento.Salvar(ctx, id, bytes.NewReader(conteudo), mime); err != nil {
		return nil, fmt.Errorf("salvar arquivo de anexo: %w", err)
	}

	// 7. Gerar e salvar miniatura para imagens JPEG/PNG.
	var largura, altura *int
	if EhImagem(mime) {
		var buf bytes.Buffer
		w, h, err := GerarMiniatura(bytes.NewReader(conteudo), mime, &buf)
		if err != nil {
			return nil, fmt.Errorf("gerar miniatura: %w", err)
		}
		if w > 0 && h > 0 && buf.Len() > 0 {
			if err := s.armazenamento.SalvarMiniatura(ctx, id, &buf); err != nil {
				return nil, fmt.Errorf("salvar miniatura: %w", err)
			}
			largura = &w
			altura = &h
		}
	}

	tamanhoReal := int64(len(conteudo))
	agora := time.Now()

	// 8. Inserir na tabela + auditar, na mesma transação.
	anexo := dominio.Anexo{
		ID:               id,
		TipoVinculo:      req.TipoVinculo,
		VinculoID:        req.VinculoID,
		VinculoTurmaID:   req.TurmaIDDireto, // não-nil apenas para conteudo_aula
		Categoria:        req.Categoria,
		NomeOriginal:     req.NomeOriginal,
		NomeArmazenado:   nomeArmazenado,
		MimeType:         mime,
		TamanhoBytes:     tamanhoReal,
		LarguraMiniatura: largura,
		AlturaMiniatura:  altura,
		CriadoPor:        ator.UsuarioID,
		CriadoEm:         agora,
	}

	if err := s.armazem.EmTransacao(ctx, func(tx Dados) error {
		if err := tx.InserirAnexo(ctx, anexo); err != nil {
			return err
		}
		return auditar(ctx, tx, ator, "anexo", id, dominio.AcaoCadastro, nil, map[string]any{
			"nomeOriginal": req.NomeOriginal,
			"tipoVinculo":  string(req.TipoVinculo),
			"vinculoId":    req.VinculoID.String(),
			"mimeType":     mime,
		})
	}); err != nil {
		return nil, err
	}

	return &dominio.AnexoListado{
		ID:           id,
		NomeOriginal: req.NomeOriginal,
		MimeType:     mime,
		TamanhoBytes: tamanhoReal,
		Categoria:    req.Categoria,
		TemMiniatura: largura != nil,
		CriadoPor:    dominio.Referencia{ID: ator.UsuarioID},
		CriadoEm:     agora,
	}, nil
}

// ListarAnexos devolve os anexos de um objetivo, turma ou conteúdo (RF-ANX-03).
// turmaIDDireto é obrigatório quando tipoVinculo = VinculoConteudoAula; nos
// demais tipos é ignorado.
func (s *Servico) ListarAnexos(ctx context.Context, ator dominio.Ator, tipoVinculo dominio.TipoVinculo, vinculoID uuid.UUID, turmaIDDireto *uuid.UUID) ([]dominio.AnexoListado, error) {
	d := s.armazem.Dados()

	turmaID, _, err := resolverTurmaDoVinculo(ctx, d, tipoVinculo, vinculoID, turmaIDDireto)
	if err != nil {
		return nil, err
	}
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return nil, err
	}

	lista, err := d.ListarAnexos(ctx, string(tipoVinculo), vinculoID)
	if err != nil {
		return nil, err
	}
	if lista == nil {
		lista = []dominio.AnexoListado{}
	}
	return lista, nil
}

// AbrirAnexo confere o vínculo e abre o arquivo original (RF-ANX-04, CT-23).
func (s *Servico) AbrirAnexo(ctx context.Context, ator dominio.Ator, id uuid.UUID) (dominio.Anexo, io.ReadCloser, error) {
	d := s.armazem.Dados()

	a, err := d.BuscarAnexo(ctx, id)
	if err != nil {
		return dominio.Anexo{}, nil, err
	}
	if a == nil {
		return dominio.Anexo{}, nil, errAnexoNaoEncontrado
	}

	// CT-23: professor de outra turma → 404.
	turmaID, _, err := resolverTurmaDoVinculo(ctx, d, a.TipoVinculo, a.VinculoID, a.VinculoTurmaID)
	if err != nil {
		return dominio.Anexo{}, nil, errAnexoNaoEncontrado
	}
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		// ADR-0004: sem vínculo → 404, não 403.
		return dominio.Anexo{}, nil, errAnexoNaoEncontrado
	}

	rc, err := s.armazenamento.Abrir(ctx, id)
	if err != nil {
		return dominio.Anexo{}, nil, fmt.Errorf("abrir arquivo de anexo: %w", err)
	}
	return *a, rc, nil
}

// AbrirMiniatura confere o vínculo e abre o PNG de miniatura (RF-ANX-03).
func (s *Servico) AbrirMiniatura(ctx context.Context, ator dominio.Ator, id uuid.UUID) (io.ReadCloser, error) {
	d := s.armazem.Dados()

	a, err := d.BuscarAnexo(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, errAnexoNaoEncontrado
	}
	if a.LarguraMiniatura == nil {
		return nil, errMiniaturaNaoDisp
	}

	turmaID, _, err := resolverTurmaDoVinculo(ctx, d, a.TipoVinculo, a.VinculoID, a.VinculoTurmaID)
	if err != nil {
		return nil, errAnexoNaoEncontrado
	}
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return nil, errAnexoNaoEncontrado
	}

	rc, err := s.armazenamento.AbrirMiniatura(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("abrir miniatura: %w", err)
	}
	return rc, nil
}

// ExcluirAnexo marca o anexo como excluído (remoção lógica, RF-ANX-05, ADR-0005).
func (s *Servico) ExcluirAnexo(ctx context.Context, ator dominio.Ator, id uuid.UUID) error {
	d := s.armazem.Dados()

	a, err := d.BuscarAnexo(ctx, id)
	if err != nil {
		return err
	}
	if a == nil {
		return errAnexoNaoEncontrado
	}

	// Verificar vínculo (sem vínculo → 404).
	turmaID, _, err := resolverTurmaDoVinculo(ctx, d, a.TipoVinculo, a.VinculoID, a.VinculoTurmaID)
	if err != nil {
		return errAnexoNaoEncontrado
	}
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return errAnexoNaoEncontrado
	}

	// Pode excluir: autor, regente da turma, coordenação ou admin.
	ehAutor := a.CriadoPor == ator.UsuarioID
	podeExcluir := ehAutor ||
		ator.EhAdmin() ||
		ator.Perfil == dominio.PerfilCoordenacao ||
		acesso.Vinculo.Regente
	if !podeExcluir {
		return errSemPermissaoExcluir
	}

	return s.armazem.EmTransacao(ctx, func(tx Dados) error {
		if err := tx.MarcarExcluido(ctx, id, ator.UsuarioID); err != nil {
			return err
		}
		return auditar(ctx, tx, ator, "anexo", id, dominio.AcaoExclusao, map[string]any{
			"nomeOriginal": a.NomeOriginal,
			"tipoVinculo":  string(a.TipoVinculo),
			"vinculoId":    a.VinculoID.String(),
		}, nil)
	})
}
