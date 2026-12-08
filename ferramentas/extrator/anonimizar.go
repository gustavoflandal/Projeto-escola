package main

import "fmt"

// Anonimizar substitui os nomes reais dos alunos por A01…A12 (ou A01…AnN).
// A correspondência é feita pela ordem do slice Alunos (índice 0 → A01,
// índice 1 → A02, …), que é a ordem do número de chamada.
// O resultado pode entrar no Git; o original nunca deve.
func Anonimizar(carga CargaJSON) CargaJSON {
	// Construir mapa: nome real → pseudônimo.
	mapa := make(map[string]string, len(carga.Alunos))
	for i, a := range carga.Alunos {
		pseudo := fmt.Sprintf("A%02d", i+1)
		mapa[a.Nome] = pseudo
	}

	anon := carga

	// Anonimizar nomes dos alunos.
	alunos := make([]AlunoJSON, len(carga.Alunos))
	for i, a := range carga.Alunos {
		alunos[i] = AlunoJSON{
			Numero: a.Numero,
			Nome:   fmt.Sprintf("A%02d", i+1),
		}
	}
	anon.Alunos = alunos

	// Os demais campos usam alunoNumero (não nome), então não precisam de
	// alteração. Disciplinas, avaliações, chamadas e conteúdos ficam iguais.
	// O nome da escola e da turma é mantido (não são dados de menores).

	return anon
}
