package autenticacao

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parâmetros argon2id recomendados pela OWASP (19 MiB, 2 iterações, 1 via).
const (
	argonMemoriaKiB = 19 * 1024
	argonIteracoes  = 2
	argonParalelo   = 1
	argonTamChave   = 32
	argonTamSal     = 16
)

var b64 = base64.RawStdEncoding

// GerarHashSenha produz o hash no formato PHC: $argon2id$v=19$m=...,t=...,p=...$sal$hash.
func GerarHashSenha(senha string) (string, error) {
	sal := make([]byte, argonTamSal)
	if _, err := rand.Read(sal); err != nil {
		return "", fmt.Errorf("gerar sal: %w", err)
	}
	chave := argon2.IDKey([]byte(senha), sal, argonIteracoes, argonMemoriaKiB, argonParalelo, argonTamChave)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoriaKiB, argonIteracoes, argonParalelo, b64.EncodeToString(sal), b64.EncodeToString(chave)), nil
}

var errHashInvalido = errors.New("hash de senha em formato inválido")

// ConferirSenha compara a senha com o hash PHC em tempo constante.
func ConferirSenha(senha, hash string) (bool, error) {
	partes := strings.Split(hash, "$")
	if len(partes) != 6 || partes[1] != "argon2id" {
		return false, errHashInvalido
	}
	var versao int
	if _, err := fmt.Sscanf(partes[2], "v=%d", &versao); err != nil || versao != argon2.Version {
		return false, errHashInvalido
	}
	var memoria, iteracoes uint32
	var paralelo uint8
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &memoria, &iteracoes, &paralelo); err != nil {
		return false, errHashInvalido
	}
	sal, err := b64.DecodeString(partes[4])
	if err != nil {
		return false, errHashInvalido
	}
	esperada, err := b64.DecodeString(partes[5])
	if err != nil {
		return false, errHashInvalido
	}
	obtida := argon2.IDKey([]byte(senha), sal, iteracoes, memoria, paralelo, uint32(len(esperada)))
	return subtle.ConstantTimeCompare(obtida, esperada) == 1, nil
}

// hashFicticio é usado quando o e-mail não existe, para que o tempo de resposta
// não revele quais contas existem.
var hashFicticio = func() string {
	h, err := GerarHashSenha("senha-ficticia-para-equalizar-tempo")
	if err != nil {
		panic(err)
	}
	return h
}()

// tokenAleatorio gera 32 bytes aleatórios em base64 URL-safe.
func tokenAleatorio() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gerar token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// SenhaTemporaria gera uma senha aleatória de 16 caracteres e o seu hash. Ela é
// mostrada uma única vez e exige troca no primeiro acesso (RF-AUT-04).
func SenhaTemporaria() (senha, hash string, err error) {
	t, err := tokenAleatorio()
	if err != nil {
		return "", "", err
	}
	senha = t[:16]
	hash, err = GerarHashSenha(senha)
	return senha, hash, err
}

// HashToken é o que se guarda no banco no lugar do token em claro.
func HashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
