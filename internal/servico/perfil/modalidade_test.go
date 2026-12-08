package perfil_test

import (
	"reflect"
	"testing"

	"alcance/internal/dominio"
	"alcance/internal/servico/calculo"
	"alcance/internal/servico/perfil"
)

func TestModalidadeEfetiva(t *testing.T) {
	brasil := perfil.ModeloBrasil()
	mistaPadrao := perfil.ModeloBrasil()
	mistaPadrao.ModalidadePadrao = dominio.ModalidadeMista
	mistaPadrao.MistaPesoObjetivos, mistaPadrao.MistaPesoNotas = dec("0.3"), dec("0.7")
	semPadrao := perfil.ModeloBrasil()
	semPadrao.ModalidadePadrao = ""

	casos := []struct {
		nome  string
		linha *dominio.ModalidadePeriodo
		p     dominio.PerfilAvaliacao
		quer  calculo.Composicao
	}{
		{"CT-M9-41 sem linha vale o padrão do perfil", nil, brasil, calculo.Composicao{Modalidade: calculo.ModalidadeObjetivos}},
		{"CT-M9-41 perfil de antes do M9 (padrão vazio) vale objetivos", nil, semPadrao, calculo.Composicao{Modalidade: calculo.ModalidadeObjetivos}},
		{"CT-M9-41 sem linha com a padrão mista usa os pesos padrão do perfil", nil, mistaPadrao,
			calculo.Composicao{Modalidade: calculo.ModalidadeMista, PesoObjetivos: dec("0.3"), PesoNotas: dec("0.7")}},
		{"CT-M9-41 linha notas vence o padrão", &dominio.ModalidadePeriodo{Modalidade: dominio.ModalidadeNotas}, mistaPadrao,
			calculo.Composicao{Modalidade: calculo.ModalidadeNotas}},
		{"CT-M9-41 linha mista traz os pesos da linha, e não os do perfil", &dominio.ModalidadePeriodo{
			Modalidade: dominio.ModalidadeMista, Pesos: &dominio.PesosMista{Objetivos: dec("0.4"), Notas: dec("0.6")}}, mistaPadrao,
			calculo.Composicao{Modalidade: calculo.ModalidadeMista, PesoObjetivos: dec("0.4"), PesoNotas: dec("0.6")}},
		{"CT-M9-41 linha objetivos num perfil com padrão mista", &dominio.ModalidadePeriodo{Modalidade: dominio.ModalidadeObjetivos}, mistaPadrao,
			calculo.Composicao{Modalidade: calculo.ModalidadeObjetivos}},
		{"CT-M9-41 linha mista sem pesos (dado incoerente) não inventa pesos", &dominio.ModalidadePeriodo{Modalidade: dominio.ModalidadeMista}, brasil,
			calculo.Composicao{Modalidade: calculo.ModalidadeMista}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := perfil.ModalidadeEfetiva(c.linha, c.p)
			if got.Modalidade != c.quer.Modalidade || !got.PesoObjetivos.Equal(c.quer.PesoObjetivos) || !got.PesoNotas.Equal(c.quer.PesoNotas) {
				t.Errorf("veio %+v, queria %+v", got, c.quer)
			}
		})
	}
}

func TestModalidadesRetiradas(t *testing.T) {
	a := perfil.ModeloBrasil()
	b := perfil.ModeloBrasil()
	b.Modalidades = []dominio.ModalidadeAvaliacao{dominio.ModalidadeObjetivos}
	if got := perfil.ModalidadesRetiradas(a, b); !reflect.DeepEqual(got, []dominio.ModalidadeAvaliacao{dominio.ModalidadeNotas, dominio.ModalidadeMista}) {
		t.Errorf("retiradas %v", got)
	}
	if got := perfil.ModalidadesRetiradas(b, a); len(got) != 0 {
		t.Errorf("acrescentar não retira: %v", got)
	}
}

// A modalidade padrão é estrutural; as permitidas e os pesos padrão da mista são política (M9a, 3.13).
func TestModalidadePadraoEEstrutural(t *testing.T) {
	antes := perfil.ModeloBrasil()
	depois := perfil.ModeloBrasil()
	depois.ModalidadePadrao = dominio.ModalidadeNotas
	if got := perfil.MudancasEstruturais(antes, depois); !reflect.DeepEqual(got, []string{"modalidades.padrao"}) {
		t.Errorf("padrão: %v", got)
	}
	politica := perfil.ModeloBrasil()
	politica.Modalidades = []dominio.ModalidadeAvaliacao{dominio.ModalidadeObjetivos}
	politica.MistaPesoObjetivos, politica.MistaPesoNotas = dec("0.3"), dec("0.7")
	if got := perfil.MudancasEstruturais(antes, politica); len(got) != 0 {
		t.Errorf("permitidas e pesos padrão são política: %v", got)
	}
	// perfil de antes do M9 (padrão vazio) equivale a objetivos
	vazio := perfil.ModeloBrasil()
	vazio.ModalidadePadrao = ""
	if got := perfil.MudancasEstruturais(antes, vazio); len(got) != 0 {
		t.Errorf("vazio vale objetivos: %v", got)
	}
}

func TestModeloBrasilTemModalidades(t *testing.T) {
	m := perfil.ModeloBrasil()
	if !reflect.DeepEqual(m.Modalidades, dominio.Modalidades()) || m.ModalidadePadrao != dominio.ModalidadeObjetivos ||
		!m.MistaPesoObjetivos.Equal(dec("0.5")) || !m.MistaPesoNotas.Equal(dec("0.5")) {
		t.Errorf("modalidades do modelo Brasil: %+v", m)
	}
	m.Modalidades[0] = dominio.ModalidadeNotas
	if perfil.ModeloBrasil().Modalidades[0] != dominio.ModalidadeObjetivos {
		t.Error("o modelo compartilha a lista de modalidades")
	}
}
