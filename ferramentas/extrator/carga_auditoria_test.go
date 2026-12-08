package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/testebanco"
)

func cargaAnonima(t *testing.T) CargaJSON {
	t.Helper()
	data, err := os.ReadFile("testdata/carga-anon.json")
	if err != nil {
		t.Fatal(err)
	}
	var c CargaJSON
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	// A planilha original tem datas impossíveis (29/02/2026); a carga as recusa, e esse não é o assunto aqui.
	valida := func(d string) bool { _, err := time.Parse("2006-01-02", d); return err == nil }
	var dias []DiaLetivoJSON
	for _, d := range c.DiasLetivos {
		if valida(d.Data) {
			dias = append(dias, d)
		}
	}
	c.DiasLetivos = dias
	var chamadas []ChamadaJSON
	for _, ch := range c.Chamadas {
		if valida(ch.Data) {
			chamadas = append(chamadas, ch)
		}
	}
	c.Chamadas = chamadas
	var conteudos []ConteudoJSON
	for _, ct := range c.Conteudos {
		if valida(ct.Data) {
			conteudos = append(conteudos, ct)
		}
	}
	c.Conteudos = conteudos
	return c
}

type preparadorQueFalha struct{}

func (preparadorQueFalha) PrepararComErro(dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool, error) {
	return dominio.RegistroAuditoria{}, false, errors.New("motor fora do ar (teste)")
}

func TestCargaGravaAuditoriaNaMesmaTransacao(t *testing.T) {
	banco, url := testebanco.NovoComURL(t)
	ctx := context.Background()
	carga := cargaAnonima(t)
	// O catálogo de disciplinas é cadastrado pela administração antes da carga.
	vistas := map[string]bool{}
	for i, d := range carga.Disciplinas {
		if vistas[d.Nome] {
			continue
		}
		vistas[d.Nome] = true
		if _, err := banco.Pool.Exec(ctx, `INSERT INTO disciplina (nome, area_conhecimento, ordem, ativa) VALUES ($1, $2, $3, true) ON CONFLICT DO NOTHING`, d.Nome, "Área", i+1); err != nil {
			t.Fatal(err)
		}
	}
	segredo := []byte("segredo-da-carga-0123456789abcdefghij")
	m, err := aplicacao.NovoMotorReal(segredo, banco, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Motor.Encerrar(context.Background()) })
	const sha = "ab12cd34ef56ab12cd34ef56ab12cd34ef56ab12cd34ef56ab12cd34ef56ab12"

	contar := func(sql string, args ...any) int {
		var n int
		if err := banco.Pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	t.Run("CT-M7b uma falha no registro de auditoria desfaz a carga inteira", func(t *testing.T) {
		err := Carregar(ctx, carga, url, AuditoriaCarga{Preparador: preparadorQueFalha{}, SHA256: sha})
		if err == nil {
			t.Fatal("a carga deveria falhar")
		}
		if n := contar(`SELECT count(*) FROM aluno`); n != 0 {
			t.Errorf("a carga não foi desfeita: %d alunos", n)
		}
		if n := contar(`SELECT count(*) FROM auditoria WHERE entidade = 'carga_planilha'`); n != 0 {
			t.Errorf("registro de auditoria sobrou: %d", n)
		}
	})
	t.Run("CT-M7b sem o motor a carga é recusada antes de tocar o banco", func(t *testing.T) {
		if err := Carregar(ctx, carga, url, AuditoriaCarga{}); err == nil {
			t.Fatal("deveria recusar")
		}
		if n := contar(`SELECT count(*) FROM aluno`); n != 0 {
			t.Errorf("alunos = %d", n)
		}
	})
	t.Run("CT-M7b a carga cria o registro obrigatório sistema x cadastro, na cadeia permanente, sem nomes", func(t *testing.T) {
		if err := Carregar(ctx, carga, url, AuditoriaCarga{Preparador: m.Motor, SHA256: sha}); err != nil {
			t.Fatalf("carga: %v", err)
		}
		if n := contar(`SELECT count(*) FROM aluno`); n != len(carga.Alunos) {
			t.Fatalf("alunos carregados = %d, esperava %d", n, len(carga.Alunos))
		}
		var cadeia, tela, acao, valor string
		var nAlunos int
		err := banco.Pool.QueryRow(ctx, `SELECT cadeia, tela, acao, valor_novo::text, cardinality(alunos_ids)
			FROM auditoria WHERE entidade = 'carga_planilha'`).Scan(&cadeia, &tela, &acao, &valor, &nAlunos)
		if err != nil {
			t.Fatalf("registro da carga ausente: %v", err)
		}
		if cadeia != "permanente" || tela != "sistema" || acao != "cadastro" || nAlunos != len(carga.Alunos) {
			t.Errorf("registro: %s %s %s alunos=%d", cadeia, tela, acao, nAlunos)
		}
		var v struct {
			Turma     string         `json:"turma"`
			Contagens map[string]int `json:"contagens"`
			SHA256    string         `json:"sha256"`
		}
		if err := json.Unmarshal([]byte(valor), &v); err != nil {
			t.Fatal(err)
		}
		if v.SHA256 != sha || v.Turma != carga.Turma.Nome || v.Contagens["alunos"] != len(carga.Alunos) || v.Contagens["objetivos"] == 0 {
			t.Errorf("valor_novo inesperado: %s", valor)
		}
		for _, a := range carga.Alunos {
			if contem(valor, a.Nome) && len(a.Nome) > 3 {
				t.Errorf("o registro não pode conter nome de aluno: %q", a.Nome)
			}
		}
	})
	t.Run("CT-M7b o registro da carga entra na cadeia e a verificação o aceita", func(t *testing.T) {
		sel, err := auditoria.NovoSelador(segredo, banco.Repos(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := sel.Passada(ctx); err != nil {
			t.Fatal(err)
		}
		res, err := auditoria.Verificar(ctx, segredo, banco.Repos(), dominio.CadeiaPermanente)
		if err != nil || res.Situacao == auditoria.SituacaoQuebrada {
			t.Fatalf("situação %v, erro %v, quebra %+v", res.Situacao, err, res.Quebra)
		}
	})
}

func contem(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestCargaRecusadaComSegredoDiferenteDaTrilha(t *testing.T) {
	banco, _ := testebanco.NovoComURL(t)
	ctx := context.Background()
	certo := []byte("segredo-certo-0123456789abcdefghijkl")
	errado := []byte("segredo-errado-0123456789abcdefghijk")

	// Sela um registro com o segredo certo, criando a cabeça da cadeia.
	m, err := aplicacao.NovoMotorReal(certo, banco, nil)
	if err != nil {
		t.Fatal(err)
	}
	reg := dominio.RegistroAuditoria{Tela: "chamada.dia", Acao: dominio.AcaoAlteracao, Entidade: "chamada",
		ValorNovo: map[string]any{"presenca": "P"}}
	if err := m.Motor.GravarSincrono(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if err := m.Selador.Passada(ctx); err != nil {
		t.Fatal(err)
	}
	_ = m.Motor.Encerrar(ctx)

	t.Run("CT-M7b segredo errado: a carga é recusada e nada é gravado", func(t *testing.T) {
		if _, err := abrirMotorDaCarga(ctx, errado, banco); !errors.Is(err, aplicacao.ErrSegredoDiferente) {
			t.Fatalf("esperava ErrSegredoDiferente, veio %v", err)
		}
		var n int
		if err := banco.Pool.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE entidade = 'carga_planilha'`).Scan(&n); err != nil || n != 0 {
			t.Errorf("registros de carga = %d, err = %v", n, err)
		}
		if err := banco.Pool.QueryRow(ctx, `SELECT count(*) FROM aluno`).Scan(&n); err != nil || n != 0 {
			t.Errorf("alunos = %d, err = %v", n, err)
		}
	})
	t.Run("CT-M7b segredo certo: o motor é criado", func(t *testing.T) {
		m, err := abrirMotorDaCarga(ctx, certo, banco)
		if err != nil {
			t.Fatal(err)
		}
		_ = m.Motor.Encerrar(ctx)
	})
}
