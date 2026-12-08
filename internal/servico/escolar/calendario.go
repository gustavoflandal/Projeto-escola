package escolar

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
)

// Calendario é a resposta de GET /turmas/{id}/dias-letivos (RF-CAL-04).
type Calendario struct {
	Dias   []dominio.DiaLetivo    `json:"dias"`
	Totais []dominio.TotalPeriodo `json:"totais"`
}

// Calendario lista os dias da turma e os totais por período contra o previsto.
func (s *Servico) Calendario(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, periodo int) (Calendario, error) {
	d := s.armazem.Dados()
	if _, err := autorizacao.Turma(ctx, d, ator, turmaID); err != nil {
		return Calendario{}, err
	}
	if periodo < 0 || periodo > dominio.MaxPeriodos {
		return Calendario{}, (&validacao{campos: map[string]string{"periodo": "Use de 1 a " + itoa(dominio.MaxPeriodos) + "."}}).resultado()
	}
	dias, err := d.DiasLetivos(ctx, turmaID, periodo)
	if err != nil {
		return Calendario{}, err
	}
	totais, err := d.TotaisDiasLetivos(ctx, turmaID)
	if err != nil {
		return Calendario{}, err
	}
	if dias == nil {
		dias = []dominio.DiaLetivo{}
	}
	if totais == nil {
		totais = []dominio.TotalPeriodo{}
	}
	return Calendario{Dias: dias, Totais: totais}, nil
}

// NovosDias é o corpo de POST /turmas/{id}/dias-letivos: datas avulsas ou um intervalo.
type NovosDias struct {
	Datas     []dominio.Data `json:"datas"`
	Intervalo *struct {
		Inicio     dominio.Data `json:"inicio"`
		Fim        dominio.Data `json:"fim"`
		DiasSemana []int        `json:"diasSemana"`
	} `json:"intervalo"`
}

// ResultadoDias informa quantas datas foram criadas e quantas já existiam.
type ResultadoDias struct {
	Criados   int `json:"criados"`
	Ignorados int `json:"ignorados"`
}

const maxDiasPorLote = 400

// IncluirDias cadastra dias letivos (RF-CAL-02), derivando o período da data
// (RF-CAL-03). Datas já cadastradas são ignoradas: a operação é idempotente.
func (s *Servico) IncluirDias(ctx context.Context, ator dominio.Ator, turmaID uuid.UUID, n NovosDias) (ResultadoDias, error) {
	datas := slices.Clone(n.Datas)
	if n.Intervalo != nil {
		ds := n.Intervalo.DiasSemana
		if len(ds) == 0 {
			ds = []int{1, 2, 3, 4, 5}
		}
		var v validacao
		for _, d := range ds {
			if d < 1 || d > 7 {
				v.erro("intervalo.diasSemana", "Use de 1 (segunda) a 7 (domingo).")
			}
		}
		if n.Intervalo.Inicio.IsZero() || n.Intervalo.Fim.IsZero() || n.Intervalo.Fim.Before(n.Intervalo.Inicio.Time) {
			v.erro("intervalo", "O fim precisa ser igual ou posterior ao início.")
		} else if n.Intervalo.Fim.Sub(n.Intervalo.Inicio.Time).Hours() > 24*400 {
			v.erro("intervalo", "Intervalo longo demais.")
		}
		if err := v.resultado(); err != nil {
			return ResultadoDias{}, err
		}
		datas = append(datas, diasEntre(n.Intervalo.Inicio, n.Intervalo.Fim, ds)...)
	}
	if len(datas) == 0 {
		return ResultadoDias{}, (&validacao{campos: map[string]string{"datas": "Informe ao menos uma data ou um intervalo."}}).resultado()
	}
	if len(datas) > maxDiasPorLote {
		return ResultadoDias{}, (&validacao{campos: map[string]string{"datas": "No máximo 400 datas por vez."}}).resultado()
	}
	var res ResultadoDias
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAnoDaTurma(ctx, turmaID); err != nil {
			return err
		}
		bs, err := d.PeriodosDaTurma(ctx, turmaID)
		if err != nil {
			return err
		}
		fora := map[string]string{}
		criadas := []string{}
		for _, data := range datas {
			b, ok := periodoDaData(bs, data)
			if !ok {
				fora[data.String()] = "Fora dos bimestres do ano letivo."
				continue
			}
			criado, err := d.CriarDiaLetivo(ctx, turmaID, data, b.ID)
			if err != nil {
				return err
			}
			if criado {
				res.Criados++
				criadas = append(criadas, data.String())
			} else {
				res.Ignorados++
			}
		}
		if len(fora) > 0 {
			e := regraViolada("DATA_FORA_DOS_PERIODOS", "Há datas fora dos bimestres do ano letivo; nada foi gravado.")
			for k, m := range fora {
				e = e.ComCampo(k, m)
			}
			return e
		}
		if res.Criados == 0 {
			return nil
		}
		return auditar(ctx, d, ator, "dia_letivo", turmaID, dominio.AcaoCadastro, nil, map[string]any{"datas": criadas})
	})
	return res, err
}

// AlteracaoDia traz os campos de PATCH /dias-letivos/{id}.
type AlteracaoDia struct {
	Letivo          *bool   `json:"letivo"`
	MotivoNaoLetivo *string `json:"motivoNaoLetivo"`
	PeriodoNumero   *int    `json:"periodoNumero"`
}

// AlterarDia corrige o período (RF-CAL-03) ou marca o dia como não letivo (RF-CAL-05).
func (s *Servico) AlterarDia(ctx context.Context, ator dominio.Ator, diaID uuid.UUID, alt AlteracaoDia) (dominio.DiaLetivo, error) {
	var resultado dominio.DiaLetivo
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.DiaLetivo(ctx, d, ator, diaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		if err := d.TravarAnoDaTurma(ctx, acesso.TurmaID); err != nil {
			return err
		}
		antes, err := d.DiaLetivoPorID(ctx, diaID)
		if err != nil {
			return err
		}
		dia := antes
		var v validacao
		if alt.Letivo != nil {
			dia.Letivo = *alt.Letivo
		}
		if alt.MotivoNaoLetivo != nil {
			dia.MotivoNaoLetivo = vazioParaNulo(v.texto("motivoNaoLetivo", *alt.MotivoNaoLetivo, false, 100))
		}
		if dia.Letivo {
			dia.MotivoNaoLetivo = nil
		} else if dia.MotivoNaoLetivo == nil {
			v.erro("motivoNaoLetivo", "Informe o motivo (feriado, recesso, suspensão...).")
		}
		if alt.PeriodoNumero != nil {
			bs, err := d.PeriodosDaTurma(ctx, antes.TurmaID)
			if err != nil {
				return err
			}
			derivado, _ := periodoDaData(bs, antes.Data)
			n := *alt.PeriodoNumero
			if n < 1 || n > len(bs) || (derivado.Numero != 0 && abs(n-derivado.Numero) > 1) {
				v.erro("periodoNumero", "A correção só pode mover a data para o bimestre vizinho.")
			} else {
				dia.PeriodoID, dia.PeriodoNumero = bs[n-1].ID, n
				dia.PeriodoCorrigido = n != derivado.Numero
			}
		}
		if err := v.resultado(); err != nil {
			return err
		}
		if err := d.AtualizarDiaLetivo(ctx, dia); err != nil {
			return err
		}
		resultado = dia
		return auditar(ctx, d, ator, "dia_letivo", diaID, dominio.AcaoAlteracao, antes, dia)
	})
	return resultado, err
}

// RemoverDia tira a data do calendário. A partir do M2, só sem chamada lançada.
func (s *Servico) RemoverDia(ctx context.Context, ator dominio.Ator, diaID uuid.UUID) error {
	return s.armazem.EmTransacao(ctx, func(d Dados) error {
		acesso, err := autorizacao.DiaLetivo(ctx, d, ator, diaID)
		if err != nil {
			return err
		}
		if err := acesso.ExigirGerir(); err != nil {
			return err
		}
		antes, err := d.DiaLetivoPorID(ctx, diaID)
		if err != nil {
			return err
		}
		if err := d.RemoverDiaLetivo(ctx, diaID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "dia_letivo", diaID, dominio.AcaoExclusao, antes, nil)
	})
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
