package perfilavaliacao

import (
	"context"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
)

// Motivos da trava do perfil, gravados na auditoria (contrato do M8, 9.1).
const (
	MotivoPrimeiraAvaliacao  = "primeira_avaliacao"
	MotivoPrimeiroFechamento = "primeiro_fechamento"
)

// DadosTrava é o que a trava do perfil exige do banco. O serviço de avaliação a satisfaz.
type DadosTrava interface {
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	PerfilTravadoDaTurma(ctx context.Context, turmaID uuid.UUID) (bool, error)
	TravarPerfilDaTurma(ctx context.Context, turmaID uuid.UUID, quando time.Time) (uuid.UUID, bool, error)
}

// TravarPerfil trava o perfil do ano da turma na transação do chamador (contrato do M8, 6.1): lê
// sem bloqueio e só tenta o UPDATE ... WHERE travado_em IS NULL quando a trava está ausente (uma vez
// por ano). Audita o fato com o motivo. Voltar a avaliação para NAV não destrava: não há destravar.
func TravarPerfil(ctx context.Context, d DadosTrava, ator dominio.Ator, turmaID uuid.UUID, motivo string, quando time.Time) error {
	travado, err := d.PerfilTravadoDaTurma(ctx, turmaID)
	if err != nil || travado {
		return err
	}
	id, travou, err := d.TravarPerfilDaTurma(ctx, turmaID, quando)
	if err != nil || !travou {
		return err
	}
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao", id, dominio.AcaoAlteracao,
		map[string]any{"travadoEm": nil},
		map[string]any{"travadoEm": quando, "motivo": motivo}))
}

// CamposParaAuditoria é o perfil do ano como mapa plano, com os nomes de campo da API (10.2), para
// registrar o valor anterior e o novo. Os decimais vão como texto canônico (sem zeros à direita).
// Os pesos dos períodos vão em "periodos.pesos".
func CamposParaAuditoria(p dominio.PerfilAvaliacao, periodos []dominio.Periodo) map[string]any {
	faixas := make([]map[string]any, len(p.Faixas))
	for i, f := range p.Faixas {
		faixas[i] = map[string]any{"percentualDe": f.PercentualDe.String(), "nota": f.Nota.String()}
	}
	pesos := make([]map[string]any, len(periodos))
	for i, per := range periodos {
		pesos[i] = map[string]any{"numero": per.Numero, "peso": pesoDoPeriodo(per).String()}
	}
	return map[string]any{
		"escala.minima":                    p.EscalaMinima.String(),
		"escala.maxima":                    p.EscalaMaxima.String(),
		"escala.casasDecimais":             int(p.Casas),
		"conversao.forma":                  string(p.Conversao),
		"conversao.faixas":                 faixas,
		"criterioDenominador":              string(p.Denominador),
		"criterioMediaAnual":               string(p.MediaAnual),
		"mediaFinal":                       string(p.MediaFinal),
		"aprovacao.nota":                   p.NotaAprovacao.String(),
		"aprovacao.base":                   string(p.BaseAprovacao),
		"aprovacao.permiteReprovacao":      p.PermiteReprovacao,
		"frequencia.minima":                p.FrequenciaMinima.String(),
		"frequencia.faltaJustificadaConta": p.FaltaJustificadaConta,
		"expressao.forma":                  string(p.Expressao),
		"expressao.conceitos":              conceitosAuditoria(p.Conceitos),
		"ajusteNotaFinal.modo":             string(p.Ajuste),
		"ajusteNotaFinal.limite":           limiteAuditoria(p.LimiteAjuste),
		"periodos.pesos":                   pesos,
		"modalidades.permitidas":           modalidadesAuditoria(p.Modalidades),
		"modalidades.padrao":               string(p.ModalidadePadrao),
		"modalidades.pesosMista": map[string]any{"objetivos": p.MistaPesoObjetivos.String(),
			"notas": p.MistaPesoNotas.String()},
		// M9b: os dois blocos, item a item (contrato do M9, 8.1).
		"recuperacao.periodo":           recuperacaoForma(p.Recuperacao),
		"recuperacao.teto":              limiteAuditoria(p.Recuperacao.Teto),
		"recuperacao.pesos.periodo":     calculo.PesoEfetivo(p.Recuperacao.PesoPeriodo),
		"recuperacao.pesos.recuperacao": calculo.PesoEfetivo(p.Recuperacao.PesoRecuperacao),
		"recuperacao.elegibilidade":     recuperacaoElegibilidade(p.Recuperacao),
		"exame.oportunidades":           p.Exame.Oportunidades,
		"exame.notaFinal":               exameForma(p.Exame),
		"exame.notaAprovacao":           limiteAuditoria(p.Exame.NotaAprovacao),
		"exame.pesos.media":             calculo.PesoEfetivo(p.Exame.PesoMedia),
		"exame.pesos.exame":             calculo.PesoEfetivo(p.Exame.PesoExame),
	}
}

// recuperacaoForma, recuperacaoElegibilidade e exameForma dão o padrão ao valor vazio (perfil montado à mão), para
// a auditoria não registrar uma mudança que não houve.
func recuperacaoForma(r dominio.RecuperacaoPeriodo) string {
	if r.Forma == "" {
		return string(dominio.RecuperacaoNenhuma)
	}
	return string(r.Forma)
}

func recuperacaoElegibilidade(r dominio.RecuperacaoPeriodo) string {
	if r.Elegibilidade == "" {
		return string(dominio.RecuperacaoTodos)
	}
	return string(r.Elegibilidade)
}

func exameForma(x dominio.ExameFinal) string {
	if x.NotaFinal == "" {
		return string(dominio.ExameNotaDoExame)
	}
	return string(x.NotaFinal)
}

// pesoDoPeriodo devolve o peso, tratando o zero (não informado) como 1.
func pesoDoPeriodo(p dominio.Periodo) decimal.Decimal {
	if p.Peso.IsZero() {
		return decimal.NewFromInt(1)
	}
	return p.Peso
}

func modalidadesAuditoria(ms []dominio.ModalidadeAvaliacao) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = string(m)
	}
	return out
}

func conceitosAuditoria(cs []dominio.ConceitoNota) []map[string]any {
	out := make([]map[string]any, len(cs))
	for i, c := range cs {
		out[i] = map[string]any{"notaDe": c.NotaDe.String(), "rotulo": c.Rotulo}
	}
	return out
}

func limiteAuditoria(l *decimal.Decimal) any {
	if l == nil {
		return nil
	}
	return l.String()
}

func textoPtr[T ~string](v *T) any {
	if v == nil {
		return nil
	}
	return string(*v)
}

// ajusteParaAuditoria é o ajuste por série inteiro, como mapa (9.1: "o ajuste inteiro").
func ajusteParaAuditoria(a dominio.AjusteSerie) map[string]any {
	var conceitos any // nulo = herda do ano
	if a.Conceitos != nil {
		conceitos = conceitosAuditoria(a.Conceitos)
	}
	var nota any
	if a.NotaAprovacao != nil {
		nota = a.NotaAprovacao.String()
	}
	var reprova any
	if a.PermiteReprovacao != nil {
		reprova = *a.PermiteReprovacao
	}
	campos := map[string]any{
		"id": a.ID.String(), "nome": a.Nome, "nivel": string(a.Nivel), "anoDe": a.AnoDe, "anoAte": a.AnoAte,
		"aprovacao.nota": nota, "aprovacao.base": textoPtr(a.BaseAprovacao), "aprovacao.permiteReprovacao": reprova,
		"expressao.forma": textoPtr(a.Expressao), "expressao.conceitos": conceitos,
		"ajusteNotaFinal.modo": textoPtr(a.Ajuste), "ajusteNotaFinal.limite": limiteAuditoria(a.LimiteAjuste),
	}
	// M9b: o bloco ausente herda o do ano (campos nulos); o presente vai inteiro.
	if r := a.Recuperacao; r != nil {
		campos["recuperacao.periodo"], campos["recuperacao.teto"] = recuperacaoForma(*r), limiteAuditoria(r.Teto)
		campos["recuperacao.pesos.periodo"], campos["recuperacao.pesos.recuperacao"] =
			calculo.PesoEfetivo(r.PesoPeriodo), calculo.PesoEfetivo(r.PesoRecuperacao)
		campos["recuperacao.elegibilidade"] = recuperacaoElegibilidade(*r)
	} else {
		campos["recuperacao.periodo"] = nil
	}
	if x := a.Exame; x != nil {
		campos["exame.oportunidades"], campos["exame.notaFinal"], campos["exame.notaAprovacao"] =
			x.Oportunidades, exameForma(*x), limiteAuditoria(x.NotaAprovacao)
		campos["exame.pesos.media"], campos["exame.pesos.exame"] = calculo.PesoEfetivo(x.PesoMedia), calculo.PesoEfetivo(x.PesoExame)
	} else {
		campos["exame.oportunidades"] = nil
	}
	return campos
}

// diferenca devolve, de cada mapa, só as chaves cujo valor mudou (ou existe só de um lado).
func diferenca(antes, depois map[string]any) (a, d map[string]any) {
	a, d = map[string]any{}, map[string]any{}
	for k, v := range antes {
		if !reflect.DeepEqual(v, depois[k]) {
			a[k], d[k] = v, depois[k]
		}
	}
	for k, v := range depois {
		if _, ok := antes[k]; !ok {
			d[k] = v
		}
	}
	return a, d
}
