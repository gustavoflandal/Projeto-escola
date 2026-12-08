package main

import (
	"context"
	"testing"

	"alcance/internal/aplicacao"
	"alcance/internal/testebanco"
)

// TestCargaTravaOPerfil (contrato do M8, 6.1): a carga grava avaliações por SQL, sem passar pelo
// serviço, e por isso trava o perfil do ano ela mesma quando grava algum A ou NA. Uma carga só de
// NAV não trava.
func TestCargaTravaOPerfil(t *testing.T) {
	for _, k := range []struct {
		nome   string
		soNAV  bool
		travar bool
	}{{"com A e NA", false, true}, {"só NAV", true, false}} {
		t.Run(k.nome, func(t *testing.T) {
			banco, url := testebanco.NovoComURL(t)
			ctx := context.Background()
			carga := cargaAnonima(t)
			vistas := map[string]bool{}
			for i, d := range carga.Disciplinas {
				if vistas[d.Nome] {
					continue
				}
				vistas[d.Nome] = true
				if _, err := banco.Pool.Exec(ctx, `INSERT INTO disciplina (nome, area_conhecimento, ordem, ativa) VALUES ($1, 'Área', $2, true) ON CONFLICT DO NOTHING`, d.Nome, i+1); err != nil {
					t.Fatal(err)
				}
			}
			if k.soNAV {
				for i := range carga.Disciplinas {
					for j := range carga.Disciplinas[i].Avaliacoes {
						carga.Disciplinas[i].Avaliacoes[j].Estado = "NAV"
					}
				}
			}
			m, err := aplicacao.NovoMotorReal([]byte("segredo-da-carga-0123456789abcdefghij"), banco, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = m.Motor.Encerrar(context.Background()) })
			if err := Carregar(ctx, carga, url, AuditoriaCarga{Preparador: m.Motor, SHA256: "ab"}); err != nil {
				t.Fatalf("carga: %v", err)
			}
			var travado bool
			if err := banco.Pool.QueryRow(ctx, `SELECT travado_em IS NOT NULL FROM perfil_avaliacao`).Scan(&travado); err != nil {
				t.Fatal(err)
			}
			if travado != k.travar {
				t.Errorf("perfil travado = %v, esperado %v", travado, k.travar)
			}
			var n int
			if err := banco.Pool.QueryRow(ctx, `SELECT count(*) FROM auditoria WHERE entidade = 'perfil_avaliacao' AND acao = 'alteracao'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if (n == 1) != k.travar {
				t.Errorf("auditorias da trava = %d", n)
			}
		})
	}
}
