package notas_test

import "testing"

// Campos que o transporte do M9a (T8) acrescenta às respostas, para o frontend não contar nem deduzir nada
// (resoluções 2 e 3 do coordenador): o perfil e o fechamento na lista de instrumentos, os instrumentos aplicados
// por aluno e a forma da conversão na grade.

func TestListaInstrumentosTrazPerfilEFechamento(t *testing.T) {
	f := novaFixtura(t)
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	for _, a := range f.alunos {
		_, err := f.lancar(f.laura, 0, nota(p1, a, "7"))
		f.ok(err)
	}
	l, err := f.svc.ListarInstrumentos(ctx, f.laura, f.turma, f.mat, f.per[0], false)
	f.ok(err)
	if l.Fechado || l.Fechamento != nil {
		t.Errorf("período aberto: fechado=%v fechamento=%+v", l.Fechado, l.Fechamento)
	}
	if l.Perfil.Escala.Maxima.String() != "10" || l.Perfil.Escala.CasasDecimais != 1 {
		t.Errorf("escala do perfil: %+v", l.Perfil.Escala)
	}
	_, err = f.fechar(0)
	f.ok(err)
	l, err = f.svc.ListarInstrumentos(ctx, f.laura, f.turma, f.mat, f.per[0], false)
	f.ok(err)
	if !l.Fechado || l.Fechamento == nil || l.Fechamento.FechadoEm.IsZero() {
		t.Errorf("período fechado: fechado=%v fechamento=%+v", l.Fechado, l.Fechamento)
	}
}

func TestGradeTrazInstrumentosAplicadosPorAlunoEConversao(t *testing.T) {
	f := novaFixtura(t)
	d := f.alunos[0]
	f.modalidade(0, "notas")
	p1 := f.instrumento(0, "P1", "1", "10", "fora")
	f.instrumento(0, "P2", "1", "10", "fora") // ninguém fez: não aplicado
	p3 := f.instrumento(0, "P3", "1", "10", "fora")
	r, err := f.lancar(f.laura, 0, nota(p1, d, "7"), nota(p3, f.alunos[1], "8"))
	f.ok(err)
	if m := mediaDe(t, r, d); m.InstrumentosAplicados != 2 || m.InstrumentosAvaliados != 1 {
		t.Errorf("resposta do PUT: aplicados %d, avaliados %d", m.InstrumentosAplicados, m.InstrumentosAvaliados)
	}
	g, err := f.svc.ConsultarGrade(ctx, f.laura, f.turma, f.mat, f.per[0])
	f.ok(err)
	for _, m := range g.MediasPorAluno {
		if m.InstrumentosAplicados != 2 {
			t.Errorf("aluno %s: instrumentosAplicados = %d, esperava 2 (o número de instrumentos com nota de alguém)", m.AlunoID, m.InstrumentosAplicados)
		}
	}
	if g.Perfil.Conversao != "proporcional" || g.Perfil.Escala.Maxima.String() != "10" {
		t.Errorf("perfil da grade: %+v", g.Perfil)
	}
}
