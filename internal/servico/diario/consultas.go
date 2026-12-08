package diario

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// AulaDaGrade é uma coluna da grade mensal.
type AulaDaGrade struct {
	Data     dominio.Data            `json:"data"`
	Ordem    int                     `json:"ordem"`
	Situacao dominio.SituacaoChamada `json:"situacao"`
}

// AlunoDaGrade é uma linha da grade mensal: estados[i] corresponde a aulas[i].
type AlunoDaGrade struct {
	ID      uuid.UUID                `json:"id"`
	Numero  int                      `json:"numero"`
	Nome    string                   `json:"nome"`
	Ativo   bool                     `json:"ativo"`
	Estados []*dominio.EstadoChamada `json:"estados"`
	Totais  Totais                   `json:"totais"`
}

// GradeMensal é a resposta de GET /turmas/{id}/chamada?mes= (RF-CHA-06).
type GradeMensal struct {
	Mes           string         `json:"mes"`
	Aulas         []AulaDaGrade  `json:"aulas"`
	Alunos        []AlunoDaGrade `json:"alunos"`
	TotaisPorAula []Totais       `json:"totaisPorAula"`
}

// GradeMensal monta a grade aluno × aula do mês, com as aulas até hoje.
// Na turma por disciplina, só as aulas da disciplina pedida.
func (s *Servico) GradeMensal(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, mes string, disciplinaID *uuid.UUID) (GradeMensal, error) {
	ini, fim, errMes := dominio.LerMes(mes)
	var v validacao
	if errMes != nil {
		v.erro("mes", "Informe o mês no formato AAAA-MM.")
	}
	d := s.armazem.Dados()
	c, err := carregar(ctx, d, ator, turmaID)
	if err != nil {
		return GradeMensal{}, err
	}
	if c.porDisciplina() && disciplinaID == nil {
		v.erro("disciplinaId", "Escolha a disciplina.")
	}
	if err := v.resultado(); err != nil {
		return GradeMensal{}, err
	}
	r := GradeMensal{Mes: mes, Aulas: []AulaDaGrade{}, Alunos: []AlunoDaGrade{}, TotaisPorAula: []Totais{}}
	if hoje := s.hoje(); fim.After(hoje.Time) {
		fim = hoje
	}
	var aulas []aula
	if !ini.After(fim.Time) {
		p, err := carregarIntervalo(ctx, d, turmaID, ini, fim)
		if err != nil {
			return r, err
		}
		for _, a := range c.aulas(p) {
			if !c.porDisciplina() || (a.disciplina != nil && a.disciplina.ID == *disciplinaID) {
				aulas = append(aulas, a)
			}
		}
	}
	marcacoes, err := d.Marcacoes(ctx, idsGravadas(aulas))
	if err != nil {
		return r, err
	}
	estado := map[[2]uuid.UUID]dominio.EstadoChamada{}
	for _, m := range marcacoes {
		estado[[2]uuid.UUID{m.AulaID, m.AlunoID}] = m.Estado
	}
	// Linhas: quem estava na chamada no início do mês.
	linhas := c.alunosDaChamada(ini)
	r.TotaisPorAula = make([]Totais, len(aulas))
	for _, al := range linhas {
		l := AlunoDaGrade{ID: al.ID, Numero: al.Numero, Nome: al.Nome, Ativo: al.Ativo, Estados: make([]*dominio.EstadoChamada, len(aulas))}
		for i, a := range aulas {
			if a.gravada == nil || !slices.ContainsFunc(c.alunosDaChamada(a.dia.Data), func(x dominio.Aluno) bool { return x.ID == al.ID }) {
				continue
			}
			if e, ok := estado[[2]uuid.UUID{a.gravada.ID, al.ID}]; ok {
				l.Estados[i] = &e
				l.Totais.somar(e)
				r.TotaisPorAula[i].somar(e)
			}
		}
		r.Alunos = append(r.Alunos, l)
	}
	for i, a := range aulas {
		n := len(c.alunosDaChamada(a.dia.Data))
		t := r.TotaisPorAula[i]
		r.Aulas = append(r.Aulas, AulaDaGrade{Data: a.dia.Data, Ordem: a.ordem,
			Situacao: dominio.Situacao(t.Presentes+t.Faltas+t.Justificadas, n)})
	}
	return r, nil
}

// Pendencia é uma aula passada sem chamada lançada ou sem conteúdo (RF-CHA-07, RF-REL-01).
type Pendencia struct {
	Turma       dominio.Referencia  `json:"turma"`
	Data        dominio.Data        `json:"data"`
	Ordem       int                 `json:"ordem"`
	Disciplina  *dominio.Referencia `json:"disciplina"`
	SemChamada  bool                `json:"semChamada"`
	SemConteudo          bool                `json:"semConteudo"`
	TemConteudoProgramado bool               `json:"temConteudoProgramado"`
}

// Pendencias lista, paginadas, as aulas em atraso do ano letivo corrente: as
// que o professor lança; todas, para coordenação e administração.
func (s *Servico) Pendencias(ctx context.Context, ator dominio.Ator, pag dominio.Paginacao) (dominio.Pagina[Pendencia], error) {
	pag = pag.Normalizar()
	d := s.armazem.Dados()
	hoje := s.hoje()
	turmas, _, err := d.Turmas(ctx, ator.UsuarioID, ator.VeEscolaToda(), nil, dominio.Paginacao{})
	if err != nil {
		return dominio.Pagina[Pendencia]{}, err
	}
	todas := []Pendencia{}
	for _, t := range turmas {
		if !t.Ativa || t.AnoLetivo.Ano != hoje.Year() {
			continue
		}
		c, err := carregar(ctx, d, ator, t.ID)
		if err != nil {
			return dominio.Pagina[Pendencia]{}, err
		}
		if !ator.VeEscolaToda() && !c.lancaAlguma() {
			continue
		}
		if !slices.ContainsFunc(c.alunos, func(a dominio.Aluno) bool { return a.Ativo }) {
			continue
		}
		bs, err := d.PeriodosDaTurma(ctx, t.ID)
		if err != nil {
			return dominio.Pagina[Pendencia]{}, err
		}
		if len(bs) == 0 {
			continue
		}
		p, err := carregarIntervalo(ctx, d, t.ID, bs[0].Inicio, hoje)
		if err != nil {
			return dominio.Pagina[Pendencia]{}, err
		}
		for _, a := range c.aulas(p) {
			if a.dia.SemRegistroHistorico || (!ator.VeEscolaToda() && !c.acesso.PodeLancar(a.disciplinaID())) {
				continue
			}
			semChamada := a.gravada == nil || a.gravada.Marcadas == 0
			temConteudoProgramado := a.gravada != nil && a.gravada.TemConteudo
			semConteudo := temConteudoProgramado && !a.gravada.TemConteudoAplicado
			if semChamada || semConteudo {
				todas = append(todas, Pendencia{Turma: dominio.Referencia{ID: t.ID, Nome: t.Nome}, Data: a.dia.Data,
					Ordem: a.ordem, Disciplina: a.disciplina, SemChamada: semChamada, SemConteudo: semConteudo,
					TemConteudoProgramado: temConteudoProgramado})
			}
		}
	}
	slices.SortStableFunc(todas, func(x, y Pendencia) int {
		if c := y.Data.Compare(x.Data.Time); c != 0 {
			return c
		}
		if x.Turma.Nome != y.Turma.Nome {
			if x.Turma.Nome < y.Turma.Nome {
				return -1
			}
			return 1
		}
		return x.Ordem - y.Ordem
	})
	r := dominio.Pagina[Pendencia]{Itens: []Pendencia{}, Total: len(todas), Pagina: pag.Pagina, TamanhoPagina: pag.TamanhoPagina}
	if ini := pag.Deslocamento(); ini < len(todas) {
		r.Itens = todas[ini:min(ini+pag.TamanhoPagina, len(todas))]
	}
	return r, nil
}
