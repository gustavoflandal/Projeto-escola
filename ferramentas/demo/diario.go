package main

import (
	"context"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
)

// conteudos4B em rodízio pelos 4 períodos. Cada entrada tem título e texto.
var conteudos4B = []struct{ titulo, texto string }{
	// 1º período
	{"Leitura compartilhada", "Leitura compartilhada do conto \"A menina e o pássaro\"; roda de conversa sobre o final."},
	{"Frações com material dourado", "Frações: metade, terço e quarto com material dourado."},
	{"Sistema solar", "Sistema solar: planetas rochosos e gasosos; maquete em grupo."},
	{"Produção de bilhete", "Produção de texto: bilhete com remetente, destinatário e assinatura."},
	{"Multiplicação", "Multiplicação por dois algarismos; problemas do cotidiano."},
	{"Mapas e legenda", "Mapas: pontos cardeais e legenda; localização da escola no bairro."},
	{"Ortografia R e RR", "Ortografia: palavras com R e RR; ditado em dupla."},
	// 2º período
	{"Poesia", "Poesia: versos, estrofes e rimas; leitura expressiva em roda."},
	{"Divisão", "Divisão exata e com resto; verificação da operação."},
	{"Ciclo da água", "Ciclo da água: evaporação, condensação e precipitação."},
	{"História em quadrinhos", "Produção de história em quadrinhos: personagem, conflito e desfecho."},
	{"Números decimais", "Números decimais: décimos e centésimos no cotidiano."},
	{"Patrimônio histórico", "Patrimônio histórico local: visita virtual ao museu da cidade."},
	{"Ortografia dígrafos", "Ortografia: dígrafo ch, lh, nh; caça-palavras coletivo."},
	// 3º período
	{"Texto de opinião", "Texto de opinião: argumentos e contra-argumentos; debate em sala."},
	{"Área e perímetro", "Geometria: área e perímetro de figuras planas."},
	{"Alimentação saudável", "Alimentação saudável: grupos alimentares e pirâmide nutricional."},
	{"Gráficos e tabelas", "Leitura de gráficos e tabelas: pesquisa de preferências da turma."},
	{"Porcentagem", "Porcentagem: conceito e aplicações no dia a dia."},
	{"Diversidade cultural", "Diversidade cultural brasileira: festas e tradições regionais."},
	{"Pontuação", "Pontuação: uso de ponto final, vírgula e ponto de interrogação."},
	// 4º período
	{"Carta formal", "Produção de carta formal: destinatário, assunto e assinatura."},
	{"Medidas de capacidade", "Medidas de capacidade: litro e mililitro; experimentos práticos."},
	{"Cadeia alimentar", "Cadeia alimentar: produtores, consumidores e decompositores."},
	{"Problemas com operações", "Resolução de problemas com múltiplas operações."},
	{"Orientação espacial", "Orientação espacial: rosa dos ventos; leitura de mapas simples."},
	{"Ortografia ss, sc, sç", "Ortografia: palavras com ss, sc, sç, xs; correção coletiva."},
	{"Monteiro Lobato", "Literatura brasileira para crianças: Monteiro Lobato e seus personagens."},
}

// periodoIntervalos define os intervalos escolares de 2026 (sem férias entre eles).
var periodoIntervalos = [][2]time.Time{
	{time.Date(2026, 2, 9, 0, 0, 0, 0, time.Local), time.Date(2026, 4, 24, 0, 0, 0, 0, time.Local)},
	{time.Date(2026, 4, 27, 0, 0, 0, 0, time.Local), time.Date(2026, 7, 10, 0, 0, 0, 0, time.Local)},
	{time.Date(2026, 7, 27, 0, 0, 0, 0, time.Local), time.Date(2026, 10, 2, 0, 0, 0, 0, time.Local)},
	{time.Date(2026, 10, 5, 0, 0, 0, 0, time.Local), time.Date(2026, 10, 24, 0, 0, 0, 0, time.Local)},
}

func dentroDePeriodo(t time.Time) bool {
	for _, b := range periodoIntervalos {
		if !t.Before(b[0]) && !t.After(b[1]) {
			return true
		}
	}
	return false
}

// semearChamadaPorDisciplina7A lança, só no 7ºA, a chamada de Língua Portuguesa e de Educação Física em parte
// dos dias (M8b, 10.4), para as capturas mostrarem a frequência por disciplina e a D-72 e a D-75:
//
//   - Língua Portuguesa: nos dias de número par do mês;
//   - Educação Física: nos dias de número ímpar do mês;
//   - o aluno nº 5 falta em cerca de 40% das aulas de Educação Física: abaixo de 75% na disciplina e,
//     pelas aulas de Matemática e Língua Portuguesa, acima de 75% no total (a total decide, D-75);
//   - as demais disciplinas ficam sem chamada: no boletim, "—" na frequência.
//
// O 4ºB e o 5ºA não mudam.
func semearChamadaPorDisciplina7A(ctx context.Context, svc *diario.Servico, docentes map[string]dominio.Ator,
	turma7 uuid.UUID, limite dominio.Data) error {
	regras := []struct {
		disciplina string
		par        bool
	}{{"Língua Portuguesa", true}, {"Educação Física", false}}
	for dia := dominio.NovaData(2026, 2, 9); !dia.After(limite.Time); dia = (dominio.Data{Time: dia.AddDate(0, 0, 1)}) {
		if !dentroDePeriodo(dia.Time) {
			continue
		}
		for _, r := range regras {
			if (dia.Day()%2 == 0) != r.par {
				continue
			}
			prof := docentes[r.disciplina]
			ch, err := svc.Dia(ctx, prof, turma7, dia)
			if err != nil {
				return err
			}
			for _, aula := range ch.Aulas {
				if !aula.Lancar {
					continue
				}
				var ms []diario.MarcacaoNova
				for _, a := range ch.Alunos {
					e := dominio.Presente
					switch {
					case r.disciplina == "Educação Física" && a.Numero == 5:
						if (dia.Day()+aula.Ordem)%5 < 2 {
							e = dominio.Falta
						}
					case (a.Numero*5+aula.Ordem+dia.Day())%19 == 0:
						e = dominio.Falta
					}
					ms = append(ms, diario.MarcacaoNova{AlunoID: a.ID, Estado: e})
				}
				if _, err := svc.GravarChamada(ctx, prof, turma7, dia, aula.Ordem, ms); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// semearDiario lança chamadas e conteúdos fictícios do 1º período até 24/10/2026,
// cobrindo os 4 períodos com frequência variada por aluno:
//
//   - Alunos nº 1-7: frequência normal (~95%)
//   - Alunos nº 8-9: frequência moderada (~80%)
//   - Alunos nº 10-11: frequência baixa (~60%), situação de risco
//
// Pendências de propósito: chamada parcial em 12/3; sem conteúdo em 11/3.
func semearDiario(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico, hoje time.Time,
	admin, regente, coordenacao, laura dominio.Ator, docentes7 map[string]dominio.Ator, turma4, turma7 uuid.UUID, porNome map[string]uuid.UUID) error {
	svc := diario.Novo(aplicacao.ArmazemDiario{Banco: b, Auditoria: motorDemo}, func() time.Time { return hoje })
	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }

	// ── Calendário do 7ºA: todos os 4 períodos ───────────────────────────────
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
		if _, err := esc.IncluirDias(ctx, coordenacao, turma7, n); err != nil {
			return err
		}
	}
	cal, err := esc.Calendario(ctx, coordenacao, turma7, 1)
	if err != nil {
		return err
	}
	motivo, nao := "Carnaval", false
	for _, dia := range cal.Dias {
		if s := dia.Data.String(); s == "2026-02-16" || s == "2026-02-17" {
			if _, err := esc.AlterarDia(ctx, coordenacao, dia.ID, escolar.AlteracaoDia{Letivo: &nao, MotivoNaoLetivo: &motivo}); err != nil {
				return err
			}
		}
	}

	// ── Grade horária do 7ºA: cinco aulas por dia ──────────────────────────────
	semana := [][]string{
		{"Matemática", "Matemática", "Língua Portuguesa", "História", "Ciências"},
		{"Língua Portuguesa", "Língua Portuguesa", "Geografia", "Arte", "Língua Inglesa"},
		{"Matemática", "Ciências", "Língua Portuguesa", "Educação Física", "História"},
		{"Matemática", "Geografia", "Língua Portuguesa", "Língua Inglesa", "Arte"},
		{"Língua Portuguesa", "Matemática", "Ciências", "Educação Física", "Geografia"},
	}
	var itens []diario.ItemGradeNovo
	for i, aulas := range semana {
		for j, disc := range aulas {
			itens = append(itens, diario.ItemGradeNovo{DiaSemana: i + 1, Ordem: j + 1, DisciplinaID: porNome[disc]})
		}
	}
	if _, err := svc.SalvarGradeHoraria(ctx, coordenacao, turma7, diario.NovaGrade{VigenteDesde: d(2, 9), Itens: itens}); err != nil {
		return err
	}

	// D-25 ligada: aula extra de Matemática (13/3).
	e, err := esc.Escola(ctx)
	if err != nil {
		return err
	}
	e.PermitirAulaExtra = true
	if _, err := esc.AtualizarEscola(ctx, admin, e); err != nil {
		return err
	}

	// ── Chamadas: períodos 1-3 completos + 4º parcial (até 24/10) ─────────────
	limite := d(10, 24)
	justificativas := map[string]string{
		"2026-02-25": "Declaração apresentada pela família",
		"2026-03-10": "Ausência comunicada pela família à secretaria",
		"2026-06-15": "Atestado médico entregue na secretaria",
		"2026-09-08": "Declaração apresentada pela família",
	}
	n := 0
	for dia := d(2, 9); !dia.After(limite.Time); dia = (dominio.Data{Time: dia.AddDate(0, 0, 1)}) {
		if !dentroDePeriodo(dia.Time) {
			continue
		}

		// ── 4ºB ───────────────────────────────────────────────────────────────
		ch, err := svc.Dia(ctx, regente, turma4, dia)
		if err != nil {
			return err
		}
		if len(ch.Aulas) == 1 {
			var ms []diario.MarcacaoNova
			for i, a := range ch.Alunos {
				if dia.Equal(d(3, 12).Time) && i >= 6 {
					break // chamada parcial em 12/3
				}
				m := diario.MarcacaoNova{AlunoID: a.ID, Estado: dominio.Presente}
				// Frequência variada: alunos de número maior têm mais faltas.
				switch {
				case a.Numero >= 10: // ~40% de faltas → risco de reprovação por frequência
					if (a.Numero+n)%5 == 0 || (a.Numero*3+n)%5 == 1 {
						m.Estado = dominio.Falta
					}
				case a.Numero >= 8: // ~20% de faltas → risco moderado
					if (a.Numero+n)%5 == 0 {
						m.Estado = dominio.Falta
					}
				default: // ~5% de faltas → frequência normal
					if (a.Numero*7+n*3)%23 == 0 {
						m.Estado = dominio.Falta
					}
				}
				if j, ok := justificativas[dia.String()]; ok && i == 2 {
					m.Estado, m.Justificativa = dominio.FaltaJustificada, &j
				}
				ms = append(ms, m)
			}
			if _, err := svc.GravarChamada(ctx, regente, turma4, dia, 1, ms); err != nil {
				return err
			}
			if !dia.Equal(d(3, 11).Time) {
				c := conteudos4B[n%len(conteudos4B)]
				var discs []uuid.UUID
				if n%len(conteudos4B) == 1 || n%len(conteudos4B) == 4 {
					discs = []uuid.UUID{porNome["Matemática"]}
				}
				if _, err := svc.GravarConteudo(ctx, regente, turma4, dia, 1, diario.NovoConteudo{Titulo: c.titulo, Texto: c.texto, DisciplinaIDs: discs}); err != nil {
					return err
				}
			}
			n++
		}

		// ── 7ºA: apenas a professora de Matemática lança chamada ───────────────
		ch7, err := svc.Dia(ctx, laura, turma7, dia)
		if err != nil {
			return err
		}
		for _, aula := range ch7.Aulas {
			if !aula.Lancar {
				continue
			}
			var ms []diario.MarcacaoNova
			for _, a := range ch7.Alunos {
				e := dominio.Presente
				if (a.Numero*5+aula.Ordem+dia.Day())%19 == 0 {
					e = dominio.Falta
				}
				ms = append(ms, diario.MarcacaoNova{AlunoID: a.ID, Estado: e})
			}
			if _, err := svc.GravarChamada(ctx, laura, turma7, dia, aula.Ordem, ms); err != nil {
				return err
			}
			if _, err := svc.GravarConteudo(ctx, laura, turma7, dia, aula.Ordem, diario.NovoConteudo{
				Titulo: "Potências e raízes",
				Texto:  "Potências e raízes: exercícios da página " + dia.Format("02") + ".",
			}); err != nil {
				return err
			}
		}
	}

	if err := semearChamadaPorDisciplina7A(ctx, svc, docentes7, turma7, limite); err != nil {
		return err
	}

	_, err = svc.CriarAulaExtra(ctx, laura, turma7, d(3, 13), porNome["Matemática"])
	return err
}
