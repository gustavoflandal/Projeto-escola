package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/notas"
)

// Seed de volume (D-91): uma escola média, com cara de escola real, junto com a demonstração atual. Serve para
// ver grades cheias, listas longas e medir o desempenho (RNF-01 e RNF-05). Dados fictícios e reprodutíveis
// (semente fixa). Só roda em alcance_demo, como a semeadura de notas: em outro banco *_demo é pulada.
//
// Tudo passa pelos serviços; a nota nunca é gravada aqui, só os lançamentos. Detalhes em
// docs/engenharia/ambiente-de-desenvolvimento.md.

const (
	// sementeVolume fixa o gerador pseudoaleatório: o mesmo banco sai a cada execução.
	sementeVolume        uint64 = 20261027
	alunosPorTurmaVolume        = 28
)

// letrasVolume são as letras das turmas do volume: a demonstração atual só usa A, B e C
// (4ºB, 5ºA, 7ºA, 8ºA; 2ºC e 6ºC de 2027), então D e E nunca colidem.

var letrasVolume = []string{"D", "E"}

// disciplinasVolume é a lista das oito disciplinas do 1º ao 9º ano.
var disciplinasVolume = []string{"Língua Portuguesa", "Matemática", "Ciências", "História", "Geografia", "Arte", "Educação Física", "Língua Inglesa"}

// semearVolumeNoBanco diz se o seed de volume roda no banco conectado (nome exato, e não o sufixo).
func semearVolumeNoBanco(atual string) bool { return atual == bancoDasNotas }

var primeirosNomes = []string{
	"Ana", "Arthur", "Beatriz", "Benício", "Bruna", "Caio", "Camila", "Cecília", "Davi", "Débora", "Diego", "Eduarda",
	"Elisa", "Enzo", "Esther", "Fábio", "Felipe", "Fernanda", "Gabriel", "Gabriela", "Guilherme", "Heitor", "Helena",
	"Igor", "Isabela", "Ísis", "Joaquim", "João", "Júlia", "Kauê", "Laís", "Larissa", "Leandro", "Letícia", "Lorena",
	"Lucas", "Luiza", "Manuela", "Marcela", "Mateus", "Melissa", "Miguel", "Murilo", "Natália", "Nicolas", "Olívia",
	"Otávio", "Paulo", "Pietra", "Rafael", "Rafaela", "Renato", "Sara", "Sofia", "Tales", "Théo", "Valentina", "Vinícius",
	"Yasmin", "Yuri",
}

var sobrenomes = []string{
	"Almeida", "Andrade", "Barbosa", "Batista", "Borges", "Braga", "Cardoso", "Carvalho", "Castro", "Coelho", "Correia",
	"Costa", "Dantas", "Duarte", "Esteves", "Farias", "Ferraz", "Freitas", "Garcia", "Gomes", "Guimarães", "Lacerda",
	"Machado", "Magalhães", "Maia", "Medeiros", "Mendonça", "Miranda", "Moreira", "Nascimento", "Nunes", "Pacheco",
	"Pereira", "Queiroz", "Ramos", "Ribeiro", "Rezende", "Salgado", "Sampaio", "Siqueira", "Tavares", "Teixeira",
	"Valadares", "Vasques", "Viana", "Xavier",
}

// geradorNomes entrega nomes completos inventados e distintos entre si.
type geradorNomes struct {
	rng   *rand.Rand
	usado map[string]bool
}

func (g *geradorNomes) proximo() string {
	for {
		n := primeirosNomes[g.rng.IntN(len(primeirosNomes))] + " " + sobrenomes[g.rng.IntN(len(sobrenomes))] + " " + sobrenomes[g.rng.IntN(len(sobrenomes))]
		if !g.usado[n] {
			g.usado[n] = true
			return n
		}
	}
}

// conteudosVolume são os temas de aula por disciplina, em rodízio.
var conteudosVolume = map[string][]string{
	"Língua Portuguesa": {"Leitura e interpretação de texto narrativo", "Produção de texto: relato pessoal", "Classes de palavras: substantivo e adjetivo",
		"Ortografia e acentuação", "Poema: versos, estrofes e rimas", "Pontuação e sentido do texto", "Notícia e reportagem: estrutura e finalidade", "Revisão e reescrita coletiva"},
	"Matemática": {"Operações com números naturais", "Frações e números decimais", "Resolução de problemas do cotidiano", "Geometria: figuras planas",
		"Medidas de comprimento, massa e capacidade", "Porcentagem e proporção", "Leitura de gráficos e tabelas", "Expressões e equações simples"},
	"Ciências": {"Seres vivos e ambiente", "Corpo humano e saúde", "Estados físicos da matéria", "Ciclo da água", "Solo, plantas e alimentação",
		"Sistema solar e movimentos da Terra", "Energia e ecossistemas", "Experimento em grupo e relatório"},
	"História": {"Fontes históricas e memória", "Povos originários do Brasil", "Chegada dos portugueses e colonização", "Vida em comunidade e patrimônio",
		"Mudanças e permanências no tempo", "Cultura e diversidade", "Linha do tempo da família", "Trabalho e sociedade"},
	"Geografia": {"Paisagens naturais e culturais", "Orientação e pontos cardeais", "Mapas, legendas e escalas", "Campo e cidade",
		"Relevo, clima e vegetação", "Atividades econômicas", "População e migrações", "Cuidados com o ambiente"},
	"Arte": {"Linguagens visuais: cor e forma", "Teatro e expressão corporal", "Música: ritmo e melodia", "Dança e cultura popular",
		"Desenho de observação", "Colagem e materiais reciclados", "Artistas brasileiros", "Mostra de trabalhos"},
	"Educação Física": {"Jogos cooperativos", "Aquecimento e alongamento", "Atletismo: corrida e salto", "Esportes coletivos: regras básicas",
		"Ginástica e equilíbrio", "Brincadeiras populares", "Dança e ritmo", "Respeito e trabalho em equipe"},
	"Língua Inglesa": {"Greetings and introductions", "Numbers and colors", "Classroom objects", "Family members", "Daily routine",
		"Animals and food", "Simple questions and answers", "Songs and vocabulary review"},
}

// turmaVolume reúne o que cada turma precisa nas etapas seguintes.
type turmaVolume struct {
	indice   int
	serie    int
	nome     string
	porDisc  bool
	id       uuid.UUID
	regente  dominio.Ator
	docentes map[string]dominio.Ator // por disciplina: quem lança e fecha
	alunos   []dominio.Aluno
	// habilidade de cada aluno (distribuição normal): decide NA nos objetivos e a nota nas provas.
	habilidade []float64
	// taxaFalta é a probabilidade de falta de cada aluno em cada aula.
	taxaFalta []float64
}

// gestor é quem cuida da turma: o regente nos anos iniciais; a coordenação na turma por disciplina.
func (t *turmaVolume) gestor(coordenacao dominio.Ator) dominio.Ator {
	// D-179: gestão de alunos, responsáveis e calendário é só admin/coordenação.
	return coordenacao
}

func limitar(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// semearVolume cria a escola média: 1º ao 9º ano, duas turmas por série, 28 alunos por turma.
func semearVolume(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico, hoje time.Time, anoID uuid.UUID,
	admin, coordenacao dominio.Ator, conta func(nome, email string, perfil dominio.Perfil) dominio.Ator, porNome map[string]uuid.UUID) error {
	inicio := time.Now()
	initDiscIDParaNome(porNome)
	raiz := rand.New(rand.NewPCG(sementeVolume, 1))
	nomes := &geradorNomes{rng: raiz, usado: map[string]bool{}}

	// Professores: um regente por turma dos anos iniciais e, por disciplina, um professor para cada letra de
	// turma (as duas turmas da mesma letra, em séries diferentes, ficam com o mesmo professor).
	seq := 0
	novoProfessor := func() dominio.Ator {
		seq++
		return conta(nomes.proximo(), fmt.Sprintf("professor%02d@demo.alcance", seq), dominio.PerfilProfessor)
	}
	porLetra := map[string][]dominio.Ator{} // disciplina -> um professor por letra
	for _, disc := range disciplinasVolume {
		for range letrasVolume {
			porLetra[disc] = append(porLetra[disc], novoProfessor())
		}
	}

	// Turmas, vínculos e alunos (sequencial: poucos milhares de linhas).
	var turmas []*turmaVolume
	for serie := 1; serie <= 9; serie++ {
		for li, letra := range letrasVolume {
			t := &turmaVolume{indice: len(turmas), serie: serie, nome: fmt.Sprintf("%dº%s", serie, letra), porDisc: serie >= 6,
				docentes: map[string]dominio.Ator{}}
			turno := dominio.TurnoManha
			if li == 1 {
				turno = dominio.TurnoTarde
			}
			nova := escolar.NovaTurma{AnoLetivoID: anoID, Nome: t.nome, Turno: turno,
				Serie: &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: serie}}
			var vinculos []escolar.VinculoNovo
			if t.porDisc {
				nova.Organizacao = dominio.OrganizacaoPorDisciplina
				for _, disc := range disciplinasVolume {
					a := porLetra[disc][li]
					t.docentes[disc] = a
					vinculos = append(vinculos, escolar.VinculoNovo{DisciplinaID: porNome[disc], ProfessorID: &a.UsuarioID})
				}
			} else {
				t.regente = novoProfessor()
				nova.RegenteID = &t.regente.UsuarioID
				for _, disc := range disciplinasVolume {
					// Inglês e Educação Física têm professor próprio no vínculo, mas na turma com regente só o
					// regente e a administração lançam (ADR-0015): quem lança essas duas é a administração,
					// como no 4ºB da demonstração.
					a, lanca := t.regente, t.regente
					if disc == "Língua Inglesa" || disc == "Educação Física" {
						a, lanca = porLetra[disc][li], admin
					}
					t.docentes[disc] = lanca
					vinculos = append(vinculos, escolar.VinculoNovo{DisciplinaID: porNome[disc], ProfessorID: &a.UsuarioID})
				}
			}
			criada, err := esc.CriarTurma(ctx, admin, nova)
			if err != nil {
				return fmt.Errorf("turma %s: %w", t.nome, err)
			}
			t.id = criada.ID
			if _, err := esc.DefinirVinculos(ctx, admin, t.id, vinculos); err != nil {
				return fmt.Errorf("vínculos de %s: %w", t.nome, err)
			}
			if err := alunosDaTurmaVolume(ctx, esc, t.gestor(coordenacao), t, nomes, raiz); err != nil {
				return err
			}
			if err := calendarioDaTurmaVolume(ctx, esc, t.gestor(coordenacao), t); err != nil {
				return err
			}
			turmas = append(turmas, t)
		}
	}
	preparo := time.Since(inicio)

	// Ano inteiro de dados: uma turma por vez, em paralelo (cada turma só toca nos próprios dados).
	trabalhadores := min(max(runtime.NumCPU(), 2), 12)
	fila := make(chan *turmaVolume)
	var (
		grupo sync.WaitGroup
		trava sync.Mutex
		falha error
	)
	for range trabalhadores {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			for t := range fila {
				if err := dadosDaTurmaVolume(ctx, b, hoje, coordenacao, admin, t, porNome); err != nil {
					trava.Lock()
					if falha == nil {
						falha = fmt.Errorf("turma %s: %w", t.nome, err)
					}
					trava.Unlock()
				}
			}
		}()
	}
	for _, t := range turmas {
		fila <- t
	}
	close(fila)
	grupo.Wait()
	if falha != nil {
		return falha
	}
	fmt.Fprintf(os.Stderr, "seed de volume: %d turmas, %d alunos; preparo %s, ano inteiro %s (%d trabalhadores)\n",
		len(turmas), len(turmas)*alunosPorTurmaVolume, preparo.Round(time.Second), (time.Since(inicio) - preparo).Round(time.Second), trabalhadores)
	return nil
}

// alunosDaTurmaVolume cadastra os 28 alunos (com responsável em cerca de 70%) e sorteia a habilidade e a taxa
// de falta de cada um: a maioria com poucas faltas, três em nível moderado e dois em risco de reprovação por
// frequência (menos de 75% de presença).
func alunosDaTurmaVolume(ctx context.Context, esc *escolar.Servico, ator dominio.Ator, t *turmaVolume, nomes *geradorNomes, rng *rand.Rand) error {
	nascAno := 2026 - (5 + t.serie)
	parentescos := []string{"mãe", "pai", "avó", "avô", "tia"}
	for i := 0; i < alunosPorTurmaVolume; i++ {
		nome := nomes.proximo()
		nasc := dominio.NovaData(nascAno, time.Month(rng.IntN(12)+1), rng.IntN(27)+1)
		al, err := esc.CriarAluno(ctx, ator, t.id, escolar.DadosAluno{Nome: &nome, DataNascimento: &nasc})
		if err != nil {
			return fmt.Errorf("aluno %s: %w", nome, err)
		}
		t.alunos = append(t.alunos, al)
		t.habilidade = append(t.habilidade, rng.NormFloat64())
		if rng.IntN(100) < 70 {
			resp := primeirosNomes[rng.IntN(len(primeirosNomes))] + " " + sobrenomes[rng.IntN(len(sobrenomes))]
			parentesco := parentescos[rng.IntN(len(parentescos))]
			principal := true
			tel := fmt.Sprintf("(41) 9%04d-%04d", rng.IntN(10000), rng.IntN(10000))
			dados := escolar.DadosResponsavel{Nome: &resp, Parentesco: &parentesco, Principal: &principal, Telefone: &tel}
			if rng.IntN(100) < 40 {
				email := fmt.Sprintf("responsavel.%s%d@exemplo.com", t.nome, i+1)
				dados.Email = &email
			}
			if _, err := esc.AdicionarResponsavel(ctx, ator, al.ID, dados); err != nil {
				return fmt.Errorf("responsável de %s: %w", nome, err)
			}
		}
	}
	// Faltas: dois alunos em risco (cerca de 30%), três moderados (cerca de 15%), o resto com 1 a 6%.
	t.taxaFalta = make([]float64, alunosPorTurmaVolume)
	for i := range t.taxaFalta {
		t.taxaFalta[i] = 0.01 + rng.Float64()*0.05
	}
	for k, i := range rng.Perm(alunosPorTurmaVolume)[:5] {
		if k < 2 {
			t.taxaFalta[i] = 0.28 + rng.Float64()*0.08
		} else {
			t.taxaFalta[i] = 0.12 + rng.Float64()*0.06
		}
	}
	return nil
}

// calendarioDaTurmaVolume inclui os dias úteis dos quatro períodos (pula as férias de julho) e marca o Carnaval.
func calendarioDaTurmaVolume(ctx context.Context, esc *escolar.Servico, ator dominio.Ator, t *turmaVolume) error {
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	for _, intervalo := range [][2]dominio.Data{{d(2, 9), d(4, 24)}, {d(4, 27), d(7, 10)}, {d(7, 27), d(10, 2)}, {d(10, 5), d(12, 18)}} {
		n := escolar.NovosDias{}
		n.Intervalo = &struct {
			Inicio     dominio.Data `json:"inicio"`
			Fim        dominio.Data `json:"fim"`
			DiasSemana []int        `json:"diasSemana"`
		}{Inicio: intervalo[0], Fim: intervalo[1]}
		if _, err := esc.IncluirDias(ctx, ator, t.id, n); err != nil {
			return fmt.Errorf("calendário de %s: %w", t.nome, err)
		}
	}
	cal, err := esc.Calendario(ctx, ator, t.id, 1)
	if err != nil {
		return err
	}
	motivo, nao := "Carnaval", false
	for _, dia := range cal.Dias {
		if s := dia.Data.String(); s == "2026-02-16" || s == "2026-02-17" {
			if _, err := esc.AlterarDia(ctx, ator, dia.ID, escolar.AlteracaoDia{Letivo: &nao, MotivoNaoLetivo: &motivo}); err != nil {
				return err
			}
		}
	}
	return nil
}

// dadosDaTurmaVolume lança o ano da turma: grade horária, chamada, conteúdo, objetivos, notas e fechamentos.
func dadosDaTurmaVolume(ctx context.Context, b *repositorio.Banco, hoje time.Time, coordenacao, admin dominio.Ator,
	t *turmaVolume, porNome map[string]uuid.UUID) error {
	rng := rand.New(rand.NewPCG(sementeVolume, uint64(100+t.indice)))
	inicio := time.Now()
	if err := chamadaEConteudoVolume(ctx, b, hoje, coordenacao, t, porNome, rng); err != nil {
		return fmt.Errorf("chamada e conteúdo: %w", err)
	}
	meio := time.Since(inicio)
	if err := avaliacaoVolume(ctx, b, admin, t, porNome, rng); err != nil {
		return fmt.Errorf("avaliação: %w", err)
	}
	fmt.Fprintf(os.Stderr, "  %s: chamada e conteúdo %s, avaliação %s\n", t.nome, meio.Round(time.Second), (time.Since(inicio) - meio).Round(time.Second))
	return nil
}

// diasLetivosVolume lista os dias úteis dos períodos, de 9/2 até o último dia anterior à data fixa da
// demonstração (24/10), sem o Carnaval.
func diasLetivosVolume() []dominio.Data {
	var dias []dominio.Data
	limite := dominio.NovaData(2026, 10, 24)
	for dia := dominio.NovaData(2026, 2, 9); !dia.After(limite.Time); dia = (dominio.Data{Time: dia.AddDate(0, 0, 1)}) {
		if !dentroDePeriodo(dia.Time) || dia.Weekday() == time.Saturday || dia.Weekday() == time.Sunday {
			continue
		}
		if s := dia.String(); s == "2026-02-16" || s == "2026-02-17" {
			continue
		}
		dias = append(dias, dia)
	}
	return dias
}

// gradeSemanalVolume é a grade da turma por disciplina (cinco aulas por dia). As turmas da letra E usam a
// ordem invertida dentro de cada dia, para as grades não serem todas iguais.
func gradeSemanalVolume(t *turmaVolume) [][]string {
	semana := [][]string{
		{"Matemática", "Matemática", "Língua Portuguesa", "História", "Ciências"},
		{"Língua Portuguesa", "Língua Portuguesa", "Geografia", "Arte", "Língua Inglesa"},
		{"Matemática", "Ciências", "Língua Portuguesa", "Educação Física", "História"},
		{"Matemática", "Geografia", "Língua Portuguesa", "Língua Inglesa", "Arte"},
		{"Língua Portuguesa", "Matemática", "Ciências", "Educação Física", "Geografia"},
	}
	if t.indice%2 == 1 {
		for _, dia := range semana {
			for i, j := 0, len(dia)-1; i < j; i, j = i+1, j-1 {
				dia[i], dia[j] = dia[j], dia[i]
			}
		}
	}
	return semana
}

// chamadaEConteudoVolume lança a chamada e o conteúdo de todos os dias letivos até 24/10.
//
//   - Anos iniciais (regente): uma aula por dia; o regente lança a chamada e o conteúdo, com a disciplina do dia
//     em rodízio entre as seis que ele ministra.
//   - Anos finais (por disciplina): grade de cinco aulas por dia; os professores de Matemática e de Língua
//     Portuguesa lançam chamada e conteúdo das aulas deles (como no 7ºA da demonstração).
func chamadaEConteudoVolume(ctx context.Context, b *repositorio.Banco, hoje time.Time, coordenacao dominio.Ator,
	t *turmaVolume, porNome map[string]uuid.UUID, rng *rand.Rand) error {
	svc := diario.Novo(aplicacao.ArmazemDiario{Banco: b, Auditoria: motorDemo}, func() time.Time { return hoje })
	type aulaDoDia struct {
		ordem int
		disc  string
		ator  dominio.Ator
	}
	var grade [][]aulaDoDia // por dia da semana (0 = segunda)
	if t.porDisc {
		semana := gradeSemanalVolume(t)
		var itens []diario.ItemGradeNovo
		grade = make([][]aulaDoDia, 5)
		for i, aulas := range semana {
			for j, disc := range aulas {
				itens = append(itens, diario.ItemGradeNovo{DiaSemana: i + 1, Ordem: j + 1, DisciplinaID: porNome[disc]})
				if disc == "Matemática" || disc == "Língua Portuguesa" {
					grade[i] = append(grade[i], aulaDoDia{ordem: j + 1, disc: disc, ator: t.docentes[disc]})
				}
			}
		}
		if _, err := svc.SalvarGradeHoraria(ctx, coordenacao, t.id, diario.NovaGrade{VigenteDesde: dominio.NovaData(2026, 2, 9), Itens: itens}); err != nil {
			return fmt.Errorf("grade horária: %w", err)
		}
	}
	regentes := []string{"Língua Portuguesa", "Matemática", "Ciências", "História", "Geografia", "Arte"}
	justificativas := []string{"Atestado médico entregue na secretaria", "Declaração apresentada pela família", "Ausência comunicada pela família à secretaria"}
	contador := map[string]int{}
	for i, dia := range diasLetivosVolume() {
		var aulas []aulaDoDia
		if t.porDisc {
			aulas = grade[int(dia.Weekday())-1]
		} else {
			aulas = []aulaDoDia{{ordem: 1, disc: regentes[i%len(regentes)], ator: t.regente}}
		}
		for _, aula := range aulas {
			ms := make([]diario.MarcacaoNova, 0, len(t.alunos))
			for ai, al := range t.alunos {
				m := diario.MarcacaoNova{AlunoID: al.ID, Estado: dominio.Presente}
				if rng.Float64() < t.taxaFalta[ai] {
					m.Estado = dominio.Falta
					if rng.IntN(100) < 15 {
						j := justificativas[rng.IntN(len(justificativas))]
						m.Estado, m.Justificativa = dominio.FaltaJustificada, &j
					}
				}
				ms = append(ms, m)
			}
			if _, err := svc.GravarChamada(ctx, aula.ator, t.id, dia, aula.ordem, ms); err != nil {
				return fmt.Errorf("chamada de %s: %w", dia, err)
			}
			pool := conteudosVolume[aula.disc]
			idx := contador[aula.disc] % len(pool)
			titulo := pool[idx]
			texto := fmt.Sprintf("%s (%dº ano).", titulo, t.serie)
			contador[aula.disc]++
			novo := diario.NovoConteudo{Titulo: titulo, Texto: texto}
			if !t.porDisc {
				novo.DisciplinaIDs = []uuid.UUID{porNome[aula.disc]}
			}
			if _, err := svc.GravarConteudo(ctx, aula.ator, t.id, dia, aula.ordem, novo); err != nil {
				return fmt.Errorf("conteúdo de %s: %w", dia, err)
			}
		}
	}
	return nil
}

// dificuldadeVolume ajusta a chance de NA por disciplina.
var dificuldadeVolume = map[string]float64{"Matemática": 0.08, "Geografia": 0.04, "Ciências": 0.02, "Arte": -0.06, "Educação Física": -0.08}

// avaliacaoVolume cria os objetivos e avalia (A, NA e NAV) todas as disciplinas por objetivos, fecha os
// períodos 1 a 3 e deixa o 4º aberto. Nas turmas dos anos finais, Matemática e Língua Portuguesa são por prova
// (instrumentos e notas nos quatro períodos, como a demonstração do M9a).
func avaliacaoVolume(ctx context.Context, b *repositorio.Banco, admin dominio.Ator, t *turmaVolume,
	porNome map[string]uuid.UUID, rng *rand.Rand) error {
	svcAv := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})
	svcNotas := notas.Novo(aplicacao.ArmazemNotas{Banco: b, Auditoria: motorDemo})
	r := b.Repos()
	per := map[int]uuid.UUID{}
	for n := 1; n <= 4; n++ {
		id, err := periodoNumID(ctx, r, t.id, n)
		if err != nil {
			return err
		}
		per[n] = id
	}
	for _, disc := range disciplinasVolume {
		ator, discID := t.docentes[disc], porNome[disc]
		if t.porDisc && (disc == "Matemática" || disc == "Língua Portuguesa") {
			if err := notasDaDisciplinaVolume(ctx, svcNotas, svcAv, admin, ator, t, disc, per, rng); err != nil {
				return fmt.Errorf("%s por prova: %w", disc, err)
			}
			continue
		}
		for n := 1; n <= 4; n++ {
			criados, err := svcAv.CriarObjetivos(ctx, ator, t.id, dominio.CriarObjetivosReq{PeriodoID: per[n], DisciplinaID: discID, Objetivos: objetivosDoPeriodo(disc, n)})
			if err != nil {
				return fmt.Errorf("%s %dº período, objetivos: %w", disc, n, err)
			}
			aberto := n == 4
			var alts []dominio.AlteracaoAvaliacao
			for ai, al := range t.alunos {
				pNA := limitar(0.22-0.12*t.habilidade[ai]+dificuldadeVolume[disc]-0.01*float64(n), 0.02, 0.85)
				for oi, obj := range criados {
					estado := dominio.EstadoA
					if rng.Float64() < pNA {
						estado = dominio.EstadoNA
					}
					if aberto {
						// Período em andamento: o último objetivo ainda não foi avaliado para parte da turma, e
						// há alguns NAV (aluno ausente na avaliação).
						if oi == len(criados)-1 && rng.IntN(100) < 40 {
							continue
						}
						if rng.IntN(100) < 4 {
							estado = dominio.EstadoNAV
						}
					}
					alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: obj.ID, AlunoID: al.ID, Estado: estado})
				}
			}
			if _, err := svcAv.GravarAvaliacoes(ctx, ator, dominio.GravarAvaliacoesReq{TurmaID: t.id, DisciplinaID: discID, PeriodoID: per[n], Alteracoes: alts}); err != nil {
				return fmt.Errorf("%s %dº período, avaliações: %w", disc, n, err)
			}
			if !aberto {
				if _, err := svcAv.FecharPeriodo(ctx, ator, t.id, discID, per[n]); err != nil {
					return fmt.Errorf("%s %dº período, fechamento: %w", disc, n, err)
				}
			}
		}
	}
	return nil
}

// notasDaDisciplinaVolume põe a disciplina por prova nos quatro períodos: três instrumentos por período,
// notas pela habilidade do aluno (com ausências e dispensas raras), períodos 1 a 3 fechados e o 4º aberto com
// o último instrumento ainda sem nota.
func notasDaDisciplinaVolume(ctx context.Context, svcNotas *notas.Servico, svcAv *svcavaliacao.Servico, admin, ator dominio.Ator,
	t *turmaVolume, disc string, per map[int]uuid.UUID, rng *rand.Rand) error {
	discID := discNomeParaID(disc)
	modalidades := map[int]string{1: "notas", 2: "notas", 3: "notas", 4: "notas"}
	if err := definirModalidades(ctx, svcNotas, admin, t.id, discID, per, modalidades, nil); err != nil {
		return err
	}
	d := func(m, dia int) dominio.Data { return dominio.NovaData(2026, time.Month(m), dia) }
	prefixo := map[string]string{"Matemática": "P", "Língua Portuguesa": "R"}[disc]
	datas := [][]dominio.Data{
		{d(3, 10), d(3, 31), d(4, 17)}, {d(5, 12), d(6, 9), d(7, 3)}, {d(8, 18), d(9, 8), d(9, 29)}, {d(10, 8), d(10, 15), d(10, 23)},
	}
	tipos := []dominio.TipoInstrumento{dominio.TipoProva, dominio.TipoTrabalho, dominio.TipoProva}
	pesos := []string{"2", "1", "3"}
	for n := 1; n <= 4; n++ {
		var lista []instrumentoDemo
		for k := 0; k < 3; k++ {
			politica := dominio.AusenciaFora
			if k == 2 {
				politica = dominio.AusenciaZero
			}
			ref := fmt.Sprintf("%s%d", prefixo, (n-1)*3+k+1)
			lista = append(lista, instrumentoDemo{tipo: tipos[k], ref: ref, desc: fmt.Sprintf("%s do %dº período (%s)", tipos[k], n, ref),
				peso: pesos[k], max: "10", politica: politica, data: datas[n-1][k]})
		}
		ids, err := criarInstrumentos(ctx, svcNotas, ator, t.id, discID, per[n], lista)
		if err != nil {
			return err
		}
		aplicados := len(ids)
		if n == 4 {
			aplicados = 2 // o último instrumento do período aberto ainda não foi aplicado
		}
		var alts []notas.AlteracaoNota
		for ai, al := range t.alunos {
			for ii := 0; ii < aplicados; ii++ {
				alt := notas.AlteracaoNota{InstrumentoID: ids[ii], AlunoID: al.ID}
				switch sorteio := rng.IntN(1000); {
				case sorteio < 20:
					alt.Ausente = true
				case sorteio < 25:
					alt.Dispensado = true
				default:
					v := int64(limitar(6.5+1.6*t.habilidade[ai]+rng.NormFloat64()*0.9, 0, 10)*10 + 0.5)
					alt.Valor = dominio.NovaNotaTexto(decimal.New(v, -1))
				}
				alts = append(alts, alt)
			}
		}
		if _, err := svcNotas.LancarNotas(ctx, ator, notas.LancarNotasReq{TurmaID: t.id, DisciplinaID: discID, PeriodoID: per[n], Alteracoes: alts}); err != nil {
			return fmt.Errorf("lançar notas do %dº período: %w", n, err)
		}
		if n < 4 {
			if _, err := svcAv.FecharPeriodo(ctx, ator, t.id, discID, per[n]); err != nil {
				return fmt.Errorf("fechar o %dº período: %w", n, err)
			}
		}
	}
	return nil
}

// discNomeParaID inverte discIDParaNome (preenchida antes do paralelismo, só lida depois).
func discNomeParaID(nome string) uuid.UUID {
	for id, n := range discIDParaNome {
		if n == nome {
			return id
		}
	}
	return uuid.Nil
}
