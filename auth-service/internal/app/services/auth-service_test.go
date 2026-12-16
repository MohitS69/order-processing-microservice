package services

import (
	"auth-service/config"
	"auth-service/internal/app/testhelpers/mocks"
	"auth-service/internal/domain"
	"context"
	"errors"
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
	s.userRepo = &mocks.MockUserRepository{}
	s.tokenRepo = &mocks.MockTokenRepository{}
	s.hasherService = &mocks.MockHasher{}
	s.tokenService = &mocks.MockTokenService{}
	s.uow = mocks.NewMockUnitOfWork(mocks.NewMockUnitOfWorkStore(s.userRepo, s.tokenRepo))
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
	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), s.config.TOKEN.AccessTokenSecret).Return(accessToken, nil).Once()
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), []byte(s.config.TOKEN.RefreshTokenSecret)).Return(refreshToken, nil).Once()
	s.tokenRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.Token")).Return(nil)

	resp, err := s.authService.Register(s.ctx, &req)

	s.NoError(err)
	s.NotNil(resp)
	s.Equal(req.Username, resp.User.UserName)
	s.Equal(req.Email, resp.User.Email)
	s.Equal(hashedPassword, resp.User.Password)
	s.Equal(accessToken, resp.AccessToken)
	s.Equal(refreshToken, resp.RefreshToken)

	s.userRepo.AssertExpectations(s.T())
	s.hasherService.AssertExpectations(s.T())
	s.tokenService.AssertExpectations(s.T())
	s.tokenRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestRegister_User_Already_Exists() {
	req := RegisterRequest{
		Email: "existing@example.com",
	}

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(&domain.User{}, nil)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Error(err)
	s.Nil(resp)
	s.Equal(domain.ErrorUserAlreadyExists, err)

	s.userRepo.AssertExpectations(s.T())
	s.hasherService.AssertNotCalled(s.T(), "GenerateHash", mock.Anything)
	s.userRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_RollsBack_When_Token_Create_Fails() {
	req := RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}
	dbErr := errors.New("token insert failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("hashed", nil)
	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), s.config.TOKEN.AccessTokenSecret).Return("access", nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("refresh", nil)
	s.tokenRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.Token")).Return(dbErr)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(dbErr, err)
	s.tokenRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_Success() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	user := &domain.User{
		ID:       bson.NewObjectID(),
		UserName: "test",
		Email:    "test@example.com",
		Password: "hashed",
	}
	refreshTokenStr := "refreshToken"
	accessTokenStr := "accessToken"

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(true, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), s.config.TOKEN.AccessTokenSecret).Return(accessTokenStr, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return(refreshTokenStr, nil)
	s.tokenRepo.On("Update", s.ctx, mock.MatchedBy(func(t *domain.Token) bool {
		return t.UserID == user.ID.Hex() && t.Token == refreshTokenStr
	})).Return(nil)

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

func (s *AuthServiceTestSuite) TestLogin_User_Does_Not_Exist() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, domain.ErrorUserNotFound)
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

func (s *AuthServiceTestSuite) TestLogin_Fails_When_Token_Persist_Fails() {
	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	dbErr := errors.New("update failed")
	user := &domain.User{ID: bson.NewObjectID(), Password: "hashed"}

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(true, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("access", nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("refresh", nil)
	s.tokenRepo.On("Update", s.ctx, mock.AnythingOfType("*domain.Token")).Return(dbErr)

	resp, err := s.authService.Login(s.ctx, &req)
	s.Nil(resp)
	s.Equal(dbErr, err)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Success() {
	refreshToken := "valid-refresh"
	userID := bson.NewObjectID()
	user := &domain.User{ID: userID}

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return(userID.Hex(), nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(&domain.Token{Token: refreshToken, UserID: userID.Hex()}, nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(user, nil)
	s.tokenService.On("GenerateToken", userID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("new-access", nil)
	s.tokenService.On("GenerateToken", userID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("new-refresh", nil)
	s.tokenRepo.On("Update", s.ctx, mock.MatchedBy(func(t *domain.Token) bool {
		return t.UserID == userID.Hex() && t.Token == "new-refresh"
	})).Return(nil)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)
	s.NoError(err)
	s.NotNil(tokens)
	s.Equal("new-access", tokens.AccessToken)
	s.Equal("new-refresh", tokens.RefreshToken)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Empty_Token() {
	tokens, err := s.authService.RefreshTokens(s.ctx, "")
	s.Nil(tokens)
	s.Equal(domain.ErrorTokenNotFound, err)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Token_Not_Stored() {
	refreshToken := "unknown-refresh"
	userID := bson.NewObjectID()

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return(userID.Hex(), nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(nil, domain.ErrorTokenNotFound)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)
	s.Nil(tokens)
	s.Equal(domain.ErrorTokenNotFound, err)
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

func (s *AuthServiceTestSuite) Test_Me_Invalid_Token() {
	s.tokenService.On("VerifyToken", "bad-token", s.config.TOKEN.AccessTokenSecret).Return("", errors.New("invalid token"))
	resp, err := s.authService.Me(s.ctx, "bad-token")
	s.Error(err)
	s.Nil(resp)
	s.userRepo.AssertNotCalled(s.T(), "FindByID", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_Hasher_Error() {
	req := RegisterRequest{Username: "testuser", Email: "test@example.com", Password: "password123"}
	hasherErr := errors.New("hash failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("", hasherErr)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(hasherErr, err)
	s.userRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
	s.tokenRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_User_Create_Error() {
	req := RegisterRequest{Username: "testuser", Email: "test@example.com", Password: "password123"}
	createErr := errors.New("user create failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("hashed", nil)
	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(createErr)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(createErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_Uow_Error() {
	req := RegisterRequest{Username: "testuser", Email: "test@example.com", Password: "password123"}
	uowErr := errors.New("transaction failed")

	s.uow.SetError(uowErr)
	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("hashed", nil)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(uowErr, err)
	s.userRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
	s.tokenRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_Access_Token_Error() {
	req := RegisterRequest{Username: "testuser", Email: "test@example.com", Password: "password123"}
	tokenErr := errors.New("access token failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("hashed", nil)
	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), s.config.TOKEN.AccessTokenSecret).Return("", tokenErr)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(tokenErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRegister_Refresh_Token_Error() {
	req := RegisterRequest{Username: "testuser", Email: "test@example.com", Password: "password123"}
	tokenErr := errors.New("refresh token failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(nil, nil)
	s.hasherService.On("GenerateHash", req.Password).Return("hashed", nil)
	s.userRepo.On("Create", s.ctx, mock.AnythingOfType("*domain.User")).Return(nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), s.config.TOKEN.AccessTokenSecret).Return("access", nil)
	s.tokenService.On("GenerateToken", mock.AnythingOfType("string"), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("", tokenErr)

	resp, err := s.authService.Register(s.ctx, &req)

	s.Nil(resp)
	s.Equal(tokenErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Create", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestLogin_Compare_Hash_Error() {
	req := LoginRequest{Email: "test@example.com", Password: "password123"}
	user := &domain.User{ID: bson.NewObjectID(), Password: "hashed"}

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(false, errors.New("bcrypt error"))

	resp, err := s.authService.Login(s.ctx, &req)

	s.Nil(resp)
	s.Equal(domain.ErrorInvalidCredentials, err)
	s.tokenService.AssertNotCalled(s.T(), "GenerateToken", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestLogin_Access_Token_Error() {
	req := LoginRequest{Email: "test@example.com", Password: "password123"}
	user := &domain.User{ID: bson.NewObjectID(), Password: "hashed"}
	tokenErr := errors.New("access token failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(true, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("", tokenErr)

	resp, err := s.authService.Login(s.ctx, &req)

	s.Nil(resp)
	s.Equal(tokenErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestLogin_Refresh_Token_Error() {
	req := LoginRequest{Email: "test@example.com", Password: "password123"}
	user := &domain.User{ID: bson.NewObjectID(), Password: "hashed"}
	tokenErr := errors.New("refresh token failed")

	s.userRepo.On("FindByEmail", s.ctx, req.Email).Return(user, nil)
	s.hasherService.On("CompareHash", req.Password, user.Password).Return(true, nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("access", nil)
	s.tokenService.On("GenerateToken", user.ID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("", tokenErr)

	resp, err := s.authService.Login(s.ctx, &req)

	s.Nil(resp)
	s.Equal(tokenErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Verify_Error() {
	refreshToken := "bad-refresh"
	verifyErr := errors.New("invalid token")

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return("", verifyErr)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)

	s.Nil(tokens)
	s.Equal(verifyErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "FindByToken", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Invalid_UserID() {
	refreshToken := "valid-refresh"

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return("not-an-object-id", nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(&domain.Token{Token: refreshToken}, nil)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)

	s.Nil(tokens)
	s.Error(err)
	s.tokenRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_User_Not_Found() {
	refreshToken := "valid-refresh"
	userID := bson.NewObjectID()

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return(userID.Hex(), nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(&domain.Token{Token: refreshToken, UserID: userID.Hex()}, nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(nil, domain.ErrorUserNotFound)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)

	s.Nil(tokens)
	s.Equal(domain.ErrorUserNotFound, err)
	s.tokenService.AssertNotCalled(s.T(), "GenerateToken", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Generate_Token_Error() {
	refreshToken := "valid-refresh"
	userID := bson.NewObjectID()
	tokenErr := errors.New("token generation failed")

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return(userID.Hex(), nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(&domain.Token{Token: refreshToken, UserID: userID.Hex()}, nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(&domain.User{ID: userID}, nil)
	s.tokenService.On("GenerateToken", userID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("", tokenErr)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)

	s.Nil(tokens)
	s.Equal(tokenErr, err)
	s.tokenRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestRefreshTokens_Update_Error() {
	refreshToken := "valid-refresh"
	userID := bson.NewObjectID()
	updateErr := errors.New("update failed")

	s.tokenService.On("VerifyToken", refreshToken, []byte(s.config.TOKEN.RefreshTokenSecret)).Return(userID.Hex(), nil)
	s.tokenRepo.On("FindByToken", s.ctx, refreshToken).Return(&domain.Token{Token: refreshToken, UserID: userID.Hex()}, nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(&domain.User{ID: userID}, nil)
	s.tokenService.On("GenerateToken", userID.Hex(), s.config.TOKEN.AccessTokenSecret).Return("new-access", nil)
	s.tokenService.On("GenerateToken", userID.Hex(), []byte(s.config.TOKEN.RefreshTokenSecret)).Return("new-refresh", nil)
	s.tokenRepo.On("Update", s.ctx, mock.AnythingOfType("*domain.Token")).Return(updateErr)

	tokens, err := s.authService.RefreshTokens(s.ctx, refreshToken)

	s.Nil(tokens)
	s.Equal(updateErr, err)
}

func (s *AuthServiceTestSuite) Test_Me_Invalid_UserID() {
	s.tokenService.On("VerifyToken", "token", s.config.TOKEN.AccessTokenSecret).Return("not-an-object-id", nil)

	resp, err := s.authService.Me(s.ctx, "token")

	s.Nil(resp)
	s.Error(err)
	s.userRepo.AssertNotCalled(s.T(), "FindByID", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) Test_Me_User_Not_Found() {
	userID := bson.NewObjectID()
	s.tokenService.On("VerifyToken", "token", s.config.TOKEN.AccessTokenSecret).Return(userID.Hex(), nil)
	s.userRepo.On("FindByID", s.ctx, userID).Return(nil, domain.ErrorUserNotFound)

	resp, err := s.authService.Me(s.ctx, "token")

	s.Nil(resp)
	s.Equal(domain.ErrorUserNotFound, err)
}
