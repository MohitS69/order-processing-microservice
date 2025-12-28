package services

import (
	"auth-service/config"
	"auth-service/internal/app/abs"
	"auth-service/internal/app/testhelpers/mocks"
	"auth-service/internal/domain"
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

type AuthServiceTestSuite struct {
	suite.Suite
	ctx           context.Context
	uow           *mocks.MockUnitOfWork
	userRepo      *mocks.MockUserRepository
	tokenRepo     *mocks.MockTokenRepository
	hasherService *mocks.MockHasher
	authService   *AuthService
	tokenService  *mocks.MockTokenService
	config        *config.Config
}

func (s *AuthServiceTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.uow = mocks.NewMockUnitOfWork()
	s.userRepo = &mocks.MockUserRepository{}
	s.tokenRepo = &mocks.MockTokenRepository{}
	s.hasherService = &mocks.MockHasher{}
	s.tokenService = &mocks.MockTokenService{}
	s.config = config.TestConfig()
	s.authService = NewAuthService(s.uow, s.hasherService, s.userRepo, s.tokenRepo, s.tokenService, s.config, zap.NewNop())
}

func (s *AuthServiceTestSuite) TestRegister_Success() {
	req := RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	hashedPassword := "hashed_password"
	accessToken := "access_token"
	refreshToken := "refresh_token"

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return(hashedPassword, nil)

	// Mock UoW Execute
	s.uow.On("Execute", s.ctx, mock.AnythingOfType("func(abs.UnitOfWorkStore) error")).Return(nil).Run(func(args mock.Arguments) {
		fn := args.Get(1).(func(abs.UnitOfWorkStore) error)
		store := mocks.NewMockUnitOfWorkStore(s.userRepo, s.tokenRepo)
		fn(store)
	})

	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), s.config.TOKEN.AccessTokenSecret).Return(accessToken, nil).Once()
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), []byte(s.config.TOKEN.RefreshTokenSecret)).Return(refreshToken, nil).Once()
	s.tokenRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.Token")).Return(nil)

	resp, err := s.authService.Register(s.ctx, &req)

	s.NoError(err)
	s.NotNil(resp)
	s.Equal(req.Username, resp.User.UserName)
	s.Equal(req.Email, resp.User.Email)
	s.Equal(accessToken, resp.AccessToken)
	s.Equal(refreshToken, resp.RefreshToken)

	s.userRepo.AssertExpectations(s.T())
	s.hasherService.AssertExpectations(s.T())
	s.tokenService.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestRegsiter_User_Already_Exists() {
	req := RegisterRequest{
		Email: "existing@example.com",
	}

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(&domain.User{}, nil)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Error(err)
	s.Nil(resp)
	s.Equal(domain.ErrorUserAlreadyExists, err)

	s.userRepo.AssertExpectations(s.T())
}
func (s *AuthServiceTestSuite) TestLoginSuccess() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	user := &domain.User{
		ID:       bson.NewObjectID(),
		UserName: "test",
		Email:    "test@example.com",
		Password: "password123",
	}
	refreshTokenStr := "refreshToken"
	accessTokenStr := "accessToken"
	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(true, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), s.config.TOKEN.AccessTokenSecret).Return(accessTokenStr, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return(refreshTokenStr, nil)

	s.tokenRepo.On("Update", s.ctx, mock.AnythingOfType("*domain.Token")).Return(nil)

	resp, err := s.authService.Login(s.ctx, &req)
	s.NoError(err)
	s.NotNil(resp)
	s.Equal(accessTokenStr, resp.AccessToken)
	s.Equal(refreshTokenStr, resp.RefreshToken)
	s.Equal(user, resp.User)

	s.userRepo.AssertExpectations(s.T())
	s.hasherService.AssertExpectations(s.T())
	s.tokenService.AssertExpectations(s.T())
	s.tokenRepo.AssertExpectations(s.T())
}
func (s *AuthServiceTestSuite) TestLogin_User_Does_Not_Exists() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, domain.ErrorInvalidCredentials)
	resp, err := s.authService.Login(s.ctx, &req)
	s.Error(err)
	s.Nil(resp)
	s.Equal(domain.ErrorInvalidCredentials, err)
	s.userRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_Invalid_Credentials() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	userPass := "test"
	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(&domain.User{Password: userPass}, nil)
	s.hasherService.On("CompareHash", req.Password, userPass).Return(false, nil)
	resp, err := s.authService.Login(s.ctx, &req)
	s.Error(err)
	s.Nil(resp)
	s.Equal(domain.ErrorInvalidCredentials, err)
	s.userRepo.AssertExpectations(s.T())
	s.hasherService.AssertExpectations(s.T())
}
func (s *AuthServiceTestSuite) Test_Me_Success() {
	userID := bson.NewObjectID()
	user := &domain.User{
		ID:       userID,
		UserName: "test",
		Email:    "test@example.com",
		Password: "password123",
	}
	s.tokenService.On("VerifyToken", userID.Hex(), s.config.TOKEN.AccessTokenSecret).Return(userID.Hex(), nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(user, nil)
	resp, err := s.authService.Me(s.ctx, userID.Hex())
	s.NoError(err)
	s.NotNil(resp)
	s.Equal(user, resp)
	s.userRepo.AssertExpectations(s.T())
}
