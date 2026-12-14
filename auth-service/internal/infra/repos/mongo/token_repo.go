package mongo

import (
	"auth-service/internal/domain"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoTokenRepo struct {
	coll    *mongo.Collection
	session *mongo.Session
}

func NewMongoTokenRepo(conn *mongo.Database, session *mongo.Session) *MongoTokenRepo {
	coll := conn.Collection("Token")
	return &MongoTokenRepo{
		coll:    coll,
		session: session,
	}
}

func (r *MongoTokenRepo) Create(ctx context.Context, token *domain.Token) error {
	_, err := r.coll.InsertOne(sessionContext(ctx, r.session), token)
	return err
}

func (r *MongoTokenRepo) FindByToken(ctx context.Context, token string) (*domain.Token, error) {
	var t domain.Token
	err := r.coll.FindOne(sessionContext(ctx, r.session), bson.M{"token": token}).Decode(&t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *MongoTokenRepo) DeleteByUserID(ctx context.Context, userID string) error {
	_, err := r.coll.DeleteMany(sessionContext(ctx, r.session), bson.M{"user_id": userID})
	return err
}
func (r *MongoTokenRepo) Update(ctx context.Context, token *domain.Token) error {
	update := bson.M{
		"$set": bson.M{
			"token":   token.Token,
			"user_id": token.UserID,
		},
		"$setOnInsert": bson.M{
			"_id": token.ID,
		},
	}
	_, err := r.coll.UpdateOne(
		sessionContext(ctx, r.session),
		bson.M{"user_id": token.UserID},
		update,
		options.UpdateOne().SetUpsert(true),
	)
	return err
}
