package main

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/auditoria"
	svcavaliacao "alcance/internal/servico/avaliacao"
	"alcance/internal/servico/diario"
)

// Dispositivos e navegadores fictícios da demonstração (ADR-0018, seção 6).
var (
	dispositivoSecretaria = uuid.MustParse("00000000-0000-4000-8000-0000000000a1")
	dispositivoSalaDeAula = uuid.MustParse("00000000-0000-4000-8000-0000000000b2")
)

const (
	navegadorSecretaria = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
	navegadorTablet     = "Mozilla/5.0 (Linux; Android 13; Tablet) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36"
)

// comOrigem completa o ator com a origem de uma requisição fictícia (tela, IP, dispositivo e navegador).
func comOrigem(a dominio.Ator, tela, ip string, disp uuid.UUID, navegador string) dominio.Ator {
	a.Tela, a.IP, a.Navegador = tela, ip, navegador
	a.Dispositivo = &disp
	return a
}

// semearAuditoria acrescenta ao banco da demonstração os registros que as capturas do M7b
// precisam: acessos (pela fila), alterações de avaliação, de objetivo e de chamada, impressão e
// exportações. Tudo passa pelo motor real. A última alteração é a de chamada, que o catálogo de
// capturas abre como "primeiro registro de Alteração".
func semearAuditoria(ctx context.Context, b *repositorio.Banco, motor *auditoria.Motor,
	admin, coordenacao, regente, laura dominio.Ator, turma4, turma7 uuid.UUID, porNome map[string]uuid.UUID) error {
	sala := func(a dominio.Ator, tela string) dominio.Ator {
		return comOrigem(a, tela, "192.168.10.24", dispositivoSalaDeAula, navegadorTablet)
	}
	secretaria := func(a dominio.Ator, tela string) dominio.Ator {
		return comOrigem(a, tela, "192.168.10.5", dispositivoSecretaria, navegadorSecretaria)
	}
	alunos4, err := b.Repos().Alunos(ctx, turma4, false)
	if err != nil {
		return err
	}
	if len(alunos4) < 4 {
		return fmt.Errorf("a demonstração do 4ºB tem alunos de menos para a auditoria")
	}
	periodo4, err := periodo1ID(ctx, b, turma4)
	if err != nil {
		return err
	}
	ava := svcavaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})
	dia := diario.Novo(aplicacao.ArmazemDiario{Banco: b, Auditoria: motorDemo}, nil)

	// Acessos (caminho da fila): quem abriu o quê.
	for _, a := range []struct {
		ator  dominio.Ator
		tela  string
		aluno *dominio.Aluno
	}{
		{sala(regente, "chamada.dia"), "chamada.dia", &alunos4[0]},
		{sala(regente, "alunos"), "alunos", nil},
		{sala(regente, "avaliacao.grade"), "avaliacao.grade", nil},
		{secretaria(coordenacao, "boletim"), "boletim", &alunos4[1]},
		{secretaria(coordenacao, "quadro_medias"), "quadro_medias", nil},
		{secretaria(admin, "alunos"), "alunos", nil},
		{secretaria(admin, "painel"), "painel", nil},
	} {
		var alunos []uuid.UUID
		if a.aluno != nil {
			alunos = []uuid.UUID{a.aluno.ID}
		}
		reg := a.ator.NovoRegistro("", uuid.Nil, dominio.AcaoAcesso, nil, nil, alunos...)
		motor.Enfileirar(reg)
	}

	// Impressão do boletim de um aluno (dado de aluno: obrigatória, caminho síncrono).
	imp := secretaria(coordenacao, "boletim").NovoRegistro("aluno", alunos4[1].ID, dominio.AcaoImpressao, nil, nil, alunos4[1].ID)
	if err := motor.GravarSincrono(ctx, imp); err != nil {
		return fmt.Errorf("impressão: %w", err)
	}
	// Exportação do boletim em PDF e da própria trilha de auditoria (planilha).
	exp := secretaria(coordenacao, "boletim").NovoRegistro("boletim", alunos4[1].ID, dominio.AcaoExportacao, nil, nil, alunos4[1].ID)
	if err := motor.GravarSincrono(ctx, exp); err != nil {
		return fmt.Errorf("exportação do boletim: %w", err)
	}
	planilha := secretaria(admin, "auditoria.consulta").NovoRegistro("", uuid.Nil, dominio.AcaoExportacao, nil,
		map[string]any{"formato": "csv", "de": "2026-11-07", "ate": "2026-11-14"})
	if err := motor.GravarSincrono(ctx, planilha); err != nil {
		return fmt.Errorf("exportação da auditoria: %w", err)
	}

	// Objetivo editado (alteração de objetivo).
	grade, err := ava.ListarObjetivos(ctx, sala(regente, "objetivos"), turma4, porNome["Língua Portuguesa"], periodo4)
	if err != nil {
		return err
	}
	if len(grade.Objetivos) < 2 {
		return fmt.Errorf("o 4ºB deveria ter objetivos de Língua Portuguesa")
	}
	nova := "Reconhecer prefixos e sufixos e inferir o sentido de palavras novas."
	if _, err := ava.EditarObjetivo(ctx, sala(regente, "objetivos"), grade.Objetivos[1].ID, dominio.EditarObjetivoReq{Descricao: &nova}); err != nil {
		return err
	}

	// Avaliação alterada: três alunos passam a NA no primeiro objetivo.
	var alts []dominio.AlteracaoAvaliacao
	for _, al := range alunos4[:3] {
		alts = append(alts, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: grade.Objetivos[0].ID, AlunoID: al.ID, Estado: dominio.EstadoNA})
	}
	if _, err := ava.GravarAvaliacoes(ctx, sala(regente, "avaliacao.grade"), dominio.GravarAvaliacoesReq{
		TurmaID: turma4, DisciplinaID: porNome["Língua Portuguesa"], PeriodoID: periodo4, Alteracoes: alts}); err != nil {
		return err
	}

	// Chamada corrigida (a última alteração do banco): uma falta vira justificada e um
	// presente vira falta, com antes e depois visíveis no detalhe.
	data := dominio.NovaData(2026, 10, 23)
	ch, err := dia.Dia(ctx, sala(regente, "chamada.dia"), turma4, data)
	if err != nil {
		return err
	}
	if len(ch.Aulas) == 0 {
		return fmt.Errorf("sem aula no dia %s", data)
	}
	just := "Atestado médico entregue na secretaria"
	var ms []diario.MarcacaoNova
	for i, a := range ch.Alunos {
		m := diario.MarcacaoNova{AlunoID: a.ID, Estado: dominio.Presente}
		switch i {
		case 1:
			m.Estado = dominio.Falta
		case 9:
			m.Estado, m.Justificativa = dominio.FaltaJustificada, &just
		}
		ms = append(ms, m)
	}
	if _, err := dia.GravarChamada(ctx, sala(regente, "chamada.dia"), turma4, data, ch.Aulas[0].Ordem, ms); err != nil {
		return err
	}
	return nil
}
