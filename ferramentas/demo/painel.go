package main

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
)

// estadoLimpo retorna A ou NA (nunca NAV) usando hash determinístico.
func estadoLimpo(discIdx, alunoIdx, objIdx, pctNA int) dominio.EstadoAvaliacao {
	hash := (discIdx*31 + alunoIdx*17 + objIdx*7) % 100
	if hash < pctNA {
		return dominio.EstadoNA
	}
	return dominio.EstadoA
}

// periodoNumID devolve o ID do período N (1-4) para a turma dada.
func periodoNumID(ctx context.Context, r *repositorio.Repos, turmaID uuid.UUID, numero int) (uuid.UUID, error) {
	periodos, err := r.PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return uuid.Nil, err
	}
	for _, b := range periodos {
		if b.Numero == numero {
			return b.ID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("bimestre %d não encontrado para turma %s", numero, turmaID)
}

// objetivosPorDisc contém 4 objetivos BNCC por disciplina para uso no demo.
// objetivosPorDisc é usado pelo painel demo (turma 4ºB, 7ºA) — 1º período.
var objetivosPorDisc = map[string][]dominio.NovoObjetivoItem{
	"Língua Portuguesa": {
		{Descricao: "Identificar a ideia central de textos narrativos.", Referencia: "EF04LP01-P"},
		{Descricao: "Reconhecer prefixos e sufixos e inferir significados.", Referencia: "EF04LP08-P"},
		{Descricao: "Produzir bilhete com estrutura completa.", Referencia: "EF04LP12-P"},
		{Descricao: "Aplicar corretamente o uso de R e RR.", Referencia: "EF04LP20-P"},
	},
	"Matemática": {
		{Descricao: "Resolver situações-problema com as quatro operações.", Referencia: "EF04MA07-P"},
		{Descricao: "Compreender frações como partes de um inteiro.", Referencia: "EF04MA09-P"},
		{Descricao: "Identificar e classificar figuras geométricas planas.", Referencia: "EF04MA18-P"},
		{Descricao: "Resolver problemas de medida de comprimento e massa.", Referencia: "EF04MA22-P"},
	},
	"Ciências": {
		{Descricao: "Identificar características dos seres vivos.", Referencia: "EF04CI04"},
		{Descricao: "Reconhecer os estados físicos da água e mudanças.", Referencia: "EF04CI02"},
		{Descricao: "Compreender o ciclo de vida das plantas.", Referencia: "EF04CI06"},
		{Descricao: "Relacionar alimentação e saúde do organismo.", Referencia: "EF04CI09"},
	},
	"História": {
		{Descricao: "Identificar mudanças e permanências na vida cotidiana.", Referencia: "EF04HI01"},
		{Descricao: "Reconhecer a organização política de municípios.", Referencia: "EF04HI03"},
		{Descricao: "Compreender a formação de comunidades locais.", Referencia: "EF04HI05"},
		{Descricao: "Relacionar patrimônio histórico e memória coletiva.", Referencia: "EF04HI08"},
	},
	"Geografia": {
		{Descricao: "Identificar diferentes tipos de paisagem natural e cultural.", Referencia: "EF04GE01"},
		{Descricao: "Relacionar atividades econômicas e uso do solo.", Referencia: "EF04GE04"},
		{Descricao: "Compreender a organização do espaço urbano e rural.", Referencia: "EF04GE07"},
		{Descricao: "Interpretar mapas e legendas cartográficas simples.", Referencia: "EF04GE11"},
	},
	"Arte": {
		{Descricao: "Explorar diferentes linguagens artísticas (visual, cênica, musical).", Referencia: "EF04AR01"},
		{Descricao: "Criar composições visuais com diferentes materiais.", Referencia: "EF04AR05"},
		{Descricao: "Reconhecer manifestações culturais e artísticas locais.", Referencia: "EF04AR10"},
		{Descricao: "Expressar ideias por meio de produções artísticas.", Referencia: "EF04AR14"},
	},
	"Educação Física": {
		{Descricao: "Participar de jogos e brincadeiras com cooperação.", Referencia: "EF04EF01"},
		{Descricao: "Executar movimentos corporais com coordenação.", Referencia: "EF04EF04"},
		{Descricao: "Compreender regras de esportes coletivos.", Referencia: "EF04EF07"},
		{Descricao: "Respeitar as diferenças nas práticas corporais.", Referencia: "EF04EF12"},
	},
	"Língua Inglesa": {
		{Descricao: "Compreender vocabulário básico de rotinas e objetos.", Referencia: "EF04LI01"},
		{Descricao: "Reconhecer e usar cumprimentos e apresentações.", Referencia: "EF04LI03"},
		{Descricao: "Identificar números, cores e formas em inglês.", Referencia: "EF04LI06"},
		{Descricao: "Compreender instruções simples em língua inglesa.", Referencia: "EF04LI09"},
	},
}

// objetivosPorDiscPeriodo devolve objetivos distintos por bimestre para o seed de volume.
// O 1º período usa objetivosPorDisc; os demais têm descrições específicas.
func objetivosDoPeriodo(disc string, periodo int) []dominio.NovoObjetivoItem {
	if periodo == 1 {
		return objetivosPorDisc[disc]
	}
	extra, ok := objetivosExtraPorDisc[disc]
	if !ok || periodo < 2 || periodo > 4 {
		return objetivosPorDisc[disc]
	}
	return extra[periodo-2]
}

var objetivosExtraPorDisc = map[string][3][]dominio.NovoObjetivoItem{
	"Língua Portuguesa": {
		{ // 2º período
			{Descricao: "Localizar informações explícitas em textos informativos.", Referencia: "EF04LP02"},
			{Descricao: "Usar conectivos para encadear ideias no texto.", Referencia: "EF04LP09"},
			{Descricao: "Redigir relato de experiência com sequência lógica.", Referencia: "EF04LP13"},
			{Descricao: "Empregar sinais de pontuação em diálogos.", Referencia: "EF04LP21"},
		},
		{ // 3º período
			{Descricao: "Comparar versões de um mesmo texto (original e reescrita).", Referencia: "EF04LP03"},
			{Descricao: "Identificar elementos de coesão referencial.", Referencia: "EF04LP10"},
			{Descricao: "Produzir texto de opinião com argumento simples.", Referencia: "EF04LP14"},
			{Descricao: "Diferenciar linguagem formal e informal.", Referencia: "EF04LP22"},
		},
		{ // 4º período
			{Descricao: "Inferir o sentido de palavras pelo contexto.", Referencia: "EF04LP04"},
			{Descricao: "Revisar o próprio texto com apoio de roteiro.", Referencia: "EF04LP11"},
			{Descricao: "Recontar fábula mantendo a moral da história.", Referencia: "EF04LP15"},
			{Descricao: "Usar dicionário para verificar grafia.", Referencia: "EF04LP23"},
		},
	},
	"Matemática": {
		{
			{Descricao: "Comparar e ordenar números naturais até 10 000.", Referencia: "EF04MA08"},
			{Descricao: "Resolver problemas com números decimais no contexto monetário.", Referencia: "EF04MA10"},
			{Descricao: "Reconhecer simetria de reflexão em figuras planas.", Referencia: "EF04MA19"},
			{Descricao: "Ler e interpretar dados em gráficos de barras.", Referencia: "EF04MA23"},
		},
		{
			{Descricao: "Utilizar a decomposição para efetuar multiplicações.", Referencia: "EF04MA11"},
			{Descricao: "Identificar frações equivalentes.", Referencia: "EF04MA12"},
			{Descricao: "Medir e estimar ângulos com o transferidor.", Referencia: "EF04MA20"},
			{Descricao: "Construir tabelas de frequência a partir de pesquisa.", Referencia: "EF04MA24"},
		},
		{
			{Descricao: "Resolver problemas de divisão com resto.", Referencia: "EF04MA13"},
			{Descricao: "Relacionar décimos e centésimos na reta numérica.", Referencia: "EF04MA14"},
			{Descricao: "Calcular perímetro de polígonos regulares.", Referencia: "EF04MA21"},
			{Descricao: "Interpretar gráficos de linha sobre temperatura.", Referencia: "EF04MA25"},
		},
	},
	"Ciências": {
		{
			{Descricao: "Diferenciar misturas homogêneas e heterogêneas.", Referencia: "EF04CI03"},
			{Descricao: "Identificar fontes de energia no cotidiano.", Referencia: "EF04CI07"},
			{Descricao: "Comparar ambientes aquáticos e terrestres.", Referencia: "EF04CI05"},
			{Descricao: "Reconhecer a importância da vacinação.", Referencia: "EF04CI10"},
		},
		{
			{Descricao: "Investigar propriedades dos materiais (dureza, flexibilidade).", Referencia: "EF04CI08"},
			{Descricao: "Observar fases da Lua e sua periodicidade.", Referencia: "EF04CI11"},
			{Descricao: "Relacionar desmatamento e extinção de espécies.", Referencia: "EF04CI12"},
			{Descricao: "Descrever a cadeia alimentar de um ecossistema.", Referencia: "EF04CI13"},
		},
		{
			{Descricao: "Explicar o papel dos microrganismos na decomposição.", Referencia: "EF04CI14"},
			{Descricao: "Reconhecer práticas de consumo sustentável.", Referencia: "EF04CI15"},
			{Descricao: "Investigar a poluição da água no entorno da escola.", Referencia: "EF04CI16"},
			{Descricao: "Comparar sons produzidos por diferentes materiais.", Referencia: "EF04CI17"},
		},
	},
	"História": {
		{
			{Descricao: "Comparar modos de vida de povos indígenas e colonizadores.", Referencia: "EF04HI02"},
			{Descricao: "Identificar fontes históricas (documentos, objetos, imagens).", Referencia: "EF04HI04"},
			{Descricao: "Reconhecer o papel dos africanos na formação cultural.", Referencia: "EF04HI06"},
			{Descricao: "Situar acontecimentos em linhas do tempo.", Referencia: "EF04HI09"},
		},
		{
			{Descricao: "Identificar transformações nas comunicações ao longo do tempo.", Referencia: "EF04HI07"},
			{Descricao: "Relacionar festas populares e tradições regionais.", Referencia: "EF04HI10"},
			{Descricao: "Compreender a importância da preservação de monumentos.", Referencia: "EF04HI11"},
			{Descricao: "Descrever as condições de trabalho no início da industrialização.", Referencia: "EF04HI12"},
		},
		{
			{Descricao: "Comparar direitos das crianças em diferentes épocas.", Referencia: "EF04HI13"},
			{Descricao: "Reconhecer a luta por direitos civis no Brasil.", Referencia: "EF04HI14"},
			{Descricao: "Relacionar migração e diversidade cultural nas cidades.", Referencia: "EF04HI15"},
			{Descricao: "Identificar marcos da história recente do município.", Referencia: "EF04HI16"},
		},
	},
	"Geografia": {
		{
			{Descricao: "Reconhecer diferenças climáticas entre regiões.", Referencia: "EF04GE02"},
			{Descricao: "Identificar problemas ambientais no bairro.", Referencia: "EF04GE05"},
			{Descricao: "Comparar formas de transporte e sua relação com o espaço.", Referencia: "EF04GE08"},
			{Descricao: "Localizar o município no mapa do estado.", Referencia: "EF04GE12"},
		},
		{
			{Descricao: "Descrever o ciclo da água e sua importância.", Referencia: "EF04GE03"},
			{Descricao: "Relacionar desmatamento e erosão do solo.", Referencia: "EF04GE06"},
			{Descricao: "Identificar atividades do setor primário no município.", Referencia: "EF04GE09"},
			{Descricao: "Usar rosa dos ventos para orientação espacial.", Referencia: "EF04GE13"},
		},
		{
			{Descricao: "Comparar a ocupação do espaço em diferentes épocas.", Referencia: "EF04GE10"},
			{Descricao: "Reconhecer a interdependência entre campo e cidade.", Referencia: "EF04GE14"},
			{Descricao: "Identificar fontes de energia renováveis e não renováveis.", Referencia: "EF04GE15"},
			{Descricao: "Interpretar imagens de satélite e fotografias aéreas.", Referencia: "EF04GE16"},
		},
	},
	"Arte": {
		{
			{Descricao: "Apreciar obras de artistas brasileiros.", Referencia: "EF04AR02"},
			{Descricao: "Experimentar técnicas de colagem e assemblagem.", Referencia: "EF04AR06"},
			{Descricao: "Participar de jogos teatrais com improvisação.", Referencia: "EF04AR11"},
			{Descricao: "Relacionar ritmos musicais a diferentes culturas.", Referencia: "EF04AR15"},
		},
		{
			{Descricao: "Identificar elementos da linguagem visual (ponto, linha, cor).", Referencia: "EF04AR03"},
			{Descricao: "Criar narrativa visual em sequência de imagens.", Referencia: "EF04AR07"},
			{Descricao: "Reconhecer instrumentos musicais e seus timbres.", Referencia: "EF04AR12"},
			{Descricao: "Planejar apresentação artística coletiva.", Referencia: "EF04AR16"},
		},
		{
			{Descricao: "Comparar manifestações artísticas de diferentes regiões.", Referencia: "EF04AR04"},
			{Descricao: "Produzir modelagem com argila ou massa.", Referencia: "EF04AR08"},
			{Descricao: "Criar composição sonora com objetos do cotidiano.", Referencia: "EF04AR13"},
			{Descricao: "Refletir sobre o papel da arte na sociedade.", Referencia: "EF04AR17"},
		},
	},
	"Educação Física": {
		{
			{Descricao: "Vivenciar danças populares brasileiras.", Referencia: "EF04EF02"},
			{Descricao: "Demonstrar habilidades de equilíbrio e locomoção.", Referencia: "EF04EF05"},
			{Descricao: "Participar de atividades rítmicas e expressivas.", Referencia: "EF04EF08"},
			{Descricao: "Identificar benefícios da atividade física para a saúde.", Referencia: "EF04EF13"},
		},
		{
			{Descricao: "Praticar jogos de tabuleiro e estratégia.", Referencia: "EF04EF03"},
			{Descricao: "Adaptar regras de brincadeiras para incluir todos.", Referencia: "EF04EF06"},
			{Descricao: "Reconhecer práticas corporais de aventura na natureza.", Referencia: "EF04EF09"},
			{Descricao: "Comparar esportes individuais e coletivos.", Referencia: "EF04EF14"},
		},
		{
			{Descricao: "Criar brincadeiras com regras inventadas pelo grupo.", Referencia: "EF04EF10"},
			{Descricao: "Demonstrar habilidades de arremesso e recepção.", Referencia: "EF04EF11"},
			{Descricao: "Conhecer a história de um esporte olímpico.", Referencia: "EF04EF15"},
			{Descricao: "Praticar ginástica geral com movimentos combinados.", Referencia: "EF04EF16"},
		},
	},
	"Língua Inglesa": {
		{
			{Descricao: "Descrever membros da família em inglês.", Referencia: "EF04LI02"},
			{Descricao: "Usar 'there is / there are' em frases simples.", Referencia: "EF04LI04"},
			{Descricao: "Nomear alimentos e expressar preferências.", Referencia: "EF04LI07"},
			{Descricao: "Cantar e recitar rimas em língua inglesa.", Referencia: "EF04LI10"},
		},
		{
			{Descricao: "Perguntar e responder sobre o clima (weather).", Referencia: "EF04LI05"},
			{Descricao: "Identificar animais e suas características em inglês.", Referencia: "EF04LI08"},
			{Descricao: "Compreender histórias curtas ilustradas em inglês.", Referencia: "EF04LI11"},
			{Descricao: "Escrever frases curtas sobre a rotina diária.", Referencia: "EF04LI12"},
		},
		{
			{Descricao: "Usar preposições de lugar (in, on, under).", Referencia: "EF04LI13"},
			{Descricao: "Descrever roupas e acessórios em inglês.", Referencia: "EF04LI14"},
			{Descricao: "Ler e interpretar um convite de aniversário em inglês.", Referencia: "EF04LI15"},
			{Descricao: "Participar de diálogo simulado em inglês.", Referencia: "EF04LI16"},
		},
	},
}

// discIDParaNome é preenchida por initDiscIDParaNome e usada em fecharDisciplina.
var discIDParaNome map[uuid.UUID]string

func initDiscIDParaNome(porNome map[string]uuid.UUID) {
	discIDParaNome = make(map[uuid.UUID]string, len(porNome))
	for nome, id := range porNome {
		discIDParaNome[id] = nome
	}
}

// discInfo descreve uma disciplina no demo do painel.
type discInfo struct {
	nome string
	// pctNAs[i] = percentual de NA para o período i (índice 0 = período que aparece primeiro na lista).
	pctNAs []int
	// períodos que serão fechados (nil = todos os períodos passados).
	periodos []uuid.UUID
}

// semearFechamentos cria objetivos, avaliações e fecha os períodos 1-3 para
// todas as disciplinas do 4ºB e do 7ºA. O período 4 é deixado em andamento
// (objetivos parcialmente avaliados, sem fechamento) para exercitar a tela
// de avaliação com estado misto.
//
// LP periodo1 no 4ºB e Mat periodo1 no 7ºA são pulados porque semearAvaliacao já criou
// objetivos com NAV nesses períodos.
func semearFechamentos(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico,
	admin, laura dominio.Ator, turma4, turma7 uuid.UUID, porNome map[string]uuid.UUID) error {

	svc := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})
	r := b.Repos()
	initDiscIDParaNome(porNome)

	// ── Períodos do 4ºB ───────────────────────────────────────────────────────
	periodo4_1, err := periodoNumID(ctx, r, turma4, 1)
	if err != nil {
		return err
	}
	periodo4_2, err := periodoNumID(ctx, r, turma4, 2)
	if err != nil {
		return err
	}
	periodo4_3, err := periodoNumID(ctx, r, turma4, 3)
	if err != nil {
		return err
	}
	periodo4_4, err := periodoNumID(ctx, r, turma4, 4)
	if err != nil {
		return err
	}

	alunos4, err := esc.Alunos(ctx, admin, turma4, false)
	if err != nil {
		return err
	}

	// 4ºB períodos 1-3 fechados. pctNA variado produz evolução por período realista.
	// LP periodo1 é pulado (NAV de semearAvaliacao bloqueia FecharPeriodo).
	disciplinas4B := []discInfo{
		{nome: "Arte", pctNAs: []int{8, 6, 5}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "Educação Física", pctNAs: []int{12, 10, 8}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "Ciências", pctNAs: []int{22, 18, 15}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "Língua Inglesa", pctNAs: []int{27, 22, 20}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "História", pctNAs: []int{28, 24, 20}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "Língua Portuguesa", pctNAs: []int{25, 22}, periodos: []uuid.UUID{periodo4_2, periodo4_3}}, // periodo1 tem NAV
		{nome: "Matemática", pctNAs: []int{42, 35, 28}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
		{nome: "Geografia", pctNAs: []int{46, 40, 35}, periodos: []uuid.UUID{periodo4_1, periodo4_2, periodo4_3}},
	}

	for di, disc := range disciplinas4B {
		discID, ok := porNome[disc.nome]
		if !ok || len(disc.periodos) == 0 {
			continue
		}
		if err := fecharDisciplina(ctx, svc, admin, turma4, discID, disc.periodos,
			alunos4, di, disc.pctNAs); err != nil {
			return fmt.Errorf("4ºB %s: %w", disc.nome, err)
		}
	}

	// 4ºB período 4 em andamento: 60% dos alunos já avaliados, sem fechamento.
	periodo4Parcial := []struct {
		nome  string
		pctNA int
	}{
		{"Arte", 6},
		{"Educação Física", 8},
		{"Ciências", 15},
		{"Língua Inglesa", 20},
		{"História", 20},
		{"Língua Portuguesa", 18},
		{"Matemática", 28},
		{"Geografia", 30},
	}
	for di, disc := range periodo4Parcial {
		discID, ok := porNome[disc.nome]
		if !ok {
			continue
		}
		if err := avaliarParcial(ctx, svc, admin, turma4, discID, periodo4_4,
			alunos4, di+20, disc.pctNA); err != nil {
			return fmt.Errorf("4ºB per4 %s: %w", disc.nome, err)
		}
	}

	// ── 7ºA: períodos 2-3 fechados, período 4 em andamento ─────────────────
	periodo7_2, err := periodoNumID(ctx, r, turma7, 2)
	if err != nil {
		return err
	}
	periodo7_3, err := periodoNumID(ctx, r, turma7, 3)
	if err != nil {
		return err
	}
	periodo7_4, err := periodoNumID(ctx, r, turma7, 4)
	if err != nil {
		return err
	}

	alunos7, err := esc.Alunos(ctx, laura, turma7, false)
	if err != nil {
		return err
	}

	// 7ºA é turma por disciplina: só laura (Matemática) pode criar objetivos aqui.
	// Mat periodo1 é pulado porque semearAvaliacao criou objetivos com NAV.
	discMat, ok := porNome["Matemática"]
	if ok {
		if err := fecharDisciplina(ctx, svc, laura, turma7, discMat,
			[]uuid.UUID{periodo7_2, periodo7_3}, alunos7, 10, []int{28, 22}); err != nil {
			return fmt.Errorf("7ºA Matemática per2-3: %w", err)
		}
		if err := avaliarParcial(ctx, svc, laura, turma7, discMat, periodo7_4,
			alunos7, 11, 18); err != nil {
			return fmt.Errorf("7ºA Matemática per4: %w", err)
		}
	}
	return nil
}

// avaliarParcial cria objetivos e avalia apenas 60% dos alunos (sem fechar o período),
// simulando um período em andamento.
func avaliarParcial(ctx context.Context, svc *svcavaliacao.Servico,
	ator dominio.Ator, turmaID, discID, periodoID uuid.UUID,
	alunos []dominio.Aluno, discIdx, pctNA int) error {

	nome := discIDParaNome[discID]
	objs, ok := objetivosPorDisc[nome]
	if !ok || len(objs) == 0 {
		return nil
	}

	criados, err := svc.CriarObjetivos(ctx, ator, turmaID, dominio.CriarObjetivosReq{
		PeriodoID:    periodoID,
		DisciplinaID: discID,
		Objetivos:    objs,
	})
	if err != nil {
		return fmt.Errorf("criar objetivos: %w", err)
	}

	// Conta alunos ativos; avalia apenas os primeiros 60%.
	var ativos []dominio.Aluno
	for _, al := range alunos {
		if al.Ativo {
			ativos = append(ativos, al)
		}
	}
	limite := (len(ativos) * 6) / 10
	if limite < 1 {
		limite = 1
	}

	var alts []dominio.AlteracaoAvaliacao
	for ai, al := range ativos {
		if ai >= limite {
			break
		}
		for oi, obj := range criados {
			alts = append(alts, dominio.AlteracaoAvaliacao{
				ObjetivoTurmaID: obj.ID,
				AlunoID:         al.ID,
				Estado:          estadoLimpo(discIdx, ai, oi, pctNA),
			})
		}
	}
	if len(alts) > 0 {
		if _, err := svc.GravarAvaliacoes(ctx, ator, dominio.GravarAvaliacoesReq{
			TurmaID:      turmaID,
			DisciplinaID: discID,
			PeriodoID:    periodoID,
			Alteracoes:   alts,
		}); err != nil {
			return fmt.Errorf("gravar avaliações: %w", err)
		}
	}
	return nil
}

// fecharDisciplina cria objetivos e avaliações (apenas A/NA) para cada período
// da lista, depois fecha cada um com o ator admin.
func fecharDisciplina(ctx context.Context, svc *svcavaliacao.Servico,
	admin dominio.Ator, turmaID, discID uuid.UUID,
	periodos []uuid.UUID, alunos []dominio.Aluno,
	discIdx int, pctNAs []int) error {

	nome := discIDParaNome[discID]
	objs, ok := objetivosPorDisc[nome]
	if !ok || len(objs) == 0 {
		return nil
	}

	for periodoIdx, periodoID := range periodos {
		pctNA := 20
		if periodoIdx < len(pctNAs) {
			pctNA = pctNAs[periodoIdx]
		}

		criados, err := svc.CriarObjetivos(ctx, admin, turmaID, dominio.CriarObjetivosReq{
			PeriodoID:    periodoID,
			DisciplinaID: discID,
			Objetivos:    objs,
		})
		if err != nil {
			return fmt.Errorf("bim%d criar objetivos: %w", periodoIdx+1, err)
		}

		var alts []dominio.AlteracaoAvaliacao
		for ai, al := range alunos {
			if !al.Ativo {
				continue
			}
			for oi, obj := range criados {
				alts = append(alts, dominio.AlteracaoAvaliacao{
					ObjetivoTurmaID: obj.ID,
					AlunoID:         al.ID,
					Estado:          estadoLimpo(discIdx, ai, oi, pctNA),
				})
			}
		}
		if len(alts) > 0 {
			if _, err := svc.GravarAvaliacoes(ctx, admin, dominio.GravarAvaliacoesReq{
				TurmaID:      turmaID,
				DisciplinaID: discID,
				PeriodoID:    periodoID,
				Alteracoes:   alts,
			}); err != nil {
				return fmt.Errorf("bim%d gravar avaliações: %w", periodoIdx+1, err)
			}
		}

		if _, err := svc.FecharPeriodo(ctx, admin, turmaID, discID, periodoID); err != nil {
			return fmt.Errorf("bim%d fechar: %w", periodoIdx+1, err)
		}
	}
	return nil
}
