package presentation

import (
	"auth-service/internal/app/services"
	"auth-service/internal/domain"
	"errors"
	"log/slog"
	"net/http"
	"shared/telemetry"
	"time"
)

const (
	AccessTokenCookieName  string = "access_token"
	RefreshTokenCookieName string = "refresh_token"
)

type HTTPHandler struct {
	authService  *services.AuthService
	tokenService *services.JwtTokenService
}

func NewHTTPHandler(authService *services.AuthService, tokenService *services.JwtTokenService) *HTTPHandler {
	return &HTTPHandler{
		authService:  authService,
		tokenService: tokenService,
	}
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /register", telemetry.HTTPMiddleware(http.MethodPost, "/register", http.HandlerFunc(h.RegisterHandler)))
	mux.Handle("POST /login", telemetry.HTTPMiddleware(http.MethodPost, "/login", http.HandlerFunc(h.LoginHandler)))
	mux.Handle("GET /me", telemetry.HTTPMiddleware(http.MethodGet, "/me", http.HandlerFunc(h.MeHandler)))
	mux.Handle("GET /refresh", telemetry.HTTPMiddleware(http.MethodGet, "/refresh", http.HandlerFunc(h.RefreshTokensHandler)))
	mux.HandleFunc("GET /.well-known/jwks.json", h.JWKSHandler)
}

func (h *HTTPHandler) JWKSHandler(w http.ResponseWriter, r *http.Request) {
	data, err := h.tokenService.JWKSJSON()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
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
		slog.ErrorContext(r.Context(), "failed to write response", "error", err)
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
