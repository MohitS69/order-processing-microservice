package mocks

import (
	"auth-service/internal/app/abs"
	"context"

	"github.com/stretchr/testify/mock"
)

type MockUnitOfWork struct {
	mock.Mock
}

func NewMockUnitOfWork() *MockUnitOfWork {
	return &MockUnitOfWork{}
}

func (m *MockUnitOfWork) Execute(ctx context.Context, fn func(store abs.UnitOfWorkStore) error) error {
	args := m.Called(ctx, fn)

	if args.Get(0) != nil {
		return args.Error(0)
	}

	if fn != nil {
		// In tests, we usually want to execute the function to test the logic inside it.
		// The mock setup should provide a way to pass a store if needed,
		// but for simple cases we can just call it.
		// However, to be fully flexible, we might want to let the test decide.
		// For now, let's just return nil and let the test use .Run() if they want to execute fn.
	}

	return nil
}

type MockUnitOfWorkStore struct {
	mock.Mock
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
