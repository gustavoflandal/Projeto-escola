# Tarefas do Alcance. No Windows sem make, use: pwsh scripts/tarefas.ps1 <tarefa>
# Os pacotes Go são listados explicitamente para não varrer web/node_modules.

PACOTES_GO := ./cmd/... ./internal/... ./migracoes/... ./ferramentas/extrator/... ./ferramentas/demo/... ./ferramentas/equivalencia/...
BANCO_TESTE ?= postgres://alcance:alcance@localhost:5450/alcance_teste?sslmode=disable
export GOTOOLCHAIN := local

.PHONY: dev db backend web test test-go test-web lint migrate-up migrate-down admin build docker

db:            ## sobe PostgreSQL e Mailpit
	docker compose up -d --wait

backend: db    ## roda a API em http://localhost:8090
	go run ./cmd/servidor

web:           ## roda o frontend em http://localhost:5180
	cd web && npm run dev

dev: db        ## API e frontend juntos
	$(MAKE) -j2 backend web

test: test-go test-web

test-go: db
	ALCANCE_BANCO_TESTE_URL="$(BANCO_TESTE)" ALCANCE_EXIGIR_BANCO_TESTE=1 go test $(PACOTES_GO) -cover

test-web:
	cd web && npm test

lint:
	@test -z "$$(gofmt -l cmd internal migracoes)" || (gofmt -l cmd internal migracoes; echo "rode gofmt -w"; exit 1)
	go vet $(PACOTES_GO)
	cd web && npm run lint && npm run typecheck

migrate-up:
	go run ./cmd/servidor migrar up

migrate-down:
	go run ./cmd/servidor migrar down

admin:         ## make admin NOME="Fulana" EMAIL=fulana@escola.br
	go run ./cmd/servidor criar-admin "$(NOME)" "$(EMAIL)"

build:
	cd web && npm ci && npm run build
	CGO_ENABLED=0 go build -o bin/servidor ./cmd/servidor

docker:
	docker build -t alcance:dev .
