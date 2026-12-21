package models

type Magazine struct {
	Category string  `json:"category"`
	Product  string  `json:"product"`
	Price    float64 `json:"price"`
}
