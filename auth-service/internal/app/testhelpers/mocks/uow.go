package mocks

import (
	"auth-service/internal/app/abs"
	"context"
)

type MockUnitOfWork struct {
	store abs.UnitOfWorkStore
	err   error
}

func NewMockUnitOfWork(store abs.UnitOfWorkStore) *MockUnitOfWork {
	return &MockUnitOfWork{store: store}
}

func (m *MockUnitOfWork) SetError(err error) {
	m.err = err
}

func (m *MockUnitOfWork) Execute(ctx context.Context, fn func(store abs.UnitOfWorkStore) error) error {
	if m.err != nil {
		return m.err
	}
	if fn == nil {
		return nil
	}
	return fn(m.store)
}

type MockUnitOfWorkStore struct {
	userRepo  abs.UserRepository
	tokenRepo abs.TokenRepository
}

func NewMockUnitOfWorkStore(userRepo abs.UserRepository, tokenRepo abs.TokenRepository) *MockUnitOfWorkStore {
	return &MockUnitOfWorkStore{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (m *MockUnitOfWorkStore) UserRepo() abs.UserRepository {
	return m.userRepo
}

func (m *MockUnitOfWorkStore) TokenRepo() abs.TokenRepository {
	return m.tokenRepo
}
