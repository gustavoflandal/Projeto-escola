package auditoria

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

func uid(s string) uuid.UUID { return uuid.MustParse(s) }
func pu(s string) *uuid.UUID { u := uid(s); return &u }

func TestJSONCanonico(t *testing.T) {
	casos := []struct {
		nome string
		in   any
		want string
	}{
		{"CT-AUD ordem das chaves", map[string]any{"b": 1, "a": 2, "aa": 3, "A": 4}, `{"A":4,"a":2,"aa":3,"b":1}`},
		{"CT-AUD chaves aninhadas ordenadas", map[string]any{"z": map[string]any{"y": 1, "x": 2}}, `{"z":{"x":2,"y":1}}`},
		{"CT-AUD nulo", nil, `null`},
		{"CT-AUD nulo em campo", map[string]any{"a": nil}, `{"a":null}`},
		{"CT-AUD booleanos", []any{true, false}, `[true,false]`},
		{"CT-AUD inteiro", 42, `42`},
		{"CT-AUD zero negativo", math.Copysign(0, -1), `0`},
		{"CT-AUD decimal curto", 7.4, `7.4`},
		{"CT-AUD decimal 0,1", 0.1, `0.1`},
		{"CT-AUD negativo", -3.25, `-3.25`},
		{"CT-AUD sem expoente ate 1e21", 1e20, `100000000000000000000`},
		{"CT-AUD expoente grande", 1e21, `1e+21`},
		{"CT-AUD expoente grande mantissa", 1.5e300, `1.5e+300`},
		{"CT-AUD pequeno sem expoente", 0.000001, `0.000001`},
		{"CT-AUD pequeno com expoente", 1e-7, `1e-7`},
		{"CT-AUD pequeno com mantissa", 1.5e-7, `1.5e-7`},
		{"CT-AUD lista preserva ordem", []any{3, 1, 2}, `[3,1,2]`},
		{"CT-AUD lista e objeto vazios", map[string]any{"l": []any{}, "o": map[string]any{}}, `{"l":[],"o":{}}`},
		{"CT-AUD acentos sem escape", "João açaí ñ 日本", `"João açaí ñ 日本"`},
		{"CT-AUD escapes minimos", "a\"b\\c\nd\re\tf\bg\fh", `"a\"b\\c\nd\re\tf\bg\fh"`},
		{"CT-AUD controle como unicode", "\x01\x1f", `"\u0001\u001f"`},
		{"CT-AUD sem escape de html", "<a&b>", `"<a&b>"`},
		{"CT-AUD separadores de linha literais", " ", "\" \""},
		{"CT-AUD struct passa por json", struct {
			Nome string `json:"nome"`
			Nota int    `json:"nota"`
		}{"Ana", 7}, `{"nome":"Ana","nota":7}`},
		{"CT-AUD horario vira texto", time.Date(2026, 11, 13, 10, 0, 0, 0, time.UTC), `"2026-11-13T10:00:00Z"`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := JSONCanonico(c.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Fatalf("obtido %s, esperado %s", got, c.want)
			}
		})
	}
}

func TestJSONCanonicoEstavelEIdempotente(t *testing.T) {
	v := map[string]any{"b": []any{1.5, "x", nil}, "a": map[string]any{"k": 0.1, "j": "é"}}
	primeiro, err := JSONCanonico(v)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		outro, _ := JSONCanonico(v)
		if !bytes.Equal(primeiro, outro) {
			t.Fatal("saída instável")
		}
	}
	// Texto do jsonb (chaves reordenadas, espaços) deve convergir para os mesmos bytes.
	lido, err := JSONCanonico(json2any(t, ` { "a" : {"j":"é", "k":0.10}, "b":[1.50,"x",null] } `))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(primeiro, lido) {
		t.Fatalf("ida e volta diverge: %s vs %s", primeiro, lido)
	}
}

func TestJSONCanonicoErros(t *testing.T) {
	if _, err := JSONCanonico(make(chan int)); err == nil {
		t.Fatal("esperava erro de Marshal")
	}
	if _, err := JSONCanonico(math.NaN()); err == nil {
		t.Fatal("esperava erro para NaN")
	}
}

func regBase() dominio.RegistroAuditoria {
	return dominio.RegistroAuditoria{
		ID:            uid("0192f3a0-0000-7000-8000-000000000001"),
		Cadeia:        dominio.CadeiaPermanente,
		OcorridoEm:    time.Date(2026, 11, 13, 12, 30, 45, 123456789, time.UTC),
		UsuarioID:     pu("11111111-1111-4111-8111-111111111111"),
		Dispositivo:   pu("22222222-2222-4222-8222-222222222222"),
		IP:            "203.0.113.7",
		Navegador:     "Mozilla/5.0",
		Tela:          "alunos",
		Acao:          dominio.AcaoAlteracao,
		Entidade:      "aluno",
		EntidadeID:    pu("33333333-3333-4333-8333-333333333333"),
		AlunosIDs:     []uuid.UUID{uid("33333333-3333-4333-8333-333333333333")},
		ValorAnterior: map[string]any{"nome": "Ana"},
		ValorNovo:     map[string]any{"nome": "Ana Maria"},
	}
}

var segredoTeste = []byte("segredo-de-teste-0123456789abcdef")

func mac(t *testing.T, r dominio.RegistroAuditoria) []byte {
	t.Helper()
	m, err := MACOrigem(segredoTeste, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 32 {
		t.Fatalf("MAC com %d bytes", len(m))
	}
	return m
}

func TestMACOrigemMudaComCadaCampo(t *testing.T) {
	base := mac(t, regBase())
	if !bytes.Equal(base, mac(t, regBase())) {
		t.Fatal("MAC não é determinístico")
	}
	muda := map[string]func(r *dominio.RegistroAuditoria){
		"id":             func(r *dominio.RegistroAuditoria) { r.ID = uid("0192f3a0-0000-7000-8000-000000000002") },
		"cadeia":         func(r *dominio.RegistroAuditoria) { r.Cadeia = dominio.CadeiaAcesso },
		"ocorrido_em":    func(r *dominio.RegistroAuditoria) { r.OcorridoEm = r.OcorridoEm.Add(time.Microsecond) },
		"usuario":        func(r *dominio.RegistroAuditoria) { r.UsuarioID = nil },
		"usuario outro":  func(r *dominio.RegistroAuditoria) { r.UsuarioID = pu("11111111-1111-4111-8111-111111111112") },
		"dispositivo":    func(r *dominio.RegistroAuditoria) { r.Dispositivo = nil },
		"ip":             func(r *dominio.RegistroAuditoria) { r.IP = "203.0.113.8" },
		"navegador":      func(r *dominio.RegistroAuditoria) { r.Navegador = "Mozilla/5.1" },
		"tela":           func(r *dominio.RegistroAuditoria) { r.Tela = "turmas" },
		"acao":           func(r *dominio.RegistroAuditoria) { r.Acao = dominio.AcaoExclusao },
		"entidade":       func(r *dominio.RegistroAuditoria) { r.Entidade = "turma" },
		"entidade_id":    func(r *dominio.RegistroAuditoria) { r.EntidadeID = nil },
		"alunos_ids":     func(r *dominio.RegistroAuditoria) { r.AlunosIDs = nil },
		"valor_anterior": func(r *dominio.RegistroAuditoria) { r.ValorAnterior = nil },
		"valor_novo":     func(r *dominio.RegistroAuditoria) { r.ValorNovo = map[string]any{"nome": "Outra"} },
	}
	for nome, f := range muda {
		t.Run("CT-AUD muda "+nome, func(t *testing.T) {
			r := regBase()
			f(&r)
			if bytes.Equal(base, mac(t, r)) {
				t.Fatalf("MAC não mudou ao alterar %s", nome)
			}
		})
	}
}

func TestMACOrigemNaoMudaComIrrelevantes(t *testing.T) {
	base := mac(t, regBase())
	casos := map[string]func(r *dominio.RegistroAuditoria){
		"mac_origem já preenchido": func(r *dominio.RegistroAuditoria) { r.MACOrigem = []byte{1, 2, 3} },
		"fuso do horário": func(r *dominio.RegistroAuditoria) {
			r.OcorridoEm = r.OcorridoEm.In(time.FixedZone("BRT", -3*3600))
		},
		"abaixo de 1 microssegundo": func(r *dominio.RegistroAuditoria) {
			r.OcorridoEm = time.Date(2026, 11, 13, 12, 30, 45, 123456999, time.UTC)
		},
		"IPv4 mapeado em IPv6": func(r *dominio.RegistroAuditoria) { r.IP = "::ffff:203.0.113.7" },
		"valor como struct equivalente": func(r *dominio.RegistroAuditoria) {
			r.ValorAnterior = struct {
				Nome string `json:"nome"`
			}{"Ana"}
		},
	}
	for nome, f := range casos {
		t.Run("CT-AUD igual com "+nome, func(t *testing.T) {
			r := regBase()
			f(&r)
			if !bytes.Equal(base, mac(t, r)) {
				t.Fatal("MAC mudou por campo irrelevante")
			}
		})
	}
}

func TestMACOrigemAlunosOrdenados(t *testing.T) {
	a, b := uid("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"), uid("11111111-1111-4111-8111-111111111111")
	r1, r2 := regBase(), regBase()
	r1.AlunosIDs = []uuid.UUID{a, b}
	r2.AlunosIDs = []uuid.UUID{b, a}
	if !bytes.Equal(mac(t, r1), mac(t, r2)) {
		t.Fatal("a ordem dos alunos não pode importar")
	}
	if r1.AlunosIDs[0] != a {
		t.Fatal("a função não pode reordenar a entrada")
	}
	r3 := regBase()
	r3.AlunosIDs = []uuid.UUID{}
	r4 := regBase()
	r4.AlunosIDs = nil
	if !bytes.Equal(mac(t, r3), mac(t, r4)) {
		t.Fatal("lista vazia e nula devem coincidir")
	}
}

func TestMACOrigemSegredoDiferente(t *testing.T) {
	a, _ := MACOrigem([]byte("segredo-a"), regBase())
	b, _ := MACOrigem([]byte("segredo-b"), regBase())
	if bytes.Equal(a, b) {
		t.Fatal("segredos distintos devem produzir MACs distintos")
	}
}

func TestMACOrigemSemAmbiguidadeEntreCampos(t *testing.T) {
	r1, r2 := regBase(), regBase()
	r1.Tela, r1.Acao = "ab", "c"
	r2.Tela, r2.Acao = "a", "bc"
	if bytes.Equal(mac(t, r1), mac(t, r2)) {
		t.Fatal("o prefixo de tamanho deve separar os campos")
	}
}

func TestMACOrigemNulos(t *testing.T) {
	r := regBase()
	r.UsuarioID, r.Dispositivo, r.EntidadeID, r.AlunosIDs = nil, nil, nil, nil
	r.IP, r.Navegador, r.Entidade = "", "", ""
	r.ValorAnterior, r.ValorNovo = nil, nil
	mac(t, r)
}

func TestMACOrigemErros(t *testing.T) {
	r := regBase()
	r.IP = "não é ip"
	if _, err := MACOrigem(segredoTeste, r); err == nil {
		t.Fatal("esperava erro de IP")
	}
	r = regBase()
	r.ValorNovo = make(chan int)
	if _, err := MACOrigem(segredoTeste, r); err == nil {
		t.Fatal("esperava erro em valor_novo")
	}
	r = regBase()
	r.ValorAnterior = make(chan int)
	if _, err := MACOrigem(segredoTeste, r); err == nil {
		t.Fatal("esperava erro em valor_anterior")
	}
}

func TestChave(t *testing.T) {
	m1 := bytes.Repeat([]byte{1}, 32)
	m2 := bytes.Repeat([]byte{2}, 32)
	zero := make([]byte, 32)
	base := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 5, m1, zero)
	if len(base) != 32 {
		t.Fatalf("chave com %d bytes", len(base))
	}
	if !bytes.Equal(base, chaveBruta(segredoTeste, dominio.CadeiaPermanente, 5, m1, zero)) {
		t.Fatal("não determinística")
	}
	variantes := map[string][]byte{
		"cadeia":    chaveBruta(segredoTeste, dominio.CadeiaAcesso, 5, m1, zero),
		"sequencia": chaveBruta(segredoTeste, dominio.CadeiaPermanente, 6, m1, zero),
		"mac":       chaveBruta(segredoTeste, dominio.CadeiaPermanente, 5, m2, zero),
		"anterior":  chaveBruta(segredoTeste, dominio.CadeiaPermanente, 5, m1, m2),
		"segredo":   chaveBruta([]byte("outro"), dominio.CadeiaPermanente, 5, m1, zero),
	}
	for nome, v := range variantes {
		t.Run("CT-AUD entra na chave "+nome, func(t *testing.T) {
			if bytes.Equal(base, v) {
				t.Fatalf("a chave não depende de %s", nome)
			}
		})
	}
	t.Run("CT-AUD encadeamento", func(t *testing.T) {
		k1 := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, m1, nil)
		k2 := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 2, m2, k1)
		k2adulterada := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 2, m2, chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, m2, nil))
		if bytes.Equal(k2, k2adulterada) {
			t.Fatal("alterar o elo anterior deve mudar a chave seguinte")
		}
	})
	t.Run("CT-AUD genese com anterior vazia equivale a 32 zeros", func(t *testing.T) {
		a := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, m1, nil)
		b := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, m1, []byte{})
		c := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, m1, zero)
		if !bytes.Equal(a, b) || !bytes.Equal(a, c) {
			t.Fatal("gênese deve usar 32 bytes zero")
		}
	})
	t.Run("CT-AUD sem ambiguidade sequencia e mac", func(t *testing.T) {
		a := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 1, []byte("2x"), zero)
		b := chaveBruta(segredoTeste, dominio.CadeiaPermanente, 12, []byte("x"), zero)
		if bytes.Equal(a, b) {
			t.Fatal("ambiguidade entre sequência e MAC")
		}
	})
}

// Vetores fixos: congelam o formato v1 (contrato 7.1). Mudar o formato exige v2.
func TestVetoresDoCanonico(t *testing.T) {
	segredo := []byte("alcance-vetor-de-teste-v1-0123456789")
	zero := make([]byte, 32)
	vs := vetores()
	for i, v := range vs {
		t.Run(v.nome, func(t *testing.T) {
			m, err := MACOrigem(segredo, v.reg)
			if err != nil {
				t.Fatal(err)
			}
			ant := zero
			if i > 0 {
				ant, _ = hex.DecodeString(vs[i-1].chave)
			}
			k := chaveBruta(segredo, v.reg.Cadeia, int64(i+1), m, ant)
			if got := hex.EncodeToString(m); got != v.mac {
				t.Fatalf("mac_origem: obtido %s, esperado %s", got, v.mac)
			}
			if got := hex.EncodeToString(k); got != v.chave {
				t.Fatalf("chave: obtido %s, esperado %s", got, v.chave)
			}
		})
	}
}

func TestVetorJSONCanonico(t *testing.T) {
	v := map[string]any{"nota": 7.4, "nome": "José", "lista": []any{1, nil, true}, "z": map[string]any{"b": 1, "a": "ç\n"}}
	got, err := JSONCanonico(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"lista":[1,null,true],"nome":"José","nota":7.4,"z":{"a":"ç\n","b":1}}`
	if string(got) != want {
		t.Fatalf("obtido %s", got)
	}
}

func TestMACOrigemNuloComTipoIgualANulo(t *testing.T) {
	r := regBase()
	r.ValorNovo = nil
	base := mac(t, r)
	casos := map[string]any{
		"ponteiro nil":   (*struct{})(nil),
		"RawMessage nil": json.RawMessage(nil),
		"mapa nil":       map[string]any(nil),
		"JSON null":      json.RawMessage("null"),
	}
	for nome, v := range casos {
		t.Run("CT-AUD nulo com tipo "+nome, func(t *testing.T) {
			r := regBase()
			r.ValorNovo = v
			if !bytes.Equal(base, mac(t, r)) {
				t.Fatal("nulo com tipo deve valer campo vazio")
			}
		})
	}
	r = regBase()
	r.ValorNovo = []any{}
	if bytes.Equal(base, mac(t, r)) {
		t.Fatal("lista vazia não é nulo")
	}
}

func TestMACOrigemZonaIPv6Descartada(t *testing.T) {
	a, b := regBase(), regBase()
	a.IP, b.IP = "fe80::1%eth0", "fe80::1"
	if !bytes.Equal(mac(t, a), mac(t, b)) {
		t.Fatal("a zona do IPv6 não pode entrar no MAC")
	}
}

func TestMACOrigemTrocaUsuarioEDispositivo(t *testing.T) {
	a, b := regBase(), regBase()
	a.UsuarioID, a.Dispositivo = pu("11111111-1111-4111-8111-111111111111"), pu("22222222-2222-4222-8222-222222222222")
	b.UsuarioID, b.Dispositivo = a.Dispositivo, a.UsuarioID
	if bytes.Equal(mac(t, a), mac(t, b)) {
		t.Fatal("trocar usuário e dispositivo deve mudar o MAC")
	}
}

func TestEscreverCanonicoTipoInesperadoPanica(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("esperava panic")
		}
	}()
	escreverCanonico(&bytes.Buffer{}, 42)
}
