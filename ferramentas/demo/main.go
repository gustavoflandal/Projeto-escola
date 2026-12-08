// Comando demo: recria um banco de DEMONSTRAÇÃO com dados fictícios, usado
// para gerar as capturas de tela (docs/telas/) e para apresentar o sistema.
//
//	ALCANCE_BANCO_URL=postgres://.../alcance_demo go run ./ferramentas/demo
//
// Por segurança, só aceita bancos cujo nome termina em "_demo": o esquema é
// apagado e recriado a cada execução. Nenhum dado real de aluno é usado; os
// nomes são inventados.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/aplicacao"
	"alcance/internal/config"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/escolar"
)

// motorDemo é o motor de auditoria que todos os armazéns da demonstração usam.
var motorDemo aplicacao.Preparador

// SenhaDemo é a senha de todas as contas de demonstração.
const SenhaDemo = "Demonstracao-2026"

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

// configDemo só aceita bancos cujo nome efetivo (como o pgx o interpreta, inclusive
// por parâmetros como ?dbname=) termina em _demo, e nunca em produção.
func configDemo(banco, ambiente string) (*pgx.ConnConfig, error) {
	if ambiente == "producao" {
		return nil, fmt.Errorf("a demonstração não roda com ALCANCE_AMBIENTE=producao")
	}
	cfg, err := pgx.ParseConfig(banco)
	if err != nil || !strings.HasSuffix(cfg.Database, "_demo") {
		return nil, fmt.Errorf("ALCANCE_BANCO_URL precisa apontar para um banco cujo nome termina em _demo")
	}
	return cfg, nil
}

func executar() error {
	ctx := context.Background()
	banco := os.Getenv("ALCANCE_BANCO_URL")
	// Trava dupla antes de apagar o esquema: o nome efetivo do banco, como o pgx o
	// interpreta (não o caminho da URL), e o banco realmente conectado.
	cfg, err := configDemo(banco, os.Getenv("ALCANCE_AMBIENTE"))
	if err != nil {
		return err
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	var atual string
	if err := conn.QueryRow(ctx, "SELECT current_database()").Scan(&atual); err != nil || !strings.HasSuffix(atual, "_demo") {
		_ = conn.Close(ctx)
		return fmt.Errorf("o banco conectado (%q) não é de demonstração", atual)
	}
	if _, err := conn.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		return fmt.Errorf("recriar esquema: %w", err)
	}
	_ = conn.Close(ctx)
	if err := repositorio.Migrar(banco, "up"); err != nil {
		return err
	}
	b, err := repositorio.Conectar(ctx, banco)
	if err != nil {
		return err
	}
	defer b.Fechar()

	// A auditoria é gravada pelo motor real (ADR-0018). O segredo vem da mesma leitura que o
	// servidor, o criar-admin e o extrator usam: com ALCANCE_AUDITORIA_SEGREDO definida, a
	// trilha nasce selada pelo segredo da instância e o servidor sobe sem recusar a cadeia
	// (ConferirSegredo, contrato M7b 7.3). Sem a variável, em desenvolvimento, cai no segredo
	// público e a verificação vale como "atenção", não como prova.
	cfgAuditoria, err := config.LerAuditoria()
	if err != nil {
		return err
	}
	mr, err := aplicacao.NovoMotorReal(cfgAuditoria.AuditoriaSegredo, b, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		return err
	}
	motorDemo = mr.Motor

	// Data fixa no 4º período: todos os períodos anteriores têm dados completos.
	hoje := time.Date(2026, 10, 27, 9, 0, 0, 0, time.Local)
	svc := escolar.Novo(aplicacao.ArmazemEscolar{Banco: b, Auditoria: motorDemo}, func() time.Time { return hoje })
	r := b.Repos()

	conta := func(nome, email string, perfil dominio.Perfil) dominio.Ator {
		hash, err := autenticacao.GerarHashSenha(SenhaDemo)
		if err != nil {
			panic(err)
		}
		id, err := r.CriarUsuario(ctx, dominio.Usuario{Nome: nome, Email: email, Perfil: perfil, Ativo: true}, hash)
		if err != nil {
			panic(err)
		}
		return dominio.Ator{UsuarioID: id, Perfil: perfil}
	}
	admin := conta("Secretaria Escolar", "admin@demo.alcance", dominio.PerfilAdministrador)
	coordenacao := conta("Coordenação Pedagógica", "coordenacao@demo.alcance", dominio.PerfilCoordenacao)
	regente := conta("Helena Duarte", "helena@demo.alcance", dominio.PerfilProfessor)
	ingles := conta("Rafael Moreira", "rafael@demo.alcance", dominio.PerfilProfessor)
	outraRegente := conta("Beatriz Campos", "beatriz@demo.alcance", dominio.PerfilProfessor)
	instrutor := conta("Carlos Educação Física", "instrutor@demo.alcance", dominio.PerfilInstrutor)

	e, _ := svc.Escola(ctx)
	e.Nome, e.CNPJ, e.Endereco = "Escola Municipal Horizonte (demonstração)", "00.000.000/0001-00", "Rua das Acácias, 100"
	if _, err := svc.AtualizarEscola(ctx, admin, e); err != nil {
		return fmt.Errorf("atualizar escola: %w", err)
	}

	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	p := func(n int) *int { return &n }
	ano, err := svc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24), DiasPrevistos: p(49)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10), DiasPrevistos: p(53)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2), DiasPrevistos: p(48)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18), DiasPrevistos: p(52)},
	}})
	if err != nil {
		return fmt.Errorf("criar ano letivo: %w", err)
	}

	discs, _ := svc.Disciplinas(ctx, false)
	porNome := map[string]uuid.UUID{}
	for _, disc := range discs {
		porNome[disc.Nome] = disc.ID
	}

	turma, err := svc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha, RegenteID: &regente.UsuarioID})
	if err != nil {
		return fmt.Errorf("criar turma 4ºB: %w", err)
	}
	reg, ing := regente.UsuarioID, ingles.UsuarioID
	vinculos := []escolar.VinculoNovo{{DisciplinaID: porNome["Língua Inglesa"], ProfessorID: &ing}, {DisciplinaID: porNome["Educação Física"]}}
	for _, n := range []string{"Língua Portuguesa", "Arte", "Matemática", "História", "Geografia", "Ciências"} {
		vinculos = append(vinculos, escolar.VinculoNovo{DisciplinaID: porNome[n], ProfessorID: &reg})
	}
	if _, err := svc.DefinirVinculos(ctx, admin, turma.ID, vinculos); err != nil {
		return fmt.Errorf("vinculos 4ºB: %w", err)
	}
	outra, err := svc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano.ID, Nome: "5ºA", Turno: dominio.TurnoTarde, RegenteID: &outraRegente.UsuarioID})
	if err != nil {
		return fmt.Errorf("criar turma 5ºA: %w", err)
	}
	ob := outraRegente.UsuarioID
	if _, err := svc.DefinirVinculos(ctx, admin, outra.ID, []escolar.VinculoNovo{{DisciplinaID: porNome["Matemática"], ProfessorID: &ob}}); err != nil {
		return fmt.Errorf("vinculos 5ºA: %w", err)
	}

	// Nomes inventados (nenhum aluno real).
	alunos := []struct {
		nome, nascimento, responsavel, parentesco, email string
	}{
		{"Alice Ferreira Prado", "2016-02-14", "Marta Prado", "mãe", "marta.prado@exemplo.com"},
		{"Bento Araújo Lins", "2016-05-03", "Carlos Lins", "pai", ""},
		{"Cecília Torres Mota", "2016-01-22", "Joana Mota", "mãe", "joana.mota@exemplo.com"},
		{"Davi Nogueira Sá", "2016-07-30", "", "", ""},
		{"Elisa Rocha Batista", "2016-03-11", "Paulo Batista", "pai", ""},
		{"Felipe Cardoso Neves", "2016-09-05", "Rita Neves", "avó", ""},
		{"Gabriela Pires Leal", "2016-04-18", "Sônia Leal", "mãe", "sonia.leal@exemplo.com"},
		{"Heitor Vasconcelos", "2016-11-02", "", "", ""},
		{"Íris Monteiro Gil", "2016-06-25", "Tânia Gil", "mãe", ""},
		{"João Pedro Ramos", "2016-08-09", "Marcos Ramos", "pai", ""},
		{"Lívia Antunes Rego", "2016-10-14", "Clara Rego", "mãe", ""},
		{"Mateus Oliveira Cruz", "2016-12-01", "", "", ""},
	}
	var ultimo dominio.Aluno
	for _, a := range alunos {
		nasc, _ := dominio.LerData(a.nascimento)
		nome := a.nome
		al, err := svc.CriarAluno(ctx, admin, turma.ID, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
		if err != nil {
			return fmt.Errorf("criar aluno %s: %w", nome, err)
		}
		ultimo = al
		if a.responsavel != "" {
			principal := true
			dados := escolar.DadosResponsavel{Nome: &a.responsavel, Parentesco: &a.parentesco, Principal: &principal}
			tel := "(41) 9" + fmt.Sprintf("%04d-%04d", al.Numero*137%10000, al.Numero*791%10000)
			dados.Telefone = &tel
			if a.email != "" {
				dados.Email = &a.email
			}
			if _, err := svc.AdicionarResponsavel(ctx, admin, al.ID, dados); err != nil {
				return fmt.Errorf("responsavel de %s: %w", a.nome, err)
			}
		}
	}
	// Um aluno transferido, para mostrar a desativação com data de saída.
	saida := d(3, 6)
	if err := svc.DesativarAluno(ctx, admin, ultimo.ID, &saida); err != nil {
		return fmt.Errorf("desativar aluno: %w", err)
	}

	// Calendário: dias úteis dos 4 períodos (pula férias de julho e recesso).
	for _, intervalo := range [][2]dominio.Data{
		{d(2, 9), d(4, 24)},
		{d(4, 27), d(7, 10)},
		{d(7, 27), d(10, 2)},
		{d(10, 5), d(12, 18)},
	} {
		n := escolar.NovosDias{}
		n.Intervalo = &struct {
			Inicio     dominio.Data `json:"inicio"`
			Fim        dominio.Data `json:"fim"`
			DiasSemana []int        `json:"diasSemana"`
		}{Inicio: intervalo[0], Fim: intervalo[1]}
		if _, err := svc.IncluirDias(ctx, admin, turma.ID, n); err != nil {
			return fmt.Errorf("incluir dias: %w", err)
		}
	}
	cal, _ := svc.Calendario(ctx, regente, turma.ID, 1)
	motivo := "Carnaval"
	nao := false
	for _, dia := range cal.Dias {
		if s := dia.Data.String(); s == "2026-02-16" || s == "2026-02-17" {
			if _, err := svc.AlterarDia(ctx, admin, dia.ID, escolar.AlteracaoDia{Letivo: &nao, MotivoNaoLetivo: &motivo}); err != nil {
				return fmt.Errorf("alterar dia (carnaval): %w", err)
			}
		}
	}

	turma7, laura, docentes7, err := turmaPorDisciplina(ctx, svc, admin, coordenacao, conta, ano.ID, porNome)
	if err != nil {
		return fmt.Errorf("turma por disciplina: %w", err)
	}
	if err := semearDiario(ctx, b, svc, hoje, admin, regente, coordenacao, laura, docentes7, turma.ID, turma7, porNome); err != nil {
		return fmt.Errorf("diario: %w", err)
	}
	if err := semearAvaliacao(ctx, b, svc, admin, regente, laura, turma.ID, turma7, porNome); err != nil {
		return fmt.Errorf("avaliacao: %w", err)
	}
	if err := semearFechamentos(ctx, b, svc, admin, laura, turma.ID, turma7, porNome); err != nil {
		return err
	}

	dirAnexos := os.Getenv("ALCANCE_DIR_ANEXOS")
	if dirAnexos == "" {
		dirAnexos = "./dados/anexos"
	}
	if err := semearAnexos(ctx, b, regente, laura, turma.ID, turma7, dirAnexos); err != nil {
		return err
	}

	svcContraturno := contraturno.Novo(aplicacao.ArmazemContraturno{Banco: b, Auditoria: motorDemo})
	alunosDemo, _ := svc.Alunos(ctx, regente, turma.ID, false)
	if err := semearContraturno(ctx, svcContraturno, admin, coordenacao, instrutor, hoje, alunosDemo); err != nil {
		return err
	}

	// Anos de 2027 (perfil 1–10 com tabela, conceito e ajuste da nota final) e de 2028 (perfil livre),
	// só para as capturas do M8. Antes da auditoria da demonstração; o 4ºB não muda.
	if err := semearAnosM8(ctx, b, motorDemo, svc, admin, outraRegente, porNome); err != nil {
		return err
	}

	// Avaliação por notas (M9a): o 8ºA de 2026 e uma disciplina do 6ºC de 2027. Só em alcance_demo: em
	// qualquer outro banco *_demo (alcance_equiv_demo, por exemplo) é pulada, e os valores dele não mudam.
	if semearNotasNoBanco(atual) {
		if err := semearNotas(ctx, b, svc, admin, coordenacao, docentes7, ano.ID, porNome); err != nil {
			return fmt.Errorf("notas do 8ºA: %w", err)
		}
		turma6C, err := turmaPorNome(ctx, svc, admin, "6ºC")
		if err != nil {
			return err
		}
		if err := semearNotas2027(ctx, b, svc, admin, outraRegente, turma6C, porNome); err != nil {
			return fmt.Errorf("notas do 6ºC: %w", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "aviso: a semeadura de notas (8ºA) roda só em %s; pulada em %s\n", bancoDasNotas, atual)
	}

	if err := semearAuditoria(ctx, b, mr.Motor, admin, coordenacao, regente, laura, turma.ID, turma7, porNome); err != nil {
		return err
	}
	// Seed de volume (D-91): escola média com 18 turmas. Só em alcance_demo, como a semeadura de notas.
	if semearVolumeNoBanco(atual) {
		// O selador roda junto com o seed, como na aplicação (um passe por segundo): o volume gera centenas de
		// milhares de registros de auditoria, e selar tudo só no fim levaria vários minutos.
		ctxSelador, paraSelador := context.WithCancel(ctx)
		selou := make(chan struct{})
		go func() { defer close(selou); mr.Selador.Executar(ctxSelador) }()
		err := semearVolume(ctx, b, svc, hoje, ano.ID, admin, coordenacao, conta, porNome)
		paraSelador()
		<-selou
		if err != nil {
			return fmt.Errorf("seed de volume: %w", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "aviso: o seed de volume roda só em %s; pulado em %s\n", bancoDasNotas, atual)
	}
	// Esvazia a fila e sela as duas cadeias antes de entregar o banco.
	encerrar, cancela := context.WithTimeout(ctx, 15*time.Minute) // o seed de volume gera centenas de milhares de registros a selar
	defer cancela()
	if err := mr.Motor.Encerrar(encerrar); err != nil {
		return fmt.Errorf("encerrar o motor de auditoria: %w", err)
	}
	if err := mr.Selador.Passada(encerrar); err != nil {
		return fmt.Errorf("selar a auditoria: %w", err)
	}

	fmt.Println("Banco de demonstração pronto. Contas (senha " + SenhaDemo + "):")
	fmt.Println("  admin@demo.alcance (administração), coordenacao@demo.alcance,")
	fmt.Println("  helena@demo.alcance (regente do 4ºB), rafael@demo.alcance (Língua Inglesa),")
	fmt.Println("  laura@demo.alcance (Matemática no 7ºA, turma por disciplina)")
	fmt.Println("  instrutor@demo.alcance (contraturno)")
	fmt.Println("  beatriz@demo.alcance (regente do 2ºC e do 6ºC de 2027, perfil 1–10 com tabela e ajuste da nota final)")
	return nil
}

// turmaPorDisciplina cria o 7ºA, sem regente, com um professor por disciplina
// (ADR-0014); a coordenação cadastra os alunos. Cria também professores a mais,
// para a lista de usuários passar de uma página (ADR-0013).
func turmaPorDisciplina(ctx context.Context, svc *escolar.Servico, admin, coordenacao dominio.Ator,
	conta func(nome, email string, perfil dominio.Perfil) dominio.Ator, anoID uuid.UUID, porNome map[string]uuid.UUID) (uuid.UUID, dominio.Ator, map[string]dominio.Ator, error) {
	professores := []struct{ nome, email, disciplina string }{
		{"Laura Mendes", "laura@demo.alcance", "Matemática"},
		{"Otávio Brandão", "otavio@demo.alcance", "Língua Portuguesa"},
		{"Priscila Andrade", "priscila@demo.alcance", "História"},
		{"Renan Siqueira", "renan@demo.alcance", "Geografia"},
		{"Sabrina Teles", "sabrina@demo.alcance", "Ciências"},
		{"Tiago Fontes", "tiago@demo.alcance", "Arte"},
		{"Úrsula Campos", "ursula@demo.alcance", "Educação Física"},
		{"Vítor Amaral", "vitor@demo.alcance", "Língua Inglesa"},
	}
	turma, err := svc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: anoID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina})
	if err != nil {
		return uuid.Nil, dominio.Ator{}, nil, err
	}
	var vinculos []escolar.VinculoNovo
	var laura dominio.Ator
	docentes := map[string]dominio.Ator{} // por disciplina
	for i, p := range professores {
		a := conta(p.nome, p.email, dominio.PerfilProfessor)
		docentes[p.disciplina] = a
		if i == 0 {
			laura = a
		}
		vinculos = append(vinculos, escolar.VinculoNovo{DisciplinaID: porNome[p.disciplina], ProfessorID: &a.UsuarioID})
	}
	if _, err := svc.DefinirVinculos(ctx, admin, turma.ID, vinculos); err != nil {
		return uuid.Nil, dominio.Ator{}, nil, err
	}
	// Professores substitutos, sem turma.
	for i, nome := range []string{"Adriana Lopes", "Bruno Teixeira", "Camila Rezende", "Diego Farias", "Eduarda Pacheco",
		"Fábio Queiroz", "Giovana Lacerda", "Hugo Barreto", "Isadora Valente", "Júlio Prates", "Kátia Moura",
		"Leonardo Dias", "Mirela Castro", "Nilo Barros", "Olga Ventura"} {
		conta(nome, fmt.Sprintf("substituto%02d@demo.alcance", i+1), dominio.PerfilProfessor)
	}
	// Nomes inventados (nenhum aluno real); mais de 25, para a lista paginar.
	nomes := []string{"Ana Clara Bastos", "Arthur Menezes", "Beatriz Lobo", "Caio Henrique Paz", "Carolina Seixas",
		"Daniel Quintana", "Emanuelly Rios", "Enzo Gabriel Faria", "Fernanda Lima", "Gael Moraes", "Giulia Aragão",
		"Gustavo Rangel", "Helena Sampaio", "Isaac Bittencourt", "Isabela Furtado", "Joaquim Damasceno", "Júlia Couto",
		"Kevin Albuquerque", "Larissa Peixoto", "Lorenzo Viana", "Manuela Godoy", "Miguel Tavares", "Nicole Brito",
		"Pedro Henrique Sales", "Rafaela Duarte", "Samuel Caldas", "Sofia Marinho", "Valentina Cunha"}
	for i, n := range nomes {
		nome := n
		nasc := dominio.NovaData(2013, time.Month(i%12+1), i%27+1)
		if _, err := svc.CriarAluno(ctx, coordenacao, turma.ID, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc}); err != nil {
			return uuid.Nil, dominio.Ator{}, nil, err
		}
	}
	return turma.ID, laura, docentes, nil
}
