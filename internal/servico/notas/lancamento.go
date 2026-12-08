package notas

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfilavaliacao"
)

// situacaoPedida é o que o item do lote quer gravar na célula.
type situacaoPedida int

const (
	pedeNota situacaoPedida = iota
	pedeAusencia
	pedeDispensa
	pedeLimpar
)

// item é um item do lote, já conferido no formato.
type item struct {
	indice   int
	alt      AlteracaoNota
	situacao situacaoPedida
	valor    decimal.Decimal
}

type chaveNota struct{ instrumento, aluno uuid.UUID }

// operacao é o que o lote muda de fato numa célula; a célula que já está como pedido não vira operação
// (idempotente, CT-32).
type operacao struct {
	indice      int // posição do item no lote, para o campo do erro
	instrumento dominio.Instrumento
	antes       *dominio.NotaLancada
	depois      *dominio.NotaLancada // nil = apagar a linha
}

// conferirFormato confere o lote sem o banco (400): tamanho, uma situação por item, valor numérico e par
// repetido (contrato do M9, 9.4). Um item por campo.
func conferirFormato(req LancarNotasReq) ([]item, error) {
	var v validacao
	if len(req.Alteracoes) == 0 {
		v.erro("alteracoes", "campo.lista_vazia")
	}
	if len(req.Alteracoes) > LimiteAlteracoes {
		v.erro("alteracoes", "campo.lista_grande")
	}
	itens := make([]item, 0, len(req.Alteracoes))
	vistos := map[chaveNota]bool{}
	for i, a := range req.Alteracoes {
		prefixo := "alteracoes." + itoa(i) + "."
		it := item{indice: i, alt: a, situacao: pedeLimpar}
		situacoes := 0
		if a.Valor != nil {
			situacoes++
			it.situacao = pedeNota
			if val, ok := a.Valor.Valor(); ok {
				it.valor = val
			} else {
				v.erro(prefixo+"valor", "campo.numero")
			}
		}
		if a.Ausente {
			situacoes++
			it.situacao = pedeAusencia
		}
		if a.Dispensado {
			situacoes++
			it.situacao = pedeDispensa
		}
		if situacoes > 1 {
			v.erro(prefixo+"valor", "campo.uma_situacao")
		}
		chave := chaveNota{a.InstrumentoID, a.AlunoID}
		if vistos[chave] {
			v.erro(prefixo+"alunoId", "campo.repetido")
		}
		vistos[chave] = true
		itens = append(itens, it)
	}
	return itens, v.resultado()
}

// erroDoValor traduz o erro de calculo.ValidarLancamento no erro da API: valor negativo ou com casas demais é
// 400 no campo; acima do máximo é 422 com o limite na mensagem (RF-NOT-06).
func erroDoValor(err error, indice int, maximo decimal.Decimal) error {
	campo := "alteracoes." + itoa(indice) + ".valor"
	switch {
	case errors.Is(err, calculo.ErrNotaAcimaDoMaximo):
		return errNotaAcimaDoMaximo.ComCampo(campo, textoMaximo(maximo))
	case errors.Is(err, calculo.ErrNotaNegativa):
		var v validacao
		v.erro(campo, "campo.negativo")
		return v.resultado()
	case errors.Is(err, calculo.ErrNotaCasas):
		var v validacao
		v.erro(campo, "campo.casas")
		return v.resultado()
	}
	return err
}

// LancarNotas grava as notas, ausências e dispensas de um lote (PUT, 9.4), numa transação: um item inválido
// desfaz tudo, e nada é gravado nem auditado (regra 9, CT-35). É idempotente: a célula que já está como
// pedido não grava nem audita (CT-32). Qualquer lançamento trava o perfil do ano, na mesma transação
// (contrato do M9, 3.3). Devolve as médias dos alunos e dos instrumentos afetados.
func (s *Servico) LancarNotas(ctx context.Context, ator dominio.Ator, req LancarNotasReq) (*ResultadoLancamento, error) {
	var out *ResultadoLancamento
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, req.TurmaID, req.DisciplinaID)
		if err != nil {
			return err
		}
		if err := exigirLancar(c); err != nil {
			return err
		}
		itens, err := conferirFormato(req)
		if err != nil {
			return err
		}
		if _, err := periodoDaTurma(ctx, d, req.TurmaID, req.PeriodoID); err != nil {
			return err
		}
		// FOR SHARE no vínculo: o fechamento em andamento (FOR UPDATE) espera este lançamento, e vice-versa
		// (contrato do M9, 6.3). Vem antes de ler o fechamento.
		if err := d.TravarVinculoParaLancar(ctx, c.td); err != nil {
			return err
		}
		fech, err := d.BuscarFechamento(ctx, c.td, req.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}
		comp, err := modalidadeAberta(ctx, d, c, req.TurmaID, req.PeriodoID)
		if err != nil {
			return err
		}
		if !dominio.ModalidadeAvaliacao(comp.Modalidade).AceitaNotas() {
			return errModalidadeIncompat
		}

		ops, aplicadoAntes, err := montarOperacoes(ctx, d, c, req.TurmaID, req.PeriodoID, itens,
			func(ids []uuid.UUID) ([]dominio.Instrumento, error) {
				return d.InstrumentosParaLancar(ctx, c.td, req.PeriodoID, ids)
			})
		if err != nil {
			return err
		}
		gravouAlgo := false
		for _, op := range ops {
			if err := aplicarOperacao(ctx, d, ator, op); err != nil {
				return err
			}
			gravouAlgo = gravouAlgo || op.depois != nil
		}
		// O primeiro lançamento do ano (valor, ausência ou dispensa) trava o perfil de avaliação, na mesma
		// transação. Limpar uma célula não trava, e apagar não destrava.
		if gravouAlgo {
			if err := perfilavaliacao.TravarPerfil(ctx, d, ator, req.TurmaID, motivoPrimeiroLancamento, s.relogio()); err != nil {
				return err
			}
		}

		p, err := carregarPeriodo(ctx, d, c, req.TurmaID, req.PeriodoID)
		if err != nil {
			return err
		}
		if err := conferirElegibilidadeRecuperacao(p, ops); err != nil {
			return err
		}
		alunos, instrumentos := map[uuid.UUID]bool{}, map[uuid.UUID]bool{}
		for _, op := range ops {
			instrumentos[op.instrumento.ID] = true
			if op.antes != nil {
				alunos[op.antes.AlunoID] = true
			}
			if op.depois != nil {
				alunos[op.depois.AlunoID] = true
			}
		}
		// Um instrumento que passou a ter (ou deixou de ter) nota de algum aluno entra (ou sai) do cálculo de
		// todos: a ausência com política zero dos outros alunos muda. Então todas as médias são devolvidas.
		for id := range instrumentos {
			if aplicadoAntes[id] != p.m.Aplicado(id) {
				alunos = nil
				break
			}
		}
		out = &ResultadoLancamento{MediasPorAluno: p.mediasPorAluno(alunos), MediaPorInstrumento: p.mediasPorInstrumento(instrumentos)}
		return nil
	})
	return out, err
}

// conferirElegibilidadeRecuperacao aplica a D-95 (contrato do M9, 9.7): com a elegibilidade "abaixo da aprovação", a nota
// ou a ausência de recuperação de um aluno que não pode fazê-la dá 422 RECUPERACAO_NAO_APLICAVEL, e nada do lote fica
// gravado (a transação desfaz). A conferência usa a nota do período SEM a recuperação, recalculada com as outras
// alterações do lote (já gravadas na transação), e o perfil do período. Limpar sempre é aceito.
func conferirElegibilidadeRecuperacao(p *periodoCarregado, ops []operacao) error {
	if p.efetivo.ElegibilidadeRecuperacao != calculo.RecuperacaoAbaixoDaAprovacao {
		return nil
	}
	for _, op := range ops {
		if op.depois == nil || op.instrumento.Tipo != dominio.TipoRecuperacao {
			continue
		}
		if !p.elegivelARecuperacao(op.depois.AlunoID) {
			return errRecuperacaoNaoAplicavel.ComCampo("alteracoes."+itoa(op.indice)+".alunoId", mensagem("RECUPERACAO_NAO_APLICAVEL"))
		}
	}
	return nil
}

// elegivelARecuperacao diz se o aluno pode fazer a recuperação do período: a regra é de calculo.ElegivelARecuperacao,
// sobre a nota do período inteiro sem a recuperação (na mista também, D-83 A).
func (p *periodoCarregado) elegivelARecuperacao(alunoID uuid.UUID) bool {
	semRecuperacao := p.efetivo
	semRecuperacao.Recuperacao = calculo.RecuperacaoNenhuma // só para obter N_orig: os instrumentos de recuperação ficam fora
	_, nota := calculo.NotaDoPeriodoComposta(p.comp, p.estados[alunoID], p.m.DoAluno(alunoID), semRecuperacao)
	return calculo.ElegivelARecuperacao(nota, p.efetivo)
}

// montarOperacoes confere cada item contra o banco (instrumento do contexto, aluno da turma, valor do
// instrumento) e separa o que muda do que já está como pedido.
//
// ler devolve (e trava) os instrumentos do lote que são do contexto: os do vínculo e do período, no lançamento de notas;
// os de exame do vínculo (periodoID nil), no lançamento do exame.
func montarOperacoes(ctx context.Context, d Dados, c contexto, turmaID, periodoID uuid.UUID, itens []item,
	ler func(ids []uuid.UUID) ([]dominio.Instrumento, error)) ([]operacao, map[uuid.UUID]bool, error) {
	ids := make([]uuid.UUID, 0, len(itens))
	vistos := map[uuid.UUID]bool{}
	for _, it := range itens {
		if !vistos[it.alt.InstrumentoID] {
			vistos[it.alt.InstrumentoID] = true
			ids = append(ids, it.alt.InstrumentoID)
		}
	}
	// O filtro do vínculo e do período está no SQL: instrumento alheio não é travado nem tem as notas lidas. A
	// conferência abaixo, item a item, continua como segunda barreira.
	lidos, err := ler(ids)
	if err != nil {
		return nil, nil, err
	}
	instrumentos := make(map[uuid.UUID]dominio.Instrumento, len(lidos))
	doLote := make([]uuid.UUID, 0, len(lidos))
	for _, i := range lidos {
		instrumentos[i.ID] = i
		doLote = append(doLote, i.ID)
	}
	alunosDaTurma, err := d.Alunos(ctx, turmaID, true) // inativos aceitam lançamento, como na grade de objetivos
	if err != nil {
		return nil, nil, err
	}
	alunos := make(map[uuid.UUID]bool, len(alunosDaTurma))
	for _, a := range alunosDaTurma {
		alunos[a.ID] = true
	}
	gravadas, err := d.NotasDosInstrumentos(ctx, doLote)
	if err != nil {
		return nil, nil, err
	}
	atuais := make(map[chaveNota]*dominio.NotaLancada, len(gravadas))
	aplicadoAntes := map[uuid.UUID]bool{}
	for i := range gravadas {
		atuais[chaveNota{gravadas[i].InstrumentoID, gravadas[i].AlunoID}] = &gravadas[i]
		if gravadas[i].Valor != nil {
			aplicadoAntes[gravadas[i].InstrumentoID] = true
		}
	}

	var ops []operacao
	for _, it := range itens {
		prefixo := "alteracoes." + itoa(it.indice) + "."
		inst, ok := instrumentos[it.alt.InstrumentoID]
		if !ok || !inst.Ativo || inst.TurmaDisciplinaID != c.td || inst.PeriodoID != periodoID {
			return nil, nil, errInstrumentoForaCtx.ComCampo(prefixo+"instrumentoId", mensagem("INSTRUMENTO_FORA_DO_CONTEXTO"))
		}
		if !alunos[it.alt.AlunoID] {
			return nil, nil, errAlunoForaDaTurma.ComCampo(prefixo+"alunoId", mensagem("ALUNO_FORA_DA_TURMA"))
		}
		var depois *dominio.NotaLancada
		switch it.situacao {
		case pedeNota:
			if err := calculo.ValidarLancamento(it.valor, inst.ValorMaximo); err != nil {
				return nil, nil, erroDoValor(err, it.indice, inst.ValorMaximo)
			}
			v := it.valor
			depois = &dominio.NotaLancada{Valor: &v}
		case pedeAusencia:
			depois = &dominio.NotaLancada{Ausente: true}
		case pedeDispensa:
			if inst.Tipo == dominio.TipoRecuperacao || inst.Tipo == dominio.TipoExame { // sem dispensa (contrato do M9, 3.9 e 3.10)
				var v validacao
				v.erro(prefixo+"dispensado", "campo.sem_dispensa")
				return nil, nil, v.resultado()
			}
			depois = &dominio.NotaLancada{Dispensado: true}
		}
		if inst.Tipo == dominio.TipoRecuperacao && depois != nil {
			// Os instrumentos que ficaram de antes da política mudada são ignorados no cálculo: nada novo neles.
			ef, _, err := perfilDoPeriodo(ctx, d, turmaID, nil)
			if err != nil {
				return nil, nil, err
			}
			if ef.Recuperacao == "" || ef.Recuperacao == calculo.RecuperacaoNenhuma {
				return nil, nil, errRecuperacaoDesligada
			}
		}
		antes := atuais[chaveNota{inst.ID, it.alt.AlunoID}]
		if igual(antes, depois) {
			continue
		}
		if depois != nil {
			depois.InstrumentoID, depois.AlunoID = inst.ID, it.alt.AlunoID
		}
		ops = append(ops, operacao{indice: it.indice, instrumento: inst, antes: antes, depois: depois})
	}
	return ops, aplicadoAntes, nil
}

// igual diz se a situação pedida é a que já está gravada (nil e nil: limpar uma célula já pendente).
func igual(antes, depois *dominio.NotaLancada) bool {
	if antes == nil || depois == nil {
		return antes == nil && depois == nil
	}
	if antes.Ausente != depois.Ausente || antes.Dispensado != depois.Dispensado {
		return false
	}
	if (antes.Valor == nil) != (depois.Valor == nil) {
		return false
	}
	return antes.Valor == nil || antes.Valor.Equal(*depois.Valor)
}

// valoresDaNota é a célula como a auditoria a guarda (contrato do M9, 8.1).
func valoresDaNota(n *dominio.NotaLancada) map[string]any {
	if n == nil {
		return nil
	}
	var valor any
	if n.Valor != nil {
		valor = n.Valor.String()
	}
	return map[string]any{"instrumentoId": n.InstrumentoID.String(), "valor": valor, "ausente": n.Ausente, "dispensado": n.Dispensado}
}

// aplicarOperacao grava (ou apaga) a célula e audita, na transação do lote.
func aplicarOperacao(ctx context.Context, d Dados, ator dominio.Ator, op operacao) error {
	valores := func(n *dominio.NotaLancada) map[string]any {
		v := valoresDaNota(n)
		if v != nil && op.instrumento.Tipo == dominio.TipoExame {
			v["oportunidade"] = op.instrumento.Oportunidade // o exame leva a oportunidade (contrato do M9, 8.1)
		}
		return v
	}
	if op.depois == nil { // limpar: apaga a linha; o valor anterior fica na auditoria
		if err := d.ApagarNota(ctx, op.instrumento.ID, op.antes.AlunoID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "nota_lancada", op.antes.ID, dominio.AcaoExclusao, valores(op.antes), nil, op.antes.AlunoID)
	}
	acao, id := dominio.AcaoAlteracao, uuid.Nil
	if op.antes == nil {
		acao, id = dominio.AcaoCadastro, uuid.New()
	} else {
		id = op.antes.ID
	}
	n := *op.depois
	n.ID, n.LancadoPor = id, ator.UsuarioID
	if err := d.GravarNota(ctx, n); err != nil {
		return err
	}
	return auditar(ctx, d, ator, "nota_lancada", id, acao, valores(op.antes), valores(&n), n.AlunoID)
}

// --- Lote de exame (M9b): o mesmo lote do lançamento de notas, sobre os instrumentos de exame do vínculo. ---

// Lote é um lote já conferido no formato e contra o banco, ainda não gravado. O serviço do exame o usa para aplicar as
// regras próprias dele (períodos fechados, oportunidade e elegibilidade) entre a montagem e a gravação.
type Lote struct {
	ops []operacao
}

// Celula é uma célula que o lote muda: o instrumento, o aluno, a posição do item no lote e se ela será limpa.
type CelulaDoLote struct {
	Instrumento dominio.Instrumento
	AlunoID     uuid.UUID
	Indice      int
	Limpa       bool
}

// PrepararLoteDeExame confere o formato do lote e cada item contra o banco (exame do vínculo, aluno da turma, valor
// do instrumento, sem dispensa), travando os instrumentos com FOR NO KEY UPDATE em ordem de id, e separa o que muda
// do que já está como pedido (idempotente). Não grava nada.
func PrepararLoteDeExame(ctx context.Context, d Dados, v Vinculo, turmaID uuid.UUID, alteracoes []AlteracaoNota) (*Lote, error) {
	itens, err := conferirFormato(LancarNotasReq{Alteracoes: alteracoes})
	if err != nil {
		return nil, err
	}
	c := contexto{acesso: v.Acesso, td: v.TD, disciplina: v.Disciplina}
	ops, _, err := montarOperacoes(ctx, d, c, turmaID, uuid.Nil, itens,
		func(ids []uuid.UUID) ([]dominio.Instrumento, error) {
			return d.InstrumentosDeExameParaLancar(ctx, v.TD, ids)
		})
	if err != nil {
		return nil, err
	}
	return &Lote{ops: ops}, nil
}

// Celulas são as células que o lote muda (as que já estão como pedido não entram).
func (l *Lote) Celulas() []CelulaDoLote {
	out := make([]CelulaDoLote, 0, len(l.ops))
	for _, op := range l.ops {
		aluno := uuid.Nil
		if op.depois != nil {
			aluno = op.depois.AlunoID
		} else if op.antes != nil {
			aluno = op.antes.AlunoID
		}
		out = append(out, CelulaDoLote{Instrumento: op.instrumento, AlunoID: aluno, Indice: op.indice, Limpa: op.depois == nil})
	}
	return out
}

// Gravar aplica o lote e audita cada célula na transação do chamador. Devolve se alguma célula ficou com valor, ausência
// ou dispensa (limpar não trava o perfil).
func (l *Lote) Gravar(ctx context.Context, d Dados, ator dominio.Ator) (bool, error) {
	gravou := false
	for _, op := range l.ops {
		if err := aplicarOperacao(ctx, d, ator, op); err != nil {
			return false, err
		}
		gravou = gravou || op.depois != nil
	}
	return gravou, nil
}

// MotivoDoPrimeiroLancamento é o motivo da trava do perfil registrado na auditoria (lançamento de nota ou de exame).
const MotivoDoPrimeiroLancamento = motivoPrimeiroLancamento
