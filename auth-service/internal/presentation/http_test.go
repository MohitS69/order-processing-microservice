package presentation_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"auth-service/config"
	"auth-service/internal/app"
	"auth-service/internal/app/abs"
	"auth-service/internal/app/services"
	"auth-service/internal/domain"
	"auth-service/internal/infra/di"
	"auth-service/internal/presentation"

	"github.com/samber/do/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type testStore struct {
	mu     sync.Mutex
	users  map[bson.ObjectID]*domain.User
	tokens map[string]*domain.Token
}

func newTestStore() *testStore {
	return &testStore{
		users:  make(map[bson.ObjectID]*domain.User),
		tokens: make(map[string]*domain.Token),
	}
}

type testUOW struct{ store *testStore }

type testUOWStore struct{ store *testStore }

func (s testUOWStore) UserRepo() abs.UserRepository   { return testUserRepo{s.store} }
func (s testUOWStore) TokenRepo() abs.TokenRepository { return testTokenRepo{s.store} }

func (u testUOW) Execute(ctx context.Context, fn func(store abs.UnitOfWorkStore) error) error {
	return fn(testUOWStore{u.store})
}

type testUserRepo struct{ store *testStore }

func (r testUserRepo) Create(ctx context.Context, user *domain.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.users[user.ID] = user
	return nil
}

func (r testUserRepo) FindByID(ctx context.Context, id bson.ObjectID) (*domain.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	user, ok := r.store.users[id]
	if !ok {
		return nil, domain.ErrorUserNotFound
	}
	return user, nil
}

func (r testUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for _, user := range r.store.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, domain.ErrorUserNotFound
}

func (r testUserRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for _, user := range r.store.users {
		if user.UserName == username {
			return user, nil
		}
	}
	return nil, domain.ErrorUserNotFound
}

func (r testUserRepo) Update(ctx context.Context, user *domain.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.users[user.ID] = user
	return nil
}

func (r testUserRepo) Delete(ctx context.Context, id bson.ObjectID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	delete(r.store.users, id)
	return nil
}

type testTokenRepo struct{ store *testStore }

func (r testTokenRepo) Create(ctx context.Context, token *domain.Token) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.tokens[token.Token] = token
	return nil
}

func (r testTokenRepo) FindByToken(ctx context.Context, token string) (*domain.Token, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	t, ok := r.store.tokens[token]
	if !ok {
		return nil, domain.ErrorTokenNotFound
	}
	return t, nil
}

func (r testTokenRepo) DeleteByUserID(ctx context.Context, userID string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for key, token := range r.store.tokens {
		if token.UserID == userID {
			delete(r.store.tokens, key)
		}
	}
	return nil
}

func (r testTokenRepo) Update(ctx context.Context, token *domain.Token) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for key, existing := range r.store.tokens {
		if existing.UserID == token.UserID {
			delete(r.store.tokens, key)
		}
	}
	r.store.tokens[token.Token] = token
	return nil
}

type testEnv struct {
	server *httptest.Server
	store  *testStore
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()

	store := newTestStore()
	cfg := config.TestConfig()
	injector := di.SetupDI()
	do.OverrideValue[*config.Config](injector, cfg)
	do.OverrideValue[abs.UserRepository](injector, testUserRepo{store})
	do.OverrideValue[abs.TokenRepository](injector, testTokenRepo{store})
	do.OverrideValue[abs.UnitOfWork](injector, testUOW{store})

	application := app.Setup(injector)
	server := httptest.NewServer(application.Router)
	t.Cleanup(func() {
		server.Close()
		application.Injector.Shutdown()
	})

	return &testEnv{server: server, store: store}
}

func (e *testEnv) request(t *testing.T, method, path string, body []byte, cookies ...*http.Cookie) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(method, e.server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}
	return resp, buf.Bytes()
}

func (e *testEnv) postJSON(t *testing.T, path string, payload any) (*http.Response, []byte) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return e.request(t, http.MethodPost, path, body)
}

type authResponse struct {
	User struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

func cookieNamed(resp *http.Response, name string) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestHTTPHandler_Register(t *testing.T) {
	env := newTestEnv(t)

	t.Run("registers a new user and sets cookies", func(t *testing.T) {
		resp, body := env.postJSON(t, "/register", map[string]string{
			"username": "alice",
			"email":    "alice@example.com",
			"password": "secret123",
		})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusCreated, body)
		}

		var got authResponse
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if got.User.ID == "" || got.User.Username != "alice" || got.User.Email != "alice@example.com" {
			t.Errorf("unexpected user: %+v", got.User)
		}
		if bytes.Contains(body, []byte("password")) || bytes.Contains(body, []byte("$2")) {
			t.Errorf("response leaked password: %s", body)
		}

		access := cookieNamed(resp, presentation.AccessTokenCookieName)
		refresh := cookieNamed(resp, presentation.RefreshTokenCookieName)
		if access == nil || access.Value == "" {
			t.Fatal("expected access_token cookie")
		}
		if refresh == nil || refresh.Value == "" {
			t.Fatal("expected refresh_token cookie")
		}
		if !access.HttpOnly || !refresh.HttpOnly {
			t.Error("expected auth cookies to be HttpOnly")
		}
	})

	t.Run("rejects duplicate email", func(t *testing.T) {
		payload := map[string]string{
			"username": "dupuser",
			"email":    "duplicate@example.com",
			"password": "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("first register got status: %d; body: %s", resp.StatusCode, body)
		}

		resp, body = env.postJSON(t, "/register", payload)
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusConflict, body)
		}
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		resp, body := env.postJSON(t, "/register", map[string]string{
			"username": "ab",
			"email":    "not-an-email",
			"password": "123",
		})
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusBadRequest, body)
		}
	})

	t.Run("rejects malformed JSON", func(t *testing.T) {
		resp, body := env.request(t, http.MethodPost, "/register", []byte("{bad"))
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusBadRequest, body)
		}
	})
}

func TestHTTPHandler_Login(t *testing.T) {
	env := newTestEnv(t)
	user := map[string]string{
		"username": "bob",
		"email":    "bob@example.com",
		"password": "secret123",
	}
	resp, body := env.postJSON(t, "/register", user)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register got status: %d; body: %s", resp.StatusCode, body)
	}

	t.Run("returns tokens for valid credentials", func(t *testing.T) {
		resp, body := env.postJSON(t, "/login", map[string]string{
			"email":    user["email"],
			"password": user["password"],
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusOK, body)
		}

		var got authResponse
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if got.User.Email != user["email"] {
			t.Errorf("got email: %q, want: %q", got.User.Email, user["email"])
		}
		if cookieNamed(resp, presentation.AccessTokenCookieName) == nil {
			t.Error("expected access_token cookie")
		}
		if cookieNamed(resp, presentation.RefreshTokenCookieName) == nil {
			t.Error("expected refresh_token cookie")
		}
	})

	t.Run("rejects wrong password", func(t *testing.T) {
		resp, body := env.postJSON(t, "/login", map[string]string{
			"email":    user["email"],
			"password": "wrong-password",
		})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})

	t.Run("rejects unknown user", func(t *testing.T) {
		resp, body := env.postJSON(t, "/login", map[string]string{
			"email":    "missing@example.com",
			"password": "secret123",
		})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		resp, body := env.postJSON(t, "/login", map[string]string{
			"email":    "not-an-email",
			"password": "123",
		})
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusBadRequest, body)
		}
	})
}

func TestHTTPHandler_Me(t *testing.T) {
	env := newTestEnv(t)

	resp, body := env.postJSON(t, "/register", map[string]string{
		"username": "carol",
		"email":    "carol@example.com",
		"password": "secret123",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register got status: %d; body: %s", resp.StatusCode, body)
	}
	access := cookieNamed(resp, presentation.AccessTokenCookieName)

	t.Run("returns current user", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/me", nil, access)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusOK, body)
		}
		var got authResponse
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		if got.User.Email != "carol@example.com" {
			t.Errorf("got email: %q, want: %q", got.User.Email, "carol@example.com")
		}
	})

	t.Run("rejects missing cookie", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/me", nil)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})

	t.Run("rejects invalid token", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/me", nil, &http.Cookie{Name: presentation.AccessTokenCookieName, Value: "bad-token"})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})

	t.Run("returns not found when user is deleted", func(t *testing.T) {
		env.store.mu.Lock()
		env.store.users = make(map[bson.ObjectID]*domain.User)
		env.store.mu.Unlock()

		resp, body := env.request(t, http.MethodGet, "/me", nil, access)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusNotFound, body)
		}
	})
}

func TestHTTPHandler_Refresh(t *testing.T) {
	env := newTestEnv(t)

	resp, body := env.postJSON(t, "/register", map[string]string{
		"username": "dave",
		"email":    "dave@example.com",
		"password": "secret123",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register got status: %d; body: %s", resp.StatusCode, body)
	}
	refresh := cookieNamed(resp, presentation.RefreshTokenCookieName)

	t.Run("rotates tokens", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/refresh", nil, refresh)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusOK, body)
		}
		newAccess := cookieNamed(resp, presentation.AccessTokenCookieName)
		newRefresh := cookieNamed(resp, presentation.RefreshTokenCookieName)
		if newAccess == nil || newAccess.Value == "" {
			t.Fatal("expected new access_token cookie")
		}
		if newRefresh == nil || newRefresh.Value == "" {
			t.Fatal("expected new refresh_token cookie")
		}
		cfg := config.TestConfig()
		tokenSvc, err := services.NewTokenService(cfg.SerivceName, cfg.TOKEN.AccessTokenSecret)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tokenSvc.VerifyToken(newAccess.Value, services.TokenTypeAccess); err != nil {
			t.Errorf("expected valid new access token: %v", err)
		}
		if _, err := tokenSvc.VerifyToken(newRefresh.Value, services.TokenTypeRefresh); err != nil {
			t.Errorf("expected valid new refresh token: %v", err)
		}
	})

	t.Run("rejects missing cookie", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/refresh", nil)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})

	t.Run("rejects unknown refresh token", func(t *testing.T) {
		resp, body := env.request(t, http.MethodGet, "/refresh", nil, &http.Cookie{Name: presentation.RefreshTokenCookieName, Value: "unknown"})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got status: %d, want: %d; body: %s", resp.StatusCode, http.StatusUnauthorized, body)
		}
	})
}

func TestHTTPHandler_JWKS(t *testing.T) {
	env := newTestEnv(t)

	resp, err := http.Get(env.server.URL + "/.well-known/jwks.json")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("got status: %d, want: %d", resp.StatusCode, http.StatusOK)
	}

	var body struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Alg string `json:"alg"`
			Use string `json:"use"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Keys) != 1 {
		t.Fatalf("got %d keys, want 1", len(body.Keys))
	}
	if body.Keys[0].Kty != "RSA" || body.Keys[0].Kid == "" || body.Keys[0].Alg != "RS256" || body.Keys[0].Use != "sig" {
		t.Errorf("unexpected JWK: %+v", body.Keys[0])
	}
}
