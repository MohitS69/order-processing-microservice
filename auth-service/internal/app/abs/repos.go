package abs

import (
	"auth-service/internal/domain"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id bson.ObjectID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id bson.ObjectID) error
}

type TokenRepository interface {
	Create(ctx context.Context, token *domain.Token) error
	FindByToken(ctx context.Context, token string) (*domain.Token, error)
	DeleteByUserID(ctx context.Context, userID string) error
	Update(ctx context.Context, token *domain.Token) error
}
