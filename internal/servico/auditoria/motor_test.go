package auditoria

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

var segredoMotor = []byte("segredo-do-motor-0123456789abcdefghij")

// gravadorFalso registra o que o motor grava; bloqueio e falha simulam o banco travado ou fora.
type gravadorFalso struct {
	mu        sync.Mutex
	lotes     [][]dominio.RegistroAuditoria
	unitarios []dominio.RegistroAuditoria
	bloqueio  chan struct{}
	falhas    int
}

func (g *gravadorFalso) InserirAuditoriaLote(ctx context.Context, regs []dominio.RegistroAuditoria) error {
	if g.bloqueio != nil {
		select {
		case <-g.bloqueio:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.falhas > 0 {
		g.falhas--
		return errors.New("banco fora")
	}
	g.lotes = append(g.lotes, append([]dominio.RegistroAuditoria(nil), regs...))
	return nil
}

func (g *gravadorFalso) RegistrarAuditoria(_ context.Context, reg dominio.RegistroAuditoria) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.unitarios = append(g.unitarios, reg)
	return nil
}

func (g *gravadorFalso) total() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	n := 0
	for _, l := range g.lotes {
		n += len(l)
	}
	return n
}

func (g *gravadorFalso) tamanhosLotes() []int {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []int
	for _, l := range g.lotes {
		out = append(out, len(l))
	}
	return out
}

func (g *gravadorFalso) descartes() []dominio.RegistroAuditoria {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []dominio.RegistroAuditoria
	for _, r := range g.unitarios {
		if r.Acao == dominio.AcaoDescarte {
			out = append(out, r)
		}
	}
	return out
}

func novoMotorTeste(t *testing.T, g GravadorLote, cfg ConfigFila) (*Motor, *Politica) {
	t.Helper()
	cat := CatalogoPadrao()
	pol := NovaPolitica(cat)
	m, err := NovoMotor(segredoMotor, cat, pol, g, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = m.Encerrar(ctx)
	})
	return m, pol
}

func regAcesso(tela string) dominio.RegistroAuditoria {
	return dominio.RegistroAuditoria{Tela: tela, Acao: dominio.AcaoAcesso, Entidade: "turma"}
}

func esperar(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	limite := time.Now().Add(5 * time.Second)
	for time.Now().Before(limite) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("tempo esgotado: %s", msg)
}

func TestSegredoCurtoRecusado(t *testing.T) {
	cat := CatalogoPadrao()
	curto := []byte("curto-demais-31-bytes-xxxxxxxxx") // 31 bytes
	if len(curto) != 31 {
		t.Fatalf("teste mal montado: %d", len(curto))
	}
	if _, err := NovoMotor(curto, cat, NovaPolitica(cat), &gravadorFalso{}, nil, ConfigFila{}); !errors.Is(err, ErrSegredoCurto) {
		t.Errorf("NovoMotor: %v", err)
	}
	if _, err := NovoSelador(curto, nil, nil); !errors.Is(err, ErrSegredoCurto) {
		t.Errorf("NovoSelador: %v", err)
	}
	if _, err := Verificar(context.Background(), nil, nil, dominio.CadeiaPermanente); !errors.Is(err, ErrSegredoCurto) {
		t.Errorf("Verificar: %v", err)
	}
	if _, err := Verificar(context.Background(), []byte{}, nil, dominio.CadeiaPermanente); !errors.Is(err, ErrSegredoCurto) {
		t.Errorf("Verificar com segredo vazio: %v", err)
	}
	// O segredo de desenvolvimento (32 bytes) é aceito: a recusa vale sempre, sem exceção por ambiente.
	if _, err := NovoSelador([]byte("alcance-desenvolvimento-inseguro"), nil, nil); err != nil {
		t.Errorf("segredo de desenvolvimento de 32 bytes: %v", err)
	}
}

func TestSegredoNuncaApareceEmTexto(t *testing.T) {
	g := &gravadorFalso{}
	m, _ := novoMotorTeste(t, g, ConfigFila{})
	s, err := NovoSelador(segredoMotor, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ret := NovaRetencao(m, nil, nil, nil)
	for _, v := range []any{m, s, ret} {
		for _, f := range []string{"%v", "%+v", "%#v", "%s"} {
			out := fmt.Sprintf(f, v)
			if strings.Contains(out, string(segredoMotor)) || strings.Contains(out, fmt.Sprint(segredoMotor)) {
				t.Errorf("segredo vazou em %s de %T: %s", f, v, out)
			}
		}
	}
}

func TestChaveEncadeadaSoSequencia1ComZeros(t *testing.T) {
	mac := bytes.Repeat([]byte{7}, 32)
	zeros := make([]byte, 32)
	for _, ant := range [][]byte{nil, {}, zeros} {
		k, err := ChaveEncadeada(segredoMotor, dominio.CadeiaPermanente, 1, mac, ant)
		if err != nil || !bytes.Equal(k, chaveBruta(segredoMotor, dominio.CadeiaPermanente, 1, mac, zeros)) {
			t.Errorf("sequência 1 com anterior %v: %v", ant, err)
		}
	}
	for _, ant := range [][]byte{nil, {}} {
		if _, err := ChaveEncadeada(segredoMotor, dominio.CadeiaPermanente, 2, mac, ant); !errors.Is(err, ErrCadeiaSemAnterior) {
			t.Errorf("sequência 2 com anterior %v deveria falhar: %v", ant, err)
		}
	}
	if _, err := ChaveEncadeada(segredoMotor, dominio.CadeiaPermanente, 2, mac, zeros); err != nil {
		t.Errorf("anterior com 32 zeros explícitos em sequência > 1 vem do banco e é aceito: %v", err)
	}
}

func TestPrepararNormalizaIPUmaVezEAssinaOQueGrava(t *testing.T) {
	m, _ := novoMotorTeste(t, &gravadorFalso{}, ConfigFila{})
	casos := []struct{ nome, entrada, saida string }{
		{"I-2b zona descartada", "fe80::1%eth0", "fe80::1"},
		{"I-2b ipv4 mapeado", "::ffff:10.0.0.15", "10.0.0.15"},
		{"I-2b ipv4 simples", "10.0.0.15", "10.0.0.15"},
		{"I-2b inválido vira vazio", "lixo", ""},
		{"I-2b vazio", "", ""},
		{"I-2b com máscara é inválido", "10.0.0.0/24", ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			reg, ok := m.Preparar(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno", IP: c.entrada})
			if !ok || reg.IP != c.saida {
				t.Fatalf("ip = %q, ok=%v", reg.IP, ok)
			}
			mac, err := MACOrigem(segredoMotor, reg)
			if err != nil || !bytes.Equal(mac, reg.MACOrigem) {
				t.Errorf("o valor assinado não é o gravado: %v", err)
			}
		})
	}
}

func TestPrepararCompleta(t *testing.T) {
	agora := time.Date(2026, 11, 14, 10, 0, 0, 123456789, time.FixedZone("x", -3*3600))
	m, _ := novoMotorTeste(t, &gravadorFalso{}, ConfigFila{Relogio: func() time.Time { return agora }})
	longo := strings.Repeat("é", 400)
	reg, ok := m.Preparar(dominio.RegistroAuditoria{Acao: dominio.AcaoAlteracao, Entidade: "aluno", Navegador: longo})
	if !ok {
		t.Fatal("deveria gravar")
	}
	if reg.ID == uuid.Nil || reg.ID.Version() != 7 {
		t.Errorf("id = %v", reg.ID)
	}
	if reg.Tela != TelaSistema {
		t.Errorf("tela = %q", reg.Tela)
	}
	if reg.OcorridoEm.Location() != time.UTC || reg.OcorridoEm.Nanosecond() != 123456000 {
		t.Errorf("ocorrido_em = %v", reg.OcorridoEm)
	}
	if len([]rune(reg.Navegador)) != 300 {
		t.Errorf("navegador com %d caracteres", len([]rune(reg.Navegador)))
	}
	if reg.Cadeia != dominio.CadeiaPermanente || len(reg.MACOrigem) != 32 {
		t.Errorf("cadeia=%s mac=%d", reg.Cadeia, len(reg.MACOrigem))
	}
	a, _ := m.Preparar(regAcesso("alunos"))
	if a.Cadeia != dominio.CadeiaAcesso {
		t.Errorf("acesso configurável deve ir para a cadeia acesso: %s", a.Cadeia)
	}
	ob, ok := m.Preparar(regAcesso("auditoria.consulta"))
	if !ok || ob.Cadeia != dominio.CadeiaPermanente {
		t.Errorf("acesso obrigatório fica na cadeia permanente: %s ok=%v", ob.Cadeia, ok)
	}
	// M2: com erro de assinatura, ok é sempre false (teste o erro primeiro).
	_, ok, err := m.PrepararComErro(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "chamada", ValorNovo: make(chan int)})
	if err == nil || ok {
		t.Errorf("valor não serializável: err=%v ok=%v", err, ok)
	}
	if _, ok := m.Preparar(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "chamada", ValorNovo: make(chan int)}); ok {
		t.Error("Preparar não deve devolver ok=true quando a assinatura falha")
	}
}

func TestMinimoNaoDesligavel(t *testing.T) {
	m, pol := novoMotorTeste(t, &gravadorFalso{}, ConfigFila{})
	// A política tenta desligar tudo, inclusive células obrigatórias (o motor as ignora).
	var todas []CelulaConfigurada
	cat := CatalogoPadrao()
	for _, c := range cat.Codigos() {
		for _, a := range ordemColunas {
			todas = append(todas, CelulaConfigurada{Tela: c, Acao: a, Ligado: false})
		}
	}
	pol.Substituir(todas)
	casos := []struct {
		nome string
		reg  dominio.RegistroAuditoria
		grav bool
	}{
		{"CT-MIN chamada.dia alteração obrigatória", dominio.RegistroAuditoria{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Entidade: "chamada"}, true},
		{"CT-MIN objetivo criado pela tela de conteúdo", dominio.RegistroAuditoria{Tela: "conteudo", Acao: dominio.AcaoCadastro, Entidade: "objetivo_turma"}, true},
		{"CT-MIN conteúdo comum desligado", dominio.RegistroAuditoria{Tela: "conteudo", Acao: dominio.AcaoCadastro, Entidade: "conteudo"}, false},
		{"CT-MIN exportação de aluno", dominio.RegistroAuditoria{Tela: "boletim", Acao: dominio.AcaoExportacao, Entidade: "aluno"}, true},
		{"CT-MIN impressão com alunos_ids em tela sem dados de aluno", dominio.RegistroAuditoria{Tela: "calendario", Acao: dominio.AcaoImpressao, AlunosIDs: []uuid.UUID{uuid.New()}}, true},
		{"CT-MIN impressão sem aluno em tela sem dados de aluno desligada", dominio.RegistroAuditoria{Tela: "calendario", Acao: dominio.AcaoImpressao}, false},
		{"CT-MIN acesso à auditoria", dominio.RegistroAuditoria{Tela: "auditoria.consulta", Acao: dominio.AcaoAcesso, Entidade: "auditoria"}, true},
		{"CT-MIN configuração da auditoria", dominio.RegistroAuditoria{Tela: "admin.auditoria", Acao: dominio.AcaoAlteracao, Entidade: "auditoria_configuracao"}, true},
		{"CT-MIN acesso de aluno desligado", regAcesso("alunos"), false},
		{"CT-MIN descarte e corte do motor", dominio.RegistroAuditoria{Tela: TelaSistema, Acao: dominio.AcaoDescarte}, true},
		{"CT-MIN escola (parâmetros de cálculo)", dominio.RegistroAuditoria{Tela: "admin.escola", Acao: dominio.AcaoAlteracao, Entidade: "escola"}, true},
		{"CT-MIN alteração de aluno desligada", dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno"}, false},
		{"CT-MIN tela desconhecida grava", dominio.RegistroAuditoria{Tela: "inexistente", Acao: dominio.AcaoAlteracao, Entidade: "aluno"}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, ok := m.Preparar(c.reg)
			if ok != c.grav {
				t.Errorf("grava = %v, esperava %v", ok, c.grav)
			}
		})
	}
}

func TestMinimoListaFixa(t *testing.T) {
	want := "auditoria_configuracao,auditoria_parametros,aula,avaliacao,chamada,escola,fechamento,instrumento,modalidade_periodo,nota_final_ajuste,nota_lancada,objetivo_turma,perfil_avaliacao,perfil_avaliacao_serie"
	if got := strings.Join(EntidadesObrigatorias(), ","); got != want {
		t.Errorf("lista do mínimo mudou: %s", got)
	}
}

func TestPoliticaLigaEDesliga(t *testing.T) {
	_, pol := novoMotorTeste(t, &gravadorFalso{}, ConfigFila{})
	if pol.Ligada("alunos", dominio.AcaoAlteracao) != true || pol.Ligada("conteudo", dominio.AcaoAcesso) != false {
		t.Error("padrões do catálogo")
	}
	pol.Substituir([]CelulaConfigurada{
		{"alunos", dominio.AcaoAlteracao, false},
		{"conteudo", dominio.AcaoAcesso, true},
		{"chamada.dia", dominio.AcaoAlteracao, false}, // obrigatória: ignorada
		{"inexistente", dominio.AcaoAcesso, false},    // fora do catálogo: ignorada
	})
	if pol.Ligada("alunos", dominio.AcaoAlteracao) || !pol.Ligada("conteudo", dominio.AcaoAcesso) || !pol.Ligada("chamada.dia", dominio.AcaoAlteracao) {
		t.Error("política não aplicada")
	}
	pol.Substituir(nil) // volta aos padrões
	if !pol.Ligada("alunos", dominio.AcaoAlteracao) {
		t.Error("substituir por vazio deveria restaurar os padrões")
	}
}

func TestFilaGravaPorTamanhoEPorTempo(t *testing.T) {
	t.Run("CT-FILA por tamanho", func(t *testing.T) {
		g := &gravadorFalso{}
		m, _ := novoMotorTeste(t, g, ConfigFila{TamanhoLote: 10, Intervalo: time.Hour})
		for i := 0; i < 25; i++ {
			m.Enfileirar(regAcesso("alunos"))
		}
		esperar(t, func() bool { return g.total() == 20 }, "dois lotes de 10")
		time.Sleep(50 * time.Millisecond)
		if g.total() != 20 {
			t.Errorf("os 5 restantes só saem por tempo ou na parada, total=%d", g.total())
		}
		for _, n := range g.tamanhosLotes() {
			if n != 10 {
				t.Errorf("lote com %d", n)
			}
		}
	})
	t.Run("CT-FILA por tempo", func(t *testing.T) {
		g := &gravadorFalso{}
		m, _ := novoMotorTeste(t, g, ConfigFila{TamanhoLote: 500, Intervalo: 40 * time.Millisecond})
		for i := 0; i < 3; i++ {
			m.Enfileirar(regAcesso("alunos"))
		}
		esperar(t, func() bool { return g.total() == 3 }, "3 registros por tempo")
	})
}

func TestFilaCheiaDescartaERegistra(t *testing.T) {
	g := &gravadorFalso{bloqueio: make(chan struct{})}
	m, _ := novoMotorTeste(t, g, ConfigFila{Capacidade: 10, TamanhoLote: 5, Intervalo: 20 * time.Millisecond})
	inicio := time.Now()
	for i := 0; i < 25; i++ {
		m.Enfileirar(regAcesso("alunos"))
	}
	if d := time.Since(inicio); d > time.Second {
		t.Errorf("Enfileirar bloqueou: %v", d)
	}
	if p, d := m.Estado(); p != 10 || d != 15 {
		t.Errorf("estado: pendentes=%d descartados=%d", p, d)
	}
	close(g.bloqueio) // o banco volta
	esperar(t, func() bool { return len(g.descartes()) == 1 }, "registro de descarte")
	d := g.descartes()[0]
	if d.Tela != TelaSistema || d.Cadeia != dominio.CadeiaPermanente || len(d.MACOrigem) != 32 {
		t.Errorf("descarte = %+v", d)
	}
	v, _ := d.ValorNovo.(map[string]any)
	if v["quantidade"] != int64(15) {
		t.Errorf("valor_novo = %+v", v)
	}
	if g.total() != 10 {
		t.Errorf("as 10 aceitas deveriam estar gravadas: %d", g.total())
	}
}

func TestMinimoRecusadoNaFilaEGravadoSincrono(t *testing.T) {
	g := &gravadorFalso{}
	m, _ := novoMotorTeste(t, g, ConfigFila{TamanhoLote: 1, Intervalo: 10 * time.Millisecond})
	ob, _ := m.Preparar(dominio.RegistroAuditoria{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Entidade: "chamada"})
	m.Enfileirar(ob) // M1: erro de programação, recusado
	time.Sleep(60 * time.Millisecond)
	g.mu.Lock()
	n := len(g.unitarios) + len(g.lotes)
	g.mu.Unlock()
	if n != 0 {
		t.Errorf("o obrigatório não pode passar pela fila nem ser gravado por ela: %d", n)
	}
	// O caminho correto é GravarSincrono, com erro para o chamador.
	if err := m.GravarSincrono(context.Background(), dominio.RegistroAuditoria{
		Tela: "auditoria.consulta", Acao: dominio.AcaoAcesso, Entidade: "auditoria"}); err != nil {
		t.Fatal(err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.unitarios) != 1 || len(g.unitarios[0].MACOrigem) != 32 {
		t.Errorf("GravarSincrono deveria gravar um registro assinado: %+v", g.unitarios)
	}
	if err := m.GravarSincrono(context.Background(), dominio.RegistroAuditoria{Acao: dominio.AcaoAlteracao, ValorNovo: make(chan int)}); err == nil {
		t.Error("registro não assinável deveria devolver erro")
	}
}

func TestFilaReenviaAposFalhaDoBanco(t *testing.T) {
	g := &gravadorFalso{falhas: 2}
	m, _ := novoMotorTeste(t, g, ConfigFila{TamanhoLote: 500, Intervalo: 10 * time.Millisecond,
		EsperaMinima: 5 * time.Millisecond, EsperaMaxima: 20 * time.Millisecond})
	for i := 0; i < 7; i++ {
		m.Enfileirar(regAcesso("alunos"))
	}
	esperar(t, func() bool { return g.total() == 7 }, "reenvio depois da falha")
}

func TestEncerrarEsvaziaAFilaEChamaAposEsvaziar(t *testing.T) {
	g := &gravadorFalso{}
	chamou := make(chan struct{}, 1)
	cat := CatalogoPadrao()
	m, err := NovoMotor(segredoMotor, cat, NovaPolitica(cat), g, nil, ConfigFila{
		TamanhoLote: 500, Intervalo: time.Hour,
		AposEsvaziar: func(context.Context) { chamou <- struct{}{} },
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1234; i++ {
		m.Enfileirar(regAcesso("alunos"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Encerrar(ctx); err != nil {
		t.Fatal(err)
	}
	if g.total() != 1234 {
		t.Errorf("gravados = %d", g.total())
	}
	select {
	case <-chamou:
	default:
		t.Error("AposEsvaziar não foi chamado")
	}
	m.Enfileirar(regAcesso("alunos")) // depois do encerramento: recusado, sem pânico
	if err := m.Encerrar(ctx); err != nil {
		t.Errorf("segundo Encerrar: %v", err)
	}
}

func TestEncerrarComPrazoEsgotadoInforma(t *testing.T) {
	g := &gravadorFalso{falhas: 1 << 30}
	cat := CatalogoPadrao()
	m, err := NovoMotor(segredoMotor, cat, NovaPolitica(cat), g, nil, ConfigFila{
		Intervalo: time.Hour, EsperaMinima: time.Millisecond, EsperaMaxima: 2 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	m.Enfileirar(regAcesso("alunos"))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := m.Encerrar(ctx); err == nil {
		t.Error("com o banco fora, Encerrar deveria informar a perda")
	}
}

func TestFaixasDoCorteIdaEVolta(t *testing.T) {
	fs := []dominio.FaixaSequencia{{De: 2, Ate: 4, Quantidade: 3, ChaveFinal: bytes.Repeat([]byte{9}, 32)}}
	got, err := FaixasDoCorte(map[string]any{"faixas": faixasParaJSON(fs)})
	if err != nil || len(got) != 1 || got[0].De != 2 || got[0].Ate != 4 || !bytes.Equal(got[0].ChaveFinal, fs[0].ChaveFinal) {
		t.Errorf("faixas = %+v err=%v", got, err)
	}
	if _, err := FaixasDoCorte(map[string]any{"faixas": []map[string]any{{"de": 1, "ate": 2, "chaveFinal": "zz"}}}); err == nil {
		t.Error("chave inválida deveria falhar")
	}
}

// TestMinimoPorEntidade: as entidades do M8 (perfil_avaliacao, perfil_avaliacao_serie e nota_final_ajuste)
// ficam no mínimo: cadastro, alteração e exclusão são gravados com a célula da tela desligada, qualquer
// que seja a tela (contrato do M8, 9.1 e 13.5). O controle negativo prova que o teste distingue o mínimo.
func TestMinimoPorEntidade(t *testing.T) {
	m, pol := novoMotorTeste(t, &gravadorFalso{}, ConfigFila{})
	var todas []CelulaConfigurada
	for _, c := range CatalogoPadrao().Codigos() {
		for _, a := range ordemColunas {
			todas = append(todas, CelulaConfigurada{Tela: c, Acao: a, Ligado: false})
		}
	}
	pol.Substituir(todas)
	aluno := uuid.New()
	casos := []struct {
		nome string
		reg  dominio.RegistroAuditoria
		grav bool
	}{
		{"CT-M8 perfil_avaliacao alterado na tela do perfil", dominio.RegistroAuditoria{Tela: "admin.perfil_avaliacao", Acao: dominio.AcaoAlteracao, Entidade: "perfil_avaliacao"}, true},
		{"CT-M8 perfil_avaliacao criado com o ano letivo", dominio.RegistroAuditoria{Tela: "admin.anos_letivos", Acao: dominio.AcaoCadastro, Entidade: "perfil_avaliacao"}, true},
		{"CT-M8 perfil_avaliacao travado pela primeira avaliação", dominio.RegistroAuditoria{Tela: "avaliacao.grade", Acao: dominio.AcaoAlteracao, Entidade: "perfil_avaliacao"}, true},
		{"CT-M8 perfil_avaliacao_serie cadastrado", dominio.RegistroAuditoria{Tela: "admin.perfil_avaliacao", Acao: dominio.AcaoCadastro, Entidade: "perfil_avaliacao_serie"}, true},
		{"CT-M8 perfil_avaliacao_serie alterado", dominio.RegistroAuditoria{Tela: "admin.perfil_avaliacao", Acao: dominio.AcaoAlteracao, Entidade: "perfil_avaliacao_serie"}, true},
		{"CT-M8 perfil_avaliacao_serie removido", dominio.RegistroAuditoria{Tela: "admin.perfil_avaliacao", Acao: dominio.AcaoExclusao, Entidade: "perfil_avaliacao_serie"}, true},
		{"CT-M8 nota_final_ajuste lançado", dominio.RegistroAuditoria{Tela: "quadro_medias.ajuste", Acao: dominio.AcaoCadastro, Entidade: "nota_final_ajuste", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M8 nota_final_ajuste alterado", dominio.RegistroAuditoria{Tela: "quadro_medias.ajuste", Acao: dominio.AcaoAlteracao, Entidade: "nota_final_ajuste", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M8 nota_final_ajuste retirado", dominio.RegistroAuditoria{Tela: "quadro_medias.ajuste", Acao: dominio.AcaoExclusao, Entidade: "nota_final_ajuste", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M9 modalidade_periodo alterada, com a célula desligada", dominio.RegistroAuditoria{Tela: "turmas.modalidade", Acao: dominio.AcaoAlteracao, Entidade: "modalidade_periodo"}, true},
		{"CT-M9 instrumento cadastrado, com a célula desligada", dominio.RegistroAuditoria{Tela: "instrumentos", Acao: dominio.AcaoCadastro, Entidade: "instrumento"}, true},
		{"CT-M9 instrumento desativado, com a célula desligada", dominio.RegistroAuditoria{Tela: "instrumentos", Acao: dominio.AcaoExclusao, Entidade: "instrumento"}, true},
		{"CT-M9 nota_lancada lançada, com a célula desligada", dominio.RegistroAuditoria{Tela: "notas.grade", Acao: dominio.AcaoCadastro, Entidade: "nota_lancada", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M9 nota_lancada alterada, com a célula desligada", dominio.RegistroAuditoria{Tela: "notas.grade", Acao: dominio.AcaoAlteracao, Entidade: "nota_lancada", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M9 nota_lancada limpa, com a célula desligada", dominio.RegistroAuditoria{Tela: "notas.grade", Acao: dominio.AcaoExclusao, Entidade: "nota_lancada", AlunosIDs: []uuid.UUID{aluno}}, true},
		{"CT-M8 controle: ato em entidade fora do mínimo, com a célula desligada, não grava", dominio.RegistroAuditoria{Tela: "conteudo", Acao: dominio.AcaoCadastro, Entidade: "conteudo"}, false},
		{"CT-M8 criar o ano letivo grava, porque a tela agora escreve o perfil (célula obrigatória)", dominio.RegistroAuditoria{Tela: "admin.anos_letivos", Acao: dominio.AcaoCadastro, Entidade: "ano_letivo"}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if _, ok := m.Preparar(c.reg); ok != c.grav {
				t.Errorf("grava = %v, esperava %v", ok, c.grav)
			}
		})
	}
	// Toda entidade do mínimo, em qualquer tela e nas três ações de escrita.
	for _, e := range EntidadesObrigatorias() {
		for _, a := range []dominio.AcaoAuditoria{dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao} {
			if _, ok := m.Preparar(dominio.RegistroAuditoria{Tela: "calendario", Acao: a, Entidade: e}); !ok {
				t.Errorf("a entidade %s (%s) é do mínimo e precisa gravar", e, a)
			}
		}
	}
}

// TestCelulasObrigatoriasCobremEntidades: toda tela que grava uma entidade do mínimo tem a célula dessa
// escrita obrigatória na matriz. Sem isso, a administração veria uma chave que parece desligar o que o
// motor grava sempre (contrato do M8, 9.2 e 13.5).
func TestCelulasObrigatoriasCobremEntidades(t *testing.T) {
	cat := CatalogoPadrao()
	// escritas[entidade] = tela -> ações que ela usa nessa entidade.
	escritas := map[string]map[string][]dominio.AcaoAuditoria{
		"chamada":          {"chamada.dia": {dominio.AcaoCadastro, dominio.AcaoAlteracao}},
		"aula":             {"chamada.dia": {dominio.AcaoCadastro, dominio.AcaoExclusao}},
		"avaliacao":        {"avaliacao.grade": {dominio.AcaoAlteracao}},
		"objetivo_turma":   {"objetivos": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao}},
		"fechamento":       {"fechamento": {dominio.AcaoCadastro, dominio.AcaoAlteracao}},
		"escola":           {"admin.escola": {dominio.AcaoCadastro, dominio.AcaoAlteracao}},
		"perfil_avaliacao": {"admin.perfil_avaliacao": {dominio.AcaoAlteracao}, "admin.anos_letivos": {dominio.AcaoCadastro, dominio.AcaoAlteracao}, "avaliacao.grade": {dominio.AcaoAlteracao}, "fechamento": {dominio.AcaoAlteracao}},
		// Os ajustes por série são criados, alterados e removidos dentro do PUT do perfil: as três células existem e são
		// obrigatórias (decisão do coordenador, 2026-11-14).
		"perfil_avaliacao_serie": {"admin.perfil_avaliacao": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao}},
		"nota_final_ajuste":      {"quadro_medias.ajuste": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao}},
		// M9a: a modalidade do período, os instrumentos (com a desativação) e a nota lançada (com limpar).
		"modalidade_periodo": {"turmas.modalidade": {dominio.AcaoCadastro, dominio.AcaoAlteracao}},
		"instrumento":        {"instrumentos": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao}},
		"nota_lancada": {"notas.grade": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao},
			"notas.exame": {dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao}},
		"auditoria_configuracao": {"admin.auditoria": {dominio.AcaoAlteracao}},
		"auditoria_parametros":   {"admin.auditoria": {dominio.AcaoAlteracao}},
	}
	for _, e := range EntidadesObrigatorias() {
		telas, ok := escritas[e]
		if !ok {
			t.Errorf("a entidade obrigatória %s não tem as telas de escrita declaradas neste teste", e)
			continue
		}
		for tela, acoes := range telas {
			for _, a := range acoes {
				c, ok := cat.Celula(tela, a)
				if !ok || !c.Obrigatoria {
					t.Errorf("CT-M8 %s grava %s (%s): a célula precisa existir e ser obrigatória (%+v)", tela, e, a, c)
				}
			}
		}
	}
	// A tela nova do ajuste existe e declara dados de aluno (a impressão e a exportação seguem o aluno).
	if tl, ok := cat.Tela("quadro_medias.ajuste"); !ok || !tl.DadosAluno {
		t.Errorf("quadro_medias.ajuste: %+v", tl)
	}
	if tl, ok := cat.Tela("admin.perfil_avaliacao"); !ok || tl.DadosAluno {
		t.Errorf("admin.perfil_avaliacao: %+v", tl)
	}
}
