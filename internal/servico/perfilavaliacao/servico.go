// Package perfilavaliacao é o serviço do perfil de avaliação por ano letivo (M8, ADR-0017; contrato
// docs/arquitetura/marcos/m8-perfil-de-avaliacao.md, seções 5, 6, 8, 9 e 10.2): GET e PUT do
// perfil com os ajustes por série, a validação, a recusa de mudança estrutural com o perfil
// travado, a trava na primeira avaliação e a auditoria.
//
// Fica num pacote irmão de servico/perfil (que é puro, sem banco, e tem 100% de cobertura) para
// não misturar as regras puras com o acesso a dados. O cálculo continua em servico/calculo.
package perfilavaliacao

import (
	"context"
	"reflect"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Dados são as operações de banco de que o serviço precisa.
type Dados interface {
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	AnoLetivoPorID(ctx context.Context, id uuid.UUID) (dominio.AnoLetivo, error)
	PerfilDoAno(ctx context.Context, anoLetivoID uuid.UUID) (dominio.PerfilAvaliacao, error)
	PerfilDoAnoParaAtualizar(ctx context.Context, anoLetivoID uuid.UUID) (dominio.PerfilAvaliacao, error)
	AtualizarPerfil(ctx context.Context, p dominio.PerfilAvaliacao, alteradoPor uuid.UUID) (int, error)
	InserirAjusteSerie(ctx context.Context, perfilID uuid.UUID, a dominio.AjusteSerie) error
	AtualizarAjusteSerie(ctx context.Context, perfilID uuid.UUID, a dominio.AjusteSerie) error
	RemoverAjusteSerie(ctx context.Context, perfilID, ajusteID uuid.UUID) error
	AtualizarPesosDosPeriodos(ctx context.Context, anoLetivoID uuid.UUID, pesos map[int]decimal.Decimal) error
	AlcanceDoPerfil(ctx context.Context, anoLetivoID uuid.UUID) (dominio.AlcancePerfil, error)
	// ModalidadesEmUso serve a MODALIDADE_EM_USO (M9a): as modalidades em uso no ano, contando a padrão
	// informada nos períodos sem linha.
	ModalidadesEmUso(ctx context.Context, anoLetivoID uuid.UUID, padrao dominio.ModalidadeAvaliacao) ([]dominio.ModalidadeAvaliacao, error)
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço do perfil de avaliação.
type Servico struct {
	armazem Armazem
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico { return &Servico{armazem: a} }

// camposEstruturais são os itens travados depois da primeira avaliação (contrato do M8, 6.2), com
// os nomes de campo da API. "periodos.quantidade" muda em PUT /anos-letivos; "periodos.peso" aqui.
var camposEstruturais = []string{
	"escala.minima", "escala.maxima", "escala.casasDecimais", "conversao.forma", "conversao.faixas",
	"mediaFinal", "periodos.quantidade", "periodos.peso", "frequencia.faltaJustificadaConta",
	"expressao.forma", "expressao.conceitos", "modalidades.padrao",
}

// Obter devolve o perfil do ano (GET, 10.2). Administração e coordenação; professor, 403.
func (s *Servico) Obter(ctx context.Context, ator dominio.Ator, anoLetivoID uuid.UUID) (Perfil, error) {
	if err := autorizacao.ExigirLeituraDaEscola(ator); err != nil {
		return Perfil{}, err
	}
	return montar(ctx, s.armazem.Dados(), anoLetivoID)
}

func montar(ctx context.Context, d Dados, anoLetivoID uuid.UUID) (Perfil, error) {
	ano, err := d.AnoLetivoPorID(ctx, anoLetivoID)
	if err != nil {
		return Perfil{}, err
	}
	p, err := d.PerfilDoAno(ctx, anoLetivoID)
	if err != nil {
		return Perfil{}, err
	}
	alcance, err := d.AlcanceDoPerfil(ctx, anoLetivoID)
	if err != nil {
		return Perfil{}, err
	}
	out := Perfil{
		AnoLetivo:      dominio.AnoLetivoResumo{ID: ano.ID, Ano: ano.Ano},
		ModeloOrigem:   p.ModeloOrigem,
		TravadoEm:      p.TravadoEm,
		Corpo:          paraDTO(p, ano.Periodos),
		CamposTravados: []string{},
		Alcance:        alcance,
	}
	if p.TravadoEm != nil {
		out.CamposTravados = slices.Clone(camposEstruturais)
	}
	return out, nil
}

// Atualizar grava o perfil do ano e os seus ajustes por série (PUT, 10.2), numa transação e numa
// versão só. Só a administração. A validação de formato (400) vem antes de abrir a transação; dentro
// dela, o perfil é lido com FOR UPDATE e conferem-se, nesta ordem: a versão (409), os períodos (422),
// os ajustes (400 de id e 422 de sobreposição), os itens estruturais com o perfil travado (422) e as
// turmas sem série (422). Se nada mudou, não sobe a versão nem audita.
func (s *Servico) Atualizar(ctx context.Context, ator dominio.Ator, anoLetivoID uuid.UUID, c Corpo) (Perfil, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return Perfil{}, err
	}
	ent, err := converter(c)
	if err != nil {
		return Perfil{}, err
	}
	var resultado Perfil
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		ano, err := d.AnoLetivoPorID(ctx, anoLetivoID)
		if err != nil {
			return err
		}
		antes, err := d.PerfilDoAnoParaAtualizar(ctx, anoLetivoID)
		if err != nil {
			return err
		}
		if antes.Versao != c.Versao {
			return errDesatualizado
		}
		if err := conferirPeriodos(ano, ent.pesos); err != nil {
			return err
		}
		novo := ent.perfil
		novo.ID, novo.AnoLetivoID, novo.ModeloOrigem, novo.TravadoEm, novo.Versao =
			antes.ID, antes.AnoLetivoID, antes.ModeloOrigem, antes.TravadoEm, antes.Versao
		if !ent.modalidades { // o corpo não trouxe o bloco: valem as modalidades gravadas
			novo.Modalidades, novo.ModalidadePadrao = antes.Modalidades, antes.ModalidadePadrao
			novo.MistaPesoObjetivos, novo.MistaPesoNotas = antes.MistaPesoObjetivos, antes.MistaPesoNotas
		}
		// M9b: o corpo que não traz o bloco da recuperação ou do exame mantém o gravado, e então ele é conferido de
		// novo contra a escala que o corpo traz.
		if !ent.recuperacao {
			novo.Recuperacao = antes.Recuperacao
		}
		if !ent.exame {
			novo.Exame = antes.Exame
		}
		if err := conferirAjustes(&novo, antes); err != nil {
			return err
		}
		if !ent.recuperacao || !ent.exame {
			if err := validarPerfilCompleto(novo); err != nil {
				return err
			}
		}
		if antes.TravadoEm != nil {
			if err := recusarEstrutural(antes, novo, ano, ent.pesos); err != nil {
				return err
			}
		}
		if err := conferirModalidadesRetiradas(ctx, d, anoLetivoID, antes, novo); err != nil {
			return err
		}
		if len(novo.AjustesSerie) > 0 {
			alcance, err := d.AlcanceDoPerfil(ctx, anoLetivoID)
			if err != nil {
				return err
			}
			if alcance.TurmasSemSerie > 0 {
				return erroTurmasSemSerie(alcance.TurmasSemSerie)
			}
		}

		campoAntes, campoDepois := diferenca(CamposParaAuditoria(antes, ano.Periodos),
			CamposParaAuditoria(novo, pesosDoAno(ano, ent.pesos)))
		ajustes := diffAjustes(antes.AjustesSerie, novo.AjustesSerie)
		if len(campoAntes) == 0 && ajustes.vazio() {
			resultado, err = montar(ctx, d, anoLetivoID)
			return err
		}

		versao, err := d.AtualizarPerfil(ctx, novo, ator.UsuarioID)
		if err != nil {
			return err
		}
		if err := d.AtualizarPesosDosPeriodos(ctx, anoLetivoID, pesosAlterados(ano, ent.pesos)); err != nil {
			return err
		}
		campoAntes["versao"], campoDepois["versao"] = antes.Versao, versao
		if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao", antes.ID, dominio.AcaoAlteracao, campoAntes, campoDepois)); err != nil {
			return err
		}
		if err := gravarAjustes(ctx, d, ator, antes.ID, ajustes); err != nil {
			return err
		}
		resultado, err = montar(ctx, d, anoLetivoID)
		return err
	})
	return resultado, err
}

// conferirModalidadesRetiradas recusa (422 MODALIDADE_EM_USO) retirar das permitidas uma modalidade em
// uso: algum período de turma ativa do ano com ela, contando a padrão (nova) nos períodos sem linha
// (contrato do M9, 3.1). Acrescentar é sempre aceito.
func conferirModalidadesRetiradas(ctx context.Context, d Dados, anoLetivoID uuid.UUID, antes, novo dominio.PerfilAvaliacao) error {
	retiradas := perfil.ModalidadesRetiradas(antes, novo)
	if len(retiradas) == 0 {
		return nil
	}
	emUso, err := d.ModalidadesEmUso(ctx, anoLetivoID, novo.ModalidadePadrao)
	if err != nil {
		return err
	}
	for _, m := range retiradas {
		if slices.Contains(emUso, m) {
			return errModalidadeEmUso.ComCampo("modalidades.permitidas", "A modalidade "+string(m)+" está em uso neste ano.")
		}
	}
	return nil
}

// conferirPeriodos exige que o corpo traga exatamente os números dos períodos do ano.
func conferirPeriodos(ano dominio.AnoLetivo, pesos []peso) error {
	vistos := map[int]bool{}
	for _, p := range pesos {
		vistos[p.numero] = true
	}
	ok := len(pesos) == len(ano.Periodos) && len(vistos) == len(pesos)
	for _, per := range ano.Periodos {
		ok = ok && vistos[per.Numero]
	}
	if !ok {
		return errPeriodos.ComCampo("periodos", "Informe o peso de todos os períodos do ano, e só deles.")
	}
	return nil
}

// pesosDoAno devolve os períodos do ano com os pesos do corpo.
func pesosDoAno(ano dominio.AnoLetivo, pesos []peso) []dominio.Periodo {
	novos := map[int]decimal.Decimal{}
	for _, p := range pesos {
		novos[p.numero] = p.valor
	}
	out := slices.Clone(ano.Periodos)
	for i := range out {
		out[i].Peso = novos[out[i].Numero]
	}
	return out
}

// pesosAlterados devolve só os pesos que diferem dos gravados.
func pesosAlterados(ano dominio.AnoLetivo, pesos []peso) map[int]decimal.Decimal {
	atuais := map[int]decimal.Decimal{}
	for _, per := range ano.Periodos {
		atuais[per.Numero] = pesoDoPeriodo(per)
	}
	mudou := map[int]decimal.Decimal{}
	for _, p := range pesos {
		if !atuais[p.numero].Equal(p.valor) {
			mudou[p.numero] = p.valor
		}
	}
	return mudou
}

// conferirAjustes confere os ids dos ajustes contra os do perfil (400 se desconhecido ou repetido),
// dá id aos ajustes novos e confere a sobreposição das faixas (422).
func conferirAjustes(novo *dominio.PerfilAvaliacao, antes dominio.PerfilAvaliacao) error {
	existentes := map[uuid.UUID]bool{}
	for _, a := range antes.AjustesSerie {
		existentes[a.ID] = true
	}
	var e erros
	usados := map[uuid.UUID]bool{}
	for i := range novo.AjustesSerie {
		id := novo.AjustesSerie[i].ID
		if id == uuid.Nil {
			continue
		}
		if !existentes[id] || usados[id] {
			e.add("ajustesSerie."+strconv.Itoa(i)+".id", calculo.MotivoValorDesconhecido)
		}
		usados[id] = true
	}
	if err := e.resultado(); err != nil {
		return err
	}
	for i := range novo.AjustesSerie {
		if novo.AjustesSerie[i].ID == uuid.Nil {
			novo.AjustesSerie[i].ID = uuid.New()
		}
	}
	for i, a := range novo.AjustesSerie {
		for _, b := range novo.AjustesSerie[:i] {
			if a.Nivel == b.Nivel && a.AnoDe <= b.AnoAte && b.AnoDe <= a.AnoAte {
				return errSobreposicao.ComCampo("ajustesSerie."+strconv.Itoa(i)+".anoDe", "Esta faixa cobre séries de outro ajuste.")
			}
		}
	}
	return nil
}

// recusarEstrutural devolve 422 PERFIL_TRAVADO se a mudança toca um item estrutural (6.2): os que
// servico/perfil.MudancasEstruturais enxerga e o peso dos períodos, que mora na tabela periodo.
func recusarEstrutural(antes, novo dominio.PerfilAvaliacao, ano dominio.AnoLetivo, pesos []peso) error {
	campos := perfil.MudancasEstruturais(antes, novo)
	atuais := map[int]decimal.Decimal{}
	for _, per := range ano.Periodos {
		atuais[per.Numero] = pesoDoPeriodo(per)
	}
	for i, p := range pesos {
		if !atuais[p.numero].Equal(p.valor) {
			campos = append(campos, "periodos."+strconv.Itoa(i)+".peso")
		}
	}
	if len(campos) == 0 {
		return nil
	}
	return erroTravado(campos)
}

// ajustesMudados é a diferença entre os ajustes por série gravados e os do corpo.
type ajustesMudados struct {
	remover, inserir []dominio.AjusteSerie
	alterar          []parAjuste
}

type parAjuste struct{ antes, depois dominio.AjusteSerie }

func (a ajustesMudados) vazio() bool {
	return len(a.remover) == 0 && len(a.inserir) == 0 && len(a.alterar) == 0
}

// diffAjustes separa os ajustes a remover (no perfil e fora do corpo), inserir (sem registro) e
// alterar (com registro diferente do gravado).
func diffAjustes(antes, depois []dominio.AjusteSerie) ajustesMudados {
	var m ajustesMudados
	gravados := map[uuid.UUID]dominio.AjusteSerie{}
	for _, a := range antes {
		gravados[a.ID] = a
	}
	vistos := map[uuid.UUID]bool{}
	for _, a := range depois {
		anterior, existe := gravados[a.ID]
		vistos[a.ID] = true
		switch {
		case !existe:
			m.inserir = append(m.inserir, a)
		case !reflect.DeepEqual(ajusteParaAuditoria(anterior), ajusteParaAuditoria(a)):
			m.alterar = append(m.alterar, parAjuste{anterior, a})
		}
	}
	for _, a := range antes {
		if !vistos[a.ID] {
			m.remover = append(m.remover, a)
		}
	}
	return m
}

// gravarAjustes aplica os ajustes (remoções primeiro, por causa do nome único) e audita cada um com
// o ajuste inteiro (9.1).
func gravarAjustes(ctx context.Context, d Dados, ator dominio.Ator, perfilID uuid.UUID, m ajustesMudados) error {
	for _, a := range m.remover {
		if err := d.RemoverAjusteSerie(ctx, perfilID, a.ID); err != nil {
			return err
		}
		if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao_serie", a.ID, dominio.AcaoExclusao,
			ajusteParaAuditoria(a), nil)); err != nil {
			return err
		}
	}
	// Nomes trocados entre ajustes (A e B, ou um ciclo) esbarrariam no índice de nome único, que não é
	// adiável: os renomeados passam antes por um nome temporário derivado do id.
	for _, p := range m.alterar {
		if p.antes.Nome != p.depois.Nome {
			temp := p.depois
			temp.Nome = "~" + p.depois.ID.String()
			if err := d.AtualizarAjusteSerie(ctx, perfilID, temp); err != nil {
				return err
			}
		}
	}
	for _, p := range m.alterar {
		if err := d.AtualizarAjusteSerie(ctx, perfilID, p.depois); err != nil {
			return err
		}
		if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao_serie", p.depois.ID, dominio.AcaoAlteracao,
			ajusteParaAuditoria(p.antes), ajusteParaAuditoria(p.depois))); err != nil {
			return err
		}
	}
	for _, a := range m.inserir {
		if err := d.InserirAjusteSerie(ctx, perfilID, a); err != nil {
			return err
		}
		if err := d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao_serie", a.ID, dominio.AcaoCadastro,
			nil, ajusteParaAuditoria(a))); err != nil {
			return err
		}
	}
	return nil
}

// Modelos lista os modelos de perfil que se pode escolher ao criar um ano letivo (GET
// /modelos-perfil-avaliacao, 10.1). Só a administração: a lista serve à tela de anos letivos.
func (s *Servico) Modelos(_ context.Context, ator dominio.Ator) ([]perfil.Modelo, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return nil, err
	}
	return perfil.Modelos(), nil
}
