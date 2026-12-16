package sec

import (
	"context"
	"fmt"
)

type (
	Saga[T any] interface {
		Name() string
		ReplyTopic() string
		AddStep() SagaStep[T]
		GetSteps() []SagaStep[T]
		SetFailureCompensation(fn FailureFunc[T])
		HandleFailure(ctx context.Context, data T, err error) error
	}

	FailureFunc[T any] func(ctx context.Context, data T, err error) error

	saga[T any] struct {
		name                string
		replyTopic          string
		steps               []SagaStep[T]
		failureCompensation FailureFunc[T]
	}

	SagaContext[T any] struct {
		ID             string
		Data           T
		CurrentStep    int
		IsCompensating bool
		IsComplete     bool
		FailureError   error
	}

	Orchestrator[T any] interface {
		Start(ctx context.Context, id string, data T) error
		HandleReply(ctx context.Context, reply Reply) error
	}

	orchestrator[T any] struct {
		saga Saga[T]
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

func (s *saga[T]) SetFailureCompensation(fn FailureFunc[T]) {
	s.failureCompensation = fn
}

func (s *saga[T]) HandleFailure(ctx context.Context, data T, err error) error {
	if s.failureCompensation == nil {
		return nil
	}
	return s.failureCompensation(ctx, data, err)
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
	return nil
}

func NewSagaContext[T any](id string, data T) *SagaContext[T] {
	return &SagaContext[T]{
		ID:             id,
		Data:           data,
		CurrentStep:    -1,
		IsCompensating: false,
		IsComplete:     false,
	}
}

func (ctx *SagaContext[T]) Advance() {
	if ctx.IsCompensating {
		ctx.CurrentStep--
	} else {
		ctx.CurrentStep++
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
		if sagaCtx.FailureError != nil {
			if err := o.saga.HandleFailure(ctx, sagaCtx.Data, sagaCtx.FailureError); err != nil {
				return fmt.Errorf("%w (failure compensation failed: %v)", sagaCtx.FailureError, err)
			}
		}
		return sagaCtx.FailureError
	}

	step := o.saga.GetSteps()[sagaCtx.CurrentStep]

	err := step.Execute(ctx, sagaCtx)
	if err != nil {
		if !sagaCtx.IsCompensating {
			sagaCtx.FailureError = fmt.Errorf("saga failed at step %d (%s): %w",
				sagaCtx.CurrentStep, step.GetName(), err)
			sagaCtx.StartCompensation()
			return o.executeNextStep(ctx, sagaCtx)
		}
		return o.executeNextStep(ctx, sagaCtx)
	}

	if sagaCtx.IsCompensating {
		return o.executeNextStep(ctx, sagaCtx)
	}

	return o.executeNextStep(ctx, sagaCtx)
}
