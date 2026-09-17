// Package migrations embarque les fichiers SQL de migration dans le binaire
// compile, pour que le service applique son propre schema au demarrage
// (equivalent Go de Flyway/Doctrine Migrations : pas de fichiers a livrer a
// part, pas d'entrypoint.sh).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
