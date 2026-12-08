package perfilavaliacao

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Limites do corpo do PUT que não são critérios de cálculo (contrato do M8, 10.2).
const (
	maxAjustesSerie = 10
	maxNomeAjuste   = 60
	casasPeso       = 2
)

var (
	pesoMinimo = decimal.RequireFromString("0.01")
	pesoMaximo = decimal.NewFromInt(10)
)

// erros acumula as invariantes quebradas, no máximo uma por campo (a primeira).
type erros struct {
	campos map[string]string
}

func (e *erros) add(campo string, motivo calculo.MotivoInvalido) {
	if e.campos == nil {
		e.campos = map[string]string{}
	}
	if _, ja := e.campos[campo]; !ja {
		e.campos[campo] = mensagemDoCampo(campo, motivo)
	}
}

func (e *erros) resultado() error {
	if len(e.campos) == 0 {
		return nil
	}
	r := dominio.NovoErro(dominio.TipoValidacao, "DADOS_INVALIDOS", "Confira os campos destacados.")
	for k, m := range e.campos {
		r = r.ComCampo(k, m)
	}
	return r
}

// peso é o peso de um período, na ordem do corpo.
type peso struct {
	numero int
	valor  decimal.Decimal
}

// entrada é o corpo já convertido para o domínio e validado no formato.
type entrada struct {
	perfil dominio.PerfilAvaliacao // sem ID, versão e controle; os ajustes trazem o id do corpo (ou Nil)
	pesos  []peso
	// modalidades diz se o corpo trouxe o bloco das modalidades; sem ele, valem as gravadas. Idem recuperacao e exame
	// (M9b): o corpo do M8 e do M9a não os traz, e então valem os gravados.
	modalidades, recuperacao, exame bool
}

func dec(n *Numero) decimal.Decimal {
	if n == nil {
		return decimal.Zero
	}
	return n.Decimal
}

func decPtr(n *Numero) *decimal.Decimal {
	if n == nil {
		return nil
	}
	d := n.Decimal
	return &d
}

// converter passa o corpo para o domínio e confere tudo o que não precisa do banco: a validação do
// perfil do ano e do efetivo de cada ajuste (calculo.PerfilEfetivo.Validar), os períodos e os
// ajustes por série. Devolve 400 DADOS_INVALIDOS com um item por campo.
func converter(c Corpo) (entrada, error) {
	var e erros
	obrigatorio := func(campo string, ausente bool) {
		if ausente {
			e.add(campo, calculo.MotivoObrigatorio)
		}
	}
	obrigatorio("escala.minima", c.Escala.Minima == nil)
	obrigatorio("escala.maxima", c.Escala.Maxima == nil)
	obrigatorio("escala.casasDecimais", c.Escala.CasasDecimais == nil)
	obrigatorio("aprovacao.nota", c.Aprovacao.Nota == nil)
	obrigatorio("aprovacao.base", c.Aprovacao.Base == nil)
	obrigatorio("aprovacao.permiteReprovacao", c.Aprovacao.PermiteReprovacao == nil)
	obrigatorio("frequencia.minima", c.Frequencia.Minima == nil)
	obrigatorio("frequencia.faltaJustificadaConta", c.Frequencia.FaltaJustificadaConta == nil)
	obrigatorio("expressao.forma", c.Expressao.Forma == nil)
	obrigatorio("ajusteNotaFinal.modo", c.AjusteNotaFinal.Modo == nil)

	p := dominio.PerfilAvaliacao{
		EscalaMinima:          dec(c.Escala.Minima),
		EscalaMaxima:          dec(c.Escala.Maxima),
		Conversao:             dominio.FormaConversao(c.Conversao.Forma),
		Faixas:                faixasParaDominio(c.Conversao.Faixas),
		Denominador:           dominio.CriterioDenominador(c.CriterioDenominador),
		MediaAnual:            dominio.CriterioMediaAnual(c.CriterioMediaAnual),
		MediaFinal:            dominio.FormaMediaFinal(c.MediaFinal),
		NotaAprovacao:         dec(c.Aprovacao.Nota),
		FrequenciaMinima:      dec(c.Frequencia.Minima),
		Conceitos:             conceitosParaDominio(c.Expressao.Conceitos, true),
		LimiteAjuste:          decPtr(c.AjusteNotaFinal.Limite),
		FaltaJustificadaConta: c.Frequencia.FaltaJustificadaConta != nil && *c.Frequencia.FaltaJustificadaConta,
		PermiteReprovacao:     c.Aprovacao.PermiteReprovacao != nil && *c.Aprovacao.PermiteReprovacao,
	}
	if c.Escala.CasasDecimais != nil {
		p.Casas = int32(*c.Escala.CasasDecimais)
	}
	if c.Aprovacao.Base != nil {
		p.BaseAprovacao = dominio.BaseAprovacao(*c.Aprovacao.Base)
	}
	if c.Expressao.Forma != nil {
		p.Expressao = dominio.ExpressaoNota(*c.Expressao.Forma)
	}
	if c.AjusteNotaFinal.Modo != nil {
		p.Ajuste = dominio.ModoAjusteNotaFinal(*c.AjusteNotaFinal.Modo)
	}

	if c.Modalidades != nil {
		validarModalidades(&e, &p, *c.Modalidades)
	}
	if c.Recuperacao != nil {
		p.Recuperacao = recuperacaoParaDominio(&e, "recuperacao", *c.Recuperacao)
	}
	if c.Exame != nil {
		p.Exame = exameParaDominio(&e, "exame", *c.Exame)
	}

	// Perfil do ano.
	for _, ec := range perfil.Efetivo(p, nil).Validar() {
		e.add(ec.Campo, ec.Motivo)
	}
	if tetoNaEscalaMinima(p.Recuperacao, p.EscalaMinima) {
		e.add("recuperacao.teto", calculo.MotivoForaDaEscala)
	}

	// Períodos: só o peso muda aqui (a conferência dos números é do serviço, com o banco).
	pesos := make([]peso, len(c.Periodos))
	for i, per := range c.Periodos {
		pesos[i] = peso{numero: per.Numero, valor: per.Peso.Decimal}
		campo := "periodos." + strconv.Itoa(i) + ".peso"
		switch {
		case per.Peso.LessThan(pesoMinimo) || per.Peso.GreaterThan(pesoMaximo):
			e.add(campo, calculo.MotivoForaDoIntervalo)
		case !per.Peso.Equal(per.Peso.Truncate(casasPeso)):
			e.add(campo, calculo.MotivoCasasDemais)
		}
	}

	// Ajustes por série.
	if len(c.AjustesSerie) > maxAjustesSerie {
		e.add("ajustesSerie", calculo.MotivoQuantidade)
	}
	nomes := map[string]bool{}
	for i, dto := range c.AjustesSerie {
		aj := ajusteParaDominio(&e, i, dto)
		p.AjustesSerie = append(p.AjustesSerie, aj)
		validarAjuste(&e, p, i, dto, aj, nomes)
	}
	if err := e.resultado(); err != nil {
		return entrada{}, err
	}
	return entrada{perfil: p, pesos: pesos, modalidades: c.Modalidades != nil, recuperacao: c.Recuperacao != nil,
		exame: c.Exame != nil}, nil
}

// pesoDoCorpo lê um peso inteiro do bloco da recuperação ou do exame: o ausente vale 1 (o padrão), e o 0 explícito é
// recusado (400 fora_do_intervalo), porque na API 0 não é "ausente" (contrato do M9, 5.3 e CT-M9-63). Os demais
// valores fora de 1 a 10 ficam com o Validar.
func pesoDoCorpo(e *erros, campo string, v *int) int {
	if v == nil {
		return 1
	}
	if *v == 0 {
		e.add(campo, calculo.MotivoForaDoIntervalo)
	}
	return *v
}

// recuperacaoParaDominio passa o bloco do corpo ao domínio; prefixo é o caminho do bloco (recuperacao ou
// ajustesSerie.N.recuperacao). Forma ausente é obrigatória; elegibilidade ausente vale todos.
func recuperacaoParaDominio(e *erros, prefixo string, d RecuperacaoDTO) dominio.RecuperacaoPeriodo {
	r := dominio.RecuperacaoPeriodo{Teto: decPtr(d.Teto), PesoPeriodo: 1, PesoRecuperacao: 1, Elegibilidade: dominio.RecuperacaoTodos}
	if d.Periodo == nil {
		e.add(prefixo+".periodo", calculo.MotivoObrigatorio)
	} else {
		r.Forma = dominio.FormaRecuperacao(*d.Periodo)
	}
	if d.Pesos != nil {
		r.PesoPeriodo = pesoDoCorpo(e, prefixo+".pesos.periodo", d.Pesos.Periodo)
		r.PesoRecuperacao = pesoDoCorpo(e, prefixo+".pesos.recuperacao", d.Pesos.Recuperacao)
	}
	if d.Elegibilidade != nil {
		r.Elegibilidade = dominio.ElegibilidadeRecuperacao(*d.Elegibilidade)
	}
	return r
}

// exameParaDominio passa o bloco do exame do corpo ao domínio. Oportunidades e forma ausentes são obrigatórias.
func exameParaDominio(e *erros, prefixo string, d ExameDTO) dominio.ExameFinal {
	x := dominio.ExameFinal{NotaAprovacao: decPtr(d.NotaAprovacao), PesoMedia: 1, PesoExame: 1}
	if d.Oportunidades == nil {
		e.add(prefixo+".oportunidades", calculo.MotivoObrigatorio)
	} else {
		x.Oportunidades = *d.Oportunidades
	}
	if d.NotaFinal == nil {
		e.add(prefixo+".notaFinal", calculo.MotivoObrigatorio)
	} else {
		x.NotaFinal = dominio.FormaNotaExame(*d.NotaFinal)
	}
	if d.Pesos != nil {
		x.PesoMedia = pesoDoCorpo(e, prefixo+".pesos.media", d.Pesos.Media)
		x.PesoExame = pesoDoCorpo(e, prefixo+".pesos.exame", d.Pesos.Exame)
	}
	return x
}

// validarPerfilCompleto confere de novo o perfil do ano e o efetivo de cada ajuste por série, depois de completar o
// corpo com os blocos gravados (o corpo do M8 e do M9a não os traz): uma política gravada nunca fica inválida contra
// uma escala ou uma tabela que mudou na mesma gravação (contrato do M9, 3.13).
func validarPerfilCompleto(p dominio.PerfilAvaliacao) error {
	var e erros
	if tetoNaEscalaMinima(p.Recuperacao, p.EscalaMinima) {
		e.add("recuperacao.teto", calculo.MotivoForaDaEscala)
	}
	for _, ec := range perfil.Efetivo(p, nil).Validar() {
		if strings.HasPrefix(ec.Campo, "recuperacao.") || strings.HasPrefix(ec.Campo, "exame.") {
			e.add(ec.Campo, ec.Motivo)
		}
	}
	for i, aj := range p.AjustesSerie {
		if aj.Nivel == "" || aj.AnoDe < dominio.AnoSerieMinimo || aj.AnoDe > dominio.AnoSerieMaximo {
			continue
		}
		if aj.Recuperacao != nil && tetoNaEscalaMinima(*aj.Recuperacao, p.EscalaMinima) {
			e.add("ajustesSerie."+strconv.Itoa(i)+".recuperacao.teto", calculo.MotivoForaDaEscala)
		}
		isolado := p
		isolado.AjustesSerie = []dominio.AjusteSerie{aj}
		for _, ec := range perfil.Efetivo(isolado, &dominio.Serie{Nivel: aj.Nivel, Ano: aj.AnoDe}).Validar() {
			if sobreposto(ec.Campo, aj) {
				e.add("ajustesSerie."+strconv.Itoa(i)+"."+ec.Campo, ec.Motivo)
			}
		}
	}
	return e.resultado()
}

// Limites dos pesos padrão da mista (contrato do M9, 3.1): 0,01 a 0,99, duas casas, soma 1.
const casasPesoMista = 2

var (
	pesoMistaMinimo = decimal.RequireFromString("0.01")
	pesoMistaMaximo = decimal.RequireFromString("0.99")
)

// validarModalidades confere o bloco das modalidades e o passa para p. Um item por campo: as
// permitidas (ao menos uma, conhecidas, sem repetição), a padrão (uma das permitidas) e os pesos
// padrão da mista (0,01 a 0,99, duas casas, somando 1).
func validarModalidades(e *erros, p *dominio.PerfilAvaliacao, m ModalidadesDTO) {
	const campoPermitidas, campoPadrao, campoPesos = "modalidades.permitidas", "modalidades.padrao", "modalidades.pesosMista"
	vistas := map[dominio.ModalidadeAvaliacao]bool{}
	for _, codigo := range m.Permitidas {
		mod := dominio.ModalidadeAvaliacao(codigo)
		switch {
		case !mod.Valida():
			e.add(campoPermitidas, calculo.MotivoValorDesconhecido)
		case vistas[mod]:
			e.add(campoPermitidas, calculo.MotivoRepetido)
		default:
			p.Modalidades = append(p.Modalidades, mod)
			vistas[mod] = true
		}
	}
	if len(m.Permitidas) == 0 {
		e.add(campoPermitidas, calculo.MotivoObrigatorio)
	}
	p.ModalidadePadrao = dominio.ModalidadeAvaliacao(m.Padrao)
	switch {
	case !p.ModalidadePadrao.Valida():
		e.add(campoPadrao, calculo.MotivoValorDesconhecido)
	case !vistas[p.ModalidadePadrao]:
		e.add(campoPadrao, calculo.MotivoNaoPermitido)
	}

	if m.PesosMista.Objetivos == nil || m.PesosMista.Notas == nil {
		e.add(campoPesos, calculo.MotivoObrigatorio)
		return
	}
	po, pn := m.PesosMista.Objetivos.Decimal, m.PesosMista.Notas.Decimal
	p.MistaPesoObjetivos, p.MistaPesoNotas = po, pn
	for _, v := range []decimal.Decimal{po, pn} {
		switch {
		case v.LessThan(pesoMistaMinimo) || v.GreaterThan(pesoMistaMaximo):
			e.add(campoPesos, calculo.MotivoForaDoIntervalo)
		case !v.Equal(v.Truncate(casasPesoMista)):
			e.add(campoPesos, calculo.MotivoCasasDemais)
		}
	}
	if !po.Add(pn).Equal(decimal.NewFromInt(1)) {
		e.add(campoPesos, calculo.MotivoForaDoIntervalo)
	}
}

// validarAjuste confere o formato do ajuste i e a validade do perfil efetivo que ele produz, só nos
// itens que ele próprio sobrepõe (o resto já foi conferido no perfil do ano).
func validarAjuste(e *erros, ano dominio.PerfilAvaliacao, i int, dto AjusteSerieDTO, aj dominio.AjusteSerie, nomes map[string]bool) {
	prefixo := "ajustesSerie." + strconv.Itoa(i) + "."

	nome := strings.TrimSpace(dto.Nome)
	if n := utf8.RuneCountInString(nome); n < 1 || n > maxNomeAjuste {
		e.add(prefixo+"nome", calculo.MotivoTamanho)
	} else if nomes[strings.ToLower(nome)] {
		e.add(prefixo+"nome", calculo.MotivoRepetido)
	}
	nomes[strings.ToLower(nome)] = true

	nivelValido := false
	for _, n := range dominio.NiveisEnsino() {
		nivelValido = nivelValido || n == aj.Nivel
	}
	if !nivelValido {
		e.add(prefixo+"nivel", calculo.MotivoValorDesconhecido)
	}
	if aj.AnoDe < dominio.AnoSerieMinimo || aj.AnoDe > dominio.AnoSerieMaximo {
		e.add(prefixo+"anoDe", calculo.MotivoForaDoIntervalo)
	}
	if aj.AnoAte < dominio.AnoSerieMinimo || aj.AnoAte > dominio.AnoSerieMaximo || aj.AnoDe > aj.AnoAte {
		e.add(prefixo+"anoAte", calculo.MotivoForaDoIntervalo)
	}

	sobrepoe := aj.NotaAprovacao != nil || aj.BaseAprovacao != nil || aj.PermiteReprovacao != nil ||
		aj.Expressao != nil || aj.Conceitos != nil || aj.Ajuste != nil || aj.Recuperacao != nil || aj.Exame != nil
	if !sobrepoe {
		e.add("ajustesSerie."+strconv.Itoa(i), calculo.MotivoObrigatorio)
	}
	if aj.Ajuste == nil && aj.LimiteAjuste != nil {
		e.add(prefixo+"ajusteNotaFinal.limite", calculo.MotivoNaoPermitido)
	}
	if !nivelValido || aj.AnoDe < dominio.AnoSerieMinimo || aj.AnoDe > dominio.AnoSerieMaximo {
		return // sem série válida, não há perfil efetivo para conferir
	}

	// O perfil efetivo do ajuste, sozinho (se houver outro que cubra a mesma série, o erro é outro).
	isolado := ano
	isolado.AjustesSerie = []dominio.AjusteSerie{aj}
	efetivo := perfil.Efetivo(isolado, &dominio.Serie{Nivel: aj.Nivel, Ano: aj.AnoDe})
	for _, ec := range efetivo.Validar() {
		if sobreposto(ec.Campo, aj) {
			e.add(prefixo+ec.Campo, ec.Motivo)
		}
	}
	if aj.Recuperacao != nil && tetoNaEscalaMinima(*aj.Recuperacao, ano.EscalaMinima) {
		e.add(prefixo+"recuperacao.teto", calculo.MotivoForaDaEscala)
	}
}

// sobreposto diz se o campo da validação do efetivo é um item que o ajuste substitui.
func sobreposto(campo string, aj dominio.AjusteSerie) bool {
	switch {
	case strings.HasPrefix(campo, "aprovacao.nota"):
		return aj.NotaAprovacao != nil
	case strings.HasPrefix(campo, "aprovacao.base"):
		return aj.BaseAprovacao != nil
	case strings.HasPrefix(campo, "expressao."):
		return aj.Expressao != nil || aj.Conceitos != nil
	case strings.HasPrefix(campo, "ajusteNotaFinal."):
		return aj.Ajuste != nil
	case strings.HasPrefix(campo, "recuperacao."):
		return aj.Recuperacao != nil
	case strings.HasPrefix(campo, "exame."):
		return aj.Exame != nil
	}
	return false
}

func faixasParaDominio(fs []FaixaDTO) []dominio.FaixaConversao {
	out := make([]dominio.FaixaConversao, len(fs))
	for i, f := range fs {
		out[i] = dominio.FaixaConversao{PercentualDe: f.PercentualDe.Decimal, Nota: f.Nota.Decimal}
	}
	return out
}

// conceitosParaDominio converte a lista. Com naoNula (perfil do ano), a lista ausente vira
// vazia; no ajuste por série, a ausente continua nula (herda) e a vazia continua vazia.
func conceitosParaDominio(cs []ConceitoDTO, naoNula bool) []dominio.ConceitoNota {
	if cs == nil && !naoNula {
		return nil
	}
	out := make([]dominio.ConceitoNota, len(cs))
	for i, c := range cs {
		out[i] = dominio.ConceitoNota{NotaDe: c.NotaDe.Decimal, Rotulo: strings.TrimSpace(c.Rotulo)}
	}
	return out
}

func ajusteParaDominio(e *erros, indice int, d AjusteSerieDTO) dominio.AjusteSerie {
	a := dominio.AjusteSerie{
		Nome: strings.TrimSpace(d.Nome), Nivel: dominio.NivelEnsino(d.Nivel), AnoDe: d.AnoDe, AnoAte: d.AnoAte,
		NotaAprovacao: decPtr(d.Aprovacao.Nota), PermiteReprovacao: d.Aprovacao.PermiteReprovacao,
		Conceitos: conceitosParaDominio(d.Expressao.Conceitos, false), LimiteAjuste: decPtr(d.AjusteNotaFinal.Limite),
	}
	if d.ID != nil {
		a.ID = *d.ID
	} else {
		a.ID = uuid.Nil
	}
	if d.Aprovacao.Base != nil {
		b := dominio.BaseAprovacao(*d.Aprovacao.Base)
		a.BaseAprovacao = &b
	}
	if d.Expressao.Forma != nil {
		x := dominio.ExpressaoNota(*d.Expressao.Forma)
		a.Expressao = &x
	}
	if d.AjusteNotaFinal.Modo != nil {
		m := dominio.ModoAjusteNotaFinal(*d.AjusteNotaFinal.Modo)
		a.Ajuste = &m
	}
	prefixo := "ajustesSerie." + strconv.Itoa(indice) + "."
	if d.Recuperacao != nil {
		r := recuperacaoParaDominio(e, prefixo+"recuperacao", *d.Recuperacao)
		a.Recuperacao = &r
	}
	if d.Exame != nil {
		x := exameParaDominio(e, prefixo+"exame", *d.Exame)
		a.Exame = &x
	}
	return a
}

// tetoNaEscalaMinima diz se o teto da recuperação não passa da nota mínima da escala: um teto igual ou abaixo dela
// limitaria todo período à nota mínima e anularia a recuperação, e o banco só o confere contra os extremos (a T16
// deixou este ponto ao serviço). O Validar aceita o intervalo fechado; o teto precisa ser maior que a mínima.
func tetoNaEscalaMinima(r dominio.RecuperacaoPeriodo, minima decimal.Decimal) bool {
	return r.Teto != nil && r.Teto.LessThanOrEqual(minima)
}
