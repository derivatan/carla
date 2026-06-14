package postgres

import (
	"context"
	"fmt"

	"github.com/derivatan/carla/internal/model"
)

// VehicleStats returns aggregate statistics over the vehicles matching the
// query's search term and the orders within its date range. Sorting and paging
// are ignored. Only vehicles with an in-range order contribute, keeping the
// figures consistent with the filtered listing.
func (p *Postgres) VehicleStats(ctx context.Context, query model.VehicleQuery) (model.VehicleStats, error) {
	// The order table is inner-joined on the date range so aggregates only
	// cover in-range orders and vehicles without one are excluded. Search
	// tokens take the first placeholders, then the two date-range bounds.
	searchSQL, searchArgs := buildSearchClause(query.Search, 1)
	fromIdx := len(searchArgs) + 1
	toIdx := len(searchArgs) + 2

	statsSQL := `
		SELECT
			COUNT(DISTINCT v.vehicle_id)  AS vehicle_count,
			COUNT(DISTINCT v.make)        AS make_count,
			COUNT(o.order_id)             AS order_count,
			MIN(o.price)                  AS min_price,
			MAX(o.price)                  AS max_price,
			AVG(o.price)                  AS avg_price,
			AVG(o.mileage_kilometers)     AS avg_mileage,
			MIN(v.model_year)             AS min_model_year,
			MAX(v.model_year)             AS max_model_year
		FROM vehicle v
		JOIN "order" o ON o.vehicle_id = v.vehicle_id AND ` + orderDateClause(fromIdx, toIdx) + `
		WHERE ` + searchSQL

	args := append(append([]any{}, searchArgs...), query.DateFrom, query.DateTo)

	var stats model.VehicleStats
	err := p.db.QueryRowContext(ctx, statsSQL, args...).Scan(
		&stats.VehicleCount,
		&stats.MakeCount,
		&stats.OrderCount,
		&stats.MinPrice,
		&stats.MaxPrice,
		&stats.AveragePrice,
		&stats.AverageMileage,
		&stats.MinModelYear,
		&stats.MaxModelYear,
	)
	if err != nil {
		return model.VehicleStats{}, fmt.Errorf("querying vehicle stats: %w", err)
	}

	return stats, nil
}

// VehiclePriceSeries returns the average price of COMPLETED orders per calendar
// month for the vehicles matching the query's search term and date range,
// ordered chronologically. It powers the price-over-time chart; cancelled and
// returned orders are excluded so the trend reflects realised sales only.
func (p *Postgres) VehiclePriceSeries(ctx context.Context, query model.VehicleQuery) ([]model.PricePoint, error) {
	searchSQL, searchArgs := buildSearchClause(query.Search, 1)
	fromIdx := len(searchArgs) + 1
	toIdx := len(searchArgs) + 2

	seriesSQL := `
		SELECT
			to_char(date_trunc('month', o.order_date), 'YYYY-MM') AS period,
			AVG(o.price)                                           AS avg_price,
			COUNT(*)                                               AS order_count
		FROM vehicle v
		JOIN "order" o ON o.vehicle_id = v.vehicle_id
			AND ` + orderDateClause(fromIdx, toIdx) + `
			AND o.status = 'COMPLETED'
		WHERE ` + searchSQL + `
		GROUP BY date_trunc('month', o.order_date)
		ORDER BY date_trunc('month', o.order_date)`

	args := append(append([]any{}, searchArgs...), query.DateFrom, query.DateTo)

	rows, err := p.db.QueryContext(ctx, seriesSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("querying vehicle price series: %w", err)
	}
	defer rows.Close()

	series := make([]model.PricePoint, 0)
	for rows.Next() {
		var point model.PricePoint
		if err := rows.Scan(&point.Period, &point.AveragePrice, &point.OrderCount); err != nil {
			return nil, fmt.Errorf("scanning price point: %w", err)
		}
		series = append(series, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating price series: %w", err)
	}

	return series, nil
}
