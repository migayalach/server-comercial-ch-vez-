package services

import (
	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/models"
)

func GetDashboardStats() (*models.DashboardStats, error) {
	stats := &models.DashboardStats{}

	err := database.DB.QueryRow(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = TRUE)
		FROM categories
	`).Scan(
		&stats.Categories.Total,
		&stats.Categories.Active,
	)
	if err != nil {
		return nil, err
	}

	err = database.DB.QueryRow(`
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = TRUE)
		FROM products
	`).Scan(
		&stats.Products.Total,
		&stats.Products.Active,
	)
	if err != nil {
		return nil, err
	}

	err = database.DB.QueryRow(`
		SELECT COUNT(*)
		FROM users
		WHERE status = TRUE
	`).Scan(&stats.Users.Active)
	if err != nil {
		return nil, err
	}

	return stats, nil
}
