package repositorio

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"alcance/internal/dominio"
)

// Avaliação por notas (M9a, contrato docs/arquitetura/marcos/m9-avaliacao-por-prova.md, seções 4.1
// e 6.1). O repositório só executa SQL parametrizado: as regras, a autorização e a auditoria são do
// serviço.

// --- Modalidade por período ---

const colunasModalidade = `mp.id, mp.turma_disciplina_id, mp.periodo_id, mp.modalidade::text, mp.peso_objetivos,
	mp.peso_notas, mp.alterado_por, mp.alterado_em`

func lerModalidade(row pgx.CollectableRow) (dominio.ModalidadePeriodo, error) {
	var m dominio.ModalidadePeriodo
	var modalidade string
	var po, pn *decimal.Decimal
	if err := row.Scan(&m.ID, &m.TurmaDisciplinaID, &m.PeriodoID, &modalidade, &po, &pn, &m.AlteradoPor, &m.AlteradoEm); err != nil {
		return m, err
	}
	m.Modalidade = dominio.ModalidadeAvaliacao(modalidade)
	if po != nil && pn != nil {
		m.Pesos = &dominio.PesosMista{Objetivos: *po, Notas: *pn}
	}
	return m, nil
}

// ModalidadesDaTurma devolve as linhas de modalidade_periodo dos vínculos da turma.
func (r *Repos) ModalidadesDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.ModalidadePeriodo, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasModalidade+`
		FROM modalidade_periodo mp JOIN turma_disciplina td ON td.id = mp.turma_disciplina_id
		WHERE td.turma_id = $1 ORDER BY mp.turma_disciplina_id, mp.periodo_id`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar modalidades da turma: %w", err)
	}
	return pgx.CollectRows(rows, lerModalidade)
}

// ModalidadeDoPeriodo devolve a linha de modalidade do vínculo no período, ou nil se não há (vale o
// padrão do perfil).
func (r *Repos) ModalidadeDoPeriodo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (*dominio.ModalidadePeriodo, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasModalidade+`
		FROM modalidade_periodo mp WHERE mp.turma_disciplina_id = $1 AND mp.periodo_id = $2`, turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("ler modalidade do período: %w", err)
	}
	m, err := pgx.CollectExactlyOneRow(rows, lerModalidade)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler modalidade do período: %w", err)
	}
	return &m, nil
}

// GravarModalidadePeriodo cria ou substitui a linha do vínculo no período (idempotente: ON CONFLICT) e
// devolve o id da linha, que é o entidade_id da auditoria.
func (r *Repos) GravarModalidadePeriodo(ctx context.Context, m dominio.ModalidadePeriodo) (uuid.UUID, error) {
	var po, pn *decimal.Decimal
	if m.Pesos != nil {
		po, pn = &m.Pesos.Objetivos, &m.Pesos.Notas
	}
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `
		INSERT INTO modalidade_periodo (turma_disciplina_id, periodo_id, modalidade, peso_objetivos, peso_notas, alterado_por, alterado_em)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		ON CONFLICT (turma_disciplina_id, periodo_id) DO UPDATE
		SET modalidade = excluded.modalidade, peso_objetivos = excluded.peso_objetivos,
		    peso_notas = excluded.peso_notas, alterado_por = excluded.alterado_por, alterado_em = excluded.alterado_em
		RETURNING id`,
		m.TurmaDisciplinaID, m.PeriodoID, string(m.Modalidade), po, pn, m.AlteradoPor).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("gravar modalidade do período: %w", err)
	}
	return id, nil
}

// ExisteLancamentoNoPeriodo diz se o vínculo já tem lançamento no período: algum A/NA nos objetivos
// (ativos ou não) ou alguma linha de nota_lancada (nota, ausência ou dispensa) nos instrumentos
// (ativos ou não). Só então a modalidade deixa de poder mudar (contrato do M9, 3.1).
func (r *Repos) ExisteLancamentoNoPeriodo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) (bool, error) {
	var existe bool
	err := r.ex.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM avaliacao a JOIN objetivo_turma ot ON ot.id = a.objetivo_turma_id
		                WHERE ot.turma_disciplina_id = $1 AND ot.periodo_id = $2 AND a.estado IN ('A', 'NA'))
		    OR EXISTS (SELECT 1 FROM nota_lancada nl JOIN instrumento i ON i.id = nl.instrumento_id
		                WHERE i.turma_disciplina_id = $1 AND i.periodo_id = $2)`,
		turmaDisciplinaID, periodoID).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("conferir lançamento no período: %w", err)
	}
	return existe, nil
}

// ModalidadesEmUso devolve as modalidades em uso no ano: a de cada linha de modalidade_periodo dos
// vínculos ativos de turmas ativas e, se algum vínculo × período não tem linha, a padrão informada
// (a que valerá depois da gravação do perfil). Serve a MODALIDADE_EM_USO (contrato do M9, 3.1).
func (r *Repos) ModalidadesEmUso(ctx context.Context, anoLetivoID uuid.UUID, padrao dominio.ModalidadeAvaliacao) ([]dominio.ModalidadeAvaliacao, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT mp.modalidade::text
		  FROM modalidade_periodo mp
		  JOIN turma_disciplina td ON td.id = mp.turma_disciplina_id AND td.ativo
		  JOIN turma t ON t.id = td.turma_id AND t.ativa
		 WHERE t.ano_letivo_id = $1
		UNION
		SELECT $2::text
		 WHERE EXISTS (SELECT 1
		                 FROM turma_disciplina td
		                 JOIN turma t ON t.id = td.turma_id AND t.ativa
		                 JOIN periodo p ON p.ano_letivo_id = t.ano_letivo_id
		                WHERE t.ano_letivo_id = $1 AND td.ativo
		                  AND NOT EXISTS (SELECT 1 FROM modalidade_periodo mp
		                                   WHERE mp.turma_disciplina_id = td.id AND mp.periodo_id = p.id))`,
		anoLetivoID, string(padrao))
	if err != nil {
		return nil, fmt.Errorf("listar modalidades em uso: %w", err)
	}
	codigos, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("listar modalidades em uso: %w", err)
	}
	return modalidadesDoBanco(codigos), nil
}

// TravarVinculoParaLancar segura a linha do vínculo com FOR SHARE: o lançamento de notas espera o
// fechamento em andamento (que a trava com FOR UPDATE) e vice-versa, e dois lançamentos não se
// bloqueiam (contrato do M9, 6.3, concorrência).
func (r *Repos) TravarVinculoParaLancar(ctx context.Context, turmaDisciplinaID uuid.UUID) error {
	var id uuid.UUID
	err := r.ex.QueryRow(ctx, `SELECT id FROM turma_disciplina WHERE id = $1 FOR SHARE`, turmaDisciplinaID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTurmaNaoEncontrada
	}
	if err != nil {
		return fmt.Errorf("travar vínculo para lançar: %w", err)
	}
	return nil
}

// --- Instrumentos ---

const colunasInstrumento = `i.id, i.turma_disciplina_id, i.periodo_id, i.tipo, COALESCE(i.referencia, ''), i.descricao,
	i.peso, i.valor_maximo, i.data, i.politica_ausencia, i.ativo, i.criado_por, i.criado_em, i.atualizado_por, i.atualizado_em,
	i.oportunidade`

// instrumentoBruto são as colunas do instrumento que o banco devolve em outra forma que a do domínio: o exame (M9b)
// não tem período nem peso (NULL), e a oportunidade só existe nele.
type instrumentoBruto struct {
	periodo      *uuid.UUID
	peso         *decimal.Decimal
	oportunidade *int16
	tipo         string
	politica     string
}

// destinos são os alvos do Scan, na ordem de colunasInstrumento.
func (b *instrumentoBruto) destinos(i *dominio.Instrumento) []any {
	return []any{&i.ID, &i.TurmaDisciplinaID, &b.periodo, &b.tipo, &i.Referencia, &i.Descricao, &b.peso, &i.ValorMaximo,
		&i.Data.Time, &b.politica, &i.Ativo, &i.CriadoPor, &i.CriadoEm, &i.AtualizadoPor, &i.AtualizadoEm, &b.oportunidade}
}

// aplicar passa as colunas brutas ao instrumento: sem período, PeriodoID é uuid.Nil; sem peso, Peso é zero.
func (b instrumentoBruto) aplicar(i *dominio.Instrumento) {
	i.Tipo, i.Politica = dominio.TipoInstrumento(b.tipo), dominio.PoliticaAusencia(b.politica)
	if b.periodo != nil {
		i.PeriodoID = *b.periodo
	}
	if b.peso != nil {
		i.Peso = *b.peso
	}
	if b.oportunidade != nil {
		i.Oportunidade = int(*b.oportunidade)
	}
}

func lerInstrumento(row pgx.CollectableRow) (dominio.Instrumento, error) {
	var i dominio.Instrumento
	var b instrumentoBruto
	if err := row.Scan(b.destinos(&i)...); err != nil {
		return i, err
	}
	b.aplicar(&i)
	return i, nil
}

// periodoOuNulo e pesoOuNulo gravam o exame sem período e sem peso (CHECK da 000020).
func periodoOuNulo(i dominio.Instrumento) any {
	if i.PeriodoID == uuid.Nil {
		return nil
	}
	return i.PeriodoID
}

func pesoOuNulo(i dominio.Instrumento) any {
	if i.Tipo == dominio.TipoExame {
		return nil
	}
	return i.Peso
}

func oportunidadeOuNula(i dominio.Instrumento) any {
	if i.Oportunidade == 0 {
		return nil
	}
	return i.Oportunidade
}

// InstrumentosDaTurma devolve os instrumentos ativos de todos os vínculos e períodos da turma, por
// data e criação (contrato do M9, 6.1).
func (r *Repos) InstrumentosDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+`
		FROM instrumento i JOIN turma_disciplina td ON td.id = i.turma_disciplina_id
		WHERE td.turma_id = $1 AND i.ativo ORDER BY i.data, i.criado_em, i.id`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar instrumentos da turma: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// InstrumentosDoVinculo devolve os instrumentos do vínculo no período, por data e criação, com ou sem os
// desativados.
func (r *Repos) InstrumentosDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID, incluirInativos bool) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+`
		FROM instrumento i WHERE i.turma_disciplina_id = $1 AND i.periodo_id = $2 AND (i.ativo OR $3)
		ORDER BY i.data, i.criado_em, i.id`, turmaDisciplinaID, periodoID, incluirInativos)
	if err != nil {
		return nil, fmt.Errorf("listar instrumentos do vínculo: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// BuscarInstrumento devolve o instrumento ou nil. Com travar, usa FOR UPDATE: a mudança do valor máximo
// e a troca de tipo se serializam com o lançamento (que lê com FOR NO KEY UPDATE).
func (r *Repos) BuscarInstrumento(ctx context.Context, id uuid.UUID, travar bool) (*dominio.Instrumento, error) {
	sql := `SELECT ` + colunasInstrumento + ` FROM instrumento i WHERE i.id = $1`
	if travar {
		sql += ` FOR UPDATE OF i`
	}
	rows, err := r.ex.Query(ctx, sql, id)
	if err != nil {
		return nil, fmt.Errorf("buscar instrumento: %w", err)
	}
	i, err := pgx.CollectExactlyOneRow(rows, lerInstrumento)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar instrumento: %w", err)
	}
	return &i, nil
}

// InstrumentosParaLancar lê os instrumentos do lote com FOR NO KEY UPDATE, em ordem de id. A trava faz duas
// coisas: o valor máximo não muda durante o lançamento (contrato do M9, 4.1) e dois lançamentos no mesmo
// instrumento se serializam, de modo que o valor anterior lido logo depois (NotasDosInstrumentos) é o último
// confirmado e a auditoria não registra um anterior velho nem um cadastro de célula que já existe.
//
// Ordem de aquisição de travas em todo caminho que escreve: vínculo (turma_disciplina: FOR SHARE no lançamento,
// FOR UPDATE no fechamento e na troca de modalidade) -> instrumento (FOR NO KEY UPDATE no lançamento, em ordem de
// id; FOR UPDATE na edição do instrumento) -> linha de nota. Como o vínculo vem sempre primeiro, não há ciclo.
// FOR NO KEY UPDATE não conflita com a chave estrangeira de nota_lancada (FOR KEY SHARE).
//
// Só voltam (e só são travados) os instrumentos do vínculo e do período do lote: um id de outro vínculo, de
// outro período ou inexistente simplesmente não volta, e o serviço responde 422 igual para os três (T10 do M9a).
func (r *Repos) InstrumentosParaLancar(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID, ids []uuid.UUID) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+` FROM instrumento i
		WHERE i.id = ANY($1) AND i.turma_disciplina_id = $2 AND i.periodo_id = $3
		ORDER BY i.id FOR NO KEY UPDATE OF i`, ids, turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("ler instrumentos do lote: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// CriarInstrumento insere o instrumento; o id e o carimbo de criação vêm do serviço.
func (r *Repos) CriarInstrumento(ctx context.Context, i dominio.Instrumento) error {
	var ref *string
	if i.Referencia != "" {
		ref = &i.Referencia
	}
	_, err := r.ex.Exec(ctx, `
		INSERT INTO instrumento (id, turma_disciplina_id, periodo_id, tipo, referencia, descricao, peso, valor_maximo,
			data, politica_ausencia, ativo, criado_por, criado_em, oportunidade)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, true, $11, $12, $13)`,
		i.ID, i.TurmaDisciplinaID, periodoOuNulo(i), string(i.Tipo), ref, i.Descricao, pesoOuNulo(i), i.ValorMaximo, i.Data.Time,
		string(i.Politica), i.CriadoPor, i.CriadoEm, oportunidadeOuNula(i))
	if err != nil {
		return fmt.Errorf("criar instrumento: %w", err)
	}
	return nil
}

// AtualizarInstrumento regrava os campos editáveis do instrumento e o carimbo de atualização.
func (r *Repos) AtualizarInstrumento(ctx context.Context, i dominio.Instrumento, atualizadoPor uuid.UUID) error {
	var ref *string
	if i.Referencia != "" {
		ref = &i.Referencia
	}
	tag, err := r.ex.Exec(ctx, `
		UPDATE instrumento SET tipo = $2, referencia = $3, descricao = $4, peso = $5, valor_maximo = $6, data = $7,
			politica_ausencia = $8, ativo = $9, atualizado_por = $10, atualizado_em = now()
		WHERE id = $1`,
		i.ID, string(i.Tipo), ref, i.Descricao, pesoOuNulo(i), i.ValorMaximo, i.Data.Time, string(i.Politica), i.Ativo, atualizadoPor)
	if err != nil {
		return fmt.Errorf("atualizar instrumento: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("atualizar instrumento: %s não existe", i.ID)
	}
	return nil
}

// --- Exame final (M9b, contrato do M9, 3.10 e 9.7) ---

// ExamesDoVinculo devolve os instrumentos de exame do vínculo, por oportunidade e criação, com ou sem os
// desativados. O exame não tem período: é do vínculo, no ano todo.
func (r *Repos) ExamesDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID, incluirInativos bool) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+`
		FROM instrumento i WHERE i.turma_disciplina_id = $1 AND i.tipo = 'exame' AND (i.ativo OR $2)
		ORDER BY i.oportunidade, i.criado_em, i.id`, turmaDisciplinaID, incluirInativos)
	if err != nil {
		return nil, fmt.Errorf("listar exames do vínculo: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// NotasDosExames devolve os lançamentos dos exames ativos do vínculo.
func (r *Repos) NotasDosExames(ctx context.Context, turmaDisciplinaID uuid.UUID) ([]dominio.NotaLancada, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasNota+`
		FROM nota_lancada nl JOIN instrumento i ON i.id = nl.instrumento_id
		WHERE i.turma_disciplina_id = $1 AND i.tipo = 'exame' AND i.ativo
		ORDER BY nl.instrumento_id, nl.aluno_id`, turmaDisciplinaID)
	if err != nil {
		return nil, fmt.Errorf("listar notas dos exames: %w", err)
	}
	return pgx.CollectRows(rows, lerNota)
}

// InstrumentosDeExameParaLancar lê os exames do lote com FOR NO KEY UPDATE, em ordem de id (a mesma ordem de
// travas de InstrumentosParaLancar). Só voltam os exames do vínculo: um id de outro vínculo, de outro tipo ou
// inexistente não volta, e o serviço responde 422 igual para os três.
func (r *Repos) InstrumentosDeExameParaLancar(ctx context.Context, turmaDisciplinaID uuid.UUID, ids []uuid.UUID) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+` FROM instrumento i
		WHERE i.id = ANY($1) AND i.turma_disciplina_id = $2 AND i.tipo = 'exame'
		ORDER BY i.id FOR NO KEY UPDATE OF i`, ids, turmaDisciplinaID)
	if err != nil {
		return nil, fmt.Errorf("ler exames do lote: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// PeriodosAbertosDoVinculo conta os períodos do ano da turma que o vínculo ainda não fechou: o exame só vale com
// zero (contrato do M9, 3.10).
func (r *Repos) PeriodosAbertosDoVinculo(ctx context.Context, turmaDisciplinaID uuid.UUID) (int, error) {
	var n int
	err := r.ex.QueryRow(ctx, `
		SELECT count(*) FROM periodo p
		JOIN turma t ON t.ano_letivo_id = p.ano_letivo_id
		JOIN turma_disciplina td ON td.turma_id = t.id
		WHERE td.id = $1
		  AND NOT EXISTS (SELECT 1 FROM fechamento f
		                   WHERE f.turma_disciplina_id = td.id AND f.periodo_id = p.id AND f.situacao = 'fechado')`,
		turmaDisciplinaID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar períodos abertos do vínculo: %w", err)
	}
	return n, nil
}

// FimDoUltimoPeriodo devolve o fim do último período do ano da turma do vínculo: o exame tem data depois dele.
func (r *Repos) FimDoUltimoPeriodo(ctx context.Context, turmaDisciplinaID uuid.UUID) (dominio.Data, error) {
	var d dominio.Data
	err := r.ex.QueryRow(ctx, `
		SELECT max(p.fim) FROM periodo p
		JOIN turma t ON t.ano_letivo_id = p.ano_letivo_id
		JOIN turma_disciplina td ON td.turma_id = t.id
		WHERE td.id = $1`, turmaDisciplinaID).Scan(&d.Time)
	if err != nil {
		return d, fmt.Errorf("ler o fim do último período: %w", err)
	}
	return d, nil
}

// --- Notas lançadas ---

const colunasNota = `nl.id, nl.instrumento_id, nl.aluno_id, nl.valor, nl.ausente, nl.dispensado, nl.lancado_por, nl.lancado_em`

func lerNota(row pgx.CollectableRow) (dominio.NotaLancada, error) {
	var n dominio.NotaLancada
	err := row.Scan(&n.ID, &n.InstrumentoID, &n.AlunoID, &n.Valor, &n.Ausente, &n.Dispensado, &n.LancadoPor, &n.LancadoEm)
	return n, err
}

// NotasDaTurma devolve os lançamentos dos instrumentos ativos da turma, numa consulta só (sem N+1).
func (r *Repos) NotasDaTurma(ctx context.Context, turmaID uuid.UUID) ([]dominio.NotaLancada, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasNota+`
		FROM nota_lancada nl JOIN instrumento i ON i.id = nl.instrumento_id
		JOIN turma_disciplina td ON td.id = i.turma_disciplina_id
		WHERE td.turma_id = $1 AND i.ativo ORDER BY nl.instrumento_id, nl.aluno_id`, turmaID)
	if err != nil {
		return nil, fmt.Errorf("listar notas da turma: %w", err)
	}
	return pgx.CollectRows(rows, lerNota)
}

// NotasDoVinculo devolve os lançamentos dos instrumentos ativos do vínculo no período.
func (r *Repos) NotasDoVinculo(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.NotaLancada, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasNota+`
		FROM nota_lancada nl JOIN instrumento i ON i.id = nl.instrumento_id
		WHERE i.turma_disciplina_id = $1 AND i.periodo_id = $2 AND i.ativo ORDER BY nl.instrumento_id, nl.aluno_id`,
		turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar notas do vínculo: %w", err)
	}
	return pgx.CollectRows(rows, lerNota)
}

// NotasDosInstrumentos devolve os lançamentos dos instrumentos informados (valor anterior do lote).
func (r *Repos) NotasDosInstrumentos(ctx context.Context, ids []uuid.UUID) ([]dominio.NotaLancada, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasNota+` FROM nota_lancada nl WHERE nl.instrumento_id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("listar notas dos instrumentos: %w", err)
	}
	return pgx.CollectRows(rows, lerNota)
}

// GravarNota cria ou substitui a situação do aluno no instrumento (idempotente: ON CONFLICT). O id vem do
// serviço (é o entidade_id da auditoria); numa linha que já existe, o id da linha é mantido.
func (r *Repos) GravarNota(ctx context.Context, n dominio.NotaLancada) error {
	_, err := r.ex.Exec(ctx, `
		INSERT INTO nota_lancada (id, instrumento_id, aluno_id, valor, ausente, dispensado, lancado_por, lancado_em)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		ON CONFLICT (instrumento_id, aluno_id) DO UPDATE
		SET valor = excluded.valor, ausente = excluded.ausente, dispensado = excluded.dispensado,
		    lancado_por = excluded.lancado_por, lancado_em = excluded.lancado_em`,
		n.ID, n.InstrumentoID, n.AlunoID, n.Valor, n.Ausente, n.Dispensado, n.LancadoPor)
	if err != nil {
		return fmt.Errorf("gravar nota lançada: %w", err)
	}
	return nil
}

// ApagarNota apaga a linha do aluno no instrumento: a célula volta a pendente. O valor anterior fica
// na auditoria, que é do serviço.
func (r *Repos) ApagarNota(ctx context.Context, instrumentoID, alunoID uuid.UUID) error {
	if _, err := r.ex.Exec(ctx, `DELETE FROM nota_lancada WHERE instrumento_id = $1 AND aluno_id = $2`, instrumentoID, alunoID); err != nil {
		return fmt.Errorf("apagar nota lançada: %w", err)
	}
	return nil
}

// AlunosComNotaAcima devolve os alunos com nota maior que o máximo informado no instrumento (a
// redução do valor máximo, contrato do M9, 3.2).
func (r *Repos) AlunosComNotaAcima(ctx context.Context, instrumentoID uuid.UUID, maximo decimal.Decimal) ([]uuid.UUID, error) {
	rows, err := r.ex.Query(ctx, `SELECT aluno_id FROM nota_lancada WHERE instrumento_id = $1 AND valor > $2 ORDER BY aluno_id`,
		instrumentoID, maximo)
	if err != nil {
		return nil, fmt.Errorf("listar notas acima do máximo: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

// ContarLancamentosDoInstrumento conta as linhas de nota_lancada do instrumento (nota, ausência ou
// dispensa). A troca de tipo só vale com zero (contrato do M9, 3.2).
func (r *Repos) ContarLancamentosDoInstrumento(ctx context.Context, instrumentoID uuid.UUID) (int, error) {
	var n int
	if err := r.ex.QueryRow(ctx, `SELECT count(*) FROM nota_lancada WHERE instrumento_id = $1`, instrumentoID).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar lançamentos do instrumento: %w", err)
	}
	return n, nil
}

// PendenciasNotas devolve os instrumentos ativos e aplicados (com nota de algum aluno) do vínculo no
// período e, para cada um, os alunos ativos sem nota, ausência nem dispensa (contrato do M9, 3.8 e 6.1).
// Um instrumento sem nenhuma nota não é pendência.
func (r *Repos) PendenciasNotas(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.PendenciaNota, error) {
	rows, err := r.ex.Query(ctx, `
		SELECT `+colunasInstrumento+`, al.id, al.numero, al.nome
		FROM instrumento i
		JOIN turma_disciplina td ON td.id = i.turma_disciplina_id
		JOIN aluno al ON al.turma_id = td.turma_id AND al.ativo
		LEFT JOIN nota_lancada nl ON nl.instrumento_id = i.id AND nl.aluno_id = al.id
		WHERE i.turma_disciplina_id = $1 AND i.periodo_id = $2 AND i.ativo AND nl.id IS NULL
		  AND i.tipo <> 'recuperacao'
		  AND EXISTS (SELECT 1 FROM nota_lancada aplicado WHERE aplicado.instrumento_id = i.id AND aplicado.valor IS NOT NULL)
		ORDER BY i.data, i.criado_em, i.id, al.numero, al.nome`, turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar pendências de notas: %w", err)
	}
	defer rows.Close()
	var out []dominio.PendenciaNota
	for rows.Next() {
		var i dominio.Instrumento
		var b instrumentoBruto
		var al dominio.AlunoGrade
		if err := rows.Scan(append(b.destinos(&i), &al.ID, &al.Numero, &al.Nome)...); err != nil {
			return nil, fmt.Errorf("ler pendência de nota: %w", err)
		}
		b.aplicar(&i)
		al.Ativo = true
		if n := len(out); n == 0 || out[n-1].Instrumento.ID != i.ID {
			out = append(out, dominio.PendenciaNota{Instrumento: i})
		}
		out[len(out)-1].Alunos = append(out[len(out)-1].Alunos, al)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar pendências de notas: %w", err)
	}
	return out, nil
}

// InstrumentosSemNota devolve os instrumentos ativos do vínculo no período sem nenhuma nota (valor) de
// aluno algum: não entram no cálculo e não são pendência (contrato do M9, 3.3 e 3.8).
func (r *Repos) InstrumentosSemNota(ctx context.Context, turmaDisciplinaID, periodoID uuid.UUID) ([]dominio.Instrumento, error) {
	rows, err := r.ex.Query(ctx, `SELECT `+colunasInstrumento+`
		FROM instrumento i
		WHERE i.turma_disciplina_id = $1 AND i.periodo_id = $2 AND i.ativo AND i.tipo <> 'recuperacao'
		  AND NOT EXISTS (SELECT 1 FROM nota_lancada nl WHERE nl.instrumento_id = i.id AND nl.valor IS NOT NULL)
		ORDER BY i.data, i.criado_em, i.id`, turmaDisciplinaID, periodoID)
	if err != nil {
		return nil, fmt.Errorf("listar instrumentos sem nota: %w", err)
	}
	return pgx.CollectRows(rows, lerInstrumento)
}

// ComposicaoFechada devolve a modalidade e os pesos da mista congelados em nota_fechada para o fechamento
// (contrato do M9, 3.8). Um fechamento sem nenhuma linha de aluno devolve a modalidade vazia.
func (r *Repos) ComposicaoFechada(ctx context.Context, fechamentoID uuid.UUID) (dominio.ModalidadeAvaliacao, *dominio.PesosMista, error) {
	var modalidade string
	var po, pn *decimal.Decimal
	err := r.ex.QueryRow(ctx, `SELECT modalidade::text, peso_objetivos, peso_notas FROM nota_fechada
		WHERE fechamento_id = $1 LIMIT 1`, fechamentoID).Scan(&modalidade, &po, &pn)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("ler composição fechada: %w", err)
	}
	if po == nil || pn == nil {
		return dominio.ModalidadeAvaliacao(modalidade), nil, nil
	}
	return dominio.ModalidadeAvaliacao(modalidade), &dominio.PesosMista{Objetivos: *po, Notas: *pn}, nil
}
