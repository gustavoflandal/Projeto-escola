package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
)

// Medição da meta P6 do M7b (contrato, seção 1): a captura de auditoria (cookie de dispositivo,
// origem e acesso) acrescenta no máximo 2 ms por requisição comum.

// limiteSobrecarga é a meta P6.
const limiteSobrecarga = 2 * time.Millisecond

type gravadorDescarte struct{}

func (gravadorDescarte) InserirAuditoriaLote(context.Context, []dominio.RegistroAuditoria) error {
	return nil
}
func (gravadorDescarte) RegistrarAuditoria(context.Context, dominio.RegistroAuditoria) error {
	return nil
}

// BenchmarkSobrecargaCaptura é a parte micro de P6: um handler trivial, sem e com os três
// middlewares (dispositivo, origemAuditoria e capturarAcesso) sobre a fila real do motor.
// A diferença de ns/op entre os dois modos precisa ficar abaixo de 2 ms.
func BenchmarkSobrecargaCaptura(b *testing.B) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	segredo := []byte(auditoria.SegredoDesenvolvimento)
	motor, err := auditoria.NovoMotor(segredo, cat, pol, gravadorDescarte{}, log, auditoria.ConfigFila{})
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = motor.Encerrar(context.Background()) }()
	audSvc, err := auditoria.NovoServico(aplicacao.ArmazemAuditoria{}, motor, pol, cat, segredo, nil)
	if err != nil {
		b.Fatal(err)
	}
	s := &Servidor{auditoria: audSvc, segredoDispositivo: segredo, log: log, cfg: Config{}}

	usuario := autenticacao.Autenticado{Usuario: dominio.Usuario{ID: uuid.New(), Perfil: dominio.PerfilProfessor}}
	autenticar := func(prox http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			prox.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveAutenticado, usuario)))
		})
	}
	trivial := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"dados":[]}`))
	})
	const rota = "/api/v1/turmas/{id}/alunos"
	sem := chi.NewRouter()
	sem.Use(autenticar)
	sem.Get(rota, trivial)
	com := chi.NewRouter()
	com.Use(autenticar)
	com.With(s.dispositivo, s.origemAuditoria).Get(rota, trivial)

	caminho := "/api/v1/turmas/" + uuid.New().String() + "/alunos"
	rodar := func(b *testing.B, h http.Handler) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest(http.MethodGet, caminho, nil)
			req.Header.Set("User-Agent", "Mozilla/5.0 (benchmark)")
			h.ServeHTTP(httptest.NewRecorder(), req)
		}
	}
	b.Run("sem_captura", func(b *testing.B) { rodar(b, sem) })
	b.Run("com_captura", func(b *testing.B) { rodar(b, com) })
}

// estatisticas resume uma série de durações.
type estatisticas struct {
	n                   int
	media, mediana, p95 time.Duration
	p99, maximo         time.Duration
}

func resumir(d []time.Duration) estatisticas {
	o := append([]time.Duration(nil), d...)
	sort.Slice(o, func(i, j int) bool { return o[i] < o[j] })
	var soma time.Duration
	for _, v := range o {
		soma += v
	}
	pct := func(p float64) time.Duration { return o[int(float64(len(o)-1)*p)] }
	return estatisticas{n: len(o), media: soma / time.Duration(len(o)), mediana: pct(0.5), p95: pct(0.95), p99: pct(0.99), maximo: o[len(o)-1]}
}

func (e estatisticas) String() string {
	return fmt.Sprintf("n=%d média=%v mediana=%v p95=%v p99=%v máx=%v", e.n, e.media.Round(time.Microsecond),
		e.mediana.Round(time.Microsecond), e.p95.Round(time.Microsecond), e.p99.Round(time.Microsecond), e.maximo.Round(time.Microsecond))
}

// TestSobrecargaCapturaAcesso é a parte de integração de P6: duas instâncias do mesmo roteador
// sobre o mesmo banco e os mesmos serviços, uma com a captura de acesso (serviço de auditoria no
// transporte) e outra sem. As requisições alternam em blocos de 100. A aceitação é a diferença
// da mediana e do p95 de, no máximo, 2 ms, para a leitura (2.000 GET) e a escrita transacional
// (200 PATCH). A tabela de tempos sai no log (use -v) e vai para a seção "Situação" do contrato.
func TestSobrecargaCapturaAcesso(t *testing.T) {
	a := novoAmbienteAud(t, Config{})
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	semSvc := a.svc
	semSvc.Auditoria = nil
	semSrv := httptest.NewServer(NovoRoteador(semSvc, a.cfg, log))
	t.Cleanup(semSrv.Close)

	c := a.entrar(t, emailAdmin)
	base := map[bool]string{true: a.srv.URL, false: semSrv.URL}
	cliente := &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 4}}
	t.Cleanup(cliente.CloseIdleConnections)

	medir := func(metodo, caminho string, corpo func(i int) []byte, status int, total int) (com, sem []time.Duration) {
		ligado := true
		for i := 0; i < total; i++ {
			if i > 0 && i%100 == 0 {
				ligado = !ligado
			}
			var leitor io.Reader
			if corpo != nil {
				leitor = bytes.NewReader(corpo(i))
			}
			req, _ := http.NewRequest(metodo, base[ligado]+caminho, leitor)
			req.AddCookie(c.cookie)
			if corpo != nil {
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-CSRF-Token", c.csrf)
			}
			inicio := time.Now()
			resp, err := cliente.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			d := time.Since(inicio)
			if resp.StatusCode != status {
				t.Fatalf("%s %s: status %d, esperava %d", metodo, caminho, resp.StatusCode, status)
			}
			if ligado {
				com = append(com, d)
			} else {
				sem = append(sem, d)
			}
		}
		return com, sem
	}

	// Aquecimento: conexões, cache de planos e a primeira emissão do cookie.
	medir("GET", "/api/v1/turmas/"+a.turma1.String()+"/alunos", nil, 200, 200)

	casos := []struct {
		nome   string
		metodo string
		rota   string
		corpo  func(int) []byte
		status int
		total  int
	}{
		{"GET /turmas/{id}/alunos", "GET", "/api/v1/turmas/" + a.turma1.String() + "/alunos", nil, 200, 2000},
		{"PATCH /alunos/{id}", "PATCH", "/api/v1/alunos/" + a.aluno1.String(),
			func(i int) []byte { return []byte(fmt.Sprintf(`{"observacoes":"medição P6, passo %d"}`, i)) }, 200, 200},
	}
	for _, k := range casos {
		com, sem := medir(k.metodo, k.rota, k.corpo, k.status, k.total)
		ec, es := resumir(com), resumir(sem)
		t.Logf("%-26s COM captura: %v", k.nome, ec)
		t.Logf("%-26s SEM captura: %v", k.nome, es)
		dMed, dP95 := ec.mediana-es.mediana, ec.p95-es.p95
		t.Logf("%-26s diferença: média=%v mediana=%v p95=%v p99=%v", k.nome,
			(ec.media - es.media).Round(time.Microsecond), dMed.Round(time.Microsecond),
			dP95.Round(time.Microsecond), (ec.p99 - es.p99).Round(time.Microsecond))
		if dMed > limiteSobrecarga {
			t.Errorf("%s: a mediana passou %v (meta %v)", k.nome, dMed, limiteSobrecarga)
		}
		if dP95 > limiteSobrecarga {
			t.Errorf("%s: o p95 passou %v (meta %v)", k.nome, dP95, limiteSobrecarga)
		}
	}
}
