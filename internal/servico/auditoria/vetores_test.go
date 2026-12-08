package auditoria

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

func json2any(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type vetor struct {
	nome  string
	reg   dominio.RegistroAuditoria
	mac   string
	chave string
}

// vetores encadeados: a chave do vetor i usa a chave do vetor i-1 (o primeiro parte de 32 zeros).
func vetores() []vetor {
	return []vetor{
		{
			nome: "CT-AUD vetor 1 alteracao completa",
			reg: dominio.RegistroAuditoria{
				ID: uid("0192f3a0-0000-7000-8000-000000000001"), Cadeia: dominio.CadeiaPermanente,
				OcorridoEm: time.Date(2026, 11, 13, 12, 30, 45, 123456000, time.UTC),
				UsuarioID:  pu("11111111-1111-4111-8111-111111111111"), Dispositivo: pu("22222222-2222-4222-8222-222222222222"),
				IP: "203.0.113.7", Navegador: "Mozilla/5.0 (X11; Linux)", Tela: "avaliacao.grade",
				Acao: dominio.AcaoAlteracao, Entidade: "avaliacao", EntidadeID: pu("33333333-3333-4333-8333-333333333333"),
				AlunosIDs:     []uuid.UUID{uid("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"), uid("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")},
				ValorAnterior: map[string]any{"estado": "NA"}, ValorNovo: map[string]any{"estado": "A", "nota": 7.4},
			},
			mac:   "c978d89f41b6f2cf39f093e8cdfc27deb8f0248b150ab4f9c1a2e44ad4443cf6",
			chave: "7e214fc870082a74f7b16872dc5c98629b2e383357bd0cc44170c78c927a91d0",
		},
		{
			// Vetor SINTÉTICO: é a sequência 2 de uma cadeia "acesso" calculada com a antecessora
			// da cadeia "permanente" (chave do vetor 1). Serve só para congelar o formato.
			nome: "CT-AUD vetor 2 acesso com acentos e IPv6",
			reg: dominio.RegistroAuditoria{
				ID: uid("0192f3a0-0000-7000-8000-000000000002"), Cadeia: dominio.CadeiaAcesso,
				OcorridoEm: time.Date(2026, 11, 14, 0, 0, 0, 5000, time.UTC),
				UsuarioID:  pu("11111111-1111-4111-8111-111111111111"),
				IP:         "2001:db8::1", Navegador: "Navegador çãõ", Tela: "painel", Acao: dominio.AcaoAcesso,
			},
			mac:   "1b568955046abb32403ed393655c7aa5738572ddc624a55c4d7ae6c50dbcbfe7",
			chave: "f72a5a70ce4b92a56ca7ccb20caafbdc7e331e8ad62e29833f18bc60da26a3dd",
		},
		{
			nome: "CT-AUD vetor 3 sistema sem usuario",
			reg: dominio.RegistroAuditoria{
				ID: uid("0192f3a0-0000-7000-8000-000000000003"), Cadeia: dominio.CadeiaPermanente,
				OcorridoEm: time.Date(2026, 12, 1, 3, 4, 5, 0, time.UTC),
				Tela:       "sistema", Acao: dominio.AcaoGenese,
				ValorNovo: map[string]any{"formato": 1, "migracao": "000015"},
			},
			mac:   "0d7c45e63c292cfe59c742d80711406a8e3b07e81211ec5a6a2545f023a7a96f",
			chave: "71319de246f12d84edd84179a0654517fda9bf1c304d85e412a9f7ce3fbe432c",
		},
	}
}
