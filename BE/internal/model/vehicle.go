package model

import "time"

// Vehicle is a car that can be ordered.
type Vehicle struct {
	VehicleID string  `json:"vehicleId"`
	Make      string  `json:"make"`
	Model     string  `json:"model"`
	Version   *string `json:"version"`
	Color     *string `json:"color"`
	ModelYear int     `json:"modelYear"`
}

// VehicleQuery describes how to filter, sort and paginate a vehicle listing.
// DateFrom/DateTo (inclusive, nil = unbounded) restrict to vehicles that have
// an order within the range, and scope order-based statistics to that range.
type VehicleQuery struct {
	Search   string     // free-text match across all attributes
	DateFrom *time.Time // earliest order date to include
	DateTo   *time.Time // latest order date to include (inclusive)
	Sort     string     // logical sort key, e.g. "make" or "modelYear"
	Desc     bool       // sort descending when true
	Page     int        // 1-based page number
	PageSize int        // rows per page
}

// PricePoint is one bucket of the price-over-time series: the average price of
// COMPLETED orders within a calendar month for the filtered vehicles.
type PricePoint struct {
	Period       string  `json:"period"` // month bucket, "YYYY-MM"
	AveragePrice float64 `json:"averagePrice"`
	OrderCount   int     `json:"orderCount"`
}

// VehicleStats summarizes the vehicles matching a filter and their orders.
// Price/mileage aggregates are pointers because they are null when no matching
// vehicle has any orders.
type VehicleStats struct {
	VehicleCount   int      `json:"vehicleCount"`
	MakeCount      int      `json:"makeCount"`
	OrderCount     int      `json:"orderCount"`
	MinPrice       *int     `json:"minPrice"`
	MaxPrice       *int     `json:"maxPrice"`
	AveragePrice   *float64 `json:"averagePrice"`
	AverageMileage *float64 `json:"averageMileage"`
	MinModelYear   *int     `json:"minModelYear"`
	MaxModelYear   *int     `json:"maxModelYear"`
}
