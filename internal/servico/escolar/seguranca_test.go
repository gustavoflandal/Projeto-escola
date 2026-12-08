package escolar_test

// Regressões da revisão de segurança do M1 (docs/qualidade/revisoes/2026-10-26-seguranca-m1.md).

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/escolar"
)

// Achado alto: o reaproveitamento por e-mail não pode dar a um regente acesso ao
// cadastro de família de outra turma.
func TestResponsavelDeOutraTurma(t *testing.T) {
	f := novaFixtura(t)
	outraRegente := f.usuario("Regente 5ºA", dominio.PerfilProfessor)
	turma5, err := f.svc.CriarTurma(ctx, f.admin, escolar.NovaTurma{AnoLetivoID: f.ano.ID, Nome: "5ºA", Turno: dominio.TurnoTarde, RegenteID: &outraRegente.UsuarioID})
	if err != nil {
		t.Fatal(err)
	}
	ana := f.aluno("Ana") // 4ºB
	mae, _ := f.svc.AdicionarResponsavel(ctx, f.regente, ana.ID, escolar.DadosResponsavel{
		Nome: ptr("Maria"), Telefone: ptr("41 99999-0000"), Email: ptr("maria@familia.com"), Principal: ptr(true)})
	beto, err := f.svc.CriarAluno(ctx, outraRegente, turma5.ID, escolar.DadosAluno{Nome: ptr("Beto"), DataNascimento: ptr(dominio.NovaData(2015, 1, 1))})
	if err != nil {
		t.Fatal(err)
	}

	_, err = f.svc.AdicionarResponsavel(ctx, outraRegente, beto.ID, escolar.DadosResponsavel{Nome: ptr("Sobrescrito"), Email: ptr("maria@familia.com")})
	if !errors.Is(err, dominio.NovoErro(dominio.TipoConflito, "EMAIL_RESPONSAVEL_EM_USO", "")) {
		t.Fatalf("a regente de outra turma não pode reaproveitar o cadastro: %v", err)
	}
	lista, _ := f.svc.Responsaveis(ctx, f.regente, ana.ID)
	if lista[0].Nome != "Maria" || lista[0].Telefone == nil {
		t.Fatalf("o cadastro original não pode ser alterado: %+v", lista[0])
	}

	// O administrador pode vincular o irmão de outra turma, sem sobrescrever os dados.
	vinc, err := f.svc.AdicionarResponsavel(ctx, f.admin, beto.ID, escolar.DadosResponsavel{Nome: ptr("Outro nome"), Email: ptr("maria@familia.com")})
	if err != nil || vinc.ID != mae.ID || vinc.Nome != "Maria" {
		t.Fatalf("admin vincula o cadastro existente sem sobrescrever: %+v %v", vinc, err)
	}

	// Cadastro compartilhado: a regente do 5ºA não altera nome e contatos...
	_, err = f.svc.AlterarResponsavel(ctx, outraRegente, beto.ID, mae.ID, escolar.DadosResponsavel{Email: ptr("intruso@mal.com")})
	if !errors.Is(err, dominio.NovoErro(dominio.TipoProibido, "RESPONSAVEL_COMPARTILHADO", "")) {
		t.Fatalf("cadastro compartilhado com outra turma: %v", err)
	}
	// ...mas pode marcar o principal do seu aluno.
	if p, err := f.svc.AlterarResponsavel(ctx, outraRegente, beto.ID, mae.ID, escolar.DadosResponsavel{Principal: ptr(true)}); err != nil || !p.Principal {
		t.Fatalf("marcar principal no próprio aluno: %v", err)
	}
	if lista, _ := f.svc.Responsaveis(ctx, f.regente, ana.ID); *lista[0].Email != "maria@familia.com" {
		t.Fatal("o e-mail da família não pode mudar")
	}
}

// Achado baixo: dois "principal" em paralelo não podem virar erro 500.
func TestPrincipalConcorrente(t *testing.T) {
	f := novaFixtura(t)
	a := f.aluno("Ana")
	for rodada := 0; rodada < 5; rodada++ {
		var wg sync.WaitGroup
		erros := make(chan error, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, err := f.svc.AdicionarResponsavel(ctx, f.regente, a.ID, escolar.DadosResponsavel{Nome: ptr("R" + string(rune('A'+i))), Principal: ptr(true)})
				erros <- err
			}(i)
		}
		wg.Wait()
		close(erros)
		for err := range erros {
			var e *dominio.Erro
			if err != nil && !errors.As(err, &e) {
				t.Fatalf("erro inesperado (seria 500): %v", err)
			}
		}
	}
	lista, _ := f.svc.Responsaveis(ctx, f.regente, a.ID)
	principais := 0
	for _, p := range lista {
		if p.Principal {
			principais++
		}
	}
	if principais != 1 {
		t.Fatalf("um único principal: %d", principais)
	}
}

// D-19: turma desativada é somente leitura para quem não é administrador.
func TestTurmaInativaSomenteLeitura(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.svc.AlterarTurma(ctx, f.admin, f.turma, escolar.AlteracaoTurma{Ativa: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.CriarAluno(ctx, f.regente, f.turma, escolar.DadosAluno{Nome: ptr("X"), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))})
	if !errors.Is(err, autorizacao.ErrTurmaInativa) {
		t.Fatalf("regente não escreve em turma inativa: %v", err)
	}
	if _, err := f.svc.Alunos(ctx, f.regente, f.turma, false); err != nil {
		t.Fatalf("leitura continua permitida: %v", err)
	}
	if _, err := f.svc.CriarAluno(ctx, f.admin, f.turma, escolar.DadosAluno{Nome: ptr("X"), DataNascimento: ptr(dominio.NovaData(2016, 1, 1))}); err != nil {
		t.Fatalf("admin continua podendo escrever: %v", err)
	}
}

func TestLimitesDeEntrada(t *testing.T) {
	f := novaFixtura(t)
	reg := f.regente.UsuarioID
	_, err := f.svc.DefinirVinculos(ctx, f.admin, f.turma, []escolar.VinculoNovo{{DisciplinaID: f.mat, ProfessorID: &reg, CargaHoraria: ptr(40000)}})
	if !errors.Is(err, dominio.NovoErro(dominio.TipoRegraViolada, "CARGA_HORARIA_INVALIDA", "")) {
		t.Errorf("carga horária fora do smallint: %v", err)
	}
	a := f.aluno("Ana")
	if err := f.svc.DesativarAluno(ctx, f.regente, a.ID, ptr(dominio.NovaData(1900, 1, 1))); !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("saída antes do nascimento: %v", err)
	}
	if err := f.svc.DesativarAluno(ctx, f.regente, a.ID, ptr(dominio.NovaData(2030, 1, 1))); !errors.Is(err, dominio.ErrValidacao) {
		t.Errorf("saída anos à frente: %v", err)
	}
}

// Achado funcional: corrigir o período à mão não pode travar a revisão das datas,
// e dias não corrigidos acompanham a mudança de datas.
func TestPeriodosAposCorrecao(t *testing.T) {
	f := novaFixtura(t)
	if _, err := f.svc.IncluirDias(ctx, f.regente, f.turma, escolar.NovosDias{Datas: []dominio.Data{data(4, 23), data(4, 24)}}); err != nil {
		t.Fatal(err)
	}
	cal, _ := f.svc.Calendario(ctx, f.regente, f.turma, 0)
	if _, err := f.svc.AlterarDia(ctx, f.regente, cal.Dias[0].ID, escolar.AlteracaoDia{PeriodoNumero: ptr(2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, ano2026().Periodos); err != nil {
		t.Fatalf("mesmos bimestres depois de uma correção manual: %v", err)
	}
	// Antecipa o fim do 1º período: o dia 24/04 (não corrigido) passa ao 2º.
	novo := ano2026().Periodos
	novo[0].Fim, novo[1].Inicio = data(4, 23), data(4, 24)
	if _, err := f.svc.AtualizarPeriodos(ctx, f.admin, f.ano.ID, novo); err != nil {
		t.Fatal(err)
	}
	cal, _ = f.svc.Calendario(ctx, f.regente, f.turma, 0)
	if cal.Dias[0].PeriodoNumero != 2 || !cal.Dias[0].PeriodoCorrigido || cal.Dias[1].PeriodoNumero != 2 {
		t.Fatalf("23/04 mantém a correção; 24/04 é rederivado para o 2º: %+v", cal.Dias)
	}
}

// LGPD: a auditoria guarda só o que mudou e mascara contatos.
func TestMinimizacaoNaAuditoria(t *testing.T) {
	f := novaFixtura(t)
	a := f.aluno("Ana")
	if _, err := f.svc.AlterarAluno(ctx, f.regente, a.ID, escolar.DadosAluno{Observacoes: ptr("Lê com fluência.")}); err != nil {
		t.Fatal(err)
	}
	var novo string
	_ = f.banco.Pool.QueryRow(ctx, `SELECT valor_novo::text FROM auditoria WHERE entidade = 'aluno' AND acao = 'alteracao'`).Scan(&novo)
	if strings.Contains(novo, "nome") || strings.Contains(novo, "dataNascimento") || !strings.Contains(novo, "observacoes") {
		t.Fatalf("só o campo alterado vai para a auditoria: %s", novo)
	}
	if _, err := f.svc.AdicionarResponsavel(ctx, f.regente, a.ID, escolar.DadosResponsavel{
		Nome: ptr("Maria"), Telefone: ptr("41 99999-1234"), Email: ptr("maria@familia.com")}); err != nil {
		t.Fatal(err)
	}
	_ = f.banco.Pool.QueryRow(ctx, `SELECT valor_novo::text FROM auditoria WHERE entidade = 'responsavel'`).Scan(&novo)
	if strings.Contains(novo, "99999") || strings.Contains(novo, "maria@") || !strings.Contains(novo, "****1234") || !strings.Contains(novo, "m***@familia.com") {
		t.Fatalf("contatos mascarados na auditoria: %s", novo)
	}
}
