package auditoria_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/testebanco"
)

var segredo = []byte("segredo-de-integracao-0123456789abcdef")

type ambiente struct {
	banco *repositorio.Banco
	r     *repositorio.Repos
	motor *auditoria.Motor
	sel   *auditoria.Selador
}

func novoAmbiente(t *testing.T, cfg auditoria.ConfigFila) ambiente {
	t.Helper()
	banco := testebanco.Novo(t)
	r := banco.Repos()
	cat := auditoria.CatalogoPadrao()
	sel, err := auditoria.NovoSelador(segredo, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AposEsvaziar == nil {
		cfg.AposEsvaziar = func(ctx context.Context) { _ = sel.Passada(ctx) }
	}
	m, err := auditoria.NovoMotor(segredo, cat, auditoria.NovaPolitica(cat), r, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = m.Encerrar(ctx)
	})
	return ambiente{banco, r, m, sel}
}

// inserir grava n registros preparados pelo motor (caminho síncrono) e devolve os ids.
func (a ambiente) inserir(t *testing.T, n int, mod func(i int, r *dominio.RegistroAuditoria)) []dominio.RegistroAuditoria {
	t.Helper()
	var out []dominio.RegistroAuditoria
	for i := 0; i < n; i++ {
		reg := dominio.RegistroAuditoria{
			Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno",
			EntidadeID: ptr(uuid.New()), UsuarioID: nil, IP: "fe80::1%eth0", Navegador: "Teste/1.0",
			ValorAnterior: map[string]any{"nota": 7.5, "i": i}, ValorNovo: map[string]any{"nota": 8.25, "nome": "é"},
		}
		if mod != nil {
			mod(i, &reg)
		}
		p, ok, err := a.motor.PrepararComErro(reg)
		if err != nil || !ok {
			t.Fatalf("preparar: ok=%v err=%v", ok, err)
		}
		if err := a.r.RegistrarAuditoria(context.Background(), p); err != nil {
			t.Fatalf("registrar: %v", err)
		}
		out = append(out, p)
	}
	return out
}

func ptr[T any](v T) *T { return &v }

func (a ambiente) selar(t *testing.T) {
	t.Helper()
	if err := a.sel.Passada(context.Background()); err != nil {
		t.Fatalf("passada do selador: %v", err)
	}
}

func (a ambiente) verificar(t *testing.T, c dominio.Cadeia) auditoria.ResultadoCadeia {
	t.Helper()
	res, err := auditoria.Verificar(context.Background(), segredo, a.r, c)
	if err != nil {
		t.Fatalf("verificar %s: %v", c, err)
	}
	return res
}

// adulterar faz o que um invasor com acesso ao banco faria: desliga os gatilhos e muda a tabela.
func (a ambiente) adulterar(t *testing.T, fn func(tx pgx.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, err := a.banco.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `ALTER TABLE auditoria DISABLE TRIGGER USER`); err != nil {
		t.Fatalf("desligar gatilhos: %v", err)
	}
	fn(tx)
	if _, err := tx.Exec(ctx, `ALTER TABLE auditoria ENABLE TRIGGER USER`); err != nil {
		t.Fatalf("religar gatilhos: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

func exec(t *testing.T, tx pgx.Tx, sql string, args ...any) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func contar(t *testing.T, a ambiente, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := a.banco.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// cadeiaCom20 monta a cadeia permanente com a gênese (1) e 20 registros (2 a 21) e 5 de acesso.
func cadeiaCom20(t *testing.T, a ambiente) {
	t.Helper()
	a.inserir(t, 20, nil)
	a.inserir(t, 5, func(_ int, r *dominio.RegistroAuditoria) { r.Acao = dominio.AcaoAcesso })
	a.selar(t)
}

func TestCadeiaIntegra(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	p := a.verificar(t, dominio.CadeiaPermanente)
	if p.Situacao != auditoria.SituacaoIntegra || p.Verificados != 21 || p.UltimaSequencia != 21 || p.IntegraAte != 21 ||
		p.Quebra != nil || p.Cabeca == nil || p.Cabeca.Sequencia != 21 || p.PendentesSelagem != 0 {
		t.Errorf("CT-INT permanente: %+v", p)
	}
	ac := a.verificar(t, dominio.CadeiaAcesso)
	if ac.Situacao != auditoria.SituacaoIntegra || ac.Verificados != 6 {
		t.Errorf("CT-INT acesso: %+v", ac)
	}
	// A gênese é a sequência 1 e o selador não calculou mac de nada além dela.
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia='permanente' AND sequencia = 1 AND acao = 'genese'`); n != 1 {
		t.Errorf("gênese não é a sequência 1")
	}
}

func TestAdulteracoesDetectadas(t *testing.T) {
	casos := []struct {
		nome     string
		mutar    func(t *testing.T, tx pgx.Tx)
		motivo   auditoria.Motivo
		seq      int64
		integra  int64
		ocorrenc int
	}{
		{"CT-INT adulteração de valor_novo no ponto exato", func(t *testing.T, tx pgx.Tx) {
			exec(t, tx, `UPDATE auditoria SET valor_novo = '{"nota": 10}' WHERE cadeia='permanente' AND sequencia = 10`)
		}, auditoria.MotivoConteudoAlterado, 10, 9, 1},
		{"CT-INT remoção do registro 10", func(t *testing.T, tx pgx.Tx) {
			exec(t, tx, `DELETE FROM auditoria WHERE cadeia='permanente' AND sequencia = 10`)
		}, auditoria.MotivoSequenciaAusente, 10, 9, 1},
		{"CT-INT inserção fora da ordem com sequência já existente", func(t *testing.T, tx pgx.Tx) {
			exec(t, tx, `INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, entidade, mac_origem, sequencia, chave, selada_em)
				VALUES (gen_random_uuid(), 'permanente', now() + interval '1 hour', 'alunos', 'alteracao', 'aluno',
				        decode(repeat('ab', 32), 'hex'), 10, decode(repeat('cd', 32), 'hex'), now())`)
		}, auditoria.MotivoSequenciaDuplicada, 10, 9, 0},
		{"CT-INT remoção da cauda sem tocar na cabeça", func(t *testing.T, tx pgx.Tx) {
			exec(t, tx, `DELETE FROM auditoria WHERE cadeia='permanente' AND sequencia >= 19`)
		}, auditoria.MotivoCabecaDivergente, 21, 18, 1},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			a := novoAmbiente(t, auditoria.ConfigFila{})
			cadeiaCom20(t, a)
			a.adulterar(t, func(tx pgx.Tx) { c.mutar(t, tx) })
			res := a.verificar(t, dominio.CadeiaPermanente)
			if res.Situacao != auditoria.SituacaoQuebrada || res.Quebra == nil {
				t.Fatalf("deveria estar quebrada: %+v", res)
			}
			if res.Quebra.Motivo != c.motivo || res.Quebra.Sequencia != c.seq {
				t.Errorf("quebra = %+v, esperava %s em %d", res.Quebra, c.motivo, c.seq)
			}
			if c.motivo != auditoria.MotivoCabecaDivergente && res.IntegraAte != c.integra {
				t.Errorf("integraAte = %d, esperava %d", res.IntegraAte, c.integra)
			}
			if c.ocorrenc > 0 && res.TotalOcorrencias != c.ocorrenc {
				t.Errorf("ocorrências = %d (%+v): a reancoragem deveria isolar a quebra", res.TotalOcorrencias, res.Ocorrencias)
			}
		})
	}
}

func TestAdulteracaoComOutroSegredoDetectada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	outro := []byte("outro-segredo-de-32-bytes-ou-mais-!!")
	// O invasor altera o conteúdo e recalcula mac e chave com o segredo dele.
	var reg dominio.RegistroSelado
	err := a.r.PercorrerCadeia(context.Background(), dominio.CadeiaPermanente, func(s dominio.RegistroSelado) error {
		if s.Sequencia == 10 {
			reg = s
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	reg.ValorNovo = map[string]any{"nota": 10}
	mac, err := auditoria.MACOrigem(outro, reg.RegistroAuditoria)
	if err != nil {
		t.Fatal(err)
	}
	a.adulterar(t, func(tx pgx.Tx) {
		exec(t, tx, `UPDATE auditoria SET valor_novo = '{"nota": 10}', mac_origem = $1 WHERE cadeia='permanente' AND sequencia = 10`, mac)
	})
	res := a.verificar(t, dominio.CadeiaPermanente)
	if res.Quebra == nil || res.Quebra.Sequencia != 10 || res.Quebra.Motivo != auditoria.MotivoConteudoAlterado {
		t.Errorf("quebra = %+v", res.Quebra)
	}
}

func TestTrocaDeSegredoDetectada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	outro := []byte("outro-segredo-de-32-bytes-ou-mais-!!")
	res, err := auditoria.Verificar(context.Background(), outro, a.r, dominio.CadeiaPermanente)
	if err != nil {
		t.Fatal(err)
	}
	if res.Situacao != auditoria.SituacaoQuebrada || !res.SegredoDiferente || res.Quebra == nil ||
		res.Quebra.Sequencia != 1 || res.Quebra.Motivo != auditoria.MotivoConteudoAlterado {
		t.Errorf("com outro segredo: %+v", res)
	}
}

func TestOrigemAusenteDetectada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	// Registro forjado: sem selo e sem mac_origem. O selador o sela, e a verificação o aponta.
	if err := a.r.RegistrarAuditoria(context.Background(), dominio.RegistroAuditoria{
		ID: uuid.Must(uuid.NewV7()), Cadeia: dominio.CadeiaPermanente, OcorridoEm: time.Now().UTC().Truncate(time.Microsecond),
		Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno",
	}); err != nil {
		t.Fatal(err)
	}
	a.selar(t)
	res := a.verificar(t, dominio.CadeiaPermanente)
	if res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoOrigemAusente || res.Quebra.Sequencia != 22 {
		t.Errorf("quebra = %+v", res.Quebra)
	}
}

func TestMinimoGravadoComPoliticaDesligandoATela(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	m, err := auditoria.NovoMotor(segredo, cat, pol, a.r, nil, auditoria.ConfigFila{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Encerrar(context.Background()) }()
	pol.Substituir([]auditoria.CelulaConfigurada{
		{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Ligado: false},
		{Tela: "alunos", Acao: dominio.AcaoAlteracao, Ligado: false},
	})
	grava := func(tela, ent string) bool {
		p, ok := m.Preparar(dominio.RegistroAuditoria{Tela: tela, Acao: dominio.AcaoAlteracao, Entidade: ent})
		if ok {
			if err := a.r.RegistrarAuditoria(context.Background(), p); err != nil {
				t.Fatal(err)
			}
		}
		return ok
	}
	if !grava("chamada.dia", "chamada") {
		t.Error("o mínimo não pode ser desligado")
	}
	if grava("alunos", "aluno") {
		t.Error("a configurável desligada não deveria gravar")
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE entidade = 'chamada'`); n != 1 {
		t.Errorf("registros de chamada no banco = %d", n)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE entidade = 'aluno'`); n != 0 {
		t.Errorf("registros de aluno no banco = %d", n)
	}
}

func TestSeladorUnicoDoisEmParalelo(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	var regs []dominio.RegistroAuditoria
	for i := 0; i < 2500; i++ {
		p, _, err := a.motor.PrepararComErro(dominio.RegistroAuditoria{
			Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno", ValorNovo: map[string]any{"i": i}})
		if err != nil {
			t.Fatal(err)
		}
		regs = append(regs, p)
	}
	if err := a.r.InserirAuditoriaLote(context.Background(), regs); err != nil {
		t.Fatal(err)
	}
	sel2, err := auditoria.NovoSelador(segredo, a.r, nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, s := range []*auditoria.Selador{a.sel, sel2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 6; i++ {
				if err := s.Passada(context.Background()); err != nil {
					t.Errorf("passada: %v", err)
				}
			}
		}()
	}
	wg.Wait()
	a.selar(t) // o que a trava deixou para depois
	res := a.verificar(t, dominio.CadeiaPermanente)
	if res.Situacao != auditoria.SituacaoIntegra || res.Verificados != 2501 || res.UltimaSequencia != 2501 {
		t.Errorf("cadeia = %+v", res)
	}
	if n := contar(t, a, `SELECT count(*) - count(DISTINCT sequencia) FROM auditoria WHERE cadeia = 'permanente' AND sequencia IS NOT NULL`); n != 0 {
		t.Errorf("sequências duplicadas: %d", n)
	}
}

func TestFilaEsvaziadaNaParada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{TamanhoLote: 500, Intervalo: time.Hour})
	for i := 0; i < 1234; i++ {
		a.motor.Enfileirar(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAcesso, Entidade: "turma", ValorNovo: map[string]any{"i": i}})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := a.motor.Encerrar(ctx); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'acesso' AND acao = 'acesso'`); n != 1234 {
		t.Errorf("acessos no banco = %d", n)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'acesso' AND selada_em IS NULL`); n != 0 {
		t.Errorf("sem selo depois da parada: %d", n)
	}
	if res := a.verificar(t, dominio.CadeiaAcesso); res.Situacao != auditoria.SituacaoIntegra || res.Verificados != 1235 {
		t.Errorf("cadeia de acesso: %+v", res)
	}
}

func TestFilaCheiaGravaDescarteNoBanco(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{Capacidade: 10, TamanhoLote: 500, Intervalo: time.Hour})
	for i := 0; i < 25; i++ {
		a.motor.Enfileirar(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAcesso, Entidade: "turma"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := a.motor.Encerrar(ctx); err != nil {
		t.Fatal(err)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'acesso' AND acao = 'acesso'`); n != 10 {
		t.Errorf("acessos gravados = %d", n)
	}
	var q int
	err := a.banco.Pool.QueryRow(ctx,
		`SELECT (valor_novo->>'quantidade')::int FROM auditoria WHERE cadeia = 'permanente' AND acao = 'descarte' AND tela = 'sistema'`).Scan(&q)
	if err != nil || q != 15 {
		t.Errorf("descarte: quantidade=%d err=%v", q, err)
	}
}

func TestLegadoSeladoNaGeneseEDivergente(t *testing.T) {
	inserirLegados := func(t *testing.T, a ambiente, n int) {
		// A migração cria as partições desde o mês do legado mais antigo.
		if err := a.r.GarantirParticoes(context.Background(), []time.Time{time.Now().AddDate(0, 0, -30)}); err != nil {
			t.Fatal(err)
		}
		a.adulterar(t, func(tx pgx.Tx) {
			for i := 0; i < n; i++ {
				exec(t, tx, `INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, entidade, valor_novo)
					VALUES (gen_random_uuid(), 'permanente', now() - interval '30 days' + ($1 * interval '1 minute'),
					        'legado', 'cadastro', 'aluno', '{"n": 1}')`, i)
			}
		})
		qtd, resumo, err := a.r.ResumoLegado(context.Background())
		if err != nil || qtd != int64(n) {
			t.Fatalf("resumo do legado: %d %v", qtd, err)
		}
		a.adulterar(t, func(tx pgx.Tx) {
			exec(t, tx, `UPDATE auditoria SET valor_novo = jsonb_build_object('formato', 1, 'migracao', '000015',
				'legado', jsonb_build_object('quantidade', $1::int, 'resumo', $2::text))
				WHERE cadeia = 'permanente' AND acao = 'genese'`, n, resumo)
		})
	}
	t.Run("CT-LEG legado selado logo depois da gênese", func(t *testing.T) {
		a := novoAmbiente(t, auditoria.ConfigFila{})
		inserirLegados(t, a, 50)
		a.selar(t)
		res := a.verificar(t, dominio.CadeiaPermanente)
		if res.Situacao != auditoria.SituacaoIntegra || res.Verificados != 51 {
			t.Fatalf("cadeia = %+v", res)
		}
		if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE tela = 'legado' AND sequencia BETWEEN 2 AND 51 AND mac_origem IS NOT NULL`); n != 50 {
			t.Errorf("legados selados de 2 a 51 com mac: %d", n)
		}
	})
	t.Run("CT-LEG legado a mais não sela", func(t *testing.T) {
		a := novoAmbiente(t, auditoria.ConfigFila{})
		inserirLegados(t, a, 5)
		a.adulterar(t, func(tx pgx.Tx) {
			exec(t, tx, `INSERT INTO auditoria (id, cadeia, ocorrido_em, tela, acao, entidade)
				VALUES (gen_random_uuid(), 'permanente', now(), 'legado', 'cadastro', 'aluno')`)
		})
		err := a.sel.Passada(context.Background())
		if !errors.Is(err, auditoria.ErrLegadoDivergente) {
			t.Fatalf("esperava LEGADO_DIVERGENTE: %v", err)
		}
		if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'permanente' AND selada_em IS NOT NULL`); n != 0 {
			t.Errorf("nada deveria ser selado: %d", n)
		}
		// I-3: a verificação também mostra o motivo, e não só o log do selador.
		res := a.verificar(t, dominio.CadeiaPermanente)
		if res.Situacao != auditoria.SituacaoQuebrada || res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoLegadoDivergente {
			t.Errorf("verificação = %+v", res)
		}
	})
}

func TestRetencaoCortaEAdia(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	agora := time.Now().UTC()
	mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
	m14, m13 := mes.AddDate(0, -14, 0), mes.AddDate(0, -13, 0)
	if err := a.r.GarantirParticoes(ctx, []time.Time{m14, m13}); err != nil {
		t.Fatal(err)
	}
	acessoEm := func(quando time.Time) func(int, *dominio.RegistroAuditoria) {
		return func(_ int, r *dominio.RegistroAuditoria) { r.Acao, r.OcorridoEm = dominio.AcaoAcesso, quando }
	}
	a.inserir(t, 2, acessoEm(m14.Add(time.Hour)))
	a.inserir(t, 1, acessoEm(m13.Add(time.Hour)))
	a.inserir(t, 2, nil) // permanentes do mês corrente
	a.inserir(t, 1, acessoEm(agora))
	a.selar(t)
	// Um acesso novo, ainda sem selo, numa partição vencida: o corte é adiado.
	a.inserir(t, 1, acessoEm(m14.Add(2*time.Hour)))

	ret := auditoria.NovaRetencao(a.motor, a.r, func(context.Context) (int, error) { return 12, nil }, nil)
	if err := ret.Executar(ctx, agora); err != nil {
		t.Fatal(err)
	}
	existe := func(m time.Time) bool {
		return contar(t, a, `SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = current_schema() AND c.relname = $1`, repositorio.NomeParticao(dominio.CadeiaAcesso, m)) == 1
	}
	if !existe(m14) || !existe(m13) {
		t.Fatal("CT-RET adiado: as partições vencidas deveriam estar preservadas")
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE acao = 'corte'`); n != 0 {
		t.Errorf("corte gravado apesar do adiamento: %d", n)
	}

	a.selar(t)
	if err := ret.Executar(ctx, agora); err != nil {
		t.Fatal(err)
	}
	if existe(m14) || existe(m13) {
		t.Fatal("CT-RET corte: as partições vencidas deveriam ter saído")
	}
	a.selar(t) // sela o registro de corte
	perm := a.verificar(t, dominio.CadeiaPermanente)
	if perm.Situacao != auditoria.SituacaoIntegra {
		t.Errorf("permanente: %+v", perm)
	}
	ac := a.verificar(t, dominio.CadeiaAcesso)
	if ac.Situacao != auditoria.SituacaoIntegra || len(ac.Cortes) != 1 || ac.Verificados != 2 {
		t.Errorf("acesso depois do corte: %+v", ac)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'permanente' AND acao = 'corte' AND tela = 'sistema' AND sequencia IS NOT NULL`); n != 1 {
		t.Errorf("registro de corte selado = %d", n)
	}
}

func TestParticaoDeAcessoApagadaSemCorteDetectada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	mes := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	m14 := mes.AddDate(0, -14, 0)
	if err := a.r.GarantirParticoes(ctx, []time.Time{m14}); err != nil {
		t.Fatal(err)
	}
	a.inserir(t, 3, func(_ int, r *dominio.RegistroAuditoria) {
		r.Acao, r.OcorridoEm = dominio.AcaoAcesso, m14.Add(time.Hour)
	})
	a.inserir(t, 2, func(_ int, r *dominio.RegistroAuditoria) { r.Acao = dominio.AcaoAcesso })
	a.selar(t)
	a.adulterar(t, func(tx pgx.Tx) {
		exec(t, tx, fmt.Sprintf(`DROP TABLE %s`, pgx.Identifier{repositorio.NomeParticao(dominio.CadeiaAcesso, m14)}.Sanitize()))
	})
	res := a.verificar(t, dominio.CadeiaAcesso)
	if res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoSequenciaAusente || res.Quebra.Sequencia != 2 {
		t.Errorf("quebra = %+v", res.Quebra)
	}
}

// semInstantaneo esconde EmInstantaneo: leitura em várias consultas, como antes da correção I-2.
type semInstantaneo struct{ dominio.LeitorCadeia }

// comSeladorConcorrente grava e sela registros logo depois de lida a cabeça, como um selador em
// paralelo faria entre a leitura da cabeça e o percurso dos registros.
type comSeladorConcorrente struct {
	dominio.LeitorCadeia
	depois func()
	inst   bool
}

func (c *comSeladorConcorrente) LerCabeca(ctx context.Context, cd dominio.Cadeia) (*dominio.CabecaCadeia, error) {
	cab, err := c.LeitorCadeia.LerCabeca(ctx, cd)
	if c.depois != nil {
		d := c.depois
		c.depois = nil
		d()
	}
	return cab, err
}

type instantaneoConcorrente struct {
	*comSeladorConcorrente
	base dominio.LeitorInstantaneo
}

func (i instantaneoConcorrente) EmInstantaneo(ctx context.Context, fn func(dominio.LeitorCadeia) error) error {
	return i.base.EmInstantaneo(ctx, func(l dominio.LeitorCadeia) error {
		return fn(&comSeladorConcorrente{LeitorCadeia: l, depois: i.depois})
	})
}

func TestVerificacaoEmInstantaneoNaoVeSeladorConcorrente(t *testing.T) {
	for _, inst := range []bool{true, false} {
		nome := "I-2 com instantâneo"
		if !inst {
			nome = "I-2 sem instantâneo (comportamento antigo)"
		}
		t.Run(nome, func(t *testing.T) {
			a := novoAmbiente(t, auditoria.ConfigFila{})
			cadeiaCom20(t, a)
			depois := func() { a.inserir(t, 2, nil); a.selar(t) }
			var leitor dominio.LeitorCadeia
			if inst {
				leitor = instantaneoConcorrente{&comSeladorConcorrente{LeitorCadeia: a.r, depois: depois}, a.r}
			} else {
				leitor = &comSeladorConcorrente{LeitorCadeia: semInstantaneo{a.r}, depois: depois}
			}
			res, err := auditoria.Verificar(context.Background(), segredo, leitor, dominio.CadeiaPermanente)
			if err != nil {
				t.Fatal(err)
			}
			if inst && (res.Quebra != nil || res.Situacao == auditoria.SituacaoQuebrada) {
				t.Errorf("a verificação deveria ver um estado único: %+v", res)
			}
			if !inst && (res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoCabecaDivergente) {
				t.Errorf("sem instantâneo a leitura é inconsistente (prova de que o teste detecta o defeito): %+v", res.Quebra)
			}
		})
	}
}

func TestDoisCortesEmExecucoesSeparadasMantemCadeiaIntegra(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	agora := time.Now().UTC()
	mes := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, time.UTC)
	m15, m14, m13 := mes.AddDate(0, -15, 0), mes.AddDate(0, -14, 0), mes.AddDate(0, -13, 0)
	if err := a.r.GarantirParticoes(ctx, []time.Time{m15, m14, m13}); err != nil {
		t.Fatal(err)
	}
	acessoEm := func(quando time.Time) func(int, *dominio.RegistroAuditoria) {
		return func(_ int, r *dominio.RegistroAuditoria) { r.Acao, r.OcorridoEm = dominio.AcaoAcesso, quando }
	}
	a.inserir(t, 2, acessoEm(m15.Add(time.Hour))) // seq 2, 3
	a.inserir(t, 1, acessoEm(m14.Add(time.Hour))) // seq 4
	a.inserir(t, 1, acessoEm(m13.Add(time.Hour))) // seq 5
	a.inserir(t, 1, acessoEm(agora))              // seq 6
	a.selar(t)
	a.inserir(t, 1, acessoEm(m14.Add(2*time.Hour))) // fim de mês selado depois: seq 7
	a.selar(t)

	ret := auditoria.NovaRetencao(a.motor, a.r, func(context.Context) (int, error) { return 12, nil }, nil)
	// 1º corte (um mês antes): m15 e m14 -> faixas [2,4] e [7,7].
	if err := ret.Executar(ctx, agora.AddDate(0, -1, 0)); err != nil {
		t.Fatal(err)
	}
	a.selar(t)
	// 2º corte, em outra execução: m13 -> faixa [5,5], adjacente a [2,4].
	if err := ret.Executar(ctx, agora); err != nil {
		t.Fatal(err)
	}
	a.selar(t)
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE acao = 'corte'`); n != 2 {
		t.Fatalf("cortes gravados = %d", n)
	}
	ac := a.verificar(t, dominio.CadeiaAcesso)
	if ac.Situacao != auditoria.SituacaoIntegra || len(ac.Cortes) != 2 || ac.Verificados != 2 || ac.Quebra != nil {
		t.Errorf("I-1 acesso: %+v", ac)
	}
	if perm := a.verificar(t, dominio.CadeiaPermanente); perm.Situacao != auditoria.SituacaoIntegra {
		t.Errorf("permanente: %+v", perm)
	}
}

func TestVerificacaoComSeladorEmParalelo(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	parar := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { // grava lotes
		defer wg.Done()
		for i := 0; i < 25; i++ {
			var regs []dominio.RegistroAuditoria
			for j := 0; j < 200; j++ {
				p, _, err := a.motor.PrepararComErro(dominio.RegistroAuditoria{Tela: "alunos", Acao: dominio.AcaoAlteracao, Entidade: "aluno", ValorNovo: map[string]any{"i": i, "j": j}})
				if err != nil {
					t.Error(err)
					return
				}
				regs = append(regs, p)
			}
			if err := a.r.InserirAuditoriaLote(ctx, regs); err != nil {
				t.Error(err)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	go func() { // sela sem parar
		defer wg.Done()
		for {
			select {
			case <-parar:
				return
			default:
				if err := a.sel.Passada(ctx); err != nil {
					t.Error(err)
					return
				}
			}
		}
	}()
	for i := 0; i < 20; i++ {
		res, err := auditoria.Verificar(ctx, segredo, a.r, dominio.CadeiaPermanente)
		if err != nil {
			t.Fatal(err)
		}
		if res.TotalOcorrencias != 0 || res.Situacao == auditoria.SituacaoQuebrada {
			t.Fatalf("I-2 quebra falsa na verificação %d: %+v", i, res)
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(parar)
	wg.Wait()
}

func TestSeladorFalhaFechadoSemCabecaOuComOutroSegredo(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	ctx := context.Background()
	if _, err := a.banco.Pool.Exec(ctx, `UPDATE auditoria_cadeia SET id_segredo = decode('0102030405060708', 'hex') WHERE cadeia = 'permanente'`); err != nil {
		t.Fatal(err)
	}
	a.inserir(t, 1, nil)
	if err := a.sel.Passada(ctx); !errors.Is(err, auditoria.ErrSegredoDiferente) {
		t.Errorf("M4 segredo diferente: %v", err)
	}
	if _, err := a.banco.Pool.Exec(ctx, `DELETE FROM auditoria_cadeia WHERE cadeia = 'permanente'`); err != nil {
		t.Fatal(err)
	}
	if err := a.sel.Passada(ctx); !errors.Is(err, auditoria.ErrCabecaAusente) {
		t.Errorf("M4 cabeça ausente: %v", err)
	}
	if n := contar(t, a, `SELECT count(*) FROM auditoria WHERE cadeia = 'permanente' AND selada_em IS NULL`); n != 1 {
		t.Errorf("nada deveria ser selado: pendentes = %d", n)
	}
}

func TestGeneseObrigatoriaNaSequencia1(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	cadeiaCom20(t, a)
	if res := a.verificar(t, dominio.CadeiaPermanente); res.GeneseEm == nil {
		t.Error("M5: a data da gênese deveria ser exposta")
	}
	a.adulterar(t, func(tx pgx.Tx) {
		exec(t, tx, `UPDATE auditoria SET acao = 'alteracao' WHERE cadeia = 'permanente' AND sequencia = 1`)
	})
	res := a.verificar(t, dominio.CadeiaPermanente)
	if res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoGeneseInvalida || res.Quebra.Sequencia != 1 {
		t.Errorf("M5: quebra = %+v", res.Quebra)
	}
}

func TestParticaoPermanenteApagadaDetectada(t *testing.T) {
	a := novoAmbiente(t, auditoria.ConfigFila{})
	ctx := context.Background()
	mes := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
	m14 := mes.AddDate(0, -14, 0)
	if err := a.r.GarantirParticoes(ctx, []time.Time{m14}); err != nil {
		t.Fatal(err)
	}
	a.inserir(t, 3, func(_ int, r *dominio.RegistroAuditoria) { r.OcorridoEm = m14.Add(time.Hour) })
	a.inserir(t, 2, nil)
	a.selar(t)
	a.adulterar(t, func(tx pgx.Tx) {
		exec(t, tx, fmt.Sprintf(`DROP TABLE %s`, pgx.Identifier{repositorio.NomeParticao(dominio.CadeiaPermanente, m14)}.Sanitize()))
	})
	res := a.verificar(t, dominio.CadeiaPermanente)
	if res.Quebra == nil || res.Quebra.Motivo != auditoria.MotivoSequenciaAusente || res.Quebra.Sequencia != 2 {
		t.Errorf("quebra = %+v", res.Quebra)
	}
}
