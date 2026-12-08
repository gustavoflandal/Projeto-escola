package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"alcance/internal/aplicacao"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/perfilavaliacao"
)

// AuditoriaCarga é o que a carga precisa do motor de auditoria (ADR-0018): o preparador que assina
// o registro e o SHA-256 do arquivo carga.json que está sendo carregado.
type AuditoriaCarga struct {
	Preparador aplicacao.Preparador
	SHA256     string
}

// Carregar carrega o CargaJSON no banco em uma transação única (CT-35), junto com um registro de
// auditoria obrigatório da carga (ADR-0018). O usuário "migração" é criado se não existir.
// DSN: string de conexão PostgreSQL (ex.: postgres://user:pass@host:5432/db).
func Carregar(ctx context.Context, carga CargaJSON, dsn string, aud AuditoriaCarga) error {
	if aud.Preparador == nil {
		return fmt.Errorf("a carga exige o motor de auditoria (ALCANCE_AUDITORIA_SEGREDO)")
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("conectar ao banco: %w", err)
	}
	defer conn.Close(ctx)

	// Verificar que as migrações foram aplicadas (tabela escola deve existir).
	var existe bool
	err = conn.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'escola')`).
		Scan(&existe)
	if err != nil || !existe {
		return fmt.Errorf("banco não migrado: execute as migrações antes de carregar")
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("iniciar transação: %w", err)
	}
	defer tx.Rollback(ctx) //nolint

	// Obter ou criar o usuário de migração.
	migUID, err := obterOuCriarUsuarioMigracao(ctx, tx)
	if err != nil {
		return fmt.Errorf("usuário de migração: %w", err)
	}

	// 1. Escola (registro único; usa o existente por nome ou cria).
	escolaID, err := obterEscola(ctx, tx)
	if err != nil {
		return fmt.Errorf("escola: %w", err)
	}

	// 2. Ano letivo.
	anoLetivoID, err := obterOuCriarAnoLetivo(ctx, tx, carga.Escola.AnoLetivo)
	if err != nil {
		return fmt.Errorf("ano letivo: %w", err)
	}
	_ = escolaID

	// 3. Turma.
	turmaID, err := obterOuCriarTurma(ctx, tx, carga.Turma, anoLetivoID, migUID)
	if err != nil {
		return fmt.Errorf("turma: %w", err)
	}

	// 4. Períodos: derivar de DiasLetivos e criar se necessário.
	periodos, err := obterOuCriarPeriodos(ctx, tx, carga.DiasLetivos, anoLetivoID)
	if err != nil {
		return fmt.Errorf("bimestres: %w", err)
	}

	// 5. Alunos.
	mapaAlunos, err := inserirAlunos(ctx, tx, carga.Alunos, turmaID, migUID)
	if err != nil {
		return fmt.Errorf("alunos: %w", err)
	}

	// 6. Dias letivos (idempotente).
	mapaDias, err := inserirDiasLetivos(ctx, tx, carga.DiasLetivos, turmaID, periodos)
	if err != nil {
		return fmt.Errorf("dias letivos: %w", err)
	}

	// 7. Chamadas (via aulas).
	if err := inserirChamadas(ctx, tx, carga.Chamadas, mapaDias, mapaAlunos, migUID); err != nil {
		return fmt.Errorf("chamadas: %w", err)
	}

	// 8. Disciplinas, objetivos e avaliações.
	if err := inserirDisciplinasEAvaliacoes(ctx, tx, carga.Disciplinas, turmaID, periodos, mapaAlunos, migUID); err != nil {
		return fmt.Errorf("disciplinas/objetivos/avaliações: %w", err)
	}

	// 8b. A carga grava avaliações por SQL, sem passar pelo serviço: o perfil do ano trava aqui, na
	// mesma transação, se houver algum A ou NA (contrato do M8, 6.1).
	if err := travarPerfilDaCarga(ctx, tx, aud, anoLetivoID, migUID); err != nil {
		return fmt.Errorf("trava do perfil: %w", err)
	}

	// 9. Conteúdo diário.
	if err := inserirConteudos(ctx, tx, carga.Conteudos, mapaDias, migUID); err != nil {
		return fmt.Errorf("conteúdo diário: %w", err)
	}

	// 10. Auditoria: um registro obrigatório da carga, na MESMA transação (regra 7). Se falhar, a
	// carga inteira é desfeita.
	if err := registrarAuditoriaDaCarga(ctx, tx, aud, carga, turmaID, migUID, mapaAlunos); err != nil {
		return fmt.Errorf("auditoria da carga: %w", err)
	}

	return tx.Commit(ctx)
}

// ─── Usuário de migração ──────────────────────────────────────────────────────

func obterOuCriarUsuarioMigracao(ctx context.Context, tx pgx.Tx) (uuid.UUID, error) {
	const email = "migracao@sistema.alcance"
	var id uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM usuario WHERE lower(email) = lower($1)`, email).Scan(&id)
	if err == nil {
		return id, nil
	}

	// Criar usuário de migração com senha inutilizável (hash inválido).
	id = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO usuario (id, nome, email, senha_hash, perfil, ativo, trocar_senha)
		VALUES ($1, 'migração 2026', $2, 'sem-senha-migracao', 'administrador', false, false)
	`, id, email)
	if err != nil {
		return uuid.Nil, fmt.Errorf("criar usuário de migração: %w", err)
	}
	return id, nil
}

// ─── Escola ───────────────────────────────────────────────────────────────────

func obterEscola(ctx context.Context, tx pgx.Tx) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM escola LIMIT 1`).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("escola não encontrada (banco não inicializado?): %w", err)
	}
	return id, nil
}

// ─── Ano letivo ───────────────────────────────────────────────────────────────

func obterOuCriarAnoLetivo(ctx context.Context, tx pgx.Tx, ano int) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT id FROM ano_letivo WHERE ano = $1`, ano).Scan(&id)
	if err == nil {
		return id, nil
	}
	id = uuid.New()
	_, err = tx.Exec(ctx, `INSERT INTO ano_letivo (id, ano) VALUES ($1, $2)`, id, ano)
	if err != nil {
		return uuid.Nil, err
	}
	// Todo ano tem um perfil de avaliação (M8). Os padrões da tabela são o modelo Brasil, que é o
	// critério com que a planilha de 2026 foi calculada.
	if _, err = tx.Exec(ctx, `INSERT INTO perfil_avaliacao (ano_letivo_id) VALUES ($1)`, id); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// ─── Turma ────────────────────────────────────────────────────────────────────

func obterOuCriarTurma(ctx context.Context, tx pgx.Tx, turma TurmaJSON, anoLetivoID, migUID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM turma WHERE ano_letivo_id = $1 AND lower(nome) = lower($2)`,
		anoLetivoID, turma.Nome).Scan(&id)
	if err == nil {
		return id, nil
	}

	turno := "manha"
	switch strings.ToLower(strings.TrimSpace(turma.Turno)) {
	case "tarde":
		turno = "tarde"
	case "integral":
		turno = "integral"
	}

	id = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO turma (id, ano_letivo_id, nome, turno, regente_id, organizacao)
		VALUES ($1, $2, $3, $4::turno, $5, 'unidocente')
	`, id, anoLetivoID, turma.Nome, turno, migUID)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// ─── Períodos ────────────────────────────────────────────────────────────────

// obterOuCriarPeriodos deriva os intervalos de cada período a partir dos
// dias letivos e cria os registros no banco.
func obterOuCriarPeriodos(ctx context.Context, tx pgx.Tx, dias []DiaLetivoJSON, anoLetivoID uuid.UUID) (map[int]uuid.UUID, error) {
	// Calcular min/max por período.
	type intervalo struct {
		inicio, fim time.Time
	}
	periodoDatas := map[int]*intervalo{}
	for _, d := range dias {
		t, err := time.Parse("2006-01-02", d.Data)
		if err != nil {
			continue
		}
		if periodoDatas[d.Periodo] == nil {
			periodoDatas[d.Periodo] = &intervalo{t, t}
		} else {
			if t.Before(periodoDatas[d.Periodo].inicio) {
				periodoDatas[d.Periodo].inicio = t
			}
			if t.After(periodoDatas[d.Periodo].fim) {
				periodoDatas[d.Periodo].fim = t
			}
		}
	}

	result := map[int]uuid.UUID{}
	for periodo := 1; periodo <= 4; periodo++ {
		iv, ok := periodoDatas[periodo]
		if !ok {
			continue
		}

		var id uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT id FROM periodo WHERE ano_letivo_id = $1 AND numero = $2`,
			anoLetivoID, periodo).Scan(&id)
		if err == nil {
			result[periodo] = id
			continue
		}

		id = uuid.New()
		_, err = tx.Exec(ctx, `
			INSERT INTO periodo (id, ano_letivo_id, numero, inicio, fim)
			VALUES ($1, $2, $3, $4::date, $5::date)
		`, id, anoLetivoID, periodo, iv.inicio.Format("2006-01-02"), iv.fim.Format("2006-01-02"))
		if err != nil {
			return nil, fmt.Errorf("criar bimestre %d: %w", periodo, err)
		}
		result[periodo] = id
	}
	return result, nil
}

// ─── Alunos ───────────────────────────────────────────────────────────────────

func inserirAlunos(ctx context.Context, tx pgx.Tx, alunos []AlunoJSON, turmaID, migUID uuid.UUID) (map[int]uuid.UUID, error) {
	mapa := map[int]uuid.UUID{}

	for _, a := range alunos {
		var id uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT id FROM aluno WHERE turma_id = $1 AND numero = $2`,
			turmaID, a.Numero).Scan(&id)
		if err == nil {
			mapa[a.Numero] = id
			continue
		}

		id = uuid.New()
		// data_nascimento é NOT NULL; usa placeholder 2015-01-01 (a ser corrigido
		// pela regente após a migração — listado no relatório de inconsistências).
		_, err = tx.Exec(ctx, `
			INSERT INTO aluno (id, turma_id, numero, nome, data_nascimento)
			VALUES ($1, $2, $3, $4, '2015-01-01'::date)
		`, id, turmaID, a.Numero, a.Nome)
		if err != nil {
			return nil, fmt.Errorf("inserir aluno %d: %w", a.Numero, err)
		}
		mapa[a.Numero] = id
	}
	_ = migUID
	return mapa, nil
}

// ─── Dias letivos ─────────────────────────────────────────────────────────────

func inserirDiasLetivos(ctx context.Context, tx pgx.Tx, dias []DiaLetivoJSON, turmaID uuid.UUID, periodos map[int]uuid.UUID) (map[string]uuid.UUID, error) {
	mapa := map[string]uuid.UUID{}

	for _, d := range dias {
		periodoID, ok := periodos[d.Periodo]
		if !ok {
			return nil, fmt.Errorf("bimestre %d não encontrado para dia %s", d.Periodo, d.Data)
		}

		var id uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT id FROM dia_letivo WHERE turma_id = $1 AND data = $2::date`,
			turmaID, d.Data).Scan(&id)
		if err == nil {
			mapa[d.Data] = id
			continue
		}

		id = uuid.New()
		_, err = tx.Exec(ctx, `
			INSERT INTO dia_letivo (id, turma_id, data, periodo_id, letivo, sem_registro_historico)
			VALUES ($1, $2, $3::date, $4, true, $5)
		`, id, turmaID, d.Data, periodoID, d.SemRegistro)
		if err != nil {
			return nil, fmt.Errorf("inserir dia letivo %s: %w", d.Data, err)
		}
		mapa[d.Data] = id
	}
	return mapa, nil
}

// ─── Chamadas ─────────────────────────────────────────────────────────────────

func inserirChamadas(ctx context.Context, tx pgx.Tx, chamadas []ChamadaJSON, mapaDias map[string]uuid.UUID, mapaAlunos map[int]uuid.UUID, migUID uuid.UUID) error {
	// Agrupar chamadas por data para criar uma aula por dia.
	type aulaKey struct{ diaID uuid.UUID }
	mapaAulas := map[uuid.UUID]uuid.UUID{} // diaID → aulaID

	obterAula := func(diaID uuid.UUID) (uuid.UUID, error) {
		if id, ok := mapaAulas[diaID]; ok {
			return id, nil
		}
		var id uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT id FROM aula WHERE dia_letivo_id = $1 AND ordem = 1`,
			diaID).Scan(&id)
		if err == nil {
			mapaAulas[diaID] = id
			return id, nil
		}
		id = uuid.New()
		_, err = tx.Exec(ctx, `
			INSERT INTO aula (id, dia_letivo_id, ordem)
			VALUES ($1, $2, 1)
		`, id, diaID)
		if err != nil {
			return uuid.Nil, err
		}
		mapaAulas[diaID] = id
		return id, nil
	}

	for _, ch := range chamadas {
		diaID, ok := mapaDias[ch.Data]
		if !ok {
			continue // dia não encontrado; ignorar
		}
		alunoID, ok := mapaAlunos[ch.AlunoNumero]
		if !ok {
			continue
		}
		aulaID, err := obterAula(diaID)
		if err != nil {
			return fmt.Errorf("aula para %s: %w", ch.Data, err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO chamada (id, aula_id, aluno_id, estado, lancado_por, lancado_em)
			VALUES ($1, $2, $3, $4::estado_chamada, $5, now())
			ON CONFLICT (aula_id, aluno_id) DO NOTHING
		`, uuid.New(), aulaID, alunoID, ch.Estado, migUID)
		if err != nil {
			return fmt.Errorf("chamada aluno %d em %s: %w", ch.AlunoNumero, ch.Data, err)
		}
	}
	return nil
}

// ─── Disciplinas, objetivos e avaliações ─────────────────────────────────────

func inserirDisciplinasEAvaliacoes(ctx context.Context, tx pgx.Tx, discs []DisciplinaJSON, turmaID uuid.UUID, periodos map[int]uuid.UUID, mapaAlunos map[int]uuid.UUID, migUID uuid.UUID) error {
	for _, d := range discs {
		periodoID, ok := periodos[d.Periodo]
		if !ok {
			return fmt.Errorf("bimestre %d não encontrado para %s", d.Periodo, d.Nome)
		}

		// Obter ou criar turma_disciplina.
		tdID, err := obterOuCriarTurmaDisciplina(ctx, tx, turmaID, d.Nome)
		if err != nil {
			return fmt.Errorf("turma_disciplina %s: %w", d.Nome, err)
		}

		// Inserir objetivos e avaliações.
		if err := inserirObjetivosBloco(ctx, tx, d, tdID, periodoID, mapaAlunos, migUID); err != nil {
			return fmt.Errorf("objetivos %s B%d: %w", d.Nome, d.Periodo, err)
		}
	}
	return nil
}

func obterOuCriarTurmaDisciplina(ctx context.Context, tx pgx.Tx, turmaID uuid.UUID, nomeDisc string) (uuid.UUID, error) {
	// Buscar disciplina por nome.
	var discID uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM disciplina WHERE lower(nome) = lower($1)`, nomeDisc).Scan(&discID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("disciplina %q não encontrada no catálogo: %w", nomeDisc, err)
	}

	var tdID uuid.UUID
	err = tx.QueryRow(ctx,
		`SELECT id FROM turma_disciplina WHERE turma_id = $1 AND disciplina_id = $2`,
		turmaID, discID).Scan(&tdID)
	if err == nil {
		return tdID, nil
	}

	// A modalidade não é mais coluna de turma_disciplina (000019, ADR-0020): sem linha em
	// modalidade_periodo, vale o padrão do perfil, 'objetivos' no modelo Brasil.
	tdID = uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO turma_disciplina (id, turma_id, disciplina_id)
		VALUES ($1, $2, $3)
	`, tdID, turmaID, discID)
	if err != nil {
		return uuid.Nil, err
	}
	return tdID, nil
}

func inserirObjetivosBloco(ctx context.Context, tx pgx.Tx, d DisciplinaJSON, tdID, periodoID uuid.UUID, mapaAlunos map[int]uuid.UUID, migUID uuid.UUID) error {
	// Mapear índice de objetivo → UUID do objetivo_turma.
	objIDs := make([]uuid.UUID, len(d.Objetivos))

	for i, obj := range d.Objetivos {
		id := uuid.New()
		objIDs[i] = id
		_, err := tx.Exec(ctx, `
			INSERT INTO objetivo_turma (id, turma_disciplina_id, periodo_id, descricao, referencia, ordem, criado_por)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, id, tdID, periodoID, obj.Descricao, obj.Ref, i+1, migUID)
		if err != nil {
			return fmt.Errorf("objetivo %d: %w", i+1, err)
		}
	}

	// Agrupar avaliações por (objIdx, alunoNum).
	type par struct{ objIdx, alunoNum int }
	estados := map[par]string{}
	for _, av := range d.Avaliacoes {
		estados[par{av.ObjIndice, av.AlunoNumero}] = av.Estado
	}

	// Inserir avaliações (somente A e NA; NAV é implícito).
	// Ordenar para saída determinística.
	type avItem struct {
		objIdx   int
		alunoNum int
		estado   string
	}
	var avItems []avItem
	for p, est := range estados {
		avItems = append(avItems, avItem{p.objIdx, p.alunoNum, est})
	}
	sort.Slice(avItems, func(i, j int) bool {
		if avItems[i].objIdx != avItems[j].objIdx {
			return avItems[i].objIdx < avItems[j].objIdx
		}
		return avItems[i].alunoNum < avItems[j].alunoNum
	})

	for _, av := range avItems {
		if av.objIdx >= len(objIDs) {
			continue
		}
		alunoID, ok := mapaAlunos[av.alunoNum]
		if !ok {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO avaliacao (id, objetivo_turma_id, aluno_id, estado, avaliado_por, avaliado_em)
			VALUES ($1, $2, $3, $4, $5, now())
			ON CONFLICT (objetivo_turma_id, aluno_id) DO UPDATE SET estado = EXCLUDED.estado
		`, uuid.New(), objIDs[av.objIdx], alunoID, av.estado, migUID)
		if err != nil {
			return fmt.Errorf("avaliação obj%d aluno%d: %w", av.objIdx+1, av.alunoNum, err)
		}
	}
	return nil
}

// ─── Conteúdo diário ──────────────────────────────────────────────────────────

func inserirConteudos(ctx context.Context, tx pgx.Tx, conteudos []ConteudoJSON, mapaDias map[string]uuid.UUID, migUID uuid.UUID) error {
	for _, c := range conteudos {
		diaID, ok := mapaDias[c.Data]
		if !ok {
			continue
		}

		// Obter ou criar aula do dia.
		var aulaID uuid.UUID
		err := tx.QueryRow(ctx,
			`SELECT id FROM aula WHERE dia_letivo_id = $1 AND ordem = 1`, diaID).Scan(&aulaID)
		if err != nil {
			aulaID = uuid.New()
			_, err = tx.Exec(ctx,
				`INSERT INTO aula (id, dia_letivo_id, ordem) VALUES ($1, $2, 1)`,
				aulaID, diaID)
			if err != nil {
				return fmt.Errorf("aula para conteúdo em %s: %w", c.Data, err)
			}
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO conteudo_aula (id, aula_id, conteudo, registrado_por, atualizado_por)
			VALUES ($1, $2, $3, $4, $4)
			ON CONFLICT (aula_id) DO NOTHING
		`, uuid.New(), aulaID, c.Descricao, migUID)
		if err != nil {
			return fmt.Errorf("conteúdo em %s: %w", c.Data, err)
		}
	}
	return nil
}

// registrarAuditoriaDaCarga grava, na transação da carga, o registro obrigatório sistema x cadastro
// (cadeia permanente) com a turma, as contagens por entidade e o SHA-256 do carga.json. Não leva
// nome de aluno; os ids dos alunos ficam em alunos_ids.
func registrarAuditoriaDaCarga(ctx context.Context, tx pgx.Tx, aud AuditoriaCarga, carga CargaJSON,
	turmaID, migUID uuid.UUID, mapaAlunos map[int]uuid.UUID) error {
	objetivos, avaliacoes := 0, 0
	for _, d := range carga.Disciplinas {
		objetivos += len(d.Objetivos)
		avaliacoes += len(d.Avaliacoes)
	}
	alunos := make([]uuid.UUID, 0, len(mapaAlunos))
	for _, id := range mapaAlunos {
		alunos = append(alunos, id)
	}
	reg := dominio.RegistroAuditoria{
		UsuarioID: &migUID, Tela: "sistema", Acao: dominio.AcaoCadastro,
		Entidade: "carga_planilha", EntidadeID: &turmaID, AlunosIDs: alunos,
		ValorNovo: map[string]any{
			"turma": carga.Turma.Nome,
			"contagens": map[string]int{
				"alunos": len(carga.Alunos), "diasLetivos": len(carga.DiasLetivos), "chamadas": len(carga.Chamadas),
				"blocosDeDisciplina": len(carga.Disciplinas), "objetivos": objetivos, "avaliacoes": avaliacoes,
				"conteudos": len(carga.Conteudos),
			},
			"sha256": aud.SHA256,
		},
	}
	p, ok, err := aud.Preparador.PrepararComErro(reg)
	if err != nil {
		return fmt.Errorf("preparar registro: %w", err)
	}
	if !ok {
		return fmt.Errorf("o registro obrigatório da carga não foi gerado")
	}
	return repositorio.NovoRepos(tx).RegistrarAuditoria(ctx, p)
}

// travarPerfilDaCarga grava travado_em no perfil do ano quando existe avaliação A ou NA nele, e
// audita a trava como o serviço de avaliação faz (alteração de perfil_avaliacao, motivo
// primeira_avaliacao). Sem A/NA (carga só de NAV), nada muda.
func travarPerfilDaCarga(ctx context.Context, tx pgx.Tx, aud AuditoriaCarga, anoLetivoID, migUID uuid.UUID) error {
	var temAvaliacao bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM periodo pe
		                 JOIN objetivo_turma ot ON ot.periodo_id = pe.id
		                 JOIN avaliacao av ON av.objetivo_turma_id = ot.id AND av.estado IN ('A', 'NA')
		                WHERE pe.ano_letivo_id = $1)`, anoLetivoID).Scan(&temAvaliacao); err != nil || !temAvaliacao {
		return err
	}
	quando := time.Now()
	var perfilID uuid.UUID
	err := tx.QueryRow(ctx, `UPDATE perfil_avaliacao SET travado_em = $2 WHERE ano_letivo_id = $1 AND travado_em IS NULL RETURNING id`,
		anoLetivoID, quando).Scan(&perfilID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // já estava travado
	}
	if err != nil {
		return err
	}
	reg := dominio.RegistroAuditoria{
		UsuarioID: &migUID, Tela: "sistema", Acao: dominio.AcaoAlteracao, Entidade: "perfil_avaliacao", EntidadeID: &perfilID,
		ValorAnterior: map[string]any{"travadoEm": nil},
		ValorNovo:     map[string]any{"travadoEm": quando, "motivo": perfilavaliacao.MotivoPrimeiraAvaliacao},
	}
	p, ok, err := aud.Preparador.PrepararComErro(reg)
	if err != nil {
		return fmt.Errorf("preparar registro: %w", err)
	}
	if !ok {
		return fmt.Errorf("o registro obrigatório da trava não foi gerado")
	}
	return repositorio.NovoRepos(tx).RegistrarAuditoria(ctx, p)
}
