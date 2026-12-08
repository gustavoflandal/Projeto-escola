package auditoria

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/google/uuid"

	"alcance/internal/dominio"
)

// CelulaConfig é uma célula da matriz, como a tela a mostra (contrato 8.4). Célula que não se
// aplica à tela traz só acao e disponivel=false.
type CelulaConfig struct {
	Acao        string `json:"acao"`
	Disponivel  bool   `json:"disponivel"`
	Ligado      *bool  `json:"ligado,omitempty"`
	Obrigatorio *bool  `json:"obrigatorio,omitempty"`
	Padrao      *bool  `json:"padrao,omitempty"`
	Motivo      string `json:"motivo,omitempty"`
}

// TelaConfig é uma linha da matriz.
type TelaConfig struct {
	Codigo       string         `json:"codigo"`
	Rotulo       string         `json:"rotulo"`
	DadosDeAluno bool           `json:"dadosDeAluno"`
	Celulas      []CelulaConfig `json:"celulas"`
	Nota         *string        `json:"nota"`
}

// GrupoConfig agrupa telas na matriz.
type GrupoConfig struct {
	Rotulo string       `json:"rotulo"`
	Telas  []TelaConfig `json:"telas"`
}

// Configuracao é a resposta de GET e PUT /auditoria/configuracao.
type Configuracao struct {
	Versao              int            `json:"versao"`
	RetencaoAcessoMeses int            `json:"retencaoAcessoMeses"`
	AlteradoPor         *UsuarioBasico `json:"alteradoPor"`
	AlteradoEm          *string        `json:"alteradoEm"`
	Grupos              []GrupoConfig  `json:"grupos"`
}

// UsuarioBasico é id e nome de quem alterou a configuração.
type UsuarioBasico struct {
	ID   uuid.UUID `json:"id"`
	Nome string    `json:"nome"`
}

// CelulaReq é uma célula que o PUT quer fixar.
type CelulaReq struct {
	Tela   string `json:"tela"`
	Acao   string `json:"acao"`
	Ligado *bool  `json:"ligado"`
}

// GravarConfiguracaoReq é o corpo do PUT: substituição completa (célula ausente volta ao padrão).
type GravarConfiguracaoReq struct {
	Versao              int         `json:"versao"`
	RetencaoAcessoMeses int         `json:"retencaoAcessoMeses"`
	Celulas             []CelulaReq `json:"celulas"`
}

type chaveCel struct {
	tela string
	acao dominio.AcaoAuditoria
}

// efetivas devolve o valor efetivo (alterado ou padrão) de toda célula configurável do catálogo.
func (s *Servico) efetivas(alteradas map[chaveCel]bool) map[chaveCel]bool {
	out := map[chaveCel]bool{}
	for _, cod := range s.cat.Codigos() {
		t, _ := s.cat.Tela(cod)
		for _, a := range ordemColunas {
			cel, ok := t.Celulas[a]
			if !ok || !cel.Disponivel || cel.Obrigatoria {
				continue
			}
			v, alt := alteradas[chaveCel{cod, a}]
			if !alt {
				v = cel.PadraoLigado
			}
			out[chaveCel{cod, a}] = v
		}
	}
	return out
}

func mapaDeCelulas(cels []dominio.CelulaAuditoria) map[chaveCel]bool {
	m := make(map[chaveCel]bool, len(cels))
	for _, c := range cels {
		m[chaveCel{c.Tela, c.Acao}] = c.Ligado
	}
	return m
}

func (s *Servico) montarConfiguracao(p dominio.ParametrosAuditoria, cels []dominio.CelulaAuditoria) Configuracao {
	alt := mapaDeCelulas(cels)
	cfg := Configuracao{Versao: p.Versao, RetencaoAcessoMeses: p.RetencaoAcessoMeses, Grupos: []GrupoConfig{}}
	if p.AlteradoPor != nil {
		cfg.AlteradoPor = &UsuarioBasico{ID: *p.AlteradoPor, Nome: p.AlteradoPorNome}
	}
	if p.AlteradoEm != nil {
		e := p.AlteradoEm.UTC().Format("2006-01-02T15:04:05.000000Z")
		cfg.AlteradoEm = &e
	}
	for _, grupo := range gruposDaMatriz {
		g := GrupoConfig{Rotulo: grupo, Telas: []TelaConfig{}}
		for _, cod := range telasDoGrupo(grupo) {
			t, ok := s.cat.Tela(cod)
			if !ok {
				continue
			}
			tc := TelaConfig{Codigo: cod, Rotulo: t.Rotulo, DadosDeAluno: t.DadosAluno, Celulas: []CelulaConfig{}}
			if n := notaDaTela(cod); n != "" {
				tc.Nota = &n
			}
			for _, a := range ordemColunas {
				cel, ok := t.Celulas[a]
				if !ok || !cel.Disponivel {
					tc.Celulas = append(tc.Celulas, CelulaConfig{Acao: string(a)})
					continue
				}
				ligado, obrig, padrao := cel.PadraoLigado, cel.Obrigatoria, cel.PadraoLigado
				if v, ok := alt[chaveCel{cod, a}]; ok && !obrig {
					ligado = v
				}
				cc := CelulaConfig{Acao: string(a), Disponivel: true, Ligado: &ligado, Obrigatorio: &obrig, Padrao: &padrao}
				if obrig {
					cc.Motivo = motivoObrigatorio(s.cat, cod, a)
				}
				tc.Celulas = append(tc.Celulas, cc)
			}
			g.Telas = append(g.Telas, tc)
		}
		cfg.Grupos = append(cfg.Grupos, g)
	}
	return cfg
}

// LerConfiguracao devolve a matriz e a retenção, e grava o acesso obrigatório (contrato 8.4).
// A coordenação vê; só a administração altera (D-52, D-53).
func (s *Servico) LerConfiguracao(ctx context.Context, ator dominio.Ator) (Configuracao, error) {
	if err := exigirLeitura(ator); err != nil {
		return Configuracao{}, err
	}
	if err := s.acessar(ctx, ator, TelaAdminAuditoria, "auditoria_configuracao", uuid.Nil, nil); err != nil {
		return Configuracao{}, err
	}
	d := s.arm.Dados()
	p, err := d.LerParametrosAuditoria(ctx)
	if err != nil {
		return Configuracao{}, err
	}
	cels, err := d.LerCelulasAuditoria(ctx)
	if err != nil {
		return Configuracao{}, err
	}
	return s.montarConfiguracao(p, cels), nil
}

// validarCelulas confere o corpo e devolve só as células configuráveis cujo valor difere do
// padrão (a célula ausente vale o padrão). Células obrigatórias ligadas são aceitas e ignoradas.
func (s *Servico) validarCelulas(req []CelulaReq) (map[chaveCel]bool, error) {
	out := map[chaveCel]bool{}
	vistas := map[chaveCel]bool{}
	for i, c := range req {
		campo := "celulas." + strconv.Itoa(i)
		acao := dominio.AcaoAuditoria(c.Acao)
		cel, ok := s.cat.Celula(c.Tela, acao)
		if !ok || !slices.Contains(ordemColunas, acao) {
			return nil, errCelula.ComCampo(campo, "Tela inexistente ou ação não disponível nesta tela.")
		}
		if c.Ligado == nil {
			return nil, errCelula.ComCampo(campo, "Informe se a célula fica ligada.")
		}
		k := chaveCel{c.Tela, acao}
		if vistas[k] {
			return nil, errCelula.ComCampo(campo, "Célula repetida.")
		}
		vistas[k] = true
		if cel.Obrigatoria {
			if !*c.Ligado {
				return nil, errMinimo.ComCampo(campo, "Este registro faz parte do mínimo obrigatório e não pode ser desligado.")
			}
			continue
		}
		if *c.Ligado != cel.PadraoLigado {
			out[k] = *c.Ligado
		}
	}
	return out, nil
}

func valoresDaMudanca(chaves []chaveCel, m map[chaveCel]bool) []map[string]any {
	out := make([]map[string]any, 0, len(chaves))
	for _, k := range chaves {
		out = append(out, map[string]any{"tela": k.tela, "acao": string(k.acao), "ligado": m[k]})
	}
	return out
}

// GravarConfiguracao substitui a matriz e a retenção (só a administração). Numa transação:
// confere a versão, troca as linhas e grava a alteração obrigatória com os valores que mudaram.
// Só depois do COMMIT a política em memória é trocada.
func (s *Servico) GravarConfiguracao(ctx context.Context, ator dominio.Ator, req GravarConfiguracaoReq) (Configuracao, error) {
	if err := exigirAlteracao(ator); err != nil {
		return Configuracao{}, err
	}
	novas, err := s.validarCelulas(req.Celulas)
	if err != nil {
		return Configuracao{}, err
	}
	if req.RetencaoAcessoMeses < 1 || req.RetencaoAcessoMeses > 60 {
		return Configuracao{}, errRetencao.ComCampo("retencaoAcessoMeses", "Informe de 1 a 60 meses.")
	}
	agora := s.relogio().UTC()
	var mudou bool
	var salvas []dominio.CelulaAuditoria
	err = s.arm.EmTransacao(ctx, func(d Dados) error {
		p, err := d.LerParametrosAuditoria(ctx)
		if err != nil {
			return err
		}
		if p.Versao != req.Versao {
			return dominio.ErrConfiguracaoDesatualizada
		}
		atuais, err := d.LerCelulasAuditoria(ctx)
		if err != nil {
			return err
		}
		antes, depois := s.efetivas(mapaDeCelulas(atuais)), s.efetivas(novas)
		var mudadas []chaveCel
		for k, v := range depois {
			if antes[k] != v {
				mudadas = append(mudadas, k)
			}
		}
		sort.Slice(mudadas, func(i, j int) bool {
			if mudadas[i].tela != mudadas[j].tela {
				return mudadas[i].tela < mudadas[j].tela
			}
			return mudadas[i].acao < mudadas[j].acao
		})
		retencaoMudou := req.RetencaoAcessoMeses != p.RetencaoAcessoMeses
		if len(mudadas) == 0 && !retencaoMudou {
			salvas = atuais
			return nil
		}
		mudou = true
		if _, err := d.AtualizarParametrosAuditoria(ctx, req.RetencaoAcessoMeses, req.Versao, ator.UsuarioID, agora); err != nil {
			return err
		}
		salvas = salvas[:0]
		for k, v := range novas {
			salvas = append(salvas, dominio.CelulaAuditoria{Tela: k.tela, Acao: k.acao, Ligado: v,
				AlteradoPor: ator.UsuarioID, AlteradoEm: agora})
		}
		sort.Slice(salvas, func(i, j int) bool {
			if salvas[i].Tela != salvas[j].Tela {
				return salvas[i].Tela < salvas[j].Tela
			}
			return salvas[i].Acao < salvas[j].Acao
		})
		if err := d.SubstituirCelulasAuditoria(ctx, salvas); err != nil {
			return err
		}
		vAntes := map[string]any{"celulas": valoresDaMudanca(mudadas, antes)}
		vDepois := map[string]any{"celulas": valoresDaMudanca(mudadas, depois)}
		if retencaoMudou {
			vAntes["retencaoAcessoMeses"] = p.RetencaoAcessoMeses
			vDepois["retencaoAcessoMeses"] = req.RetencaoAcessoMeses
		}
		reg := ator.NovoRegistro("auditoria_configuracao", uuid.Nil, dominio.AcaoAlteracao, vAntes, vDepois)
		reg.Tela = TelaAdminAuditoria
		prep, ok, err := s.motor.PrepararComErro(reg)
		if err != nil {
			return fmt.Errorf("preparar auditoria da configuração: %w", err)
		}
		if !ok {
			return fmt.Errorf("auditoria da configuração não gerada")
		}
		return d.RegistrarAuditoria(ctx, prep)
	})
	if err != nil {
		return Configuracao{}, err
	}
	if mudou {
		s.pol.Substituir(paraPolitica(salvas))
	}
	d := s.arm.Dados()
	p, err := d.LerParametrosAuditoria(ctx)
	if err != nil {
		return Configuracao{}, err
	}
	cels, err := d.LerCelulasAuditoria(ctx)
	if err != nil {
		return Configuracao{}, err
	}
	return s.montarConfiguracao(p, cels), nil
}

// ExigirAlteracao confere, antes de qualquer outra coisa, se o ator pode alterar a configuração:
// quem não vê a auditoria recebe 404; a coordenação, que vê, recebe 403; só a administração passa.
func ExigirAlteracao(ator dominio.Ator) error { return exigirAlteracao(ator) }
