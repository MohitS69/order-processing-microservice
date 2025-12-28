package fixtures

import (
	"auth-service/internal/app/services"
	"auth-service/internal/domain"
	
	"go.mongodb.org/mongo-driver/v2/bson"
)

func ValidRegisterRequest() services.RegisterRequest {
	return services.RegisterRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	}
}

func ValidLoginRequest() services.LoginRequest {
	return services.LoginRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}
}

func ValidUser() *domain.User {
	return &domain.User{
		ID:       bson.NewObjectID(),
		UserName: "testuser",
		Email:    "test@example.com",
		Password: "$2a$10$hashedpassword123", // bcrypt hash placeholder
	}
}
