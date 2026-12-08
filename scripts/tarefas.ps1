# Equivalente ao Makefile para Windows sem make.
# Uso: pwsh scripts/tarefas.ps1 <tarefa> [argumentos]
#   db | backend | web | test | test-go | test-web | lint | migrate-up | migrate-down | admin "Nome" email | build | docker
param(
    [Parameter(Mandatory = $true, Position = 0)][string]$Tarefa,
    [Parameter(ValueFromRemainingArguments = $true)][string[]]$Resto
)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
$env:GOTOOLCHAIN = 'local'
$pacotes = @('./cmd/...', './internal/...', './migracoes/...', './ferramentas/extrator/...', './ferramentas/demo/...', './ferramentas/equivalencia/...')
$bancoTeste = 'postgres://alcance:alcance@localhost:5450/alcance_teste?sslmode=disable'

function Invocar([scriptblock]$bloco) {
    & $bloco
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

switch ($Tarefa) {
    'db'           { Invocar { docker compose up -d --wait } }
    'backend'      { Invocar { docker compose up -d --wait }; Invocar { go run ./cmd/servidor } }
    'web'          { Push-Location web; try { Invocar { npm run dev } } finally { Pop-Location } }
    'test-go'      {
        Invocar { docker compose up -d --wait }
        $env:ALCANCE_BANCO_TESTE_URL = $bancoTeste
        $env:ALCANCE_EXIGIR_BANCO_TESTE = '1'
        Invocar { go test @pacotes -cover }
    }
    'test-web'     { Push-Location web; try { Invocar { npm test } } finally { Pop-Location } }
    'test'         { & $PSCommandPath test-go; & $PSCommandPath test-web }
    'lint'         {
        $malFormatados = gofmt -l cmd internal migracoes
        if ($malFormatados) { $malFormatados; throw 'rode gofmt -w' }
        Invocar { go vet @pacotes }
        Push-Location web; try { Invocar { npm run lint }; Invocar { npm run typecheck } } finally { Pop-Location }
    }
    'migrate-up'   { Invocar { go run ./cmd/servidor migrar up } }
    'migrate-down' { Invocar { go run ./cmd/servidor migrar down } }
    'admin'        { Invocar { go run ./cmd/servidor criar-admin $Resto[0] $Resto[1] } }
    'build'        {
        Push-Location web; try { Invocar { npm ci }; Invocar { npm run build } } finally { Pop-Location }
        $env:CGO_ENABLED = '0'; Invocar { go build -o bin/servidor.exe ./cmd/servidor }
    }
    'docker'       { Invocar { docker build -t alcance:dev . } }
    default        { throw "Tarefa desconhecida: $Tarefa" }
}
