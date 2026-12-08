package diario

import (
	"context"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// diaParaGravar confere a data (até hoje, no calendário e letiva) e devolve o
// dia com suas aulas gravadas.
func (s *Servico) diaParaGravar(ctx context.Context, d Dados, c *turmaCarregada, data dominio.Data) (dominio.DiaDoIntervalo, intervalo, error) {
	if data.After(s.hoje().Time) {
		return dominio.DiaDoIntervalo{}, intervalo{}, errDataFutura
	}
	p, err := carregarIntervalo(ctx, d, c.turma.ID, data, data)
	if err != nil {
		return dominio.DiaDoIntervalo{}, p, err
	}
	if len(p.dias) == 0 {
		return dominio.DiaDoIntervalo{}, p, errDiaNaoCadastrado
	}
	if !p.dias[0].Letivo {
		return dominio.DiaDoIntervalo{}, p, errDiaNaoLetivo
	}
	return p.dias[0], p, nil
}

// CriarAulaExtra cria uma aula fora da grade horária, quando a escola permite
// (D-25). A aula recebe a próxima ordem do dia e já nasce gravada.
func (s *Servico) CriarAulaExtra(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data, disciplinaID uuid.UUID) (AulaDoDia, error) {
	var resultado AulaDoDia
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		escola, err := d.Escola(ctx)
		if err != nil {
			return err
		}
		if !escola.PermitirAulaExtra {
			return errExtraDesativada
		}
		if !c.porDisciplina() {
			return errTurmaComRegente
		}
		var vinculoID uuid.UUID
		for _, v := range c.turma.Disciplinas {
			if v.DisciplinaID == disciplinaID {
				vinculoID = v.VinculoID
			}
		}
		if vinculoID == uuid.Nil {
			return errDisciplinaFora
		}
		if err := c.acesso.ExigirLancar(&disciplinaID); err != nil {
			return err
		}
		dia, _, err := s.diaParaGravar(ctx, d, c, data)
		if err != nil {
			return err
		}
		// Trava o dia e relê as aulas, para duas criações simultâneas não
		// escolherem a mesma ordem.
		if err := d.TravarDiaLetivo(ctx, dia.ID); err != nil {
			return err
		}
		p, err := carregarIntervalo(ctx, d, turmaID, data, data)
		if err != nil {
			return err
		}
		ordem := 0
		for _, a := range c.aulasDoDia(dia, p.gravadas[dia.ID]) {
			ordem = max(ordem, a.ordem)
		}
		if ordem >= dominio.MaxAulasPorDia {
			return errLimiteDeAulas
		}
		ordem++
		id, err := d.CriarAulaExtra(ctx, dia.ID, ordem, vinculoID)
		if err != nil {
			return err
		}
		if err := auditar(ctx, d, ator, "aula", id, dominio.AcaoCadastro, nil,
			map[string]any{"data": data, "ordem": ordem, "disciplinaId": disciplinaID, "extra": true}); err != nil {
			return err
		}
		r, err := s.montarDia(ctx, d, c, data)
		if err != nil {
			return err
		}
		for _, a := range r.Aulas {
			if a.Ordem == ordem {
				resultado = a
			}
		}
		return nil
	})
	return resultado, err
}

// RemoverAulaExtra exclui a aula extra criada por engano, enquanto não tiver
// chamada nem conteúdo (D-25). As aulas da grade mudam pela grade horária.
func (s *Servico) RemoverAulaExtra(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, data dominio.Data, ordem int) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := carregar(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if !c.lancaAlguma() {
			return autorizacao.ErrSemPermissao
		}
		p, err := carregarIntervalo(ctx, d, turmaID, data, data)
		if err != nil {
			return err
		}
		if len(p.dias) == 0 {
			return errDiaNaoCadastrado
		}
		var alvo *aula
		for _, a := range c.aulasDoDia(p.dias[0], p.gravadas[p.dias[0].ID]) {
			if a.ordem == ordem {
				alvo = &a
			}
		}
		switch {
		case alvo == nil:
			return errAulaInexistente
		case alvo.gravada == nil || !alvo.gravada.Extra:
			return errAulaDaGrade
		}
		if err := c.acesso.ExigirLancar(alvo.disciplinaID()); err != nil {
			return err
		}
		if alvo.gravada.Marcadas > 0 || alvo.gravada.TemConteudo {
			return errAulaComRegistro
		}
		if err := d.RemoverAula(ctx, alvo.gravada.ID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "aula", alvo.gravada.ID, dominio.AcaoExclusao,
			map[string]any{"data": data, "ordem": ordem, "disciplinaId": alvo.disciplinaID(), "extra": true}, nil)
	})
}
