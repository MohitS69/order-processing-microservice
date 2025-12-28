package domain

import "go.mongodb.org/mongo-driver/v2/bson"

type Token struct {
	ID     bson.ObjectID `bson:"_id"`
	Token  string        `bson:"token"`
	UserID string        `bson:"user_id"`
}
