package perfilavaliacao_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje nos testes: segunda-feira, 9 de março de 2026.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

// fixtura monta o ano de 2026 (4 períodos), a turma 4ºB com um aluno e um objetivo, e os serviços.
type fixtura struct {
	t                          *testing.T
	banco                      *repositorio.Banco
	esc                        *escolar.Servico
	ava                        *avaliacao.Servico
	perf                       *perfilavaliacao.Servico
	admin, coord, regente, sem dominio.Ator
	ano                        dominio.AnoLetivo
	turma                      uuid.UUID
	mat                        uuid.UUID
	aluno                      dominio.Aluno
	objetivo                   dominio.ObjetivoTurma
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		ava:   avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		perf:  perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: b}),
	}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coordenação", dominio.PerfilCoordenacao)
	f.regente = f.usuario("Regente", dominio.PerfilProfessor)
	f.sem = f.usuario("Sem vínculo", dominio.PerfilProfessor)

	discs, err := b.Repos().Disciplinas(ctx, false)
	f.ok(err)
	for _, d := range discs {
		if d.Nome == "Matemática" {
			f.mat = d.ID
		}
	}
	f.ano, err = f.esc.CriarAnoLetivo(ctx, f.admin, anoComPeriodos(2026, 4))
	f.ok(err)
	turma, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "4ºB",
		Turno: dominio.TurnoManha, RegenteID: &f.regente.UsuarioID})
	f.ok(err)
	f.turma = turma.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.regente.UsuarioID}})
	f.ok(err)
	nome, nasc := "Ana", dominio.NovaData(2016, 1, 1)
	f.aluno, err = f.esc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
	f.ok(err)
	objs, err := f.ava.CriarObjetivos(ctx, f.regente, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.ano.Periodos[0].ID, DisciplinaID: f.mat, Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}}})
	f.ok(err)
	f.objetivo = objs[0]
	return f
}

// anoComPeriodos devolve um ano com n períodos de mesma duração, sem sobreposição, de 1º de
// fevereiro a 18 de dezembro.
func anoComPeriodos(ano, n int) dominio.AnoLetivo {
	a := dominio.AnoLetivo{Ano: ano}
	ini := time.Date(ano, time.February, 1, 0, 0, 0, 0, time.UTC)
	passo := 320 / n
	for i := 1; i <= n; i++ {
		de := ini.AddDate(0, 0, (i-1)*passo)
		ate := de.AddDate(0, 0, passo-6)
		a.Periodos = append(a.Periodos, dominio.Periodo{Numero: i, Inicio: dominio.Data{Time: de}, Fim: dominio.Data{Time: ate}})
	}
	return a
}

func (f *fixtura) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixtura) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	f.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-123")
	id, err := f.banco.Repos().CriarUsuario(ctx,
		dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	f.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
}

// avaliar grava o estado do aluno no objetivo, como o regente.
func (f *fixtura) avaliar(estado dominio.EstadoAvaliacao) error {
	_, err := f.ava.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.ano.Periodos[0].ID,
		Alteracoes: []dominio.AlteracaoAvaliacao{{ObjetivoTurmaID: f.objetivo.ID, AlunoID: f.aluno.ID, Estado: estado}}})
	return err
}

// perfil lê o perfil do ano como administrador.
func (f *fixtura) perfil(anoID uuid.UUID) perfilavaliacao.Perfil {
	f.t.Helper()
	p, err := f.perf.Obter(ctx, f.admin, anoID)
	f.ok(err)
	return p
}

// gravar manda o corpo e exige sucesso.
func (f *fixtura) gravar(anoID uuid.UUID, c perfilavaliacao.Corpo) perfilavaliacao.Perfil {
	f.t.Helper()
	p, err := f.perf.Atualizar(ctx, f.admin, anoID, c)
	f.ok(err)
	return p
}

func (f *fixtura) contar(sql string, args ...any) int {
	f.t.Helper()
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, sql, args...).Scan(&n))
	return n
}

func (f *fixtura) auditorias(entidade string, acao dominio.AcaoAuditoria) int {
	return f.contar(`SELECT count(*) FROM auditoria WHERE entidade = $1 AND acao = $2`, entidade, string(acao))
}

// ultimaAuditoria devolve o valor anterior e o novo do registro mais recente da entidade e da ação.
func (f *fixtura) ultimaAuditoria(entidade string, acao dominio.AcaoAuditoria) (antes, depois map[string]any) {
	f.t.Helper()
	var a, d []byte
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT valor_anterior, valor_novo FROM auditoria
		WHERE entidade = $1 AND acao = $2 ORDER BY ocorrido_em DESC, id LIMIT 1`, entidade, string(acao)).Scan(&a, &d))
	if a != nil {
		f.ok(json.Unmarshal(a, &antes))
	}
	if d != nil {
		f.ok(json.Unmarshal(d, &depois))
	}
	return antes, depois
}

func num(s string) *perfilavaliacao.Numero {
	return perfilavaliacao.NovoNumero(decimal.RequireFromString(s))
}

func ptr[T any](v T) *T { return &v }

// quer confere o código e o tipo do erro de domínio.
func quer(t *testing.T, nome string, err error, tipo dominio.TipoErro, codigo string) *dominio.Erro {
	t.Helper()
	var e *dominio.Erro
	if !errors.As(err, &e) {
		t.Errorf("%s: esperava erro de domínio %s, veio %v", nome, codigo, err)
		return nil
	}
	if e.Tipo != tipo || e.Codigo != codigo {
		t.Errorf("%s: esperava %s (tipo %d), veio %s (tipo %d): %s", nome, codigo, tipo, e.Codigo, e.Tipo, e.Mensagem)
	}
	return e
}
