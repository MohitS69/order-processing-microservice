package place_order

import (
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"
)

// NewPlaceOrderOrchestrator creates an orchestrator with the saga
func NewPlaceOrderOrchestrator(
	producer *kafka.Producer,
	grpcClients *grpc.Clients,
) sec.Orchestrator[*dtos.PlaceOrderSagaData] {
	// Create the saga with all its dependencies
	saga := NewPlaceOrderSaga(producer, grpcClients)

	// Create and return the orchestrator
	return sec.NewOrchestrator(saga)
}
