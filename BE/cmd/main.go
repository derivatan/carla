package main

import (
	"github.com/derivatan/carla/internal/config"
	"github.com/derivatan/carla/internal/handler/http"
	"github.com/derivatan/carla/internal/repository/postgres"
	"github.com/derivatan/carla/internal/service"
)

func main() {
	// Config
	c := config.Get()

	// Repository Layer
	r, err := postgres.NewPostgres(c.Database)
	PanicOnError(err)

	// Service Layer
	s := service.New(r)

	// Handler Layer
	h := http.New(c.HTTP, s)

	// Run DB migrations
	err = r.Migrate()
	PanicOnError(err)

	// Seeding (only for the sake of this demo. Not for production use)
	err = r.Seed()
	PanicOnError(err)

	err = h.Start()
	PanicOnError(err)
}

func PanicOnError(err error) {
	if err != nil {
		panic(err)
	}
}
