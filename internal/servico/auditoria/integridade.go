// Package auditoria implementa o motor de auditoria (ADR-0018). Este arquivo reúne as funções
// puras da cadeia de integridade (contrato do M7b, seção 7.1): JSON canônico, assinatura de
// origem (mac_origem) e chave encadeada. O formato é o v1 e está congelado pelos vetores de teste.
package auditoria

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

const (
	prefixoOrigem = "alcance/auditoria/origem/v1"
	prefixoCadeia = "alcance/auditoria/cadeia/v1"
	formatoHora   = "2006-01-02T15:04:05.000000Z"
	tamanhoChave  = sha256.Size
)

// JSONCanonico devolve a forma canônica de v: json.Marshal, depois decodificação num any
// (números como float64) e reserialização com chaves ordenadas por byte, sem espaços, números
// no formato mais curto de float64 (RFC 8785) e strings com o escape mínimo. O mesmo
// tratamento vale para o valor do serviço (na gravação) e para o jsonb lido (na verificação).
func JSONCanonico(v any) ([]byte, error) {
	bruto, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("serializar valor de auditoria: %w", err)
	}
	var normal any
	// A saída de json.Marshal é sempre JSON válido, então a decodificação não falha.
	_ = json.Unmarshal(bruto, &normal)
	var b bytes.Buffer
	escreverCanonico(&b, normal)
	return b.Bytes(), nil
}

func escreverCanonico(b *bytes.Buffer, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case float64:
		b.WriteString(numeroCanonico(x))
	case string:
		escreverString(b, x)
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			escreverCanonico(b, e)
		}
		b.WriteByte(']')
	case map[string]any:
		chaves := make([]string, 0, len(x))
		for k := range x {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves) // ordem por byte (UTF-8)
		b.WriteByte('{')
		for i, k := range chaves {
			if i > 0 {
				b.WriteByte(',')
			}
			escreverString(b, k)
			b.WriteByte(':')
			escreverCanonico(b, x[k])
		}
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("tipo inesperado no JSON canônico: %T", x))
	}
}

// numeroCanonico segue a serialização de Number do ECMAScript (usada pela RFC 8785).
// NaN e infinito não chegam aqui: json.Marshal já os recusa.
func numeroCanonico(f float64) string {
	if f == 0 {
		return "0" // inclui -0
	}
	sinal := ""
	if f < 0 {
		sinal, f = "-", -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // d[.ddd]e±XX
	mant, expTxt, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expTxt)
	digitos := strings.Replace(mant, ".", "", 1)
	k, n := len(digitos), exp+1
	switch {
	case k <= n && n <= 21:
		return sinal + digitos + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sinal + digitos[:n] + "." + digitos[n:]
	case -6 < n && n <= 0:
		return sinal + "0." + strings.Repeat("0", -n) + digitos
	}
	expo := n - 1
	sExp := "+" + strconv.Itoa(expo)
	if expo < 0 {
		sExp = strconv.Itoa(expo)
	}
	if k == 1 {
		return sinal + digitos + "e" + sExp
	}
	return sinal + digitos[:1] + "." + digitos[1:] + "e" + sExp
}

func escreverString(b *bytes.Buffer, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, tam := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[r>>4])
			b.WriteByte(hex[r&0xf])
		default:
			b.WriteString(s[i : i+tam])
		}
		i += tam
	}
	b.WriteByte('"')
}

// campo é a codificação sem ambiguidade: uint32 big endian do tamanho, depois os bytes.
func campo(b *bytes.Buffer, dados []byte) {
	var tam [4]byte
	binary.BigEndian.PutUint32(tam[:], uint32(len(dados)))
	b.Write(tam[:])
	b.Write(dados)
}

func campoUUID(b *bytes.Buffer, u *uuid.UUID) {
	if u == nil {
		campo(b, nil)
		return
	}
	campo(b, []byte(u.String()))
}

// campoValor canonicaliza antes de decidir: SQL NULL e JSON null são a mesma coisa (campo vazio),
// inclusive nil com tipo ((*T)(nil), map nil, slice nil, json.RawMessage nil).
func campoValor(b *bytes.Buffer, v any, nome string) error {
	if v == nil {
		campo(b, nil)
		return nil
	}
	c, err := JSONCanonico(v)
	if err != nil {
		return fmt.Errorf("%s: %w", nome, err)
	}
	if string(c) == "null" {
		c = nil
	}
	campo(b, c)
	return nil
}

// MACOrigem calcula a assinatura de origem do registro (contrato 7.1):
// HMAC-SHA256(segredo, "alcance/auditoria/origem/v1" ‖ campo(...) para os 14 campos de conteúdo).
// O campo MACOrigem do próprio registro não entra no cálculo.
func MACOrigem(segredo []byte, reg dominio.RegistroAuditoria) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(prefixoOrigem)
	campo(&b, []byte(reg.ID.String()))
	campo(&b, []byte(reg.Cadeia))
	campo(&b, []byte(reg.OcorridoEm.UTC().Format(formatoHora)))
	campoUUID(&b, reg.UsuarioID)
	campoUUID(&b, reg.Dispositivo)
	if reg.IP == "" {
		campo(&b, nil)
	} else {
		ip, err := netip.ParseAddr(reg.IP)
		if err != nil {
			return nil, fmt.Errorf("ip do registro de auditoria: %w", err)
		}
		campo(&b, []byte(ip.Unmap().WithZone("").String())) // o inet do PostgreSQL descarta a zona
	}
	campo(&b, []byte(reg.Navegador))
	campo(&b, []byte(reg.Tela))
	campo(&b, []byte(reg.Acao))
	campo(&b, []byte(reg.Entidade))
	campoUUID(&b, reg.EntidadeID)
	ids := make([]string, len(reg.AlunosIDs))
	for i, id := range reg.AlunosIDs {
		ids[i] = id.String()
	}
	sort.Strings(ids)
	campo(&b, []byte(strings.Join(ids, ",")))
	if err := campoValor(&b, reg.ValorAnterior, "valor_anterior"); err != nil {
		return nil, err
	}
	if err := campoValor(&b, reg.ValorNovo, "valor_novo"); err != nil {
		return nil, err
	}
	return hmacSHA256(segredo, b.Bytes()), nil
}

// chaveBruta calcula a chave de integridade do elo seq da cadeia c (contrato 7.1):
// HMAC-SHA256(segredo, "alcance/auditoria/cadeia/v1" ‖ campo(cadeia) ‖ campo(seq em decimal)
// ‖ campo(mac) ‖ campo(anterior)). Para a gênese, anterior vazio vale 32 bytes zero (chave(0)).
func chaveBruta(segredo []byte, c dominio.Cadeia, seq int64, mac, anterior []byte) []byte {
	if len(anterior) == 0 {
		anterior = make([]byte, tamanhoChave)
	}
	var b bytes.Buffer
	b.WriteString(prefixoCadeia)
	campo(&b, []byte(c))
	campo(&b, []byte(strconv.FormatInt(seq, 10)))
	campo(&b, mac)
	campo(&b, anterior)
	return hmacSHA256(segredo, b.Bytes())
}

func hmacSHA256(segredo, dados []byte) []byte {
	h := hmac.New(sha256.New, segredo)
	h.Write(dados)
	return h.Sum(nil)
}
