# 0010 · Autenticação, sessão e proteção de contas

- **Situação:** Aceita (revisada em 2026-10-26 após a [revisão de segurança do M0](../../qualidade/revisoes/2026-10-26-seguranca-m0.md))
- **Data:** 2026-10-26
- **Origem:** RF-AUT-01 a RF-AUT-04; especificação, "Segurança › Autenticação"; implementação do marco M0 (H-003 a H-008)

## Contexto

A especificação fixa os requisitos (argon2id, sessão em cookie `HttpOnly`/`Secure`/`SameSite=Strict`, 8 h de inatividade, bloqueio após 5 tentativas, link de 30 min), mas deixa abertos detalhes que afetam segurança e usabilidade. Estes são os detalhes decididos ao implementar.

## Decisão

1. **Hash de senha:** argon2id em formato PHC, com parâmetros OWASP (19 MiB, 2 iterações, 1 via, sal de 16 bytes).
2. **Política de senha:** mínimo de 10 caracteres; recusa senhas de uma **lista local** de senhas comuns (`internal/dominio/senhas_comuns.txt`), senhas que contêm o usuário do e-mail e um único caractere repetido. A verificação é offline de propósito, porque a escola pode operar sem internet.
3. **Bloqueio progressivo:**
   - Na 5ª falha seguida, bloqueia por 15 min; cada nova falha após um bloqueio dobra o tempo, até **1 h**.
   - O sucesso zera o contador. A redefinição de senha por e-mail desbloqueia.
   - A tentativa **trava a linha da conta** (`SELECT … FOR UPDATE`) enquanto confere a senha, de modo que tentativas paralelas não escapam do contador. O teste `TestBloqueioSobConcorrencia` cobre isso.
   - Senha atual errada em "trocar senha" conta no **mesmo contador**; ao bloquear, todas as sessões da conta caem.
   - Todo bloqueio é auditado, e o **titular recebe um aviso por e-mail**.
4. **Sem enumeração de contas:**
   - E-mail inexistente, conta desativada, **conta bloqueada** e senha errada devolvem a mesma resposta (`CREDENCIAIS_INVALIDAS`), com uma mensagem que já menciona o bloqueio temporário e o caminho de "Esqueci minha senha".
   - Todos esses caminhos executam um argon2, para que o tempo de resposta seja igual.
   - "Esqueci minha senha" sempre responde 202, e o e-mail é enviado em segundo plano.
5. **Sessão:**
   - O token aleatório de 32 bytes fica no cookie `alcance_sessao`; o banco guarda só o seu SHA-256.
   - O cookie é **de sessão do navegador** (sem `Expires`), o que protege tablets compartilhados.
   - A inatividade de 8 h é controlada no servidor, com renovação no máximo uma vez por minuto.
   - Uma rotina horária remove sessões expiradas e pedidos de recuperação vencidos.
6. **CSRF:** um token aleatório por sessão, devolvido no login e em `GET /eu`, exigido no cabeçalho `X-CSRF-Token` em toda escrita autenticada e comparado em tempo constante. As rotas sem sessão exigem `Content-Type: application/json` e dependem do `SameSite=Strict`.
7. **Troca e redefinição de senha:**
   - A troca encerra as **outras** sessões e os links de recuperação pendentes, e mantém a sessão atual.
   - A redefinição encerra **todas** as sessões.
   - Enquanto `trocar_senha` for verdadeiro, só respondem `GET /eu`, `POST /senha/troca` e `DELETE /sessao`; o resto devolve 403 `TROCA_SENHA_OBRIGATORIA`.
8. **Recuperação:** no máximo 3 pedidos por conta a cada 30 min; os excedentes são ignorados em silêncio, com a mesma resposta 202.
9. **Limite por IP** (20 por minuto) nas rotas sem sessão, com resposta 429 `MUITAS_REQUISICOES`. O IPv6 é agrupado por /64, e há teto rígido de 10.000 chaves: sob inundação, chaves novas são recusadas.
10. **IP do cliente:**
    - Por padrão, é o IP da **conexão**, e nenhum cabeçalho é aceito.
    - O `X-Forwarded-For` só é considerado quando a conexão vem de uma faixa listada em `ALCANCE_PROXIES_CONFIAVEIS` (CIDR do proxy reverso), via `middleware.ClientIPFromXFF` do chi.
    - O `middleware.RealIP`, que permite forjar o IP, não é usado.
11. **E-mail:** fora de localhost, o envio exige STARTTLS (TLS ≥ 1.2); sem isso, é recusado. Erros de SMTP vão para o log sem endereços de e-mail.
12. **Primeiro administrador:** criado pela linha de comando (`servidor criar-admin`), com senha temporária aleatória e troca obrigatória. Não existe cadastro público.
13. **Fora do desenvolvimento** (`homologacao` ou `producao`), o binário só inicia com `ALCANCE_COOKIE_SEGURO=true` e `ALCANCE_URL_PUBLICA` em `https://`. Valores de `ALCANCE_AMBIENTE` fora da lista são recusados. Com cookie seguro, o servidor envia HSTS.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| JWT no cliente | A especificação pede sessão em cookie; revogação imediata é mais simples com sessão no banco |
| Cookie com `Max-Age` de 8 h | Sobrevive ao fechamento do navegador em tablet compartilhado |
| Contador de falhas com UPDATE atômico sem trava | Ainda deixaria tentativas paralelas conferirem a senha depois do bloqueio |
| Resposta própria `CONTA_BLOQUEADA` | Revela quais e-mails existem (5 tentativas e o código muda) |
| Bloqueio por conta + IP | Reduz o bloqueio como negação de serviço, mas permite força bruta distribuída (5 tentativas por IP) |
| Bloqueio de até 24 h | Agrava o uso do bloqueio para impedir um professor de trabalhar |
| Verificar senha vazada em serviço externo | Exige internet e envia dado (mesmo parcial) a terceiro |
| Limite de taxa em Redis | Infraestrutura a mais, sem necessidade com uma instância por escola (ADR-0008) |

## Riscos aceitos

- **Bloqueio direcionado:** quem conhece o e-mail de um professor pode bloquear a conta dele por até 1 h, a cada rodada de tentativas. A mitigação é o teto de 1 h, o aviso por e-mail ao titular e o desbloqueio imediato pela redefinição. Se isso ocorrer na prática, a evolução prevista é bloquear por conta + dispositivo conhecido.
- O limite por IP é por processo. Com mais de uma instância, precisaria de armazenamento compartilhado (não previsto, ver ADR-0008).

## Pendências antes da produção

Rastreadas em [seguranca-e-lgpd.md](../seguranca-e-lgpd.md#pendências-antes-da-produção):
- segundo fator (TOTP), obrigatório para administrador segundo a especificação;
- papel de banco da aplicação sem `UPDATE`/`DELETE` na auditoria e sem ser dono do esquema (ADR-0005);
- imagens base do Dockerfile fixadas por digest.
