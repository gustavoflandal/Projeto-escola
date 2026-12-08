// Comando servidor: binário único do Alcance.
//
//	servidor                         inicia a API (e o frontend, se ALCANCE_WEB_DIR estiver definido)
//	servidor migrar [up|down]        aplica ou desfaz migrações (down desfaz uma versão)
//	servidor criar-admin NOME EMAIL  cria um administrador com senha temporária
//	servidor auditoria-verificar [--cadeia permanente|acesso] [--json]
//	                                 verifica a integridade da trilha de auditoria (saída 0 íntegra,
//	                                 1 quebrada, 2 erro)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // fuso da escola sem depender da imagem (dominio.FusoEscola)

	"alcance/internal/aplicacao"
	"alcance/internal/armazenamento"
	"alcance/internal/config"
	"alcance/internal/correio"
	"alcance/internal/dominio"
	"alcance/internal/repositorio"
	"alcance/internal/servico/ajustenota"
	"alcance/internal/servico/analise"
	"alcance/internal/servico/anexos"
	"alcance/internal/servico/auditoria"
	"alcance/internal/servico/autenticacao"
	"alcance/internal/servico/avaliacao"
	"alcance/internal/servico/boletim"
	"alcance/internal/servico/contraturno"
	"alcance/internal/servico/diario"
	"alcance/internal/servico/escolar"
	"alcance/internal/servico/exame"
	"alcance/internal/servico/notas"
	"alcance/internal/servico/painel"
	"alcance/internal/servico/perfilavaliacao"
	"alcance/internal/servico/quadro"
	"alcance/internal/servico/usuarios"
	"alcance/internal/transporte/api"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := executar(os.Args[1:], log); err != nil {
		var es *erroSaida
		codigo := 1
		if errors.As(err, &es) {
			codigo = es.codigo
		}
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(codigo)
	}
}

func executar(args []string, log *slog.Logger) error {
	comando := "servir"
	if len(args) > 0 {
		comando = args[0]
	}
	// Em auditoria-verificar, falha de configuração é erro (saída 2), não quebra (contrato 7.4).
	erroConfig := func(err error) error {
		if comando == "auditoria-verificar" {
			return &erroSaida{saidaErro, err}
		}
		return err
	}
	if err := config.CarregarArquivoEnv(".env"); err != nil {
		return erroConfig(fmt.Errorf("ler .env: %w", err))
	}
	cfg, err := config.Ler()
	if err != nil {
		return erroConfig(err)
	}
	switch comando {
	case "servir":
		return servir(cfg, log)
	case "migrar":
		direcao := "up"
		if len(args) > 1 {
			direcao = args[1]
		}
		if err := repositorio.Migrar(cfg.BancoURL, direcao); err != nil {
			return err
		}
		fmt.Println("migrações aplicadas:", direcao)
		return nil
	case "criar-admin":
		if len(args) != 3 {
			return errors.New("uso: servidor criar-admin \"Nome\" email@escola")
		}
		return criarAdmin(cfg, log, args[1], args[2])
	case "auditoria-verificar":
		return auditoriaVerificar(cfg, log, args[1:])
	default:
		return fmt.Errorf("comando desconhecido %q (use servir, migrar, criar-admin ou auditoria-verificar)", comando)
	}
}

func montarAutenticacao(cfg config.Config, banco *repositorio.Banco, motor aplicacao.Preparador, log *slog.Logger) *autenticacao.Servico {
	smtp := correio.SMTP{Host: cfg.SMTPHost, Porta: cfg.SMTPPorta, Usuario: cfg.SMTPUsuario, Senha: cfg.SMTPSenha, Remetente: cfg.SMTPRemetente}
	envio := correio.Assincrono{Base: smtp, Log: log}
	return autenticacao.Novo(aplicacao.ArmazemAutenticacao{Banco: banco, Auditoria: motor}, envio, autenticacao.Config{URLPublica: cfg.URLPublica}, log)
}

// motorDeAuditoria cria o motor real (aplicacao.NovoMotorReal) com o segredo da configuração.
func motorDeAuditoria(cfg config.Config, banco *repositorio.Banco, log *slog.Logger) (*auditoria.Motor, *auditoria.Selador, *auditoria.Politica, *auditoria.Catalogo, error) {
	m, err := aplicacao.NovoMotorReal(cfg.AuditoriaSegredo, banco, log)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return m.Motor, m.Selador, m.Politica, m.Catalogo, nil
}

// validarSegredoDaPartida recusa, antes de qualquer acesso ao banco, um segredo curto ou ausente.
// config.Ler já impõe isso; esta é a segunda barreira para quem monta a Config à mão.
func validarSegredoDaPartida(cfg config.Config) error {
	if len(cfg.AuditoriaSegredo) < auditoria.TamanhoMinimoSegredo {
		return fmt.Errorf("segredo da auditoria ausente ou com menos de %d bytes: %w", auditoria.TamanhoMinimoSegredo, auditoria.ErrSegredoCurto)
	}
	return nil
}

func servir(cfg config.Config, log *slog.Logger) error {
	if err := validarSegredoDaPartida(cfg); err != nil {
		return err
	}
	if cfg.AuditoriaSegredoDev {
		log.Warn("auditoria: segredo de desenvolvimento em uso (público); a verificação da trilha não tem valor de prova")
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()

	if err := repositorio.Migrar(cfg.BancoURL, "up"); err != nil {
		return err
	}
	banco, err := repositorio.Conectar(ctx, cfg.BancoURL)
	if err != nil {
		return err
	}
	defer banco.Fechar()

	// Segredo diferente do que selou a trilha: fora do desenvolvimento, não sobe (contrato 7.3).
	if err := aplicacao.ConferirSegredo(ctx, cfg.Ambiente, cfg.AuditoriaSegredo, banco.Repos(), log); err != nil {
		return err
	}
	motor, selador, pol, cat, err := motorDeAuditoria(cfg, banco, log)
	if err != nil {
		return err
	}
	// Garantia de que o motor existe: o motor padrão (segredo público) nunca assina fora de testes.
	var preparador aplicacao.Preparador = motor
	if err := aplicacao.ExigirMotor(cfg.Ambiente, preparador, log); err != nil {
		return err
	}
	audSvc, err := auditoria.NovoServico(aplicacao.ArmazemAuditoria{Banco: banco}, motor, pol, cat, cfg.AuditoriaSegredo, nil)
	if err != nil {
		return err
	}
	if err := audSvc.CarregarPolitica(ctx); err != nil {
		return err
	}

	arm := &armazenamento.Local{Dir: cfg.DirAnexos}
	auth := montarAutenticacao(cfg, banco, preparador, log)
	quadroSvc := quadro.Novo(aplicacao.ArmazemQuadro{Banco: banco})
	servicos := api.Servicos{
		Auth:        auth,
		Escolar:     escolar.Novo(aplicacao.ArmazemEscolar{Banco: banco, Auditoria: preparador}, nil),
		Usuarios:    usuarios.Novo(aplicacao.ArmazemUsuarios{Banco: banco, Auditoria: preparador}),
		Diario:      diario.Novo(aplicacao.ArmazemDiario{Banco: banco, Auditoria: preparador}, nil),
		Avaliacao:   avaliacao.Novo(aplicacao.ArmazemAvaliacao{Banco: banco, Auditoria: preparador}),
		Anexos:      anexos.Novo(aplicacao.ArmazemAnexos{Banco: banco, Auditoria: preparador}, arm),
		Quadro:      quadroSvc,
		Boletim:     boletim.Novo(aplicacao.ArmazemBoletim{Banco: banco, Auditoria: preparador}),
		Analise:     analise.Novo(aplicacao.ArmazemAnalise{Banco: banco}),
		Contraturno: contraturno.Novo(aplicacao.ArmazemContraturno{Banco: banco, Auditoria: preparador}),
		Painel:      painel.Novo(aplicacao.ArmazemPainel{Banco: banco}, quadroSvc),
		Perfil:      perfilavaliacao.Novo(aplicacao.ArmazemPerfil{Banco: banco, Auditoria: preparador}),
		AjusteNota:  ajustenota.Novo(aplicacao.ArmazemAjusteNota{Banco: banco, Auditoria: preparador}),
		Notas:       notas.Novo(aplicacao.ArmazemNotas{Banco: banco, Auditoria: preparador}),
		Exames:      exame.Novo(aplicacao.ArmazemExames{Banco: banco, Auditoria: preparador}),
		Auditoria:   audSvc,
	}
	rotas := api.NovoRoteador(servicos, api.Config{
		CookieSeguro:       cfg.CookieSeguro,
		ProxiesConfiaveis:  cfg.ProxiesConfiaveis,
		WebDir:             cfg.WebDir,
		SegredoDispositivo: cfg.AuditoriaSegredo,
		Ambiente:           cfg.Ambiente,
		VerificarSaude:     func(ctx context.Context) error { return banco.Pool.Ping(ctx) },
	}, log)

	go limparSessoes(ctx, banco, log)

	// O selador e a retenção têm contexto próprio: só param depois que o HTTP e a fila terminaram.
	selCtx, pararSelador := context.WithCancel(context.Background())
	defer pararSelador()
	selFeito := make(chan struct{})
	go func() {
		defer close(selFeito)
		selador.Executar(selCtx)
	}()
	retCtx, pararRetencao := context.WithCancel(context.Background())
	defer pararRetencao()
	retFeito := make(chan struct{})
	go func() {
		defer close(retFeito)
		auditoria.NovaRetencao(motor, banco.Repos(), audSvc.MesesRetencao, log).Rotina(retCtx)
	}()
	log.Info("auditoria: motor, selador e retenção iniciados")

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Porta),
		Handler:           rotas,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	erros := make(chan error, 1)
	go func() {
		log.Info("servidor iniciado", "porta", cfg.Porta, "ambiente", cfg.Ambiente)
		erros <- srv.ListenAndServe()
	}()

	var erroServidor error
	select {
	case err := <-erros:
		if !errors.Is(err, http.ErrServerClosed) {
			erroServidor = err
		}
	case <-ctx.Done():
		log.Info("encerrando")
	}
	errParada := pararOrdenado(log, srv, motor, selador, pararRetencao, retFeito, pararSelador, selFeito)
	return errors.Join(erroServidor, errParada)
}

// pararOrdenado é a parada do contrato 5.6, toda dentro de prazoDesligamento (25 s):
//  1. HTTP: para de aceitar conexões e espera os handlers (prazoHTTP);
//  2. retenção: para de agendar cortes;
//  3. Motor.Encerrar: grava o que restou na fila (prazoFila; pode passar até ~5 s do prazo);
//  4. Selador.UltimaPassada: sela o que acabou de gravar (prazoSelador);
//  5. selador: encerra o laço e espera.
//
// Um passo que falha não impede os seguintes: cada um registra o seu erro.
func pararOrdenado(log *slog.Logger, srv *http.Server, motor *auditoria.Motor, selador *auditoria.Selador,
	pararRetencao context.CancelFunc, retFeito <-chan struct{}, pararSelador context.CancelFunc, selFeito <-chan struct{}) error {
	total, cancelar := context.WithTimeout(context.Background(), prazoDesligamento)
	defer cancelar()
	var erros []error

	h, c1 := context.WithTimeout(total, prazoHTTP)
	if err := srv.Shutdown(h); err != nil {
		log.Error("encerrar HTTP", "erro", err)
		erros = append(erros, fmt.Errorf("encerrar HTTP: %w", err))
	}
	c1()

	pararRetencao()
	select {
	case <-retFeito:
	case <-total.Done():
	}

	f, c2 := context.WithTimeout(total, prazoFila)
	if err := motor.Encerrar(f); err != nil {
		log.Error("encerrar fila de auditoria", "erro", err)
		erros = append(erros, fmt.Errorf("encerrar fila de auditoria: %w", err))
	}
	c2()

	s, c3 := context.WithTimeout(total, prazoSelador)
	if err := selador.UltimaPassada(s); err != nil {
		log.Error("última passada do selador", "erro", err)
		erros = append(erros, fmt.Errorf("última passada do selador: %w", err))
	}
	c3()

	pararSelador()
	select {
	case <-selFeito:
	case <-total.Done():
		log.Error("selador não terminou no prazo de desligamento")
	}
	log.Info("auditoria: parada concluída")
	return errors.Join(erros...)
}

// auditoriaVerificar é o subcomando "auditoria-verificar" (contrato 7.4 e 8.7).
func auditoriaVerificar(cfg config.Config, log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("auditoria-verificar", flag.ContinueOnError)
	cadeia := fs.String("cadeia", "", "permanente ou acesso (vazio verifica as duas)")
	emJSON := fs.Bool("json", false, "imprime o resultado em JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil // -h imprime o uso e sai com 0
		}
		return &erroSaida{saidaErro, err}
	}
	cadeias := []dominio.Cadeia{dominio.CadeiaPermanente, dominio.CadeiaAcesso}
	switch dominio.Cadeia(*cadeia) {
	case "":
	case dominio.CadeiaPermanente, dominio.CadeiaAcesso:
		cadeias = []dominio.Cadeia{dominio.Cadeia(*cadeia)}
	default:
		return &erroSaida{saidaErro, fmt.Errorf("cadeia desconhecida %q (use permanente ou acesso)", *cadeia)}
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	banco, err := repositorio.Conectar(ctx, cfg.BancoURL)
	if err != nil {
		return &erroSaida{saidaErro, err}
	}
	defer banco.Fechar()
	codigo, err := verificarCadeias(ctx, os.Stdout, cfg.AuditoriaSegredo, cfg.AuditoriaSegredoDev, banco.Repos(), cadeias, *emJSON)
	if err != nil {
		return &erroSaida{saidaErro, err}
	}
	if codigo != saidaIntegra {
		return &erroSaida{codigo, errors.New("a trilha de auditoria tem quebra de integridade")}
	}
	return nil
}

// limparSessoes remove periodicamente as sessões inativas há mais de 8 h e
// os pedidos de recuperação vencidos há mais de um dia.
func limparSessoes(ctx context.Context, banco *repositorio.Banco, log *slog.Logger) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, err := banco.Repos().RemoverSessoesExpiradas(ctx, time.Now().Add(-8*time.Hour))
			if err != nil {
				log.Error("limpar sessões", "erro", err)
			} else if n > 0 {
				log.Info("sessões expiradas removidas", "quantidade", n)
			}
			if _, err := banco.Repos().RemoverRecuperacoesVencidas(ctx, time.Now().Add(-24*time.Hour)); err != nil {
				log.Error("limpar pedidos de recuperação", "erro", err)
			}
		}
	}
}

func criarAdmin(cfg config.Config, log *slog.Logger, nome, email string) error {
	ctx := context.Background()
	if err := validarSegredoDaPartida(cfg); err != nil {
		return err
	}
	if err := repositorio.Migrar(cfg.BancoURL, "up"); err != nil {
		return err
	}
	banco, err := repositorio.Conectar(ctx, cfg.BancoURL)
	if err != nil {
		return err
	}
	defer banco.Fechar()
	// Mesma conferência do servidor: nunca assina com um segredo diferente do que selou a trilha.
	if err := aplicacao.ConferirSegredo(ctx, cfg.Ambiente, cfg.AuditoriaSegredo, banco.Repos(), log); err != nil {
		return err
	}
	// O registro de auditoria do administrador é assinado com o segredo real; o selador do
	// servidor o sela na próxima partida.
	motor, _, _, _, err := motorDeAuditoria(cfg, banco, log)
	if err != nil {
		return err
	}
	defer func() {
		fim, cancelar := context.WithTimeout(context.Background(), prazoFila)
		defer cancelar()
		_ = motor.Encerrar(fim)
	}()
	temporaria, err := montarAutenticacao(cfg, banco, motor, log).CriarAdministrador(ctx, nome, email)
	if err != nil {
		return err
	}
	fmt.Printf("Administrador criado: %s\nSenha temporária (troca obrigatória no primeiro acesso): %s\n", email, temporaria)
	return nil
}
