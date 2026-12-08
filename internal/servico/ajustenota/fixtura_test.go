package ajustenota_test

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
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/quadro"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje nos testes: segunda-feira, 9 de março de 2026.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

// fixtura monta o ano de 2026 (4 períodos, ajuste "limitado" a 1,0), a turma 4ºB (unidocente, regente
// Prof, Matemática) com Ana e Bruno, e a turma 7ºA (por disciplina: Prof em Matemática, ProfB em
// Língua Portuguesa).
type fixtura struct {
	t                         *testing.T
	banco                     *repositorio.Banco
	esc                       *escolar.Servico
	av                        *avaliacao.Servico
	qd                        *quadro.Servico
	bol                       *boletim.Servico
	aj                        *ajustenota.Servico
	admin, coord, prof, profB dominio.Ator
	estranho                  dominio.Ator
	mat, port                 uuid.UUID
	ano                       dominio.AnoLetivo
	turma, turma7             uuid.UUID
	ana, bruno, aluno7        dominio.Aluno
	objetivos                 []dominio.ObjetivoTurma // do período 1 da 4ºB
	periodos                  []uuid.UUID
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

func periodosDe(n int) []dominio.Periodo {
	ini := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	passo := 320 / n
	var ps []dominio.Periodo
	for i := 1; i <= n; i++ {
		de := ini.AddDate(0, 0, (i-1)*passo)
		ps = append(ps, dominio.Periodo{Numero: i, Inicio: dominio.Data{Time: de}, Fim: dominio.Data{Time: de.AddDate(0, 0, passo-6)}})
	}
	return ps
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	relogio := func() time.Time { return hoje }
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		av:    avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}),
		qd:    quadro.Novo(aplicacao.ArmazemQuadro{Banco: b}),
		bol:   boletim.Novo(aplicacao.ArmazemBoletim{Banco: b}),
		aj:    ajustenota.Novo(aplicacao.ArmazemAjusteNota{Banco: b}).ComRelogio(relogio),
	}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coord", dominio.PerfilCoordenacao)
	f.prof = f.usuario("Prof", dominio.PerfilProfessor)
	f.profB = f.usuario("ProfB", dominio.PerfilProfessor)
	f.estranho = f.usuario("Estranho", dominio.PerfilProfessor)
	discs, err := b.Repos().Disciplinas(ctx, false)
	f.ok(err)
	for _, d := range discs {
		switch d.Nome {
		case "Matemática":
			f.mat = d.ID
		case "Língua Portuguesa":
			f.port = d.ID
		}
	}
	f.ano, err = f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: periodosDe(4)})
	f.ok(err)
	for _, p := range f.ano.Periodos {
		f.periodos = append(f.periodos, p.ID)
	}
	f.sql(`UPDATE perfil_avaliacao SET ajuste_final = 'limitado', ajuste_final_limite = 1 WHERE ano_letivo_id = $1`, f.ano.ID)

	tm, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &f.prof.UsuarioID})
	f.ok(err)
	f.turma = tm.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID}})
	f.ok(err)
	f.ana = f.aluno(f.turma, "Ana")
	f.bruno = f.aluno(f.turma, "Bruno")

	t7, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha, Organizacao: dominio.OrganizacaoPorDisciplina})
	f.ok(err)
	f.turma7 = t7.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma7, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.prof.UsuarioID}, {DisciplinaID: f.port, ProfessorID: &f.profB.UsuarioID}})
	f.ok(err)
	f.aluno7 = f.aluno(f.turma7, "Carla")

	// Ana: um objetivo A e um NA no 1º período (nota 5,0). Bruno não é avaliado (sem nota calculada).
	objs, err := f.av.CriarObjetivos(ctx, f.prof, f.turma, dominio.CriarObjetivosReq{
		PeriodoID: f.periodos[0], DisciplinaID: f.mat, Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Frações"}, {Descricao: "Decimais"}}})
	f.ok(err)
	f.objetivos = objs
	f.avaliar(f.ana, dominio.EstadoA, dominio.EstadoNA)
	return f
}

func (f *fixtura) aluno(turma uuid.UUID, nome string) dominio.Aluno {
	f.t.Helper()
	nasc := dominio.NovaData(2016, 1, 1)
	a, err := f.esc.CriarAluno(ctx, f.admin, turma, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
	f.ok(err)
	return a
}

// avaliar grava os estados do aluno nos objetivos do 1º período da 4ºB, como o regente.
func (f *fixtura) avaliar(al dominio.Aluno, estados ...dominio.EstadoAvaliacao) {
	f.t.Helper()
	var alt []dominio.AlteracaoAvaliacao
	for i, e := range estados {
		alt = append(alt, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: f.objetivos[i].ID, AlunoID: al.ID, Estado: e})
	}
	_, err := f.av.GravarAvaliacoes(ctx, f.prof, dominio.GravarAvaliacoesReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.periodos[0], Alteracoes: alt})
	f.ok(err)
}

func (f *fixtura) sql(comando string, args ...any) {
	f.t.Helper()
	_, err := f.banco.Pool.Exec(ctx, comando, args...)
	f.ok(err)
}

func (f *fixtura) contar(sql string, args ...any) int {
	f.t.Helper()
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, sql, args...).Scan(&n))
	return n
}

func (f *fixtura) auditorias(acao dominio.AcaoAuditoria) int {
	return f.contar(`SELECT count(*) FROM auditoria WHERE entidade = 'nota_final_ajuste' AND acao = $1`, string(acao))
}

// ultima devolve o valor anterior, o novo e os alunos do registro mais recente de nota_final_ajuste.
func (f *fixtura) ultima(acao dominio.AcaoAuditoria) (antes, depois map[string]any, alunos []uuid.UUID) {
	f.t.Helper()
	var a, d []byte
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT valor_anterior, valor_novo, alunos_ids FROM auditoria
		WHERE entidade = 'nota_final_ajuste' AND acao = $1 ORDER BY ocorrido_em DESC, id LIMIT 1`, string(acao)).Scan(&a, &d, &alunos))
	if a != nil {
		f.ok(json.Unmarshal(a, &antes))
	}
	if d != nil {
		f.ok(json.Unmarshal(d, &depois))
	}
	return antes, depois, alunos
}

func dec(s string) *dominio.NotaTexto { return dominio.NovaNotaTexto(decimal.RequireFromString(s)) }

func corpo(nota, just string) ajustenota.Corpo {
	return ajustenota.Corpo{Nota: dec(nota), Justificativa: just}
}

// celula devolve a célula do quadro do aluno em Matemática, vista pelo ator.
func (f *fixtura) celula(ator dominio.Ator, al dominio.Aluno) quadro.CelulaQuadro {
	f.t.Helper()
	q, err := f.qd.MontarQuadro(ctx, f.turma, ator)
	f.ok(err)
	for _, c := range q.Celulas {
		if c.AlunoID == al.ID && c.DisciplinaID == f.mat {
			return c
		}
	}
	f.t.Fatalf("célula de %s não encontrada", al.Nome)
	return quadro.CelulaQuadro{}
}

// fecharUltimo fecha o último período da Matemática da 4ºB.
func (f *fixtura) fecharUltimo() (*dominio.Fechamento, error) {
	return f.av.FecharPeriodo(ctx, f.prof, f.turma, f.mat, f.periodos[3])
}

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

func txt(d *decimal.Decimal) string {
	if d == nil {
		return "nil"
	}
	return d.StringFixed(1)
}
