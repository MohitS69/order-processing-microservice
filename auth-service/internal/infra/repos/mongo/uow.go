package mongo

import (
	"auth-service/internal/app/abs"
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoUnitOfWork struct {
	client *mongo.Client
	db     *mongo.Database
}

func NewMongoUnitOfWork(client *mongo.Client, dbName string) *MongoUnitOfWork {
	db := client.Database(dbName)
	return &MongoUnitOfWork{
		client: client,
		db:     db,
	}
}

type mongoUnitOfWorkStore struct {
	userRepo  abs.UserRepository
	tokenRepo abs.TokenRepository
}

func (s *mongoUnitOfWorkStore) UserRepo() abs.UserRepository {
	return s.userRepo
}

func (s *mongoUnitOfWorkStore) TokenRepo() abs.TokenRepository {
	return s.tokenRepo
}

func (u *MongoUnitOfWork) Execute(ctx context.Context, fn func(store abs.UnitOfWorkStore) error) error {
	session, err := u.client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx context.Context) (interface{}, error) {
		store := &mongoUnitOfWorkStore{
			userRepo:  NewMongoUserRepo(u.db, session),
			tokenRepo: NewMongoTokenRepo(u.db, session),
		}
		return nil, fn(store)
	}, options.Transaction())

	return err
}
