package postgres

import (
	"context"
	"fmt"

	"github.com/derivatan/carla/internal/model"
)

// OrdersByVehicle returns all orders for the given vehicle, most recent first.
func (p *Postgres) OrdersByVehicle(ctx context.Context, vehicleID string) ([]model.Order, error) {
	rows, err := p.db.QueryContext(ctx, `
		SELECT order_id, vehicle_id, order_date, status, price, mileage_kilometers
		FROM "order"
		WHERE vehicle_id = $1
		ORDER BY order_date DESC`, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("querying orders: %w", err)
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.OrderID, &o.VehicleID, &o.OrderDate, &o.Status, &o.Price, &o.MileageKilometers); err != nil {
			return nil, fmt.Errorf("scanning order: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating orders: %w", err)
	}

	return orders, nil
}
