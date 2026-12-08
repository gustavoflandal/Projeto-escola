package diario

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Conteudos lista o conteúdo do período em ordem cronológica, com busca por
// palavra e filtro por disciplina (RF-CON-02, RF-CON-03). período 0 = todos.
func (s *Servico) Conteudos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, periodo int, busca string, disciplinaID *uuid.UUID) ([]dominio.ConteudoListado, error) {
	d := s.armazem.Dados()
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return nil, err
	}
	if periodo < 0 || periodo > 4 {
		return nil, dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.").
			ComCampo("periodo", "Use um bimestre de 1 a 4.")
	}
	if len([]rune(busca)) > 100 {
		busca = string([]rune(busca)[:100])
	}
	l, err := d.ListarConteudos(ctx, turmaID, periodo, busca, disciplinaID)
	if l == nil {
		l = []dominio.ConteudoListado{}
	}
	if err != nil || len(l) == 0 {
		return l, err
	}
	// Carrega objetivos em lote para todos os conteúdos (evita N+1).
	vinculoIDs := make([]uuid.UUID, len(l))
	for i, item := range l {
		vinculoIDs[i] = dominio.VinculoConteudoID(turmaID, item.Data.Format("2006-01-02"), item.Ordem)
	}
	objMap, err := d.ListarObjetivosParaConteudos(ctx, vinculoIDs)
	if err != nil {
		return nil, err
	}
	for i := range l {
		ids := objMap[vinculoIDs[i]]
		if ids == nil {
			ids = []uuid.UUID{}
		}
		l[i].ObjetivoIDs = ids
	}
	return l, nil
}

// NovoConteudo é o corpo do PUT do conteúdo.
type NovoConteudo struct {
	Titulo              string                     `json:"titulo"`
	Texto               string                     `json:"texto"`
	DisciplinaIDs       []uuid.UUID                `json:"disciplinaIds"`
	ObjetivoIDs         []uuid.UUID                `json:"objetivoIds"`
	NovosObjetivos      []dominio.NovoObjetivoItem `json:"novosObjetivos"`
	DisciplinaObjetivos *uuid.UUID                 `json:"disciplinaObjetivos"`
}

// GravarConteudo registra ou altera o conteúdo trabalhado na aula (RF-CON-01).
// Com NovosObjetivos, cria os objetivos e vincula ao conteúdo na mesma transação (D-177).
func (s *Servico) GravarConteudo(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data, ordem int, n NovoConteudo) (dominio.Conteudo, error) {
	var v validacao
	n.Titulo = v.texto("titulo", n.Titulo, dominio.MaxTitulo)
	n.Texto = v.texto("texto", n.Texto, dominio.MaxConteudo)
	for i, it := range n.NovosObjetivos {
		prefix := "novosObjetivos." + strconv.Itoa(i)
		_ = v.texto(prefix+".descricao", it.Descricao, dominio.MaxDescricaoObjetivo)
		_ = v.textoOpcional(prefix+".referencia", it.Referencia, dominio.MaxReferenciaObjetivo)
	}
	if err := v.resultado(); err != nil {
		return dominio.Conteudo{}, err
	}
	if n.ObjetivoIDs == nil {
		n.ObjetivoIDs = []uuid.UUID{}
	}
	vinculoID := dominio.VinculoConteudoID(turmaID, data.Format("2006-01-02"), ordem)
	var resultado dominio.Conteudo
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		disciplinas, err := c.disciplinasDoConteudo(n.DisciplinaIDs)
		if err != nil {
			return err
		}
		if err := d.ValidarObjetivosDaTurma(ctx, turmaID, n.ObjetivoIDs); err != nil {
			return err
		}
		al, aulaID, err := s.aulaParaGravar(ctx, d, c, data, ordem)
		if err != nil {
			return err
		}

		// --- D-177: criar novos objetivos inline ---
		if len(n.NovosObjetivos) > 0 {
			var tdID uuid.UUID
			if c.porDisciplina() {
				if al.turmaDisciplinaID == nil {
					return errDisciplinaFora
				}
				tdID = *al.turmaDisciplinaID
			} else {
				discID := n.DisciplinaObjetivos
				if discID == nil && len(n.DisciplinaIDs) > 0 {
					discID = &n.DisciplinaIDs[0]
				}
				if discID == nil {
					return dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.").
						ComCampo("disciplinaObjetivos", "Informe a disciplina dos objetivos.")
				}
				found := false
				for _, vt := range c.turma.Disciplinas {
					if vt.DisciplinaID == *discID {
						tdID = vt.VinculoID
						found = true
						break
					}
				}
				if !found {
					return errDisciplinaFora
				}
			}

			periodos, err := d.PeriodosDaTurma(ctx, turmaID)
			if err != nil {
				return err
			}
			var periodoID uuid.UUID
			for _, p := range periodos {
				if p.Numero == al.dia.PeriodoNumero {
					periodoID = p.ID
					break
				}
			}
			if periodoID == uuid.Nil {
				return dominio.NovoErro(dominio.TipoRegraViolada, "PERIODO_NAO_ENCONTRADO",
					"Não foi possível determinar o período desta data.")
			}

			fech, err := d.BuscarFechamento(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			if fech != nil {
				return dominio.NovoErro(dominio.TipoRegraViolada, "PERIODO_FECHADO",
					"Não é possível criar objetivos em período encerrado.")
			}

			proxOrdem, err := d.ProximaOrdemObjetivo(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			objs := make([]dominio.ObjetivoTurma, len(n.NovosObjetivos))
			novosIDs := make([]uuid.UUID, len(n.NovosObjetivos))
			for i, it := range n.NovosObjetivos {
				id := uuid.New()
				objs[i] = dominio.ObjetivoTurma{
					ID:                id,
					TurmaDisciplinaID: tdID,
					PeriodoID:         periodoID,
					Descricao:         strings.TrimSpace(it.Descricao),
					Referencia:        strings.TrimSpace(it.Referencia),
					Ordem:             proxOrdem + i,
					Ativo:             true,
					CriadoPor:         dominio.Referencia{ID: ator.UsuarioID},
				}
				novosIDs[i] = id
			}
			if err := d.CriarObjetivos(ctx, objs); err != nil {
				return err
			}
			for _, ot := range objs {
				if err := auditar(ctx, d, ator, "objetivo_turma", ot.ID, dominio.AcaoCadastro, nil, ot); err != nil {
					return err
				}
			}
			n.ObjetivoIDs = append(n.ObjetivoIDs, novosIDs...)
		}

		atuais, err := d.Conteudos(ctx, []uuid.UUID{aulaID})
		if err != nil {
			return err
		}
		objMap, err := d.ListarObjetivosParaConteudos(ctx, []uuid.UUID{vinculoID})
		if err != nil {
			return err
		}
		atuaisObjs := objMap[vinculoID]
		if atuaisObjs == nil {
			atuaisObjs = []uuid.UUID{}
		}
		if len(n.NovosObjetivos) == 0 && len(atuais) == 1 && atuais[0].Titulo == n.Titulo && atuais[0].Texto == n.Texto &&
			slices.Equal(ordenados(idsDe(atuais[0].Disciplinas)), ordenados(disciplinas)) &&
			slices.Equal(ordenados(atuaisObjs), ordenados(n.ObjetivoIDs)) {
			resultado = atuais[0]
			resultado.ObjetivoIDs = atuaisObjs
			return nil
		}
		if len(atuais) == 1 && atuais[0].Aplicado {
			return errConteudoAplicado
		}
		anterior, id, err := d.GravarConteudo(ctx, aulaID, n.Titulo, n.Texto, disciplinas, ator.UsuarioID)
		if err != nil {
			return err
		}
		if err := d.InserirConteudoObjetivos(ctx, vinculoID, n.ObjetivoIDs); err != nil {
			return err
		}
		novo := map[string]any{"titulo": n.Titulo, "texto": n.Texto, "disciplinaIds": disciplinas, "objetivoIds": n.ObjetivoIDs}
		if anterior == nil {
			err = auditar(ctx, d, ator, "conteudo_aula", id, dominio.AcaoCadastro, nil, novo)
		} else {
			antes := map[string]any{"titulo": anterior.Titulo, "texto": anterior.Texto, "disciplinaIds": idsDe(anterior.Disciplinas), "objetivoIds": atuaisObjs}
			err = auditar(ctx, d, ator, "conteudo_aula", id, dominio.AcaoAlteracao, antes, novo)
		}
		if err != nil {
			return err
		}
		cs, err := d.Conteudos(ctx, []uuid.UUID{aulaID})
		if err != nil || len(cs) == 0 {
			return err
		}
		resultado = cs[0]
		resultado.ObjetivoIDs = n.ObjetivoIDs
		return nil
	})
	return resultado, err
}

// AplicarConteudo confirma que o conteúdo da aula foi aplicado; depois disso ele não pode mais ser
// editado. Idempotente: aplicar de novo um conteúdo já aplicado não muda nada.
func (s *Servico) AplicarConteudo(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data, ordem int) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		_, aulaID, err := s.aulaParaGravar(ctx, d, c, data, ordem)
		if err != nil {
			return err
		}
		atuais, err := d.Conteudos(ctx, []uuid.UUID{aulaID})
		if err != nil {
			return err
		}
		if len(atuais) == 0 {
			return errAulaInexistente
		}
		if atuais[0].Aplicado {
			return nil
		}
		if err := d.MarcarConteudoAplicado(ctx, aulaID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "conteudo_aula", atuais[0].ID, dominio.AcaoAlteracao,
			map[string]any{"aplicado": false}, map[string]any{"aplicado": true})
	})
}

// disciplinasDoConteudo valida as disciplinas marcadas (só na turma com regente).
func (c *turmaCarregada) disciplinasDoConteudo(ids []uuid.UUID) ([]uuid.UUID, error) {
	if len(ids) == 0 {
		return []uuid.UUID{}, nil
	}
	if c.porDisciplina() {
		return nil, dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.").
			ComCampo("disciplinaIds", "Na turma por disciplina, a disciplina é a da aula.")
	}
	var r []uuid.UUID
	for _, id := range ids {
		if !slices.ContainsFunc(c.turma.Disciplinas, func(v dominio.VinculoTurma) bool { return v.DisciplinaID == id }) {
			return nil, errDisciplinaFora
		}
		if !slices.Contains(r, id) {
			r = append(r, id)
		}
	}
	return r, nil
}

func ordenados(ids []uuid.UUID) []uuid.UUID {
	r := slices.Clone(ids)
	slices.SortFunc(r, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return r
}

func idsDe(rs []dominio.Referencia) []uuid.UUID {
	ids := make([]uuid.UUID, len(rs))
	for i, r := range rs {
		ids[i] = r.ID
	}
	return ids
}

// resumoGrade descreve a grade para a auditoria: "dia.ordem=disciplina".
func resumoGrade(itens []dominio.ItemGrade) string {
	r := make([]string, len(itens))
	for i, it := range itens {
		r[i] = strconv.Itoa(it.DiaSemana) + "." + strconv.Itoa(it.Ordem) + "=" + it.Disciplina.ID.String()
	}
	return strings.Join(r, " ")
}

// VersaoGrade identifica uma versão da grade horária.
type VersaoGrade struct {
	VigenteDesde dominio.Data `json:"vigenteDesde"`
}

// GradeHorariaResposta é a resposta de GET /turmas/{id}/grade-horaria.
type GradeHorariaResposta struct {
	VigenteDesde *dominio.Data       `json:"vigenteDesde"`
	Itens        []dominio.ItemGrade `json:"itens"`
	Versoes      []VersaoGrade       `json:"versoes"`
}

// GradeHoraria devolve a versão da grade vigente na data (D-24).
func (s *Servico) GradeHoraria(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data *dominio.Data) (GradeHorariaResposta, error) {
	c, err := carregar(ctx, s.armazem.Dados(), ator, turmaID)
	if err != nil {
		return GradeHorariaResposta{}, err
	}
	if data == nil {
		h := s.hoje()
		data = &h
	}
	return c.respostaGrade(*data), nil
}

func (c *turmaCarregada) respostaGrade(data dominio.Data) GradeHorariaResposta {
	r := GradeHorariaResposta{Itens: []dominio.ItemGrade{}, Versoes: []VersaoGrade{}}
	for _, g := range c.grades {
		r.Versoes = append(r.Versoes, VersaoGrade{VigenteDesde: g.VigenteDesde})
	}
	if g := c.gradeVigente(data); g != nil {
		desde := g.VigenteDesde
		r.VigenteDesde, r.Itens = &desde, g.Itens
	}
	return r
}

// ItemGradeNovo é uma posição no PUT da grade horária.
type ItemGradeNovo struct {
	DiaSemana    int       `json:"diaSemana"`
	Ordem        int       `json:"ordem"`
	DisciplinaID uuid.UUID `json:"disciplinaId"`
}

// NovaGrade é o corpo do PUT da grade horária.
type NovaGrade struct {
	VigenteDesde dominio.Data    `json:"vigenteDesde"`
	Itens        []ItemGradeNovo `json:"itens"`
}

// SalvarGradeHoraria cria a versão da grade a partir de uma data (ou substitui
// a de mesma data). Aulas já gravadas não mudam (ADR-0015).
func (s *Servico) SalvarGradeHoraria(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, n NovaGrade) (GradeHorariaResposta, error) {
	var resultado GradeHorariaResposta
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if err := c.acesso.ExigirGerir(); err != nil {
			return err
		}
		if !c.porDisciplina() {
			return errTurmaComRegente
		}
		bs, err := d.PeriodosDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		var v validacao
		if n.VigenteDesde.IsZero() {
			v.erro("vigenteDesde", "Informe a data de início.")
		} else if len(bs) > 0 && (n.VigenteDesde.Before(bs[0].Inicio.Time) || n.VigenteDesde.After(bs[len(bs)-1].Fim.Time)) {
			v.erro("vigenteDesde", "Use uma data dentro do ano letivo da turma.")
		}
		vinculo := map[uuid.UUID]uuid.UUID{}
		for _, vt := range c.turma.Disciplinas {
			vinculo[vt.DisciplinaID] = vt.VinculoID
		}
		posicoes := map[[2]int]bool{}
		itens := make([]dominio.ItemGrade, 0, len(n.Itens))
		var foraDaTurma bool
		for i, it := range n.Itens {
			campo := "itens." + strconv.Itoa(i)
			if it.DiaSemana < 1 || it.DiaSemana > dominio.MaxDiaSemana {
				v.erro(campo+".diaSemana", "Use de 1 (segunda) a 6 (sábado).")
			}
			if it.Ordem < 1 || it.Ordem > dominio.MaxAulasPorDia {
				v.erro(campo+".ordem", "Use de 1 a "+strconv.Itoa(dominio.MaxAulasPorDia)+".")
			}
			if posicoes[[2]int{it.DiaSemana, it.Ordem}] {
				v.erro(campo+".ordem", "Esta aula já tem disciplina neste dia.")
			}
			posicoes[[2]int{it.DiaSemana, it.Ordem}] = true
			td, ok := vinculo[it.DisciplinaID]
			if !ok {
				foraDaTurma = true
			}
			itens = append(itens, dominio.ItemGrade{DiaSemana: it.DiaSemana, Ordem: it.Ordem, TurmaDisciplinaID: td})
		}
		if err := v.resultado(); err != nil {
			return err
		}
		if foraDaTurma {
			return errDisciplinaFora
		}
		var anterior any
		acao := dominio.AcaoCadastro
		for _, g := range c.grades {
			if g.VigenteDesde.Equal(n.VigenteDesde.Time) {
				acao = dominio.AcaoAlteracao
				anterior = map[string]any{"vigenteDesde": g.VigenteDesde, "itens": resumoGrade(g.Itens)}
			}
		}
		id, err := d.SalvarGradeHoraria(ctx, turmaID, n.VigenteDesde, ator.UsuarioID, itens)
		if err != nil {
			return err
		}
		for i := range itens {
			itens[i].Disciplina.ID = n.Itens[i].DisciplinaID
		}
		if err := auditar(ctx, d, ator, "grade_horaria", id, acao, anterior,
			map[string]any{"vigenteDesde": n.VigenteDesde, "itens": resumoGrade(itens)}); err != nil {
			return err
		}
		if c.grades, err = d.GradesHorarias(ctx, turmaID); err != nil {
			return err
		}
		resultado = c.respostaGrade(n.VigenteDesde)
		return nil
	})
	return resultado, err
}
