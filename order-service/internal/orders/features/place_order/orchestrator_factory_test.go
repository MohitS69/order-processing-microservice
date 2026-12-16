package place_order

import (
	"testing"

	"order-service/pkg/config"

	"github.com/stretchr/testify/require"
)

func TestNewOrchestratorSelectsEngine(t *testing.T) {
	cfg := config.TestConfig()

	cfg.Workflow.Engine = config.WorkflowEngineTemporal
	temporalOrchestrator := NewOrchestrator(cfg, nil, nil, &TemporalRuntime{})
	require.IsType(t, &TemporalOrchestrator{}, temporalOrchestrator)

	cfg.Workflow.Engine = config.WorkflowEngineSaga
	sagaOrchestrator := NewOrchestrator(cfg, nil, nil, &TemporalRuntime{})
	require.NotNil(t, sagaOrchestrator)
	_, isTemporal := sagaOrchestrator.(*TemporalOrchestrator)
	require.False(t, isTemporal)
}
