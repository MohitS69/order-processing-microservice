//go:build consumer

package contract

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"order-service/pkg/config"
	grpcclients "order-service/pkg/grpc"
	"shared/proto/inventory"
	"shared/proto/payment"

	message "github.com/pact-foundation/pact-go/v2/message/v4"
	"github.com/stretchr/testify/require"
)

func newConsumerPact(t *testing.T, provider string) *message.SynchronousPact {
	t.Helper()

	pactDir, err := filepath.Abs("../../../pacts")
	require.NoError(t, err)

	p, err := message.NewSynchronousPact(message.Config{
		Consumer: "order-service",
		Provider: provider,
		PactDir:  filepath.ToSlash(pactDir),
	})
	require.NoError(t, err)
	return p
}

func protoPath(t *testing.T, name string) string {
	t.Helper()

	path, err := filepath.Abs("../../../shared/proto/" + name)
	require.NoError(t, err)
	return filepath.ToSlash(path)
}

func newClientsForPort(port int) (*grpcclients.Clients, error) {
	cfg := config.TestConfig()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	cfg.GRPC.InventoryService = addr
	cfg.GRPC.PaymentService = addr
	return grpcclients.NewClients(cfg)
}

func TestInventoryReserveContract(t *testing.T) {
	p := newConsumerPact(t, "inventory-service")
	interaction := fmt.Sprintf(`{
		"pact:proto": %q,
		"pact:proto-service": "InventoryService/ReserveInventory",
		"pact:content-type": "application/protobuf",
		"request": {
			"order_id": "matching(type, 'order-123')",
			"product_id": "matching(type, 'product-123')",
			"quantity": "matching(number, 2)"
		},
		"response": {
			"inventory_id": "matching(type, 'inv-123')"
		}
	}`, protoPath(t, "inventory/inventory.proto"))

	err := p.AddSynchronousMessage("Reserve inventory for an order").
		Given("inventory is available for the product").
		UsingPlugin(message.PluginConfig{Plugin: "protobuf", Version: "0.5.4"}).
		WithContents(interaction, "application/protobuf").
		StartTransport("grpc", "127.0.0.1", nil).
		ExecuteTest(t, func(tc message.TransportConfig, _ message.SynchronousMessage) error {
			clients, err := newClientsForPort(tc.Port)
			if err != nil {
				return err
			}
			_, err = clients.Inventory.ReserveInventory(context.Background(), &inventory.ReserveInventoryRequest{
				OrderId:   "order-123",
				ProductId: "product-123",
				Quantity:  2,
			})
			return err
		})
	require.NoError(t, err)
}

func TestInventoryReleaseContract(t *testing.T) {
	p := newConsumerPact(t, "inventory-service")
	interaction := fmt.Sprintf(`{
		"pact:proto": %q,
		"pact:proto-service": "InventoryService/ReleaseInventory",
		"pact:content-type": "application/protobuf",
		"request": {
			"inventory_id": "matching(type, 'inv-123')"
		},
		"response": {
			"inventory_id": "matching(type, 'inv-123')"
		}
	}`, protoPath(t, "inventory/inventory.proto"))

	err := p.AddSynchronousMessage("Release a reserved inventory item").
		Given("inventory reservation exists").
		UsingPlugin(message.PluginConfig{Plugin: "protobuf", Version: "0.5.4"}).
		WithContents(interaction, "application/protobuf").
		StartTransport("grpc", "127.0.0.1", nil).
		ExecuteTest(t, func(tc message.TransportConfig, _ message.SynchronousMessage) error {
			clients, err := newClientsForPort(tc.Port)
			if err != nil {
				return err
			}
			_, err = clients.Inventory.ReleaseInventory(context.Background(), &inventory.ReleaseInventoryRequest{
				InventoryId: "inv-123",
			})
			return err
		})
	require.NoError(t, err)
}

func TestPaymentChargeContract(t *testing.T) {
	p := newConsumerPact(t, "payment-service")
	interaction := fmt.Sprintf(`{
		"pact:proto": %q,
		"pact:proto-service": "PaymentService/ChargePayment",
		"pact:content-type": "application/protobuf",
		"request": {
			"order_id": "matching(type, 'order-123')",
			"amount": "matching(number, 500)"
		},
		"response": {
			"payment_id": "matching(type, 'pay-123')"
		}
	}`, protoPath(t, "payment/payment.proto"))

	err := p.AddSynchronousMessage("Charge payment for an order").
		Given("payment processing is available").
		UsingPlugin(message.PluginConfig{Plugin: "protobuf", Version: "0.5.4"}).
		WithContents(interaction, "application/protobuf").
		StartTransport("grpc", "127.0.0.1", nil).
		ExecuteTest(t, func(tc message.TransportConfig, _ message.SynchronousMessage) error {
			clients, err := newClientsForPort(tc.Port)
			if err != nil {
				return err
			}
			_, err = clients.Payment.ChargePayment(context.Background(), &payment.ChargePaymentRequest{
				OrderId: "order-123",
				Amount:  500,
			})
			return err
		})
	require.NoError(t, err)
}

func TestPaymentRefundContract(t *testing.T) {
	p := newConsumerPact(t, "payment-service")
	interaction := fmt.Sprintf(`{
		"pact:proto": %q,
		"pact:proto-service": "PaymentService/RefundPayment",
		"pact:content-type": "application/protobuf",
		"request": {
			"payment_id": "matching(type, 'pay-123')"
		},
		"response": {
			"payment_id": "matching(type, 'pay-123')"
		}
	}`, protoPath(t, "payment/payment.proto"))

	err := p.AddSynchronousMessage("Refund a payment").
		Given("payment exists").
		UsingPlugin(message.PluginConfig{Plugin: "protobuf", Version: "0.5.4"}).
		WithContents(interaction, "application/protobuf").
		StartTransport("grpc", "127.0.0.1", nil).
		ExecuteTest(t, func(tc message.TransportConfig, _ message.SynchronousMessage) error {
			clients, err := newClientsForPort(tc.Port)
			if err != nil {
				return err
			}
			_, err = clients.Payment.RefundPayment(context.Background(), &payment.RefundPaymentRequest{
				PaymentId: "pay-123",
			})
			return err
		})
	require.NoError(t, err)
}
