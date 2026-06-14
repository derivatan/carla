package postgres

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Migrate runs all pending up migrations against the database. It is a no-op
// when the schema is already at the latest version.
//
// The migrator opens its own connection from migrationDSN; closing it must not
// affect the repository's shared db handle, which is used after migrating.
func (p *Postgres) Migrate() error {
	m, err := migrate.New(p.migrationsPath, p.migrationDSN)
	if err != nil {
		return fmt.Errorf("creating migrator: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("running migrations: %w", err)
	}

	return nil
}
