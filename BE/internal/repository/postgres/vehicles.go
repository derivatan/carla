package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/derivatan/carla/internal/model"
)

// vehicleSortColumns maps the API's logical sort keys to real columns. Only
// keys present here may be used for sorting, which guards against SQL
// injection when the column is interpolated into the query.
var vehicleSortColumns = map[string]string{
	"vehicleId": "vehicle_id",
	"make":      "make",
	"model":     "model",
	"version":   "version",
	"color":     "color",
	"modelYear": "model_year",
}

// buildSearchClause turns a search string into a SQL condition over the vehicle
// aliased as v. The search is split on whitespace and each token must match at
// least one attribute (tokens are AND-ed, attributes OR-ed), so "tesla red"
// matches red Teslas. Placeholders are numbered from startIdx; the matching
// token values are returned as args. An empty search yields the literal TRUE.
func buildSearchClause(search string, startIdx int) (string, []any) {
	tokens := strings.Fields(search)
	if len(tokens) == 0 {
		return "TRUE", nil
	}

	clauses := make([]string, len(tokens))
	args := make([]any, len(tokens))
	for i, token := range tokens {
		n := startIdx + i
		clauses[i] = fmt.Sprintf(`(v.vehicle_id ILIKE '%%' || $%[1]d || '%%'
			OR v.make ILIKE '%%' || $%[1]d || '%%'
			OR v.model ILIKE '%%' || $%[1]d || '%%'
			OR COALESCE(v.version, '') ILIKE '%%' || $%[1]d || '%%'
			OR COALESCE(v.color, '') ILIKE '%%' || $%[1]d || '%%'
			OR v.model_year::text ILIKE '%%' || $%[1]d || '%%')`, n)
		args[i] = token
	}

	return strings.Join(clauses, " AND "), args
}

// orderDateClause restricts an order o to the date range at the given parameter
// indices, where a NULL bound means unbounded. The upper bound is inclusive of
// the whole day.
func orderDateClause(fromIdx, toIdx int) string {
	return fmt.Sprintf(`($%[1]d::timestamptz IS NULL OR o.order_date >= $%[1]d)
		AND ($%[2]d::timestamptz IS NULL OR o.order_date < $%[2]d + interval '1 day')`,
		fromIdx, toIdx)
}

// Vehicles returns a page of vehicles matching the query, along with the total
// number of matches (ignoring pagination) so callers can build page controls.
// A vehicle matches only if it has at least one order within the date range.
func (p *Postgres) Vehicles(ctx context.Context, query model.VehicleQuery) ([]model.Vehicle, int, error) {
	column, ok := vehicleSortColumns[query.Sort]
	if !ok {
		column = "make"
	}
	direction := "ASC"
	if query.Desc {
		direction = "DESC"
	}

	page := query.Page
	if page < 1 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	searchSQL, searchArgs := buildSearchClause(query.Search, 1)
	fromIdx := len(searchArgs) + 1
	toIdx := len(searchArgs) + 2

	whereClause := searchSQL + `
		AND EXISTS (
			SELECT 1 FROM "order" o
			WHERE o.vehicle_id = v.vehicle_id AND ` + orderDateClause(fromIdx, toIdx) + `)`

	// args shared by the count and list queries: search tokens, then date range.
	baseArgs := append(append([]any{}, searchArgs...), query.DateFrom, query.DateTo)

	var total int
	if err := p.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM vehicle v WHERE `+whereClause, baseArgs...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting vehicles: %w", err)
	}

	// column and direction come from the whitelists above, so interpolating
	// them is safe; everything else is passed as parameters.
	limitIdx := toIdx + 1
	offsetIdx := toIdx + 2
	listSQL := fmt.Sprintf(`
		SELECT v.vehicle_id, v.make, v.model, v.version, v.color, v.model_year
		FROM vehicle v
		WHERE %s
		ORDER BY v.%s %s, v.vehicle_id ASC
		LIMIT $%d OFFSET $%d`, whereClause, column, direction, limitIdx, offsetIdx)

	listArgs := append(append([]any{}, baseArgs...), pageSize, offset)

	rows, err := p.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("querying vehicles: %w", err)
	}
	defer rows.Close()

	vehicles := make([]model.Vehicle, 0)
	for rows.Next() {
		var v model.Vehicle
		if err := rows.Scan(&v.VehicleID, &v.Make, &v.Model, &v.Version, &v.Color, &v.ModelYear); err != nil {
			return nil, 0, fmt.Errorf("scanning vehicle: %w", err)
		}
		vehicles = append(vehicles, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating vehicles: %w", err)
	}

	return vehicles, total, nil
}
