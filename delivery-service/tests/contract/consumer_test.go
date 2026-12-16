//go:build consumer

package contract

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/stretchr/testify/require"
)

func TestDeliveryGreetingContract(t *testing.T) {
	pactDir, err := filepath.Abs("../../../pacts")
	require.NoError(t, err)

	p, err := consumer.NewV2Pact(consumer.MockHTTPProviderConfig{
		Consumer: "web-client",
		Provider: "delivery-service",
		PactDir:  filepath.ToSlash(pactDir),
	})
	require.NoError(t, err)

	wantBody := "Hello from delivery-service (using shared library)\n"

	err = p.AddInteraction().
		Given("delivery service is running").
		UponReceiving("a GET request for the root path").
		WithRequest("GET", "/").
		WillRespondWith(200, func(b *consumer.V2ResponseBuilder) {
			b.Body("text/plain", []byte(wantBody))
		}).
		ExecuteTest(t, func(cfg consumer.MockServerConfig) error {
			resp, err := http.Get("http://" + cfg.Host + ":" + strconv.Itoa(cfg.Port) + "/")
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return err
			}
			require.Equal(t, http.StatusOK, resp.StatusCode)
			require.Equal(t, wantBody, string(body))
			return nil
		})
	require.NoError(t, err)
}
