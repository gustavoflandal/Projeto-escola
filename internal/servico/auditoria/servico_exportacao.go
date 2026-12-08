package auditoria

import (
	"context"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// bomUTF8 faz o Excel em português abrir o CSV como UTF-8.
const bomUTF8 = "\xEF\xBB\xBF"

// marcaConfidencial é a primeira linha da exportação (regra 12 do CLAUDE.md, contrato 8.5).
func marcaConfidencial(nome, quando string) string {
	return "CONFIDENCIAL — contém referências a alunos menores (LGPD). Gerado por " + nome + " em " + quando +
		". Uso restrito à escola."
}

// celulaSegura impede injeção de fórmula em planilhas: o navegador e outros campos vêm de fora.
func celulaSegura(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func textoUUID(u *uuid.UUID) string {
	if u == nil {
		return ""
	}
	return u.String()
}

// Exportar grava a exportação obrigatória ANTES do primeiro byte (caminho S: se falhar, nada é
// entregue) e então transmite o CSV. iniciar é chamado depois do registro, com o nome sugerido do
// arquivo, e devolve o destino (o transporte escreve os cabeçalhos HTTP ali). Limite de 50.000
// linhas (422).
func (s *Servico) Exportar(ctx context.Context, ator dominio.Ator, f Filtro, iniciar func(nomeArquivo string) (io.Writer, error)) error {
	if err := exigirLeitura(ator); err != nil {
		return err
	}
	f.Pagina, f.TamanhoPagina = 1, 1
	r, err := s.resolver(f)
	if err != nil {
		return err
	}
	d := s.arm.Dados()
	_, total, err := d.ListarAuditoria(ctx, r.f, 1, 1)
	if err != nil {
		return fmt.Errorf("contar exportação da auditoria: %w", err)
	}
	if total > limiteExportacao {
		return errExportacaoGrande
	}
	u, _, err := d.UsuarioPorID(ctx, ator.UsuarioID)
	if err != nil {
		return fmt.Errorf("ler usuário da exportação: %w", err)
	}

	reg := ator.NovoRegistro("auditoria", uuid.Nil, dominio.AcaoExportacao, nil,
		map[string]any{"filtros": r.paraLog, "linhas": total})
	reg.Tela = TelaConsulta
	if err := s.motor.GravarSincrono(ctx, reg); err != nil {
		return fmt.Errorf("registrar exportação da auditoria: %w", err)
	}

	nome := "auditoria-" + r.de.String() + "-a-" + r.ate.String() + ".csv"
	w, err := iniciar(nome)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(w, bomUTF8); err != nil {
		return fmt.Errorf("escrever exportação: %w", err)
	}
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	quando := s.relogio().In(dominio.FusoEscola).Format("02/01/2006 15:04")
	if err := cw.Write([]string{marcaConfidencial(u.Nome, quando)}); err != nil {
		return fmt.Errorf("escrever exportação: %w", err)
	}
	if err := cw.Write([]string{"ocorrido_em", "usuario", "tela", "acao", "entidade", "entidade_id", "alunos_ids",
		"dispositivo", "ip", "navegador", "cadeia", "sequencia", "chave", "valor_anterior", "valor_novo"}); err != nil {
		return fmt.Errorf("escrever exportação: %w", err)
	}
	err = d.ExportarAuditoria(ctx, r.f, func(l dominio.LinhaAuditoria) error {
		alunos := make([]string, len(l.AlunosIDs))
		for i, a := range l.AlunosIDs {
			alunos[i] = a.String()
		}
		seq, chave := "", ""
		if l.Sequencia != nil {
			seq = strconv.FormatInt(*l.Sequencia, 10)
		}
		if l.Chave != nil {
			chave = hex.EncodeToString(l.Chave)
		}
		return cw.Write([]string{
			l.OcorridoEm.UTC().Format("2006-01-02T15:04:05.000000Z"), celulaSegura(l.UsuarioNome), l.Tela, string(l.Acao),
			celulaSegura(l.Entidade), textoUUID(l.EntidadeID), strings.Join(alunos, ","), textoUUID(l.Dispositivo),
			l.IP, celulaSegura(l.Navegador), string(l.Cadeia), seq, chave,
			celulaSegura(string(l.ValorAnterior)), celulaSegura(string(l.ValorNovo)),
		})
	})
	if err != nil {
		return fmt.Errorf("transmitir exportação da auditoria: %w", err)
	}
	cw.Flush()
	return cw.Error()
}
