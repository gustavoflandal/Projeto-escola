package calculo_test

import (
	"sort"
	"strings"
	"testing"

	"alcance/internal/servico/calculo"
)

// CT-M9-39b TestCTM9_39b_ValidarRecuperacaoEExame: as invariantes dos blocos da recuperação e
// do exame (contrato do M9, 5.3), um erro por campo, com o motivo e a precedência do contrato.
// O caso (o), o ajuste por série com o prefixo "ajustesSerie.N.", é do serviço
// (servico/perfilavaliacao), que roda Validar sobre o perfil efetivo de cada série.
func TestCTM9_39b_ValidarRecuperacaoEExame(t *testing.T) {
	br := func() calculo.PerfilEfetivo { return perfilBrasilDeTeste() }
	tab := func() calculo.PerfilEfetivo { return perfilTabela1a5DeTeste() }
	// tab135 é uma tabela válida cujas notas são 1, 3 e 5.
	tab135 := func() calculo.PerfilEfetivo {
		p := perfilTabela1a5DeTeste()
		p.Faixas = []calculo.FaixaConversao{
			{PercentualDe: dec("0"), Nota: dec("1")},
			{PercentualDe: dec("0.6"), Nota: dec("3")},
			{PercentualDe: dec("0.8"), Nota: dec("5")},
		}
		return p
	}
	rec := func(p calculo.PerfilEfetivo, forma calculo.FormaRecuperacao, teto string) calculo.PerfilEfetivo {
		p.Recuperacao = forma
		if teto != "" {
			d := dec(teto)
			p.TetoRecuperacao = &d
		}
		return p
	}
	exame := func(p calculo.PerfilEfetivo, forma calculo.FormaNotaExame, propria string) calculo.PerfilEfetivo {
		p.ExameOportunidades = 1
		p.ExameNotaFinal = forma
		if propria != "" {
			d := dec(propria)
			p.ExameNotaAprovacao = &d
		}
		return p
	}
	pesosRec := func(p calculo.PerfilEfetivo, a, b int) calculo.PerfilEfetivo {
		p.PesoPeriodoRecuperacao, p.PesoRecuperacao = a, b
		return p
	}
	pesosExame := func(p calculo.PerfilEfetivo, a, b int) calculo.PerfilEfetivo {
		p.ExamePesoMedia, p.ExamePesoExame = a, b
		return p
	}
	const (
		rPeriodo = "recuperacao.periodo"
		rTeto    = "recuperacao.teto"
		rPesoP   = "recuperacao.pesos.periodo"
		rPesoR   = "recuperacao.pesos.recuperacao"
		rEleg    = "recuperacao.elegibilidade"
		eOport   = "exame.oportunidades"
		eForma   = "exame.notaFinal"
		eNota    = "exame.notaAprovacao"
		ePesoM   = "exame.pesos.media"
		ePesoE   = "exame.pesos.exame"
	)
	type m = map[string]calculo.MotivoInvalido
	casos := []struct {
		nome  string
		p     calculo.PerfilEfetivo
		erros m
	}{
		{"(a) forma \"media_com_teto\" (o nome antigo)", rec(br(), "media_com_teto", ""), m{rPeriodo: calculo.MotivoValorDesconhecido}},
		{"(b) teto 6,0 com paralela", rec(br(), calculo.RecuperacaoParalela, "6.0"), m{rTeto: calculo.MotivoNaoPermitido}},
		{"(b) teto 6,0 com nenhuma", rec(br(), calculo.RecuperacaoNenhuma, "6.0"), m{rTeto: calculo.MotivoNaoPermitido}},
		{"(b) teto 6,0 com \"\" (vale nenhuma)", rec(br(), "", "6.0"), m{rTeto: calculo.MotivoNaoPermitido}},
		{"(c) substitutiva com teto 6,0 (D-98 a)", rec(br(), calculo.RecuperacaoSubstitutiva, "6.0"), m{}},
		{"(d) teto 11,0", rec(br(), calculo.RecuperacaoMedia, "11.0"), m{rTeto: calculo.MotivoForaDaEscala}},
		{"(e) teto 6,05", rec(br(), calculo.RecuperacaoMedia, "6.05"), m{rTeto: calculo.MotivoCasasDemais}},
		{"(f) teto 11,05: fora_da_escala vem antes de casas_demais", rec(br(), calculo.RecuperacaoMedia, "11.05"), m{rTeto: calculo.MotivoForaDaEscala}},
		{"(g) tabela 1–5, teto 2,5", rec(tab(), calculo.RecuperacaoMedia, "2.5"), m{rTeto: calculo.MotivoCasasDemais}},
		{"(g) tabela 1–5, teto 5,5", rec(tab(), calculo.RecuperacaoMedia, "5.5"), m{rTeto: calculo.MotivoForaDaEscala}},
		{"(h) tabela 1, 3 e 5, teto 4: não é a nota de nenhuma faixa", rec(tab135(), calculo.RecuperacaoMedia, "4"), m{rTeto: calculo.MotivoForaDaTabela}},
		{"(h) tabela 1, 3 e 5, teto 3,5: casas_demais vem antes de fora_da_tabela", rec(tab135(), calculo.RecuperacaoMedia, "3.5"), m{rTeto: calculo.MotivoCasasDemais}},
		{"(h) tabela 1, 3 e 5, teto 3", rec(tab135(), calculo.RecuperacaoSubstitutiva, "3"), m{}},
		{"(i) peso do período −1", pesosRec(rec(br(), calculo.RecuperacaoMedia, ""), -1, 1), m{rPesoP: calculo.MotivoForaDoIntervalo}},
		{"(i) peso da recuperação 11", pesosRec(rec(br(), calculo.RecuperacaoMedia, ""), 1, 11), m{rPesoR: calculo.MotivoForaDoIntervalo}},
		{"(i) pesos 0 e 0 valem 1 e 1", pesosRec(rec(br(), calculo.RecuperacaoSubstitutiva, ""), 0, 0), m{}},
		{"(i) pesos 2 e 1 com substitutiva", pesosRec(rec(br(), calculo.RecuperacaoSubstitutiva, ""), 2, 1), m{rPesoP: calculo.MotivoNaoPermitido}},
		{"(i) pesos 1 e 3 com paralela", pesosRec(rec(br(), calculo.RecuperacaoParalela, ""), 1, 3), m{rPesoR: calculo.MotivoNaoPermitido}},
		{"(j) elegibilidade \"metade\"", func() calculo.PerfilEfetivo {
			p := rec(br(), calculo.RecuperacaoSubstitutiva, "")
			p.ElegibilidadeRecuperacao = "metade"
			return p
		}(), m{rEleg: calculo.MotivoValorDesconhecido}},
		{"(j) abaixo_da_aprovacao com nenhuma", func() calculo.PerfilEfetivo {
			p := rec(br(), calculo.RecuperacaoNenhuma, "")
			p.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
			return p
		}(), m{rEleg: calculo.MotivoNaoPermitido}},
		{"(j) abaixo_da_aprovacao com \"\" (vale nenhuma)", func() calculo.PerfilEfetivo {
			p := br()
			p.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
			return p
		}(), m{rEleg: calculo.MotivoNaoPermitido}},
		{"(k) exameOportunidades 4", func() calculo.PerfilEfetivo { p := br(); p.ExameOportunidades = 4; return p }(), m{eOport: calculo.MotivoForaDoIntervalo}},
		{"(k) exameOportunidades −1", func() calculo.PerfilEfetivo { p := br(); p.ExameOportunidades = -1; return p }(), m{eOport: calculo.MotivoForaDoIntervalo}},
		{"forma da nota final desconhecida", exame(br(), "xyz", ""), m{eForma: calculo.MotivoValorDesconhecido}},
		{"(l) nota própria 11,0", exame(br(), calculo.ExameNotaDoExame, "11.0"), m{eNota: calculo.MotivoForaDaEscala}},
		{"(l) nota própria 5,05", exame(br(), calculo.ExameMediaComExame, "5.05"), m{eNota: calculo.MotivoCasasDemais}},
		{"(l) nota própria 2,5 na tabela 1–5", exame(tab(), calculo.ExameNotaDoExame, "2.5"), m{eNota: calculo.MotivoCasasDemais}},
		{"(l) nota própria com limitada_a_aprovacao", exame(br(), calculo.ExameLimitadaAAprovacao, "5.0"), m{eNota: calculo.MotivoNaoPermitido}},
		{"(m) pesos do exame 6 e 4 com nota_do_exame", pesosExame(exame(br(), calculo.ExameNotaDoExame, ""), 6, 4),
			m{ePesoM: calculo.MotivoNaoPermitido, ePesoE: calculo.MotivoNaoPermitido}},
		{"(m) pesos do exame 6 e 4 com media_com_exame", pesosExame(exame(br(), calculo.ExameMediaComExame, "5.0"), 6, 4), m{}},
		{"pesos do exame −1 e 11 com media_com_exame", pesosExame(exame(br(), calculo.ExameMediaComExame, ""), -1, 11),
			m{ePesoM: calculo.MotivoForaDoIntervalo, ePesoE: calculo.MotivoForaDoIntervalo}},
		{"pesos do exame 0 e 0 valem 1 e 1", pesosExame(exame(br(), calculo.ExameNotaDoExame, ""), 0, 0), m{}},
		{"(n) \"\" e 0 em todos os campos novos (perfil do M8 montado à mão)", br(), m{}},
		{"(p) tabela 1–5 com teto 2", rec(tab(), calculo.RecuperacaoMedia, "2"), m{}},
		{"(p) Brasil media com teto 6,0 e pesos 2 e 1", pesosRec(rec(br(), calculo.RecuperacaoMedia, "6.0"), 2, 1), m{}},
		{"(p) nota própria 4,0 com nota_do_exame", exame(br(), calculo.ExameNotaDoExame, "4.0"), m{}},
		{"nota própria 4 na tabela 1, 3 e 5: a tabela só restringe o teto", exame(tab135(), calculo.ExameNotaDoExame, "4"), m{}},
		{"elegibilidade abaixo_da_aprovacao com media", func() calculo.PerfilEfetivo {
			p := rec(br(), calculo.RecuperacaoMedia, "")
			p.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
			return p
		}(), m{}},
	}
	for _, c := range casos {
		t.Run("CT-M9-39b "+c.nome, func(t *testing.T) {
			erros := c.p.Validar()
			obtidos := camposDosErros(t, erros)
			esperados := make([]string, 0, len(c.erros))
			for campo := range c.erros {
				esperados = append(esperados, campo)
			}
			sort.Strings(esperados)
			if strings.Join(obtidos, ",") != strings.Join(esperados, ",") {
				t.Fatalf("campos com erro %v, esperados %v (%+v)", obtidos, esperados, erros)
			}
			for _, e := range erros {
				if e.Motivo != c.erros[e.Campo] {
					t.Fatalf("%s: motivo %q, esperado %q", e.Campo, e.Motivo, c.erros[e.Campo])
				}
			}
		})
	}
}
