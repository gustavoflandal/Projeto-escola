#!/usr/bin/env bash
# Publica https://alcance.syncrofin.com.br no Caddy que já atende 80/443 nesta VPS.
#
# Mexe num arquivo que serve sites no ar, então: faz cópia de segurança, mostra o
# diff, valida a configuração e só recarrega depois que você confirmar. Se a
# validação falhar, desfaz e sai — a configuração antiga continua de pé.
#
# Rodar de novo é inofensivo: se o bloco já estiver lá, ele não duplica.
set -Eeuo pipefail

CADDY=syncrofin-pessoal-caddy-1
DOMINIO=alcance.syncrofin.com.br
ALVO=alcance-demo:8090

cd "$(dirname "$(readlink -f "$0")")"
BLOCO="$PWD/caddy/alcance.caddy"

ok()    { printf '  \033[32mok\033[0m     %s\n' "$*"; }
aviso() { printf '  \033[33maviso\033[0m  %s\n' "$*"; }
falha() { printf '  \033[31mfalha\033[0m  %s\n' "$*" >&2; exit 1; }
passo() { printf '\n\033[1m%s\033[0m\n' "$*"; }

# dig vem do pacote dnsutils, que falta em VPS enxuta; getent usa o resolvedor do sistema.
resolver() {
  if command -v dig >/dev/null; then dig +short "$1" 2>/dev/null | grep -E '^[0-9.]+$' | tail -1
  else getent hosts "$1" 2>/dev/null | awk '{print $1; exit}'
  fi
}

passo "1/6  Pré-requisitos"
[ -f "$BLOCO" ] || falha "não achei $BLOCO"
docker ps --format '{{.Names}}' | grep -qx "$CADDY" || falha "o contêiner $CADDY não está no ar"
ok "proxy no ar"

docker exec "$CADDY" wget -q -O /dev/null "http://${ALVO}/" 2>/dev/null \
  || falha "o Caddy não alcança $ALVO. Rode ./instalar.sh antes — não faz sentido
         publicar um endereço que vai responder 502"
ok "o Caddy alcança $ALVO"

IP_VPS=$(curl -fsS --max-time 10 https://api.ipify.org 2>/dev/null || true)
IP_DNS=$(resolver "$DOMINIO" || true)
[ -n "$IP_DNS" ] || falha "$DOMINIO não resolve. Crie o registro A na Hostinger
         (hPanel > Domínios > syncrofin.com.br > DNS, tipo A, nome 'alcance', valor $IP_VPS)
         e espere propagar. Publicar sem DNS queima tentativas no Let's Encrypt."
[ "$IP_DNS" = "$IP_VPS" ] || falha "$DOMINIO aponta para $IP_DNS, mas esta VPS é $IP_VPS"
ok "$DOMINIO aponta para esta VPS"

passo "2/6  Qual configuração o Caddy está rodando"
# Nesta VPS a configuração ativa é a Caddyfile.landing (carregada via
# LANDING_DOMAIN), e ela mora num diretório de release versionado do SyncroFin —
# caminho que muda a cada release. Por isso aqui tudo é descoberto, nada fixado.
# Para forçar: CONFIG=/etc/caddy/Caddyfile.landing ./publicar-caddy.sh

if [ -n "${CONFIG:-}" ]; then
  CONFIG_NO_CONTEINER="$CONFIG"
else
  # 1ª tentativa: o próprio comando com que o contêiner subiu.
  LINHA_CMD=$(docker inspect "$CADDY" -f '{{.Path}} {{range .Args}}{{.}} {{end}}' 2>/dev/null || true)
  CONFIG_NO_CONTEINER=$(printf '%s' "$LINHA_CMD" | grep -oE -- '--config[= ]+[^ ]+' | head -1 \
    | sed -E 's/--config[= ]+//' || true)
  # 2ª tentativa: a Caddyfile.landing, que é a usada aqui, e só então a padrão.
  if [ -z "$CONFIG_NO_CONTEINER" ]; then
    for c in /etc/caddy/Caddyfile.landing /etc/caddy/Caddyfile; do
      if docker exec "$CADDY" test -f "$c" 2>/dev/null; then CONFIG_NO_CONTEINER="$c"; break; fi
    done
  fi
fi
[ -n "$CONFIG_NO_CONTEINER" ] || falha "não descobri qual configuração o Caddy usa.
         Veja com: docker inspect $CADDY -f '{{.Path}} {{.Args}}'
         e rode de novo com CONFIG=<caminho dentro do contêiner>"
docker exec "$CADDY" test -f "$CONFIG_NO_CONTEINER" \
  || falha "$CONFIG_NO_CONTEINER não existe dentro do contêiner"
ok "configuração ativa no contêiner: $CONFIG_NO_CONTEINER"

if [ "$CONFIG_NO_CONTEINER" = "/etc/caddy/Caddyfile" ]; then
  aviso "esperava a Caddyfile.landing, como nos deploys anteriores. Confira o diff com atenção."
fi

# Agora o arquivo no host. O monte pode ser o arquivo em si ou a pasta que o contém.
ARQUIVO=""
while IFS='|' read -r origem destino; do
  [ -n "$destino" ] || continue
  if [ "$destino" = "$CONFIG_NO_CONTEINER" ]; then
    ARQUIVO="$origem"; break
  fi
  case "$CONFIG_NO_CONTEINER" in
    "$destino"/*) ARQUIVO="${origem}${CONFIG_NO_CONTEINER#"$destino"}"; break ;;
  esac
done <<EOM
$(docker inspect "$CADDY" -f '{{range .Mounts}}{{.Source}}|{{.Destination}}{{"\n"}}{{end}}')
EOM

if [ -z "$ARQUIVO" ]; then
  printf '\n  montes do contêiner:\n'
  docker inspect "$CADDY" -f '{{range .Mounts}}    {{.Source}} -> {{.Destination}}{{"\n"}}{{end}}'
  falha "$CONFIG_NO_CONTEINER não vem de um monte: está dentro da imagem.
         Editar pela imagem não se sustenta — me mande os montes acima que eu ajusto."
fi
[ -f "$ARQUIVO" ] || falha "o monte aponta para $ARQUIVO, que não é um arquivo"
[ -w "$ARQUIVO" ] || falha "sem permissão de escrita em $ARQUIVO (rode como root)"
ok "arquivo no host: $ARQUIVO"

case "$ARQUIVO" in
  */releases/*) aviso "este arquivo está num diretório de release versionado.
         O próximo release do SyncroFin nasce limpo e derruba o bloco — leve-o
         para o Caddyfile.landing do repositório (ver o fim deste script)." ;;
esac

passo "3/6  Cópia de segurança"
if grep -q "^[[:space:]]*${DOMINIO}[[:space:]]*{" "$ARQUIVO"; then
  ok "o bloco de $DOMINIO já está no arquivo — não vou duplicar"
  JA_TINHA=1
else
  JA_TINHA=0
fi

BACKUP="${ARQUIVO}.bak-$(date +%F-%H%M%S)"
cp -p "$ARQUIVO" "$BACKUP"
ok "cópia em $BACKUP"

if [ "$JA_TINHA" = "0" ]; then
  passo "4/6  Acrescentando o bloco no fim do arquivo"
  # Bloco de site: vai no fim, fora do bloco de syncrofin.com.br. Nenhum
  # handle existente (/pdv-lev, /enterprise, /alcance) é tocado.
  printf '\n' >> "$ARQUIVO"
  cat "$BLOCO" >> "$ARQUIVO"
  printf '\n\033[1mdiff\033[0m\n'
  diff -u "$BACKUP" "$ARQUIVO" || true
else
  passo "4/6  Nada a acrescentar"
fi

passo "5/6  Validando"
if ! docker exec "$CADDY" caddy validate --config "$CONFIG_NO_CONTEINER" --adapter caddyfile; then
  cp -p "$BACKUP" "$ARQUIVO"
  falha "configuração inválida — desfiz a alteração e o Caddy segue com a de antes.
         A saída acima diz o que ele não aceitou."
fi
ok "configuração válida"

passo "6/6  Recarregar"
printf '\nO reload vale para todos os sites deste Caddy. A configuração já foi validada,\n'
printf 'e para voltar atrás basta:  cp -p %s %s && docker exec %s caddy reload --config /etc/caddy/Caddyfile\n\n' \
  "$BACKUP" "$ARQUIVO" "$CADDY" "$CONFIG_NO_CONTEINER"
if [ -t 0 ]; then
  read -r -p "Recarregar o Caddy agora? [s/N] " RESPOSTA
else
  [ "${CONFIRMAR:-0}" = "1" ] || falha "sem terminal para confirmar. Rode com CONFIRMAR=1 se for de propósito."
  RESPOSTA=s
fi
case "${RESPOSTA:-n}" in
  s|S|sim|SIM) ;;
  *) aviso "não recarreguei. O arquivo já está alterado; rode o script de novo quando quiser."; exit 0 ;;
esac

docker exec "$CADDY" caddy reload --config "$CONFIG_NO_CONTEINER" --adapter caddyfile
ok "Caddy recarregado"

printf '\n  esperando o certificado'
for _ in $(seq 1 20); do
  if curl -fsS -o /dev/null --max-time 5 "https://${DOMINIO}/" 2>/dev/null; then
    printf '\n'; ok "https://${DOMINIO}/ respondendo"
    TITULO=$(curl -fsS --max-time 5 "https://${DOMINIO}/" | grep -o '<title>.*</title>' || true)
    [ -n "$TITULO" ] && ok "título da página: $TITULO"
    cat <<FINAL

────────────────────────────────────────────────────────────
No ar: https://${DOMINIO}/
Entre com  helena@demo.alcance  /  Demonstracao-2026

Pendência (a mesma do /pdv-lev e do /enterprise): a próxima
versão versionada do SyncroFin nasce com o Caddyfile limpo e
derruba este bloco — sem erro, o site só desaparece. Leve o
bloco para o Caddyfile versionado do repositório do SyncroFin.
────────────────────────────────────────────────────────────
FINAL
    exit 0
  fi
  printf '.'; sleep 6
done
printf '\n'
aviso "o site ainda não respondeu em HTTPS. O Caddy pode estar emitindo o certificado.
       Acompanhe com:  docker logs --tail=40 $CADDY"
