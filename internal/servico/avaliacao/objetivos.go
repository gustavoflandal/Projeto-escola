package avaliacao

import (
	"context"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// ListarObjetivos devolve a grade de objetivos da disciplina × turma × período.
func (s *Servico) ListarObjetivos(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID) (*dominio.GradeObjetivos, error) {
	var grade *dominio.GradeObjetivos
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, tdID, discRef, err := s.resolverTurmaDisciplina(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		_ = acesso // qualquer ator com vínculo pode ler

		per, err := d.BuscarPeriodo(ctx, periodoID)
		if err != nil {
			return err
		}
		objetivos, err := d.ListarObjetivosTurma(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		fech, err := d.BuscarFechamento(ctx, tdID, periodoID)
		if err != nil {
			return err
		}

		ativos, total := 0, len(objetivos)
		for _, o := range objetivos {
			if o.Ativo {
				ativos++
			}
		}
		grade = &dominio.GradeObjetivos{
			Disciplina: discRef,
			Periodo:    per,
			Fechamento: fech,
			Objetivos:  objetivos,
			Totais:     dominio.TotaisGradeObj{Ativos: ativos, Cadastrados: total},
		}
		return nil
	})
	return grade, err
}

// CriarObjetivos cria um ou mais objetivos para a disciplina × turma × período.
func (s *Servico) CriarObjetivos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, req dominio.CriarObjetivosReq) ([]dominio.ObjetivoTurma, error) {
	// Validação de formato.
	var val validacao
	if len(req.Objetivos) == 0 {
		val.erro("objetivos", "Envie pelo menos um objetivo.")
	}
	for i, it := range req.Objetivos {
		prefix := "objetivos." + itoa(i)
		_ = val.texto(prefix+".descricao", it.Descricao, dominio.MaxDescricaoObjetivo)
		_ = val.textoOpcional(prefix+".referencia", it.Referencia, dominio.MaxReferenciaObjetivo)
	}
	if err := val.resultado(); err != nil {
		return nil, err
	}

	var criados []dominio.ObjetivoTurma
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, tdID, _, err := s.resolverTurmaDisciplina(ctx, d, ator, turmaID, req.DisciplinaID)
		if err != nil {
			return err
		}

		// Apenas professor da disciplina (ou admin) pode criar objetivos (CT-24).
		if err := verificarPodeLancar(acesso, req.DisciplinaID); err != nil {
			return err
		}
		if !acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return errTurmaInativa
		}

		// Período fechado → 422.
		fech, err := d.BuscarFechamento(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}

		proxOrdem, err := d.ProximaOrdemObjetivo(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}

		objetivos := make([]dominio.ObjetivoTurma, len(req.Objetivos))
		for i, it := range req.Objetivos {
			objetivos[i] = dominio.ObjetivoTurma{
				ID:                uuid.New(),
				TurmaDisciplinaID: tdID,
				PeriodoID:         req.PeriodoID,
				Descricao:         trim(it.Descricao),
				Referencia:        trim(it.Referencia),
				Ordem:             proxOrdem + i,
				Ativo:             true,
				CriadoPor:         dominio.Referencia{ID: ator.UsuarioID},
			}
		}

		if err := d.CriarObjetivos(ctx, objetivos); err != nil {
			return err
		}

		// Vínculo com o conteúdo diário: só conteúdo desta turma e deste período.
		if req.Conteudo != nil {
			existe, err := d.ConteudoDoPeriodo(ctx, turmaID, req.PeriodoID, req.Conteudo.Data, req.Conteudo.Ordem)
			if err != nil {
				return err
			}
			if !existe {
				return errConteudoNaoEncontrado
			}
			ids := make([]uuid.UUID, len(objetivos))
			for i, ot := range objetivos {
				ids[i] = ot.ID
			}
			vinculoID := dominio.VinculoConteudoID(turmaID, req.Conteudo.Data.String(), req.Conteudo.Ordem)
			if err := d.VincularObjetivosAoConteudo(ctx, vinculoID, ids); err != nil {
				return err
			}
		}

		// Auditoria de cada criação.
		for _, ot := range objetivos {
			if err := auditar(ctx, d, ator, "objetivo_turma", ot.ID, dominio.AcaoCadastro, nil, ot); err != nil {
				return err
			}
		}

		// Recarregar para incluir todos os campos.
		todos, err := d.ListarObjetivosTurma(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		// Filtrar apenas os recém criados.
		novosIDs := make(map[uuid.UUID]bool, len(objetivos))
		for _, ot := range objetivos {
			novosIDs[ot.ID] = true
		}
		for _, ot := range todos {
			if novosIDs[ot.ID] {
				criados = append(criados, ot)
			}
		}
		return nil
	})
	return criados, err
}

// EditarObjetivo altera descrição, referência ou ordem de um objetivo.
func (s *Servico) EditarObjetivo(ctx context.Context, ator dominio.Ator, id uuid.UUID, req dominio.EditarObjetivoReq) (dominio.ObjetivoTurma, error) {
	// Validação dos campos enviados.
	var val validacao
	if req.Descricao != nil {
		*req.Descricao = val.texto("descricao", *req.Descricao, dominio.MaxDescricaoObjetivo)
	}
	if req.Referencia != nil {
		*req.Referencia = val.textoOpcional("referencia", *req.Referencia, dominio.MaxReferenciaObjetivo)
	}
	if req.Ordem != nil && *req.Ordem < 1 {
		val.erro("ordem", "Ordem deve ser ≥ 1.")
	}
	if err := val.resultado(); err != nil {
		return dominio.ObjetivoTurma{}, err
	}

	var editado dominio.ObjetivoTurma
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		ot, err := d.BuscarObjetivo(ctx, id)
		if err != nil {
			return err
		}
		if ot == nil {
			return errObjetivoNaoEncontrado
		}

		// Verificar acesso via turma do objetivo.
		turmaID, err := d.TurmaDoTurmaDisciplina(ctx, ot.TurmaDisciplinaID)
		if err != nil {
			return err
		}
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		// Buscar disciplina do vínculo para verificar permissão.
		discRef, err := d.BuscarDisciplinaDoVinculo(ctx, ot.TurmaDisciplinaID)
		if err != nil {
			return err
		}
		if err := verificarPodeLancar(acesso, discRef.ID); err != nil {
			return err
		}
		if !acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return errTurmaInativa
		}

		// Período fechado → 422.
		fech, err := d.BuscarFechamento(ctx, ot.TurmaDisciplinaID, ot.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}

		anterior := *ot
		if err := d.AtualizarObjetivo(ctx, id, req, ator.UsuarioID); err != nil {
			return err
		}

		// Recarregar.
		ot2, err := d.BuscarObjetivo(ctx, id)
		if err != nil {
			return err
		}
		if ot2 == nil {
			return errObjetivoNaoEncontrado
		}
		editado = *ot2

		// Auditoria apenas se houve alteração.
		if anterior.Descricao != editado.Descricao || anterior.Referencia != editado.Referencia || anterior.Ordem != editado.Ordem {
			if err := auditar(ctx, d, ator, "objetivo_turma", id, dominio.AcaoAlteracao, anterior, editado); err != nil {
				return err
			}
		}
		return nil
	})
	return editado, err
}

// DesativarObjetivo desativa o objetivo (RF-OBJ-05, ADR-0005).
func (s *Servico) DesativarObjetivo(ctx context.Context, ator dominio.Ator, id uuid.UUID) (avaliacoesAfetadas int, err error) {
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		ot, err := d.BuscarObjetivo(ctx, id)
		if err != nil {
			return err
		}
		if ot == nil || !ot.Ativo {
			return errObjetivoNaoEncontrado
		}

		turmaID, err := d.TurmaDoTurmaDisciplina(ctx, ot.TurmaDisciplinaID)
		if err != nil {
			return err
		}
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		discRef, err := d.BuscarDisciplinaDoVinculo(ctx, ot.TurmaDisciplinaID)
		if err != nil {
			return err
		}
		if err := verificarPodeLancar(acesso, discRef.ID); err != nil {
			return err
		}
		if !acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return errTurmaInativa
		}
		fech, err := d.BuscarFechamento(ctx, ot.TurmaDisciplinaID, ot.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}

		n, err := d.DesativarObjetivo(ctx, id, ator.UsuarioID)
		if err != nil {
			return err
		}
		avaliacoesAfetadas = n

		return auditar(ctx, d, ator, "objetivo_turma", id, dominio.AcaoExclusao, map[string]any{"ativo": true, "descricao": ot.Descricao}, map[string]any{"ativo": false})
	})
	return avaliacoesAfetadas, err
}

// BuscarCatalogo consulta o catálogo de objetivos reutilizáveis.
func (s *Servico) BuscarCatalogo(ctx context.Context, ator dominio.Ator, busca string, disciplinaID *uuid.UUID, pag dominio.Paginacao) (*dominio.Pagina[dominio.ObjetivoCatalogo], error) {
	d := s.armazem.Dados()
	itens, total, err := d.BuscarCatalogoObjetivos(ctx, busca, disciplinaID, pag)
	if err != nil {
		return nil, err
	}
	p := pag.Normalizar()
	if itens == nil {
		itens = []dominio.ObjetivoCatalogo{}
	}
	return &dominio.Pagina[dominio.ObjetivoCatalogo]{
		Itens:         itens,
		Total:         total,
		Pagina:        p.Pagina,
		TamanhoPagina: p.TamanhoPagina,
	}, nil
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func trim(s string) string {
	return strings.TrimSpace(s)
}
