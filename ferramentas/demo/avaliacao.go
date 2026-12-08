package main

import (
	"context"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
)

// periodo1ID retorna o ID do período 1 da turma, consultando direto no repositório.
func periodo1ID(ctx context.Context, b *repositorio.Banco, turmaID uuid.UUID) (uuid.UUID, error) {
	periodos, err := b.Repos().PeriodosDaTurma(ctx, turmaID)
	if err != nil {
		return uuid.Nil, err
	}
	for _, bm := range periodos {
		if bm.Numero == 1 {
			return bm.ID, nil
		}
	}
	return uuid.Nil, nil
}

// objetivos4B são os 5 objetivos de Língua Portuguesa para o 4ºB no período 1.
var objetivos4B = []dominio.NovoObjetivoItem{
	{Descricao: "Identificar a ideia central de um texto narrativo curto.", Referencia: "EF04LP01"},
	{Descricao: "Reconhecer prefixos e sufixos e inferir o significado de novas palavras.", Referencia: "EF04LP08"},
	{Descricao: "Produzir bilhete com remetente, destinatário, corpo e assinatura.", Referencia: "EF04LP12"},
	{Descricao: "Aplicar corretamente o uso de R e RR em diferentes posições.", Referencia: "EF04LP20"},
	{Descricao: "Organizar ideias em sequência lógica ao reescrever um texto.", Referencia: "EF04LP15"},
}

// objetivos7A são os 4 objetivos de Matemática para o 7ºA no período 1.
var objetivos7A = []dominio.NovoObjetivoItem{
	{Descricao: "Resolver equações de 1º grau com uma incógnita.", Referencia: "EF07MA13"},
	{Descricao: "Calcular potências com base e expoente inteiros.", Referencia: "EF07MA03"},
	{Descricao: "Aplicar as propriedades das operações com números racionais.", Referencia: "EF07MA07"},
	{Descricao: "Identificar e classificar polígonos regulares e irregulares.", Referencia: "EF07MA19"},
}

// semearAvaliacao insere objetivos e avaliações fictícias para o 4ºB e o 7ºA
// no período 1. Deve ser chamada após semearDiario.
func semearAvaliacao(ctx context.Context, b *repositorio.Banco, esc *escolar.Servico,
	_, regente, laura dominio.Ator, turma4, turma7 uuid.UUID, porNome map[string]uuid.UUID) error {
	svc := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})

	// Buscar os alunos ativos do 4ºB.
	alunos4, err := esc.Alunos(ctx, regente, turma4, false)
	if err != nil {
		return err
	}
	// Buscar os alunos ativos do 7ºA.
	alunos7, err := esc.Alunos(ctx, laura, turma7, false)
	if err != nil {
		return err
	}

	// Buscar período 1 de cada turma direto no repositório.
	periodo4ID, err := periodo1ID(ctx, b, turma4)
	if err != nil {
		return err
	}
	periodo7ID, err := periodo1ID(ctx, b, turma7)
	if err != nil {
		return err
	}

	discLP := porNome["Língua Portuguesa"]
	discMat := porNome["Matemática"]

	// === 4ºB — 5 objetivos de Língua Portuguesa ===
	criados4, err := svc.CriarObjetivos(ctx, regente, turma4, dominio.CriarObjetivosReq{
		PeriodoID:    periodo4ID,
		DisciplinaID: discLP,
		Objetivos:    objetivos4B,
	})
	if err != nil {
		return err
	}

	// Avaliações variadas: A, NA, NAV em mix por aluno × objetivo.
	// Os três primeiros alunos têm avaliação completa; os demais têm NAV no último objetivo.
	var alts4 []dominio.AlteracaoAvaliacao
	for i, al := range alunos4 {
		if !al.Ativo {
			continue
		}
		for j, obj := range criados4 {
			estado := dominio.EstadoA
			switch {
			case j == 4: // último objetivo: alunos do índice 3+ ficam NAV
				if i >= 3 {
					estado = dominio.EstadoNAV
				}
			case (i+j)%5 == 3: // padrão NA para alguns pares
				estado = dominio.EstadoNA
			case (i+j)%7 == 0: // NAV esparso
				estado = dominio.EstadoNAV
			}
			alts4 = append(alts4, dominio.AlteracaoAvaliacao{
				ObjetivoTurmaID: obj.ID,
				AlunoID:         al.ID,
				Estado:          estado,
			})
		}
	}
	if len(alts4) > 0 {
		if _, err := svc.GravarAvaliacoes(ctx, regente, dominio.GravarAvaliacoesReq{
			TurmaID:      turma4,
			DisciplinaID: discLP,
			PeriodoID:    periodo4ID,
			Alteracoes:   alts4,
		}); err != nil {
			return err
		}
	}

	// === 7ºA — 4 objetivos de Matemática (laura) ===
	criados7, err := svc.CriarObjetivos(ctx, laura, turma7, dominio.CriarObjetivosReq{
		PeriodoID:    periodo7ID,
		DisciplinaID: discMat,
		Objetivos:    objetivos7A,
	})
	if err != nil {
		return err
	}

	// Avaliações para os 8 primeiros alunos do 7ºA.
	maxAlunos := 8
	var alts7 []dominio.AlteracaoAvaliacao
	count := 0
	for _, al := range alunos7 {
		if !al.Ativo || count >= maxAlunos {
			continue
		}
		count++
		for k, obj := range criados7 {
			estado := dominio.EstadoA
			switch {
			case k == 3 && count > 5: // último objetivo: 3 alunos com NAV
				estado = dominio.EstadoNAV
			case (count+k)%4 == 2: // padrão NA
				estado = dominio.EstadoNA
			}
			alts7 = append(alts7, dominio.AlteracaoAvaliacao{
				ObjetivoTurmaID: obj.ID,
				AlunoID:         al.ID,
				Estado:          estado,
			})
		}
	}
	if len(alts7) > 0 {
		if _, err := svc.GravarAvaliacoes(ctx, laura, dominio.GravarAvaliacoesReq{
			TurmaID:      turma7,
			DisciplinaID: discMat,
			PeriodoID:    periodo7ID,
			Alteracoes:   alts7,
		}); err != nil {
			return err
		}
	}

	return nil
}
