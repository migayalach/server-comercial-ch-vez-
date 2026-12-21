package services

import (
	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/models"
)

func GetListMagazines() ([]models.Magazine, error) {
	rows, err := database.DB.Query(`
		SELECT 
			c."name" AS "category", 
			p."name" AS "product", 
			p.price
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.status = true AND c.status = true
		ORDER BY p.id
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []models.Magazine

	for rows.Next() {
		var product models.Magazine

		err := rows.Scan(
			&product.Category,
			&product.Product,
			&product.Price,
		)

		if err != nil {
			return nil, err
		}

		list = append(list, product)
	}

	return list, rows.Err()
}
