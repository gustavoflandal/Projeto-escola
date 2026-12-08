#!/usr/bin/env bash
# Instala a instância de demonstração do Alcance nesta VPS.
#
# NÃO toca no Caddy: publicar mexe em sites que já estão no ar, e por isso é um
# passo separado e deliberado (publicar-caddy.sh).
#
# Pode rodar de novo sem estragar nada: faz só o que falta. Para refazer a massa
# de demonstração de propósito:  SEMEAR=1 ./instalar.sh
set -Eeuo pipefail

PORTA_HOST=8094
REDE_PROXY=syncrofin-pessoal_default
CADDY=syncrofin-pessoal-caddy-1
DOMINIO=alcance.syncrofin.com.br

cd "$(dirname "$(readlink -f "$0")")"

ok()    { printf '  \033[32mok\033[0m     %s\n' "$*"; }
aviso() { printf '  \033[33maviso\033[0m  %s\n' "$*"; }
falha() { printf '  \033[31mfalha\033[0m  %s\n' "$*" >&2; exit 1; }
passo() { printf '\n\033[1m%s\033[0m\n' "$*"; }

trap 'printf "\n\033[31mParou na linha %s. Nada além do que já apareceu como ok foi feito.\033[0m\n" "$LINENO" >&2' ERR

passo "1/6  Terreno"
command -v docker >/dev/null || falha "docker não está instalado"
docker compose version >/dev/null 2>&1 || falha "o plugin 'docker compose' não está disponível"
ok "docker e compose presentes"

docker ps --format '{{.Names}}' | grep -qx "$CADDY" \
  || falha "o contêiner $CADDY não está no ar — confira com: docker ps"
ok "proxy $CADDY no ar"

docker network ls --format '{{.Name}}' | grep -qx "$REDE_PROXY" \
  || falha "a rede $REDE_PROXY não existe"
ok "rede $REDE_PROXY existe"

if ss -ltn 2>/dev/null | grep -q ":${PORTA_HOST} "; then
  falha "a porta $PORTA_HOST já está em uso; troque a porta no docker-compose.yml"
fi
ok "porta $PORTA_HOST livre"

LIVRE_MB=$(free -m 2>/dev/null | awk '/^Mem:/ {print $7}' || echo 0)
if [ "${LIVRE_MB:-0}" -ge 1500 ]; then
  ok "memória disponível: ${LIVRE_MB} MB"
else
  aviso "só ${LIVRE_MB} MB de memória disponível — o build do frontend pode ser morto pelo kernel"
fi

LIVRE_GB=$(df -BG --output=avail / 2>/dev/null | tail -1 | tr -dc '0-9' || echo 0)
if [ "${LIVRE_GB:-0}" -ge 5 ]; then
  ok "disco livre em /: ${LIVRE_GB} GB"
else
  aviso "só ${LIVRE_GB} GB livres em / — imagens e banco pedem folga"
fi

# dig vem do pacote dnsutils, que falta em VPS enxuta; getent usa o resolvedor do sistema.
resolver() {
  if command -v dig >/dev/null; then dig +short "$1" 2>/dev/null | grep -E '^[0-9.]+$' | tail -1
  else getent hosts "$1" 2>/dev/null | awk '{print $1; exit}'
  fi
}

passo "2/6  DNS (informativo: só pesa no passo de publicar)"
IP_VPS=$(curl -fsS --max-time 10 https://api.ipify.org 2>/dev/null || true)
IP_DNS=$(resolver "$DOMINIO" || true)
if [ -z "$IP_DNS" ]; then
  aviso "$DOMINIO ainda não resolve — crie o registro A antes de publicar no Caddy"
elif [ "$IP_DNS" = "$IP_VPS" ]; then
  ok "$DOMINIO aponta para esta VPS ($IP_VPS)"
else
  aviso "$DOMINIO aponta para $IP_DNS, mas esta VPS é $IP_VPS — corrija antes de publicar"
fi

passo "3/6  Segredos"
docker volume ls --format '{{.Name}}' | grep -qx "alcance-demo_dados-db" && BANCO_JA_EXISTE=1 || BANCO_JA_EXISTE=0

if [ -f .env ] && grep -q '^POSTGRES_SENHA=..*' .env; then
  ok ".env já existe e tem POSTGRES_SENHA — mantido como está"
  # Regerar a senha aqui quebraria o acesso: ela já está gravada dentro do volume do banco.
else
  if [ "$BANCO_JA_EXISTE" = "1" ]; then
    falha "o volume alcance-demo_dados-db existe mas o .env não tem senha: a senha antiga está dentro do volume.
         Recupere o .env, ou apague o volume para começar limpo:
           docker compose down && docker volume rm alcance-demo_dados-db"
  fi
  FAIXA=$(docker network inspect "$REDE_PROXY" \
    -f '{{range .IPAM.Config}}{{.Subnet}} {{end}}' | tr -s ' ' ',' | sed 's/,$//')
  [ -n "$FAIXA" ] || falha "não consegui ler a faixa CIDR da rede $REDE_PROXY"
  umask 077
  {
    echo "POSTGRES_SENHA=$(openssl rand -hex 32)"
    echo "ALCANCE_AUDITORIA_SEGREDO=$(openssl rand -base64 32)"
    echo "ALCANCE_PROXIES_CONFIAVEIS=$FAIXA"
  } > .env
  chmod 600 .env
  ok ".env gerado (faixa do proxy: $FAIXA)"
  aviso "guarde o ALCANCE_AUDITORIA_SEGREDO do .env junto da cópia de segurança:
         sem ele a trilha de auditoria antiga não é verificável"
fi

passo "4/6  Banco"
docker compose up -d --wait db
ok "PostgreSQL saudável"

TABELAS=$(docker compose exec -T db psql -U alcance -d alcance_demo -tAc \
  "select count(*) from information_schema.tables where table_schema='public'" 2>/dev/null | tr -dc '0-9' || echo 0)
TABELAS=${TABELAS:-0}

if [ "${SEMEAR:-0}" = "1" ] || [ "$TABELAS" = "0" ]; then
  if [ "$TABELAS" != "0" ]; then
    aviso "SEMEAR=1: o esquema atual ($TABELAS tabelas) vai ser apagado e recriado"
  fi
  passo "5/6  Massa de demonstração"
  docker compose --profile manutencao run --rm semeador
  ok "massa semeada"
else
  passo "5/6  Massa de demonstração"
  ok "banco já tem $TABELAS tabelas — não mexi. Para refazer: SEMEAR=1 ./instalar.sh"
fi

passo "6/6  Aplicação"
docker compose up -d --build app

printf '  esperando a aplicação responder'
RESPONDEU=0
for _ in $(seq 1 40); do
  if curl -fsS -o /dev/null --max-time 3 "http://127.0.0.1:${PORTA_HOST}/" 2>/dev/null; then
    RESPONDEU=1; break
  fi
  printf '.'; sleep 3
done
printf '\n'
[ "$RESPONDEU" = "1" ] || falha "a aplicação não respondeu em 2 minutos. Veja o motivo com:
         docker compose logs --tail=40 app"
ok "teste local: http://127.0.0.1:${PORTA_HOST}/ responde"

if docker exec "$CADDY" wget -q -O /dev/null "http://alcance-demo:8090/" 2>/dev/null; then
  ok "o Caddy enxerga o contêiner pela rede $REDE_PROXY"
else
  falha "o Caddy não alcança alcance-demo:8090 — o problema é a rede, não o proxy.
         Confira se o app entrou na rede: docker inspect alcance-demo -f '{{json .NetworkSettings.Networks}}'"
fi

cat <<'FINAL'

────────────────────────────────────────────────────────────
Instalado e rodando, ainda sem endereço público.

Próximo passo, separado de propósito porque mexe no proxy que
já serve seus outros sites:

    ./publicar-caddy.sh

Contas da demonstração (senha: Demonstracao-2026)
    helena@demo.alcance        regente do 4ºB (a tela mais cheia)
    coordenacao@demo.alcance   coordenação pedagógica
    admin@demo.alcance         secretaria escolar
    laura@demo.alcance         Matemática no 7ºA
A lista completa está na seção 6 do DEPLOY.md.
────────────────────────────────────────────────────────────
FINAL
