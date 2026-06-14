package repository

import (
	"context"

	"github.com/derivatan/carla/internal/model"
)

type Repository interface {
	Migrate() error
	Seed() error

	Vehicles(ctx context.Context, query model.VehicleQuery) ([]model.Vehicle, int, error)
	VehicleStats(ctx context.Context, query model.VehicleQuery) (model.VehicleStats, error)
	VehiclePriceSeries(ctx context.Context, query model.VehicleQuery) ([]model.PricePoint, error)
	OrdersByVehicle(ctx context.Context, vehicleID string) ([]model.Order, error)
}
