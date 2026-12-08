package api

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"alcance/internal/dominio"
	"alcance/internal/servico/auditoria"
)

// Rotas da auditoria (marco M7b, docs/arquitetura/marcos/m7b-motor-de-auditoria.md, seção 8).
// Os handlers só decodificam, chamam o serviço e serializam: o perfil e as regras ficam no serviço.
func (s *Servidor) rotasAuditoria(r chi.Router) {
	r.Get("/auditoria", s.listarAuditoria)
	r.Get("/auditoria/exportacao", s.exportarAuditoria)
	r.Get("/auditoria/verificacao", s.verificarAuditoria)
	r.Get("/auditoria/configuracao", s.lerConfiguracaoAuditoria)
	r.Put("/auditoria/configuracao", s.gravarConfiguracaoAuditoria)
	r.Post("/auditoria/impressao", s.registrarImpressao)
	r.Get("/auditoria/{id}", s.detalharAuditoria)
}

// ---- Origem e captura de acesso -------------------------------------------------------------

// origemReq é a decisão do catálogo para a rota da requisição, mais o que o handler da entrada
// informa depois (quem entrou).
type origemReq struct {
	entrada        EntradaCatalogo
	usuarioEntrada uuid.UUID
}

type chaveOrigem struct{}

func origemAuditoriaDe(ctx context.Context) *origemReq {
	o, _ := ctx.Value(chaveOrigem{}).(*origemReq)
	return o
}

// origemAuditoria resolve a tela e o tipo da rota no catálogo (já com a rota casada, por isso fica
// no grupo interno do chi) e, depois do handler, grava o acesso das rotas de leitura e da entrada
// pela fila, se a resposta foi 2xx (contrato 5.1 e 5.2). Nunca bloqueia nem falha a requisição.
func (s *Servidor) origemAuditoria(prox http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chave := r.Method + " " + chi.RouteContext(r.Context()).RoutePattern()
		e, ok := catalogoRotas[chave]
		if !ok {
			// Só ocorreria se TestTodaRotaTemTelaEAcao fosse ignorado: registra e segue como "sistema".
			s.log.ErrorContext(r.Context(), "auditoria: rota sem tela no catálogo", "rota", chave)
			e = EntradaCatalogo{Tela: auditoria.TelaSistema, Tipo: TipoIgnorar}
		}
		o := &origemReq{entrada: e}
		r = r.WithContext(context.WithValue(r.Context(), chaveOrigem{}, o))
		if s.auditoria == nil || (e.Tipo != TipoLeitura && e.Tipo != TipoEntrada) {
			prox.ServeHTTP(w, r)
			return
		}
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		prox.ServeHTTP(ww, r)
		if st := ww.Status(); st != 0 && (st < 200 || st >= 300) {
			return
		}
		s.capturarAcesso(r, o)
	})
}

// capturarAcesso monta o registro de acesso (sem parâmetros de consulta nem corpo: minimização) e
// o entrega à fila.
func (s *Servidor) capturarAcesso(r *http.Request, o *origemReq) {
	var usuario uuid.UUID
	if o.entrada.Tipo == TipoEntrada {
		usuario = o.usuarioEntrada
	} else if aut, ok := autenticadoDe(r.Context()); ok {
		usuario = aut.Usuario.ID
	}
	if usuario == uuid.Nil {
		return
	}
	reg := dominio.RegistroAuditoria{
		UsuarioID: &usuario, IP: ipDe(r), Navegador: r.UserAgent(), Tela: o.entrada.Tela, Acao: dominio.AcaoAcesso,
	}
	if d := dispositivoDe(r.Context()); d != nil {
		id := d.id
		reg.Dispositivo = &id
	}
	if ob := o.entrada.Objeto; ob.Entidade != "" {
		reg.Entidade = ob.Entidade
		switch {
		case ob.Param == "":
			if o.entrada.Tipo == TipoEntrada {
				id := usuario
				reg.EntidadeID = &id
			}
		default:
			bruto := chi.URLParam(r, ob.Param)
			if ob.Consulta {
				bruto = r.URL.Query().Get(ob.Param)
			}
			if id, err := uuid.Parse(bruto); err == nil {
				reg.EntidadeID = &id
				if ob.Entidade == "aluno" {
					reg.AlunosIDs = []uuid.UUID{id}
				}
			}
		}
	}
	s.auditoria.RegistrarAcesso(reg)
}

// ---- Filtros --------------------------------------------------------------------------------

var errFiltroInvalido = dominio.NovoErro(dominio.TipoValidacao, "FILTRO_INVALIDO", "Algum filtro é inválido.")

func filtroDe(r *http.Request) (auditoria.Filtro, error) {
	q := r.URL.Query()
	var f auditoria.Filtro
	data := func(nome string) (*dominio.Data, error) {
		if q.Get(nome) == "" {
			return nil, nil
		}
		d, err := dominio.LerData(q.Get(nome))
		if err != nil {
			return nil, errFiltroInvalido.ComCampo(nome, "Use a data no formato AAAA-MM-DD.")
		}
		return &d, nil
	}
	id := func(nome string) (*uuid.UUID, error) {
		if q.Get(nome) == "" {
			return nil, nil
		}
		u, err := uuid.Parse(q.Get(nome))
		if err != nil {
			return nil, errFiltroInvalido.ComCampo(nome, "Identificador inválido.")
		}
		return &u, nil
	}
	inteiro := func(nome string) (int, error) {
		if q.Get(nome) == "" {
			return 0, nil
		}
		n, err := strconv.Atoi(q.Get(nome))
		if err != nil || n < 1 {
			return 0, errFiltroInvalido.ComCampo(nome, "Informe um número inteiro maior que zero.")
		}
		return n, nil
	}
	var err error
	if f.De, err = data("de"); err != nil {
		return f, err
	}
	if f.Ate, err = data("ate"); err != nil {
		return f, err
	}
	if f.UsuarioID, err = id("usuarioId"); err != nil {
		return f, err
	}
	if f.EntidadeID, err = id("entidadeId"); err != nil {
		return f, err
	}
	if f.AlunoID, err = id("alunoId"); err != nil {
		return f, err
	}
	if f.Dispositivo, err = id("dispositivo"); err != nil {
		return f, err
	}
	if f.Pagina, err = inteiro("pagina"); err != nil {
		return f, err
	}
	if f.TamanhoPagina, err = inteiro("tamanhoPagina"); err != nil {
		return f, err
	}
	f.Tela, f.Acao, f.Entidade = q.Get("tela"), q.Get("acao"), q.Get("entidade")
	return f, nil
}

// ---- Handlers -------------------------------------------------------------------------------

// GET /api/v1/auditoria
func (s *Servidor) listarAuditoria(w http.ResponseWriter, r *http.Request) {
	f, err := filtroDe(r)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	p, err := s.auditoria.Listar(r.Context(), ator(r), f)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, p)
}

// GET /api/v1/auditoria/{id}
func (s *Servidor) detalharAuditoria(w http.ResponseWriter, r *http.Request) {
	id, err := idDaRota(r, "id")
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	d, err := s.auditoria.Detalhar(r.Context(), ator(r), id)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, d)
}

// GET /api/v1/auditoria/exportacao: o registro de exportação é gravado antes do primeiro byte; se
// falhar, a resposta é 500 e nenhum arquivo é entregue.
func (s *Servidor) exportarAuditoria(w http.ResponseWriter, r *http.Request) {
	f, err := filtroDe(r)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	iniciou := false
	err = s.auditoria.Exportar(r.Context(), ator(r), f, func(nome string) (io.Writer, error) {
		h := w.Header()
		h.Set("Content-Type", "text/csv; charset=utf-8")
		h.Set("Content-Disposition", `attachment; filename="`+nome+`"`)
		w.WriteHeader(http.StatusOK)
		iniciou = true
		return w, nil
	})
	if err != nil {
		if iniciou {
			s.log.ErrorContext(r.Context(), "exportação da auditoria interrompida", "erro", err)
			return
		}
		escreverErro(w, r, s.log, err)
	}
}

// GET /api/v1/auditoria/verificacao
func (s *Servidor) verificarAuditoria(w http.ResponseWriter, r *http.Request) {
	v, err := s.auditoria.VerificarIntegridade(r.Context(), ator(r), r.URL.Query().Get("cadeia"))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, v)
}

// GET /api/v1/auditoria/configuracao
func (s *Servidor) lerConfiguracaoAuditoria(w http.ResponseWriter, r *http.Request) {
	c, err := s.auditoria.LerConfiguracao(r.Context(), ator(r))
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, c)
}

// PUT /api/v1/auditoria/configuracao: o perfil é conferido antes do corpo, para que quem não vê o
// recurso receba 404 qualquer que seja o corpo enviado.
func (s *Servidor) gravarConfiguracaoAuditoria(w http.ResponseWriter, r *http.Request) {
	if err := auditoria.ExigirAlteracao(ator(r)); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	var corpo auditoria.GravarConfiguracaoReq
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	c, err := s.auditoria.GravarConfiguracao(r.Context(), ator(r), corpo)
	if err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	escreverJSON(w, http.StatusOK, c)
}

// POST /api/v1/auditoria/impressao: aviso de impressão do navegador (204).
func (s *Servidor) registrarImpressao(w http.ResponseWriter, r *http.Request) {
	// Limite por usuário: o aviso vem do navegador e não pode encher a trilha (30 por minuto).
	if !s.limiteImpressao.permitir(ator(r).UsuarioID.String()) {
		escreverErro(w, r, s.log, errLimiteTaxa)
		return
	}
	var corpo auditoria.ImpressaoReq
	if err := decodificar(w, r, &corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	if err := s.auditoria.RegistrarImpressao(r.Context(), ator(r), corpo); err != nil {
		escreverErro(w, r, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
