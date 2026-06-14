package model

import "time"

// Order is a purchase of a vehicle.
type Order struct {
	OrderID           string    `json:"orderId"`
	VehicleID         string    `json:"vehicleId"`
	OrderDate         time.Time `json:"orderDate"`
	Status            string    `json:"status"`
	Price             int       `json:"price"`
	MileageKilometers *int      `json:"mileageKilometers"`
}
