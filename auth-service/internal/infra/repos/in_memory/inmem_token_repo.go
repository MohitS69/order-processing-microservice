package inmemory

import (
	"auth-service/internal/domain"
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserRepository struct {
	mu sync.Mutex
	db map[bson.ObjectID]*domain.User
}

func NewInMemUserRepository() *UserRepository {
	return &UserRepository{
		mu: sync.Mutex{},
		db: make(map[bson.ObjectID]*domain.User),
	}
}

func (u *UserRepository) Create(ctx context.Context, user *domain.User) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.db[user.ID] = user
	return nil
}
func (u *UserRepository) FindByID(ctx context.Context, id bson.ObjectID) (*domain.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	user, ok := u.db[id]
	if !ok {
		return nil, domain.ErrorUserNotFound
	}
	return user, nil
}
func (u *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, val := range u.db {
		if val.Email == email {
			return val, nil
		}
	}
	return nil, domain.ErrorUserNotFound
}
func (u *UserRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	for _, val := range u.db {
		if val.UserName == username {
			return val, nil
		}
	}
	return nil, domain.ErrorUserNotFound
}
func (u *UserRepository) Update(ctx context.Context, user *domain.User) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.db[user.ID] = user
	return nil
}
func (u *UserRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.db, id)
	return nil
}
