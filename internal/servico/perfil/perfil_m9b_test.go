package perfil_test

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Testes do M9b no serviço de perfil (contrato do M9, 4.2, 5.3 e 12.1: TestEfetivoSobrepoeBlocoInteiro,
// CT-M9-62). T17: escritos antes da implementação (etapa vermelha).

// formato1Brasil é o instantâneo do modelo Brasil no formato 1, byte a byte o de antes do M9b.
const formato1Brasil = `{"formato":1,"escalaMinima":"0","escalaMaxima":"10","casas":1,"conversao":"proporcional","faixas":[],` +
	`"denominador":"cadastrados","mediaAnual":"nota_exata","mediaFinal":"simples","notaAprovacao":"6",` +
	`"baseAprovacao":"exibida","permiteReprovacao":true,"frequenciaMinima":"75","faltaJustificadaConta":true,` +
	`"expressao":"numero","conceitos":[],"ajuste":"desligado","limiteAjuste":null}`

// m9bConferirBlocos confere os dez itens do M9b de um perfil efetivo. teto e propria "" = nil.
func m9bConferirBlocos(t *testing.T, e calculo.PerfilEfetivo, forma calculo.FormaRecuperacao, teto string, pesoP, pesoR int,
	eleg calculo.ElegibilidadeRecuperacao, oport int, notaFinal calculo.FormaNotaExame, propria string, pesoM, pesoE int) {
	t.Helper()
	opcional := func(nome string, got *decimal.Decimal, quer string) {
		t.Helper()
		switch {
		case quer == "" && got != nil:
			t.Errorf("%s = %s, esperado nil", nome, got)
		case quer != "" && (got == nil || !got.Equal(dec(quer))):
			t.Errorf("%s = %v, esperado %s", nome, got, quer)
		}
	}
	if e.Recuperacao != forma || e.PesoPeriodoRecuperacao != pesoP || e.PesoRecuperacao != pesoR || e.ElegibilidadeRecuperacao != eleg {
		t.Errorf("bloco da recuperação: %q %d %d %q; esperado %q %d %d %q",
			e.Recuperacao, e.PesoPeriodoRecuperacao, e.PesoRecuperacao, e.ElegibilidadeRecuperacao, forma, pesoP, pesoR, eleg)
	}
	opcional("TetoRecuperacao", e.TetoRecuperacao, teto)
	if e.ExameOportunidades != oport || e.ExameNotaFinal != notaFinal || e.ExamePesoMedia != pesoM || e.ExamePesoExame != pesoE {
		t.Errorf("bloco do exame: %d %q %d %d; esperado %d %q %d %d",
			e.ExameOportunidades, e.ExameNotaFinal, e.ExamePesoMedia, e.ExamePesoExame, oport, notaFinal, pesoM, pesoE)
	}
	opcional("ExameNotaAprovacao", e.ExameNotaAprovacao, propria)
}

// m9bConferirPadrao confere que os dez itens do M9b estão no padrão, com os valores explícitos.
func m9bConferirPadrao(t *testing.T, e calculo.PerfilEfetivo) {
	t.Helper()
	m9bConferirBlocos(t, e, calculo.RecuperacaoNenhuma, "", 1, 1, calculo.RecuperacaoTodos, 0, calculo.ExameNotaDoExame, "", 1, 1)
}

// anoComRecuperacaoEExame é o Brasil com media, teto 6,0, pesos 2 e 1, abaixo_da_aprovacao, e o
// exame media_com_exame, 2 oportunidades, nota própria 5,0, pesos 6 e 4.
func anoComRecuperacaoEExame() dominio.PerfilAvaliacao {
	p := perfil.ModeloBrasil()
	p.Recuperacao = dominio.RecuperacaoPeriodo{Forma: dominio.RecuperacaoMedia, Teto: pdec("6.0"), PesoPeriodo: 2, PesoRecuperacao: 1,
		Elegibilidade: dominio.RecuperacaoAbaixoDaAprovacao}
	p.Exame = dominio.ExameFinal{Oportunidades: 2, NotaFinal: dominio.ExameMediaComExame, NotaAprovacao: pdec("5.0"), PesoMedia: 6, PesoExame: 4}
	return p
}

func TestEfetivoM9bModeloBrasil(t *testing.T) {
	e := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	m9bConferirPadrao(t, e)
	if erros := e.Validar(); len(erros) != 0 {
		t.Fatalf("o modelo Brasil devia ser válido: %v", erros)
	}
}

func TestEfetivoSobrepoeBlocoInteiro(t *testing.T) {
	p := anoComRecuperacaoEExame()
	aj := ciclo1() // 1º ao 3º ano
	aj.Recuperacao = &dominio.RecuperacaoPeriodo{Forma: dominio.RecuperacaoSubstitutiva, PesoPeriodo: 1, PesoRecuperacao: 1,
		Elegibilidade: dominio.RecuperacaoTodos} // sem teto: NÃO herda o 6,0 do ano
	aj.Exame = &dominio.ExameFinal{Oportunidades: 1, NotaFinal: dominio.ExameNotaDoExame, PesoMedia: 1, PesoExame: 1} // sem nota própria
	semBlocos := dominio.AjusteSerie{Nome: "2º ciclo", Nivel: dominio.NivelFundamental, AnoDe: 4, AnoAte: 5, NotaAprovacao: pdec("5")}
	p.AjustesSerie = []dominio.AjusteSerie{aj, semBlocos}

	t.Run("a série com substitutiva sem teto dá substitutiva SEM teto (o bloco inteiro)", func(t *testing.T) {
		e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 2})
		m9bConferirBlocos(t, e, calculo.RecuperacaoSubstitutiva, "", 1, 1, calculo.RecuperacaoTodos,
			1, calculo.ExameNotaDoExame, "", 1, 1)
		if erros := e.Validar(); len(erros) != 0 {
			t.Errorf("o efetivo da série devia ser válido: %v", erros)
		}
	})
	t.Run("ajuste sem os blocos herda os dois blocos do ano", func(t *testing.T) {
		e := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})
		m9bConferirBlocos(t, e, calculo.RecuperacaoMedia, "6.0", 2, 1, calculo.RecuperacaoAbaixoDaAprovacao,
			2, calculo.ExameMediaComExame, "5.0", 6, 4)
		if !e.NotaAprovacao.Equal(dec("5")) {
			t.Errorf("o resto do ajuste continua valendo: aprovação %s", e.NotaAprovacao)
		}
	})
	t.Run("sem série vale o ano", func(t *testing.T) {
		e := perfil.Efetivo(p, nil)
		m9bConferirBlocos(t, e, calculo.RecuperacaoMedia, "6.0", 2, 1, calculo.RecuperacaoAbaixoDaAprovacao,
			2, calculo.ExameMediaComExame, "5.0", 6, 4)
	})
	t.Run("o efetivo não compartilha o teto nem a nota própria com o perfil de origem", func(t *testing.T) {
		e := perfil.Efetivo(p, nil)
		if e.TetoRecuperacao == nil || e.ExameNotaAprovacao == nil {
			t.Fatalf("teto %v, nota própria %v", e.TetoRecuperacao, e.ExameNotaAprovacao)
		}
		if e.TetoRecuperacao == p.Recuperacao.Teto || e.ExameNotaAprovacao == p.Exame.NotaAprovacao {
			t.Fatal("o efetivo compartilha ponteiros com o perfil do ano")
		}
		ef := perfil.Efetivo(p, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})
		if ef.TetoRecuperacao == p.Recuperacao.Teto {
			t.Fatal("o efetivo da série compartilha o teto do ano")
		}
	})
}

// Os códigos do domínio e do cálculo são os mesmos (a conversão é por texto).
func TestEfetivoEnumeracoesM9b(t *testing.T) {
	formas := map[dominio.FormaRecuperacao]calculo.FormaRecuperacao{
		dominio.RecuperacaoNenhuma: calculo.RecuperacaoNenhuma, dominio.RecuperacaoSubstitutiva: calculo.RecuperacaoSubstitutiva,
		dominio.RecuperacaoParalela: calculo.RecuperacaoParalela, dominio.RecuperacaoMedia: calculo.RecuperacaoMedia,
	}
	for d, c := range formas {
		p := perfil.ModeloBrasil()
		p.Recuperacao = dominio.RecuperacaoPeriodo{Forma: d, PesoPeriodo: 1, PesoRecuperacao: 1, Elegibilidade: dominio.RecuperacaoTodos}
		if got := perfil.Efetivo(p, nil).Recuperacao; got != c {
			t.Errorf("forma %q virou %q", d, got)
		}
	}
	elegs := map[dominio.ElegibilidadeRecuperacao]calculo.ElegibilidadeRecuperacao{
		dominio.RecuperacaoTodos: calculo.RecuperacaoTodos, dominio.RecuperacaoAbaixoDaAprovacao: calculo.RecuperacaoAbaixoDaAprovacao,
	}
	for d, c := range elegs {
		p := perfil.ModeloBrasil()
		p.Recuperacao = dominio.RecuperacaoPeriodo{Forma: dominio.RecuperacaoSubstitutiva, PesoPeriodo: 1, PesoRecuperacao: 1, Elegibilidade: d}
		if got := perfil.Efetivo(p, nil).ElegibilidadeRecuperacao; got != c {
			t.Errorf("elegibilidade %q virou %q", d, got)
		}
	}
	notas := map[dominio.FormaNotaExame]calculo.FormaNotaExame{
		dominio.ExameNotaDoExame: calculo.ExameNotaDoExame, dominio.ExameMediaComExame: calculo.ExameMediaComExame,
		dominio.ExameLimitadaAAprovacao: calculo.ExameLimitadaAAprovacao,
	}
	for d, c := range notas {
		p := perfil.ModeloBrasil()
		p.Exame = dominio.ExameFinal{Oportunidades: 1, NotaFinal: d, PesoMedia: 1, PesoExame: 1}
		if got := perfil.Efetivo(p, nil).ExameNotaFinal; got != c {
			t.Errorf("nota final %q virou %q", d, got)
		}
	}
}

// Os blocos do M9b são de política (contrato do M9, 3.13): mudar no ano ou na série não é
// mudança estrutural.
func TestMudancasEstruturaisM9bSaoPolitica(t *testing.T) {
	antes := perfil.ModeloBrasil()
	depois := anoComRecuperacaoEExame()
	aj := ciclo1()
	aj.Recuperacao = &dominio.RecuperacaoPeriodo{Forma: dominio.RecuperacaoParalela, PesoPeriodo: 1, PesoRecuperacao: 1, Elegibilidade: dominio.RecuperacaoTodos}
	aj.Exame = &dominio.ExameFinal{Oportunidades: 3, NotaFinal: dominio.ExameLimitadaAAprovacao, PesoMedia: 1, PesoExame: 1}
	depois.AjustesSerie = []dominio.AjusteSerie{aj}
	// O bloco da série chega ao efetivo que MudancasEstruturais compara série a série; sem
	// isto, o teste abaixo passaria só porque os blocos não são lidos.
	if e := perfil.Efetivo(depois, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 2}); e.Recuperacao != calculo.RecuperacaoParalela ||
		e.ExameOportunidades != 3 {
		t.Fatalf("o bloco da série não chegou ao efetivo: %q %d", e.Recuperacao, e.ExameOportunidades)
	}
	if got := perfil.MudancasEstruturais(antes, depois); len(got) != 0 {
		t.Errorf("recuperação e exame são política, mas voltou %v", got)
	}
}

// perfilM9bForaDoPadrao é o efetivo Brasil com todos os itens do M9b fora do padrão.
func perfilM9bForaDoPadrao() calculo.PerfilEfetivo {
	e := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	e.Recuperacao = calculo.RecuperacaoMedia
	e.TetoRecuperacao = pdec("6.0")
	e.PesoPeriodoRecuperacao, e.PesoRecuperacao = 2, 1
	e.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
	e.ExameOportunidades = 2
	e.ExameNotaFinal = calculo.ExameMediaComExame
	e.ExameNotaAprovacao = pdec("5.0")
	e.ExamePesoMedia, e.ExamePesoExame = 6, 4
	return e
}

// formato2ForaDoPadrao é o instantâneo de perfilM9bForaDoPadrao: o formato 1 com "formato":2 e
// os dez campos do M9b no fim, na ordem do contrato (4.2).
const formato2ForaDoPadrao = `{"formato":2,"escalaMinima":"0","escalaMaxima":"10","casas":1,"conversao":"proporcional","faixas":[],` +
	`"denominador":"cadastrados","mediaAnual":"nota_exata","mediaFinal":"simples","notaAprovacao":"6",` +
	`"baseAprovacao":"exibida","permiteReprovacao":true,"frequenciaMinima":"75","faltaJustificadaConta":true,` +
	`"expressao":"numero","conceitos":[],"ajuste":"desligado","limiteAjuste":null,` +
	`"recuperacaoPeriodo":"media","recuperacaoTeto":"6","recuperacaoPesoPeriodo":2,"recuperacaoPesoRecuperacao":1,` +
	`"recuperacaoElegibilidade":"abaixo_da_aprovacao","exameOportunidades":2,"exameNotaFinal":"media_com_exame",` +
	`"exameNotaAprovacao":"5","examePesoMedia":6,"examePesoExame":4}`

// CT-M9-62: o instantâneo do Brasil, e de qualquer perfil com os itens do M9b no padrão
// (inclusive "" e 0), continua no formato 1, byte a byte o de antes; com um item fora do
// padrão, é o formato 2.
func TestInstantaneoBrasilContinuaFormato1(t *testing.T) {
	codificar := func(t *testing.T, e calculo.PerfilEfetivo) string {
		t.Helper()
		raw, err := perfil.CodificarInstantaneo(e)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	padraoExplicito := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	padraoExplicito.Recuperacao, padraoExplicito.ElegibilidadeRecuperacao = calculo.RecuperacaoNenhuma, calculo.RecuperacaoTodos
	padraoExplicito.PesoPeriodoRecuperacao, padraoExplicito.PesoRecuperacao = 1, 1
	padraoExplicito.ExameNotaFinal = calculo.ExameNotaDoExame
	padraoExplicito.ExamePesoMedia, padraoExplicito.ExamePesoExame = 1, 1
	pesosZero := padraoExplicito
	pesosZero.PesoPeriodoRecuperacao, pesosZero.PesoRecuperacao, pesosZero.ExamePesoMedia, pesosZero.ExamePesoExame = 0, 0, 0, 0
	vazio := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	vazio.Recuperacao, vazio.ElegibilidadeRecuperacao, vazio.ExameNotaFinal = "", "", ""
	vazio.PesoPeriodoRecuperacao, vazio.PesoRecuperacao, vazio.ExamePesoMedia, vazio.ExamePesoExame = 0, 0, 0, 0

	casos := map[string]calculo.PerfilEfetivo{
		"modelo Brasil":                       perfil.Efetivo(perfil.ModeloBrasil(), nil),
		"padrão explícito, pesos 1":           padraoExplicito,
		"padrão explícito, os quatro pesos 0": pesosZero,
		"\"\" e 0 (perfil montado à mão)":     vazio,
	}
	for nome, e := range casos {
		t.Run("CT-M9-62 "+nome, func(t *testing.T) {
			if got := codificar(t, e); got != formato1Brasil {
				t.Fatalf("got  %s\nwant %s", got, formato1Brasil)
			}
		})
	}
	t.Run("CT-M9-62 com um item fora do padrão, o formato 2", func(t *testing.T) {
		for nome, mexe := range map[string]func(*calculo.PerfilEfetivo){
			"forma":         func(e *calculo.PerfilEfetivo) { e.Recuperacao = calculo.RecuperacaoParalela },
			"oportunidades": func(e *calculo.PerfilEfetivo) { e.ExameOportunidades = 1 },
			"nota final":    func(e *calculo.PerfilEfetivo) { e.ExameNotaFinal = calculo.ExameLimitadaAAprovacao },
			"nota própria":  func(e *calculo.PerfilEfetivo) { e.ExameNotaAprovacao = pdec("4.0") },
		} {
			e := padraoExplicito
			mexe(&e)
			if got := codificar(t, e); !strings.HasPrefix(got, `{"formato":2,`) {
				t.Errorf("%s fora do padrão devia gravar o formato 2: %s", nome, got)
			}
		}
	})
}

func TestInstantaneoFormato2(t *testing.T) {
	t.Run("CT-M9-62 os dez campos, ida e volta", func(t *testing.T) {
		e := perfilM9bForaDoPadrao()
		raw, err := perfil.CodificarInstantaneo(e)
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != formato2ForaDoPadrao {
			t.Fatalf("got  %s\nwant %s", raw, formato2ForaDoPadrao)
		}
		got, err := perfil.DecodificarInstantaneo(raw)
		if err != nil {
			t.Fatal(err)
		}
		assertIguais(t, e, got)
		m9bConferirBlocos(t, got, calculo.RecuperacaoMedia, "6.0", 2, 1, calculo.RecuperacaoAbaixoDaAprovacao,
			2, calculo.ExameMediaComExame, "5.0", 6, 4)
		raw2, _ := perfil.CodificarInstantaneo(got)
		if string(raw2) != string(raw) {
			t.Fatalf("a volta não é sem perda:\n%s\n%s", raw, raw2)
		}
	})
	t.Run("CT-M9-62 pesos 0 com media e teto 6,0: o formato 2 grava 1, nunca 0", func(t *testing.T) {
		e := perfil.Efetivo(perfil.ModeloBrasil(), nil)
		e.Recuperacao, e.TetoRecuperacao = calculo.RecuperacaoMedia, pdec("6.0")
		e.ElegibilidadeRecuperacao, e.ExameNotaFinal = calculo.RecuperacaoTodos, calculo.ExameNotaDoExame
		e.PesoPeriodoRecuperacao, e.PesoRecuperacao, e.ExamePesoMedia, e.ExamePesoExame = 0, 0, 0, 0
		raw, err := perfil.CodificarInstantaneo(e)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		for _, frag := range []string{`"formato":2,`, `"recuperacaoPesoPeriodo":1,`, `"recuperacaoPesoRecuperacao":1,`,
			`"examePesoMedia":1,`, `"examePesoExame":1}`, `"recuperacaoTeto":"6",`, `"exameNotaAprovacao":null,`} {
			if !strings.Contains(s, frag) {
				t.Errorf("faltou %s em %s", frag, s)
			}
		}
		got, err := perfil.DecodificarInstantaneo(raw)
		if err != nil {
			t.Fatal(err)
		}
		m9bConferirBlocos(t, got, calculo.RecuperacaoMedia, "6.0", 1, 1, calculo.RecuperacaoTodos,
			0, calculo.ExameNotaDoExame, "", 1, 1)
	})
}

// CT-M9-62: os fechamentos anteriores ao M9b (formato 1) valem com os itens do M9b no padrão.
func TestInstantaneoFormato1LidoComoSemRecuperacao(t *testing.T) {
	got, err := perfil.DecodificarInstantaneo([]byte(formato1Brasil))
	if err != nil {
		t.Fatal(err)
	}
	m9bConferirPadrao(t, got)
	if erros := got.Validar(); len(erros) != 0 {
		t.Fatalf("o perfil lido devia ser válido: %v", erros)
	}
}

func TestDecodificarInstantaneoFormato2Invalido(t *testing.T) {
	t.Run("CT-M9-62 o literal válido do formato 2 é lido", func(t *testing.T) {
		if _, err := perfil.DecodificarInstantaneo([]byte(formato2ForaDoPadrao)); err != nil {
			t.Fatalf("o formato 2 válido devia ser lido: %v", err)
		}
	})
	troca := func(t *testing.T, de, para string) []byte {
		t.Helper()
		s := strings.Replace(formato2ForaDoPadrao, de, para, 1)
		if s == formato2ForaDoPadrao {
			t.Fatalf("troca %q não achou nada", de)
		}
		return []byte(s)
	}
	casos := map[string]func(t *testing.T) []byte{
		"chave do M9b faltando": func(t *testing.T) []byte {
			return troca(t, `"recuperacaoTeto":"6",`, ``)
		},
		"teto malformado": func(t *testing.T) []byte {
			return troca(t, `"recuperacaoTeto":"6"`, `"recuperacaoTeto":"abc"`)
		},
		"nota própria malformada": func(t *testing.T) []byte {
			return troca(t, `"exameNotaAprovacao":"5"`, `"exameNotaAprovacao":"abc"`)
		},
		"forma desconhecida": func(t *testing.T) []byte {
			return troca(t, `"recuperacaoPeriodo":"media"`, `"recuperacaoPeriodo":"media_com_teto"`)
		},
		"teto com paralela (não passa no Validar)": func(t *testing.T) []byte {
			return troca(t, `"recuperacaoPeriodo":"media"`, `"recuperacaoPeriodo":"paralela"`)
		},
		"formato 1 com as chaves do M9b": func(t *testing.T) []byte {
			return troca(t, `"formato":2`, `"formato":1`)
		},
		"formato 3": func(t *testing.T) []byte {
			return troca(t, `"formato":2`, `"formato":3`)
		},
	}
	for nome, raw := range casos {
		t.Run("CT-M9-62 "+nome, func(t *testing.T) {
			b := raw(t)
			if _, err := perfil.DecodificarInstantaneo(b); err == nil {
				t.Errorf("devia recusar: %s", b)
			}
		})
	}
}

// CT-M9-62: no formato 2, o "" dos códigos vale o padrão e é gravado por extenso.
func TestInstantaneoFormato2GravaOPadraoPorExtenso(t *testing.T) {
	e := perfil.Efetivo(perfil.ModeloBrasil(), nil)
	e.Recuperacao, e.ElegibilidadeRecuperacao, e.ExameNotaFinal = "", "", ""
	e.ExameOportunidades = 1 // só o exame sai do padrão
	raw, err := perfil.CodificarInstantaneo(e)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, frag := range []string{`"formato":2,`, `"recuperacaoPeriodo":"nenhuma",`, `"recuperacaoElegibilidade":"todos",`,
		`"exameNotaFinal":"nota_do_exame",`, `"exameOportunidades":1,`} {
		if !strings.Contains(s, frag) {
			t.Errorf("faltou %s em %s", frag, s)
		}
	}
}
