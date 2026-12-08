package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"

	"github.com/google/uuid"

	"alcance/internal/aplicacao"
	"alcance/internal/armazenamento"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	svcAnexos "alcance/internal/servico/anexos"
	"alcance/internal/servico/avaliacao"
)

// semearAnexos insere anexos fictícios para 2 objetivos do 4ºB e 1 do 7ºA.
// Usa imagens PNG sintéticas geradas em memória (sem arquivos externos) e
// um PDF mínimo válido. Deve ser chamado após semearAvaliacao.
func semearAnexos(ctx context.Context, b *repositorio.Banco, regente, laura dominio.Ator,
	turma4, turma7 uuid.UUID, dirAnexos string) error {

	arm := &armazenamento.Local{Dir: dirAnexos}
	svc := svcAnexos.Novo(aplicacao.ArmazemAnexos{Banco: b, Auditoria: motorDemo}, arm)
	svcAv := avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: b, Auditoria: motorDemo})

	// Buscar um objetivo do 4ºB.
	periodos4, err := b.Repos().PeriodosDaTurma(ctx, turma4)
	if err != nil {
		return err
	}
	discs, _ := b.Repos().Disciplinas(ctx, false)
	lpID := uuid.Nil
	for _, d := range discs {
		if d.Nome == "Língua Portuguesa" {
			lpID = d.ID
			break
		}
	}
	objs4B, err := svcAv.ListarObjetivos(ctx, regente, turma4, lpID, periodos4[0].ID)
	if err != nil || len(objs4B.Objetivos) == 0 {
		return nil // sem objetivos; ignora silenciosamente
	}
	_ = objs4B
	// Os anexos de evidência do 4ºB ficam no conteúdo diário de 10/02 (D-37: o
	// objetivo nasce do conteúdo, e a galeria vive no registro do dia).
	conteudo4B := dominio.VinculoConteudoID(turma4, "2026-02-10", 1)

	// Buscar um objetivo do 7ºA.
	periodos7, err := b.Repos().PeriodosDaTurma(ctx, turma7)
	if err != nil {
		return err
	}
	matID := uuid.Nil
	for _, d := range discs {
		if d.Nome == "Matemática" {
			matID = d.ID
			break
		}
	}
	objs7A, err := svcAv.ListarObjetivos(ctx, laura, turma7, matID, periodos7[0].ID)
	if err != nil || len(objs7A.Objetivos) == 0 {
		return nil
	}
	obj7A1 := objs7A.Objetivos[0].ID

	// 1. PNG azul no objetivo 1 do 4ºB.
	png1 := pngColorido(200, 150, color.RGBA{R: 70, G: 130, B: 200, A: 255})
	if _, err := svc.UploadAnexo(ctx, regente, svcAnexos.UploadReq{
		TipoVinculo:   dominio.VinculoConteudoAula,
		VinculoID:     conteudo4B,
		TurmaIDDireto: &turma4,
		Categoria:     dominio.CategoriaEvidencia,
		NomeOriginal:  "atividade-alunos.png",
		Conteudo:      bytes.NewReader(png1),
		TamanhoBytes:  int64(len(png1)),
	}); err != nil {
		return err
	}

	// 2. PNG verde no objetivo 1 do 4ºB (segundo anexo).
	png2 := pngColorido(320, 240, color.RGBA{R: 80, G: 180, B: 100, A: 255})
	if _, err := svc.UploadAnexo(ctx, regente, svcAnexos.UploadReq{
		TipoVinculo:   dominio.VinculoConteudoAula,
		VinculoID:     conteudo4B,
		TurmaIDDireto: &turma4,
		Categoria:     dominio.CategoriaEvidencia,
		NomeOriginal:  "producao-textual.png",
		Conteudo:      bytes.NewReader(png2),
		TamanhoBytes:  int64(len(png2)),
	}); err != nil {
		return err
	}

	// 2b. PDF no mesmo conteúdo do 4ºB.
	pdf4 := pdfMinimoDemostracao()
	if _, err := svc.UploadAnexo(ctx, regente, svcAnexos.UploadReq{
		TipoVinculo:   dominio.VinculoConteudoAula,
		VinculoID:     conteudo4B,
		TurmaIDDireto: &turma4,
		Categoria:     dominio.CategoriaGeral,
		NomeOriginal:  "roteiro-de-leitura-4b.pdf",
		Conteudo:      bytes.NewReader(pdf4),
		TamanhoBytes:  int64(len(pdf4)),
	}); err != nil {
		return err
	}

	// 3. PDF fictício no objetivo do 7ºA.
	pdfBytes := pdfMinimoDemostracao()
	if _, err := svc.UploadAnexo(ctx, laura, svcAnexos.UploadReq{
		TipoVinculo:  dominio.VinculoObjetivoTurma,
		VinculoID:    obj7A1,
		Categoria:    dominio.CategoriaEvidencia,
		NomeOriginal: "lista-exercicios-equacoes.pdf",
		Conteudo:     bytes.NewReader(pdfBytes),
		TamanhoBytes: int64(len(pdfBytes)),
	}); err != nil {
		return err
	}

	return nil
}

// pngColorido gera um PNG sólido de cor uniforme.
func pngColorido(w, h int, c color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// pdfMinimoDemostracao gera um PDF mínimo válido para fins de demonstração.
func pdfMinimoDemostracao() []byte {
	return []byte(
		"%PDF-1.4\n" +
			"1 0 obj\n<</Type /Catalog /Pages 2 0 R>>\nendobj\n" +
			"2 0 obj\n<</Type /Pages /Kids [3 0 R] /Count 1>>\nendobj\n" +
			"3 0 obj\n<</Type /Page /Parent 2 0 R /MediaBox [0 0 595 842]>>\nendobj\n" +
			"xref\n0 4\n0000000000 65535 f\n0000000009 00000 n\n" +
			"0000000058 00000 n\n0000000115 00000 n\n" +
			"trailer\n<</Size 4 /Root 1 0 R>>\n" +
			"startxref\n190\n%%EOF\n")
}
