---
name: checklist-autorizacao
description: Checklist e padrão de teste para autorização por vínculo no Alcance (professor × turma × disciplina, regência, coordenação, admin; 404 vs 403). Use ao criar ou alterar qualquer rota, serviço ou consulta que leia ou grave dados de turma, aluno, objetivo, avaliação, chamada, conteúdo ou anexo.
---

# Autorização por vínculo

Referências: ADR-0004; especificação, seções "Atores e permissões" e "Segurança › Autorização"; CT-20 a CT-25.

## Modelo
- **Vínculo docente:** `turma_disciplina(turma_id, disciplina_id, professor_id)`.
- **Regência:** `turma.regente_id`. "Regente" não é perfil; é relação com a turma.
- **Perfis de escola:** `coordenacao` lê tudo da escola, mas não edita avaliação, chamada ou objetivo da turma; `administrador` faz tudo.

## Matriz resumida (Fase 1)

| Ação | Professor (sua disciplina) | Regente (da turma) | Coordenação | Admin |
| --- | --- | --- | --- | --- |
| Ver turma, alunos, calendário | L | L | L | L |
| Cadastrar ou editar aluno e calendário | — (403) | ✔ | — (403) | ✔ |
| Ver contatos de responsáveis (D-07) | — (campos omitidos) | ✔ | L | ✔ |
| Cadastrar ou editar responsáveis | — (403) | ✔ | — (403) | ✔ |
| Lançar chamada e conteúdo | — (403) | ✔ | — (403) | ✔ (chamada) |
| Criar, editar ou desativar objetivo | ✔ só a sua disciplina | ✔ só a sua disciplina | — (403) | ✔ |
| Avaliar | ✔ só a sua disciplina | ✔ só a sua disciplina | — (403) | ✔ |
| Anexo de objetivo | ✔ (excluir só os seus) | ✔ | L + excluir | ✔ |
| Ver modalidade por período, instrumentos e grade de notas (M9a) | L | L | L | L |
| Alterar a modalidade e os pesos da mista (M9a, D-87) | — (403) | — (403) | ✔ | ✔ |
| Criar, editar, desativar e copiar instrumento; lançar nota (M9a) | ✔ só a sua disciplina | — (403) | — (403) | ✔ |
| Reabrir fechamento | — | — | ✔ | ✔ |
| Usuários e parâmetros | — | — | L | ✔ |

**Sem nenhum vínculo com a turma → 404 em tudo.**

## Checklist para cada rota ou serviço
- [ ] O serviço chama `autorizacao` **antes** de qualquer leitura de dados
- [ ] Rota por `alunoId` / `objetivoId` / `anexoId` / `chamadaId` resolve **primeiro** a turma de origem
- [ ] Recurso em lote (`PUT /avaliacoes`): **cada** item é conferido; um item fora do alcance invalida o lote inteiro
- [ ] Listagens filtram pelo alcance **no SQL** (junção com vínculo), não em memória
- [ ] Usuário e perfil vêm do contexto da sessão; nenhum campo do corpo decide permissão
- [ ] Sem vínculo → `dominio.ErrNaoEncontrado` → 404; com vínculo e sem permissão → `dominio.ErrProibido` → 403
- [ ] Coordenação recebe 403 em escrita pedagógica (CT-24)
- [ ] Anexos: `GET /anexos/{id}/conteudo` confere o vínculo; sem link público
- [ ] Escritas exigem token CSRF

**Rotas do M9a** (404 fora do alcance): `GET /turmas/{id}/modalidades`, `PUT /turmas/{id}/disciplinas/{disciplinaId}/modalidades`, `GET`/`POST /turmas/{id}/instrumentos`, `POST /turmas/{id}/instrumentos/copiar` (a origem fora do alcance também é 404), `PATCH /instrumentos/{id}` (de outra turma: 404 `INSTRUMENTO_NAO_ENCONTRADO`), `GET /turmas/{id}/notas`, `PUT /notas` (aluno de outra turma: 422 `ALUNO_FORA_DA_TURMA`). Testes: `TestNotasProfessorSemVinculo404`, `TestInstrumentoDeOutraTurma404`, `TestNotasProfessorDeOutraDisciplina403`, `TestNotasCoordenacao403`, `TestModalidadeProfessor403`.

## Teste-padrão (integração)

```go
func TestAutorizacao_GravarAvaliacoes(t *testing.T) {
    f := novaFixtura(t) // turma 4ºB; Matemática (profMat, regente) e Arte (profArte); coordenação; admin; profSemVinculo
    casos := []struct {
        nome    string
        usuario Usuario
        objetivo uuid.UUID
        status  int
    }{
        {"CT-21 professor de Arte avalia Matemática", f.profArte, f.objMat, 403},
        {"CT-24 coordenação tenta editar avaliação", f.coord, f.objMat, 403},
        {"CT-20 professor sem vínculo", f.profSemVinculo, f.objMat, 404},
        {"regente da disciplina avalia", f.profMat, f.objMat, 200},
        {"admin avalia", f.admin, f.objMat, 200},
    }
    for _, c := range casos {
        t.Run(c.nome, func(t *testing.T) { /* PUT /avaliacoes como c.usuario; conferir status e que nada foi gravado quando != 200 */ })
    }
}
```

Toda rota nova ganha uma tabela assim. Sempre confira também que **nada foi gravado** nos casos negados.
