package services

import (
	"errors"
	"fmt"
	"server-comercial-ch-vez/config"
	"server-comercial-ch-vez/database"
	"server-comercial-ch-vez/models"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// REGISTER
func RegisterAuth(auth models.Auth) (models.Auth, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(auth.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return models.Auth{}, err
	}

	err = database.DB.QueryRow(`
		INSERT INTO users (nickname, password)
		VALUES ($1, $2)
		RETURNING id, nickname, status
	`, auth.NickName, string(hashedPassword)).Scan(
		&auth.ID,
		&auth.NickName,
		&auth.Status,
	)

	if err != nil {
		return models.Auth{}, err
	}

	auth.Password = ""
	return auth, nil
}

// LOGIN
func LoginAuth(nickname string, password string) (models.Auth, error) {
	var auth models.Auth

	err := database.DB.QueryRow(`
		SELECT id, nickname, password, status
		FROM users
		WHERE nickname = $1 AND status = TRUE
	`, nickname).Scan(
		&auth.ID,
		&auth.NickName,
		&auth.Password,
		&auth.Status,
	)

	if err != nil {
		return models.Auth{}, fmt.Errorf("database query: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(auth.Password),
		[]byte(password),
	); err != nil {
		return models.Auth{}, fmt.Errorf("bcrypt comparison: %w", err)
	}

	auth.Password = ""
	return auth, nil
}

// GENERATE ACCESS TOKEN
func GenerateAccessToken(auth models.Auth) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  auth.ID,
		"nickname": auth.NickName,
		"exp":      time.Now().Add(config.ACCESS_TOKEN_DURATION).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte("ACCESS_SECRET_KEY"))
}

// GENERATE REFRESH TOKEN
func GenerateRefreshToken(auth models.Auth) (string, error) {
	claims := jwt.MapClaims{
		"user_id": auth.ID,
		"exp":     time.Now().Add(config.REFRESH_TOKEN_DURATION).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte("REFRESH_SECRET_KEY"))
}

// STORE ACCESS TOKEN IN REDIS
func StoreAccessToken(userID int, accessToken string) error {
	return database.Redis.Set(
		database.Ctx,
		"access_token:"+strconv.Itoa(userID),
		accessToken,
		config.ACCESS_TOKEN_DURATION,
	).Err()
}

// CHECK ACCESS TOKEN IN REDIS
func CheckAccessToken(userID int, accessToken string) error {
	storedToken, err := database.Redis.Get(
		database.Ctx,
		"access_token:"+strconv.Itoa(userID),
	).Result()

	if err != nil {
		return errors.New("access token not found")
	}

	if storedToken != accessToken {
		return errors.New("invalid access token")
	}

	return nil
}

// STORE REFRESH TOKEN IN REDIS
func StoreRefreshToken(userID int, refreshToken string) error {
	return database.Redis.Set(
		database.Ctx,
		"refresh_token:"+strconv.Itoa(userID),
		refreshToken,
		config.REFRESH_TOKEN_DURATION,
	).Err()
}

// VALIDATE REFRESH TOKEN
func ValidateRefreshToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("invalid signing method")
		}

		return []byte("REFRESH_SECRET_KEY"), nil
	})
}

// REFRESH ACCESS TOKEN
func RefreshAccessToken(tokenString string) (string, string, error) {
	token, err := ValidateRefreshToken(tokenString)
	if err != nil || !token.Valid {
		return "", "", errors.New("invalid refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return "", "", errors.New("invalid user ID")
	}

	id := int(userID)

	storedToken, err := database.Redis.Get(
		database.Ctx,
		"refresh_token:"+strconv.Itoa(id),
	).Result()

	if err != nil || storedToken != tokenString {
		return "", "", errors.New("invalid or expired refresh token")
	}

	var auth models.Auth

	err = database.DB.QueryRow(`
		SELECT id, nickname, status
		FROM users
		WHERE id = $1
	`, id).Scan(
		&auth.ID,
		&auth.NickName,
		&auth.Status,
	)

	if err != nil {
		return "", "", err
	}

	if !auth.Status {
		return "", "", errors.New("user is inactive")
	}

	accessToken, err := GenerateAccessToken(auth)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := GenerateRefreshToken(auth)
	if err != nil {
		return "", "", err
	}

	if err := StoreAccessToken(auth.ID, accessToken); err != nil {
		return "", "", err
	}

	if err := StoreRefreshToken(auth.ID, refreshToken); err != nil {
		LogoutAuth(auth.ID)
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// LOGOUT
func LogoutAuth(userID int) error {
	return database.Redis.Del(
		database.Ctx,
		"access_token:"+strconv.Itoa(userID),
		"refresh_token:"+strconv.Itoa(userID),
	).Err()
}

// CHECK REFRESH TOKEN
func CheckRefreshToken(userID int, refreshToken string) error {
	storedToken, err := database.Redis.Get(
		database.Ctx,
		"refresh_token:"+strconv.Itoa(userID),
	).Result()

	if err != nil {
		return errors.New("refresh token not found")
	}

	if storedToken != refreshToken {
		return errors.New("invalid refresh token")
	}

	return nil
}
