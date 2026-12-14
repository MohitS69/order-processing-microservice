package inmemory

import (
	"auth-service/internal/domain"
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestInmemTokenRepo(t *testing.T) {
	user := &domain.User{
		ID:       bson.NewObjectID(),
		UserName: "hello",
		Email:    "world",
		Password: "yoo",
	}
	t.Run("should add the user in the db", func(t *testing.T) {
		repo := NewInMemUserRepository()
		repo.Create(context.TODO(), user)
		got := len(repo.db)
		want := 1
		if got != want {
			t.Errorf("got: %d, want: %d", got, want)
		}
	})
	t.Run("should update the user in the db", func(t *testing.T) {

	})
	t.Run("shold delete the user from the db", func(t *testing.T) {

	})
	t.Run("should find the user from the db using email", func(t *testing.T) {

	})
	t.Run("should find the user fromm the db using username", func(t *testing.T) {

	})
	t.Run("should find the user from the db using id", func(t *testing.T) {

	})
}
