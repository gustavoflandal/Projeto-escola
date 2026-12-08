package perfil

// Modelo é um modelo de perfil de avaliação oferecido ao criar um ano letivo (contrato do M8, 10.1).
type Modelo struct {
	Codigo string `json:"codigo"`
	Nome   string `json:"nome"`
	// AConfirmar diz que os valores do modelo ainda dependem de confirmação da escola (o M11 traz
	// Paraguai e Argentina assim).
	AConfirmar bool `json:"aConfirmar"`
}

// Modelos lista os modelos de perfil que ModeloPorCodigo reconhece. Até o M11, só o Brasil.
func Modelos() []Modelo {
	return []Modelo{{Codigo: CodigoModeloBrasil, Nome: nomeDoModelo(CodigoModeloBrasil), AConfirmar: false}}
}

// nomesDosModelos é o dicionário do servidor para o nome dos modelos (regra 11). Só pt-BR até o M10.
var nomesDosModelos = map[string]string{CodigoModeloBrasil: "Brasil"}

func nomeDoModelo(codigo string) string { return nomesDosModelos[codigo] }
