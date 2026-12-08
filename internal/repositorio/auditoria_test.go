package repositorio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/testebanco"
)

var segredoTeste = []byte("segredo-de-teste-do-repositorio-0123456789")

func idSegredoTeste() []byte { return []byte("id-segr1") }

// regAssinado monta um registro com origem completa e o assina como o motor faria.
func regAssinado(t testing.TB, mod func(*dominio.RegistroAuditoria)) dominio.RegistroAuditoria {
	t.Helper()
	reg := dominio.RegistroAuditoria{
		ID:         uuid.Must(uuid.NewV7()),
		Cadeia:     dominio.CadeiaPermanente,
		OcorridoEm: time.Now().UTC().Truncate(time.Microsecond),
		Tela:       "alunos",
		Acao:       dominio.AcaoAlteracao,
		Entidade:   "aluno",
	}
	if mod != nil {
		mod(&reg)
	}
	mac, err := auditoria.MACOrigem(segredoTeste, reg)
	if err != nil {
		t.Fatalf("assinar registro: %v", err)
	}
	reg.MACOrigem = mac
	return reg
}

func gravar(t testing.TB, r *repositorio.Repos, regs ...dominio.RegistroAuditoria) {
	t.Helper()
	for _, reg := range regs {
		if err := r.RegistrarAuditoria(context.Background(), reg); err != nil {
			t.Fatalf("registrar auditoria: %v", err)
		}
	}
}

// seladorTeste calcula o selo como o selador real o faria (a gênese e os legados não têm
// mac_origem e recebem um agora).
func seladorTeste(c dominio.Cadeia) func(dominio.CabecaCadeia, dominio.RegistroAuditoria) (dominio.Selo, error) {
	return func(cab dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error) {
		var novo []byte
		mac := reg.MACOrigem
		if len(mac) == 0 {
			m, err := auditoria.MACOrigem(segredoTeste, reg)
			if err != nil {
				return dominio.Selo{}, err
			}
			mac, novo = m, m
		}
		return dominio.Selo{MACOrigem: novo, Chave: chaveOuPanico(segredoTeste, c, cab.UltimaSequencia+1, mac, cab.UltimaChave)}, nil
	}
}

func selarTudo(t testing.TB, r *repositorio.Repos, c dominio.Cadeia) int {
	t.Helper()
	total := 0
	for {
		n, ok, err := r.SelarPendentes(context.Background(), c, 1000, idSegredoTeste(), time.Now(), seladorTeste(c))
		if err != nil || !ok {
			t.Fatalf("selar pendentes: n=%d ok=%v err=%v", n, ok, err)
		}
		total += n
		if n == 0 {
			return total
		}
	}
}

func percorrer(t testing.TB, r *repositorio.Repos, c dominio.Cadeia) []dominio.RegistroSelado {
	t.Helper()
	var out []dominio.RegistroSelado
	if err := r.PercorrerCadeia(context.Background(), c, func(s dominio.RegistroSelado) error {
		out = append(out, s)
		return nil
	}); err != nil {
		t.Fatalf("percorrer cadeia: %v", err)
	}
	return out
}

func novoUsuario(t testing.TB, banco *repositorio.Banco, nome string, ativo bool) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := banco.Pool.QueryRow(context.Background(),
		`INSERT INTO usuario (nome, email, senha_hash, perfil, ativo) VALUES ($1, $2, 'x', 'professor', $3) RETURNING id`,
		nome, strings.ToLower(strings.ReplaceAll(nome, " ", "."))+"@escola.br", ativo).Scan(&id)
	if err != nil {
		t.Fatalf("criar usuário: %v", err)
	}
	return id
}

func contagem(t testing.TB, banco *repositorio.Banco, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := banco.Pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("consulta %q: %v", sql, err)
	}
	return n
}

func ptr[T any](v T) *T { return &v }

func canonico(t testing.TB, v any) string {
	t.Helper()
	b, err := auditoria.JSONCanonico(v)
	if err != nil {
		t.Fatalf("canônico: %v", err)
	}
	return string(b)
}

func TestAuditoriaInsercaoELeituraDeTodasAsColunas(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	usu := novoUsuario(t, banco, "Helena Souza", true)
	disp, ent := uuid.New(), uuid.New()
	alunos := []uuid.UUID{uuid.New(), uuid.New()}

	reg := regAssinado(t, func(g *dominio.RegistroAuditoria) {
		g.UsuarioID, g.Dispositivo = &usu, &disp
		g.IP, g.Navegador = "10.0.0.15", "Mozilla/5.0 (Android) Chrome/131"
		g.Tela, g.Acao, g.Entidade, g.EntidadeID = "chamada.dia", dominio.AcaoAlteracao, "chamada", &ent
		g.AlunosIDs = alunos
		g.ValorAnterior = map[string]any{"situacao": "P"}
		g.ValorNovo = map[string]any{"situacao": "F", "nota": 7.5}
	})
	// Transacional, como o serviço faz.
	if err := banco.EmTransacao(ctx, func(tr *repositorio.Repos) error { return tr.RegistrarAuditoria(ctx, reg) }); err != nil {
		t.Fatal(err)
	}
	selarTudo(t, r, dominio.CadeiaPermanente)

	var achado *dominio.RegistroSelado
	for _, s := range percorrer(t, r, dominio.CadeiaPermanente) {
		if s.ID == reg.ID {
			s := s
			achado = &s
		}
	}
	if achado == nil {
		t.Fatal("registro não encontrado no percurso")
	}
	if achado.Cadeia != reg.Cadeia || !achado.OcorridoEm.Equal(reg.OcorridoEm) || *achado.UsuarioID != usu ||
		*achado.Dispositivo != disp || achado.IP != "10.0.0.15" || achado.Navegador != reg.Navegador ||
		achado.Tela != "chamada.dia" || achado.Acao != reg.Acao || achado.Entidade != "chamada" ||
		*achado.EntidadeID != ent {
		t.Errorf("colunas escalares divergentes: %+v", achado.RegistroAuditoria)
	}
	if len(achado.AlunosIDs) != 2 || achado.AlunosIDs[0] != alunos[0] || achado.AlunosIDs[1] != alunos[1] {
		t.Errorf("alunos_ids = %v", achado.AlunosIDs)
	}
	if canonico(t, achado.ValorAnterior) != canonico(t, reg.ValorAnterior) || canonico(t, achado.ValorNovo) != canonico(t, reg.ValorNovo) {
		t.Errorf("valores divergentes: %s / %s", achado.ValorAnterior, achado.ValorNovo)
	}
	if !bytes.Equal(achado.MACOrigem, reg.MACOrigem) || achado.Sequencia < 1 || len(achado.Chave) != 32 || achado.SeladaEm.IsZero() {
		t.Errorf("assinatura e selagem divergentes: seq=%d", achado.Sequencia)
	}

	d, err := r.ObterAuditoria(ctx, reg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.UsuarioNome != "Helena Souza" || !d.UsuarioAtivo || d.QuantidadeAlunos != 2 || !d.TemEstados || len(d.AlunosIDs) != 2 ||
		d.Sequencia == nil || *d.Sequencia != achado.Sequencia {
		t.Errorf("detalhe divergente: %+v", d)
	}
	if _, err := r.ObterAuditoria(ctx, uuid.New()); !errors.Is(err, dominio.ErrNaoEncontrado) {
		t.Errorf("id inexistente: %v, esperava ErrNaoEncontrado", err)
	}
}

func TestAuditoriaGravaNuloSemEstados(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	var mapaNil map[string]any
	var ptrNil *struct{ A int }
	casos := []struct {
		nome  string
		valor any
	}{
		{"nil", nil}, {"ponteiro tipado nil", ptrNil}, {"mapa nil", mapaNil},
		{"RawMessage nil", json.RawMessage(nil)}, {"RawMessage null", json.RawMessage("null")},
	}
	for _, c := range casos {
		reg := regAssinado(t, func(g *dominio.RegistroAuditoria) { g.ValorAnterior, g.ValorNovo = c.valor, c.valor })
		gravar(t, r, reg)
		if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE id = $1 AND valor_anterior IS NULL AND valor_novo IS NULL`, reg.ID); n != 1 {
			t.Errorf("%s: esperava SQL NULL nos dois valores", c.nome)
		}
		d, err := r.ObterAuditoria(context.Background(), reg.ID)
		if err != nil || d.TemEstados || d.ValorNovo != nil {
			t.Errorf("%s: detalhe %+v err=%v", c.nome, d, err)
		}
	}
}

func TestAuditoriaLoteCopy(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	usu := novoUsuario(t, banco, "Carlos Lima", true)
	var lote []dominio.RegistroAuditoria
	for i := 0; i < 300; i++ {
		i := i
		lote = append(lote, regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Cadeia, g.Acao, g.Tela, g.Entidade = dominio.CadeiaAcesso, dominio.AcaoAcesso, "alunos", "turma"
			g.UsuarioID, g.IP, g.Navegador = &usu, "192.168.0.7", "Firefox"
			g.EntidadeID = ptr(uuid.New())
			g.OcorridoEm = time.Now().UTC().Add(time.Duration(i) * time.Millisecond).Truncate(time.Microsecond)
			if i%2 == 0 {
				g.AlunosIDs = []uuid.UUID{uuid.New()}
			}
		}))
	}
	if err := r.InserirAuditoriaLote(ctx, lote); err != nil {
		t.Fatalf("lote: %v", err)
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE cadeia = 'acesso' AND acao = 'acesso'`); n != 300 {
		t.Errorf("gravados = %d, esperava 300", n)
	}
	// O que o COPY grava é idêntico ao do INSERT: o MAC confere depois da leitura.
	selarTudo(t, r, dominio.CadeiaAcesso)
	for _, s := range percorrer(t, r, dominio.CadeiaAcesso) {
		if s.Acao != dominio.AcaoAcesso {
			continue
		}
		mac, err := auditoria.MACOrigem(segredoTeste, s.RegistroAuditoria)
		if err != nil || !bytes.Equal(mac, s.MACOrigem) {
			t.Fatalf("MAC do registro %s não confere após COPY (err=%v)", s.ID, err)
		}
	}
	// Tudo ou nada: um registro recusado (ação fora do vocabulário) derruba o lote.
	ruim := append([]dominio.RegistroAuditoria{regAssinado(t, nil)}, regAssinado(t, func(g *dominio.RegistroAuditoria) { g.Acao = "inventada" }))
	antes := contagem(t, banco, `SELECT count(*) FROM auditoria`)
	if err := r.InserirAuditoriaLote(ctx, ruim); err == nil {
		t.Error("lote com ação inválida deveria falhar")
	}
	if depois := contagem(t, banco, `SELECT count(*) FROM auditoria`); depois != antes {
		t.Errorf("lote recusado gravou parcialmente: %d -> %d", antes, depois)
	}
	if err := r.InserirAuditoriaLote(ctx, nil); err != nil {
		t.Errorf("lote vazio: %v", err)
	}
}

func TestAuditoriaSelagemEmOrdemECabeca(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	base := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	// Inseridos fora de ordem de ocorrido_em.
	offsets := []int{5, 1, 4, 2, 3}
	var regs []dominio.RegistroAuditoria
	for _, o := range offsets {
		o := o
		reg := regAssinado(t, func(g *dominio.RegistroAuditoria) { g.OcorridoEm = base.Add(time.Duration(o) * time.Minute) })
		regs = append(regs, reg)
		gravar(t, r, reg)
	}
	if cab, err := r.LerCabeca(ctx, dominio.CadeiaPermanente); err != nil || cab != nil {
		t.Fatalf("cabeça antes da selagem = %v, %v; esperava nil", cab, err)
	}
	if n, antigo, err := r.ContarPendentes(ctx, dominio.CadeiaPermanente); err != nil || n != 6 || antigo == nil || !antigo.Equal(base.Add(time.Minute)) {
		t.Errorf("pendentes = %d, mais antigo %v, err %v", n, antigo, err)
	}

	n, ok, err := r.SelarPendentes(ctx, dominio.CadeiaPermanente, 3, idSegredoTeste(), time.Now(), seladorTeste(dominio.CadeiaPermanente))
	if err != nil || !ok || n != 3 {
		t.Fatalf("primeira passada: n=%d ok=%v err=%v", n, ok, err)
	}
	cab, err := r.LerCabeca(ctx, dominio.CadeiaPermanente)
	if err != nil || cab == nil || cab.UltimaSequencia != 3 || !bytes.Equal(cab.IDSegredo, idSegredoTeste()) {
		t.Fatalf("cabeça após 3 selos = %+v, %v", cab, err)
	}
	selarTudo(t, r, dominio.CadeiaPermanente)

	sel := percorrer(t, r, dominio.CadeiaPermanente)
	if len(sel) != 6 {
		t.Fatalf("selados = %d, esperava 6 (gênese e 5)", len(sel))
	}
	// A gênese vem primeiro; os demais seguem por ocorrido_em, e não pela ordem de inserção.
	if sel[0].Acao != dominio.AcaoGenese || sel[0].Sequencia != 1 {
		t.Errorf("primeiro selado = %s seq %d, esperava a gênese nº 1", sel[0].Acao, sel[0].Sequencia)
	}
	var anteriorChave []byte
	for i, s := range sel {
		if s.Sequencia != int64(i+1) {
			t.Errorf("posição %d tem sequência %d", i, s.Sequencia)
		}
		if i > 1 && !s.OcorridoEm.After(sel[i-1].OcorridoEm) {
			t.Errorf("sequência %d fora da ordem de ocorrido_em", s.Sequencia)
		}
		if esperada := chaveOuPanico(segredoTeste, dominio.CadeiaPermanente, s.Sequencia, s.MACOrigem, anteriorChave); !bytes.Equal(esperada, s.Chave) {
			t.Errorf("chave da sequência %d não encadeia", s.Sequencia)
		}
		anteriorChave = s.Chave
	}
	cab, _ = r.LerCabeca(ctx, dominio.CadeiaPermanente)
	if cab.UltimaSequencia != 6 || !bytes.Equal(cab.UltimaChave, sel[5].Chave) {
		t.Errorf("cabeça final = %d", cab.UltimaSequencia)
	}
	if n, _, _ := r.ContarPendentes(ctx, dominio.CadeiaPermanente); n != 0 {
		t.Errorf("ainda há %d pendentes", n)
	}
	// A cadeia de acesso tem a sua própria sequência, independente.
	selarTudo(t, r, dominio.CadeiaAcesso)
	if cab, _ := r.LerCabeca(ctx, dominio.CadeiaAcesso); cab == nil || cab.UltimaSequencia != 1 {
		t.Errorf("cabeça de acesso = %+v", cab)
	}
	// Uma falha no cálculo desfaz a passada inteira.
	gravar(t, r, regAssinado(t, nil), regAssinado(t, nil))
	falha := errors.New("falha de cálculo")
	chamadas := 0
	_, _, err = r.SelarPendentes(ctx, dominio.CadeiaPermanente, 10, idSegredoTeste(), time.Now(),
		func(cab dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error) {
			chamadas++
			if chamadas == 2 {
				return dominio.Selo{}, falha
			}
			return seladorTeste(dominio.CadeiaPermanente)(cab, reg)
		})
	if !errors.Is(err, falha) {
		t.Fatalf("erro = %v, esperava a falha de cálculo", err)
	}
	if cab, _ := r.LerCabeca(ctx, dominio.CadeiaPermanente); cab.UltimaSequencia != 6 {
		t.Errorf("a passada com falha avançou a cabeça para %d", cab.UltimaSequencia)
	}
	if n, _, _ := r.ContarPendentes(ctx, dominio.CadeiaPermanente); n != 2 {
		t.Errorf("pendentes após a falha = %d, esperava 2", n)
	}
	_ = regs
}

func TestAuditoriaSeladorUnicoComTrava(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		gravar(t, r, regAssinado(t, nil))
	}
	dentro, libera := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	var nA int
	var okA bool
	var errA error
	wg.Add(1)
	go func() {
		defer wg.Done()
		primeiro := true
		nA, okA, errA = r.SelarPendentes(ctx, dominio.CadeiaPermanente, 1000, idSegredoTeste(), time.Now(),
			func(cab dominio.CabecaCadeia, reg dominio.RegistroAuditoria) (dominio.Selo, error) {
				if primeiro {
					primeiro = false
					close(dentro)
					<-libera // segura a trava enquanto o outro selador tenta
				}
				return seladorTeste(dominio.CadeiaPermanente)(cab, reg)
			})
	}()
	<-dentro
	nB, okB, errB := r.SelarPendentes(ctx, dominio.CadeiaPermanente, 1000, idSegredoTeste(), time.Now(), seladorTeste(dominio.CadeiaPermanente))
	if errB != nil || okB || nB != 0 {
		t.Errorf("segundo selador: n=%d ok=%v err=%v; esperava pular (sem trava)", nB, okB, errB)
	}
	// O corte também respeita a mesma trava.
	res, err := r.CortarParticoesAcesso(ctx, time.Now(), func(dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		return dominio.RegistroAuditoria{}, errors.New("não deveria ser chamado")
	})
	if err != nil || !res.OcupadoOuAdiado {
		t.Errorf("corte com a trava ocupada: %+v err=%v", res, err)
	}
	close(libera)
	wg.Wait()
	if errA != nil || !okA || nA != 21 {
		t.Fatalf("primeiro selador: n=%d ok=%v err=%v", nA, okA, errA)
	}
	sel := percorrer(t, r, dominio.CadeiaPermanente)
	for i, s := range sel {
		if s.Sequencia != int64(i+1) {
			t.Fatalf("sequência duplicada ou com buraco na posição %d: %d", i, s.Sequencia)
		}
	}
	// Dois seladores concorrentes sobre muitos pendentes: nenhuma sequência duplicada.
	for i := 0; i < 500; i++ {
		gravar(t, r, regAssinado(t, nil))
	}
	var g sync.WaitGroup
	for k := 0; k < 4; k++ {
		g.Add(1)
		go func() {
			defer g.Done()
			for j := 0; j < 5; j++ {
				if _, _, err := r.SelarPendentes(ctx, dominio.CadeiaPermanente, 100, idSegredoTeste(), time.Now(), seladorTeste(dominio.CadeiaPermanente)); err != nil {
					t.Errorf("selar concorrente: %v", err)
				}
			}
		}()
	}
	g.Wait()
	selarTudo(t, r, dominio.CadeiaPermanente)
	sel = percorrer(t, r, dominio.CadeiaPermanente)
	if len(sel) != 521 {
		t.Fatalf("selados = %d, esperava 521", len(sel))
	}
	for i, s := range sel {
		if s.Sequencia != int64(i+1) {
			t.Fatalf("sequência duplicada ou com buraco na posição %d: %d", i, s.Sequencia)
		}
	}
}

func TestAuditoriaPercursoEmOrdemDeSequencia(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	var lote []dominio.RegistroAuditoria
	for i := 0; i < 2500; i++ {
		i := i
		lote = append(lote, regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Cadeia, g.Acao, g.Tela = dominio.CadeiaAcesso, dominio.AcaoAcesso, "alunos"
			g.OcorridoEm = time.Now().UTC().Add(-time.Duration(i) * time.Second).Truncate(time.Microsecond)
		}))
	}
	if err := r.InserirAuditoriaLote(ctx, lote); err != nil {
		t.Fatal(err)
	}
	selarTudo(t, r, dominio.CadeiaAcesso)
	var anterior int64
	var n int
	err := r.PercorrerCadeia(ctx, dominio.CadeiaAcesso, func(s dominio.RegistroSelado) error {
		if s.Sequencia <= anterior {
			return fmt.Errorf("sequência %d depois de %d", s.Sequencia, anterior)
		}
		anterior = s.Sequencia
		n++
		return nil
	})
	if err != nil || n != 2501 {
		t.Fatalf("percurso: n=%d err=%v", n, err)
	}
	// Interrupção pelo chamador devolve o erro dele e libera a conexão.
	parar := errors.New("parar")
	if err := r.PercorrerCadeia(ctx, dominio.CadeiaAcesso, func(dominio.RegistroSelado) error { return parar }); !errors.Is(err, parar) {
		t.Errorf("erro do chamador = %v", err)
	}
	// Registros sem selo não entram no percurso.
	gravar(t, r, regAssinado(t, func(g *dominio.RegistroAuditoria) { g.Cadeia, g.Acao = dominio.CadeiaAcesso, dominio.AcaoAcesso }))
	n = 0
	_ = r.PercorrerCadeia(ctx, dominio.CadeiaAcesso, func(dominio.RegistroSelado) error { n++; return nil })
	if n != 2501 {
		t.Errorf("percurso incluiu registro sem selo: %d", n)
	}
}

func TestAuditoriaListagemFiltrosEPaginacao(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	u1 := novoUsuario(t, banco, "Ana Prado", true)
	u2 := novoUsuario(t, banco, "Bruno Reis", false)
	d1, d2 := uuid.New(), uuid.New()
	aluno, turma := uuid.New(), uuid.New()
	base := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	_ = r.GarantirParticoes(ctx, []time.Time{base})

	var ids []uuid.UUID
	for i := 0; i < 30; i++ {
		i := i
		reg := regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.OcorridoEm = base.Add(time.Duration(i) * time.Minute)
			g.Tela, g.Acao, g.Entidade = "chamada.dia", dominio.AcaoAlteracao, "chamada"
			g.UsuarioID, g.Dispositivo = &u1, &d1
			g.ValorNovo = map[string]int{"i": i}
			if i%3 == 0 {
				g.UsuarioID, g.Dispositivo = &u2, &d2
				g.Tela, g.Acao = "alunos", dominio.AcaoCadastro
			}
			if i%5 == 0 {
				g.AlunosIDs = []uuid.UUID{aluno}
			}
			if i == 7 {
				g.Entidade, g.EntidadeID = "turma", &turma
			}
			if i == 8 { // aluno achado pela entidade, e não por alunos_ids
				g.Entidade, g.EntidadeID = "aluno", &aluno
			}
		})
		ids = append(ids, reg.ID)
		gravar(t, r, reg)
	}
	filtro := func(f dominio.FiltroAuditoria) (int, []dominio.LinhaAuditoria) {
		linhas, total, err := r.ListarAuditoria(ctx, f, 1, 100)
		if err != nil {
			t.Fatalf("listar: %v", err)
		}
		return total, linhas
	}
	de := base.Add(-time.Hour)
	tabela := []struct {
		nome string
		f    dominio.FiltroAuditoria
		quer int
	}{
		{"CT-sem filtro além do período", dominio.FiltroAuditoria{De: de, Ate: base.Add(24 * time.Hour)}, 30},
		{"período exclui os anteriores", dominio.FiltroAuditoria{De: base.Add(10 * time.Minute), Ate: base.Add(20 * time.Minute)}, 10},
		{"ate é exclusivo", dominio.FiltroAuditoria{De: base, Ate: base}, 0},
		{"usuário", dominio.FiltroAuditoria{De: de, UsuarioID: &u2}, 10},
		{"tela", dominio.FiltroAuditoria{De: de, Tela: "alunos"}, 10},
		{"ação", dominio.FiltroAuditoria{De: de, Acao: dominio.AcaoAlteracao}, 20},
		{"entidade", dominio.FiltroAuditoria{De: de, Entidade: "turma"}, 1},
		{"entidade id", dominio.FiltroAuditoria{De: de, EntidadeID: &turma}, 1},
		{"aluno por alunos_ids ou entidade", dominio.FiltroAuditoria{De: de, AlunoID: &aluno}, 7},
		{"dispositivo", dominio.FiltroAuditoria{De: de, Dispositivo: &d1}, 20},
		{"combinados", dominio.FiltroAuditoria{De: de, UsuarioID: &u1, AlunoID: &aluno, Acao: dominio.AcaoAlteracao}, 5},
		{"sem resultado", dominio.FiltroAuditoria{De: de, Tela: "boletim"}, 0},
	}
	for _, c := range tabela {
		t.Run(c.nome, func(t *testing.T) {
			total, linhas := filtro(c.f)
			if total != c.quer || len(linhas) != c.quer {
				t.Errorf("total=%d linhas=%d, esperava %d", total, len(linhas), c.quer)
			}
		})
	}

	// Ordem e paginação: do mais novo ao mais antigo; páginas disjuntas e completas.
	f := dominio.FiltroAuditoria{De: de, Ate: base.Add(24 * time.Hour)}
	var vistos []uuid.UUID
	for p, esperado := 1, []int{10, 10, 10, 0}; p <= 4; p++ {
		linhas, total, err := r.ListarAuditoria(ctx, f, p, 10)
		if err != nil || total != 30 || len(linhas) != esperado[p-1] {
			t.Fatalf("página %d: total=%d linhas=%d err=%v", p, total, len(linhas), err)
		}
		for _, l := range linhas {
			vistos = append(vistos, l.ID)
		}
	}
	for i, id := range vistos {
		if id != ids[29-i] {
			t.Fatalf("posição %d fora de ordem decrescente de ocorrido_em", i)
		}
	}
	linhas, _, _ := r.ListarAuditoria(ctx, f, 1, 100)
	for _, l := range linhas {
		switch *l.UsuarioID {
		case u1:
			if l.UsuarioNome != "Ana Prado" || !l.UsuarioAtivo {
				t.Errorf("usuário 1: %+v", l)
			}
		case u2:
			if l.UsuarioNome != "Bruno Reis" || l.UsuarioAtivo {
				t.Errorf("usuário desativado deveria vir marcado: %+v", l)
			}
		}
		if !l.TemEstados || l.ValorNovo != nil || l.AlunosIDs != nil || l.Sequencia != nil {
			t.Errorf("listagem não traz valores nem selo antes da selagem: %+v", l)
		}
	}
	// Exportação: mesma ordem, com valores e ids de alunos.
	var exportados []dominio.LinhaAuditoria
	if err := r.ExportarAuditoria(ctx, filtroSoAluno(de, aluno), func(l dominio.LinhaAuditoria) error {
		exportados = append(exportados, l)
		return nil
	}); err != nil || len(exportados) != 7 {
		t.Fatalf("exportar: n=%d err=%v", len(exportados), err)
	}
	if exportados[0].ValorNovo == nil {
		t.Error("exportação deveria trazer os valores")
	}
}

func filtroSoAluno(de time.Time, aluno uuid.UUID) dominio.FiltroAuditoria {
	return dominio.FiltroAuditoria{De: de, AlunoID: &aluno}
}

func existeTabela(t testing.TB, banco *repositorio.Banco, nome string) bool {
	t.Helper()
	return contagem(t, banco, `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename = $1`, nome) == 1
}

func TestAuditoriaParticoesSobDemandaEMovimentoDaPadrao(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	longe := time.Now().UTC().AddDate(0, 8, 0)
	mes := repositorio.InicioDoMes(longe)

	// Sem partição, o registro cai na padrão.
	reg := regAssinado(t, func(g *dominio.RegistroAuditoria) { g.OcorridoEm = mes.Add(36 * time.Hour).Truncate(time.Microsecond) })
	gravar(t, r, reg)
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria_permanente_padrao WHERE id = $1`, reg.ID); n != 1 {
		t.Fatalf("o registro deveria estar na partição padrão")
	}
	if n, err := r.ContarNaParticaoPadrao(ctx, dominio.CadeiaPermanente); err != nil || n != 1 {
		t.Errorf("ContarNaParticaoPadrao = %d, %v", n, err)
	}
	if n, _ := r.ContarNaParticaoPadrao(ctx, dominio.CadeiaAcesso); n != 0 {
		t.Errorf("padrão de acesso = %d", n)
	}
	// E um registro de outro mês que continua na padrão depois do movimento.
	outro := regAssinado(t, func(g *dominio.RegistroAuditoria) {
		g.OcorridoEm = mes.AddDate(0, 3, 5).Truncate(time.Microsecond)
	})
	gravar(t, r, outro)

	// Sela o registro da padrão: a selagem tem de sobreviver ao movimento.
	selarTudo(t, r, dominio.CadeiaPermanente)
	antes := percorrer(t, r, dominio.CadeiaPermanente)

	if err := r.GarantirParticoes(ctx, []time.Time{longe, longe.Add(time.Hour)}); err != nil {
		t.Fatalf("garantir partições (com movimento): %v", err)
	}
	nome := repositorio.NomeParticao(dominio.CadeiaPermanente, mes)
	if !existeTabela(t, banco, nome) || !existeTabela(t, banco, repositorio.NomeParticao(dominio.CadeiaAcesso, mes)) {
		t.Fatal("partições do mês não foram criadas nas duas cadeias")
	}
	if n := contagem(t, banco, fmt.Sprintf(`SELECT count(*) FROM %s WHERE id = $1`, nome), reg.ID); n != 1 {
		t.Error("o registro não foi movido para a partição nova")
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria_permanente_padrao WHERE id = $1`, reg.ID); n != 0 {
		t.Error("o registro continua na padrão")
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria_permanente_padrao WHERE id = $1`, outro.ID); n != 1 {
		t.Error("o registro de outro mês deveria permanecer na padrão")
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE cadeia = 'permanente'`); n != len(antes) {
		t.Errorf("total de registros mudou: %d -> %d", len(antes), n)
	}
	depois := percorrer(t, r, dominio.CadeiaPermanente)
	for i := range antes {
		if antes[i].ID != depois[i].ID || antes[i].Sequencia != depois[i].Sequencia || !bytes.Equal(antes[i].Chave, depois[i].Chave) ||
			!bytes.Equal(antes[i].MACOrigem, depois[i].MACOrigem) {
			t.Fatalf("selagem alterada pelo movimento na posição %d", i)
		}
	}
	// Idempotente, e a nova padrão continua protegida contra TRUNCATE e DELETE.
	if err := r.GarantirParticoes(ctx, []time.Time{longe}); err != nil {
		t.Fatalf("segunda chamada: %v", err)
	}
	// O gatilho de TRUNCATE existe na folha nova e na padrão recriada.
	for _, tb := range []string{nome, "auditoria_permanente_padrao", repositorio.NomeParticao(dominio.CadeiaAcesso, mes)} {
		if _, err := banco.Pool.Exec(ctx, `TRUNCATE `+tb); err == nil {
			t.Errorf("TRUNCATE em %s deveria ser recusado", tb)
		}
	}
	if _, err := banco.Pool.Exec(ctx, `DELETE FROM `+nome); err == nil {
		t.Error("DELETE na folha nova deveria ser recusado")
	}
	if n := contagem(t, banco, `SELECT count(*) FROM pg_trigger WHERE tgrelid = $1::regclass AND tgname = 'tg_auditoria_sem_truncate'`, nome); n != 1 {
		t.Errorf("gatilho de truncate ausente na folha nova")
	}
	// Um registro novo do mês vai direto para a folha.
	novo := regAssinado(t, func(g *dominio.RegistroAuditoria) { g.OcorridoEm = mes.Add(72 * time.Hour).Truncate(time.Microsecond) })
	gravar(t, r, novo)
	if n := contagem(t, banco, fmt.Sprintf(`SELECT count(*) FROM %s WHERE id = $1`, nome), novo.ID); n != 1 {
		t.Error("registro novo não foi para a partição mensal")
	}
}

func TestAuditoriaCorteRetencaoDeAcesso(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	agora := time.Now().UTC()
	mesAtual := repositorio.InicioDoMes(agora)
	limite := mesAtual.AddDate(0, -12, 0)
	m14, m13 := mesAtual.AddDate(0, -14, 0), mesAtual.AddDate(0, -13, 0)
	m11 := mesAtual.AddDate(0, -11, 0) // dentro da retenção
	if err := r.GarantirParticoes(ctx, []time.Time{m14, m13, m11}); err != nil {
		t.Fatal(err)
	}
	acesso := func(quando time.Time) dominio.RegistroAuditoria {
		return regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Cadeia, g.Acao, g.OcorridoEm = dominio.CadeiaAcesso, dominio.AcaoAcesso, quando.Truncate(time.Microsecond)
		})
	}
	// Registro de fim de mês selado DEPOIS de um do mês seguinte (a sequência não segue o mês).
	fimM14 := acesso(m13.Add(-time.Minute))
	iniM13 := acesso(m13.Add(time.Minute))
	gravar(t, r, iniM13, acesso(m14.Add(time.Hour)))
	selarTudo(t, r, dominio.CadeiaAcesso) // genese(1), m14(2), iniM13(3)
	gravar(t, r, fimM14, acesso(m11.Add(time.Hour)))
	selarTudo(t, r, dominio.CadeiaAcesso) // fimM14(4), m11(5): faixas das vencidas = [2,4]

	// Registro sem selo numa partição vencida adia o corte.
	pendente := acesso(m14.Add(2 * time.Hour))
	gravar(t, r, pendente)
	chamado := false
	res, err := r.CortarParticoesAcesso(ctx, limite, func(dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		chamado = true
		return dominio.RegistroAuditoria{}, nil
	})
	if err != nil || !res.OcupadoOuAdiado || chamado {
		t.Fatalf("corte com pendente: %+v chamado=%v err=%v", res, chamado, err)
	}
	selarTudo(t, r, dominio.CadeiaAcesso) // pendente(6)

	// Falha ao montar o registro desfaz tudo.
	_, err = r.CortarParticoesAcesso(ctx, limite, func(dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		return dominio.RegistroAuditoria{}, errors.New("falhou")
	})
	if err == nil || !existeTabela(t, banco, repositorio.NomeParticao(dominio.CadeiaAcesso, m14)) {
		t.Fatalf("a falha deveria preservar as partições: err=%v", err)
	}
	// Registro de corte que não é da cadeia permanente é recusado.
	_, err = r.CortarParticoesAcesso(ctx, limite, func(dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		return regAssinado(t, nil), nil
	})
	if err == nil {
		t.Error("registro de corte inválido deveria ser recusado")
	}

	var info dominio.InfoCorte
	res, err = r.CortarParticoesAcesso(ctx, limite, func(i dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		info = i
		return regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Tela, g.Acao, g.Entidade = "sistema", dominio.AcaoCorte, ""
			g.ValorNovo = map[string]any{"cadeia": "acesso", "particoes": i.Particoes, "quantidade": i.Quantidade}
		}), nil
	})
	if err != nil || res.OcupadoOuAdiado || res.Info == nil {
		t.Fatalf("corte: %+v err=%v", res, err)
	}
	wantPart := []string{repositorio.NomeParticao(dominio.CadeiaAcesso, m14), repositorio.NomeParticao(dominio.CadeiaAcesso, m13)}
	if fmt.Sprint(info.Particoes) != fmt.Sprint(wantPart) || info.Quantidade != 4 {
		t.Errorf("info = %+v", info)
	}
	// Sequências removidas: 2, 3, 4 e 6 (o pendente selado depois): duas faixas.
	if len(info.Faixas) != 2 || info.Faixas[0].De != 2 || info.Faixas[0].Ate != 4 || info.Faixas[0].Quantidade != 3 ||
		info.Faixas[1].De != 6 || info.Faixas[1].Ate != 6 {
		t.Errorf("faixas = %+v", info.Faixas)
	}
	sel := percorrer(t, r, dominio.CadeiaAcesso)
	var ultimaFaixa dominio.FaixaSequencia
	for _, f := range info.Faixas {
		ultimaFaixa = f
	}
	if len(sel) != 2 || sel[0].Sequencia != 1 || sel[1].Sequencia != 5 || len(ultimaFaixa.ChaveFinal) != 32 {
		t.Errorf("restaram %d registros de acesso (esperava a gênese e o do mês dentro da retenção)", len(sel))
	}
	for _, p := range wantPart {
		if existeTabela(t, banco, p) {
			t.Errorf("partição %s não foi descartada", p)
		}
	}
	if !existeTabela(t, banco, repositorio.NomeParticao(dominio.CadeiaAcesso, m11)) {
		t.Error("a partição dentro da retenção não pode ser descartada")
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE cadeia = 'permanente' AND acao = 'corte' AND tela = 'sistema'`); n != 1 {
		t.Errorf("registro de corte na cadeia permanente = %d", n)
	}
	// O corte, selado, aparece em ListarCortes.
	selarTudo(t, r, dominio.CadeiaPermanente)
	cortes, err := r.ListarCortes(ctx)
	if err != nil || len(cortes) != 1 || cortes[0].Acao != dominio.AcaoCorte {
		t.Errorf("ListarCortes = %d, %v", len(cortes), err)
	}
	// Nada mais vencido: nada a fazer.
	res, err = r.CortarParticoesAcesso(ctx, limite, func(dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		t.Error("não havia o que cortar")
		return dominio.RegistroAuditoria{}, nil
	})
	if err != nil || res.Info != nil || res.OcupadoOuAdiado {
		t.Errorf("segundo corte: %+v err=%v", res, err)
	}
	// A cadeia permanente nunca é cortada, mesmo com a partição vencida.
	if !existeTabela(t, banco, repositorio.NomeParticao(dominio.CadeiaPermanente, mesAtual)) {
		t.Error("partição permanente sumiu")
	}
}

func TestResumoLegadoConfereComAGenese(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	n, resumo, err := r.ResumoLegado(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("resumo vazio: %d %v", n, err)
	}
	var daGenese string
	if err := banco.Pool.QueryRow(context.Background(),
		`SELECT valor_novo->'legado'->>'resumo' FROM auditoria WHERE cadeia = 'permanente' AND acao = 'genese'`).Scan(&daGenese); err != nil {
		t.Fatal(err)
	}
	if resumo != daGenese {
		t.Errorf("resumo %s != gênese %s", resumo, daGenese)
	}
}

// TestCanonicoJSONBIdempotente: o jsonb reordena chaves e remove espaços, mas o JSON canônico
// do valor lido tem de ser, byte a byte, o do valor original (contrato 7.1).
func TestCanonicoJSONBIdempotente(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	var ptrNil *map[string]any
	casos := []struct {
		nome  string
		valor any
	}{
		{"acentos", map[string]any{"nome": "João da Conceição", "obs": "ação — ótima ❤"}},
		{"decimais", map[string]any{"nota": 7.4, "media": 5.5, "pequeno": 0.000001, "grande": 1e21, "neg": -3.25, "inteiro": 10, "zero": 0.0}},
		{"listas", []any{1, "dois", 3.5, nil, true, []any{}, map[string]any{}}},
		{"aninhado", map[string]any{"z": map[string]any{"b": []any{map[string]any{"y": 1, "x": 2}}, "a": nil}, "a": false}},
		{"escapes", map[string]any{"q": "aspas \" e barra \\ e quebra\n e tab\t e <html> & \u0001"}},
		{"chaves fora de ordem", map[string]any{"b": 1, "a": 2, "B": 3, "é": 4, "10": 5, "9": 6}},
		{"texto vazio e unicode", map[string]any{"": "", "emoji": "\U0001F600", "sep": " "}},
		{"struct", struct {
			Nota float64 `json:"nota"`
			Tag  string  `json:"tag"`
		}{6.75, "ok"}},
		{"nil", nil},
		{"ponteiro nil", ptrNil},
		{"RawMessage nil", json.RawMessage(nil)},
		{"RawMessage com espaços", json.RawMessage(`{ "b" : 1.50 ,  "a" : [ 1 , 2 ] }`)},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			reg := regAssinado(t, func(g *dominio.RegistroAuditoria) { g.ValorAnterior, g.ValorNovo = c.valor, c.valor })
			gravar(t, r, reg)
			d, err := r.ObterAuditoria(context.Background(), reg.ID)
			if err != nil {
				t.Fatal(err)
			}
			original, err := auditoria.JSONCanonico(c.valor)
			if err != nil {
				t.Fatal(err)
			}
			for nome, lido := range map[string]json.RawMessage{"valor_anterior": d.ValorAnterior, "valor_novo": d.ValorNovo} {
				volta, err := auditoria.JSONCanonico(lido)
				if err != nil {
					t.Fatalf("%s: %v", nome, err)
				}
				if !bytes.Equal(original, volta) {
					t.Errorf("%s: canônico original %s != lido %s", nome, original, volta)
				}
			}
		})
	}
}

// TestMACIdaEVoltaPeloBanco: o MAC recalculado sobre o registro lido do banco é igual ao
// calculado antes de gravar, inclusive nos casos delicados de IP, ordem de alunos e valores.
func TestMACIdaEVoltaPeloBanco(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	usu := novoUsuario(t, banco, "Rita Alves", true)
	a, b, c := uuid.MustParse("ffffffff-0000-4000-8000-000000000001"), uuid.MustParse("00000000-0000-4000-8000-000000000002"), uuid.MustParse("7a000000-0000-4000-8000-000000000003")
	casos := []struct {
		nome string
		mod  func(*dominio.RegistroAuditoria)
	}{
		{"mínimo", func(g *dominio.RegistroAuditoria) {}},
		{"ipv4", func(g *dominio.RegistroAuditoria) { g.IP = "192.168.10.200" }},
		{"ipv6", func(g *dominio.RegistroAuditoria) { g.IP = "2001:db8::1" }},
		{"ipv6 com zona", func(g *dominio.RegistroAuditoria) { g.IP = "fe80::1%eth0" }},
		{"ipv4 mapeado em ipv6", func(g *dominio.RegistroAuditoria) { g.IP = "::ffff:10.1.2.3" }},
		{"alunos fora de ordem", func(g *dominio.RegistroAuditoria) { g.AlunosIDs = []uuid.UUID{a, b, c} }},
		{"navegador e entidade com acentos", func(g *dominio.RegistroAuditoria) {
			g.Navegador, g.Entidade = "Navegador “ação” ç", "avaliação"
		}},
		{"valores aninhados e decimais", func(g *dominio.RegistroAuditoria) {
			g.ValorAnterior = map[string]any{"b": []any{1.5, "x"}, "a": nil}
			g.ValorNovo = map[string]any{"nota": 7.4}
		}},
		{"valores nil com tipo", func(g *dominio.RegistroAuditoria) {
			g.ValorAnterior, g.ValorNovo = json.RawMessage(nil), (*map[string]any)(nil)
		}},
		{"tudo preenchido", func(g *dominio.RegistroAuditoria) {
			g.UsuarioID, g.Dispositivo, g.EntidadeID = &usu, ptr(uuid.New()), ptr(uuid.New())
			g.IP, g.Navegador = "172.16.0.9", "UA"
			g.AlunosIDs = []uuid.UUID{c, a}
			g.ValorNovo = map[string]any{"k": "v"}
		}},
		{"cadeia de acesso", func(g *dominio.RegistroAuditoria) {
			g.Cadeia, g.Acao, g.Tela = dominio.CadeiaAcesso, dominio.AcaoAcesso, "painel"
		}},
	}
	var feitos []dominio.RegistroAuditoria
	for _, cs := range casos {
		reg := regAssinado(t, cs.mod)
		gravar(t, r, reg)
		feitos = append(feitos, reg)
	}
	selarTudo(t, r, dominio.CadeiaPermanente)
	selarTudo(t, r, dominio.CadeiaAcesso)
	lidos := map[uuid.UUID]dominio.RegistroSelado{}
	for _, cad := range []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso} {
		for _, s := range percorrer(t, r, cad) {
			lidos[s.ID] = s
		}
	}
	for i, reg := range feitos {
		t.Run(casos[i].nome, func(t *testing.T) {
			lido, ok := lidos[reg.ID]
			if !ok {
				t.Fatal("registro não lido")
			}
			recalculado, err := auditoria.MACOrigem(segredoTeste, lido.RegistroAuditoria)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(recalculado, reg.MACOrigem) || !bytes.Equal(lido.MACOrigem, reg.MACOrigem) {
				t.Errorf("MAC mudou na ida e volta (ip lido %q)", lido.IP)
			}
			if strings.Contains(lido.IP, "/") {
				t.Errorf("IP lido com máscara: %q", lido.IP)
			}
		})
	}
}

func TestAuditoriaListagemTetoDePagina(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	var lote []dominio.RegistroAuditoria
	for i := 0; i < 130; i++ {
		lote = append(lote, regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Cadeia, g.Acao, g.Tela = dominio.CadeiaAcesso, dominio.AcaoAcesso, "alunos"
		}))
	}
	if err := r.InserirAuditoriaLote(context.Background(), lote); err != nil {
		t.Fatal(err)
	}
	f := dominio.FiltroAuditoria{Tela: "alunos"}
	for _, c := range []struct{ pedido, quer int }{{500, 100}, {100, 100}, {0, 25}, {-3, 25}, {10, 10}} {
		linhas, total, err := r.ListarAuditoria(context.Background(), f, 1, c.pedido)
		if err != nil || total != 130 || len(linhas) != c.quer {
			t.Errorf("tamanho %d: linhas=%d total=%d err=%v, esperava %d linhas", c.pedido, len(linhas), total, err, c.quer)
		}
	}
}

func TestAuditoriaCorteAdiadoPorLockTimeout(t *testing.T) {
	banco := testebanco.Novo(t)
	r := banco.Repos()
	ctx := context.Background()
	mesAtual := repositorio.InicioDoMes(time.Now().UTC())
	limite := mesAtual.AddDate(0, -12, 0)
	m14 := mesAtual.AddDate(0, -14, 0)
	if err := r.GarantirParticoes(ctx, []time.Time{m14}); err != nil {
		t.Fatal(err)
	}
	gravar(t, r, regAssinado(t, func(g *dominio.RegistroAuditoria) {
		g.Cadeia, g.Acao, g.OcorridoEm = dominio.CadeiaAcesso, dominio.AcaoAcesso, m14.Add(time.Hour)
	}))
	selarTudo(t, r, dominio.CadeiaAcesso)
	part := repositorio.NomeParticao(dominio.CadeiaAcesso, m14)

	anterior := repositorio.PrazoLockCorte
	repositorio.PrazoLockCorte = 300 * time.Millisecond
	defer func() { repositorio.PrazoLockCorte = anterior }()

	// Outra conexão segura um lock na partição vencida.
	tx, err := banco.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `LOCK TABLE `+part+` IN ACCESS SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	montar := func(i dominio.InfoCorte) (dominio.RegistroAuditoria, error) {
		return regAssinado(t, func(g *dominio.RegistroAuditoria) {
			g.Tela, g.Acao, g.Entidade = "sistema", dominio.AcaoCorte, ""
			g.ValorNovo = map[string]any{"quantidade": i.Quantidade}
		}), nil
	}
	inicio := time.Now()
	res, err := r.CortarParticoesAcesso(ctx, limite, montar)
	if err != nil || !res.OcupadoOuAdiado || res.Info != nil {
		t.Fatalf("corte com lock alheio: %+v err=%v; esperava adiamento sem erro", res, err)
	}
	if time.Since(inicio) > 5*time.Second {
		t.Errorf("o corte esperou demais: %v", time.Since(inicio))
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE acao = 'corte'`); n != 0 {
		t.Errorf("registro de corte gravado apesar do adiamento: %d", n)
	}
	if !existeTabela(t, banco, part) {
		t.Fatal("a partição não pode ter sido removida")
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	// Liberado o lock, a próxima execução corta.
	res, err = r.CortarParticoesAcesso(ctx, limite, montar)
	if err != nil || res.Info == nil || existeTabela(t, banco, part) {
		t.Fatalf("corte após liberar o lock: %+v err=%v", res, err)
	}
	if n := contagem(t, banco, `SELECT count(*) FROM auditoria WHERE acao = 'corte'`); n != 1 {
		t.Errorf("registros de corte = %d, esperava 1", n)
	}
}

func chaveOuPanico(segredo []byte, c dominio.Cadeia, seq int64, mac, anterior []byte) []byte {
	k, err := auditoria.ChaveEncadeada(segredo, c, seq, mac, anterior)
	if err != nil {
		panic(err)
	}
	return k
}
