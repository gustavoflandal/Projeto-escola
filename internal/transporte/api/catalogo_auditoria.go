package api

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

// TipoCaptura diz como a rota entra na auditoria (contrato M7b, 4.2).
type TipoCaptura string

const (
	// TipoLeitura: acesso configurável, gravado pelo middleware pela fila, se a resposta for 2xx.
	TipoLeitura TipoCaptura = "leitura"
	// TipoLeituraObrigatoria: acesso obrigatório, gravado pelo serviço antes dos dados.
	TipoLeituraObrigatoria TipoCaptura = "leitura_obrigatoria"
	// TipoEscrita: cadastro, alteração ou exclusão, gravados pelo serviço na transação.
	TipoEscrita TipoCaptura = "escrita"
	// TipoExportacao: exportação gravada pelo serviço antes do primeiro byte.
	TipoExportacao TipoCaptura = "exportacao"
	// TipoImpressao: aviso de impressão do navegador (tela vem do corpo).
	TipoImpressao TipoCaptura = "impressao"
	// TipoEntrada: acesso da tela sessao, com o usuário que acabou de entrar.
	TipoEntrada TipoCaptura = "entrada"
	// TipoIgnorar: nada é gravado; a rota é explícita no catálogo para não ficar sem decisão.
	TipoIgnorar TipoCaptura = "ignorar"
)

// Objeto diz qual parâmetro da rota (ou da consulta) preenche entidade, entidade_id e, quando a
// entidade é "aluno", alunos_ids no registro de acesso.
type Objeto struct {
	Entidade string
	Param    string
	// Consulta indica que Param é um parâmetro de consulta (?turmaId=), e não do caminho.
	Consulta bool
}

// EntradaCatalogo é a decisão de auditoria de uma rota.
type EntradaCatalogo struct {
	Tela   string
	Tipo   TipoCaptura
	Objeto Objeto
}

const prefixoAPI = "/api/v1"

func leitura(tela string, o ...Objeto) EntradaCatalogo {
	e := EntradaCatalogo{Tela: tela, Tipo: TipoLeitura}
	if len(o) > 0 {
		e.Objeto = o[0]
	}
	return e
}

func escrita(tela string) EntradaCatalogo { return EntradaCatalogo{Tela: tela, Tipo: TipoEscrita} }

func daTurma(param string) Objeto { return Objeto{Entidade: "turma", Param: param} }

// catalogoRotas mapeia "MÉTODO padrão" de toda rota de /api/v1 para a tela e o tipo de captura.
// Uma rota nova só passa nos testes depois de entrar aqui (TestTodaRotaTemTelaEAcao).
var catalogoRotas = map[string]EntradaCatalogo{
	// Sessão e conta
	"POST /api/v1/sessao":            {Tela: "sessao", Tipo: TipoEntrada, Objeto: Objeto{Entidade: "usuario"}},
	"POST /api/v1/senha/recuperacao": {Tela: "sessao", Tipo: TipoIgnorar},
	"POST /api/v1/senha/redefinicao": escrita("sessao"),
	"GET /api/v1/eu":                 {Tela: "sessao", Tipo: TipoIgnorar},
	"DELETE /api/v1/sessao":          {Tela: "sessao", Tipo: TipoIgnorar},
	"POST /api/v1/senha/troca":       escrita("sessao"),

	// Administração e cadastro escolar
	"GET /api/v1/escola":                                      leitura("admin.escola"),
	"PUT /api/v1/escola":                                      escrita("admin.escola"),
	"GET /api/v1/disciplinas":                                 leitura("admin.disciplinas"),
	"POST /api/v1/disciplinas":                                escrita("admin.disciplinas"),
	"PATCH /api/v1/disciplinas/{id}":                          escrita("admin.disciplinas"),
	"GET /api/v1/usuarios":                                    leitura("admin.usuarios"),
	"POST /api/v1/usuarios":                                   escrita("admin.usuarios"),
	"PATCH /api/v1/usuarios/{id}":                             escrita("admin.usuarios"),
	"POST /api/v1/usuarios/{id}/senha-temporaria":             escrita("admin.usuarios"),
	"GET /api/v1/anos-letivos":                                leitura("admin.anos_letivos"),
	"GET /api/v1/modelos-perfil-avaliacao":                    leitura("admin.anos_letivos"),
	"POST /api/v1/anos-letivos":                               escrita("admin.anos_letivos"),
	"PUT /api/v1/anos-letivos/{id}":                           escrita("admin.anos_letivos"),
	"GET /api/v1/anos-letivos/{id}/perfil-avaliacao":          leitura("admin.perfil_avaliacao", Objeto{Entidade: "ano_letivo", Param: "id"}),
	"PUT /api/v1/anos-letivos/{id}/perfil-avaliacao":          escrita("admin.perfil_avaliacao"),
	"GET /api/v1/turmas":                                      leitura("admin.turmas"),
	"GET /api/v1/turmas/{id}":                                 leitura("admin.turmas", daTurma("id")),
	"POST /api/v1/turmas":                                     escrita("admin.turmas"),
	"PATCH /api/v1/turmas/{id}":                               escrita("admin.turmas"),
	"PUT /api/v1/turmas/{id}/disciplinas":                     escrita("admin.turmas"),
	"GET /api/v1/configuracao/smtp":                           leitura("admin.email"),
	"PUT /api/v1/configuracao/smtp":                           escrita("admin.email"),
	"GET /api/v1/turmas/{id}/alunos":                          leitura("alunos", daTurma("id")),
	"POST /api/v1/turmas/{id}/alunos":                         escrita("alunos"),
	"POST /api/v1/turmas/{id}/alunos/renumerar":               escrita("alunos"),
	"PATCH /api/v1/alunos/{id}":                               escrita("alunos"),
	"DELETE /api/v1/alunos/{id}":                              escrita("alunos"),
	"POST /api/v1/alunos/{id}/reativar":                       escrita("alunos"),
	"GET /api/v1/alunos/{id}/responsaveis":                    leitura("alunos", Objeto{Entidade: "aluno", Param: "id"}),
	"POST /api/v1/alunos/{id}/responsaveis":                   escrita("alunos"),
	"PATCH /api/v1/alunos/{id}/responsaveis/{responsavelId}":  escrita("alunos"),
	"DELETE /api/v1/alunos/{id}/responsaveis/{responsavelId}": escrita("alunos"),
	"GET /api/v1/turmas/{id}/dias-letivos":                    leitura("calendario", daTurma("id")),
	"POST /api/v1/turmas/{id}/dias-letivos":                   escrita("calendario"),
	"PATCH /api/v1/dias-letivos/{id}":                         escrita("calendario"),
	"DELETE /api/v1/dias-letivos/{id}":                        escrita("calendario"),

	// Ajuste da nota final pelo professor (M8, D-43): escrita no mínimo obrigatório (entidade nota_final_ajuste)
	"PUT /api/v1/turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final":    escrita("quadro_medias.ajuste"),
	"DELETE /api/v1/turmas/{id}/alunos/{alunoId}/disciplinas/{disciplinaId}/ajuste-nota-final": escrita("quadro_medias.ajuste"),

	// Diário
	"GET /api/v1/turmas/{id}/chamada":                            leitura("chamada.grade", daTurma("id")),
	"GET /api/v1/turmas/{id}/chamada/{data}":                     leitura("chamada.dia", daTurma("id")),
	"PUT /api/v1/turmas/{id}/chamada/{data}":                     escrita("chamada.dia"),
	"POST /api/v1/turmas/{id}/chamada/{data}/aulas-extras":       escrita("chamada.dia"),
	"DELETE /api/v1/turmas/{id}/chamada/{data}/aulas/{ordem}":    escrita("chamada.dia"),
	"GET /api/v1/turmas/{id}/conteudos":                          leitura("conteudo", daTurma("id")),
	"PUT /api/v1/turmas/{id}/conteudos/{data}":                   escrita("conteudo"),
	"PATCH /api/v1/turmas/{id}/conteudos/{data}/{ordem}/aplicar": escrita("conteudo"),
	"GET /api/v1/turmas/{id}/grade-horaria":                      leitura("grade_horaria", daTurma("id")),
	"PUT /api/v1/turmas/{id}/grade-horaria":                      escrita("grade_horaria"),
	"GET /api/v1/painel/pendencias":                              leitura("painel"),

	// Objetivos, avaliação e fechamento
	"GET /api/v1/turmas/{id}/objetivos":                    leitura("objetivos", daTurma("id")),
	"POST /api/v1/turmas/{id}/objetivos":                   escrita("objetivos"),
	"PATCH /api/v1/objetivos/{id}":                         escrita("objetivos"),
	"DELETE /api/v1/objetivos/{id}":                        escrita("objetivos"),
	"GET /api/v1/catalogo-objetivos":                       leitura("objetivos"),
	"GET /api/v1/turmas/{id}/avaliacoes":                   leitura("avaliacao.grade", daTurma("id")),
	"PUT /api/v1/avaliacoes":                               escrita("avaliacao.grade"),
	"GET /api/v1/turmas/{id}/fechamento":                   leitura("fechamento", daTurma("id")),
	"POST /api/v1/turmas/{id}/fechamento":                  escrita("fechamento"),
	"DELETE /api/v1/turmas/{id}/fechamento/{fechamentoId}": escrita("fechamento"),

	// Avaliação por notas (M9a): modalidade por período, instrumentos e notas. O lançamento, a modalidade e o
	// instrumento são mínimo obrigatório (ADR-0018, item 3), gravados pelo serviço na transação.
	"GET /api/v1/turmas/{id}/modalidades":                            leitura("turmas.modalidade", daTurma("id")),
	"PUT /api/v1/turmas/{id}/disciplinas/{disciplinaId}/modalidades": escrita("turmas.modalidade"),
	"GET /api/v1/turmas/{id}/instrumentos":                           leitura("instrumentos", daTurma("id")),
	"POST /api/v1/turmas/{id}/instrumentos":                          escrita("instrumentos"),
	"POST /api/v1/turmas/{id}/instrumentos/copiar":                   escrita("instrumentos"),
	"PATCH /api/v1/instrumentos/{id}":                                escrita("instrumentos"),
	"GET /api/v1/turmas/{id}/notas":                                  leitura("notas.grade", daTurma("id")),
	"PUT /api/v1/notas":                                              escrita("notas.grade"),

	// Exame final (M9b): a nota de exame, sem fechamento, só tem a auditoria como registro de correção (mínimo obrigatório).
	"GET /api/v1/turmas/{id}/exames": leitura("notas.exame", daTurma("id")),
	"PUT /api/v1/exames":             escrita("notas.exame"),

	// Anexos
	"GET /api/v1/objetivos/{id}/anexos":                                   leitura("anexos", Objeto{Entidade: "objetivo_turma", Param: "id"}),
	"GET /api/v1/turmas/{id}/anexos":                                      leitura("anexos", daTurma("id")),
	"GET /api/v1/turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos":  leitura("anexos", daTurma("turmaId")),
	"GET /api/v1/anexos/{id}/conteudo":                                    leitura("anexos", Objeto{Entidade: "anexo", Param: "id"}),
	"GET /api/v1/anexos/{id}/miniatura":                                   leitura("anexos", Objeto{Entidade: "anexo", Param: "id"}),
	"POST /api/v1/objetivos/{id}/anexos":                                  escrita("anexos"),
	"POST /api/v1/turmas/{id}/anexos":                                     escrita("anexos"),
	"POST /api/v1/turmas/{turmaId}/conteudos/{data}/aulas/{ordem}/anexos": escrita("anexos"),
	"DELETE /api/v1/anexos/{id}":                                          escrita("anexos"),

	// Médias, boletim e análise
	"GET /api/v1/turmas/{id}/medias":                        leitura("quadro_medias", daTurma("id")),
	"GET /api/v1/turmas/{id}/alunos/{alunoId}/boletim":      leitura("boletim", Objeto{Entidade: "aluno", Param: "alunoId"}),
	"GET /api/v1/turmas/{id}/alunos/{alunoId}/boletim.html": {Tela: "boletim", Tipo: TipoExportacao, Objeto: Objeto{Entidade: "aluno", Param: "alunoId"}},
	"GET /api/v1/turmas/{id}/alertas":                       leitura("painel", daTurma("id")),
	"GET /api/v1/analise/matriz":                            leitura("analise.matriz", Objeto{Entidade: "turma", Param: "turmaId", Consulta: true}),
	"GET /api/v1/analise/cobertura":                         leitura("analise.cobertura", Objeto{Entidade: "turma", Param: "turmaId", Consulta: true}),

	// Painel de performance (M7a: três rotas sobre o quadro de médias)
	"GET /api/v1/painel/turmas":   leitura("painel.performance"),
	"GET /api/v1/painel/periodos": leitura("painel.performance"),
	"GET /api/v1/painel/resumo":   leitura("painel.performance"),

	// Contraturno
	"GET /api/v1/contraturno/atividades":                                 leitura("contraturno.atividades"),
	"GET /api/v1/contraturno/atividades/{id}":                            leitura("contraturno.atividades", Objeto{Entidade: "contraturno_atividade", Param: "id"}),
	"GET /api/v1/contraturno/atividades/{id}/participantes":              leitura("contraturno.atividades", Objeto{Entidade: "contraturno_atividade", Param: "id"}),
	"POST /api/v1/contraturno/atividades":                                escrita("contraturno.atividades"),
	"DELETE /api/v1/contraturno/atividades/{id}":                         escrita("contraturno.atividades"),
	"PATCH /api/v1/contraturno/atividades/{id}/reativar":                 escrita("contraturno.atividades"),
	"DELETE /api/v1/contraturno/atividades/{id}/permanente":              escrita("contraturno.atividades"),
	"GET /api/v1/contraturno/atividades/{id}/encontros":                  leitura("contraturno.presenca", Objeto{Entidade: "contraturno_atividade", Param: "id"}),
	"GET /api/v1/contraturno/atividades/{id}/encontros/{encontroId}":     leitura("contraturno.presenca", Objeto{Entidade: "contraturno_atividade", Param: "id"}),
	"PUT /api/v1/contraturno/atividades/{id}/encontros/{data}/presencas": escrita("contraturno.presenca"),
	"GET /api/v1/contraturno/matriculas":                                 leitura("contraturno.matriculas"),
	"POST /api/v1/contraturno/matriculas":                                escrita("contraturno.matriculas"),
	"DELETE /api/v1/contraturno/matriculas/{id}":                         escrita("contraturno.matriculas"),
	"POST /api/v1/contraturno/inscricoes":                                escrita("contraturno.matriculas"),
	"DELETE /api/v1/contraturno/inscricoes/{id}":                         escrita("contraturno.matriculas"),

	// Auditoria
	"GET /api/v1/auditoria":              {Tela: auditoria.TelaConsulta, Tipo: TipoLeituraObrigatoria},
	"GET /api/v1/auditoria/{id}":         {Tela: auditoria.TelaConsulta, Tipo: TipoLeituraObrigatoria, Objeto: Objeto{Entidade: "auditoria", Param: "id"}},
	"GET /api/v1/auditoria/exportacao":   {Tela: auditoria.TelaConsulta, Tipo: TipoExportacao},
	"GET /api/v1/auditoria/verificacao":  {Tela: auditoria.TelaVerificacao, Tipo: TipoLeituraObrigatoria},
	"GET /api/v1/auditoria/configuracao": {Tela: auditoria.TelaAdminAuditoria, Tipo: TipoLeituraObrigatoria},
	"PUT /api/v1/auditoria/configuracao": escrita(auditoria.TelaAdminAuditoria),
	"POST /api/v1/auditoria/impressao":   {Tipo: TipoImpressao},
}

// acaoImplicita diz quais ações a tela precisa ter disponíveis para o tipo de captura da rota.
func acaoImplicitaDisponivel(telas *auditoria.Catalogo, e EntradaCatalogo) bool {
	disponivel := func(a ...dominio.AcaoAuditoria) bool {
		for _, x := range a {
			if _, ok := telas.Celula(e.Tela, x); ok {
				return true
			}
		}
		return false
	}
	switch e.Tipo {
	case TipoLeitura, TipoLeituraObrigatoria, TipoEntrada:
		return disponivel(dominio.AcaoAcesso)
	case TipoEscrita:
		return disponivel(dominio.AcaoCadastro, dominio.AcaoAlteracao, dominio.AcaoExclusao)
	case TipoExportacao:
		return disponivel(dominio.AcaoExportacao)
	}
	return true
}

// conferirCatalogo percorre as rotas registradas sob /api/v1 e devolve erro se alguma não tiver
// entrada no catálogo, se a tela da entrada não existir, se a ação implícita não estiver
// disponível na tela, ou se o catálogo tiver entrada de uma rota que não existe mais. As
// mensagens nomeiam a rota (contrato 4.4).
func conferirCatalogo(rotas chi.Routes, cat map[string]EntradaCatalogo, telas *auditoria.Catalogo) error {
	var problemas []string
	vistas := map[string]bool{}
	err := chi.Walk(rotas, func(metodo, rota string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if rota != prefixoAPI && !strings.HasPrefix(rota, prefixoAPI+"/") {
			return nil
		}
		chave := metodo + " " + rota
		vistas[chave] = true
		e, ok := cat[chave]
		if !ok {
			problemas = append(problemas, fmt.Sprintf("rota sem tela de auditoria: %s (inclua em catalogo_auditoria.go)", chave))
			return nil
		}
		if e.Tipo == TipoImpressao {
			return nil // a tela vem do corpo
		}
		if _, existe := telas.Tela(e.Tela); !existe {
			problemas = append(problemas, fmt.Sprintf("rota %s aponta para a tela inexistente %q", chave, e.Tela))
			return nil
		}
		if !acaoImplicitaDisponivel(telas, e) {
			problemas = append(problemas, fmt.Sprintf("rota %s: a tela %q não tem a ação do tipo %q disponível", chave, e.Tela, e.Tipo))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("percorrer rotas: %w", err)
	}
	for chave := range cat {
		if !vistas[chave] {
			problemas = append(problemas, fmt.Sprintf("entrada do catálogo sem rota correspondente: %s", chave))
		}
	}
	if len(problemas) == 0 {
		return nil
	}
	sort.Strings(problemas)
	return fmt.Errorf("%s", strings.Join(problemas, "\n"))
}
