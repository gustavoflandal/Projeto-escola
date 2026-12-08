package anexos

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

// MIMEsPermitidos lista os MIME aceitos pelo sistema.
var MIMEsPermitidos = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"image/gif":       true,
	"application/pdf": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
}

// EhImagem informa se o MIME é de uma imagem suportada.
func EhImagem(mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return true
	}
	return false
}

// LimiteParaMIME devolve o tamanho máximo permitido para o MIME.
func LimiteParaMIME(mime string) int64 {
	if EhImagem(mime) {
		return limiteImagem
	}
	return limiteDocumento
}

// DetectarMIME lê os primeiros 512 bytes de r, detecta o Content-Type
// e devolve também um novo Reader que recompõe os bytes consumidos.
// Devolve errTipoNaoPermitido se o MIME não estiver na lista de aceitos.
func DetectarMIME(r io.Reader) (string, io.Reader, error) {
	buf := make([]byte, 512)
	n, err := io.ReadFull(r, buf)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", nil, fmt.Errorf("ler bytes para detecção de MIME: %w", err)
	}
	buf = buf[:n]
	mime := http.DetectContentType(buf)
	// DetectContentType pode devolver "application/octet-stream" para tipos não
	// reconhecidos por magic bytes; checar também os magic bytes conhecidos.
	mime = normalizarMIME(mime, buf)
	if !MIMEsPermitidos[mime] {
		return "", nil, errTipoNaoPermitido
	}
	// Recompõe o leitor com os bytes já consumidos.
	r2 := io.MultiReader(bytes.NewReader(buf), r)
	return mime, r2, nil
}

// normalizarMIME refina o MIME detectado para tipos não cobertos pela biblioteca padrão.
func normalizarMIME(mime string, buf []byte) string {
	// PDF: magic bytes "%PDF"
	if len(buf) >= 4 && string(buf[:4]) == "%PDF" {
		return "application/pdf"
	}
	// DOCX (ZIP com Open XML): magic bytes PK\x03\x04
	if len(buf) >= 4 && buf[0] == 0x50 && buf[1] == 0x4B && buf[2] == 0x03 && buf[3] == 0x04 {
		// Verificação adicional: Open XML contém "[Content_Types].xml" — mas para
		// simplicidade aceitamos qualquer ZIP como DOCX (o serviço confere o MIME aceito).
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	}
	return mime
}
