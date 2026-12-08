package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/diario"
)

// Rotas do diário de classe (marco M2, docs/arquitetura/marcos/m2-chamada-e-conteudo.md).
func (s *Servidor) rotasDiario(r chi.Router) {
	r.Get("/turmas/{id}/chamada", s.gradeMensal)
	r.Get("/turmas/{id}/chamada/{data}", s.lerChamada)
	r.Put("/turmas/{id}/chamada/{data}", s.gravarChamada)
	r.Post("/turmas/{id}/chamada/{data}/aulas-extras", s.criarAulaExtra)
	r.Delete("/turmas/{id}/chamada/{data}/aulas/{ordem}", s.removerAulaExtra)

	r.Get("/turmas/{id}/conteudos", s.listarConteudos)
	r.Put("/turmas/{id}/conteudos/{data}", s.gravarConteudo)
	r.Patch("/turmas/{id}/conteudos/{data}/{ordem}/aplicar", s.aplicarConteudo)

	r.Get("/turmas/{id}/grade-horaria", s.lerGradeHoraria)
	r.Put("/turmas/{id}/grade-horaria", s.gravarGradeHoraria)

	r.Get("/painel/pendencias", s.pendencias)
}

// dataDaRota lê a data AAAA-MM-DD do caminho.
func dataDaRota(r *http.Request) (dominio.Data, error) {
	d, err := dominio.LerData(chi.URLParam(r, "data"))
	if err != nil {
		return d, errCorpoInvalido.ComCampo("data", "Use o formato AAAA-MM-DD.")
	}
	return d, nil
}

// aulaDaConsulta lê ?aula= (padrão 1, a aula do dia na turma com regente).
func aulaDaConsulta(r *http.Request) (int, error) {
	v := r.URL.Query().Get("aula")
	if v == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > dominio.MaxAulasPorDia {
		return 0, errCorpoInvalido.ComCampo("aula", "Informe a aula de 1 a "+strconv.Itoa(dominio.MaxAulasPorDia)+".")
	}
	return n, nil
}

// uuidOpcional lê um identificador opcional da consulta.
func uuidOpcional(r *http.Request, param string) (*uuid.UUID, error) {
	v := r.URL.Query().Get(param)
	if v == "" {
		return nil, nil
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return nil, errCorpoInvalido.ComCampo(param, "Identificador inválido.")
	}
	return &id, nil
}

// comTurmaEData lê a turma e a data do caminho e a aula da consulta.
func (s *Servidor) comTurmaEData(w http.ResponseWriter, r *http.Request, fn func(turmaID uuid.UUID, data dominio.Data, aula int)) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		data, err := dataDaRota(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		aula, err := aulaDaConsulta(r)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		fn(turmaID, data, aula)
	})
}

func (s *Servidor) lerChamada(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, _ int) {
		dia, err := s.diario.Dia(r.Context(), ator(r), turmaID, data)
		s.responder(w, r, http.StatusOK, dia, err)
	})
}

func (s *Servidor) gravarChamada(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, aula int) {
		comCorpo(s, w, r, func(c struct {
			Marcacoes []diario.MarcacaoNova `json:"marcacoes"`
		}) {
			res, err := s.diario.GravarChamada(r.Context(), ator(r), turmaID, data, aula, c.Marcacoes)
			s.responder(w, r, http.StatusOK, res, err)
		})
	})
}

func (s *Servidor) criarAulaExtra(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, _ int) {
		comCorpo(s, w, r, func(c struct {
			DisciplinaID uuid.UUID `json:"disciplinaId"`
		}) {
			a, err := s.diario.CriarAulaExtra(r.Context(), ator(r), turmaID, data, c.DisciplinaID)
			s.responder(w, r, http.StatusCreated, a, err)
		})
	})
}

func (s *Servidor) removerAulaExtra(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, _ int) {
		ordem, err := strconv.Atoi(chi.URLParam(r, "ordem"))
		if err != nil || ordem < 1 || ordem > dominio.MaxAulasPorDia {
			escreverErro(w, r, s.log, errNaoEncontrado)
			return
		}
		err = s.diario.RemoverAulaExtra(r.Context(), ator(r), turmaID, data, ordem)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}

func (s *Servidor) gradeMensal(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disc, err := uuidOpcional(r, "disciplinaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		g, err := s.diario.GradeMensal(r.Context(), ator(r), turmaID, r.URL.Query().Get("mes"), disc)
		s.responder(w, r, http.StatusOK, g, err)
	})
}

func (s *Servidor) listarConteudos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		disc, err := uuidOpcional(r, "disciplinaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		periodo := 0
		if v := r.URL.Query().Get("periodo"); v != "" {
			if periodo, err = strconv.Atoi(v); err != nil {
				escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("periodo", "Use um bimestre de 1 a 4."))
				return
			}
		}
		l, err := s.diario.Conteudos(r.Context(), ator(r), turmaID, periodo, r.URL.Query().Get("busca"), disc)
		s.responder(w, r, http.StatusOK, l, err)
	})
}

func (s *Servidor) gravarConteudo(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, aula int) {
		comCorpo(s, w, r, func(c diario.NovoConteudo) {
			res, err := s.diario.GravarConteudo(r.Context(), ator(r), turmaID, data, aula, c)
			s.responder(w, r, http.StatusOK, res, err)
		})
	})
}

func (s *Servidor) aplicarConteudo(w http.ResponseWriter, r *http.Request) {
	s.comTurmaEData(w, r, func(turmaID uuid.UUID, data dominio.Data, _ int) {
		ordem, err := strconv.Atoi(chi.URLParam(r, "ordem"))
		if err != nil || ordem < 1 || ordem > dominio.MaxAulasPorDia {
			escreverErro(w, r, s.log, errNaoEncontrado)
			return
		}
		err = s.diario.AplicarConteudo(r.Context(), ator(r), turmaID, data, ordem)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}

func (s *Servidor) lerGradeHoraria(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		var data *dominio.Data
		if v := r.URL.Query().Get("data"); v != "" {
			d, err := dominio.LerData(v)
			if err != nil {
				escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("data", "Use o formato AAAA-MM-DD."))
				return
			}
			data = &d
		}
		g, err := s.diario.GradeHoraria(r.Context(), ator(r), turmaID, data)
		s.responder(w, r, http.StatusOK, g, err)
	})
}

func (s *Servidor) gravarGradeHoraria(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comCorpo(s, w, r, func(c diario.NovaGrade) {
			g, err := s.diario.SalvarGradeHoraria(r.Context(), ator(r), turmaID, c)
			s.responder(w, r, http.StatusOK, g, err)
		})
	})
}

func (s *Servidor) pendencias(w http.ResponseWriter, r *http.Request) {
	pag, ok := s.paginacao(w, r)
	if !ok {
		return
	}
	p, err := s.diario.Pendencias(r.Context(), ator(r), pag)
	s.responder(w, r, http.StatusOK, p, err)
}
