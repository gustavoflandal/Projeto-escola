package perfilavaliacao_test

import (
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
)

// Blocos da recuperação e do exame no perfil (M9b, contrato do M9, 9.2; CT-M9-39b (o) e CT-M9-63).

func recuperacao(forma string, teto string, pp, pr int) *perfilavaliacao.RecuperacaoDTO {
	r := &perfilavaliacao.RecuperacaoDTO{Periodo: ptr(forma), Pesos: &perfilavaliacao.PesosRecuperacaoDTO{Periodo: ptr(pp), Recuperacao: ptr(pr)},
		Elegibilidade: ptr("todos")}
	if teto != "" {
		r.Teto = num(teto)
	}
	return r
}

func exame(oport int, forma string, nota string, pm, pe int) *perfilavaliacao.ExameDTO {
	x := &perfilavaliacao.ExameDTO{Oportunidades: ptr(oport), NotaFinal: ptr(forma), Pesos: &perfilavaliacao.PesosExameDTO{Media: ptr(pm), Exame: ptr(pe)}}
	if nota != "" {
		x.NotaAprovacao = num(nota)
	}
	return x
}

func TestPerfilM9bPadraoDoModeloBrasil(t *testing.T) {
	f := novaFixtura(t)
	p := f.perfil(f.ano.ID)
	if p.Recuperacao == nil || *p.Recuperacao.Periodo != "nenhuma" || p.Recuperacao.Teto != nil || *p.Recuperacao.Pesos.Periodo != 1 ||
		*p.Recuperacao.Elegibilidade != "todos" {
		t.Errorf("recuperação padrão: %+v", p.Recuperacao)
	}
	if p.Exame == nil || *p.Exame.Oportunidades != 0 || *p.Exame.NotaFinal != "nota_do_exame" || p.Exame.NotaAprovacao != nil {
		t.Errorf("exame padrão: %+v", p.Exame)
	}
}

func TestPerfilM9bGravaComAuditoriaEMantemSemBloco(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.Recuperacao = recuperacao("media", "6", 2, 1)
	c.Exame = exame(2, "media_com_exame", "5", 3, 1)
	p := f.gravar(f.ano.ID, c)
	if *p.Recuperacao.Periodo != "media" || p.Recuperacao.Teto.String() != "6" || *p.Recuperacao.Pesos.Periodo != 2 ||
		*p.Exame.Oportunidades != 2 || p.Exame.NotaAprovacao.String() != "5" || *p.Exame.Pesos.Media != 3 {
		t.Fatalf("depois do PUT: %+v %+v", p.Recuperacao, p.Exame)
	}
	antes, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if antes["recuperacao.periodo"] != "nenhuma" || depois["recuperacao.periodo"] != "media" || depois["recuperacao.teto"] != "6" ||
		depois["exame.oportunidades"] != float64(2) || depois["exame.notaAprovacao"] != "5" {
		t.Errorf("auditoria:\n antes  %v\n depois %v", antes, depois)
	}
	// Sem os blocos no corpo (cliente do M9a), valem os gravados.
	c = p.Corpo
	c.Recuperacao, c.Exame = nil, nil
	c.Aprovacao.Nota = num("7")
	p = f.gravar(f.ano.ID, c)
	if *p.Recuperacao.Periodo != "media" || *p.Exame.Oportunidades != 2 {
		t.Errorf("os blocos gravados se perderam: %+v %+v", p.Recuperacao, p.Exame)
	}
	// Política: com o perfil travado, os blocos continuam livres.
	f.ok(f.avaliar(dominio.EstadoA))
	c = f.perfil(f.ano.ID).Corpo
	c.Recuperacao = recuperacao("substitutiva", "", 1, 1)
	p = f.gravar(f.ano.ID, c)
	if *p.Recuperacao.Periodo != "substitutiva" {
		t.Errorf("a recuperação é política e muda com o perfil travado: %+v", p.Recuperacao)
	}
}

// CT-M9-63 (perfil) e CT-M9-39b: o 0 explícito, os valores fora das regras e os mesmos erros nos ajustes por série.
func TestPerfilM9bValidacao(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})})
	f.ok(err)
	casos := []struct {
		nome, campo string
		muda        func(c *perfilavaliacao.Corpo)
	}{
		{"CT-M9-63 peso 0 explícito", "recuperacao.pesos.periodo", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("media", "", 0, 1) }},
		{"peso do exame 0 explícito", "exame.pesos.exame", func(c *perfilavaliacao.Corpo) { c.Exame = exame(1, "media_com_exame", "", 1, 0) }},
		{"CT-M9-39b (a) forma antiga", "recuperacao.periodo", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("media_com_teto", "", 1, 1) }},
		{"CT-M9-39b (b) teto com paralela", "recuperacao.teto", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("paralela", "6", 1, 1) }},
		{"CT-M9-39b (d) teto 11", "recuperacao.teto", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("media", "11", 1, 1) }},
		{"teto igual à escala mínima (T16)", "recuperacao.teto", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("media", "0", 1, 1) }},
		{"CT-M9-39b (e) teto 6,05", "recuperacao.teto", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("media", "6.05", 1, 1) }},
		{"CT-M9-39b (i) pesos 2 e 1 na substitutiva", "recuperacao.pesos.periodo", func(c *perfilavaliacao.Corpo) { c.Recuperacao = recuperacao("substitutiva", "", 2, 1) }},
		{"CT-M9-39b (k) quatro oportunidades", "exame.oportunidades", func(c *perfilavaliacao.Corpo) { c.Exame = exame(4, "nota_do_exame", "", 1, 1) }},
		{"CT-M9-39b (l) nota própria 11", "exame.notaAprovacao", func(c *perfilavaliacao.Corpo) { c.Exame = exame(1, "nota_do_exame", "11", 1, 1) }},
		{"CT-M9-39b (l) nota própria na limitada", "exame.notaAprovacao", func(c *perfilavaliacao.Corpo) { c.Exame = exame(1, "limitada_a_aprovacao", "5", 1, 1) }},
		{"CT-M9-39b (m) pesos do exame com nota_do_exame", "exame.pesos.media", func(c *perfilavaliacao.Corpo) { c.Exame = exame(1, "nota_do_exame", "", 6, 4) }},
		{"forma ausente", "recuperacao.periodo", func(c *perfilavaliacao.Corpo) { c.Recuperacao = &perfilavaliacao.RecuperacaoDTO{} }},
		{"CT-M9-39b (o) ajuste por série com teto 11", "ajustesSerie.0.recuperacao.teto", func(c *perfilavaliacao.Corpo) {
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: "Ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 5,
				Recuperacao: recuperacao("media", "11", 1, 1)}}
		}},
		{"ajuste por série com peso 0", "ajustesSerie.0.exame.pesos.media", func(c *perfilavaliacao.Corpo) {
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: "Ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 5,
				Exame: exame(1, "media_com_exame", "", 0, 1)}}
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			corpo := f.perfil(f.ano.ID).Corpo
			c.muda(&corpo)
			_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, corpo)
			e := quer(t, c.nome, err, dominio.TipoValidacao, "DADOS_INVALIDOS")
			if e != nil && e.Campos[c.campo] == "" {
				t.Errorf("o campo %q devia constar: %v", c.campo, e.Campos)
			}
		})
	}
	// CT-M9-39b (c) e (p): válidos. O ajuste por série substitui o bloco inteiro e vai e volta pelo GET.
	corpo := f.perfil(f.ano.ID).Corpo
	corpo.Recuperacao = recuperacao("substitutiva", "6", 1, 1)
	corpo.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: "Ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 5,
		Recuperacao: recuperacao("media", "", 2, 1)}}
	p := f.gravar(f.ano.ID, corpo)
	a := p.AjustesSerie[0]
	if *a.Recuperacao.Periodo != "media" || a.Recuperacao.Teto != nil || *a.Recuperacao.Pesos.Periodo != 2 || a.Exame != nil {
		t.Errorf("o ajuste por série volta como foi: %+v exame %+v", a.Recuperacao, a.Exame)
	}
	if v := f.perfil(f.ano.ID).Versao; v != 2 {
		t.Errorf("só a gravação válida sobe a versão: %d", v)
	}
}
