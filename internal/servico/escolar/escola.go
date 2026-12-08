package escolar

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/autorizacao"
	"alcance/internal/servico/perfil"
	"alcance/internal/servico/perfilavaliacao"
)

// Escola devolve os dados da escola (qualquer usuário autenticado).
func (s *Servico) Escola(ctx context.Context) (dominio.Escola, error) {
	return s.armazem.Dados().Escola(ctx)
}

// AtualizarEscola grava os dados institucionais (RF-ADM-03). Só administrador. Os critérios de avaliação
// (RF-ADM-04, ADR-0009) são do perfil de avaliação do ano letivo (M8, ADR-0017).
func (s *Servico) AtualizarEscola(ctx context.Context, ator dominio.Ator, e dominio.Escola) (dominio.Escola, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Escola{}, err
	}
	var v validacao
	e.Nome = v.texto("nome", e.Nome, true, 160)
	e.CNPJ = v.texto("cnpj", e.CNPJ, false, 18)
	e.Endereco = v.texto("endereco", e.Endereco, false, 300)
	if err := v.resultado(); err != nil {
		return dominio.Escola{}, err
	}
	var resultado dominio.Escola
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		antes, err := d.Escola(ctx)
		if err != nil {
			return err
		}
		e.ID = antes.ID
		if err := d.AtualizarEscola(ctx, e); err != nil {
			return err
		}
		resultado = e
		return auditar(ctx, d, ator, "escola", e.ID, dominio.AcaoAlteracao, antes, e)
	})
	return resultado, err
}

// Disciplinas lista o catálogo (qualquer usuário autenticado).
func (s *Servico) Disciplinas(ctx context.Context, incluirInativas bool) ([]dominio.Disciplina, error) {
	return s.armazem.Dados().Disciplinas(ctx, incluirInativas)
}

// AlteracaoDisciplina traz só os campos enviados (PATCH).
type AlteracaoDisciplina struct {
	Nome             *string `json:"nome"`
	AreaConhecimento *string `json:"areaConhecimento"`
	Ordem            *int    `json:"ordem"`
	Ativa            *bool   `json:"ativa"`
}

// CriarDisciplina inclui uma disciplina no catálogo (RF-ADM-02). Só administrador.
func (s *Servico) CriarDisciplina(ctx context.Context, ator dominio.Ator, nova AlteracaoDisciplina) (dominio.Disciplina, error) {
	ativa := true
	nova.Ativa = &ativa
	return s.salvarDisciplina(ctx, ator, uuid.Nil, nova)
}

// AlterarDisciplina altera nome, área, ordem ou situação. Só administrador.
func (s *Servico) AlterarDisciplina(ctx context.Context, ator dominio.Ator, id uuid.UUID, alt AlteracaoDisciplina) (dominio.Disciplina, error) {
	return s.salvarDisciplina(ctx, ator, id, alt)
}

func (s *Servico) salvarDisciplina(ctx context.Context, ator dominio.Ator, id uuid.UUID, alt AlteracaoDisciplina) (dominio.Disciplina, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.Disciplina{}, err
	}
	var resultado dominio.Disciplina
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		var antes *dominio.Disciplina
		disc := dominio.Disciplina{Ativa: true}
		if id != uuid.Nil {
			atual, err := d.DisciplinaPorID(ctx, id)
			if err != nil {
				return err
			}
			antes, disc = &atual, atual
		}
		var v validacao
		if alt.Nome != nil || id == uuid.Nil {
			disc.Nome = v.texto("nome", deref(alt.Nome), true, 60)
		}
		if alt.AreaConhecimento != nil {
			disc.AreaConhecimento = v.texto("areaConhecimento", *alt.AreaConhecimento, false, 80)
		}
		if alt.Ordem != nil {
			if *alt.Ordem < 0 || *alt.Ordem > 999 {
				v.erro("ordem", "Use um número de 0 a 999.")
			}
			disc.Ordem = *alt.Ordem
		}
		if alt.Ativa != nil {
			disc.Ativa = *alt.Ativa
		}
		if err := v.resultado(); err != nil {
			return err
		}
		novoID, err := d.SalvarDisciplina(ctx, disc)
		if err != nil {
			return err
		}
		disc.ID = novoID
		resultado = disc
		acao := dominio.AcaoAlteracao
		var anterior any
		if antes == nil {
			acao = dominio.AcaoCadastro
		} else {
			anterior = antes
		}
		return auditar(ctx, d, ator, "disciplina", novoID, acao, anterior, disc)
	})
	return resultado, err
}

// AnosLetivos lista os anos com seus períodos (qualquer usuário autenticado).
func (s *Servico) AnosLetivos(ctx context.Context) ([]dominio.AnoLetivo, error) {
	anos, err := s.armazem.Dados().AnosLetivos(ctx)
	if anos == nil {
		anos = []dominio.AnoLetivo{}
	}
	return anos, err
}

var errPeriodos = regraViolada("PERIODOS_INVALIDOS",
	"Informe de 2 a 6 períodos, em ordem, sem sobreposição e dentro do ano letivo.")

// validarPeriodos confere RF-CAL-01 e o contrato do M8 (10.3): de 2 a 6 períodos numerados a
// partir de 1, em ordem, sem sobreposição e dentro do ano. A quantidade não precisa ser a do
// modelo: o modelo Brasil só a sugere (4) na tela.
func validarPeriodos(ano int, bs []dominio.Periodo) ([]dominio.Periodo, error) {
	if len(bs) < dominio.MinPeriodos || len(bs) > dominio.MaxPeriodos {
		return nil, errPeriodos
	}
	ordenados := slices.Clone(bs)
	slices.SortFunc(ordenados, func(a, b dominio.Periodo) int { return a.Numero - b.Numero })
	// Chaves de campo no formato períodos.N.campo (inicio, fim, diasPrevistos),
	// para a tela marcar exatamente o campo com erro (revisão de design do M1).
	for i, b := range ordenados {
		campo := func(nome string) string { return "periodos." + itoa(i+1) + "." + nome }
		switch {
		case b.Numero != i+1:
			return nil, errPeriodos.ComCampo("periodos", "Os períodos precisam ser numerados de 1 a "+itoa(len(ordenados))+".")
		case b.Inicio.IsZero():
			return nil, errPeriodos.ComCampo(campo("inicio"), "Informe o início.")
		case b.Fim.IsZero() || b.Fim.Before(b.Inicio.Time):
			return nil, errPeriodos.ComCampo(campo("fim"), "O fim precisa ser igual ou posterior ao início.")
		case b.Inicio.Year() != ano:
			return nil, errPeriodos.ComCampo(campo("inicio"), "A data precisa estar dentro do ano letivo.")
		case b.Fim.Year() != ano:
			return nil, errPeriodos.ComCampo(campo("fim"), "A data precisa estar dentro do ano letivo.")
		case i > 0 && !b.Inicio.After(ordenados[i-1].Fim.Time):
			return nil, errPeriodos.ComCampo(campo("inicio"), "O bimestre começa antes do fim do anterior.")
		case b.DiasPrevistos != nil && (*b.DiasPrevistos < 0 || *b.DiasPrevistos > 200):
			return nil, errPeriodos.ComCampo(campo("diasPrevistos"), "Dias previstos de 0 a 200.")
		}
	}
	return ordenados, nil
}

var errModeloInvalido = regraViolada("MODELO_INVALIDO", "Modelo de perfil de avaliação desconhecido.").
	ComCampo("modelo", "Escolha um dos modelos disponíveis.")

// CriarAnoLetivo cadastra o ano com os seus períodos (RF-CAL-01; de 2 a 6, M8) e, na mesma
// transação, o perfil de avaliação do ano, copiado do modelo pedido (o Brasil, se vazio). Só
// administrador. Modelo desconhecido: 422 MODELO_INVALIDO.
func (s *Servico) CriarAnoLetivo(ctx context.Context, ator dominio.Ator, a dominio.AnoLetivo) (dominio.AnoLetivo, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.AnoLetivo{}, err
	}
	if a.Ano < 2000 || a.Ano > 2100 {
		return dominio.AnoLetivo{}, (&validacao{campos: map[string]string{"ano": "Ano inválido."}}).resultado()
	}
	modelo, ok := perfil.ModeloPorCodigo(a.Modelo)
	if !ok {
		return dominio.AnoLetivo{}, errModeloInvalido
	}
	bs, err := validarPeriodos(a.Ano, a.Periodos)
	if err != nil {
		return dominio.AnoLetivo{}, err
	}
	a.Periodos = bs
	var resultado dominio.AnoLetivo
	err = s.armazem.EmTransacao(ctx, func(d Dados) error {
		id, err := d.CriarAnoLetivo(ctx, a)
		if err != nil {
			return err
		}
		if resultado, err = d.AnoLetivoPorID(ctx, id); err != nil {
			return err
		}
		if err := auditar(ctx, d, ator, "ano_letivo", id, dominio.AcaoCadastro, nil, resultado); err != nil {
			return err
		}
		perfilID, err := d.CriarPerfil(ctx, id, modelo, ator.UsuarioID)
		if err != nil {
			return err
		}
		// Valor novo do perfil: todos os campos, mais a versão e o modelo (contrato do M8, 9.1).
		campos := perfilavaliacao.CamposParaAuditoria(modelo, resultado.Periodos)
		campos["versao"], campos["modeloOrigem"] = modelo.Versao, modelo.ModeloOrigem
		return auditar(ctx, d, ator, "perfil_avaliacao", perfilID, dominio.AcaoCadastro, nil, campos)
	})
	return resultado, err
}

var errPeriodoEmUso = regraViolada("PERIODO_EM_USO", "O período tem objetivos, dias letivos ou fechamento e não pode ser removido.")

var errPerfilTravado = regraViolada("PERFIL_TRAVADO", "A quantidade de períodos não pode mudar depois da primeira avaliação do ano.").
	ComCampo("periodos.quantidade", "Não pode mudar depois da primeira avaliação do ano.")

// mudarQuantidadeDePeriodos acrescenta ou remove períodos do fim (contrato do M8, 10.3). Só com o
// perfil destravado (PERFIL_TRAVADO); remover período com objetivo, dia letivo ou fechamento é
// PERIODO_EM_USO. Sobe a versão do perfil e audita o fato. Roda na transação de AtualizarPeriodos,
// com o ano e o perfil travados.
func mudarQuantidadeDePeriodos(ctx context.Context, d Dados, ator dominio.Ator, antes dominio.AnoLetivo, novos []dominio.Periodo) error {
	p, err := d.PerfilDoAnoParaAtualizar(ctx, antes.ID)
	if err != nil {
		return err
	}
	if p.TravadoEm != nil {
		return errPerfilTravado
	}
	for n := len(novos) + 1; n <= len(antes.Periodos); n++ {
		emUso, err := d.PeriodoEmUso(ctx, antes.ID, n)
		if err != nil {
			return err
		}
		if emUso {
			return errPeriodoEmUso
		}
	}
	for n := len(antes.Periodos); n > len(novos); n-- {
		if err := d.RemoverPeriodo(ctx, antes.ID, n); err != nil {
			return err
		}
	}
	for n := len(antes.Periodos) + 1; n <= len(novos); n++ {
		if err := d.InserirPeriodo(ctx, antes.ID, novos[n-1]); err != nil {
			return err
		}
	}
	versao, err := d.SubirVersaoDoPerfil(ctx, p.ID, ator.UsuarioID)
	if err != nil {
		return err
	}
	return d.RegistrarAuditoria(ctx, ator.NovoRegistro("perfil_avaliacao", p.ID, dominio.AcaoAlteracao,
		map[string]any{"periodos.quantidade": len(antes.Periodos), "versao": p.Versao},
		map[string]any{"periodos.quantidade": len(novos), "versao": versao}))
}

// AtualizarPeriodos altera as datas dos períodos de um ano. Recusa a mudança
// se algum dia letivo já cadastrado ficaria fora do seu período.
func (s *Servico) AtualizarPeriodos(ctx context.Context, ator dominio.Ator, anoLetivoID uuid.UUID, bs []dominio.Periodo) (dominio.AnoLetivo, error) {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return dominio.AnoLetivo{}, err
	}
	var resultado dominio.AnoLetivo
	err := s.armazem.EmTransacao(ctx, func(d Dados) error {
		if err := d.TravarAnoLetivo(ctx, anoLetivoID); err != nil {
			return err
		}
		antes, err := d.AnoLetivoPorID(ctx, anoLetivoID)
		if err != nil {
			return err
		}
		ordenados, err := validarPeriodos(antes.Ano, bs)
		if err != nil {
			return err
		}
		if len(ordenados) != len(antes.Periodos) {
			if err := mudarQuantidadeDePeriodos(ctx, d, ator, antes, ordenados); err != nil {
				return err
			}
		}
		if err := d.AtualizarPeriodos(ctx, anoLetivoID, ordenados); err != nil {
			return err
		}
		if err := d.RederivarPeriodos(ctx, anoLetivoID); err != nil {
			return err
		}
		fora, err := d.DiasForaDosPeriodos(ctx, anoLetivoID)
		if err != nil {
			return err
		}
		if fora > 0 {
			return regraViolada("DIAS_FORA_DOS_PERIODOS",
				"Há "+itoa(fora)+" dia(s) letivo(s) cadastrado(s) que ficariam fora do seu bimestre. Ajuste o calendário antes.")
		}
		if resultado, err = d.AnoLetivoPorID(ctx, anoLetivoID); err != nil {
			return err
		}
		return auditar(ctx, d, ator, "ano_letivo", anoLetivoID, dominio.AcaoAlteracao, antes, resultado)
	})
	return resultado, err
}

// ConfiguracaoSMTP lê os parâmetros de e-mail (qualquer administrador autenticado).
// A senha é retornada vazia para não expor o valor ao cliente.
func (s *Servico) ConfiguracaoSMTP(ctx context.Context) (dominio.ConfiguracaoSMTP, error) {
	cfg, err := s.armazem.Dados().ConfiguracaoSMTP(ctx)
	if err != nil {
		return cfg, err
	}
	cfg.Senha = "" // nunca expõe a senha via API
	return cfg, nil
}

// AtualizarConfiguracaoSMTP grava os parâmetros de e-mail. Só administrador.
func (s *Servico) AtualizarConfiguracaoSMTP(ctx context.Context, ator dominio.Ator, cfg dominio.ConfiguracaoSMTP) error {
	if err := autorizacao.ExigirAdmin(ator); err != nil {
		return err
	}
	var v validacao
	cfg.Host = v.texto("host", cfg.Host, true, 253)
	cfg.NomeRemetente = v.texto("nomeRemetente", cfg.NomeRemetente, true, 100)
	cfg.EmailRemetente = v.texto("emailRemetente", cfg.EmailRemetente, true, 254)
	if cfg.Porta < 1 || cfg.Porta > 65535 {
		v.erro("porta", "Informe uma porta de 1 a 65535.")
	}
	if err := v.resultado(); err != nil {
		return err
	}
	// Se a senha vier vazia, preserva o valor atual do banco.
	if cfg.Senha == "" {
		atual, err := s.armazem.Dados().ConfiguracaoSMTP(ctx)
		if err != nil {
			return err
		}
		cfg.Senha = atual.Senha
	}
	return s.armazem.Dados().AtualizarConfiguracaoSMTP(ctx, cfg)
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// periodoDaData encontra o período que contém a data (RF-CAL-03).
func periodoDaData(bs []dominio.Periodo, data dominio.Data) (dominio.Periodo, bool) {
	for _, b := range bs {
		if b.Contem(data) {
			return b, true
		}
	}
	return dominio.Periodo{}, false
}

// diasEntre gera as datas do intervalo nos dias da semana pedidos (1 = segunda ... 6 = sábado, 7 = domingo).
func diasEntre(inicio, fim dominio.Data, diasSemana []int) []dominio.Data {
	quer := map[time.Weekday]bool{}
	for _, d := range diasSemana {
		quer[time.Weekday(d%7)] = true
	}
	var datas []dominio.Data
	for t := inicio.Time; !t.After(fim.Time); t = t.AddDate(0, 0, 1) {
		if quer[t.Weekday()] {
			datas = append(datas, dominio.Data{Time: t})
		}
	}
	return datas
}
