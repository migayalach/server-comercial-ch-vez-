package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"server-comercial-ch-vez/config"
	"server-comercial-ch-vez/models"
	"server-comercial-ch-vez/services"
	"server-comercial-ch-vez/utils"

	"github.com/golang-jwt/jwt/v5"
)

// REGISTER
func RegisterAuth(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		NickName string `json:"nickname"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	auth := models.Auth{
		NickName: strings.TrimSpace(credentials.NickName),
		Password: credentials.Password,
	}

	user, err := services.RegisterAuth(auth)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	info := struct {
		User   string `json:"user"`
		Status bool   `json:"status"`
	}{
		User:   user.NickName,
		Status: user.Status,
	}

	utils.SuccessResponse(
		w,
		http.StatusCreated,
		"User registered successfully",
		info,
	)
}

// LOGIN
func LoginAuth(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		NickName string `json:"nickname"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	auth, err := services.LoginAuth(
		strings.TrimSpace(credentials.NickName),
		credentials.Password,
	)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	accessToken, err := services.GenerateAccessToken(auth)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error generating access token")
		return
	}

	refreshToken, err := services.GenerateRefreshToken(auth)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error generating refresh token")
		return
	}

	if err := services.StoreRefreshToken(auth.ID, refreshToken); err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error storing refresh token")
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

	info := struct {
		User   string `json:"user"`
		Status bool   `json:"status"`
		Token  string `json:"accessToken"`
	}{
		User:   auth.NickName,
		Status: auth.Status,
		Token:  accessToken,
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Login successful",
		info,
	)
}

// REFRESH
func RefreshAuth(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Refresh token not found")
		return
	}

	accessToken, refreshToken, err := services.RefreshAccessToken(cookie.Value)
	if err != nil {
		http.SetCookie(w, clearRefreshCookie())
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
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

	info := struct {
		Token string `json:"accessToken"`
	}{
		Token: accessToken,
	}

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Token refreshed successfully",
		info,
	)
}

// LOGOUT
func LogoutAuth(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.SetCookie(w, clearRefreshCookie())
		utils.SuccessResponse(
			w,
			http.StatusOK,
			"Session closed successfully",
			nil,
		)
		return
	}

	token, err := services.ValidateRefreshToken(cookie.Value)
	if err != nil || !token.Valid {
		http.SetCookie(w, clearRefreshCookie())
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	if err := services.CheckRefreshToken(int(userID), cookie.Value); err != nil {
		http.SetCookie(w, clearRefreshCookie())
		utils.ErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	if err := services.LogoutAuth(int(userID)); err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Error closing session")
		return
	}

	http.SetCookie(w, clearRefreshCookie())

	utils.SuccessResponse(
		w,
		http.StatusOK,
		"Session closed successfully",
		nil,
	)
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
