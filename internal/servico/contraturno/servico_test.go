package contraturno_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/contraturno"
)

// --- stub de repositório ---

type stubDados struct {
	atividades    map[uuid.UUID]dominio.Atividade
	matriculas    map[uuid.UUID]dominio.MatriculaContraturno
	inscricoes    map[uuid.UUID]dominio.InscricaoContraturno
	encontros     map[uuid.UUID]dominio.Encontro
	presencas     map[uuid.UUID]dominio.PresencaContraturno
	participantes []dominio.Aluno
}

func novoStub() *stubDados {
	return &stubDados{
		atividades: make(map[uuid.UUID]dominio.Atividade),
		matriculas: make(map[uuid.UUID]dominio.MatriculaContraturno),
		inscricoes: make(map[uuid.UUID]dominio.InscricaoContraturno),
		encontros:  make(map[uuid.UUID]dominio.Encontro),
		presencas:  make(map[uuid.UUID]dominio.PresencaContraturno),
	}
}

func (s *stubDados) RegistrarAuditoria(_ context.Context, _ dominio.RegistroAuditoria) error {
	return nil
}

func (s *stubDados) CriarAtividade(_ context.Context, a dominio.Atividade, _ uuid.UUID) (dominio.Atividade, error) {
	a.ID = uuid.New()
	a.CriadoEm = time.Now()
	s.atividades[a.ID] = a
	return a, nil
}

func (s *stubDados) BuscarAtividade(_ context.Context, id uuid.UUID) (dominio.Atividade, error) {
	a, ok := s.atividades[id]
	if !ok {
		return dominio.Atividade{}, dominio.NovoErro(dominio.TipoNaoEncontrado, "NAO_ENCONTRADO", "não encontrado")
	}
	return a, nil
}

func (s *stubDados) ListarAtividades(_ context.Context, responsavelID *uuid.UUID) ([]dominio.Atividade, error) {
	var result []dominio.Atividade
	for _, a := range s.atividades {
		if responsavelID == nil || a.ResponsavelID == *responsavelID {
			result = append(result, a)
		}
	}
	return result, nil
}

func (s *stubDados) AtualizarAtividadeAtiva(_ context.Context, id uuid.UUID, ativa bool, _ uuid.UUID) error {
	a, ok := s.atividades[id]
	if !ok {
		return errors.New("não encontrado")
	}
	a.Ativa = ativa
	s.atividades[id] = a
	return nil
}

func (s *stubDados) ExcluirAtividade(_ context.Context, id uuid.UUID, _ uuid.UUID) error {
	delete(s.atividades, id)
	return nil
}

func (s *stubDados) CriarMatricula(_ context.Context, m dominio.MatriculaContraturno, _ uuid.UUID) (dominio.MatriculaContraturno, error) {
	m.ID = uuid.New()
	m.CriadoEm = time.Now()
	s.matriculas[m.ID] = m
	return m, nil
}

func (s *stubDados) BuscarMatricula(_ context.Context, id uuid.UUID) (dominio.MatriculaContraturno, error) {
	m, ok := s.matriculas[id]
	if !ok {
		return dominio.MatriculaContraturno{}, errors.New("não encontrado")
	}
	return m, nil
}

func (s *stubDados) ListarMatriculas(_ context.Context) ([]dominio.MatriculaContraturno, error) {
	var result []dominio.MatriculaContraturno
	for _, m := range s.matriculas {
		result = append(result, m)
	}
	return result, nil
}

func (s *stubDados) EncerrarMatricula(_ context.Context, id uuid.UUID, _ uuid.UUID) error {
	delete(s.matriculas, id)
	return nil
}

func (s *stubDados) CriarInscricao(_ context.Context, i dominio.InscricaoContraturno, _ uuid.UUID) (dominio.InscricaoContraturno, error) {
	i.ID = uuid.New()
	i.CriadoEm = time.Now()
	s.inscricoes[i.ID] = i
	return i, nil
}

func (s *stubDados) BuscarInscricao(_ context.Context, id uuid.UUID) (dominio.InscricaoContraturno, error) {
	i, ok := s.inscricoes[id]
	if !ok {
		return dominio.InscricaoContraturno{}, errors.New("não encontrado")
	}
	return i, nil
}

func (s *stubDados) EncerrarInscricao(_ context.Context, id uuid.UUID, _ uuid.UUID) error {
	delete(s.inscricoes, id)
	return nil
}

func (s *stubDados) ParticipantesAtividade(_ context.Context, _ uuid.UUID) ([]dominio.Aluno, error) {
	return s.participantes, nil
}

func (s *stubDados) BuscarOuCriarEncontro(_ context.Context, atividadeID uuid.UUID, data string) (dominio.Encontro, error) {
	for _, e := range s.encontros {
		if e.AtividadeID == atividadeID && e.Data.Format("2006-01-02") == data {
			return e, nil
		}
	}
	t, _ := time.Parse("2006-01-02", data)
	e := dominio.Encontro{ID: uuid.New(), AtividadeID: atividadeID, Data: t}
	s.encontros[e.ID] = e
	return e, nil
}

func (s *stubDados) ListarEncontros(_ context.Context, atividadeID uuid.UUID) ([]dominio.Encontro, error) {
	var result []dominio.Encontro
	for _, e := range s.encontros {
		if e.AtividadeID == atividadeID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (s *stubDados) ListarPresencas(_ context.Context, encontroID uuid.UUID) ([]dominio.PresencaContraturno, error) {
	var result []dominio.PresencaContraturno
	for _, p := range s.presencas {
		if p.EncontroID == encontroID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (s *stubDados) UpsertPresenca(_ context.Context, p dominio.PresencaContraturno) error {
	p.ID = uuid.New()
	p.LancadoEm = time.Now()
	s.presencas[p.ID] = p
	return nil
}

// Armazem stub sem transação real.
type stubArmazem struct{ d *stubDados }

func (a *stubArmazem) Dados() contraturno.Dados { return a.d }
func (a *stubArmazem) EmTransacao(ctx context.Context, fn func(contraturno.Dados) error) error {
	return fn(a.d)
}

func novoServico() *contraturno.Servico {
	return contraturno.Novo(&stubArmazem{d: novoStub()})
}

// --- helpers de ator ---

func atorCoordenacao() dominio.Ator {
	return dominio.Ator{UsuarioID: uuid.New(), Perfil: dominio.PerfilCoordenacao}
}

func atorInstrutor(id uuid.UUID) dominio.Ator {
	return dominio.Ator{UsuarioID: id, Perfil: dominio.PerfilInstrutor}
}

func atorProfessor() dominio.Ator {
	return dominio.Ator{UsuarioID: uuid.New(), Perfil: dominio.PerfilProfessor}
}

// --- testes ---

func TestCriarAtividade_coordenacao(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	resp, err := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Futebol",
		ResponsavelID: uuid.New(),
		DiasSemanaN:   []int{2, 4},
		HoraInicio:    "14:00",
		HoraFim:       "15:30",
	}, atorCoordenacao())
	if err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
	if resp.Nome != "Futebol" {
		t.Errorf("nome esperado Futebol, obtido %s", resp.Nome)
	}
}

func TestCriarAtividade_professorBloqueado(t *testing.T) {
	svc := novoServico()
	_, err := svc.CriarAtividade(context.Background(), dominio.CriarAtividadeReq{
		Nome:          "Balé",
		ResponsavelID: uuid.New(),
		HoraInicio:    "14:00",
		HoraFim:       "15:00",
	}, atorProfessor())
	if err == nil {
		t.Fatal("esperava erro de permissão")
	}
}

func TestCriarAtividade_nomeVazio(t *testing.T) {
	svc := novoServico()
	_, err := svc.CriarAtividade(context.Background(), dominio.CriarAtividadeReq{
		Nome:          "",
		ResponsavelID: uuid.New(),
		HoraInicio:    "14:00",
		HoraFim:       "15:00",
	}, atorCoordenacao())
	if err == nil {
		t.Fatal("esperava erro de validação")
	}
}

// Instrutor vê apenas suas atividades — 404 para as dos outros (ADR-0016).
func TestBuscarAtividade_instrutorSemVinculo(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	responsavelID := uuid.New()

	// Cria como coordenação
	criada, _ := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Skate",
		ResponsavelID: responsavelID,
		HoraInicio:    "14:00",
		HoraFim:       "15:00",
	}, atorCoordenacao())

	// Outro instrutor tenta buscar → deve receber 404
	outro := atorInstrutor(uuid.New())
	_, err := svc.BuscarAtividade(ctx, criada.ID, outro)
	if err == nil {
		t.Fatal("esperava 404 para instrutor sem vínculo")
	}
}

// Instrutor responsável pela atividade consegue buscá-la.
func TestBuscarAtividade_instrutorComVinculo(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	responsavelID := uuid.New()

	criada, _ := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome:          "Balé",
		ResponsavelID: responsavelID,
		HoraInicio:    "14:00",
		HoraFim:       "15:00",
	}, atorCoordenacao())

	// O próprio instrutor busca → deve conseguir
	_, err := svc.BuscarAtividade(ctx, criada.ID, atorInstrutor(responsavelID))
	if err != nil {
		t.Fatalf("instrutor responsável não conseguiu acessar: %v", err)
	}
}

// ListarAtividades: instrutor vê apenas as suas.
func TestListarAtividades_instrutorFiltra(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	resp1 := uuid.New()
	resp2 := uuid.New()

	svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Futebol", ResponsavelID: resp1, HoraInicio: "14:00", HoraFim: "15:00"}, atorCoordenacao())
	svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "Skate", ResponsavelID: resp2, HoraInicio: "15:00", HoraFim: "16:00"}, atorCoordenacao())

	lista, err := svc.ListarAtividades(ctx, atorInstrutor(resp1))
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 || lista[0].Nome != "Futebol" {
		t.Errorf("instrutor deveria ver apenas 1 atividade, viu %d", len(lista))
	}
}

// Coordenação vê todas.
func TestListarAtividades_coordenacaoVeTudo(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()

	svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "A1", ResponsavelID: uuid.New(), HoraInicio: "14:00", HoraFim: "15:00"}, atorCoordenacao())
	svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{Nome: "A2", ResponsavelID: uuid.New(), HoraInicio: "15:00", HoraFim: "16:00"}, atorCoordenacao())

	lista, err := svc.ListarAtividades(ctx, atorCoordenacao())
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 2 {
		t.Errorf("coordenação deveria ver 2 atividades, viu %d", len(lista))
	}
}

// GravarPresencas com estado inválido deve retornar erro.
func TestGravarPresencas_estadoInvalido(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	respID := uuid.New()

	criada, _ := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome: "Reforço", ResponsavelID: respID, HoraInicio: "14:00", HoraFim: "15:00",
	}, atorCoordenacao())

	err := svc.GravarPresencas(ctx, criada.ID, "2026-03-10", dominio.GradePresencaReq{
		Presencas: []dominio.ItemPresencaReq{
			{AlunoID: uuid.New(), Estado: "FJ", Observacao: ""},
		},
	}, atorInstrutor(respID))
	if err == nil {
		t.Fatal("esperava erro: FJ não é estado válido no contraturno")
	}
}

// GravarPresencas válido (P e F apenas).
func TestGravarPresencas_ok(t *testing.T) {
	svc := novoServico()
	ctx := context.Background()
	respID := uuid.New()

	criada, _ := svc.CriarAtividade(ctx, dominio.CriarAtividadeReq{
		Nome: "Música", ResponsavelID: respID, HoraInicio: "14:00", HoraFim: "15:00",
	}, atorCoordenacao())

	err := svc.GravarPresencas(ctx, criada.ID, "2026-03-10", dominio.GradePresencaReq{
		Presencas: []dominio.ItemPresencaReq{
			{AlunoID: uuid.New(), Estado: dominio.PresencaContraturnoP},
			{AlunoID: uuid.New(), Estado: dominio.PresencaContraturnoF},
		},
	}, atorInstrutor(respID))
	if err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
}
