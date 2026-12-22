package services

import (
	"errors"
	"server-comercial-ch-vez/database"

	"golang.org/x/crypto/bcrypt"
)

func ChangePassword(id int, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	result, err := database.DB.Exec(`
		UPDATE users
		SET password = $1
		WHERE id = $2 AND status = TRUE
	`, string(hashedPassword), id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("User not found or inactive")
	}

	return nil
}
