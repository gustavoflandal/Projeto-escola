// Package boletim implementa a montagem do boletim individual (RF-BOL-04 a 06).
// A nota é derivada, nunca persistida. O PDF é um HTML com CSS de impressão. A linha de cada
// disciplina é montada pelo pacote apuracao, e a conta é do pacote calculo.
package boletim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

// Dados são as operações de banco que o serviço precisa.
type Dados interface {
	autorizacao.Dados
	apuracao.Dados
	// Escola: só os dados institucionais (nome e endereço); os critérios de cálculo vêm do perfil.
	Escola(ctx context.Context) (dominio.Escola, error)
	TurmaNome(ctx context.Context, turmaID uuid.UUID) (string, error)
	TurmaAnoLetivo(ctx context.Context, turmaID uuid.UUID) (int, error)
	BuscarAlunoBoletim(ctx context.Context, alunoID uuid.UUID) (repositorio.AlunoBoletim, error)
	ResponsavelPrincipal(ctx context.Context, alunoID uuid.UUID) (string, error)
	RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error
	DisciplinasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]repositorio.DisciplinaInfo, error)
}

// Armazem dá acesso aos dados.
type Armazem interface {
	Dados() Dados
	EmTransacao(ctx context.Context, fn func(Dados) error) error
}

// Servico é o serviço de boletim.
type Servico struct {
	armazem Armazem
}

// Novo cria o serviço.
func Novo(a Armazem) *Servico {
	return &Servico{armazem: a}
}

// DadosEscola reúne dados institucionais para o boletim.
type DadosEscola struct {
	Nome     string
	Endereco string
}

// DadosAluno reúne os dados do aluno para o boletim.
type DadosAluno struct {
	ID             uuid.UUID
	Nome           string
	Numero         int
	DataNascimento string
}

// FaltasPorPeriodo reúne as faltas de um período para o boletim.
type FaltasPorPeriodo = calculo.ResultadoFaltas

// DisciplinaBoletim é uma linha da tabela de disciplinas no boletim.
type DisciplinaBoletim struct {
	ID         uuid.UUID
	Nome       string
	Area       string
	Ordem      int
	Notas      []*decimal.Decimal // uma posição por período; nil = "—"
	MediaAnual *decimal.Decimal   // a nota final; nil = "—"
	Faltas     []FaltasPorPeriodo // faltas da DISCIPLINA por período (D-72 B): as aulas dela mais as da turma
	Resultado  calculo.ResultadoFinal

	// FrequenciaAnual, FaltasAnuais e FaltasJustificadasAnuais são os da disciplina (D-72 B, informativos): quem
	// decide a reprovação por frequência é a total do aluno (D-75 A). FrequenciaAnual é nil sem aula dada na
	// disciplina ("—", nunca 0%). A soma é do servidor, e a tela só exibe (regra 2).
	FrequenciaAnual          *decimal.Decimal
	FaltasAnuais             int
	FaltasJustificadasAnuais int

	// Campos aditivos do M8 (contrato 10.7): conceitos por período (só com expressão que não é só número),
	// a média calculada antes do ajuste, o conceito da nota final e o ajuste do professor, se houver.
	Conceitos      []string
	MediaCalculada *decimal.Decimal
	ConceitoFinal  string
	Ajuste         *apuracao.AjusteExibido
	// VeJustificativa diz se o ator da consulta recebe o texto da justificativa do ajuste na tela (D-68 B, a regra
	// do quadro: autorizacao.Acesso.VeJustificativaDoAjuste). O boletim impresso não usa: sai sempre com o texto.
	VeJustificativa bool
	// FaixasUsadas tem uma posição por período: o índice, em Memoria.Conversao.Faixas (a do boletim ou a da
	// disciplina), da faixa que converteu o percentual do período em nota; nulo na conversão proporcional ou sem
	// nota no período.
	FaixasUsadas []*int
	// Modalidades tem uma posição por período: a modalidade com que o período foi avaliado (a congelada, se
	// fechado). MemoriaNotas, também por período, é a memória por instrumento dos períodos por notas ou mista
	// (nulo nos por objetivos); nil quando nenhum período da disciplina é por notas ou mista (M9a, RF-NOT-08).
	Modalidades  []calculo.Modalidade
	MemoriaNotas []*MemoriaNotasPeriodo
	// Recuperacoes e TetosRecuperacao têm uma posição por período (M9b): a etapa da recuperação (nil com a forma
	// nenhuma ou paralela) e o teto do perfil do período. Exame é o resultado do exame, só com nota ou ausência de
	// exame lançada; MediaAntesDoExame é a média (ou o ajuste) de antes dele.
	Recuperacoes      []*calculo.ResultadoRecuperacao
	TetosRecuperacao  []*decimal.Decimal
	Exame             *calculo.ResultadoExame
	MediaAntesDoExame *decimal.Decimal
	// Memoria só vem quando o perfil que decidiu a linha desta disciplina difere do da memória do boletim.
	Memoria *MemoriaCalculo
	// Perfil e PerfilVersao são o perfil que decidiu a linha (não saem no JSON).
	Perfil       calculo.PerfilEfetivo
	PerfilVersao int
}

// FaixaMemoria é uma faixa da tabela de conversão na memória de cálculo, em pontos percentuais. Os números
// saem como texto decimal, como as notas do boletim.
type FaixaMemoria struct {
	PercentualDe dominio.NotaTexto `json:"percentualDe"`
	Nota         dominio.NotaTexto `json:"nota"`
}

// ConversaoMemoria é a conversão do percentual de êxito em nota.
type ConversaoMemoria struct {
	Forma  string         `json:"forma"`
	Faixas []FaixaMemoria `json:"faixas"`
}

// EscalaMemoria é a escala da memória de cálculo.
type EscalaMemoria struct {
	Minima        dominio.NotaTexto `json:"minima"`
	Maxima        dominio.NotaTexto `json:"maxima"`
	CasasDecimais int32             `json:"casasDecimais"`
}

// MemoriaCalculo é a memória de cálculo do boletim (RF-BOL-08; contrato do M8, 10.7): com que perfil as notas de
// uma disciplina foram decididas. É o perfil da linha anual (calculo.LinhaAnual.Perfil): o instantâneo do
// fechamento mais recente com todos os períodos fechados, o perfil atual enquanto algum está aberto. Assim a
// mudança de um item de política depois do ano encerrado não reescreve o que o boletim diz ter sido usado.
type MemoriaCalculo struct {
	PerfilVersao        int               `json:"perfilVersao"`
	Escala              EscalaMemoria     `json:"escala"`
	Conversao           ConversaoMemoria  `json:"conversao"`
	CriterioDenominador string            `json:"criterioDenominador"`
	CriterioMediaAnual  string            `json:"criterioMediaAnual"`
	MediaFinal          string            `json:"mediaFinal"`
	BaseAprovacao       string            `json:"baseAprovacao"`
	NotaAprovacao       dominio.NotaTexto `json:"notaAprovacao"`
}

// DadosBoletim é o DTO completo para a tela e para o HTML de impressão.
type DadosBoletim struct {
	Escola      DadosEscola
	AnoLetivo   int
	Turma       string
	Aluno       DadosAluno
	Responsavel string
	Disciplinas []DisciplinaBoletim
	// FaltasAnuais, FaltasJustificadasAnuais e FrequenciaAnual são os TOTAIS do aluno, em todas as aulas da turma
	// (D-75 A), congelados onde houver fechamento (D-73 B).
	FaltasAnuais             int
	FaltasJustificadasAnuais int
	FrequenciaAnual          *decimal.Decimal
	// FrequenciaPorDisciplina diz que a turma é por disciplina: o boletim mostra a coluna "Frequência" de cada
	// disciplina e a frase do rodapé (D-78 A, decisão do responsável de 2026-11-15). Na turma com regente a coluna repetiria a da
	// turma em todas as linhas, e o boletim fica como era.
	FrequenciaPorDisciplina bool
	Resultado               calculo.ResultadoFinal
	CriterioUsado           string
	// NumerosPeriodos são os números dos períodos do ano (uma coluna para cada) e Casas, as casas
	// da nota na escala do perfil: o HTML formata com elas (contrato do M8, 15.2).
	NumerosPeriodos []int
	Casas           int32
	GeradoEm        time.Time

	// Perfil é o bloco "perfil" da resposta (10.7) e Memoria, a memória de cálculo (RF-BOL-08).
	Perfil  dominio.PerfilResumo
	Memoria MemoriaCalculo
	// TextoMemoria são as linhas da memória de cálculo no boletim impresso, do dicionário do servidor.
	// Só há linhas quando algum ajuste do professor entrou na turma do aluno: sem ajuste, o boletim
	// impresso fica igual ao de antes do M8 (a equivalência compara o HTML linha a linha).
	TextoMemoria []string
	// LinhasMemoriaNotas são as linhas da memória por instrumento dos períodos por notas ou mista (RF-NOT-08); vazio
	// quando nenhum período do aluno é por notas ou mista, e então o boletim impresso fica igual ao de antes.
	LinhasMemoriaNotas []string
}

var errAlunoNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "BOLETIM_ALUNO_NAO_ENCONTRADO", "Aluno não encontrado.")

// MontarBoletim monta DadosBoletim para o aluno indicado.
// Verifica que o aluno pertence a uma turma acessível ao ator (ADR-0004).
func (s *Servico) MontarBoletim(ctx context.Context, turmaID, alunoID uuid.UUID, ator dominio.Ator) (DadosBoletim, error) {
	d := s.armazem.Dados()

	// 1. Verificar autorização.
	acesso, err := autorizacao.Turma(ctx, d, ator, turmaID)
	if err != nil {
		return DadosBoletim{}, err
	}

	// 2. Buscar dados do aluno.
	alunoRaw, err := d.BuscarAlunoBoletim(ctx, alunoID)
	if err != nil {
		return DadosBoletim{}, err
	}
	if alunoRaw.TurmaID != turmaID {
		return DadosBoletim{}, errAlunoNaoEncontrado
	}

	// 3. Ler dados complementares.
	escola, err := d.Escola(ctx)
	if err != nil {
		return DadosBoletim{}, fmt.Errorf("ler escola: %w", err)
	}
	responsavel, err := d.ResponsavelPrincipal(ctx, alunoID)
	if err != nil {
		return DadosBoletim{}, fmt.Errorf("ler responsável: %w", err)
	}
	turmaNome, err := d.TurmaNome(ctx, turmaID)
	if err != nil {
		return DadosBoletim{}, fmt.Errorf("ler nome da turma: %w", err)
	}
	anoLetivo, err := d.TurmaAnoLetivo(ctx, turmaID)
	if err != nil {
		return DadosBoletim{}, fmt.Errorf("ler ano letivo: %w", err)
	}
	discInfos, err := d.DisciplinasDaTurma(ctx, turmaID)
	if err != nil {
		return DadosBoletim{}, fmt.Errorf("listar disciplinas: %w", err)
	}
	discMap := make(map[uuid.UUID]repositorio.DisciplinaInfo)
	for _, di := range discInfos {
		discMap[di.ID] = di
	}

	// 4. A turma carregada: perfil efetivo, períodos, disciplinas, fechamentos, notas e faltas.
	t, err := apuracao.Carregar(ctx, d, turmaID)
	if err != nil {
		return DadosBoletim{}, err
	}

	// 5. Montar disciplinas do boletim. O resultado de cada disciplina ignora a frequência, como o
	// boletim do M7 sempre fez (Celula sem frequência); a frequência anual entra no resultado geral.
	numeros := make([]int, len(t.Periodos))
	for i, p := range t.Periodos {
		numeros[i] = p.Numero
	}
	disciplinas := make([]DisciplinaBoletim, 0, len(t.Disciplinas))
	linhas := make([]calculo.LinhaAnual, 0, len(t.Disciplinas))
	for _, td := range t.Disciplinas {
		di := discMap[td.DisciplinaID]
		c := t.Celula(alunoID, td.ID, apuracao.OpcoesCelula{})
		disc := DisciplinaBoletim{
			ID:         td.DisciplinaID,
			Nome:       td.DisciplinaNome,
			Area:       di.Area,
			Ordem:      di.Ordem,
			Notas:      c.Notas,
			MediaAnual: c.Linha.NotaFinal.Final,
			Faltas:     make([]FaltasPorPeriodo, len(t.Periodos)),
			Resultado:  c.Linha.Resultado,

			FrequenciaAnual: c.Linha.Frequencia,

			ConceitoFinal: c.Linha.Conceito,
			Ajuste:        c.AjusteExibido(),

			VeJustificativa: acesso.VeJustificativaDoAjuste(td.DisciplinaID),
			Perfil:          c.Linha.Perfil,
			PerfilVersao:    c.PerfilVersao,
			FaixasUsadas:    make([]*int, len(c.Linha.Periodos)),
		}
		// Cada período usa o perfil que o decidiu (o instantâneo, se fechado), o mesmo de calculo.CalcLinhaAnual.
		comConceito := false
		for i, rp := range c.Linha.Periodos {
			perfilDoPeriodo := t.PerfilDaDisciplinaNoPeriodo(td.ID, i)
			// A faixa vem do percentual composto do período (objetivos, notas ou mista), e não só dos objetivos.
			if idx, ok := calculo.FaixaDoPeriodo(rp.Composto, perfilDoPeriodo); ok {
				disc.FaixasUsadas[i] = &idx
			}
			comConceito = comConceito || perfilDoPeriodo.Expressao != calculo.ExpressaoNumero
			mod := rp.Composto.Composicao.Modalidade
			if mod == "" {
				mod = calculo.ModalidadeObjetivos
			}
			disc.Modalidades = append(disc.Modalidades, mod)
			disc.Recuperacoes = append(disc.Recuperacoes, rp.Composto.Recuperacao)
			disc.TetosRecuperacao = append(disc.TetosRecuperacao, c.Periodos[i].TetoRecuperacao)
			if m := memoriaNotasDoPeriodo(t, alunoID, td.ID, i, rp, perfilDoPeriodo); m != nil {
				if disc.MemoriaNotas == nil {
					disc.MemoriaNotas = make([]*MemoriaNotasPeriodo, len(c.Linha.Periodos))
				}
				disc.MemoriaNotas[i] = m
			}
		}
		if comConceito {
			disc.Conceitos = make([]string, len(c.Linha.Periodos))
			for i, rp := range c.Linha.Periodos {
				disc.Conceitos[i] = rp.Conceito
			}
		}
		if calc := c.Linha.NotaFinal.Calculada; calc != nil {
			m := calc.Exibida
			disc.MediaCalculada = &m
			disc.MediaAntesDoExame = &m
			if aj := c.Linha.NotaFinal.Ajuste; aj != nil {
				disc.MediaAntesDoExame = aj
			}
		}
		if c.ExameLancado {
			disc.Exame = c.Linha.NotaFinal.Exame
		}
		for i := range t.Periodos {
			disc.Faltas[i] = t.ChamadaDaLinha(alunoID, td.ID, i).Faltas
		}
		anualDaLinha := t.ChamadaDaLinhaAnual(alunoID, td.ID)
		disc.FaltasAnuais, disc.FaltasJustificadasAnuais = anualDaLinha.Faltas.Total, anualDaLinha.Faltas.Justificadas
		disciplinas = append(disciplinas, disc)
		linhas = append(linhas, c.Linha)
	}

	// A memória do boletim é a do perfil que decidiu a primeira disciplina; a disciplina que foi decidida por outro
	// perfil (um ano com fechamentos de versões diferentes) leva a sua própria memória.
	memoria := memoriaDe(t.Perfil, t.Versao, t.Faixas)
	if len(disciplinas) > 0 {
		memoria = memoriaDe(disciplinas[0].Perfil, disciplinas[0].PerfilVersao, t.Faixas)
	}
	for i := range disciplinas {
		if m := memoriaDe(disciplinas[i].Perfil, disciplinas[i].PerfilVersao, t.Faixas); !memoriaIgual(m, memoria) {
			disciplinas[i].Memoria = &m
		}
	}

	// 6. Frequência anual e resultado geral.
	total := t.ChamadaTotalAnual(alunoID)
	freqAnual := t.FrequenciaTotalAnual(alunoID)
	resultadoGeral := calculo.ResultadoGeralBoletim(linhas, freqAnual, t.PeriodosAbertos)

	return DadosBoletim{
		Escola: DadosEscola{
			Nome:     escola.Nome,
			Endereco: escola.Endereco,
		},
		AnoLetivo: anoLetivo,
		Turma:     turmaNome,
		Aluno: DadosAluno{
			ID:             alunoRaw.ID,
			Nome:           alunoRaw.Nome,
			Numero:         alunoRaw.Numero,
			DataNascimento: alunoRaw.DataNascimento.String(),
		},
		Responsavel:              responsavel,
		Disciplinas:              disciplinas,
		FaltasAnuais:             total.Faltas.Total,
		FaltasJustificadasAnuais: total.Faltas.Justificadas,
		FrequenciaAnual:          freqAnual,
		FrequenciaPorDisciplina:  mostraFrequenciaPorDisciplina(acesso.Vinculo.Organizacao),
		Resultado:                resultadoGeral,
		CriterioUsado:            string(t.Perfil.Denominador),
		NumerosPeriodos:          numeros,
		Casas:                    t.Perfil.Casas,
		GeradoEm:                 time.Now(),
		Perfil:                   perfil.Resumo(t.Perfil, t.Versao, len(t.Periodos)),
		Memoria:                  memoria,
		TextoMemoria:             textoDaMemoria(t, disciplinas),
		LinhasMemoriaNotas:       linhasMemoriaNotas(disciplinas),
	}, nil
}

// RegistrarExportacao grava, de forma síncrona, a auditoria de exportação do boletim (regra
// inegociável 12; caminho S do M7b). Falha fechada: o chamador só entrega o arquivo se este
// método devolver nil. O registro leva o aluno em alunos_ids, o que o torna obrigatório
// (ADR-0018, item 3): nenhuma configuração o desliga.
func (s *Servico) RegistrarExportacao(ctx context.Context, alunoID uuid.UUID, ator dominio.Ator) error {
	reg := ator.NovoRegistro("boletim", alunoID, dominio.AcaoExportacao, nil, nil, alunoID)
	if err := s.armazem.Dados().RegistrarAuditoria(ctx, reg); err != nil {
		return fmt.Errorf("registrar exportação do boletim: %w", err)
	}
	return nil
}

// memoriaDe monta a memória de cálculo a partir do perfil que decidiu a linha e da sua versão. As faixas são as da
// tabela do perfil do ano (a conversão é estrutural: não muda depois da primeira avaliação).
func memoriaDe(p calculo.PerfilEfetivo, versao int, faixas []dominio.FaixaConversao) MemoriaCalculo {
	m := MemoriaCalculo{
		PerfilVersao: versao,
		Escala: EscalaMemoria{
			Minima: dominio.NotaTexto{Decimal: p.EscalaMinima}, Maxima: dominio.NotaTexto{Decimal: p.EscalaMaxima}, CasasDecimais: p.Casas,
		},
		Conversao:           ConversaoMemoria{Forma: string(p.Conversao), Faixas: make([]FaixaMemoria, 0, len(faixas))},
		CriterioDenominador: string(p.Denominador),
		CriterioMediaAnual:  string(p.MediaAnual),
		MediaFinal:          string(p.MediaFinal),
		BaseAprovacao:       string(p.BaseAprovacao),
		NotaAprovacao:       dominio.NotaTexto{Decimal: p.NotaAprovacao},
	}
	if p.Conversao == calculo.ConversaoTabela {
		for _, f := range faixas {
			m.Conversao.Faixas = append(m.Conversao.Faixas, FaixaMemoria{PercentualDe: dominio.NotaTexto{Decimal: f.PercentualDe}, Nota: dominio.NotaTexto{Decimal: f.Nota}})
		}
	}
	return m
}

// linhasDaMemoria são as linhas do boletim impresso para um perfil que decidiu a linha.
func linhasDaMemoria(p calculo.PerfilEfetivo, versao int) []string {
	return []string{
		texto("boletim.memoria.perfil", versao),
		texto("boletim.memoria.escala", numeroTexto(p.EscalaMinima, p.Casas), numeroTexto(p.EscalaMaxima, p.Casas), p.Casas),
		texto("boletim.memoria.conversao." + string(p.Conversao)),
		texto("boletim.memoria.denominador." + string(p.Denominador)),
		texto("boletim.memoria.media." + string(p.MediaAnual)),
		texto("boletim.memoria.mediaFinal." + string(p.MediaFinal)),
		texto("boletim.memoria.base."+string(p.BaseAprovacao), numeroTexto(p.NotaAprovacao, p.Casas)),
	}
}

// textoDaMemoria devolve as linhas da memória de cálculo do boletim impresso: vazio sem ajuste do professor. Os
// critérios vêm do perfil que decidiu cada disciplina (o mesmo de calculo.LinhaAnual.Perfil); se todas foram
// decididas pelo mesmo perfil, as linhas saem uma vez, senão por disciplina. Cada ajuste diz a nota calculada, a
// ajustada e a justificativa, com as casas do perfil da sua disciplina (regra 1: o ajuste nunca apaga a calculada).
func textoDaMemoria(t *apuracao.Turma, disciplinas []DisciplinaBoletim) []string {
	var ajustes []string
	for _, d := range disciplinas {
		a := d.Ajuste
		if a == nil {
			continue
		}
		casas := d.Perfil.Casas
		if a.Valido {
			ajustes = append(ajustes, texto("boletim.memoria.ajuste.valido", d.Nome, numeroTexto(a.NotaCalculadaNoAjuste, casas),
				numeroTexto(a.Nota, casas), a.Justificativa))
			continue
		}
		// Fora da regra: a nota final é a calculada de agora, e o ajuste fica só registrado.
		calc := a.NotaCalculadaNoAjuste
		if d.MediaCalculada != nil {
			calc = *d.MediaCalculada
		}
		ajustes = append(ajustes, texto("boletim.memoria.ajuste.invalido", d.Nome, numeroTexto(a.Nota, casas), numeroTexto(calc, casas), a.Justificativa))
	}
	if len(ajustes) == 0 {
		return nil
	}
	var linhas []string
	if len(disciplinas) == 0 {
		return append(linhasDaMemoria(t.Perfil, t.Versao), ajustes...)
	}
	if divergem(disciplinas) {
		for _, d := range disciplinas {
			linhas = append(linhas, texto("boletim.memoria.disciplina", d.Nome))
			linhas = append(linhas, linhasDaMemoria(d.Perfil, d.PerfilVersao)...)
		}
	} else {
		linhas = linhasDaMemoria(disciplinas[0].Perfil, disciplinas[0].PerfilVersao)
	}
	return append(linhas, ajustes...)
}

// divergem diz se alguma disciplina foi decidida por uma memória diferente da primeira.
func divergem(disciplinas []DisciplinaBoletim) bool {
	for _, d := range disciplinas {
		if d.Memoria != nil {
			return true
		}
	}
	return false
}

// memoriaIgual compara duas memórias pelo valor: a versão e a serialização JSON, em que os decimais saem
// normalizados (6.0 e 6.00 são o mesmo texto "6"). reflect.DeepEqual compararia a representação interna do
// decimal, e o perfil atual (do banco) e o instantâneo (do JSON) diferem nela mesmo com o mesmo valor.
func memoriaIgual(a, b MemoriaCalculo) bool {
	ja, erroA := json.Marshal(a)
	jb, erroB := json.Marshal(b)
	return erroA == nil && erroB == nil && bytes.Equal(ja, jb)
}

// mostraFrequenciaPorDisciplina é o ponto de decisão da D-78 (contrato do M8b, pergunta 3). Decisão do responsável de 2026-11-15, opção A: o
// boletim da turma por disciplina mostra a frequência de cada disciplina, com a frase de que a reprovação considera
// a frequência anual em todas as disciplinas. Na opção B, esta função devolve sempre falso.
func mostraFrequenciaPorDisciplina(org dominio.Organizacao) bool {
	return org == dominio.OrganizacaoPorDisciplina
}
