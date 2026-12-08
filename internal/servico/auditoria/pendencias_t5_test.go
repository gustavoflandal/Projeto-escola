package auditoria

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"alcance/internal/dominio"
)

// leitorLegado é um LeitorCadeia mínimo para conferirLegado.
type leitorLegado struct {
	genese  *dominio.RegistroSelado
	errLer  error
	qtd     int64
	resumo  string
	chamouR bool
}

func (l *leitorLegado) PercorrerCadeia(context.Context, dominio.Cadeia, func(dominio.RegistroSelado) error) error {
	return nil
}
func (l *leitorLegado) LerCabeca(context.Context, dominio.Cadeia) (*dominio.CabecaCadeia, error) {
	return nil, nil
}
func (l *leitorLegado) LerGenese(context.Context, dominio.Cadeia) (*dominio.RegistroSelado, error) {
	return l.genese, l.errLer
}
func (l *leitorLegado) ResumoLegado(context.Context) (int64, string, error) {
	l.chamouR = true
	return l.qtd, l.resumo, nil
}
func (l *leitorLegado) ListarCortes(context.Context) ([]dominio.RegistroSelado, error) {
	return nil, nil
}
func (l *leitorLegado) ContarPendentes(context.Context, dominio.Cadeia) (int64, *time.Time, error) {
	return 0, nil, nil
}
func (l *leitorLegado) ContarNaParticaoPadrao(context.Context, dominio.Cadeia) (int64, error) {
	return 0, nil
}

func geneseComLegado(t *testing.T, valor string) *dominio.RegistroSelado {
	t.Helper()
	g := &dominio.RegistroSelado{Sequencia: 1}
	g.Acao = dominio.AcaoGenese
	g.ValorNovo = json.RawMessage(valor)
	return g
}

func TestConferirLegadoEnquantoACabecaNaoPassouDoLegado(t *testing.T) {
	const decl = `{"formato":1,"legado":{"quantidade":5,"resumo":"abc"}}`
	var motivos []Motivo
	registrar := func(_ dominio.RegistroSelado, _ int64, m Motivo) { motivos = append(motivos, m) }

	t.Run("re-Minor 1 gênese selada, cabeça ainda dentro do legado, resumo diverge", func(t *testing.T) {
		motivos = nil
		l := &leitorLegado{genese: geneseComLegado(t, decl), qtd: 6, resumo: "abc"}
		cab := &dominio.CabecaCadeia{UltimaSequencia: 3} // 3 < 1+5
		if err := conferirLegado(context.Background(), l, dominio.CadeiaPermanente, cab, registrar); err != nil {
			t.Fatal(err)
		}
		if len(motivos) != 1 || motivos[0] != MotivoLegadoDivergente {
			t.Errorf("motivos = %v", motivos)
		}
	})
	t.Run("re-Minor 1 fase do legado concluída não confere mais", func(t *testing.T) {
		motivos = nil
		l := &leitorLegado{genese: geneseComLegado(t, decl), qtd: 99, resumo: "x"}
		cab := &dominio.CabecaCadeia{UltimaSequencia: 6} // >= 1+5
		if err := conferirLegado(context.Background(), l, dominio.CadeiaPermanente, cab, registrar); err != nil {
			t.Fatal(err)
		}
		if len(motivos) != 0 || l.chamouR {
			t.Errorf("não deveria conferir: %v", motivos)
		}
	})
	t.Run("re-Minor 1 resumo confere, sem ocorrência", func(t *testing.T) {
		motivos = nil
		l := &leitorLegado{genese: geneseComLegado(t, decl), qtd: 5, resumo: "abc"}
		if err := conferirLegado(context.Background(), l, dominio.CadeiaPermanente, nil, registrar); err != nil {
			t.Fatal(err)
		}
		if len(motivos) != 0 {
			t.Errorf("motivos = %v", motivos)
		}
	})
	t.Run("re-Minor 1 declaração ilegível na gênese vira LEGADO_DIVERGENTE", func(t *testing.T) {
		motivos = nil
		l := &leitorLegado{genese: geneseComLegado(t, `{"legado": "isto não é objeto"`)}
		if err := conferirLegado(context.Background(), l, dominio.CadeiaPermanente, nil, registrar); err != nil {
			t.Fatal(err)
		}
		if len(motivos) != 1 || motivos[0] != MotivoLegadoDivergente {
			t.Errorf("motivos = %v", motivos)
		}
	})
	t.Run("re-Minor 1 erro ao ler a gênese volta como erro", func(t *testing.T) {
		l := &leitorLegado{errLer: errors.New("banco fora")}
		if err := conferirLegado(context.Background(), l, dominio.CadeiaPermanente, nil, registrar); err == nil {
			t.Error("erro de leitura não pode passar em silêncio")
		}
	})
}

// reposPorCadeia simula uma cadeia que dá erro e outra pulada por falta de trava.
type reposPorCadeia struct {
	erroPermanente error
	semTravaAcesso int
	chamadas       map[dominio.Cadeia]int
}

func (r *reposPorCadeia) SelarPendentes(_ context.Context, c dominio.Cadeia, _ int, _ []byte, _ time.Time,
	_ func(dominio.CabecaCadeia, dominio.RegistroAuditoria) (dominio.Selo, error)) (int, bool, error) {
	r.chamadas[c]++
	if c == dominio.CadeiaPermanente {
		return 0, true, r.erroPermanente
	}
	if r.semTravaAcesso > 0 {
		r.semTravaAcesso--
		return 0, false, nil
	}
	return 0, true, nil
}
func (r *reposPorCadeia) LerCabeca(context.Context, dominio.Cadeia) (*dominio.CabecaCadeia, error) {
	return nil, nil
}
func (r *reposPorCadeia) LerGenese(context.Context, dominio.Cadeia) (*dominio.RegistroSelado, error) {
	return nil, nil
}
func (r *reposPorCadeia) ResumoLegado(context.Context) (int64, string, error) { return 0, "", nil }

func TestUltimaPassadaRepeteAcessoMesmoComErroNaPermanente(t *testing.T) {
	r := &reposPorCadeia{erroPermanente: errors.New("permanente falhou"), semTravaAcesso: 2, chamadas: map[dominio.Cadeia]int{}}
	s, err := NovoSelador(segredoMotor, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = s.UltimaPassada(ctx)
	if err == nil {
		t.Fatal("o erro da permanente deveria ser devolvido")
	}
	if r.semTravaAcesso != 0 || r.chamadas[dominio.CadeiaAcesso] != 3 {
		t.Errorf("a cadeia de acesso pulada deveria ser repetida até obter a trava: faltam %d, chamadas=%d",
			r.semTravaAcesso, r.chamadas[dominio.CadeiaAcesso])
	}
	if r.chamadas[dominio.CadeiaPermanente] != 1 {
		t.Errorf("a permanente com erro não deveria ser repetida: %d", r.chamadas[dominio.CadeiaPermanente])
	}
}
