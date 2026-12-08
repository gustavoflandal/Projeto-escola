package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	painelsvc "alcance/internal/servico/painel"
)

// rotasPainel registra os endpoints do painel de performance (M7a).
func (s *Servidor) rotasPainel(r chi.Router) {
	r.Get("/painel/turmas", s.painelTurmas)
	r.Get("/painel/periodos", s.painelPeriodos)
	r.Get("/painel/resumo", s.painelResumo)
}

// painelTurmas lista as turmas acessíveis ao ator (GET /painel/turmas).
func (s *Servidor) painelTurmas(w http.ResponseWriter, r *http.Request) {
	turmas, err := s.painel.TurmasDisponiveis(r.Context(), ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	type turmaJSON struct {
		ID   uuid.UUID `json:"id"`
		Nome string    `json:"nome"`
	}
	lista := make([]turmaJSON, 0, len(turmas))
	for _, t := range turmas {
		lista = append(lista, turmaJSON{ID: t.ID, Nome: t.Nome})
	}
	escreverJSON(w, http.StatusOK, map[string]any{"turmas": lista})
}

// painelPeriodos lista os períodos (GET /painel/periodos?turmaId=). Com turmaId,
// devolve os do ano letivo da turma; sem ele, os do ano mais recente.
func (s *Servidor) painelPeriodos(w http.ResponseWriter, r *http.Request) {
	var turmaID *uuid.UUID
	if r.URL.Query().Get("turmaId") != "" {
		id, err := uuidObrigatorio(r, "turmaId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		turmaID = &id
	}
	periodos, err := s.painel.PeriodosDisponiveis(r.Context(), ator(r), turmaID)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	type periodoJSON struct {
		ID     uuid.UUID `json:"id"`
		Numero int       `json:"numero"`
	}
	lista := make([]periodoJSON, 0, len(periodos))
	for _, b := range periodos {
		lista = append(lista, periodoJSON{ID: b.ID, Numero: b.Numero})
	}
	escreverJSON(w, http.StatusOK, map[string]any{"periodos": lista})
}

// painelResumo devolve o painel inteiro numa requisição (GET /painel/resumo?turmaId=&periodoId=).
func (s *Servidor) painelResumo(w http.ResponseWriter, r *http.Request) {
	turmaID, err := uuidObrigatorio(r, "turmaId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	periodoID, err := uuidObrigatorio(r, "periodoId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	res, err := s.painel.Resumo(r.Context(), turmaID, periodoID, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, resumoParaJSON(res))
}

type resumoJSON struct {
	Turma struct {
		ID   uuid.UUID `json:"id"`
		Nome string    `json:"nome"`
	} `json:"turma"`
	Periodo struct {
		ID     uuid.UUID `json:"id"`
		Numero int       `json:"numero"`
		Aberto bool      `json:"aberto"`
	} `json:"periodo"`
	Escala struct {
		Minima        decimal.Decimal `json:"minima"`
		Maxima        decimal.Decimal `json:"maxima"`
		CasasDecimais int32           `json:"casasDecimais"`
		NotaMinima    decimal.Decimal `json:"notaMinima"`
	} `json:"escala"`
	Situacao struct {
		Total      int `json:"total"`
		EmCurso    int `json:"emCurso"`
		Aprovados  int `json:"aprovados"`
		Reprovados int `json:"reprovados"`
		SemDados   int `json:"semDados"`
	} `json:"situacao"`
	Frequencia struct {
		Percentual   *decimal.Decimal `json:"percentual"`
		Presencas    int              `json:"presencas"`
		Dias         int              `json:"dias"`
		Faltas       int              `json:"faltas"`
		Justificadas int              `json:"justificadas"`
	} `json:"frequencia"`
	Objetivos struct {
		Atingidos    int `json:"atingidos"`
		NaoAtingidos int `json:"naoAtingidos"`
		NaoAvaliados int `json:"naoAvaliados"`
	} `json:"objetivos"`
	Disciplinas []disciplinaMediaJSON `json:"disciplinas"`
	Evolucao    []evolucaoJSON        `json:"evolucao"`
	Alunos      []alunoPainelJSON     `json:"alunos"`
	// Perfil é o perfil efetivo atual da turma (contrato do M8, 10.7).
	Perfil dominio.PerfilResumo `json:"perfil"`
}

type disciplinaMediaJSON struct {
	ID      uuid.UUID        `json:"id"`
	Nome    string           `json:"nome"`
	Media   *decimal.Decimal `json:"media"`
	Parcial bool             `json:"parcial"`
}

type evolucaoDisciplinaJSON struct {
	ID      uuid.UUID        `json:"id"`
	Media   *decimal.Decimal `json:"media"`
	Parcial bool             `json:"parcial"`
}

type evolucaoJSON struct {
	PeriodoNumero int                      `json:"periodoNumero"`
	Aberto        bool                     `json:"aberto"`
	Disciplinas   []evolucaoDisciplinaJSON `json:"disciplinas"`
}

type alunoPainelJSON struct {
	ID         uuid.UUID        `json:"id"`
	Numero     int              `json:"numero"`
	Nome       string           `json:"nome"`
	Frequencia *decimal.Decimal `json:"frequencia"`
	Cobertura  struct {
		Avaliados   int `json:"avaliados"`
		Cadastrados int `json:"cadastrados"`
	} `json:"cobertura"`
	DisciplinasAbaixo int    `json:"disciplinasAbaixo"`
	Situacao          string `json:"situacao"`
	ReprovadoEm       int    `json:"reprovadoEm"`
	TotalDisciplinas  int    `json:"totalDisciplinas"`
}

func resumoParaJSON(r painelsvc.Resumo) resumoJSON {
	var j resumoJSON
	j.Perfil = r.Perfil
	j.Turma.ID, j.Turma.Nome = r.Turma.ID, r.Turma.Nome
	j.Periodo.ID, j.Periodo.Numero, j.Periodo.Aberto = r.Periodo.ID, r.Periodo.Numero, r.Periodo.Aberto
	j.Escala.Minima, j.Escala.Maxima, j.Escala.NotaMinima = r.Escala.Minima, r.Escala.Maxima, r.Escala.NotaMinima
	j.Escala.CasasDecimais = r.Escala.CasasDecimais
	j.Situacao.Total, j.Situacao.EmCurso, j.Situacao.Aprovados = r.Situacao.Total, r.Situacao.EmCurso, r.Situacao.Aprovados
	j.Situacao.Reprovados, j.Situacao.SemDados = r.Situacao.Reprovados, r.Situacao.SemDados
	j.Frequencia.Percentual, j.Frequencia.Presencas, j.Frequencia.Dias = r.Frequencia.Percentual, r.Frequencia.Presencas, r.Frequencia.Dias
	j.Frequencia.Faltas, j.Frequencia.Justificadas = r.Frequencia.Faltas, r.Frequencia.Justificadas
	j.Objetivos.Atingidos, j.Objetivos.NaoAtingidos, j.Objetivos.NaoAvaliados = r.Objetivos.Atingidos, r.Objetivos.NaoAtingidos, r.Objetivos.NaoAvaliados

	j.Disciplinas = make([]disciplinaMediaJSON, 0, len(r.Disciplinas))
	for _, d := range r.Disciplinas {
		j.Disciplinas = append(j.Disciplinas, disciplinaMediaJSON{ID: d.ID, Nome: d.Nome, Media: d.Media, Parcial: d.Parcial})
	}
	j.Evolucao = make([]evolucaoJSON, 0, len(r.Evolucao))
	for _, e := range r.Evolucao {
		ds := make([]evolucaoDisciplinaJSON, 0, len(e.Disciplinas))
		for _, d := range e.Disciplinas {
			ds = append(ds, evolucaoDisciplinaJSON{ID: d.ID, Media: d.Media, Parcial: d.Parcial})
		}
		j.Evolucao = append(j.Evolucao, evolucaoJSON{PeriodoNumero: e.PeriodoNumero, Aberto: e.Aberto, Disciplinas: ds})
	}
	j.Alunos = make([]alunoPainelJSON, 0, len(r.Alunos))
	for _, a := range r.Alunos {
		aj := alunoPainelJSON{
			ID: a.ID, Numero: a.Numero, Nome: a.Nome, Frequencia: a.Frequencia,
			DisciplinasAbaixo: a.DisciplinasAbaixo, Situacao: string(a.Situacao),
			ReprovadoEm: a.ReprovadoEm, TotalDisciplinas: a.TotalDisciplinas,
		}
		aj.Cobertura.Avaliados, aj.Cobertura.Cadastrados = a.Cobertura.Avaliados, a.Cobertura.Cadastrados
		j.Alunos = append(j.Alunos, aj)
	}
	return j
}
