package sec

import "context"

type (
	Saga[T any] interface {
		Name() string
		ReplyTopic() string
		AddStep() SagaStep[T]
		GetSteps() []SagaStep[T]
	}

	saga[T any] struct {
		name       string
		replyTopic string
		steps      []SagaStep[T]
	}

	SagaContext[T any] struct {
		ID             string
		Data           T
		CurrentStep    int
		IsCompensating bool
		IsComplete     bool
	}

	Orchestrator[T any] interface {
		Start(ctx context.Context, id string, data T) error
		HandleReply(ctx context.Context, reply Reply) error
	}

	orchestrator[T any] struct {
		saga Saga[T]
		// In a real implementation, we'd have a repository and command stream here
		// For now, we'll keep it simple or mock these dependencies
	}

	Reply interface {
		ReplyName() string
		Payload() any
	}
)

func NewSaga[T any](name string, replyTopic string) Saga[T] {
	return &saga[T]{
		name:       name,
		replyTopic: replyTopic,
		steps:      make([]SagaStep[T], 0),
	}
}

func (s *saga[T]) Name() string {
	return s.name
}

func (s *saga[T]) ReplyTopic() string {
	return s.replyTopic
}

func (s *saga[T]) AddStep() SagaStep[T] {
	step := newSagaStep[T]()
	s.steps = append(s.steps, step)
	return step
}

func (s *saga[T]) GetSteps() []SagaStep[T] {
	return s.steps
}

func NewOrchestrator[T any](saga Saga[T]) Orchestrator[T] {
	return &orchestrator[T]{
		saga: saga,
	}
}

func (o *orchestrator[T]) Start(ctx context.Context, id string, data T) error {
	sagaCtx := NewSagaContext(id, data)
	return o.executeNextStep(ctx, sagaCtx)
}

func (o *orchestrator[T]) HandleReply(ctx context.Context, reply Reply) error {
	// Logic to find the saga context and advance it
	return nil
}

func NewSagaContext[T any](id string, data T) *SagaContext[T] {
	return &SagaContext[T]{
		ID:             id,
		Data:           data,
		CurrentStep:    -1, // Start before first step
		IsCompensating: false,
		IsComplete:     false,
	}
}

func (ctx *SagaContext[T]) Advance() {
	if ctx.IsCompensating {
		ctx.CurrentStep-- // Go backward during compensation
	} else {
		ctx.CurrentStep++ // Go forward during normal execution
	}
}

func (ctx *SagaContext[T]) StartCompensation() {
	ctx.IsCompensating = true
}

func (ctx *SagaContext[T]) MarkComplete() {
	ctx.IsComplete = true
}

func (o *orchestrator[T]) executeNextStep(ctx context.Context, sagaCtx *SagaContext[T]) error {
	sagaCtx.Advance()
	if sagaCtx.CurrentStep >= len(o.saga.GetSteps()) {
		sagaCtx.MarkComplete()
		return nil
	}
	if sagaCtx.CurrentStep < 0 {
		// Compensation finished
		return nil
	}

	step := o.saga.GetSteps()[sagaCtx.CurrentStep]
	return step.Execute(sagaCtx)
}
