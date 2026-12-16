package inmemory

import (
	"auth-service/internal/domain"
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestInMemUserRepository(t *testing.T) {
	ctx := context.Background()

	newUser := func() *domain.User {
		return &domain.User{
			ID:       bson.NewObjectID(),
			UserName: "hello",
			Email:    "world@example.com",
			Password: "hashed",
		}
	}

	t.Run("should add the user in the db", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got, want := len(repo.db), 1; got != want {
			t.Errorf("got: %d, want: %d", got, want)
		}
	})

	t.Run("should update the user in the db", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		user.UserName = "updated"
		user.Email = "updated@example.com"
		if err := repo.Update(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := repo.FindByID(ctx, user.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.UserName != "updated" || got.Email != "updated@example.com" {
			t.Errorf("got: %+v, want updated user", got)
		}
	})

	t.Run("should delete the user from the db", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := repo.Delete(ctx, user.ID); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := len(repo.db); got != 0 {
			t.Errorf("got: %d, want: 0", got)
		}
		if _, err := repo.FindByID(ctx, user.ID); !errors.Is(err, domain.ErrorUserNotFound) {
			t.Errorf("got error: %v, want: %v", err, domain.ErrorUserNotFound)
		}
	})

	t.Run("should find the user from the db using email", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := repo.FindByEmail(ctx, user.Email)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != user.ID {
			t.Errorf("got id: %v, want: %v", got.ID, user.ID)
		}

		if _, err := repo.FindByEmail(ctx, "missing@example.com"); !errors.Is(err, domain.ErrorUserNotFound) {
			t.Errorf("got error: %v, want: %v", err, domain.ErrorUserNotFound)
		}
	})

	t.Run("should find the user from the db using username", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := repo.FindByUsername(ctx, user.UserName)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != user.ID {
			t.Errorf("got id: %v, want: %v", got.ID, user.ID)
		}

		if _, err := repo.FindByUsername(ctx, "missing"); !errors.Is(err, domain.ErrorUserNotFound) {
			t.Errorf("got error: %v, want: %v", err, domain.ErrorUserNotFound)
		}
	})

	t.Run("should find the user from the db using id", func(t *testing.T) {
		repo := NewInMemUserRepository()
		user := newUser()
		if err := repo.Create(ctx, user); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, err := repo.FindByID(ctx, user.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID != user.ID {
			t.Errorf("got id: %v, want: %v", got.ID, user.ID)
		}

		if _, err := repo.FindByID(ctx, bson.NewObjectID()); !errors.Is(err, domain.ErrorUserNotFound) {
			t.Errorf("got error: %v, want: %v", err, domain.ErrorUserNotFound)
		}
	})
}
