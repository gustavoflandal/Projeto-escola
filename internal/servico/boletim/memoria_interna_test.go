package boletim

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

func perfilBrasil() calculo.PerfilEfetivo { return perfil.Efetivo(perfil.ModeloBrasil(), nil) }

func TestNumeroTextoUsaVirgulaEAsCasasDoPerfil(t *testing.T) {
	casos := []struct {
		n     string
		casas int32
		quer  string
	}{{"7.5", 1, "7,5"}, {"6", 1, "6,0"}, {"10", 2, "10,00"}, {"0", 0, "0"}}
	for _, k := range casos {
		if got := numeroTexto(decimal.RequireFromString(k.n), k.casas); got != k.quer {
			t.Errorf("numeroTexto(%s, %d) = %q, esperava %q", k.n, k.casas, got, k.quer)
		}
	}
}

func TestTextoDoDicionario(t *testing.T) {
	if got := texto("boletim.memoria.titulo"); got != "Memória de cálculo" {
		t.Errorf("sem argumentos: %q", got)
	}
	if got := texto("boletim.memoria.perfil", 3); got != "Perfil de avaliação, versão 3." {
		t.Errorf("com argumentos: %q", got)
	}
	if got := texto("boletim.memoria.nao.existe"); got != "boletim.memoria.nao.existe" {
		t.Errorf("chave desconhecida devolve a própria chave: %q", got)
	}
}

// Toda chave que a memória usa existe no dicionário (a chave que falta apareceria no boletim).
func TestLinhasDaMemoriaDoModeloBrasil(t *testing.T) {
	linhas := linhasDaMemoria(perfilBrasil(), 2)
	if len(linhas) != 7 {
		t.Fatalf("%d linhas, esperava 7: %v", len(linhas), linhas)
	}
	for _, l := range linhas {
		if strings.HasPrefix(l, "boletim.memoria.") {
			t.Errorf("chave sem texto no dicionário: %s", l)
		}
	}
	if linhas[0] != "Perfil de avaliação, versão 2." || linhas[1] != "Escala de 0,0 a 10,0, com 1 casa(s) decimal(is)." {
		t.Errorf("linhas iniciais: %q, %q", linhas[0], linhas[1])
	}
	if !strings.Contains(linhas[6], "6,0") {
		t.Errorf("a nota de aprovação vai na última linha: %q", linhas[6])
	}
}

func TestMemoriaDeComTabelaDeFaixas(t *testing.T) {
	p := perfilBrasil()
	p.Conversao = calculo.ConversaoTabela
	faixas := []dominio.FaixaConversao{
		{PercentualDe: decimal.RequireFromString("0"), Nota: decimal.RequireFromString("1")},
		{PercentualDe: decimal.RequireFromString("60"), Nota: decimal.RequireFromString("6")},
	}
	m := memoriaDe(p, 4, faixas)
	if m.PerfilVersao != 4 || m.Conversao.Forma != "tabela" || len(m.Conversao.Faixas) != 2 {
		t.Fatalf("memória: %+v", m)
	}
	// Na conversão proporcional, as faixas não entram.
	if m := memoriaDe(perfilBrasil(), 1, faixas); len(m.Conversao.Faixas) != 0 {
		t.Errorf("proporcional não leva faixas: %+v", m.Conversao.Faixas)
	}
	// Valor igual, representação diferente: memoriaIgual compara pelo valor.
	a, b := memoriaDe(perfilBrasil(), 1, nil), memoriaDe(perfilBrasil(), 1, nil)
	b.NotaAprovacao = dominio.NotaTexto{Decimal: decimal.RequireFromString("6.00")}
	a.NotaAprovacao = dominio.NotaTexto{Decimal: decimal.RequireFromString("6")}
	if !memoriaIgual(a, b) {
		t.Error("6 e 6,00 são a mesma memória")
	}
	b.PerfilVersao = 2
	if memoriaIgual(a, b) {
		t.Error("versões diferentes não são a mesma memória")
	}
}

func ajusteDe(nota, calculada, just string, valido bool) *apuracao.AjusteExibido {
	return &apuracao.AjusteExibido{
		Nota: decimal.RequireFromString(nota), NotaCalculadaNoAjuste: decimal.RequireFromString(calculada),
		Justificativa: just, Valido: valido,
	}
}

func TestTextoDaMemoria(t *testing.T) {
	turma := &apuracao.Turma{Perfil: perfilBrasil(), Versao: 5}
	disc := func(nome string, ajuste *apuracao.AjusteExibido) DisciplinaBoletim {
		return DisciplinaBoletim{Nome: nome, Ajuste: ajuste, Perfil: perfilBrasil(), PerfilVersao: 5}
	}

	t.Run("sem ajuste, sem memória no impresso", func(t *testing.T) {
		if got := textoDaMemoria(turma, []DisciplinaBoletim{disc("Matemática", nil)}); got != nil {
			t.Errorf("esperava nil, veio %v", got)
		}
		if got := textoDaMemoria(turma, nil); got != nil {
			t.Errorf("sem disciplinas: %v", got)
		}
	})

	t.Run("ajuste válido: a calculada, a ajustada e a justificativa", func(t *testing.T) {
		got := textoDaMemoria(turma, []DisciplinaBoletim{disc("Matemática", ajusteDe("7.5", "6.8", "Recuperou no fim do ano.", true))})
		if len(got) != 8 {
			t.Fatalf("%d linhas, esperava 7 do perfil e 1 do ajuste: %v", len(got), got)
		}
		quer := "Matemática: nota calculada 6,8; ajustada pelo professor para 7,5; justificativa: Recuperou no fim do ano."
		if got[7] != quer {
			t.Errorf("linha do ajuste = %q, esperava %q", got[7], quer)
		}
	})

	t.Run("ajuste fora da regra usa a calculada de agora", func(t *testing.T) {
		d := disc("Matemática", ajusteDe("9", "6.8", "Antiga.", false))
		agora := decimal.RequireFromString("7.1")
		d.MediaCalculada = &agora
		got := textoDaMemoria(turma, []DisciplinaBoletim{d})
		ultima := got[len(got)-1]
		if !strings.Contains(ultima, "fora da regra atual") || !strings.Contains(ultima, "9,0") || !strings.Contains(ultima, "nota calculada 7,1") {
			t.Errorf("linha do ajuste fora da regra: %q", ultima)
		}
		// Sem a média calculada de agora, cai na calculada do ajuste.
		d.MediaCalculada = nil
		got = textoDaMemoria(turma, []DisciplinaBoletim{d})
		if ultima := got[len(got)-1]; !strings.Contains(ultima, "nota calculada 6,8") {
			t.Errorf("sem média calculada: %q", ultima)
		}
	})

	t.Run("perfis diferentes por disciplina: as linhas saem por disciplina", func(t *testing.T) {
		outra := disc("Artes", nil)
		m := MemoriaCalculo{PerfilVersao: 1}
		outra.Memoria = &m
		got := textoDaMemoria(turma, []DisciplinaBoletim{disc("Matemática", ajusteDe("7", "6", "x", true)), outra})
		if got[0] != "Matemática:" || got[8] != "Artes:" {
			t.Errorf("cabeçalhos por disciplina: %q e %q em %v", got[0], got[8], got)
		}
		if !divergem([]DisciplinaBoletim{outra}) || divergem([]DisciplinaBoletim{disc("A", nil)}) {
			t.Error("divergem: só com Memoria preenchida")
		}
	})
}
