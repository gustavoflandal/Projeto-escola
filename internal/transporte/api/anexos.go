package api

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/anexos"
)

// rotasAnexos registra os endpoints do M4 e do suporte a conteúdo diário
// (docs/arquitetura/marcos/m4-anexos.md, seção 5).
func (s *Servidor) rotasAnexos(r chi.Router) {
	// Upload e listagem por objetivo.
	r.Post("/objetivos/{id}/anexos", s.uploadAnexoObjetivo)
	r.Get("/objetivos/{id}/anexos", s.listarAnexosObjetivo)

	// Upload e listagem por turma.
	r.Post("/turmas/{id}/anexos", s.uploadAnexoTurma)
	r.Get("/turmas/{id}/anexos", s.listarAnexosTurma)

	// Upload e listagem por conteúdo diário (tipo_vinculo = 'conteudo_aula').
	// O vinculo_id é derivado deterministicamente de (turmaId, data, ordem).
	r.Post("/turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos", s.uploadAnexoConteudo)
	r.Get("/turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos", s.listarAnexosConteudo)

	// Conteúdo e miniatura (autenticados; arquivo nunca servido por URL direta).
	r.Get("/anexos/{id}/conteudo", s.servirConteudo)
	r.Get("/anexos/{id}/miniatura", s.servirMiniatura)

	// Exclusão lógica.
	r.Delete("/anexos/{id}", s.excluirAnexo)
}

// vinculoConteudoID calcula o UUID determinístico que identifica o conjunto de
// anexos de um registro de conteúdo diário (turma + data + ordem da aula).
// Delega a dominio.VinculoConteudoID para garantir consistência com outras camadas.
func vinculoConteudoID(turmaID uuid.UUID, data string, ordem int) uuid.UUID {
	return dominio.VinculoConteudoID(turmaID, data, ordem)
}

// --- Handlers ---

func (s *Servidor) uploadAnexoObjetivo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		s.processarUpload(w, r, dominio.VinculoObjetivoTurma, id)
	})
}

func (s *Servidor) uploadAnexoTurma(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		s.processarUpload(w, r, dominio.VinculoAnexoTurma, id)
	})
}

// processarUpload lê o multipart e delega ao serviço.
func (s *Servidor) processarUpload(w http.ResponseWriter, r *http.Request, tv dominio.TipoVinculo, vinculoID uuid.UUID) {
	// 32 MB de buffer em memória; o restante vai para disco temporário.
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("arquivo", "Formulário multipart inválido."))
		return
	}

	file, header, err := r.FormFile("arquivo")
	if err != nil {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("arquivo", "Campo 'arquivo' obrigatório."))
		return
	}
	defer file.Close()

	cat := dominio.CategoriaAnexo(r.FormValue("categoria"))
	if cat == "" {
		cat = dominio.CategoriaEvidencia
	}

	req := anexos.UploadReq{
		TipoVinculo:  tv,
		VinculoID:    vinculoID,
		Categoria:    cat,
		NomeOriginal: header.Filename,
		Conteudo:     file,
		TamanhoBytes: header.Size,
	}

	res, err := s.anexos.UploadAnexo(r.Context(), ator(r), req)
	s.responder(w, r, http.StatusCreated, res, err)
}

func (s *Servidor) listarAnexosObjetivo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		lista, err := s.anexos.ListarAnexos(r.Context(), ator(r), dominio.VinculoObjetivoTurma, id, nil)
		s.responder(w, r, http.StatusOK, map[string]any{"anexos": lista}, err)
	})
}

func (s *Servidor) listarAnexosTurma(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		lista, err := s.anexos.ListarAnexos(r.Context(), ator(r), dominio.VinculoAnexoTurma, id, nil)
		s.responder(w, r, http.StatusOK, map[string]any{"anexos": lista}, err)
	})
}

// comConteudoParams extrai turmaId, data e ordem da URL e chama fn.
func (s *Servidor) comConteudoParams(w http.ResponseWriter, r *http.Request, fn func(turmaID uuid.UUID, data string, ordem int)) {
	turmaID, err := uuid.Parse(chi.URLParam(r, "turmaId"))
	if err != nil {
		escreverErro(w, r, s.log, errNaoEncontrado)
		return
	}
	data := chi.URLParam(r, "data")
	if _, parseErr := dominio.LerData(data); parseErr != nil {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("data", "Use o formato AAAA-MM-DD."))
		return
	}
	ordemStr := chi.URLParam(r, "ordem")
	ordem, err := strconv.Atoi(ordemStr)
	if err != nil || ordem < 1 || ordem > dominio.MaxAulasPorDia {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("ordem", "Informe a ordem de 1 a "+strconv.Itoa(dominio.MaxAulasPorDia)+"."))
		return
	}
	fn(turmaID, data, ordem)
}

func (s *Servidor) uploadAnexoConteudo(w http.ResponseWriter, r *http.Request) {
	s.comConteudoParams(w, r, func(turmaID uuid.UUID, data string, ordem int) {
		vinculoID := vinculoConteudoID(turmaID, data, ordem)
		s.processarUploadConteudo(w, r, turmaID, vinculoID)
	})
}

func (s *Servidor) processarUploadConteudo(w http.ResponseWriter, r *http.Request, turmaID, vinculoID uuid.UUID) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("arquivo", "Formulário multipart inválido."))
		return
	}

	file, header, err := r.FormFile("arquivo")
	if err != nil {
		escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("arquivo", "Campo 'arquivo' obrigatório."))
		return
	}
	defer file.Close()

	cat := dominio.CategoriaAnexo(r.FormValue("categoria"))
	if cat == "" {
		cat = dominio.CategoriaEvidencia
	}

	req := anexos.UploadReq{
		TipoVinculo:   dominio.VinculoConteudoAula,
		VinculoID:     vinculoID,
		TurmaIDDireto: &turmaID,
		Categoria:     cat,
		NomeOriginal:  header.Filename,
		Conteudo:      file,
		TamanhoBytes:  header.Size,
	}

	res, err := s.anexos.UploadAnexo(r.Context(), ator(r), req)
	s.responder(w, r, http.StatusCreated, res, err)
}

func (s *Servidor) listarAnexosConteudo(w http.ResponseWriter, r *http.Request) {
	s.comConteudoParams(w, r, func(turmaID uuid.UUID, data string, ordem int) {
		vinculoID := vinculoConteudoID(turmaID, data, ordem)
		lista, err := s.anexos.ListarAnexos(r.Context(), ator(r), dominio.VinculoConteudoAula, vinculoID, &turmaID)
		s.responder(w, r, http.StatusOK, map[string]any{"anexos": lista}, err)
	})
}

func (s *Servidor) servirConteudo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		a, rc, err := s.anexos.AbrirAnexo(r.Context(), ator(r), id)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		defer rc.Close()
		h := w.Header()
		h.Set("Content-Type", a.MimeType)
		h.Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, a.NomeOriginal))
		h.Set("Cache-Control", "private, max-age=3600")
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, rc); err != nil {
			s.log.WarnContext(r.Context(), "erro ao servir conteúdo de anexo", "id", id, "erro", err)
		}
	})
}

func (s *Servidor) servirMiniatura(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		rc, err := s.anexos.AbrirMiniatura(r.Context(), ator(r), id)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		defer rc.Close()
		h := w.Header()
		h.Set("Content-Type", "image/png")
		h.Set("Cache-Control", "private, max-age=3600")
		w.WriteHeader(http.StatusOK)
		if _, err := io.Copy(w, rc); err != nil {
			s.log.WarnContext(r.Context(), "erro ao servir miniatura", "id", id, "erro", err)
		}
	})
}

func (s *Servidor) excluirAnexo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		err := s.anexos.ExcluirAnexo(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}
