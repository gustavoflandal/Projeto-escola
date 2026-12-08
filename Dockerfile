# Imagem de produção do Alcance: binário Go único servindo a API e o frontend.

# 1. Frontend
FROM node:22-alpine AS web
WORKDIR /src
COPY docs/design/tokens.json docs/design/tokens.json
COPY web/package.json web/package-lock.json web/
RUN cd web && npm ci
COPY web web
RUN cd web && npm run build

# 2. Backend
FROM golang:1.25-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
COPY migracoes migracoes
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/servidor ./cmd/servidor

# 3. Execução: sem shell, usuário sem privilégios
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=go /out/servidor /app/servidor
COPY --from=web /src/web/dist /app/web
ENV ALCANCE_AMBIENTE=producao \
    ALCANCE_PORTA=8090 \
    ALCANCE_WEB_DIR=/app/web \
    ALCANCE_COOKIE_SEGURO=true
# ALCANCE_URL_PUBLICA (https://...) e ALCANCE_PROXIES_CONFIAVEIS (CIDR do proxy reverso)
# são obrigatórias por implantação e não têm padrão seguro: defina-as no compose de produção.
# ALCANCE_AUDITORIA_SEGREDO (base64 de pelo menos 32 bytes, ADR-0018) também é obrigatória e não tem
# padrão: sem ela, ou com o segredo público de desenvolvimento, o servidor não inicia. No compose de
# produção use stop_grace_period: 30s, para a parada ordenada (HTTP, fila de auditoria e selagem,
# até 25 s) terminar antes do SIGKILL.
EXPOSE 8090
USER nonroot
ENTRYPOINT ["/app/servidor"]
