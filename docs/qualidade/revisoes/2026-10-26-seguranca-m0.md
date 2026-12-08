# Revisão de segurança — marco M0

- **Data:** 2026-10-26
- **Revisor:** agente `seguranca-lgpd`, com revisão independente e sem acesso às conclusões do autor
- **Escopo:** `cmd/servidor`, `internal/`, `migracoes/`, `Dockerfile`, `docker-compose.yml`, `.env.exemplo`, `.gitignore`; o frontend ficou fora
- **Resultado:** 2 achados altos, 5 médios e 7 baixos. Todos foram corrigidos ou aceitos de forma explícita, como na tabela abaixo.

## Achados e resolução

| # | Gravidade | Achado | Resolução | Verificação |
| --- | --- | --- | --- | --- |
| 1 | Alta | **Condição de corrida no bloqueio:** tentativas paralelas liam o mesmo contador de falhas. Reproduzido: 12 tentativas paralelas deixaram o contador em 1 | **Corrigido.** A tentativa trava a linha da conta (`SELECT … FOR UPDATE`) enquanto confere a senha | `TestBloqueioSobConcorrencia`: 12 tentativas paralelas resultam em contador = 5 e bloqueio; 5 repetições verdes |
| 2 | Alta | **IP forjável:** `middleware.RealIP` aceitava `X-Forwarded-For`/`True-Client-IP` de qualquer origem, e a imagem ligava a confiança no proxy por padrão | **Corrigido.** O IP padrão é o da conexão; o XFF só vale de faixas em `ALCANCE_PROXIES_CONFIAVEIS` (`ClientIPFromXFF`). O padrão foi removido da imagem | `TestIPNaoForjavel` |
| 3 | Média | **Enumeração pelo bloqueio:** a resposta `CONTA_BLOQUEADA` revelava contas existentes, e a conta bloqueada respondia mais rápido | **Corrigido.** A resposta é única (`CREDENCIAIS_INVALIDAS`) e todos os caminhos executam argon2. O titular é avisado do bloqueio por e-mail | `TestBloqueioProgressivo` |
| 4 | Média | **Bloqueio como negação de serviço direcionada** | **Mitigado e aceito.** O teto do bloqueio caiu de 24 h para 1 h, com aviso por e-mail ao titular e desbloqueio imediato pela redefinição. Risco registrado na ADR-0010 | `TestBloqueioProgressivo` (teto de 1 h) |
| 5 | Média | `POST /senha/troca` sem limite de tentativas da senha atual | **Corrigido.** A senha atual errada conta no mesmo contador; ao bloquear, todas as sessões caem | `TestTrocaDeSenhaContaFalhas` |
| 6 | Média | Auditoria imutável só por gatilho: a aplicação conecta como dona da tabela | **Pendente para a produção (M6).** Papel de execução separado, só com `INSERT`/`SELECT` na auditoria | Ver [seguranca-e-lgpd.md](../../arquitetura/seguranca-e-lgpd.md#pendências-antes-da-produção) |
| 7 | Baixa | Limitador sem teto real; IPv6 por endereço | **Corrigido.** Teto de 10.000 chaves com recusa de chaves novas sob inundação, e IPv6 agrupado por /64 | `TestLimitadorTetoDeChaves` |
| 8 | Baixa | A troca de senha não invalidava links de recuperação pendentes | **Corrigido** | `TestTrocaInvalidaLinksPendentes` |
| 9 | Baixa | "Esqueci minha senha" sem limite por conta; tabela sem limpeza | **Corrigido.** Até 3 pedidos a cada 30 min por conta; limpeza horária dos vencidos | `TestLimiteDeRecuperacoes` |
| 10 | Baixa | `URL_PUBLICA` não validada em produção; ambiente com erro de digitação desligava as checagens | **Corrigido.** Fora do desenvolvimento, exige `https://`; ambientes fora da lista são recusados | `TestLer` |
| 11 | Baixa | SMTP sem TLS obrigatório; endereços de e-mail no log de erro | **Corrigido.** Fora de localhost, exige STARTTLS; o log remove endereços | `TestSemEnderecos`, `TestRemotoExigeTLS` |
| 12 | Baixa | Portas de desenvolvimento (PostgreSQL, Mailpit) expostas na rede | **Corrigido.** Escutam só em `127.0.0.1` | `docker compose ps` |
| 13 | Baixa | Imagens base sem fixação por digest | **Pendente para a produção (M6)** | — |
| 14 | Baixa | TOTP do administrador não implementado | **Pendente antes da produção** (já conhecido, ADR-0010) | — |

## O que o revisor confirmou como correto

- argon2id com parâmetros OWASP e comparação em tempo constante.
- Hash de senha ausente do JSON e da auditoria.
- Token de sessão guardado só como SHA-256; cookie `HttpOnly`/`SameSite=Strict`/`Secure` (este configurável).
- CSRF em toda escrita autenticada.
- Link de recuperação montado pela configuração, e não pelo cabeçalho `Host`.
- SQL todo parametrizado; JSON estrito e com limite de tamanho.
- CSP sem `unsafe-inline`, `frame-ancestors 'none'`, HSTS.
- Proteção contra *path traversal* no SPA.
- Imagem distroless sem shell e não-root.
- `.gitignore` e `.dockerignore` cobrindo segredos e a planilha.

## Lição

Testes de unidade sequenciais não pegam condições de corrida. Toda regra que lê e depois grava um contador ou estado precisa de um teste concorrente. Isso foi acrescentado à [estratégia de testes](../estrategia-de-testes.md).
