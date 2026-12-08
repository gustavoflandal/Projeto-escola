package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

// Prazos da parada ordenada (contrato M7b, 5.6), somados para caberem nos 25 s de desligamento.
// Motor.Encerrar pode passar até ~5 s do prazo recebido, então o pior caso é
// http + fila + 5 s de folga da fila + selador = 12 + 5 + 5 + 3 = 25 s.
const (
	prazoDesligamento = 25 * time.Second
	prazoHTTP         = 12 * time.Second
	prazoFila         = 5 * time.Second
	prazoSelador      = 3 * time.Second
)

// Códigos de saída de auditoria-verificar (contrato 7.4).
const (
	saidaIntegra  = 0
	saidaQuebrada = 1
	saidaErro     = 2
)

type erroSaida struct {
	codigo int
	err    error
}

func (e *erroSaida) Error() string { return e.err.Error() }
func (e *erroSaida) Unwrap() error { return e.err }

// verificarCadeias roda a verificação das cadeias pedidas e imprime o resultado, em texto ou JSON.
// Devolve o código de saída: 0 íntegra, 1 quebrada (ou segredo diferente), 2 erro.
func verificarCadeias(ctx context.Context, w io.Writer, segredo []byte, segredoDev bool, l dominio.LeitorCadeia, cadeias []dominio.Cadeia, emJSON bool) (int, error) {
	inicio := time.Now()
	res, err := auditoria.VerificarCadeias(ctx, segredo, l, inicio, cadeias...)
	if err != nil {
		return saidaErro, err
	}
	v := auditoria.NovaVerificacao(res, segredoDev, inicio, time.Since(inicio), auditoria.FilaEstado{})
	if emJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			return saidaErro, fmt.Errorf("escrever resultado: %w", err)
		}
	} else {
		escreverVerificacaoTexto(w, v)
	}
	if v.Quebrada() {
		return saidaQuebrada, nil
	}
	return saidaIntegra, nil
}

var rotuloSituacao = map[string]string{"integra": "ÍNTEGRA", "atencao": "ATENÇÃO", "quebrada": "QUEBRA ENCONTRADA"}

func escreverVerificacaoTexto(w io.Writer, v auditoria.Verificacao) {
	if v.SegredoDeDesenvolvimento {
		fmt.Fprintln(w, "AVISO: segredo de desenvolvimento em uso; a verificação não tem valor de prova.")
	}
	for _, c := range v.Cadeias {
		fmt.Fprintf(w, "Cadeia %s: %s\n", c.Cadeia, rotuloSituacao[c.Situacao])
		fmt.Fprintf(w, "  registros verificados: %d (sequência %d a %d)\n", c.Verificados, c.PrimeiraSequencia, c.UltimaSequencia)
		if c.Cabeca != nil {
			fmt.Fprintf(w, "  marca atual: nº %d · %s\n", c.Cabeca.Sequencia, c.Cabeca.ChaveResumo)
		}
		if c.Quebra != nil {
			fmt.Fprintf(w, "  íntegra até a sequência %d; primeira quebra: sequência %d (%s), registro %s\n",
				c.IntegraAte, c.Quebra.Sequencia, c.Quebra.Motivo, c.Quebra.RegistroID)
			for _, o := range c.Ocorrencias {
				fmt.Fprintf(w, "    - sequência %d: %s (registro %s)\n", o.Sequencia, o.Motivo, o.RegistroID)
			}
		}
		for _, k := range c.Cortes {
			fmt.Fprintf(w, "  corte de retenção %s: %d registros removidos\n", k.RegistroID, k.Quantidade)
		}
		if c.PendentesSelagem > 0 {
			fmt.Fprintf(w, "  pendentes de selagem: %d\n", c.PendentesSelagem)
		}
		if c.RegistrosNaParticaoPadrao > 0 {
			fmt.Fprintf(w, "  registros na partição padrão: %d\n", c.RegistrosNaParticaoPadrao)
		}
		if c.SegredoDiferente {
			fmt.Fprintln(w, "  o segredo informado não é o que selou esta cadeia")
		}
	}
}
