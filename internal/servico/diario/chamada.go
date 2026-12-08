package diario

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// AlunoChamada é o aluno como aparece na chamada.
type AlunoChamada struct {
	ID     uuid.UUID `json:"id"`
	Numero int       `json:"numero"`
	Nome   string    `json:"nome"`
}

// Totais conta as marcações (contagens, não frequência: RN-07 é do M5).
type Totais struct {
	Presentes    int `json:"presentes"`
	Faltas       int `json:"faltas"`
	Justificadas int `json:"justificadas"`
}

func (t *Totais) somar(e dominio.EstadoChamada) {
	switch e {
	case dominio.Presente:
		t.Presentes++
	case dominio.Falta:
		t.Faltas++
	case dominio.FaltaJustificada:
		t.Justificadas++
	}
}

// TotaisAula acrescenta os alunos ainda sem marcação.
type TotaisAula struct {
	Totais
	SemMarcacao int `json:"semMarcacao"`
}

// AulaDoDia é uma aula na tela de chamada.
type AulaDoDia struct {
	Ordem      int                     `json:"ordem"`
	Extra      bool                    `json:"extra"`
	Disciplina *dominio.Referencia     `json:"disciplina"`
	Professor  *dominio.Referencia     `json:"professor"`
	Lancar     bool                    `json:"lancar"`
	Situacao   dominio.SituacaoChamada `json:"situacao"`
	Marcacoes  []dominio.Marcacao      `json:"marcacoes"`
	Totais     TotaisAula              `json:"totais"`
	Conteudo   *dominio.Conteudo       `json:"conteudo"`
}

// SituacaoDia descreve a data no calendário da turma.
type SituacaoDia struct {
	Cadastrado      bool    `json:"cadastrado"`
	Letivo          bool    `json:"letivo"`
	MotivoNaoLetivo *string `json:"motivoNaoLetivo"`
}

// DiaDaChamada é a resposta de GET /turmas/{id}/chamada/{data}.
type DiaDaChamada struct {
	Data      dominio.Data   `json:"data"`
	Periodo   *int           `json:"periodo"`
	DiaLetivo SituacaoDia    `json:"diaLetivo"`
	Alunos    []AlunoChamada `json:"alunos"`
	Aulas     []AulaDoDia    `json:"aulas"`
}

// Dia devolve a chamada de uma data da turma (RF-CHA-01).
func (s *Servico) Dia(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data) (DiaDaChamada, error) {
	d := s.armazem.Dados()
	c, err := carregar(ctx, d, ator, turmaID)
	if err != nil {
		return DiaDaChamada{}, err
	}
	return s.montarDia(ctx, d, c, data)
}

func (s *Servico) montarDia(ctx context.Context, d Dados, c *turmaCarregada, data dominio.Data) (DiaDaChamada, error) {
	r := DiaDaChamada{Data: data, Alunos: []AlunoChamada{}, Aulas: []AulaDoDia{}}
	p, err := carregarIntervalo(ctx, d, c.turma.ID, data, data)
	if err != nil {
		return r, err
	}
	if len(p.dias) == 0 {
		return r, nil
	}
	dia := p.dias[0]
	b := dia.PeriodoNumero
	r.Periodo = &b
	r.DiaLetivo = SituacaoDia{Cadastrado: true, Letivo: dia.Letivo, MotivoNaoLetivo: dia.MotivoNaoLetivo}
	alunos := c.alunosDaChamada(data)
	for _, a := range alunos {
		r.Alunos = append(r.Alunos, AlunoChamada{ID: a.ID, Numero: a.Numero, Nome: a.Nome})
	}
	aulas := c.aulasDoDia(dia, p.gravadas[dia.ID])
	ids := idsGravadas(aulas)
	marcacoes, err := d.Marcacoes(ctx, ids)
	if err != nil {
		return r, err
	}
	conteudos, err := d.Conteudos(ctx, ids)
	if err != nil {
		return r, err
	}
	for _, a := range aulas {
		ad := c.aulaDoDia(a, alunos, marcacoes, conteudos)
		ad.Lancar = ad.Lancar && !data.After(s.hoje().Time) // DATA_FUTURA
		r.Aulas = append(r.Aulas, ad)
	}
	return r, nil
}

// aulaDoDia monta a aula com as marcações dos alunos da chamada.
func (c *turmaCarregada) aulaDoDia(a aula, alunos []dominio.Aluno, marcacoes []dominio.Marcacao, conteudos []dominio.Conteudo) AulaDoDia {
	r := AulaDoDia{Ordem: a.ordem, Extra: a.gravada != nil && a.gravada.Extra, Disciplina: a.disciplina, Professor: a.professor,
		Lancar: c.acesso.ExigirLancar(a.disciplinaID()) == nil, Marcacoes: []dominio.Marcacao{}}
	// O motivo da falta justificada só é visto por quem lança a aula, por quem
	// gere a turma, pela coordenação e pela administração (minimização, LGPD).
	veMotivo := c.acesso.PodeLancar(a.disciplinaID()) || c.acesso.PodeGerir() || c.acesso.VeContatos()
	if a.gravada != nil {
		daChamada := map[uuid.UUID]bool{}
		for _, al := range alunos {
			daChamada[al.ID] = true
		}
		for _, m := range marcacoes {
			if m.AulaID == a.gravada.ID && daChamada[m.AlunoID] {
				if !veMotivo {
					m.Justificativa = nil
				}
				r.Marcacoes = append(r.Marcacoes, m)
				r.Totais.somar(m.Estado)
			}
		}
		for i := range conteudos {
			if conteudos[i].AulaID == a.gravada.ID {
				r.Conteudo = &conteudos[i]
			}
		}
	}
	r.Totais.SemMarcacao = len(alunos) - len(r.Marcacoes)
	r.Situacao = dominio.Situacao(len(r.Marcacoes), len(alunos))
	return r
}

// MarcacaoNova é um item do PUT da chamada.
type MarcacaoNova struct {
	AlunoID       uuid.UUID             `json:"alunoId"`
	Estado        dominio.EstadoChamada `json:"estado"`
	Justificativa *string               `json:"justificativa"`
}

// aulaParaGravar confere data, dia letivo, aula e permissão (nesta ordem de
// especificidade) e devolve a aula onde gravar, já com linha no banco.
func (s *Servico) aulaParaGravar(ctx context.Context, d Dados, c *turmaCarregada, data dominio.Data, ordem int) (aula, uuid.UUID, error) {
	// Quem não lança nenhuma aula da turma recebe 403 antes de qualquer outra regra (CT-22).
	if !c.lancaAlguma() {
		return aula{}, uuid.Nil, autorizacao.ErrSemPermissao
	}
	dia, p, err := s.diaParaGravar(ctx, d, c, data)
	if err != nil {
		return aula{}, uuid.Nil, err
	}
	var alvo *aula
	for _, a := range c.aulasDoDia(dia, p.gravadas[dia.ID]) {
		if a.ordem == ordem {
			alvo = &a
		}
	}
	if alvo == nil {
		return aula{}, uuid.Nil, errAulaInexistente
	}
	if err := c.acesso.ExigirLancar(alvo.disciplinaID()); err != nil {
		return aula{}, uuid.Nil, err
	}
	id, err := d.GarantirAula(ctx, alvo.dia.ID, alvo.ordem, alvo.turmaDisciplinaID)
	return *alvo, id, err
}

// lancaAlguma: o ator lança alguma aula da turma (regente, professor de
// alguma disciplina na turma por disciplina, ou administração).
func (c *turmaCarregada) lancaAlguma() bool {
	if c.acesso.PodeLancar(nil) {
		return true
	}
	return c.porDisciplina() && len(c.acesso.Vinculo.Disciplinas) > 0
}

// GravarChamada grava as marcações de uma aula (RF-CHA-03, RF-CHA-04):
// idempotente (CT-31) e transacional (CT-35); só as alterações são auditadas.
func (s *Servico) GravarChamada(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data, ordem int, marcacoes []MarcacaoNova) (AulaDoDia, error) {
	var v validacao
	if len(marcacoes) == 0 {
		v.erro("marcacoes", "Envie ao menos uma marcação.")
	}
	vistos := map[uuid.UUID]bool{}
	for i := range marcacoes {
		m := &marcacoes[i]
		campo := "marcacoes." + strconv.Itoa(i)
		if vistos[m.AlunoID] {
			v.erro(campo+".alunoId", "Aluno repetido na mesma gravação.")
		}
		vistos[m.AlunoID] = true
		switch {
		case !m.Estado.Valido():
			v.erro(campo+".estado", "Use P, F ou FJ.")
		case m.Estado == dominio.FaltaJustificada:
			j := v.texto(campo+".justificativa", deref(m.Justificativa), dominio.MaxJustificativa)
			m.Justificativa = &j
		default:
			m.Justificativa = nil
		}
	}
	if err := v.resultado(); err != nil {
		return AulaDoDia{}, err
	}
	var resultado AulaDoDia
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		_, aulaID, err := s.aulaParaGravar(ctx, d, c, data, ordem)
		if err != nil {
			return err
		}
		daChamada := map[uuid.UUID]bool{}
		for _, a := range c.alunosDaChamada(data) {
			daChamada[a.ID] = true
		}
		for _, m := range marcacoes {
			if !daChamada[m.AlunoID] {
				return errAlunoFora
			}
		}
		existentes, err := d.Marcacoes(ctx, []uuid.UUID{aulaID})
		if err != nil {
			return err
		}
		antes := map[uuid.UUID]dominio.Marcacao{}
		for _, m := range existentes {
			antes[m.AlunoID] = m
		}
		for _, m := range marcacoes {
			nova := dominio.Marcacao{AulaID: aulaID, AlunoID: m.AlunoID, Estado: m.Estado, Justificativa: m.Justificativa}
			velha, existia := antes[m.AlunoID]
			if existia && velha.Estado == nova.Estado && deref(velha.Justificativa) == deref(nova.Justificativa) {
				continue // CT-31: reenvio sem mudança
			}
			id, err := d.GravarMarcacao(ctx, nova, ator.UsuarioID)
			if err != nil {
				return err
			}
			acao, anterior := dominio.AcaoCadastro, any(nil)
			if existia {
				acao, anterior = dominio.AcaoAlteracao, resumoMarcacao(velha)
			}
			if err := auditar(ctx, d, ator, "chamada", id, acao, anterior, resumoMarcacao(nova), m.AlunoID); err != nil {
				return err
			}
		}
		dia, err := s.montarDia(ctx, d, c, data)
		if err != nil {
			return err
		}
		for _, a := range dia.Aulas {
			if a.Ordem == ordem {
				resultado = a
			}
		}
		return nil
	})
	return resultado, err
}

// resumoMarcacao vai para a auditoria sem o texto da justificativa, que pode
// trazer dado sensível e não poderia ser apagado de uma tabela só de inserção
// (LGPD, revisão de segurança do M2).
func resumoMarcacao(m dominio.Marcacao) map[string]any {
	return map[string]any{"alunoId": m.AlunoID, "estado": m.Estado, "temJustificativa": m.Justificativa != nil}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
