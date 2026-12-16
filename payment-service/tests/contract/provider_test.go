//go:build provider

package contract

import (
	"fmt"
	"net"
	"path/filepath"
	"testing"

	"payment-service/config"
	"payment-service/handler"
	"shared/proto/payment"

	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestPaymentProviderContract(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	srv := grpc.NewServer()
	payment.RegisterPaymentServiceServer(srv, handler.NewPaymentGrpcHandler(config.JitterConfig{}))
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.GracefulStop)

	port := lis.Addr().(*net.TCPAddr).Port
	pactFile, err := filepath.Abs("../../../pacts/order-service-payment-service.json")
	require.NoError(t, err)

	verifier := provider.NewVerifier()
	err = verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		Transports: []provider.Transport{
			{
				Protocol: "grpc",
				Port:     uint16(port),
			},
		},
		Provider:  "payment-service",
		PactFiles: []string{filepath.ToSlash(pactFile)},
	})
	require.NoError(t, err)
}
