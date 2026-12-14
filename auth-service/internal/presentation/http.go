package presentation

import (
	"auth-service/internal/app/services"
	"auth-service/internal/domain"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	AccessTokenCookieName  string = "access_token"
	RefreshTokenCookieName string = "refresh_token"
)

type HTTPHandler struct {
	authService *services.AuthService
}

func NewHTTPHandler(authService *services.AuthService) *HTTPHandler {
	return &HTTPHandler{
		authService: authService,
	}
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", h.RegisterHandler)
	mux.HandleFunc("POST /login", h.LoginHandler)
	mux.HandleFunc("GET /me", h.MeHandler)
	mux.HandleFunc("GET /refresh", h.RefreshTokensHandler)
}

func (h *HTTPHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req services.RegisterRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := Validate(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	resp, err := h.authService.Register(r.Context(), &req)
	if err != nil {
		if errors.Is(err, domain.ErrorUserAlreadyExists) {
			writeError(w, http.StatusConflict, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	h.setCookies(w, resp.AccessToken, resp.RefreshToken)
	err = writeJSON(w, http.StatusCreated, envelope{"user": resp.User}, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
}

func (h *HTTPHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req services.LoginRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := Validate(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	token, err := h.authService.Login(r.Context(), &req)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	h.setCookies(w, token.AccessToken, token.RefreshToken)
	writeJSON(w, http.StatusOK, envelope{"user": token.User}, nil)
}

func (h *HTTPHandler) MeHandler(w http.ResponseWriter, r *http.Request) {
	tokenCookie, err := r.Cookie(AccessTokenCookieName)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrorTokenNotFound)
		return
	}
	if tokenCookie.Value == "" {
		writeError(w, http.StatusUnauthorized, domain.ErrorTokenNotFound)
		return
	}
	user, err := h.authService.Me(r.Context(), tokenCookie.Value)
	if err != nil {
		if errors.Is(err, domain.ErrorUserNotFound) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusUnauthorized, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{"user": user}, nil)

}
func (h *HTTPHandler) RefreshTokensHandler(w http.ResponseWriter, r *http.Request) {
	refreshTokenCookie, err := r.Cookie(RefreshTokenCookieName)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrorTokenNotFound)
		return
	}
	if refreshTokenCookie.Value == "" {
		writeError(w, http.StatusUnauthorized, domain.ErrorTokenNotFound)
		return
	}
	tokens, err := h.authService.RefreshTokens(r.Context(), refreshTokenCookie.Value)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	h.setCookies(w, tokens.AccessToken, tokens.RefreshToken)
	w.WriteHeader(http.StatusOK)
}
func (u *HTTPHandler) setCookies(w http.ResponseWriter, accessToken, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     AccessTokenCookieName,
		Value:    accessToken,
		Expires:  time.Now().Add(1 * time.Hour),
		HttpOnly: true,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // Set to true in production with HTTPS
	})

	http.SetCookie(w, &http.Cookie{
		Name:     RefreshTokenCookieName,
		Value:    refreshToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // Set to true in production with HTTPS
	})
}
