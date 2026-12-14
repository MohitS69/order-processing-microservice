package services

import (
	"auth-service/config"
	"auth-service/internal/app/abs"
	"auth-service/internal/domain"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/zap"
)

type AuthService struct {
	uow          abs.UnitOfWork
	hasher       abs.Hasher
	userRepo     abs.UserRepository
	tokenRepo    abs.TokenRepository
	tokenService abs.TokenService
	config       *config.Config
	logger       *zap.Logger
}

func NewAuthService(uow abs.UnitOfWork, hasher abs.Hasher, userRepo abs.UserRepository, tokenRepo abs.TokenRepository, tokenService abs.TokenService, conf *config.Config, logger *zap.Logger) *AuthService {
	return &AuthService{
		uow:          uow,
		hasher:       hasher,
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		tokenService: tokenService,
		config:       conf,
		logger:       logger,
	}
}

type (
	RegisterRequest struct {
		Username string `json:"username" validate:"required,min=3,max=20"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6,max=20"`
	}
	registerResponse struct {
		User         *domain.User `json:"user"`
		AccessToken  string       `json:"accessToken"`
		RefreshToken string       `json:"refreshToken"`
	}

	LoginRequest struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=6,max=20"`
	}

	tokens struct {
		RefreshToken string
		AccessToken  string
	}
)

func (a *AuthService) Register(ctx context.Context, req *RegisterRequest) (*registerResponse, error) {
	existing, err := a.userRepo.FindByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		return nil, domain.ErrorUserAlreadyExists
	}
	hashedPassword, err := a.hasher.GenerateHash(req.Password)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		ID:       bson.NewObjectID(),
		UserName: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}
	var newTokens *tokens
	execErr := a.uow.Execute(ctx, func(store abs.UnitOfWorkStore) error {
		if err := store.UserRepo().Create(ctx, user); err != nil {
			return err
		}
		newTokens, err = a.generateTokens(user.ID.Hex())
		if err != nil {
			return err
		}

		refreshTokenDoc := &domain.Token{
			ID:     bson.NewObjectID(),
			Token:  newTokens.RefreshToken,
			UserID: user.ID.Hex(),
		}
		return store.TokenRepo().Create(ctx, refreshTokenDoc)
	})
	if execErr != nil {
		a.logger.Error("failed to register user", zap.Error(execErr))
		return nil, execErr
	}
	return &registerResponse{User: user, AccessToken: newTokens.AccessToken, RefreshToken: newTokens.RefreshToken}, nil
}

func (a *AuthService) Login(ctx context.Context, req *LoginRequest) (*registerResponse, error) {
	user, err := a.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, domain.ErrorInvalidCredentials
	}

	match, err := a.hasher.CompareHash(req.Password, user.Password)
	if err != nil || !match {
		return nil, domain.ErrorInvalidCredentials
	}

	newTokens, err := a.generateTokens(user.ID.Hex())
	if err != nil {
		return nil, err
	}
	refreshTokenDoc := &domain.Token{
		ID:     bson.NewObjectID(),
		Token:  newTokens.RefreshToken,
		UserID: user.ID.Hex(),
	}
	if err := a.tokenRepo.Update(ctx, refreshTokenDoc); err != nil {
		a.logger.Error("failed to persist refresh token", zap.Error(err))
		return nil, err
	}
	return &registerResponse{User: user, AccessToken: newTokens.AccessToken, RefreshToken: newTokens.RefreshToken}, nil
}

func (a *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (*tokens, error) {
	if refreshToken == "" {
		return nil, domain.ErrorTokenNotFound
	}
	userID, err := a.tokenService.VerifyToken(refreshToken, []byte(a.config.TOKEN.RefreshTokenSecret))
	if err != nil {
		return nil, err
	}
	_, err = a.tokenRepo.FindByToken(ctx, refreshToken)
	if err != nil {
		return nil, domain.ErrorTokenNotFound
	}
	bsonUserId, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}
	_, err = a.userRepo.FindByID(ctx, bsonUserId)
	if err != nil {
		return nil, domain.ErrorUserNotFound
	}
	newTokens, err := a.generateTokens(userID)
	if err != nil {
		return nil, err
	}
	if err := a.tokenRepo.Update(ctx, &domain.Token{
		ID:     bson.NewObjectID(),
		Token:  newTokens.RefreshToken,
		UserID: userID,
	}); err != nil {
		a.logger.Error("failed to rotate refresh token", zap.Error(err))
		return nil, err
	}
	return newTokens, nil
}

func (a *AuthService) Me(ctx context.Context, token string) (*domain.User, error) {
	userID, err := a.tokenService.VerifyToken(token, a.config.TOKEN.AccessTokenSecret)
	if err != nil {
		return nil, err
	}
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}
	user, err := a.userRepo.FindByID(ctx, oid)
	if err != nil {
		return nil, domain.ErrorUserNotFound
	}
	return user, nil
}

func (a *AuthService) generateTokens(userID string) (*tokens, error) {
	accessToken, err := a.tokenService.GenerateToken(userID, a.config.TOKEN.AccessTokenSecret)
	if err != nil {
		return nil, err
	}
	refreshToken, err := a.tokenService.GenerateToken(userID, []byte(a.config.TOKEN.RefreshTokenSecret))
	if err != nil {
		return nil, err
	}
	return &tokens{RefreshToken: refreshToken, AccessToken: accessToken}, nil
}
