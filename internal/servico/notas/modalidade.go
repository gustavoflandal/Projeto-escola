package notas

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Quem escolhe a modalidade de um período (provisório da D-87): a administração e a coordenação; o
// professor só vê. Um ponto só, para a troca da resposta ficar pequena.
func podeEscolherModalidade(ator dominio.Ator) bool { return ator.VeEscolaToda() }

// Limites dos pesos da mista de um período (contrato do M9, 3.1): 0,01 a 0,99, duas casas, soma 1.
const casasPesoMista = 2

var (
	pesoMistaMinimo = decimal.RequireFromString("0.01")
	pesoMistaMaximo = decimal.RequireFromString("0.99")
	umInteiro       = decimal.NewFromInt(1)
)

func pesosParaDTO(c calculo.Composicao) *PesosMistaDTO {
	if c.Modalidade != calculo.ModalidadeMista {
		return nil
	}
	return &PesosMistaDTO{Objetivos: textoDecimal(c.PesoObjetivos), Notas: textoDecimal(c.PesoNotas)}
}

// ConsultarModalidades devolve a modalidade de cada período da disciplina da turma, com o que ainda
// pode mudar (9.1). Qualquer ator com vínculo com a turma lê; sem vínculo, 404.
func (s *Servico) ConsultarModalidades(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID uuid.UUID) (*ModalidadesDaDisciplina, error) {
	var out *ModalidadesDaDisciplina
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		periodos, err := d.PeriodosDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		pt, err := d.PerfilDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		linhas, err := d.ModalidadesDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		porPeriodo := map[uuid.UUID]*dominio.ModalidadePeriodo{}
		for i := range linhas {
			if linhas[i].TurmaDisciplinaID == c.td {
				porPeriodo[linhas[i].PeriodoID] = &linhas[i]
			}
		}
		editavel := podeEscolherModalidade(ator) && (c.acesso.Vinculo.TurmaAtiva || ator.EhAdmin())

		out = &ModalidadesDaDisciplina{Disciplina: c.disciplina, Padrao: string(padraoDe(pt.Perfil))}
		for _, m := range pt.Perfil.Modalidades {
			out.Permitidas = append(out.Permitidas, string(m))
		}
		for _, per := range periodos {
			fech, err := d.BuscarFechamento(ctx, c.td, per.ID)
			if err != nil {
				return err
			}
			linha := porPeriodo[per.ID]
			item := PeriodoModalidade{PeriodoID: per.ID, Numero: per.Numero, Origem: "padrao", Fechado: fech != nil}
			if linha != nil {
				item.Origem = "definida"
			}
			// temLancamento reflete os lançamentos que existem, com o período aberto ou fechado (9.1).
			if item.TemLancamento, err = d.ExisteLancamentoNoPeriodo(ctx, c.td, per.ID); err != nil {
				return err
			}
			var comp calculo.Composicao
			if fech != nil {
				// O período fechado vale pela composição congelada, nunca pela atual (contrato do M9, 3.8).
				comp, err = composicaoFechada(ctx, d, fech.ID, linha, pt.Perfil)
				if err != nil {
					return err
				}
			} else {
				comp = perfil.ModalidadeEfetiva(linha, pt.Perfil)
			}
			item.Modalidade, item.Pesos = string(comp.Modalidade), pesosParaDTO(comp)
			item.PodeAlterarModalidade = editavel && !item.Fechado && !item.TemLancamento
			item.PodeAlterarPesos = editavel && !item.Fechado && comp.Modalidade == calculo.ModalidadeMista
			out.Periodos = append(out.Periodos, item)
		}
		return nil
	})
	return out, err
}

// padraoDe devolve a modalidade padrão do perfil; o valor vazio vale "objetivos".
func padraoDe(p dominio.PerfilAvaliacao) dominio.ModalidadeAvaliacao {
	if p.ModalidadePadrao == "" {
		return dominio.ModalidadeObjetivos
	}
	return p.ModalidadePadrao
}

// composicaoFechada devolve a composição congelada em nota_fechada. Um fechamento sem nenhuma linha de
// aluno (turma sem alunos ativos) não congelou nada: vale a linha do vínculo, ou o padrão.
func composicaoFechada(ctx context.Context, d Dados, fechamentoID uuid.UUID, linha *dominio.ModalidadePeriodo, p dominio.PerfilAvaliacao) (calculo.Composicao, error) {
	m, pesos, err := d.ComposicaoFechada(ctx, fechamentoID)
	if err != nil {
		return calculo.Composicao{}, err
	}
	if m == "" {
		return perfil.ModalidadeEfetiva(linha, p), nil
	}
	c := calculo.Composicao{Modalidade: calculo.Modalidade(m)}
	if pesos != nil {
		c.PesoObjetivos, c.PesoNotas = pesos.Objetivos, pesos.Notas
	}
	return c, nil
}

// pedido é uma alteração de período já convertida e validada no formato.
type pedido struct {
	indice     int
	periodoID  uuid.UUID
	modalidade dominio.ModalidadeAvaliacao
	pesos      *dominio.PesosMista
}

// converterPedidos confere o formato do corpo (400): modalidade conhecida; pesos obrigatórios na mista,
// proibidos fora dela, de 0,01 a 0,99, com duas casas e somando 1.
func converterPedidos(req AlterarModalidadesReq) ([]pedido, error) {
	var v validacao
	if len(req.Periodos) == 0 {
		v.erro("periodos", "campo.lista_vazia")
	}
	out := make([]pedido, 0, len(req.Periodos))
	vistos := map[uuid.UUID]bool{}
	for i, p := range req.Periodos {
		prefixo := "periodos." + itoa(i) + "."
		ped := pedido{indice: i, periodoID: p.PeriodoID, modalidade: dominio.ModalidadeAvaliacao(p.Modalidade)}
		if !ped.modalidade.Valida() {
			v.erro(prefixo+"modalidade", "campo.invalido")
		}
		if vistos[p.PeriodoID] {
			v.erro(prefixo+"periodoId", "campo.repetido")
		}
		vistos[p.PeriodoID] = true
		switch {
		case ped.modalidade == dominio.ModalidadeMista && p.Pesos == nil:
			v.erro(prefixo+"pesos", "campo.pesos_ausentes")
		case ped.modalidade != dominio.ModalidadeMista && p.Pesos != nil:
			v.erro(prefixo+"pesos", "campo.pesos_fora_mista")
		case p.Pesos != nil:
			po, okO := p.Pesos.Objetivos.Valor()
			pn, okN := p.Pesos.Notas.Valor()
			switch {
			case !okO || !okN:
				v.erro(prefixo+"pesos", "campo.numero")
			case po.LessThan(pesoMistaMinimo) || po.GreaterThan(pesoMistaMaximo) || pn.LessThan(pesoMistaMinimo) || pn.GreaterThan(pesoMistaMaximo) ||
				!po.Equal(po.Truncate(casasPesoMista)) || !pn.Equal(pn.Truncate(casasPesoMista)):
				v.erro(prefixo+"pesos", "campo.pesos_intervalo")
			case !po.Add(pn).Equal(umInteiro):
				v.erro(prefixo+"pesos", "campo.pesos_soma")
			default:
				ped.pesos = &dominio.PesosMista{Objetivos: po, Notas: pn}
			}
		}
		out = append(out, ped)
	}
	return out, v.resultado()
}

// valoresDaModalidade é o valor anterior e o novo da auditoria de modalidade_periodo (contrato do M9, 8.1).
func valoresDaModalidade(c calculo.Composicao) map[string]any {
	v := map[string]any{"modalidade": string(c.Modalidade), "pesoObjetivos": nil, "pesoNotas": nil}
	if c.Modalidade == calculo.ModalidadeMista {
		v["pesoObjetivos"], v["pesoNotas"] = c.PesoObjetivos.String(), c.PesoNotas.String()
	}
	return v
}

// AlterarModalidades grava a modalidade de períodos da disciplina da turma (PUT, 9.1), numa transação.
// Só a administração e a coordenação (provisório da D-87); o professor com vínculo recebe 403 e quem não
// tem vínculo, 404. A modalidade só muda com o período aberto e sem lançamento; os pesos da mista, com o
// período aberto. O mesmo valor não grava nem audita (idempotente).
func (s *Servico) AlterarModalidades(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID uuid.UUID, req AlterarModalidadesReq) (*ModalidadesDaDisciplina, error) {
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		c, err := resolver(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		if !podeEscolherModalidade(ator) {
			return autorizacao.ErrSemPermissao
		}
		if !c.acesso.Vinculo.TurmaAtiva && !ator.EhAdmin() {
			return autorizacao.ErrTurmaInativa
		}
		pedidos, err := converterPedidos(req)
		if err != nil {
			return err
		}
		// Segura o vínculo: um lançamento concorrente espera, e o primeiro lançamento não passa por uma troca
		// de modalidade que já conferiu "sem lançamento".
		if err := d.TravarTurmaDisciplina(ctx, c.td); err != nil {
			return err
		}
		pt, err := d.PerfilDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		for _, p := range pedidos {
			if err := s.aplicarPedido(ctx, d, ator, c, turmaID, pt.Perfil, p); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.ConsultarModalidades(ctx, ator, turmaID, disciplinaID)
}

func (s *Servico) aplicarPedido(ctx context.Context, d Dados, ator dominio.Ator, c contexto, turmaID uuid.UUID, p dominio.PerfilAvaliacao, ped pedido) error {
	prefixo := "periodos." + itoa(ped.indice) + "."
	if _, err := periodoDaTurma(ctx, d, turmaID, ped.periodoID); err != nil {
		return err
	}
	fech, err := d.BuscarFechamento(ctx, c.td, ped.periodoID)
	if err != nil {
		return err
	}
	if fech != nil {
		return errPeriodoFechado.ComCampo(prefixo+"periodoId", mensagem("PERIODO_FECHADO"))
	}
	if !slices.Contains(p.Modalidades, ped.modalidade) {
		return errModalidadeNaoPermit.ComCampo(prefixo+"modalidade", mensagem("MODALIDADE_NAO_PERMITIDA"))
	}
	linha, err := d.ModalidadeDoPeriodo(ctx, c.td, ped.periodoID)
	if err != nil {
		return err
	}
	antes := perfil.ModalidadeEfetiva(linha, p)
	depois := calculo.Composicao{Modalidade: calculo.Modalidade(ped.modalidade)}
	if ped.pesos != nil {
		depois.PesoObjetivos, depois.PesoNotas = ped.pesos.Objetivos, ped.pesos.Notas
	}
	if antes.Modalidade == depois.Modalidade && antes.PesoObjetivos.Equal(depois.PesoObjetivos) && antes.PesoNotas.Equal(depois.PesoNotas) {
		return nil // o mesmo valor: nada a gravar nem a auditar
	}
	if antes.Modalidade != depois.Modalidade {
		tem, err := d.ExisteLancamentoNoPeriodo(ctx, c.td, ped.periodoID)
		if err != nil {
			return err
		}
		if tem {
			return errModalidadeComLanc.ComCampo(prefixo+"modalidade", mensagem("MODALIDADE_COM_LANCAMENTO"))
		}
	}
	id, err := d.GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{
		TurmaDisciplinaID: c.td, PeriodoID: ped.periodoID, Modalidade: ped.modalidade, Pesos: ped.pesos, AlteradoPor: ator.UsuarioID,
	})
	if err != nil {
		return err
	}
	acao := dominio.AcaoAlteracao
	if linha == nil {
		acao = dominio.AcaoCadastro
	}
	return auditar(ctx, d, ator, "modalidade_periodo", id, acao, valoresDaModalidade(antes), valoresDaModalidade(depois))
}
