package main

import (
	"context"
	"fmt"
	"time"

	"alcance/internal/dominio"
	svccontraturno "alcance/internal/servico/contraturno"
)

// semearContraturno cria atividades, matrículas, inscrições e presenças de demonstração.
func semearContraturno(
	ctx context.Context,
	svc *svccontraturno.Servico,
	admin, coordenacao, instrutor dominio.Ator,
	hoje time.Time,
	alunos []dominio.Aluno,
) error {
	hojeStr := hoje.Format("2006-01-02")

	// Atividade 1: Futebol (responsável: instrutor)
	futebol, err := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Futebol",
		Descricao:     "Treino de futebol no campo",
		ResponsavelID: instrutor.UsuarioID,
		DiasSemanaN:   []int{1, 3, 5},
		HoraInicio:    "13:00",
		HoraFim:       "14:30",
	}, coordenacao)
	if err != nil {
		return fmt.Errorf("criar atividade futebol: %w", err)
	}

	// Atividade 2: Reforço Matemática (responsável: coordenação)
	reforco, err := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Reforço — Matemática",
		Descricao:     "Apoio pedagógico em matemática",
		ResponsavelID: coordenacao.UsuarioID,
		DiasSemanaN:   []int{2, 4},
		HoraInicio:    "13:00",
		HoraFim:       "14:00",
	}, coordenacao)
	if err != nil {
		return fmt.Errorf("criar atividade reforço: %w", err)
	}

	// Atividade 3: Horário livre (admin)
	_, err = svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Horário Livre",
		ResponsavelID: admin.UsuarioID,
		DiasSemanaN:   []int{1, 2, 3, 4, 5},
		HoraInicio:    "12:00",
		HoraFim:       "13:00",
	}, admin)
	if err != nil {
		return fmt.Errorf("criar atividade horário livre: %w", err)
	}

	// Matricular os primeiros 6 alunos ativos no contraturno
	ativos := make([]dominio.Aluno, 0, 6)
	for _, a := range alunos {
		if a.Ativo && len(ativos) < 6 {
			ativos = append(ativos, a)
		}
	}

	matriculas := make([]dominio.MatriculaContraturno, 0, len(ativos))
	for _, al := range ativos {
		m, err := svc.CriarMatricula(ctx, dominio.CriarMatriculaReq{AlunoID: al.ID, Inicio: hojeStr}, coordenacao)
		if err != nil {
			return fmt.Errorf("criar matrícula %s: %w", al.Nome, err)
		}
		matriculas = append(matriculas, m)
	}

	// Inscrever os 4 primeiros em futebol e os 3 primeiros em reforço
	for i, m := range matriculas {
		if i < 4 {
			if _, err := svc.CriarInscricao(ctx, dominio.CriarInscricaoReq{
				MatriculaID: m.ID,
				AtividadeID: futebol.ID,
				Inicio:      hojeStr,
			}, coordenacao); err != nil {
				return fmt.Errorf("inscrever em futebol: %w", err)
			}
		}
		if i < 3 {
			if _, err := svc.CriarInscricao(ctx, dominio.CriarInscricaoReq{
				MatriculaID: m.ID,
				AtividadeID: reforco.ID,
				Inicio:      hojeStr,
			}, coordenacao); err != nil {
				return fmt.Errorf("inscrever em reforço: %w", err)
			}
		}
	}

	// Gravar presença do dia de hoje no futebol
	participantesFutebol, err := svc.ParticipantesAtividade(ctx, futebol.ID, instrutor)
	if err != nil {
		return fmt.Errorf("buscar participantes futebol: %w", err)
	}

	presencas := make([]dominio.ItemPresencaReq, len(participantesFutebol))
	for i, p := range participantesFutebol {
		estado := dominio.PresencaContraturnoP
		if i%3 == 2 { // um de cada três faltou
			estado = dominio.PresencaContraturnoF
		}
		presencas[i] = dominio.ItemPresencaReq{AlunoID: p.ID, Estado: estado}
	}
	if len(presencas) > 0 {
		if err := svc.GravarPresencas(ctx, futebol.ID, hojeStr, dominio.GradePresencaReq{Presencas: presencas}, instrutor); err != nil {
			return fmt.Errorf("gravar presenças futebol: %w", err)
		}
	}

	return nil
}
