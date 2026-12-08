package aplicacao_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/usuarios"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje nos testes: sexta-feira, 6 de março de 2026.
var hoje = time.Date(2026, 3, 6, 10, 0, 0, 0, time.Local)

func data(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
func ptr[T any](v T) *T                       { return &v }

var errAuditoriaFora = errors.New("auditoria fora do ar (teste)")

// motorComFalha delega ao motor real e devolve erro quando falha está ligada: simula o erro de
// assinatura/gravação da auditoria obrigatória.
type motorComFalha struct {
	real  *auditoria.Motor
	falha atomic.Bool
}

func (m *motorComFalha) PrepararComErro(reg dominio.RegistroAuditoria) (dominio.RegistroAuditoria, bool, error) {
	if m.falha.Load() {
		return reg, false, errAuditoriaFora
	}
	return m.real.PrepararComErro(reg)
}

var (
	dispositivo  = uuid.MustParse("0a1b2c3d-0000-4000-8000-00000000d001")
	segredoTeste = []byte("segredo-de-integracao-0123456789abcdef")
)

// cenario monta o 4ºB (regente, 3 alunos), o 7ºA por disciplina (Laura, Matemática) e os
// serviços ligados ao motor real pelos armazéns de internal/aplicacao.
type cenario struct {
	t       *testing.T
	banco   *repositorio.Banco
	motor   *motorComFalha
	pol     *auditoria.Politica
	esc     *escolar.Servico
	usr     *usuarios.Servico
	dia     *diario.Servico
	ava     *avaliacao.Servico
	ctr     *contraturno.Servico
	bol     *boletim.Servico
	aut     *autenticacao.Servico
	admin   dominio.Ator
	coord   dominio.Ator
	regente dominio.Ator
	laura   dominio.Ator
	turma   uuid.UUID
	turma7  uuid.UUID
	mat     uuid.UUID
	per1    uuid.UUID
	alunos  []dominio.Aluno
}

// comOrigem completa o ator com a origem que o transporte preencheria (ADR-0018).
func comOrigem(a dominio.Ator, tela string) dominio.Ator {
	a.Tela, a.Dispositivo, a.Navegador, a.IP = tela, ptr(dispositivo), "Navegador de Teste/1.0", "10.0.0.9"
	return a
}

type correioNulo struct{}

func (correioNulo) Enviar(context.Context, string, string, string) error { return nil }

func novoCenario(t *testing.T) *cenario {
	t.Helper()
	b := testebanco.Novo(t)
	cat := auditoria.CatalogoPadrao()
	pol := auditoria.NovaPolitica(cat)
	real, err := auditoria.NovoMotor(segredoTeste, cat, pol, b.Repos(), nil, auditoria.ConfigFila{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = real.Encerrar(c)
	})
	m := &motorComFalha{real: real}
	relogio := func() time.Time { return hoje }
	c := &cenario{t: t, banco: b, motor: m, pol: pol,
		esc: escolar.Novo(aplicacao.ArmazemEscolar{Banco: b, Auditoria: m}, relogio),
		usr: usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: b, Auditoria: m}),
		dia: diario.Novo(aplicacao.ArmazemDiario{Banco: b, Auditoria: m}, relogio),
		ava: avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: m}),
		ctr: contraturno.Novo(aplicacao.ArmazemContraturno{Banco: b, Auditoria: m}),
		bol: boletim.Novo(aplicacao.ArmazemBoletim{Banco: b, Auditoria: m}),
		aut: autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: b, Auditoria: m}, correioNulo{},
			autenticacao.Config{URLPublica: "http://x", Relogio: relogio}, nil),
	}
	c.admin = c.usuario("Admin", dominio.PerfilAdministrador)
	c.coord = c.usuario("Coordenação", dominio.PerfilCoordenacao)
	c.regente = c.usuario("Regente", dominio.PerfilProfessor)
	c.laura = c.usuario("Laura", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	for _, d := range discs {
		if d.Nome == "Matemática" {
			c.mat = d.ID
		}
	}
	ano, err := c.esc.CriarAnoLetivo(ctx, c.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: data(2, 9), Fim: data(4, 24)}, {Numero: 2, Inicio: data(4, 27), Fim: data(7, 10)},
		{Numero: 3, Inicio: data(7, 27), Fim: data(10, 2)}, {Numero: 4, Inicio: data(10, 5), Fim: data(12, 18)}}})
	c.ok(err)
	c.per1 = ano.Periodos[0].ID
	t4, err := c.esc.CriarTurma(ctx, c.admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &c.regente.UsuarioID})
	c.ok(err)
	c.turma = t4.ID
	_, err = c.esc.DefinirVinculos(ctx, c.admin, c.turma, []escolar.VinculoNovo{{DisciplinaID: c.mat, ProfessorID: &c.regente.UsuarioID}})
	c.ok(err)
	t7, err := c.esc.CriarTurma(ctx, c.admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha, Organizacao: dominio.OrganizacaoPorDisciplina})
	c.ok(err)
	c.turma7 = t7.ID
	_, err = c.esc.DefinirVinculos(ctx, c.admin, c.turma7, []escolar.VinculoNovo{{DisciplinaID: c.mat, ProfessorID: &c.laura.UsuarioID}})
	c.ok(err)
	for _, turma := range []uuid.UUID{c.turma, c.turma7} {
		_, err = c.esc.IncluirDias(ctx, c.admin, turma, escolar.NovosDias{Datas: []dominio.Data{data(3, 2), data(3, 3), data(3, 4), data(3, 5), data(3, 6)}})
		c.ok(err)
	}
	_, err = c.dia.SalvarGradeHoraria(ctx, c.coord, c.turma7, diario.NovaGrade{VigenteDesde: data(3, 2), Itens: []diario.ItemGradeNovo{
		{DiaSemana: 5, Ordem: 1, DisciplinaID: c.mat}}})
	c.ok(err)
	for _, n := range []string{"Ana", "Bruno", "Carla"} {
		a, err := c.esc.CriarAluno(ctx, c.regente, c.turma, escolar.DadosAluno{Nome: ptr(n), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
		c.ok(err)
		c.alunos = append(c.alunos, a)
	}
	return c
}

func (c *cenario) ok(err error) {
	c.t.Helper()
	if err != nil {
		c.t.Fatal(err)
	}
}

func (c *cenario) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	c.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-de-teste-123")
	id, err := c.banco.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	c.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil}
}

func (c *cenario) contar(sql string, args ...any) int {
	c.t.Helper()
	var n int
	c.ok(c.banco.Pool.QueryRow(ctx, sql, args...).Scan(&n))
	return n
}

// registro é o que o teste confere de uma linha da trilha.
type registro struct {
	Cadeia, Tela, Navegador, IP string
	Dispositivo                 *uuid.UUID
	Alunos                      []uuid.UUID
	ComMAC                      bool
}

// ultimo lê o último registro da trilha da entidade e da ação.
func (c *cenario) ultimo(entidade string, acao dominio.AcaoAuditoria) registro {
	c.t.Helper()
	var r registro
	var ip, nav *string
	err := c.banco.Pool.QueryRow(ctx, `SELECT cadeia, tela, navegador, host(ip), dispositivo, alunos_ids, mac_origem IS NOT NULL
		FROM auditoria WHERE entidade = $1 AND acao = $2 ORDER BY ocorrido_em DESC, id DESC LIMIT 1`, entidade, string(acao)).
		Scan(&r.Cadeia, &r.Tela, &nav, &ip, &r.Dispositivo, &r.Alunos, &r.ComMAC)
	if err != nil {
		c.t.Fatalf("registro de auditoria %s/%s: %v", entidade, acao, err)
	}
	if nav != nil {
		r.Navegador = *nav
	}
	if ip != nil {
		r.IP = *ip
	}
	return r
}

func ordenar(ids []uuid.UUID) []uuid.UUID {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return out
}

func (c *cenario) exigir(entidade string, acao dominio.AcaoAuditoria, tela string, alunos ...uuid.UUID) registro {
	c.t.Helper()
	r := c.ultimo(entidade, acao)
	if r.Tela != tela {
		c.t.Errorf("%s/%s: tela = %q, esperava %q", entidade, acao, r.Tela, tela)
	}
	if r.Dispositivo == nil || *r.Dispositivo != dispositivo || r.Navegador != "Navegador de Teste/1.0" || r.IP != "10.0.0.9" {
		c.t.Errorf("%s/%s: origem incompleta: dispositivo=%v navegador=%q ip=%q", entidade, acao, r.Dispositivo, r.Navegador, r.IP)
	}
	if !r.ComMAC {
		c.t.Errorf("%s/%s: registro sem mac_origem (não passou pelo motor)", entidade, acao)
	}
	if !slices.Equal(ordenar(r.Alunos), ordenar(alunos)) {
		c.t.Errorf("%s/%s: alunos_ids = %v, esperava %v", entidade, acao, r.Alunos, alunos)
	}
	return r
}

func TestServicosGravamAuditoriaComOrigemEAlunos(t *testing.T) {
	c := novoCenario(t)
	ana, bruno := c.alunos[0], c.alunos[1]

	t.Run("CT-AUD escolar cadastro de aluno", func(t *testing.T) {
		a, err := c.esc.CriarAluno(ctx, comOrigem(c.regente, "alunos"), c.turma, escolar.DadosAluno{Nome: ptr("Davi"), DataNascimento: ptr(dominio.NovaData(2016, 5, 5))})
		c.ok(err)
		r := c.exigir("aluno", dominio.AcaoCadastro, "alunos", a.ID)
		if r.Cadeia != "permanente" {
			t.Errorf("cadeia = %s", r.Cadeia)
		}
	})
	t.Run("CT-AUD escolar renumeração leva os alunos afetados", func(t *testing.T) {
		_, err := c.esc.RenumerarAlunos(ctx, comOrigem(c.regente, "alunos"), c.turma)
		c.ok(err)
		var ids []uuid.UUID
		rows, err := c.banco.Pool.Query(ctx, `SELECT id FROM aluno WHERE turma_id = $1 AND ativo`, c.turma)
		c.ok(err)
		for rows.Next() {
			var id uuid.UUID
			c.ok(rows.Scan(&id))
			ids = append(ids, id)
		}
		rows.Close()
		c.exigir("turma", dominio.AcaoAlteracao, "alunos", ids...)
	})
	t.Run("CT-AUD usuários", func(t *testing.T) {
		_, _, err := c.usr.Criar(ctx, comOrigem(c.admin, "admin.usuarios"), usuarios.Alteracao{
			Nome: ptr("Nova Pessoa"), Email: ptr("nova@escola.br"), Perfil: ptr(dominio.PerfilProfessor)})
		c.ok(err)
		c.exigir("usuario", dominio.AcaoCadastro, "admin.usuarios")
	})
	t.Run("CT-AUD diário marcação de chamada", func(t *testing.T) {
		_, err := c.dia.GravarChamada(ctx, comOrigem(c.regente, "chamada.dia"), c.turma, data(3, 2), 1,
			[]diario.MarcacaoNova{{AlunoID: ana.ID, Estado: dominio.Presente}})
		c.ok(err)
		r := c.exigir("chamada", dominio.AcaoCadastro, "chamada.dia", ana.ID)
		if r.Cadeia != "permanente" {
			t.Errorf("cadeia = %s", r.Cadeia)
		}
	})
	t.Run("CT-AUD avaliação, objetivo e fechamento", func(t *testing.T) {
		objs, err := c.ava.CriarObjetivos(ctx, comOrigem(c.regente, "objetivos"), c.turma, dominio.CriarObjetivosReq{PeriodoID: c.per1, DisciplinaID: c.mat,
			Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Resolver equações"}}})
		c.ok(err)
		c.exigir("objetivo_turma", dominio.AcaoCadastro, "objetivos")
		var alts []dominio.AlteracaoAvaliacao
		ativos, err := c.banco.Repos().Alunos(ctx, c.turma, false)
		c.ok(err)
		for _, a := range ativos {
			alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoAvaliacao("A")})
		}
		_, err = c.ava.GravarAvaliacoes(ctx, comOrigem(c.regente, "avaliacao.grade"), dominio.GravarAvaliacoesReq{
			TurmaID: c.turma, DisciplinaID: c.mat, PeriodoID: c.per1, Alteracoes: alts})
		c.ok(err)
		// Uma linha por avaliação alterada: cada uma com o seu aluno.
		if n := c.contar(`SELECT count(*) FROM auditoria WHERE entidade = 'avaliacao' AND cardinality(alunos_ids) = 1 AND tela = 'avaliacao.grade'`); n < len(ativos) {
			t.Errorf("registros de avaliação com o aluno: %d", n)
		}
		_, err = c.ava.FecharPeriodo(ctx, comOrigem(c.regente, "fechamento"), c.turma, c.mat, c.per1)
		c.ok(err)
		var ids []uuid.UUID
		for _, a := range ativos {
			ids = append(ids, a.ID)
		}
		c.exigir("fechamento", dominio.AcaoCadastro, "fechamento", ids...)
	})
	t.Run("CT-AUD contraturno matrícula, inscrição e presença", func(t *testing.T) {
		gestor := comOrigem(c.coord, "contraturno.matriculas")
		inst := c.usuario("Instrutora", dominio.PerfilInstrutor)
		ativ, err := c.ctr.CriarAtividade(ctx, dominio.CriarAtividadeReq{
			Nome: "Xadrez", ResponsavelID: inst.UsuarioID, DiasSemanaN: []int{2}, HoraInicio: "14:00", HoraFim: "15:00"}, comOrigem(c.coord, "contraturno.atividades"))
		c.ok(err)
		c.exigir("contraturno_atividade", dominio.AcaoCadastro, "contraturno.atividades")
		mat, err := c.ctr.CriarMatricula(ctx, dominio.CriarMatriculaReq{AlunoID: bruno.ID}, gestor)
		c.ok(err)
		c.exigir("contraturno_matricula", dominio.AcaoCadastro, "contraturno.matriculas", bruno.ID)
		insc, err := c.ctr.CriarInscricao(ctx, dominio.CriarInscricaoReq{MatriculaID: mat.ID, AtividadeID: ativ.ID}, gestor)
		c.ok(err)
		c.exigir("contraturno_inscricao", dominio.AcaoCadastro, "contraturno.matriculas", bruno.ID)
		c.ok(c.ctr.GravarPresencas(ctx, ativ.ID, "2026-03-03", dominio.GradePresencaReq{Presencas: []dominio.ItemPresencaReq{
			{AlunoID: bruno.ID, Estado: dominio.PresencaContraturnoP}}}, comOrigem(c.coord, "contraturno.presenca")))
		c.exigir("contraturno_encontro", dominio.AcaoAlteracao, "contraturno.presenca", bruno.ID)
		c.ok(c.ctr.EncerrarInscricao(ctx, insc.ID, gestor))
		c.exigir("contraturno_inscricao", dominio.AcaoExclusao, "contraturno.matriculas", bruno.ID)
		c.ok(c.ctr.EncerrarMatricula(ctx, mat.ID, gestor))
		c.exigir("contraturno_matricula", dominio.AcaoExclusao, "contraturno.matriculas", bruno.ID)
		c.ok(c.ctr.DesativarAtividade(ctx, ativ.ID, comOrigem(c.coord, "contraturno.atividades")))
		c.exigir("contraturno_atividade", dominio.AcaoExclusao, "contraturno.atividades")
	})
	t.Run("CT-AUD boletim exportação é obrigatória e leva o aluno", func(t *testing.T) {
		c.ok(c.bol.RegistrarExportacao(ctx, ana.ID, comOrigem(c.regente, "boletim")))
		r := c.exigir("boletim", dominio.AcaoExportacao, "boletim", ana.ID)
		if r.Cadeia != "permanente" {
			t.Errorf("cadeia = %s", r.Cadeia)
		}
	})
	t.Run("CT-AUD autenticação leva tela sessão e dispositivo", func(t *testing.T) {
		email := uuid.NewString()[:8] + "@escola.br"
		hash, _ := autenticacao.GerarHashSenha("Senha-de-teste-123")
		_, err := c.banco.Repos().CriarUsuario(ctx, dominio.Usuario{Nome: "Mariana", Email: email, Perfil: dominio.PerfilProfessor, Ativo: true}, hash)
		c.ok(err)
		origem := autenticacao.Origem{IP: "10.0.0.9", UserAgent: "Navegador de Teste/1.0", Dispositivo: ptr(dispositivo)}
		login, err := c.aut.Entrar(ctx, email, "Senha-de-teste-123", origem)
		c.ok(err)
		c.ok(c.aut.TrocarSenha(ctx, login.Usuario.ID, login.Token, "Senha-de-teste-123", "Giz-e-Lousa-2027-nova", origem))
		c.exigir("usuario", dominio.AcaoAlteracao, "sessao")
	})
}

func TestFalhaDaAuditoriaObrigatoriaDesfazAOperacao(t *testing.T) {
	c := novoCenario(t)
	ana := c.alunos[0]
	c.motor.falha.Store(true)

	t.Run("CT-35 chamada: marcação não fica sem registro", func(t *testing.T) {
		_, err := c.dia.GravarChamada(ctx, comOrigem(c.regente, "chamada.dia"), c.turma, data(3, 2), 1,
			[]diario.MarcacaoNova{{AlunoID: ana.ID, Estado: dominio.Presente}, {AlunoID: c.alunos[1].ID, Estado: dominio.Falta}})
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("o erro da auditoria deveria subir: %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM chamada`); n != 0 {
			t.Errorf("marcações gravadas sem auditoria: %d", n)
		}
	})
	t.Run("dados da escola: a mudança é desfeita", func(t *testing.T) {
		e, err := c.esc.Escola(ctx)
		c.ok(err)
		antes := e.PermitirAulaExtra
		e.PermitirAulaExtra = !antes
		_, err = c.esc.AtualizarEscola(ctx, comOrigem(c.admin, "admin.escola"), e)
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		depois, _ := c.esc.Escola(ctx)
		if depois.PermitirAulaExtra != antes {
			t.Errorf("a aula extra mudou para %v sem auditoria", depois.PermitirAulaExtra)
		}
	})
	t.Run("objetivo: não nasce sem registro", func(t *testing.T) {
		_, err := c.ava.CriarObjetivos(ctx, comOrigem(c.regente, "objetivos"), c.turma, dominio.CriarObjetivosReq{PeriodoID: c.per1, DisciplinaID: c.mat,
			Objetivos: []dominio.NovoObjetivoItem{{Descricao: "X"}}})
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM objetivo_turma`); n != 0 {
			t.Errorf("objetivos gravados sem auditoria: %d", n)
		}
	})
	t.Run("a exportação do boletim falha fechada no serviço", func(t *testing.T) {
		if err := c.bol.RegistrarExportacao(ctx, ana.ID, comOrigem(c.regente, "boletim")); !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
	})
}

func TestParametrosDaEscolaEAulaExtraSaoMinimoObrigatorio(t *testing.T) {
	c := novoCenario(t)
	// A administração tenta desligar as células; o mínimo (D-56) não obedece.
	c.pol.Substituir([]auditoria.CelulaConfigurada{
		{Tela: "admin.escola", Acao: dominio.AcaoAlteracao, Ligado: false},
		{Tela: "chamada.dia", Acao: dominio.AcaoCadastro, Ligado: false},
		{Tela: "chamada.dia", Acao: dominio.AcaoExclusao, Ligado: false},
	})
	t.Run("D-56 dados e parâmetros da escola (caminho T)", func(t *testing.T) {
		e, err := c.esc.Escola(ctx)
		c.ok(err)
		e.Nome, e.PermitirAulaExtra = "Escola Municipal Exemplo", true
		_, err = c.esc.AtualizarEscola(ctx, comOrigem(c.admin, "admin.escola"), e)
		c.ok(err)
		r := c.exigir("escola", dominio.AcaoAlteracao, "admin.escola")
		if r.Cadeia != "permanente" {
			t.Errorf("cadeia = %s", r.Cadeia)
		}
		var antes, depois string
		c.ok(c.banco.Pool.QueryRow(ctx, `SELECT valor_anterior::text, valor_novo::text FROM auditoria WHERE entidade = 'escola' AND acao = 'alteracao'`).Scan(&antes, &depois))
		if antes == "" || depois == "" {
			t.Errorf("valor anterior e novo deveriam estar gravados: %q %q", antes, depois)
		}
	})
	t.Run("D-56 aula extra criada e removida (caminho T)", func(t *testing.T) {
		a, err := c.dia.CriarAulaExtra(ctx, comOrigem(c.laura, "chamada.dia"), c.turma7, data(3, 6), c.mat)
		c.ok(err)
		c.exigir("aula", dominio.AcaoCadastro, "chamada.dia")
		c.ok(c.dia.RemoverAulaExtra(ctx, comOrigem(c.laura, "chamada.dia"), c.turma7, data(3, 6), a.Ordem))
		c.exigir("aula", dominio.AcaoExclusao, "chamada.dia")
	})
	t.Run("célula configurável desligada não grava", func(t *testing.T) {
		c.pol.Substituir([]auditoria.CelulaConfigurada{{Tela: "alunos", Acao: dominio.AcaoCadastro, Ligado: false}})
		antes := c.contar(`SELECT count(*) FROM auditoria WHERE entidade = 'aluno' AND acao = 'cadastro'`)
		_, err := c.esc.CriarAluno(ctx, comOrigem(c.regente, "alunos"), c.turma, escolar.DadosAluno{Nome: ptr("Eva"), DataNascimento: ptr(dominio.NovaData(2016, 7, 7))})
		c.ok(err)
		if n := c.contar(`SELECT count(*) FROM auditoria WHERE entidade = 'aluno' AND acao = 'cadastro'`); n != antes {
			t.Errorf("a política desligou alunos × cadastro, mas gravou (%d → %d)", antes, n)
		}
	})
}

// TestContraturnoAuditadoNaTransacao: seção 15 do contrato. A auditoria do contraturno sai na
// transação da mudança e o erro sobe; sem o registro, a mudança não acontece.
func TestContraturnoAuditadoNaTransacao(t *testing.T) {
	c := novoCenario(t)
	inst := c.usuario("Instrutora", dominio.PerfilInstrutor)
	gestor := comOrigem(c.coord, "contraturno.matriculas")
	ana := c.alunos[0]

	// Estado de partida, gravado com a auditoria funcionando.
	ativ, err := c.ctr.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Xadrez", ResponsavelID: inst.UsuarioID,
		DiasSemanaN: []int{2}, HoraInicio: "14:00", HoraFim: "15:00"}, gestor)
	c.ok(err)
	mat, err := c.ctr.CriarMatricula(ctx, dominio.CriarMatriculaReq{AlunoID: ana.ID}, gestor)
	c.ok(err)
	insc, err := c.ctr.CriarInscricao(ctx, dominio.CriarInscricaoReq{MatriculaID: mat.ID, AtividadeID: ativ.ID}, gestor)
	c.ok(err)
	// Segunda matrícula (sem inscrição) e segunda atividade (desativada), para os casos de falha.
	mat2, err := c.ctr.CriarMatricula(ctx, dominio.CriarMatriculaReq{AlunoID: c.alunos[1].ID}, gestor)
	c.ok(err)
	ativ2, err := c.ctr.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Teatro", ResponsavelID: inst.UsuarioID,
		DiasSemanaN: []int{4}, HoraInicio: "14:00", HoraFim: "15:00"}, gestor)
	c.ok(err)
	c.ok(c.ctr.DesativarAtividade(ctx, ativ2.ID, gestor))
	// Cada mudança já deixou o seu registro, na mesma transação.
	for _, e := range []string{"contraturno_atividade", "contraturno_matricula", "contraturno_inscricao"} {
		esperado := 2
		if e == "contraturno_inscricao" {
			esperado = 1
		}
		if n := c.contar(`SELECT count(*) FROM auditoria WHERE entidade = $1 AND acao = 'cadastro'`, e); n != esperado {
			t.Errorf("registro de cadastro de %s = %d, esperava %d", e, n, esperado)
		}
	}

	c.motor.falha.Store(true)
	casos := []struct {
		nome    string
		agir    func() error
		mudou   string // consulta que deve continuar valendo o mesmo
		esperar int
	}{
		{"criar atividade", func() error {
			_, err := c.ctr.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Judô", ResponsavelID: inst.UsuarioID, DiasSemanaN: []int{3}, HoraInicio: "14:00", HoraFim: "15:00"}, gestor)
			return err
		}, `SELECT count(*) FROM contraturno_atividade`, 2},
		{"criar matrícula", func() error {
			_, err := c.ctr.CriarMatricula(ctx, dominio.CriarMatriculaReq{AlunoID: c.alunos[2].ID}, gestor)
			return err
		}, `SELECT count(*) FROM contraturno_matricula`, 2},
		{"encerrar matrícula", func() error { return c.ctr.EncerrarMatricula(ctx, mat.ID, gestor) },
			`SELECT count(*) FROM contraturno_matricula WHERE excluido_em IS NULL`, 2},
		{"criar inscrição", func() error {
			_, err := c.ctr.CriarInscricao(ctx, dominio.CriarInscricaoReq{MatriculaID: mat2.ID, AtividadeID: ativ.ID}, gestor)
			return err
		}, `SELECT count(*) FROM contraturno_inscricao`, 1},
		{"reativar atividade", func() error { return c.ctr.ReativarAtividade(ctx, ativ2.ID, gestor) },
			`SELECT count(*) FROM contraturno_atividade WHERE ativa`, 1},
		{"excluir atividade", func() error { return c.ctr.ExcluirAtividade(ctx, ativ2.ID, gestor) },
			`SELECT count(*) FROM contraturno_atividade`, 2},
		{"encerrar inscrição", func() error { return c.ctr.EncerrarInscricao(ctx, insc.ID, gestor) },
			`SELECT count(*) FROM contraturno_inscricao WHERE excluido_em IS NULL`, 1},
		{"gravar presenças", func() error {
			return c.ctr.GravarPresencas(ctx, ativ.ID, "2026-03-03", dominio.GradePresencaReq{Presencas: []dominio.ItemPresencaReq{
				{AlunoID: ana.ID, Estado: dominio.PresencaContraturnoP}}}, gestor)
		}, `SELECT count(*) FROM contraturno_presenca`, 0},
		{"desativar atividade", func() error { return c.ctr.DesativarAtividade(ctx, ativ.ID, gestor) },
			`SELECT count(*) FROM contraturno_atividade WHERE ativa`, 1},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			if err := k.agir(); !errors.Is(err, errAuditoriaFora) {
				t.Fatalf("o erro da auditoria deveria subir, veio %v", err)
			}
			if n := c.contar(k.mudou); n != k.esperar {
				t.Errorf("a mudança não foi desfeita: %q = %d, esperava %d", k.mudou, n, k.esperar)
			}
		})
	}
	if n := c.contar(`SELECT count(*) FROM contraturno_encontro`); n != 0 {
		t.Errorf("o encontro criado dentro da transação deveria ter sido desfeito: %d", n)
	}
}

// fecharMatematica cria um objetivo, avalia todos os alunos ativos e fecha o período 1.
func (c *cenario) prepararAvaliacao() (obj uuid.UUID, alts []dominio.AlteracaoAvaliacao, ativos []dominio.Aluno) {
	c.t.Helper()
	objs, err := c.ava.CriarObjetivos(ctx, comOrigem(c.regente, "objetivos"), c.turma, dominio.CriarObjetivosReq{PeriodoID: c.per1, DisciplinaID: c.mat,
		Objetivos: []dominio.NovoObjetivoItem{{Descricao: "Resolver equações"}}})
	c.ok(err)
	ativos, err = c.banco.Repos().Alunos(ctx, c.turma, false)
	c.ok(err)
	for _, a := range ativos {
		alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoAvaliacao("A")})
	}
	return objs[0].ID, alts, ativos
}

func (c *cenario) lote(alts []dominio.AlteracaoAvaliacao) dominio.GravarAvaliacoesReq {
	return dominio.GravarAvaliacoesReq{TurmaID: c.turma, DisciplinaID: c.mat, PeriodoID: c.per1, Alteracoes: alts}
}

// TestReaberturaGravaAlunosEFiltroPorAluno: a reabertura do fechamento leva todos os alunos da
// turma-disciplina em alunos_ids, e o filtro por aluno da consulta a encontra.
func TestReaberturaGravaAlunosEFiltroPorAluno(t *testing.T) {
	c := novoCenario(t)
	_, alts, ativos := c.prepararAvaliacao()
	_, err := c.ava.GravarAvaliacoes(ctx, comOrigem(c.regente, "avaliacao.grade"), c.lote(alts))
	c.ok(err)
	fech, err := c.ava.FecharPeriodo(ctx, comOrigem(c.regente, "fechamento"), c.turma, c.mat, c.per1)
	c.ok(err)
	c.ok(c.ava.ReabrirPeriodo(ctx, comOrigem(c.coord, "fechamento"), fech.ID))
	var ids []uuid.UUID
	for _, a := range ativos {
		ids = append(ids, a.ID)
	}
	c.exigir("fechamento", dominio.AcaoAlteracao, "fechamento", ids...)
	alvo := ids[0]
	linhas, total, err := c.banco.Repos().ListarAuditoria(ctx, dominio.FiltroAuditoria{
		De: hoje.AddDate(-1, 0, 0), Ate: time.Now().Add(time.Hour), Entidade: "fechamento", Acao: dominio.AcaoAlteracao, AlunoID: &alvo}, 1, 25)
	c.ok(err)
	if total != 1 || len(linhas) != 1 {
		t.Errorf("o filtro por aluno deveria achar a reabertura: total=%d", total)
	}
}

func TestFalhaDaAuditoriaDesfazFechamentoReaberturaAvaliacaoEAulaExtra(t *testing.T) {
	c := novoCenario(t)
	_, alts, _ := c.prepararAvaliacao()

	t.Run("avaliação em lote", func(t *testing.T) {
		c.motor.falha.Store(true)
		defer c.motor.falha.Store(false)
		_, err := c.ava.GravarAvaliacoes(ctx, comOrigem(c.regente, "avaliacao.grade"), c.lote(alts))
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM avaliacao`); n != 0 {
			t.Errorf("avaliações gravadas sem auditoria: %d", n)
		}
	})
	_, err := c.ava.GravarAvaliacoes(ctx, comOrigem(c.regente, "avaliacao.grade"), c.lote(alts))
	c.ok(err)

	t.Run("fechamento", func(t *testing.T) {
		c.motor.falha.Store(true)
		defer c.motor.falha.Store(false)
		_, err := c.ava.FecharPeriodo(ctx, comOrigem(c.regente, "fechamento"), c.turma, c.mat, c.per1)
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM fechamento`); n != 0 {
			t.Errorf("fechamento gravado sem auditoria: %d", n)
		}
	})
	fech, err := c.ava.FecharPeriodo(ctx, comOrigem(c.regente, "fechamento"), c.turma, c.mat, c.per1)
	c.ok(err)
	t.Run("reabertura", func(t *testing.T) {
		c.motor.falha.Store(true)
		defer c.motor.falha.Store(false)
		err := c.ava.ReabrirPeriodo(ctx, comOrigem(c.coord, "fechamento"), fech.ID)
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM fechamento WHERE situacao = 'fechado'`); n != 1 {
			t.Errorf("o fechamento foi reaberto sem auditoria: %d", n)
		}
	})
	t.Run("aula extra", func(t *testing.T) {
		e, err := c.esc.Escola(ctx)
		c.ok(err)
		e.PermitirAulaExtra = true
		_, err = c.esc.AtualizarEscola(ctx, comOrigem(c.admin, "admin.escola"), e)
		c.ok(err)
		c.motor.falha.Store(true)
		defer c.motor.falha.Store(false)
		_, err = c.dia.CriarAulaExtra(ctx, comOrigem(c.laura, "chamada.dia"), c.turma7, data(3, 6), c.mat)
		if !errors.Is(err, errAuditoriaFora) {
			t.Fatalf("erro = %v", err)
		}
		if n := c.contar(`SELECT count(*) FROM aula WHERE extra`); n != 0 {
			t.Errorf("aula extra criada sem auditoria: %d", n)
		}
	})
}
