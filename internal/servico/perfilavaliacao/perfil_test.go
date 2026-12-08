package perfilavaliacao_test

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
)

// TestAnoLetivoCriaPerfil: todo ano criado pelo serviço tem exatamente um perfil, criado na mesma
// transação, com os valores do modelo Brasil (contrato do M8, 10.3 e 13.3).
func TestAnoLetivoCriaPerfil(t *testing.T) {
	f := novaFixtura(t)

	if n := f.contar(`SELECT count(*) FROM perfil_avaliacao WHERE ano_letivo_id = $1 AND versao = 1
		AND modelo_origem = 'brasil' AND travado_em IS NULL`, f.ano.ID); n != 1 {
		t.Fatalf("perfis do ano: %d, esperado exatamente 1", n)
	}
	if n := f.contar(`SELECT count(*) FROM ano_letivo a WHERE NOT EXISTS (SELECT 1 FROM perfil_avaliacao p WHERE p.ano_letivo_id = a.id)`); n != 0 {
		t.Errorf("anos sem perfil: %d", n)
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoCadastro); n != 1 {
		t.Errorf("auditoria de cadastro do perfil: %d, esperado 1", n)
	}
	_, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoCadastro)
	if depois["modeloOrigem"] != "brasil" || depois["versao"] != float64(1) || depois["aprovacao.nota"] != "6" {
		t.Errorf("valor novo da auditoria do cadastro: %v", depois)
	}

	p := f.perfil(f.ano.ID)
	if p.Versao != 1 || p.ModeloOrigem != "brasil" || p.TravadoEm != nil || len(p.CamposTravados) != 0 {
		t.Errorf("controle do perfil: %+v", p)
	}
	if p.Escala.Minima.String() != "0" || p.Escala.Maxima.String() != "10" || *p.Escala.CasasDecimais != 1 ||
		p.Conversao.Forma != "proporcional" || len(p.Conversao.Faixas) != 0 || p.CriterioDenominador != "cadastrados" ||
		p.CriterioMediaAnual != "nota_exata" || p.MediaFinal != "simples" || p.Aprovacao.Nota.String() != "6" ||
		*p.Aprovacao.Base != "exibida" || !*p.Aprovacao.PermiteReprovacao || p.Frequencia.Minima.String() != "75" ||
		!*p.Frequencia.FaltaJustificadaConta || *p.Expressao.Forma != "numero" || p.Expressao.Conceitos == nil ||
		len(p.Expressao.Conceitos) != 0 || *p.AjusteNotaFinal.Modo != "desligado" || p.AjusteNotaFinal.Limite != nil ||
		len(p.AjustesSerie) != 0 || len(p.Periodos) != 4 {
		t.Errorf("o perfil criado não é o modelo Brasil: %+v", p)
	}
	for i, per := range p.Periodos {
		if per.Numero != i+1 || per.Peso.String() != "1" {
			t.Errorf("período %d: %+v", i, per)
		}
	}

	// Modelo explícito.
	a := anoComPeriodos(2027, 3)
	a.Modelo = "brasil"
	if _, err := f.esc.CriarAnoLetivo(ctx, f.admin, a); err != nil {
		t.Errorf("modelo brasil explícito: %v", err)
	}

	// Modelo desconhecido: 422 e nada é criado (nem o ano).
	a = anoComPeriodos(2028, 4)
	a.Modelo = "chile"
	_, err := f.esc.CriarAnoLetivo(ctx, f.admin, a)
	quer(t, "modelo desconhecido", err, dominio.TipoRegraViolada, "MODELO_INVALIDO")
	if n := f.contar(`SELECT count(*) FROM ano_letivo WHERE ano = 2028`); n != 0 {
		t.Errorf("o ano 2028 não deveria existir: %d", n)
	}
	// O modelo reservado para o M11 também é recusado na API do M8.
	a.Modelo = "paraguai"
	_, err = f.esc.CriarAnoLetivo(ctx, f.admin, a)
	quer(t, "modelo do M11", err, dominio.TipoRegraViolada, "MODELO_INVALIDO")

	// Só a administração cria o ano (e o perfil).
	_, err = f.esc.CriarAnoLetivo(ctx, f.coord, anoComPeriodos(2029, 4))
	esperar403(t, "coordenação cria ano", err)
}

func esperar403(t *testing.T, nome string, err error) {
	t.Helper()
	quer(t, nome, err, dominio.TipoProibido, "SEM_PERMISSAO")
}

func esperar404(t *testing.T, nome string, err error) {
	t.Helper()
	quer(t, nome, err, dominio.TipoNaoEncontrado, "ANO_LETIVO_NAO_ENCONTRADO")
}

// TestPrimeiraAvaliacaoTrava: o primeiro A ou NA trava o perfil, com auditoria; NAV não trava e
// voltar a NAV não destrava; o primeiro fechamento também trava (contrato do M8, 6.1).
func TestPrimeiraAvaliacaoTrava(t *testing.T) {
	f := novaFixtura(t)
	travado := func() bool { return f.perfil(f.ano.ID).TravadoEm != nil }

	if err := f.avaliar(dominio.EstadoNAV); err != nil {
		t.Fatal(err)
	}
	if travado() {
		t.Fatal("NAV não trava o perfil")
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != 0 {
		t.Fatalf("auditorias de trava antes da hora: %d", n)
	}

	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	if !travado() {
		t.Fatal("o primeiro A deveria travar o perfil")
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != 1 {
		t.Fatalf("a trava deveria ser auditada uma vez: %d", n)
	}
	antes, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if v, ok := antes["travadoEm"]; !ok || v != nil {
		t.Errorf("valor anterior da trava: %v", antes)
	}
	if depois["travadoEm"] == nil || depois["motivo"] != "primeira_avaliacao" {
		t.Errorf("valor novo da trava: %v", depois)
	}
	if v := f.perfil(f.ano.ID).Versao; v != 1 {
		t.Errorf("a trava não sobe a versão: %d", v)
	}

	// Outro A e a mudança para NA não repetem a trava.
	if err := f.avaliar(dominio.EstadoNA); err != nil {
		t.Fatal(err)
	}
	// Voltar a NAV não destrava.
	if err := f.avaliar(dominio.EstadoNAV); err != nil {
		t.Fatal(err)
	}
	if !travado() {
		t.Error("voltar a NAV não destrava")
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != 1 {
		t.Errorf("a trava é auditada uma vez só: %d", n)
	}

	// NA também trava (outro ano, onde nada foi lançado ainda).
	g := novaFixtura(t)
	if err := g.avaliar(dominio.EstadoNA); err != nil {
		t.Fatal(err)
	}
	if g.perfil(g.ano.ID).TravadoEm == nil {
		t.Error("o primeiro NA deveria travar o perfil")
	}

	// O primeiro fechamento também trava (e é auditado com o motivo).
	h := novaFixtura(t)
	if _, err := h.ava.FecharPeriodo(ctx, h.admin, h.turma, h.mat, h.ano.Periodos[1].ID); err != nil {
		t.Fatalf("fechar período sem objetivos: %v", err)
	}
	if h.perfil(h.ano.ID).TravadoEm == nil {
		t.Fatal("o primeiro fechamento deveria travar o perfil")
	}
	_, depois = h.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if depois["motivo"] != "primeiro_fechamento" {
		t.Errorf("motivo da trava no fechamento: %v", depois)
	}

	// Um lote que falha desfaz também a trava (tudo ou nada).
	k := novaFixtura(t)
	_, err := k.ava.GravarAvaliacoes(ctx, k.regente, dominio.GravarAvaliacoesReq{
		TurmaID: k.turma, DisciplinaID: k.mat, PeriodoID: k.ano.Periodos[0].ID,
		Alteracoes: []dominio.AlteracaoAvaliacao{
			{ObjetivoTurmaID: k.objetivo.ID, AlunoID: k.aluno.ID, Estado: dominio.EstadoA},
			{ObjetivoTurmaID: uuid.New(), AlunoID: k.aluno.ID, Estado: dominio.EstadoA}}})
	if err == nil {
		t.Fatal("o lote com objetivo desconhecido deveria falhar")
	}
	if k.perfil(k.ano.ID).TravadoEm != nil {
		t.Error("o lote que falhou não pode deixar o perfil travado")
	}
}

// TestPerfilTravadoRecusaEstrutural: estrutural com o perfil travado → 422 PERFIL_TRAVADO com os
// campos; política → 200, com a auditoria antes e depois e a versão subindo; versão velha → 409.
func TestPerfilTravadoRecusaEstrutural(t *testing.T) {
	f := novaFixtura(t)

	// Antes da trava, a estrutura muda livremente.
	c := f.perfil(f.ano.ID).Corpo
	c.Escala.Maxima = num("100")
	c.Aprovacao.Nota = num("60")
	c.Frequencia.FaltaJustificadaConta = ptr(false)
	p := f.gravar(f.ano.ID, c)
	if p.Versao != 2 || p.Escala.Maxima.String() != "100" {
		t.Fatalf("PUT antes da trava: versão %d, máxima %s", p.Versao, p.Escala.Maxima)
	}
	// Volta ao Brasil para o resto do teste.
	c = p.Corpo
	c.Escala.Maxima = num("10")
	c.Aprovacao.Nota = num("6")
	c.Frequencia.FaltaJustificadaConta = ptr(true)
	p = f.gravar(f.ano.ID, c)

	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	p = f.perfil(f.ano.ID)
	if p.TravadoEm == nil || len(p.CamposTravados) == 0 {
		t.Fatalf("depois da trava: %+v", p.CamposTravados)
	}

	// Estrutural: cada item recusado aparece em campos.
	c = p.Corpo
	c.Escala.Maxima = num("100")
	c.MediaFinal = "ponderada"
	c.Periodos[1].Peso = *num("2")
	c.Frequencia.FaltaJustificadaConta = ptr(false)
	c.Conversao.Forma = "tabela"
	c.Conversao.Faixas = []perfilavaliacao.FaixaDTO{{PercentualDe: *num("0"), Nota: *num("1")}, {PercentualDe: *num("60"), Nota: *num("6")}}
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	e := quer(t, "estrutural travado", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	if e != nil {
		for _, campo := range []string{"escala.maxima", "mediaFinal", "periodos.1.peso", "frequencia.faltaJustificadaConta",
			"conversao.forma", "conversao.faixas"} {
			if e.Campos[campo] == "" {
				t.Errorf("campo %q deveria constar da recusa: %v", campo, e.Campos)
			}
		}
		if !strings.Contains(e.Campos["escala.maxima"], "primeira avaliação") {
			t.Errorf("mensagem do campo: %q", e.Campos["escala.maxima"])
		}
	}
	if v := f.perfil(f.ano.ID).Versao; v != p.Versao {
		t.Errorf("a recusa não pode subir a versão: %d", v)
	}
	alteracoesAntes := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao)

	// Política: nota de aprovação, base, reprovação, frequência mínima, critérios e modo do ajuste.
	p = f.perfil(f.ano.ID) // relê: o corpo anterior compartilhava a fatia de períodos
	c = p.Corpo
	c.Aprovacao.Nota = num("7")
	c.Aprovacao.Base = ptr("exata")
	c.Frequencia.Minima = num("80")
	c.CriterioDenominador = "avaliados"
	c.AjusteNotaFinal = perfilavaliacao.AjusteNotaFinal{Modo: ptr("limitado"), Limite: num("1")}
	nova := f.gravar(f.ano.ID, c)
	if nova.Versao != p.Versao+1 || nova.Aprovacao.Nota.String() != "7" || *nova.Aprovacao.Base != "exata" ||
		nova.CriterioDenominador != "avaliados" || *nova.AjusteNotaFinal.Modo != "limitado" {
		t.Fatalf("política depois da trava: %+v", nova)
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != alteracoesAntes+1 {
		t.Fatalf("auditoria do PUT de política: %d (antes %d)", n, alteracoesAntes)
	}
	antes, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if antes["aprovacao.nota"] != "6" || depois["aprovacao.nota"] != "7" || antes["aprovacao.base"] != "exibida" ||
		depois["aprovacao.base"] != "exata" || antes["versao"] != float64(p.Versao) || depois["versao"] != float64(p.Versao+1) ||
		antes["ajusteNotaFinal.modo"] != "desligado" || depois["ajusteNotaFinal.modo"] != "limitado" {
		t.Errorf("auditoria antes/depois:\n antes  %v\n depois %v", antes, depois)
	}
	if _, ok := depois["escala.maxima"]; ok {
		t.Errorf("a auditoria guarda só o que mudou: %v", depois)
	}

	// Versão desatualizada: outra pessoa alterou antes.
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	quer(t, "versão velha", err, dominio.TipoConflito, "PERFIL_DESATUALIZADO")
}

// TestRotuloDeConceitoEPolitica: com o perfil travado, o texto do rótulo é política (editável) e
// os limites (notaDe) são estruturais.
func TestRotuloDeConceitoEPolitica(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.Expressao = perfilavaliacao.Expressao{Forma: ptr("conceito"), Conceitos: []perfilavaliacao.ConceitoDTO{
		{NotaDe: *num("0"), Rotulo: "Em processo"}, {NotaDe: *num("6"), Rotulo: "Alcançou"}}}
	p := f.gravar(f.ano.ID, c)
	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	p = f.perfil(f.ano.ID)

	c = p.Corpo
	c.Expressao.Conceitos[1].Rotulo = "Alcançado"
	if got := f.gravar(f.ano.ID, c); got.Expressao.Conceitos[1].Rotulo != "Alcançado" {
		t.Errorf("o rótulo é política: %+v", got.Expressao.Conceitos)
	}

	c = f.perfil(f.ano.ID).Corpo
	c.Expressao.Conceitos[1].NotaDe = *num("5")
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	e := quer(t, "limite do conceito", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	if e != nil && e.Campos["expressao.conceitos"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
}

// TestPerfilPermissoes (contrato do M8, seção 8): professor 403 no GET; coordenação lê e não grava;
// só a administração grava; ano inexistente 404.
func TestPerfilPermissoes(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.perf.Obter(ctx, f.regente, f.ano.ID)
	esperar403(t, "professor no GET", err)
	p, err := f.perf.Obter(ctx, f.coord, f.ano.ID)
	if err != nil {
		t.Fatalf("coordenação no GET: %v", err)
	}
	_, err = f.perf.Atualizar(ctx, f.coord, f.ano.ID, p.Corpo)
	esperar403(t, "coordenação no PUT", err)
	_, err = f.perf.Atualizar(ctx, f.regente, f.ano.ID, p.Corpo)
	esperar403(t, "professor no PUT", err)
	if _, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, p.Corpo); err != nil {
		t.Errorf("administração no PUT: %v", err)
	}

	_, err = f.perf.Obter(ctx, f.admin, uuid.New())
	esperar404(t, "GET de ano inexistente", err)
	_, err = f.perf.Atualizar(ctx, f.admin, uuid.New(), p.Corpo)
	esperar404(t, "PUT de ano inexistente", err)
	// O professor recebe 403 antes de saber se o ano existe.
	_, err = f.perf.Obter(ctx, f.regente, uuid.New())
	esperar403(t, "professor, ano inexistente", err)
}

// TestPerfilValidacao: cada regra de validação vira 400 DADOS_INVALIDOS no campo certo (10.2).
func TestPerfilValidacao(t *testing.T) {
	f := novaFixtura(t)
	ajusteBase := func() perfilavaliacao.AjusteSerieDTO {
		return perfilavaliacao.AjusteSerieDTO{Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
			Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)}}
	}
	casos := []struct {
		nome   string
		campo  string
		muda   func(c *perfilavaliacao.Corpo)
		codigo string // vazio: 400 DADOS_INVALIDOS
	}{
		{"escala invertida", "escala.maxima", func(c *perfilavaliacao.Corpo) { c.Escala.Minima, c.Escala.Maxima = num("10"), num("5") }, ""},
		{"mínima ausente", "escala.minima", func(c *perfilavaliacao.Corpo) { c.Escala.Minima = nil }, ""},
		{"casas 3", "escala.casasDecimais", func(c *perfilavaliacao.Corpo) { c.Escala.CasasDecimais = ptr(3) }, ""},
		{"tabela sem faixas", "conversao.faixas", func(c *perfilavaliacao.Corpo) { c.Conversao.Forma = "tabela" }, ""},
		{"proporcional com faixas", "conversao.faixas", func(c *perfilavaliacao.Corpo) {
			c.Conversao.Faixas = []perfilavaliacao.FaixaDTO{{PercentualDe: *num("0"), Nota: *num("1")}}
		}, ""},
		{"primeira faixa sem 0%", "conversao.faixas.0.percentualDe", func(c *perfilavaliacao.Corpo) {
			c.Conversao.Forma = "tabela"
			c.Conversao.Faixas = []perfilavaliacao.FaixaDTO{{PercentualDe: *num("10"), Nota: *num("1")}, {PercentualDe: *num("60"), Nota: *num("6")}}
		}, ""},
		{"aprovação fora da escala", "aprovacao.nota", func(c *perfilavaliacao.Corpo) { c.Aprovacao.Nota = num("11") }, ""},
		{"aprovação ausente", "aprovacao.nota", func(c *perfilavaliacao.Corpo) { c.Aprovacao.Nota = nil }, ""},
		{"base desconhecida", "aprovacao.base", func(c *perfilavaliacao.Corpo) { c.Aprovacao.Base = ptr("arredondada") }, ""},
		{"frequência acima de 100", "frequencia.minima", func(c *perfilavaliacao.Corpo) { c.Frequencia.Minima = num("101") }, ""},
		{"conceito sem lista", "expressao.conceitos", func(c *perfilavaliacao.Corpo) { c.Expressao.Forma = ptr("conceito") }, ""},
		{"limitado sem limite", "ajusteNotaFinal.limite", func(c *perfilavaliacao.Corpo) { c.AjusteNotaFinal.Modo = ptr("limitado") }, ""},
		{"livre com limite", "ajusteNotaFinal.limite", func(c *perfilavaliacao.Corpo) {
			c.AjusteNotaFinal = perfilavaliacao.AjusteNotaFinal{Modo: ptr("livre"), Limite: num("1")}
		}, ""},
		{"média final desconhecida", "mediaFinal", func(c *perfilavaliacao.Corpo) { c.MediaFinal = "ultimo_periodo" }, ""},
		{"critério desconhecido", "criterioDenominador", func(c *perfilavaliacao.Corpo) { c.CriterioDenominador = "todos" }, ""},
		{"peso zero", "periodos.0.peso", func(c *perfilavaliacao.Corpo) { c.Periodos[0].Peso = *num("0") }, ""},
		{"peso acima de 10", "periodos.1.peso", func(c *perfilavaliacao.Corpo) { c.Periodos[1].Peso = *num("10.5") }, ""},
		{"peso com 3 casas", "periodos.2.peso", func(c *perfilavaliacao.Corpo) { c.Periodos[2].Peso = *num("1.234") }, ""},
		{"períodos diferentes dos do ano", "periodos", func(c *perfilavaliacao.Corpo) { c.Periodos = c.Periodos[:3] }, "PERIODOS_INVALIDOS"},
		{"número de período repetido", "periodos", func(c *perfilavaliacao.Corpo) { c.Periodos[3].Numero = 1 }, "PERIODOS_INVALIDOS"},
		{"ajuste sem nenhum item", "ajustesSerie.0", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.Aprovacao = perfilavaliacao.Aprovacao{}
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"ajuste sem nome", "ajustesSerie.0.nome", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.Nome = "  "
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"nome de ajuste repetido", "ajustesSerie.1.nome", func(c *perfilavaliacao.Corpo) {
			b := ajusteBase()
			b.Nome, b.AnoDe, b.AnoAte = "1º CICLO", 4, 6
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{ajusteBase(), b}
		}, ""},
		{"anoDe maior que anoAte", "ajustesSerie.0.anoAte", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.AnoDe, a.AnoAte = 5, 3
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"ano da série 10", "ajustesSerie.0.anoAte", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.AnoAte = 10
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"nível desconhecido", "ajustesSerie.0.nivel", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.Nivel = "superior"
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"nota de aprovação da série fora da escala", "ajustesSerie.0.aprovacao.nota", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.Aprovacao.Nota = num("11")
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"limite sem modo na série", "ajustesSerie.0.ajusteNotaFinal.limite", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.AjusteNotaFinal.Limite = num("1")
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"conceito da série sem lista", "ajustesSerie.0.expressao.conceitos", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.Expressao.Forma = ptr("conceito")
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"id de ajuste desconhecido", "ajustesSerie.0.id", func(c *perfilavaliacao.Corpo) {
			a := ajusteBase()
			a.ID = ptr(uuid.New())
			c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{a}
		}, ""},
		{"mais de 10 ajustes", "ajustesSerie", func(c *perfilavaliacao.Corpo) {
			for i := 0; i < 11; i++ {
				a := ajusteBase()
				a.Nome = "Ajuste " + string(rune('A'+i))
				c.AjustesSerie = append(c.AjustesSerie, a)
			}
		}, ""},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			c := f.perfil(f.ano.ID).Corpo
			k.muda(&c)
			_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
			var e *dominio.Erro
			if k.codigo == "" {
				e = quer(t, k.nome, err, dominio.TipoValidacao, "DADOS_INVALIDOS")
			} else {
				e = quer(t, k.nome, err, dominio.TipoRegraViolada, k.codigo)
			}
			if e != nil && strings.TrimSpace(e.Campos[k.campo]) == "" {
				t.Errorf("campo %q ausente ou sem mensagem: %v", k.campo, e.Campos)
			}
		})
	}
	// Nada do que foi recusado mudou a versão.
	if v := f.perfil(f.ano.ID).Versao; v != 1 {
		t.Errorf("versão depois das recusas: %d", v)
	}
}

// TestAjustesPorSerie: criar, alterar e remover ajustes na mesma transação e versão; sobreposição
// recusada; "herda" (conceitos nulos) e "lista vazia" se preservam.
func TestAjustesPorSerie(t *testing.T) {
	f := novaFixtura(t)
	// A turma precisa de série antes de existir ajuste (5.3).
	_, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})})
	if err != nil {
		t.Fatal(err)
	}

	c := f.perfil(f.ano.ID).Corpo
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{
		{Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
			Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)},
			Expressao: perfilavaliacao.Expressao{Forma: ptr("conceito"), Conceitos: []perfilavaliacao.ConceitoDTO{
				{NotaDe: *num("0"), Rotulo: "No alcanzó"}, {NotaDe: *num("6"), Rotulo: "Alcanzado"}}}},
		{Nome: "Médio", Nivel: "medio", AnoDe: 1, AnoAte: 3, Aprovacao: perfilavaliacao.Aprovacao{Nota: num("5")},
			Expressao: perfilavaliacao.Expressao{Conceitos: []perfilavaliacao.ConceitoDTO{}}}, // lista vazia: substitui
		{Nome: "Final", Nivel: "fundamental", AnoDe: 7, AnoAte: 9, Aprovacao: perfilavaliacao.Aprovacao{Nota: num("7")}}, // conceitos nulos: herda
	}
	p := f.gravar(f.ano.ID, c)
	if p.Versao != 2 || len(p.AjustesSerie) != 3 {
		t.Fatalf("depois de criar 3 ajustes: versão %d, %d ajustes", p.Versao, len(p.AjustesSerie))
	}
	por := map[string]perfilavaliacao.AjusteSerieDTO{}
	for _, a := range p.AjustesSerie {
		if a.ID == nil || *a.ID == uuid.Nil {
			t.Errorf("ajuste %q sem id", a.Nome)
		}
		por[a.Nome] = a
	}
	if a := por["Médio"]; a.Expressao.Conceitos == nil || len(a.Expressao.Conceitos) != 0 {
		t.Errorf("lista vazia de conceitos deveria voltar vazia e não nula: %#v", a.Expressao.Conceitos)
	}
	if a := por["Final"]; a.Expressao.Conceitos != nil {
		t.Errorf("conceitos nulos (herda) deveriam voltar nulos: %#v", a.Expressao.Conceitos)
	}
	if a := por["1º ciclo"]; len(a.Expressao.Conceitos) != 2 || *a.Expressao.Forma != "conceito" || *a.Aprovacao.PermiteReprovacao {
		t.Errorf("1º ciclo: %+v", a)
	}
	if n := f.auditorias("perfil_avaliacao_serie", dominio.AcaoCadastro); n != 3 {
		t.Errorf("auditoria dos ajustes criados: %d", n)
	}

	// Sem mudança nenhuma: nada sobe, nada se audita.
	igual := f.gravar(f.ano.ID, p.Corpo)
	if igual.Versao != p.Versao {
		t.Errorf("PUT idêntico não sobe a versão: %d", igual.Versao)
	}
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != 1 {
		t.Errorf("PUT idêntico não se audita: %d alterações", n)
	}

	// Alterar um, remover outro, na mesma versão.
	c = p.Corpo
	var restantes []perfilavaliacao.AjusteSerieDTO
	for _, a := range c.AjustesSerie {
		switch a.Nome {
		case "Médio":
			continue // removido: o id some da lista
		case "Final":
			a.Aprovacao.Nota = num("6.5")
		}
		restantes = append(restantes, a)
	}
	c.AjustesSerie = restantes
	p2 := f.gravar(f.ano.ID, c)
	if p2.Versao != p.Versao+1 || len(p2.AjustesSerie) != 2 {
		t.Fatalf("alterar e remover: versão %d, %d ajustes", p2.Versao, len(p2.AjustesSerie))
	}
	if f.auditorias("perfil_avaliacao_serie", dominio.AcaoAlteracao) != 1 || f.auditorias("perfil_avaliacao_serie", dominio.AcaoExclusao) != 1 {
		t.Errorf("auditoria de alterar/remover ajuste: alteração %d, exclusão %d",
			f.auditorias("perfil_avaliacao_serie", dominio.AcaoAlteracao), f.auditorias("perfil_avaliacao_serie", dominio.AcaoExclusao))
	}
	antes, _ := f.ultimaAuditoria("perfil_avaliacao_serie", dominio.AcaoExclusao)
	if antes["nome"] != "Médio" {
		t.Errorf("a exclusão guarda o ajuste inteiro: %v", antes)
	}
	// Persistido como "herda": conceitos continuam nulos depois de alterar a nota.
	for _, a := range p2.AjustesSerie {
		if a.Nome == "Final" && (a.Expressao.Conceitos != nil || a.Aprovacao.Nota.String() != "6.5") {
			t.Errorf("Final depois de alterar: %+v", a)
		}
	}

	// Sobreposição no mesmo nível: 422. Em níveis diferentes, não.
	c = p2.Corpo
	c.AjustesSerie = append(c.AjustesSerie, perfilavaliacao.AjusteSerieDTO{Nome: "Sobreposto", Nivel: "fundamental", AnoDe: 3, AnoAte: 5,
		Aprovacao: perfilavaliacao.Aprovacao{Nota: num("5")}})
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	quer(t, "faixas sobrepostas", err, dominio.TipoRegraViolada, "FAIXAS_DE_SERIE_SOBREPOSTAS")
	c.AjustesSerie[len(c.AjustesSerie)-1] = perfilavaliacao.AjusteSerieDTO{Nome: "Outro nível", Nivel: "medio", AnoDe: 3, AnoAte: 5,
		Aprovacao: perfilavaliacao.Aprovacao{Nota: num("5")}}
	f.gravar(f.ano.ID, c)

	// Perfil e ajustes são lidos juntos pelo repositório (leitura da turma, 5.2).
	pt, err := f.banco.Repos().PerfilDaTurma(ctx, f.turma)
	if err != nil {
		t.Fatal(err)
	}
	if pt.Serie == nil || pt.Serie.Ano != 4 || pt.Serie.Nivel != dominio.NivelFundamental || len(pt.Perfil.AjustesSerie) != 3 ||
		pt.Perfil.AnoLetivoID != f.ano.ID || pt.Perfil.Versao != 4 {
		t.Errorf("PerfilDaTurma: %+v", pt)
	}
	for _, a := range pt.Perfil.AjustesSerie {
		if a.Nome == "Final" && a.Conceitos != nil {
			t.Errorf("no domínio, herda é a fatia nula: %#v", a.Conceitos)
		}
	}
}

// TestAjusteDeSerieEstruturalComPerfilTravado: criar ou mudar um ajuste só é estrutural se mudar
// os conceitos efetivos de alguma série; um ajuste só de política passa (6.2).
func TestAjusteDeSerieEstruturalComPerfilTravado(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})})
	if err != nil {
		t.Fatal(err)
	}
	c := f.perfil(f.ano.ID).Corpo
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: "Ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
		Expressao: perfilavaliacao.Expressao{Forma: ptr("conceito"), Conceitos: []perfilavaliacao.ConceitoDTO{
			{NotaDe: *num("0"), Rotulo: "Baixo"}, {NotaDe: *num("6"), Rotulo: "Alto"}}}}}
	f.gravar(f.ano.ID, c)
	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}

	// Política do ajuste: nota de aprovação própria.
	c = f.perfil(f.ano.ID).Corpo
	c.AjustesSerie[0].Aprovacao.Nota = num("7")
	f.gravar(f.ano.ID, c)

	// Estrutural no ajuste: mudar o limite do conceito.
	c = f.perfil(f.ano.ID).Corpo
	c.AjustesSerie[0].Expressao.Conceitos[1].NotaDe = *num("5")
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	e := quer(t, "conceito do ajuste", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	if e != nil && e.Campos["ajustesSerie"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}

	// Remover o ajuste devolve às séries a expressão do ano (número): também estrutural.
	c = f.perfil(f.ano.ID).Corpo
	c.AjustesSerie = nil
	_, err = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	quer(t, "remover ajuste com conceito", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
}

// TestPerfilDesatualizadoEmConcorrencia: dois PUT com a mesma versão ao mesmo tempo; um vence e o
// outro recebe 409 (o PUT lê o perfil com FOR UPDATE, 15.2).
func TestPerfilDesatualizadoEmConcorrencia(t *testing.T) {
	f := novaFixtura(t)
	base := f.perfil(f.ano.ID).Corpo
	var wg sync.WaitGroup
	erros := make([]error, 4)
	for i := range erros {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := base
			c.Aprovacao = perfilavaliacao.Aprovacao{Nota: num("5"), Base: ptr("exibida"), PermiteReprovacao: ptr(true)}
			c.Aprovacao.Nota = num(string(rune('5' + i)))
			_, erros[i] = f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
		}()
	}
	wg.Wait()
	vitorias := 0
	for _, err := range erros {
		if err == nil {
			vitorias++
			continue
		}
		quer(t, "perdedor", err, dominio.TipoConflito, "PERFIL_DESATUALIZADO")
	}
	if vitorias != 1 {
		t.Errorf("exatamente um PUT deveria vencer: %d", vitorias)
	}
	if v := f.perfil(f.ano.ID).Versao; v != 2 {
		t.Errorf("versão final: %d", v)
	}
}

// TestAlcanceDoPerfil: disciplinas com período aberto, alunos ativos e turmas sem série (6.3).
func TestAlcanceDoPerfil(t *testing.T) {
	f := novaFixtura(t)
	a := f.perfil(f.ano.ID).Alcance
	if a.DisciplinasComPeriodoAberto != 1 || a.AlunosAtivos != 1 || a.TurmasSemSerie != 1 {
		t.Errorf("alcance inicial: %+v", a)
	}
	nome, nasc := "Bia", dominio.NovaData(2016, 5, 5)
	if _, err := f.esc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})}); err != nil {
		t.Fatal(err)
	}
	a = f.perfil(f.ano.ID).Alcance
	if a.AlunosAtivos != 2 || a.TurmasSemSerie != 0 {
		t.Errorf("alcance depois: %+v", a)
	}
	// Turma desativada sai do alcance.
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Ativa: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	a = f.perfil(f.ano.ID).Alcance
	if a.DisciplinasComPeriodoAberto != 0 || a.AlunosAtivos != 0 {
		t.Errorf("alcance com a turma desativada: %+v", a)
	}
}

// TestInstantaneoDoFechamentoIdaEVolta: o repositório devolve o instantâneo que o fechamento gravou (versão e
// formato 1), e ler o de um fechamento inexistente é erro.
func TestInstantaneoDoFechamentoIdaEVolta(t *testing.T) {
	f := novaFixtura(t)
	fech, err := f.ava.FecharPeriodo(ctx, f.admin, f.turma, f.mat, f.ano.Periodos[2].ID)
	if err != nil {
		t.Fatal(err)
	}
	r := f.banco.Repos()
	versao, raw, err := r.InstantaneoDoFechamento(ctx, fech.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Desde a T10 o fechamento grava o instantâneo do perfil efetivo (versão 1, formato 1).
	if versao == nil || *versao != 1 || raw == nil || !strings.Contains(string(raw), `"formato": 1`) {
		t.Fatalf("o fechamento deveria gravar o instantâneo: %v %s", versao, raw)
	}
	if _, _, err := r.InstantaneoDoFechamento(ctx, uuid.New()); err == nil {
		t.Error("ler fechamento inexistente deveria falhar")
	}
}

// TestCorpoJSON: os decimais vão e voltam como número JSON (10.2), sem aspas e sem ponto flutuante;
// as aspas são toleradas na entrada; texto que não é número é recusado.
func TestCorpoJSON(t *testing.T) {
	f := novaFixtura(t)
	p := f.perfil(f.ano.ID)
	bruto, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(bruto)
	for _, trecho := range []string{`"escala":{"minima":0,"maxima":10,"casasDecimais":1}`, `"aprovacao":{"nota":6,"base":"exibida","permiteReprovacao":true}`,
		`"frequencia":{"minima":75,"faltaJustificadaConta":true}`, `"periodos":[{"numero":1,"peso":1}`, `"camposTravados":[]`, `"travadoEm":null`,
		`"alcance":{"disciplinasComPeriodoAberto":1,"alunosAtivos":1,"turmasSemSerie":1}`, `"versao":1`} {
		if !strings.Contains(s, trecho) {
			t.Errorf("faltou %s em %s", trecho, s)
		}
	}
	// O corpo lido do JSON da resposta (menos os campos só de leitura) volta como PUT sem mudança.
	var c perfilavaliacao.Corpo
	if err := json.Unmarshal(bruto, &c); err != nil {
		t.Fatal(err)
	}
	if igual := f.gravar(f.ano.ID, c); igual.Versao != 1 {
		t.Errorf("PUT do que o GET devolveu não muda nada: versão %d", igual.Versao)
	}
	var n perfilavaliacao.Numero
	if err := json.Unmarshal([]byte(`"7.25"`), &n); err != nil || n.String() != "7.25" {
		t.Errorf("número entre aspas: %v %v", n, err)
	}
	if err := json.Unmarshal([]byte(`1e1`), &n); err != nil || n.String() != "10" {
		t.Errorf("número com expoente: %v %v", n, err)
	}
	if err := json.Unmarshal([]byte(`"abc"`), &n); err == nil {
		t.Error("texto que não é número deveria ser recusado")
	}
}

// TestAlcanceComFechamento: a disciplina com todos os períodos fechados sai do alcance; reabrir um
// período a traz de volta.
func TestAlcanceComFechamento(t *testing.T) {
	f := novaFixtura(t)
	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	var fechamentos []uuid.UUID
	for _, per := range f.ano.Periodos {
		fe, err := f.ava.FecharPeriodo(ctx, f.admin, f.turma, f.mat, per.ID)
		if err != nil {
			t.Fatalf("fechar o período %d: %v", per.Numero, err)
		}
		fechamentos = append(fechamentos, fe.ID)
	}
	if a := f.perfil(f.ano.ID).Alcance; a.DisciplinasComPeriodoAberto != 0 || a.AlunosAtivos != 1 {
		t.Errorf("tudo fechado: %+v", a)
	}
	if err := f.ava.ReabrirPeriodo(ctx, f.coord, fechamentos[3]); err != nil {
		t.Fatal(err)
	}
	if a := f.perfil(f.ano.ID).Alcance; a.DisciplinasComPeriodoAberto != 1 {
		t.Errorf("com um período reaberto: %+v", a)
	}
	// Só o primeiro fechamento audita a trava; os outros não repetem.
	if n := f.auditorias("perfil_avaliacao", dominio.AcaoAlteracao); n != 1 {
		t.Errorf("a trava é auditada uma vez só: %d", n)
	}
}

// TestTrocaDeNomesDosAjustes: trocar os nomes de dois ajustes (ou girar três) no mesmo PUT não bate
// no índice de nome único, e cada ajuste alterado é auditado.
func TestTrocaDeNomesDosAjustes(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.esc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Serie: escolar.SerieDefinida(&dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4})}); err != nil {
		t.Fatal(err)
	}
	c := f.perfil(f.ano.ID).Corpo
	for i, nome := range []string{"A", "B", "C"} {
		c.AjustesSerie = append(c.AjustesSerie, perfilavaliacao.AjusteSerieDTO{Nome: nome, Nivel: "fundamental",
			AnoDe: 1 + i*3, AnoAte: 3 + i*3, Aprovacao: perfilavaliacao.Aprovacao{Nota: num("5")}})
	}
	p := f.gravar(f.ano.ID, c)
	nomes := func(p perfilavaliacao.Perfil) map[uuid.UUID]string {
		m := map[uuid.UUID]string{}
		for _, a := range p.AjustesSerie {
			m[*a.ID] = a.Nome
		}
		return m
	}
	original := nomes(p)
	porNome := map[string]uuid.UUID{}
	for id, n := range original {
		porNome[n] = id
	}
	renomear := func(novos map[string]string) perfilavaliacao.Perfil {
		c := f.perfil(f.ano.ID).Corpo
		for i := range c.AjustesSerie {
			c.AjustesSerie[i].Nome = novos[c.AjustesSerie[i].Nome]
		}
		return f.gravar(f.ano.ID, c)
	}
	antes := f.auditorias("perfil_avaliacao_serie", dominio.AcaoAlteracao)
	got := nomes(renomear(map[string]string{"A": "B", "B": "A", "C": "C"}))
	if got[porNome["A"]] != "B" || got[porNome["B"]] != "A" || got[porNome["C"]] != "C" {
		t.Errorf("troca A e B: %v", got)
	}
	if n := f.auditorias("perfil_avaliacao_serie", dominio.AcaoAlteracao); n != antes+2 {
		t.Errorf("auditorias da troca: %d (antes %d)", n, antes)
	}
	got = nomes(renomear(map[string]string{"A": "B", "B": "C", "C": "A"}))
	if got[porNome["A"]] != "A" || got[porNome["B"]] != "B" || got[porNome["C"]] != "C" {
		// A (que se chamava B) virou C; B (que se chamava A) virou B; C virou A.
		if got[porNome["A"]] != "C" || got[porNome["B"]] != "B" || got[porNome["C"]] != "A" {
			t.Errorf("ciclo de três nomes: %v", got)
		}
	}
	for id, n := range got {
		if n == "" || id == uuid.Nil {
			t.Errorf("ajuste sem nome ou id: %v", got)
		}
	}
}

// TestErrosDeBorda cobre as correções da revisão da T8 e T9: o limite certo na mensagem do nome, a FK
// da remoção de período virando PERIODO_EM_USO e a falta do perfil do ano com código próprio.
func TestErrosDeBorda(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{Nome: " ", Nivel: "fundamental", AnoDe: 1, AnoAte: 2,
		Aprovacao: perfilavaliacao.Aprovacao{PermiteReprovacao: ptr(false)}}}
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	if e := quer(t, "nome", err, dominio.TipoValidacao, "DADOS_INVALIDOS"); e != nil && !strings.Contains(e.Campos["ajustesSerie.0.nome"], "60") {
		t.Errorf("mensagem do nome: %q", e.Campos["ajustesSerie.0.nome"])
	}

	// A conferência de uso passou, mas o período ganhou um dia letivo antes do DELETE: a FK recusa.
	if _, err := f.esc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{dominio.NovaData(2026, 11, 2)}}); err != nil {
		t.Fatal(err)
	}
	err = f.banco.Repos().RemoverPeriodo(ctx, f.ano.ID, 4)
	quer(t, "remover período em uso", err, dominio.TipoRegraViolada, "PERIODO_EM_USO")

	if _, err := f.banco.Pool.Exec(ctx, `DELETE FROM perfil_avaliacao`); err != nil {
		t.Fatal(err)
	}
	_, err = f.banco.Repos().PerfilTravadoDaTurma(ctx, f.turma)
	quer(t, "sem perfil", err, dominio.TipoNaoEncontrado, "PERFIL_NAO_ENCONTRADO")
	_, err = f.banco.Repos().PerfilDaTurma(ctx, f.turma)
	quer(t, "perfil da turma sem perfil", err, dominio.TipoNaoEncontrado, "PERFIL_NAO_ENCONTRADO")
	_, err = f.banco.Repos().PerfilDaTurma(ctx, uuid.New())
	quer(t, "turma inexistente", err, dominio.TipoNaoEncontrado, "TURMA_NAO_ENCONTRADA")
}
