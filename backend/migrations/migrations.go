// Package migrations встраивает SQL-миграции в бинарник.
// Файлы применяются по порядку имени (001_, 002_, ...), каждый ровно один раз.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
