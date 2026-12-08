// Package exame implementa o exame final do marco M9b (contrato docs/arquitetura/marcos/m9-avaliacao-por-prova.md,
// seções 3.10, 5.4 e 9.7): a consulta dos alunos que o fazem e o lançamento das notas, por oportunidade.
//
// Fica num pacote irmão de servico/notas porque precisa da apuração (a linha anual de cada aluno), que importa
// servico/notas. Nenhuma fórmula fica aqui: quem faz o exame, as oportunidades e a nota final depois dele vêm de
// calculo.AplicarExame e calculo.OportunidadesElegiveis, pela linha anual da apuração (regra 2). A autorização é a
// do lançamento de notas (servico/notas.ResolverVinculo): 404 sem vínculo, 403 sem permissão de lançar.
package exame

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/notas"
)

// Dados são as operações de banco de que o serviço precisa: as do lançamento de notas e as da apuração.
type Dados interface {
	notas.Dados
	apuracao.Dados
}

// Armazem dá acesso aos dados, fora ou dentro de uma transação.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço do exame final.
type Servico struct {
	armazem Armazem
	relogio func() time.Time
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico { return &Servico{armazem: a, relogio: time.Now} }

// ComRelogio troca o relógio (carimbo da trava do perfil); só os testes usam.
func (s *Servico) ComRelogio(r func() time.Time) *Servico {
	s.relogio = r
	return s
}

// --- Respostas (contrato do M9, 9.7). Notas em texto decimal. ---

// RegraDoExame é a regra do exame que decide a linha da disciplina (o perfil do último fechamento, com o ano todo
// fechado; contrato do M9, 3.10).
type RegraDoExame struct {
	NotaFinal        string       `json:"notaFinal"`
	NotaAprovacao    string       `json:"notaAprovacao"`
	AprovacaoDoAno   string       `json:"aprovacaoDoAno"`
	Pesos            PesosDoExame `json:"pesos"`
	CriterioMediaAno string       `json:"criterioMediaAnual"`
}

// PesosDoExame são os pesos da média com o exame (D-98 b).
type PesosDoExame struct {
	Media int `json:"media"`
	Exame int `json:"exame"`
}

// InstrumentoExame é um exame (uma oportunidade) da disciplina.
type InstrumentoExame struct {
	ID           uuid.UUID    `json:"id"`
	Oportunidade int          `json:"oportunidade"`
	Descricao    string       `json:"descricao"`
	Data         dominio.Data `json:"data"`
	ValorMaximo  string       `json:"valorMaximo"`
}

// OportunidadeAluno é o resultado de um aluno numa oportunidade.
type OportunidadeAluno struct {
	Oportunidade int     `json:"oportunidade"`
	Nota         *string `json:"nota"`
	ComExame     *string `json:"comExame"`
	Aprova       bool    `json:"aprova"`
	Ignorada     bool    `json:"ignorada"`
}

// AlunoDoExame é um aluno que faz o exame (ou que tem nota de exame lançada), com o que o calculo decidiu.
type AlunoDoExame struct {
	ID                    uuid.UUID           `json:"id"`
	Numero                int                 `json:"numero"`
	Nome                  string              `json:"nome"`
	MediaFinal            *string             `json:"mediaFinal"`
	MediaCalculada        *string             `json:"mediaCalculada"`
	ElegivelEm            []int               `json:"elegivelEm"`
	Aplicavel             bool                `json:"aplicavel"`
	Motivo                *string             `json:"motivo"`
	ReprovadoPorFrequenca bool                `json:"reprovadoPorFrequencia"`
	Oportunidades         []OportunidadeAluno `json:"oportunidades"`
	AprovadoEm            int                 `json:"aprovadoEm"`
	NotaFinal             *string             `json:"notaFinal"`
}

// LancamentoExame é a situação gravada de um aluno num exame.
type LancamentoExame struct {
	InstrumentoID uuid.UUID `json:"instrumentoId"`
	AlunoID       uuid.UUID `json:"alunoId"`
	Valor         *string   `json:"valor"`
	Ausente       bool      `json:"ausente"`
}

// Exames é a resposta de GET /turmas/{id}/exames.
type Exames struct {
	Oportunidades   int                `json:"oportunidades"`
	PeriodosAbertos int                `json:"periodosAbertos"`
	Regra           RegraDoExame       `json:"regra"`
	Instrumentos    []InstrumentoExame `json:"instrumentos"`
	Alunos          []AlunoDoExame     `json:"alunos"`
	Lancamentos     []LancamentoExame  `json:"lancamentos"`
}

// LancarExamesReq é o corpo de PUT /exames: as regras do PUT /notas, sem periodoId.
type LancarExamesReq struct {
	TurmaID      uuid.UUID             `json:"turmaId"`
	DisciplinaID uuid.UUID             `json:"disciplinaId"`
	Alteracoes   []notas.AlteracaoNota `json:"alteracoes"`
}

// ResultadoLancamento é a resposta de PUT /exames: os alunos afetados, no formato do GET.
type ResultadoLancamento struct {
	Alunos      []AlunoDoExame    `json:"alunos"`
	Lancamentos []LancamentoExame `json:"lancamentos"`
}

func texto(d *decimal.Decimal) *string {
	if d == nil {
		return nil
	}
	s := d.String()
	return &s
}

func textoNota(n *calculo.Nota) *string {
	if n == nil {
		return nil
	}
	return texto(&n.Exibida)
}

// alunoDoExame monta a linha do aluno a partir da linha anual calculada. ok é falso quando o aluno não aparece: o
// exame não se aplica a ele e ele não tem lançamento (contrato do M9, 9.7).
func alunoDoExame(al dominio.Aluno, c apuracao.Celula, lancado bool) (AlunoDoExame, bool) {
	nf := c.Linha.NotaFinal
	r := nf.Exame
	if r == nil || (!r.Aplicavel && !lancado) {
		return AlunoDoExame{}, false
	}
	out := AlunoDoExame{ID: al.ID, Numero: al.Numero, Nome: al.Nome, Aplicavel: r.Aplicavel,
		ReprovadoPorFrequenca: c.Linha.Resultado.AbaixoFrequencia, ElegivelEm: calculo.OportunidadesElegiveis(*r, c.Linha.Perfil),
		AprovadoEm: r.AprovadoEm, NotaFinal: texto(nf.Final), Oportunidades: make([]OportunidadeAluno, 0, len(r.Oportunidades))}
	if out.ElegivelEm == nil {
		out.ElegivelEm = []int{}
	}
	if nf.Calculada != nil {
		out.MediaCalculada = texto(&nf.Calculada.Exibida)
		out.MediaFinal = out.MediaCalculada
	}
	if nf.Ajuste != nil { // a média de antes do exame é o ajuste, se ele vale (D-43)
		out.MediaFinal = texto(nf.Ajuste)
	}
	if r.Motivo != "" {
		m := string(r.Motivo)
		out.Motivo = &m
	}
	for _, o := range r.Oportunidades {
		out.Oportunidades = append(out.Oportunidades, OportunidadeAluno{Oportunidade: o.Oportunidade, Nota: textoNota(o.Nota),
			ComExame: textoNota(o.ComExame), Aprova: o.Aprova, Ignorada: o.Ignorada})
	}
	return out, true
}

// montar lê a turma e monta a resposta; filtro, se não nulo, limita os alunos aos informados.
func montar(ctx context.Context, d Dados, v notas.Vinculo, turmaID uuid.UUID, filtro map[uuid.UUID]bool) (*Exames, error) {
	ef, abertos, err := notas.PerfilDaLinha(ctx, d, turmaID, v.TD)
	if err != nil {
		return nil, err
	}
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return nil, err
	}
	alunos, err := d.Alunos(ctx, turmaID, false)
	if err != nil {
		return nil, err
	}
	out := &Exames{Oportunidades: ef.ExameOportunidades, PeriodosAbertos: abertos,
		Regra: regraDe(ef), Instrumentos: []InstrumentoExame{}, Alunos: []AlunoDoExame{}, Lancamentos: []LancamentoExame{}}
	m := t.ExamesDaDisciplina(v.TD)
	if m != nil {
		for _, i := range m.Ativos() {
			out.Instrumentos = append(out.Instrumentos, InstrumentoExame{ID: i.ID, Oportunidade: i.Oportunidade,
				Descricao: i.Descricao, Data: i.Data, ValorMaximo: i.ValorMaximo.String()})
		}
		slices.SortStableFunc(out.Instrumentos, func(a, b InstrumentoExame) int { return a.Oportunidade - b.Oportunidade })
	}
	for _, al := range alunos {
		if filtro != nil && !filtro[al.ID] {
			continue
		}
		c := t.Celula(al.ID, v.TD, apuracao.OpcoesCelula{TotalNoResultado: true})
		linha, ok := alunoDoExame(al, c, t.ExameLancado(al.ID, v.TD))
		if !ok {
			continue
		}
		out.Alunos = append(out.Alunos, linha)
		if m == nil {
			continue
		}
		for _, i := range m.Ativos() {
			if n := m.Nota(i.ID, al.ID); n != nil {
				out.Lancamentos = append(out.Lancamentos, LancamentoExame{InstrumentoID: i.ID, AlunoID: al.ID, Valor: texto(n.Valor), Ausente: n.Ausente})
			}
		}
	}
	return out, nil
}

// regraDe é a regra do exame do perfil da linha: a nota de aprovação própria, se há (D-98 c), senão a do ano.
func regraDe(p calculo.PerfilEfetivo) RegraDoExame {
	forma := string(p.ExameNotaFinal)
	if forma == "" {
		forma = string(calculo.ExameNotaDoExame)
	}
	limiar := p.NotaAprovacao
	if p.ExameNotaAprovacao != nil && p.ExameNotaFinal != calculo.ExameLimitadaAAprovacao {
		limiar = *p.ExameNotaAprovacao
	}
	return RegraDoExame{NotaFinal: forma, NotaAprovacao: limiar.String(), AprovacaoDoAno: p.NotaAprovacao.String(),
		Pesos:            PesosDoExame{Media: calculo.PesoEfetivo(p.ExamePesoMedia), Exame: calculo.PesoEfetivo(p.ExamePesoExame)},
		CriterioMediaAno: string(p.MediaAnual)}
}

// Consultar devolve os exames da disciplina da turma e os alunos que os fazem (GET /turmas/{id}/exames). Qualquer ator
// com vínculo com a turma lê (as mesmas regras de vínculo dos objetivos).
func (s *Servico) Consultar(ctx context.Context, ator dominio.Ator, turmaID, disciplinaID uuid.UUID) (*Exames, error) {
	var out *Exames
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		v, err := notas.ResolverVinculo(ctx, d, ator, turmaID, disciplinaID)
		if err != nil {
			return err
		}
		out, err = montar(ctx, d, v, turmaID, nil)
		return err
	})
	return out, err
}

// Lancar grava as notas e ausências de um lote de exame (PUT /exames), numa transação: um item inválido desfaz tudo
// (regra 9), a célula que já está como pedido não grava nem audita (idempotente) e cada mudança é auditada, também
// depois do ano encerrado, porque o exame não tem fechamento (contrato do M9, 3.10 e 8.1).
//
// Ordem das travas, a mesma do lançamento de notas: vínculo (FOR SHARE), instrumentos (FOR NO KEY UPDATE, em ordem
// de id), linhas de nota, perfil por último. Limpar uma nota é sempre aceito, para a correção nunca ficar presa.
func (s *Servico) Lancar(ctx context.Context, ator dominio.Ator, req LancarExamesReq) (*ResultadoLancamento, error) {
	var out *ResultadoLancamento
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		v, err := notas.ResolverVinculo(ctx, d, ator, req.TurmaID, req.DisciplinaID)
		if err != nil {
			return err
		}
		if err := v.ExigirLancar(); err != nil {
			return err
		}
		if err := d.TravarVinculoParaLancar(ctx, v.TD); err != nil {
			return err
		}
		lote, err := notas.PrepararLoteDeExame(ctx, d, v, req.TurmaID, req.Alteracoes)
		if err != nil {
			return err
		}
		celulas := lote.Celulas()
		if err := conferirRegras(ctx, d, v, req.TurmaID, celulas); err != nil {
			return err
		}
		gravou, err := lote.Gravar(ctx, d, ator)
		if err != nil {
			return err
		}
		if err := conferirElegibilidade(ctx, d, v, req.TurmaID, celulas); err != nil {
			return err
		}
		if gravou {
			if err := notas.TravarPerfilNoLancamento(ctx, d, ator, req.TurmaID, s.relogio()); err != nil {
				return err
			}
		}
		afetados := map[uuid.UUID]bool{}
		for _, c := range celulas {
			afetados[c.AlunoID] = true
		}
		r, err := montar(ctx, d, v, req.TurmaID, afetados)
		if err != nil {
			return err
		}
		out = &ResultadoLancamento{Alunos: r.Alunos, Lancamentos: r.Lancamentos}
		return nil
	})
	return out, err
}

// conferirRegras aplica as regras do exame que dependem só do perfil que decide a linha (PerfilDaLinha, o mesmo de
// AplicarExame): exame ligado, todos os períodos da disciplina fechados e oportunidade dentro do máximo. Só vale para
// o que grava: limpar é sempre aceito.
func conferirRegras(ctx context.Context, d Dados, v notas.Vinculo, turmaID uuid.UUID, celulas []notas.CelulaDoLote) error {
	grava := false
	for _, c := range celulas {
		grava = grava || !c.Limpa
	}
	if !grava {
		return nil
	}
	ef, abertos, err := notas.PerfilDaLinha(ctx, d, turmaID, v.TD)
	if err != nil {
		return err
	}
	if ef.ExameOportunidades == 0 {
		return notas.ErroDeRegra("EXAME_DESLIGADO")
	}
	if abertos > 0 {
		return notas.ErroDeRegra("PERIODOS_ABERTOS")
	}
	for _, c := range celulas {
		if !c.Limpa && c.Instrumento.Oportunidade > ef.ExameOportunidades {
			return notas.ErroDeRegra("OPORTUNIDADE_INVALIDA").ComCampo("alteracoes."+itoa(c.Indice)+".instrumentoId", notas.Mensagem("OPORTUNIDADE_INVALIDA"))
		}
	}
	return nil
}

// conferirElegibilidade confere, com as notas do lote já gravadas na transação, se cada aluno que recebe nota ou
// ausência pode fazer a oportunidade: calculo.OportunidadesElegiveis sobre a linha anual dele, com o mesmo perfil de
// AplicarExame. Fora dela, 422 EXAME_NAO_APLICAVEL (aprovado na média, sem média, reprovado só por frequência,
// promovido sem reprovação ou já aprovado numa oportunidade anterior), e a transação desfaz o lote inteiro.
func conferirElegibilidade(ctx context.Context, d Dados, v notas.Vinculo, turmaID uuid.UUID, celulas []notas.CelulaDoLote) error {
	var t *apuracao.Turma
	for _, c := range celulas {
		if c.Limpa {
			continue
		}
		if t == nil {
			var err error
			if t, err = apuracao.Carregar(ctx, d, turmaID); err != nil {
				return err
			}
		}
		linha := t.Celula(c.AlunoID, v.TD, apuracao.OpcoesCelula{TotalNoResultado: true}).Linha
		ok := false
		if r := linha.NotaFinal.Exame; r != nil {
			ok = slices.Contains(calculo.OportunidadesElegiveis(*r, linha.Perfil), c.Instrumento.Oportunidade)
		}
		if !ok {
			return notas.ErroDeRegra("EXAME_NAO_APLICAVEL").ComCampo("alteracoes."+itoa(c.Indice)+".alunoId", notas.Mensagem("EXAME_NAO_APLICAVEL"))
		}
	}
	return nil
}

func itoa(n int) string { return strconv.Itoa(n) }
