//go:build provider

package contract

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	"delivery-service/handler"

	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/stretchr/testify/require"
)

func TestDeliveryProviderContract(t *testing.T) {
	server := httptest.NewServer(handler.NewHTTPHandler("delivery-service"))
	t.Cleanup(server.Close)

	pactFile, err := filepath.Abs("../../../pacts/web-client-delivery-service.json")
	require.NoError(t, err)

	verifier := provider.NewVerifier()
	err = verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: server.URL,
		Provider:        "delivery-service",
		PactFiles:       []string{filepath.ToSlash(pactFile)},
	})
	require.NoError(t, err)
}
