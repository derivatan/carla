package service

import (
	"context"

	"github.com/derivatan/carla/internal/model"
	"github.com/derivatan/carla/internal/repository"
)

type Service interface {
	Vehicles(ctx context.Context, query model.VehicleQuery) ([]model.Vehicle, int, error)
	VehicleStats(ctx context.Context, query model.VehicleQuery) (model.VehicleStats, error)
	VehiclePriceSeries(ctx context.Context, query model.VehicleQuery) ([]model.PricePoint, error)
	OrdersByVehicle(ctx context.Context, vehicleID string) ([]model.Order, error)
}

type service struct {
	repository repository.Repository
}

func New(repository repository.Repository) Service {
	return &service{
		repository: repository,
	}
}

func (s *service) Vehicles(ctx context.Context, query model.VehicleQuery) ([]model.Vehicle, int, error) {
	return s.repository.Vehicles(ctx, query)
}

func (s *service) VehicleStats(ctx context.Context, query model.VehicleQuery) (model.VehicleStats, error) {
	return s.repository.VehicleStats(ctx, query)
}

func (s *service) VehiclePriceSeries(ctx context.Context, query model.VehicleQuery) ([]model.PricePoint, error) {
	return s.repository.VehiclePriceSeries(ctx, query)
}

func (s *service) OrdersByVehicle(ctx context.Context, vehicleID string) ([]model.Order, error) {
	return s.repository.OrdersByVehicle(ctx, vehicleID)
}
