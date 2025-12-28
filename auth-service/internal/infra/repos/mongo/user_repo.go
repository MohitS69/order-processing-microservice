package mongo

import (
	"auth-service/internal/domain"
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoUserRepo struct {
	coll    *mongo.Collection
	session *mongo.Session
}

func NewMongoUserRepo(conn *mongo.Database, session *mongo.Session) *MongoUserRepo {
	coll := conn.Collection("User")
	return &MongoUserRepo{
		coll:    coll,
		session: session,
	}
}

func (r *MongoUserRepo) Create(ctx context.Context, user *domain.User) error {
	_, err := r.coll.InsertOne(mongo.NewSessionContext(ctx, r.session), user)
	return err
}

func (r *MongoUserRepo) FindByID(ctx context.Context, id bson.ObjectID) (*domain.User, error) {
	var user domain.User
	err := r.coll.FindOne(mongo.NewSessionContext(ctx, r.session), bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *MongoUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.coll.FindOne(mongo.NewSessionContext(ctx, r.session), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *MongoUserRepo) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.coll.FindOne(mongo.NewSessionContext(ctx, r.session), bson.M{"username": username}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *MongoUserRepo) Update(ctx context.Context, user *domain.User) error {
	_, err := r.coll.ReplaceOne(mongo.NewSessionContext(ctx, r.session), bson.M{"_id": user.ID}, user)
	return err
}

func (r *MongoUserRepo) Delete(ctx context.Context, id bson.ObjectID) error {
	_, err := r.coll.DeleteOne(mongo.NewSessionContext(ctx, r.session), bson.M{"_id": id})
	return err
}
