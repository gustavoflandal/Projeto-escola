package ajustenota_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
)

const justificativa = "Trajetória de recuperação no 2º semestre."

// TestAjusteNotaFinal: o professor da disciplina ajusta; a auditoria guarda nota, calculada,
// justificativa e alunos_ids; o quadro e o boletim mostram a final e a calculada; retirar volta à calculada.
func TestAjusteNotaFinal(t *testing.T) {
	f := novaFixtura(t)

	antes := f.celula(f.prof, f.ana)
	if txt(antes.MediaAnual) != "5.0" || antes.Ajuste != nil {
		t.Fatalf("antes do ajuste: média %s, ajuste %v", txt(antes.MediaAnual), antes.Ajuste)
	}
	if antes.PodeAjustar == nil || antes.PodeAjustar.Minimo.StringFixed(1) != "4.0" || antes.PodeAjustar.Maximo.StringFixed(1) != "6.0" {
		t.Fatalf("o intervalo para ajustar deveria ser de 4,0 a 6,0: %+v", antes.PodeAjustar)
	}

	t.Run("CT-M8 lança o ajuste e a célula mostra a final e a calculada", func(t *testing.T) {
		cel, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa))
		if err != nil {
			t.Fatal(err)
		}
		if txt(cel.MediaAnual) != "6.0" || txt(cel.MediaCalculada) != "5.0" {
			t.Errorf("final %s, calculada %s", txt(cel.MediaAnual), txt(cel.MediaCalculada))
		}
		a := cel.Ajuste
		if a == nil || !a.Valido || a.Justificativa == nil || *a.Justificativa != justificativa || a.AjustadoPorNome != "Prof" || a.AjustadoPorID != f.prof.UsuarioID ||
			a.NotaCalculadaNoAjuste.StringFixed(1) != "5.0" || a.Nota.StringFixed(1) != "6.0" || !a.AjustadoEm.Equal(hoje) {
			t.Errorf("ajuste da célula: %+v", a)
		}
		if f.auditorias(dominio.AcaoCadastro) != 1 {
			t.Fatalf("esperava 1 auditoria de cadastro, veio %d", f.auditorias(dominio.AcaoCadastro))
		}
		ant, dep, alunos := f.ultima(dominio.AcaoCadastro)
		if ant != nil || dep["nota"] != "6" && dep["nota"] != "6.0" && dep["nota"] != float64(6) ||
			dep["justificativa"] != justificativa || len(alunos) != 1 || alunos[0] != f.ana.ID {
			t.Errorf("auditoria: antes=%v depois=%v alunos=%v", ant, dep, alunos)
		}
		if _, ok := dep["notaCalculada"]; !ok {
			t.Errorf("a auditoria precisa guardar a nota calculada: %v", dep)
		}
	})

	t.Run("CT-M8 quadro e boletim mostram a nota final e a calculada", func(t *testing.T) {
		c := f.celula(f.prof, f.ana)
		if txt(c.MediaAnual) != "6.0" || txt(c.MediaCalculada) != "5.0" || c.Ajuste == nil {
			t.Errorf("quadro: final %s, calculada %s", txt(c.MediaAnual), txt(c.MediaCalculada))
		}
		d, err := f.bol.MontarBoletim(ctx, f.turma, f.ana.ID, f.prof)
		if err != nil {
			t.Fatal(err)
		}
		var disc *boletim.DisciplinaBoletim
		for i := range d.Disciplinas {
			if d.Disciplinas[i].ID == f.mat {
				disc = &d.Disciplinas[i]
			}
		}
		if disc == nil || txt(disc.MediaAnual) != "6.0" || txt(disc.MediaCalculada) != "5.0" || disc.Ajuste == nil || !disc.Ajuste.Valido {
			t.Fatalf("boletim: %+v", disc)
		}
		var html bytes.Buffer
		if err := boletim.GerarHTML(d, &html); err != nil {
			t.Fatal(err)
		}
		quer := "nota calculada 5,0; ajustada pelo professor para 6,0; justificativa: " + justificativa
		if !strings.Contains(html.String(), quer) {
			t.Errorf("o boletim impresso precisa trazer %q:\n%s", quer, html.String())
		}
		if !strings.Contains(html.String(), "Memória de cálculo") {
			t.Error("o boletim impresso com ajuste traz a memória de cálculo")
		}
	})

	t.Run("CT-M8 o mesmo ajuste de novo não grava nem audita", func(t *testing.T) {
		if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
			t.Fatal(err)
		}
		if n := f.auditorias(dominio.AcaoAlteracao) + f.auditorias(dominio.AcaoCadastro); n != 1 {
			t.Errorf("PUT idempotente: %d registros de auditoria, esperava 1", n)
		}
	})

	t.Run("CT-M8 alterar o ajuste audita o anterior e o novo", func(t *testing.T) {
		cel, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("5.5", "Revisão da prova final."))
		if err != nil {
			t.Fatal(err)
		}
		if txt(cel.MediaAnual) != "5.5" || cel.Ajuste.Justificativa == nil || *cel.Ajuste.Justificativa != "Revisão da prova final." {
			t.Errorf("célula: %s %+v", txt(cel.MediaAnual), cel.Ajuste)
		}
		ant, dep, alunos := f.ultima(dominio.AcaoAlteracao)
		if ant["justificativa"] != justificativa || dep["justificativa"] != "Revisão da prova final." || len(alunos) != 1 {
			t.Errorf("auditoria de alteração: antes=%v depois=%v alunos=%v", ant, dep, alunos)
		}
		if _, ok := ant["nota"]; !ok {
			t.Errorf("o valor anterior leva a nota: %v", ant)
		}
	})

	t.Run("CT-M8 retirar volta para a calculada e audita a exclusão", func(t *testing.T) {
		if err := f.aj.Retirar(ctx, f.prof, f.turma, f.ana.ID, f.mat); err != nil {
			t.Fatal(err)
		}
		c := f.celula(f.prof, f.ana)
		if txt(c.MediaAnual) != "5.0" || c.Ajuste != nil {
			t.Errorf("depois de retirar: média %s, ajuste %v", txt(c.MediaAnual), c.Ajuste)
		}
		ant, dep, alunos := f.ultima(dominio.AcaoExclusao)
		if ant["justificativa"] != "Revisão da prova final." || dep != nil || len(alunos) != 1 || alunos[0] != f.ana.ID {
			t.Errorf("auditoria de exclusão: antes=%v depois=%v alunos=%v", ant, dep, alunos)
		}
		err := f.aj.Retirar(ctx, f.prof, f.turma, f.ana.ID, f.mat)
		quer(t, "retirar sem ajuste", err, dominio.TipoNaoEncontrado, "AJUSTE_NAO_ENCONTRADO")
	})
}

// TestAjusteValidacao: os erros da 4.5 e da 10.6, cada um com o seu código.
func TestAjusteValidacao(t *testing.T) {
	f := novaFixtura(t)
	longa := strings.Repeat("a", 501)
	casos := []struct {
		nome   string
		aluno  dominio.Aluno
		corpo  ajustenota.Corpo
		tipo   dominio.TipoErro
		codigo string
		campo  string
	}{
		{"CT-M8 justificativa vazia", f.ana, corpo("6.0", ""), dominio.TipoValidacao, "DADOS_INVALIDOS", "justificativa"},
		{"CT-M8 justificativa só com espaços", f.ana, corpo("6.0", "   "), dominio.TipoValidacao, "DADOS_INVALIDOS", "justificativa"},
		{"CT-M8 justificativa acima de 500 caracteres", f.ana, corpo("6.0", longa), dominio.TipoValidacao, "DADOS_INVALIDOS", "justificativa"},
		{"CT-M8 nota ausente", f.ana, ajustenota.Corpo{Justificativa: justificativa}, dominio.TipoValidacao, "DADOS_INVALIDOS", "nota"},
		{"CT-M8 nota com mais casas que o perfil", f.ana, corpo("5.55", justificativa), dominio.TipoValidacao, "DADOS_INVALIDOS", "nota"},
		{"CT-M8 nota acima do limite", f.ana, corpo("6.1", justificativa), dominio.TipoRegraViolada, "AJUSTE_FORA_DO_LIMITE", ""},
		{"CT-M8 nota abaixo do limite", f.ana, corpo("3.9", justificativa), dominio.TipoRegraViolada, "AJUSTE_FORA_DO_LIMITE", ""},
		{"CT-M8 nota fora da escala", f.ana, corpo("11", justificativa), dominio.TipoRegraViolada, "AJUSTE_FORA_DO_LIMITE", ""},
		{"CT-M8 aluno sem nota calculada", f.bruno, corpo("5.0", justificativa), dominio.TipoRegraViolada, "SEM_NOTA_CALCULADA", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := f.aj.Ajustar(ctx, f.prof, f.turma, c.aluno.ID, f.mat, c.corpo)
			e := quer(t, c.nome, err, c.tipo, c.codigo)
			if e != nil && c.campo != "" && e.Campos[c.campo] == "" {
				t.Errorf("faltou o campo %q: %v", c.campo, e.Campos)
			}
		})
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("nenhum pedido inválido grava: %d ajustes", n)
	}

	t.Run("CT-M8 a mensagem do limite traz o intervalo", func(t *testing.T) {
		_, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("7.0", justificativa))
		e := quer(t, "limite", err, dominio.TipoRegraViolada, "AJUSTE_FORA_DO_LIMITE")
		if e != nil && !strings.Contains(e.Mensagem, "de 4,0 a 6,0") {
			t.Errorf("a mensagem deveria trazer o intervalo: %q", e.Mensagem)
		}
	})

	t.Run("CT-M8 ajuste desligado no perfil", func(t *testing.T) {
		f.sql(`UPDATE perfil_avaliacao SET ajuste_final = 'desligado', ajuste_final_limite = NULL WHERE ano_letivo_id = $1`, f.ano.ID)
		_, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("5.0", justificativa))
		quer(t, "desligado", err, dominio.TipoRegraViolada, "AJUSTE_DESLIGADO")
		if c := f.celula(f.prof, f.ana); c.PodeAjustar != nil {
			t.Errorf("com o ajuste desligado ninguém pode ajustar: %+v", c.PodeAjustar)
		}
	})

	t.Run("CT-M8 ajuste livre vai até os limites da escala", func(t *testing.T) {
		f.sql(`UPDATE perfil_avaliacao SET ajuste_final = 'livre' WHERE ano_letivo_id = $1`, f.ano.ID)
		c := f.celula(f.prof, f.ana)
		if c.PodeAjustar == nil || c.PodeAjustar.Minimo.String() != "0" || c.PodeAjustar.Maximo.String() != "10" {
			t.Fatalf("intervalo livre: %+v", c.PodeAjustar)
		}
		cel, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("9.5", justificativa))
		if err != nil {
			t.Fatal(err)
		}
		if txt(cel.MediaAnual) != "9.5" {
			t.Errorf("média %s", txt(cel.MediaAnual))
		}
	})
}

// TestAjusteAlunoInativo: o aluno desativado não recebe ajuste (422), e a célula não oferece o ajuste.
func TestAjusteAlunoInativo(t *testing.T) {
	f := novaFixtura(t)
	if err := f.esc.DesativarAluno(ctx, f.admin, f.ana.ID, nil); err != nil {
		t.Fatal(err)
	}
	_, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("5.0", justificativa))
	quer(t, "aluno inativo", err, dominio.TipoRegraViolada, "ALUNO_INATIVO")
}

// TestAjusteDepoisDoUltimoFechamento: com o último período fechado, 422 PERIODO_FINAL_FECHADO; depois
// da reabertura, aceito.
func TestAjusteDepoisDoUltimoFechamento(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	fech, err := f.fecharUltimo()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("CT-M8 último período fechado recusa o ajuste", func(t *testing.T) {
		_, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("5.5", "Outra razão."))
		quer(t, "ajustar", err, dominio.TipoRegraViolada, "PERIODO_FINAL_FECHADO")
		quer(t, "retirar", f.aj.Retirar(ctx, f.prof, f.turma, f.ana.ID, f.mat), dominio.TipoRegraViolada, "PERIODO_FINAL_FECHADO")
		if c := f.celula(f.prof, f.ana); c.PodeAjustar != nil {
			t.Errorf("com o último período fechado a célula não oferece o ajuste: %+v", c.PodeAjustar)
		}
	})
	t.Run("CT-M8 depois da reabertura o ajuste volta a ser possível", func(t *testing.T) {
		if err := f.av.ReabrirPeriodo(ctx, f.coord, fech.ID); err != nil {
			t.Fatal(err)
		}
		cel, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("5.5", "Outra razão."))
		if err != nil {
			t.Fatal(err)
		}
		if txt(cel.MediaAnual) != "5.5" || cel.PodeAjustar == nil {
			t.Errorf("célula depois da reabertura: %s %+v", txt(cel.MediaAnual), cel.PodeAjustar)
		}
	})
}

// TestFechamentoComAjusteForaDaRegra: o fechamento do último período é recusado enquanto houver ajuste
// fora da regra na disciplina (D-61), com os alunos; o fechamento de outro período não é.
func TestFechamentoComAjusteForaDaRegra(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	// A nota calculada sobe para 10,0: o ajuste de 6,0 sai do limite de 9,0 a 10,0.
	f.avaliar(f.ana, dominio.EstadoA, dominio.EstadoA)

	c := f.celula(f.prof, f.ana)
	if txt(c.MediaAnual) != "10.0" || c.Ajuste == nil || c.Ajuste.Valido {
		t.Fatalf("ajuste fora da regra: final %s, ajuste %+v", txt(c.MediaAnual), c.Ajuste)
	}
	if txt(c.MediaCalculada) != "10.0" {
		t.Errorf("a calculada continua: %s", txt(c.MediaCalculada))
	}

	t.Run("CT-M8 fechar o último período é recusado, com o aluno", func(t *testing.T) {
		_, err := f.fecharUltimo()
		e := quer(t, "fechar", err, dominio.TipoRegraViolada, "AJUSTE_FORA_DA_REGRA")
		if e != nil {
			if _, ok := e.Campos["alunos."+f.ana.ID.String()]; !ok {
				t.Errorf("o erro precisa apontar o aluno: %v", e.Campos)
			}
			if len(e.Campos) != 1 {
				t.Errorf("só a Ana tem ajuste fora da regra: %v", e.Campos)
			}
		}
		if n := f.contar(`SELECT count(*) FROM fechamento`); n != 0 {
			t.Errorf("nenhum fechamento gravado: %d", n)
		}
	})
	t.Run("CT-M8 fechar outro período não é recusado", func(t *testing.T) {
		if _, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.periodos[1]); err != nil {
			t.Fatalf("o 2º período fecha com ajuste fora da regra: %v", err)
		}
	})
	t.Run("CT-M8 retirar o ajuste libera o fechamento", func(t *testing.T) {
		if err := f.aj.Retirar(ctx, f.prof, f.turma, f.ana.ID, f.mat); err != nil {
			t.Fatal(err)
		}
		if _, err := f.fecharUltimo(); err != nil {
			t.Fatalf("depois de retirar: %v", err)
		}
	})
}

// TestFechamentoComAjusteValido: o ajuste que cabe na regra não impede o fechamento do último período.
func TestFechamentoComAjusteValido(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.fecharUltimo(); err != nil {
		t.Fatalf("ajuste válido: %v", err)
	}
	c := f.celula(f.prof, f.ana)
	if txt(c.MediaAnual) != "6.0" || c.Ajuste == nil || !c.Ajuste.Valido {
		t.Errorf("o ajuste continua valendo depois do fechamento: %s %+v", txt(c.MediaAnual), c.Ajuste)
	}
}

// TestAjusteNoResultado: o ajuste muda a nota que o resultado compara (RN-08), e retirá-lo muda de volta.
func TestAjusteNoResultado(t *testing.T) {
	f := novaFixtura(t)
	f.avaliar(f.bruno, dominio.EstadoA, dominio.EstadoA) // sem NAV pendente para fechar o 1º período
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	// Fecha os quatro períodos da Matemática (os três últimos sem objetivos).
	var ultimo *dominio.Fechamento
	for _, p := range f.periodos {
		fe, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p)
		if err != nil {
			t.Fatal(err)
		}
		ultimo = fe
	}
	c := f.celula(f.prof, f.ana)
	if c.Resultado.Situacao != "aprovado" || c.Resultado.Nota == nil || c.Resultado.Nota.StringFixed(1) != "6.0" {
		t.Fatalf("com o ajuste para 6,0 a aprovação é pela nota final: %s %v", c.Resultado.Situacao, c.Resultado.Nota)
	}
	if txt(c.MediaCalculada) != "5.0" {
		t.Errorf("a calculada continua 5,0: %s", txt(c.MediaCalculada))
	}
	// Sem o ajuste, a mesma média de 5,0 reprova.
	if err := f.av.ReabrirPeriodo(ctx, f.coord, ultimo.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.aj.Retirar(ctx, f.prof, f.turma, f.ana.ID, f.mat); err != nil {
		t.Fatal(err)
	}
	if _, err := f.fecharUltimo(); err != nil {
		t.Fatal(err)
	}
	if c := f.celula(f.prof, f.ana); c.Resultado.Situacao != "reprovado_nota" {
		t.Errorf("sem o ajuste: %s", c.Resultado.Situacao)
	}
}

// htmlDoBoletim renderiza o boletim impresso da Ana.
func (f *fixtura) htmlDoBoletim() (boletim.DadosBoletim, string) {
	f.t.Helper()
	d, err := f.bol.MontarBoletim(ctx, f.turma, f.ana.ID, f.prof)
	f.ok(err)
	var html bytes.Buffer
	f.ok(boletim.GerarHTML(d, &html))
	return d, html.String()
}

// TestBoletimSemAjusteFicaComoAntes: sem ajuste na turma, o boletim impresso não ganha a memória de cálculo
// (a equivalência com o M7b compara o HTML linha a linha), mas o JSON já traz a memória.
func TestBoletimSemAjusteFicaComoAntes(t *testing.T) {
	f := novaFixtura(t)
	d, html := f.htmlDoBoletim()
	if strings.Contains(html, "Memória de cálculo") || strings.Contains(html, "class=\"memoria\"") {
		t.Error("sem ajuste, o HTML não tem o bloco de memória")
	}
	m := d.Memoria
	if m.CriterioDenominador != "cadastrados" || m.BaseAprovacao != "exibida" || m.MediaFinal != "simples" || m.Conversao.Forma != "proporcional" ||
		len(m.Conversao.Faixas) != 0 || m.Escala.CasasDecimais != 1 || m.NotaAprovacao.StringFixed(1) != "6.0" || m.PerfilVersao < 1 {
		t.Errorf("memória de cálculo: %+v", m)
	}
	if d.Perfil.AjusteNotaFinal != "limitado" || d.Perfil.QuantidadePeriodos != 4 {
		t.Errorf("bloco perfil: %+v", d.Perfil)
	}
}

// TestBoletimComAjusteForaDaRegra: o ajuste que deixou de caber aparece no boletim como não considerado, com a
// calculada de agora.
func TestBoletimComAjusteForaDaRegra(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	f.avaliar(f.ana, dominio.EstadoA, dominio.EstadoA) // a calculada vai a 10,0
	_, html := f.htmlDoBoletim()
	quer := "ajuste do professor para 6,0 fora da regra atual, não considerado; nota calculada 10,0; justificativa: " + justificativa
	if !strings.Contains(html, quer) {
		t.Errorf("o boletim precisa explicar o ajuste que não vale:\n%s", html)
	}
}

// TestConceitoNoQuadroENoBoletim: com expressão em número e conceito, as células trazem o conceito de cada
// período e o da nota final (do perfil), e o boletim impresso mostra o rótulo ao lado da nota.
func TestConceitoNoQuadroENoBoletim(t *testing.T) {
	f := novaFixtura(t)
	f.sql(`UPDATE perfil_avaliacao SET expressao = 'numero_e_conceito',
		conceitos = '[{"notaDe":0,"rotulo":"Insuficiente"},{"notaDe":5,"rotulo":"Regular"},{"notaDe":8,"rotulo":"Ótimo"}]' WHERE ano_letivo_id = $1`, f.ano.ID)
	c := f.celula(f.prof, f.ana)
	if len(c.Conceitos) != 4 || c.Conceitos[0] != "Regular" || c.Conceitos[1] != "" || c.ConceitoFinal != "Regular" {
		t.Errorf("conceitos da célula: %v final %q", c.Conceitos, c.ConceitoFinal)
	}
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("4.5", justificativa)); err != nil {
		t.Fatal(err)
	}
	if c := f.celula(f.prof, f.ana); c.ConceitoFinal != "Insuficiente" || c.Conceitos[0] != "Regular" {
		t.Errorf("o conceito final segue a nota final ajustada (4,5): %q; o do período continua: %q", c.ConceitoFinal, c.Conceitos[0])
	}
	_, html := f.htmlDoBoletim()
	if !strings.Contains(html, "4.5 (Insuficiente)") || !strings.Contains(html, "5.0 (Regular)") {
		t.Errorf("o boletim mostra o conceito ao lado da nota:\n%s", html)
	}
}

// TestPodeAjustarSoParaOProfessor: o intervalo para ajustar só vai a quem pode ajustar agora; o aluno inativo
// e o outro professor não o recebem.
func TestPodeAjustarSoParaOProfessor(t *testing.T) {
	f := novaFixtura(t)
	for nome, ator := range map[string]dominio.Ator{"admin": f.admin, "coordenação": f.coord} {
		if c := f.celula(ator, f.ana); c.PodeAjustar != nil {
			t.Errorf("%s não ajusta: %+v", nome, c.PodeAjustar)
		}
	}
	if c := f.celula(f.prof, f.bruno); c.PodeAjustar != nil {
		t.Errorf("sem nota calculada não há intervalo: %+v", c.PodeAjustar)
	}
	if c := f.celula(f.prof, f.ana); c.PodeAjustar == nil {
		t.Error("o professor da disciplina recebe o intervalo")
	}
}

// TestFalhaNaAuditoriaDesfazOAjuste: a auditoria é da mesma transação do ajuste (regras 7 e 9).
func TestFalhaNaAuditoriaDesfazOAjuste(t *testing.T) {
	f := novaFixtura(t)
	// Um gatilho que recusa a inserção de auditoria da entidade do ajuste simula a falha ao gravar.
	f.sql(`CREATE OR REPLACE FUNCTION recusa_auditoria_ajuste() RETURNS trigger AS $$
		BEGIN
			IF NEW.entidade = 'nota_final_ajuste' THEN RAISE EXCEPTION 'auditoria indisponível'; END IF;
			RETURN NEW;
		END $$ LANGUAGE plpgsql`)
	f.sql(`CREATE TRIGGER trg_recusa_auditoria_ajuste BEFORE INSERT ON auditoria FOR EACH ROW EXECUTE FUNCTION recusa_auditoria_ajuste()`)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err == nil {
		t.Fatal("a falha ao auditar deveria falhar o ajuste")
	}
	if n := f.contar(`SELECT count(*) FROM nota_final_ajuste`); n != 0 {
		t.Errorf("o ajuste deveria ter sido desfeito: %d linhas", n)
	}
}

// TestMemoriaPeloPerfilDaLinha: depois do ano encerrado, a nota de aprovação muda de 6,0 para 7,0 (item de
// política, editável com o perfil travado). O boletim diz o que decidiu as notas (6,0, do fechamento), e não o
// perfil de hoje, no JSON e no HTML; o bloco "perfil" continua sendo o atual.
func TestMemoriaPeloPerfilDaLinha(t *testing.T) {
	f := novaFixtura(t)
	f.avaliar(f.bruno, dominio.EstadoA, dominio.EstadoA)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	for _, p := range f.periodos {
		if _, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p); err != nil {
			t.Fatal(err)
		}
	}
	f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 7, versao = versao + 1 WHERE ano_letivo_id = $1`, f.ano.ID)

	d, html := f.htmlDoBoletim()
	if d.Memoria.NotaAprovacao.StringFixed(1) != "6.0" || d.Memoria.PerfilVersao != 1 {
		t.Errorf("a memória é a do perfil que decidiu as notas (6,0, versão 1): %+v", d.Memoria)
	}
	if d.Perfil.NotaAprovacao.StringFixed(1) != "7.0" || d.Perfil.Versao != 2 {
		t.Errorf("o bloco perfil é o de hoje: %+v", d.Perfil)
	}
	if !strings.Contains(html, "nota mínima 6,0") || strings.Contains(html, "nota mínima 7,0") || !strings.Contains(html, "versão 1.") {
		t.Errorf("o HTML precisa dizer 6,0 e a versão 1:\n%s", html)
	}
	for _, disc := range d.Disciplinas {
		if disc.Memoria != nil {
			t.Errorf("as disciplinas têm o mesmo perfil: %s tem memória própria", disc.Nome)
		}
	}
}

// TestFaixaUsadaNoBoletim: com a conversão por tabela, o JSON do boletim traz, por período, a faixa que
// converteu o percentual em nota, e a memória traz a tabela (percentuais e notas como texto).
func TestFaixaUsadaNoBoletim(t *testing.T) {
	f := novaFixtura(t)
	f.sql(`UPDATE perfil_avaliacao SET conversao = 'tabela',
		faixas_conversao = '[{"percentualDe":0,"nota":2},{"percentualDe":50,"nota":6},{"percentualDe":80,"nota":9}]' WHERE ano_letivo_id = $1`, f.ano.ID)
	d, _ := f.htmlDoBoletim()
	var usadas []*int
	for _, disc := range d.Disciplinas {
		if disc.ID == f.mat {
			usadas = disc.FaixasUsadas
		}
	}
	if len(usadas) != 4 || usadas[0] == nil || *usadas[0] != 1 || usadas[1] != nil || usadas[3] != nil {
		t.Errorf("faixa usada por período: %v", usadas)
	}
	fx := d.Memoria.Conversao.Faixas
	if d.Memoria.Conversao.Forma != "tabela" || len(fx) != 3 || fx[1].PercentualDe.String() != "50" || fx[1].Nota.String() != "6" {
		t.Errorf("tabela na memória: %+v", d.Memoria.Conversao)
	}
	b, _ := json.Marshal(d.Memoria.Conversao)
	if !strings.Contains(string(b), `"percentualDe":"50"`) {
		t.Errorf("os números da memória saem como texto: %s", b)
	}
}

// TestOutroProfessorReenviandoOMesmoAjuste: com o mesmo valor, o novo autor fica registrado (grava e audita).
func TestOutroProfessorReenviandoOMesmoAjuste(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	f.sql(`UPDATE turma SET regente_id = $1 WHERE id = $2`, f.profB.UsuarioID, f.turma)
	cel, err := f.aj.Ajustar(ctx, f.profB, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa))
	if err != nil {
		t.Fatal(err)
	}
	if cel.Ajuste == nil || cel.Ajuste.AjustadoPorID != f.profB.UsuarioID {
		t.Errorf("o novo autor precisa constar: %+v", cel.Ajuste)
	}
	if ant, dep, _ := f.ultima(dominio.AcaoAlteracao); ant["ajustadoPor"] != f.prof.UsuarioID.String() || dep["ajustadoPor"] != f.profB.UsuarioID.String() {
		t.Errorf("a auditoria mostra a troca de autor: antes=%v depois=%v", ant, dep)
	}
	if f.auditorias(dominio.AcaoAlteracao) != 1 {
		t.Errorf("a troca de autor é auditada: %d", f.auditorias(dominio.AcaoAlteracao))
	}
}

// comPortugues liga Língua Portuguesa à 4ºB (mesmo professor): a turma passa a ter duas disciplinas.
func (f *fixtura) comPortugues() {
	f.t.Helper()
	_, err := f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID}, {DisciplinaID: f.port, ProfessorID: &f.prof.UsuarioID}})
	f.ok(err)
}

// fecharTudo fecha os quatro períodos da Matemática (o 1º com o Bruno avaliado, para não haver NAV).
func (f *fixtura) fecharTudoDaMatematica() {
	f.t.Helper()
	f.avaliar(f.bruno, dominio.EstadoA, dominio.EstadoA)
	for _, p := range f.periodos {
		_, err := f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, p)
		f.ok(err)
	}
}

// TestMemoriaIgualPorValorNaoPorRepresentacao: uma disciplina toda fechada (perfil do instantâneo, lido do JSON) e
// outra aberta (perfil atual, lido do banco) têm o mesmo perfil; nenhuma leva memória própria, mesmo que o
// decimal tenha representação interna diferente (aprovação 6,00 no banco, 6 no instantâneo).
func TestMemoriaIgualPorValorNaoPorRepresentacao(t *testing.T) {
	f := novaFixtura(t)
	f.comPortugues()
	f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 6.0, frequencia_minima = 75.00 WHERE ano_letivo_id = $1`, f.ano.ID)
	f.fecharTudoDaMatematica()
	d, _ := f.htmlDoBoletim()
	if len(d.Disciplinas) != 2 {
		t.Fatalf("esperava 2 disciplinas, veio %d", len(d.Disciplinas))
	}
	for _, disc := range d.Disciplinas {
		if disc.Memoria != nil {
			t.Errorf("CT-M8 mesmo perfil em valor: %s não deveria ter memória própria: %+v", disc.Nome, disc.Memoria)
		}
	}
}

// TestMemoriaPorDisciplinaQuandoOPerfilDifere: a aprovação mudou depois do fechamento da Matemática; o Português
// (aberto) é decidido pelo perfil de hoje. Uma das duas leva memória própria, e o HTML separa as linhas por disciplina.
func TestMemoriaPorDisciplinaQuandoOPerfilDifere(t *testing.T) {
	f := novaFixtura(t)
	f.comPortugues()
	if _, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, corpo("6.0", justificativa)); err != nil {
		t.Fatal(err)
	}
	f.fecharTudoDaMatematica()
	f.sql(`UPDATE perfil_avaliacao SET nota_aprovacao = 7, versao = versao + 1 WHERE ano_letivo_id = $1`, f.ano.ID)
	d, html := f.htmlDoBoletim()
	var proprias int
	vistas := map[string]string{}
	for _, disc := range d.Disciplinas {
		if disc.Memoria != nil {
			proprias++
			vistas[disc.Nome] = disc.Memoria.NotaAprovacao.String()
		}
	}
	if proprias != 1 {
		t.Fatalf("exatamente uma disciplina difere da memória do topo: %d (%v)", proprias, vistas)
	}
	if d.Memoria.NotaAprovacao.String() == "" || !strings.Contains(html, "Matemática:") || !strings.Contains(html, "Língua Portuguesa:") ||
		!strings.Contains(html, "nota mínima 6,0") || !strings.Contains(html, "nota mínima 7,0") {
		t.Errorf("o HTML precisa ter as linhas por disciplina, com 6,0 e 7,0:\n%s", html)
	}
}

// TestIndiceDaFaixaUsadaBateComALista: o índice de faixasUsadas aponta a faixa da lista exibida na memória.
func TestIndiceDaFaixaUsadaBateComALista(t *testing.T) {
	f := novaFixtura(t)
	f.sql(`UPDATE perfil_avaliacao SET conversao = 'tabela',
		faixas_conversao = '[{"percentualDe":0,"nota":2},{"percentualDe":50,"nota":6},{"percentualDe":80,"nota":9}]' WHERE ano_letivo_id = $1`, f.ano.ID)
	d, _ := f.htmlDoBoletim()
	for _, disc := range d.Disciplinas {
		if disc.ID != f.mat {
			continue
		}
		idx := disc.FaixasUsadas[0]
		if idx == nil {
			t.Fatal("o 1º período tem nota, então tem faixa")
		}
		if got, nota := d.Memoria.Conversao.Faixas[*idx].Nota.String(), disc.Notas[0].String(); got != nota {
			t.Errorf("a faixa %d da memória tem nota %s, e o período tem %s", *idx, got, nota)
		}
	}
}

// TestNotaInvalidaTemMensagemPropria: "abc" não é "campo obrigatório".
func TestNotaInvalidaTemMensagemPropria(t *testing.T) {
	f := novaFixtura(t)
	var n dominio.NotaTexto
	_ = json.Unmarshal([]byte(`"abc"`), &n)
	_, err := f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, ajustenota.Corpo{Nota: &n, Justificativa: "ok"})
	e := quer(t, "nota inválida", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	if e != nil && !strings.Contains(e.Campos["nota"], "número") {
		t.Errorf("mensagem da nota inválida: %q", e.Campos["nota"])
	}
	_, err = f.aj.Ajustar(ctx, f.prof, f.turma, f.ana.ID, f.mat, ajustenota.Corpo{Justificativa: "ok"})
	if e := quer(t, "nota ausente", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && e.Campos["nota"] != "Campo obrigatório." {
		t.Errorf("mensagem da nota ausente: %q", e.Campos["nota"])
	}
}
