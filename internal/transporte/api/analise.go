package api

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/servico/analise"
	"alcance/internal/servico/calculo"
)

// alertas retorna os alertas ativos para uma turma (GET /turmas/{id}/alertas).
func (s *Servidor) alertas(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		res, err := s.analise.ListarAlertas(r.Context(), turmaID, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, alertasParaJSON(res))
	})
}

// alertasRespJSON é a resposta de GET /turmas/{id}/alertas. frequenciaEmRiscoForaDaLista é sempre inteiro (0 quando
// o corte em 5 não esconde ninguém) (D-79 C).
type alertasRespJSON struct {
	Alertas                      []alertaJSON `json:"alertas"`
	FrequenciaEmRiscoForaDaLista int          `json:"frequenciaEmRiscoForaDaLista"`
}

// alertaJSON: aluno e frequencia só vêm preenchidos no tipo frequencia_em_risco e vão null nos demais. A frequência
// segue o padrão da API, texto decimal com as casas de calculo.CasasFrequencia.
type alertaJSON struct {
	Tipo       string           `json:"tipo"`
	Severidade string           `json:"severidade"`
	Descricao  string           `json:"descricao"`
	LinkAcao   string           `json:"linkAcao"`
	Aluno      *alunoAlertaJSON `json:"aluno"`
	Frequencia *string          `json:"frequencia"`
}

type alunoAlertaJSON struct {
	ID     uuid.UUID `json:"id"`
	Numero int       `json:"numero"`
	Nome   string    `json:"nome"`
}

func alertasParaJSON(res analise.ResultadoAlertas) alertasRespJSON {
	alertasJ := make([]alertaJSON, 0, len(res.Alertas))
	for _, a := range res.Alertas {
		j := alertaJSON{Tipo: a.Tipo, Severidade: a.Severidade, Descricao: a.Descricao, LinkAcao: a.LinkAcao}
		if a.Aluno != nil {
			j.Aluno = &alunoAlertaJSON{ID: a.Aluno.ID, Numero: a.Aluno.Numero, Nome: a.Aluno.Nome}
		}
		if a.Frequencia != nil {
			f := a.Frequencia.StringFixed(calculo.CasasFrequencia)
			j.Frequencia = &f
		}
		alertasJ = append(alertasJ, j)
	}
	return alertasRespJSON{Alertas: alertasJ, FrequenciaEmRiscoForaDaLista: res.FrequenciaEmRiscoForaDaLista}
}

// analiseMatriz retorna G3: mapa de calor objetivo × aluno (GET /analise/matriz).
func (s *Servidor) analiseMatriz(w http.ResponseWriter, r *http.Request) {
	turmaID, err := uuidObrigatorio(r, "turmaId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	disciplinaID, err := uuidObrigatorio(r, "disciplinaId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	periodoID, err := uuidObrigatorio(r, "periodoId")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}

	matriz, err := s.analise.MatrizObjetivoAluno(r.Context(), turmaID, disciplinaID, periodoID, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, matrizParaJSON(matriz))
}

type objetivoG3JSON struct {
	ID         uuid.UUID `json:"id"`
	Descricao  string    `json:"descricao"`
	Referencia string    `json:"referencia,omitempty"`
	Ordem      int       `json:"ordem"`
}
type alunoG3JSON struct {
	ID     uuid.UUID `json:"id"`
	Numero int       `json:"numero"`
	Nome   string    `json:"nome"`
}
type celulaG3JSON struct {
	ObjetivoTurmaID uuid.UUID        `json:"objetivoTurmaId"`
	AlunoID         uuid.UUID        `json:"alunoId"`
	Estado          string           `json:"estado"`
	TaxaExito       *decimal.Decimal `json:"taxaExito"`
}
type matrizRespJSON struct {
	PeriodoNumero int `json:"periodoNumero"`
	// Modalidade do período da disciplina (M9a): em "notas" a matriz vem vazia e a tela diz que não se aplica.
	Modalidade string           `json:"modalidade"`
	Disciplina string           `json:"disciplina"`
	Objetivos  []objetivoG3JSON `json:"objetivos"`
	Alunos     []alunoG3JSON    `json:"alunos"`
	Celulas    []celulaG3JSON   `json:"celulas"`
}

func matrizParaJSON(m analise.MatrizG3) matrizRespJSON {
	objs := make([]objetivoG3JSON, 0, len(m.Objetivos))
	for _, o := range m.Objetivos {
		objs = append(objs, objetivoG3JSON{ID: o.ID, Descricao: o.Descricao, Referencia: o.Referencia, Ordem: o.Ordem})
	}
	alunos := make([]alunoG3JSON, 0, len(m.Alunos))
	for _, a := range m.Alunos {
		alunos = append(alunos, alunoG3JSON{ID: a.ID, Numero: a.Numero, Nome: a.Nome})
	}
	cels := make([]celulaG3JSON, 0, len(m.Celulas))
	for _, c := range m.Celulas {
		cels = append(cels, celulaG3JSON{
			ObjetivoTurmaID: c.ObjetivoTurmaID,
			AlunoID:         c.AlunoID,
			Estado:          c.Estado,
			TaxaExito:       c.TaxaExito,
		})
	}
	return matrizRespJSON{
		PeriodoNumero: m.PeriodoNumero,
		Modalidade:    m.Modalidade,
		Disciplina:    m.Disciplina,
		Objetivos:     objs,
		Alunos:        alunos,
		Celulas:       cels,
	}
}

// analiseCobertura retorna G6: cobertura por disciplina (GET /analise/cobertura).
func (s *Servidor) analiseCobertura(w http.ResponseWriter, r *http.Request) {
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

	coberturas, err := s.analise.CoberturasPorDisciplina(r.Context(), turmaID, periodoID, ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}

	type coberturaJSON struct {
		DisciplinaID   uuid.UUID        `json:"disciplinaId"`
		DisciplinaNome string           `json:"disciplinaNome"`
		Modalidade     string           `json:"modalidade"`
		Avaliados      int              `json:"avaliados"`
		Cadastrados    int              `json:"cadastrados"`
		Cobertura      *decimal.Decimal `json:"cobertura"`
	}
	type resposta struct {
		PeriodoNumero int             `json:"periodoNumero"`
		Coberturas    []coberturaJSON `json:"coberturas"`
	}

	periodoNum := 0
	cobs := make([]coberturaJSON, 0, len(coberturas))
	for _, c := range coberturas {
		periodoNum = c.PeriodoNumero
		cobs = append(cobs, coberturaJSON{
			DisciplinaID:   c.DisciplinaID,
			DisciplinaNome: c.DisciplinaNome,
			Modalidade:     c.Modalidade,
			Avaliados:      c.Avaliados,
			Cadastrados:    c.Cadastrados,
			Cobertura:      c.Cobertura,
		})
	}
	escreverJSON(w, http.StatusOK, resposta{PeriodoNumero: periodoNum, Coberturas: cobs})
}
