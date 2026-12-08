package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
)

// rotasNotas registra os endpoints da avaliação por notas do M9a (contrato do M9,
// docs/arquitetura/marcos/m9-avaliacao-por-prova.md, seções 7 a 9). O handler só decodifica, valida o formato e
// traduz o erro: vínculo, permissão, regra e auditoria são do serviço (regra 5). O perfil vem da sessão.
func (s *Servidor) rotasNotas(r chi.Router) {
	// Modalidade por período (9.1).
	r.Get("/turmas/{id}/modalidades", s.consultarModalidades)
	r.Put("/turmas/{id}/disciplinas/{disciplinaId}/modalidades", s.alterarModalidades)

	// Instrumentos (9.3).
	r.Get("/turmas/{id}/instrumentos", s.listarInstrumentos)
	r.Post("/turmas/{id}/instrumentos", s.criarInstrumento)
	r.Post("/turmas/{id}/instrumentos/copiar", s.copiarInstrumentos)
	r.Patch("/instrumentos/{id}", s.editarInstrumento)

	// Grade e lançamento de notas (9.4).
	r.Get("/turmas/{id}/notas", s.consultarGradeNotas)
	r.Put("/notas", s.lancarNotas)

	// Exame final (M9b, 9.7).
	r.Get("/turmas/{id}/exames", s.consultarExames)
	r.Put("/exames", s.lancarExames)
}

func (s *Servidor) consultarModalidades(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, err := uuidObrigatorio(r, "disciplinaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		res, err := s.notas.ConsultarModalidades(r.Context(), ator(r), turmaID, disciplinaID)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) alterarModalidades(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, err := idDaRota(r, "disciplinaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		comCorpo(s, w, r, func(req notas.AlterarModalidadesReq) {
			res, err := s.notas.AlterarModalidades(r.Context(), ator(r), turmaID, disciplinaID, req)
			s.responder(w, r, http.StatusOK, res, err)
		})
	})
}

func (s *Servidor) listarInstrumentos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, periodoID, err := lerContextoPeriodo(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		res, err := s.notas.ListarInstrumentos(r.Context(), ator(r), turmaID, disciplinaID, periodoID, verdadeiro(r, "incluirInativos"))
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) criarInstrumento(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comCorpo(s, w, r, func(req notas.NovoInstrumentoReq) {
			res, err := s.notas.CriarInstrumento(r.Context(), ator(r), turmaID, req)
			s.responder(w, r, http.StatusCreated, res, err)
		})
	})
}

// instrumentoEditadoJSON é a resposta do PATCH: o instrumento (os mesmos campos da lista) e mediasAfetadas, no
// mesmo objeto (contrato do M9, 9.3).
type instrumentoEditadoJSON struct {
	notas.InstrumentoDTO
	MediasAfetadas bool `json:"mediasAfetadas"`
}

func (s *Servidor) editarInstrumento(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(req notas.EditarInstrumentoReq) {
			res, err := s.notas.EditarInstrumento(r.Context(), ator(r), id, req)
			if err != nil {
				escreverErro(w, r, s.log, err)
				return
			}
			s.responder(w, r, http.StatusOK, instrumentoEditadoJSON{InstrumentoDTO: res.Instrumento, MediasAfetadas: res.MediasAfetadas}, nil)
		})
	})
}

func (s *Servidor) copiarInstrumentos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comCorpo(s, w, r, func(req notas.CopiarInstrumentosReq) {
			res, err := s.notas.CopiarInstrumentos(r.Context(), ator(r), turmaID, req)
			if err != nil {
				escreverErro(w, r, s.log, err)
				return
			}
			// Na ordem da origem; a lista vazia sai como [], nunca null.
			if res == nil {
				res = []notas.InstrumentoDTO{}
			}
			s.responder(w, r, http.StatusCreated, map[string]any{"instrumentos": res}, nil)
		})
	})
}

func (s *Servidor) consultarGradeNotas(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, periodoID, err := lerContextoPeriodo(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		res, err := s.notas.ConsultarGrade(r.Context(), ator(r), turmaID, disciplinaID, periodoID)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) lancarNotas(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(req notas.LancarNotasReq) {
		res, err := s.notas.LancarNotas(r.Context(), ator(r), req)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) consultarExames(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disciplinaID, err := uuidObrigatorio(r, "disciplinaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		res, err := s.exames.Consultar(r.Context(), ator(r), turmaID, disciplinaID)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) lancarExames(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(req exame.LancarExamesReq) {
		res, err := s.exames.Lancar(r.Context(), ator(r), req)
		s.responder(w, r, http.StatusOK, res, err)
	})
}
