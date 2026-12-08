package auditoria

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// FaixaJSON é uma faixa de sequências removida por um corte de retenção.
type FaixaJSON struct {
	De         int64 `json:"de"`
	Ate        int64 `json:"ate"`
	Quantidade int64 `json:"quantidade"`
}

// CorteJSON é um corte de retenção íntegro que explica um buraco da cadeia de acesso.
type CorteJSON struct {
	RegistroID uuid.UUID   `json:"registroId"`
	Sequencia  int64       `json:"sequencia"`
	Faixas     []FaixaJSON `json:"faixas"`
	Quantidade int64       `json:"quantidade"`
}

// OcorrenciaJSON é uma quebra localizada na cadeia.
type OcorrenciaJSON struct {
	Sequencia  int64     `json:"sequencia"`
	RegistroID uuid.UUID `json:"registroId"`
	OcorridoEm time.Time `json:"ocorridoEm"`
	Motivo     string    `json:"motivo"`
}

// CabecaJSON é a marca atual da cadeia, para a escola anotar.
type CabecaJSON struct {
	Sequencia   int64  `json:"sequencia"`
	ChaveResumo string `json:"chaveResumo"`
}

// CadeiaVerificada é o resultado de uma cadeia (contrato 8.3).
type CadeiaVerificada struct {
	Cadeia                    string           `json:"cadeia"`
	Situacao                  string           `json:"situacao"`
	Verificados               int64            `json:"verificados"`
	PrimeiraSequencia         int64            `json:"primeiraSequencia"`
	UltimaSequencia           int64            `json:"ultimaSequencia"`
	IntegraAte                int64            `json:"integraAte"`
	Quebra                    *OcorrenciaJSON  `json:"quebra"`
	Ocorrencias               []OcorrenciaJSON `json:"ocorrencias"`
	TotalOcorrencias          int              `json:"totalOcorrencias"`
	Cortes                    []CorteJSON      `json:"cortes"`
	Cabeca                    *CabecaJSON      `json:"cabeca"`
	PendentesSelagem          int64            `json:"pendentesSelagem"`
	PendenteMaisAntigo        *time.Time       `json:"pendenteMaisAntigo"`
	SelagemAtrasada           bool             `json:"selagemAtrasada"`
	RegistrosNaParticaoPadrao int64            `json:"registrosNaParticaoPadrao"`
	SegredoDiferente          bool             `json:"segredoDiferente"`
}

// FilaEstado é o estado da fila de captura de acesso.
type FilaEstado struct {
	Pendentes               int64 `json:"pendentes"`
	DescartadosDesdePartida int64 `json:"descartadosDesdePartida"`
}

// Verificacao é a resposta de GET /auditoria/verificacao e do subcomando de linha de comando.
type Verificacao struct {
	VerificadaEm             time.Time          `json:"verificadaEm"`
	DuracaoMs                int64              `json:"duracaoMs"`
	SegredoDeDesenvolvimento bool               `json:"segredoDeDesenvolvimento"`
	Cadeias                  []CadeiaVerificada `json:"cadeias"`
	Fila                     FilaEstado         `json:"fila"`
}

// Quebrada informa se alguma cadeia tem quebra (código de saída 1 do subcomando).
func (v Verificacao) Quebrada() bool {
	for _, c := range v.Cadeias {
		if c.Situacao == string(SituacaoQuebrada) {
			return true
		}
	}
	return false
}

// VerificarCadeias verifica as cadeias pedidas, a permanente sempre antes da de acesso (ela
// autentica os cortes da outra). Serve ao serviço e ao subcomando auditoria-verificar.
func VerificarCadeias(ctx context.Context, segredo []byte, l dominio.LeitorCadeia, agora time.Time, cadeias ...dominio.Cadeia) ([]ResultadoCadeia, error) {
	ordem := []dominio.Cadeia{}
	for _, c := range []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso} {
		for _, p := range cadeias {
			if p == c {
				ordem = append(ordem, c)
				break
			}
		}
	}
	out := make([]ResultadoCadeia, 0, len(ordem))
	for _, c := range ordem {
		r, err := VerificarEm(ctx, segredo, l, c, agora)
		if err != nil {
			return nil, fmt.Errorf("verificar cadeia %s: %w", c, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// NovaVerificacao monta a resposta pública a partir dos resultados. O segredo de desenvolvimento
// rebaixa "íntegra" para "atenção": a verificação não tem valor de prova (contrato 7.4).
func NovaVerificacao(res []ResultadoCadeia, segredoDev bool, em time.Time, duracao time.Duration, fila FilaEstado) Verificacao {
	v := Verificacao{VerificadaEm: em.UTC(), DuracaoMs: duracao.Milliseconds(), SegredoDeDesenvolvimento: segredoDev,
		Cadeias: make([]CadeiaVerificada, 0, len(res)), Fila: fila}
	for _, r := range res {
		c := CadeiaVerificada{
			Cadeia: string(r.Cadeia), Situacao: string(r.Situacao), Verificados: r.Verificados,
			PrimeiraSequencia: r.PrimeiraSequencia, UltimaSequencia: r.UltimaSequencia, IntegraAte: r.IntegraAte,
			TotalOcorrencias: r.TotalOcorrencias, PendentesSelagem: r.PendentesSelagem,
			PendenteMaisAntigo: r.PendenteMaisAntigo, SelagemAtrasada: r.SelagemAtrasada,
			RegistrosNaParticaoPadrao: r.RegistrosNaParticaoPadrao, SegredoDiferente: r.SegredoDiferente,
			Ocorrencias: make([]OcorrenciaJSON, 0, len(r.Ocorrencias)), Cortes: make([]CorteJSON, 0, len(r.Cortes)),
		}
		if segredoDev && r.Situacao == SituacaoIntegra {
			c.Situacao = string(SituacaoAtencao)
		}
		if r.Quebra != nil {
			q := paraOcorrencia(*r.Quebra)
			c.Quebra = &q
		}
		for _, o := range r.Ocorrencias {
			c.Ocorrencias = append(c.Ocorrencias, paraOcorrencia(o))
		}
		for _, k := range r.Cortes {
			cj := CorteJSON{RegistroID: k.RegistroID, Sequencia: k.Sequencia, Faixas: make([]FaixaJSON, 0, len(k.Faixas))}
			for _, f := range k.Faixas {
				cj.Faixas = append(cj.Faixas, FaixaJSON{De: f.De, Ate: f.Ate, Quantidade: f.Quantidade})
				cj.Quantidade += f.Quantidade
			}
			c.Cortes = append(c.Cortes, cj)
		}
		if r.Cabeca != nil {
			c.Cabeca = &CabecaJSON{Sequencia: r.Cabeca.Sequencia, ChaveResumo: r.Cabeca.ChaveResumo}
		}
		v.Cadeias = append(v.Cadeias, c)
	}
	return v
}

func paraOcorrencia(o Ocorrencia) OcorrenciaJSON {
	return OcorrenciaJSON{Sequencia: o.Sequencia, RegistroID: o.RegistroID, OcorridoEm: o.OcorridoEm.UTC(), Motivo: string(o.Motivo)}
}

// VerificarIntegridade confere as cadeias (ou só a pedida) e grava o acesso obrigatório com o
// resultado resumido. Uma verificação de cada vez no processo (409). Se o registro de acesso
// falhar, nenhum dado é devolvido (falha fechada).
func (s *Servico) VerificarIntegridade(ctx context.Context, ator dominio.Ator, cadeia string) (Verificacao, error) {
	if err := exigirLeitura(ator); err != nil {
		return Verificacao{}, err
	}
	cadeias := []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso}
	switch dominio.Cadeia(cadeia) {
	case "":
	case dominio.CadeiaPermanente, dominio.CadeiaAcesso:
		cadeias = []dominio.Cadeia{dominio.Cadeia(cadeia)}
	default:
		return Verificacao{}, errFiltro.ComCampo("cadeia", "Use permanente ou acesso.")
	}
	if !s.verificando.CompareAndSwap(false, true) {
		return Verificacao{}, errEmAndamento
	}
	defer s.verificando.Store(false)

	inicio := s.relogio()
	res, errVer := VerificarCadeias(ctx, s.segredo, s.arm.Dados(), inicio, cadeias...)
	duracao := s.relogio().Sub(inicio)
	pendentes, descartados := s.motor.Estado()
	v := NovaVerificacao(res, string(s.segredo) == SegredoDesenvolvimento, inicio, duracao,
		FilaEstado{Pendentes: pendentes, DescartadosDesdePartida: descartados})

	resumo := map[string]any{}
	for _, c := range v.Cadeias {
		item := map[string]any{"situacao": c.Situacao}
		if c.Quebra != nil {
			item["quebraSequencia"] = c.Quebra.Sequencia
			item["motivo"] = c.Quebra.Motivo
		}
		resumo[c.Cadeia] = item
	}
	if errVer != nil {
		resumo["erro"] = true
	}
	if err := s.acessar(ctx, ator, TelaVerificacao, "auditoria", uuid.Nil, map[string]any{"resultado": resumo}); err != nil {
		return Verificacao{}, err
	}
	if errVer != nil {
		return Verificacao{}, errVer
	}
	return v, nil
}
