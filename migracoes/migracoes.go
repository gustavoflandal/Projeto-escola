// Package migracoes embute os arquivos SQL versionados no binário,
// para que a aplicação migre o banco sem depender da CLI do golang-migrate.
package migracoes

import "embed"

//go:embed *.sql
var Arquivos embed.FS
