package models

type DashboardStats struct {
	Categories CategoryStats `json:"categories"`
	Products   ProductStats  `json:"products"`
	Users      UserStats     `json:"users"`
}

type CategoryStats struct {
	Total  int `json:"total"`
	Active int `json:"active"`
}

type ProductStats struct {
	Total  int `json:"total"`
	Active int `json:"active"`
}

type UserStats struct {
	Active int `json:"active"`
}
