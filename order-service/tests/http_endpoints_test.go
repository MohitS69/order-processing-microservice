package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"order-service/internal/orders/configurations"
	"order-service/internal/orders/contracts/params"
	getorder "order-service/internal/orders/features/get_order"
	getorderquery "order-service/internal/orders/features/get_order/query"
	getorders "order-service/internal/orders/features/get_orders"
	getordersquery "order-service/internal/orders/features/get_orders/query"
	place_order "order-service/internal/orders/features/place_order"
	place_order_cmd "order-service/internal/orders/features/place_order/command"
	"order-service/internal/orders/models"
	"order-service/internal/orders/repos"
	"order-service/pkg/app"
	authpkg "order-service/pkg/auth"
	"order-service/pkg/config"
	grpcclients "order-service/pkg/grpc"
	"order-service/pkg/kafka"
	"shared/proto/inventory"
	"shared/proto/payment"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/go-playground/validator/v10"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/stretchr/testify/require"
	googleGrpc "google.golang.org/grpc"
)

func TestOrderHTTPEndpoints(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	brokers := startKafka(t)
	hystrix.Flush()

	inv := &fakeInventory{}
	pay := &fakePayment{}
	invAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		inventory.RegisterInventoryServiceServer(s, inv)
	})
	payAddr := startGRPCServer(t, func(s *googleGrpc.Server) {
		payment.RegisterPaymentServiceServer(s, pay)
	})

	cfg := testConfig(brokers, invAddr, payAddr)
	authFixture := newOrderAuthFixture(t)
	cfg.Auth = config.AuthConfig{
		JWKSURL:  authFixture.jwksURL,
		Issuer:   "auth-service",
		CacheTTL: time.Minute,
		Timeout:  time.Second,
	}
	accessToken := authFixture.sign("user-123", "access", time.Now().Add(time.Hour))
	refreshToken := authFixture.sign("user-123", "refresh", time.Now().Add(time.Hour))

	verifier, err := authpkg.NewVerifier(cfg.Auth)
	require.NoError(t, err)
	clients, err := grpcclients.NewClients(cfg)
	require.NoError(t, err)
	producer, err := kafka.NewProducer(cfg.Kafka.Brokers)
	require.NoError(t, err)
	t.Cleanup(producer.Close)

	repo := repos.NewInMemoryOrderRepository()
	seedOrder := &models.Order{
		ID:        "existing-order-id",
		ProductID: "product-existing",
		Quantity:  2,
		Amount:    150,
		Status:    models.OrderStatusCreated,
	}
	require.NoError(t, repo.Save(context.Background(), seedOrder))

	orchestrator := place_order.NewPlaceOrderOrchestrator(producer, clients)
	placeHandler := place_order_cmd.NewPlaceOrderHandler(repo, orchestrator)
	getHandler := getorderquery.NewGetOrderHandler(repo)
	listHandler := getordersquery.NewGetOrdersHandler(repo)

	mediatr.ClearRequestRegistrations()
	require.NoError(t, configurations.ConfigureOrdersMediator(getHandler, listHandler, placeHandler))

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	engine := app.NewGinEngine(logger)
	routeParams := params.OrderRouteParams{
		Logger:     logger,
		Validator:  validator.New(),
		OrderGroup: engine.Group("/", verifier.GinMiddleware()),
	}
	getorder.NewGetOrderEndpoint(routeParams).MapEndpoint()
	getorders.NewGetOrdersEndpoint(routeParams).MapEndpoint()
	place_order.NewPlaceOrderEndpoint(routeParams).MapEndpoint()

	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	doRequest := func(t *testing.T, method, path string, body []byte, token string) (*http.Response, []byte) {
		t.Helper()

		req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(body))
		require.NoError(t, err)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return resp, data
	}

	t.Run("GET /health returns healthy", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/health", nil, "")
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got struct {
			Status string `json:"status"`
			Time   string `json:"time"`
		}
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, "healthy", got.Status)
		require.NotEmpty(t, got.Time)
	})

	t.Run("protected endpoints reject missing token", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/", nil, "")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))

		resp, body = doRequest(t, http.MethodPost, "/", []byte(`{}`), "")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("protected endpoints reject invalid token", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/", nil, "not-a-token")
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("protected endpoints reject refresh token", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/", nil, refreshToken)
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, string(body))
	})

	t.Run("GET / returns all orders", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/", nil, accessToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got struct {
			Orders []models.Order `json:"orders"`
		}
		require.NoError(t, json.Unmarshal(body, &got))
		require.Len(t, got.Orders, 1)
		require.Equal(t, seedOrder.ID, got.Orders[0].ID)
		require.Equal(t, seedOrder.ProductID, got.Orders[0].ProductID)
	})

	t.Run("GET /:order_id returns the order", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/"+seedOrder.ID, nil, accessToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got models.Order
		require.NoError(t, json.Unmarshal(body, &got))
		require.Equal(t, seedOrder.ID, got.ID)
		require.Equal(t, seedOrder.ProductID, got.ProductID)
	})

	t.Run("GET /:order_id returns 404 for unknown order", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodGet, "/missing-order-id", nil, accessToken)
		require.Equal(t, http.StatusNotFound, resp.StatusCode, string(body))
	})

	t.Run("POST / places an order", func(t *testing.T) {
		payload := []byte(`{"product_id":"product-new","quantity":3,"amount":750}`)
		resp, body := doRequest(t, http.MethodPost, "/", payload, accessToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var got struct {
			OrderID string `json:"order_id"`
		}
		require.NoError(t, json.Unmarshal(body, &got))
		require.NotEmpty(t, got.OrderID)

		reserveCalls, _, _ := inv.calls()
		chargeCalls, _, _ := pay.calls()
		require.Equal(t, 1, reserveCalls)
		require.Equal(t, 1, chargeCalls)

		resp, body = doRequest(t, http.MethodGet, "/"+got.OrderID, nil, accessToken)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
		var saved models.Order
		require.NoError(t, json.Unmarshal(body, &saved))
		require.Equal(t, got.OrderID, saved.ID)
		require.Equal(t, "product-new", saved.ProductID)
	})

	t.Run("POST / rejects malformed JSON", func(t *testing.T) {
		resp, body := doRequest(t, http.MethodPost, "/", []byte("{bad"), accessToken)
		require.Equal(t, http.StatusBadRequest, resp.StatusCode, string(body))
	})
}
