package mocks

import "github.com/stretchr/testify/mock"

type MockTokenService struct {
	mock.Mock
}

func (m *MockTokenService) GenerateToken(userID string, secret []byte) (string, error) {
	args := m.Called(userID, secret)
	return args.String(0), args.Error(1)
}

func (m *MockTokenService) VerifyToken(token string, secret []byte) (string, error) {
	args := m.Called(token, secret)
	return args.String(0), args.Error(1)
}
