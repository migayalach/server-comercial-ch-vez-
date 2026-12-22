package middlewares

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"

	"github.com/golang-jwt/jwt/v5"
)

type ContextKey string

const UserIDKey ContextKey = "user_id"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Authorization token is required.")
			return
		}

		parts := strings.Split(authHeader, " ")

		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid authorization format. Use Bearer followed by your access token.")
			return
		}

		accessToken := parts[1]

		token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("invalid signing method")
			}

			return []byte("ACCESS_SECRET_KEY"), nil
		})

		if err != nil || !token.Valid {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Your access token is invalid or has expired. Please log in again.")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid authentication token claims.")
			return
		}

		userID, ok := claims["user_id"].(float64)

		if !ok {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Unable to identify the authenticated user.")
			return
		}

		// Verificar que el token siga registrado en Redis.
		if err := services.CheckAccessToken(int(userID), accessToken); err != nil {
			utils.ErrorResponse(w, http.StatusUnauthorized, "Your session has expired. Please log in again.")
			return
		}

		// Guardar el ID del usuario en el contexto.
		ctx := context.WithValue(r.Context(), UserIDKey, int(userID))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
