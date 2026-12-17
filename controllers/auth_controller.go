package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"server-comercial-ch-vez/config"
	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"

	"github.com/golang-jwt/jwt/v5"
)

// REGISTER
func RegisterAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var credentials struct {
		NickName string `json:"nickname"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	auth := models.Auth{
		NickName: strings.TrimSpace(credentials.NickName),
		Password: credentials.Password,
	}

	user, err := services.RegisterAuth(auth)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// LOGIN
func LoginAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var credentials struct {
		NickName string `json:"nickname"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	auth, err := services.LoginAuth(
		strings.TrimSpace(credentials.NickName),
		credentials.Password,
	)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	accessToken, err := services.GenerateAccessToken(auth)
	if err != nil {
		http.Error(w, "Error generating access token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := services.GenerateRefreshToken(auth)
	if err != nil {
		http.Error(w, "Error generating refresh token", http.StatusInternalServerError)
		return
	}

	if err := services.StoreRefreshToken(auth.ID, refreshToken); err != nil {
		http.Error(w, "Error storing refresh token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(config.REFRESH_TOKEN_DURATION.Seconds()),
	})

	json.NewEncoder(w).Encode(map[string]interface{}{
		"user":         auth,
		"access_token": accessToken,
	})
}

// REFRESH
func RefreshAuth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.Error(w, "Refresh token not found", http.StatusUnauthorized)
		return
	}

	accessToken, refreshToken, err := services.RefreshAccessToken(cookie.Value)
	if err != nil {
		http.SetCookie(w, clearRefreshCookie())
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(config.REFRESH_TOKEN_DURATION.Seconds()),
	})

	json.NewEncoder(w).Encode(map[string]string{
		"access_token": accessToken,
	})
}

// LOGOUT
func LogoutAuth(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.SetCookie(w, clearRefreshCookie())
		w.WriteHeader(http.StatusNoContent)
		return
	}

	token, err := services.ValidateRefreshToken(cookie.Value)
	if err != nil || !token.Valid {
		http.SetCookie(w, clearRefreshCookie())
		w.WriteHeader(http.StatusNoContent)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		http.Error(w, "Invalid user ID", http.StatusUnauthorized)
		return
	}

	// Verify that the token belongs to the active Redis session.
	if err := services.CheckRefreshToken(int(userID), cookie.Value); err != nil {
		http.SetCookie(w, clearRefreshCookie())
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := services.LogoutAuth(int(userID)); err != nil {
		http.Error(w, "Error closing session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, clearRefreshCookie())
	w.WriteHeader(http.StatusNoContent)
}

// CLEAR REFRESH COOKIE
func clearRefreshCookie() *http.Cookie {
	return &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/auth",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	}
}
