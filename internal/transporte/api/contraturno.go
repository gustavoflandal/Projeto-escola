package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/contraturno"
)

// rotasContraturno registra os endpoints do marco M3b (contraturno).
func (s *Servidor) rotasContraturno(r chi.Router) {
	// Atividades
	r.Get("/contraturno/atividades", s.listarAtividades)
	r.Post("/contraturno/atividades", s.criarAtividade)
	r.Get("/contraturno/atividades/{id}", s.buscarAtividade)
	r.Delete("/contraturno/atividades/{id}", s.desativarAtividade)
	r.Patch("/contraturno/atividades/{id}/reativar", s.reativarAtividade)
	r.Delete("/contraturno/atividades/{id}/permanente", s.excluirAtividade)

	// Participantes de uma atividade
	r.Get("/contraturno/atividades/{id}/participantes", s.listarParticipantes)

	// Encontros e presença
	r.Get("/contraturno/atividades/{id}/encontros", s.listarEncontros)
	r.Get("/contraturno/atividades/{id}/encontros/{encontroId}", s.listarPresencas)
	r.Put("/contraturno/atividades/{id}/encontros/{data}/presencas", s.gravarPresencas)

	// Matrículas
	r.Get("/contraturno/matriculas", s.listarMatriculas)
	r.Post("/contraturno/matriculas", s.criarMatricula)
	r.Delete("/contraturno/matriculas/{id}", s.encerrarMatricula)

	// Inscrições
	r.Post("/contraturno/inscricoes", s.criarInscricao)
	r.Delete("/contraturno/inscricoes/{id}", s.encerrarInscricao)
}

// --- Atividades ---

func (s *Servidor) listarAtividades(w http.ResponseWriter, r *http.Request) {
	lista, err := s.contraturno.ListarAtividades(r.Context(), ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"atividades": lista})
}

func (s *Servidor) criarAtividade(w http.ResponseWriter, r *http.Request) {
	var req dominio.CriarAtividadeReq
	if err := decodificar(w, r, &req); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	criada, err := s.contraturno.CriarAtividade(r.Context(), req, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusCreated, criada)
}

func (s *Servidor) buscarAtividade(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		a, err := s.contraturno.BuscarAtividade(r.Context(), id, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, a)
	})
}

func (s *Servidor) desativarAtividade(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		if err := s.contraturno.DesativarAtividade(r.Context(), id, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

func (s *Servidor) reativarAtividade(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		if err := s.contraturno.ReativarAtividade(r.Context(), id, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

func (s *Servidor) excluirAtividade(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		if err := s.contraturno.ExcluirAtividade(r.Context(), id, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

func (s *Servidor) listarParticipantes(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		alunos, err := s.contraturno.ParticipantesAtividade(r.Context(), id, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		// Instrutor recebe apenas id/numero/nome (sem contatos, D-30).
		type alunoPublico struct {
			ID     uuid.UUID `json:"id"`
			Numero int       `json:"numero"`
			Nome   string    `json:"nome"`
		}
		pub := make([]alunoPublico, len(alunos))
		for i, a := range alunos {
			pub[i] = alunoPublico{ID: a.ID, Numero: a.Numero, Nome: a.Nome}
		}
		escreverJSON(w, http.StatusOK, map[string]any{"participantes": pub})
	})
}

// --- Encontros e presença ---

func (s *Servidor) listarEncontros(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		encontros, err := s.contraturno.ListarEncontros(r.Context(), id, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"encontros": encontros})
	})
}

func (s *Servidor) listarPresencas(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(atividadeID uuid.UUID) {
		encontroID, err := idDaRota(r, "encontroId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		presencas, err := s.contraturno.ListarPresencas(r.Context(), atividadeID, encontroID, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{"presencas": presencas})
	})
}

func (s *Servidor) gravarPresencas(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(atividadeID uuid.UUID) {
		data := chi.URLParam(r, "data")
		var req dominio.GradePresencaReq
		if err := decodificar(w, r, &req); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		if err := s.contraturno.GravarPresencas(r.Context(), atividadeID, data, req, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

// --- Matrículas ---

func (s *Servidor) listarMatriculas(w http.ResponseWriter, r *http.Request) {
	lista, err := s.contraturno.ListarMatriculas(r.Context(), ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"matriculas": lista})
}

func (s *Servidor) criarMatricula(w http.ResponseWriter, r *http.Request) {
	var req dominio.CriarMatriculaReq
	if err := decodificar(w, r, &req); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	criada, err := s.contraturno.CriarMatricula(r.Context(), req, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusCreated, criada)
}

func (s *Servidor) encerrarMatricula(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		if err := s.contraturno.EncerrarMatricula(r.Context(), id, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

// --- Inscrições ---

func (s *Servidor) criarInscricao(w http.ResponseWriter, r *http.Request) {
	var req dominio.CriarInscricaoReq
	if err := decodificar(w, r, &req); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	criada, err := s.contraturno.CriarInscricao(r.Context(), req, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusCreated, criada)
}

func (s *Servidor) encerrarInscricao(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		if err := s.contraturno.EncerrarInscricao(r.Context(), id, ator(r)); err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusNoContent, nil)
	})
}

// Garante que contraturno.Servico implementa a interface esperada pelo compilador.
var _ *contraturno.Servico = (*contraturno.Servico)(nil)
