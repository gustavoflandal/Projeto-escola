package repositorio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/dominio"
)

// colunasInsercao são as colunas gravadas na inserção (a selagem preenche as demais depois).
var colunasInsercao = []string{"id", "cadeia", "ocorrido_em", "usuario_id", "dispositivo", "ip", "navegador",
	"tela", "acao", "entidade", "entidade_id", "alunos_ids", "valor_anterior", "valor_novo", "mac_origem"}

// listaColunas é colunasInsercao em texto, para o INSERT ... SELECT do lote (constante do código,
// sem valor externo).
var listaColunas = strings.Join(colunasInsercao, ", ")

// RegistrarAuditoria insere uma linha na trilha (somente inserção, ADR-0005).
// Deve ser chamada dentro da mesma transação da alteração auditada. O registro chega já
// preparado pelo motor (id, cadeia, hora, origem e mac_origem); os valores padrão abaixo só
// servem a quem grava sem motor (mac_origem nulo).
func (r *Repos) RegistrarAuditoria(ctx context.Context, reg dominio.RegistroAuditoria) error {
	valores, err := valoresInsercao(reg)
	if err != nil {
		return err
	}
	_, err = r.ex.Exec(ctx,
		`INSERT INTO auditoria (id, cadeia, ocorrido_em, usuario_id, dispositivo, ip, navegador, tela,
		                        acao, entidade, entidade_id, alunos_ids, valor_anterior, valor_novo, mac_origem)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`, valores...)
	if err != nil {
		return fmt.Errorf("registrar auditoria: %w", err)
	}
	return nil
}

// copiador é satisfeito pelo pool e pela transação do pgx.
type copiador interface {
	CopyFrom(ctx context.Context, tabela pgx.Identifier, colunas []string, fonte pgx.CopyFromSource) (int64, error)
}

// InserirAuditoriaLote insere vários registros por COPY (caminho da fila, contrato 5.5).
// Tudo ou nada: se um registro for recusado, nenhum entra. É idempotente: o COPY vai para uma
// tabela temporária e o INSERT ignora quem já existe (mesmo cadeia, ocorrido_em e id). Assim, o
// reenvio de um lote cuja confirmação ficou ambígua (a conexão caiu depois do COMMIT) não falha
// por chave duplicada, não duplica e não perde o lote.
func (r *Repos) InserirAuditoriaLote(ctx context.Context, regs []dominio.RegistroAuditoria) error {
	if len(regs) == 0 {
		return nil
	}
	linhas := make([][]any, 0, len(regs))
	for _, reg := range regs {
		v, err := valoresInsercao(reg)
		if err != nil {
			return err
		}
		linhas = append(linhas, v)
	}
	// Nome único por chamada (só hexadecimal gerado aqui, sem valor externo): a função também
	// pode rodar dentro de uma transação já aberta (savepoint) sem colidir com outro lote.
	tmp := "auditoria_lote_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	return r.emTx(ctx, func(t *Repos) error {
		cp, ok := t.ex.(copiador)
		if !ok {
			return errors.New("inserir lote de auditoria: executor sem suporte a COPY")
		}
		// A tabela temporária nasce das mesmas colunas e some no COMMIT. Sem restrições: quem
		// decide sobre duplicidade é o INSERT ... ON CONFLICT DO NOTHING na tabela real.
		if _, err := t.ex.Exec(ctx,
			`CREATE TEMP TABLE `+tmp+` (LIKE auditoria) ON COMMIT DROP`); err != nil {
			return fmt.Errorf("inserir lote de auditoria: tabela temporária: %w", err)
		}
		n, err := cp.CopyFrom(ctx, pgx.Identifier{tmp}, colunasInsercao, pgx.CopyFromRows(linhas))
		if err != nil {
			return fmt.Errorf("inserir lote de auditoria: %w", err)
		}
		if int(n) != len(regs) {
			return fmt.Errorf("inserir lote de auditoria: %d de %d linhas copiadas", n, len(regs))
		}
		// DISTINCT ON: o mesmo registro duas vezes no próprio lote também não falha.
		_, err = t.ex.Exec(ctx, `INSERT INTO auditoria (`+listaColunas+`)
			SELECT DISTINCT ON (cadeia, ocorrido_em, id) `+listaColunas+` FROM `+tmp+`
			ORDER BY cadeia, ocorrido_em, id
			ON CONFLICT DO NOTHING`)
		if err != nil {
			return fmt.Errorf("inserir lote de auditoria: %w", err)
		}
		return nil
	})
}

// valoresInsercao devolve os 15 valores de colunasInsercao, na ordem.
func valoresInsercao(reg dominio.RegistroAuditoria) ([]any, error) {
	anterior, err := jsonOuNulo(reg.ValorAnterior)
	if err != nil {
		return nil, err
	}
	novo, err := jsonOuNulo(reg.ValorNovo)
	if err != nil {
		return nil, err
	}
	id := reg.ID
	if id == uuid.Nil {
		id = uuid.New()
	}
	cadeia := reg.Cadeia
	if cadeia == "" {
		cadeia = dominio.CadeiaPermanente
	}
	ocorrido := reg.OcorridoEm
	if ocorrido.IsZero() {
		ocorrido = time.Now()
	}
	ocorrido = ocorrido.UTC().Truncate(time.Microsecond)
	tela := reg.Tela
	if tela == "" {
		tela = "sistema"
	}
	var alunos []uuid.UUID
	if len(reg.AlunosIDs) > 0 {
		alunos = reg.AlunosIDs
	}
	var mac []byte
	if len(reg.MACOrigem) > 0 {
		mac = reg.MACOrigem
	}
	return []any{id, string(cadeia), ocorrido, reg.UsuarioID, reg.Dispositivo, ipOuNulo(reg.IP),
		textoOuNulo(reg.Navegador), tela, string(reg.Acao), textoOuNulo(reg.Entidade), reg.EntidadeID,
		alunos, anterior, novo, mac}, nil
}

func textoOuNulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// jsonOuNulo serializa v para jsonb. Grava SQL NULL quando o JSON do valor é null, inclusive
// nil com tipo ((*T)(nil), mapa nil, json.RawMessage(nil)): o MAC trata os dois como campo vazio.
func jsonOuNulo(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("serializar auditoria: %w", err)
	}
	if string(b) == "null" {
		return nil, nil
	}
	return b, nil
}

// ipDeInet converte o inet lido do banco no texto exato que foi assinado: Addr(), nunca
// Prefix.String(), que acrescenta /32 ou /128.
func ipDeInet(p *netip.Prefix) string {
	if p == nil {
		return ""
	}
	return p.Addr().String()
}
