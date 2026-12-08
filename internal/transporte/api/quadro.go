package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
	"alcance/internal/servico/apuracao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/quadro"
)

// rotasM5 registra os endpoints do marco M5 (médias, boletim, alertas, G3, G6).
func (s *Servidor) rotasM5(r chi.Router) {
	// Quadro de médias.
	r.Get("/turmas/{id}/medias", s.medias)

	// Boletim individual.
	r.Get("/turmas/{id}/alunos/{alunoId}/boletim", s.boletimJSON)
	r.Get("/turmas/{id}/alunos/{alunoId}/boletim.html", s.boletimHTML)

	// Alertas.
	r.Get("/turmas/{id}/alertas", s.alertas)

	// Análise G3 e G6.
	r.Get("/analise/matriz", s.analiseMatriz)
	r.Get("/analise/cobertura", s.analiseCobertura)
}

// medias retorna o quadro de médias de uma turma (GET /turmas/{id}/medias).
func (s *Servidor) medias(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		q, err := s.quadro.MontarQuadro(r.Context(), turmaID, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, quadroParaJSON(q))
	})
}

// boletimJSON retorna o boletim individual em JSON (GET /turmas/{id}/alunos/{alunoId}/boletim).
func (s *Servidor) boletimJSON(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		alunoID, err := idDaRota(r, "alunoId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		dados, err := s.boletim.MontarBoletim(r.Context(), turmaID, alunoID, ator(r))
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		escreverJSON(w, http.StatusOK, boletimParaJSON(dados))
	})
}

// boletimHTML retorna o boletim em HTML para impressão/download (GET /turmas/{id}/alunos/{alunoId}/boletim.html).
func (s *Servidor) boletimHTML(w http.ResponseWriter, r *http.Request) {
	comID(s, w, r, "id", func(turmaID uuid.UUID) {
		alunoID, err := idDaRota(r, "alunoId")
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}
		at := ator(r)
		dados, err := s.boletim.MontarBoletim(r.Context(), turmaID, alunoID, at)
		if err != nil {
			escreverErro(w, r, s.log, err)
			return
		}

		// Registrar exportação em auditoria (regra inegociável 12). Falha fechada: sem o
		// registro, nenhum byte do arquivo é entregue (500).
		if auditErr := s.boletim.RegistrarExportacao(r.Context(), alunoID, at); auditErr != nil {
			escreverErro(w, r, s.log, auditErr)
			return
		}

		nome := boletim.NomeArquivoBoletim(dados.Aluno.Nome, dados.AnoLetivo)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nome))
		w.WriteHeader(http.StatusOK)
		if err := boletim.GerarHTML(dados, w); err != nil {
			s.log.ErrorContext(r.Context(), "falha ao gerar HTML do boletim", "erro", err)
		}
	})
}

// --- DTOs de resposta JSON ---

type notaJSON = *decimal.Decimal // nil serializa como null

type disciplinaQuadroJSON struct {
	ID         uuid.UUID  `json:"id"`
	Nome       string     `json:"nome"`
	Notas      []notaJSON `json:"notas"`
	MediaAnual notaJSON   `json:"mediaAnual"`
	// FaltasAnuais, FaltasJustificadasAnuais e FrequenciaAnual são os da DISCIPLINA (M8b, D-72 B): as aulas dela
	// mais as da turma; FrequenciaAnual é null sem aula dada. São informativos: o resultado sai da frequência
	// total do aluno (alunoQuadroJSON.FrequenciaTotal, D-75 A).
	FaltasAnuais             int      `json:"faltasAnuais"`
	FaltasJustificadasAnuais int      `json:"faltasJustificadasAnuais"`
	FrequenciaAnual          notaJSON `json:"frequenciaAnual"`
	Resultado                string   `json:"resultado"`

	// Campos aditivos do M8 (contrato 10.7). As notas de aluno novas saem como texto decimal, como as que já
	// existiam (a tela só formata); só o bloco perfil e a rota do perfil usam número JSON.
	Conceitos        []string           `json:"conceitos,omitempty"`
	MediaCalculada   *dominio.NotaTexto `json:"mediaCalculada"`
	ConceitoFinal    string             `json:"conceitoFinal"`
	AbaixoNota       bool               `json:"abaixoNota"`
	AbaixoFrequencia bool               `json:"abaixoFrequencia"`
	Ajuste           *ajusteJSON        `json:"ajuste"`
	PodeAjustar      *intervaloJSON     `json:"podeAjustar"`

	// Aditivos do M9a (contrato 9.6): por período, a modalidade, a composição reduzida da mista e a cobertura.
	Modalidades        []string        `json:"modalidades"`
	ComposicaoReduzida []bool          `json:"composicaoReduzida"`
	Cobertura          []coberturaJSON `json:"cobertura"`

	// Aditivos do M9b (contrato 9.6). Os campos somem quando não se aplicam (nenhuma recuperação aplicável, nenhum exame
	// lançado), como memoriaNotas: o JSON de quem não os usa fica igual ao de antes.
	Recuperacoes        []*recuperacaoJSON   `json:"recuperacoes,omitempty"`
	NotasSemRecuperacao []*dominio.NotaTexto `json:"notasSemRecuperacao,omitempty"`
	Exame               *exameJSON           `json:"exame,omitempty"`
}

// recuperacaoJSON é a recuperação de um período (contrato do M9, 9.6): a forma e o teto do perfil do período, e o que o
// calculo decidiu. NotaSemRecuperacao é a nota original, que o quadro mostra ao lado da nova ("4,8 → 7,5").
type recuperacaoJSON struct {
	Forma              string             `json:"forma"`
	Teto               *dominio.NotaTexto `json:"teto"`
	NotaSemRecuperacao *dominio.NotaTexto `json:"notaSemRecuperacao"`
	Aplicada           bool               `json:"aplicada"`
	LimitadaAoTeto     bool               `json:"limitadaAoTeto"`
	Elegivel           bool               `json:"elegivel"`
}

// oportunidadeJSON é uma oportunidade do exame de um aluno.
type oportunidadeJSON struct {
	Oportunidade int                `json:"oportunidade"`
	Nota         *dominio.NotaTexto `json:"nota"`
	ComExame     *dominio.NotaTexto `json:"comExame"`
	Aprova       bool               `json:"aprova"`
	Ignorada     bool               `json:"ignorada"`
}

// exameJSON é o exame final de um aluno numa disciplina (contrato do M9, 9.6).
type exameJSON struct {
	Forma         string             `json:"forma"`
	Aplicavel     bool               `json:"aplicavel"`
	Motivo        *string            `json:"motivo"`
	Oportunidades []oportunidadeJSON `json:"oportunidades"`
	AprovadoEm    int                `json:"aprovadoEm"`
}

// recuperacaoParaJSON converte a etapa da recuperação; nil sem etapa (forma nenhuma ou paralela).
func recuperacaoParaJSON(r *calculo.ResultadoRecuperacao, teto *decimal.Decimal) *recuperacaoJSON {
	if r == nil {
		return nil
	}
	j := &recuperacaoJSON{Forma: string(r.Forma), Teto: numeroOuNulo(teto), Aplicada: r.Aplicada, LimitadaAoTeto: r.LimitadaAoTeto, Elegivel: r.Elegivel}
	if r.Original != nil {
		j.NotaSemRecuperacao = dominio.NovaNotaTexto(r.Original.Exibida)
	}
	return j
}

// recuperacoesParaJSON converte as recuperações por período e a nota sem recuperação das aplicadas; as listas só vêm
// quando algum período tem recuperação.
func recuperacoesParaJSON(rs []*calculo.ResultadoRecuperacao, tetos []*decimal.Decimal) ([]*recuperacaoJSON, []*dominio.NotaTexto) {
	recs, sem := make([]*recuperacaoJSON, len(rs)), make([]*dominio.NotaTexto, len(rs))
	algum := false
	for i, r := range rs {
		var teto *decimal.Decimal
		if i < len(tetos) {
			teto = tetos[i]
		}
		recs[i] = recuperacaoParaJSON(r, teto)
		if recs[i] != nil {
			algum = true
			if r.Aplicada {
				sem[i] = recs[i].NotaSemRecuperacao
			}
		}
	}
	if !algum {
		return nil, nil
	}
	return recs, sem
}

// exameParaJSON converte o exame do aluno; nil sem exame lançado.
func exameParaJSON(r *calculo.ResultadoExame) *exameJSON {
	if r == nil {
		return nil
	}
	j := &exameJSON{Forma: string(r.Forma), Aplicavel: r.Aplicavel, AprovadoEm: r.AprovadoEm, Oportunidades: make([]oportunidadeJSON, len(r.Oportunidades))}
	if r.Motivo != "" {
		m := string(r.Motivo)
		j.Motivo = &m
	}
	for i, o := range r.Oportunidades {
		oj := oportunidadeJSON{Oportunidade: o.Oportunidade, Aprova: o.Aprova, Ignorada: o.Ignorada}
		if o.Nota != nil {
			oj.Nota = dominio.NovaNotaTexto(o.Nota.Exibida)
		}
		if o.ComExame != nil {
			oj.ComExame = dominio.NovaNotaTexto(o.ComExame.Exibida)
		}
		j.Oportunidades[i] = oj
	}
	return j
}

// coberturaJSON é a cobertura de um período: os objetivos (modalidade objetivos ou mista) e os instrumentos (notas ou
// mista); o que não se aplica à modalidade vai null (nunca "0 de 0 objetivos" num período por notas).
type coberturaJSON struct {
	Objetivos    *coberturaObjetivosJSON    `json:"objetivos"`
	Instrumentos *coberturaInstrumentosJSON `json:"instrumentos"`
}

type coberturaObjetivosJSON struct {
	Avaliados   int `json:"avaliados"`
	Cadastrados int `json:"cadastrados"`
}

type coberturaInstrumentosJSON struct {
	Avaliados int `json:"avaliados"`
	Aplicados int `json:"aplicados"`
}

// ajusteJSON é o ajuste da nota final de uma célula (contrato 10.7).
type ajusteJSON struct {
	Nota                  dominio.NotaTexto `json:"nota"`
	NotaCalculadaNoAjuste dominio.NotaTexto `json:"notaCalculadaNoAjuste"`
	Justificativa         *string           `json:"justificativa"` // null para quem não vê o texto (D-65 B)
	AjustadoPor           struct {
		ID   uuid.UUID `json:"id"`
		Nome string    `json:"nome"`
	} `json:"ajustadoPor"`
	AjustadoEm time.Time `json:"ajustadoEm"`
	Valido     bool      `json:"valido"`
}

// intervaloJSON é o intervalo em que o ator pode ajustar a nota final agora.
type intervaloJSON struct {
	Minimo dominio.NotaTexto `json:"minimo"`
	Maximo dominio.NotaTexto `json:"maximo"`
}

// numeroOuNulo converte uma nota opcional no texto decimal dos campos novos (nulo vira null).
func numeroOuNulo(d *decimal.Decimal) *dominio.NotaTexto {
	if d == nil {
		return nil
	}
	return dominio.NovaNotaTexto(*d)
}

// ajusteDoBoletimParaJSON: na tela do boletim o texto da justificativa segue a regra do quadro (D-68 B, D-65 B): quem
// não o vê recebe null, com o resto do ajuste igual. O boletim impresso (HTML) não passa por aqui e traz o texto.
func ajusteDoBoletimParaJSON(a *apuracao.AjusteExibido, veTexto bool) *ajusteJSON {
	if a == nil {
		return nil
	}
	j := &ajusteJSON{Nota: dominio.NotaTexto{Decimal: a.Nota}, NotaCalculadaNoAjuste: dominio.NotaTexto{Decimal: a.NotaCalculadaNoAjuste},
		AjustadoEm: a.AjustadoEm, Valido: a.Valido}
	if veTexto {
		texto := a.Justificativa
		j.Justificativa = &texto
	}
	j.AjustadoPor.ID, j.AjustadoPor.Nome = a.AjustadoPorID, a.AjustadoPorNome
	return j
}

func ajusteParaJSON(a *quadro.AjusteCelula) *ajusteJSON {
	if a == nil {
		return nil
	}
	j := &ajusteJSON{Nota: dominio.NotaTexto{Decimal: a.Nota}, NotaCalculadaNoAjuste: dominio.NotaTexto{Decimal: a.NotaCalculadaNoAjuste},
		Justificativa: a.Justificativa, AjustadoEm: a.AjustadoEm, Valido: a.Valido}
	j.AjustadoPor.ID, j.AjustadoPor.Nome = a.AjustadoPorID, a.AjustadoPorNome
	return j
}

// disciplinaQuadroParaJSON converte uma célula do quadro: os campos que já existiam, na mesma forma, e os
// aditivos do M8.
func disciplinaQuadroParaJSON(cel quadro.CelulaQuadro) disciplinaQuadroJSON {
	j := disciplinaQuadroJSON{
		ID:                       cel.DisciplinaID,
		Nome:                     cel.DisciplinaNome,
		Notas:                    cel.Notas,
		MediaAnual:               cel.MediaAnual,
		FaltasAnuais:             cel.FaltasAnuais,
		FaltasJustificadasAnuais: cel.FaltasJustificadasAnuais,
		FrequenciaAnual:          cel.FrequenciaAnual,
		Resultado:                string(cel.Resultado.Situacao),
		Conceitos:                cel.Conceitos,
		MediaCalculada:           numeroOuNulo(cel.MediaCalculada),
		ConceitoFinal:            cel.ConceitoFinal,
		AbaixoNota:               cel.Resultado.AbaixoNota,
		AbaixoFrequencia:         cel.Resultado.AbaixoFrequencia,
		Ajuste:                   ajusteParaJSON(cel.Ajuste),
	}
	j.Modalidades, j.ComposicaoReduzida, j.Cobertura = coberturaDosPeriodos(cel.Periodos)
	rs, tetos := make([]*calculo.ResultadoRecuperacao, len(cel.Periodos)), make([]*decimal.Decimal, len(cel.Periodos))
	for i, p := range cel.Periodos {
		rs[i], tetos[i] = p.Recuperacao, p.TetoRecuperacao
	}
	j.Recuperacoes, j.NotasSemRecuperacao = recuperacoesParaJSON(rs, tetos)
	j.Exame = exameParaJSON(cel.Exame)
	if cel.PodeAjustar != nil {
		j.PodeAjustar = &intervaloJSON{Minimo: dominio.NotaTexto{Decimal: cel.PodeAjustar.Minimo}, Maximo: dominio.NotaTexto{Decimal: cel.PodeAjustar.Maximo}}
	}
	return j
}

type alunoQuadroJSON struct {
	ID          uuid.UUID              `json:"id"`
	Numero      int                    `json:"numero"`
	Nome        string                 `json:"nome"`
	Disciplinas []disciplinaQuadroJSON `json:"disciplinas"`
	// Frequência total do aluno, em todas as aulas da turma no ano (M8b, D-75 A): a que decide a reprovação por
	// frequência, congelada onde houver fechamento (D-73 B). Texto decimal, ou null sem aula dada.
	FrequenciaTotal          notaJSON `json:"frequenciaTotal"`
	FaltasTotais             int      `json:"faltasTotais"`
	FaltasJustificadasTotais int      `json:"faltasJustificadasTotais"`
}

type quadroJSON struct {
	TurmaID       uuid.UUID         `json:"turmaId"`
	AnoLetivo     int               `json:"anoLetivo"`
	CriterioUsado string            `json:"criterioUsado"`
	Alunos        []alunoQuadroJSON `json:"alunos"`
	// Perfil é o perfil efetivo atual da turma (contrato 10.7).
	Perfil dominio.PerfilResumo `json:"perfil"`
}

func quadroParaJSON(q quadro.QuadroTurma) quadroJSON {
	// Agrupar células por aluno.
	type chave struct{ AlunoID, DiscID uuid.UUID }
	alunoOrdem := []uuid.UUID{}
	alunosSeen := map[uuid.UUID]bool{}
	celByAluno := map[uuid.UUID][]quadro.CelulaQuadro{}
	totais := make(map[uuid.UUID]quadro.AlunoQuadro, len(q.Alunos))
	for _, a := range q.Alunos {
		totais[a.ID] = a
	}

	for _, cel := range q.Celulas {
		if !alunosSeen[cel.AlunoID] {
			alunosSeen[cel.AlunoID] = true
			alunoOrdem = append(alunoOrdem, cel.AlunoID)
		}
		celByAluno[cel.AlunoID] = append(celByAluno[cel.AlunoID], cel)
	}

	alunos := make([]alunoQuadroJSON, 0, len(alunoOrdem))
	for _, alunoID := range alunoOrdem {
		cels := celByAluno[alunoID]
		if len(cels) == 0 {
			continue
		}
		discs := make([]disciplinaQuadroJSON, 0, len(cels))
		for _, cel := range cels {
			discs = append(discs, disciplinaQuadroParaJSON(cel))
		}
		alunos = append(alunos, alunoQuadroJSON{
			ID:          alunoID,
			Numero:      cels[0].AlunoNumero,
			Nome:        cels[0].AlunoNome,
			Disciplinas: discs,

			FrequenciaTotal:          totais[alunoID].FrequenciaTotal,
			FaltasTotais:             totais[alunoID].FaltasTotais,
			FaltasJustificadasTotais: totais[alunoID].FaltasJustificadasTotais,
		})
	}

	return quadroJSON{
		TurmaID:       q.TurmaID,
		AnoLetivo:     q.AnoLetivo,
		CriterioUsado: q.CriterioUsado,
		Alunos:        alunos,
		Perfil:        perfil.Resumo(q.Perfil, q.PerfilVersao, len(q.Periodos)),
	}
}

type faltasPorPeriodoJSON struct {
	Total        int `json:"total"`
	Justificadas int `json:"justificadas"`
}

type disciplinaBoletimJSON struct {
	ID         uuid.UUID              `json:"id"`
	Nome       string                 `json:"nome"`
	Area       string                 `json:"area"`
	Ordem      int                    `json:"ordem"`
	Notas      []notaJSON             `json:"notas"`
	MediaAnual notaJSON               `json:"mediaAnual"`
	Faltas     []faltasPorPeriodoJSON `json:"faltas"` // faltas da disciplina por período (M8b, D-72 B)
	Resultado  string                 `json:"resultado"`

	// Frequência e faltas da disciplina no ano (M8b): informativas. A soma é do servidor, e a tela só exibe.
	// FrequenciaAnual é null sem aula dada na disciplina.
	FrequenciaAnual          notaJSON `json:"frequenciaAnual"`
	FaltasAnuais             int      `json:"faltasAnuais"`
	FaltasJustificadasAnuais int      `json:"faltasJustificadasAnuais"`

	// Campos aditivos do M8 (contrato 10.7), como no quadro.
	Conceitos        []string           `json:"conceitos,omitempty"`
	MediaCalculada   *dominio.NotaTexto `json:"mediaCalculada"`
	ConceitoFinal    string             `json:"conceitoFinal"`
	AbaixoNota       bool               `json:"abaixoNota"`
	AbaixoFrequencia bool               `json:"abaixoFrequencia"`
	Ajuste           *ajusteJSON        `json:"ajuste"`
	// FaixasUsadas: por período, o índice da faixa da tabela de conversão (nulo sem tabela ou sem nota).
	FaixasUsadas []*int `json:"faixasUsadas"`
	// MemoriaCalculo só vem quando o perfil da disciplina difere do da memória do boletim.
	MemoriaCalculo *boletim.MemoriaCalculo `json:"memoriaCalculo,omitempty"`
	// Aditivos do M9a (contrato 9.6), uma posição por período, como notas: a modalidade de cada período e a memória por
	// instrumento dos períodos por notas ou mista (null nos demais; o campo some quando nenhum período é por notas).
	Modalidades  []string                       `json:"modalidades"`
	MemoriaNotas []*boletim.MemoriaNotasPeriodo `json:"memoriaNotas,omitempty"`
	// Aditivos do M9b, como no quadro (contrato 9.6); somem quando não se aplicam.
	Recuperacoes        []*recuperacaoJSON   `json:"recuperacoes,omitempty"`
	NotasSemRecuperacao []*dominio.NotaTexto `json:"notasSemRecuperacao,omitempty"`
	Exame               *exameJSON           `json:"exame,omitempty"`
	// MediaAntesDoExame é a média (ou o ajuste) de antes do exame, para "média 5,2 · exame 6,5"; mediaAnual é a nota final.
	MediaAntesDoExame *dominio.NotaTexto `json:"mediaAntesDoExame,omitempty"`
}

type alunoBoletimJSON struct {
	ID             uuid.UUID `json:"id"`
	Numero         int       `json:"numero"`
	Nome           string    `json:"nome"`
	DataNascimento string    `json:"dataNascimento"`
}

type escolaBoletimJSON struct {
	Nome     string `json:"nome"`
	Endereco string `json:"endereco"`
}

type boletimRespJSON struct {
	Escola                   escolaBoletimJSON       `json:"escola"`
	AnoLetivo                int                     `json:"anoLetivo"`
	Turma                    string                  `json:"turma"`
	Aluno                    alunoBoletimJSON        `json:"aluno"`
	ResponsavelPrincipal     string                  `json:"responsavelPrincipal"`
	Disciplinas              []disciplinaBoletimJSON `json:"disciplinas"`
	FaltasAnuais             int                     `json:"faltasAnuais"`
	FaltasJustificadasAnuais int                     `json:"faltasJustificadasAnuais"`
	FrequenciaAnual          notaJSON                `json:"frequenciaAnual"`
	// FrequenciaPorDisciplina: a turma é por disciplina, e a tela mostra a coluna "Frequência" (M8b, D-78).
	FrequenciaPorDisciplina bool   `json:"frequenciaPorDisciplina"`
	Resultado               string `json:"resultado"`
	CriterioUsado           string `json:"criterioUsado"`

	// Aditivos do M8 (contrato 10.7): o perfil efetivo, a memória de cálculo (RF-BOL-08) e as marcas do
	// resultado "promovido".
	Perfil           dominio.PerfilResumo   `json:"perfil"`
	MemoriaCalculo   boletim.MemoriaCalculo `json:"memoriaCalculo"`
	AbaixoNota       bool                   `json:"abaixoNota"`
	AbaixoFrequencia bool                   `json:"abaixoFrequencia"`
}

func boletimParaJSON(d boletim.DadosBoletim) boletimRespJSON {
	discs := make([]disciplinaBoletimJSON, 0, len(d.Disciplinas))
	for _, disc := range d.Disciplinas {
		faltasJ := make([]faltasPorPeriodoJSON, len(disc.Faltas))
		for i, f := range disc.Faltas {
			faltasJ[i] = faltasPorPeriodoJSON{
				Total:        f.Total,
				Justificadas: f.Justificadas,
			}
		}
		var notaMedia notaJSON
		if disc.MediaAnual != nil {
			notaMedia = disc.MediaAnual
		}
		recs, sem := recuperacoesParaJSON(disc.Recuperacoes, disc.TetosRecuperacao)
		var mediaAntes *dominio.NotaTexto
		if disc.Exame != nil {
			mediaAntes = numeroOuNulo(disc.MediaAntesDoExame)
		}
		discs = append(discs, disciplinaBoletimJSON{
			Recuperacoes: recs, NotasSemRecuperacao: sem, Exame: exameParaJSON(disc.Exame), MediaAntesDoExame: mediaAntes,
			ID:         disc.ID,
			Nome:       disc.Nome,
			Area:       disc.Area,
			Ordem:      disc.Ordem,
			Notas:      disc.Notas,
			MediaAnual: notaMedia,
			Faltas:     faltasJ,
			Resultado:  string(disc.Resultado.Situacao),

			FrequenciaAnual:          disc.FrequenciaAnual,
			FaltasAnuais:             disc.FaltasAnuais,
			FaltasJustificadasAnuais: disc.FaltasJustificadasAnuais,

			Conceitos:        disc.Conceitos,
			MediaCalculada:   numeroOuNulo(disc.MediaCalculada),
			ConceitoFinal:    disc.ConceitoFinal,
			AbaixoNota:       disc.Resultado.AbaixoNota,
			AbaixoFrequencia: disc.Resultado.AbaixoFrequencia,
			Ajuste:           ajusteDoBoletimParaJSON(disc.Ajuste, disc.VeJustificativa),
			FaixasUsadas:     disc.FaixasUsadas,
			MemoriaCalculo:   disc.Memoria,
			Modalidades:      modalidadesParaJSON(disc.Modalidades),
			MemoriaNotas:     disc.MemoriaNotas,
		})
	}

	var freqAnual notaJSON
	if d.FrequenciaAnual != nil {
		freqAnual = d.FrequenciaAnual
	}

	return boletimRespJSON{
		Escola:                   escolaBoletimJSON{Nome: d.Escola.Nome, Endereco: d.Escola.Endereco},
		AnoLetivo:                d.AnoLetivo,
		Turma:                    d.Turma,
		Aluno:                    alunoBoletimJSON{ID: d.Aluno.ID, Numero: d.Aluno.Numero, Nome: d.Aluno.Nome, DataNascimento: d.Aluno.DataNascimento},
		ResponsavelPrincipal:     d.Responsavel,
		Disciplinas:              discs,
		FaltasAnuais:             d.FaltasAnuais,
		FaltasJustificadasAnuais: d.FaltasJustificadasAnuais,
		FrequenciaAnual:          freqAnual,
		FrequenciaPorDisciplina:  d.FrequenciaPorDisciplina,
		Resultado:                string(d.Resultado.Situacao),
		CriterioUsado:            d.CriterioUsado,
		Perfil:                   d.Perfil,
		MemoriaCalculo:           d.Memoria,
		AbaixoNota:               d.Resultado.AbaixoNota,
		AbaixoFrequencia:         d.Resultado.AbaixoFrequencia,
	}
}

// coberturaDosPeriodos devolve, por período, a modalidade, a composição reduzida e a cobertura (contrato do M9, 9.6).
// Só repassa o que a apuração calculou.
func coberturaDosPeriodos(periodos []quadro.DadosPeriodo) (modalidades []string, reduzida []bool, cobertura []coberturaJSON) {
	modalidades, reduzida, cobertura = make([]string, len(periodos)), make([]bool, len(periodos)), make([]coberturaJSON, len(periodos))
	for i, p := range periodos {
		m := dominio.ModalidadeAvaliacao(p.Modalidade)
		modalidades[i], reduzida[i] = string(p.Modalidade), p.Reduzida
		if m.AceitaObjetivos() || p.Modalidade == "" {
			cobertura[i].Objetivos = &coberturaObjetivosJSON{Avaliados: p.Avaliados, Cadastrados: p.Cadastrados}
		}
		if m.AceitaNotas() {
			cobertura[i].Instrumentos = &coberturaInstrumentosJSON{Avaliados: p.InstrumentosAvaliados, Aplicados: p.InstrumentosAplicados}
		}
	}
	return modalidades, reduzida, cobertura
}

// modalidadesParaJSON converte as modalidades por período do boletim em texto.
func modalidadesParaJSON(ms []calculo.Modalidade) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = string(m)
	}
	return out
}
