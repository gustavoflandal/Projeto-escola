package calculo_test

import (
	"math/big"
	"testing"

	"alcance/internal/servico/calculo"
)

// MemoriaDoPeriodo (M9b, T18; parecer do guardiao-calculo): o papel de cada instrumento, a situação, o motivo e o resumo
// da etapa da recuperação. Os valores são os do CT-M9-23: P1 4,0 e T1 5,6 (P_orig 0,48), recuperação 7,5 de 10.

func m9bMemoria(is []calculo.Instrumento, p calculo.PerfilEfetivo) (calculo.MemoriaPeriodo, calculo.PercentualPeriodo) {
	pp, _ := calculo.NotaDoPeriodoComposta(calculo.Composicao{Modalidade: calculo.ModalidadeNotas}, nil, is, p)
	return calculo.MemoriaDoPeriodo(is, pp, p), pp
}

func TestMemoriaDoPeriodoSubstitutiva(t *testing.T) {
	is := m9bCom(m9bComuns48(), m9bRec("2", "10", m9Nota("7.5")), m9bRec("2", "10", m9Nota("6")), m9bRec("2", "10", m9Pendente),
		m9bRec("2", "10", m9Ausente))
	m, _ := m9bMemoria(is, m9bPerfil(calculo.RecuperacaoSubstitutiva))
	if len(m.Itens) != 6 {
		t.Fatalf("itens: %d", len(m.Itens))
	}
	for _, k := range []int{0, 1} {
		if c := m.Itens[k]; c.Papel != calculo.PapelComum || !c.Entra || c.Percentual == nil {
			t.Errorf("comum %d: %+v", k, c)
		}
	}
	melhor, outra, naoFez, ausente := m.Itens[2], m.Itens[3], m.Itens[4], m.Itens[5]
	if melhor.Papel != calculo.PapelRecuperacao || melhor.Entra || melhor.Situacao != calculo.SituacaoNotaLancada || !melhor.Melhor ||
		melhor.Motivo != "" || melhor.Percentual.Cmp(big.NewRat(3, 4)) != 0 {
		t.Errorf("a melhor recuperação: %+v", melhor)
	}
	if outra.Melhor || outra.Situacao != calculo.SituacaoNotaLancada {
		t.Errorf("a outra recuperação não é a melhor: %+v", outra)
	}
	if naoFez.Situacao != calculo.SituacaoNotaNaoFez || naoFez.Percentual != nil || naoFez.Entra {
		t.Errorf("quem não fez nunca fica pendente: %+v", naoFez)
	}
	if ausente.Situacao != calculo.SituacaoNotaAusente || ausente.Entra {
		t.Errorf("ausência na recuperação: %+v", ausente)
	}
	r := m.Recuperacao
	if r == nil || r.Forma != calculo.RecuperacaoSubstitutiva || !r.Aplicada || r.LimitadaAoTeto || r.SemMedia || !r.Elegivel ||
		r.POriginal.Cmp(big.NewRat(12, 25)) != 0 || r.PRec.Cmp(big.NewRat(3, 4)) != 0 || r.Combinado.Cmp(big.NewRat(3, 4)) != 0 {
		t.Fatalf("resumo: %+v", r)
	}
	m9ConferirNota(t, r.NotaDaConta, "7.5")
	m9ConferirNota(t, r.Original, "4.8")
	if r.PesoPeriodo != 0 || r.PesoRecuperacao != 0 {
		t.Errorf("os pesos só valem na média: %d e %d", r.PesoPeriodo, r.PesoRecuperacao)
	}
}

func TestMemoriaDoPeriodoMediaComTetoEPesos(t *testing.T) {
	is := m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("7.5")))
	p := m9bComTeto(m9bComPesos(m9bPerfil(calculo.RecuperacaoMedia), 2, 1), "5.5")
	m, _ := m9bMemoria(is, p)
	r := m.Recuperacao
	if r == nil || !r.Aplicada || !r.LimitadaAoTeto || r.PesoPeriodo != 2 || r.PesoRecuperacao != 1 || r.Teto == nil || r.Teto.String() != "5.5" {
		t.Fatalf("resumo: %+v", r)
	}
	// (2 × 0,48 + 0,75) ÷ 3 = 0,57: a nota da conta (5,7) passa do teto 5,5, e o período fica com o teto.
	if r.Combinado.Cmp(big.NewRat(57, 100)) != 0 {
		t.Errorf("combinado: %v", r.Combinado)
	}
	m9ConferirNota(t, r.NotaDaConta, "5.7")
	if m.Itens[2].Motivo != "" {
		t.Errorf("aplicada, a recuperação vale: %q", m.Itens[2].Motivo)
	}
}

func TestMemoriaDoPeriodoMotivos(t *testing.T) {
	semMedia := []calculo.Instrumento{m9bRec("1", "10", m9Nota("7.5"))}
	abaixo := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	abaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
	acima := []calculo.Instrumento{m9Instr("1", "10", m9Nota("6.5")), m9bRec("1", "10", m9Nota("8"))}
	naoSuperou := m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("3")))
	media := m9bPerfil(calculo.RecuperacaoMedia)
	tetoMenor := m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("9")))
	casos := []struct {
		nome   string
		is     []calculo.Instrumento
		p      calculo.PerfilEfetivo
		motivo calculo.MotivoRecuperacao
	}{
		{"sem média: a recuperação não cria nota", semMedia, m9bPerfil(calculo.RecuperacaoSubstitutiva), calculo.MotivoRecSemMedia},
		{"sem média, mesmo elegível", semMedia, abaixo, calculo.MotivoRecSemMedia},
		{"acima da aprovação", acima, abaixo, calculo.MotivoRecAcimaDaAprovacao},
		{"não superou a média", naoSuperou, m9bPerfil(calculo.RecuperacaoSubstitutiva), calculo.MotivoRecNaoSuperou},
		{"a conta passou do teto e não superou", tetoMenor, m9bComTeto(media, "4.8"), calculo.MotivoRecTetoNaoSuperou},
		{"recuperação desligada no perfil", m9bCom(m9bComuns48(), m9bRec("1", "10", m9Nota("7.5"))), m9bPerfil(calculo.RecuperacaoNenhuma), calculo.MotivoRecDesligada},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m, _ := m9bMemoria(c.is, c.p)
			it := m.Itens[len(m.Itens)-1]
			if it.Motivo != c.motivo || it.Entra {
				t.Errorf("motivo %q (esperava %q), entra %v", it.Motivo, c.motivo, it.Entra)
			}
			if c.motivo == calculo.MotivoRecDesligada && (it.Situacao != calculo.SituacaoNotaNaoAplicado || m.Recuperacao != nil) {
				t.Errorf("desligada: %+v %+v", it, m.Recuperacao)
			}
		})
	}
	// Com média nula, o resumo marca "sem média".
	m, _ := m9bMemoria(semMedia, m9bPerfil(calculo.RecuperacaoSubstitutiva))
	if m.Recuperacao == nil || !m.Recuperacao.SemMedia || m.Recuperacao.NotaDaConta != nil || m.Recuperacao.Combinado != nil {
		t.Errorf("resumo sem média: %+v", m.Recuperacao)
	}
}

func TestMemoriaDoPeriodoParalela(t *testing.T) {
	p := m9bPerfil(calculo.RecuperacaoParalela)
	// Entra: com nota, elegível e com instrumento comum; é um instrumento comum na memória, e não há resumo da etapa.
	m, _ := m9bMemoria(m9bCom(m9bComuns48(), m9bRec("2", "10", m9Nota("7.5"))), p)
	if it := m.Itens[2]; it.Papel != calculo.PapelComum || !it.Entra || it.Motivo != "" || !it.Melhor || m.Recuperacao != nil {
		t.Errorf("paralela com nota: %+v %+v", it, m.Recuperacao)
	}
	// Sem instrumento comum, a recuperação nunca forma a parcela: não entra, e o motivo é "sem média".
	m, _ = m9bMemoria([]calculo.Instrumento{m9bRec("2", "10", m9Nota("7.5"))}, p)
	if it := m.Itens[0]; it.Entra || it.Motivo != calculo.MotivoRecSemMedia {
		t.Errorf("paralela sem comum: %+v", it)
	}
	// Não elegível: fora, "acima da aprovação".
	abaixo := p
	abaixo.ElegibilidadeRecuperacao = calculo.RecuperacaoAbaixoDaAprovacao
	m, _ = m9bMemoria([]calculo.Instrumento{m9Instr("1", "10", m9Nota("8")), m9bRec("2", "10", m9Nota("9"))}, abaixo)
	if it := m.Itens[1]; it.Entra || it.Motivo != calculo.MotivoRecAcimaDaAprovacao {
		t.Errorf("paralela acima da aprovação: %+v", it)
	}
	// Ausência, dispensa e sem lançamento: situações próprias, sem percentual.
	m, _ = m9bMemoria(m9bCom(m9bComuns48(), m9bRec("2", "10", m9Ausente), m9bRec("2", "10", m9Dispensado), m9bRec("2", "10", m9Pendente)), p)
	if m.Itens[2].Situacao != calculo.SituacaoNotaAusente || m.Itens[3].Situacao != calculo.SituacaoNotaDispensado ||
		m.Itens[4].Situacao != calculo.SituacaoNotaNaoFez || m.Itens[4].Percentual != nil {
		t.Errorf("situações: %+v", m.Itens[2:])
	}
	// Valor máximo não positivo é dado incoerente: sem percentual.
	ruim := m9bRec("2", "0", m9Nota("7"))
	m, _ = m9bMemoria(m9bCom(m9bComuns48(), ruim), p)
	if it := m.Itens[2]; it.Percentual != nil || it.Entra {
		t.Errorf("máximo zero: %+v", it)
	}
}

// No período fechado, a memória vale com a parcela congelada e o perfil do instantâneo: sem os instrumentos refazerem a P_orig.
func TestMemoriaDoPeriodoFechado(t *testing.T) {
	p := m9bPerfil(calculo.RecuperacaoSubstitutiva)
	notas := calculo.PercentualNotas{Valor: big.NewRat(12, 25), Avaliados: 2}
	composicao := calculo.Composicao{Modalidade: calculo.ModalidadeNotas}
	pp := calculo.ComporPercentual(composicao, calculo.Percentual{}, notas)
	pp.Recuperacao = &calculo.ResultadoRecuperacao{Forma: calculo.RecuperacaoSubstitutiva, Elegivel: true}
	r, _ := calculo.AplicarRecuperacao(pp.Valor, big.NewRat(3, 4), p)
	pp.Recuperacao = &r
	m := calculo.MemoriaDoPeriodo([]calculo.Instrumento{m9bRec("1", "10", m9Nota("7.5"))}, pp, p)
	if m.Recuperacao == nil || m.Recuperacao.POriginal.Cmp(big.NewRat(12, 25)) != 0 || !m.Recuperacao.Aplicada {
		t.Errorf("fechado: %+v", m.Recuperacao)
	}
}
