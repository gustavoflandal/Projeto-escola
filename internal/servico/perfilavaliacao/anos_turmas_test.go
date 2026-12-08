package perfilavaliacao_test

import (
	"strings"
	"testing"
	"time"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
)

func serieDe(nivel dominio.NivelEnsino, ano int) escolar.CampoSerie {
	return escolar.SerieDefinida(&dominio.Serie{Nivel: nivel, Ano: ano})
}

// TestQuantidadeDePeriodos (contrato do M8, 10.3): de 2 a 6 períodos; PERIODO_EM_USO ao remover
// período com uso; PERFIL_TRAVADO ao mudar a quantidade com o perfil travado.
func TestQuantidadeDePeriodos(t *testing.T) {
	f := novaFixtura(t)

	// Criação com 2, 3 e 6 períodos; 1 e 7 recusados.
	for i, n := range []int{2, 3, 6} {
		ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, anoComPeriodos(2030+i, n))
		if err != nil {
			t.Fatalf("%d períodos: %v", n, err)
		}
		if len(ano.Periodos) != n || ano.Periodos[n-1].Numero != n {
			t.Errorf("%d períodos: %+v", n, ano.Periodos)
		}
		if p := f.perfil(ano.ID); len(p.Periodos) != n || p.Periodos[n-1].Peso.String() != "1" {
			t.Errorf("%d períodos no perfil: %+v", n, p.Periodos)
		}
	}
	for _, n := range []int{1, 7} {
		_, err := f.esc.CriarAnoLetivo(ctx, f.admin, anoComPeriodos(2040, n))
		quer(t, "quantidade inválida", err, dominio.TipoRegraViolada, "PERIODOS_INVALIDOS")
	}
	// A mensagem deixou de dizer "4 bimestres".
	_, err := f.esc.CriarAnoLetivo(ctx, f.admin, anoComPeriodos(2040, 1))
	if e := quer(t, "mensagem", err, dominio.TipoRegraViolada, "PERIODOS_INVALIDOS"); e != nil && strings.Contains(e.Mensagem, "4 bimestres") {
		t.Errorf("a mensagem ainda diz 4 bimestres: %q", e.Mensagem)
	}

	// Reduzir de 4 para 3 com o último período sem uso: aceito, sobe a versão e audita.
	pers := f.ano.Periodos
	menos := []dominio.Periodo{pers[0], pers[1], pers[2]}
	// Com um dia letivo no 4º período, ele está em uso.
	if _, err := f.esc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{dominio.NovaData(2026, time.November, 2)}}); err != nil {
		t.Fatal(err)
	}
	_, err = f.esc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, menos)
	quer(t, "período em uso", err, dominio.TipoRegraViolada, "PERIODO_EM_USO")
	if n := f.contar(`SELECT count(*) FROM periodo WHERE ano_letivo_id = $1`, f.ano.ID); n != 4 {
		t.Errorf("a recusa não pode remover período: %d", n)
	}

	// Sem uso: outro ano, de 6 para 5 e depois para 3.
	g, err := f.esc.CriarAnoLetivo(ctx, f.admin, anoComPeriodos(2041, 6))
	if err != nil {
		t.Fatal(err)
	}
	v0 := f.perfil(g.ID).Versao
	res, err := f.esc.AtualizarPeriodos(ctx, f.admin, g.ID, g.Periodos[:5])
	if err != nil || len(res.Periodos) != 5 {
		t.Fatalf("6 para 5: %v %+v", err, res.Periodos)
	}
	res, err = f.esc.AtualizarPeriodos(ctx, f.admin, g.ID, g.Periodos[:3])
	if err != nil || len(res.Periodos) != 3 {
		t.Fatalf("5 para 3: %v", err)
	}
	if p := f.perfil(g.ID); p.Versao != v0+2 || len(p.Periodos) != 3 {
		t.Errorf("a mudança da quantidade sobe a versão: %d (era %d), períodos %d", p.Versao, v0, len(p.Periodos))
	}
	antes, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if antes["periodos.quantidade"] != float64(5) || depois["periodos.quantidade"] != float64(3) ||
		depois["versao"] != float64(v0+2) {
		t.Errorf("auditoria da quantidade:\n antes  %v\n depois %v", antes, depois)
	}
	// E crescer de novo: acrescenta com peso 1.
	cresce := append([]dominio.Periodo{}, g.Periodos[:3]...)
	cresce = append(cresce, g.Periodos[3], g.Periodos[4])
	res, err = f.esc.AtualizarPeriodos(ctx, f.admin, g.ID, cresce)
	if err != nil || len(res.Periodos) != 5 {
		t.Fatalf("3 para 5: %v", err)
	}
	if p := f.perfil(g.ID); len(p.Periodos) != 5 || p.Periodos[4].Peso.String() != "1" {
		t.Errorf("períodos acrescentados: %+v", p.Periodos)
	}

	// Perfil travado: a quantidade não muda (as datas continuam livres).
	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	_, err = f.esc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, menos)
	e := quer(t, "quantidade com o perfil travado", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	if e != nil && e.Campos["periodos.quantidade"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	mais := append(append([]dominio.Periodo{}, pers...), dominio.Periodo{Numero: 5,
		Inicio: dominio.NovaData(2026, time.December, 14), Fim: dominio.NovaData(2026, time.December, 20)})
	_, err = f.esc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, mais)
	quer(t, "acrescentar com o perfil travado", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	datas := append([]dominio.Periodo{}, pers...)
	datas[3].Fim = dominio.NovaData(2026, time.December, 15)
	if _, err := f.esc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, datas); err != nil {
		t.Errorf("as datas continuam editáveis com o perfil travado: %v", err)
	}
	if p := f.perfil(f.ano.ID); len(p.Periodos) != 4 {
		t.Errorf("períodos: %d", len(p.Periodos))
	}
}

// TestPesosNoPerfilComMediaPonderada: o peso de cada período vai e volta pelo perfil, antes da trava.
func TestPesosNoPerfilComMediaPonderada(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.MediaFinal = "ponderada"
	c.Periodos[0].Peso, c.Periodos[3].Peso = *num("1.5"), *num("2.25")
	p := f.gravar(f.ano.ID, c)
	if p.MediaFinal != "ponderada" || p.Periodos[0].Peso.String() != "1.5" || p.Periodos[3].Peso.String() != "2.25" ||
		p.Periodos[1].Peso.String() != "1" {
		t.Errorf("pesos: %+v", p.Periodos)
	}
	_, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if depois["mediaFinal"] != "ponderada" || depois["periodos.pesos"] == nil {
		t.Errorf("auditoria dos pesos: %v", depois)
	}
	// O GET de anos letivos devolve os períodos com o peso no domínio.
	anos, err := f.esc.AnosLetivos(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range anos {
		if a.ID == f.ano.ID && a.Periodos[3].Peso.String() != "2.25" {
			t.Errorf("peso no ano letivo: %v", a.Periodos[3].Peso)
		}
	}
}

// TestSerieObrigatoriaETravada (contrato do M8, 5.3 e 10.5).
func TestSerieObrigatoriaETravada(t *testing.T) {
	f := novaFixtura(t)

	// Série inválida: 400 por campo.
	_, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "X", Turno: dominio.TurnoTarde,
		RegenteID: &f.regente.UsuarioID, Serie: &dominio.Serie{Nivel: "superior", Ano: 10}})
	e := quer(t, "série inválida", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	if e != nil && (e.Campos["serie.nivel"] == "" || e.Campos["serie.ano"] == "") {
		t.Errorf("campos: %v", e.Campos)
	}

	// Turma com série (4º ano) e turma sem série (5ºA), enquanto o perfil não tem ajustes.
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 4)}); err != nil {
		t.Fatal(err)
	}
	t5, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "5ºA", Turno: dominio.TurnoTarde, RegenteID: &f.regente.UsuarioID})
	if err != nil {
		t.Fatalf("sem ajustes, a turma sem série é livre: %v", err)
	}
	if t5.Serie != nil {
		t.Errorf("série da turma nova: %+v", t5.Serie)
	}
	tl, err := f.esc.Turma(ctx, f.admin, f.turma)
	if err != nil || tl.Serie == nil || tl.Serie.Ano != 4 || tl.Serie.Nivel != dominio.NivelFundamental {
		t.Errorf("turma lida: %+v %v", tl.Serie, err)
	}

	// Gravar ajuste com turma ativa sem série: TURMAS_SEM_SERIE, com a quantidade.
	c := f.perfil(f.ano.ID).Corpo
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
		Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)}}}
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	e = quer(t, "turmas sem série", err, dominio.TipoRegraViolada, "TURMAS_SEM_SERIE")
	if e != nil && !strings.Contains(e.Mensagem, "1") {
		t.Errorf("a mensagem traz a quantidade de turmas: %q", e.Mensagem)
	}
	if n := f.contar(`SELECT count(*) FROM perfil_avaliacao_serie`); n != 0 {
		t.Errorf("a recusa não grava nada: %d ajustes", n)
	}

	// Com a série definida em todas, o ajuste entra.
	if _, err := f.esc.AlterarTurma(ctx, f.admin, t5.ID, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 5)}); err != nil {
		t.Fatal(err)
	}
	f.gravar(f.ano.ID, c)

	// Com ajustes, criar ou alterar turma ativa sem série é recusado.
	_, err = f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "6ºA", Turno: dominio.TurnoTarde, RegenteID: &f.regente.UsuarioID})
	quer(t, "criar sem série", err, dominio.TipoRegraViolada, "SERIE_OBRIGATORIA")
	_, err = f.esc.AlterarTurma(ctx, f.admin, t5.ID, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(nil)})
	quer(t, "limpar a série", err, dominio.TipoRegraViolada, "SERIE_OBRIGATORIA")
	if _, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "6ºA", Turno: dominio.TurnoTarde,
		RegenteID: &f.regente.UsuarioID, Serie: &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 6}}); err != nil {
		t.Errorf("criar com série: %v", err)
	}

	// Só a administração define a série.
	_, err = f.esc.AlterarTurma(ctx, f.regente, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 2)})
	esperar403(t, "regente define série", err)

	// Antes da trava, a série troca livremente (4 para 2: entra no ajuste 1 a 3).
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 2)}); err != nil {
		t.Fatalf("série livre antes da trava: %v", err)
	}

	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	// Depois da trava: dentro da mesma faixa, aceito; muda o ajuste aplicável, recusado.
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 3)}); err != nil {
		t.Errorf("troca dentro da mesma faixa deveria ser aceita: %v", err)
	}
	_, err = f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 5)})
	quer(t, "sair da faixa", err, dominio.TipoRegraViolada, "SERIE_TRAVADA")
	_, err = f.esc.AlterarTurma(ctx, f.admin, t5.ID, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 2)})
	quer(t, "entrar na faixa", err, dominio.TipoRegraViolada, "SERIE_TRAVADA")
	// Sem ajuste aplicável antes e depois: livre (5º para 6º ano, e para o ensino médio sem ajuste).
	if _, err := f.esc.AlterarTurma(ctx, f.admin, t5.ID, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 6)}); err != nil {
		t.Errorf("sem ajuste aplicável, a troca é livre: %v", err)
	}
	if _, err := f.esc.AlterarTurma(ctx, f.admin, t5.ID, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelMedio, 1)}); err != nil {
		t.Errorf("trocar de nível sem ajuste aplicável: %v", err)
	}
	// A turma continua com a série anterior depois da recusa.
	if tl, _ := f.esc.Turma(ctx, f.admin, f.turma); tl.Serie == nil || tl.Serie.Ano != 3 {
		t.Errorf("série depois da recusa: %+v", tl.Serie)
	}
	// Renomear a turma não mexe na série (campo ausente = não muda).
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Nome: ptr("4ºB renomeada")}); err != nil {
		t.Errorf("renomear: %v", err)
	}
	if tl, _ := f.esc.Turma(ctx, f.admin, f.turma); tl.Serie == nil || tl.Serie.Ano != 3 {
		t.Errorf("série depois de renomear: %+v", tl.Serie)
	}
}

// TestSerieDaTurmaEAuditada: a troca de série guarda o valor anterior e o novo.
func TestSerieDaTurmaEAuditada(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelFundamental, 2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: serieDe(dominio.NivelMedio, 1)}); err != nil {
		t.Fatal(err)
	}
	antes, depois := f.ultimaAuditoria("turma", dominio.AcaoAlteracao)
	a, _ := antes["serie"].(map[string]any)
	d, _ := depois["serie"].(map[string]any)
	if a["nivel"] != "fundamental" || a["ano"] != float64(2) || d["nivel"] != "medio" || d["ano"] != float64(1) {
		t.Errorf("auditoria da série:\n antes  %v\n depois %v", antes, depois)
	}
	// Limpar a série (sem ajustes no perfil) é aceito.
	tl, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(nil)})
	if err != nil || tl.Serie != nil {
		t.Errorf("limpar a série: %v %+v", err, tl.Serie)
	}
}
