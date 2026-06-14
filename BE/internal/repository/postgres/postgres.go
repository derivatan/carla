package postgres

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"

	_ "github.com/lib/pq"

	"github.com/derivatan/carla/internal/config"
	"github.com/derivatan/carla/internal/repository"
)

type Postgres struct {
	db             *sql.DB
	migrationsPath string
	migrationDSN   string
	seedPath       string
}

func NewPostgres(config *config.Database) (repository.Repository, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.Host, config.Port, config.User, config.Pass, config.Name,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	// URL-form DSN for golang-migrate, which opens (and closes) its own
	// connection so it never touches the repository's shared db handle.
	migrationDSN := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.User, config.Pass),
		Host:     net.JoinHostPort(config.Host, config.Port),
		Path:     config.Name,
		RawQuery: "sslmode=disable",
	}).String()

	return &Postgres{
		db:             db,
		migrationsPath: config.MigrationsPath,
		migrationDSN:   migrationDSN,
		seedPath:       config.SeedPath,
	}, nil
}
