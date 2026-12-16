package place_order

import (
	"fmt"
	"sync"

	"order-service/pkg/config"
	"order-service/pkg/grpc"
	"order-service/pkg/kafka"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type TemporalRuntime struct {
	Client client.Client
	Worker worker.Worker
	mu     sync.Mutex
}

func NewTemporalRuntime(cfg *config.Config, producer *kafka.Producer, grpcClients *grpc.Clients) (*TemporalRuntime, error) {
	if cfg.Workflow.Engine != config.WorkflowEngineTemporal {
		return &TemporalRuntime{}, nil
	}

	temporalClient, err := client.Dial(client.Options{
		HostPort:  cfg.Temporal.Address,
		Namespace: cfg.Temporal.Namespace,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to temporal: %w", err)
	}

	w := worker.New(temporalClient, cfg.Temporal.TaskQueue, worker.Options{})
	w.RegisterWorkflow(PlaceOrderWorkflow)
	w.RegisterActivity(NewActivities(producer, grpcClients))

	return &TemporalRuntime{
		Client: temporalClient,
		Worker: w,
	}, nil
}

func (r *TemporalRuntime) Start() error {
	if r == nil || r.Worker == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Worker.Start()
}

func (r *TemporalRuntime) Stop() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Worker != nil {
		r.Worker.Stop()
	}
	if r.Client != nil {
		r.Client.Close()
	}
}
