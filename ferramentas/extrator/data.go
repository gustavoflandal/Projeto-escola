package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// epoch é a data zero do Excel: 1899-12-30 (CT-40).
// Serial 46063 = 1899-12-30 + 46063 dias = 2026-02-10.
var epoch = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

// SerialParaData converte um número serial do Excel para time.Time.
// Fórmula: epoch + serial dias (CT-40).
//
// Exemplos canônicos:
//   - 46063 → 2026-02-10
//   - 46161 → 2026-05-19
//   - 46366 → 2026-12-10
func SerialParaData(serial int) time.Time {
	return epoch.AddDate(0, 0, serial)
}

// ParseSerial tenta interpretar uma string como serial Excel.
// Retorna false se a string não for um inteiro ou estiver fora do intervalo
// razoável para datas entre 2000 e 2060 (seriais 36526–43831 ≤ n ≤ 73050).
func ParseSerial(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		// Pode ser um float como "46063.0"; tenta truncar.
		f, ferr := strconv.ParseFloat(s, 64)
		if ferr != nil {
			return time.Time{}, false
		}
		n = int(f)
	}
	// Intervalo 2000-01-01 a 2060-12-31.
	if n < 36526 || n > 73050 {
		return time.Time{}, false
	}
	return SerialParaData(n), true
}

// FormatarData formata time.Time como "AAAA-MM-DD".
func FormatarData(t time.Time) string {
	return t.Format("2006-01-02")
}

// ParseData interpreta uma string "AAAA-MM-DD" em time.Time.
func ParseData(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("data inválida %q: %w", s, err)
	}
	return t, nil
}

// PeriodoPorData deriva o número do período (1-4) a partir dos intervalos
// calculados pela lista de datas. O período é detectado por ranking crescente
// de data: a lista é dividida em 4 grupos usando os gaps naturais.
//
// Recebe a lista completa de datas ordenadas e as fronteiras de cada período.
func PeriodoPorData(t time.Time, fronteiras [4][2]time.Time) int {
	for i, f := range fronteiras {
		if !t.Before(f[0]) && !t.After(f[1]) {
			return i + 1
		}
	}
	return 0 // data fora de todos os períodos
}

// DeriveFronteiras calcula os intervalos [inicio, fim] dos 4 períodos a partir
// de uma lista de datas ordenadas. Os períodos são separados por lacunas:
// o maior gap entre datas consecutivas separa os períodos.
//
// Retorna quatro pares [inicio, fim], um por período.
func DeriveFronteiras(datas []time.Time) ([4][2]time.Time, error) {
	if len(datas) < 4 {
		return [4][2]time.Time{}, fmt.Errorf("número de datas insuficiente para 4 bimestres: %d", len(datas))
	}

	// Encontrar os 3 maiores gaps para separar 4 períodos.
	type gap struct {
		idx     int
		tamanho time.Duration
	}
	var gaps []gap
	for i := 1; i < len(datas); i++ {
		g := datas[i].Sub(datas[i-1])
		gaps = append(gaps, gap{idx: i, tamanho: g})
	}

	// Selecionar os 3 maiores gaps (separadores de período).
	// Ordenar por tamanho decrescente.
	for i := 0; i < 3; i++ {
		maxJ := i
		for j := i + 1; j < len(gaps); j++ {
			if gaps[j].tamanho > gaps[maxJ].tamanho {
				maxJ = j
			}
		}
		gaps[i], gaps[maxJ] = gaps[maxJ], gaps[i]
	}
	separadores := []int{gaps[0].idx, gaps[1].idx, gaps[2].idx}
	// Ordenar os separadores por posição.
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if separadores[j] < separadores[i] {
				separadores[i], separadores[j] = separadores[j], separadores[i]
			}
		}
	}

	s0, s1, s2 := separadores[0], separadores[1], separadores[2]
	var f [4][2]time.Time
	f[0] = [2]time.Time{datas[0], datas[s0-1]}
	f[1] = [2]time.Time{datas[s0], datas[s1-1]}
	f[2] = [2]time.Time{datas[s1], datas[s2-1]}
	f[3] = [2]time.Time{datas[s2], datas[len(datas)-1]}
	return f, nil
}

// normalizarMarcacao remove espaços e converte para maiúsculas.
// Exemplos: " a " → "A", " na " → "NA", "p" → "P".
func normalizarMarcacao(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

// normalizarTexto remove espaços extras e converte para forma canônica.
func normalizarTexto(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}
