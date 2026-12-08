// Package apuracao carrega os dados de uma turma e monta a linha anual de cada aluno em cada
// disciplina (contrato do M8, 4.7 e 5.2). É a única montagem que o quadro de médias, o boletim
// e o painel usam: nenhum deles repete a escolha entre nota exata e arredondada, a leitura dos
// períodos abertos e fechados ou a chamada ao resultado.
//
// Não há fórmula aqui. O pacote só junta o que o banco devolve (contagens, faltas, instantâneos)
// no formato que calculo.CalcLinhaAnual recebe, e deixa a conta para o pacote calculo (regra
// inegociável 2). A autorização é de quem chama: este pacote não confere vínculo.
package apuracao

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfil"
)

// Dados são as leituras de banco que a apuração precisa.
type Dados interface {
	PerfilDaTurma(ctx context.Context, turmaID uuid.UUID) (dominio.PerfilDaTurma, error)
	TurmaDisciplinasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.TurmaDisciplinaInfo, error)
	PeriodosResumo(ctx context.Context, turmaID uuid.UUID) ([]repositorio.PeriodoInfo, error)
	CelulasAbertas(ctx context.Context, turmaID uuid.UUID) ([]repositorio.CelulaAberta, error)
	NotasFechadasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.NotaFechadaQuadro, error)
	// ChamadaDaTurma são as contagens ao vivo da chamada por aluno × período × dono da aula (M8b, 5.1).
	ChamadaDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.ChamadaDoAluno, error)
	// FrequenciasFechadasDaTurma são as contagens congeladas dos fechamentos em vigor (D-73 B).
	FrequenciasFechadasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.FrequenciaFechadaDaTurma, error)
	FechamentosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.FechamentoInfo2, error)
	// AjustesDaTurma são os ajustes da nota final gravados pelos professores (D-43).
	AjustesDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.AjusteNotaFinal, error)
	// Avaliação por notas (M9a, contrato do M9, 6.1): as linhas de modalidade, os instrumentos ativos e os
	// lançamentos da turma, cada um numa leitura só.
	ModalidadesDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.ModalidadePeriodo, error)
	InstrumentosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Instrumento, error)
	NotasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.NotaLancada, error)
}

// DadosPeriodo é, para um aluno × disciplina × período, a cobertura (os números que geram a nota): dos
// objetivos, dos instrumentos, ou das duas, conforme a modalidade do período.
type DadosPeriodo struct {
	// Aberto: a disciplina não tem fechamento no período (a nota é ao vivo).
	Aberto      bool
	Atingidos   int
	Avaliados   int
	Cadastrados int
	// Modalidade é a do período: a efetiva, se aberto; a congelada em nota_fechada, se fechado (nunca "").
	Modalidade calculo.Modalidade
	// Reduzida: mista em que só uma das parcelas existia, e ela respondeu sozinha (RN-12).
	Reduzida bool
	// InstrumentosAvaliados são os instrumentos que entraram na nota do aluno (o congelado, se fechado) e
	// InstrumentosAplicados, os ativos com nota de algum aluno. Só valem com a modalidade notas ou mista.
	InstrumentosAvaliados int
	InstrumentosAplicados int
	// Recuperacao é a etapa da recuperação do período (M9b): nil com a forma nenhuma ou paralela e no período por
	// objetivos. Vem de calculo (a etapa 1 do período, depois a recuperação), e a nota do período já é a depois dela.
	Recuperacao *calculo.ResultadoRecuperacao
	// TetoRecuperacao é o teto do perfil que decidiu o período (o instantâneo, se fechado); nil sem teto.
	TetoRecuperacao *decimal.Decimal
}

// Celula é a linha anual de um aluno numa disciplina, com o que as telas exibem por período.
type Celula struct {
	Linha calculo.LinhaAnual
	// Ajuste é o ajuste da nota final gravado (nil sem ajuste). Vale quando !Linha.NotaFinal.AjusteForaDaRegra;
	// fora da regra, fica gravado mas a nota final é a calculada (D-61).
	Ajuste *dominio.AjusteNotaFinal
	// PerfilVersao é a versão do perfil do ano que decidiu a linha: a do fechamento mais recente, com todos os
	// períodos fechados; senão, a do perfil atual. Acompanha Linha.Perfil.
	PerfilVersao int
	// Notas é a nota exibida de cada período, na ordem dos períodos; nil = "—", sempre nas casas do
	// perfil, aberto ou fechado (correção final do M8: a tela é a do M7).
	Notas    []*decimal.Decimal
	Periodos []DadosPeriodo
	// ExameLancado diz que o aluno tem nota ou ausência em algum exame da disciplina: só então o quadro e o boletim
	// mostram o exame dele (M9b).
	ExameLancado bool
	// Abaixo diz, por período, se a nota do período fica abaixo da nota de aprovação do perfil do
	// período (o instantâneo, se fechado; o perfil atual, se aberto), pela base da aprovação (D-42).
	// É o critério do "disciplinas abaixo" do painel.
	Abaixo []bool
}

// AjusteExibido é o ajuste da nota final de uma célula, como as telas o mostram (contrato do M8,
// 10.7): quem ajustou, a justificativa e se ainda vale.
type AjusteExibido struct {
	Nota                  decimal.Decimal
	NotaCalculadaNoAjuste decimal.Decimal
	Justificativa         string
	AjustadoPorID         uuid.UUID
	AjustadoPorNome       string
	AjustadoEm            time.Time
	// Valido: o ajuste cabe na regra atual (D-61). Falso, ele fica gravado mas a nota final é a calculada.
	Valido bool
}

// AjusteExibido devolve o ajuste da célula como as telas o mostram, ou nil sem ajuste gravado.
func (c Celula) AjusteExibido() *AjusteExibido {
	a := c.Ajuste
	if a == nil {
		return nil
	}
	return &AjusteExibido{
		Nota: a.Nota, NotaCalculadaNoAjuste: a.NotaCalculada, Justificativa: a.Justificativa,
		AjustadoPorID: a.AjustadoPor, AjustadoPorNome: a.AjustadoPorNome, AjustadoEm: a.AjustadoEm,
		Valido: !c.Linha.NotaFinal.AjusteForaDaRegra,
	}
}

// Turma é o estado carregado de uma turma: o perfil efetivo atual, os períodos, as disciplinas e
// os dados de cada célula.
type Turma struct {
	// Perfil é o perfil efetivo atual da turma (perfil do ano mais o ajuste da série), que vale para
	// os períodos abertos (contrato do M8, 5.2).
	Perfil calculo.PerfilEfetivo
	// Versao é a versão do perfil do ano.
	Versao int
	// Faixas são as faixas da tabela de conversão do perfil do ano, em pontos percentuais (para a memória
	// de cálculo do boletim); vazias na conversão proporcional.
	Faixas      []dominio.FaixaConversao
	Periodos    []repositorio.PeriodoInfo
	Disciplinas []repositorio.TurmaDisciplinaInfo
	// PeriodosAbertos conta os períodos que algum vínculo ativo da turma ainda não fechou: a mesma regra de
	// fechamentoQueCongelaATurma e PerfilDoPeriodo. O fechamento de um vínculo desativado não conta.
	PeriodosAbertos int

	fechados      map[[2]uuid.UUID]fechado
	notasFechadas map[chaveNota]repositorio.NotaFechadaQuadro
	abertas       map[chaveNota]repositorio.CelulaAberta
	ajustes       map[chaveAjuste]dominio.AjusteNotaFinal

	// Avaliação por notas (M9a). perfilAno vale para a modalidade padrão dos períodos abertos; modalidades são as
	// linhas de modalidade_periodo por vínculo × período; instrumentos, a montagem por vínculo × período; e
	// composicaoFechada, a composição congelada em nota_fechada (a única fonte do período fechado).
	perfilAno         dominio.PerfilAvaliacao
	modalidades       map[[2]uuid.UUID]*dominio.ModalidadePeriodo
	instrumentos      map[[2]uuid.UUID]*notas.Montador
	composicaoFechada map[[2]uuid.UUID]calculo.Composicao

	// Chamada do M8b (contrato, 5.2). viva: contagens ao vivo por aluno × período × dono da aula (uuid.Nil = aula
	// da turma). congelada: as contagens do fechamento em vigor de cada vínculo × período. donos: os vínculos
	// com aula de cada aluno × período, ativos ou não (a total os conta todos).
	viva      map[chaveChamada]calculo.ContagemChamada
	congelada map[chaveCongelada]calculo.ContagemChamada
	donos     map[chaveFalta][]uuid.UUID
}

type chaveNota struct{ AlunoID, TDID, PeriodoID uuid.UUID }

// chaveFalta identifica um aluno num período.
type chaveFalta struct{ AlunoID, PeriodoID uuid.UUID }

// chaveChamada identifica a chamada ao vivo de um aluno num período para um dono das aulas; TDID zero são as
// aulas da turma (sem disciplina).
type chaveChamada struct{ AlunoID, PeriodoID, TDID uuid.UUID }

// chaveCongelada identifica a contagem congelada por um fechamento (o vínculo e o período dele), para o escopo.
type chaveCongelada struct {
	AlunoID, TDID, PeriodoID uuid.UUID
	Escopo                   dominio.EscopoFrequencia
}

type chaveAjuste struct{ AlunoID, TDID uuid.UUID }

// fechado é o instantâneo de um fechamento, já decodificado.
type fechado struct {
	perfil calculo.PerfilEfetivo
	em     time.Time
	versao int
}

// Carregar lê o perfil, a estrutura e as notas da turma. O instantâneo de cada fechamento é
// lido de forma estrita (perfil.DecodificarInstantaneo): um fechamento sem instantâneo ou com um
// instantâneo inválido é erro, e nunca um perfil de reserva. O perfil atual vem de um perfil do
// ano que a tabela já obriga a ser utilizável (uma conversão por tabela exige faixas).
func Carregar(ctx context.Context, d Dados, turmaID uuid.UUID) (*Turma, error) {
	pt, err := d.PerfilDaTurma(ctx, turmaID)
	if err != nil {
		return nil, err
	}
	t := &Turma{Perfil: perfil.Efetivo(pt.Perfil, pt.Serie), Versao: pt.Perfil.Versao, Faixas: pt.Perfil.Faixas}

	if t.Disciplinas, err = d.TurmaDisciplinasDaTurma(ctx, turmaID); err != nil {
		return nil, fmt.Errorf("listar turma_disciplinas: %w", err)
	}
	if t.Periodos, err = d.PeriodosResumo(ctx, turmaID); err != nil {
		return nil, fmt.Errorf("listar períodos: %w", err)
	}
	fechamentos, err := d.FechamentosDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar fechamentos: %w", err)
	}
	notasFechadas, err := d.NotasFechadasDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar notas fechadas: %w", err)
	}
	chamada, err := d.ChamadaDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar a chamada: %w", err)
	}
	congeladas, err := d.FrequenciasFechadasDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar as frequências fechadas: %w", err)
	}
	abertas, err := d.CelulasAbertas(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("buscar células abertas: %w", err)
	}
	ajustes, err := d.AjustesDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar ajustes da nota final: %w", err)
	}
	linhasModalidade, err := d.ModalidadesDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar modalidades: %w", err)
	}
	instrumentos, err := d.InstrumentosDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar instrumentos: %w", err)
	}
	lancadas, err := d.NotasDaTurma(ctx, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar notas lançadas: %w", err)
	}
	t.perfilAno = pt.Perfil
	t.montarNotas(linhasModalidade, instrumentos, lancadas, notasFechadas)

	t.fechados = make(map[[2]uuid.UUID]fechado, len(fechamentos))
	fechadosPorPeriodo := make(map[uuid.UUID]int)
	ativos := make(map[uuid.UUID]bool, len(t.Disciplinas))
	for _, td := range t.Disciplinas {
		ativos[td.ID] = true
	}
	for _, f := range fechamentos {
		if f.PerfilEfetivo == nil {
			return nil, fmt.Errorf("fechamento da disciplina %s sem instantâneo do perfil", f.TurmaDisciplinaID)
		}
		p, err := perfil.DecodificarInstantaneo(f.PerfilEfetivo)
		if err != nil {
			return nil, fmt.Errorf("instantâneo do fechamento da disciplina %s: %w", f.TurmaDisciplinaID, err)
		}
		v := 0
		if f.PerfilVersao != nil {
			v = *f.PerfilVersao
		}
		t.fechados[[2]uuid.UUID{f.TurmaDisciplinaID, f.PeriodoID}] = fechado{perfil: p, em: f.FechadoEm, versao: v}
		// Só o vínculo ativo fecha o período para a turma; t.fechados guarda também o desativado, que a total lê.
		if ativos[f.TurmaDisciplinaID] {
			fechadosPorPeriodo[f.PeriodoID]++
		}
	}
	t.notasFechadas = make(map[chaveNota]repositorio.NotaFechadaQuadro, len(notasFechadas))
	for _, n := range notasFechadas {
		t.notasFechadas[chaveNota{n.AlunoID, n.TurmaDisciplinaID, n.PeriodoID}] = n
	}
	t.abertas = make(map[chaveNota]repositorio.CelulaAberta, len(abertas))
	for _, c := range abertas {
		t.abertas[chaveNota{c.AlunoID, c.TurmaDisciplinaID, c.PeriodoID}] = c
	}
	t.viva = make(map[chaveChamada]calculo.ContagemChamada, len(chamada))
	t.congelada = make(map[chaveCongelada]calculo.ContagemChamada, len(congeladas))
	t.donos = make(map[chaveFalta][]uuid.UUID)
	for _, c := range chamada {
		var dono uuid.UUID
		if c.TurmaDisciplinaID != nil {
			dono = *c.TurmaDisciplinaID
			k := chaveFalta{c.AlunoID, c.PeriodoID}
			t.donos[k] = append(t.donos[k], dono)
		}
		t.viva[chaveChamada{c.AlunoID, c.PeriodoID, dono}] = contagemDe(c.Aulas, c.Injustificadas, c.Justificadas)
	}
	for _, f := range congeladas {
		t.congelada[chaveCongelada{f.AlunoID, f.TurmaDisciplinaID, f.PeriodoID, f.Escopo}] = contagemDe(f.Aulas, f.FaltasInjustificadas, f.FaltasJustificadas)
		if f.Escopo == dominio.EscopoDisciplina {
			k := chaveFalta{f.AlunoID, f.PeriodoID}
			if _, vivo := t.viva[chaveChamada{f.AlunoID, f.PeriodoID, f.TurmaDisciplinaID}]; !vivo {
				t.donos[k] = append(t.donos[k], f.TurmaDisciplinaID)
			}
		}
	}

	t.ajustes = make(map[chaveAjuste]dominio.AjusteNotaFinal, len(ajustes))
	for _, a := range ajustes {
		t.ajustes[chaveAjuste{a.AlunoID, a.TurmaDisciplinaID}] = a
	}

	// Período aberto: algum vínculo ativo da turma ainda não o fechou.
	for _, p := range t.Periodos {
		if fechadosPorPeriodo[p.ID] < len(t.Disciplinas) {
			t.PeriodosAbertos++
		}
	}
	return t, nil
}

// montarNotas monta, sem nenhuma conta, o que a avaliação por notas precisa: a linha de modalidade de cada vínculo ×
// período, os instrumentos com os lançamentos (um Montador por vínculo × período) e a composição congelada de cada
// período fechado, lida só de nota_fechada (contrato do M9, 3.8: o período fechado nunca olha a modalidade nem os
// pesos atuais).
func (t *Turma) montarNotas(linhas []dominio.ModalidadePeriodo, instrumentos []dominio.Instrumento, lancadas []dominio.NotaLancada, fechadas []repositorio.NotaFechadaQuadro) {
	t.modalidades = make(map[[2]uuid.UUID]*dominio.ModalidadePeriodo, len(linhas))
	for i := range linhas {
		t.modalidades[[2]uuid.UUID{linhas[i].TurmaDisciplinaID, linhas[i].PeriodoID}] = &linhas[i]
	}

	chaveDoInstrumento := make(map[uuid.UUID][2]uuid.UUID, len(instrumentos))
	instrumentosPor := map[[2]uuid.UUID][]dominio.Instrumento{}
	for _, i := range instrumentos {
		k := [2]uuid.UUID{i.TurmaDisciplinaID, i.PeriodoID}
		chaveDoInstrumento[i.ID] = k
		instrumentosPor[k] = append(instrumentosPor[k], i)
	}
	lancadasPor := map[[2]uuid.UUID][]dominio.NotaLancada{}
	for _, n := range lancadas {
		if k, ok := chaveDoInstrumento[n.InstrumentoID]; ok {
			lancadasPor[k] = append(lancadasPor[k], n)
		}
	}
	t.instrumentos = make(map[[2]uuid.UUID]*notas.Montador, len(instrumentosPor))
	for k, is := range instrumentosPor {
		t.instrumentos[k] = notas.NovoMontador(is, lancadasPor[k])
	}

	t.composicaoFechada = map[[2]uuid.UUID]calculo.Composicao{}
	for _, n := range fechadas {
		k := [2]uuid.UUID{n.TurmaDisciplinaID, n.PeriodoID}
		if _, ok := t.composicaoFechada[k]; !ok {
			t.composicaoFechada[k] = composicaoDeNotaFechada(n)
		}
	}
}

// composicaoDeNotaFechada é a composição congelada de uma linha de nota_fechada; o valor vazio vale "objetivos".
func composicaoDeNotaFechada(n repositorio.NotaFechadaQuadro) calculo.Composicao {
	c := calculo.Composicao{Modalidade: calculo.Modalidade(n.Modalidade)}
	if n.PesoObjetivos != nil && n.PesoNotas != nil {
		c.PesoObjetivos, c.PesoNotas = *n.PesoObjetivos, *n.PesoNotas
	}
	return c
}

// fracaoDeNotaFechada refaz a fração exata de P_notas (numerador ÷ denominador, inteiros gravados em texto); nil
// sem fração (nenhum instrumento avaliado).
func fracaoDeNotaFechada(numerador, denominador *string) *big.Rat {
	if numerador == nil || denominador == nil {
		return nil
	}
	num, okN := new(big.Int).SetString(*numerador, 10)
	den, okD := new(big.Int).SetString(*denominador, 10)
	if !okN || !okD || den.Sign() == 0 {
		return nil
	}
	return new(big.Rat).SetFrac(num, den)
}

// ComposicaoDoPeriodo é a composição do período de posição i da disciplina: a congelada em nota_fechada, se o vínculo
// o fechou (sem nenhuma linha de aluno, nada foi congelado e vale a efetiva); senão, a modalidade efetiva (a linha do
// vínculo ou, sem ela, a padrão do perfil do ano, com os pesos da mista).
func (t *Turma) ComposicaoDoPeriodo(tdID uuid.UUID, i int) calculo.Composicao {
	k := [2]uuid.UUID{tdID, t.Periodos[i].ID}
	if _, fechou := t.fechados[k]; fechou {
		if c, ok := t.composicaoFechada[k]; ok {
			return c
		}
	}
	return perfil.ModalidadeEfetiva(t.modalidades[k], t.perfilAno)
}

// ComposicaoPorPeriodoID é ComposicaoDoPeriodo a partir do id do período; ok é falso para um período que não é da turma.
func (t *Turma) ComposicaoPorPeriodoID(tdID, periodoID uuid.UUID) (calculo.Composicao, bool) {
	for i, p := range t.Periodos {
		if p.ID == periodoID {
			return t.ComposicaoDoPeriodo(tdID, i), true
		}
	}
	return calculo.Composicao{}, false
}

// InstrumentoDoAluno é um instrumento ativo do período com a situação do aluno nele, para a memória de cálculo.
type InstrumentoDoAluno struct {
	Instrumento dominio.Instrumento
	Calculo     calculo.Instrumento
}

// InstrumentosDoAluno são os instrumentos ativos do período de posição i com o lançamento do aluno, por data e criação.
// No período fechado a lista é a dos instrumentos de agora: o fechamento os congela (nenhum instrumento nem nota muda
// com o período fechado), e os números da nota vêm só de nota_fechada.
func (t *Turma) InstrumentosDoAluno(alunoID, tdID uuid.UUID, i int) []InstrumentoDoAluno {
	m := t.instrumentos[[2]uuid.UUID{tdID, t.Periodos[i].ID}]
	if m == nil {
		return nil
	}
	ativos, doAluno := m.Ativos(), m.DoAluno(alunoID)
	out := make([]InstrumentoDoAluno, len(ativos))
	for j := range ativos {
		out[j] = InstrumentoDoAluno{Instrumento: ativos[j], Calculo: doAluno[j]}
	}
	return out
}

// examesDoAluno são os exames ativos da disciplina com o lançamento do aluno (M9b): o exame é do vínculo, no ano todo, e
// vai para calculo.CalcLinhaAnual em ExtrasDaLinha. Sem exame cadastrado, nil.
func (t *Turma) examesDoAluno(alunoID, tdID uuid.UUID) []calculo.Exame {
	if m := t.instrumentos[[2]uuid.UUID{tdID, uuid.Nil}]; m != nil {
		return m.ExamesDoAluno(alunoID)
	}
	return nil
}

// ExameLancado diz se o aluno tem algum lançamento (nota ou ausência) nos exames da disciplina: só então o quadro e o
// boletim mostram o exame dele (contrato do M9, 9.6).
func (t *Turma) ExameLancado(alunoID, tdID uuid.UUID) bool {
	m := t.instrumentos[[2]uuid.UUID{tdID, uuid.Nil}]
	return m != nil && m.TemLancamentoDoAluno(alunoID)
}

// ExamesDaDisciplina são os instrumentos de exame ativos do vínculo, e o Montador com os lançamentos deles; nil sem exame.
func (t *Turma) ExamesDaDisciplina(tdID uuid.UUID) *notas.Montador {
	return t.instrumentos[[2]uuid.UUID{tdID, uuid.Nil}]
}

// InstrumentosAplicados é quantos instrumentos ativos do período têm nota de algum aluno.
func (t *Turma) InstrumentosAplicados(tdID uuid.UUID, i int) int {
	if m := t.instrumentos[[2]uuid.UUID{tdID, t.Periodos[i].ID}]; m != nil {
		return m.QuantidadeAplicados()
	}
	return 0
}

// Ajuste devolve o ajuste da nota final do aluno na disciplina, ou nil.
func (t *Turma) Ajuste(alunoID, tdID uuid.UUID) *dominio.AjusteNotaFinal {
	a, ok := t.ajustes[chaveAjuste{alunoID, tdID}]
	if !ok {
		return nil
	}
	return &a
}

// versaoDoResultadoAnual é a versão do perfil do fechamento que decide o resultado anual da disciplina (a escolha é
// de calculo.PeriodoDoResultadoAnual, a mesma de PerfilDoResultadoAnual); sem fechamento decisivo, a do perfil atual.
func (t *Turma) versaoDoResultadoAnual(tdID uuid.UUID, linhas []calculo.PeriodoDaLinha) int {
	numero, ok := calculo.PeriodoDoResultadoAnual(linhas)
	if !ok {
		return t.Versao
	}
	for _, per := range t.Periodos {
		if per.Numero == numero {
			return t.fechados[[2]uuid.UUID{tdID, per.ID}].versao
		}
	}
	return t.Versao
}

// Aberto diz se a disciplina ainda não fechou o período de posição i (a nota é ao vivo).
func (t *Turma) Aberto(tdID uuid.UUID, i int) bool {
	_, ok := t.fechados[[2]uuid.UUID{tdID, t.Periodos[i].ID}]
	return !ok
}

// PerfilDoPeriodo é o perfil que vale para o período de posição i como um todo (a linha de referência do
// painel): se todas as disciplinas o fecharam, o instantâneo do fechamento mais recente; senão, o perfil
// atual. É a mesma regra por período de PerfilDoResultadoAnual, e a mesma fonte de Celula.Abaixo.
func (t *Turma) PerfilDoPeriodo(i int) calculo.PerfilEfetivo {
	if len(t.Disciplinas) == 0 {
		return t.Perfil
	}
	var recente *fechado
	for _, td := range t.Disciplinas {
		fc, ok := t.fechados[[2]uuid.UUID{td.ID, t.Periodos[i].ID}]
		if !ok {
			return t.Perfil
		}
		if recente == nil || fc.em.After(recente.em) {
			c := fc
			recente = &c
		}
	}
	return recente.perfil
}

// contagemDe monta a contagem de uma chamada a partir das aulas dadas e das faltas F e FJ.
func contagemDe(aulas, injustificadas, justificadas int) calculo.ContagemChamada {
	return calculo.ContagemChamada{Aulas: aulas, Faltas: calculo.ResultadoFaltas{
		Total: injustificadas + justificadas, Justificadas: justificadas, Injustificadas: injustificadas}}
}

// fechamentoQueCongelaATurma é o ponto de decisão da D-76 (contrato do M8b, 5.2 e pergunta 1): de qual
// fechamento vêm as aulas da turma (sem disciplina) do período de posição i. Decisão do responsável de 2026-11-15, opção A: o período só
// congela para a turma quando TODAS as disciplinas ativas o fecharam, e vale o fechamento mais recente (o maior
// fechado_em; no empate, a primeira disciplina na ordem do quadro, a mesma escolha de PerfilDoPeriodo). Devolve
// o vínculo desse fechamento, ou ok falso se alguma disciplina ainda não fechou (a parte da turma é ao vivo).
// Cada fechamento grava a sua própria linha de escopo turma: aqui se escolhe UMA, e nunca se somam. Trocar a regra
// da D-76 é trocar só esta função.
func (t *Turma) fechamentoQueCongelaATurma(i int) (tdID uuid.UUID, ok bool) {
	if len(t.Disciplinas) == 0 {
		return uuid.Nil, false
	}
	var recente *fechado
	for _, td := range t.Disciplinas {
		fc, fechou := t.fechados[[2]uuid.UUID{td.ID, t.Periodos[i].ID}]
		if !fechou {
			return uuid.Nil, false
		}
		if recente == nil || fc.em.After(recente.em) {
			c := fc
			recente = &c
			tdID = td.ID
		}
	}
	return tdID, true
}

// chamadaPropria é a chamada das aulas da disciplina td no período de posição i: a congelada, se o vínculo fechou o
// período (linha ausente = nenhuma aula dada), senão a ao vivo.
func (t *Turma) chamadaPropria(alunoID, tdID uuid.UUID, i int) calculo.ContagemChamada {
	per := t.Periodos[i].ID
	if _, fechou := t.fechados[[2]uuid.UUID{tdID, per}]; fechou {
		return t.congelada[chaveCongelada{alunoID, tdID, per, dominio.EscopoDisciplina}]
	}
	return t.viva[chaveChamada{alunoID, per, tdID}]
}

// chamadaDaTurma é a chamada das aulas sem disciplina (turma com regente) no período de posição i: congelada quando o
// período fechou para a turma (fechamentoQueCongelaATurma), senão ao vivo.
func (t *Turma) chamadaDaTurma(alunoID uuid.UUID, i int) calculo.ContagemChamada {
	per := t.Periodos[i].ID
	if td, ok := t.fechamentoQueCongelaATurma(i); ok {
		return t.congelada[chaveCongelada{alunoID, td, per, dominio.EscopoTurma}]
	}
	return t.viva[chaveChamada{alunoID, per, uuid.Nil}]
}

// ChamadaDaLinha é a chamada do escopo da linha (aluno × disciplina) no período de posição i: as aulas da
// disciplina mais as da turma (D-72 B; contrato do M8b, 2.2). Informativa: não decide o resultado.
func (t *Turma) ChamadaDaLinha(alunoID, tdID uuid.UUID, i int) calculo.ContagemChamada {
	return t.chamadaPropria(alunoID, tdID, i).Mais(t.chamadaDaTurma(alunoID, i))
}

// ChamadaDaLinhaAnual soma ChamadaDaLinha dos períodos.
func (t *Turma) ChamadaDaLinhaAnual(alunoID, tdID uuid.UUID) calculo.ContagemChamada {
	var soma calculo.ContagemChamada
	for i := range t.Periodos {
		soma = soma.Mais(t.ChamadaDaLinha(alunoID, tdID, i))
	}
	return soma
}

// ChamadaTotal é a chamada de todas as aulas da turma do aluno no período de posição i, cada uma uma vez (D-75 A):
// as próprias de todos os vínculos com aula, ativos ou não (hoje a total já conta as de vínculo desativado), mais as
// da turma. É a que decide a reprovação por frequência.
func (t *Turma) ChamadaTotal(alunoID uuid.UUID, i int) calculo.ContagemChamada {
	soma := t.chamadaDaTurma(alunoID, i)
	for _, td := range t.donos[chaveFalta{alunoID, t.Periodos[i].ID}] {
		soma = soma.Mais(t.chamadaPropria(alunoID, td, i))
	}
	return soma
}

// ChamadaTotalAnual soma ChamadaTotal dos períodos.
func (t *Turma) ChamadaTotalAnual(alunoID uuid.UUID) calculo.ContagemChamada {
	var soma calculo.ContagemChamada
	for i := range t.Periodos {
		soma = soma.Mais(t.ChamadaTotal(alunoID, i))
	}
	return soma
}

// FrequenciaTotalAnual é a frequência total do aluno no ano, pelo perfil atual da turma; nil sem aula dada (D-71).
// A opção "falta justificada conta" é estrutural, então o perfil atual e o das regras anuais coincidem. O quadro usa
// Linha.FrequenciaTotal (pelo perfil que decidiu a linha) e o boletim e o alerta usam esta; dão o mesmo valor.
// Se "falta justificada conta" deixar de ser estrutural (M11), a origem precisa ser unificada (contrato do M8b, 14.1);
// TestQuadroTotalUmaOrigem guarda a igualdade.
func (t *Turma) FrequenciaTotalAnual(alunoID uuid.UUID) *decimal.Decimal {
	return calculo.FrequenciaDaContagem(t.ChamadaTotalAnual(alunoID), t.Perfil)
}

// OpcoesCelula escolhe o que a célula leva no resultado.
type OpcoesCelula struct {
	// TotalNoResultado: o resultado da linha considera a frequência total (o quadro de médias). Falso, a total
	// fica zero e o resultado ignora a frequência, como o boletim do M7 sempre fez (contrato do M8, 4.7); a
	// frequência anual do aluno entra só no resultado geral (calculo.ResultadoGeralBoletim). A linha sempre leva as
	// contagens do seu escopo, que são informativas.
	TotalNoResultado bool
}

// Celula monta a linha anual do aluno na disciplina, com a chamada da linha em cada período (OpcoesCelula).
func (t *Turma) Celula(alunoID, tdID uuid.UUID, o OpcoesCelula) Celula {
	linhas := make([]calculo.PeriodoDaLinha, len(t.Periodos))
	for i, per := range t.Periodos {
		pl := calculo.PeriodoDaLinha{Numero: per.Numero, Peso: per.Peso}
		linha := t.ChamadaDaLinha(alunoID, tdID, i)
		pl.Faltas, pl.Dias = linha.Faltas, linha.Aulas
		if o.TotalNoResultado {
			pl.Total = t.ChamadaTotal(alunoID, i)
		}
		k := chaveNota{alunoID, tdID, per.ID}
		if fc, ok := t.fechados[[2]uuid.UUID{tdID, per.ID}]; ok {
			nc := calculo.NotaCongelada{Denominador: fc.perfil.Denominador, Perfil: fc.perfil, FechadoEm: fc.em}
			if nf, ok := t.notasFechadas[k]; ok {
				nc.Nota = nf.Nota
				nc.Atingidos, nc.Avaliados, nc.Cadastrados = nf.Atingidos, nf.Avaliados, nf.Cadastrados
				nc.Denominador = calculo.CriterioDenominador(nf.CriterioDenominador)
				// A composição, a fração de notas e as contagens vêm só de nota_fechada (contrato do M9, 3.8).
				nc.Composicao = composicaoDeNotaFechada(nf)
				nc.PercentualNotas = fracaoDeNotaFechada(nf.NotasNumerador, nf.NotasDenominador)
				nc.InstrumentosAvaliados = nf.InstrumentosAvaliados
				nc.PercentualRecuperacao = fracaoDeNotaFechada(nf.RecuperacaoNumerador, nf.RecuperacaoDenominador)
			}
			pl.Fechado = &nc
		} else {
			// Período aberto: a modalidade efetiva decide quais leituras ao vivo entram (objetivos, notas ou as duas).
			pl.Composicao = t.ComposicaoDoPeriodo(tdID, i)
			if ca, ok := t.abertas[k]; ok {
				pl.AoVivo = estadosDasContagens(ca)
			}
			if dominio.ModalidadeAvaliacao(pl.Composicao.Modalidade).AceitaNotas() {
				if m := t.instrumentos[[2]uuid.UUID{tdID, per.ID}]; m != nil {
					pl.Instrumentos = m.DoAluno(alunoID)
				}
			}
		}
		linhas[i] = pl
	}

	// O ajuste gravado entra no cálculo, que decide se vale (calculo.ComporNotaFinal, D-61).
	var ajusteNota *decimal.Decimal
	ajuste := t.Ajuste(alunoID, tdID)
	if ajuste != nil {
		n := ajuste.Nota
		ajusteNota = &n
	}

	c := Celula{
		PerfilVersao: t.versaoDoResultadoAnual(tdID, linhas),
		Ajuste:       ajuste,
		Linha: calculo.CalcLinhaAnual(linhas, calculo.ExtrasDaLinha{Ajuste: ajusteNota, Exames: t.examesDoAluno(alunoID, tdID)},
			t.PeriodosAbertos, t.Perfil),
		Notas:        make([]*decimal.Decimal, len(t.Periodos)),
		Periodos:     make([]DadosPeriodo, len(t.Periodos)),
		Abaixo:       make([]bool, len(t.Periodos)),
		ExameLancado: t.ExameLancado(alunoID, tdID),
	}
	for i, rp := range c.Linha.Periodos {
		tdFechado := rp.Fechado
		c.Periodos[i] = DadosPeriodo{
			Aberto: !tdFechado, Atingidos: rp.Percentual.Atingidos, Avaliados: rp.Percentual.Avaliados, Cadastrados: rp.Percentual.Cadastrados,
			Modalidade: rp.Composto.Composicao.Modalidade, Reduzida: rp.Composto.Reduzida,
			InstrumentosAvaliados: rp.Composto.Notas.Avaliados, Recuperacao: rp.Composto.Recuperacao,
		}
		if c.Periodos[i].Modalidade == "" {
			c.Periodos[i].Modalidade = calculo.ModalidadeObjetivos
		}
		if dominio.ModalidadeAvaliacao(c.Periodos[i].Modalidade).AceitaNotas() {
			c.Periodos[i].InstrumentosAplicados = t.InstrumentosAplicados(tdID, i)
		}
		if rp.Composto.Recuperacao != nil {
			if teto := t.PerfilDaDisciplinaNoPeriodo(tdID, i).TetoRecuperacao; teto != nil {
				v := *teto
				c.Periodos[i].TetoRecuperacao = &v
			}
		}
		if rp.Nota == nil {
			continue
		}
		c.Abaixo[i] = calculo.AbaixoDaAprovacao(*rp.Nota, t.PerfilDaDisciplinaNoPeriodo(tdID, i))
		exibida := rp.Nota.Exibida
		c.Notas[i] = &exibida
	}
	return c
}

// PerfilDaDisciplinaNoPeriodo é o perfil que decide o período i da disciplina: o instantâneo do fechamento, se o
// período está fechado; o perfil atual da turma, se aberto. É o mesmo que calculo.CalcLinhaAnual usa
// em cada período da linha.
func (t *Turma) PerfilDaDisciplinaNoPeriodo(tdID uuid.UUID, i int) calculo.PerfilEfetivo {
	if fc, ok := t.fechados[[2]uuid.UUID{tdID, t.Periodos[i].ID}]; ok {
		return fc.perfil
	}
	return t.Perfil
}

// estadosDasContagens refaz os estados dos objetivos ativos de uma célula aberta a partir das
// contagens do banco: atingidos, não atingidos e não avaliados.
func estadosDasContagens(ca repositorio.CelulaAberta) []calculo.EstadoObjetivo {
	obj := make([]calculo.EstadoObjetivo, 0, ca.Cadastrados)
	for i := 0; i < ca.Atingidos; i++ {
		obj = append(obj, calculo.EstadoObjetivo{Estado: "A", Ativo: true})
	}
	for i := 0; i < ca.Avaliados-ca.Atingidos; i++ {
		obj = append(obj, calculo.EstadoObjetivo{Estado: "NA", Ativo: true})
	}
	for i := 0; i < ca.Cadastrados-ca.Avaliados; i++ {
		obj = append(obj, calculo.EstadoObjetivo{Estado: "NAV", Ativo: true})
	}
	return obj
}

// ModalidadeNoPeriodo é a modalidade do período (pelo id) para o vínculo: a congelada, se fechado; a efetiva, se
// aberto. É a que decide se um objetivo ou uma cobertura de objetivos se aplica ao período (análise G3, G6 e o
// alerta de objetivos críticos). Um período que não é da turma vale "objetivos", como o valor vazio.
func (t *Turma) ModalidadeNoPeriodo(tdID, periodoID uuid.UUID) calculo.Modalidade {
	c, ok := t.ComposicaoPorPeriodoID(tdID, periodoID)
	if !ok || c.Modalidade == "" {
		return calculo.ModalidadeObjetivos
	}
	return c.Modalidade
}
