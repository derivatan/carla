package postgres

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

// orderDateLayout matches the timestamp format used in the seed CSV,
// e.g. "2023-01-01 13.23.19".
const orderDateLayout = "2006-01-02 15.04.05"

// Column indexes in the seed CSV.
const (
	colOrderID = iota
	colOrderDate
	colOrderStatus
	colVehicleID
	colPrice
	colMake
	colModel
	colVersion
	colColor
	colModelYear
	colMileageKilometers
)

// Seed populates the database from the seed CSV, but only when the "order"
// table is empty. It is safe to call on every startup; once data exists it is
// a no-op. (For the sake of this demo only, not for production use.)
func (p *Postgres) Seed() error {
	count, err := p.orderCount()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	f, err := os.Open(p.seedPath)
	if err != nil {
		return fmt.Errorf("opening seed file %q: %w", p.seedPath, err)
	}
	defer f.Close()

	return p.seedFromCSV(f)
}

func (p *Postgres) orderCount() (int, error) {
	var count int
	if err := p.db.QueryRow(`SELECT COUNT(*) FROM "order"`).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting orders: %w", err)
	}
	return count, nil
}

func (p *Postgres) seedFromCSV(r io.Reader) error {
	reader := csv.NewReader(r)

	// Discard the header row.
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("reading csv header: %w", err)
	}

	tx, err := p.db.Begin()
	if err != nil {
		return fmt.Errorf("beginning seed transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert each vehicle at most once; multiple orders may share a vehicle.
	vehicleStmt, err := tx.Prepare(`
		INSERT INTO vehicle (vehicle_id, make, model, version, color, model_year)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (vehicle_id) DO NOTHING`)
	if err != nil {
		return fmt.Errorf("preparing vehicle insert: %w", err)
	}
	defer vehicleStmt.Close()

	orderStmt, err := tx.Prepare(`
		INSERT INTO "order" (order_id, vehicle_id, order_date, status, price, mileage_kilometers)
		VALUES ($1, $2, $3, $4, $5, $6)`)
	if err != nil {
		return fmt.Errorf("preparing order insert: %w", err)
	}
	defer orderStmt.Close()

	line := 1 // header already consumed
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return fmt.Errorf("reading csv line %d: %w", line, err)
		}

		if err := insertRecord(vehicleStmt, orderStmt, record); err != nil {
			return fmt.Errorf("seeding csv line %d: %w", line, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing seed transaction: %w", err)
	}
	return nil
}

func insertRecord(vehicleStmt, orderStmt *sql.Stmt, record []string) error {
	modelYear, err := strconv.Atoi(record[colModelYear])
	if err != nil {
		return fmt.Errorf("parsing model_year %q: %w", record[colModelYear], err)
	}

	price, err := strconv.Atoi(record[colPrice])
	if err != nil {
		return fmt.Errorf("parsing price %q: %w", record[colPrice], err)
	}

	orderDate, err := time.Parse(orderDateLayout, record[colOrderDate])
	if err != nil {
		return fmt.Errorf("parsing order_date %q: %w", record[colOrderDate], err)
	}

	mileage, err := nullableInt(record[colMileageKilometers])
	if err != nil {
		return fmt.Errorf("parsing mileage_kilometers %q: %w", record[colMileageKilometers], err)
	}

	_, err = vehicleStmt.Exec(
		record[colVehicleID],
		record[colMake],
		record[colModel],
		nullableString(record[colVersion]),
		nullableString(record[colColor]),
		modelYear,
	)
	if err != nil {
		return fmt.Errorf("inserting vehicle %q: %w", record[colVehicleID], err)
	}

	_, err = orderStmt.Exec(
		record[colOrderID],
		record[colVehicleID],
		orderDate,
		record[colOrderStatus],
		price,
		mileage,
	)
	if err != nil {
		return fmt.Errorf("inserting order %q: %w", record[colOrderID], err)
	}

	return nil
}

// nullableString returns a NULL-valued column for empty input.
func nullableString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

// nullableInt returns a NULL-valued column for empty input.
func nullableInt(s string) (sql.NullInt64, error) {
	if s == "" {
		return sql.NullInt64{}, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: v, Valid: true}, nil
}
