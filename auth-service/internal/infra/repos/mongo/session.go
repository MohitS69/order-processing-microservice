package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func sessionContext(ctx context.Context, session *mongo.Session) context.Context {
	if session == nil {
		return ctx
	}
	return mongo.NewSessionContext(ctx, session)
}
