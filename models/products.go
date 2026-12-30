package models

type Products struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	Image        *string `json:"image"`
	Status       bool    `json:"status"`
	CategoryID   int     `json:"category_id"`
	CategoryName *string `json:"category_name,omitempty"`
}

type ActiveProducts struct {
	CategoryName *string `json:"category_name"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
}
