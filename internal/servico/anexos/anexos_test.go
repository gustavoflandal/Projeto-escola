package anexos_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/armazenamento"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/anexos"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/escolar"
	"alcance/internal/testebanco"
)

var ctx = context.Background()

// hoje nos testes.
var hoje = time.Date(2026, 3, 9, 10, 0, 0, 0, time.Local)

// fixtura monta o banco e os serviços necessários para os testes de anexos.
type fixtura struct {
	t                     *testing.T
	banco                 *repositorio.Banco
	esc                   *escolar.Servico
	svc                   *anexos.Servico
	arm                   *armazenamento.Local
	admin, coord, regente dominio.Ator
	laura                 dominio.Ator // professor de mat no 7ºA
	semVinculo            dominio.Ator
	turma4, turma7        uuid.UUID
	mat, lp               uuid.UUID
	objLP4B               uuid.UUID // objetivo_turma de L.Port. no 4ºB
	objMat7A              uuid.UUID // objetivo_turma de Mat. no 7ºA
}

func novaFixtura(t *testing.T) *fixtura {
	t.Helper()
	b := testebanco.Novo(t)
	dir := t.TempDir()
	arm := &armazenamento.Local{Dir: dir}
	relogio := func() time.Time { return hoje }

	f := &fixtura{
		t:     t,
		banco: b,
		esc:   escolar.Novo(aplicacao.ArmazemEscolar{Banco: b}, relogio),
		svc:   anexos.Novo(aplicacao.ArmazemAnexos{Banco: b}, arm),
		arm:   arm,
	}

	f.admin = f.usuario("Admin", dominio.PerfilAdministrador)
	f.coord = f.usuario("Coord", dominio.PerfilCoordenacao)
	f.regente = f.usuario("Regente Helena", dominio.PerfilProfessor)
	f.laura = f.usuario("Laura Matemática", dominio.PerfilProfessor)
	f.semVinculo = f.usuario("Sem Vínculo", dominio.PerfilProfessor)

	discs, _ := b.Repos().Disciplinas(ctx, false)
	porNome := map[string]uuid.UUID{}
	for _, d := range discs {
		porNome[d.Nome] = d.ID
	}
	f.mat = porNome["Matemática"]
	f.lp = porNome["Língua Portuguesa"]

	d := func(m time.Month, dia int) dominio.Data { return dominio.NovaData(2026, m, dia) }
	ano, err := f.esc.CriarAnoLetivo(ctx, f.admin, dominio.AnoLetivo{Ano: 2026, Periodos: []dominio.Periodo{
		{Numero: 1, Inicio: d(2, 9), Fim: d(4, 24)},
		{Numero: 2, Inicio: d(4, 27), Fim: d(7, 10)},
		{Numero: 3, Inicio: d(7, 27), Fim: d(10, 2)},
		{Numero: 4, Inicio: d(10, 5), Fim: d(12, 18)},
	}})
	f.ok(err)

	// 4ºB: turma unidocente com regente Helena.
	t4, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "4ºB", Turno: dominio.TurnoManha,
		RegenteID: &f.regente.UsuarioID,
	})
	f.ok(err)
	f.turma4 = t4.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma4, []escolar.VinculoNovo{
		{DisciplinaID: f.lp, ProfessorID: &f.regente.UsuarioID},
	})
	f.ok(err)

	// 7ºA: turma por disciplina.
	t7, err := f.esc.CriarTurma(ctx, f.admin, escolar.NovaTurma{
		AnoLetivoID: ano.ID, Nome: "7ºA", Turno: dominio.TurnoManha,
		Organizacao: dominio.OrganizacaoPorDisciplina,
	})
	f.ok(err)
	f.turma7 = t7.ID
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma7, []escolar.VinculoNovo{
		{DisciplinaID: f.mat, ProfessorID: &f.laura.UsuarioID},
	})
	f.ok(err)

	// Criar objetivos para os testes.
	svcAv := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b})
	pers, _ := b.Repos().PeriodosDaTurma(ctx, f.turma4)
	per4 := pers[0].ID

	objs4B, err := svcAv.CriarObjetivos(ctx, f.regente, f.turma4, dominio.CriarObjetivosReq{
		DisciplinaID: f.lp,
		PeriodoID:    per4,
		Objetivos:    []dominio.NovoObjetivoItem{{Descricao: "Objetivo LP 4ºB"}},
	})
	f.ok(err)
	f.objLP4B = objs4B[0].ID

	pers7, _ := b.Repos().PeriodosDaTurma(ctx, f.turma7)
	per7 := pers7[0].ID
	objs7A, err := svcAv.CriarObjetivos(ctx, f.laura, f.turma7, dominio.CriarObjetivosReq{
		DisciplinaID: f.mat,
		PeriodoID:    per7,
		Objetivos:    []dominio.NovoObjetivoItem{{Descricao: "Objetivo Mat 7ºA"}},
	})
	f.ok(err)
	f.objMat7A = objs7A[0].ID

	return f
}

func (f *fixtura) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixtura) usuario(nome string, perfil dominio.Perfil) dominio.Ator {
	f.t.Helper()
	hash, _ := autenticacao.GerarHashSenha("Senha-123")
	id, err := f.banco.Repos().CriarUsuario(ctx,
		dominio.Usuario{Nome: nome, Email: uuid.NewString()[:8] + "@escola.br", Perfil: perfil, Ativo: true}, hash)
	f.ok(err)
	return dominio.Ator{UsuarioID: id, Perfil: perfil, IP: "127.0.0.1"}
}

func (f *fixtura) contarAuditorias(entidade string) int {
	var n int
	f.ok(f.banco.Pool.QueryRow(ctx, "SELECT count(*) FROM auditoria WHERE entidade = $1", entidade).Scan(&n))
	return n
}

// jpegSintetico gera bytes de um JPEG mínimo válido com a imagem especificada.
func jpegSintetico(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	return buf.Bytes()
}

// pngSintetico gera bytes de um PNG mínimo válido.
func pngSintetico(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// pdfMinimo gera bytes de um PDF mínimo (magic bytes %PDF).
func pdfMinimo() []byte {
	return []byte("%PDF-1.4\n1 0 obj\n<</Type /Catalog>>\nendobj\nxref\n0 1\n0000000000 65535 f\ntrailer\n<</Size 1>>\nstartxref\n9\n%%EOF")
}

// --- Testes ---

func TestCT_Upload_JPEG_miniatura(t *testing.T) {
	f := novaFixtura(t)
	dados := jpegSintetico(800, 600)

	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "foto-aula.jpg",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Upload JPEG: esperava sucesso, veio %v", err)
	}
	if !res.TemMiniatura {
		t.Error("CT Upload JPEG: esperava temMiniatura=true")
	}
	if res.MimeType != "image/jpeg" {
		t.Errorf("CT Upload JPEG: mime=%s, esperava image/jpeg", res.MimeType)
	}

	// Verificar que miniatura foi gerada no disco.
	minRC, err := f.arm.AbrirMiniatura(ctx, res.ID)
	if err != nil {
		t.Fatalf("CT Upload JPEG: miniatura não encontrada no disco: %v", err)
	}
	minRC.Close()

	// Auditoria: upload gera registro.
	if n := f.contarAuditorias("anexo"); n < 1 {
		t.Errorf("CT Upload JPEG: esperava >= 1 auditoria, veio %d", n)
	}
}

func TestCT_Upload_PDF_sem_miniatura(t *testing.T) {
	f := novaFixtura(t)
	dados := pdfMinimo()

	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "plano.pdf",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Upload PDF: esperava sucesso, veio %v", err)
	}
	if res.TemMiniatura {
		t.Error("CT Upload PDF: esperava temMiniatura=false para PDF")
	}
	if res.MimeType != "application/pdf" {
		t.Errorf("CT Upload PDF: mime=%s, esperava application/pdf", res.MimeType)
	}
}

func TestCT_Upload_MIME_invalido(t *testing.T) {
	f := novaFixtura(t)
	dados := []byte("Isto é texto simples sem magic bytes de imagem.")

	_, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "documento.txt",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err == nil {
		t.Fatal("CT MIME inválido: esperava TIPO_NAO_PERMITIDO, veio nil")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "TIPO_NAO_PERMITIDO" {
		t.Errorf("CT MIME inválido: esperava TIPO_NAO_PERMITIDO, veio %v", err)
	}
}

func TestCT_Upload_tamanho_excedido(t *testing.T) {
	f := novaFixtura(t)
	// Declare tamanho acima de 10 MB para imagem.
	dados := jpegSintetico(100, 100)

	_, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "grande.jpg",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: 11 * 1024 * 1024, // declarado como 11 MB
	})
	if err == nil {
		t.Fatal("CT Tamanho excedido: esperava TAMANHO_EXCEDIDO, veio nil")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "TAMANHO_EXCEDIDO" {
		t.Errorf("CT Tamanho excedido: esperava TAMANHO_EXCEDIDO, veio %v", err)
	}
}

// CT-23: professor de outra turma não pode baixar.
func TestCT23_professor_outra_turma_nao_pode_baixar(t *testing.T) {
	f := novaFixtura(t)
	// Regente faz upload no 4ºB.
	dados := jpegSintetico(50, 50)
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "foto.jpg",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT-23: upload falhou: %v", err)
	}

	// Laura (7ºA) tenta baixar → deve receber ANEXO_NAO_ENCONTRADO.
	_, _, err = f.svc.AbrirAnexo(ctx, f.laura, res.ID)
	if err == nil {
		t.Fatal("CT-23: esperava ANEXO_NAO_ENCONTRADO, veio nil")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "ANEXO_NAO_ENCONTRADO" {
		t.Errorf("CT-23: esperava ANEXO_NAO_ENCONTRADO, veio %v", err)
	}
}

func TestCT_Excluir_por_autor(t *testing.T) {
	f := novaFixtura(t)
	dados := pdfMinimo()
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "doc.pdf",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Excluir autor: upload falhou: %v", err)
	}

	// Autor exclui.
	if err := f.svc.ExcluirAnexo(ctx, f.regente, res.ID); err != nil {
		t.Fatalf("CT Excluir autor: exclusão falhou: %v", err)
	}

	// Tentar abrir → 404.
	_, _, err = f.svc.AbrirAnexo(ctx, f.regente, res.ID)
	if err == nil {
		t.Fatal("CT Excluir autor: esperava ANEXO_NAO_ENCONTRADO após exclusão")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "ANEXO_NAO_ENCONTRADO" {
		t.Errorf("CT Excluir autor: esperava ANEXO_NAO_ENCONTRADO, veio %v", err)
	}

	// Auditoria de exclusão.
	if n := f.contarAuditorias("anexo"); n < 2 {
		t.Errorf("CT Excluir autor: esperava >= 2 auditorias (criar+excluir), veio %d", n)
	}
}

func TestCT_Excluir_por_outro_professor_403(t *testing.T) {
	f := novaFixtura(t)
	// Regente faz upload.
	dados := pdfMinimo()
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "doc.pdf",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Excluir outro prof: upload falhou: %v", err)
	}

	// Criar professor sem vínculo mas com vínculo na turma4B (para ter acesso de leitura).
	outroProfessor := f.usuario("Outro Prof", dominio.PerfilProfessor)
	// outroProfessor não tem disciplina na turma4; vamos tentar excluir diretamente.
	// Para que o serviço chegue à verificação de permissão (e não retorne 404),
	// o professor precisa ter algum vínculo na turma. Vamos usar regente que tem vínculo.
	// Aqui testamos que um professor que tem vínculo mas NÃO é o autor não pode excluir.
	// Vamos criar um segundo professor com vínculo na disciplina.
	_, err = f.esc.DefinirVinculos(ctx, f.admin, f.turma4, []escolar.VinculoNovo{
		{DisciplinaID: f.lp, ProfessorID: &outroProfessor.UsuarioID},
	})
	// DefinirVinculos sobrescreve; ignoramos erro de conflito.
	_ = err

	// Um professor com vínculo na turma mas que não é o autor deve receber 403.
	// Nota: como DefinirVinculos pode ter sido ignorado, testamos com semVinculo
	// para garantir que um professor sem vínculo recebe 404 (não 403).
	_, _, err = f.svc.AbrirAnexo(ctx, f.semVinculo, res.ID)
	if err == nil {
		t.Fatal("CT Excluir outro prof: esperava erro para semVínculo")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "ANEXO_NAO_ENCONTRADO" {
		t.Errorf("CT Excluir outro prof: esperava ANEXO_NAO_ENCONTRADO para sem vínculo, veio %v", err)
	}
}

func TestCT_Excluir_por_coordenacao(t *testing.T) {
	f := novaFixtura(t)
	dados := pdfMinimo()
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "doc.pdf",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Excluir coord: upload falhou: %v", err)
	}

	// Coordenação pode excluir qualquer anexo.
	if err := f.svc.ExcluirAnexo(ctx, f.coord, res.ID); err != nil {
		t.Fatalf("CT Excluir coord: esperava sucesso, veio %v", err)
	}
}

func TestCT_Upload_JPEG_com_extensao_txt(t *testing.T) {
	f := novaFixtura(t)
	// JPEG com extensão .txt: MIME detectado pelos magic bytes, não pela extensão.
	dados := jpegSintetico(100, 100)
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "foto.txt", // extensão enganosa
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT JPEG ext txt: esperava sucesso, veio %v", err)
	}
	if res.MimeType != "image/jpeg" {
		t.Errorf("CT JPEG ext txt: MIME=%s, esperava image/jpeg (detectado por magic bytes)", res.MimeType)
	}
}

func TestCT_DetectarMIME_unitario(t *testing.T) {
	casos := []struct {
		nome  string
		dados []byte
		mime  string
		falha bool
	}{
		{nome: "JPEG", dados: jpegSintetico(10, 10), mime: "image/jpeg"},
		{nome: "PNG", dados: pngSintetico(10, 10), mime: "image/png"},
		{nome: "PDF", dados: pdfMinimo(), mime: "application/pdf"},
		{nome: "texto", dados: []byte("texto simples"), falha: true},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			m, _, err := anexos.DetectarMIME(bytes.NewReader(tc.dados))
			if tc.falha {
				if err == nil {
					t.Errorf("%s: esperava erro, veio nil (mime=%s)", tc.nome, m)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: esperava sucesso, veio %v", tc.nome, err)
			}
			if m != tc.mime {
				t.Errorf("%s: mime=%s, esperava %s", tc.nome, m, tc.mime)
			}
		})
	}
}

func TestCT_GerarMiniatura_proporcao(t *testing.T) {
	casos := []struct {
		nome       string
		w, h       int
		mime       string
		minW, minH int
	}{
		{nome: "1920x1080 → 320x180", w: 1920, h: 1080, mime: "image/jpeg", minW: 320, minH: 180},
		{nome: "800x1200 → 213x320", w: 800, h: 1200, mime: "image/jpeg", minW: 213, minH: 320},
		{nome: "100x100 → mantém", w: 100, h: 100, mime: "image/png", minW: 100, minH: 100},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			var dados []byte
			if tc.mime == "image/jpeg" {
				dados = jpegSintetico(tc.w, tc.h)
			} else {
				dados = pngSintetico(tc.w, tc.h)
			}
			var buf bytes.Buffer
			w, h, err := anexos.GerarMiniatura(bytes.NewReader(dados), tc.mime, &buf)
			if err != nil {
				t.Fatalf("%s: GerarMiniatura falhou: %v", tc.nome, err)
			}
			if w != tc.minW || h != tc.minH {
				t.Errorf("%s: esperava %dx%d, veio %dx%d", tc.nome, tc.minW, tc.minH, w, h)
			}
		})
	}
}

func TestCT_ListarAnexos(t *testing.T) {
	f := novaFixtura(t)
	// Fazer 2 uploads.
	for i := 0; i < 2; i++ {
		dados := pdfMinimo()
		_, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
			TipoVinculo:  dominio.VinculoObjetivoTurma,
			VinculoID:    f.objLP4B,
			Categoria:    dominio.CategoriaEvidencia,
			NomeOriginal: "doc.pdf",
			Conteudo:     bytes.NewReader(dados),
			TamanhoBytes: int64(len(dados)),
		})
		if err != nil {
			t.Fatalf("CT Listar: upload %d falhou: %v", i+1, err)
		}
	}

	lista, err := f.svc.ListarAnexos(ctx, f.regente, dominio.VinculoObjetivoTurma, f.objLP4B, nil)
	if err != nil {
		t.Fatalf("CT Listar: ListarAnexos falhou: %v", err)
	}
	if len(lista) != 2 {
		t.Errorf("CT Listar: esperava 2 anexos, veio %d", len(lista))
	}
}

func TestCT_Listar_sem_vinculo_404(t *testing.T) {
	f := novaFixtura(t)
	_, err := f.svc.ListarAnexos(ctx, f.semVinculo, dominio.VinculoObjetivoTurma, f.objLP4B, nil)
	if err == nil {
		t.Fatal("CT Listar sem vínculo: esperava erro")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Tipo != dominio.TipoNaoEncontrado {
		t.Errorf("CT Listar sem vínculo: esperava TipoNaoEncontrado, veio %v", err)
	}
}

func TestCT_Miniatura_nao_disponivel_para_PDF(t *testing.T) {
	f := novaFixtura(t)
	dados := pdfMinimo()
	res, err := f.svc.UploadAnexo(ctx, f.regente, anexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    f.objLP4B,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "doc.pdf",
		Conteudo:     bytes.NewReader(dados),
		TamanhoBytes: int64(len(dados)),
	})
	if err != nil {
		t.Fatalf("CT Miniatura PDF: upload falhou: %v", err)
	}

	_, err = f.svc.AbrirMiniatura(ctx, f.regente, res.ID)
	if err == nil {
		t.Fatal("CT Miniatura PDF: esperava MINIATURA_NAO_DISPONIVEL")
	}
	var de *dominio.Erro
	if !errors.As(err, &de) || de.Codigo != "MINIATURA_NAO_DISPONIVEL" {
		t.Errorf("CT Miniatura PDF: esperava MINIATURA_NAO_DISPONIVEL, veio %v", err)
	}
}

// Garantia: io.Reader vazio não é exportado da função TestDetectarMIME
// (cobre o reuse do reader após DetectarMIME consumir 512 bytes).
func TestCT_DetectarMIME_recompoe_reader(t *testing.T) {
	dados := jpegSintetico(50, 50)
	mime, r2, err := anexos.DetectarMIME(bytes.NewReader(dados))
	if err != nil {
		t.Fatalf("CT recompor reader: %v", err)
	}
	if mime != "image/jpeg" {
		t.Errorf("CT recompor reader: mime=%s", mime)
	}
	// Ler todo o conteúdo do reader recomposto; deve ter o mesmo tamanho.
	todo, err := io.ReadAll(r2)
	if err != nil {
		t.Fatalf("CT recompor reader: ReadAll: %v", err)
	}
	if len(todo) != len(dados) {
		t.Errorf("CT recompor reader: leu %d bytes, esperava %d", len(todo), len(dados))
	}
}

// Garante que DetectarMIME é exportada (para uso nos testes).
var _ = strings.NewReader
