package perfil

import (
	"sort"

	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Nomes de campo da API (contrato do M8, 10.2) dos itens estruturais (6.2).
const (
	campoEscalaMinima       = "escala.minima"
	campoEscalaMaxima       = "escala.maxima"
	campoEscalaCasas        = "escala.casasDecimais"
	campoConversaoForma     = "conversao.forma"
	campoConversaoFaixas    = "conversao.faixas"
	campoMediaFinal         = "mediaFinal"
	campoFaltaJustificada   = "frequencia.faltaJustificadaConta"
	campoExpressaoForma     = "expressao.forma"
	campoExpressaoConceitos = "expressao.conceitos"
	// campoModalidadePadrao é estrutural (M9a, ADR-0017 item 6): mudaria a modalidade de todos os
	// períodos sem linha, já lançados. As permitidas e os pesos padrão da mista são política.
	campoModalidadePadrao = "modalidades.padrao"
	// campoAjustesSerie: mudança nos ajustes por série que altera um item estrutural do
	// perfil efetivo de alguma série (6.2), e que o ano sozinho não explica.
	campoAjustesSerie = "ajustesSerie"
)

// MudancasEstruturais devolve os nomes de campo estruturais que mudaram entre dois
// perfis do mesmo ano (contrato do M8, 6.2), ordenados e sem repetição. Só os itens
// estruturais contam: escala, casas, conversão e faixas, média final, falta justificada,
// forma da expressão e os limites (quantidade e notaDe) dos conceitos. Mudança só de
// política (nota e base de aprovação, reprovação, frequência mínima, critérios da
// ADR-0009, modo e limite do ajuste da nota final, rótulo de conceito) não aparece.
//
// Os ajustes por série entram pelo perfil efetivo: para cada série possível (2 níveis x
// 9 anos), compara-se o efetivo de antes e o de depois. Se a forma da expressão ou os
// limites dos conceitos diferem e o campo do ano não foi listado, devolve-se
// "ajustesSerie". Criar, remover ou mudar a faixa de um ajuste só é estrutural se mudar
// o efetivo de alguma série nesses itens.
//
// Limites conhecidos:
//   - A quantidade de períodos e periodos[].peso também são estruturais (6.2), mas ficam
//     na tabela periodo, e não em PerfilAvaliacao: quem os confere é o chamador (o serviço
//     da T9), que soma os campos dele à lista devolvida aqui.
//   - A supressão de "ajustesSerie" é grosseira: se o ano muda expressao.conceitos e um
//     ajuste muda os próprios limites na mesma gravação, só expressao.conceitos aparece.
//     Como o perfil já é recusado por esse campo, o efeito prático é só a mensagem.
func MudancasEstruturais(antes, depois dominio.PerfilAvaliacao) []string {
	achados := map[string]bool{}
	marca := func(campo string, mudou bool) {
		if mudou {
			achados[campo] = true
		}
	}

	marca(campoEscalaMinima, !antes.EscalaMinima.Equal(depois.EscalaMinima))
	marca(campoEscalaMaxima, !antes.EscalaMaxima.Equal(depois.EscalaMaxima))
	marca(campoEscalaCasas, antes.Casas != depois.Casas)
	marca(campoConversaoForma, antes.Conversao != depois.Conversao)
	marca(campoConversaoFaixas, !faixasIguais(antes.Faixas, depois.Faixas))
	marca(campoMediaFinal, antes.MediaFinal != depois.MediaFinal)
	marca(campoFaltaJustificada, antes.FaltaJustificadaConta != depois.FaltaJustificadaConta)
	marca(campoExpressaoForma, antes.Expressao != depois.Expressao)
	marca(campoExpressaoConceitos, !limitesIguais(notasDeDominio(antes.Conceitos), notasDeDominio(depois.Conceitos)))
	marca(campoModalidadePadrao, padraoDe(antes) != padraoDe(depois))

	for _, nivel := range dominio.NiveisEnsino() {
		for ano := dominio.AnoSerieMinimo; ano <= dominio.AnoSerieMaximo; ano++ {
			serie := dominio.Serie{Nivel: nivel, Ano: ano}
			a, d := Efetivo(antes, &serie), Efetivo(depois, &serie)
			marca(campoAjustesSerie, a.Expressao != d.Expressao && !achados[campoExpressaoForma])
			marca(campoAjustesSerie, !limitesIguais(notasDeCalculo(a.Conceitos), notasDeCalculo(d.Conceitos)) &&
				!achados[campoExpressaoConceitos])
		}
	}

	out := make([]string, 0, len(achados))
	for campo := range achados {
		out = append(out, campo)
	}
	sort.Strings(out)
	return out
}

// padraoDe devolve a modalidade padrão; o valor vazio (perfil de antes do M9) vale "objetivos".
func padraoDe(p dominio.PerfilAvaliacao) dominio.ModalidadeAvaliacao {
	if p.ModalidadePadrao == "" {
		return dominio.ModalidadeObjetivos
	}
	return p.ModalidadePadrao
}

func faixasIguais(a, b []dominio.FaixaConversao) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].PercentualDe.Equal(b[i].PercentualDe) || !a[i].Nota.Equal(b[i].Nota) {
			return false
		}
	}
	return true
}

// limitesIguais compara as notas de partida dos conceitos (quantidade e valores); o
// rótulo é política e fica de fora.
func limitesIguais(a, b []decimal.Decimal) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func notasDeDominio(conceitos []dominio.ConceitoNota) []decimal.Decimal {
	out := make([]decimal.Decimal, len(conceitos))
	for i, c := range conceitos {
		out[i] = c.NotaDe
	}
	return out
}

func notasDeCalculo(conceitos []calculo.Conceito) []decimal.Decimal {
	out := make([]decimal.Decimal, len(conceitos))
	for i, c := range conceitos {
		out[i] = c.NotaDe
	}
	return out
}
