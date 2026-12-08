package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/perfilavaliacao"
)

// rotasPerfil registra os endpoints do marco M8 (docs/arquitetura/marcos/m8-perfil-de-avaliacao.md,
// seção 10): o perfil de avaliação do ano, a lista de modelos e o ajuste da nota final. Os handlers só
// decodificam, chamam o serviço e serializam: a autorização e as regras ficam nos serviços (o perfil
// do usuário vem da sessão, nunca do corpo).
func (s *Servidor) rotasPerfil(r chi.Router) {
	r.Get("/modelos-perfil-avaliacao", s.listarModelos)
	r.Get("/anos-letivos/{id}/perfil-avaliacao", s.lerPerfilAvaliacao)
	r.Put("/anos-letivos/{id}/perfil-avaliacao", s.gravarPerfilAvaliacao)

	const ajuste = "/turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final"
	r.Put(ajuste, s.ajustarNotaFinal)
	r.Delete(ajuste, s.retirarAjusteNotaFinal)
}

// GET /modelos-perfil-avaliacao (10.1).
func (s *Servidor) listarModelos(w http.ResponseWriter, r *http.Request) {
	ms, err := s.perfil.Modelos(r.Context(), ator(r))
	s.responder(w, r, http.StatusOK, ms, err)
}

// GET /anos-letivos/{id}/perfil-avaliacao (10.2): administração e coordenação.
func (s *Servidor) lerPerfilAvaliacao(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(anoID uuid.UUID) {
		p, err := s.perfil.Obter(r.Context(), ator(r), anoID)
		s.responder(w, r, http.StatusOK, p, err)
	})
}

// PUT /anos-letivos/{id}/perfil-avaliacao (10.2): só a administração.
func (s *Servidor) gravarPerfilAvaliacao(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(anoID uuid.UUID) {
		comCorpo(s, w, r, func(c perfilavaliacao.Corpo) {
			p, err := s.perfil.Atualizar(r.Context(), ator(r), anoID, c)
			s.responder(w, r, http.StatusOK, p, err)
		})
	})
}

// idsDoAjuste lê a turma, o aluno e a disciplina do caminho. Identificador malformado responde 404.
func (s *Servidor) idsDoAjuste(w http.ResponseWriter, r *http.Request, fn func(turmaID, alunoID, disciplinaID uuid.UUID)) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		comID(s, w, r, "alunoId", func(alunoID uuid.UUID) {
			comID(s, w, r, "disciplinaId", func(disciplinaID uuid.UUID) { fn(turmaID, alunoID, disciplinaID) })
		})
	})
}

// PUT .../ajuste-nota-final (10.6): lança ou altera o ajuste e devolve a célula do quadro da disciplina.
func (s *Servidor) ajustarNotaFinal(w http.ResponseWriter, r *http.Request) {
	s.idsDoAjuste(w, r, func(turmaID, alunoID, disciplinaID uuid.UUID) {
		comCorpo(s, w, r, func(c ajustenota.Corpo) {
			cel, err := s.ajusteNota.Ajustar(r.Context(), ator(r), turmaID, alunoID, disciplinaID, c)
			if err != nil {
				escreverErro(w, r, s.log, err)
				return
			}
			escreverJSON(w, http.StatusOK, disciplinaQuadroParaJSON(cel))
		})
	})
}

// DELETE .../ajuste-nota-final (10.6): retira o ajuste; 204.
func (s *Servidor) retirarAjusteNotaFinal(w http.ResponseWriter, r *http.Request) {
	s.idsDoAjuste(w, r, func(turmaID, alunoID, disciplinaID uuid.UUID) {
		err := s.ajusteNota.Retirar(r.Context(), ator(r), turmaID, alunoID, disciplinaID)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}
