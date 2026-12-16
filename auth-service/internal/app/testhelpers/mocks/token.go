package mocks

import "github.com/stretchr/testify/mock"

type MockTokenService struct {
	mock.Mock
}

func (m *MockTokenService) GenerateToken(userID string, tokenType string) (string, error) {
	args := m.Called(userID, tokenType)
	return args.String(0), args.Error(1)
}

func (m *MockTokenService) VerifyToken(token string, tokenType string) (string, error) {
	args := m.Called(token, tokenType)
	return args.String(0), args.Error(1)
}
