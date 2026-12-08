package perfilavaliacao_test

import (
	"reflect"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/perfilavaliacao"
)

// Modalidades do perfil (M9a, contrato do M9, 3.1, 3.13 e 9.2).

func modalidades(permitidas []string, padrao, po, pn string) *perfilavaliacao.ModalidadesDTO {
	return &perfilavaliacao.ModalidadesDTO{Permitidas: permitidas, Padrao: padrao,
		PesosMista: perfilavaliacao.PesosMistaDTO{Objetivos: num(po), Notas: num(pn)}}
}

func TestPerfilModalidadesPadraoDoModeloBrasil(t *testing.T) {
	f := novaFixtura(t)
	m := f.perfil(f.ano.ID).Modalidades
	if m == nil || !reflect.DeepEqual(m.Permitidas, []string{"objetivos", "notas", "mista"}) || m.Padrao != "objetivos" ||
		m.PesosMista.Objetivos.String() != "0.5" || m.PesosMista.Notas.String() != "0.5" {
		t.Errorf("modalidades do modelo Brasil: %+v", m)
	}
}

func TestPerfilModalidadesGravaComAuditoria(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.Modalidades = modalidades([]string{"objetivos", "notas"}, "objetivos", "0.3", "0.7")
	p := f.gravar(f.ano.ID, c)
	m := p.Modalidades
	if p.Versao != 2 || !reflect.DeepEqual(m.Permitidas, []string{"objetivos", "notas"}) || m.PesosMista.Objetivos.String() != "0.3" ||
		m.PesosMista.Notas.String() != "0.7" {
		t.Fatalf("depois do PUT: versão %d, %+v", p.Versao, m)
	}
	antes, depois := f.ultimaAuditoria("perfil_avaliacao", dominio.AcaoAlteracao)
	if !reflect.DeepEqual(antes["modalidades.permitidas"], []any{"objetivos", "notas", "mista"}) ||
		!reflect.DeepEqual(depois["modalidades.permitidas"], []any{"objetivos", "notas"}) {
		t.Errorf("auditoria das permitidas:\n antes  %v\n depois %v", antes, depois)
	}
	if pesos, _ := depois["modalidades.pesosMista"].(map[string]any); pesos["objetivos"] != "0.3" || pesos["notas"] != "0.7" {
		t.Errorf("auditoria dos pesos: %v", depois)
	}
	if _, ok := depois["modalidades.padrao"]; ok {
		t.Errorf("a auditoria guarda só o que mudou: %v", depois)
	}
}

// Sem o bloco no corpo (o cliente de antes do M9), valem as modalidades gravadas.
func TestPerfilSemBlocoDeModalidadesMantemAsGravadas(t *testing.T) {
	f := novaFixtura(t)
	c := f.perfil(f.ano.ID).Corpo
	c.Modalidades = modalidades([]string{"objetivos", "notas"}, "objetivos", "0.3", "0.7")
	p := f.gravar(f.ano.ID, c)

	c = p.Corpo
	c.Modalidades = nil
	c.Aprovacao.Nota = num("7")
	p = f.gravar(f.ano.ID, c)
	if !reflect.DeepEqual(p.Modalidades.Permitidas, []string{"objetivos", "notas"}) || p.Modalidades.PesosMista.Objetivos.String() != "0.3" {
		t.Errorf("as modalidades gravadas se perderam: %+v", p.Modalidades)
	}
}

func TestPerfilModalidadesValidacao(t *testing.T) {
	casos := []struct {
		nome  string
		bloco *perfilavaliacao.ModalidadesDTO
		campo string
	}{
		{"CT-M9-40 nenhuma permitida", modalidades(nil, "objetivos", "0.5", "0.5"), "modalidades.permitidas"},
		{"CT-M9-40 permitida desconhecida", modalidades([]string{"objetivos", "prova"}, "objetivos", "0.5", "0.5"), "modalidades.permitidas"},
		{"CT-M9-40 permitida repetida", modalidades([]string{"objetivos", "objetivos"}, "objetivos", "0.5", "0.5"), "modalidades.permitidas"},
		{"CT-M9-40 padrão desconhecido", modalidades([]string{"objetivos"}, "prova", "0.5", "0.5"), "modalidades.padrao"},
		{"CT-M9-40 padrão fora das permitidas", modalidades([]string{"objetivos"}, "notas", "0.5", "0.5"), "modalidades.padrao"},
		{"CT-M9-40 pesos que não somam 1", modalidades([]string{"objetivos"}, "objetivos", "0.5", "0.6"), "modalidades.pesosMista"},
		{"CT-M9-40 peso zero", modalidades([]string{"objetivos"}, "objetivos", "0", "1"), "modalidades.pesosMista"},
		{"CT-M9-40 peso 1", modalidades([]string{"objetivos"}, "objetivos", "1", "0"), "modalidades.pesosMista"},
		{"CT-M9-40 peso com três casas", modalidades([]string{"objetivos"}, "objetivos", "0.333", "0.667"), "modalidades.pesosMista"},
		{"CT-M9-40 peso ausente", &perfilavaliacao.ModalidadesDTO{Permitidas: []string{"objetivos"}, Padrao: "objetivos"}, "modalidades.pesosMista"},
	}
	f := novaFixtura(t)
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			corpo := f.perfil(f.ano.ID).Corpo
			corpo.Modalidades = c.bloco
			_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, corpo)
			e := quer(t, c.nome, err, dominio.TipoValidacao, "DADOS_INVALIDOS")
			if e != nil && e.Campos[c.campo] == "" {
				t.Errorf("o campo %q devia constar: %v", c.campo, e.Campos)
			}
		})
	}
	if v := f.perfil(f.ano.ID).Versao; v != 1 {
		t.Errorf("a recusa não pode subir a versão: %d", v)
	}
}

// A modalidade padrão é estrutural: trava no primeiro lançamento do ano. As permitidas (acrescentar) e os
// pesos padrão da mista continuam livres.
func TestPerfilTravadoRecusaModalidadePadrao(t *testing.T) {
	f := novaFixtura(t)
	if err := f.avaliar(dominio.EstadoA); err != nil {
		t.Fatal(err)
	}
	p := f.perfil(f.ano.ID)
	travados := false
	for _, c := range p.CamposTravados {
		travados = travados || c == "modalidades.padrao"
	}
	if !travados {
		t.Errorf("camposTravados deve trazer modalidades.padrao: %v", p.CamposTravados)
	}

	c := p.Corpo
	c.Modalidades = modalidades([]string{"objetivos", "notas", "mista"}, "notas", "0.5", "0.5")
	_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
	e := quer(t, "padrão depois da trava", err, dominio.TipoRegraViolada, "PERFIL_TRAVADO")
	if e != nil && e.Campos["modalidades.padrao"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}

	c.Modalidades = modalidades([]string{"objetivos", "notas", "mista"}, "objetivos", "0.4", "0.6")
	nova := f.gravar(f.ano.ID, c)
	if nova.Modalidades.PesosMista.Objetivos.String() != "0.4" {
		t.Errorf("os pesos padrão da mista são política: %+v", nova.Modalidades)
	}
}

func TestPerfilModalidadeEmUso(t *testing.T) {
	f := novaFixtura(t)
	td, err := f.banco.Repos().BuscarTurmaDisciplina(ctx, f.turma, f.mat)
	f.ok(err)
	linha := func(periodo int, m dominio.ModalidadeAvaliacao) {
		_, err := f.banco.Repos().GravarModalidadePeriodo(ctx, dominio.ModalidadePeriodo{TurmaDisciplinaID: td,
			PeriodoID: f.ano.Periodos[periodo].ID, Modalidade: m, AlteradoPor: f.admin.UsuarioID})
		f.ok(err)
	}
	enviar := func(permitidas []string, padrao string) error {
		c := f.perfil(f.ano.ID).Corpo
		c.Modalidades = modalidades(permitidas, padrao, "0.5", "0.5")
		_, err := f.perf.Atualizar(ctx, f.admin, f.ano.ID, c)
		return err
	}

	// Matemática avalia o 2º período por notas; os outros três valem a padrão (objetivos).
	linha(1, dominio.ModalidadeNotas)

	err = enviar([]string{"objetivos", "mista"}, "objetivos")
	e := quer(t, "CT-M9-40 retirar uma modalidade em uso", err, dominio.TipoRegraViolada, "MODALIDADE_EM_USO")
	if e != nil && e.Campos["modalidades.permitidas"] == "" {
		t.Errorf("campos: %v", e.Campos)
	}
	if v := f.perfil(f.ano.ID).Versao; v != 1 {
		t.Errorf("a recusa não pode subir a versão: %d", v)
	}

	// Ninguém usa a mista: sair é aceito.
	if err := enviar([]string{"objetivos", "notas"}, "objetivos"); err != nil {
		t.Fatalf("CT-M9-40 retirar uma permitida sem uso: %v", err)
	}
	// Retirar a padrão sem trocá-la é inválido (a padrão precisa estar entre as permitidas).
	err = enviar([]string{"notas"}, "objetivos")
	quer(t, "CT-M9-40 padrão fora das permitidas", err, dominio.TipoValidacao, "DADOS_INVALIDOS")
	// Trocar a padrão para notas e retirar objetivos: com a padrão nova, os períodos sem linha passam a
	// valer notas, e ninguém usa objetivos.
	if err := enviar([]string{"notas"}, "notas"); err != nil {
		t.Fatalf("CT-M9-40 trocar a padrão e retirar a antiga sem uso: %v", err)
	}
	// Acrescentar é sempre aceito.
	if err := enviar([]string{"objetivos", "notas", "mista"}, "notas"); err != nil {
		t.Fatalf("CT-M9-40 acrescentar: %v", err)
	}
	// Uma linha explícita com objetivos mantém a modalidade em uso, mesmo com outra padrão.
	linha(2, dominio.ModalidadeObjetivos)
	err = enviar([]string{"notas", "mista"}, "notas")
	quer(t, "CT-M9-40 objetivos em uso por uma linha", err, dominio.TipoRegraViolada, "MODALIDADE_EM_USO")

	// Turma desativada não conta como uso.
	_, err = f.banco.Pool.Exec(ctx, `UPDATE turma SET ativa = false WHERE id = $1`, f.turma)
	f.ok(err)
	if err := enviar([]string{"notas", "mista"}, "notas"); err != nil {
		t.Fatalf("CT-M9-40 turma desativada não conta: %v", err)
	}
}
