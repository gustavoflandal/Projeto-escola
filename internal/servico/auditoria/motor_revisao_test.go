package auditoria

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"alcance/internal/dominio"
)

type bufSeguro struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *bufSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *bufSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func TestParadaComBancoQueAcabouDeVoltarGravaTudo(t *testing.T) {
	// O gravador falhou uma vez e a espera de nova tentativa é de uma hora: a parada zera a espera
	// e drena o canal, mesmo com o laço sem ler a entrada (lote cheio em falha).
	g := &gravadorFalso{falhas: 1}
	cat := CatalogoPadrao()
	m, err := NovoMotor(segredoMotor, cat, NovaPolitica(cat), g, nil, ConfigFila{
		TamanhoLote: 5, Intervalo: 10 * time.Millisecond, EsperaMinima: time.Hour, EsperaMaxima: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		m.Enfileirar(regAcesso("alunos"))
	}
	time.Sleep(100 * time.Millisecond) // o primeiro lote falha e o laço entra em espera
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Encerrar(ctx); err != nil {
		t.Fatal(err)
	}
	if g.total() != 12 {
		t.Errorf("gravados = %d, esperava 12", g.total())
	}
	select {
	case <-m.feito:
	default:
		t.Error("goroutine do gravador ainda viva depois de Encerrar")
	}
}

func TestParadaComPrazoEstouradoRegistraContagens(t *testing.T) {
	g := &gravadorFalso{falhas: 1 << 30}
	cat := CatalogoPadrao()
	logs := &bufSeguro{}
	m, err := NovoMotor(segredoMotor, cat, NovaPolitica(cat), g,
		slog.New(slog.NewTextHandler(logs, nil)), ConfigFila{
			TamanhoLote: 5, Intervalo: time.Hour, EsperaMinima: time.Millisecond, EsperaMaxima: 2 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		m.Enfileirar(regAcesso("alunos"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if err := m.Encerrar(ctx); err == nil {
		t.Fatal("prazo estourado deveria devolver erro")
	}
	select {
	case <-m.feito:
	default:
		t.Error("goroutine do gravador ainda viva depois de Encerrar")
	}
	out := logs.String()
	for _, want := range []string{"encerramento sem esvaziar a fila", "emFila=8", "lote=8", "descartesPendentes"} {
		if !strings.Contains(out, want) {
			t.Errorf("log sem %q:\n%s", want, out)
		}
	}
	// O descarte é tentado mesmo com a falha: os 8 perdidos ficam contados.
	d := g.descartes()
	if len(d) != 1 {
		t.Fatalf("registros de descarte = %d", len(d))
	}
	if v, _ := d[0].ValorNovo.(map[string]any); v["quantidade"] != int64(8) {
		t.Errorf("descarte = %+v", d[0].ValorNovo)
	}
}

func TestCatalogoTelaDevolveCopia(t *testing.T) {
	cat := CatalogoPadrao()
	tl, _ := cat.Tela("alunos")
	tl.Celulas[dominio.AcaoAcesso] = Celula{}
	delete(tl.Celulas, dominio.AcaoAlteracao)
	if c, ok := cat.Celula("alunos", dominio.AcaoAcesso); !ok || !c.Disponivel {
		t.Error("alterar a cópia não pode mexer no catálogo")
	}
	if _, ok := cat.Celula("alunos", dominio.AcaoAlteracao); !ok {
		t.Error("alterar a cópia não pode remover células do catálogo")
	}
}

// reposFalso simula um selador que não obtém a trava e erros de leitura.
type reposFalso struct {
	semTrava  int
	errCabeca error
}

func (r *reposFalso) SelarPendentes(context.Context, dominio.Cadeia, int, []byte, time.Time,
	func(dominio.CabecaCadeia, dominio.RegistroAuditoria) (dominio.Selo, error)) (int, bool, error) {
	if r.semTrava > 0 {
		r.semTrava--
		return 0, false, nil
	}
	return 0, true, nil
}

func (r *reposFalso) LerCabeca(context.Context, dominio.Cadeia) (*dominio.CabecaCadeia, error) {
	return nil, r.errCabeca
}

func (r *reposFalso) LerGenese(context.Context, dominio.Cadeia) (*dominio.RegistroSelado, error) {
	return nil, nil
}
func (r *reposFalso) ResumoLegado(context.Context) (int64, string, error) { return 0, "", nil }

func TestUltimaPassadaEsperaATrava(t *testing.T) {
	r := &reposFalso{semTrava: 3}
	s, err := NovoSelador(segredoMotor, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.UltimaPassada(ctx); err != nil {
		t.Fatal(err)
	}
	if r.semTrava != 0 {
		t.Errorf("a última passada deveria repetir até obter a trava: faltam %d", r.semTrava)
	}
	r2 := &reposFalso{semTrava: 1 << 30}
	s2, _ := NovoSelador(segredoMotor, r2, nil)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel2()
	if err := s2.UltimaPassada(ctx2); err == nil {
		t.Error("sem trava até o prazo, deveria devolver erro (e não pular em silêncio)")
	}
}

func TestAncorarRegistraErroDeLeitura(t *testing.T) {
	logs := &bufSeguro{}
	s, _ := NovoSelador(segredoMotor, &reposFalso{errCabeca: errors.New("banco fora")}, slog.New(slog.NewTextHandler(logs, nil)))
	s.Ancorar(context.Background())
	if !strings.Contains(logs.String(), "falha ao ler a cabeça para a âncora") {
		t.Errorf("o erro não foi registrado: %s", logs.String())
	}
}

func TestFundirFaixas(t *testing.T) {
	k := func(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }
	got := fundirFaixas([]dominio.FaixaSequencia{
		{De: 7, Ate: 7, Quantidade: 1, ChaveFinal: k(3)},
		{De: 5, Ate: 5, Quantidade: 1, ChaveFinal: k(2)},
		{De: 2, Ate: 4, Quantidade: 3, ChaveFinal: k(1)},
	})
	if len(got) != 2 || got[0].De != 2 || got[0].Ate != 5 || got[0].Quantidade != 4 || !bytes.Equal(got[0].ChaveFinal, k(2)) ||
		got[1].De != 7 || got[1].Ate != 7 {
		t.Errorf("faixas fundidas = %+v", got)
	}
	if fundirFaixas(nil) != nil {
		t.Error("sem faixas")
	}
}
