package place_order

import (
	"order-service/internal/orders/features/place_order/dtos"
	"order-service/internal/shared/sec"
	"order-service/pkg/config"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"
)

// NewPlaceOrderOrchestrator creates an orchestrator with the in-process saga.
func NewPlaceOrderOrchestrator(
	producer *kafka.Producer,
	grpcClients *grpc.Clients,
) sec.Orchestrator[*dtos.PlaceOrderSagaData] {
	saga := NewPlaceOrderSaga(producer, grpcClients)
	return sec.NewOrchestrator(saga)
}

func NewOrchestrator(
	cfg *config.Config,
	producer *kafka.Producer,
	grpcClients *grpc.Clients,
	temporalRuntime *TemporalRuntime,
) sec.Orchestrator[*dtos.PlaceOrderSagaData] {
	if cfg.Workflow.Engine == config.WorkflowEngineTemporal {
		var temporalClient = temporalRuntime.Client
		return NewTemporalOrchestrator(temporalClient, cfg.Temporal.TaskQueue)
	}
	return NewPlaceOrderOrchestrator(producer, grpcClients)
}
