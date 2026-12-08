package auditoria

import (
	"context"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// Motivo é o código estável de uma quebra da cadeia (contrato 7.4).
type Motivo string

const (
	MotivoConteudoAlterado   Motivo = "CONTEUDO_ALTERADO"
	MotivoSequenciaAusente   Motivo = "SEQUENCIA_AUSENTE"
	MotivoSequenciaDuplicada Motivo = "SEQUENCIA_DUPLICADA"
	MotivoOrigemAusente      Motivo = "ORIGEM_AUSENTE"
	MotivoEloQuebrado        Motivo = "ELO_QUEBRADO"
	MotivoCabecaDivergente   Motivo = "CABECA_DIVERGENTE"
	MotivoLegadoDivergente   Motivo = "LEGADO_DIVERGENTE"
	MotivoGeneseInvalida     Motivo = "GENESE_INVALIDA"
)

// Situacao de uma cadeia na verificação.
type Situacao string

const (
	SituacaoIntegra     Situacao = "integra"
	SituacaoAtencao     Situacao = "atencao"
	SituacaoQuebrada    Situacao = "quebrada"
	maxOcorrencias               = 100
	limiteSelagemAtraso          = 5 * time.Minute
)

// Ocorrencia é uma quebra localizada. Sequencia é a posição esperada na cadeia (na remoção, a
// da sequência que falta); RegistroID é o registro em que a quebra foi percebida.
type Ocorrencia struct {
	Sequencia  int64
	RegistroID uuid.UUID
	OcorridoEm time.Time
	Motivo     Motivo
}

// CabecaResumo é a cabeça da cadeia como a tela a mostra (16 primeiros hexadecimais da chave).
type CabecaResumo struct {
	Sequencia   int64
	ChaveResumo string
}

// CorteAplicado é um corte de retenção íntegro, cujas faixas explicam buracos da cadeia de acesso.
type CorteAplicado struct {
	Sequencia  int64
	RegistroID uuid.UUID
	Faixas     []dominio.FaixaSequencia
}

// ResultadoCadeia é a resposta da verificação de uma cadeia (contrato 7.4 e 8.3).
type ResultadoCadeia struct {
	Cadeia            dominio.Cadeia
	Situacao          Situacao
	Verificados       int64
	PrimeiraSequencia int64
	UltimaSequencia   int64
	// IntegraAte é a última sequência sem quebra antes da primeira ocorrência (ou a última da cadeia).
	IntegraAte       int64
	Quebra           *Ocorrencia
	Ocorrencias      []Ocorrencia // no máximo 100
	TotalOcorrencias int
	Cortes           []CorteAplicado
	Cabeca           *CabecaResumo

	PendentesSelagem          int64
	PendenteMaisAntigo        *time.Time
	SelagemAtrasada           bool
	RegistrosNaParticaoPadrao int64
	// GeneseEm é o ocorrido_em da gênese (sequência 1), quando ela é íntegra no formato.
	GeneseEm *time.Time
	// SegredoDiferente: o id_segredo gravado na cabeça não é o do segredo usado na verificação.
	SegredoDiferente bool
}

// LeitorCadeia é o que a verificação precisa do repositório (definido no domínio).
type LeitorCadeia = dominio.LeitorCadeia

// faixaJSON é a forma gravada de uma faixa no valor_novo do registro de corte.
type faixaJSON struct {
	De         int64  `json:"de"`
	Ate        int64  `json:"ate"`
	Quantidade int64  `json:"quantidade"`
	ChaveFinal string `json:"chaveFinal"`
}

func faixasParaJSON(fs []dominio.FaixaSequencia) []faixaJSON {
	out := make([]faixaJSON, len(fs))
	for i, f := range fs {
		out[i] = faixaJSON{f.De, f.Ate, f.Quantidade, hex.EncodeToString(f.ChaveFinal)}
	}
	return out
}

// FaixasDoCorte lê as faixas do valor_novo de um registro de corte.
func FaixasDoCorte(valorNovo any) ([]dominio.FaixaSequencia, error) {
	raw, err := json.Marshal(valorNovo)
	if err != nil {
		return nil, fmt.Errorf("ler corte: %w", err)
	}
	var v struct {
		Faixas []faixaJSON `json:"faixas"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("ler faixas do corte: %w", err)
	}
	out := make([]dominio.FaixaSequencia, 0, len(v.Faixas))
	for _, f := range v.Faixas {
		k, err := hex.DecodeString(f.ChaveFinal)
		if err != nil || len(k) != tamanhoChave {
			return nil, fmt.Errorf("chave final inválida na faixa %d-%d", f.De, f.Ate)
		}
		out = append(out, dominio.FaixaSequencia{De: f.De, Ate: f.Ate, Quantidade: f.Quantidade, ChaveFinal: k})
	}
	return out, nil
}

// Verificar percorre a cadeia c, recalcula mac_origem e chave de cada registro e localiza as
// quebras (contrato 7.4). Recusa segredo com menos de 32 bytes.
func Verificar(ctx context.Context, segredo []byte, r LeitorCadeia, c dominio.Cadeia) (ResultadoCadeia, error) {
	return VerificarEm(ctx, segredo, r, c, time.Now())
}

// VerificarEm é Verificar com o relógio injetado (a selagem atrasada depende de "agora").
func VerificarEm(ctx context.Context, segredo []byte, r LeitorCadeia, c dominio.Cadeia, agora time.Time) (ResultadoCadeia, error) {
	res := ResultadoCadeia{Cadeia: c}
	if err := validarSegredo(segredo); err != nil {
		return res, fmt.Errorf("verificar cadeia: %w", err)
	}
	// Tudo é lido num único instantâneo (REPEATABLE READ): o selador gravando em paralelo não
	// produz quebra falsa entre o percurso, a cabeça e os cortes.
	if inst, ok := r.(dominio.LeitorInstantaneo); ok {
		var out ResultadoCadeia
		err := inst.EmInstantaneo(ctx, func(l dominio.LeitorCadeia) error {
			var err error
			out, err = verificarLido(ctx, segredo, l, c, agora)
			return err
		})
		return out, err
	}
	return verificarLido(ctx, segredo, r, c, agora)
}

func verificarLido(ctx context.Context, segredo []byte, r LeitorCadeia, c dominio.Cadeia, agora time.Time) (ResultadoCadeia, error) {
	res := ResultadoCadeia{Cadeia: c}
	var faixas []dominio.FaixaSequencia
	if c == dominio.CadeiaAcesso {
		cortes, err := cortesIntegros(ctx, segredo, r)
		if err != nil {
			return res, err
		}
		res.Cortes = cortes
		for _, ct := range cortes {
			faixas = append(faixas, ct.Faixas...)
		}
		faixas = fundirFaixas(faixas)
	}
	cab, err := r.LerCabeca(ctx, c)
	if err != nil {
		return res, fmt.Errorf("verificar cadeia: %w", err)
	}
	if cab != nil {
		res.SegredoDiferente = !hmac.Equal(cab.IDSegredo, IDSegredo(segredo))
		res.Cabeca = &CabecaResumo{Sequencia: cab.UltimaSequencia, ChaveResumo: resumoChave(cab.UltimaChave)}
	}

	var (
		anterior  int64
		chaveAnt  []byte
		ultimoID  uuid.UUID
		ultimoEm  time.Time
		ultimaSeq int64
		ultimaCh  []byte
	)
	registrar := func(reg dominio.RegistroSelado, seq int64, m Motivo) {
		o := Ocorrencia{Sequencia: seq, RegistroID: reg.ID, OcorridoEm: reg.OcorridoEm, Motivo: m}
		res.TotalOcorrencias++
		if res.Quebra == nil {
			res.Quebra = &o
		}
		if len(res.Ocorrencias) < maxOcorrencias {
			res.Ocorrencias = append(res.Ocorrencias, o)
		}
	}

	err = r.PercorrerCadeia(ctx, c, func(reg dominio.RegistroSelado) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		res.Verificados++
		if res.PrimeiraSequencia == 0 {
			res.PrimeiraSequencia = reg.Sequencia
		}
		esperada := anterior + 1
		if reg.Sequencia == 1 && reg.Acao == dominio.AcaoGenese {
			t := reg.OcorridoEm
			res.GeneseEm = &t
		}
		var motivo Motivo
		var seqOcorrencia int64
		marcar := func(m Motivo, seq int64) {
			if motivo == "" {
				motivo, seqOcorrencia = m, seq
			}
		}
		if reg.Sequencia == 1 && reg.Acao != dominio.AcaoGenese {
			marcar(MotivoGeneseInvalida, 1)
		}
		ancoraPerdida := false
		duplicada := false
		switch {
		case reg.Sequencia < esperada:
			marcar(MotivoSequenciaDuplicada, reg.Sequencia)
			duplicada = true
		case reg.Sequencia > esperada:
			if f := acharFaixa(faixas, esperada, reg.Sequencia-1); f != nil {
				chaveAnt = f.ChaveFinal
			} else {
				marcar(MotivoSequenciaAusente, esperada)
				ancoraPerdida = true
			}
		}
		if len(reg.MACOrigem) == 0 {
			marcar(MotivoOrigemAusente, reg.Sequencia)
		} else if calc, err := MACOrigem(segredo, reg.RegistroAuditoria); err != nil || !hmac.Equal(calc, reg.MACOrigem) {
			marcar(MotivoConteudoAlterado, reg.Sequencia)
		}
		if !duplicada && !ancoraPerdida {
			chave, err := ChaveEncadeada(segredo, c, reg.Sequencia, reg.MACOrigem, chaveAnt)
			if err != nil || !hmac.Equal(chave, reg.Chave) {
				marcar(MotivoEloQuebrado, reg.Sequencia)
			}
		}
		if motivo != "" {
			registrar(reg, seqOcorrencia, motivo)
		}
		if duplicada {
			return nil // não mexe na âncora: o registro legítimo da sequência já foi visto
		}
		// Reancora: a verificação continua a partir da chave gravada e localiza cada quebra.
		anterior, chaveAnt = reg.Sequencia, reg.Chave
		ultimoID, ultimoEm, ultimaSeq, ultimaCh = reg.ID, reg.OcorridoEm, reg.Sequencia, reg.Chave
		return nil
	})
	if err != nil {
		return res, fmt.Errorf("verificar cadeia %s: %w", c, err)
	}
	res.UltimaSequencia = ultimaSeq

	headQuebrada := false
	switch {
	case cab == nil && res.Verificados > 0:
		headQuebrada = true
		registrar(dominio.RegistroSelado{RegistroAuditoria: dominio.RegistroAuditoria{ID: ultimoID, OcorridoEm: ultimoEm}},
			ultimaSeq, MotivoCabecaDivergente)
	case cab != nil && cabecaCoberta(cab, faixas, ultimaSeq):
		// a cauda foi removida por um corte de retenção íntegro: a cabeça aponta para o fim da faixa
	case cab != nil && (cab.UltimaSequencia != ultimaSeq || !hmac.Equal(cab.UltimaChave, ultimaCh)):
		headQuebrada = true
		registrar(dominio.RegistroSelado{RegistroAuditoria: dominio.RegistroAuditoria{ID: ultimoID, OcorridoEm: ultimoEm}},
			cab.UltimaSequencia, MotivoCabecaDivergente)
	case cab == nil && res.Verificados == 0:
		// Sem cabeça e sem registro selado: só é a cadeia nova (gênese ainda pendente de selagem)
		// se a gênese existir. Sem gênese e sem cabeça, a trilha foi esvaziada (re-Minor 3).
		g, err := r.LerGenese(ctx, c)
		if err != nil {
			return res, fmt.Errorf("verificar cadeia: %w", err)
		}
		if g == nil {
			registrar(dominio.RegistroSelado{}, 0, MotivoGeneseInvalida)
		}
	}
	if c == dominio.CadeiaPermanente {
		if err := conferirLegado(ctx, r, c, cab, registrar); err != nil {
			return res, err
		}
	}
	switch {
	case res.Quebra == nil:
		res.IntegraAte = ultimaSeq
	case res.Quebra.Motivo == MotivoCabecaDivergente && headQuebrada && res.TotalOcorrencias == 1:
		res.IntegraAte = ultimaSeq
	default:
		res.IntegraAte = max(res.Quebra.Sequencia-1, 0)
	}

	res.PendentesSelagem, res.PendenteMaisAntigo, err = r.ContarPendentes(ctx, c)
	if err != nil {
		return res, fmt.Errorf("verificar cadeia: %w", err)
	}
	res.SelagemAtrasada = res.PendenteMaisAntigo != nil && agora.Sub(*res.PendenteMaisAntigo) > limiteSelagemAtraso
	res.RegistrosNaParticaoPadrao, err = r.ContarNaParticaoPadrao(ctx, c)
	if err != nil {
		return res, fmt.Errorf("verificar cadeia: %w", err)
	}

	switch {
	case res.TotalOcorrencias > 0 || res.SegredoDiferente:
		res.Situacao = SituacaoQuebrada
	case res.SelagemAtrasada || res.RegistrosNaParticaoPadrao > 0:
		res.Situacao = SituacaoAtencao
	default:
		res.Situacao = SituacaoIntegra
	}
	return res, nil
}

func acharFaixa(fs []dominio.FaixaSequencia, de, ate int64) *dominio.FaixaSequencia {
	for i := range fs {
		if fs[i].De == de && fs[i].Ate == ate {
			return &fs[i]
		}
	}
	return nil
}

// cortesIntegros devolve os cortes da cadeia permanente cuja assinatura de origem confere. Só
// as faixas deles justificam buracos na cadeia de acesso.
func cortesIntegros(ctx context.Context, segredo []byte, r LeitorCadeia) ([]CorteAplicado, error) {
	regs, err := r.ListarCortes(ctx)
	if err != nil {
		return nil, fmt.Errorf("verificar cortes: %w", err)
	}
	var out []CorteAplicado
	for _, reg := range regs {
		calc, err := MACOrigem(segredo, reg.RegistroAuditoria)
		if err != nil || len(reg.MACOrigem) == 0 || !hmac.Equal(calc, reg.MACOrigem) {
			continue
		}
		fs, err := FaixasDoCorte(reg.ValorNovo)
		if err != nil {
			continue
		}
		out = append(out, CorteAplicado{Sequencia: reg.Sequencia, RegistroID: reg.ID, Faixas: fs})
	}
	return out, nil
}

// cabecaCoberta é verdadeira quando os registros depois do último que restou foram retirados
// por um corte íntegro (faixa [ultimaSeq+1, cabeça]) e a chave da cabeça é a final da faixa.
func cabecaCoberta(cab *dominio.CabecaCadeia, faixas []dominio.FaixaSequencia, ultimaSeq int64) bool {
	if cab.UltimaSequencia <= ultimaSeq {
		return false
	}
	f := acharFaixa(faixas, ultimaSeq+1, cab.UltimaSequencia)
	return f != nil && hmac.Equal(f.ChaveFinal, cab.UltimaChave)
}

// fundirFaixas ordena as faixas de todos os cortes íntegros por De e funde as adjacentes
// (Ate+1 == De), mantendo a ChaveFinal da última: cortes em execuções separadas, em meses
// consecutivos, descrevem juntos uma única lacuna da cadeia.
func fundirFaixas(fs []dominio.FaixaSequencia) []dominio.FaixaSequencia {
	if len(fs) == 0 {
		return nil
	}
	ord := append([]dominio.FaixaSequencia(nil), fs...)
	sort.Slice(ord, func(i, j int) bool { return ord[i].De < ord[j].De })
	out := []dominio.FaixaSequencia{ord[0]}
	for _, f := range ord[1:] {
		ult := &out[len(out)-1]
		if ult.Ate+1 == f.De {
			ult.Ate, ult.Quantidade, ult.ChaveFinal = f.Ate, ult.Quantidade+f.Quantidade, f.ChaveFinal
			continue
		}
		out = append(out, f)
	}
	return out
}

// conferirLegado confere o resumo dos registros legados enquanto a fase do legado não foi
// concluída, isto é, enquanto a cadeia não tem cabeça ou a cabeça ainda não passou da gênese
// mais os N legados (mesma condição do selador, que se recusa a selar se o resumo diverge). Um
// erro ao ler a declaração da gênese vira LEGADO_DIVERGENTE: nunca passa em silêncio.
func conferirLegado(ctx context.Context, r LeitorCadeia, c dominio.Cadeia, cab *dominio.CabecaCadeia,
	registrar func(dominio.RegistroSelado, int64, Motivo)) error {
	g, err := r.LerGenese(ctx, c)
	if err != nil {
		return fmt.Errorf("verificar legado: %w", err)
	}
	if g == nil {
		return nil
	}
	qtd, resumo, tem, err := legadoDaGenese(g)
	if err != nil {
		registrar(*g, 0, MotivoLegadoDivergente)
		return nil
	}
	if !tem {
		return nil
	}
	if cab != nil && cab.UltimaSequencia >= 1+qtd {
		return nil // fase do legado concluída
	}
	n, rec, err := r.ResumoLegado(ctx)
	if err != nil {
		return fmt.Errorf("verificar legado: %w", err)
	}
	if n != qtd || rec != resumo {
		registrar(*g, 0, MotivoLegadoDivergente)
	}
	return nil
}
