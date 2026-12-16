package di

import (
	"auth-service/config"
	"auth-service/internal/app/abs"
	"auth-service/internal/app/services"
	"auth-service/internal/infra/hasher"
	"auth-service/internal/infra/repos/mongo"
	"auth-service/internal/presentation"
	"log/slog"

	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/v2/mongo/otelmongo"

	"github.com/samber/do/v2"
	mongo_driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func SetupDI() *do.RootScope {
	injector := do.New()

	do.Provide(injector, func(i do.Injector) (*config.Config, error) {
		return config.MustLoad(), nil
	})
	do.Provide(injector, func(i do.Injector) (*slog.Logger, error) {
		return config.MustSetupLogger(i), nil
	})
	// MongoDB Client
	do.Provide(injector, func(i do.Injector) (*mongo_driver.Client, error) {
		cfg := do.MustInvoke[*config.Config](i)
		client, err := mongo_driver.Connect(
			options.Client().
				ApplyURI(cfg.DB.MongoURI).
				SetMonitor(otelmongo.NewMonitor()),
		)
		if err != nil {
			return nil, err
		}
		return client, nil
	})

	// User Repo
	do.Provide(injector, func(i do.Injector) (abs.UserRepository, error) {
		client := do.MustInvoke[*mongo_driver.Client](i)
		config := do.MustInvoke[*config.Config](i)
		return mongo.NewMongoUserRepo(client.Database(config.DB.MongoDatabase), nil), nil
	})

	// Token Repo
	do.Provide(injector, func(i do.Injector) (abs.TokenRepository, error) {
		client := do.MustInvoke[*mongo_driver.Client](i)
		config := do.MustInvoke[*config.Config](i)
		return mongo.NewMongoTokenRepo(client.Database(config.DB.MongoDatabase), nil), nil
	})
	// Unit of Work
	do.Provide(injector, func(i do.Injector) (abs.UnitOfWork, error) {
		client := do.MustInvoke[*mongo_driver.Client](i)
		config := do.MustInvoke[*config.Config](i)
		return mongo.NewMongoUnitOfWork(client, config.DB.MongoDatabase), nil
	})

	// Hasher
	do.Provide(injector, func(i do.Injector) (abs.Hasher, error) {
		return &hasher.Hasher{}, nil
	})

	// Token Service
	do.Provide(injector, func(i do.Injector) (*services.JwtTokenService, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return services.NewTokenService(cfg.SerivceName, cfg.TOKEN.AccessTokenSecret)
	})
	do.Provide(injector, func(i do.Injector) (abs.TokenService, error) {
		return do.MustInvoke[*services.JwtTokenService](i), nil
	})

	// Auth Service
	do.Provide(injector, func(i do.Injector) (*services.AuthService, error) {
		uow := do.MustInvoke[abs.UnitOfWork](i)
		hasher := do.MustInvoke[abs.Hasher](i)
		tokenService := do.MustInvoke[abs.TokenService](i)
		config := do.MustInvoke[*config.Config](i)
		userRepo := do.MustInvoke[abs.UserRepository](i)
		tokenRepo := do.MustInvoke[abs.TokenRepository](i)
		logger := do.MustInvoke[*slog.Logger](i)
		return services.NewAuthService(uow, hasher, userRepo, tokenRepo, tokenService, config, logger), nil
	})

	// HTTP Handler
	do.Provide(injector, func(i do.Injector) (*presentation.HTTPHandler, error) {
		authService := do.MustInvoke[*services.AuthService](i)
		tokenService := do.MustInvoke[*services.JwtTokenService](i)
		return presentation.NewHTTPHandler(authService, tokenService), nil
	})

	return injector
}
