package avaliacao_test

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/perfil"
)

// instantaneoGravado devolve a versão e o JSON do instantâneo do fechamento.
func (f *fixtura) instantaneoGravado(fechamentoID uuid.UUID) (int, []byte) {
	f.t.Helper()
	versao, raw, err := f.banco.Repos().InstantaneoDoFechamento(ctx, fechamentoID)
	f.ok(err)
	if versao == nil || raw == nil {
		f.t.Fatalf("fechamento %s sem instantâneo (versão %v, JSON %s)", fechamentoID, versao, raw)
	}
	return *versao, raw
}

// TestFechamentoModeloBrasilIgual (contrato do M8, 12.4): fechar um período com o perfil migrado
// grava nota, nota_exata, contagens e critério iguais aos do M7 para o mesmo cenário, além do
// instantâneo do perfil efetivo (versão e formato 1) e sem tocar a nota calculada de outro modo.
func TestFechamentoModeloBrasilIgual(t *testing.T) {
	casos := []struct {
		nome     string
		criterio string // critério de denominador do perfil
	}{
		{"cadastrados (padrão da planilha)", "cadastrados"},
		{"avaliados", "avaliados"},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			f := novaFixtura(t)
			if _, err := f.banco.Pool.Exec(ctx, `UPDATE perfil_avaliacao SET criterio_denominador = $1`, k.criterio); err != nil {
				t.Fatal(err)
			}
			// 19 objetivos: Ana atinge 14 (14 ÷ 19 = 7,3684 → 7,4), Bruno atinge os 19 (10,0) e Carla
			// não atinge nenhum (0,0: nota zero, e não "—").
			descs := make([]string, 19)
			for i := range descs {
				descs[i] = "Objetivo " + strconv.Itoa(i+1)
			}
			objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, descs...)
			var alteracoes []dominio.AlteracaoAvaliacao
			for i, o := range objs {
				estado := func(atinge bool) dominio.EstadoAvaliacao {
					if atinge {
						return dominio.EstadoA
					}
					return dominio.EstadoNA
				}
				alteracoes = append(alteracoes,
					dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: f.alunos[0].ID, Estado: estado(i < 14)},
					dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: f.alunos[1].ID, Estado: estado(true)},
					dominio.AlteracaoAvaliacao{ObjetivoTurmaID: o.ID, AlunoID: f.alunos[2].ID, Estado: estado(false)})
			}
			_, err := f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
				TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alteracoes})
			f.ok(err)
			fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
			f.ok(err)

			esperado := map[uuid.UUID]struct {
				nota, exata string
				atingidos   int
			}{
				f.alunos[0].ID: {"7.4", "7.3684", 14},
				f.alunos[1].ID: {"10", "10", 19},
				f.alunos[2].ID: {"0", "0", 0},
			}
			linhas := 0
			for _, nf := range fech.NotasFechadas {
				e, ok := esperado[nf.AlunoID]
				if !ok {
					continue
				}
				linhas++
				if nf.Nota == nil || nf.Nota.String() != e.nota || nf.NotaExata == nil || nf.NotaExata.String() != e.exata ||
					nf.Atingidos != e.atingidos || nf.Avaliados != 19 || nf.Cadastrados != 19 || nf.CriterioDenominador != k.criterio {
					t.Errorf("nota fechada devolvida de %s: %+v", nf.AlunoID, nf)
				}
				// O que ficou no banco é o mesmo.
				var nota, exata decimal.Decimal
				var crit string
				var at, av, cad int
				f.ok(f.banco.Pool.QueryRow(ctx, `SELECT nota, nota_exata, atingidos, avaliados, cadastrados, criterio_denominador
					FROM nota_fechada WHERE fechamento_id = $1 AND aluno_id = $2`, fech.ID, nf.AlunoID).Scan(&nota, &exata, &at, &av, &cad, &crit))
				if nota.String() != e.nota || exata.String() != e.exata || at != e.atingidos || av != 19 || cad != 19 || crit != k.criterio {
					t.Errorf("nota fechada gravada de %s: %s %s %d/%d/%d %s", nf.AlunoID, nota, exata, at, av, cad, crit)
				}
			}
			if linhas != 3 {
				t.Fatalf("notas fechadas conferidas: %d, esperava 3", linhas)
			}

			// O instantâneo é o perfil efetivo do momento, no formato 1.
			versao, raw := f.instantaneoGravado(fech.ID)
			p, err := f.banco.Repos().PerfilDoAno(ctx, f.anoID())
			f.ok(err)
			if versao != p.Versao {
				t.Errorf("perfil_versao = %d, a versão do perfil é %d", versao, p.Versao)
			}
			quer, err := perfil.CodificarInstantaneo(perfil.Efetivo(p, nil))
			f.ok(err)
			var a, b map[string]any
			f.ok(json.Unmarshal(raw, &a))
			f.ok(json.Unmarshal(quer, &b))
			if !reflect.DeepEqual(a, b) {
				t.Errorf("instantâneo gravado:\n got  %s\n want %s", raw, quer)
			}
			if a["denominador"] != k.criterio {
				t.Errorf("o instantâneo traz o critério %v, o perfil tem %s", a["denominador"], k.criterio)
			}
		})
	}
}

// TestFechamentoGravaOPerfilDaSerie: o instantâneo é o perfil EFETIVO da turma (ano mais o
// ajuste da série dela), e não o perfil do ano.
func TestFechamentoGravaOPerfilDaSerie(t *testing.T) {
	f := novaFixtura(t)
	f.ok(f.banco.Repos().DefinirSerieDaTurma(ctx, f.turma, &dominio.Serie{Nivel: dominio.NivelFundamental, Ano: 4}))
	var perfilID uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM perfil_avaliacao`).Scan(&perfilID))
	_, err := f.banco.Pool.Exec(ctx, `INSERT INTO perfil_avaliacao_serie (perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate,
		nota_aprovacao, permite_reprovacao) VALUES ($1, '4º ao 5º', 'fundamental', 4, 5, 7.5, false)`, perfilID)
	f.ok(err)

	objs := f.criarObjetivos(f.regente, f.turma, f.mat, f.per1, "Obj 1")
	var alteracoes []dominio.AlteracaoAvaliacao
	for _, a := range f.alunos {
		alteracoes = append(alteracoes, dominio.AlteracaoAvaliacao{ObjetivoTurmaID: objs[0].ID, AlunoID: a.ID, Estado: dominio.EstadoA})
	}
	_, err = f.svc.GravarAvaliacoes(ctx, f.regente, dominio.GravarAvaliacoesReq{
		TurmaID: f.turma, DisciplinaID: f.mat, PeriodoID: f.per1, Alteracoes: alteracoes})
	f.ok(err)
	fech, err := f.svc.FecharPeriodo(ctx, f.regente, f.turma, f.mat, f.per1)
	f.ok(err)

	_, raw := f.instantaneoGravado(fech.ID)
	efetivo, err := perfil.DecodificarInstantaneo(raw)
	f.ok(err)
	if efetivo.NotaAprovacao.String() != "7.5" || efetivo.PermiteReprovacao {
		t.Errorf("o instantâneo deveria trazer o ajuste da série (aprovação 7,5, sem reprovação): %+v", efetivo)
	}
}

// anoID é o id do único ano letivo da fixtura.
func (f *fixtura) anoID() uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	f.ok(f.banco.Pool.QueryRow(ctx, `SELECT id FROM ano_letivo`).Scan(&id))
	return id
}
