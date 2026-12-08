// Package main implementa o extrator de planilha de 2026 para o Alcance.
// Subcomandos: ler, anonimizar, carregar, conferir.
// Documentação: docs/arquitetura/marcos/m6-migracao-aceite.md
package main

// CargaJSON é o documento intermediário gerado pelo subcomando `ler`.
// Contém toda a informação mapeada da planilha, sem referências a UUIDs do
// banco. O subcomando `carregar` usa esse documento para popular o banco.
// Arquivos reais (com nomes) não entram no Git; use `anonimizar` para gerar
// a versão pública (A01…A12).
type CargaJSON struct {
	Escola      EscolaJSON       `json:"escola"`
	Turma       TurmaJSON        `json:"turma"`
	Alunos      []AlunoJSON      `json:"alunos"`
	DiasLetivos []DiaLetivoJSON  `json:"diasLetivos"`
	Chamadas    []ChamadaJSON    `json:"chamadas"`
	Disciplinas []DisciplinaJSON `json:"disciplinas"`
	Conteudos   []ConteudoJSON   `json:"conteudos"`
}

// EscolaJSON identifica a escola e o ano letivo.
type EscolaJSON struct {
	Nome      string `json:"nome"`
	AnoLetivo int    `json:"anoLetivo"`
}

// TurmaJSON identifica a turma.
type TurmaJSON struct {
	Nome  string `json:"nome"`
	Turno string `json:"turno"` // ex.: "manhã"
}

// AlunoJSON é um aluno da turma, identificado pelo número de chamada.
type AlunoJSON struct {
	Numero int    `json:"numero"`
	Nome   string `json:"nome"`
}

// DiaLetivoJSON é uma data do calendário escolar.
type DiaLetivoJSON struct {
	Data        string `json:"data"`    // AAAA-MM-DD
	Periodo     int    `json:"periodo"` // 1 a 4
	SemRegistro bool   `json:"semRegistro"`
}

// ChamadaJSON é uma marcação de presença ou falta.
type ChamadaJSON struct {
	Data        string `json:"data"`        // AAAA-MM-DD
	AlunoNumero int    `json:"alunoNumero"` // número de chamada do aluno
	Estado      string `json:"estado"`      // "P" ou "F"
}

// DisciplinaJSON é um bloco de disciplina dentro de um período.
// Cada combinação (nome, período) é única e corresponde a um bloco da planilha.
type DisciplinaJSON struct {
	Nome          string             `json:"nome"`
	Area          string             `json:"area"`
	Periodo       int                `json:"periodo"`
	Objetivos     []ObjetivoJSON     `json:"objetivos"`
	Avaliacoes    []AvaliacaoJSON    `json:"avaliacoes"`
	NotasPlanilha []NotaPlanilhaJSON `json:"notasPlanilha,omitempty"`
}

// ObjetivoJSON é um objetivo de aprendizagem do bloco.
type ObjetivoJSON struct {
	Ref       string `json:"ref"` // referência opcional (ex.: "LP1")
	Descricao string `json:"descricao"`
}

// AvaliacaoJSON é o estado de um objetivo para um aluno.
// Células vazias na planilha tornam-se NAV; não são listadas aqui (ausência = NAV).
type AvaliacaoJSON struct {
	AlunoNumero int    `json:"alunoNumero"`
	ObjIndice   int    `json:"objIndice"` // índice 0-based no slice Objetivos
	Estado      string `json:"estado"`    // "A", "NA" ou "NAV"
}

// NotaPlanilhaJSON é o valor da linha "% Atingido" da planilha para um aluno.
// Nota nil indica que a planilha exibia zero (ausência total de marcação).
// Esses valores são o gabarito da conferência (CT-41 e CT-42).
type NotaPlanilhaJSON struct {
	AlunoNumero int     `json:"alunoNumero"`
	Nota        *string `json:"nota"` // ex.: "5.4545"; nil quando a planilha mostra 0
}

// ConteudoJSON é uma entrada do diário de conteúdo.
type ConteudoJSON struct {
	Data       string `json:"data"`       // AAAA-MM-DD
	Disciplina string `json:"disciplina"` // nome da disciplina
	Descricao  string `json:"descricao"`
}

// Inconsistencia descreve uma célula ambígua ou situação anômala detectada em `ler`.
type Inconsistencia struct {
	Tipo     string // ex.: "celula_ambigua", "aluno_sem_marcacao", "data_fora_periodo"
	Planilha string // aba ou trecho da planilha
	Celula   string // referência de célula, quando aplicável
	Detalhe  string // descrição livre, sem dados pessoais
	Valor    string // valor original (normalizado para maiúsculas)
}
