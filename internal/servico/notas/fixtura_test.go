package notas_test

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
	"alcance/internal/servico/notas"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje nos testes: segunda-feira, 9 de março de 2026.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

// fixtura monta o ano de 2026 (4 períodos) e a turma 7ºA por disciplina, com Matemática (Laura) e Língua
// Portuguesa (Otávio), três alunos, e os serviços. Uma segunda turma, 8ºB, é de outra professora.
type fixtura struct {
	t     *testing.T
	banco *repositorio.Banco
	esc   *escolar.Servico
	ava   *avaliacao.Servico
	perf  *perfilavaliacao.Servico
	svc   *notas.Servico

	admin, coord, laura, otavio, outra, sem dominio.Ator
	ano                                     dominio.AnoLetivo
	turma, turmaB                           uuid.UUID
	mat, lp                                 uuid.UUID
	alunos                                  []dominio.Aluno // da turma 7ºA
	alunoB                                  dominio.Aluno   // da turma 8ºB
	per                                     []uuid.UUID     // os períodos do ano
	pidQueSegura                            int32           // processo da transação que segura o vínculo (concorrencia_test.go)
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	// O relógio anda um segundo a cada leitura: os instrumentos criados em seguida têm criado_em diferente, e a
	// ordem da grade (por data e criação) é a do cadastro.
	instante := hoje
	relogio := func() time.Time {
		instante = instante.Add(time.Second)
		return instante
	}
	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		ava:   avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b}).ComRelogio(relogio),
		perf:  perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: b}),
		svc:   notas.Novo(aplicacao.ArmazemNotas{Banco: b}).ComRelogio(relogio),
	}
	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coordenação", dominio.PerfilCoordenacao)
	f.laura = f.usuario("Laura Matemática", dominio.PerfilProfessor)
	f.otavio = f.usuario("Otávio Português", dominio.PerfilProfessor)
	f.outra = f.usuario("Outra professora", dominio.PerfilProfessor)
	f.sem = f.usuario("Sem vínculo", dominio.PerfilProfessor)

	discs, err := b.Repos().Disciplinas(ctx, false)
	f.ok(err)
	for _, d := range discs {
		switch d.Nome {
		case "Matemática":
			f.mat = d.ID
		case "Língua Portuguesa":
			f.lp = d.ID
		}
	}
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	f.ano, err = f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	f.ok(err)
	for _, p := range f.ano.Periodos {
		f.per = append(f.per, p.ID)
	}

	t7, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina})
	f.ok(err)
	f.turma = t7.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.laura.UsuarioID}, {DisciplinaID: f.lp, ProfessorID: &f.otavio.UsuarioID}})
	f.ok(err)

	tb, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "8ºB", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina})
	f.ok(err)
	f.turmaB = tb.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turmaB, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &f.outra.UsuarioID}})
	f.ok(err)

	for _, nome := range []string{"Davi", "Elisa", "Fábio"} {
		f.alunos = append(f.alunos, f.novoAluno(f.turma, nome))
	}
	f.alunoB = f.novoAluno(f.turmaB, "Gabi")
	return f
}

func (f *fixtura) novoAluno(turma uuid.UUID, nome string) dominio.Aluno {
	f.t.Helper()
	nasc := dominio.NovaData(2013, 1, 1)
	a, err := f.esc.CriarAluno(ctx, f.admin, turma, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
	f.ok(err)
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

// modalidade define a modalidade do período de Matemática no 7ºA, como administrador.
func (f *fixtura) modalidade(periodo int, modalidade string, pesos ...string) {
	f.t.Helper()
	_, err := f.svc.AlterarModalidades(ctx, f.admin, f.turma, f.mat, alteracaoModalidade(f.per[periodo], modalidade, pesos...))
	f.ok(err)
}

func alteracaoModalidade(periodo uuid.UUID, modalidade string, pesos ...string) notas.AlterarModalidadesReq {
	a := notas.AlteracaoModalidade{PeriodoID: periodo, Modalidade: modalidade}
	if len(pesos) == 2 {
		a.Pesos = &notas.PesosMistaEntrada{Objetivos: *texto(pesos[0]), Notas: *texto(pesos[1])}
	}
	return notas.AlterarModalidadesReq{Periodos: []notas.AlteracaoModalidade{a}}
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func texto(s string) *dominio.NotaTexto { return dominio.NovaNotaTexto(dec(s)) }

// instrumento cadastra um instrumento de Matemática no 7ºA, como Laura, no período indicado.
func (f *fixtura) instrumento(periodo int, ref, peso, maximo, politica string) uuid.UUID {
	f.t.Helper()
	i, err := f.svc.CriarInstrumento(ctx, f.laura, f.turma, novoInstrumento(f.mat, f.per[periodo], ref, peso, maximo, politica,
		f.dataNoPeriodo(periodo)))
	f.ok(err)
	return i.ID
}

// dataNoPeriodo é uma data dez dias depois do início do período.
func (f *fixtura) dataNoPeriodo(periodo int) dominio.Data {
	return dominio.Data{Time: f.ano.Periodos[periodo].Inicio.AddDate(0, 0, 10)}
}

func novoInstrumento(disciplina, periodo uuid.UUID, ref, peso, maximo, politica string, data dominio.Data) notas.NovoInstrumentoReq {
	return notas.NovoInstrumentoReq{DisciplinaID: disciplina, PeriodoID: periodo, Tipo: "prova", Referencia: ref,
		Descricao: "Prova " + ref, Peso: *texto(peso), ValorMaximo: *texto(maximo), Data: data, PoliticaAusencia: politica}
}

// lancar monta e envia um lote como o ator indicado.
func (f *fixtura) lancar(ator dominio.Ator, periodo int, alteracoes ...notas.AlteracaoNota) (*notas.ResultadoLancamento, error) {
	return f.svc.LancarNotas(ctx, ator, notas.LancarNotasReq{TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per[periodo], Alteracoes: alteracoes})
}

func nota(instrumento uuid.UUID, aluno dominio.Aluno, valor string) notas.AlteracaoNota {
	return notas.AlteracaoNota{InstrumentoID: instrumento, AlunoID: aluno.ID, Valor: texto(valor)}
}

func ausente(instrumento uuid.UUID, aluno dominio.Aluno) notas.AlteracaoNota {
	return notas.AlteracaoNota{InstrumentoID: instrumento, AlunoID: aluno.ID, Ausente: true}
}

func dispensa(instrumento uuid.UUID, aluno dominio.Aluno) notas.AlteracaoNota {
	return notas.AlteracaoNota{InstrumentoID: instrumento, AlunoID: aluno.ID, Dispensado: true}
}

func limpar(instrumento uuid.UUID, aluno dominio.Aluno) notas.AlteracaoNota {
	return notas.AlteracaoNota{InstrumentoID: instrumento, AlunoID: aluno.ID}
}

// mediaDe devolve a média do aluno no resultado do lançamento.
func mediaDe(t *testing.T, r *notas.ResultadoLancamento, aluno dominio.Aluno) notas.MediaAluno {
	t.Helper()
	for _, m := range r.MediasPorAluno {
		if m.AlunoID == aluno.ID {
			return m
		}
	}
	t.Fatalf("o aluno %s não veio nas médias", aluno.Nome)
	return notas.MediaAluno{}
}

func txt(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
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

func quer404(t *testing.T, nome string, err error) {
	t.Helper()
	if !errors.Is(err, dominio.ErrNaoEncontrado) {
		t.Errorf("%s: esperava 404, veio %v", nome, err)
	}
}

func quer403(t *testing.T, nome string, err error) {
	t.Helper()
	if !errors.Is(err, dominio.ErrProibido) {
		t.Errorf("%s: esperava 403, veio %v", nome, err)
	}
}
