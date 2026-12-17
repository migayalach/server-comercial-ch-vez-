package services

import (
	"database/sql"
	"errors"

	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/models"
)

func GetCategories() ([]models.Category, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, description, status FROM categories ORDER BY id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category

	for rows.Next() {
		var category models.Category

		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Description,
			&category.Status,
		)
		if err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	return categories, rows.Err()
}

func GetCategoryByID(id int) (models.Category, error) {
	var category models.Category

	err := database.DB.QueryRow(
		"SELECT id, name, description, status FROM categories WHERE id = $1",
		id,
	).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.Status,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Category{}, errors.New("category not found")
	}

	return category, err
}

func CreateCategory(category models.Category) (models.Category, error) {
	err := database.DB.QueryRow(
		"INSERT INTO categories (name, description, status) VALUES ($1, $2, $3) RETURNING id",
		category.Name,
		category.Description,
		category.Status,
	).Scan(&category.ID)

	return category, err
}

func UpdateCategory(id int, updatedCategory models.Category) (models.Category, error) {
	result, err := database.DB.Exec(
		"UPDATE categories SET name = $1, description = $2, status = $3 WHERE id = $4",
		updatedCategory.Name,
		updatedCategory.Description,
		updatedCategory.Status,
		id,
	)
	if err != nil {
		return models.Category{}, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return models.Category{}, err
	}

	if rows == 0 {
		return models.Category{}, errors.New("category not found")
	}

	return GetCategoryByID(id)
}

func DeleteCategory(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM categories WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("category not found")
	}

	return nil
}
