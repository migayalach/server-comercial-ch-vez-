package services

import (
	"database/sql"
	"errors"
	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/models"
)

func GetActiveProducts() ([]models.ActiveProducts, error) {
	rows, err := database.DB.Query(`
		SELECT
			p.name,
			c.name AS "categoryName",
			p.description,
			p.price
		FROM products p
		INNER JOIN categories c ON p.category_id = c.id
		WHERE p.status = TRUE
		AND c.status = TRUE;
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []models.ActiveProducts

	for rows.Next() {
		var product models.ActiveProducts

		err := rows.Scan(
			&product.Name,
			&product.CategoryName,
			&product.Description,
			&product.Price,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, rows.Err()
}

func GetProducts() ([]models.Products, error) {
	rows, err := database.DB.Query(`
		SELECT
			p.id,
			c.id,
			p.name,
			c.name AS "categoryName",
			p.description,
			p.price,
			p.image,
			p.status
		FROM products p
		INNER JOIN categories c ON p.category_id = c.id
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []models.Products

	for rows.Next() {
		var product models.Products

		err := rows.Scan(
			&product.ID,
			&product.CategoryID,
			&product.Name,
			&product.CategoryName,
			&product.Description,
			&product.Price,
			&product.Image,
			&product.Status,
		)

		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, rows.Err()
}

func GetProductByID(id int) (models.Products, error) {
	var product models.Products

	err := database.DB.QueryRow(`
    SELECT 
      p.id AS "idProduct", 
      c.id AS "idCategory", 
      c.name AS "categoryName", 
      p.name, 
      p.description, 
      p.price, 
      p.image, 
      p.status
    FROM products p
    INNER JOIN categories c ON p.category_id = c.id
    WHERE p.id = $1 
  `, id).Scan(
		&product.ID,
		&product.CategoryID,
		&product.CategoryName,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Image,
		&product.Status,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Products{}, errors.New("product not found")
	}

	return product, err
}

func CreateProduct(product models.Products) (models.Products, error) {
	err := database.DB.QueryRow(`
		INSERT INTO products (name, description, price, image, category_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		product.Name,
		product.Description,
		product.Price,
		product.Image,
		product.CategoryID,
	).Scan(&product.ID)

	return product, err
}

func UpdateProduct(id int, updateProduct models.Products) (models.Products, error) {
	result, err := database.DB.Exec(`
    UPDATE products 
    SET name = $1, 
        description = $2, 
        price = $3, 
        image = $4, 
        status = $5, 
        category_id = $6
    WHERE id = $7
  `,
		updateProduct.Name,
		updateProduct.Description,
		updateProduct.Price,
		updateProduct.Image,
		updateProduct.Status,
		updateProduct.CategoryID,
		id,
	)
	if err != nil {
		return models.Products{}, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return models.Products{}, err
	}

	if rows == 0 {
		return models.Products{}, errors.New("product not found")
	}

	return GetProductByID(id)
}

func DeleteProduct(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM products WHERE id = $1",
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
		return errors.New("product not found")
	}

	return nil
}
