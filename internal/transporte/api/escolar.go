package api

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/usuarios"
)

// Rotas da estrutura escolar (marco M1, docs/arquitetura/marcos/m1-estrutura-escolar.md).
// Os handlers só decodificam, chamam o serviço e serializam: a autorização e as
// regras ficam no serviço.
func (s *Servidor) rotasEscolares(r chi.Router) {
	r.Get("/escola", s.lerEscola)
	r.Put("/escola", s.gravarEscola)

	r.Get("/disciplinas", s.listarDisciplinas)
	r.Post("/disciplinas", s.criarDisciplina)
	r.Patch("/disciplinas/{id}", s.alterarDisciplina)

	r.Get("/usuarios", s.listarUsuarios)
	r.Post("/usuarios", s.criarUsuario)
	r.Patch("/usuarios/{id}", s.alterarUsuario)
	r.Post("/usuarios/{id}/senha-temporaria", s.novaSenhaTemporaria)

	r.Get("/anos-letivos", s.listarAnosLetivos)
	r.Post("/anos-letivos", s.criarAnoLetivo)
	r.Put("/anos-letivos/{id}", s.atualizarAnoLetivo)

	r.Get("/turmas", s.listarTurmas)
	r.Post("/turmas", s.criarTurma)
	r.Get("/turmas/{id}", s.lerTurma)
	r.Patch("/turmas/{id}", s.alterarTurma)
	r.Put("/turmas/{id}/disciplinas", s.definirVinculos)

	r.Get("/turmas/{id}/alunos", s.listarAlunos)
	r.Post("/turmas/{id}/alunos", s.criarAluno)
	r.Post("/turmas/{id}/alunos/renumerar", s.renumerarAlunos)
	r.Patch("/alunos/{id}", s.alterarAluno)
	r.Delete("/alunos/{id}", s.desativarAluno)
	r.Post("/alunos/{id}/reativar", s.reativarAluno)

	r.Get("/alunos/{id}/responsaveis", s.listarResponsaveis)
	r.Post("/alunos/{id}/responsaveis", s.adicionarResponsavel)
	r.Patch("/alunos/{id}/responsaveis/{responsavelId}", s.alterarResponsavel)
	r.Delete("/alunos/{id}/responsaveis/{responsavelId}", s.removerResponsavel)

	r.Get("/turmas/{id}/dias-letivos", s.lerCalendario)
	r.Post("/turmas/{id}/dias-letivos", s.incluirDias)
	r.Patch("/dias-letivos/{id}", s.alterarDia)
	r.Delete("/dias-letivos/{id}", s.removerDia)

	r.Get("/configuracao/smtp", s.lerConfiguracaoSMTP)
	r.Put("/configuracao/smtp", s.gravarConfiguracaoSMTP)
}

var errNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "NAO_ENCONTRADO", "Registro não encontrado.")

// ator monta o ator a partir da sessão: o perfil nunca vem do cliente (ADR-0004).
func ator(r *http.Request) dominio.Ator {
	aut, _ := autenticadoDe(r.Context())
	a := dominio.Ator{UsuarioID: aut.Usuario.ID, Perfil: aut.Usuario.Perfil, IP: ipDe(r), Navegador: r.UserAgent()}
	// Origem para a auditoria (ADR-0018): a tela vem do catálogo da rota; o dispositivo, do cookie.
	if o := origemAuditoriaDe(r.Context()); o != nil {
		a.Tela = o.entrada.Tela
	}
	if d := dispositivoDe(r.Context()); d != nil {
		id := d.id
		a.Dispositivo = &id
	}
	return a
}

// idDaRota lê um UUID do caminho; identificador malformado responde 404, como inexistente.
func idDaRota(r *http.Request, nome string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, nome))
	if err != nil {
		return uuid.Nil, errNaoEncontrado
	}
	return id, nil
}

func verdadeiro(r *http.Request, param string) bool { return r.URL.Query().Get(param) == "true" }

// responder serializa o resultado ou o erro.
func (s *Servidor) responder(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}
	escreverJSON(w, status, v)
}

// comCorpo decodifica o corpo e chama fn; erro de decodificação vira 400.
func comCorpo[T any](s *Servidor, w http.ResponseWriter, r *http.Request, fn func(T)) {
	var corpo T
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	fn(corpo)
}

// comID lê o identificador do caminho e chama fn.
func comID(s *Servidor, w http.ResponseWriter, r *http.Request, nome string, fn func(uuid.UUID)) {
	id, err := idDaRota(r, nome)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	fn(id)
}

// --- Escola e disciplinas ---

func (s *Servidor) lerEscola(w http.ResponseWriter, r *http.Request) {
	e, err := s.escolar.Escola(r.Context())
	s.responder(w, r, http.StatusOK, e, err)
}

func (s *Servidor) gravarEscola(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(e dominio.Escola) {
		res, err := s.escolar.AtualizarEscola(r.Context(), ator(r), e)
		s.responder(w, r, http.StatusOK, res, err)
	})
}

func (s *Servidor) listarDisciplinas(w http.ResponseWriter, r *http.Request) {
	ds, err := s.escolar.Disciplinas(r.Context(), verdadeiro(r, "incluirInativas"))
	s.responder(w, r, http.StatusOK, ds, err)
}

func (s *Servidor) criarDisciplina(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(c escolar.AlteracaoDisciplina) {
		d, err := s.escolar.CriarDisciplina(r.Context(), ator(r), c)
		s.responder(w, r, http.StatusCreated, d, err)
	})
}

func (s *Servidor) alterarDisciplina(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.AlteracaoDisciplina) {
			d, err := s.escolar.AlterarDisciplina(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, d, err)
		})
	})
}

// --- Usuários ---

// usuarioAdminJSON é a representação para a administração (inclui situação e último acesso).
type usuarioAdminJSON struct {
	usuarioJSON
	Ativo        bool    `json:"ativo"`
	UltimoAcesso *string `json:"ultimoAcesso"`
}

func paraUsuarioAdmin(u dominio.Usuario) usuarioAdminJSON {
	j := usuarioAdminJSON{usuarioJSON: paraUsuarioJSON(u), Ativo: u.Ativo}
	if u.UltimoAcesso != nil {
		t := u.UltimoAcesso.Format("2006-01-02T15:04:05Z07:00")
		j.UltimoAcesso = &t
	}
	return j
}

func (s *Servidor) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	pag, ok := s.paginacao(w, r)
	if !ok {
		return
	}
	us, err := s.usuarios.Listar(r.Context(), ator(r), verdadeiro(r, "incluirInativos"), r.URL.Query().Get("busca"), pag)
	lista := make([]usuarioAdminJSON, 0, len(us.Itens))
	for _, u := range us.Itens {
		lista = append(lista, paraUsuarioAdmin(u))
	}
	s.responder(w, r, http.StatusOK, dominio.Pagina[usuarioAdminJSON]{Itens: lista, Total: us.Total, Pagina: us.Pagina, TamanhoPagina: us.TamanhoPagina}, err)
}

// paginacao lê ?pagina= e ?tamanhoPagina= (ADR-0013); ausentes, valem os padrões.
func (s *Servidor) paginacao(w http.ResponseWriter, r *http.Request) (dominio.Paginacao, bool) {
	var pag dominio.Paginacao
	for campo, destino := range map[string]*int{"pagina": &pag.Pagina, "tamanhoPagina": &pag.TamanhoPagina} {
		v := r.URL.Query().Get(campo)
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			escreverErro(w, r, s.log, errCorpoInvalido.ComCampo(campo, "Informe um número inteiro positivo."))
			return pag, false
		}
		*destino = n
	}
	return pag.Normalizar(), true
}

func (s *Servidor) criarUsuario(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(c usuarios.Alteracao) {
		u, senha, err := s.usuarios.Criar(r.Context(), ator(r), c)
		s.responder(w, r, http.StatusCreated, map[string]any{"usuario": paraUsuarioAdmin(u), "senhaTemporaria": senha}, err)
	})
}

func (s *Servidor) alterarUsuario(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c usuarios.Alteracao) {
			u, err := s.usuarios.Alterar(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, paraUsuarioAdmin(u), err)
		})
	})
}

func (s *Servidor) novaSenhaTemporaria(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		senha, err := s.usuarios.NovaSenhaTemporaria(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusOK, map[string]string{"senhaTemporaria": senha}, err)
	})
}

// --- Anos letivos ---

func (s *Servidor) listarAnosLetivos(w http.ResponseWriter, r *http.Request) {
	as, err := s.escolar.AnosLetivos(r.Context())
	s.responder(w, r, http.StatusOK, as, err)
}

func (s *Servidor) criarAnoLetivo(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(a dominio.AnoLetivo) {
		res, err := s.escolar.CriarAnoLetivo(r.Context(), ator(r), a)
		s.responder(w, r, http.StatusCreated, res, err)
	})
}

func (s *Servidor) atualizarAnoLetivo(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c struct {
			Periodos []dominio.Periodo `json:"periodos"`
		}) {
			res, err := s.escolar.AtualizarPeriodos(r.Context(), ator(r), id, c.Periodos)
			s.responder(w, r, http.StatusOK, res, err)
		})
	})
}

// --- Turmas ---

func (s *Servidor) listarTurmas(w http.ResponseWriter, r *http.Request) {
	var anoID *uuid.UUID
	if v := r.URL.Query().Get("anoLetivoId"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("anoLetivoId", "Identificador inválido."))
			return
		}
		anoID = &id
	}
	pag, ok := s.paginacao(w, r)
	if !ok {
		return
	}
	ts, err := s.escolar.Turmas(r.Context(), ator(r), anoID, pag)
	s.responder(w, r, http.StatusOK, ts, err)
}

func (s *Servidor) criarTurma(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(c escolar.NovaTurma) {
		t, err := s.escolar.CriarTurma(r.Context(), ator(r), c)
		s.responder(w, r, http.StatusCreated, t, err)
	})
}

func (s *Servidor) lerTurma(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		t, err := s.escolar.Turma(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusOK, t, err)
	})
}

func (s *Servidor) alterarTurma(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.AlteracaoTurma) {
			t, err := s.escolar.AlterarTurma(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, t, err)
		})
	})
}

func (s *Servidor) definirVinculos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c struct {
			Vinculos []escolar.VinculoNovo `json:"vinculos"`
		}) {
			t, err := s.escolar.DefinirVinculos(r.Context(), ator(r), id, c.Vinculos)
			s.responder(w, r, http.StatusOK, t, err)
		})
	})
}

// --- Alunos ---

func (s *Servidor) listarAlunos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		as, err := s.escolar.Alunos(r.Context(), ator(r), id, verdadeiro(r, "incluirInativos"))
		s.responder(w, r, http.StatusOK, as, err)
	})
}

func (s *Servidor) criarAluno(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.DadosAluno) {
			a, err := s.escolar.CriarAluno(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusCreated, a, err)
		})
	})
}

func (s *Servidor) renumerarAlunos(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		as, err := s.escolar.RenumerarAlunos(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusOK, as, err)
	})
}

func (s *Servidor) alterarAluno(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.DadosAluno) {
			a, err := s.escolar.AlterarAluno(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, a, err)
		})
	})
}

func (s *Servidor) reativarAluno(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		err := s.escolar.ReativarAluno(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}

func (s *Servidor) desativarAluno(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		var saida *dominio.Data
		if v := r.URL.Query().Get("dataSaida"); v != "" {
			d, err := dominio.LerData(v)
			if err != nil {
				escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("dataSaida", "Use o formato AAAA-MM-DD."))
				return
			}
			saida = &d
		}
		err := s.escolar.DesativarAluno(r.Context(), ator(r), id, saida)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}

// --- Responsáveis ---

func (s *Servidor) listarResponsaveis(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		ps, err := s.escolar.Responsaveis(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusOK, ps, err)
	})
}

func (s *Servidor) adicionarResponsavel(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.DadosResponsavel) {
			p, err := s.escolar.AdicionarResponsavel(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusCreated, p, err)
		})
	})
}

func (s *Servidor) alterarResponsavel(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(alunoID uuid.UUID) {
		comID(s, w, r, "responsavelId", func(respID uuid.UUID) {
			comCorpo(s, w, r, func(c escolar.DadosResponsavel) {
				p, err := s.escolar.AlterarResponsavel(r.Context(), ator(r), alunoID, respID, c)
				s.responder(w, r, http.StatusOK, p, err)
			})
		})
	})
}

func (s *Servidor) removerResponsavel(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(alunoID uuid.UUID) {
		comID(s, w, r, "responsavelId", func(respID uuid.UUID) {
			err := s.escolar.RemoverResponsavel(r.Context(), ator(r), alunoID, respID)
			s.responder(w, r, http.StatusNoContent, nil, err)
		})
	})
}

// --- Calendário ---

func (s *Servidor) lerCalendario(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		periodo := 0
		if v := r.URL.Query().Get("periodo"); v != "" {
			if len(v) != 1 || v[0] < '1' || v[0] > '4' {
				escreverErro(w, r, s.log, errCorpoInvalido.ComCampo("periodo", "Use de 1 a 4."))
				return
			}
			periodo = int(v[0] - '0')
		}
		c, err := s.escolar.Calendario(r.Context(), ator(r), id, periodo)
		s.responder(w, r, http.StatusOK, c, err)
	})
}

func (s *Servidor) incluirDias(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.NovosDias) {
			res, err := s.escolar.IncluirDias(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, res, err)
		})
	})
}

func (s *Servidor) alterarDia(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		comCorpo(s, w, r, func(c escolar.AlteracaoDia) {
			d, err := s.escolar.AlterarDia(r.Context(), ator(r), id, c)
			s.responder(w, r, http.StatusOK, d, err)
		})
	})
}

func (s *Servidor) removerDia(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(id uuid.UUID) {
		err := s.escolar.RemoverDia(r.Context(), ator(r), id)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}

// --- Configuração SMTP ---

func (s *Servidor) lerConfiguracaoSMTP(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.escolar.ConfiguracaoSMTP(r.Context())
	s.responder(w, r, http.StatusOK, cfg, err)
}

func (s *Servidor) gravarConfiguracaoSMTP(w http.ResponseWriter, r *http.Request) {
	comCorpo(s, w, r, func(cfg dominio.ConfiguracaoSMTP) {
		err := s.escolar.AtualizarConfiguracaoSMTP(r.Context(), ator(r), cfg)
		s.responder(w, r, http.StatusNoContent, nil, err)
	})
}
