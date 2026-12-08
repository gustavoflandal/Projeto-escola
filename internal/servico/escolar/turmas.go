package escolar

import (
	"context"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// comPermissao preenche o campo Gerir do ponto de vista do ator.
func comPermissao(ator dominio.Ator, t dominio.Turma) dominio.Turma {
	t.Gerir = dominio.PodeGerirTurma(ator, t.Organizacao, t.SouRegente)
	return t
}

// Turmas lista, paginadas, as turmas visíveis ao ator (H-111, ADR-0013): todas
// para coordenação e administração; as de vínculo para o professor.
func (s *Servico) Turmas(ctx context.Context, ator dominio.Ator, anoLetivoID *uuid.UUID, pag dominio.Paginacao) (dominio.Pagina[dominio.Turma], error) {
	pag = pag.Normalizar()
	ts, total, err := s.armazem.Dados().Turmas(ctx, ator.UsuarioID, ator.VeEscolaToda(), anoLetivoID, pag)
	if err != nil {
		return dominio.Pagina[dominio.Turma]{}, err
	}
	for i := range ts {
		ts[i] = comPermissao(ator, ts[i])
	}
	if ts == nil {
		ts = []dominio.Turma{}
	}
	return dominio.Pagina[dominio.Turma]{Itens: ts, Total: total, Pagina: pag.Pagina, TamanhoPagina: pag.TamanhoPagina}, nil
}

// Turma devolve uma turma visível ao ator, ou 404.
func (s *Servico) Turma(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID) (dominio.Turma, error) {
	d := s.armazem.Dados()
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return dominio.Turma{}, err
	}
	t, err := d.TurmaPorID(ctx, ator.UsuarioID, turmaID)
	return comPermissao(ator, t), err
}

// TurmaResumo é o formato do seletor de contexto em GET /eu.
type TurmaResumo struct {
	ID          uuid.UUID            `json:"id"`
	Nome        string               `json:"nome"`
	AnoLetivo   int                  `json:"anoLetivo"`
	Organizacao dominio.Organizacao  `json:"organizacao"`
	Regente     bool                 `json:"regente"`
	Gerir       bool                 `json:"gerir"`
	Disciplinas []dominio.Referencia `json:"disciplinas"`
	// Serie é a série estruturada da turma (M8, 10.5); nula quando não informada.
	Serie *dominio.Serie `json:"serie"`
}

// ResumoTurmas monta o seletor de contexto: as turmas ativas visíveis e, em cada
// uma, as disciplinas em que o ator atua (as suas; todas para coordenação e
// administração) e se ele pode gerir a turma.
func (s *Servico) ResumoTurmas(ctx context.Context, ator dominio.Ator) ([]TurmaResumo, error) {
	ts, _, err := s.armazem.Dados().Turmas(ctx, ator.UsuarioID, ator.VeEscolaToda(), nil, dominio.Paginacao{})
	if err != nil {
		return nil, err
	}
	resumo := []TurmaResumo{}
	for _, t := range ts {
		if !t.Ativa {
			continue
		}
		r := TurmaResumo{ID: t.ID, Nome: t.Nome, AnoLetivo: t.AnoLetivo.Ano, Organizacao: t.Organizacao,
			Regente: t.SouRegente, Serie: t.Serie, Gerir: dominio.PodeGerirTurma(ator, t.Organizacao, t.SouRegente),
			Disciplinas: []dominio.Referencia{}}
		for _, v := range t.Disciplinas {
			if v.Minha || ator.VeEscolaToda() {
				r.Disciplinas = append(r.Disciplinas, dominio.Referencia{ID: v.DisciplinaID, Nome: v.Nome})
			}
		}
		resumo = append(resumo, r)
	}
	return resumo, nil
}

// NovaTurma é o corpo de criação (RF-TUR-01, ADR-0014).
type NovaTurma struct {
	AnoLetivoID uuid.UUID           `json:"anoLetivoId"`
	Nome        string              `json:"nome"`
	Turno       dominio.Turno       `json:"turno"`
	Organizacao dominio.Organizacao `json:"organizacao"`
	RegenteID   *uuid.UUID          `json:"regenteId"`
	// Serie é a série estruturada da turma (M8, 10.5); nula quando não informada.
	Serie *dominio.Serie `json:"serie"`
}

var errRegenteInvalido = regraViolada("REGENTE_INVALIDO", "O regente precisa ser um professor com conta ativa.").
	ComCampo("regenteId", "Escolha um professor ativo.")

var errSemRegente = regraViolada("REGENTE_INVALIDO", "Turma por disciplina não tem regente; a coordenação cuida dela.").
	ComCampo("regenteId", "Deixe sem regente.")

// conferirProfessor exige conta ativa de perfil professor.
func conferirProfessor(ctx context.Context, d Dados, id uuid.UUID) error {
	u, _, err := d.UsuarioPorID(ctx, id)
	if err != nil || !u.Ativo || u.Perfil != dominio.PerfilProfessor {
		return errRegenteInvalido
	}
	return nil
}

// conferirRegente aplica a regra da organização: regente obrigatório e professor
// ativo na turma com regente; ausente na turma por disciplina.
func conferirRegente(ctx context.Context, d Dados, org dominio.Organizacao, regenteID *uuid.UUID) error {
	if org == dominio.OrganizacaoPorDisciplina {
		if regenteID != nil {
			return errSemRegente
		}
		return nil
	}
	if regenteID == nil {
		return errRegenteInvalido
	}
	return conferirProfessor(ctx, d, *regenteID)
}

var (
	errSerieObrigatoria = regraViolada("SERIE_OBRIGATORIA", "O perfil de avaliação do ano tem ajustes por série: informe a série da turma.").
				ComCampo("serie", "Informe a série.")
	errSerieTravada = regraViolada("SERIE_TRAVADA", "Depois da primeira avaliação do ano, a série não pode mudar para outra faixa de ajuste.").
			ComCampo("serie", "Não pode mudar para outra faixa depois da primeira avaliação do ano.")
)

// conferirSerie valida o formato da série (400 por campo: serie.nivel e serie.ano, 10.5).
func conferirSerie(v *validacao, s *dominio.Serie) {
	if s == nil {
		return
	}
	nivelValido := false
	for _, n := range dominio.NiveisEnsino() {
		nivelValido = nivelValido || s.Nivel == n
	}
	if !nivelValido {
		v.erro("serie.nivel", "Escolha o ensino fundamental ou o ensino médio.")
	}
	if s.Ano < dominio.AnoSerieMinimo || s.Ano > dominio.AnoSerieMaximo {
		v.erro("serie.ano", "Use de 1 a 9.")
	}
}

// ajusteDaSerie devolve o id do ajuste por série que vale para a série (uuid.Nil se nenhum).
func ajusteDaSerie(p dominio.PerfilAvaliacao, s *dominio.Serie) uuid.UUID {
	if s == nil {
		return uuid.Nil
	}
	for _, a := range p.AjustesSerie {
		if a.Cobre(*s) {
			return a.ID
		}
	}
	return uuid.Nil
}

// CriarTurma cadastra a turma (RF-TUR-01). Só administrador.
func (s *Servico) CriarTurma(ctx context.Context, ator dominio.Ator, n NovaTurma) (dominio.Turma, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Turma{}, err
	}
	if n.Organizacao == "" {
		n.Organizacao = dominio.OrganizacaoUnidocente
	}
	var v validacao
	n.Nome = v.texto("nome", n.Nome, true, 40)
	if !n.Turno.Valido() {
		v.erro("turno", "Escolha manhã, tarde ou integral.")
	}
	if !n.Organizacao.Valida() {
		v.erro("organizacao", "Escolha com professor regente ou um professor por disciplina.")
	}
	if n.AnoLetivoID == uuid.Nil {
		v.erro("anoLetivoId", "Escolha o ano letivo.")
	}
	conferirSerie(&v, n.Serie)
	if err := v.resultado(); err != nil {
		return dominio.Turma{}, err
	}
	var resultado dominio.Turma
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		if _, err := d.AnoLetivoPorID(ctx, n.AnoLetivoID); err != nil {
			return err
		}
		if err := conferirRegente(ctx, d, n.Organizacao, n.RegenteID); err != nil {
			return err
		}
		// Com ajustes por série no perfil do ano, a turma nova precisa de série (5.3). O perfil é lido
		// com FOR UPDATE: serializa com o PUT do perfil que conta as turmas sem série.
		p, err := d.PerfilDoAnoParaAtualizar(ctx, n.AnoLetivoID)
		if err != nil {
			return err
		}
		if len(p.AjustesSerie) > 0 && n.Serie == nil {
			return errSerieObrigatoria
		}
		id, err := d.CriarTurma(ctx, n.AnoLetivoID, n.Nome, n.Turno, n.Organizacao, n.RegenteID)
		if err != nil {
			return err
		}
		if n.Serie != nil {
			if err := d.DefinirSerieDaTurma(ctx, id, n.Serie); err != nil {
				return err
			}
		}
		if resultado, err = d.TurmaPorID(ctx, ator.UsuarioID, id); err != nil {
			return err
		}
		resultado = comPermissao(ator, resultado)
		return auditar(ctx, d, ator, "turma", id, dominio.AcaoCadastro, nil, n)
	})
	return resultado, err
}

// AlteracaoTurma traz só os campos enviados (PATCH).
type AlteracaoTurma struct {
	Nome        *string              `json:"nome"`
	Turno       *dominio.Turno       `json:"turno"`
	Organizacao *dominio.Organizacao `json:"organizacao"`
	RegenteID   *uuid.UUID           `json:"regenteId"`
	// Serie: ausente não muda; null limpa; preenchida define (só a administração, M8 8).
	Serie CampoSerie `json:"serie"`
	Ativa *bool      `json:"ativa"`
}

// AlterarTurma: quem gere a turma altera nome e turno; o administrador, também
// organização, regente e situação (ADR-0014).
func (s *Servico) AlterarTurma(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, alt AlteracaoTurma) (dominio.Turma, error) {
	var resultado dominio.Turma
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if (alt.RegenteID != nil || alt.Ativa != nil || alt.Organizacao != nil || alt.Serie.Definido) && !ator.EhAdmin() {
			return autorizacao.ErrSemPermissao
		}
		antes, err := d.TurmaPorID(ctx, ator.UsuarioID, turmaID)
		if err != nil {
			return err
		}
		t := antes
		var v validacao
		if alt.Nome != nil {
			t.Nome = v.texto("nome", *alt.Nome, true, 40)
		}
		if alt.Turno != nil {
			if !alt.Turno.Valido() {
				v.erro("turno", "Escolha manhã, tarde ou integral.")
			}
			t.Turno = *alt.Turno
		}
		if alt.Organizacao != nil {
			if !alt.Organizacao.Valida() {
				v.erro("organizacao", "Escolha com professor regente ou um professor por disciplina.")
			}
			t.Organizacao = *alt.Organizacao
		}
		if alt.Ativa != nil {
			t.Ativa = *alt.Ativa
		}
		if alt.Serie.Definido {
			conferirSerie(&v, alt.Serie.Valor)
			t.Serie = alt.Serie.Valor
		}
		if err := v.resultado(); err != nil {
			return err
		}
		// Série (M8, 5.3): a série mudou ou a turma voltou a ficar ativa. O perfil é lido com FOR UPDATE.
		reativada := t.Ativa && !antes.Ativa
		if alt.Serie.Definido || reativada {
			if err := conferirSerieDaTurma(ctx, d, antes, t, alt.Serie.Definido); err != nil {
				return err
			}
		}
		// Regente resultante: o enviado; ou nenhum, na turma por disciplina; ou o atual.
		var regente *uuid.UUID
		switch {
		case alt.RegenteID != nil:
			regente = alt.RegenteID
		case t.Organizacao == dominio.OrganizacaoPorDisciplina:
			regente = nil
		case t.Regente != nil:
			regente = &t.Regente.ID
		}
		if err := conferirRegente(ctx, d, t.Organizacao, regente); err != nil {
			return err
		}
		t.Regente = nil
		if regente != nil {
			t.Regente = &dominio.Referencia{ID: *regente}
		}
		if err := d.AtualizarTurma(ctx, t); err != nil {
			return err
		}
		if alt.Serie.Definido {
			if err := d.DefinirSerieDaTurma(ctx, turmaID, t.Serie); err != nil {
				return err
			}
		}
		if resultado, err = d.TurmaPorID(ctx, ator.UsuarioID, turmaID); err != nil {
			return err
		}
		resultado = comPermissao(ator, resultado)
		return auditar(ctx, d, ator, "turma", turmaID, dominio.AcaoAlteracao, resumoAuditoria(antes), resumoAuditoria(resultado))
	})
	return resultado, err
}

// conferirSerieDaTurma aplica SERIE_OBRIGATORIA e SERIE_TRAVADA (contrato do M8, 5.3). antes é a
// turma gravada e depois a resultante; serieMudou diz se o pedido trouxe a série.
func conferirSerieDaTurma(ctx context.Context, d Dados, antes, depois dominio.Turma, serieMudou bool) error {
	p, err := d.PerfilDoAnoParaAtualizar(ctx, antes.AnoLetivo.ID)
	if err != nil {
		return err
	}
	if len(p.AjustesSerie) == 0 {
		return nil
	}
	if depois.Ativa && depois.Serie == nil {
		return errSerieObrigatoria
	}
	if serieMudou && p.TravadoEm != nil && ajusteDaSerie(p, antes.Serie) != ajusteDaSerie(p, depois.Serie) {
		return errSerieTravada
	}
	return nil
}

func resumoAuditoria(t dominio.Turma) map[string]any {
	m := map[string]any{"nome": t.Nome, "turno": t.Turno, "organizacao": t.Organizacao, "ativa": t.Ativa, "regenteId": nil, "serie": t.Serie}
	if t.Regente != nil {
		m["regenteId"] = t.Regente.ID
	}
	return m
}

// VinculoNovo é um item de PUT /turmas/{id}/disciplinas.
type VinculoNovo struct {
	DisciplinaID uuid.UUID  `json:"disciplinaId"`
	ProfessorID  *uuid.UUID `json:"professorId"`
	CargaHoraria *int       `json:"cargaHoraria"`
}

var errProfessorInvalido = regraViolada("PROFESSOR_INVALIDO", "Cada disciplina precisa de um professor com conta ativa, ou ficar \"a definir\".")

// DefinirVinculos substitui o conjunto de disciplinas da turma (RF-TUR-02). Vínculos
// que saem ficam inativos (desativação lógica). Só administrador.
func (s *Servico) DefinirVinculos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, vinculos []VinculoNovo) (dominio.Turma, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Turma{}, err
	}
	var resultado dominio.Turma
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
			return err
		}
		antes, err := d.TurmaPorID(ctx, ator.UsuarioID, turmaID)
		if err != nil {
			return err
		}
		vistos := map[uuid.UUID]bool{}
		manter := []uuid.UUID{}
		for _, v := range vinculos {
			if vistos[v.DisciplinaID] {
				return regraViolada("DISCIPLINA_REPETIDA", "Cada disciplina pode aparecer uma única vez na turma.")
			}
			vistos[v.DisciplinaID] = true
			disc, err := d.DisciplinaPorID(ctx, v.DisciplinaID)
			if err != nil {
				return err
			}
			if !disc.Ativa {
				return regraViolada("DISCIPLINA_INATIVA", "A disciplina "+disc.Nome+" está inativa.")
			}
			if v.ProfessorID != nil {
				u, _, err := d.UsuarioPorID(ctx, *v.ProfessorID)
				if err != nil || !u.Ativo || u.Perfil != dominio.PerfilProfessor {
					return errProfessorInvalido.ComCampo("vinculos", "Professor inválido em "+disc.Nome+".")
				}
			}
			if v.CargaHoraria != nil && (*v.CargaHoraria <= 0 || *v.CargaHoraria > 2000) {
				return regraViolada("CARGA_HORARIA_INVALIDA", "A carga horária precisa estar entre 1 e 2000 horas.")
			}
			if err := d.SalvarVinculo(ctx, turmaID, v.DisciplinaID, v.ProfessorID, v.CargaHoraria); err != nil {
				return err
			}
			manter = append(manter, v.DisciplinaID)
		}
		if err := d.DesativarVinculosExceto(ctx, turmaID, manter); err != nil {
			return err
		}
		if resultado, err = d.TurmaPorID(ctx, ator.UsuarioID, turmaID); err != nil {
			return err
		}
		resultado = comPermissao(ator, resultado)
		return auditar(ctx, d, ator, "turma_disciplina", turmaID, dominio.AcaoAlteracao, antes.Disciplinas, resultado.Disciplinas)
	})
	return resultado, err
}
