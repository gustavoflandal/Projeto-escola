package avaliacao

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/perfilavaliacao"
)

// ListarAvaliacoes devolve a grade completa para montar a tela (RF-AVA-02).
func (s *Servico) ListarAvaliacoes(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID) (*dominio.GradeAvaliacao, error) {
	var grade *dominio.GradeAvaliacao
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, tdID, discRef, err := s.resolverTurmaDisciplina(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		_ = acesso

		per, err := d.BuscarPeriodo(ctx, periodoID)
		if err != nil {
			return err
		}
		objetivosTurma, err := d.ListarObjetivosTurma(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		alunosRaw, err := d.Alunos(ctx, turmaID, true)
		if err != nil {
			return err
		}
		avaliacoesRaw, err := d.ListarAvaliacoes(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		estadosPorAluno, err := d.ListarEstadosPorAluno(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		taxas, err := d.ListarTaxasPorObjetivo(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		fech, err := d.BuscarFechamento(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		// A nota ao vivo é a do perfil efetivo: o atual, no período aberto, e o do fechamento, no fechado.
		efetivo, versao, err := perfilDoPeriodo(ctx, d, turmaID, fech)
		if err != nil {
			return err
		}
		periodos, err := d.PeriodosDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}

		// Converter objetivos para ObjetivoGrade.
		objetivosGrade := make([]dominio.ObjetivoGrade, len(objetivosTurma))
		for i, ot := range objetivosTurma {
			objetivosGrade[i] = dominio.ObjetivoGrade{
				ID:         ot.ID,
				Descricao:  ot.Descricao,
				Referencia: ot.Referencia,
				Ordem:      ot.Ordem,
				Ativo:      ot.Ativo,
			}
		}

		// Converter alunos para AlunoGrade.
		alunos := make([]dominio.AlunoGrade, len(alunosRaw))
		for i, a := range alunosRaw {
			alunos[i] = dominio.AlunoGrade{
				ID:     a.ID,
				Numero: a.Numero,
				Nome:   a.Nome,
				Ativo:  a.Ativo,
			}
		}

		// A nota exibida é a do período pela modalidade: só objetivos, só notas ou as duas (mista).
		comp, err := composicaoDoFechamento(ctx, d, turmaID, tdID, periodoID, fech)
		if err != nil {
			return err
		}
		notas, err := s.notasPorAluno(ctx, d, turmaID, tdID, periodoID, comp, estadosPorAluno, efetivo)
		if err != nil {
			return err
		}

		grade = &dominio.GradeAvaliacao{
			Modalidade:      string(comp.Modalidade),
			Disciplina:      discRef,
			Periodo:         per,
			Fechamento:      fech,
			Criterio:        string(efetivo.Denominador),
			Objetivos:       objetivosGrade,
			Alunos:          alunos,
			Avaliacoes:      avaliacoesRaw,
			NotasPorAluno:   notas,
			TaxaPorObjetivo: taxas,
			Perfil:          perfil.Resumo(efetivo, versao, len(periodos)),
		}
		return nil
	})
	return grade, err
}

// GravarAvaliacoes grava avaliações em lote e recalcula notas (RF-AVA-03, CT-35).
func (s *Servico) GravarAvaliacoes(ctx context.Context, ator dominio.Ator, req dominio.GravarAvaliacoesReq) (*dominio.ResultadoAvaliacao, error) {
	// Validação de formato.
	if len(req.Alteracoes) == 0 {
		e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.")
		return nil, e.ComCampo("alteracoes", "Envie pelo menos uma alteração.")
	}
	for i, alt := range req.Alteracoes {
		if !alt.Estado.Valido() {
			prefix := "alteracoes." + itoa(i) + ".estado"
			e := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.")
			return nil, e.ComCampo(prefix, "Estado inválido. Use A, NA ou NAV.")
		}
	}

	var resultado *dominio.ResultadoAvaliacao
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, tdID, discRef, err := s.resolverTurmaDisciplina(ctx, d, ator, req.TurmaID, req.DisciplinaID)
		if err != nil {
			return err
		}
		_ = discRef

		// Apenas o professor da disciplina ou admin pode gravar (CT-24).
		if err := verificarPodeLancar(acesso, req.DisciplinaID); err != nil {
			return err
		}
		if !acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return errTurmaInativa
		}

		// FOR SHARE no vínculo, como o lançamento de notas: a troca de modalidade e o fechamento (FOR UPDATE) esperam
		// este lote, e este lote espera quem já os tem. Sem isso, um A gravado durante a troca para notas fica preso
		// no período (contrato do M9, 6.3). Vem antes de ler o fechamento e a modalidade.
		if err := d.TravarVinculoParaLancar(ctx, tdID); err != nil {
			return err
		}

		// Período fechado → 422.
		fech, err := d.BuscarFechamento(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}

		// O período por notas não recebe A/NA/NAV; a mista recebe os dois (contrato do M9, 3.1).
		comp, err := composicaoDoPeriodo(ctx, d, req.TurmaID, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		if !dominio.ModalidadeAvaliacao(comp.Modalidade).AceitaObjetivos() {
			return errModalidadeIncompativel
		}

		// Período aberto (o fechado foi recusado acima): vale o perfil efetivo atual da turma.
		efetivo, _, err := perfilDoPeriodo(ctx, d, req.TurmaID, nil)
		if err != nil {
			return err
		}

		// Validar que todos os objetivos pertencem ao turma_disciplina (CT-34 objetivo).
		objetivosRaw, err := d.ListarObjetivosTurma(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		objetivoMap := make(map[uuid.UUID]bool, len(objetivosRaw))
		for _, ot := range objetivosRaw {
			objetivoMap[ot.ID] = true
		}

		// Validar que todos os alunos pertencem à turma (CT-34).
		alunosRaw, err := d.Alunos(ctx, req.TurmaID, true)
		if err != nil {
			return err
		}
		alunoMap := make(map[uuid.UUID]bool, len(alunosRaw))
		for _, a := range alunosRaw {
			alunoMap[a.ID] = true
		}

		for i, alt := range req.Alteracoes {
			if !objetivoMap[alt.ObjetivoTurmaID] {
				return regra("OBJETIVO_FORA_DA_TURMA", "O objetivo "+alt.ObjetivoTurmaID.String()+" não pertence à turma informada.")
			}
			if !alunoMap[alt.AlunoID] {
				return errAlunoForaDaTurma.ComCampo("alteracoes."+itoa(i)+".alunoId", "Aluno não pertence à turma.")
			}
		}

		// Serializa os lotes que tocam os mesmos objetivos: o estado anterior lido a seguir é o último confirmado.
		visto, objetivoIDs := map[uuid.UUID]bool{}, []uuid.UUID{}
		for _, alt := range req.Alteracoes {
			if !visto[alt.ObjetivoTurmaID] {
				visto[alt.ObjetivoTurmaID] = true
				objetivoIDs = append(objetivoIDs, alt.ObjetivoTurmaID)
			}
		}
		if err := d.TravarObjetivosParaAvaliar(ctx, objetivoIDs); err != nil {
			return err
		}

		// Gravar em lote com auditoria individual (CT-32: só audita se mudou).
		for _, alt := range req.Alteracoes {
			changed, estadoAnterior, err := d.GravarAvaliacaoComAuditoria(ctx, alt, ator.UsuarioID)
			if err != nil {
				return err
			}
			if changed {
				type snapshot struct {
					ObjetivoTurmaID uuid.UUID `json:"objetivoTurmaId"`
					AlunoID         uuid.UUID `json:"alunoId"`
					Estado          string    `json:"estado"`
				}
				antes := snapshot{ObjetivoTurmaID: alt.ObjetivoTurmaID, AlunoID: alt.AlunoID, Estado: estadoAnterior}
				depois := snapshot{ObjetivoTurmaID: alt.ObjetivoTurmaID, AlunoID: alt.AlunoID, Estado: string(alt.Estado)}
				if err := auditar(ctx, d, ator, "avaliacao", alt.ObjetivoTurmaID, dominio.AcaoAlteracao, antes, depois, alt.AlunoID); err != nil {
					return err
				}
			}
		}

		// O primeiro A ou NA do ano trava o perfil de avaliação, na mesma transação (M8, 6.1). NAV não
		// trava, e voltar a NAV não destrava.
		for _, alt := range req.Alteracoes {
			if alt.Estado == dominio.EstadoA || alt.Estado == dominio.EstadoNA {
				if err := perfilavaliacao.TravarPerfil(ctx, d, ator, req.TurmaID, perfilavaliacao.MotivoPrimeiraAvaliacao, s.relogio()); err != nil {
					return err
				}
				break
			}
		}

		// Recalcular notas e taxas dos afetados.
		estadosPorAluno, err := d.ListarEstadosPorAluno(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}
		taxas, err := d.ListarTaxasPorObjetivo(ctx, tdID, req.PeriodoID)
		if err != nil {
			return err
		}

		notas, err := s.notasPorAluno(ctx, d, req.TurmaID, tdID, req.PeriodoID, comp, estadosPorAluno, efetivo)
		if err != nil {
			return err
		}
		resultado = &dominio.ResultadoAvaliacao{
			Modalidade:      string(comp.Modalidade),
			NotasPorAluno:   notas,
			TaxaPorObjetivo: taxas,
		}
		return nil
	})
	return resultado, err
}

// perfilDoPeriodo devolve o perfil efetivo que calcula a nota de um período e a versão do perfil do ano
// de que ele veio: o do fechamento (o instantâneo, lido de forma estrita), se o período está fechado, e
// o atual da turma (perfil do ano mais o ajuste da série), se está aberto (ADR-0009, item 5; contrato do
// M8, 5.2).
func perfilDoPeriodo(ctx context.Context, d Dados, turmaID uuid.UUID, fech *dominio.FechamentoInfo) (calculo.PerfilEfetivo, int, error) {
	if fech != nil {
		versao, raw, err := d.InstantaneoDoFechamento(ctx, fech.ID)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		if raw == nil {
			return calculo.PerfilEfetivo{}, 0, fmt.Errorf("fechamento %s sem instantâneo do perfil", fech.ID)
		}
		p, err := perfil.DecodificarInstantaneo(raw)
		if err != nil {
			return calculo.PerfilEfetivo{}, 0, err
		}
		v := 0
		if versao != nil {
			v = *versao
		}
		return p, v, nil
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.PerfilEfetivo{}, 0, err
	}
	return perfil.Efetivo(pt.Perfil, pt.Serie), pt.Perfil.Versao, nil
}

// calcularNotasPorAluno calcula a nota ao vivo de cada aluno pelo perfil, com o conceito.
func calcularNotasPorAluno(estadosPorAluno map[uuid.UUID][]calculo.EstadoObjetivo, efetivo calculo.PerfilEfetivo) []dominio.NotaAluno {
	notas := make([]dominio.NotaAluno, 0, len(estadosPorAluno))
	for alunoID, estados := range estadosPorAluno {
		pct, nota := calculo.NotaDoPeriodo(estados, efetivo)
		n := dominio.NotaAluno{
			AlunoID:     alunoID,
			Atingidos:   pct.Atingidos,
			Avaliados:   pct.Avaliados,
			Cadastrados: pct.Cadastrados,
		}
		if nota != nil {
			exibida := nota.Exibida
			n.Nota = &exibida
			n.Conceito = calculo.ConceitoDe(&exibida, efetivo)
		}
		notas = append(notas, n)
	}
	return notas
}

// notasPorAluno é a nota ao vivo de cada aluno pela modalidade do período (M9a, contrato do M9, 6.4). Por objetivos, é
// exatamente a de sempre. Por notas e mista, a nota sai de calculo.NotaDoPeriodoComposta, com os instrumentos e as
// notas do vínculo; todo aluno ativo aparece (sem nota, a nota é nula). Na mista, ParcelaObjetivos traz a nota só dos
// objetivos. Aqui só se monta: a conta é do pacote calculo.
func (s *Servico) notasPorAluno(ctx context.Context, d Dados, turmaID, tdID, periodoID uuid.UUID, comp calculo.Composicao,
	estados map[uuid.UUID][]calculo.EstadoObjetivo, efetivo calculo.PerfilEfetivo) ([]dominio.NotaAluno, error) {
	modalidade := dominio.ModalidadeAvaliacao(comp.Modalidade)
	if modalidade == "" || modalidade == dominio.ModalidadeObjetivos {
		return calcularNotasPorAluno(estados, efetivo), nil
	}
	instrumentos, err := d.InstrumentosDoVinculo(ctx, tdID, periodoID, false)
	if err != nil {
		return nil, err
	}
	lancadas, err := d.NotasDoVinculo(ctx, tdID, periodoID)
	if err != nil {
		return nil, err
	}
	montador := notas.NovoMontador(instrumentos, lancadas)
	ativos, err := d.Alunos(ctx, turmaID, false)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(ativos))
	vistos := make(map[uuid.UUID]bool, len(ativos))
	for _, a := range ativos {
		ids = append(ids, a.ID)
		vistos[a.ID] = true
	}
	for id := range estados { // o aluno inativo com avaliação continua na grade, como por objetivos
		if !vistos[id] {
			ids = append(ids, id)
		}
	}
	out := make([]dominio.NotaAluno, 0, len(ids))
	for _, id := range ids {
		pp, nota := calculo.NotaDoPeriodoComposta(comp, estados[id], montador.DoAluno(id), efetivo)
		n := dominio.NotaAluno{AlunoID: id, Atingidos: pp.Objetivos.Atingidos, Avaliados: pp.Objetivos.Avaliados, Cadastrados: pp.Objetivos.Cadastrados}
		if nota != nil {
			exibida := nota.Exibida
			n.Nota = &exibida
			n.Conceito = calculo.ConceitoDe(&exibida, efetivo)
		}
		if comp.Modalidade == calculo.ModalidadeMista {
			if parcela := calculo.NotaDaParcela(pp.Objetivos.Valor, efetivo); parcela != nil {
				p := parcela.Exibida
				n.ParcelaObjetivos = &p
			}
		}
		out = append(out, n)
	}
	return out, nil
}
