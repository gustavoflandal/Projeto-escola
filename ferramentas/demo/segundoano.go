package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/ajustenota"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
)

// Segundo e terceiro anos letivos da demonstração (M8, contrato 11.5). Existem só para as capturas
// do perfil de avaliação, do quadro e do boletim com outro perfil; o 4ºB (2026) continua no modelo
// Brasil, sem nenhuma mudança.
//
//   - 2027: 6 períodos, escala 1 a 10 (uma casa) com tabela de faixas, aprovação 6,0, ajuste da nota
//     final limitado e o ajuste por série "1º ciclo" (1º ao 3º ano), com nota de aprovação 5,0 e
//     conceitos. Duas turmas: 2ºC (1º ciclo, nota e conceito) e 6ºC (perfil do ano). O perfil fica
//     travado pelas avaliações do 1º e do 2º período.
//   - 2028: 4 períodos, modelo Brasil, sem nenhuma avaliação: o perfil fica livre.
//
// Os dados são fictícios. Nenhum período é fechado: o último fica aberto, e é nele que o professor
// ajusta a nota final.

var (
	faixas2027 = []perfilavaliacao.FaixaDTO{
		faixa(0, 1), faixa(30, 3), faixa(50, 5), faixa(60, 6), faixa(70, 7), faixa(80, 8), faixa(90, 9), faixa(95, 10),
	}
	conceitos2027 = []perfilavaliacao.ConceitoDTO{
		conceito(1, "Em desenvolvimento"), conceito(5, "Satisfatório"), conceito(8, "Pleno"),
	}
	// atingidos2027 é quantos dos 5 objetivos cada aluno atinge; gira pelos alunos, disciplinas e períodos.
	atingidos2027 = []int{5, 4, 3, 5, 4, 2, 3, 5, 4}
)

func num(v int64) perfilavaliacao.Numero {
	return perfilavaliacao.Numero{Decimal: decimal.NewFromInt(v)}
}

func faixa(pct, nota int64) perfilavaliacao.FaixaDTO {
	return perfilavaliacao.FaixaDTO{PercentualDe: num(pct), Nota: num(nota)}
}

func conceito(de int64, rotulo string) perfilavaliacao.ConceitoDTO {
	return perfilavaliacao.ConceitoDTO{NotaDe: num(de), Rotulo: rotulo}
}

func ptr[T any](v T) *T { return &v }

var objetivos2027 = map[string][]dominio.NovoObjetivoItem{
	"Língua Portuguesa": {
		{Descricao: "Ler e compreender textos curtos de uso diário.", Referencia: "LP-27-01"},
		{Descricao: "Escrever frases com letra maiúscula e pontuação final.", Referencia: "LP-27-02"},
		{Descricao: "Reconhecer a sílaba tônica em palavras conhecidas.", Referencia: "LP-27-03"},
		{Descricao: "Recontar uma história na ordem em que os fatos ocorrem.", Referencia: "LP-27-04"},
		{Descricao: "Usar o dicionário para encontrar o sentido de uma palavra.", Referencia: "LP-27-05"},
	},
	"Matemática": {
		{Descricao: "Resolver adições e subtrações com reagrupamento.", Referencia: "MA-27-01"},
		{Descricao: "Reconhecer o valor posicional dos algarismos.", Referencia: "MA-27-02"},
		{Descricao: "Comparar e ordenar números naturais.", Referencia: "MA-27-03"},
		{Descricao: "Resolver problemas com a ideia de multiplicação.", Referencia: "MA-27-04"},
		{Descricao: "Ler horas inteiras e meias horas no relógio.", Referencia: "MA-27-05"},
	},
}

// Nomes inventados (nenhum aluno real).
var alunos2027 = map[string][]string{
	"2ºC": {"Agnes Valadares", "Breno Tomé Aguiar", "Clara Medeiros Dutra", "Dante Salgado", "Elaine Magalhães Reis", "Fábio Henrique Lessa"},
	"6ºC": {"Gilda Freitas Moura", "Henrique Bastos Veiga", "Ingrid Cavalcante", "Jonas Peralta Dias", "Kelly Sanches Prado", "Lucas Aurélio Neto"},
}

// semearAnosM8 cria 2027 e 2028. Deve rodar depois do 2026 e antes da auditoria da demonstração,
// para não mudar os registros que ela monta. A regente é a Beatriz, que já existe: nenhuma conta
// nova muda a lista de usuários.
func semearAnosM8(ctx context.Context, b *repositorio.Banco, motor aplicacao.Preparador, svc *escolar.Servico,
	admin, regente dominio.Ator, porNome map[string]uuid.UUID) error {
	d := func(ano int, m time.Month, dia int) dominio.Data { return dominio.NovaData(ano, m, dia) }
	p := func(n int) *int { return &n }

	ano27, err := svc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2027, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2027, 2, 8), Fim: d(2027, 3, 26), DiasPrevistos: p(34)},
		{Numero: 2, Inicio: d(2027, 3, 29), Fim: d(2027, 5, 14), DiasPrevistos: p(34)},
		{Numero: 3, Inicio: d(2027, 5, 17), Fim: d(2027, 7, 2), DiasPrevistos: p(34)},
		{Numero: 4, Inicio: d(2027, 7, 26), Fim: d(2027, 9, 3), DiasPrevistos: p(30)},
		{Numero: 5, Inicio: d(2027, 9, 6), Fim: d(2027, 10, 22), DiasPrevistos: p(34)},
		{Numero: 6, Inicio: d(2027, 10, 25), Fim: d(2027, 12, 17), DiasPrevistos: p(38)},
	}})
	if err != nil {
		return fmt.Errorf("ano 2027: %w", err)
	}
	// 2028: livre, no modelo Brasil, sem nenhuma avaliação.
	if _, err := svc.CriarAnoLetivo(ctx, admin, dominio.AnoLetivo{Ano: 2028, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2028, 2, 7), Fim: d(2028, 4, 28), DiasPrevistos: p(55)},
		{Numero: 2, Inicio: d(2028, 5, 2), Fim: d(2028, 7, 14), DiasPrevistos: p(52)},
		{Numero: 3, Inicio: d(2028, 7, 31), Fim: d(2028, 10, 6), DiasPrevistos: p(50)},
		{Numero: 4, Inicio: d(2028, 10, 9), Fim: d(2028, 12, 15), DiasPrevistos: p(48)},
	}}); err != nil {
		return fmt.Errorf("ano 2028: %w", err)
	}

	// Turmas de 2027, com série (obrigatória quando o perfil tem ajuste por série).
	reg := regente.UsuarioID
	turmas := map[string]uuid.UUID{}
	for _, t := range []struct {
		nome string
		ano  int
	}{{"2ºC", 2}, {"6ºC", 6}} {
		nova, err := svc.CriarTurma(ctx, admin, escolar.NovaTurma{AnoLetivoID: ano27.ID, Nome: t.nome, Turno: dominio.TurnoManha,
			RegenteID: &reg, Serie: &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: t.ano}})
		if err != nil {
			return fmt.Errorf("turma %s: %w", t.nome, err)
		}
		turmas[t.nome] = nova.ID
		if _, err := svc.DefinirVinculos(ctx, admin, nova.ID, []escolar.VinculoNovo{
			{DisciplinaID: porNome["Língua Portuguesa"], ProfessorID: &reg},
			{DisciplinaID: porNome["Matemática"], ProfessorID: &reg},
		}); err != nil {
			return fmt.Errorf("vínculos de %s: %w", t.nome, err)
		}
		for i, nome := range alunos2027[t.nome] {
			n := nome
			nasc := dominio.NovaData(2027-t.ano-6, time.Month(i%12+1), i%27+1)
			if _, err := svc.CriarAluno(ctx, admin, nova.ID, escolar.DadosAluno{Nome: &n, DataNascimento: &nasc}); err != nil {
				return fmt.Errorf("aluno %s: %w", nome, err)
			}
		}
	}

	// Perfil de 2027, antes da primeira avaliação (a estrutura trava depois dela).
	perfis := perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: b, Auditoria: motor})
	atual, err := perfis.Obter(ctx, admin, ano27.ID)
	if err != nil {
		return err
	}
	c := atual.Corpo
	c.Escala = perfilavaliacao.Escala{Minima: ptr(num(1)), Maxima: ptr(num(10)), CasasDecimais: ptr(1)}
	c.Conversao = perfilavaliacao.Conversao{Forma: "tabela", Faixas: faixas2027}
	c.AjusteNotaFinal = perfilavaliacao.AjusteNotaFinal{Modo: ptr("limitado"), Limite: ptr(num(1))}
	c.AjustesSerie = []perfilavaliacao.AjusteSerieDTO{{
		Nome: "1º ciclo", Nivel: "fundamental", AnoDe: 1, AnoAte: 3,
		Aprovacao: perfilavaliacao.Aprovacao{Nota: ptr(num(5))},
		Expressao: perfilavaliacao.Expressao{Forma: ptr("numero_e_conceito"), Conceitos: conceitos2027},
	}}
	if _, err := perfis.Atualizar(ctx, admin, ano27.ID, c); err != nil {
		return fmt.Errorf("perfil de 2027: %w", err)
	}

	// Avaliações dos períodos 1 e 2 (os demais ficam vazios: o seletor mostra os 6).
	av := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motor})
	for ti, nomeTurma := range []string{"2ºC", "6ºC"} {
		turmaID := turmas[nomeTurma]
		alunos, err := svc.Alunos(ctx, regente, turmaID, false)
		if err != nil {
			return err
		}
		for di, disc := range []string{"Língua Portuguesa", "Matemática"} {
			for per := 1; per <= 2; per++ {
				periodoID, err := periodoNumID(ctx, b.Repos(), turmaID, per)
				if err != nil {
					return err
				}
				criados, err := av.CriarObjetivos(ctx, regente, turmaID, dominio.CriarObjetivosReq{
					PeriodoID: periodoID, DisciplinaID: porNome[disc], Objetivos: objetivos2027[disc]})
				if err != nil {
					return fmt.Errorf("objetivos %s %s: %w", nomeTurma, disc, err)
				}
				var alts []dominio.AlteracaoAvaliacao
				for ai, al := range alunos {
					k := atingidos2027[(ai+di+per+ti)%len(atingidos2027)]
					for oi, obj := range criados {
						estado := dominio.EstadoNA
						if oi < k {
							estado = dominio.EstadoA
						}
						alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: obj.ID, AlunoID: al.ID, Estado: estado})
					}
				}
				if _, err := av.GravarAvaliacoes(ctx, regente, dominio.GravarAvaliacoesReq{
					TurmaID: turmaID, DisciplinaID: porNome[disc], PeriodoID: periodoID, Alteracoes: alts}); err != nil {
					return fmt.Errorf("avaliações %s %s: %w", nomeTurma, disc, err)
				}
			}
		}
	}

	return semearAjustesM8(ctx, b, motor, admin, regente, perfis, ano27.ID, turmas["6ºC"], porNome["Matemática"])
}

// semearAjustesM8 lança dois ajustes da nota final do 6ºC em Matemática, a partir do intervalo que o
// próprio quadro oferece, e depois reduz o limite do perfil: o primeiro deixa de caber ("a revisar").
func semearAjustesM8(ctx context.Context, b *repositorio.Banco, motor aplicacao.Preparador, admin, regente dominio.Ator,
	perfis *perfilavaliacao.Servico, anoID, turmaID, discID uuid.UUID) error {
	q := quadro.Novo(aplicacao.ArmazemQuadro{Banco: b})
	ajustes := ajustenota.Novo(aplicacao.ArmazemAjusteNota{Banco: b, Auditoria: motor})

	quad, err := q.MontarQuadro(ctx, turmaID, regente)
	if err != nil {
		return err
	}
	oito := decimal.NewFromInt(8)
	var candidatas []quadro.CelulaQuadro
	for _, cel := range quad.Celulas {
		if cel.DisciplinaID == discID && cel.PodeAjustar != nil && cel.MediaAnual != nil &&
			cel.PodeAjustar.Maximo.GreaterThan(*cel.MediaAnual) && cel.MediaAnual.LessThanOrEqual(oito) {
			candidatas = append(candidatas, cel)
		}
	}
	if len(candidatas) < 2 {
		return fmt.Errorf("a demonstração precisa de 2 células ajustáveis no 6ºC, achou %d", len(candidatas))
	}
	// A primeira vai ao limite (1,0); a segunda sobe 0,4, que continuará dentro do limite reduzido.
	pedidos := []struct {
		cel           quadro.CelulaQuadro
		nota          decimal.Decimal
		justificativa string
	}{
		{candidatas[0], candidatas[0].PodeAjustar.Maximo, "Recuperou os objetivos do primeiro período nas atividades de reforço."},
		{candidatas[1], candidatas[1].MediaAnual.Add(decimal.RequireFromString("0.4")), "Participação constante e melhora nos registros em sala."},
	}
	for _, pd := range pedidos {
		if _, err := ajustes.Ajustar(ctx, regente, turmaID, pd.cel.AlunoID, discID,
			ajustenota.Corpo{Nota: dominio.NovaNotaTexto(pd.nota), Justificativa: pd.justificativa}); err != nil {
			return fmt.Errorf("ajuste de %s: %w", pd.cel.AlunoNome, err)
		}
	}

	// A escola reduz o limite do ajuste para 0,5 (item de política, editável com o perfil travado):
	// o primeiro ajuste deixa de caber e fica "a revisar" (D-61).
	atual, err := perfis.Obter(ctx, admin, anoID)
	if err != nil {
		return err
	}
	c := atual.Corpo
	c.AjusteNotaFinal.Limite = ptr(num(0))
	c.AjusteNotaFinal.Limite.Decimal = decimal.RequireFromString("0.5")
	if _, err := perfis.Atualizar(ctx, admin, anoID, c); err != nil {
		return fmt.Errorf("reduzir o limite do ajuste: %w", err)
	}
	return nil
}
