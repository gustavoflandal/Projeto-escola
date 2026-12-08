package notas

import (
	"context"
	"math/big"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// periodoCarregado reúne o que a grade de notas de um período precisa, lido numa transação só. Só monta os
// dados no formato do pacote calculo: nenhuma conta é feita aqui (regra 2).
type periodoCarregado struct {
	c          contexto
	periodo    dominio.PeriodoResumo
	fech       *dominio.FechamentoInfo
	efetivo    calculo.PerfilEfetivo
	versao     int
	comp       calculo.Composicao
	alunos     []dominio.Aluno // todos, ativos e inativos
	todos      []dominio.Instrumento
	m          *Montador
	estados    map[uuid.UUID][]calculo.EstadoObjetivo
	quantidade int // períodos do ano
}

// carregarPeriodo lê o período, o perfil que o calcula, a modalidade (a atual no período aberto; a congelada
// no fechado), os instrumentos e os lançamentos.
func carregarPeriodo(ctx context.Context, d Dados, c contexto, turmaID, periodoID uuid.UUID) (*periodoCarregado, error) {
	periodos, err := d.PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return nil, err
	}
	p := &periodoCarregado{c: c, quantidade: len(periodos)}
	achou := false
	for _, per := range periodos {
		if per.ID == periodoID {
			p.periodo, achou = dominio.PeriodoResumo{ID: per.ID, Numero: per.Numero}, true
		}
	}
	if !achou {
		return nil, errPeriodoNaoEncontrado
	}
	if p.fech, err = d.BuscarFechamento(ctx, c.td, periodoID); err != nil {
		return nil, err
	}
	if p.efetivo, p.versao, err = perfilDoPeriodo(ctx, d, turmaID, p.fech); err != nil {
		return nil, err
	}
	linha, err := d.ModalidadeDoPeriodo(ctx, c.td, periodoID)
	if err != nil {
		return nil, err
	}
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return nil, err
	}
	if p.fech != nil {
		// O período fechado vale só pela composição congelada (contrato do M9, 3.8).
		if p.comp, err = composicaoFechada(ctx, d, p.fech.ID, linha, pt.Perfil); err != nil {
			return nil, err
		}
	} else {
		p.comp = perfil.ModalidadeEfetiva(linha, pt.Perfil)
	}
	if p.alunos, err = d.Alunos(ctx, turmaID, true); err != nil {
		return nil, err
	}
	if p.todos, err = d.InstrumentosDoVinculo(ctx, c.td, periodoID, true); err != nil {
		return nil, err
	}
	lancadas, err := d.NotasDoVinculo(ctx, c.td, periodoID)
	if err != nil {
		return nil, err
	}
	p.m = NovoMontador(p.todos, lancadas)
	if dominio.ModalidadeAvaliacao(p.comp.Modalidade).AceitaObjetivos() {
		if p.estados, err = d.ListarEstadosPorAluno(ctx, c.td, periodoID); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// textoPercentual é o percentual do período em pontos, com as casas de exibição (62.0), vindo de calculo.
func textoPercentual(r *big.Rat) *string {
	t := calculo.PercentualExibido(r).StringFixed(calculo.CasasPercentualExibido)
	return &t
}

// mediaDoInstrumento é a média da turma no instrumento, só com os alunos ativos (a nota do inativo nunca
// entra na média da turma, contrato do M9, 3.3). A conta é de calculo.MediaDoInstrumento.
func (p *periodoCarregado) mediaDoInstrumento(i dominio.Instrumento) MediaInstrumento {
	var ls []calculo.Lancamento
	for _, a := range p.alunos {
		if a.Ativo {
			ls = append(ls, lancamentoParaCalculo(p.m.Nota(i.ID, a.ID)))
		}
	}
	media, lancados, ausentes, dispensados, pendentes := calculo.MediaDoInstrumento(ls)
	if i.Tipo == dominio.TipoRecuperacao {
		pendentes = 0 // só alguns alunos fazem a recuperação: quem não fez não está pendente
	}
	var textoMedia *string
	if media != nil {
		t := media.StringFixed(calculo.CasasMediaInstrumento)
		textoMedia = &t
	}
	return MediaInstrumento{InstrumentoID: i.ID, Media: textoMedia, Lancados: lancados, Ausentes: ausentes,
		Dispensados: dispensados, Pendentes: pendentes, Aplicado: p.m.Aplicado(i.ID)}
}

// mediasPorInstrumento devolve a média dos instrumentos ativos; com filtro, só dos informados.
func (p *periodoCarregado) mediasPorInstrumento(filtro map[uuid.UUID]bool) []MediaInstrumento {
	out := make([]MediaInstrumento, 0, len(p.m.Ativos()))
	for _, i := range p.m.Ativos() {
		if filtro == nil || filtro[i.ID] {
			out = append(out, p.mediaDoInstrumento(i))
		}
	}
	return out
}

// mediasPorAluno devolve a média dos alunos ativos; com filtro, só dos informados.
func (p *periodoCarregado) mediasPorAluno(filtro map[uuid.UUID]bool) []MediaAluno {
	out := make([]MediaAluno, 0, len(p.alunos))
	for _, a := range p.alunos {
		if a.Ativo && (filtro == nil || filtro[a.ID]) {
			out = append(out, p.mediaDoAluno(a.ID))
		}
	}
	return out
}

// mediaDoAluno é a nota do período composta e a memória de cálculo dos instrumentos (RF-NOT-05 e 08).
func (p *periodoCarregado) mediaDoAluno(alunoID uuid.UUID) MediaAluno {
	instrumentos := p.m.DoAluno(alunoID)
	pp, nota := calculo.NotaDoPeriodoComposta(p.comp, p.estados[alunoID], instrumentos, p.efetivo)
	m := MediaAluno{
		AlunoID: alunoID, InstrumentosAvaliados: pp.Notas.Avaliados, InstrumentosAplicados: p.m.QuantidadeAplicados(), InstrumentosPendentes: pp.Notas.Pendentes,
		Ausencias: pp.Notas.Ausentes, Dispensas: pp.Notas.Dispensados, ComposicaoReduzida: pp.Reduzida,
		Memoria: make([]MemoriaInstrumento, 0, len(p.m.Ativos())),
	}
	if nota != nil {
		exibida := nota.Exibida
		m.Nota = textoOpcional(&exibida)
		m.Conceito = calculo.ConceitoDe(&exibida, p.efetivo)
	}
	if r := pp.Recuperacao; r != nil {
		ra := &RecuperacaoAluno{Forma: string(r.Forma), Elegivel: r.Elegivel, Aplicada: r.Aplicada, LimitadaAoTeto: r.LimitadaAoTeto}
		if r.Original != nil {
			ra.NotaSemRecuperacao = textoOpcional(&r.Original.Exibida)
		}
		if r.Melhor != nil {
			ra.Melhor = textoPercentual(r.Melhor)
		}
		m.Recuperacao = ra
	}
	if pp.Valor != nil {
		m.Percentual = textoPercentual(pp.Valor)
		if faixa, ok := calculo.FaixaDoPeriodo(pp, p.efetivo); ok {
			m.FaixaUsada = &faixa
		}
	}
	aceitaObjetivos := dominio.ModalidadeAvaliacao(p.comp.Modalidade).AceitaObjetivos()
	aceitaNotas := dominio.ModalidadeAvaliacao(p.comp.Modalidade).AceitaNotas()
	if p.comp.Modalidade == calculo.ModalidadeMista && aceitaObjetivos {
		po := &ParcelaObjetivos{Atingidos: pp.Objetivos.Atingidos, Avaliados: pp.Objetivos.Avaliados, Cadastrados: pp.Objetivos.Cadastrados}
		if n := calculo.NotaDaParcela(pp.Objetivos.Valor, p.efetivo); n != nil {
			po.Nota = textoOpcional(&n.Exibida)
		}
		m.ParcelaObjetivos = po
	}
	if aceitaNotas {
		pn := &ParcelaNotas{}
		if n := calculo.NotaDaParcela(pp.Notas.Valor, p.efetivo); n != nil {
			pn.Nota = textoOpcional(&n.Exibida)
		}
		if pp.Notas.Valor != nil {
			pn.Percentual = textoPercentual(pp.Notas.Valor)
		}
		m.ParcelaNotas = pn
	}
	// A memória: o que cada instrumento vale para o aluno. O percentual de um instrumento é o de calculo com
	// só ele na lista (o peso se cancela): nenhuma divisão por valor máximo é feita aqui.
	memoria := calculo.MemoriaDoPeriodo(instrumentos, pp, p.efetivo)
	for k, i := range p.m.Ativos() {
		m.Memoria = append(m.Memoria, memoriaDoInstrumento(i, memoria.Itens[k]))
	}
	if r := memoria.Recuperacao; r != nil && m.Recuperacao != nil {
		m.Recuperacao.Conta = contaDaRecuperacao(r)
	}
	return m
}

// contaDaRecuperacao são os números da conta da recuperação, como o calculo os decidiu (a tela só os mostra).
func contaDaRecuperacao(r *calculo.ResumoRecuperacao) *ContaRecuperacao {
	c := &ContaRecuperacao{PesoPeriodo: r.PesoPeriodo, PesoRecuperacao: r.PesoRecuperacao, Teto: textoOpcional(r.Teto)}
	if r.POriginal != nil {
		c.PercentualOriginal = textoPercentual(r.POriginal)
	}
	if r.PRec != nil {
		c.PercentualRecuperacao = textoPercentual(r.PRec)
	}
	if r.Combinado != nil {
		c.PercentualCombinado = textoPercentual(r.Combinado)
	}
	if r.NotaDaConta != nil {
		c.NotaDaConta = textoOpcional(&r.NotaDaConta.Exibida)
	}
	return c
}

// memoriaDoInstrumento traduz o item da memória do período (calculo.MemoriaDoPeriodo) para a resposta: a situação, o
// percentual (v ÷ máx, só informação na recuperação), se entrou no cálculo, o papel, se é a melhor recuperação e o motivo.
func memoriaDoInstrumento(i dominio.Instrumento, item calculo.ItemMemoriaPeriodo) MemoriaInstrumento {
	mem := MemoriaInstrumento{InstrumentoID: i.ID, Peso: textoDecimal(i.Peso), Entra: item.Entra, Papel: string(item.Papel),
		Melhor: item.Melhor, Motivo: string(item.Motivo)}
	switch item.Situacao {
	case calculo.SituacaoNotaLancada:
		mem.Situacao = "avaliado"
	case calculo.SituacaoNotaAusente:
		mem.Situacao = "ausente_fora"
		if item.Percentual != nil { // a ausência com política zero entra com 0,0
			mem.Situacao = "ausente_zero"
		}
	default: // dispensado, pendente, nao_aplicado e nao_fez têm o mesmo código na API
		mem.Situacao = string(item.Situacao)
	}
	if item.Percentual != nil {
		mem.Percentual = textoPercentual(item.Percentual)
	}
	return mem
}

// ConsultarGrade devolve a grade de notas do período (GET, 9.4): instrumentos nas colunas, alunos nas
// linhas, os lançamentos e as médias. Qualquer ator com vínculo com a turma lê. Período por objetivos:
// 422 MODALIDADE_INCOMPATIVEL (a tela leva o professor para a grade de objetivos).
func (s *Servico) ConsultarGrade(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID) (*GradeNotas, error) {
	var out *GradeNotas
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		p, err := carregarPeriodo(ctx, d, c, turmaID, periodoID)
		if err != nil {
			return err
		}
		if !dominio.ModalidadeAvaliacao(p.comp.Modalidade).AceitaNotas() {
			return errModalidadeIncompat
		}
		g := &GradeNotas{
			Disciplina: c.disciplina, Periodo: p.periodo, Fechamento: p.fech,
			Composicao: ComposicaoDTO{Modalidade: string(p.comp.Modalidade), Pesos: pesosParaDTO(p.comp)},
			Perfil:     PerfilGrade{PerfilResumo: perfil.Resumo(p.efetivo, p.versao, p.quantidade), Conversao: string(p.efetivo.Conversao)},
		}
		g.Instrumentos = make([]InstrumentoDTO, 0, len(p.m.Ativos()))
		for _, i := range p.m.Ativos() {
			g.Instrumentos = append(g.Instrumentos, instrumentoParaDTO(i, nil, nil))
		}
		g.Alunos = make([]dominio.AlunoGrade, 0, len(p.alunos))
		for _, a := range p.alunos {
			g.Alunos = append(g.Alunos, dominio.AlunoGrade{ID: a.ID, Numero: a.Numero, Nome: a.Nome, Ativo: a.Ativo})
		}
		g.Lancamentos = make([]Lancamento, 0, len(p.m.notas))
		for _, i := range p.m.Ativos() {
			for _, a := range p.alunos {
				if n := p.m.Nota(i.ID, a.ID); n != nil {
					g.Lancamentos = append(g.Lancamentos, Lancamento{InstrumentoID: n.InstrumentoID, AlunoID: n.AlunoID,
						Valor: textoOpcional(n.Valor), Ausente: n.Ausente, Dispensado: n.Dispensado})
				}
			}
		}
		g.MediasPorAluno, g.MediaPorInstrumento = p.mediasPorAluno(nil), p.mediasPorInstrumento(nil)
		out = g
		return nil
	})
	return out, err
}
