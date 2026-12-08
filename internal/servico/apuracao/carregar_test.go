package apuracao_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/perfil"
)

// falso é um apuracao.Dados em memória: devolve o perfil Brasil e listas vazias, e falha na leitura
// cujo nome estiver em falha.
type falso struct {
	falha       string
	fechamentos []repositorio.FechamentoInfo2
}

var errFalso = errors.New("falha de leitura")

func (d falso) quebra(nome string) error {
	if d.falha == nome {
		return errFalso
	}
	return nil
}

func (d falso) PerfilDaTurma(context.Context, uuid.UUID) (dominio.PerfilDaTurma, error) {
	return dominio.PerfilDaTurma{Perfil: perfil.ModeloBrasil()}, d.quebra("PerfilDaTurma")
}

func (d falso) TurmaDisciplinasDaTurma(context.Context, uuid.UUID) ([]repositorio.TurmaDisciplinaInfo, error) {
	return nil, d.quebra("TurmaDisciplinasDaTurma")
}

func (d falso) PeriodosResumo(context.Context, uuid.UUID) ([]repositorio.PeriodoInfo, error) {
	return nil, d.quebra("PeriodosResumo")
}

func (d falso) CelulasAbertas(context.Context, uuid.UUID) ([]repositorio.CelulaAberta, error) {
	return nil, d.quebra("CelulasAbertas")
}

func (d falso) NotasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.NotaFechadaQuadro, error) {
	return nil, d.quebra("NotasFechadasDaTurma")
}

func (d falso) ChamadaDaTurma(context.Context, uuid.UUID) ([]repositorio.ChamadaDoAluno, error) {
	return nil, d.quebra("ChamadaDaTurma")
}

func (d falso) FrequenciasFechadasDaTurma(context.Context, uuid.UUID) ([]repositorio.FrequenciaFechadaDaTurma, error) {
	return nil, d.quebra("FrequenciasFechadasDaTurma")
}

func (d falso) FechamentosDaTurma(context.Context, uuid.UUID) ([]repositorio.FechamentoInfo2, error) {
	return d.fechamentos, d.quebra("FechamentosDaTurma")
}

func (d falso) AjustesDaTurma(context.Context, uuid.UUID) ([]dominio.AjusteNotaFinal, error) {
	return nil, d.quebra("AjustesDaTurma")
}

// TestCarregarPropagaOErroDeCadaLeitura: nenhuma leitura que falha vira uma turma pela metade.
func TestCarregarPropagaOErroDeCadaLeitura(t *testing.T) {
	for _, nome := range []string{"PerfilDaTurma", "TurmaDisciplinasDaTurma", "PeriodosResumo", "FechamentosDaTurma",
		"NotasFechadasDaTurma", "ChamadaDaTurma", "FrequenciasFechadasDaTurma", "CelulasAbertas", "AjustesDaTurma",
		"ModalidadesDaTurma", "InstrumentosDaTurma", "NotasDaTurma"} {
		t.Run(nome, func(t *testing.T) {
			if _, err := apuracao.Carregar(context.Background(), falso{falha: nome}, uuid.New()); !errors.Is(err, errFalso) {
				t.Errorf("esperava o erro da leitura %s, veio %v", nome, err)
			}
		})
	}
	if _, err := apuracao.Carregar(context.Background(), falso{}, uuid.New()); err != nil {
		t.Errorf("turma sem nada: %v", err)
	}
}

// TestCarregarRecusaFechamentoSemInstantaneo: depois da 000017 a coluna é NOT NULL; o código ainda
// recusa o nulo, em vez de calcular com um perfil de reserva (RN-05: o fechado não muda).
func TestCarregarRecusaFechamentoSemInstantaneo(t *testing.T) {
	d := falso{fechamentos: []repositorio.FechamentoInfo2{{TurmaDisciplinaID: uuid.New(), PeriodoID: uuid.New()}}}
	if _, err := apuracao.Carregar(context.Background(), d, uuid.New()); err == nil {
		t.Error("fechamento sem instantâneo deveria ser erro")
	}
}

func (d falso) ModalidadesDaTurma(context.Context, uuid.UUID) ([]dominio.ModalidadePeriodo, error) {
	return nil, d.quebra("ModalidadesDaTurma")
}

func (d falso) InstrumentosDaTurma(context.Context, uuid.UUID) ([]dominio.Instrumento, error) {
	return nil, d.quebra("InstrumentosDaTurma")
}

func (d falso) NotasDaTurma(context.Context, uuid.UUID) ([]dominio.NotaLancada, error) {
	return nil, d.quebra("NotasDaTurma")
}
