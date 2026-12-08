package notas

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Limites do instrumento (contrato do M9, 3.2). O tamanho dos textos e as casas estão em dominio.
var (
	pesoInstrumentoMinimo = decimal.RequireFromString("0.1")
	pesoInstrumentoMaximo = decimal.NewFromInt(10)
	valorMaximoLimite     = decimal.NewFromInt(1000)
)

// instrumentoParaDTO converte o instrumento; totais e aplicado só vêm quando o chamador os calculou.
func instrumentoParaDTO(i dominio.Instrumento, totais *TotaisInstrumento, aplicado *bool) InstrumentoDTO {
	dto := InstrumentoDTO{
		ID: i.ID, Tipo: string(i.Tipo), Referencia: i.Referencia, Descricao: i.Descricao, Data: i.Data,
		ValorMaximo: textoDecimal(i.ValorMaximo), PoliticaAusencia: string(i.Politica),
		Ativo: i.Ativo, Totais: totais, Aplicado: aplicado,
	}
	if i.Tipo == dominio.TipoExame { // o exame não tem peso, e sim oportunidade
		o := i.Oportunidade
		dto.Oportunidade = &o
	} else {
		dto.Peso = textoDecimal(i.Peso)
	}
	return dto
}

// valoresDoInstrumento é o instrumento como a auditoria o guarda: decimais em texto canônico.
func valoresDoInstrumento(i dominio.Instrumento) map[string]any {
	v := map[string]any{
		"turmaDisciplinaId": i.TurmaDisciplinaID.String(), "periodoId": i.PeriodoID.String(), "tipo": string(i.Tipo),
		"referencia": i.Referencia, "descricao": i.Descricao, "peso": textoDecimal(i.Peso),
		"valorMaximo": textoDecimal(i.ValorMaximo), "data": i.Data.String(), "politicaAusencia": string(i.Politica), "ativo": i.Ativo,
	}
	if i.Tipo == dominio.TipoExame { // sem período nem peso, com a oportunidade (contrato do M9, 8.1)
		v["periodoId"], v["peso"], v["oportunidade"] = "", "", i.Oportunidade
	}
	return v
}

// validarCamposDoInstrumento confere o formato dos campos de um instrumento (400, um item por campo):
// tipo e política conhecidos, referência de até 20 caracteres, descrição de 1 a 500, peso de 0,1 a 10,0
// com uma casa, valor máximo maior que zero e até 1000 com até duas casas (contrato do M9, 3.2).
func validarCamposDoInstrumento(v *validacao, i dominio.Instrumento, pesoValido, maximoValido bool) {
	if !i.Tipo.Valido() {
		v.erro("tipo", "campo.invalido")
	}
	if tamanho(i.Referencia) > dominio.MaxReferenciaInstrumento {
		v.erro("referencia", "campo.tamanho")
	}
	if n := tamanho(i.Descricao); n < 1 || n > dominio.MaxDescricaoInstrumento {
		v.erro("descricao", "campo.tamanho")
	}
	switch {
	case i.Tipo == dominio.TipoExame: // o exame não tem peso (a conferência de "sem peso" é do chamador)
	case !pesoValido:
		v.erro("peso", "campo.numero")
	case i.Peso.LessThan(pesoInstrumentoMinimo) || i.Peso.GreaterThan(pesoInstrumentoMaximo):
		v.erro("peso", "campo.intervalo")
	case !i.Peso.Equal(i.Peso.Truncate(dominio.CasasPesoInstrumento)):
		v.erro("peso", "campo.casas")
	}
	switch {
	case !maximoValido:
		v.erro("valorMaximo", "campo.numero")
	case !i.ValorMaximo.IsPositive() || i.ValorMaximo.GreaterThan(valorMaximoLimite):
		v.erro("valorMaximo", "campo.intervalo")
	case !i.ValorMaximo.Equal(i.ValorMaximo.Truncate(dominio.CasasValorMaximo)):
		v.erro("valorMaximo", "campo.casas")
	}
	switch {
	case !i.Politica.Valida():
		v.erro("politicaAusencia", "campo.invalido")
	case (i.Tipo == dominio.TipoRecuperacao || i.Tipo == dominio.TipoExame) && i.Politica != dominio.AusenciaFora:
		v.erro("politicaAusencia", "campo.so_fora") // a falta na recuperação e no exame nunca vale zero (D-82)
	}
}

// dataNoPeriodo diz se a data está dentro do período, inclusive nas pontas. Compara os dias, não os instantes.
func dataNoPeriodo(data dominio.Data, p dominio.Periodo) bool {
	d := data.String()
	return d >= p.Inicio.String() && d <= p.Fim.String()
}

// ListarInstrumentos devolve os instrumentos da disciplina da turma no período, com as contagens de cada
// um (9.3). Qualquer ator com vínculo com a turma lê (as mesmas regras de vínculo dos objetivos).
func (s *Servico) ListarInstrumentos(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID, periodoID uuid.UUID, incluirInativos bool) (*ListaInstrumentos, error) {
	var out *ListaInstrumentos
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		if _, err := periodoDaTurma(ctx, d, turmaID, periodoID); err != nil {
			return err
		}
		p, err := carregarPeriodo(ctx, d, c, turmaID, periodoID)
		if err != nil {
			return err
		}
		todos, err := d.InstrumentosDoVinculo(ctx, c.td, periodoID, incluirInativos)
		if err != nil {
			return err
		}
		out = &ListaInstrumentos{Modalidade: string(p.comp.Modalidade), Fechado: p.fech != nil, Fechamento: p.fech,
			Perfil:       PerfilEscala{Escala: perfil.Resumo(p.efetivo, p.versao, p.quantidade).Escala},
			Instrumentos: make([]InstrumentoDTO, 0, len(todos))}
		for _, i := range todos {
			m := p.mediaDoInstrumento(i)
			totais := &TotaisInstrumento{Lancados: m.Lancados, Ausentes: m.Ausentes, Dispensados: m.Dispensados, Pendentes: m.Pendentes}
			aplicado := m.Aplicado
			out.Instrumentos = append(out.Instrumentos, instrumentoParaDTO(i, totais, &aplicado))
		}
		return nil
	})
	return out, err
}

// CriarInstrumento cadastra um instrumento da disciplina da turma no período (POST, 9.3). Só quem lança
// na disciplina (o professor dela, o regente) e a administração; a coordenação e o professor da turma
// sem a disciplina recebem 403. O período precisa estar aberto e ser avaliado por notas ou mista.
func (s *Servico) CriarInstrumento(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, req NovoInstrumentoReq) (*InstrumentoDTO, error) {
	var out *InstrumentoDTO
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, req.DisciplinaID)
		if err != nil {
			return err
		}
		if err := exigirLancar(c); err != nil {
			return err
		}
		i := dominio.Instrumento{
			ID: uuid.New(), TurmaDisciplinaID: c.td, PeriodoID: req.PeriodoID, Tipo: dominio.TipoInstrumento(req.Tipo),
			Referencia: strings.TrimSpace(req.Referencia), Descricao: strings.TrimSpace(req.Descricao), Data: req.Data,
			Politica: dominio.PoliticaAusencia(req.PoliticaAusencia), Ativo: true, CriadoPor: ator.UsuarioID, CriadoEm: s.relogio(),
		}
		var v validacao
		pesoValido, maximoValido := true, true
		i.Peso, pesoValido = req.Peso.Valor()
		i.ValorMaximo, maximoValido = req.ValorMaximo.Valor()
		semMedia := i.Tipo == dominio.TipoRecuperacao || i.Tipo == dominio.TipoExame
		if semMedia && req.PoliticaAusencia == "" { // na recuperação e no exame a ausência é sempre "fora"
			i.Politica = dominio.AusenciaFora
		}
		exame := i.Tipo == dominio.TipoExame
		if exame {
			if req.PeriodoID != uuid.Nil {
				v.erro("periodoId", "campo.sem_periodo")
			}
			if !i.Peso.IsZero() || !pesoValido {
				v.erro("peso", "campo.sem_peso")
			}
			switch {
			case req.Oportunidade == nil:
				v.erro("oportunidade", "campo.obrigatorio")
			case *req.Oportunidade < 1 || *req.Oportunidade > 3:
				v.erro("oportunidade", "campo.intervalo")
			default:
				i.Oportunidade = *req.Oportunidade
			}
		} else if req.Oportunidade != nil {
			v.erro("oportunidade", "campo.invalido")
		}
		validarCamposDoInstrumento(&v, i, pesoValido, maximoValido)
		if req.Data.IsZero() {
			v.erro("data", "campo.obrigatorio")
		}
		if err := v.resultado(); err != nil {
			return err
		}
		if exame {
			dto, err := criarExame(ctx, d, ator, c, turmaID, i)
			out = dto
			return err
		}
		per, err := periodoDaTurma(ctx, d, turmaID, req.PeriodoID)
		if err != nil {
			return err
		}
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
		comp, err := modalidadeAberta(ctx, d, c, turmaID, req.PeriodoID)
		if err != nil {
			return err
		}
		if !dominio.ModalidadeAvaliacao(comp.Modalidade).AceitaNotas() {
			return errModalidadeIncompat
		}
		if i.Tipo == dominio.TipoRecuperacao {
			if err := exigirRecuperacaoLigada(ctx, d, turmaID); err != nil {
				return err
			}
		}
		if err := conferirDataNoPeriodo(i, per); err != nil {
			return err
		}
		if err := d.CriarInstrumento(ctx, i); err != nil {
			return err
		}
		dto := instrumentoParaDTO(i, nil, nil)
		out = &dto
		return auditar(ctx, d, ator, "instrumento", i.ID, dominio.AcaoCadastro, nil, valoresDoInstrumento(i))
	})
	return out, err
}

// exigirRecuperacaoLigada recusa a recuperação com a forma "nenhuma" no perfil atual da turma (422).
func exigirRecuperacaoLigada(ctx context.Context, d Dados, turmaID uuid.UUID) error {
	ef, _, err := perfilDoPeriodo(ctx, d, turmaID, nil)
	if err != nil {
		return err
	}
	if ef.Recuperacao == "" || ef.Recuperacao == calculo.RecuperacaoNenhuma {
		return errRecuperacaoDesligada
	}
	return nil
}

// conferirDataNoPeriodo confere a data do instrumento: a do instrumento comum, dentro do período; a da recuperação,
// a partir do início do período e sem limite no fim, porque ela costuma ser aplicada depois (contrato do M9, 3.2).
func conferirDataNoPeriodo(i dominio.Instrumento, per dominio.Periodo) error {
	if i.Tipo == dominio.TipoRecuperacao {
		if i.Data.String() < per.Inicio.String() {
			return errDataForaDoPeriodo.ComCampo("data", mensagem("campo.data_recuperacao"))
		}
		return nil
	}
	if !dataNoPeriodo(i.Data, per) {
		return errDataForaDoPeriodo.ComCampo("data", mensagem("DATA_FORA_DO_PERIODO"))
	}
	return nil
}

// criarExame cadastra o exame final da disciplina (M9b, contrato do M9, 3.10): sem período, com oportunidade, e valendo
// nas três modalidades. O perfil que decide é o da linha (PerfilDaLinha): com 0 oportunidades, EXAME_DESLIGADO; com a
// oportunidade acima do máximo, OPORTUNIDADE_INVALIDA. A data é depois do fim do último período, sem limite no fim.
func criarExame(ctx context.Context, d Dados, ator dominio.Ator, c contexto, turmaID uuid.UUID, i dominio.Instrumento) (*InstrumentoDTO, error) {
	if err := d.TravarVinculoParaLancar(ctx, c.td); err != nil {
		return nil, err
	}
	ef, _, err := PerfilDaLinha(ctx, d, turmaID, c.td)
	if err != nil {
		return nil, err
	}
	if ef.ExameOportunidades == 0 {
		return nil, errExameDesligado
	}
	if i.Oportunidade > ef.ExameOportunidades {
		return nil, errOportunidadeInvalida.ComCampo("oportunidade", mensagem("OPORTUNIDADE_INVALIDA"))
	}
	if err := conferirExameNovo(ctx, d, c.td, i); err != nil {
		return nil, err
	}
	if err := d.CriarInstrumento(ctx, i); err != nil {
		return nil, err
	}
	dto := instrumentoParaDTO(i, nil, nil)
	return &dto, auditar(ctx, d, ator, "instrumento", i.ID, dominio.AcaoCadastro, nil, valoresDoInstrumento(i))
}

// conferirExameNovo confere a data (depois do fim do último período) e a unicidade da oportunidade entre os exames
// ativos do vínculo; ignora o próprio instrumento (reativação e edição).
func conferirExameNovo(ctx context.Context, d Dados, td uuid.UUID, i dominio.Instrumento) error {
	fim, err := d.FimDoUltimoPeriodo(ctx, td)
	if err != nil {
		return err
	}
	if i.Data.String() <= fim.String() {
		return errDataForaDoPeriodo.ComCampo("data", mensagem("campo.data_exame"))
	}
	if !i.Ativo {
		return nil
	}
	existentes, err := d.ExamesDoVinculo(ctx, td, false)
	if err != nil {
		return err
	}
	for _, e := range existentes {
		if e.ID != i.ID && e.Oportunidade == i.Oportunidade {
			var v validacao
			v.erro("oportunidade", "campo.oportunidade_repetida")
			return v.resultado()
		}
	}
	return nil
}

// EditarInstrumento altera campos de um instrumento, ou o desativa e reativa (PATCH, 9.3). O instrumento de
// outra turma, ou de vínculo fora do alcance, responde 404; com vínculo na turma e sem a disciplina, 403.
// Só os campos que mudaram são gravados e auditados; sem mudança, nada é gravado.
func (s *Servico) EditarInstrumento(ctx context.Context, ator dominio.Ator, id uuid.UUID, req EditarInstrumentoReq) (*ResultadoEdicaoInstrumento, error) {
	var out *ResultadoEdicaoInstrumento
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		atual, c, turmaID, err := instrumentoDoAtor(ctx, d, ator, id)
		if err != nil {
			return err
		}
		if err := exigirLancar(c); err != nil {
			return err
		}
		if err := d.TravarVinculoParaLancar(ctx, c.td); err != nil {
			return err
		}
		// Relê com a trava de linha: a troca de tipo e a redução do máximo se serializam com o lançamento.
		if atual, err = d.BuscarInstrumento(ctx, id, true); err != nil || atual == nil {
			if err == nil {
				err = errInstrumentoNaoEncontr
			}
			return err
		}
		novo := *atual
		aplicarEdicao(&novo, req)
		var v validacao
		pesoValido := req.Peso == nil || !req.Peso.Invalida
		maximoValido := req.ValorMaximo == nil || !req.ValorMaximo.Invalida
		validarCamposDoInstrumento(&v, novo, pesoValido, maximoValido)
		if (atual.Tipo == dominio.TipoExame) != (novo.Tipo == dominio.TipoExame) {
			v.erro("tipo", "campo.tipo_exame") // o exame não tem período nem peso: não se troca de ou para exame
		}
		if novo.Tipo == dominio.TipoExame && req.Peso != nil {
			v.erro("peso", "campo.sem_peso")
		}
		if req.Data != nil && req.Data.IsZero() {
			v.erro("data", "campo.obrigatorio")
		}
		if err := v.resultado(); err != nil {
			return err
		}

		antes, depois := diferencas(*atual, novo)
		if len(antes) == 0 {
			dto := instrumentoParaDTO(*atual, nil, nil)
			out = &ResultadoEdicaoInstrumento{Instrumento: dto}
			return nil
		}
		_, mudouData := depois["data"]
		_, mudouAtivo := depois["ativo"]
		if atual.Tipo == dominio.TipoExame {
			// O exame não tem período, nem fechamento: a data e a oportunidade ativa são conferidas.
			if mudouData || mudouAtivo {
				if err := conferirExameNovo(ctx, d, c.td, novo); err != nil {
					return err
				}
			}
		} else {
			fech, err := d.BuscarFechamento(ctx, c.td, atual.PeriodoID)
			if err != nil {
				return err
			}
			if fech != nil {
				return errPeriodoFechado
			}
			if mudouData {
				per, err := periodoDaTurma(ctx, d, turmaID, atual.PeriodoID)
				if err != nil {
					return err
				}
				if err := conferirDataNoPeriodo(novo, per); err != nil {
					return err
				}
			}
		}
		if _, mudouTipo := depois["tipo"]; mudouTipo {
			if novo.Tipo == dominio.TipoRecuperacao {
				if err := exigirRecuperacaoLigada(ctx, d, turmaID); err != nil {
					return err
				}
			}
			n, err := d.ContarLancamentosDoInstrumento(ctx, id)
			if err != nil {
				return err
			}
			if n > 0 {
				return errTipoComNotas.ComCampo("tipo", mensagem("TIPO_COM_NOTAS"))
			}
		}
		if novo.ValorMaximo.LessThan(atual.ValorMaximo) {
			acima, err := d.AlunosComNotaAcima(ctx, id, novo.ValorMaximo)
			if err != nil {
				return err
			}
			if len(acima) > 0 {
				e := errNotaAcimaDoMaximo
				for _, a := range acima {
					e = e.ComCampo("alunos."+a.String(), mensagem("NOTA_ACIMA_DO_MAXIMO"))
				}
				return e
			}
		}
		if err := d.AtualizarInstrumento(ctx, novo, ator.UsuarioID); err != nil {
			return err
		}
		acao := dominio.AcaoAlteracao
		if atual.Ativo && !novo.Ativo {
			acao = dominio.AcaoExclusao // desativação lógica (regra 6), como a do objetivo
		}
		if err := auditar(ctx, d, ator, "instrumento", id, acao, antes, depois); err != nil {
			return err
		}
		_, p := depois["peso"]
		_, m := depois["valorMaximo"]
		_, pol := depois["politicaAusencia"]
		_, at := depois["ativo"]
		out = &ResultadoEdicaoInstrumento{Instrumento: instrumentoParaDTO(novo, nil, nil), MediasAfetadas: p || m || pol || at}
		return nil
	})
	return out, err
}

// instrumentoDoAtor lê o instrumento e o contexto do ator na turma dele. Instrumento inexistente, ou de turma
// fora do alcance, é o mesmo 404 (não revela a existência).
func instrumentoDoAtor(ctx context.Context, d Dados, ator dominio.Ator, id uuid.UUID) (*dominio.Instrumento, contexto, uuid.UUID, error) {
	i, err := d.BuscarInstrumento(ctx, id, false)
	if err != nil {
		return nil, contexto{}, uuid.Nil, err
	}
	if i == nil {
		return nil, contexto{}, uuid.Nil, errInstrumentoNaoEncontr
	}
	turmaID, err := d.TurmaDoTurmaDisciplina(ctx, i.TurmaDisciplinaID)
	if err != nil {
		return nil, contexto{}, uuid.Nil, err
	}
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if errors.Is(err, autorizacao.ErrNaoEncontrada) {
		return nil, contexto{}, uuid.Nil, errInstrumentoNaoEncontr
	}
	if err != nil {
		return nil, contexto{}, uuid.Nil, err
	}
	ref, err := d.BuscarDisciplinaDoVinculo(ctx, i.TurmaDisciplinaID)
	if err != nil {
		return nil, contexto{}, uuid.Nil, err
	}
	return i, contexto{acesso: acesso, td: i.TurmaDisciplinaID, disciplina: ref}, turmaID, nil
}

// aplicarEdicao passa para o instrumento os campos presentes no PATCH (já cortados nas pontas).
func aplicarEdicao(i *dominio.Instrumento, r EditarInstrumentoReq) {
	if r.Tipo != nil {
		i.Tipo = dominio.TipoInstrumento(*r.Tipo)
	}
	if r.Referencia != nil {
		i.Referencia = strings.TrimSpace(*r.Referencia)
	}
	if r.Descricao != nil {
		i.Descricao = strings.TrimSpace(*r.Descricao)
	}
	if r.Peso != nil && !r.Peso.Invalida {
		i.Peso = r.Peso.Decimal
	}
	if r.ValorMaximo != nil && !r.ValorMaximo.Invalida {
		i.ValorMaximo = r.ValorMaximo.Decimal
	}
	if r.Data != nil {
		i.Data = *r.Data
	}
	if r.PoliticaAusencia != nil {
		i.Politica = dominio.PoliticaAusencia(*r.PoliticaAusencia)
	}
	if r.Ativo != nil {
		i.Ativo = *r.Ativo
	}
}

// diferencas devolve só os campos que mudaram, antes e depois, para a auditoria.
func diferencas(a, b dominio.Instrumento) (antes, depois map[string]any) {
	antes, depois = map[string]any{}, map[string]any{}
	va, vb := valoresDoInstrumento(a), valoresDoInstrumento(b)
	for k, x := range va {
		if x != vb[k] {
			antes[k], depois[k] = x, vb[k]
		}
	}
	return antes, depois
}

// CopiarInstrumentos copia os instrumentos ativos de outra turma ou período para a disciplina e o período
// de destino (POST, RF-NOT-09). Copia tipo, referência, descrição, peso, valor máximo e política, e não as
// notas. A data mantém a distância do início do período de origem, limitada ao fim do de destino. O professor
// só copia de turma e disciplina em que ele lança (senão 404); a administração, de qualquer uma.
func (s *Servico) CopiarInstrumentos(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, req CopiarInstrumentosReq) ([]InstrumentoDTO, error) {
	out := []InstrumentoDTO{}
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, req.Destino.DisciplinaID)
		if err != nil {
			return err
		}
		if err := exigirLancar(c); err != nil {
			return err
		}
		perDestino, err := periodoDaTurma(ctx, d, turmaID, req.Destino.PeriodoID)
		if err != nil {
			return err
		}

		// A origem: sem alcance, 404 (CT-M9-49).
		origem, err := resolver(ctx, d, ator, req.Origem.TurmaID, req.Origem.DisciplinaID)
		if err != nil {
			return err
		}
		if !ator.EhAdmin() && !origem.acesso.PodeLancar(&origem.disciplina.ID) {
			return autorizacao.ErrNaoEncontrada
		}
		perOrigem, err := periodoDaTurma(ctx, d, req.Origem.TurmaID, req.Origem.PeriodoID)
		if err != nil {
			return err
		}

		if err := d.TravarVinculoParaLancar(ctx, c.td); err != nil {
			return err
		}
		fech, err := d.BuscarFechamento(ctx, c.td, req.Destino.PeriodoID)
		if err != nil {
			return err
		}
		if fech != nil {
			return errPeriodoFechado
		}
		comp, err := modalidadeAberta(ctx, d, c, turmaID, req.Destino.PeriodoID)
		if err != nil {
			return err
		}
		if !dominio.ModalidadeAvaliacao(comp.Modalidade).AceitaNotas() {
			return errModalidadeIncompat
		}

		fonte, err := d.InstrumentosDoVinculo(ctx, origem.td, req.Origem.PeriodoID, false)
		if err != nil {
			return err
		}
		// A recuperação copiada precisa de um destino com a recuperação ligada: senão a cópia inteira é recusada.
		for _, f := range fonte {
			if f.Tipo == dominio.TipoRecuperacao {
				if err := exigirRecuperacaoLigada(ctx, d, turmaID); err != nil {
					return err
				}
				break
			}
		}
		agora := s.relogio()
		for _, f := range fonte {
			novo := dominio.Instrumento{
				ID: uuid.New(), TurmaDisciplinaID: c.td, PeriodoID: req.Destino.PeriodoID, Tipo: f.Tipo, Referencia: f.Referencia,
				Descricao: f.Descricao, Peso: f.Peso, ValorMaximo: f.ValorMaximo, Politica: f.Politica, Ativo: true,
				CriadoPor: ator.UsuarioID, CriadoEm: agora,
				Data: dataCopiada(f.Data, perOrigem, perDestino),
			}
			if err := d.CriarInstrumento(ctx, novo); err != nil {
				return err
			}
			depois := valoresDoInstrumento(novo)
			depois["copiadoDe"] = f.ID.String()
			if err := auditar(ctx, d, ator, "instrumento", novo.ID, dominio.AcaoCadastro, nil, depois); err != nil {
				return err
			}
			out = append(out, instrumentoParaDTO(novo, nil, nil))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// dataCopiada mantém a distância, em dias, do início do período de origem e a limita ao destino: nunca antes
// do início nem depois do fim (contrato do M9, 3.2). Só aritmética de calendário.
func dataCopiada(data dominio.Data, origem, destino dominio.Periodo) dominio.Data {
	dias := int(data.Sub(origem.Inicio.Time).Hours() / 24)
	if dias < 0 {
		dias = 0
	}
	nova := dominio.Data{Time: destino.Inicio.AddDate(0, 0, dias)}
	if nova.String() > destino.Fim.String() {
		return destino.Fim
	}
	return nova
}

// calculo.Lancamento do que está gravado; a célula sem linha é pendente.
func lancamentoParaCalculo(n *dominio.NotaLancada) calculo.Lancamento {
	if n == nil {
		return calculo.Lancamento{}
	}
	return calculo.Lancamento{Valor: n.Valor, Ausente: n.Ausente, Dispensado: n.Dispensado}
}
