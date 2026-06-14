package config

import (
	"os"
)

type Database struct {
	Host           string `description:"Database host"`
	Port           string `description:"Database port"`
	User           string `description:"Database username"`
	Pass           string `description:"Database password"`
	Name           string `description:"Database name"`
	MigrationsPath string `description:"Path to migration files"`
	SeedPath       string `description:"Path to the seed data CSV file"`
}
type Http struct {
	Port string
}

// Config contains all configuration of the app
type Config struct {
	Database *Database
	HTTP     *Http
}

// Get returns a populated Config struct.
func Get() *Config {
	return &Config{
		Database: &Database{
			Host:           envWithDefault("DB_HOST", "db"),
			Port:           envWithDefault("DB_PORT", "5432"),
			User:           envWithDefault("DB_USER", "postgres"),
			Pass:           envWithDefault("DB_PASS", "password"),
			Name:           envWithDefault("DB_NAME", "carla"),
			MigrationsPath: envWithDefault("DB_MIGRATION_PATH", "file://app/db/migrations"),
			SeedPath:       envWithDefault("DB_SEED_PATH", "app/db/case_order_data.csv"),
		},
		HTTP: &Http{
			Port: envWithDefault("HTTP_PORT", "8081"),
		},
	}
}

func envWithDefault(name, defaultValue string) string {
	value, ok := os.LookupEnv(name)
	if !ok {
		return defaultValue
	}
	return value
}
