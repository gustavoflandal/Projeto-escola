package repositorio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// Perfil de avaliação (M8, contrato docs/arquitetura/marcos/m8-perfil-de-avaliacao.md, seção 3).
// O repositório só executa SQL: a validação, a trava lógica e a auditoria são do serviço.

var errPerfilNaoEncontrado = dominio.NovoErro(dominio.TipoNaoEncontrado, "ANO_LETIVO_NAO_ENCONTRADO", "Ano letivo não encontrado.")

var errAnoSemPerfil = dominio.NovoErro(dominio.TipoNaoEncontrado, "PERFIL_NAO_ENCONTRADO", "O ano letivo da turma não tem perfil de avaliação.")

// faixaBanco e conceitoBanco são o formato de faixas_conversao e conceitos em jsonb (3.1):
// números JSON, e não texto. A leitura aceita as duas formas.
type faixaBanco struct {
	PercentualDe json.Number `json:"percentualDe"`
	Nota         json.Number `json:"nota"`
}

type conceitoBanco struct {
	NotaDe json.Number `json:"notaDe"`
	Rotulo string      `json:"rotulo"`
}

func numeroJSON(d decimal.Decimal) json.Number { return json.Number(d.String()) }

// faixasParaBanco codifica as faixas. A lista nula vira "[]": a coluna é NOT NULL.
func faixasParaBanco(fs []dominio.FaixaConversao) ([]byte, error) {
	itens := make([]faixaBanco, len(fs))
	for i, f := range fs {
		itens[i] = faixaBanco{PercentualDe: numeroJSON(f.PercentualDe), Nota: numeroJSON(f.Nota)}
	}
	b, err := json.Marshal(itens)
	if err != nil {
		return nil, fmt.Errorf("codificar faixas: %w", err)
	}
	return b, nil
}

// conceitosParaBanco codifica os conceitos. Em perfil_avaliacao a lista nula vira "[]"; em
// perfil_avaliacao_serie, nula é "herda" (NULL) e vazia é "substitui por lista vazia".
func conceitosParaBanco(cs []dominio.ConceitoNota) ([]byte, error) {
	itens := make([]conceitoBanco, len(cs))
	for i, c := range cs {
		itens[i] = conceitoBanco{NotaDe: numeroJSON(c.NotaDe), Rotulo: c.Rotulo}
	}
	b, err := json.Marshal(itens)
	if err != nil {
		return nil, fmt.Errorf("codificar conceitos: %w", err)
	}
	return b, nil
}

// modalidadesDoBanco converte a lista de códigos em modalidades.
func modalidadesDoBanco(codigos []string) []dominio.ModalidadeAvaliacao {
	out := make([]dominio.ModalidadeAvaliacao, len(codigos))
	for i, c := range codigos {
		out[i] = dominio.ModalidadeAvaliacao(c)
	}
	return out
}

// modalidadesParaBanco devolve os códigos como texto; o SQL converte com ::text[]::modalidade_avaliacao[].
func modalidadesParaBanco(ms []dominio.ModalidadeAvaliacao) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = string(m)
	}
	return out
}

func decimalDe(n json.Number) (decimal.Decimal, error) { return decimal.NewFromString(n.String()) }

func faixasDoBanco(raw []byte) ([]dominio.FaixaConversao, error) {
	var itens []faixaBanco
	if err := json.Unmarshal(raw, &itens); err != nil {
		return nil, fmt.Errorf("ler faixas: %w", err)
	}
	out := make([]dominio.FaixaConversao, len(itens))
	for i, it := range itens {
		pct, err := decimalDe(it.PercentualDe)
		if err != nil {
			return nil, fmt.Errorf("ler faixa %d: %w", i, err)
		}
		nota, err := decimalDe(it.Nota)
		if err != nil {
			return nil, fmt.Errorf("ler faixa %d: %w", i, err)
		}
		out[i] = dominio.FaixaConversao{PercentualDe: pct, Nota: nota}
	}
	return out, nil
}

// conceitosDoBanco devolve sempre uma fatia não nula (lista vazia, e não "herda"); quem lê
// um ajuste por série converte o NULL do banco em nil antes de chamar.
func conceitosDoBanco(raw []byte) ([]dominio.ConceitoNota, error) {
	var itens []conceitoBanco
	if err := json.Unmarshal(raw, &itens); err != nil {
		return nil, fmt.Errorf("ler conceitos: %w", err)
	}
	out := make([]dominio.ConceitoNota, len(itens))
	for i, it := range itens {
		n, err := decimalDe(it.NotaDe)
		if err != nil {
			return nil, fmt.Errorf("ler conceito %d: %w", i, err)
		}
		out[i] = dominio.ConceitoNota{NotaDe: n, Rotulo: it.Rotulo}
	}
	return out, nil
}

const colunasPerfil = `p.id, p.ano_letivo_id, p.modelo_origem, p.versao, p.travado_em, p.escala_minima, p.escala_maxima,
	p.casas_decimais, p.conversao, p.faixas_conversao, p.criterio_denominador::text, p.criterio_media_anual::text,
	p.media_final, p.nota_aprovacao, p.base_aprovacao, p.permite_reprovacao, p.frequencia_minima,
	p.falta_justificada_conta, p.expressao, p.conceitos, p.ajuste_final, p.ajuste_final_limite,
	p.modalidades::text[], p.modalidade_padrao::text, p.mista_peso_objetivos, p.mista_peso_notas,
	p.recuperacao_periodo, p.recuperacao_teto, p.recuperacao_peso_periodo, p.recuperacao_peso_recuperacao,
	p.recuperacao_elegibilidade, p.exame_oportunidades, p.exame_nota_final, p.exame_nota_aprovacao,
	p.exame_peso_media, p.exame_peso_exame`

// blocosM9b são as dez colunas do M9b de perfil_avaliacao como o banco as devolve (contrato do M9, 4.2): o bloco da
// recuperação e o do exame final.
type blocosM9b struct {
	recForma, recElegib, exForma string
	recTeto, exNotaAprovacao     *decimal.Decimal
	recPesoP, recPesoR           int16
	exOportunidades              int16
	exPesoM, exPesoE             int16
}

// destinos são os alvos do Scan, na ordem de colunasPerfil.
func (b *blocosM9b) destinos() []any {
	return []any{&b.recForma, &b.recTeto, &b.recPesoP, &b.recPesoR, &b.recElegib, &b.exOportunidades, &b.exForma,
		&b.exNotaAprovacao, &b.exPesoM, &b.exPesoE}
}

// paraPerfil escreve os dois blocos no perfil.
func (b blocosM9b) paraPerfil(p *dominio.PerfilAvaliacao) {
	p.Recuperacao = dominio.RecuperacaoPeriodo{Forma: dominio.FormaRecuperacao(b.recForma), Teto: b.recTeto,
		PesoPeriodo: int(b.recPesoP), PesoRecuperacao: int(b.recPesoR), Elegibilidade: dominio.ElegibilidadeRecuperacao(b.recElegib)}
	p.Exame = dominio.ExameFinal{Oportunidades: int(b.exOportunidades), NotaFinal: dominio.FormaNotaExame(b.exForma),
		NotaAprovacao: b.exNotaAprovacao, PesoMedia: int(b.exPesoM), PesoExame: int(b.exPesoE)}
}

// blocosDoPerfil são os valores dos dois blocos para gravar. Os pesos de um perfil montado à mão (zero) valem 1, como
// calculo.PesoEfetivo: o banco exige de 1 a 10.
func blocosDoPerfil(p dominio.PerfilAvaliacao) (forma string, teto *decimal.Decimal, pesoP, pesoR int, elegib string, oport int, exForma string, exNota *decimal.Decimal, pesoM, pesoE int) {
	r, x := p.Recuperacao, p.Exame
	forma, elegib, exForma = string(r.Forma), string(r.Elegibilidade), string(x.NotaFinal)
	if forma == "" {
		forma = string(dominio.RecuperacaoNenhuma)
	}
	if elegib == "" {
		elegib = string(dominio.RecuperacaoTodos)
	}
	if exForma == "" {
		exForma = string(dominio.ExameNotaDoExame)
	}
	return forma, r.Teto, pesoUm(r.PesoPeriodo), pesoUm(r.PesoRecuperacao), elegib, x.Oportunidades, exForma, x.NotaAprovacao,
		pesoUm(x.PesoMedia), pesoUm(x.PesoExame)
}

// blocosSerieM9b são as dez colunas do M9b de perfil_avaliacao_serie: cada bloco vem inteiro ou todo nulo (herda o do
// ano), e o teto e a nota própria são anuláveis dentro do bloco presente (contrato do M9, 4.2).
type blocosSerieM9b struct {
	recForma, recElegib, exForma *string
	recTeto, exNotaAprovacao     *decimal.Decimal
	recPesoP, recPesoR           *int16
	exOportunidades              *int16
	exPesoM, exPesoE             *int16
}

func (b *blocosSerieM9b) destinos() []any {
	return []any{&b.recForma, &b.recTeto, &b.recPesoP, &b.recPesoR, &b.recElegib, &b.exOportunidades, &b.exForma,
		&b.exNotaAprovacao, &b.exPesoM, &b.exPesoE}
}

// paraAjuste escreve no ajuste os blocos presentes; o ausente fica nil (herda o do ano).
func (b blocosSerieM9b) paraAjuste(a *dominio.AjusteSerie) {
	if b.recForma != nil && b.recPesoP != nil && b.recPesoR != nil && b.recElegib != nil {
		a.Recuperacao = &dominio.RecuperacaoPeriodo{Forma: dominio.FormaRecuperacao(*b.recForma), Teto: b.recTeto,
			PesoPeriodo: int(*b.recPesoP), PesoRecuperacao: int(*b.recPesoR),
			Elegibilidade: dominio.ElegibilidadeRecuperacao(*b.recElegib)}
	}
	if b.exForma != nil && b.exOportunidades != nil && b.exPesoM != nil && b.exPesoE != nil {
		a.Exame = &dominio.ExameFinal{Oportunidades: int(*b.exOportunidades), NotaFinal: dominio.FormaNotaExame(*b.exForma),
			NotaAprovacao: b.exNotaAprovacao, PesoMedia: int(*b.exPesoM), PesoExame: int(*b.exPesoE)}
	}
}

// valoresSerieM9b são as dez colunas do ajuste para gravar, na ordem de blocosSerieM9b.destinos; bloco nil é NULL.
func valoresSerieM9b(a dominio.AjusteSerie) []any {
	v := make([]any, 10)
	if r := a.Recuperacao; r != nil {
		forma, elegib := string(r.Forma), string(r.Elegibilidade)
		if forma == "" {
			forma = string(dominio.RecuperacaoNenhuma)
		}
		if elegib == "" {
			elegib = string(dominio.RecuperacaoTodos)
		}
		v[0], v[1], v[2], v[3], v[4] = forma, r.Teto, pesoUm(r.PesoPeriodo), pesoUm(r.PesoRecuperacao), elegib
	}
	if x := a.Exame; x != nil {
		forma := string(x.NotaFinal)
		if forma == "" {
			forma = string(dominio.ExameNotaDoExame)
		}
		v[5], v[6], v[7], v[8], v[9] = x.Oportunidades, forma, x.NotaAprovacao, pesoUm(x.PesoMedia), pesoUm(x.PesoExame)
	}
	return v
}

// pesoUm é o peso 0 (não informado) valendo 1.
func pesoUm(p int) int {
	if p == 0 {
		return 1
	}
	return p
}

func lerPerfil(row pgx.Row) (dominio.PerfilAvaliacao, error) {
	var p dominio.PerfilAvaliacao
	var casas int16
	var conversao, denominador, mediaAnual, mediaFinal, base, expressao, ajuste string
	var faixas, conceitos []byte
	var modalidades []string
	var padrao string
	var m9b blocosM9b
	destinos := append([]any{&p.ID, &p.AnoLetivoID, &p.ModeloOrigem, &p.Versao, &p.TravadoEm, &p.EscalaMinima,
		&p.EscalaMaxima, &casas, &conversao, &faixas, &denominador, &mediaAnual, &mediaFinal, &p.NotaAprovacao,
		&base, &p.PermiteReprovacao, &p.FrequenciaMinima, &p.FaltaJustificadaConta, &expressao, &conceitos,
		&ajuste, &p.LimiteAjuste, &modalidades, &padrao, &p.MistaPesoObjetivos, &p.MistaPesoNotas}, m9b.destinos()...)
	if err := row.Scan(destinos...); err != nil {
		return p, err
	}
	m9b.paraPerfil(&p)
	p.Modalidades, p.ModalidadePadrao = modalidadesDoBanco(modalidades), dominio.ModalidadeAvaliacao(padrao)
	p.Casas = int32(casas)
	p.Conversao = dominio.FormaConversao(conversao)
	p.Denominador = dominio.CriterioDenominador(denominador)
	p.MediaAnual = dominio.CriterioMediaAnual(mediaAnual)
	p.MediaFinal = dominio.FormaMediaFinal(mediaFinal)
	p.BaseAprovacao = dominio.BaseAprovacao(base)
	p.Expressao = dominio.ExpressaoNota(expressao)
	p.Ajuste = dominio.ModoAjusteNotaFinal(ajuste)
	var err error
	if p.Faixas, err = faixasDoBanco(faixas); err != nil {
		return p, err
	}
	if p.Conceitos, err = conceitosDoBanco(conceitos); err != nil {
		return p, err
	}
	return p, nil
}

// perfilDoAno lê o perfil do ano com os ajustes por série. A cláusula final é "" ou
// " FOR UPDATE OF p" (constante do código, nunca valor externo).
func (r *Repos) perfilDoAno(ctx context.Context, anoLetivoID uuid.UUID, travar string) (dominio.PerfilAvaliacao, error) {
	p, err := lerPerfil(r.ex.QueryRow(ctx,
		`SELECT `+colunasPerfil+` FROM perfil_avaliacao p WHERE p.ano_letivo_id = $1`+travar, anoLetivoID))
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errPerfilNaoEncontrado
	}
	if err != nil {
		return p, fmt.Errorf("ler perfil de avaliação: %w", err)
	}
	if p.AjustesSerie, err = r.ajustesDoPerfil(ctx, p.ID); err != nil {
		return p, err
	}
	return p, nil
}

// PerfilDoAno lê o perfil do ano letivo com os ajustes por série, sem bloqueio.
func (r *Repos) PerfilDoAno(ctx context.Context, anoLetivoID uuid.UUID) (dominio.PerfilAvaliacao, error) {
	return r.perfilDoAno(ctx, anoLetivoID, "")
}

// PerfilDoAnoParaAtualizar lê o perfil do ano com FOR UPDATE: o PUT do perfil, a criação de
// turma com série e a mudança da quantidade de períodos se serializam com a trava da primeira
// avaliação (contrato do M8, 15.2). Só vale dentro de uma transação.
func (r *Repos) PerfilDoAnoParaAtualizar(ctx context.Context, anoLetivoID uuid.UUID) (dominio.PerfilAvaliacao, error) {
	return r.perfilDoAno(ctx, anoLetivoID, " FOR UPDATE OF p")
}

func (r *Repos) ajustesDoPerfil(ctx context.Context, perfilID uuid.UUID) ([]dominio.AjusteSerie, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT id, nome, nivel_ensino, ano_de, ano_ate, nota_aprovacao, base_aprovacao, permite_reprovacao,
		       expressao, conceitos, ajuste_final, ajuste_final_limite,
		       recuperacao_periodo, recuperacao_teto, recuperacao_peso_periodo, recuperacao_peso_recuperacao,
		       recuperacao_elegibilidade, exame_oportunidades, exame_nota_final, exame_nota_aprovacao,
		       exame_peso_media, exame_peso_exame
		FROM perfil_avaliacao_serie WHERE perfil_avaliacao_id = $1
		ORDER BY nivel_ensino, ano_de, ano_ate, lower(nome)`, perfilID)
	if err != nil {
		return nil, fmt.Errorf("listar ajustes por série: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (dominio.AjusteSerie, error) {
		var a dominio.AjusteSerie
		var nivel string
		var de, ate int16
		var base, expressao, ajuste *string
		var conceitos []byte
		var b blocosSerieM9b
		destinos := append([]any{&a.ID, &a.Nome, &nivel, &de, &ate, &a.NotaAprovacao, &base, &a.PermiteReprovacao,
			&expressao, &conceitos, &ajuste, &a.LimiteAjuste}, b.destinos()...)
		if err := row.Scan(destinos...); err != nil {
			return a, err
		}
		b.paraAjuste(&a)
		a.Nivel, a.AnoDe, a.AnoAte = dominio.NivelEnsino(nivel), int(de), int(ate)
		if base != nil {
			b := dominio.BaseAprovacao(*base)
			a.BaseAprovacao = &b
		}
		if expressao != nil {
			e := dominio.ExpressaoNota(*expressao)
			a.Expressao = &e
		}
		if ajuste != nil {
			m := dominio.ModoAjusteNotaFinal(*ajuste)
			a.Ajuste = &m
		}
		// NULL = herda (fatia nula); "[]" = substitui por lista vazia (fatia vazia, não nula).
		if conceitos != nil {
			var err error
			if a.Conceitos, err = conceitosDoBanco(conceitos); err != nil {
				return a, err
			}
		}
		return a, nil
	})
}

// CriarPerfil insere o perfil de um ano novo (versão 1, destravado) e devolve o id. Os ajustes
// por série de p são ignorados: o modelo não os traz.
func (r *Repos) CriarPerfil(ctx context.Context, anoLetivoID uuid.UUID, p dominio.PerfilAvaliacao, criadoPor uuid.UUID) (uuid.UUID, error) {
	faixas, err := faixasParaBanco(p.Faixas)
	if err != nil {
		return uuid.Nil, err
	}
	conceitos, err := conceitosParaBanco(p.Conceitos)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	recForma, recTeto, recPesoP, recPesoR, recElegib, exOport, exForma, exNota, exPesoM, exPesoE := blocosDoPerfil(p)
	err = r.ex.QueryRow(ctx, `
		INSERT INTO perfil_avaliacao (ano_letivo_id, modelo_origem, escala_minima, escala_maxima, casas_decimais,
			conversao, faixas_conversao, criterio_denominador, criterio_media_anual, media_final, nota_aprovacao,
			base_aprovacao, permite_reprovacao, frequencia_minima, falta_justificada_conta, expressao, conceitos,
			ajuste_final, ajuste_final_limite, alterado_por,
			modalidades, modalidade_padrao, mista_peso_objetivos, mista_peso_notas,
			recuperacao_periodo, recuperacao_teto, recuperacao_peso_periodo, recuperacao_peso_recuperacao,
			recuperacao_elegibilidade, exame_oportunidades, exame_nota_final, exame_nota_aprovacao,
			exame_peso_media, exame_peso_exame)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21::text[]::modalidade_avaliacao[], $22, $23, $24, $25, $26, $27, $28, $29, $30, $31, $32, $33, $34)
		RETURNING id`,
		anoLetivoID, p.ModeloOrigem, p.EscalaMinima, p.EscalaMaxima, p.Casas, string(p.Conversao), faixas,
		string(p.Denominador), string(p.MediaAnual), string(p.MediaFinal), p.NotaAprovacao, string(p.BaseAprovacao),
		p.PermiteReprovacao, p.FrequenciaMinima, p.FaltaJustificadaConta, string(p.Expressao), conceitos,
		string(p.Ajuste), p.LimiteAjuste, criadoPor,
		modalidadesParaBanco(p.Modalidades), string(p.ModalidadePadrao), p.MistaPesoObjetivos, p.MistaPesoNotas,
		recForma, recTeto, recPesoP, recPesoR, recElegib, exOport, exForma, exNota, exPesoM, exPesoE).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar perfil de avaliação: %w", err)
	}
	return id, nil
}

// AtualizarPerfil grava os campos do perfil (não os ajustes por série) e sobe a versão em 1. O
// serviço já conferiu a versão sob FOR UPDATE. Devolve a versão nova.
func (r *Repos) AtualizarPerfil(ctx context.Context, p dominio.PerfilAvaliacao, alteradoPor uuid.UUID) (int, error) {
	faixas, err := faixasParaBanco(p.Faixas)
	if err != nil {
		return 0, err
	}
	conceitos, err := conceitosParaBanco(p.Conceitos)
	if err != nil {
		return 0, err
	}
	var versao int
	recForma, recTeto, recPesoP, recPesoR, recElegib, exOport, exForma, exNota, exPesoM, exPesoE := blocosDoPerfil(p)
	err = r.ex.QueryRow(ctx, `
		UPDATE perfil_avaliacao SET versao = versao + 1, alterado_por = $2, alterado_em = now(),
			escala_minima = $3, escala_maxima = $4, casas_decimais = $5, conversao = $6, faixas_conversao = $7,
			criterio_denominador = $8, criterio_media_anual = $9, media_final = $10, nota_aprovacao = $11,
			base_aprovacao = $12, permite_reprovacao = $13, frequencia_minima = $14, falta_justificada_conta = $15,
			expressao = $16, conceitos = $17, ajuste_final = $18, ajuste_final_limite = $19,
			modalidades = $20::text[]::modalidade_avaliacao[], modalidade_padrao = $21,
			mista_peso_objetivos = $22, mista_peso_notas = $23,
			recuperacao_periodo = $24, recuperacao_teto = $25, recuperacao_peso_periodo = $26,
			recuperacao_peso_recuperacao = $27, recuperacao_elegibilidade = $28, exame_oportunidades = $29,
			exame_nota_final = $30, exame_nota_aprovacao = $31, exame_peso_media = $32, exame_peso_exame = $33
		WHERE id = $1 RETURNING versao`,
		p.ID, alteradoPor, p.EscalaMinima, p.EscalaMaxima, p.Casas, string(p.Conversao), faixas,
		string(p.Denominador), string(p.MediaAnual), string(p.MediaFinal), p.NotaAprovacao, string(p.BaseAprovacao),
		p.PermiteReprovacao, p.FrequenciaMinima, p.FaltaJustificadaConta, string(p.Expressao), conceitos,
		string(p.Ajuste), p.LimiteAjuste,
		modalidadesParaBanco(p.Modalidades), string(p.ModalidadePadrao), p.MistaPesoObjetivos, p.MistaPesoNotas,
		recForma, recTeto, recPesoP, recPesoR, recElegib, exOport, exForma, exNota, exPesoM, exPesoE).Scan(&versao)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errPerfilNaoEncontrado
	}
	if err != nil {
		return 0, fmt.Errorf("atualizar perfil de avaliação: %w", err)
	}
	return versao, nil
}

// SubirVersaoDoPerfil sobe a versão sem mudar outro campo (mudança da quantidade de períodos,
// que mora na tabela periodo) e devolve a versão nova.
func (r *Repos) SubirVersaoDoPerfil(ctx context.Context, perfilID, alteradoPor uuid.UUID) (int, error) {
	var versao int
	err := r.ex.QueryRow(ctx, `
		UPDATE perfil_avaliacao SET versao = versao + 1, alterado_por = $2, alterado_em = now()
		WHERE id = $1 RETURNING versao`, perfilID, alteradoPor).Scan(&versao)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, errPerfilNaoEncontrado
	}
	if err != nil {
		return 0, fmt.Errorf("subir versão do perfil: %w", err)
	}
	return versao, nil
}

// InserirAjusteSerie grava um ajuste por série novo. O id vem do serviço (é o entidade_id da auditoria).
func (r *Repos) InserirAjusteSerie(ctx context.Context, perfilID uuid.UUID, a dominio.AjusteSerie) error {
	conceitos, err := conceitosDoAjusteParaBanco(a)
	if err != nil {
		return err
	}
	args := append([]any{a.ID, perfilID, a.Nome, string(a.Nivel), a.AnoDe, a.AnoAte, a.NotaAprovacao, enumOuNulo(a.BaseAprovacao),
		a.PermiteReprovacao, enumOuNulo(a.Expressao), conceitos, enumOuNulo(a.Ajuste), a.LimiteAjuste}, valoresSerieM9b(a)...)
	_, err = r.ex.Exec(ctx, `
		INSERT INTO perfil_avaliacao_serie (id, perfil_avaliacao_id, nome, nivel_ensino, ano_de, ano_ate,
			nota_aprovacao, base_aprovacao, permite_reprovacao, expressao, conceitos, ajuste_final, ajuste_final_limite,
			recuperacao_periodo, recuperacao_teto, recuperacao_peso_periodo, recuperacao_peso_recuperacao,
			recuperacao_elegibilidade, exame_oportunidades, exame_nota_final, exame_nota_aprovacao,
			exame_peso_media, exame_peso_exame)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)`,
		args...)
	if err != nil {
		return fmt.Errorf("inserir ajuste por série: %w", err)
	}
	return nil
}

// AtualizarAjusteSerie regrava um ajuste por série existente.
func (r *Repos) AtualizarAjusteSerie(ctx context.Context, perfilID uuid.UUID, a dominio.AjusteSerie) error {
	conceitos, err := conceitosDoAjusteParaBanco(a)
	if err != nil {
		return err
	}
	args := append([]any{a.ID, perfilID, a.Nome, string(a.Nivel), a.AnoDe, a.AnoAte, a.NotaAprovacao, enumOuNulo(a.BaseAprovacao),
		a.PermiteReprovacao, enumOuNulo(a.Expressao), conceitos, enumOuNulo(a.Ajuste), a.LimiteAjuste}, valoresSerieM9b(a)...)
	tag, err := r.ex.Exec(ctx, `
		UPDATE perfil_avaliacao_serie SET nome = $3, nivel_ensino = $4, ano_de = $5, ano_ate = $6,
			nota_aprovacao = $7, base_aprovacao = $8, permite_reprovacao = $9, expressao = $10, conceitos = $11,
			ajuste_final = $12, ajuste_final_limite = $13,
			recuperacao_periodo = $14, recuperacao_teto = $15, recuperacao_peso_periodo = $16,
			recuperacao_peso_recuperacao = $17, recuperacao_elegibilidade = $18, exame_oportunidades = $19,
			exame_nota_final = $20, exame_nota_aprovacao = $21, exame_peso_media = $22, exame_peso_exame = $23
		WHERE id = $1 AND perfil_avaliacao_id = $2`,
		args...)
	if err != nil {
		return fmt.Errorf("atualizar ajuste por série: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("atualizar ajuste por série: ajuste %s não pertence ao perfil", a.ID)
	}
	return nil
}

// RemoverAjusteSerie apaga um ajuste por série. É configuração do perfil, e não histórico: o
// valor anterior fica na auditoria (a desativação lógica vale para aluno, turma e objetivo).
func (r *Repos) RemoverAjusteSerie(ctx context.Context, perfilID, ajusteID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx,
		`DELETE FROM perfil_avaliacao_serie WHERE id = $1 AND perfil_avaliacao_id = $2`, ajusteID, perfilID); err != nil {
		return fmt.Errorf("remover ajuste por série: %w", err)
	}
	return nil
}

// conceitosDoAjusteParaBanco preserva a diferença entre "herda" (NULL) e "lista vazia" ('[]').
func conceitosDoAjusteParaBanco(a dominio.AjusteSerie) (any, error) {
	if a.Conceitos == nil {
		return nil, nil
	}
	return conceitosParaBanco(a.Conceitos)
}

// enumOuNulo converte um ponteiro de enumeração textual em string ou NULL.
func enumOuNulo[T ~string](v *T) any {
	if v == nil {
		return nil
	}
	return string(*v)
}

// PerfilTravadoDaTurma diz, sem bloquear, se o perfil do ano da turma já está travado (6.1). O
// serviço de avaliação só tenta travar quando esta leitura encontra a trava ausente.
func (r *Repos) PerfilTravadoDaTurma(ctx context.Context, turmaID uuid.UUID) (bool, error) {
	var travado bool
	err := r.ex.QueryRow(ctx, `
		SELECT p.travado_em IS NOT NULL FROM perfil_avaliacao p JOIN turma t ON t.ano_letivo_id = p.ano_letivo_id
		WHERE t.id = $1`, turmaID).Scan(&travado)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, errAnoSemPerfil
	}
	if err != nil {
		return false, fmt.Errorf("ler trava do perfil: %w", err)
	}
	return travado, nil
}

// TravarPerfilDaTurma grava a trava do perfil do ano da turma (6.1): UPDATE ... WHERE travado_em
// IS NULL. Devolve o id do perfil e se esta chamada foi a que travou (falso quando outra
// transação travou antes).
func (r *Repos) TravarPerfilDaTurma(ctx context.Context, turmaID uuid.UUID, quando time.Time) (uuid.UUID, bool, error) {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		UPDATE perfil_avaliacao SET travado_em = $2
		WHERE travado_em IS NULL AND ano_letivo_id = (SELECT ano_letivo_id FROM turma WHERE id = $1)
		RETURNING id`, turmaID, quando).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("travar perfil: %w", err)
	}
	return id, true, nil
}

// ajusteJSON é a linha de perfil_avaliacao_serie como to_jsonb a devolve.
type ajusteJSON struct {
	ID                uuid.UUID       `json:"id"`
	Nome              string          `json:"nome"`
	Nivel             string          `json:"nivel_ensino"`
	AnoDe             int             `json:"ano_de"`
	AnoAte            int             `json:"ano_ate"`
	NotaAprovacao     *json.Number    `json:"nota_aprovacao"`
	BaseAprovacao     *string         `json:"base_aprovacao"`
	PermiteReprovacao *bool           `json:"permite_reprovacao"`
	Expressao         *string         `json:"expressao"`
	Conceitos         json.RawMessage `json:"conceitos"`
	AjusteFinal       *string         `json:"ajuste_final"`
	AjusteLimite      *json.Number    `json:"ajuste_final_limite"`

	// M9b: os dois blocos, cada um inteiro ou todo nulo.
	RecPeriodo        *string      `json:"recuperacao_periodo"`
	RecTeto           *json.Number `json:"recuperacao_teto"`
	RecPesoPeriodo    *int         `json:"recuperacao_peso_periodo"`
	RecPesoRecuperac  *int         `json:"recuperacao_peso_recuperacao"`
	RecElegibilidade  *string      `json:"recuperacao_elegibilidade"`
	ExameOportunidade *int         `json:"exame_oportunidades"`
	ExameNotaFinal    *string      `json:"exame_nota_final"`
	ExameNotaAprov    *json.Number `json:"exame_nota_aprovacao"`
	ExamePesoMedia    *int         `json:"exame_peso_media"`
	ExamePesoExame    *int         `json:"exame_peso_exame"`
}

func decimalOuNulo(n *json.Number) (*decimal.Decimal, error) {
	if n == nil {
		return nil, nil
	}
	d, err := decimal.NewFromString(n.String())
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (a ajusteJSON) paraDominio() (dominio.AjusteSerie, error) {
	out := dominio.AjusteSerie{ID: a.ID, Nome: a.Nome, Nivel: dominio.NivelEnsino(a.Nivel), AnoDe: a.AnoDe,
		AnoAte: a.AnoAte, PermiteReprovacao: a.PermiteReprovacao}
	var err error
	if out.NotaAprovacao, err = decimalOuNulo(a.NotaAprovacao); err != nil {
		return out, err
	}
	if out.LimiteAjuste, err = decimalOuNulo(a.AjusteLimite); err != nil {
		return out, err
	}
	if a.BaseAprovacao != nil {
		b := dominio.BaseAprovacao(*a.BaseAprovacao)
		out.BaseAprovacao = &b
	}
	if a.Expressao != nil {
		e := dominio.ExpressaoNota(*a.Expressao)
		out.Expressao = &e
	}
	if a.AjusteFinal != nil {
		m := dominio.ModoAjusteNotaFinal(*a.AjusteFinal)
		out.Ajuste = &m
	}
	if a.RecPeriodo != nil && a.RecPesoPeriodo != nil && a.RecPesoRecuperac != nil && a.RecElegibilidade != nil {
		teto, err := decimalOuNulo(a.RecTeto)
		if err != nil {
			return out, err
		}
		out.Recuperacao = &dominio.RecuperacaoPeriodo{Forma: dominio.FormaRecuperacao(*a.RecPeriodo), Teto: teto,
			PesoPeriodo: *a.RecPesoPeriodo, PesoRecuperacao: *a.RecPesoRecuperac,
			Elegibilidade: dominio.ElegibilidadeRecuperacao(*a.RecElegibilidade)}
	}
	if a.ExameNotaFinal != nil && a.ExameOportunidade != nil && a.ExamePesoMedia != nil && a.ExamePesoExame != nil {
		nota, err := decimalOuNulo(a.ExameNotaAprov)
		if err != nil {
			return out, err
		}
		out.Exame = &dominio.ExameFinal{Oportunidades: *a.ExameOportunidade, NotaFinal: dominio.FormaNotaExame(*a.ExameNotaFinal),
			NotaAprovacao: nota, PesoMedia: *a.ExamePesoMedia, PesoExame: *a.ExamePesoExame}
	}
	// null = herda (fatia nula); "[]" = lista vazia (fatia vazia, não nula).
	if len(a.Conceitos) > 0 && string(a.Conceitos) != "null" {
		if out.Conceitos, err = conceitosDoBanco(a.Conceitos); err != nil {
			return out, err
		}
	}
	return out, nil
}

// PerfilDaTurma lê o perfil do ano da turma, os ajustes por série e a série dela, num único comando
// SQL (um snapshot só; contrato do M8, 5.2).
func (r *Repos) PerfilDaTurma(ctx context.Context, turmaID uuid.UUID) (dominio.PerfilDaTurma, error) {
	var res dominio.PerfilDaTurma
	var nivel *string
	var ano *int16
	var ajustes []byte
	var casas int16
	var conversao, denominador, mediaAnual, mediaFinal, base, expressao, ajuste string
	var faixas, conceitos []byte
	var modalidades []string
	var padrao string
	var m9b blocosM9b
	p := &res.Perfil
	destinos := func() []any {
		return append(append([]any{&nivel, &ano, &p.ID, &p.AnoLetivoID, &p.ModeloOrigem, &p.Versao, &p.TravadoEm,
			&p.EscalaMinima, &p.EscalaMaxima, &casas, &conversao, &faixas, &denominador, &mediaAnual, &mediaFinal,
			&p.NotaAprovacao, &base, &p.PermiteReprovacao, &p.FrequenciaMinima, &p.FaltaJustificadaConta, &expressao,
			&conceitos, &ajuste, &p.LimiteAjuste, &modalidades, &padrao, &p.MistaPesoObjetivos, &p.MistaPesoNotas}, m9b.destinos()...), &ajustes)
	}
	err := r.ex.QueryRow(ctx, `
		SELECT t.nivel_ensino, t.ano_serie, `+colunasPerfil+`,
		       coalesce((SELECT jsonb_agg(to_jsonb(s) ORDER BY s.nivel_ensino, s.ano_de, s.ano_ate, lower(s.nome))
		                   FROM perfil_avaliacao_serie s WHERE s.perfil_avaliacao_id = p.id), '[]'::jsonb)
		FROM turma t JOIN perfil_avaliacao p ON p.ano_letivo_id = t.ano_letivo_id
		WHERE t.id = $1`, turmaID).Scan(destinos()...)
	if errors.Is(err, pgx.ErrNoRows) {
		var existe bool
		if e := r.ex.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM turma WHERE id = $1)`, turmaID).Scan(&existe); e == nil && existe {
			return res, errAnoSemPerfil
		}
		return res, ErrTurmaNaoEncontrada
	}
	if err != nil {
		return res, fmt.Errorf("ler perfil da turma: %w", err)
	}
	m9b.paraPerfil(p)
	p.Casas = int32(casas)
	p.Conversao = dominio.FormaConversao(conversao)
	p.Denominador = dominio.CriterioDenominador(denominador)
	p.MediaAnual = dominio.CriterioMediaAnual(mediaAnual)
	p.MediaFinal = dominio.FormaMediaFinal(mediaFinal)
	p.BaseAprovacao = dominio.BaseAprovacao(base)
	p.Expressao = dominio.ExpressaoNota(expressao)
	p.Ajuste = dominio.ModoAjusteNotaFinal(ajuste)
	p.Modalidades, p.ModalidadePadrao = modalidadesDoBanco(modalidades), dominio.ModalidadeAvaliacao(padrao)
	if p.Faixas, err = faixasDoBanco(faixas); err != nil {
		return res, err
	}
	if p.Conceitos, err = conceitosDoBanco(conceitos); err != nil {
		return res, err
	}
	var itens []ajusteJSON
	if err := json.Unmarshal(ajustes, &itens); err != nil {
		return res, fmt.Errorf("ler ajustes por série: %w", err)
	}
	for _, it := range itens {
		a, err := it.paraDominio()
		if err != nil {
			return res, fmt.Errorf("ler ajuste por série: %w", err)
		}
		p.AjustesSerie = append(p.AjustesSerie, a)
	}
	res.Serie = serieOuNula(nivel, ano)
	return res, nil
}

func serieOuNula(nivel *string, ano *int16) *dominio.Serie {
	if nivel == nil || ano == nil {
		return nil
	}
	return &dominio.Serie{Nivel: dominio.NivelEnsino(*nivel), Ano: int(*ano)}
}

// DefinirSerieDaTurma grava a série da turma, ou a limpa (nil). Nível e ano andam juntos (CHECK).
func (r *Repos) DefinirSerieDaTurma(ctx context.Context, turmaID uuid.UUID, s *dominio.Serie) error {
	var nivel, ano any
	if s != nil {
		nivel, ano = string(s.Nivel), s.Ano
	}
	if _, err := r.ex.Exec(ctx, `UPDATE turma SET nivel_ensino = $2, ano_serie = $3 WHERE id = $1`, turmaID, nivel, ano); err != nil {
		return fmt.Errorf("definir série da turma: %w", err)
	}
	return nil
}

// AlcanceDoPerfil conta o que uma mudança de política atinge (contrato do M8, 6.3): as
// disciplinas ativas de turmas ativas do ano com ao menos um período não fechado, os alunos
// ativos dessas turmas e as turmas ativas ainda sem série.
func (r *Repos) AlcanceDoPerfil(ctx context.Context, anoLetivoID uuid.UUID) (dominio.AlcancePerfil, error) {
	var a dominio.AlcancePerfil
	err := r.ex.QueryRow(ctx, `
		SELECT
		  (SELECT count(*) FROM turma_disciplina td JOIN turma t ON t.id = td.turma_id
		    WHERE t.ano_letivo_id = $1 AND t.ativa AND td.ativo
		      AND EXISTS (SELECT 1 FROM periodo p WHERE p.ano_letivo_id = $1
		                    AND NOT EXISTS (SELECT 1 FROM fechamento f
		                                     WHERE f.turma_disciplina_id = td.id AND f.periodo_id = p.id
		                                       AND f.situacao = 'fechado'))),
		  (SELECT count(*) FROM aluno al JOIN turma t ON t.id = al.turma_id
		    WHERE t.ano_letivo_id = $1 AND t.ativa AND al.ativo),
		  (SELECT count(*) FROM turma t WHERE t.ano_letivo_id = $1 AND t.ativa AND t.nivel_ensino IS NULL)`,
		anoLetivoID).Scan(&a.DisciplinasComPeriodoAberto, &a.AlunosAtivos, &a.TurmasSemSerie)
	if err != nil {
		return a, fmt.Errorf("contar alcance do perfil: %w", err)
	}
	return a, nil
}

// InstantaneoDoFechamento lê a versão do perfil e o JSON do perfil efetivo do fechamento (formato 1,
// contrato do M8, 3.5), gravados por CriarFechamento. Desde a migração 000017 nunca são nulos.
func (r *Repos) InstantaneoDoFechamento(ctx context.Context, fechamentoID uuid.UUID) (*int, json.RawMessage, error) {
	var versao *int
	var raw []byte
	err := r.ex.QueryRow(ctx, `SELECT perfil_versao, perfil_efetivo FROM fechamento WHERE id = $1`, fechamentoID).
		Scan(&versao, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, dominio.NovoErro(dominio.TipoNaoEncontrado, "FECHAMENTO_NAO_ENCONTRADO", "Fechamento não encontrado.")
	}
	if err != nil {
		return nil, nil, fmt.Errorf("ler instantâneo do fechamento: %w", err)
	}
	return versao, json.RawMessage(raw), nil
}
