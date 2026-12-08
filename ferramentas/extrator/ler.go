package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// disciplinasArea mapeia nome de disciplina (com e sem acento) para a área de conhecimento.
var disciplinasArea = map[string]string{
	"língua portuguesa": "Linguagens",
	"lingua portuguesa": "Linguagens",
	"matemática":        "Matemática",
	"matematica":        "Matemática",
	"história":          "Ciências Humanas",
	"historia":          "Ciências Humanas",
	"geografia":         "Ciências Humanas",
	"ciências":          "Ciências da Natureza",
	"ciencias":          "Ciências da Natureza",
	"arte":              "Linguagens",
}

// disciplinaCanonica normaliza o nome para o nome canônico cadastrado no banco.
var disciplinaCanonica = map[string]string{
	"lingua portuguesa": "Língua Portuguesa",
	"matematica":        "Matemática",
	"historia":          "História",
	"ciencias":          "Ciências",
}

// Ler lê o arquivo xlsx e produz um CargaJSON com a lista de inconsistências.
// Não toca o banco de dados (D-18, plano de migração §Ferramenta).
func Ler(caminho string, nomeEscola string, w io.Writer) (CargaJSON, []Inconsistencia, error) {
	f, err := excelize.OpenFile(caminho)
	if err != nil {
		return CargaJSON{}, nil, fmt.Errorf("abrir xlsx: %w", err)
	}
	defer f.Close()

	var incons []Inconsistencia
	carga := CargaJSON{
		Escola: EscolaJSON{Nome: nomeEscola, AnoLetivo: 2026},
		Turma:  TurmaJSON{Nome: "4ºB", Turno: "manhã"},
	}

	// 1. Ler alunos e chamadas (aba "Chamada").
	alunos, chamadas, chamadaIncons, err := lerChamada(f)
	if err != nil {
		return carga, nil, fmt.Errorf("ler aba Chamada: %w", err)
	}
	carga.Alunos = alunos
	carga.Chamadas = chamadas
	incons = append(incons, chamadaIncons...)

	// 2. Ler dias letivos (aba "Dias letivos").
	dias, diasIncons, err := lerDiasLetivos(f)
	if err != nil {
		return carga, nil, fmt.Errorf("ler aba Dias letivos: %w", err)
	}
	carga.DiasLetivos = dias
	incons = append(incons, diasIncons...)

	// Marcar dias sem chamada como sem_registro_historico (D-18).
	datasComChamada := map[string]bool{}
	for _, ch := range carga.Chamadas {
		datasComChamada[ch.Data] = true
	}
	for i := range carga.DiasLetivos {
		if !datasComChamada[carga.DiasLetivos[i].Data] {
			carga.DiasLetivos[i].SemRegistro = true
		}
	}

	// 3. Ler blocos de objetivos e avaliações (abas "1ºBim" a "4ºBim").
	for periodo, nomeAba := range map[int]string{1: "1ºBim", 2: "2ºBim", 3: "3ºBim", 4: "4ºBim"} {
		discs, periodoIncons, err := lerPeriodo(f, nomeAba, periodo)
		if err != nil {
			fmt.Fprintf(w, "aviso: aba %q não encontrada: %v\n", nomeAba, err)
			continue
		}
		carga.Disciplinas = append(carga.Disciplinas, discs...)
		incons = append(incons, periodoIncons...)
	}

	// Ordenar disciplinas por (período, nome) para saída determinística.
	sort.Slice(carga.Disciplinas, func(i, j int) bool {
		if carga.Disciplinas[i].Periodo != carga.Disciplinas[j].Periodo {
			return carga.Disciplinas[i].Periodo < carga.Disciplinas[j].Periodo
		}
		return carga.Disciplinas[i].Nome < carga.Disciplinas[j].Nome
	})

	// 4. Ler conteúdo diário (aba "Conteúdo Diário").
	conteudos, contIncons, err := lerConteudo(f)
	if err != nil {
		fmt.Fprintf(w, "aviso: aba conteúdo não processada: %v\n", err)
	} else {
		carga.Conteudos = conteudos
		incons = append(incons, contIncons...)
	}

	return carga, incons, nil
}

// ─── Aba "Chamada" ────────────────────────────────────────────────────────────

// lerChamada lê a aba "Chamada".
// Estrutura documentada: linhas 3 e 4 têm datas (colunas D em diante);
// linhas 5+ têm alunos (col B=número, col C=nome, D+=P/F).
func lerChamada(f *excelize.File) ([]AlunoJSON, []ChamadaJSON, []Inconsistencia, error) {
	rows, err := f.GetRows("Chamada")
	if err != nil {
		return nil, nil, nil, err
	}

	var incons []Inconsistencia
	var alunos []AlunoJSON
	var chamadas []ChamadaJSON

	// Encontrar a linha com datas: procura a primeira linha (índice ≥ 2, ou seja,
	// linha 3+) onde há ≥ 10 colunas com datas a partir da col D (índice 3).
	linhaData := -1
	type colData struct {
		idx  int
		data string
	}
	var colunasDatas []colData

	for ri, row := range rows {
		if ri < 2 {
			continue
		}
		var encontrados []colData
		for ci := 3; ci < len(row); ci++ {
			if d := parsearDataChamada(row[ci]); d != "" {
				encontrados = append(encontrados, colData{ci, d})
			}
		}
		if len(encontrados) >= 10 {
			linhaData = ri
			colunasDatas = encontrados
			break
		}
	}

	if linhaData < 0 {
		return nil, nil, []Inconsistencia{{
			Tipo:     "estrutura_inesperada",
			Planilha: "Chamada",
			Detalhe:  "linha de datas não encontrada (esperado ≥10 colunas com datas a partir de D)",
		}}, nil
	}

	// Linhas de alunos começam logo após as linhas de datas.
	// A análise diz que há duas linhas de datas (linhas 3 e 4 = índices 2 e 3).
	// Portanto alunos começam na linha 5 (índice 4) = linhaData + 2.
	linhaAluno := linhaData + 2
	if linhaAluno >= len(rows) {
		linhaAluno = linhaData + 1
	}

	for ri := linhaAluno; ri < len(rows); ri++ {
		row := rows[ri]
		// Col B = índice 1: número do aluno; Col C = índice 2: nome.
		numStr := strings.TrimSpace(safeCell(row, 1))
		nome := normalizarTexto(safeCell(row, 2))
		if numStr == "" || nome == "" {
			continue
		}
		var num int
		if _, err := fmt.Sscanf(numStr, "%d", &num); err != nil || num <= 0 {
			continue
		}

		alunos = append(alunos, AlunoJSON{Numero: num, Nome: nome})

		for _, cd := range colunasDatas {
			if cd.idx >= len(row) {
				continue
			}
			marcacao := normalizarMarcacao(row[cd.idx])
			if marcacao == "" {
				continue
			}
			switch marcacao {
			case "P", "F":
				chamadas = append(chamadas, ChamadaJSON{
					Data:        cd.data,
					AlunoNumero: num,
					Estado:      marcacao,
				})
			default:
				incons = append(incons, Inconsistencia{
					Tipo:     "celula_ambigua",
					Planilha: "Chamada",
					Celula:   fmt.Sprintf("R%dC%d", ri+1, cd.idx+1),
					Detalhe:  fmt.Sprintf("marcação desconhecida para aluno %d em %s", num, cd.data),
					Valor:    marcacao,
				})
			}
		}
	}

	sort.Slice(alunos, func(i, j int) bool { return alunos[i].Numero < alunos[j].Numero })
	return alunos, chamadas, incons, nil
}

// parsearDataChamada interpreta célula como data: tenta serial Excel e formatos comuns.
func parsearDataChamada(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if t, ok := ParseSerial(s); ok {
		return FormatarData(t)
	}
	layouts := []string{"02/01/2006", "2/1/2006", "02-01-2006", "2006-01-02", "01/02/2006"}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil && t.Year() >= 2020 && t.Year() <= 2030 {
			return FormatarData(t)
		}
	}
	return ""
}

// ─── Aba "Dias letivos" ───────────────────────────────────────────────────────

// lerDiasLetivos lê a aba "Dias letivos" e retorna dias agrupados por período.
// Datas são seriais do Excel: epoch + n dias (CT-40).
func lerDiasLetivos(f *excelize.File) ([]DiaLetivoJSON, []Inconsistencia, error) {
	// Tentar nomes comuns da aba.
	var rows [][]string
	var err error
	for _, nome := range []string{"Dias letivos", "Dias Letivos", "Calendario", "Calendário"} {
		rows, err = f.GetRows(nome)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, nil, err
	}

	var incons []Inconsistencia
	var datas []time.Time

	for _, row := range rows {
		for _, cell := range row {
			cell = strings.TrimSpace(cell)
			if cell == "" {
				continue
			}
			if t, ok := ParseSerial(cell); ok {
				datas = append(datas, t)
				continue
			}
			if d := parsearDataChamada(cell); d != "" {
				if t, err := time.Parse("2006-01-02", d); err == nil {
					datas = append(datas, t)
				}
			}
		}
	}

	if len(datas) == 0 {
		return nil, []Inconsistencia{{
			Tipo:     "estrutura_inesperada",
			Planilha: "Dias letivos",
			Detalhe:  "nenhuma data encontrada na aba",
		}}, nil
	}

	sort.Slice(datas, func(i, j int) bool { return datas[i].Before(datas[j]) })
	datas = deduplicarDatas(datas)

	fronteiras, err := DeriveFronteiras(datas)
	if err != nil {
		return nil, nil, fmt.Errorf("derivar bimestres de %d datas: %w", len(datas), err)
	}

	var dias []DiaLetivoJSON
	for _, t := range datas {
		periodo := PeriodoPorData(t, fronteiras)
		if periodo == 0 {
			incons = append(incons, Inconsistencia{
				Tipo:     "data_fora_periodo",
				Planilha: "Dias letivos",
				Detalhe:  "data não se encaixa em nenhum bimestre",
				Valor:    FormatarData(t),
			})
			continue
		}
		dias = append(dias, DiaLetivoJSON{
			Data:    FormatarData(t),
			Periodo: periodo,
		})
	}
	return dias, incons, nil
}

func deduplicarDatas(datas []time.Time) []time.Time {
	if len(datas) == 0 {
		return datas
	}
	r := []time.Time{datas[0]}
	for i := 1; i < len(datas); i++ {
		if !datas[i].Equal(r[len(r)-1]) {
			r = append(r, datas[i])
		}
	}
	return r
}

// ─── Abas de período ─────────────────────────────────────────────────────────

// lerPeriodo processa uma aba de período e retorna os blocos de disciplinas.
// Estrutura de cada bloco:
//  1. Linha com nome da disciplina em col B
//  2. Linha "PROF: ... BIMESTRE" (com nomes dos alunos em D-O)
//  3. Linha de cabeçalho "Ref. | Objetivos"
//  4. Uma linha por objetivo (col B=ref, col C=descrição, D-O=estados)
//  5. Linha "% Atingido"
//
// A linha de nomes repetida dentro de um bloco (detectada por "PROF:") é ignorada.
func lerPeriodo(f *excelize.File, nomeAba string, periodo int) ([]DisciplinaJSON, []Inconsistencia, error) {
	rows, err := f.GetRows(nomeAba)
	if err != nil {
		return nil, nil, err
	}

	const colPrimAluno = 3 // col D (0-based)
	const nAlunos = 12     // colunas D a O

	var incons []Inconsistencia
	var disciplinas []DisciplinaJSON

	type bloco struct {
		disc   DisciplinaJSON
		ativo  bool
		temObj bool // já recebeu pelo menos um objetivo
	}
	var b bloco

	fechar := func() {
		if b.ativo {
			disciplinas = append(disciplinas, b.disc)
			b = bloco{}
		}
	}

	for ri, row := range rows {
		// Verificar linha com "PROF:".
		if linhaTemProf(row) {
			if b.ativo && b.temObj {
				// Linha de nomes repetida dentro do bloco — ignorar (análise §2).
				incons = append(incons, Inconsistencia{
					Tipo:     "linha_nomes_repetida",
					Planilha: nomeAba,
					Celula:   fmt.Sprintf("R%d", ri+1),
					Detalhe:  "linha PROF: repetida dentro do bloco — ignorada",
				})
				continue
			}
			// Confirmar o bloco: o título está em alguma linha anterior.
			if !b.ativo {
				titulo := buscarTituloPeriodo(rows, ri)
				area := areaDisciplina(titulo)
				if area != "" {
					titulo = canonico(titulo)
					b.disc = DisciplinaJSON{
						Nome:    titulo,
						Area:    area,
						Periodo: periodo,
					}
					b.ativo = true
				}
			}
			continue
		}

		if !b.ativo {
			// Fora de bloco: apenas escanear.
			continue
		}

		// Linha "% Atingido" encerra o bloco.
		if linhaTemAtingido(row) {
			notas := extrairNotasPlanilha(row, colPrimAluno, nAlunos)
			b.disc.NotasPlanilha = notas
			fechar()
			continue
		}

		// Pular linha de cabeçalho "Ref. | Objetivos".
		if linhaCabecalhoRef(row) {
			continue
		}

		// Tentar extrair objetivo.
		ref, desc, estados := extrairLinhaObjetivo(row, colPrimAluno, nAlunos)
		if desc == "" {
			continue
		}

		objIdx := len(b.disc.Objetivos)
		b.disc.Objetivos = append(b.disc.Objetivos, ObjetivoJSON{Ref: ref, Descricao: desc})
		b.temObj = true

		for i, est := range estados {
			e := normalizarMarcacao(est)
			switch e {
			case "A", "NA":
				b.disc.Avaliacoes = append(b.disc.Avaliacoes, AvaliacaoJSON{
					AlunoNumero: i + 1,
					ObjIndice:   objIdx,
					Estado:      e,
				})
			case "", "NAV":
				// vazio = NAV (não listado na saída)
			default:
				incons = append(incons, Inconsistencia{
					Tipo:     "celula_ambigua",
					Planilha: nomeAba,
					Celula:   fmt.Sprintf("R%dC%d", ri+1, colPrimAluno+i+1),
					Detalhe:  fmt.Sprintf("valor desconhecido obj %d aluno %d bim %d", objIdx+1, i+1, periodo),
					Valor:    e,
				})
			}
		}
	}
	fechar()
	return disciplinas, incons, nil
}

func linhaTemProf(row []string) bool {
	for _, c := range row {
		cu := strings.ToUpper(strings.TrimSpace(c))
		if strings.HasPrefix(cu, "PROF:") || strings.HasPrefix(cu, "PROF.") || cu == "PROF" {
			return true
		}
	}
	return false
}

func linhaTemAtingido(row []string) bool {
	for _, c := range row {
		cu := strings.ToUpper(strings.TrimSpace(c))
		if strings.Contains(cu, "ATINGIDO") {
			return true
		}
	}
	return false
}

func linhaCabecalhoRef(row []string) bool {
	for _, c := range row {
		cu := strings.ToUpper(strings.TrimSpace(c))
		if cu == "REF." || cu == "REF" || cu == "OBJETIVOS" || cu == "REFERÊNCIA" {
			return true
		}
	}
	return false
}

// buscarTituloPeriodo procura o nome da disciplina nas linhas anteriores à PROF:.
func buscarTituloPeriodo(rows [][]string, profIdx int) string {
	for i := profIdx - 1; i >= 0 && i >= profIdx-5; i-- {
		for _, c := range rows[i] {
			t := normalizarTexto(c)
			if areaDisciplina(t) != "" {
				return t
			}
		}
	}
	return ""
}

func areaDisciplina(nome string) string {
	area, ok := disciplinasArea[strings.ToLower(strings.TrimSpace(nome))]
	if ok {
		return area
	}
	return ""
}

func canonico(nome string) string {
	chave := strings.ToLower(strings.TrimSpace(nome))
	if c, ok := disciplinaCanonica[chave]; ok {
		return c
	}
	// Retornar com primeira letra maiúscula se não há mapeamento.
	return nome
}

// extrairLinhaObjetivo extrai ref, descrição e estados de alunos de uma linha.
// Estratégia: col B (idx 1) = ref, col C (idx 2) = descrição.
// Se col B tiver texto longo (>30), assume que é a descrição.
func extrairLinhaObjetivo(row []string, colPrim, nAlunos int) (ref, desc string, estados []string) {
	b := normalizarTexto(safeCell(row, 1)) // col B
	c := normalizarTexto(safeCell(row, 2)) // col C

	switch {
	case b == "" && c == "":
		return "", "", nil
	case c != "":
		ref = b
		desc = c
	case b != "" && len(b) > 30:
		// col B tem descrição longa; sem ref.
		desc = b
	case b != "":
		// col B parece ref curta; mas sem col C, linha incompleta.
		return "", "", nil
	}

	if desc == "" {
		return "", "", nil
	}

	estados = make([]string, nAlunos)
	for i := 0; i < nAlunos; i++ {
		estados[i] = safeCell(row, colPrim+i)
	}
	return ref, desc, estados
}

// extrairNotasPlanilha extrai os valores "% Atingido" da linha final de um bloco.
// Valores "0" ou "" em planilha com objetivo sem marcação correspondem a nota nula no sistema.
// O valor é guardado como string para preservar a precisão (ex.: "5.4545").
func extrairNotasPlanilha(row []string, colPrim, nAlunos int) []NotaPlanilhaJSON {
	var notas []NotaPlanilhaJSON
	for i := 0; i < nAlunos; i++ {
		val := strings.TrimSpace(safeCell(row, colPrim+i))
		if val == "" {
			continue
		}
		// Normalizar separador decimal (vírgula → ponto).
		val = strings.ReplaceAll(val, ",", ".")
		v := val
		notas = append(notas, NotaPlanilhaJSON{
			AlunoNumero: i + 1,
			Nota:        &v,
		})
	}
	return notas
}

// ─── Aba "Conteúdo Diário" ────────────────────────────────────────────────────

func lerConteudo(f *excelize.File) ([]ConteudoJSON, []Inconsistencia, error) {
	var rows [][]string
	var err error
	for _, nome := range []string{"Conteúdo Diário", "Conteudo Diario", "Conteúdo Diario"} {
		rows, err = f.GetRows(nome)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, nil, err
	}

	var incons []Inconsistencia
	var conteudos []ConteudoJSON

	for ri, row := range rows {
		if ri == 0 || len(row) < 3 {
			continue
		}
		dataStr := parsearDataChamada(strings.TrimSpace(safeCell(row, 0)))
		disc := normalizarTexto(safeCell(row, 1))
		desc := normalizarTexto(safeCell(row, 2))
		if dataStr == "" || desc == "" {
			continue
		}
		conteudos = append(conteudos, ConteudoJSON{
			Data:       dataStr,
			Disciplina: disc,
			Descricao:  desc,
		})
		_ = incons
	}
	return conteudos, incons, nil
}

// ─── Utilitários ─────────────────────────────────────────────────────────────

func safeCell(row []string, idx int) string {
	if idx >= len(row) {
		return ""
	}
	return row[idx]
}
