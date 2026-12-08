package avaliacao

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/perfilavaliacao"
)

// composicaoDoPeriodo é a modalidade efetiva do período aberto do vínculo (a linha de modalidade_periodo ou,
// sem ela, a padrão do perfil do ano), com os pesos da mista (contrato do M9, 3.1).
func composicaoDoPeriodo(ctx context.Context, d Dados, turmaID, tdID, periodoID uuid.UUID) (calculo.Composicao, error) {
	linha, err := d.ModalidadeDoPeriodo(ctx, tdID, periodoID)
	if err != nil {
		return calculo.Composicao{}, err
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return calculo.Composicao{}, err
	}
	return perfil.ModalidadeEfetiva(linha, pt.Perfil), nil
}

// composicaoDoFechamento é a composição que vale para o estado do período: a congelada em nota_fechada, se
// ele está fechado (nunca a modalidade nem os pesos atuais, contrato do M9, 3.8), e a efetiva, se está aberto.
func composicaoDoFechamento(ctx context.Context, d Dados, turmaID, tdID, periodoID uuid.UUID, fech *dominio.FechamentoInfo) (calculo.Composicao, error) {
	if fech != nil {
		m, pesos, err := d.ComposicaoFechada(ctx, fech.ID)
		if err != nil {
			return calculo.Composicao{}, err
		}
		if m != "" { // sem nenhuma linha de aluno, nada foi congelado: vale a efetiva
			c := calculo.Composicao{Modalidade: calculo.Modalidade(m)}
			if pesos != nil {
				c.PesoObjetivos, c.PesoNotas = pesos.Objetivos, pesos.Notas
			}
			return c, nil
		}
	}
	return composicaoDoPeriodo(ctx, d, turmaID, tdID, periodoID)
}

// ConsultarPendenciasFechamento devolve o estado do fechamento e as pendências: os NAV dos objetivos (objetivos e
// mista) e as notas que faltam (notas e mista), com os instrumentos que ficam fora do cálculo por não terem nenhuma
// nota (contrato do M9, 6.3 e 9.5).
func (s *Servico) ConsultarPendenciasFechamento(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID) (*dominio.PendenciasFechamento, error) {
	var pend *dominio.PendenciasFechamento
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		_, tdID, _, err := s.resolverTurmaDisciplina(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}

		fech, err := d.BuscarFechamento(ctx, tdID, periodoID)
		if err != nil {
			return err
		}

		situacao := "aberto"
		var fechadoEm *dominio.FechamentoInfo
		if fech != nil {
			situacao = fech.Situacao
			fechadoEm = fech
		}
		comp, err := composicaoDoFechamento(ctx, d, turmaID, tdID, periodoID, fech)
		if err != nil {
			return err
		}
		modalidade := dominio.ModalidadeAvaliacao(comp.Modalidade)

		pendencias := []dominio.PendenciaObjetivo{}
		cadastrados, avaliados, comNAV := 0, 0, 0
		if modalidade.AceitaObjetivos() {
			if pendencias, err = d.ListarPendenciasNAV(ctx, tdID, periodoID); err != nil {
				return err
			}
			if cadastrados, avaliados, err = d.ContarObjetivosETotais(ctx, tdID, periodoID); err != nil {
				return err
			}
			// Calcular total de (objetivo, aluno) com NAV.
			for _, p := range pendencias {
				comNAV += len(p.AlunosNAV)
			}
		}

		pendenciasNotas, semNota, notasPendentes := []dominio.PendenciaNotaFechamento{}, []dominio.InstrumentoSemNota{}, 0
		if modalidade.AceitaNotas() {
			lista, err := d.PendenciasNotas(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			for _, p := range lista {
				pendenciasNotas = append(pendenciasNotas, dominio.PendenciaNotaFechamento{
					InstrumentoID: p.Instrumento.ID, Referencia: p.Instrumento.Referencia, Descricao: p.Instrumento.Descricao,
					PoliticaAusencia: string(p.Instrumento.Politica), Alunos: p.Alunos,
				})
				notasPendentes += len(p.Alunos)
			}
			sem, err := d.InstrumentosSemNota(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			for _, i := range sem {
				semNota = append(semNota, dominio.InstrumentoSemNota{InstrumentoID: i.ID, Referencia: i.Referencia})
			}
		}

		res := &dominio.PendenciasFechamento{
			Situacao:            situacao,
			Modalidade:          string(comp.Modalidade),
			PendenciasNAV:       pendencias,
			PendenciasNotas:     pendenciasNotas,
			InstrumentosSemNota: semNota,
			Totais: dominio.TotaisPendencias{
				Cadastrados:    cadastrados,
				Avaliados:      avaliados,
				ComNAV:         comNAV,
				NotasPendentes: notasPendentes,
			},
		}
		if fechadoEm != nil {
			t := fechadoEm.FechadoEm
			res.FechadoEm = &t
			res.FechadoPor = &fechadoEm.FechadoPor
		}
		pend = res
		return nil
	})
	return pend, err
}

// FecharPeriodo congela as notas do período (RN-05). Por objetivos, exige zero NAV; por notas, zero pendência de
// nota (instrumento aplicado com aluno ativo sem nota, ausência nem dispensa); na mista, as duas. Congela, por
// aluno, a modalidade, os pesos da mista, a fração exata das notas, as contagens dos objetivos e a nota (contrato do
// M9, 3.8). Tudo na mesma transação (regra 9).
func (s *Servico) FecharPeriodo(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID) (*dominio.Fechamento, error) {
	var resultado *dominio.Fechamento
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, tdID, _, err := s.resolverTurmaDisciplina(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}

		// Professor da disciplina ou coordenação/admin pode fechar (seção 3 do contrato).
		if !ator.VeEscolaToda() {
			if err := verificarPodeLancar(acesso, disciplinaID); err != nil {
				return err
			}
		}
		if !acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return errTurmaInativa
		}

		// Segura o vínculo (FOR UPDATE): um lançamento de notas em andamento (FOR SHARE) termina antes, e o próximo
		// espera este fechamento. Assim o fechamento nunca congela uma nota pela metade (contrato do M9, 6.3).
		if err := d.TravarTurmaDisciplina(ctx, tdID); err != nil {
			return err
		}

		// Verificar que não está já fechado.
		fech, err := d.BuscarFechamento(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoJaFechado
		}

		// O primeiro fechamento do ano trava o perfil (M8, 6.1). A trava vem ANTES da leitura da composição e do
		// perfil, na mesma transação: ela segura a linha do perfil, e uma edição estrutural concorrente espera. Assim
		// a modalidade padrão lida é a mesma que a trava fixa, e o instantâneo não grava a N com a trava em N+1. Se o
		// fechamento falhar adiante (pendência, erro), a transação desfaz a trava.
		if err := perfilavaliacao.TravarPerfil(ctx, d, ator, turmaID, perfilavaliacao.MotivoPrimeiroFechamento, s.relogio()); err != nil {
			return err
		}

		comp, err := composicaoDoPeriodo(ctx, d, turmaID, tdID, periodoID)
		if err != nil {
			return err
		}
		modalidade := dominio.ModalidadeAvaliacao(comp.Modalidade)

		// Verificar pendências NAV (objetivos e mista) e de nota (notas e mista).
		if modalidade.AceitaObjetivos() {
			pendencias, err := d.ListarPendenciasNAV(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			if len(pendencias) > 0 {
				return errNAVPendente
			}
		}
		if modalidade.AceitaNotas() {
			pendencias, err := d.PendenciasNotas(ctx, tdID, periodoID)
			if err != nil {
				return err
			}
			if len(pendencias) > 0 {
				return errNotaPendente
			}
		}

		// Último período: nenhum ajuste da nota final pode estar fora da regra atual (D-61).
		if err := ajustenota.ConferirFechamento(ctx, d, turmaID, tdID, periodoID); err != nil {
			return err
		}

		// O perfil efetivo da turma (perfil do ano mais o ajuste da série) vale para o período que se
		// fecha e fica gravado no fechamento (ADR-0017, item 6; contrato do M8, 5.2).
		pt, err := d.PerfilDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		efetivo := perfil.Efetivo(pt.Perfil, pt.Serie)
		// O instantâneo é lido com Validar: um perfil inválido é recusado aqui, com erro de regra, e não
		// grava um fechamento que o quadro depois não conseguiria ler.
		if erros := efetivo.Validar(); len(erros) > 0 {
			return errPerfilInvalido.ComCampo(erros[0].Campo, string(erros[0].Motivo))
		}

		// Calcular a nota de cada aluno ativo, pelo cálculo do perfil. A nota_exata é só registro (D-63): sai
		// do mesmo cálculo, e não de conta feita aqui.
		notasFechadas, recuperadas, err := s.notasParaFechar(ctx, d, turmaID, tdID, periodoID, comp, efetivo)
		if err != nil {
			return err
		}

		// O instantâneo do perfil efetivo vai no mesmo INSERT do fechamento: os períodos fechados dependem
		// dele, e não do perfil atual (o NOT NULL da 000017 o exige).
		instantaneo, err := perfil.CodificarInstantaneo(efetivo)
		if err != nil {
			return fmt.Errorf("codificar o instantâneo do perfil: %w", err)
		}
		// As contagens da chamada congelam junto com a nota (D-73 B). O percentual não é gravado.
		frequencias, err := d.ContagensParaFechamento(ctx, tdID, periodoID)
		if err != nil {
			return err
		}
		fechamento, err := d.CriarFechamento(ctx, tdID, periodoID, ator.UsuarioID, pt.Perfil.Versao, instantaneo, notasFechadas, frequencias)
		if err != nil {
			return err
		}
		// Auditoria do fechamento, com os alunos cujas notas foram congeladas (só por id) e a modalidade e os pesos.
		congelados := make([]uuid.UUID, 0, len(notasFechadas))
		for _, nf := range notasFechadas {
			congelados = append(congelados, nf.AlunoID)
		}
		depois := map[string]any{
			"turmaDiscID": tdID,
			"periodoID":   periodoID,
			"situacao":    "fechado",
			"modalidade":  string(comp.Modalidade),
		}
		if comp.Modalidade == calculo.ModalidadeMista {
			depois["pesos"] = map[string]any{"objetivos": comp.PesoObjetivos.String(), "notas": comp.PesoNotas.String()}
		}
		if comp.Modalidade != calculo.ModalidadeObjetivos && efetivo.Recuperacao != "" && efetivo.Recuperacao != calculo.RecuperacaoNenhuma {
			// A RN-13 manda guardar a média original e a nova: a forma, o teto, os pesos e a elegibilidade do período, e,
			// por aluno com a recuperação aplicada, a nota sem ela e a nota depois dela (só por id do aluno).
			rec := map[string]any{"forma": string(efetivo.Recuperacao), "teto": nil,
				"pesos":         map[string]any{"periodo": calculo.PesoEfetivo(efetivo.PesoPeriodoRecuperacao), "recuperacao": calculo.PesoEfetivo(efetivo.PesoRecuperacao)},
				"elegibilidade": string(efetivo.ElegibilidadeRecuperacao), "aplicadas": recuperadas}
			if efetivo.TetoRecuperacao != nil {
				rec["teto"] = efetivo.TetoRecuperacao.String()
			}
			depois["recuperacao"] = rec
		}
		if err := auditar(ctx, d, ator, "fechamento", fechamento.ID, dominio.AcaoCadastro, nil, depois, congelados...); err != nil {
			return err
		}

		resultado = fechamento
		return nil
	})
	return resultado, err
}

// notasParaFechar calcula a nota de cada aluno ativo e as partes que o fechamento congela. Por objetivos, a lista é a
// de sempre (os alunos que a leitura dos estados devolve); por notas e mista, é todo aluno ativo da turma, com nota
// nula quando nada foi avaliado (contrato do M9, 3.8). A conta é de calculo.NotaDoPeriodoComposta; aqui só se monta.
func (s *Servico) notasParaFechar(ctx context.Context, d Dados, turmaID, tdID, periodoID uuid.UUID, comp calculo.Composicao, efetivo calculo.PerfilEfetivo) ([]dominio.NotaFechada, []map[string]any, error) {
	modalidade := dominio.ModalidadeAvaliacao(comp.Modalidade)
	var estados map[uuid.UUID][]calculo.EstadoObjetivo
	if modalidade.AceitaObjetivos() {
		var err error
		if estados, err = d.ListarEstadosPorAluno(ctx, tdID, periodoID); err != nil {
			return nil, nil, err
		}
	}
	var montador *notas.Montador
	if modalidade.AceitaNotas() {
		instrumentos, err := d.InstrumentosDoVinculo(ctx, tdID, periodoID, false)
		if err != nil {
			return nil, nil, err
		}
		lancadas, err := d.NotasDoVinculo(ctx, tdID, periodoID)
		if err != nil {
			return nil, nil, err
		}
		montador = notas.NovoMontador(instrumentos, lancadas)
	}

	var ids []uuid.UUID
	if modalidade == dominio.ModalidadeObjetivos {
		for alunoID := range estados {
			ids = append(ids, alunoID)
		}
	} else {
		ativos, err := d.Alunos(ctx, turmaID, false)
		if err != nil {
			return nil, nil, err
		}
		for _, a := range ativos {
			ids = append(ids, a.ID)
		}
	}

	out := make([]dominio.NotaFechada, 0, len(ids))
	recuperadas := []map[string]any{}
	for _, alunoID := range ids {
		var instrumentos []calculo.Instrumento
		if montador != nil {
			instrumentos = montador.DoAluno(alunoID)
		}
		pp, nota := calculo.NotaDoPeriodoComposta(comp, estados[alunoID], instrumentos, efetivo)
		nf := dominio.NotaFechada{
			AlunoID:               alunoID,
			Atingidos:             pp.Objetivos.Atingidos,
			Avaliados:             pp.Objetivos.Avaliados,
			Cadastrados:           pp.Objetivos.Cadastrados,
			CriterioDenominador:   string(efetivo.Denominador),
			Modalidade:            string(comp.Modalidade),
			InstrumentosAvaliados: pp.Notas.Avaliados,
		}
		if comp.Modalidade == calculo.ModalidadeMista {
			po, pn := comp.PesoObjetivos, comp.PesoNotas
			nf.PesoObjetivos, nf.PesoNotas = &po, &pn
		}
		// A fração exata das notas (numerador e denominador inteiros, reduzidos) congela sem perda; nula quando
		// nenhum instrumento foi avaliado para o aluno, em coerência com instrumentos_avaliados (CHECK da 000019).
		nf.NotasNumerador, nf.NotasDenominador = calculo.FracaoCongelada(pp.Notas.Valor)
		if pp.Valor != nil {
			p := calculo.PercentualExibido(pp.Valor).StringFixed(calculo.CasasPercentualExibido)
			nf.Percentual = &p
		}
		if nota != nil {
			n := nota.Exibida
			nf.Nota = &n
			e := calculo.NotaExataRegistrada(*nota)
			nf.NotaExata = &e
		}
		// A recuperação das formas substitutiva e media (M9b): congela a fração da melhor nota do aluno elegível; as
		// frações das notas já são as do período sem a recuperação. Na paralela, a recuperação está dentro das notas.
		if r := pp.Recuperacao; r != nil {
			if r.Elegivel {
				nf.RecuperacaoNumerador, nf.RecuperacaoDenominador = calculo.FracaoCongelada(r.Melhor)
			}
			if r.Aplicada && r.Original != nil && nota != nil {
				recuperadas = append(recuperadas, map[string]any{"alunoId": alunoID.String(),
					"notaSemRecuperacao": r.Original.Exibida.String(), "nota": nota.Exibida.String()})
			}
		}
		out = append(out, nf)
	}
	return out, recuperadas, nil
}

// ReabrirPeriodo reabre o fechamento. Exige perfil de coordenação ou administração (RN-05 §5).
func (s *Servico) ReabrirPeriodo(ctx context.Context, ator dominio.Ator, fechamentoID uuid.UUID) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		// Apenas coordenação e administração (CT-21 / seção 3).
		if !ator.VeEscolaToda() {
			return autorizacao.ErrSemPermissao
		}

		fech, err := d.BuscarFechamentoPorID(ctx, fechamentoID)
		if err != nil {
			return err
		}
		if fech == nil {
			return errFechamentoNaoEncontrado
		}
		if fech.Situacao != "fechado" {
			return errFechamentoNaoEncontrado
		}

		alunos, err := d.AlunosDoFechamento(ctx, fechamentoID)
		if err != nil {
			return err
		}
		if err := d.ReabrirFechamento(ctx, fechamentoID, ator.UsuarioID); err != nil {
			return err
		}

		return auditar(ctx, d, ator, "fechamento", fechamentoID, dominio.AcaoAlteracao,
			map[string]any{"situacao": "fechado"},
			map[string]any{"situacao": "reaberto"}, alunos...)
	})
}
