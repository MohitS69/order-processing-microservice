package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"auth-service/config"
	"auth-service/internal/app"
	"auth-service/internal/infra/di"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const testDatabase = "auth_service_test"

type authTestEnv struct {
	server     *httptest.Server
	httpClient *http.Client
}

type userPayload struct {
	Username string `json:"username,omitempty"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	User struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"user"`
}

func TestAuthHTTPEndpoints(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping e2e test in short mode")
	}

	env := newAuthTestEnv(t)

	t.Run("register returns 201 and sets auth cookies", func(t *testing.T) {
		resp, body := env.postJSON(t, "/register", userPayload{
			Username: "alice",
			Email:    "alice@example.com",
			Password: "secret123",
		})
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

		var got authResponse
		require.NoError(t, json.Unmarshal(body, &got))
		require.NotEmpty(t, got.User.ID)
		require.Equal(t, "alice", got.User.Username)
		require.Equal(t, "alice@example.com", got.User.Email)
		require.NotContains(t, string(body), "password")
		require.NotContains(t, string(body), "$2")

		require.NotEmpty(t, cookieValue(resp, "access_token"))
		require.NotEmpty(t, cookieValue(resp, "refresh_token"))
	})

	t.Run("register rejects duplicate email", func(t *testing.T) {
		payload := userPayload{
			Username: "dupuser",
			Email:    "duplicate@example.com",
			Password: "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

		resp, body = env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusConflict, resp.StatusCode, string(body))
	})

	t.Run("register validates input", func(t *testing.T) {
		resp, body := env.postJSON(t, "/register", userPayload{
			Username: "ab",
			Email:    "not-an-email",
			Password: "123",
		})
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(body))
	})

	t.Run("login returns tokens for valid credentials", func(t *testing.T) {
		payload := userPayload{
			Username: "bob",
			Email:    "bob@example.com",
			Password: "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

		resp, body = env.postJSON(t, "/login", payload)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got authResponse
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, payload.Email, got.User.Email)
		require.NotEmpty(t, cookieValue(resp, "access_token"))
		require.NotEmpty(t, cookieValue(resp, "refresh_token"))
	})

	t.Run("login rejects wrong password", func(t *testing.T) {
		payload := userPayload{
			Username: "carol",
			Email:    "carol@example.com",
			Password: "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

		resp, body = env.postJSON(t, "/login", userPayload{
			Email:    payload.Email,
			Password: "wrong-password",
		})
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("login rejects unknown user", func(t *testing.T) {
		resp, body := env.postJSON(t, "/login", userPayload{
			Email:    "missing@example.com",
			Password: "secret123",
		})
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("me returns the authenticated user", func(t *testing.T) {
		payload := userPayload{
			Username: "eve",
			Email:    "eve@example.com",
			Password: "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))

		resp, body = env.get(t, "/me", &http.Cookie{Name: "access_token", Value: cookieValue(resp, "access_token")})
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got authResponse
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, payload.Email, got.User.Email)
	})

	t.Run("me rejects missing and invalid tokens", func(t *testing.T) {
		resp, body := env.get(t, "/me")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))

		resp, body = env.get(t, "/me", &http.Cookie{Name: "access_token", Value: "bad-token"})
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("refresh rotates tokens", func(t *testing.T) {
		payload := userPayload{
			Username: "frank",
			Email:    "frank@example.com",
			Password: "secret123",
		}
		resp, body := env.postJSON(t, "/register", payload)
		require.Equal(t, http.StatusCreated, resp.StatusCode, string(body))
		oldRefresh := cookieValue(resp, "refresh_token")

		resp, body = env.get(t, "/refresh", &http.Cookie{Name: "refresh_token", Value: oldRefresh})
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
		newAccess := cookieValue(resp, "access_token")
		require.NotEmpty(t, newAccess)
		newRefresh := cookieValue(resp, "refresh_token")
		require.NotEmpty(t, newRefresh)

		resp, body = env.get(t, "/me", &http.Cookie{Name: "access_token", Value: newAccess})
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	})

	t.Run("refresh rejects missing and invalid tokens", func(t *testing.T) {
		resp, body := env.get(t, "/refresh")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))

		resp, body = env.get(t, "/refresh", &http.Cookie{Name: "refresh_token", Value: "unknown"})
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})
}

func newAuthTestEnv(t *testing.T) *authTestEnv {
	t.Helper()

	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker is not installed; skipping e2e test")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skipf("docker daemon is not available; skipping e2e test: %v", err)
	}

	ctx := context.Background()
	container := startMongoContainer(t, ctx)
	t.Cleanup(func() {
		require.NoError(t, container.Terminate(context.Background()))
	})

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "27017/tcp")
	require.NoError(t, err)
	uri := fmt.Sprintf("mongodb://%s:%s", host, port.Port())

	initReplicaSet(t, ctx, uri)

	dbURI := fmt.Sprintf("%s/?replicaSet=rs0&directConnection=true", uri)

	cfg := config.TestConfig()
	cfg.DB.MongoURI = dbURI
	cfg.DB.MongoDatabase = testDatabase

	injector := di.SetupDI()
	do.OverrideValue[*config.Config](injector, cfg)

	client := do.MustInvoke[*mongodriver.Client](injector)
	t.Cleanup(func() {
		require.NoError(t, client.Disconnect(context.Background()))
	})

	db := client.Database(testDatabase)
	require.NoError(t, db.Drop(ctx))

	application := app.Setup(injector)
	server := httptest.NewServer(application.Router)
	t.Cleanup(func() {
		server.Close()
		application.Injector.Shutdown()
	})

	return &authTestEnv{
		server:     server,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func startMongoContainer(t *testing.T, ctx context.Context) testcontainers.Container {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker provider is unavailable; skipping e2e test: %v", r)
		}
	}()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mongo:7.0",
			ExposedPorts: []string{"27017/tcp"},
			Cmd:          []string{"mongod", "--replSet", "rs0", "--bind_ip_all"},
			WaitingFor:   wait.ForListeningPort("27017/tcp").WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	require.NoError(t, err)
	return container
}

func initReplicaSet(t *testing.T, ctx context.Context, uri string) {
	t.Helper()

	client, err := mongodriver.Connect(options.Client().ApplyURI(uri + "/?directConnection=true"))
	require.NoError(t, err)
	defer client.Disconnect(ctx)

	cfg := bson.D{
		{Key: "_id", Value: "rs0"},
		{Key: "members", Value: bson.A{
			bson.D{{Key: "_id", Value: 0}, {Key: "host", Value: "localhost:27017"}},
		}},
	}
	err = client.Database("admin").RunCommand(ctx, bson.D{{Key: "replSetInitiate", Value: cfg}}).Err()
	if err != nil {
		var cmdErr mongodriver.CommandError
		if !(errors.As(err, &cmdErr) && cmdErr.Code == 23) {
			require.NoError(t, err)
		}
	}

	require.Eventually(t, func() bool {
		var hello struct {
			IsWritablePrimary bool `bson:"isWritablePrimary"`
		}
		if err := client.Database("admin").RunCommand(ctx, bson.D{{Key: "hello", Value: 1}}).Decode(&hello); err != nil {
			return false
		}
		return hello.IsWritablePrimary
	}, time.Minute, 500*time.Millisecond, "replica set did not elect a primary")
}

func (e *authTestEnv) postJSON(t *testing.T, path string, payload any) (*http.Response, []byte) {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, e.server.URL+path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, data
}

func cookieValue(resp *http.Response, name string) string {
	for _, c := range resp.Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func (e *authTestEnv) get(t *testing.T, path string, cookies ...*http.Cookie) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, e.server.URL+path, nil)
	require.NoError(t, err)
	for _, c := range cookies {
		req.AddCookie(c)
	}

	resp, err := e.httpClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, data
}
