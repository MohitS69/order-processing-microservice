package abs

import "context"

type UnitOfWorkStore interface {
	UserRepo() UserRepository
	TokenRepo() TokenRepository
}
type UnitOfWork interface {
	Execute(ctx context.Context, fn func(uow UnitOfWorkStore) error) error
}
