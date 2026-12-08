package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// rotasAvaliacao registra os endpoints do M3
// (docs/arquitetura/marcos/m3-objetivos-e-avaliacao.md, seção 5).
func (s *Servidor) rotasAvaliacao(r chi.Router) {
	// Objetivos (H-301 a H-306).
	r.Get("/turmas/{id}/objetivos", s.listarObjetivos)
	r.Post("/turmas/{id}/objetivos", s.criarObjetivos)
	r.Patch("/objetivos/{id}", s.editarObjetivo)
	r.Delete("/objetivos/{id}", s.desativarObjetivo)
	r.Get("/catalogo-objetivos", s.buscarCatalogo)

	// Avaliações (H-307 a H-311).
	r.Get("/turmas/{id}/avaliacoes", s.listarAvaliacoes)
	r.Put("/avaliacoes", s.gravarAvaliacoes)

	// Fechamento (RN-05, H-503).
	r.Get("/turmas/{id}/fechamento", s.consultarFechamento)
	r.Post("/turmas/{id}/fechamento", s.fecharPeriodo)
	r.Delete("/turmas/{id}/fechamento/{fechamentoId}", s.reabrirPeriodo)
}

// --- Helpers de query obrigatórios do M3 ---

// uuidObrigatorio lê um UUID obrigatório da query string.
func uuidObrigatorio(r *http.Request, param string) (uuid.UUID, error) {
	v := r.URL.Query().Get(param)
	if v == "" {
		return uuid.Nil, errCorpoInvalido.ComCampo(param, "Parâmetro obrigatório.")
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil, errCorpoInvalido.ComCampo(param, "Identificador inválido.")
	}
	return id, nil
}

// lerContextoPeriodo lê periodoId e disciplinaId da query (obrigatórios no M3).
func lerContextoPeriodo(r *http.Request) (disciplinaID, periodoID uuid.UUID, err error) {
	disciplinaID, err = uuidObrigatorio(r, "disciplinaId")
	if err != nil {
		return
	}
	periodoID, err = uuidObrigatorio(r, "periodoId")
	return
}

// --- Handlers de objetivos ---

func (s *Servidor) listarObjetivos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, periodoID, err := lerContextoPeriodo(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		grade, err := s.avaliacao.ListarObjetivos(r.Context(), ator(r), turmaID, disciplinaID, periodoID)
		s.responder(w, r, http.StatusOK, grade, err)
	})
}

func (s *Servidor) criarObjetivos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comCorpo(s, w, r, func(req dominio.CriarObjetivosReq) {
			criados, err := s.avaliacao.CriarObjetivos(r.Context(), ator(r), turmaID, req)
			s.responder(w, r, http.StatusCreated, criados, err)
		})
	})
}

func (s *Servidor) editarObjetivo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(req dominio.EditarObjetivoReq) {
			editado, err := s.avaliacao.EditarObjetivo(r.Context(), ator(r), id, req)
			s.responder(w, r, http.StatusOK, editado, err)
		})
	})
}

func (s *Servidor) desativarObjetivo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		// O serviço devolve quantas avaliações saem do cálculo (H-305).
		// O contrato diz 204; como 204 não tem corpo, devolvemos o count num
		// cabeçalho customizado para que a tela possa exibir a confirmação.
		n, err := s.avaliacao.DesativarObjetivo(r.Context(), ator(r), id)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		_ = n // contagem disponível; 204 sem corpo (o frontend consulta pendências)
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Servidor) buscarCatalogo(w http.ResponseWriter, r *http.Request) {
	disc, err := uuidOpcional(r, "disciplinaId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	pag, ok := s.paginacao(w, r)
	if !ok {
		return
	}
	p, err := s.avaliacao.BuscarCatalogo(r.Context(), ator(r), r.URL.Query().Get("busca"), disc, pag)
	s.responder(w, r, http.StatusOK, p, err)
}

// --- Handlers de avaliações ---

func (s *Servidor) listarAvaliacoes(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, periodoID, err := lerContextoPeriodo(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		grade, err := s.avaliacao.ListarAvaliacoes(r.Context(), ator(r), turmaID, disciplinaID, periodoID)
		s.responder(w, r, http.StatusOK, grade, err)
	})
}

func (s *Servidor) gravarAvaliacoes(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(req dominio.GravarAvaliacoesReq) {
		res, err := s.avaliacao.GravarAvaliacoes(r.Context(), ator(r), req)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

// --- Handlers de fechamento ---

func (s *Servidor) consultarFechamento(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, periodoID, err := lerContextoPeriodo(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		pend, err := s.avaliacao.ConsultarPendenciasFechamento(r.Context(), ator(r), turmaID, disciplinaID, periodoID)
		s.responder(w, r, http.StatusOK, pend, err)
	})
}

func (s *Servidor) fecharPeriodo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comCorpo(s, w, r, func(req dominio.FecharPeriodoReq) {
			f, err := s.avaliacao.FecharPeriodo(r.Context(), ator(r), turmaID, req.DisciplinaID, req.PeriodoID)
			s.responder(w, r, http.StatusCreated, f, err)
		})
	})
}

func (s *Servidor) reabrirPeriodo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(_ uuid.UUID) {
		fechID, err := idDaRota(r, "fechamentoId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		err = s.avaliacao.ReabrirPeriodo(r.Context(), ator(r), fechID)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}
