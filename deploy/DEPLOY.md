# Deploy na VPS — Alcance (demonstração)

O Alcance sobe em **https://alcance.syncrofin.com.br**, no seu próprio compose
(aplicação + PostgreSQL), atrás do Caddy que já atende 80/443 na VPS — o mesmo
desenho do `/pdv-lev`, do `/enterprise` e da landing `/alcance`.

É **subdomínio e não subcaminho** porque o frontend é um SPA compilado com base
`/` e `BrowserRouter` sem `basename`: sob `/algo` os ativos e as rotas quebram.
O subdomínio custa um registro A e nada de código.

| | |
|---|---|
| Contêineres | `alcance-demo` (aplicação), `alcance-demo-db` (banco) |
| Pasta na VPS | `/opt/alcance` |
| Porta local | `127.0.0.1:8094` (só para teste dentro da VPS) |
| Rede do proxy | `syncrofin-pessoal_default` (externa) |
| Proxy | `syncrofin-pessoal-caddy-1` |
| Ambiente | `homologacao` — HTTPS, cookie `Secure` e segredo de auditoria próprio |
| Banco | `alcance_demo`, só na rede interna (sem porta publicada) |

Portas de host já em uso (conferido em 2026-12-08): 8090 (`pdv-lev-landing`),
8091 (`syncrofin-enterprise-landing`), 8092 (`alcance-landing`), 8093
(`fabric-landing`). O `planner-landing` não publica porta no host.

**Por que `homologacao` e não `producao`.** O semeador da massa fictícia
(`ferramentas/demo`) tem duas travas no próprio código: recusa
`ALCANCE_AMBIENTE=producao` e só aceita banco cujo nome termina em `_demo` —
ele apaga e recria o esquema a cada execução. `homologacao` mantém todas as
exigências sérias (HTTPS obrigatório, cookie `Secure`, segredo de auditoria
próprio) e deixa a massa de demonstração rodar. Produção de verdade é outra
instância: ver a última seção.

## Caminho curto: dois scripts

Os passos abaixo estão automatizados. O que cada um faz e por que para onde para
está descrito nas seções seguintes — vale ler antes da primeira vez.

```bash
cd /opt/alcance/deploy
./instalar.sh          # passos 1 a 5: terreno, .env, banco, massa, aplicação
./publicar-caddy.sh    # passo 6: publica no proxy, com diff e confirmação
```

`instalar.sh` pode rodar de novo sem estragar nada: faz só o que falta, e não
regera o `.env` (a senha do banco já está dentro do volume). Para refazer a
massa de demonstração de propósito: `SEMEAR=1 ./instalar.sh`.

`publicar-caddy.sh` é separado porque mexe no arquivo que serve os outros sites:
ele faz cópia de segurança, mostra o `diff`, valida, e só recarrega depois de
você confirmar. Se a validação falhar, ele desfaz sozinho.

Fazer à mão, passo a passo, continua valendo — é o resto deste documento.

## Ao colar no console da VPS

Blocos de várias linhas às vezes chegam concatenados numa linha só no console.
Se um comando sair estranho, cole uma linha por vez — foi o que aconteceu nos
deploys anteriores.

E mande a saída como texto, nunca captura de tela: a tradução automática do
navegador altera as diretivas do Caddy (`encode zstd gzip` já virou
`codificar zstd gzip` uma vez, e o erro só apareceu na validação).

## 0. DNS na Hostinger — antes de qualquer outra coisa

No hPanel: **Domínios → syncrofin.com.br → DNS / Nameservers → Registros DNS**.
Adicione um registro **A**, nome `alcance`, valor = IP da VPS, TTL padrão.

```bash
# Na VPS. Os dois endereços têm de ser o mesmo.
dig +short alcance.syncrofin.com.br
curl -s https://api.ipify.org; echo
```

Só siga quando baterem. O Caddy emite o certificado no primeiro acesso, e com o
A errado o desafio do Let's Encrypt falha — e falha repetida entra em limite de
tentativas.

## 1. Clonar e gerar o `.env`

```bash
cd /opt
git clone https://github.com/gustavoflandal/Projeto-escola.git alcance
cd /opt/alcance/deploy
```

A faixa do proxy vem da rede do Caddy, não de um valor chutado:

```bash
FAIXA=$(docker network inspect syncrofin-pessoal_default \
  -f '{{range .IPAM.Config}}{{.Subnet}} {{end}}' | tr -s ' ' ',' | sed 's/,$//')
echo "faixa do Caddy: $FAIXA"    # espera algo como 172.18.0.0/16
```

Se saiu vazio, pare: o nome da rede está errado e o resto não vai funcionar.
Com a faixa na mão, gere os segredos — eles nascem e ficam na VPS:

```bash
umask 077
{
  echo "POSTGRES_SENHA=$(openssl rand -hex 32)"
  echo "ALCANCE_AUDITORIA_SEGREDO=$(openssl rand -base64 32)"
  echo "ALCANCE_PROXIES_CONFIAVEIS=$FAIXA"
} > .env
chmod 600 .env
grep -c . .env    # espera 3
```

Guarde o `ALCANCE_AUDITORIA_SEGREDO` junto da cópia de segurança: sem ele a
trilha de auditoria antiga não é verificável. O `.env.exemplo` ao lado traz o
bloco de SMTP comentado, para quando quiser ligar a redefinição de senha.

## 2. Subir o banco e semear a massa de demonstração

```bash
cd /opt/alcance/deploy
docker compose up -d --wait db
docker compose --profile manutencao run --rm semeador
```

O semeador imprime as contas criadas ao terminar. Ele apaga e recria o esquema
do `alcance_demo` — e só dele: o nome do banco conectado é conferido antes do
`DROP`.

## 3. Subir a aplicação

```bash
docker compose up -d --build app
docker compose ps

echo "=== TESTE LOCAL (espera 200) ==="
curl -sI http://127.0.0.1:8094/ | head -3

echo "=== O CADDY ENXERGA O CONTEINER? (espera 200) ==="
docker exec syncrofin-pessoal-caddy-1 wget -qS -O /dev/null http://alcance-demo:8090/ 2>&1 | head -3
```

O segundo teste é o que importa: confirma que a rede
`syncrofin-pessoal_default` ficou certa **antes** de mexer no proxy. Se falhar,
o problema é a rede, não o Caddy.

O primeiro build compila o frontend (`npm ci` + Vite) e o binário Go; leva
alguns minutos e pede memória. Se o build morrer sem explicação, é falta de RAM:
confira com `free -h` e, se for o caso, ligue swap antes de repetir.

Se o app subir e cair, a configuração é o primeiro suspeito — ele recusa subir
com variável obrigatória faltando, e diz qual:

```bash
docker compose logs --tail=30 app
```

## 4. Publicar no Caddy

**A configuração ativa não é a `/etc/caddy/Caddyfile`.** Nesta VPS o Caddy roda a
`Caddyfile.landing`, carregada por `LANDING_DOMAIN`, e o arquivo mora num
diretório de release versionado do SyncroFin
(`/opt/syncrofin/releases/vX.Y.Z/deploy/caddy/`) — caminho que muda a cada
release. Foi assim nos deploys do `/pdv-lev`, do `/enterprise` e do `/fabric`.
Descubra, não suponha:

```bash
CADDY=syncrofin-pessoal-caddy-1
docker inspect $CADDY -f '{{.Path}} {{range .Args}}{{.}} {{end}}'
docker inspect $CADDY -f '{{range .Mounts}}{{.Source}} -> {{.Destination}}{{"\n"}}{{end}}'
```

A primeira linha diz com qual `--config` o contêiner subiu; a segunda, de onde
esse caminho vem no host — o monte pode ser a pasta, e não o arquivo. O
`publicar-caddy.sh` faz essa descoberta sozinho e para com explicação se não
conseguir.

À mão, com o caminho do host em `$ARQUIVO` e o do contêiner em `$CFG`:

```bash
cp -p "$ARQUIVO" "$ARQUIVO.bak-$(date +%F-%H%M%S)"
cat /opt/alcance/deploy/caddy/alcance.caddy >> "$ARQUIVO"
diff -u "$ARQUIVO".bak-* "$ARQUIVO"
```

É um bloco de **site**, acrescentado no fim, fora do bloco de `syncrofin.com.br`
— nenhum `handle` existente é tocado. Diferente das landings, aqui não há
inserção no meio do arquivo.

Confira o `diff`. Então valide e recarregue, com o adaptador explícito:

```bash
docker exec $CADDY caddy validate --config "$CFG" --adapter caddyfile
docker exec $CADDY caddy reload   --config "$CFG" --adapter caddyfile
```

Se o `validate` reclamar, o `reload` não chega a rodar e a configuração antiga
continua de pé. Para voltar atrás, restaure o `.bak` e recarregue.

## 5. Teste público

```bash
echo "=== PUBLICO (espera 200) ==="
curl -sI https://alcance.syncrofin.com.br/ | head -3
curl -s  https://alcance.syncrofin.com.br/ | grep -o '<title>.*</title>'
```

O primeiro acesso pode demorar alguns segundos: é o Caddy emitindo o
certificado. Se der erro de TLS, volte ao passo 0 — é DNS.

## 6. Contas da demonstração

A senha de todas é **`Demonstracao-2026`**.

| Conta | Papel |
|---|---|
| `admin@demo.alcance` | Secretaria Escolar (administração) |
| `coordenacao@demo.alcance` | Coordenação Pedagógica |
| `helena@demo.alcance` | Helena Duarte — regente do 4ºB |
| `rafael@demo.alcance` | Rafael Moreira — Língua Inglesa |
| `laura@demo.alcance` | Laura Mendes — Matemática no 7ºA (turma por disciplina) |
| `beatriz@demo.alcance` | Beatriz Campos — regente do 2ºC e do 6ºC de 2027, perfil 1–10 |
| `instrutor@demo.alcance` | Carlos — contraturno |

A massa é inteiramente fictícia: nenhum dado real de aluno, nomes inventados. A
data de referência é fixa — 27/10/2026, no 4º período, com os períodos
anteriores completos, para as telas abrirem com conteúdo.

Dois avisos que valem lembrar numa apresentação:

- A trilha de auditoria da massa é assinada pelo segredo público de
  desenvolvimento, não pelo da instância. A verificação da trilha semeada sai
  como **atenção**, e não como prova — é esperado, não é defeito.
- As senhas são públicas e estão no repositório. **Nenhum dado real entra nesta
  instância**, de aluno ou de escola.

## Atualizar depois

```bash
cd /opt/alcance && git pull
cd deploy && docker compose up -d --build app
curl -sI https://alcance.syncrofin.com.br/ | head -3
```

Não é preciso tocar no Caddy: o nome do contêiner não muda.

## Refazer a massa de demonstração

```bash
cd /opt/alcance/deploy
docker compose --profile manutencao run --rm semeador
docker compose restart app
```

Apaga tudo e recria do zero. O `restart` é só para o app não seguir com sessão
de usuário que deixou de existir.

## Cópia de segurança

```bash
mkdir -p /opt/backups
docker exec alcance-demo-db pg_dump -U alcance -d alcance_demo | gzip \
  > /opt/backups/alcance-demo-$(date +%F).sql.gz
```

Nesta instância o dump é conveniência: a massa se refaz com um comando. O que
não se refaz é o `ALCANCE_AUDITORIA_SEGREDO` do `.env`.

## Pendência que vale resolver no mesmo dia

É a mesma do `/pdv-lev`, do `/enterprise` e do `/alcance`: o deploy do SyncroFin
é por release versionado, então **a próxima versão nasce com um
`Caddyfile.landing` limpo e derruba este bloco** — sem erro, o site só some. O
bloco precisa entrar no `Caddyfile.landing` versionado do repositório do
SyncroFin, e não só no arquivo que está rodando na VPS:

```
alcance.syncrofin.com.br {
	encode zstd gzip
	reverse_proxy alcance-demo:8090
}
```

## Quando existir produção de verdade

Instância separada, nunca a mesma: pasta `/opt/alcance-prod`,
`ALCANCE_AMBIENTE=producao`, banco `alcance` (sem `_demo`, o que por si já barra
o semeador), porta de host livre (8094), subdomínio próprio, SMTP configurado e
backup com retenção. O semeador não aponta para ela em nenhuma hipótese.
