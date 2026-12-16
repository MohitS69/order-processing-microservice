package sec

import (
	"context"
	"fmt"
)

type ActionFunc[T any] func(ctx context.Context, data T) error
type CompensationFunc[T any] func(ctx context.Context, data T) error
type ReplyFunc[T any] func(data T, reply Reply) error

type (
	SagaStep[T any] interface {
		SetName(name string) SagaStep[T]
		Action(fn ActionFunc[T]) SagaStep[T]
		Compensation(fn CompensationFunc[T]) SagaStep[T]
		OnActionReply(replyName string, fn ReplyFunc[T]) SagaStep[T]
		Execute(ctx context.Context, sagaCtx *SagaContext[T]) error
		GetName() string
		HasAction() bool
		HasCompensation() bool
		GetReplyHandler(replyName string) (ReplyFunc[T], bool)
	}

	sagaStep[T any] struct {
		name          string
		action        ActionFunc[T]
		compensation  CompensationFunc[T]
		replyHandlers map[string]ReplyFunc[T]
	}
)

func newSagaStep[T any]() SagaStep[T] {
	return &sagaStep[T]{
		name:          "Unnamed Step",
		replyHandlers: make(map[string]ReplyFunc[T]),
	}
}

func (s *sagaStep[T]) SetName(name string) SagaStep[T] {
	s.name = name
	return s
}

func (s *sagaStep[T]) Action(fn ActionFunc[T]) SagaStep[T] {
	s.action = fn
	return s
}

func (s *sagaStep[T]) Compensation(fn CompensationFunc[T]) SagaStep[T] {
	s.compensation = fn
	return s
}

func (s *sagaStep[T]) OnActionReply(replyName string, fn ReplyFunc[T]) SagaStep[T] {
	s.replyHandlers[replyName] = fn
	return s
}

func (s *sagaStep[T]) Execute(ctx context.Context, sagaCtx *SagaContext[T]) error {
	if sagaCtx.IsCompensating {
		if s.compensation != nil {
			return s.compensation(ctx, sagaCtx.Data)
		}
		return nil
	}

	if s.action != nil {
		return s.action(ctx, sagaCtx.Data)
	}
	return nil
}

func (s *sagaStep[T]) GetName() string {
	return s.name
}

func (s *sagaStep[T]) HasAction() bool {
	return s.action != nil
}

func (s *sagaStep[T]) HasCompensation() bool {
	return s.compensation != nil
}

func (s *sagaStep[T]) GetReplyHandler(replyName string) (ReplyFunc[T], bool) {
	handler, ok := s.replyHandlers[replyName]
	return handler, ok
}

type StepResult struct {
	StepName string
	Success  bool
	Error    error
}

func (r StepResult) String() string {
	if r.Success {
		return fmt.Sprintf("✓ %s: SUCCESS", r.StepName)
	}
	return fmt.Sprintf("✗ %s: FAILED - %v", r.StepName, r.Error)
}
